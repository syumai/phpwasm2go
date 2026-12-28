package p116

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p110"
	"math"
	"unsafe"
)

func Fn268(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, A, g, B, C, D, E, h, f, F, r, i, j, k, G int32
	var s, l, n, o, t, u, v, p, w, q, e, H, I, J, c, K int32
	var L, N, x, O, y, P, Q, R int32
	_ = L
	z = m.G0
	d = z - 16
	m.G0 = d
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A == 1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4519(m, 1, 8672494, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	E = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = E
	f = D
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4519(m, 1, 8480281, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
h:
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if F == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	j = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if i != j {
		goto i
	}
j:
	m.StepsLeft = b - 1
	e = Fn4982(m, 12)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	I = *(*int32)(unsafe.Add(a, uint32(r)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4783(m, J, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	L = Fn4590(m, 57528716, c, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	y = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto b
	}
	if x&128 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
c:
	h = h - 1
	f = f + (B<<1&8 ^ 24)
	goto f
i:
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != G {
		goto c
	}
	s = 16
	l = 0
	if k == l {
		q = l
		goto d
	}
	n = i + s
	o = j + s
	t = k
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if u == v {
		goto l
	}
	q = u - v
d:
	if q != 0 {
		goto c
	}
	goto j
l:
	p = 1
	w = t - p
	if w != 0 {
		n = n + p
		o = o + p
		t = w
		goto k
	}
	q = l
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, E, d, F, n, s, t, c, G, e, H, o, f, u, v int32
	var w, p, g, h, q, i, I, x, y, j, z, r, A int32
	var B, J, K, C, D int64
	_ = E
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	E = base.B2i32(k < l)
	if k < l {
		goto a
	}
	d = l0
b:
	F = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if k < l {
		goto c
	}
	n = l1
d:
	s = *(*int32)(unsafe.Add(b, uint32(n)+16))
	t = *(*int32)(unsafe.Add(b, uint32(d)+16))
	c = s + t
	G = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	e = Fn306(m, F+base.B2i32(G < c))
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	o = e + 20
	f = o
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) < uint32(o+c<<2) {
		goto g
	}
	u = 20
	v = n + u
	w = 2
	p = d + u
	g = o
	h = v
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(v+s<<(uint(w)%32)) <= uint32(h) {
		goto i
	}
	y = *(*int32)(unsafe.Add(b, uint32(h)))
	if y != 0 {
		goto j
	}
k:
	A = 4
	g = g + A
	h = h + A
	goto h
a:
	d = l1
	goto b
c:
	n = l0
	goto d
e:
	m.StepsLeft = a
	return 0
g:
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	f = f + 4
	goto f
i:
	q = c<<2 + e + 16
	i = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < i {
		goto m
	}
	x = c >> 31 & c
n:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = x
	m.StepsLeft = a
	return e
o:
	q = q - 4
	i = i - 1
	goto l
m:
	I = *(*int32)(unsafe.Add(b, uint32(q)))
	if I == 0 {
		goto o
	}
	x = i
	goto n
j:
	j = 0
	B = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = g + j
	J = int64(*(*uint32)(unsafe.Add(b, uint32(z))))
	K = int64(*(*uint32)(unsafe.Add(b, uint32(j+p))))
	C = B + J + K*base.I64_extend_i32_u(y)
	*(*uint32)(unsafe.Add(b, uint32(z))) = uint32(C)
	D = int64(uint64(C) >> 32)
	r = j + 4
	if uint32(p+r) < uint32(p+t<<(uint(w)%32)) {
		j = r
		B = D
		goto p
	}
	*(*uint32)(unsafe.Add(b, uint32(g+r))) = uint32(D)
	goto k
}
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, J, K, c, L, q, r, N, s, l, O, P, Q, R int32
	var t, g, S, T, d, U, u, v, V, w, n, W, X, Y, Z, x int32
	var h, aa, ab, e, ac, y, z, ad, A, o, ae, af, ag, ah, B, i int32
	var ai, aj, f, ak, C, D, al, E, p, am, an, ao, ap, F, j, aq int32
	var ar, as, k int32
	switch l0 - 2 {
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
	case 7:
		goto r
	case 8:
		goto s
	case 9:
		goto t
	default:
	}
u:
	m.StepsLeft = b
	return
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Fn24868(m, 8472714)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto u
r:
	m.StepsLeft = b - 1
	Fn696(m, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return
q:
	aj = m.G0
	f = aj - 16
	m.G0 = f
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	if ak == 0 {
		goto v
	}
w:
	k = f
	goto b
p:
	ab = m.G0
	e = ab - 16
	m.G0 = e
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if ac == 0 {
		goto x
	}
y:
	k = e
	goto b
o:
	T = m.G0
	d = T - 16
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if U == 0 {
		goto z
	}
A:
	k = d
	goto b
n:
	K = m.G0
	c = K - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if L == 0 {
		goto B
	}
C:
	k = c
	goto b
m:
	m.StepsLeft = b - 1
	Fn695(m, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn694(m, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	Fn693(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn692(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
B:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if q == 10 {
		goto D
	}
	s = l4
	l = q
E:
	switch l {
	case 0:
		t = 8620802
		goto g
	default:
	case 2:
		goto F
	case 3:
		goto G
	case 8:
		goto H
	}
	m.StepsLeft = b - 1
	R = Fn686(m, l)
	a = m.M
	b = m.StepsLeft
	g = R
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn697(m, l1, 8601700, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto C
D:
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	l = N
	goto E
g:
	g = t
	goto c
G:
	t = 8667596
	goto g
F:
	g = 8681743
	goto c
H:
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g = Q + 16
	goto c
z:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if u == 10 {
		goto I
	}
	w = l4
	n = u
J:
	switch n {
	case 0:
		x = 8620802
		goto h
	default:
	case 2:
		goto K
	case 3:
		goto L
	case 8:
		goto M
	}
	m.StepsLeft = b - 1
	Z = Fn686(m, n)
	a = m.M
	b = m.StepsLeft
	h = Z
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	m.StepsLeft = b - 1
	Fn697(m, l1, 8601551, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto A
I:
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = V
	goto J
h:
	h = x
	goto d
L:
	x = 8667596
	goto h
K:
	h = 8681743
	goto d
M:
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	h = Y + 16
	goto d
x:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if y == 10 {
		goto N
	}
	A = l4
	o = y
O:
	switch o {
	case 0:
		B = 8620802
		goto i
	default:
	case 2:
		goto P
	case 3:
		goto Q
	case 8:
		goto R
	}
	m.StepsLeft = b - 1
	ah = Fn686(m, o)
	a = m.M
	b = m.StepsLeft
	i = ah
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	m.StepsLeft = b - 1
	Fn697(m, l1, 8599630, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto y
N:
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	o = ad
	goto O
i:
	i = B
	goto e
Q:
	B = 8667596
	goto i
P:
	i = 8681743
	goto e
R:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	i = ag + 16
	goto e
v:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if C == 10 {
		goto S
	}
	E = l4
	p = C
T:
	switch p {
	case 0:
		F = 8620802
		goto j
	default:
	case 2:
		goto U
	case 3:
		goto V
	case 8:
		goto W
	}
	m.StepsLeft = b - 1
	ap = Fn686(m, p)
	a = m.M
	b = m.StepsLeft
	j = ap
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	m.StepsLeft = b - 1
	Fn697(m, l1, 8601513, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto w
S:
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	p = al
	goto T
j:
	j = F
	goto f
V:
	F = 8667596
	goto j
U:
	j = 8681743
	goto f
W:
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	j = ao + 16
	goto f
}
func Fn731(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, h, f, i, j, g, b, l, d, n, o, p int32
	var k int64
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 16 <= uint32(h-f) {
		goto a
	}
	i = 32
	j = h - e
	if uint32(j) <= uint32(i) {
		goto b
	}
	g = j
c:
	m.StepsLeft = c - 1
	b = Fn5032(m, g)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	d = b + 16
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(o+p))) = d
	m.StepsLeft = c
	return d
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 16
	d = f
	goto e
b:
	g = i
	goto c
d:
	m.StepsLeft = c
	return 0
}
func Fn922(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, G, q, r, H, s, e, f, t, u, v, I, k, w, g int32
	var d, c, l, J, x, y, z, A, B, K, n, L, o, N, C, h int32
	var D, p, O, E, F, P, Q int32
	_ = O
	i = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = i + 1
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0+i))))
	if G == 32 {
		i = j
		goto b
	}
	if j == 1 {
		goto a
	}
	q = 1
	r = l0 + j - q
	m.StepsLeft = a - 1
	H = Fn24553(m, r)
	b = m.M
	a = m.StepsLeft
	s = H + q
	if s == 0 {
		goto a
	}
	base.MemoryCopy(m, l0, r, s)
a:
	e = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(f == 32)|base.B2i32(f == 46) == 0 {
		goto d
	}
	Q = 95
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(Q)
e:
	e = e + 1
	goto c
d:
	if f != 91 {
		goto f
	}
	t = 0
g:
	if t != 0 {
		goto e
	}
	u = 91
	m.StepsLeft = a - 1
	v = Fn24545(m, l0, u)
	b = m.M
	a = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if I == u {
		goto h
	}
	k = 0
i:
	if k != 0 {
		goto j
	}
k:
	m.StepsLeft = a
	return
f:
	t = f
	goto g
h:
	k = v
	goto i
j:
	w = k + 1
	g = w
	d = w
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		P = 0
		*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(P)
		goto k
	}
	c = g
	l = g
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	x = J - 9
	y = 0
	if base.B2i32(23 < uint32(x))|base.B2i32(int32(1)<<(uint(x)%32)&8388627 == y) == y {
		goto n
	}
	A = 93
	m.StepsLeft = a - 1
	B = Fn24545(m, c, A)
	b = m.M
	a = m.StepsLeft
	K = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if K == A {
		goto o
	}
	n = 0
p:
	if n != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	L = Fn24553(m, c)
	b = m.M
	a = m.StepsLeft
	o = L + c
r:
	if c != d {
		goto s
	}
	h = o
t:
	D = h + 1
	p = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	O = base.B2i32(p == 91)
	if p == 91 {
		goto u
	}
	E = 0
v:
	if p == 91 {
		goto w
	}
	F = h
x:
	g = E
	d = F
	goto l
n:
	z = 1
	c = c + z
	l = l + z
	goto m
o:
	n = B
	goto p
q:
	o = n + 1
	goto r
s:
	m.StepsLeft = a - 1
	N = Fn24553(m, c)
	b = m.M
	a = m.StepsLeft
	C = N + 1
	if C != 0 {
		goto y
	}
z:
	h = o + d - l
	goto t
y:
	base.MemoryCopy(m, d, c, C)
	goto z
u:
	E = D
	goto v
w:
	F = D
	goto x
}
func Fn1250(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, p, q, r, d, s, t, f, u, v, w, g, x, y int32
	var z, h, A, e, B, C, i, D, E, F, j, G, H, k, I, J int32
	var l, K int32
	var L float32
	_ = I
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	d = 9509888
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	s = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = s
	f = c + 16
	u = *(*int32)(unsafe.Add(b, uint32(d+4)))
	m.StepsLeft = a - 1
	Fn742(m, f, 8430148, 3, base.B2i32(u != 0))
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*float32)(unsafe.Add(b, uint32(d+8)))
	m.StepsLeft = a - 1
	Fn740(m, f, 8455569, 6, base.I32_trunc_sat_f32_s(L))
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d+12)))
	if g != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn741(m, c+16, 8753976, 11)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	A = Fn24553(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4554(m, z, h, A)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	G = *(*int32)(unsafe.Add(b, uint32(e)+4))
	H = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	k = j
g:
	m.StepsLeft = a - 1
	I = Fn4604(m, k, c+16)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = d + 16
	K = *(*int32)(unsafe.Add(b, uint32(l)))
	if K != 0 {
		d = l
		goto c
	}
h:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn745(m, f, 8753976, 11, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	B = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = B
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	D = Fn24553(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn747(m, l1, i, D, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	k = F
	goto g
}
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, j, k, l, v, d, e, n, o, p, q, r, b, w, x, s int32
	var f, y, t, z, A, B, C, g, D, u, h int32
	if l2 < 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l2) <= uint32(l) {
		d = l2
		e = l
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	h = 6
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	m.StepsLeft = c
	return
b:
	if l3 == 0 {
		goto f
	}
	b = e - d
c:
	if e == b {
		goto g
	}
	s = l1 + d + 16
	if 2 <= uint32(b) {
		goto h
	}
	if b == 0 {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[5])))
	g = C
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if D&64 != 0 {
		goto j
	}
	u = 262
k:
	h = u
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = 0
	if uint32(j-l2) <= uint32(i) {
		goto l
	}
	k = j
m:
	d = k
	e = i
	goto b
l:
	k = i + l2
	goto m
f:
	if l4 < 0 {
		goto n
	}
	q = e - d
	if uint32(l4) < uint32(q) {
		goto o
	}
	r = q
p:
	b = r
	goto c
n:
	n = e - d
	o = 0
	if uint32(o-l4) <= uint32(n) {
		goto q
	}
	p = o
r:
	b = p
	goto c
q:
	p = n + l4
	goto r
o:
	r = l4
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if w&64 != 0 {
		h = 6
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	h = 262
	goto a
h:
	m.StepsLeft = c - 1
	f = Fn5035(m, b, 1, 24)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	t = f + 16
	if b != 0 {
		goto t
	}
u:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b+t))) = uint8(z)
	g = f
	goto d
s:
	m.StepsLeft = c
	return
t:
	base.MemoryCopy(m, t, s, b)
	goto u
i:
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	g = A
	goto d
j:
	u = 6
	goto k
}
func Fn1698(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, E, o, F, g, G, H, p, q, I, r, s, t, u, J int32
	var h, v, e, K, w, i, c, j, k, f, x, L, y, z, A, B int32
	var C, N, d, O, P, Q, D int32
	l = 0
	n = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != n {
		goto c
	}
	g = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto d
	}
	p = 1
	m.StepsLeft = b - 1
	q = Fn708(m, g, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q != 0 {
		h = q
		goto b
	}
	r = g
	s = 9
	t = p
	u = 4
e:
	m.StepsLeft = b - 1
	Fn691(m, s, t, 0, u, r)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	e = Fn5035(m, v, 2, 24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	w = 16
	i = e + w
	c = 0
	j = v
	k = h + w
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto g
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(N)
	m.StepsLeft = b - 1
	d = Fn5037(m, e, 1, c, 24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P & -513
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q&64 != 0 {
		goto h
	}
	D = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	m.StepsLeft = b
	return
c:
	o = 1
	m.StepsLeft = b - 1
	Fn690(m, o, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		r = l
		s = n
		t = l
		u = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	h = H
	goto b
g:
	f = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= f {
		goto j
	}
	x = 192
	L = int32(uint32(f&x)>>6) | x
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(L)
	y = f & 191
	z = 2
	A = c + 1
k:
	*(*uint8)(unsafe.Add(a, uint32(A+i))) = uint8(y)
	B = c + z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	C = 1
	c = B
	j = j - C
	k = k + C
	goto f
j:
	y = f
	z = 1
	A = c
	goto k
h:
	D = 6
	goto i
}
func Fn1937(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, c, p, q, d, g, r, s, G, h, H, I, e, t, i, u int32
	var v, J, j, f, w, k, x, l, K, n, L, N, y, O, o, z int32
	var A, B, P, C, D, Q, E, R int32
	_ = L
	F = m.G0
	c = F - 32
	m.G0 = c
	p = c + 31
	if l2 < 0 {
		goto a
	}
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(I)
	e = l2
	t = p
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = t - 1
	u = 10
	v = base.I32_div_u_s(e, u)
	J = e - v*u | 48
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(J)
	if 9 < uint32(e) {
		e = v
		t = i
		goto b
	}
	j = i
c:
	f = p - j
	w = l2 + f + 6
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k != 0 {
		goto d
	}
	n = w
e:
	m.StepsLeft = a - 1
	L = Fn5065(m, l0, n, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	O = *(*int32)(unsafe.Add(b, uint32(y)+12))
	o = y
	z = n
	A = O
g:
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = z
	B = o + A
	P = 14963
	*(*uint16)(unsafe.Add(b, uint32(B)+16)) = uint16(P)
	C = B + 18
	if f != 0 {
		goto h
	}
i:
	D = C + f
	Q = 8762
	*(*uint16)(unsafe.Add(b, uint32(D))) = uint16(Q)
	E = D + 2
	if l2 != 0 {
		goto j
	}
k:
	R = 15138
	*(*uint16)(unsafe.Add(b, uint32(E+l2))) = uint16(R)
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(q)
	d = q - l2
	g = c + 30
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 10
	s = base.I32_div_u_s(d, r)
	G = d - s*r | 48
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(G)
	h = g - 1
	if 9 < uint32(d) {
		d = s
		g = h
		goto l
	}
	H = 45
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(H)
	j = h
	goto c
d:
	x = *(*int32)(unsafe.Add(b, uint32(k)+12))
	l = x + w
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(l) < uint32(K) {
		o = k
		z = l
		A = x
		goto g
	}
	n = l
	goto e
f:
	m.StepsLeft = a
	return
h:
	base.MemoryCopy(m, C, j, f)
	goto i
j:
	base.MemoryCopy(m, E, l1, l2)
	goto k
}
func Fn1949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, E, c, h, F, i, s, G, H, e, I, t, J, j, K, k int32
	var l, u, L, n, v, w, N, O, f, x, P, o, p, Q, R, S int32
	var T, U, V, y, q, W, X, Y, Z, aa, z, A, B, ab, ac, ad int32
	var d, C, ae, D, af, ag, ah, g int32
	_, _, _ = I, P, ac
	r = 0
	E = m.G0
	c = E - 112
	m.G0 = c
	base.MemoryFill(m, c+28, r, int32(44))
	h = -1
	if l0 == r {
		g = h
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if F == 0 {
		g = h
		goto c
	}
	i = 8558640
	s = 0
	G = int32(*(*int8)(unsafe.Add(b, _consts[6])))
	m.StepsLeft = a - 1
	H = Fn24539(m, 8810862, G, 4)
	b = m.M
	a = m.StepsLeft
	if H == s {
		goto e
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[6])))
	I = base.B2i32(e == 114)
	if e == 114 {
		goto f
	}
	t = 268435456
g:
	m.StepsLeft = a - 1
	J = Fn24544(m, i, 43)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		goto h
	}
	j = t
i:
	m.StepsLeft = a - 1
	K = Fn24544(m, i, 120)
	b = m.M
	a = m.StepsLeft
	if K != 0 {
		goto j
	}
	k = j
k:
	if e == 114 {
		goto l
	}
	l = k | 4096
m:
	if e == 119 {
		goto n
	}
	u = l
o:
	L = m.G0
	n = L - 16
	m.G0 = n
	m.StepsLeft = a - 1
	v = Fn24377(m, l0, n+12, 74432880, 74432884, 1)
	b = m.M
	a = m.StepsLeft
	w = -1
	if v == w {
		goto p
	}
	N = *(*int32)(unsafe.Add(b, _consts[7]))
	m.StepsLeft = a - 1
	O = Fn24370(m, v, N, u|base.B2i32(e == 97))
	b = m.M
	a = m.StepsLeft
	f = O
q:
	m.G0 = n + 16
	if f < 0 {
		o = s
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn24487(m, f, i)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		o = x
		goto d
	}
	m.StepsLeft = a - 1
	P = Fn24360(m, f)
	b = m.M
	a = m.StepsLeft
	o = 0
d:
	p = o
r:
	if p == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	Fn565(m, c+72, p, l0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l2 != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	U = Fn5010(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 636
	q = U
u:
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a - 1
	Fn4557(m, q, 0, y, l2)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = 70368744177664
	if l2 != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	Z = Fn5024(m, 131072)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = Z
w:
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = z
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	A = 0
	B = c + 28
	m.StepsLeft = a - 1
	Fn4557(m, B, 8, A, l2)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn1458(m, c+72, l2, 1, 637, c+16)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if C&64 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(b, uint32(d)))
	D = ae - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	if D != 0 {
		goto b
	}
	if C&128 != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	Fn4984(m, d)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4616(m, B)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn574(m, c+72)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = A
c:
	m.G0 = c + 112
	m.StepsLeft = a
	return g
e:
	*(*int32)(unsafe.Add(b, _consts[8])) = 28
	p = 0
	goto r
f:
	t = 67108864
	goto g
h:
	j = 335544320
	goto i
j:
	k = j | 16384
	goto k
l:
	l = k
	goto m
n:
	u = l | 32768
	goto o
p:
	*(*int32)(unsafe.Add(b, _consts[8])) = 44
	f = w
	goto q
s:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn4517(m, 32, 8656832, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		g = h
		goto c
	}
a:
	m.StepsLeft = a
	return 0
t:
	m.StepsLeft = a - 1
	S = Fn4982(m, 44)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = 635
	q = S
	goto u
v:
	m.StepsLeft = a - 1
	X = Fn4982(m, 131072)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = X
	goto w
x:
	m.StepsLeft = a - 1
	Fn24566(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn1991(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, e, w, f, x, g, h, i, y, j, k, l, n, z, A int32
	var B, o, C, p, d, D, E, F, G, H, I, J, q, K, L, r int32
	var N, s, O, P, Q, R, t, S, T, U, u, V, W, X int32
	_ = I
	v = m.G0
	c = v - 16
	m.G0 = c
	e = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != e {
		goto d
	}
	h = l0 + 48
	i = 9
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == i {
		goto e
	}
	j = 14
	k = i
	l = h
	n = 1
f:
	m.StepsLeft = b - 1
	Fn691(m, k, n, 0, j, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	o = Fn100(m, A, 8734393, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn1398(m, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	F = Fn98(m, d, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	I = Fn737(m, l1, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn808(m, K, q, 8457371, 6, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N - 1
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(s)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn815(m, O, s, 8814311, 4, P, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn812(m, S, t, 8606167, 7, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(u)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn812(m, V, u, 8638260, 10, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
d:
	f = 1
	m.StepsLeft = b - 1
	Fn690(m, f, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		g = 0
		j = g
		k = e
		l = 0
		n = g
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
}
func Fn2150(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var n, r, f, s, a, h, t, i, u, j, v, w, d, o, k, x int32
	var y, z, A, B, e, p, q, g int32
	var C, l int64
	n = 0
	r = m.G0
	f = r - 80
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = l0
	s = m.G0
	a = s - 48
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 738
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 737
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 12
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = n
	m.StepsLeft = c - 1
	h = Fn2130(m, n, a, -1, a+24, a+28)
	b = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if h == 0 {
		goto f
	}
	if uint32(h) < 3 {
		g = 1
		goto c
	}
	e = h
a:
	p = 3
	if e == p {
		goto g
	}
	q = p
h:
	g = q
c:
	m.G0 = a + 48
	m.G0 = f + 80
	m.StepsLeft = c
	return base.B2i32(g == 0)
i:
	g = 1
	goto c
b:
	m.StepsLeft = c
	return 0
f:
	i = 4
	u = *(*int32)(unsafe.Add(b, uint32(a)+32))
	if u != 1887007846 {
		e = i
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+44))
	if uint32(j) < 8 {
		e = i
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+16))
	v = *(*int32)(unsafe.Add(b, uint32(a)))
	w = *(*int32)(unsafe.Add(b, uint32(a)+4))
	d = 0
	l = C + 4
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = d + 4
	if uint32(j) < uint32(o) {
		e = i
		goto a
	}
	m.StepsLeft = c - 1
	k = m.T0[w].(func(*base.Module, int32, int32) int32)(m, v, 4)
	b = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	if d == 4 {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(k)))
	if y == 1718187617 {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(k)))
	if z == 1936291425 {
		goto e
	}
	if uint32(d) <= 128 {
		goto d
	}
	e = 3
	goto a
k:
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	m.StepsLeft = c - 1
	A = Fn2131(m, a, j-d-4)
	b = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	g = base.B2i32(A != 0)
	goto c
e:
	goto k
d:
	d = o
	l = l + 4
	goto j
g:
	q = 2
	goto h
}
func Fn2189(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, A, f, j, k, B, l, n, o, C, g, D, E, F, G, H int32
	var p, q, r, s, t, u, v, w, I, h, x, J, i, K, L, c int32
	var d, N, y, O, z int32
	e = 0
	A = m.G0
	f = A - 4112
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(j) {
		goto f
	}
	if j == 0 {
		h = e
		goto b
	}
	n = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o != 9 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if C != D {
		goto h
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = G
b:
	m.StepsLeft = b - 1
	x = Fn2184(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	i = f + 15
	m.StepsLeft = b - 1
	K = Fn3211(m, x, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto j
	}
	z = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
c:
	m.G0 = f + 4112
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn691(m, t, v, 0, w, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
f:
	k = 1
	m.StepsLeft = b - 1
	Fn690(m, 0, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		l = 0
		t = k
		u = l
		v = e
		w = l
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = 1
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if q != 0 {
		goto l
	}
	r = 9
m:
	if q != 0 {
		goto n
	}
	s = 15
o:
	t = r
	u = n
	v = p
	w = s
	goto d
g:
	if o != 1 {
		goto e
	}
	h = e
	goto b
p:
	m.StepsLeft = b - 1
	Fn697(m, 1, 8734676, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
h:
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E != F {
		goto p
	}
	goto i
l:
	r = p
	goto m
n:
	s = 0
	goto o
j:
	m.StepsLeft = b - 1
	c = Fn24553(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5032(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	y = d + 16
	if c != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+y))) = uint8(O)
	z = 262
	goto k
q:
	base.MemoryCopy(m, y, i, c)
	goto r
}
func Fn2268(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, e, o, p, q, f, r, s, d, t, u, v, w, c int32
	var x, g, y, z, A, B, C, h, D, E, F, i, G, H, I int32
	var j int64
	if l1&1 != 0 {
		goto d
	}
e:
	if l1&2 != 0 {
		goto f
	}
g:
	if l1&4 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t != d {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
b:
	if l1&8 != 0 {
		goto k
	}
l:
	if l1&16 != 0 {
		goto m
	}
n:
	if l1&32 != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, l2, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != o {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto g
q:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, l2, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto r
h:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, l2, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
	goto b
i:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, l2, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = w
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(g) < uint32(y) {
		goto t
	}
u:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, l2, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = x
	goto s
t:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, l2, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto u
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h != D {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto n
v:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, l2, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto w
o:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if i != G {
		goto x
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto p
x:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, l2, i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	e := m.M
	var a, g, b, h, i, j, f, c int32
	a = 0
	if base.B2i32(l0 == a)|base.B2i32(l1 == a) != 0 {
		c = a
		goto a
	}
	if l2 == 1 {
		goto c
	}
d:
	b = l0
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(l1) <= uint32(b) {
		goto f
	}
	h = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	switch h - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		f = b
		goto b
	default:
		c = a
	case 4:
		goto g
	}
a:
	m.StepsLeft = d
	return c
c:
	if uint32(l1) <= uint32(l0) {
		c = a
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if g != 47 {
		c = a
		goto a
	}
	goto d
f:
	c = 1
	goto a
b:
	b = f + 1
	goto e
g:
	if l1-b < 3 {
		c = a
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(b)+1)))
	switch i - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		c = a
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(e, uint32(b)+2)))
	switch j - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		f = b + 2
		goto b
	default:
		c = a
		goto a
	}
}
func Fn2350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, h, i, n, o, p, q, r, s, e, f, t, u, v, w int32
	var x, y, z, A, B, C, d, g, D, E, F, G, H, j, I, J int32
	var K, L, N, k int32
	_, _, _, _ = r, B, G, K
	l = m.G0
	c = l - 176
	m.G0 = c
	h = c + 92
	base.MemoryFill(m, h, int32(0), int32(84))
	m.StepsLeft = a - 1
	i = Fn2301(m, h, l0, l0+l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if i != 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	w = Fn2278(m, c+92)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+132))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+136))
	if base.B2i32(g == 0)|base.B2i32(d == g) != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	D = Fn2335(m, d, g-d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != -1 {
		goto c
	}
	if l4 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	G = Fn524(m, F, 8716097, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn2302(m, c+92)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
h:
	m.G0 = c + 176
	m.StepsLeft = a
	return k
i:
	J = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	K = Fn524(m, J, 8875565, 0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	o = Fn2333(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o|l4 != 0 {
		goto b
	}
	if i != 1 {
		goto i
	}
	q = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	r = Fn524(m, q, 8777088, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	e = c + 8
	base.MemoryFill(m, e, int32(0), int32(84))
	f = c + 92
	m.StepsLeft = a - 1
	t = Fn2334(m, e, f, l2, l4)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2302(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.MemoryCopy(m, f, e, int32(84))
	goto f
g:
	m.StepsLeft = a - 1
	y = Fn2333(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y|l4 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	B = Fn524(m, A, 8875565, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = a - 1
	j = Fn2336(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.MemoryCopy(m, j, c+92, int32(84))
	k = j
	goto h
}
func Fn2694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, g, h, i, e, j, t, k, u, c, v, w, l, n, o, p int32
	var x, y, d, z, A, B, C, D, E, F, f, G, q int32
	var H, r, I, J, K, L, N int64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if s == 6 {
		goto c
	}
	e = 9076928
	j = 0
d:
	m.StepsLeft = b - 1
	Fn2638(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	u = m.G0
	c = u - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(k)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if v != 0 {
		f = k
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = r
	I = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = r
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	if e != 0 {
		goto e
	}
	n = c + 3
f:
	if e != 0 {
		goto g
	}
	o = 0
h:
	m.StepsLeft = b - 1
	p = Fn2646(m, l0, l, n, o, 12, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 57618152 {
		goto i
	}
j:
	d = l0 + 12
	if p != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2643(m, c+24, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
m:
	f = 0
b:
	m.G0 = c + 48
	if f != 0 {
		goto n
	}
	q = 0
o:
	m.StepsLeft = b
	return q
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto p
	}
	i = 9076928
q:
	e = i
	j = h
	goto d
p:
	i = g + 16
	goto q
a:
	m.StepsLeft = b
	return 0
e:
	n = e
	goto f
g:
	o = j
	goto h
i:
	m.StepsLeft = b - 1
	Fn2639(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2643(m, d, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	J = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	f = p
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	L = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = N
	goto m
n:
	m.StepsLeft = b - 1
	Fn2688(m, l2, 8424597)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = -1
	goto o
}
func Fn2918(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, A, d, o, B, p, C, f, D, q, r, E, F, h, s, G int32
	var i, H, j, k, l, n, I, J, K, c, t, u, v, w, x, L int32
	var N, O, P, y, Q, e, R, z, S int32
	g = 0
	A = m.G0
	d = A - 4112
	m.G0 = d
	o = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != o {
		goto d
	}
	f = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D != 6 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	h = F
f:
	s = 16
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = h + s
	m.StepsLeft = b - 1
	H = Fn24553(m, i)
	a = m.M
	b = m.StepsLeft
	if G == H {
		goto g
	}
	j = 9
	k = f
	l = 1
	n = s
c:
	m.StepsLeft = b - 1
	Fn691(m, j, l, 0, n, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = d + 4112
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	J = Fn1446(m, i)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	c = Fn24385(m, i, d+16, 4095)
	a = m.M
	b = m.StepsLeft
	if c == -1 {
		goto i
	}
	y = d + 16
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(y+c))) = uint8(Q)
	m.StepsLeft = b - 1
	e = Fn5032(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	z = e + 16
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(c+z))) = uint8(S)
	goto b
d:
	p = 1
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		j = o
		k = g
		l = g
		n = g
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	q = 1
	m.StepsLeft = b - 1
	r = Fn708(m, f, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r != 0 {
		h = r
		goto f
	}
	j = 9
	k = f
	l = q
	n = 16
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, _consts[16]))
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
	L = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[17]))))
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	O = Fn24441(m, L+56375288, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8527702, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	v = 74433188
	*(*int32)(unsafe.Add(a, _consts[16])) = v
	w = v
	goto m
n:
	x = t
	goto o
j:
	base.MemoryCopy(m, z, y, c)
	goto k
}
func Fn2919(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, K, d, r, L, s, N, f, O, t, u, P, v, Q, g, w int32
	var x, R, k, l, n, o, S, e, y, T, z, c, U, A, p, q int32
	var B, C, V, h, D, W, i, E, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, F, G, H, I, J, ag, ah, ai, aj, ak, al int32
	var am int64
	j = 0
	K = m.G0
	d = K - 160
	m.G0 = d
	base.MemoryFill(m, d+16, j, int32(144))
	r = 1
	L = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if L != r {
		goto f
	}
	f = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if O != 6 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	if v != 0 {
		g = v
		goto e
	}
	Q = *(*int32)(unsafe.Add(b, 12))
	e = Q
	y = 0
h:
	if e == 0 {
		goto i
	}
	z = y + 16
	m.StepsLeft = a - 1
	c = Fn5042(m, z, e)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = 0
	if e == A {
		goto b
	}
	p = c + e
	q = A
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = q + (p - 1)
	if uint32(B) < uint32(c) {
		goto k
	}
	C = q - 1
	V = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if V == 47 {
		q = C
		goto j
	}
	h = C
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = h + p
	if uint32(c) <= uint32(D) {
		goto m
	}
	Y = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(Y)
b:
	m.StepsLeft = a - 1
	ac = Fn1446(m, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	af = Fn24830(m, z, d+16, 1)
	b = m.M
	a = m.StepsLeft
	if af == -1 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	am = *(*int64)(unsafe.Add(b, uint32(d)+16))
	*(*uint32)(unsafe.Add(b, uint32(l1))) = uint32(am)
c:
	m.G0 = d + 160
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn691(m, l, k, 0, o, n)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
f:
	s = 1
	m.StepsLeft = a - 1
	Fn690(m, s, s)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		k = 0
		l = r
		n = j
		o = j
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	w = 16
	x = *(*int32)(unsafe.Add(b, uint32(g)+12))
	m.StepsLeft = a - 1
	R = Fn24553(m, g+w)
	b = m.M
	a = m.StepsLeft
	if x == R {
		e = x
		y = g
		goto h
	}
	k = 1
	l = 9
	n = f
	o = w
	goto d
g:
	t = 1
	m.StepsLeft = a - 1
	u = Fn708(m, f, t)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u != 0 {
		g = u
		goto e
	}
	k = t
	l = 9
	n = f
	o = 16
	goto d
i:
	m.StepsLeft = a - 1
	Fn703(m, 1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
k:
	ab = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(ab)
	goto b
p:
	aa = 0
	*(*uint8)(unsafe.Add(b, uint32(c+(e+i)+1))) = uint8(aa)
	goto b
q:
	Z = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(Z)
	goto b
m:
	W = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if W != 47 {
		h = h - 1
		goto l
	}
	i = h
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = i + p
	if uint32(E) < uint32(c) {
		goto q
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if X != 47 {
		goto p
	}
	i = i - 1
	goto r
n:
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
o:
	F = *(*int32)(unsafe.Add(b, _consts[8]))
	G = *(*int32)(unsafe.Add(b, _consts[16]))
	if G == 0 {
		goto s
	}
	I = G
t:
	if uint32(F) <= 76 {
		goto u
	}
	J = 0
v:
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(J<<1)+uint32(_consts[17]))))
	ah = *(*int32)(unsafe.Add(b, uint32(I)+20))
	m.StepsLeft = a - 1
	ai = Fn24441(m, ag+56375288, ah)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = ai
	m.StepsLeft = a - 1
	Fn24279(m, 0, 2, 8527702, d)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = -1
	goto c
s:
	H = 74433188
	*(*int32)(unsafe.Add(b, _consts[16])) = H
	I = H
	goto t
u:
	J = F
	goto v
}
func Fn2990(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, ct, d, ay, cu, az, cv, B, cw, aA, aB, cx, cy, C, aC, cz int32
	var j, cA, V, W, X, Y, cB, aD, aE, aF, cC, Z, aG, aH, cD, aI int32
	var aJ, f, cE, i, aK, aa, aL, cF, aM, D, r, aN, cG, ab, aO, aP int32
	var aQ, E, cH, aR, aS, ac, aT, cI, aU, F, s, aV, cJ, ad, aW, aX int32
	var aY, G, cK, aZ, a0, ae, a1, cL, a2, H, t, a3, cM, af, a4, a5 int32
	var a6, I, cN, a7, a8, ag, a9, cO, ba, J, u, bb, cP, ah, bc, bd int32
	var be, cQ, bf, cR, bg, h, k, l, ai, bh, bi, bj, bk, aj, bl, bm int32
	var bn, ak, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, K, L, al, am, an, bD, bE, cS, o, p, v, ao, bF, ap, bG int32
	var bH, bI, bJ, bK, bL, e, cT, bM, cU, bN, cV, bO, cW, bP, cX, bQ int32
	var cY, bR, cZ, bS, c0, c1, bT, bU, bV, g, bW, aq, bX, c2, bY, N int32
	var w, bZ, c3, ar, b0, b1, b2, O, c4, b3, b4, as, b5, c5, b6, P int32
	var x, b7, c6, at, b8, b9, ca, Q, c7, cb, cc, au, cd, c8, ce, R int32
	var y, cf, c9, av, cg, ch, ci, S, da, cj, ck, aw, cl, db, cm, T int32
	var z, cn, dc, ax, co, cp, cq, dd, b, n, q, A, de, cr, df int32
	var cs int64
	_, _, _, _, _, _, _, _ = cG, cJ, cM, cP, c3, c6, c9, dc
	U = 0
	ct = m.G0
	d = ct - 32
	m.G0 = d
	ay = 1
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cu != ay {
		goto k
	}
	B = l0 + 48
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cw != 6 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(B)))
	C = cy
m:
	aC = 16
	cz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	j = C + aC
	m.StepsLeft = c - 1
	cA = Fn24553(m, j)
	a = m.M
	c = m.StepsLeft
	if cz == cA {
		goto n
	}
	V = 9
	W = B
	X = 1
	Y = aC
h:
	m.StepsLeft = c - 1
	Fn691(m, V, X, 0, Y, W)
	a = m.M
	c = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto d
	}
e:
	m.G0 = d + 32
	m.StepsLeft = c
	return
n:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aD)
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(d))) = cs
	aE = 58
	m.StepsLeft = c - 1
	aF = Fn24545(m, j, aE)
	a = m.M
	c = m.StepsLeft
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cC == aE {
		goto o
	}
	Z = aD
p:
	if Z != 0 {
		goto q
	}
	aG = 46
	m.StepsLeft = c - 1
	aH = Fn24545(m, j, aG)
	a = m.M
	c = m.StepsLeft
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cD == aG {
		goto r
	}
	aI = 0
s:
	if aI == 0 {
		goto t
	}
	aJ = 1
u:
	f = 0
	cE = m.G0
	i = cE - 16
	switch aJ - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 5
	n = -1
b:
	if n <= 0 {
		goto x
	}
	if Z != 0 {
		goto y
	}
	q = 4
z:
	m.StepsLeft = c - 1
	A = Fn5032(m, q&16+24)
	a = m.M
	c = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	cr = A + 16
	if q != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(q+cr))) = uint8(df)
	goto e
k:
	az = 1
	m.StepsLeft = c - 1
	Fn690(m, az, az)
	a = m.M
	c = m.StepsLeft
	cv = m.ExcPending
	if cv == 0 {
		V = ay
		W = U
		X = U
		Y = U
		goto h
	}
d:
	m.StepsLeft = c
	return
l:
	aA = 1
	m.StepsLeft = c - 1
	aB = Fn708(m, B, aA)
	a = m.M
	c = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto d
	}
	if aB != 0 {
		C = aB
		goto m
	}
	V = 9
	W = B
	X = aA
	Y = 16
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
o:
	Z = aF
	goto p
q:
	aJ = 2
	goto u
r:
	aI = aH
	goto s
a:
	n = b
	goto b
w:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bf == 58 {
		goto C
	}
	bg = j
D:
	h = 0
	k = bg
	l = -1
	ai = bf
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bh = 0
	if base.B2i32(ai&255 == 58)&base.B2i32(l < bh) == bh {
		goto F
	}
	ak = 1
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<(uint(ak)%32)))) = uint16(bo)
	bp = k + ak
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bq == bo {
		goto G
	}
	if h != 7 {
		bT = bp
		bU = h
		bV = bq
		goto i
	}
H:
	n = 0
	goto b
v:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	aa = aK - 48
	if 9 < uint32(aa) {
		b = f
		goto a
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if 9 < uint32(aL-48) {
		goto I
	}
	if aK == 48 {
		b = f
		goto a
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	aM = 48
	D = cF - aM
	r = 10
	aN = aa*r + aL - aM
	cG = base.B2i32(uint32(D) < uint32(r))
	if uint32(D) < uint32(r) {
		goto J
	}
	ab = aN
K:
	if 255 < uint32(ab) {
		b = f
		goto a
	}
	if uint32(D) < uint32(r) {
		goto L
	}
	aO = 2
M:
	aP = ab
	aQ = aO
N:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aP)
	E = j + aQ
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cH != 46 {
		b = f
		goto a
	}
	aR = E + 1
	aS = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	ac = aS - 48
	if 9 < uint32(ac) {
		b = f
		goto a
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(E)+2)))
	if 9 < uint32(aT-48) {
		goto O
	}
	if aS == 48 {
		b = f
		goto a
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(E)+3)))
	aU = 48
	F = cI - aU
	s = 10
	aV = ac*s + aT - aU
	cJ = base.B2i32(uint32(F) < uint32(s))
	if uint32(F) < uint32(s) {
		goto P
	}
	ad = aV
Q:
	if 255 < uint32(ad) {
		b = f
		goto a
	}
	if uint32(F) < uint32(s) {
		goto R
	}
	aW = 2
S:
	aX = ad
	aY = aW
T:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aX)
	G = aY + aR
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cK != 46 {
		b = f
		goto a
	}
	aZ = G + 1
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	ae = a0 - 48
	if 9 < uint32(ae) {
		b = f
		goto a
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(G)+2)))
	if 9 < uint32(a1-48) {
		goto U
	}
	if a0 == 48 {
		b = f
		goto a
	}
	cL = int32(*(*int8)(unsafe.Add(a, uint32(G)+3)))
	a2 = 48
	H = cL - a2
	t = 10
	a3 = ae*t + a1 - a2
	cM = base.B2i32(uint32(H) < uint32(t))
	if uint32(H) < uint32(t) {
		goto V
	}
	af = a3
W:
	if 255 < uint32(af) {
		b = f
		goto a
	}
	if uint32(H) < uint32(t) {
		goto X
	}
	a4 = 2
Y:
	a5 = af
	a6 = a4
Z:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(a5)
	I = a6 + aZ
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cN != 46 {
		b = f
		goto a
	}
	a7 = I + 1
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	ag = a8 - 48
	if 9 < uint32(ag) {
		b = f
		goto a
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(I)+2)))
	if uint32(a9-48) <= 9 {
		goto aa
	}
	bd = 1
	be = ag
ab:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(be)
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bd+a7))))
	n = base.B2i32(cQ == 0)
	goto b
I:
	aP = aa
	aQ = 1
	goto N
J:
	ab = D + aN*r
	goto K
L:
	aO = 3
	goto M
O:
	aX = ac
	aY = 1
	goto T
P:
	ad = F + aV*s
	goto Q
R:
	aW = 3
	goto S
U:
	a5 = ae
	a6 = 1
	goto Z
V:
	af = H + a3*t
	goto W
X:
	a4 = 3
	goto Y
aa:
	if a8 == 48 {
		b = f
		goto a
	}
	cO = int32(*(*int8)(unsafe.Add(a, uint32(I)+3)))
	ba = 48
	J = cO - ba
	u = 10
	bb = ag*u + a9 - ba
	cP = base.B2i32(uint32(J) < uint32(u))
	if uint32(J) < uint32(u) {
		goto ac
	}
	ah = bb
ad:
	if 255 < uint32(ah) {
		b = f
		goto a
	}
	if uint32(J) < uint32(u) {
		goto ae
	}
	bc = 2
af:
	bd = bc
	be = ah
	goto ab
ac:
	ah = J + bb*u
	goto ad
ae:
	bc = 3
	goto af
C:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cR == 58 {
		bg = C + 17
		goto D
	}
	n = 0
	goto b
ag:
	g = 0
	bW = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	aq = bW - 48
	if 9 < uint32(aq) {
		b = g
		goto a
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32(bX-48) {
		goto ah
	}
	if bW == 48 {
		b = g
		goto a
	}
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	bY = 48
	N = c2 - bY
	w = 10
	bZ = aq*w + bX - bY
	c3 = base.B2i32(uint32(N) < uint32(w))
	if uint32(N) < uint32(w) {
		goto ai
	}
	ar = bZ
aj:
	if 255 < uint32(ar) {
		b = g
		goto a
	}
	if uint32(N) < uint32(w) {
		goto ak
	}
	b0 = 2
al:
	b1 = ar
	b2 = b0
am:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(b1)
	O = p + b2
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if c4 != 46 {
		b = g
		goto a
	}
	b3 = O + 1
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	as = b4 - 48
	if 9 < uint32(as) {
		b = g
		goto a
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(O)+2)))
	if 9 < uint32(b5-48) {
		goto an
	}
	if b4 == 48 {
		b = g
		goto a
	}
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(O)+3)))
	b6 = 48
	P = c5 - b6
	x = 10
	b7 = as*x + b5 - b6
	c6 = base.B2i32(uint32(P) < uint32(x))
	if uint32(P) < uint32(x) {
		goto ao
	}
	at = b7
ap:
	if 255 < uint32(at) {
		b = g
		goto a
	}
	if uint32(P) < uint32(x) {
		goto aq
	}
	b8 = 2
ar:
	b9 = at
	ca = b8
as:
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(b9)
	Q = ca + b3
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if c7 != 46 {
		b = g
		goto a
	}
	cb = Q + 1
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	au = cc - 48
	if 9 < uint32(au) {
		b = g
		goto a
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(Q)+2)))
	if 9 < uint32(cd-48) {
		goto at
	}
	if cc == 48 {
		b = g
		goto a
	}
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(Q)+3)))
	ce = 48
	R = c8 - ce
	y = 10
	cf = au*y + cd - ce
	c9 = base.B2i32(uint32(R) < uint32(y))
	if uint32(R) < uint32(y) {
		goto au
	}
	av = cf
av:
	if 255 < uint32(av) {
		b = g
		goto a
	}
	if uint32(R) < uint32(y) {
		goto aw
	}
	cg = 2
ax:
	ch = av
	ci = cg
ay:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(ch)
	S = ci + cb
	da = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if da != 46 {
		b = g
		goto a
	}
	cj = S + 1
	ck = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	aw = ck - 48
	if 9 < uint32(aw) {
		b = g
		goto a
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(S)+2)))
	if uint32(cl-48) <= 9 {
		goto az
	}
	cp = 1
	cq = aw
aA:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(cq)
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(cp+cj))))
	b = base.B2i32(dd == 0)
	goto a
i:
	h = h + 1
	k = bT
	l = bU
	ai = bV
	goto E
aB:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	bT = al + 1
	bU = l
	bV = c1
	goto i
f:
	if v < 0 {
		goto g
	}
	bF = 1
	ap = i + v<<(uint(bF)%32)
	bG = (o-v)<<(uint(bF)%32) + 2
	if bG != 0 {
		goto aC
	}
aD:
	if 6 < o {
		goto g
	}
	bH = 1
	bI = 7 - o
	if bI <= bH {
		goto aE
	}
	bJ = bI
aF:
	bK = bJ << 1
	if bK == 0 {
		goto g
	}
	base.MemoryFill(m, ap, int32(0), bK)
g:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	e = 8
	cT = bL<<(uint(e)%32) | int32(uint32(bL)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cT)
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	cU = bM<<(uint(e)%32) | int32(uint32(bM)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cU)
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	cV = bN<<(uint(e)%32) | int32(uint32(bN)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cV)
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	cW = bO<<(uint(e)%32) | int32(uint32(bO)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cW)
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	cX = bP<<(uint(e)%32) | int32(uint32(bP)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(cX)
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	cY = bQ<<(uint(e)%32) | int32(uint32(bQ)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(cY)
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	cZ = bR<<(uint(e)%32) | int32(uint32(bR)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cZ)
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	c0 = bS<<(uint(e)%32) | int32(uint32(bS)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(c0)
	if ao == 0 {
		goto ag
	}
	n = 1
	goto b
c:
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<1))) = uint16(K)
	al = k + L
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if am == 0 {
		goto aG
	}
	an = 0
	if h == 7 {
		b = an
		goto a
	}
	if am == 58 {
		goto aB
	}
	if base.B2i32(l < 0)&base.B2i32(uint32(h) <= 5)|base.B2i32(am != 46) != 0 {
		b = an
		goto a
	}
	bD = 1
	bE = h + bD
	cS = 0
	*(*uint16)(unsafe.Add(a, uint32(i|bE&7<<(uint(bD)%32)))) = uint16(cS)
	o = bE
	p = k
	v = l
	ao = an
	goto f
j:
	bs = 4
	bt = br + aj<<(uint(bs)%32)
	bu = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	bv = bu - 48
	if 10 <= uint32(bv) {
		goto aH
	}
	bx = bv
aI:
	by = bt<<(uint(bs)%32) + bx
	bz = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	bA = bz - 48
	if 10 <= uint32(bA) {
		goto aJ
	}
	bC = bA
aK:
	K = by<<4 + bC
	L = 4
	goto c
aL:
	br = bn - 87
	goto j
F:
	bi = base.I32_extend8_s(ai)
	bj = bi - 48
	if 10 <= uint32(bj) {
		goto aM
	}
	aj = bj
aN:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	bm = bl - 48
	if uint32(bm) < 10 {
		br = bm
		goto j
	}
	bn = bl | 32
	if uint32(bn-97) <= 5 {
		goto aL
	}
	K = aj
	L = 1
	goto c
aM:
	bk = bi | 32
	if 5 < uint32(bk-97) {
		goto H
	}
	aj = bk - 87
	goto aN
G:
	o = h
	p = bp
	v = h
	ao = ak
	goto f
aO:
	K = by
	L = 3
	goto c
aP:
	K = bt
	L = 2
	goto c
aH:
	bw = bu | 32
	if 5 < uint32(bw-97) {
		goto aP
	}
	bx = bw - 87
	goto aI
aJ:
	bB = bz | 32
	if 5 < uint32(bB-97) {
		goto aO
	}
	bC = bB - 87
	goto aK
aG:
	if base.B2i32(h == 7)|base.B2i32(0 <= l) != 0 {
		o = h
		p = k
		v = l
		ao = 1
		goto f
	}
	n = 0
	goto b
aC:
	base.MemoryCopy(m, ap-o<<1+14, ap, bG)
	goto aD
aE:
	bJ = bH
	goto aF
ah:
	b1 = aq
	b2 = 1
	goto am
ai:
	ar = N + bZ*w
	goto aj
ak:
	b0 = 3
	goto al
an:
	b9 = as
	ca = 1
	goto as
ao:
	at = P + b7*x
	goto ap
aq:
	b8 = 3
	goto ar
at:
	ch = au
	ci = 1
	goto ay
au:
	av = R + cf*y
	goto av
aw:
	cg = 3
	goto ax
az:
	if ck == 48 {
		b = g
		goto a
	}
	db = int32(*(*int8)(unsafe.Add(a, uint32(S)+3)))
	cm = 48
	T = db - cm
	z = 10
	cn = aw*z + cl - cm
	dc = base.B2i32(uint32(T) < uint32(z))
	if uint32(T) < uint32(z) {
		goto aQ
	}
	ax = cn
aR:
	if 255 < uint32(ax) {
		b = g
		goto a
	}
	if uint32(T) < uint32(z) {
		goto aS
	}
	co = 2
aT:
	cp = co
	cq = ax
	goto aA
aQ:
	ax = T + cn*z
	goto aR
aS:
	co = 3
	goto aT
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
y:
	q = 16
	goto z
A:
	base.MemoryCopy(m, cr, d, q)
	goto B
}
func Fn3140(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, o, p, E, d, F, q, r, G, s, e, t, H, I, u, v int32
	var w, x, f, g, h, i, J, K, L, N, y, z, O, j, P, c int32
	var A, n, Q, B, C, R, S, k, D, T int32
	l = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto g
	}
	d = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if F != 6 {
		goto h
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	if s != 0 {
		e = s
		goto e
	}
	u = 0
i:
	if o == 1 {
		goto f
	}
	v = l0 - -64
	w = 9
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if x == w {
		goto j
	}
	if x == 1 {
		goto f
	}
	f = w
	g = v
	h = 2
	i = 15
b:
	m.StepsLeft = a - 1
	Fn691(m, f, h, 0, i, g)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn3102(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = 0
	A = u + 16
	m.StepsLeft = a - 1
	n = Fn3207(m, A, c, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if n == 0 {
		k = c
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(n)))
	if B == 0 {
		k = c
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(B)+36))
	if C == 0 {
		k = c
		goto d
	}
	m.StepsLeft = a - 1
	R = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, A, 8, j)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = R
d:
	if k != 0 {
		goto k
	}
	D = 2
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = D
	m.StepsLeft = a - 1
	Fn3103(m, j)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	y = *(*int32)(unsafe.Add(b, _consts[18]))
	if y != 0 {
		j = y
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn3215(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[18])) = z
	j = z
	goto c
j:
	K = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	L = Fn101(m, v, 8422293, K)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = L
	goto c
g:
	p = 1
	m.StepsLeft = a - 1
	Fn690(m, p, 2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		f = p
		g = l
		h = l
		i = l
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	t = 16
	H = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	I = Fn24553(m, e+t)
	b = m.M
	a = m.StepsLeft
	if H == I {
		u = e
		goto i
	}
	f = 9
	g = d
	h = 1
	i = t
	goto b
h:
	q = 1
	m.StepsLeft = a - 1
	r = Fn708(m, d, q)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if r != 0 {
		e = r
		goto e
	}
	f = 9
	g = d
	h = q
	i = 16
	goto b
k:
	D = 3
	goto l
}
func Fn3153(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, k, z, l, n, A, B, d, C, D, E, F, o, p int32
	var q, r, e, s, G, t, u, H, I, f, g, h, i, J, K, v int32
	var L, N, O, j, P, Q, R, w int32
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto f
	}
	n = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 9 {
		goto g
	}
h:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if p != 0 {
		goto i
	}
	q = 9
j:
	if p != 0 {
		goto k
	}
	r = 14
l:
	f = o
	g = q
	h = n
	i = r
c:
	m.StepsLeft = b - 1
	Fn691(m, g, f, 0, i, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	if v <= 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3102(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	j = Fn3179(m, s, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3105(m, s)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if j == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if R&64 != 0 {
		goto o
	}
	w = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto b
q:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = K
	goto d
f:
	k = 2
	m.StepsLeft = b - 1
	Fn690(m, k, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		l = 0
		f = l
		g = 1
		h = 0
		i = l
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	e = l0 - -64
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto r
	}
	u = 2
	m.StepsLeft = b - 1
	H = Fn715(m, e, c+12, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto q
	}
	f = u
	g = 9
	h = e
	i = 0
	goto c
g:
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == E {
		goto e
	}
	m.StepsLeft = b - 1
	Fn697(m, 1, 8734676, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
i:
	q = o
	goto j
k:
	r = 0
	goto l
r:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	v = t
	goto d
m:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8973360, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	w = 6
	goto p
}
func Fn3175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, R, c, h, u, f, S, v, w, x, y, z, g, l, A, n int32
	var o, p, B, q, i, T, C, U, V, D, W, E, X, d, Y, Z int32
	var aa, ab, F, G, r, H, j, I, J, ac, ad, e, K, L, s, N int32
	var k, O, P, ae, af, ag int32
	var Q int64
	t = 0
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	if l1 != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	z = 4096
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = y | z
	l = c + 16
	n = l0 + 24
	p = c + 8
	q = t
	g = l
	A = n
	o = p
	B = q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	if i == 0 {
		E = B
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == T {
		goto k
	}
	C = 0
l:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	D = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, i, g, o, C, l3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if D != 2 {
		E = D
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	l = o
	n = i + 24
	p = g
	q = 2
	g = l
	A = n
	o = p
	B = q
	goto j
h:
	h = c + 16
	u = 0
	m.StepsLeft = b - 1
	f = Fn1397(m, l0, l1, l2, u, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f != v {
		goto m
	}
n:
	goto i
a:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if w != 0 {
		goto o
	}
	x = h
p:
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	goto n
o:
	x = w
	goto p
q:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = X&-4097 | y&z
	switch E {
	case 0:
		goto r
	case 1:
		goto b
	case 2:
		goto d
	default:
	}
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.G0 = c + 32
	m.StepsLeft = b
	return ag
c:
	goto q
k:
	C = c + 28
	goto l
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K != 0 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if N == 0 {
		k = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	k = s
f:
	if k == 0 {
		goto t
	}
	P = k
u:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ae
v:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn1400(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = -1
	goto b
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	aa = Fn3183(m, l0, Y, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa < 0 {
		goto w
	}
x:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 0 {
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H == 0 {
		j = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = r
	j = r
g:
	if j == 0 {
		goto z
	}
	J = j
A:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ac
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn1400(m, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = -1
	goto x
y:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	j = G
	goto g
z:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I == 0 {
		goto B
	}
	J = I
	goto A
s:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	k = L
	goto f
t:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O == 0 {
		goto v
	}
	P = O
	goto u
}
func Fn3196(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, h, d, B, C, r, D, E, F, G, c, s, H, I, J, K int32
	var l, L, n, e, N, t, u, v, o, O, w, x, i, j, p, q int32
	var P, Q, R, S, f, g, T, U, V, W, y, z, A int32
	_, _, _ = P, R, V
	k = 0
	h = m.G0
	d = h + -8192
	m.G0 = d
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if C != 0 {
		goto b
	}
	r = 0
	m.StepsLeft = a - 1
	D = Fn3181(m, l0, 9, r, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	G = m.G0
	c = G - 16
	m.G0 = c
	s = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(b, uint32(c))) = F
	m.StepsLeft = a - 1
	H = Fn3181(m, l0, 9, 1, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto e
	}
	l = k
f:
	m.G0 = c + 16
	if l == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[20])))
	n = L
	e = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, _consts[21]))
	if N != 0 {
		p = n
		q = e
		goto c
	}
	t = 2147483647
	u = n - e
	if uint32(t) <= uint32(u) {
		goto h
	}
	v = u
i:
	m.StepsLeft = a - 1
	o = Fn1327(m, e+l, v)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = 0
	if w < o {
		goto j
	}
	x = w
k:
	i = e + x
	j = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[20])))
	if o <= 0 {
		p = j
		q = i
		goto c
	}
	if uint32(i) < uint32(j) {
		n = j
		e = i
		goto g
	}
	p = j
	q = i
c:
	m.StepsLeft = a - 1
	P = Fn3191(m, l0, p, 1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn3181(m, l0, 9, 2, 0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	A = q
l:
	m.G0 = d - -8192
	m.StepsLeft = a
	return A
b:
	f = k
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn3178(m, l0, d, 8192)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if g <= 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(b, _consts[21]))
	if U != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	V = Fn1327(m, d, g)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		f = g + f
		goto m
	}
a:
	m.StepsLeft = a
	return 0
e:
	if d != 0 {
		goto n
	}
o:
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = K
	goto f
n:
	J = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[20]))) = J
	goto o
h:
	v = t
	goto i
j:
	x = o
	goto k
p:
	if f != 0 {
		goto q
	}
	y = g
r:
	if g < 0 {
		goto s
	}
	z = f
t:
	A = z
	goto l
d:
	goto p
q:
	y = f
	goto r
s:
	z = y
	goto t
}
func Fn3432(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, v, j, w, x, y, z, e, c, f, A, k, B, l int32
	var C, D, E, g, F, n, G, o, H, I, J, K, p, L, q, r int32
	var N, s, O, t, u, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if i != w {
		goto f
	}
	if uint32(i) < 4 {
		goto g
	}
	m.StepsLeft = b - 1
	x = Fn4762(m, h, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = z
	c = x
b:
	f = l0 + e
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if A == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4699(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if F == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4699(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if J != 0 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if N != 1 {
		t = r
		goto e
	}
	u = r
k:
	m.StepsLeft = b - 1
	P = Fn3346(m, l0, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return P
f:
	e = d
	c = 0
	goto b
g:
	e = d
	c = 1
	goto b
a:
	m.StepsLeft = b
	return 0
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return t
l:
	if c == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if O == 1 {
		u = s
		goto k
	}
	t = s
	goto e
i:
	if p == 34 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto n
	}
	q = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = q
	m.StepsLeft = b
	return l1 + 28
n:
	q = 3
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3434(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, v, w, d, k, f, l, x, y, z, A, c, g, h int32
	var B, n, C, o, D, E, F, G, p, H, q, r, I, s, J, t int32
	var u, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3323(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 57623504
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + f
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if k != x {
		goto g
	}
	if uint32(k) < 4 {
		goto h
	}
	m.StepsLeft = b - 1
	y = Fn4762(m, d, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = y
	g = A
c:
	h = l0 + g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if B == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4699(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if F != 0 {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto j
	}
	if c != 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if I != 1 {
		t = r
		goto e
	}
	u = r
l:
	m.StepsLeft = b - 1
	K = Fn3346(m, l0, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
f:
	if j != 10 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	d = v + 8
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	c = 0
	g = f
	goto c
h:
	c = 1
	g = f
	goto c
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
e:
	m.StepsLeft = b
	return t
m:
	if c == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if J == 1 {
		u = s
		goto l
	}
	t = s
	goto e
j:
	if p == 34 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto o
	}
	q = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = q
	m.StepsLeft = b
	return l1 + 28
o:
	q = 3
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3438(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, v, j, w, x, y, z, e, c, f, A, k, B, l int32
	var C, D, E, g, F, n, G, o, H, I, J, K, p, L, q, r int32
	var N, s, O, t, u, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if i != w {
		goto f
	}
	if uint32(i) < 4 {
		goto g
	}
	m.StepsLeft = b - 1
	x = Fn4762(m, h, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = z
	c = x ^ 1
b:
	f = l0 + e
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if A == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4699(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if F == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4699(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if J != 0 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if N != 1 {
		t = r
		goto e
	}
	u = r
k:
	m.StepsLeft = b - 1
	P = Fn3346(m, l0, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return P
f:
	e = d
	c = 1
	goto b
g:
	e = d
	c = 0
	goto b
a:
	m.StepsLeft = b
	return 0
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return t
l:
	if c == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if O == 1 {
		u = s
		goto k
	}
	t = s
	goto e
i:
	if p == 34 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto n
	}
	q = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = q
	m.StepsLeft = b
	return l1 + 28
n:
	q = 3
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, v, w, d, k, f, l, x, y, z, A, c, g, h int32
	var B, n, C, o, D, E, F, G, p, H, q, r, I, s, J, t int32
	var u, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3323(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 57623504
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + f
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if k != x {
		goto g
	}
	if uint32(k) < 4 {
		goto h
	}
	m.StepsLeft = b - 1
	y = Fn4762(m, d, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = y ^ 1
	g = A
c:
	h = l0 + g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if B == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4699(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if F != 0 {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto j
	}
	if c != 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if I != 1 {
		t = r
		goto e
	}
	u = r
l:
	m.StepsLeft = b - 1
	K = Fn3346(m, l0, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
f:
	if j != 10 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	d = v + 8
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	c = 1
	g = f
	goto c
h:
	c = 0
	g = f
	goto c
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
e:
	m.StepsLeft = b
	return t
m:
	if c == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if J == 1 {
		u = s
		goto l
	}
	t = s
	goto e
j:
	if p == 34 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto o
	}
	q = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = q
	m.StepsLeft = b
	return l1 + 28
o:
	q = 3
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, t, d, e, u, v, w, f, x, g, y, z, A int32
	var B, h, C, i, D, E, F, G, j, H, k, l, I, n, J, o int32
	var p, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto e
	}
	c = l2
f:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == 0 {
		goto g
	}
	d = l3
h:
	m.StepsLeft = b - 1
	e = Fn4756(m, c, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if v&6 == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if w == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	g = x - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4699(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if A&6 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if B == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	i = C - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4699(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if F != 0 {
		goto i
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto j
	}
	if e < 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn3346(m, l0, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b - 1
	Fn3317(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 57623504
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn3316(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 57623504
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
d:
	m.StepsLeft = b
	return o
m:
	if 0 <= e {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if J == 1 {
		p = n
		goto l
	}
	o = n
	goto d
j:
	if j == 34 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e < 0 {
		goto o
	}
	k = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = k
	m.StepsLeft = b
	return l1 + 28
o:
	k = 3
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, t, d, e, u, v, w, f, x, g, y, z, A int32
	var B, h, C, i, D, E, F, G, j, H, k, l, I, n, J, o int32
	var p, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto e
	}
	c = l2
f:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == 0 {
		goto g
	}
	d = l3
h:
	m.StepsLeft = b - 1
	e = Fn4756(m, c, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if v&6 == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if w == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	g = x - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4699(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if A&6 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if B == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	i = C - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4699(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	if F != 0 {
		goto i
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto j
	}
	if e <= 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn3346(m, l0, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b - 1
	Fn3317(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 57623504
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn3316(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 57623504
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
d:
	m.StepsLeft = b
	return o
m:
	if 0 < e {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if J == 1 {
		p = n
		goto l
	}
	o = n
	goto d
j:
	if j == 34 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e <= 0 {
		goto o
	}
	k = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = k
	m.StepsLeft = b
	return l1 + 28
o:
	k = 3
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3507(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, v, c, w, x, g, d, y, z, i, A, B, C, j, D, E int32
	var F, G, p, H, k, I, f, q, r, s, h, l, t, J, n, K int32
	var e, L, u, N, O, P, Q int32
	o = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	g = l0 + x
	d = l0 + w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if y == o {
		f = d
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z == 10 {
		goto d
	}
	k = d
e:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	f = k
b:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	h = q
	l = s
	t = r
f:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + J
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	if l&65280 != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	u = L - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if O&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4683(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return Q + 28
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if A != 0 {
		goto j
	}
	p = i + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if H == 0 {
		f = p
		goto b
	}
	k = p
	goto e
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	j = Fn3326(m, d, g, 2, int32(uint32(C)>>31), c+12)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(j)+4))
		F = *(*int32)(unsafe.Add(a, uint32(j)+8))
		G = *(*int32)(unsafe.Add(a, uint32(j)))
		h = G
		l = F
		t = E
		goto f
	}
c:
	m.StepsLeft = b
	return 0
g:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
	goto h
i:
	m.StepsLeft = b - 1
	Fn4699(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3557(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, y, j, k, l, z, A, f, n, B, g, C, D, E, c, o int32
	var F, G, d, H, I, J, p, K, L, q, r, s, t, N, h, u int32
	var O, e, P, v, w, x, Q int32
	var R int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + j
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if l != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3323(m, j, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	f = 57623504
	n = A
g:
	if n&255 == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	g = Fn4722(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 0 {
		c = g
		o = g
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if D&6 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = E
	x = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = x
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q + 56
c:
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	m.StepsLeft = b - 1
	d = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, o, y, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	q = 0
	if base.B2i32(L == q)|base.B2i32(d == q) != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r&65280 == 0 {
		e = d
		goto e
	}
	if r&255 == 10 {
		goto j
	}
	h = d
k:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
	e = h
e:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+v))) = R
	w = v
	x = P
	goto i
f:
	f = k
	n = l
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	o = B
	goto c
j:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = s + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if N == 0 {
		e = t
		goto e
	}
	h = t
	goto k
}
func Fn3655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, j, q, r, e, s, k, l, t, u, v, d, w, x, y int32
	var z, n, c, A, g, B, C, h, o, D int32
	var p float64
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i != 4 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if s&1 == 0 {
		goto g
	}
	l = e - 1
	if l < e {
		n = l
		goto c
	}
	p = float64(-2.147483649e+09)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	if l1 == 0 {
		c = l0
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if t&32 != 0 {
		c = l0
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn4406(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	c = l0
a:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if A == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	h = l3 + C
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if o&65280 == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
d:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	c = l0
	goto a
e:
	if l1 != 0 {
		goto i
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if x&1 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4775(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = d
	goto a
f:
	if i != 10 {
		d = l0
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = f + 8
	q = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if q == 0 {
		d = j
		goto e
	}
	m.StepsLeft = b - 1
	Fn4405(m, f, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = j
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	k = e + 1
	if e <= k {
		n = k
		goto c
	}
	p = float64(2.147483648e+09)
	goto h
i:
	m.StepsLeft = b - 1
	Fn4407(m, l1, d, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = d
	goto a
j:
	m.StepsLeft = b - 1
	Fn4773(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = d
	goto a
}
func Fn3659(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, o, c, p, q, j, k, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, d, E, F, G, l, H, I, e int32
	var f, J, n float64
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
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch p - 3 {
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
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = D
o:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E != 0 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if G != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	H = Fn3346(m, l0, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	e = H
c:
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b
	return l1 + 28
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if o == 1 {
		l = i
		goto q
	}
	e = i
	goto c
a:
	d = l1 + 28
	goto o
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C != 0 {
		goto a
	}
	goto b
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if B == 0 {
		goto b
	}
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	c = z + 8
	goto g
m:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y != 0 {
		goto a
	}
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if u == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn4740(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if v != 0 {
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if r != 48 {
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
	Fn4716(m, 18)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		J = *(*float64)(unsafe.Add(a, uint32(c)))
		n = J
		goto s
	}
d:
	m.StepsLeft = b
	return 0
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F
}
func Fn3662(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, o, c, p, q, j, k, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, d, E, F, G, l, H, I, e int32
	var f, J, n float64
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
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch p - 3 {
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
	d = l1 + 28
o:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E != 0 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if G != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	H = Fn3346(m, l0, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	e = H
c:
	m.StepsLeft = b
	return e
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if o == 1 {
		l = i
		goto q
	}
	e = i
	goto c
f:
	m.StepsLeft = b
	return l1 + 28
a:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = D
	goto o
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C != 0 {
		goto a
	}
	goto b
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if B == 0 {
		goto b
	}
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	c = z + 8
	goto g
m:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y != 0 {
		goto a
	}
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if u == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn4740(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if v != 0 {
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if r != 48 {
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
	Fn4716(m, 18)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		J = *(*float64)(unsafe.Add(a, uint32(c)))
		n = J
		goto s
	}
d:
	m.StepsLeft = b
	return 0
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F
}
func Fn3678(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, e, h, o, b, p, q, r, i, s, t, u, v, w, g, x int32
	var y, j, z, A, f, B, C, D, k, E, F, l, G, d int32
	var H, I, J, K int64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + n
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = h + o
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = r<<1 + 6
	if int32(uint32(q)>>(uint(i)%32))&3 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B == 10 {
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	d = l1
a:
	m.StepsLeft = c
	return d + 28
c:
	H = *(*int64)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if t == 10 {
		d = l1
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if int32(uint32(w)>>(uint(i)%32))&2 != 0 {
		d = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	g = Fn5008(m)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	I = *(*int64)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	m.StepsLeft = c - 1
	Fn4517(m, 8, 8736560, j)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = A
		goto a
	}
b:
	m.StepsLeft = c
	return 0
d:
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	k = D - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if k == 0 {
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if F == 0 {
		d = l1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	d = l1
	goto a
e:
	m.StepsLeft = c - 1
	Fn5028(m, f)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = l1
	goto a
}
func Fn3728(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, j, s, e, t, u, v, k, d, w, x, g, y, z, l int32
	var n, A, h, o, B, f, C, p, D, E, q, i int32
	var F, G int64
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + r
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = j + s
	t = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(u)>>(uint(v<<1+6)%32))&3 != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		goto f
	}
	if g&65280 == 0 {
		f = b
		goto a
	}
	if g&255 == 10 {
		goto g
	}
	h = b
h:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	f = h
a:
	G = *(*int64)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(e))) = G
	i = l1
b:
	m.StepsLeft = c
	return i + 28
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	i = l1
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	q = E
	goto c
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if k == 10 {
		goto i
	}
	if k == 0 {
		goto j
	}
k:
	m.StepsLeft = c - 1
	d = Fn5008(m)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	q = d
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto k
d:
	m.StepsLeft = c
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	Fn3317(m, l0)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = z
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = l + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if A == 0 {
		f = n
		goto a
	}
	h = n
	goto h
}
func Fn3736(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, Z, aa, B, C, D, e, n, E, ab, F, o, G, h, i, ac int32
	var H, ad, ae, I, p, J, q, r, K, f, s, L, af, N, t, O int32
	var j, k, ag, P, ah, ai, Q, u, R, v, w, aj, ak, S, g, al int32
	var x, am, an, T, ao, ap, aq, d, l, ar, U, as, at, V, W, X int32
	var y, au, z, av, aw, c, Y, ax int32
	A = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = *(*int32)(unsafe.Add(a, uint32(Z+aa)))
	if B == A {
		goto j
	}
	d = B
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+44))
	U = l + ar + 3
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if as != 1 {
		goto l
	}
	X = U
m:
	y = X << 4
	au = *(*int32)(unsafe.Add(a, _consts[24]))
	z = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(au-z) < uint32(y) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = z + y
	c = z
	Y = A
o:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.StepsLeft = b
	return l1 + 28
j:
	C = *(*int32)(unsafe.Add(a, _consts[26]))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(D)+16))
	n = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(C)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n+(E|ab)<<2)))
	if F == -1 {
		goto b
	}
	o = F + n
	G = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if G == e {
		q = o
		goto c
	}
	h = o
	i = G
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(ac != E) != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H != ad {
		goto d
	}
	m.StepsLeft = b - 1
	ae = Fn24540(m, i+16, e+16, H)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		q = h
		goto c
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if I == -1 {
		goto b
	}
	p = I + n
	J = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if J != e {
		h = p
		i = J
		goto p
	}
	q = p
c:
	r = q
q:
	if r != 0 {
		S = r
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[26]))
	f = *(*int32)(unsafe.Add(a, uint32(D)+32))
	s = *(*int32)(unsafe.Add(a, uint32(K)+16))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = *(*int32)(unsafe.Add(a, uint32(s+(L|af)<<2)))
	if N == -1 {
		goto f
	}
	t = N + s
	O = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if O == f {
		v = t
		goto g
	}
	j = t
	k = O
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(ag != L) != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P != ah {
		goto h
	}
	m.StepsLeft = b - 1
	ai = Fn24540(m, k+16, f+16, P)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		v = j
		goto g
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Q == -1 {
		goto f
	}
	u = Q + s
	R = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if R != f {
		j = u
		k = R
		goto r
	}
	v = u
g:
	w = v
s:
	if w != 0 {
		S = w
		goto e
	}
	m.StepsLeft = b - 1
	aj = Fn3706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b
	return aj
e:
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if al != 2 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if x&1 != 0 {
		goto t
	}
	T = x
u:
	if T != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3335(m, g)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(ap+aq))) = g
	d = g
	goto k
b:
	r = 0
	goto q
f:
	w = 0
	goto s
a:
	m.StepsLeft = b
	return 0
t:
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	an = *(*int32)(unsafe.Add(a, uint32(am+x)))
	T = an
	goto u
l:
	at = *(*int32)(unsafe.Add(a, uint32(d)+60))
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(V) < uint32(l) {
		goto v
	}
	W = l
w:
	X = at + U - W
	goto m
v:
	W = V
	goto w
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	av = Fn3278(m, y)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = av
	Y = 262144
	goto o
}
func Fn4047(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, g, j, s, t, c, k, u, d, l, n, f, o, v, p, w int32
	var x, y, z, q, A, e, B, C, h, D, r, E, F int32
	var G int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if j != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3323(m, i, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 57623504
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = k + u
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l - 1
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(o) <= uint32(n) {
		goto f
	}
	p = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(f)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+p*20)+11)))
	if x&2 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3312(m, f, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if z != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	e = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F + 28
e:
	if j != 10 {
		c = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	c = s + 8
	goto b
a:
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if r&65280 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	goto d
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if v&64 == 0 {
		goto c
	}
	p = o
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
	goto i
}
func Fn4087(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, c, l, n, o, u, v, e, p, f, w, g, x, y, z int32
	var h, d, A, B, i, C, D, E, F, j, G, q, r, H, I, J int32
	var K, s, L, N int32
	k = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == k {
		goto e
	}
	e = n
	p = o
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&255 == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	g = Fn4722(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g != 0 {
		h = g
		d = g
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if y&6 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = 0
b:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return N + 28
e:
	m.StepsLeft = b - 1
	Fn3323(m, l, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		v = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
		e = 57623504
		p = v
		goto f
	}
a:
	m.StepsLeft = b
	return 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	m.StepsLeft = b - 1
	i = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, 2, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4082(m, f, h, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	s = K - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	h = w
	d = 0
	goto d
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if D == 15 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto j
	}
	r = 0
k:
	m.StepsLeft = b - 1
	Fn3655(m, i, r, l1, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if E == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 1
	goto c
j:
	G = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if G&33554431 != 0 {
		goto l
	}
	q = 0
m:
	r = q
	goto k
l:
	q = j
	goto m
}
func Fn4128(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, v, w, e, j, x, f, y, c, k, l, z, n, A int32
	var B, C, D, E, F, o, G, d, H, I, p, J, q, r, K, s int32
	var L, t, u, N, O int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + g
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if i == 0 {
		goto d
	}
	e = h
	j = i
e:
	if j&255 == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	f = Fn4722(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		d = 1
		goto g
	}
	c = f
	k = f
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = z & 1
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, k, n, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	o = F - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	d = base.B2i32(C == n)
g:
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if H != 0 {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto j
	}
	if d == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if K != 1 {
		t = r
		goto c
	}
	u = r
l:
	m.StepsLeft = b - 1
	N = Fn3346(m, l0, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return N
d:
	m.StepsLeft = b - 1
	Fn3323(m, g, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
		e = 57623504
		j = w
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	k = x
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I
c:
	m.StepsLeft = b
	return t
m:
	if d != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if L == 1 {
		u = s
		goto l
	}
	t = s
	goto c
j:
	if p == 34 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto o
	}
	q = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = q
	m.StepsLeft = b
	return l1 + 28
o:
	q = 2
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4161(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, r, s, t, u, v, w, x, y, h, z, i, j, k, A int32
	var B, e, l, C, d, f, D, g, E, F, n, o, G, H, I, p int32
	var J int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if q&2 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+56)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+72)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
	if w&16 != 0 {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + y
	J = *(*int64)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = J
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + i
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if k == 0 {
		goto f
	}
	e = j
	l = k
g:
	if l == 10 {
		goto h
	}
	d = e
i:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	if g&65280 != 0 {
		goto j
	}
	n = g
k:
	if n&255 != 4 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+72))
	G = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if o <= G {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = o
b:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b - 1
	r = Fn4154(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return r
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn4517(m, 8, 8736709, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	Fn3323(m, i, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	e = 57623504
	l = B
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	d = C + 8
	goto i
j:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	n = F
	goto k
l:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	goto m
}
func Fn4401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, d, n, o, c, p, e, q, g, h, r, s, t, u, i int32
	var f, j, v, b int32
	if l0&65536 != 0 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
		l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[27])))
		d = l
	} else {
		d = 0
	}
	if l0&131072 != 0 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
		o = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[27])))
		c = o + d*5
	} else {
		c = d
	}
	if uint32(l0) < 262144 {
		b = c
	} else {
		if l0&524288 != 0 {
			p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
			e = c<<1 | base.B2i32(p != 0)
			q = *(*int32)(unsafe.Add(a, _consts[28]))
			if q != -1 {
				g = e + 2
			} else {
				g = e
			}
			if int32(uint32(l0&33554432)>>25) != 0 {
				h = g
			} else {
				h = e
			}
			b = h
		} else {
			if l0&1048576 != 0 {
				r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				b = c<<1 | base.B2i32(uint32(r) < 13)
			} else {
				if l0&262144 != 0 {
					s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
					t = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[27])))
					b = t + c*5
				} else {
					if l0&16777216 != 0 {
						u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
						i = 1
						b = u&i | c<<(uint(i)%32)
					} else {
						if l0&2097152 != 0 {
							f = c * 3
							j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
							if j != 34 {
								if j != 18 {
									b = f
								} else {
									b = f + 1
								}
							} else {
								b = f + 2
							}
						} else {
							if l0&33554432 == 0 {
								b = c
							} else {
								v = *(*int32)(unsafe.Add(a, _consts[28]))
								b = c<<1 | base.B2i32(v != -1)
							}
						}
					}
				}
			}
		}
	}
	return b + l0&65535
}
func Fn4418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, D, E, c, F, G, p, q, H, f, i, I, J, r, K, L int32
	var N, O, P, d, j, g, s, Q, R, S, t, u, h, v, w, x int32
	var T, k, e, U, V, W, X, Y, Z, aa, y, ab, ac, ad, ae, af int32
	var ag, z, ah, A, B, ai, l, n, aj, C, ak int32
	_, _, _ = L, X, ae
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.StepsLeft = b - 1
	c = m.T0[E].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if G == 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
f:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	if H&32 == p {
		goto d
	}
	f = c + 40
	i = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(I) <= uint32(i) {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if J == 0 {
		goto i
	}
	r = f + 4
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K | 2
i:
	f = f + 16
	i = i + 1
	goto h
j:
	L = 57623828
	N = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	d = P
	j = O
	g = o
	s = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Q&4 != 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = S
	u = g
	h = R
	v = d + 24
m:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w != 0 {
		goto n
	}
o:
	d = v
	j = j - 1
	g = u
	s = h
	goto k
d:
	goto j
b:
	*(*int32)(unsafe.Add(a, _consts[29])) = N
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B)+18)))
	if ai&32 == A {
		goto e
	}
	l = c + 40
	n = A
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if uint32(aj) <= uint32(n) {
		goto e
	}
	C = l + 4
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ak & -3
	l = l + 16
	n = n + 1
	goto p
q:
	z = 0
	m.StepsLeft = b - 1
	Fn4523(m, z, 8508211, z)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
l:
	t = g
	u = g + 1
	h = s
	v = d + 16
	goto m
n:
	if w == 10 {
		goto r
	}
	k = d
s:
	if h == 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, h, k, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if ag != 0 {
		goto b
	}
	goto o
r:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if T != 1 {
		goto q
	}
	k = x + 8
	goto s
t:
	m.StepsLeft = b - 1
	e = Fn4719(m, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, e, k, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	y = aa - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
e:
	goto g
}
func Fn4539(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var a, f, c, v, w, x, y, z, A, B, C, d, l, D, g, n int32
	var E, o, h, F, i, p, G, q, j, H, k, r, I, s, t, J int32
	var u int32
	a = l0
	f = l1
	c = 5381
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if 8 <= uint32(f) {
		goto h
	}
	switch f - 1 {
	case 0:
		goto i
	case 1:
		k = a
		r = c
		goto a
	case 2:
		goto j
	case 3:
		i = a
		p = c
		goto b
	case 4:
		goto k
	case 5:
		g = a
		n = c
		goto c
	case 6:
		goto l
	default:
		u = c
	}
m:
	m.StepsLeft = e
	return u | -2147483648
h:
	v = int32(*(*int8)(unsafe.Add(b, uint32(a+7))))
	w = int32(*(*int8)(unsafe.Add(b, uint32(a+6))))
	x = int32(*(*int8)(unsafe.Add(b, uint32(a+5))))
	y = int32(*(*int8)(unsafe.Add(b, uint32(a+4))))
	z = int32(*(*int8)(unsafe.Add(b, uint32(a+3))))
	A = int32(*(*int8)(unsafe.Add(b, uint32(a+2))))
	B = int32(*(*int8)(unsafe.Add(b, uint32(a+1))))
	C = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	d = 33
	l = 8
	a = a + l
	f = f - l
	c = v + (w+(x+(y+(z+(A+(B+(C+c*d)*d)*d)*d)*d)*d)*d)*d
	goto g
d:
	J = int32(*(*int8)(unsafe.Add(b, uint32(t))))
	u = J + s*33
	goto m
a:
	I = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	s = I + r*33
	t = k + 1
	goto d
e:
	H = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	k = j + 1
	r = H + q*33
	goto a
b:
	G = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	q = G + p*33
	j = i + 1
	goto e
f:
	F = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	i = h + 1
	p = F + o*33
	goto b
c:
	E = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	o = E + n*33
	h = g + 1
	goto f
l:
	D = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	g = a + 1
	n = D + c*33
	goto c
i:
	s = c
	t = a
	goto d
j:
	q = c
	j = a
	goto e
k:
	o = c
	h = a
	goto f
}
func Fn4963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, c, e, u, v, w, g, l, x, n, h, f, i, j, y int32
	var z, o, d, A, p, B, C, D, E, F, G, H, I, J, K, q int32
	var r, L, N, O, s, P, Q int32
	_, _ = I, P
	k = 0
	t = m.G0
	c = t - 80
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u = *(*int32)(unsafe.Add(a, _consts[30]))
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, _consts[31]))
	g = k
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = g + w
	if l == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == x {
		goto g
	}
	g = g + 4
	goto e
c:
	h = 0
	f = c
	i = l1 + 12
	j = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == e {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(h) < uint32(D) {
		goto j
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m.StepsLeft = b - 1
	I = Fn822(m, f+8, H+j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
k:
	h = h + 1
	f = f + 24
	i = i + 4
	j = j + 20
	goto h
g:
	n = g >> 2
	goto c
f:
	n = -1
	goto c
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return z
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	if e == 1 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(r)
	if r == 1 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	s = O
m:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	if uint32(e) < 3 {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn4908(m, c+48)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = K
	goto d
i:
	y = *(*int32)(unsafe.Add(a, _consts[32]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+64))
	o = 0
	m.StepsLeft = b - 1
	d = Fn4885(m, l0, (e-52)&255, o, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	if e == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(p)
	if p != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	B = Fn4832(m, c|8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		q = B
		goto d
	}
a:
	m.StepsLeft = b
	return 0
j:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4868(m, f, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	L = Fn4832(m, c+32)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = L
	goto m
}
func Fn5054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, c, e, g, A, B, C, o, D, p, E, q, r, h, F int32
	var G, i, H, k, j, l, n, f, s, I, J, K, L, t, N, O int32
	var P, Q, u, R, S, T, U, V, v, W, w int32
	var x, y int64
	_ = T
	z = m.G0
	d = z - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, _consts[33]))
	if l0 != 0 {
		goto g
	}
	k = 0
	j = 0
h:
	if uint32(l1) <= uint32(j) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+148))
	n = *(*int32)(unsafe.Add(a, uint32(c)+140))
	f = l1 - j
	if base.B2i32(uint32(n) <= uint32(l))&base.B2i32(uint32(f) <= uint32(l-n)) == 0 {
		goto i
	}
j:
	x = *(*int64)(unsafe.Add(a, uint32(c)+240))
	if x == 0 {
		goto b
	}
	y = x - 1
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = y
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn4990(m, c, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		goto e
	}
b:
	if k != 0 {
		goto k
	}
f:
	m.StepsLeft = b - 1
	u = Fn5039(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	S = *(*int32)(unsafe.Add(a, uint32(c)+228))
	m.StepsLeft = b - 1
	T = Fn4603(m, S, int32(uint32(u)>>3), d+16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = V + (l1 - j)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	w = u
l:
	m.G0 = d + 32
	m.StepsLeft = b
	return w
e:
	w = 0
	goto l
m:
	m.StepsLeft = b - 1
	Fn4991(m, c, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)+228))
	g = int32(uint32(l0) >> 3)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A&4 != 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = p + (E|g)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto c
	}
	h = r + p
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if g == F {
		goto p
	}
q:
	q = h + 12
	goto o
r:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	k = i
	j = H
	goto h
d:
	goto r
c:
	i = 0
	goto d
n:
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(B) <= uint32(g) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = C + g<<4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if D != 0 {
		i = o
		goto d
	}
	goto c
p:
	G = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if G == 0 {
		i = h
		goto d
	}
	goto q
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if base.B2i32(s&1 == 0)&base.B2i32(uint32(I-n) < uint32(f)) != 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	if J != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b - 1
	Fn4989(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	t = L
t:
	if t != 0 {
		goto e
	}
	goto j
s:
	t = s
	goto t
a:
	m.StepsLeft = b
	return 0
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)+228))
	m.StepsLeft = b - 1
	Fn4611(m, P, k)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d, l, n, o, h, p, f, q, i, r, s, j, t int32
	var k, u, g int32
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto c
	}
	if l1 == 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
d:
	g = -1
b:
	return g
c:
	b = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	c = b & 255
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 <= b {
		goto e
	}
	if d < 2 {
		goto a
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if -65 < l {
		goto a
	}
	if uint32(b) <= 4294967263 {
		goto f
	}
	if d == 2 {
		goto a
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	if -65 < o {
		goto a
	}
	if uint32(b) <= 4294967279 {
		goto g
	}
	if uint32(d) < 4 {
		goto a
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	if -65 < r {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	j = c<<18&1835008 | s&63<<12
	if uint32(j-1114112) < 4293918720 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	k = 63
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	return t&k | u&k<<6 | j
e:
	if d <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return c
f:
	if uint32(b) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	return c<<6&1984 | n&63
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	h = c << 12 & 61440
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	f = h | p&63<<6
	if uint32(f) < 2048 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	i = f | q&63
	if uint32(f) < 55296 {
		g = i
		goto b
	}
	if uint32(h) < 57344 {
		goto a
	}
	g = i
	goto b
}
func Fn5118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, f, g, s, h, o, i, t, c, u, v, w, x, y, j, p int32
	var e, q, z, k, A, r, B, l, d, C int32
	n = 0
	if l1 <= 255 {
		goto f
	}
	if base.B2i32(uint32(l1) < 55296)|base.B2i32(uint32(l1-57344) < 8190)|base.B2i32(uint32(l1-65536) <= 1048575) != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
g:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a
	return base.B2i32(l1 == C)
a:
	m.StepsLeft = a
	return d
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(f-100) < 37 {
		goto d
	}
	switch f - 1 {
	case 0, 3, 4:
		d = -1
		goto a
	case 1:
		goto g
	case 2:
		goto h
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto d
	default:
		l = n
	}
e:
	d = l
	goto a
f:
	if 31 < l1 {
		goto b
	}
	if base.B2i32(int32(1)<<(uint(l1)%32)&9728 == 0)|base.B2i32(13 < uint32(l1)) != 0 {
		d = -1
		goto a
	}
	goto b
d:
	k = 0
	A = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	r = Fn5149(m, f, l1, k, k, A)
	b = m.M
	a = m.StepsLeft
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B == k {
		l = r
		goto e
	}
	l = base.B2i32(r == 0)
	goto e
h:
	g = 0
	s = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if s <= g {
		d = g
		goto a
	}
	h = g
	o = 0
	i = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(b, uint32(t+i)))
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+4))
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	y = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	j = Fn5149(m, v, l1, w, x, y)
	b = m.M
	a = m.StepsLeft
	switch u {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if j == 0 {
		e = 1
		goto c
	}
	m.StepsLeft = a
	return 0
l:
	d = e
	goto a
c:
	q = o + 1
	z = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if q < z {
		h = e
		o = q
		i = i + 4
		goto i
	}
	goto l
j:
	if j != 0 {
		goto m
	}
	p = h
n:
	e = p
	goto c
k:
	if j == 0 {
		e = h
		goto c
	}
	m.StepsLeft = a
	return 0
m:
	p = 1
	goto n
}
func Fn5142(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, f, g, k, x, l, y, h, n, o, i, z, A, p, B int32
	var C, q, D, j, E, r, s, t, c, F, G, e, H, I, u, v int32
	w = m.G0
	d = w - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k == 94 {
		goto d
	}
	h = k
	n = g
e:
	if h == 93 {
		goto a
	}
	o = h
	i = n
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z != 0 {
		goto a
	}
	if o != 45 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = i + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(A) <= uint32(p-B) {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if C != 91 {
		goto c
	}
	q = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + q
	m.StepsLeft = b - 1
	Fn5142(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if E == 93 {
		goto g
	}
	r = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 8764809
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	c = 0
	m.StepsLeft = b - 1
	F = Fn5544(m, c, c, c, c, c, 14, r, 3, c, t, s, c, j-s, 9047893, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if 0 <= F {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	e = 0
	m.StepsLeft = b - 1
	Fn5534(m, e, e, e, 14, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = base.B2i32(f == 0)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 1
	m.StepsLeft = b - 1
	Fn5144(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
		h = y
		n = l
		goto e
	}
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn5144(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if v != 93 {
		o = v
		i = u
		goto f
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + 1
	goto a
}
func Fn5194(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, T, n, U, t, B, u, v, V, W, C, X, D, E, F, G int32
	var o, Y, Z, H, c, e, w, aa, ab, ac, ad, ae, g, af, ag, p int32
	var ah, ai, aj, ak, I, f, d, J, x, K, L, h, q, al, am, N int32
	var i, an, j, r, y, O, z, s, A, P, Q, R, S, ao, k int32
	l = 0
	T = m.G0
	n = T - 16
	m.G0 = n
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U != 1 {
		k = l
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = 8811250
	if t != B {
		goto e
	}
f:
	F = 0
g:
	G = F
h:
	if G != 0 {
		k = l
		goto b
	}
	o = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Z = Fn5082(m, Y, 8811250)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		h = o
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if H == 0 {
		h = o
		goto c
	}
	c = H
	e = o
	w = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aa != 0 {
		f = e
		d = w
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ac = Fn5082(m, ab, 8455024)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ae = Fn5082(m, ad, 8440183)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto k
	}
	g = c
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ag = Fn5082(m, af, 8417629)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		f = e
		d = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		f = e
		d = g
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ah != 3 {
		f = e
		d = g
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ai != 0 {
		f = e
		d = g
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+40))
	m.StepsLeft = b - 1
	ak = Fn5082(m, aj, 8695073)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		goto m
	}
	I = 1
n:
	f = I
	d = g
a:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if J != 0 {
		c = J
		e = f
		w = d
		goto i
	}
	x = 0
	if base.B2i32(f == x)|base.B2i32(d == x) != 0 {
		h = x
		goto c
	}
	K = 1
	L = d
o:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = K
	h = L
c:
	if h == 0 {
		k = l
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if q == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if al != 3 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if am != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if N != 0 {
		i = N
		goto p
	}
d:
	i = 9076928
p:
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if an == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	ao = Fn5193(m, i, l1+8)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		k = l
		goto b
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	k = 1
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return k
e:
	if t == 0 {
		goto s
	}
	u = t
	v = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[34]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[34]))))
	D = W - X
	if D != 0 {
		F = D
		goto g
	}
	E = 1
	if C != 0 {
		u = u + E
		v = v + E
		goto t
	}
	goto f
s:
	G = -1
	goto h
j:
	K = 0
	L = c
	goto o
k:
	g = w
	goto l
m:
	I = e
	goto n
q:
	m.StepsLeft = b - 1
	j = Fn24553(m, i)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto u
	}
	r = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(r+i))))
	if base.B2i32(y != 32)&(base.B2i32(y == 11)|base.B2i32(uint32((y-14)&255) < 251)) != 0 {
		z = r
		goto w
	}
	O = r + 1
	if j != O {
		r = O
		goto v
	}
	z = j
w:
	s = j
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(s+(i-1)))))
	if base.B2i32(A != 32)&(base.B2i32(A == 11)|base.B2i32(uint32((A-14)&255) < 251)) != 0 {
		R = z
		S = s
		goto y
	}
	P = s - 1
	if P != 0 {
		s = P
		goto x
	}
	Q = z
z:
	R = Q
	S = 0
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto r
u:
	Q = 0
	goto z
}
func Fn5273(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, z, p, G, H, d, i, j, g, q, h, I, J, K, L int32
	var N, f, O, r, A, k, l, B, n, C, s, t, D, u, E, F int32
	var P, e, o, v, w, x, Q, R, S, T int32
	_, _ = K, S
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 2 <= G {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = c
	i = p
	j = y
	g = z
	q = H - p
	h = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto g
	}
	k = d
	l = i
	B = q
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n != 32 {
		goto i
	}
j:
	s = g
	t = j + 1
k:
	D = h + 1
	if D < h {
		goto l
	}
	u = D
m:
	E = 1
	F = l + E
	P = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if P < 2 {
		d = k
		i = F
		j = t
		g = s
		q = B - E
		h = u
		goto f
	}
	e = k
	o = F
	v = t
	w = s
	x = u
b:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	if x < 9 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	if Q&64 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 249 < R-o {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if I&64 != 0 {
		f = d
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 249 < J-i {
		f = d
		goto d
	}
	m.StepsLeft = b - 1
	K = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = N
d:
	O = *(*int32)(unsafe.Add(a, uint32(f)+20))
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = O - r
	if A == 0 {
		e = f
		o = r
		v = j
		w = g
		x = h
		goto b
	}
	k = f
	l = r
	B = A
	goto h
c:
	m.StepsLeft = b
	return
i:
	if n == 10 {
		goto n
	}
	if base.B2i32(n == 11)|base.B2i32(uint32((n-14)&255) < 251) != 0 {
		e = k
		o = l
		v = j
		w = g
		x = h
		goto b
	}
	goto j
n:
	C = 1
	s = g + C
	t = C
	goto k
l:
	u = 2147483647
	goto m
}
func Fn5318(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, G, H, I, y, J, h, K, L, o, N, O, i, P, Q, p int32
	var q, R, S, r, c, T, d, z, U, A, V, W, X, s, t, Y int32
	var Z, j, aa, ab, u, v, ac, ad, w, e, ae, f, B, af, C, ag int32
	var ah, k, D, l, g, E, x, F int32
	n = -1
	if l0 == 0 {
		l = n
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 0 {
		l = n
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		goto a
	}
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	y = Fn5294(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if y < 0 {
		l = n
		goto b
	}
	if y != 0 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L == 0 {
		goto a
	}
	o = 0
	if h == o {
		i = o
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	if N&3 != 0 {
		i = o
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = O
g:
	if uint32(i) <= 2147483646 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	m.StepsLeft = b
	return -1
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = g + E
	if base.B2i32(E < 0)^base.B2i32(x < g) != 0 {
		goto n
	}
	F = x
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F
	m.StepsLeft = b
	return g
b:
	m.StepsLeft = b
	return l
h:
	if k == -1 {
		goto p
	}
	D = 0 - k
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D
	l = k
	goto b
a:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 0
	if s == t {
		j = t
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s)+20)))
	if Y&3 != 0 {
		j = t
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+8))
	j = Z
i:
	if uint32(j) <= 2147483646 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	m.StepsLeft = b
	return -1
c:
	m.StepsLeft = b
	return 0
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = 0
	if p == q {
		r = q
		goto j
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+20)))
	if R&3 != 0 {
		r = q
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	r = S
j:
	m.StepsLeft = b - 1
	c = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, Q, r, i)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if c < 0 {
		k = c
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = 0
	if base.B2i32(d == z)|base.B2i32(c == z) != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if U&3 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(A) < uint32(c) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A - c
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = V + c
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W - c
e:
	g = c
	goto d
r:
	g = 0
	goto d
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 0
	if u == v {
		w = v
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u)+20)))
	if ac&3 != 0 {
		w = v
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	w = ad
k:
	m.StepsLeft = b - 1
	e = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, ab, w, j)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if e < 0 {
		k = e
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = 0
	if base.B2i32(f == B)|base.B2i32(e == B) != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if af&3 != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(C) < uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C - e
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ag + e
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah - e
f:
	g = e
	goto d
p:
	D = 1546
	goto q
n:
	F = x>>31 ^ -2147483648
	goto o
}
func Fn5357(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, B, C, D, o, E, j, p, k, F, G, q, r, H, I int32
	var s, t, J, u, K, L, v, w, N, O, P, Q, R, S, T, U int32
	var V, W, X, x, y, Y, c, g, Z, z, aa, ab, A, ac, ad, i int32
	var ae, l, d, e, af, h, ag, ah, ai, aj, ak, al int32
	_, _, _, _, _, _, _, _, _ = C, H, K, N, P, S, U, ah, ak
	n = 0
	if l1 == n {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if B == 2 {
		goto j
	}
	m.StepsLeft = b - 1
	K = Fn5310(m, f, 1, 9035021)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if v == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	N = Fn5341(m, f, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn5310(m, f, 1, 8927027)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	S = Fn5341(m, f, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	U = Fn5310(m, f, 2, 9023688)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if W&16 == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if X != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+40))
	if y == 0 {
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if Y != 0 {
		goto d
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = 0
	if c == g {
		h = g
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch Z | 32 - 99 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		h = g
	case 6:
		d = 8563988
		e = c
		goto a
	case 10:
		goto m
	case 11:
		goto n
	case 15:
		goto o
	case 16:
		goto p
	}
c:
	if h == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	ah = Fn5341(m, f, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
q:
	m.StepsLeft = b - 1
	ak = Fn5310(m, f, 1, 9025811)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
f:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	C = Fn5310(m, f, 1, 9076877)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o < -1 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = E
	p = o + 2
	k = n
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	q = p - k
	if q < j {
		goto s
	}
	r = j
t:
	m.StepsLeft = b - 1
	H = Fn5310(m, F, G*r, l0+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	t = s + k
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = J + 2
	if t < u {
		j = s
		p = u
		k = t
		goto r
	}
	goto g
b:
	m.StepsLeft = b
	return
s:
	r = q
	goto t
d:
	m.StepsLeft = b - 1
	Fn5358(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto q
a:
	m.StepsLeft = b - 1
	af = Fn5082(m, e+1, d)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(af == 0)
	goto c
e:
	d = l
	e = c
	goto a
p:
	l = 8765274
	goto e
o:
	l = 8399549
	goto e
n:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ad&223 != 79 {
		h = g
		goto c
	}
	i = c + 2
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch ae | 32 - 104 {
	case 0:
		d = 8661289
		e = i
		goto a
	default:
		h = g
		goto c
	case 10:
		goto u
	case 11:
		goto v
	case 15:
		goto w
	}
m:
	l = 8706055
	goto e
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch ab | 32 - 101 {
	case 0:
		goto x
	default:
		h = g
		goto c
	case 4:
		d = 8782337
		e = c + 1
		goto a
	}
k:
	z = c + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch aa | 32 - 104 {
	case 0:
		d = 8783182
		e = z
		goto a
	default:
		h = g
		goto c
	case 7:
	}
	d = 8464410
	e = z
	goto a
x:
	A = c + 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch ac | 32 - 99 {
	case 0:
		d = 8687569
		e = A
		goto a
	default:
		h = g
		goto c
	case 3:
	}
	d = 8555530
	e = A
	goto a
w:
	d = 8563929
	e = i
	goto a
v:
	d = 8734334
	e = i
	goto a
u:
	d = 8662156
	e = i
	goto a
}
func Fn5376(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, c, u, k, v, l, w, x, n, g, y, z, A, o, p int32
	var B, C, D, E, F, q, r, G, i, H, I, J, K, e, j, L int32
	var s, N, O, h, P, Q, d int32
	_ = N
	f = 0
	t = m.G0
	c = t - 5024
	m.G0 = c
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) != 0 {
		d = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u != 15 {
		d = f
		goto b
	}
	k = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if v != 4 {
		d = k
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if l != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn5120(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
	if g == 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	o = A
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = o
	p = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	D = Fn5378(m, B, l0, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		h = p
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	r = 0
	if base.B2i32(F == r)|base.B2i32(q == r) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	i = Fn5139(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = i
	if i == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	J = Fn5115(m, i)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 1 {
		h = 1
		goto c
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(e)
	j = c + 16
	L = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	m.StepsLeft = b - 1
	Fn5379(m, j, 5000, L, 1)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	m.StepsLeft = b - 1
	N = Fn5380(m, l0, l1, 505, 2, s, j, e, e, 9048003, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	h = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	Fn5124(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	d = h
b:
	m.G0 = c + 5024
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b - 1
	w = Fn5115(m, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = k
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	d = n
	goto b
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn5377(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	goto b
f:
	o = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn5377(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = p
	goto c
}
func Fn5486(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, f, h, w, k, l, x, c, y, n, z, o, A, p, B int32
	var C, q, D, E, F, G, e, r, s, H, I, t, J, K, L, N int32
	var i, u, v int32
	var j int64
	g = 0
	if l0 == g {
		goto e
	}
	d = l0
	f = g
	h = g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if w != 18 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+12))
	l = *(*int32)(unsafe.Add(b, uint32(d)+8))
	x = *(*int32)(unsafe.Add(b, _consts[35]))
	m.StepsLeft = a - 1
	c = m.T0[x].(func(*base.Module, int32) int32)(m, 24)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	j = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = j
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 18
	if l != 0 {
		goto g
	}
h:
	if k == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn5076(m, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if p == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, _consts[36]))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if q != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(b, _consts[36]))
	m.StepsLeft = a - 1
	m.T0[F].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	if f == 0 {
		goto k
	}
	e = f
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	s = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if s != 0 {
		goto m
	}
n:
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if t != 0 {
		goto o
	}
p:
	L = *(*int32)(unsafe.Add(b, _consts[36]))
	m.StepsLeft = a - 1
	m.T0[L].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if r != 0 {
		e = r
		goto l
	}
	v = 0
q:
	m.StepsLeft = a
	return v
e:
	m.StepsLeft = a
	return 0
c:
	if h != 0 {
		goto r
	}
	i = c
s:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	if u != 0 {
		d = u
		f = i
		h = c
		goto f
	}
	v = i
	goto q
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	n = Fn5076(m, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = n
	if n == 0 {
		goto d
	}
	goto h
i:
	D = *(*int32)(unsafe.Add(b, _consts[36]))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = a
	return 0
m:
	H = *(*int32)(unsafe.Add(b, _consts[36]))
	m.StepsLeft = a - 1
	m.T0[H].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto n
o:
	J = *(*int32)(unsafe.Add(b, _consts[36]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32))(m, t)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto p
r:
	*(*int32)(unsafe.Add(b, uint32(h))) = c
	i = f
	goto s
}
func Fn5489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, j, b, k, l, n, o, p, g, h, q, r, s, t, f, u int32
	var i, v, w, x, y, z, A, B, C, D, d int32
	_, _, _ = q, v, x
	e = 0
	j = m.G0
	b = j - 112
	m.G0 = b
	if l1 == e {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if k != 1 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	if l != 18 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(c, uint32(l1)+8))
	m.StepsLeft = a - 1
	o = Fn5497(m, l0, n, b+108)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o < 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+108))
	if g != 0 {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(b)+32)) = h
	m.StepsLeft = a - 1
	q = Fn24520(m, b+48, 50, 8514199, b+32)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
e:
	m.StepsLeft = a - 1
	s = Fn5488(m, l0, b+48, b+108)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s < 0 {
		goto f
	}
	f = 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(c, uint32(b)+108))
	if u != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(c, uint32(l1)+8))
	m.StepsLeft = a - 1
	C = Fn5439(m, l0, B, b+48)
	c = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = C
a:
	m.G0 = b + 112
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	*(*int64)(unsafe.Add(c, uint32(b)+48)) = 32770348699510116
	goto e
f:
	d = 0
	goto a
h:
	if f == 1001 {
		goto i
	}
	i = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	if i == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = i
	m.StepsLeft = a - 1
	x = Fn24520(m, b+48, 50, 8797099, b+16)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	z = Fn5488(m, l0, b+48, b+108)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if 0 <= z {
		f = f + 1
		goto g
	}
	d = 0
	goto a
i:
	d = 0
	goto a
j:
	*(*int32)(unsafe.Add(c, uint32(b))) = f
	m.StepsLeft = a - 1
	v = Fn24520(m, b+48, 50, 8797075, b)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, x, y, f, z, c, l, n, o, d, g, e, p, h, q, A int32
	var r, i, B, C, j, s, D, t, E, F, u, v, w, G int32
	k = 0
	if l1 == k {
		goto c
	}
	m.StepsLeft = a - 1
	x = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, _consts[35]))
	m.StepsLeft = a - 1
	f = m.T0[y].(func(*base.Module, int32) int32)(m, x+1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	j = 0
	if l0 != 0 {
		goto e
	}
	u = j
	v = k
	w = j
f:
	m.StepsLeft = a - 1
	Fn5534(m, v, u, w, 19, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	c = l1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	n = l - 9
	if int32(1)<<(uint(n)%32)&8388627 != 0 {
		goto h
	}
	o = 0
i:
	if o != 0 {
		goto j
	}
	d = l
	g = c
	e = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch d & 255 {
	case 0:
		goto b
	default:
	case 9, 10, 13, 32:
		goto l
	}
	r = d
	i = g + 1
m:
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(r)
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	d = B
	g = i
	e = e + 1
	goto k
h:
	o = base.B2i32(uint32(n) <= 23)
	goto i
j:
	c = c + 1
	goto g
n:
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(C)
	m.StepsLeft = a
	return f
b:
	goto n
o:
	r = 32
	i = h
	goto m
l:
	p = d
	h = g
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch p & 255 {
	case 0:
		goto b
	default:
		goto o
	case 9, 10, 13, 32:
	}
	q = h + 1
	A = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	p = A
	h = q
	goto p
e:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if s == 0 {
		goto q
	}
	t = j
r:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = E + 1
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = t
	v = s
	w = F
	goto f
q:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	t = D
	goto r
}
func Fn5989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, N, c, n, o, p, x, O, y, e, z, q, r, A, P, B int32
	var i, Q, R, C, j, S, s, t, u, D, T, E, f, F, g, U int32
	var V, G, W, H, X, v, h, Y, I, Z, aa, ab, ac, J, ad, K int32
	var ae, w, k, af, L, ag, ah, d int32
	l = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if n == l3 {
		goto f
	}
	if n == 0 {
		goto g
	}
	if l3 == 0 {
		goto h
	}
	o = n
	p = l3
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if x != O {
		goto j
	}
	y = 1
	if x != 0 {
		o = o + y
		p = p + y
		goto i
	}
	e = 1
c:
	if e != 0 {
		d = l
		goto b
	}
	z = 8817691
	if z == l3 {
		goto k
	}
	if l3 == 0 {
		goto l
	}
	q = z
	r = l3
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if A != P {
		goto n
	}
	B = 1
	if A != 0 {
		q = q + B
		r = r + B
		goto m
	}
	i = 1
e:
	if i != 0 {
		d = l
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	R = *(*int32)(unsafe.Add(b, uint32(Q)+16))
	C = *(*int32)(unsafe.Add(b, uint32(R)+24))
	if C != 0 {
		goto o
	}
p:
	if l2 != 0 {
		goto q
	}
	g = l1
r:
	if l3 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	Fn5882(m, c+12, l0, g)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	J = Fn5090(m, ac, 8445641)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = J
	m.StepsLeft = a - 1
	K = Fn5090(m, J, 9070996)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = K
	w = 3004
	k = 0
	m.StepsLeft = a - 1
	Fn5873(m, l0, 2, w, g, k, K, l3, k, k, k)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if L == 0 {
		d = w
		goto b
	}
	ag = *(*int32)(unsafe.Add(b, _consts[36]))
	m.StepsLeft = a - 1
	m.T0[ag].(func(*base.Module, int32))(m, L)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = w
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
f:
	e = 1
	goto c
g:
	e = 0
	goto c
h:
	e = 0
	goto c
j:
	e = 0
	goto c
k:
	i = 1
	goto e
l:
	i = 0
	goto e
n:
	i = 0
	goto e
o:
	j = C
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if uint32(S) <= 1 {
		goto u
	}
v:
	F = *(*int32)(unsafe.Add(b, uint32(j)))
	if F != 0 {
		j = F
		goto t
	}
	goto p
u:
	s = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if l3 == s {
		goto w
	}
	if l3 == 0 {
		goto x
	}
	if s == 0 {
		goto y
	}
	t = l3
	u = s
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if D != T {
		goto A
	}
	E = 1
	if D != 0 {
		t = t + E
		u = u + E
		goto z
	}
	f = 1
d:
	if f != 0 {
		d = l
		goto b
	}
	goto v
w:
	f = 1
	goto d
x:
	f = 0
	goto d
y:
	f = 0
	goto d
A:
	f = 0
	goto d
q:
	g = l2
	goto r
s:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	Fn5882(m, c+8, l0, g)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	G = Fn5090(m, V, 8445523)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = G
	m.StepsLeft = a - 1
	H = Fn5090(m, G, 9070996)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = H
	v = 3004
	h = 0
	m.StepsLeft = a - 1
	Fn5873(m, l0, 2, v, g, h, H, h, h, h, h)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if I == 0 {
		d = v
		goto b
	}
	Z = *(*int32)(unsafe.Add(b, _consts[36]))
	m.StepsLeft = a - 1
	m.T0[Z].(func(*base.Module, int32))(m, I)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		d = v
		goto b
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, t, e, K, L, f, u, v, w, x, n, o, y, g int32
	var z, p, h, i, j, A, B, C, D, k, E, q, F, G, H, I int32
	var r, s, N, J int32
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = base.I32_div_s(l2, int32(32))
	if l <= d {
		goto b
	}
	e = l - d
	if l0 != l1 {
		goto c
	}
d:
	f = l2 & 31
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = 2
	w = d << (uint(v) % 32)
	x = u + w
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e < v {
		r = n
		s = c
		goto a
	}
	y = 0
	g = (y - l2) & 31
	z = y - g
	p = int32(uint32(z)>>8) | z
	h = e - 1
	if d != l-2 {
		goto e
	}
	F = n
	G = c
f:
	H = G << 2
	I = *(*int32)(unsafe.Add(a, uint32(H+x)+4))
	*(*int32)(unsafe.Add(a, uint32(o+H))) = int32(uint32(F)>>(uint(f)%32)) | I<<(uint(g)%32)&p
	r = I
	s = h
a:
	*(*int32)(unsafe.Add(a, uint32(o+s<<2))) = int32(uint32(r) >> (uint(f) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
g:
	J = 1
h:
	m.StepsLeft = b
	return J
b:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	goto g
c:
	m.StepsLeft = b - 1
	K = Fn6517(m, l0, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	if K == 0 {
		J = c
		goto h
	}
	goto d
i:
	m.StepsLeft = b
	return 0
e:
	i = w + u + 4
	j = o
	A = n
	B = c
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C<<(uint(g)%32)&p | int32(uint32(A)>>(uint(f)%32))
	D = 4
	k = *(*int32)(unsafe.Add(a, uint32(i+D)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = k<<(uint(g)%32)&p | int32(uint32(C)>>(uint(f)%32))
	E = 8
	q = B + 2
	if h&-2 != q {
		i = i + E
		j = j + E
		A = k
		B = q
		goto j
	}
	if h&1 == 0 {
		r = k
		s = h
		goto a
	}
	F = k
	G = q
	goto f
}
func Fn6565(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, D, E, F, G, f, H, I, J, k, l, c, d, q, r, K int32
	var h, n, L, N, O, P, i, s, t, Q, R, S, T, e, g, u int32
	var v, U, V, W, X, j, w, x, Y, Z, o, y, z, A, B, aa int32
	var C int32
	p = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D == p {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	f = Fn11757(m, G<<3|2, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if f != 0 {
		goto d
	}
	C = 0
e:
	m.StepsLeft = b
	return C
b:
	m.StepsLeft = b - 1
	E = Fn6309(m, 8973670)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		m.StepsLeft = b
		return E
	}
c:
	m.StepsLeft = b
	return 0
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I != 0 {
		goto f
	}
	k = f
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < l {
		goto h
	}
	B = k
i:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aa)
	C = f
	goto e
f:
	J = 45
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(J)
	k = f + 1
	goto g
h:
	c = k
	d = l<<2 - 4
	q = l + 1
	r = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(K+d)))
	n = int32(uint32(h) >> 24)
	if r|n != 0 {
		goto k
	}
	if uint32(h) < 65536 {
		e = c
		g = h
		u = 0
		goto l
	}
	i = c
	s = h
m:
	t = int32(uint32(s)>>16) & 255
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t&15)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>4))+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S+d)))
	e = 2 + i
	g = T
	u = 1
l:
	if u|g&65280 != 0 {
		goto n
	}
	if g&255 != 0 {
		j = e
		w = g
		goto a
	}
	o = e
	y = 0
o:
	z = 1
	A = q - z
	if uint32(z) < uint32(A) {
		c = o
		d = d - 4
		q = A
		r = y
		goto j
	}
	B = o
	goto i
a:
	x = w & 255
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x&15)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>4))+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Z)
	o = 2 + j
	y = 1
	goto o
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O+d)))
	i = 2 + c
	s = P
	goto m
n:
	v = int32(uint32(g)>>8) & 255
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v&15)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>4))+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W+d)))
	j = 2 + e
	w = X
	goto a
}
func Fn6662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, n, t, u, v, o, w, p, x, e, y, d, z int32
	var f, q, g, A, B, C, D, h, i, r, s int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(l1) <= uint32(c) {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(l1) <= uint32(l) {
		goto e
	}
	if 1610612733 <= uint32(l1) {
		goto f
	}
	p = 3
	x = base.I32_div_u_s(l1+p, p)
	e = x << 2
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if y&1 != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	C = Fn11762(m, B, l, e, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
h:
	if h != 0 {
		i = h
		goto c
	}
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a
	return l1
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if j == 0 {
		goto b
	}
	k = c - l1
	if k == 0 {
		goto b
	}
	base.MemoryFill(m, l1+j, int32(0), k)
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a
	return l1
e:
	n = l1 - c
	if n == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	base.MemoryFill(m, t+c, int32(0), n)
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a
	return l1
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8608088)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11755(m, 7, 524550, o, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = l1 - r
	if s == 0 {
		goto b
	}
	base.MemoryFill(m, i+r, int32(0), s)
	goto b
g:
	m.StepsLeft = a - 1
	d = Fn6438(m, e, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	q = 0
	if base.B2i32(f == q)|base.B2i32(d == q) != 0 {
		h = d
		goto h
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn6441(m, f, g, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = d
	goto c
i:
	base.MemoryCopy(m, d, f, g)
	goto j
}
func Fn6692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, g, h int64
	var w, c, e, n, i, x, o, y, z, A, j, p, q, B, r, C int32
	var s, D, E, t, F, u, G, f, H, I, v, J, d int32
	k = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l1
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = k
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n == e {
		goto d
	}
	o = n
e:
	if l2 == 0 {
		h = k
		goto c
	}
	m.StepsLeft = a - 1
	y = Fn6646(m, c+16, c+12, c+28, l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = e
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(l5)+20))
	j = A & 2
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = 0
	if j|base.B2i32(p == q) == q {
		goto f
	}
	if p != 0 {
		goto g
	}
	f = 0
	g = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if base.B2i32(j != f)&base.B2i32(2147483647 < uint64(g))|base.B2i32(j == f)&base.B2i32(4294967295 < uint64(g)) == f {
		h = g
		goto c
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8635077)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 223, v, v)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = f
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	i = Fn11758(m, 8, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	if i == 0 {
		d = e
		goto b
	}
	o = i
	goto e
a:
	m.StepsLeft = a
	return 0
c:
	*(*uint32)(unsafe.Add(b, uint32(o))) = uint32(h)
	d = 1
	goto b
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, r, 8635077)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 226, s, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = r
	goto b
h:
	h = 0 - l
	goto c
g:
	l = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if uint64(l) < 2147483649 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, t, 8635077)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 224, u, u)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = t
	goto b
}
func Fn6735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, ap, aq, E, f, g, h, ar, F, as, i, d, G, H, I, j int32
	var J, K, k, l, L, N, n, o, O, p, q, P, r, s, Q, R int32
	var S, T, U, V, W, X, at, t, Y, Z, u, aa, v, w, ab, x int32
	var y, ac, z, A, ad, ae, B, au, af, ag, ah, e, C, c, ai, av int32
	var aj, aw, ak, ax, ay, az, al, aA, aB, aC, am, aD, aE, aF, an, aG int32
	var aH, aI, ao, aJ int32
	if l0 == 0 {
		goto b
	}
	D = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = D
	if l1 == D {
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if ap != 2 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.B2i32(aq != 0) == 0 {
		goto c
	}
g:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8866483)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 129, an, an)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8866483)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 127, ao, ao)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8866483)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 786690, am, am)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	E = 1
	f = 0
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = g - E
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if ar&4 != 0 {
		goto h
	}
	if g == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(b, uint32(l1)))
	t = *(*int32)(unsafe.Add(b, uint32(at+h<<2)))
	Y = 0
	Z = 16
	u = int32(uint32(t) >> (uint(Z) % 32))
	if u != 0 {
		goto j
	}
	aa = Y
k:
	if u != 0 {
		goto l
	}
	v = t
m:
	w = int32(uint32(v) >> 8)
	if w != 0 {
		goto n
	}
	ab = 0
o:
	if w != 0 {
		goto p
	}
	x = v
q:
	y = int32(uint32(x) >> 4)
	if y != 0 {
		goto r
	}
	ac = 0
s:
	if y != 0 {
		goto t
	}
	z = x
u:
	A = int32(uint32(z) >> 2)
	if A != 0 {
		goto v
	}
	ad = 0
w:
	if A != 0 {
		goto x
	}
	ae = z
y:
	B = h<<5 | base.B2i32(t != Y) | aa | ab | ac | ad + base.B2i32(1 < uint32(ae))
e:
	au = base.I32_div_s(B+7, int32(8))
	af = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	ag = 1
	ah = au + base.B2i32(af == ag)
	if uint32(ah) <= uint32(ag) {
		goto z
	}
	e = ah
A:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if C == 0 {
		goto B
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(e) <= uint32(c) {
		goto C
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8866483)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 116, al, al)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	F = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 0 < F {
		goto D
	}
	W = f
E:
	if g != 0 {
		goto F
	}
	X = 0
G:
	B = X
	goto e
D:
	as = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = as
	d = h
	G = f
	H = F
	I = f
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto I
	}
	j = -1
J:
	J = 0
	K = 16
	k = *(*int32)(unsafe.Add(b, uint32(i)))
	l = int32(uint32(k) >> (uint(K) % 32))
	if l != 0 {
		goto K
	}
	L = J
L:
	N = 0
	if l != 0 {
		goto M
	}
	n = k
N:
	o = int32(uint32(n) >> 8)
	if o != 0 {
		goto O
	}
	O = N
P:
	if o != 0 {
		goto Q
	}
	p = n
R:
	q = int32(uint32(p) >> 4)
	if q != 0 {
		goto S
	}
	P = 0
T:
	if q != 0 {
		goto U
	}
	r = p
V:
	s = int32(uint32(r) >> 2)
	if s != 0 {
		goto W
	}
	Q = 0
X:
	if s != 0 {
		goto Y
	}
	R = r
Z:
	if d != 0 {
		goto aa
	}
	S = L | base.B2i32(k != N) | O | P | Q + base.B2i32(1 < uint32(R))
ab:
	T = (j^-1)&32 + G + S
	U = 1
	V = H - U
	if V != 0 {
		i = i + 4
		d = d - U
		G = T
		H = V
		I = j
		goto H
	}
	W = T
	goto E
I:
	j = I
	goto J
K:
	L = K
	goto L
M:
	n = l
	goto N
O:
	O = 8
	goto P
Q:
	p = o
	goto R
S:
	P = 4
	goto T
U:
	r = q
	goto V
W:
	Q = 2
	goto X
Y:
	R = s
	goto Z
aa:
	S = J
	goto ab
F:
	X = W
	goto G
i:
	B = 0
	goto e
j:
	aa = Z
	goto k
l:
	v = u
	goto m
n:
	ab = 8
	goto o
p:
	x = w
	goto q
r:
	ac = 4
	goto s
t:
	z = y
	goto u
v:
	ad = 2
	goto w
x:
	ae = A
	goto y
z:
	e = E
	goto A
B:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	m.StepsLeft = a
	return 1
C:
	switch af - 1 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
		goto g
	}
f:
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = ax
	m.StepsLeft = a
	return 1
ac:
	if c < 0 {
		goto ae
	}
	m.StepsLeft = a - 1
	aw = Fn6524(m, l1, C, c, 1, 0)
	b = m.M
	a = m.StepsLeft
	ak = aw
af:
	if 0 <= ak {
		goto f
	}
	goto d
ad:
	if c < 0 {
		goto ag
	}
	ai = 1
	m.StepsLeft = a - 1
	av = Fn6524(m, l1, C, c, ai, ai)
	b = m.M
	a = m.StepsLeft
	aj = av
ah:
	if 0 <= aj {
		goto f
	}
	goto d
ag:
	aj = -1
	goto ah
ae:
	ak = -1
	goto af
a:
	m.StepsLeft = a
	return 0
}
func Fn6830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, e, p, j, q, r, f, s, k, l, n, t, u, v, g int32
	var w, o, h, i, x, y, z, A, d int32
	a = l2
	if l0 != 0 {
		goto c
	}
	if 128 <= uint32(a) {
		c = 4
		goto b
	}
	return 1
b:
	if uint32(a) <= 2047 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		goto f
	}
	g = 4
	w = base.B2i32(uint32(c) < uint32(g))
	if uint32(c) < uint32(g) {
		goto g
	}
	o = g
h:
	if base.B2i32(l0 == 0)|w != 0 {
		d = o
		goto a
	}
	h = 63
	i = 128
	x = a&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(x)
	y = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(y)
	z = int32(uint32(a)>>6)&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(z)
	A = int32(uint32(a)>>12)&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(A)
	d = 4
a:
	return d
i:
	if 127 < uint32(a) {
		c = l1
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
c:
	if 0 < l1 {
		goto i
	}
	return -1
d:
	e = 2
	p = base.B2i32(uint32(c) < uint32(e))
	if uint32(c) < uint32(e) {
		goto j
	}
	j = e
k:
	if base.B2i32(l0 == 0)|p != 0 {
		d = j
		goto a
	}
	q = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(q)
	r = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(r)
	return 2
j:
	j = -1
	goto k
e:
	if a&63488 == 55296 {
		goto l
	}
	f = 3
	s = base.B2i32(uint32(c) < uint32(f))
	if uint32(c) < uint32(f) {
		goto m
	}
	k = f
n:
	if base.B2i32(l0 == 0)|s != 0 {
		d = k
		goto a
	}
	l = 63
	n = 128
	t = a&l | n
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(t)
	u = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(u)
	v = int32(uint32(a)>>6)&l | n
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
	return 3
l:
	return -2
m:
	k = -1
	goto n
f:
	return -2
g:
	o = -1
	goto h
}
func Fn7173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, c, h, t, u, v, w, x, f, y, i, z, j, A, g, B int32
	var k, l, C, D, d, E, F, G, H, n, I, J, o, p, K, L int32
	var N, O, P, q, Q, r, R, S, T, e int32
	s = m.G0
	c = s - 1104
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(c)+1100)) = h
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	if t == 0 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	w = m.T0[l3].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, 1024, 0, l4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
f:
	if f < 0 {
		goto g
	}
	g = 0
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = l0 + 4
	l = c + 1024
	m.StepsLeft = a - 1
	C = Fn7148(m, B, k, c, f, l)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = g
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn8550(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		e = g
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	G = Fn8567(m, d, F, l, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	n = c + 1100
	m.StepsLeft = a - 1
	I = Fn8560(m, d, l1, n, l1, h)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+1100))
	*(*int32)(unsafe.Add(b, uint32(l2))) = o
	m.StepsLeft = a - 1
	p = Fn8564(m, d, l1+o, n)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(b, uint32(l2)))
	N = *(*int32)(unsafe.Add(b, uint32(c)+1100))
	*(*int32)(unsafe.Add(b, uint32(l2))) = L + N
	r = p
h:
	m.StepsLeft = a - 1
	Fn8551(m, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, c, 1024)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6422(m, c+1024, 64)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = r
b:
	m.G0 = c + 1104
	m.StepsLeft = a
	return e
d:
	e = 1
	goto b
e:
	m.StepsLeft = a - 1
	u = Fn7168(m, c, 1024, 0, l4)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		f = u
		goto f
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, i, 8552875)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11755(m, 9, 104, j, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = i
	goto b
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8552875)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11755(m, 9, 101, q, q)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = g
	goto h
}
func Fn7268(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bC, e, g, h, E, F, G, bD, aq, bE, H, r, ar, as, at int32
	var I, au, av, J, K, aw, ax, L, N, ay, O, P, az, Q, R, aA int32
	var aB, aC, aD, aE, aF, aG, aH, bF, S, aI, aJ, T, aK, U, V, aL int32
	var W, X, aM, Y, Z, aN, aO, aa, bG, bH, aP, bI, aQ, f, i, ab int32
	var aR, aS, bJ, c, s, t, bK, bL, j, k, d, ac, ad, aT, aU, l int32
	var n, aV, aW, ae, aX, aY, af, aZ, a0, a1, a2, a3, ag, bM, a4, a5 int32
	var ah, a6, ai, a7, a8, a9, ba, bb, u, bc, bN, v, bd, be, aj, ak int32
	var w, bf, bg, bO, x, bh, bi, bP, y, bj, bk, bl, bm, o, bn, bQ int32
	var z, bo, al, am, A, bp, bq, bR, B, br, bs, bS, C, bt, bu, bv int32
	var p, an, bT, bU, bV, D, bw, bW, bX, bx, bY, bZ, ao, b0, b1, by int32
	var b2, b3, ap, b4, b5, bz, b6, b7, bA, bB int32
	q = 0
	bC = m.G0
	e = bC - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	g = e + 12
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == q {
		goto h
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = F - 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bD&4 != 0 {
		goto i
	}
	if F == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(bF+G<<2)))
	aI = 0
	aJ = 16
	T = int32(uint32(S) >> (uint(aJ) % 32))
	if T != 0 {
		goto k
	}
	aK = aI
l:
	if T != 0 {
		goto m
	}
	U = S
n:
	V = int32(uint32(U) >> 8)
	if V != 0 {
		goto o
	}
	aL = 0
p:
	if V != 0 {
		goto q
	}
	W = U
r:
	X = int32(uint32(W) >> 4)
	if X != 0 {
		goto s
	}
	aM = 0
t:
	if X != 0 {
		goto u
	}
	Y = W
v:
	Z = int32(uint32(Y) >> 2)
	if Z != 0 {
		goto w
	}
	aN = 0
x:
	if Z != 0 {
		goto y
	}
	aO = Y
z:
	aa = G<<5 | base.B2i32(S != aI) | aK | aL | aM | aN + base.B2i32(1 < uint32(aO))
d:
	if 32769 <= aa {
		goto A
	}
	aQ = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ab = 0
	if f != 0 {
		goto B
	}
	aR = ab
C:
	if aR == 0 {
		goto D
	}
	bJ = m.G0
	c = bJ - 16
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bK&4 == 0 {
		goto E
	}
F:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if j < k {
		goto G
	}
	d = k
H:
	if d <= 0 {
		u = ab
		goto I
	}
	ac = t
	ad = s
	aT = d
	aU = ab
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(ac)))
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	aV = l ^ n
	aW = 31
	ae = (l - n ^ n | aV ^ l) >> (uint(aW) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	aX = -1
	aY = ae ^ aX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	af = (n ^ (l ^ (n - l) | aV)) >> (uint(aW) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	aZ = af ^ aX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	a0 = 1
	a1 = aZ&(ae|aU&aY) | af&a0
	a2 = 4
	a3 = aT - a0
	if a3 != 0 {
		ac = ac + a2
		ad = ad + a2
		aT = a3
		aU = a1
		goto J
	}
	u = a1
I:
	if j <= k {
		o = u
		goto f
	}
	bc = j - d
	if bc&1 != 0 {
		goto K
	}
	aj = u
	ak = d
L:
	if bc == 1 {
		o = aj
		goto f
	}
	w = t + ak<<2
	bf = j - ak
	bg = aj
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if bO != 0 {
		goto N
	}
	x = -1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	bh = -1
	bi = x ^ bh
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi
	bP = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bP != 0 {
		goto P
	}
	y = bh
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	bj = y ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bj
	bk = 1
	bl = bj&bk | y&(bi&bk|bg&x)
	bm = bf - 2
	if bm != 0 {
		w = w + 8
		bf = bm
		bg = bl
		goto M
	}
	o = bl
f:
	if k <= j {
		p = o
		goto b
	}
	bn = k - d
	if bn&1 != 0 {
		goto R
	}
	al = d
	am = o
S:
	if bn == 1 {
		p = am
		goto b
	}
	A = s + al<<2
	bp = k - al
	bq = am
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if bR != 0 {
		goto U
	}
	B = -1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	br = -1
	bs = B ^ br
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	bS = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if bS != 0 {
		goto W
	}
	C = br
X:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	bt = C ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt
	bu = bt | C&(bs|bq&B)
	bv = bp - 2
	if bv != 0 {
		A = A + 8
		bp = bv
		bq = bu
		goto T
	}
	p = bu
b:
	an = p
g:
	if 0 <= an {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bT | 36
	D = 1
c:
	if D != 0 {
		goto Y
	}
	bB = q
Z:
	m.G0 = e + 16
	m.StepsLeft = b
	return bB
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	D = 1
	goto c
i:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < aq {
		goto aa
	}
	aG = E
ab:
	if F != 0 {
		goto ac
	}
	aH = 0
ad:
	aa = aH
	goto d
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	H = bE
	r = G
	ar = E
	as = aq
	at = E
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto af
	}
	I = -1
ag:
	au = 0
	av = 16
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	K = int32(uint32(J) >> (uint(av) % 32))
	if K != 0 {
		goto ah
	}
	aw = au
ai:
	ax = 0
	if K != 0 {
		goto aj
	}
	L = J
ak:
	N = int32(uint32(L) >> 8)
	if N != 0 {
		goto al
	}
	ay = ax
am:
	if N != 0 {
		goto an
	}
	O = L
ao:
	P = int32(uint32(O) >> 4)
	if P != 0 {
		goto ap
	}
	az = 0
aq:
	if P != 0 {
		goto ar
	}
	Q = O
as:
	R = int32(uint32(Q) >> 2)
	if R != 0 {
		goto at
	}
	aA = 0
au:
	if R != 0 {
		goto av
	}
	aB = Q
aw:
	if r != 0 {
		goto ax
	}
	aC = aw | base.B2i32(J != ax) | ay | az | aA + base.B2i32(1 < uint32(aB))
ay:
	aD = (I^-1)&32 + ar + aC
	aE = 1
	aF = as - aE
	if aF != 0 {
		H = H + 4
		r = r - aE
		ar = aD
		as = aF
		at = I
		goto ae
	}
	aG = aD
	goto ab
af:
	I = at
	goto ag
ah:
	aw = av
	goto ai
aj:
	L = K
	goto ak
al:
	ay = 8
	goto am
an:
	O = N
	goto ao
ap:
	az = 4
	goto aq
ar:
	Q = P
	goto as
at:
	aA = 2
	goto au
av:
	aB = R
	goto aw
ax:
	aC = au
	goto ay
ac:
	aH = aG
	goto ad
j:
	aa = 0
	goto d
k:
	aK = aJ
	goto l
m:
	U = T
	goto n
o:
	aL = 8
	goto p
q:
	W = V
	goto r
s:
	aM = 4
	goto t
u:
	Y = X
	goto v
w:
	aN = 2
	goto x
y:
	aO = Z
	goto z
A:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8403671)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aP = 0
	m.StepsLeft = b - 1
	Fn11755(m, 5, 103, aP, aP)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI == 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 260
		D = 0
		goto c
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	bU = Fn7262(m, aQ, l1, g)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	D = bU
	goto c
B:
	aR = i
	goto C
D:
	aS = 0
	an = base.B2i32(f == aS) - base.B2i32(i == aS)
	goto g
az:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = ag - bM
	if a4 != 0 {
		p = a4
		goto b
	}
	a5 = ag<<2 - 4
	ah = a5 + s
	a6 = ag + 1
	ai = t + a5
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = a6 - 1
	if a7 <= 0 {
		goto aB
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	ba = 4
	if a9 == a8 {
		ah = ah - ba
		a6 = a7
		ai = ai - ba
		goto aA
	}
	if uint32(a8) < uint32(a9) {
		goto aC
	}
	bb = -1
aD:
	p = bb
	goto b
E:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bL&4 == 0 {
		goto az
	}
	goto F
G:
	d = j
	goto H
aB:
	an = 0
	goto g
aC:
	bb = 1
	goto aD
K:
	bN = *(*int32)(unsafe.Add(a, uint32(t+d<<2)))
	if bN != 0 {
		goto aE
	}
	v = -1
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	bd = v ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd
	be = 1
	aj = bd&be | v&u
	ak = d + be
	goto L
aE:
	v = 0
	goto aF
N:
	x = 0
	goto O
P:
	y = 0
	goto Q
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(s+d<<2)))
	if bQ != 0 {
		goto aG
	}
	z = -1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	bo = z ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bo
	al = d + 1
	am = bo | z&o
	goto S
aG:
	z = 0
	goto aH
U:
	B = 0
	goto V
W:
	C = 0
	goto X
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bw&1 != 0 {
		goto aI
	}
	ao = bw
aJ:
	if ao&2 != 0 {
		goto aK
	}
	ap = ao
aL:
	if ap&4 != 0 {
		goto aM
	}
	bA = ap
aN:
	bB = base.B2i32(bA == 0)
	goto Z
aI:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8412196)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bx = 0
	m.StepsLeft = b - 1
	Fn11755(m, 5, 124, bx, bx)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = bZ
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8412196)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	by = 0
	m.StepsLeft = b - 1
	Fn11755(m, 5, 123, by, by)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = b3
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8412196)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	bz = 0
	m.StepsLeft = b - 1
	Fn11755(m, 5, 122, bz, bz)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bA = b7
	goto aN
}
func Fn7285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, bd, c, ag, ah, be, f, bf, n, o, p, bg, ai, bh, q, i int32
	var aj, ak, al, r, am, an, s, t, ao, ap, u, v, aq, w, x, ar int32
	var y, z, as, at, au, av, aw, ax, ay, az, bi, A, aA, aB, B, aC int32
	var C, D, aD, E, F, aE, G, H, aF, aG, j, d, g, I, J, K int32
	var bj, aH, bk, L, k, aI, aJ, aK, N, aL, aM, O, P, aN, aO, Q int32
	var R, aP, S, T, aQ, U, V, aR, aS, aT, aU, aV, aW, aX, aY, bl int32
	var W, aZ, a0, X, a1, Y, Z, a2, aa, ab, a3, ac, ad, a4, a5, ae int32
	var a6, bm, bn, a7, bo, af, bp, bq, a8, br, l, bs, bt, bu, a9, bv int32
	var bw, bx, ba, bb, by, bz, bc, bA, h int32
	e = 0
	bd = m.G0
	c = bd - 16
	m.G0 = c
	ag = 8
	m.StepsLeft = a - 1
	Fn7201(m, l0+ag, c+ag, e, e)
	b = m.M
	a = m.StepsLeft
	ah = c + 12
	if ah != 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if bf == 0 {
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(b, uint32(f)+4))
	p = o - 1
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	if bg&4 != 0 {
		goto j
	}
	if o == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(b, uint32(f)))
	A = *(*int32)(unsafe.Add(b, uint32(bi+p<<2)))
	aA = 0
	aB = 16
	B = int32(uint32(A) >> (uint(aB) % 32))
	if B != 0 {
		goto l
	}
	aC = aA
m:
	if B != 0 {
		goto n
	}
	C = A
o:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto p
	}
	aD = 0
q:
	if D != 0 {
		goto r
	}
	E = C
s:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto t
	}
	aE = 0
u:
	if F != 0 {
		goto v
	}
	G = E
w:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto x
	}
	aF = 0
y:
	if H != 0 {
		goto z
	}
	aG = G
A:
	j = p<<5 | base.B2i32(A != aA) | aC | aD | aE | aF + base.B2i32(1 < uint32(aG))
e:
	d = base.I32_div_s(j+7, int32(8))
	if uint32(j+14) < 15 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	I = 0
	J = *(*int32)(unsafe.Add(b, uint32(g)+4))
	K = J - 1
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if bj&4 != 0 {
		goto B
	}
	if J == 0 {
		goto C
	}
	bl = *(*int32)(unsafe.Add(b, uint32(g)))
	W = *(*int32)(unsafe.Add(b, uint32(bl+K<<2)))
	aZ = 0
	a0 = 16
	X = int32(uint32(W) >> (uint(a0) % 32))
	if X != 0 {
		goto D
	}
	a1 = aZ
E:
	if X != 0 {
		goto F
	}
	Y = W
G:
	Z = int32(uint32(Y) >> 8)
	if Z != 0 {
		goto H
	}
	a2 = 0
I:
	if Z != 0 {
		goto J
	}
	aa = Y
K:
	ab = int32(uint32(aa) >> 4)
	if ab != 0 {
		goto L
	}
	a3 = 0
M:
	if ab != 0 {
		goto N
	}
	ac = aa
O:
	ad = int32(uint32(ac) >> 2)
	if ad != 0 {
		goto P
	}
	a4 = 0
Q:
	if ad != 0 {
		goto R
	}
	a5 = ac
S:
	ae = K<<5 | base.B2i32(W != aZ) | a1 | a2 | a3 | a4 + base.B2i32(1 < uint32(a5))
f:
	a6 = 14
	if uint32(a6) < uint32(ae+a6) {
		goto T
	}
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8659039)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	a7 = 0
	m.StepsLeft = a - 1
	Fn11755(m, 5, 102, a7, a7)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	h = e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
h:
	be = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	*(*int32)(unsafe.Add(b, uint32(ah))) = be
	goto i
T:
	if l1 == 0 {
		goto d
	}
	if l3 == 0 {
		goto U
	}
	m.StepsLeft = a - 1
	l = Fn11757(m, d, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if l == 0 {
		h = e
		goto b
	}
	bt = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d < 0 {
		goto V
	}
	m.StepsLeft = a - 1
	bu = Fn6524(m, bt, l, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	a9 = bu
W:
	if 0 <= a9 {
		bb = l
		goto g
	}
	m.StepsLeft = a - 1
	Fn11761(m, l, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
X:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8659039)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bc = 0
	m.StepsLeft = a - 1
	Fn11755(m, 5, 106, bc, bc)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	h = e
	goto b
j:
	ai = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if 0 < ai {
		goto Y
	}
	ay = n
Z:
	if o != 0 {
		goto aa
	}
	az = 0
ab:
	j = az
	goto e
Y:
	bh = *(*int32)(unsafe.Add(b, uint32(f)))
	q = bh
	i = p
	aj = n
	ak = ai
	al = n
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto ad
	}
	r = -1
ae:
	am = 0
	an = 16
	s = *(*int32)(unsafe.Add(b, uint32(q)))
	t = int32(uint32(s) >> (uint(an) % 32))
	if t != 0 {
		goto af
	}
	ao = am
ag:
	ap = 0
	if t != 0 {
		goto ah
	}
	u = s
ai:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto aj
	}
	aq = ap
ak:
	if v != 0 {
		goto al
	}
	w = u
am:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto an
	}
	ar = 0
ao:
	if x != 0 {
		goto ap
	}
	y = w
aq:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto ar
	}
	as = 0
as:
	if z != 0 {
		goto at
	}
	at = y
au:
	if i != 0 {
		goto av
	}
	au = ao | base.B2i32(s != ap) | aq | ar | as + base.B2i32(1 < uint32(at))
aw:
	av = (r^-1)&32 + aj + au
	aw = 1
	ax = ak - aw
	if ax != 0 {
		q = q + 4
		i = i - aw
		aj = av
		ak = ax
		al = r
		goto ac
	}
	ay = av
	goto Z
ad:
	r = al
	goto ae
af:
	ao = an
	goto ag
ah:
	u = t
	goto ai
aj:
	aq = 8
	goto ak
al:
	w = v
	goto am
an:
	ar = 4
	goto ao
ap:
	y = x
	goto aq
ar:
	as = 2
	goto as
at:
	at = z
	goto au
av:
	au = am
	goto aw
aa:
	az = ay
	goto ab
k:
	j = 0
	goto e
l:
	aC = aB
	goto m
n:
	C = B
	goto o
p:
	aD = 8
	goto q
r:
	E = D
	goto s
t:
	aE = 4
	goto u
v:
	G = F
	goto w
x:
	aF = 2
	goto y
z:
	aG = H
	goto A
B:
	aH = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if 0 < aH {
		goto ax
	}
	aX = I
ay:
	if J != 0 {
		goto az
	}
	aY = 0
aA:
	ae = aY
	goto f
ax:
	bk = *(*int32)(unsafe.Add(b, uint32(g)))
	L = bk
	k = K
	aI = I
	aJ = aH
	aK = I
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != 0 {
		goto aC
	}
	N = -1
aD:
	aL = 0
	aM = 16
	O = *(*int32)(unsafe.Add(b, uint32(L)))
	P = int32(uint32(O) >> (uint(aM) % 32))
	if P != 0 {
		goto aE
	}
	aN = aL
aF:
	aO = 0
	if P != 0 {
		goto aG
	}
	Q = O
aH:
	R = int32(uint32(Q) >> 8)
	if R != 0 {
		goto aI
	}
	aP = aO
aJ:
	if R != 0 {
		goto aK
	}
	S = Q
aL:
	T = int32(uint32(S) >> 4)
	if T != 0 {
		goto aM
	}
	aQ = 0
aN:
	if T != 0 {
		goto aO
	}
	U = S
aP:
	V = int32(uint32(U) >> 2)
	if V != 0 {
		goto aQ
	}
	aR = 0
aR:
	if V != 0 {
		goto aS
	}
	aS = U
aT:
	if k != 0 {
		goto aU
	}
	aT = aN | base.B2i32(O != aO) | aP | aQ | aR + base.B2i32(1 < uint32(aS))
aV:
	aU = (N^-1)&32 + aI + aT
	aV = 1
	aW = aJ - aV
	if aW != 0 {
		L = L + 4
		k = k - aV
		aI = aU
		aJ = aW
		aK = N
		goto aB
	}
	aX = aU
	goto ay
aC:
	N = aK
	goto aD
aE:
	aN = aM
	goto aF
aG:
	Q = P
	goto aH
aI:
	aP = 8
	goto aJ
aK:
	S = R
	goto aL
aM:
	aQ = 4
	goto aN
aO:
	U = T
	goto aP
aQ:
	aR = 2
	goto aR
aS:
	aS = V
	goto aT
aU:
	aT = aL
	goto aV
az:
	aY = aX
	goto aA
C:
	ae = 0
	goto f
D:
	a1 = a0
	goto E
F:
	Y = X
	goto G
H:
	a2 = 8
	goto I
J:
	aa = Z
	goto K
L:
	a3 = 4
	goto M
N:
	ac = ab
	goto O
P:
	a4 = 2
	goto Q
R:
	a5 = ad
	goto S
a:
	m.StepsLeft = a
	return 0
d:
	h = d
	goto b
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = bb
	goto d
aW:
	bw = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d < 0 {
		goto aX
	}
	m.StepsLeft = a - 1
	bx = Fn6524(m, bw, af, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	ba = bx
aY:
	if ba < 0 {
		goto X
	}
	bb = af
	goto g
U:
	af = *(*int32)(unsafe.Add(b, uint32(l1)))
	if af == 0 {
		goto d
	}
	if uint32(d) <= uint32(l2) {
		goto aW
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8659039)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	a8 = 0
	m.StepsLeft = a - 1
	Fn11755(m, 5, 129, a8, a8)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	h = e
	goto b
V:
	a9 = -1
	goto W
aX:
	ba = -1
	goto aY
}
func Fn7416(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, h, L, ai, aj, s, N, ak, al, am, an, ao, t, f, u, ap int32
	var aq, ar, v, as, at, au, w, av, e, aw, ax, ay, az, O, P, j int32
	var x, aA, y, aB, Q, R, aC, S, aD, k, z, aE, A, aF, T, U int32
	var aG, V, aH, aI, l, B, aJ, C, aK, W, X, aL, Y, D, aM, E int32
	var F, n, o, Z, aa, p, G, H, d, c, i, q, ab, aN, ac, ad int32
	var aO, aP, ae, aQ, aR, aS, aT, aU, aV, r, af, ag, I, J, K, g int32
	var aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5 int64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if ah != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	L = Fn7400(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if L == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(L)+108))
	s = aj
p:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if N != 0 {
		goto q
	}
r:
	if h == 0 {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	t = ao
t:
	if t <= 0 {
		goto b
	}
	f = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 0
	if base.B2i32(h == u)|base.B2i32(f < u) != 0 {
		v = u
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if ap <= f {
		v = 0
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+f<<2)))
	v = ar
j:
	as = *(*int32)(unsafe.Add(a, uint32(v)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as == at {
		goto v
	}
w:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if a2 != 0 {
		goto b
	}
	if f != t-1 {
		f = f + 1
		goto u
	}
b:
	m.StepsLeft = b
	return
c:
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(a3)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
o:
	s = 0
	goto p
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	m.StepsLeft = b - 1
	am = m.T0[N].(func(*base.Module, int32, int32) int32)(m, s, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto r
s:
	t = -1
	goto t
v:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	w = m.T0[au].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn7390(m, l0, w)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if e == 0 {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(az)))
	if O == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P == 0 {
		goto f
	}
	j = P
	x = O
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b - 1
	y = Fn6296(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	m.StepsLeft = b - 1
	Q = Fn6296(m, aB)
	a = m.M
	b = m.StepsLeft
	if y != Q {
		S = Q
		goto z
	}
	R = 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aC != 0 {
		j = j + R
		x = x + R
		goto y
	}
	S = y
z:
	if y-S == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = aD
	z = 8857663
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	A = Fn6296(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	m.StepsLeft = b - 1
	T = Fn6296(m, aF)
	a = m.M
	b = m.StepsLeft
	if A != T {
		V = T
		goto B
	}
	U = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aG != 0 {
		k = k + U
		z = z + U
		goto A
	}
	V = A
B:
	if A-V != 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	l = aI
	B = 8868035
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	m.StepsLeft = b - 1
	C = Fn6296(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	m.StepsLeft = b - 1
	W = Fn6296(m, aK)
	a = m.M
	b = m.StepsLeft
	if C != W {
		Y = W
		goto D
	}
	X = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aL != 0 {
		l = l + X
		B = B + X
		goto C
	}
	Y = C
D:
	if C-Y != 0 {
		goto g
	}
f:
	m.StepsLeft = b - 1
	D = Fn7401(m, l0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	F = 0
	if base.B2i32(E == F)|base.B2i32(D == F) == F {
		goto E
	}
F:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	aX = Fn7392(m, aW, e)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a0 + 1
	m.StepsLeft = b
	return
x:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	Fn7220(m, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto w
E:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(E)))
	if o <= n {
		goto H
	}
	Z = n
	aa = n
	p = n
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = D + 8 + p*24
	H = Z
	d = aa
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = E + H*24
	i = H
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if q == 2 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if aN <= p {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if ad < ac {
		I = i
		J = d
		goto l
	}
	if ac != ad {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aO == aP {
		goto M
	}
	ae = 1
N:
	if ae == q {
		goto O
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if aQ&1 != 0 {
		ag = d
		goto m
	}
	g = -1
d:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	if g < 0 {
		goto g
	}
	goto F
H:
	g = 0
	goto d
P:
	g = K
	goto d
h:
	goto P
l:
	if I < o {
		Z = I
		aa = J
		p = p + 1
		goto I
	}
	K = J
	goto h
Q:
	I = i + 1
	J = ag
	goto l
L:
	ab = i + 1
	if ab < o {
		c = c + 24
		i = ab
		goto K
	}
	K = d
	goto h
m:
	goto Q
k:
	aR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	switch aR {
	case 0:
		goto R
	default:
	case 2:
		goto S
	}
n:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if aV&1 != 0 {
		r = d
		goto i
	}
	g = -1
	goto d
M:
	a4 = *(*int64)(unsafe.Add(a, uint32(c+24)))
	a5 = *(*int64)(unsafe.Add(a, uint32(G)+16))
	ae = base.B2i32(a4 != a5)
	goto N
O:
	ag = d + 1
	goto m
i:
	af = i + 1
	if af < o {
		H = af
		d = r
		goto J
	}
	K = r
	goto h
e:
	r = d + 1
	goto i
R:
	switch q {
	case 0:
		goto T
	case 1:
		goto U
	default:
		goto e
	}
S:
	if q == 1 {
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if aS&1 != 0 {
		r = d
		goto i
	}
	g = -1
	goto d
T:
	aU = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aU != 2 {
		goto n
	}
	goto e
U:
	aT = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aT != 2 {
		goto e
	}
	goto n
G:
	m.StepsLeft = b - 1
	Fn7220(m, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7429(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, x, f, y, c, z, q, A, r, B, C, D, E, l, F, G int32
	var h, H, i, I, j, n, s, J, o, t, K, L, N, O, k, d int32
	var u, v, w, P, e, Q, R, S, g int32
	_ = Q
	p = 0
	x = m.G0
	f = x - 16
	m.G0 = f
	if l0 == p {
		g = p
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if G == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	h = Fn7242(m, l0, 134, 8857663, 8570120)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn6328(m, 57163156)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	n = -1
	if h == j {
		o = j
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if s == 0 {
		o = j
		goto d
	}
	m.StepsLeft = b - 1
	J = Fn6279(m, s)
	a = m.M
	b = m.StepsLeft
	o = J
d:
	t = 0
	if base.B2i32(o == t)|base.B2i32(i == t) != 0 {
		e = n
		goto b
	}
	m.StepsLeft = b - 1
	K = Fn7216(m, h, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		e = n
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn6343(m, i, 115, 0, f+12)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N <= 0 {
		e = n
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if l1 == 0 {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == 0 {
		goto h
	}
	if d != 0 {
		goto i
	}
j:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = P + d
	e = d
b:
	m.StepsLeft = b - 1
	Q = Fn6329(m, i)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7232(m, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = e
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
f:
	m.StepsLeft = b - 1
	c = Fn6602(m, 57164788)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	q = -1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if r == 0 {
		l = q
		goto e
	}
	m.StepsLeft = b - 1
	B = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		l = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	m.StepsLeft = b - 1
	D = Fn6597(m, c, l1, 57164788)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	l = D
e:
	m.StepsLeft = b - 1
	Fn6654(m, c, 57164788)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		g = l
		goto c
	}
a:
	m.StepsLeft = b
	return 0
k:
	g = -1
	goto c
g:
	g = -1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	w = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	e = d
	goto b
i:
	base.MemoryCopy(m, v, u, d)
	goto j
}
func Fn7480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, p, q, r, s, t, u, g, v, h, w, x, i, j, y int32
	var k, l, z, e, A, B, C, n, D, E, F, G, H, I, o, J int32
	var K, L, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = 1
	switch l0 - f {
	case 0:
		goto d
	default:
		d = f
	case 2:
		goto f
	case 3:
		goto g
	case 14:
		goto h
	case 15:
		goto i
	case 16:
		goto j
	}
c:
	m.StepsLeft = a
	return d
b:
	d = 1
	goto c
j:
	L = *(*int32)(unsafe.Add(b, uint32(c)+56))
	*(*int32)(unsafe.Add(b, uint32(l3))) = L
	goto b
i:
	K = *(*int32)(unsafe.Add(b, uint32(c)+52))
	*(*int32)(unsafe.Add(b, uint32(l3))) = K
	goto b
h:
	if c == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(l3)+56))
	v = *(*int32)(unsafe.Add(b, uint32(l3)+52))
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = v
	h = 0
	w = *(*int32)(unsafe.Add(b, uint32(c)+56))
	m.StepsLeft = a - 1
	Fn11761(m, w, 9076928, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = i
	if g == i {
		goto e
	}
	m.StepsLeft = a - 1
	j = Fn6309(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = j
	if j == 0 {
		d = h
		goto c
	}
e:
	k = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn7426(m, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn8267(m, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	E = Fn7425(m, c+20, e)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8246(m, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if E != 0 {
		d = 1
		goto c
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8810468)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11755(m, 11, 786691, o, o)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	r = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a - 1
	Fn6432(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+56))
	m.StepsLeft = a - 1
	Fn11761(m, t, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 0
	goto b
g:
	p = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a - 1
	Fn6432(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8810468)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11755(m, 11, 524294, n, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var j, g, t, u, o, b, k, c, v, p, q, w, l, n, i, r int32
	var s, e, d, h int32
	j = 0
	if l2 == j {
		b = j
		goto c
	}
	g = j
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(f, uint32(l0+g))))
	u = int32(*(*uint8)(unsafe.Add(f, uint32(l1+g))))
	if t != u {
		b = g
		goto c
	}
	o = g + 1
	if l2 != o {
		g = o
		goto e
	}
	b = l2
c:
	k = l2
	c = l2 - 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c+1 <= 0 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(f, uint32(l0+c))))
	if v == 0 {
		goto h
	}
	l = c
	n = c + 1
d:
	i = -1
	if b < l {
		h = i
		goto b
	}
	if n <= b {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(f, uint32(l1+b))))
	s = int32(*(*uint8)(unsafe.Add(f, uint32(l0+b))))
	e = r ^ s
	switch e - 1 {
	case 0:
		d = 7
		goto a
	case 1, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29:
		h = i
		goto b
	case 2:
		goto j
	case 6:
		goto k
	case 14:
		goto l
	case 30:
		goto m
	default:
	}
	if e == 63 {
		goto n
	}
	if e != 127 {
		h = i
		goto b
	}
	d = 1
a:
	if e&s|base.B2i32(e&r != e) != 0 {
		h = i
		goto b
	}
	h = d | b<<3
b:
	m.StepsLeft = a
	return h
g:
	l = -1
	n = 0
	goto d
h:
	p = 1
	q = k - p
	w = int32(*(*uint8)(unsafe.Add(f, uint32(l1+c))))
	if w == 255 {
		k = q
		c = c - p
		goto f
	}
	l = q
	n = k
	goto d
i:
	m.StepsLeft = a
	return b << 3
n:
	d = 2
	goto a
m:
	d = 3
	goto a
l:
	d = 4
	goto a
k:
	d = 5
	goto a
j:
	d = 6
	goto a
}
func Fn7810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, k, l, n, o, p, q, e, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _, _ = i, l, p, t, B
	f = m.G0
	c = f - 80
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < h {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < k {
		goto h
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 0 < o {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto l
	}
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if 0 < s {
		goto n
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < w {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 0 < y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if 0 < A {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9076928
	m.StepsLeft = b - 1
	B = Fn6356(m, l2, 9066784, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b - 1
	Fn7802(m, l2, d, l3)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto e
	}
b:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 9076928
	m.StepsLeft = b - 1
	i = Fn6356(m, l2, 9042885, c - -64)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9076928
	m.StepsLeft = b - 1
	l = Fn6356(m, l2, 9042944, c+48)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9076928
	m.StepsLeft = b - 1
	p = Fn6356(m, l2, 9059123, c+32)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn7803(m, l2, 8488484, e, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9076928
	m.StepsLeft = b - 1
	t = Fn6356(m, l2, 9042912, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn7958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, H, e, I, J, p, q, k, r, f, K, s, L, N, O int32
	var P, t, u, v, w, l, g, Q, x, h, R, S, T, y, z, i int32
	var A, n, B, j, U, C, V, W, X, D, Y, E, F, G, Z, aa int32
	var ab, o int32
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l0 == d {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = H
d:
	if base.B2i32(c == d)|base.B2i32(e == 0) != 0 {
		o = d
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I & -16
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = J - p
	if 0 < q {
		goto e
	}
f:
	v = 0
	if base.B2i32(l1 == v)|base.B2i32(l2 <= v) != 0 {
		o = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	w = c + 32
	l = l1
	g = l2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = 4096
	if uint32(x) <= uint32(g) {
		goto h
	}
	h = g
i:
	m.StepsLeft = b - 1
	R = Fn8558(m, Q, w, c, l, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto j
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	i = g - h
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if z < A {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	if 0 < i {
		l = l + h
		g = i
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Z = *(*int32)(unsafe.Add(a, uint32(G)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aa | ab&15
	o = l2
b:
	m.StepsLeft = b
	return o
c:
	e = 0
	goto d
e:
	k = q
	r = p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	f = Fn6340(m, e, r+(c+32), k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f <= 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = P + f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	u = k - f
	if 0 < u {
		k = u
		r = t
		goto m
	}
	goto f
a:
	m.StepsLeft = b
	return 0
n:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = N | O&15
	m.StepsLeft = b
	return f
h:
	h = x
	goto i
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = T & -16
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	m.StepsLeft = b
	return y
k:
	n = A
	B = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	j = Fn6340(m, e, B+w, n)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j <= 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = Y + j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	F = n - j
	if 0 < F {
		n = F
		B = E
		goto o
	}
	goto l
p:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	V = *(*int32)(unsafe.Add(a, uint32(C)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	X = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = W | X&15
	if l2 == i {
		goto q
	}
	D = l2 - i
r:
	m.StepsLeft = b
	return D
q:
	D = j
	goto r
}
func Fn7987(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, s, c, e, t, u, v, w, x, y, i, z, d, A, B, C int32
	var j, D, E, F, G, k, H, l, I, J, K, L, n, N, o, O int32
	var P, Q, R, p, q, S, T, U, g, V, W, X, Y, Z, aa, ab int32
	var ac, r, ad, ae, af, h int32
	f = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	m.StepsLeft = a - 1
	v = Fn6583(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn6575(m, v)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn8037(m, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if i == 0 {
		h = f
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn8449(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	E = Fn8594(m, i)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)))
	k = G
f:
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(b, uint32(e)+4))
	l = H
h:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	J = Fn7607(m, d, c+12, E, k, l, I)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	n = Fn6597(m, L, c+8, 57182864)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if n < 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if o == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn7612(m, d, o, n)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn11761(m, Q, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = p
	q = c + 4
	m.StepsLeft = a - 1
	S = Fn7614(m, d, p, q)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S <= 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	g = Fn11757(m, U, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	W = Fn7614(m, d, g, q)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn8450(m, d)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	aa = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6433(m, Z, aa, ab)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = 1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
b:
	r = 0
	ad = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn11761(m, ad, 9076928, r)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8450(m, d)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = r
	goto c
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8598614)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11755(m, 33, 524294, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	k = 0
	goto f
g:
	l = 0
	goto h
}
func Fn8820(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, c, i, j, u, v, e, k, l, w, x, y, z, A, B int32
	var n, C, o, p, f, D, E, F, q, G, H, I, J, K, L, r int32
	var N, O, g, P, Q, s, R, S, T, U, V, W, h int32
	_ = V
	d = 0
	t = m.G0
	c = t - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	i = c + 12
	j = c + 8
	if i != 0 {
		goto e
	}
f:
	if j != 0 {
		goto g
	}
h:
	e = c + 28
	k = c + 16
	if e != 0 {
		goto i
	}
j:
	if k != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	n = Fn8062(m, z, A, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	if n == 0 {
		h = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = c + 20
	if p == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if f == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D != 0 {
		goto m
	}
c:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8406610)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn11755(m, 16, 786690, q, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 0
d:
	if g == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	V = Fn8248(m, l0, 408, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = 1
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = x
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	goto l
a:
	m.StepsLeft = b
	return 0
m:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	I = Fn8151(m, f, H, o, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = O + o
		g = f
		goto d
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8406610)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = b - 1
	Fn11755(m, 16, 524304, r, r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 0
	goto d
n:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8732404)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = b - 1
	Fn11755(m, 16, 142, s, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn8132(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = d
	goto b
}
func Fn8920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, k, l, n, o, p, e, q, r, s, d, t, u, v, f int32
	var g, w, x, y, z, h, A, B, C, D, E, F, G, H, I, i int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	k = j&237 | l6<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(k)
	if l3 != 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if u&4 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = 2
	if uint32(f) < uint32(v-f) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+32, l0, g)
b:
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	H = Fn8914(m, l0, l5)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = H
f:
	m.StepsLeft = b
	return i
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l == 1 {
		goto b
	}
	if uint32(l4) <= 16 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8417640)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 109, e, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
i:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	s = r | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(s)
	d = 0
	t = base.B2i32(l4 == d)
	if t == d {
		goto j
	}
k:
	if l4 == d {
		goto b
	}
	base.MemoryCopy(m, l0, l3, l4)
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l4 == n {
		goto i
	}
	goto h
a:
	m.StepsLeft = b
	return 0
j:
	base.MemoryCopy(m, l0+32, l3, l4)
	goto k
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if w&32 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l2
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		i = c
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	G = F | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(G)
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 == x {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8625488)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 105, h, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn9075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, F, d, f, G, n, g, o, H, p, q, e, I, J, K, L int32
	var N, O, P, Q, R, r, S, s, T, t, h, u, U, v, w, i int32
	var V, W, X, x, Y, y, Z, aa, ab, ac, ad, z, j, A, ae, B int32
	var C, k, af, ag, ah, D, ai, E, aj, ak, al, c int32
	l = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	f = 1
	if l1 == l {
		c = f
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	if G == 0 {
		c = f
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		goto c
	}
	g = l1
	o = n
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn24546(m, 8658419, o)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto h
	}
	p = g + 20
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	if q != 0 {
		g = p
		o = q
		goto g
	}
c:
	e = 0
i:
	if e == 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if I&1 != 0 {
		c = f
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if J == 5 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, r, 8492529)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 103, s, s)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = r
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == 0 {
		goto e
	}
	h = l1
	u = t
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	U = Fn24546(m, 8785942, u)
	b = m.M
	a = m.StepsLeft
	if U == 0 {
		goto m
	}
	v = h + 20
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w != 0 {
		h = v
		u = w
		goto l
	}
e:
	i = 0
n:
	if i != 0 {
		goto o
	}
p:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto f
	}
	j = l1
	A = z
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ae = Fn24546(m, 8605781, A)
	b = m.M
	a = m.StepsLeft
	if ae == 0 {
		goto r
	}
	B = j + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		j = B
		A = C
		goto q
	}
f:
	k = 0
s:
	if k != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = -1
	c = 1
	goto b
h:
	e = g
	goto i
j:
	K = *(*int32)(unsafe.Add(b, uint32(e)+8))
	L = *(*int32)(unsafe.Add(b, uint32(e)+12))
	N = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	O = *(*int32)(unsafe.Add(b, uint32(N)+12))
	m.StepsLeft = a - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, K, L)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto d
	}
	goto k
a:
	m.StepsLeft = a
	return 0
m:
	i = h
	goto n
o:
	m.StepsLeft = a - 1
	V = Fn6724(m, i, d+12)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(b, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	ac = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, l0, aa)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto p
v:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, x, 8492529)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 103, y, y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = x
	goto b
r:
	k = j
	goto s
t:
	m.StepsLeft = a - 1
	af = Fn6724(m, k, d+8)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(b, uint32(d)+8))
	al = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if ak != al {
		c = 0
		goto b
	}
	goto u
w:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, D, 8492529)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 103, E, E)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = D
	goto b
}
func Fn9317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ax, k, b, ay, u, v, w, x, y, z, A, B, C, D, E, F int32
	var G, l, n, H, e, o, I, J, K, L, f, N, O, P, Q, R int32
	var g, S, T, h, U, V, W, X, i, Y, Z, aa, ab, d, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, p, q, r, az, aA, aB, j, s, aw, t int32
	ax = m.G0
	k = 16
	b = ax - k
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(l7)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+7)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+6)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+3)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(B)
	C = 8
	D = 24
	E = x | w<<(uint(C)%32) | v<<(uint(k)%32) | u<<(uint(D)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = B | A<<(uint(C)%32) | z<<(uint(k)%32) | y<<(uint(D)%32)
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = ay & 7
	if l2 == 0 {
		t = G
	} else {
		l = l0
		n = l1
		H = l2
		e = G
		o = 0
		I = E
		J = F
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			if e == 0 {
				K = *(*int32)(unsafe.Add(a, uint32(b)))
				L = *(*int32)(unsafe.Add(a, uint32(b)+4))
				f = 4
				N = 252645135
				O = (K ^ int32(uint32(L)>>(uint(f)%32))) & N
				P = O<<(uint(f)%32) ^ L
				Q = 65535
				R = K ^ O
				g = 16
				S = P&Q ^ int32(uint32(R)>>(uint(g)%32))
				T = S ^ P
				h = 2
				U = S<<(uint(g)%32) ^ R
				V = 858993459
				W = (int32(uint32(T)>>(uint(h)%32)) ^ U) & V
				X = W ^ U
				i = 8
				Y = W<<(uint(h)%32) ^ T
				Z = 16711935
				aa = (int32(uint32(X)>>(uint(i)%32)) ^ Y) & Z
				ab = aa ^ Y
				d = 1
				ac = aa<<(uint(i)%32) ^ X
				ad = 1431655765
				ae = (int32(uint32(ab)>>(uint(d)%32)) ^ ac) & ad
				*(*int32)(unsafe.Add(a, uint32(b))) = ae ^ ac
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae<<(uint(d)%32) ^ ab
				m.StepsLeft = c - 1
				Fn9292(m, b, l3, d)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn9292(m, b, l4, 0)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn9292(m, b, l5, d)
				a = m.M
				c = m.StepsLeft
				af = *(*int32)(unsafe.Add(a, uint32(b)))
				ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
				ah = (af ^ int32(uint32(ag)>>(uint(d)%32))) & ad
				ai = ah ^ af
				aj = ah<<(uint(d)%32) ^ ag
				ak = (int32(uint32(ai)>>(uint(i)%32)) ^ aj) & Z
				al = ak ^ aj
				am = ak<<(uint(i)%32) ^ ai
				an = (int32(uint32(al)>>(uint(h)%32)) ^ am) & V
				ao = an<<(uint(h)%32) ^ al
				ap = am ^ an
				aq = ao&Q ^ int32(uint32(ap)>>(uint(g)%32))
				ar = aq ^ ao
				as = aq<<(uint(g)%32) ^ ap
				at = (int32(uint32(ar)>>(uint(f)%32)) ^ as) & N
				*(*int32)(unsafe.Add(a, uint32(b))) = at ^ as
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = at<<(uint(f)%32) ^ ar
				au = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
				av = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
				p = o + 1
				q = au
				r = av
			} else {
				p = o
				q = I
				r = J
			}
			az = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+e))))
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
			aB = az ^ aA
			*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aB)
			j = 1
			s = (e + j) & 7
			aw = H - j
			if aw != 0 {
				l = l + j
				n = n + j
				H = aw
				e = s
				o = p
				I = q
				J = r
				continue
			}
			break
			break
		}
		if p == 0 {
			t = s
		} else {
			*(*int32)(unsafe.Add(a, uint32(l6)+4)) = q
			*(*int32)(unsafe.Add(a, uint32(l6))) = r
			t = s
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = t
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn9866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, P, c, q, Q, r, f, s, R, t, u, g, S, T, v, h int32
	var w, U, x, y, i, z, V, W, X, Y, A, Z, aa, B, j, C int32
	var ab, D, E, k, F, ac, ad, ae, af, ag, ah, G, l, H, ai, I int32
	var J, n, aj, ak, K, o, L, al, N, O, p, am, an, d int32
	e = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	q = 1
	if l1 == e {
		d = q
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Q == 0 {
		d = q
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto c
	}
	f = l1
	s = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn24546(m, 8636187, s)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto l
	}
	t = f + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		f = t
		s = u
		goto k
	}
c:
	g = 0
m:
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	S = Fn6724(m, g, l0+12)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		goto d
	}
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto e
	}
	h = l1
	w = v
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	U = Fn24546(m, 8398394, w)
	b = m.M
	a = m.StepsLeft
	if U == 0 {
		goto o
	}
	x = h + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		h = x
		w = y
		goto n
	}
e:
	i = 0
p:
	if i != 0 {
		goto q
	}
r:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	if B == 0 {
		goto f
	}
	j = l1
	C = B
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ab = Fn24546(m, 8735114, C)
	b = m.M
	a = m.StepsLeft
	if ab == 0 {
		goto t
	}
	D = j + 20
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	if E != 0 {
		j = D
		C = E
		goto s
	}
f:
	k = 0
u:
	if k != 0 {
		goto v
	}
w:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	if G == 0 {
		goto g
	}
	l = l1
	H = G
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ai = Fn24546(m, 8428657, H)
	b = m.M
	a = m.StepsLeft
	if ai == 0 {
		goto y
	}
	I = l + 20
	J = *(*int32)(unsafe.Add(b, uint32(I)))
	if J != 0 {
		l = I
		H = J
		goto x
	}
g:
	n = 0
z:
	if n == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	aj = Fn6724(m, n, l0+16)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto h
	}
	d = 0
	goto a
l:
	g = f
	goto m
b:
	m.StepsLeft = a
	return 0
o:
	i = h
	goto p
q:
	z = 0
	m.StepsLeft = a - 1
	V = Fn6739(m, i, c+12, z, c+8)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		d = z
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11761(m, X, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	A = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = A
	Z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = Z
	aa = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = aa
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = A
	goto r
t:
	k = j
	goto u
v:
	F = 0
	m.StepsLeft = a - 1
	ac = Fn6739(m, k, c+12, F, c+8)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		d = F
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11761(m, ae, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = ag
	ah = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = ah
	goto w
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(b, uint32(l1)))
	if K == 0 {
		goto i
	}
	o = l1
	L = K
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	al = Fn24546(m, 8675478, L)
	b = m.M
	a = m.StepsLeft
	if al == 0 {
		goto B
	}
	N = o + 20
	O = *(*int32)(unsafe.Add(b, uint32(N)))
	if O != 0 {
		o = N
		L = O
		goto A
	}
i:
	p = 0
C:
	if p == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	am = Fn6724(m, p, l0+4)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am != 0 {
		goto j
	}
	d = 0
	goto a
y:
	n = l
	goto z
j:
	d = 1
	goto a
B:
	p = o
	goto C
}
func Fn10008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ao, c, ap, D, aq, ar, E, as, at, F, G, H, I, au, e int32
	var J, K, L, av, aw, ax, ay, N, i, f, O, j, P, k, az, l int32
	var aA, Q, aB, aC, R, aD, aE, S, aF, aG, r, s, t, T, u, v int32
	var U, V, aH, aI, W, w, X, Y, Z, aa, aJ, aK, ab, n, g, ac int32
	var o, ad, p, aL, q, aM, ae, aN, aO, af, aP, aQ, ag, aR, aS, x int32
	var y, z, ah, A, B, ai, aj, aT, aU, ak, C, al, am, an, d int32
	h = 0
	ao = m.G0
	c = ao + -64
	m.G0 = c
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	D = l1 & 3
	if D == h {
		goto d
	}
	if l3 != ap {
		goto e
	}
	if l1&2 != 0 {
		goto f
	}
	I = 1
	if l1&I == 0 {
		e = I
		goto c
	}
g:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	e = base.B2i32(au != 0)
c:
	if D != 3 {
		goto h
	}
	if 2 <= uint32(l2) {
		goto i
	}
	if e == 0 {
		d = h
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l2&1 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7371(m, c, aa)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
k:
	ab = l0 + 9
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = 0
	if n == g {
		goto l
	}
	ac = n & 3
	if 4 <= uint32(n) {
		goto m
	}
	z = g
	ah = g
n:
	A = ab + z
	B = c + z
	ai = ah
	aj = ac
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ak = aT ^ aU | ai
	C = 1
	al = aj - C
	if al != 0 {
		A = A + C
		B = B + C
		ai = ak
		aj = al
		goto o
	}
	am = ak
p:
	an = am & 255
q:
	d = base.B2i32(an == 0)
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
d:
	d = 1
	goto a
e:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8677171)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	E = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 173, E, E)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		d = h
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	F = 1
	G = at & F
	if l1&F == 0 {
		e = G
		goto c
	}
	H = 0
	if G == H {
		e = H
		goto c
	}
	goto g
h:
	d = e
	goto a
i:
	if e == 0 {
		d = h
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 == 2 {
		goto r
	}
	m.StepsLeft = b - 1
	ax = Fn8370(m, L, c, K, J)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == 0 {
		d = 0
		goto a
	}
s:
	N = l0 + 9
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = 0
	if i == f {
		goto t
	}
	O = i & 3
	if 4 <= uint32(i) {
		goto u
	}
	t = f
	T = f
v:
	u = N + t
	v = c + t
	U = T
	V = O
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	W = aH ^ aI | U
	w = 1
	X = V - w
	if X != 0 {
		u = u + w
		v = v + w
		U = W
		V = X
		goto w
	}
	Y = W
x:
	Z = Y & 255
y:
	d = base.B2i32(Z == 0)
	goto a
r:
	m.StepsLeft = b - 1
	av = Fn7341(m, L, c, K, J)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av != 0 {
		goto s
	}
	d = 0
	goto a
t:
	Z = 0
	goto y
u:
	j = f
	P = f
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = N + j
	az = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = c + j
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Q = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k+Q))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l+Q))))
	R = 2
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(k+R))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l+R))))
	S = 3
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k+S))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l+S))))
	r = P | (az ^ aA) | (aB ^ aC) | (aD ^ aE) | (aF ^ aG)
	s = j + 4
	if i&-4 != s {
		j = s
		P = r
		goto z
	}
	if O == 0 {
		Y = r
		goto x
	}
	t = s
	T = r
	goto v
j:
	m.StepsLeft = b - 1
	Fn7343(m, c, aa)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto k
l:
	an = 0
	goto q
m:
	o = g
	ad = g
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = ab + o
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = c + o
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ae = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p+ae))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q+ae))))
	af = 2
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p+af))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q+af))))
	ag = 3
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p+ag))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(q+ag))))
	x = ad | (aL ^ aM) | (aN ^ aO) | (aP ^ aQ) | (aR ^ aS)
	y = o + 4
	if n&-4 != y {
		o = y
		ad = x
		goto A
	}
	if ac == 0 {
		am = x
		goto p
	}
	z = y
	ah = x
	goto n
}
func Fn10171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, e, r, s, t, u, v, h, i, w, x, y, j, k, z int32
	var A, B, c, l, C, D, n, o, E, F, G, f, H, I, J, p int32
	var q, K, L, N int32
	var O int64
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v
	h = 1 - g
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h * w
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x * h
	y = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	j = y
	k = d + 12
c:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	m.StepsLeft = b - 1
	A = Fn6913(m, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l != 1 {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = O
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	p = f + 4
	q = J
f:
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	m.StepsLeft = b - 1
	L = Fn6913(m, q, l1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return base.B2i32(L != 0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	j = t
	k = e + 4
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 0
e:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D
	n = 1 - l
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n * E
	F = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F * n
	G = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	p = c + 12
	q = G
	goto f
}
func Fn10278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, r, s, t, u, i, v, j, w, k, x, l, y, z, n int32
	var A, o, B, p, C, D, e, f, g, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, h, T, U, c int32
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch r {
	case 0:
		goto e
	case 1:
		goto f
	default:
		c = 0
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 == 0 {
		goto g
	}
	if uint32(l3) < uint32(i) {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, n, 8666145)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 128, o, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = n
	goto b
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	m.StepsLeft = b - 1
	t = Fn10279(m, l0, l1, l2, l3, s&1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = t
		goto b
	}
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	c = 1
	goto b
h:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, j, 8666293)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 106, k, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = j
	goto b
k:
	p = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if p == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	C = Fn6510(m, p)
	a = m.M
	b = m.StepsLeft
	D = base.I32_div_s(C+7, int32(8))
	e = D
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	f = 0
	m.StepsLeft = b - 1
	g = Fn6438(m, e, 9076928, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		c = f
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn10279(m, l0, g, d+12, e, 1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		h = f
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 1 {
		goto n
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	h = 1
c:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn6441(m, g, T, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = h
	goto b
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y != 0 {
		goto k
	}
	goto j
l:
	e = -1
	goto m
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Q = Fn8317(m, l1, I, g, J, K, L, N, O, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		h = f
		goto c
	}
	goto d
	goto d
}
func Fn10544(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, c, r, e, g, s, h, d, t, u, v, i, w, f, x int32
	var y, z, A, j, k, B, l, C, n, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T int32
	var o int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn6312(m, l0, 364)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+332)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto d
	}
	h = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if d != 0 {
		goto f
	}
	i = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = i
	w = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if w != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if l == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	m.StepsLeft = b - 1
	n = Fn6312(m, l, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = n
	if n == 0 {
		goto b
	}
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	E = *(*int32)(unsafe.Add(a, uint32(c)+336))
	m.StepsLeft = b - 1
	Fn8450(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+332))
	m.StepsLeft = b - 1
	Fn8445(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn11761(m, I, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+344))
	m.StepsLeft = b - 1
	Fn11761(m, K, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn8132(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+352))
	m.StepsLeft = b - 1
	Fn6511(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+356))
	m.StepsLeft = b - 1
	Fn6511(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11761(m, c, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
d:
	g = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = g + 1
	if base.B2i32(0 < g) == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = s
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if t == 0 {
		goto m
	}
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	i = v
	goto g
m:
	u = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = u + 1
	goto n
h:
	m.StepsLeft = b - 1
	f = Fn8449(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = f
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	m.StepsLeft = b - 1
	z = Fn8464(m, f, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	goto i
j:
	m.StepsLeft = b - 1
	k = Fn6309(m, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	if k == 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = b
	return c
}
func Fn10653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, E, e, F, G, H, s, I, J, K, L, h, j, N, k, O int32
	var t, u, P, v, w, Q, f, x, R, S, l, T, U, V, y, W int32
	var X, Y, Z, aa, ab, ac, i, ad, ae, af, c, n, ag, o, z, A int32
	var B, p, ah, ai, aj, ak, q, r, al, C, D, am, an, g int32
	d = 0
	E = m.G0
	e = E - 32
	m.G0 = e
	if l0 == d {
		g = d
		goto b
	}
	if l1 == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	h = K
	j = L
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	m.StepsLeft = b - 1
	k = Fn6296(m, N)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b - 1
	t = Fn6296(m, O)
	a = m.M
	b = m.StepsLeft
	if k != t {
		v = t
		goto i
	}
	u = 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if P != 0 {
		h = h + u
		j = j + u
		goto h
	}
	v = k
i:
	if k-v != 0 {
		g = d
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn10223(m, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	if w == 0 {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = 0
	f = e + 4
	x = l0 + 324
	m.StepsLeft = b - 1
	R = Fn6708(m, f, x, 256)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto e
	}
	l = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+144))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	y = V - 1460
	if 11 < uint32(y) {
		i = l
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[38])))
	m.StepsLeft = b - 1
	X = Fn9732(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		i = l
		goto c
	}
	m.StepsLeft = b - 1
	Z = Fn9727(m, f, -1, W, 11)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		i = l
		goto c
	}
	m.StepsLeft = b - 1
	ab = Fn9733(m, f)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = base.B2i32(ab != 0)
c:
	if i == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ad = Fn6711(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto k
	}
e:
	m.StepsLeft = b - 1
	Fn6716(m, e+4)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	am = Fn10657(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = am
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return g
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8450858)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = b - 1
	Fn11755(m, 57, 114, s, s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		g = d
		goto b
	}
a:
	m.StepsLeft = b
	return 0
k:
	c = e + 4
	n = l0 + 580
	if n == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
l:
	o = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z == o {
		goto m
	}
	p = z
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ah&1 != 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = p + ak
f:
	r = q
p:
	m.StepsLeft = b - 1
	Fn6716(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	D = base.B2i32(C == 0)
	if D|D != 0 {
		goto d
	}
	base.MemoryCopy(m, x, r, C)
	goto d
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == 0 {
		q = o
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		q = o
		goto f
	}
	p = B
	goto n
o:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = p + ai - aj
	goto p
}
func Fn10875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, j, r, s, t, u, v, w, k, l, e, x, y, z, A int32
	var B, C, D, E, F, G, n, o, g, H, h, I, J, i, p, K int32
	var L, N, f, O, d int32
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	j = -1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	r = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	if r != 0 {
		goto d
	}
	if l4 == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(b, uint32(l6)+4))
	m.StepsLeft = a - 1
	D = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, C, c+4, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	G = *(*int32)(unsafe.Add(b, uint32(c)+4))
	n = F
	o = G
g:
	m.StepsLeft = a - 1
	g = Fn11109(m, l1, l2, o, n, l5, l6)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
	i = 0
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	K = *(*int32)(unsafe.Add(b, uint32(c)))
	switch K - 6 {
	case 0:
		goto i
	default:
		f = i
	case 10:
		goto j
	}
c:
	m.StepsLeft = a - 1
	Fn7904(m, g)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = -1
	if l4 != 0 {
		goto k
	}
	k = j
	l = 0
l:
	m.StepsLeft = a - 1
	e = Fn11108(m, l1, l2, l, k, l5, l6)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	z = Fn10820(m, l0, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7921(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = z
	goto b
k:
	s = *(*int32)(unsafe.Add(b, uint32(l6)+4))
	m.StepsLeft = a - 1
	t = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, s, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = v
	l = w
	goto l
a:
	m.StepsLeft = a
	return 0
n:
	d = 0
	goto b
m:
	m.StepsLeft = a - 1
	Fn7921(m, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	goto b
e:
	n = -1
	o = 0
	goto g
f:
	d = 0
	goto b
h:
	h = 0
	m.StepsLeft = a - 1
	I = Fn7175(m, 3733, 8823893, l0, g, h, h, h)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = I
	goto c
j:
	m.StepsLeft = a - 1
	Fn6432(m, p)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = i
	goto c
i:
	m.StepsLeft = a - 1
	Fn6563(m, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = i
	goto c
}
func Fn11121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, p, c, q, r, s, t, f, u, v, g, w, x, h, i, j int32
	var y, z, k, A, B, C, l, D, E, F, n, G, e, H, I, o int32
	var J int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if p == -1330253538 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8552988)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11755(m, 9, 116, o, o)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	c = d + 4
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch q - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8552988)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11755(m, 9, 133, n, n)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return e
g:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d + 24
	e = 1
	goto b
h:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8552988)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11755(m, 9, 131, l, l)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = x
	h = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l3))) = h
	i = 0
	if 102400 < uint32(h) {
		e = i
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 10240 < uint32(j) {
		e = i
		goto b
	}
	if base.B2i32(w == 0)|j != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8552988)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11755(m, 9, 121, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto h
	}
	g = 1
	goto c
e:
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r != 1 {
		g = 0
		goto c
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8552988)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11755(m, 9, 132, f, f)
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
}
func Fn11438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var P, c, g, Q, s, i, t, R, u, v, j, S, T, U, V, w int32
	var k, x, W, y, z, l, X, Y, Z, aa, A, n, B, ab, C, D int32
	var d, ac, ad, ae, af, ag, o, ah, E, p, F, ai, G, H, e, aj int32
	var ak, al, am, an, ao, I, q, J, ap, K, L, r, aq, ar, h, as int32
	var N, at, O, au, f int32
	P = m.G0
	c = P - 16
	m.G0 = c
	g = 1
	if l1 == 0 {
		f = g
		goto c
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Q == 0 {
		f = g
		goto c
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto e
	}
	i = l1
	t = s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn24546(m, 8605781, t)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto m
	}
	u = i + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		i = u
		t = v
		goto l
	}
e:
	j = 0
n:
	if j == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	S = Fn6724(m, j, c+12)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	V = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if U == V {
		goto f
	}
	h = 105
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, N, 8493346)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, h, O, O)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = N
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	h = 103
	goto d
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		goto g
	}
	k = l1
	x = w
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	W = Fn24546(m, 8605788, x)
	b = m.M
	a = m.StepsLeft
	if W == 0 {
		goto p
	}
	y = k + 20
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 0 {
		k = y
		x = z
		goto o
	}
g:
	l = 0
q:
	if l == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	X = Fn6724(m, l, c+12)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	aa = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if Z == aa {
		goto h
	}
	h = 109
	goto d
m:
	j = i
	goto n
a:
	m.StepsLeft = a
	return 0
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if A == 0 {
		goto i
	}
	n = l1
	B = A
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ab = Fn24546(m, 8796389, B)
	b = m.M
	a = m.StepsLeft
	if ab == 0 {
		goto s
	}
	C = n + 20
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	if D != 0 {
		n = C
		B = D
		goto r
	}
i:
	d = 0
t:
	if d != 0 {
		goto u
	}
v:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	if E == 0 {
		goto j
	}
	p = l1
	F = E
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ai = Fn24546(m, 8402777, F)
	b = m.M
	a = m.StepsLeft
	if ai == 0 {
		goto x
	}
	G = p + 20
	H = *(*int32)(unsafe.Add(b, uint32(G)))
	if H != 0 {
		p = G
		F = H
		goto w
	}
j:
	e = 0
y:
	if e != 0 {
		goto z
	}
A:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	if I == 0 {
		goto k
	}
	q = l1
	J = I
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ap = Fn24546(m, 8593577, J)
	b = m.M
	a = m.StepsLeft
	if ap == 0 {
		goto C
	}
	K = q + 20
	L = *(*int32)(unsafe.Add(b, uint32(K)))
	if L != 0 {
		q = K
		J = L
		goto B
	}
k:
	r = 0
D:
	if r == 0 {
		f = g
		goto c
	}
	m.StepsLeft = a - 1
	aq = Fn6724(m, r, l0+84)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		f = g
		goto c
	}
	goto b
p:
	l = k
	goto q
s:
	d = n
	goto t
u:
	ac = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if ac != 5 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(b, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(b, uint32(d)+12))
	af = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	ag = *(*int32)(unsafe.Add(b, uint32(af)+12))
	m.StepsLeft = a - 1
	o = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, l0, ad, ae)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	if o == 0 {
		h = 115
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+672)) = o
	goto v
x:
	e = p
	goto y
z:
	aj = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if aj != 5 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(b, uint32(e)+8))
	al = *(*int32)(unsafe.Add(b, uint32(e)+12))
	am = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	an = *(*int32)(unsafe.Add(b, uint32(am)+16))
	m.StepsLeft = a - 1
	m.T0[an].(func(*base.Module, int32, int32, int32))(m, l0, ak, al)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto A
C:
	r = q
	goto D
}
func Fn11955(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var I, c, r, J, s, e, i, j, K, L, N, k, t, O, u, v int32
	var P, w, x, Q, y, f, l, n, R, S, T, o, U, z, A, V int32
	var B, W, C, X, D, g, p, q, Y, Z, aa, h, ab, ac, ad, E int32
	var F, ae, G, H, af, ag, ah, d int32
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 3 < I {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	s = J
i:
	if 0 < s {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Q
m:
	if y <= 0 {
		goto c
	}
	f = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = 0
	if base.B2i32(l == n)|base.B2i32(f < n) != 0 {
		o = n
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if R <= f {
		o = 0
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S+f<<2)))
	o = T
d:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if U != 1 {
		goto o
	}
	d = 4
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
b:
	m.StepsLeft = b
	return
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 < W {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	D = X
q:
	if 0 < D {
		goto r
	}
s:
	H = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if af != 0 {
		d = H
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ag != 0 {
		d = H
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah == 2 {
		goto b
	}
	d = 0
	goto a
h:
	s = -1
	goto i
j:
	e = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = 0
	if base.B2i32(i == j)|base.B2i32(e < j) != 0 {
		k = j
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if K <= e {
		k = 0
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L+e<<2)))
	k = N
e:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	switch t - 3 {
	case 0:
		goto u
	case 1:
		d = t
		goto a
	default:
	}
f:
	u = e + 1
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P
w:
	if u < w {
		e = u
		goto t
	}
	goto k
u:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 < O {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto f
v:
	w = -1
	goto w
l:
	y = -1
	goto m
o:
	z = f + 1
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A == 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	B = V
y:
	if z < B {
		f = z
		goto n
	}
	goto c
x:
	B = -1
	goto y
z:
	d = 3
	goto a
p:
	D = -1
	goto q
r:
	g = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = 0
	if base.B2i32(p == q)|base.B2i32(g < q) != 0 {
		h = q
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if Y <= g {
		h = 0
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+g<<2)))
	h = aa
g:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	switch ab {
	case 0:
		goto B
	default:
	case 3, 4:
		goto z
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
D:
	E = g + 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ae
F:
	if E < G {
		g = E
		goto A
	}
	goto s
B:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		goto D
	}
	goto C
E:
	G = -1
	goto F
}
func Fn12029(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t, c, h, u, i, v, j, w, k, l, n, o, x, y, p int32
	var z, q, A, B, e, C, D, E, F, r, G, f, H, I, J, K int32
	var d, L, N, O, P, Q, R, s, S, T, U, V, W int32
	_, _, _, _ = E, J, N, Q
	g = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto c
	}
	j = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 7 {
		goto d
	}
	k = 9
	l = j
	n = 6
	o = 1
e:
	m.StepsLeft = b - 1
	Fn691(m, k, o, 0, n, l)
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
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = y - 8
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	e = Fn4554(m, B, 8615015, 3)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	E = Fn524(m, D, 8812901, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
c:
	i = 1
	m.StepsLeft = b - 1
	Fn690(m, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		k = h
		l = g
		n = g
		o = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	q = 0
	m.StepsLeft = b - 1
	Fn4523(m, q, 8591194, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	f = Fn7116(m, r+16, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn11813(m, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn6329(m, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	s = c + 12
	if s != 0 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, _consts[40]))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn815(m, T, U, 8754355, 2, d+588, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C == 6 {
		goto i
	}
	goto h
j:
	I = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	J = Fn524(m, I, 8590823, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
k:
	P = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	Q = Fn524(m, P, 8590823, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
l:
	S = *(*int32)(unsafe.Add(a, uint32(d)+584))
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	goto m
}
func Fn12049(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, y, c, z, A, B, C, g, D, r, E, j, e, f, k, s int32
	var t, F, l, G, d, H, I, u, J, K, L, n, N, O, v, P int32
	var Q, R, o, h, S, T, U, V, W, X, w, x, Y, p, q, Z int32
	var aa, ab int32
	i = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 8
	m.StepsLeft = a - 1
	A = Fn728(m, z, 8527722, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	g = Fn5032(m, C+1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	E = *(*int32)(unsafe.Add(b, uint32(c)+8))
	j = E
	e = g
	f = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	switch k - 10 {
	case 0, 3:
		goto e
	case 1, 2:
		goto f
	default:
	}
	if k == 0 {
		goto g
	}
f:
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(k)
	s = e + 1
	t = f
h:
	j = j + 1
	e = s
	f = t
	goto d
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn8246(m, p)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
j:
	if q != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn12042(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	if r == f {
		goto m
	}
	m.StepsLeft = a - 1
	d = Fn12005(m, g, r-f)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)))
	L = *(*int32)(unsafe.Add(b, uint32(K)))
	m.StepsLeft = a - 1
	n = Fn7427(m, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	R = *(*int32)(unsafe.Add(b, uint32(d)))
	o = 0
	m.StepsLeft = a - 1
	h = Fn8448(m, n, o, o, o)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if h == 0 {
		w = -1
		goto p
	}
	m.StepsLeft = a - 1
	T = Fn7618(m, 57179864, d+4, Q, R, h)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(h)+20))
	m.StepsLeft = a - 1
	Fn8425(m, V)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8450(m, h)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = T
p:
	x = base.B2i32(0 < w)
q:
	m.StepsLeft = a - 1
	Fn7830(m, d)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = n
	q = x
	goto c
g:
	F = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(F)
	goto l
e:
	s = e
	t = f + 1
	goto h
m:
	l = 0
	m.StepsLeft = a - 1
	Fn24279(m, l, 2, 8902149, l)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = l
	q = i
	goto c
n:
	m.StepsLeft = a - 1
	Fn12042(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn24279(m, u, 2, 8902163, u)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 0
	q = i
	goto c
o:
	m.StepsLeft = a - 1
	Fn12042(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn24279(m, v, 2, 8405717, v)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = i
	goto q
i:
	m.StepsLeft = a - 1
	Fn4984(m, g)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
}
func Fn12055(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, P, w, Q, x, c, y, k, d, g, R, z, A, l, n, B int32
	var C, S, T, D, h, E, i, F, U, V, G, W, o, H, X, I int32
	var J, K, Y, p, q, r, s, t, Z, j, f, u, aa, L, v, ab int32
	var N, ac, ad, ae, O, af int32
	e = 0
	P = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if P != 2 {
		goto f
	}
	c = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 8 {
		goto g
	}
	G = y
h:
	if G&255 == 6 {
		goto i
	}
	o = 1
	m.StepsLeft = a - 1
	H = Fn708(m, c, o)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if H == 0 {
		goto j
	}
	I = H
k:
	j = 0
	f = I
b:
	m.StepsLeft = a - 1
	u = Fn11828(m, j, f, 1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if u == 0 {
		goto l
	}
	L = 0
	m.StepsLeft = a - 1
	v = Fn11838(m, l0 - -64, 1, L, L, 2)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if v == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	N = Fn7932(m, u, v)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if N < 0 {
		goto n
	}
o:
	m.StepsLeft = a - 1
	Fn8246(m, v)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	O = N
p:
	if f != 0 {
		goto q
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = O
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn691(m, q, s, p, t, r)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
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
	Q = m.ExcPending
	if Q == 0 {
		x = 0
		p = x
		q = 1
		r = e
		s = e
		t = x
		goto c
	}
a:
	m.StepsLeft = a
	return
j:
	J = 0
	K = *(*int32)(unsafe.Add(b, _consts[41]))
	if K == J {
		goto r
	}
	Y = *(*int32)(unsafe.Add(b, uint32(K)+4))
	p = Y + 16
	q = 5
	r = c
	s = o
	t = 0
	goto c
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	d = *(*int32)(unsafe.Add(b, _consts[41]))
	if d == 0 {
		j = k
		f = e
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(k)+16))
	if g == d {
		j = k
		f = e
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if R&1 != 0 {
		goto s
	}
	D = g
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(D)+8))
	E = base.B2i32(h == d)
	if h == d {
		i = E
		goto d
	}
	if h != 0 {
		D = h
		goto t
	}
	i = E
d:
	F = i
u:
	if F != 0 {
		goto v
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	G = V
	goto h
s:
	z = *(*int32)(unsafe.Add(b, uint32(g)+272))
	if z == 0 {
		goto w
	}
	A = z + 1
	l = 0
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = A - 1
	B = 0
	C = base.B2i32(n != B)
	if n == B {
		i = C
		goto d
	}
	S = *(*int32)(unsafe.Add(b, uint32(g)+288))
	T = *(*int32)(unsafe.Add(b, uint32(S+l)))
	if T != d {
		A = n
		l = l + 4
		goto x
	}
	i = C
	goto d
w:
	F = 0
	goto u
v:
	U = *(*int32)(unsafe.Add(b, uint32(c)))
	j = U
	f = e
	goto b
i:
	W = *(*int32)(unsafe.Add(b, uint32(c)))
	I = W
	goto k
r:
	p = J
	q = 9
	r = c
	s = o
	t = 34
	goto c
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = -1
	m.StepsLeft = a
	return
m:
	O = -1
	goto p
n:
	m.StepsLeft = a - 1
	Fn12042(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto o
q:
	m.StepsLeft = a - 1
	Fn7821(m, u)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12058(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, v, Q, w, R, x, c, y, k, d, g, S, z, A, l, n int32
	var B, C, T, U, D, h, E, i, F, V, W, G, X, o, H, Y int32
	var I, J, K, Z, p, q, r, s, t, aa, f, j, u, ab, L, ac int32
	var N, ad, O, ae, P, af, ag, ah, ai int32
	_ = ag
	e = 0
	v = 1
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Q != v {
		goto f
	}
	c = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 8 {
		goto g
	}
	G = y
h:
	if G&255 == 6 {
		goto i
	}
	o = 1
	m.StepsLeft = a - 1
	H = Fn708(m, c, o)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if H == 0 {
		goto j
	}
	I = H
k:
	f = 0
	j = I
b:
	m.StepsLeft = a - 1
	u = Fn11828(m, f, j, 1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if u == 0 {
		goto l
	}
	if f == 0 {
		P = u
		goto e
	}
	m.StepsLeft = a - 1
	N = Fn7822(m, u)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if N != 0 {
		P = N
		goto e
	}
	O = 0
	m.StepsLeft = a - 1
	Fn24279(m, O, 2, 8766541, O)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn691(m, q, s, p, t, r)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	w = 1
	m.StepsLeft = a - 1
	Fn690(m, w, w)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		x = 0
		p = x
		q = v
		r = e
		s = e
		t = x
		goto c
	}
a:
	m.StepsLeft = a
	return
j:
	J = 0
	K = *(*int32)(unsafe.Add(b, _consts[41]))
	if K == J {
		goto m
	}
	Z = *(*int32)(unsafe.Add(b, uint32(K)+4))
	p = Z + 16
	q = 5
	r = c
	s = o
	t = 0
	goto c
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	d = *(*int32)(unsafe.Add(b, _consts[41]))
	if d == 0 {
		f = k
		j = e
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(k)+16))
	if g == d {
		f = k
		j = e
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if S&1 != 0 {
		goto n
	}
	D = g
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(D)+8))
	E = base.B2i32(h == d)
	if h == d {
		i = E
		goto d
	}
	if h != 0 {
		D = h
		goto o
	}
	i = E
d:
	F = i
p:
	if F != 0 {
		goto q
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	G = W
	goto h
n:
	z = *(*int32)(unsafe.Add(b, uint32(g)+272))
	if z == 0 {
		goto r
	}
	A = z + 1
	l = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = A - 1
	B = 0
	C = base.B2i32(n != B)
	if n == B {
		i = C
		goto d
	}
	T = *(*int32)(unsafe.Add(b, uint32(g)+288))
	U = *(*int32)(unsafe.Add(b, uint32(T+l)))
	if U != d {
		A = n
		l = l + 4
		goto s
	}
	i = C
	goto d
r:
	F = 0
	goto p
q:
	V = *(*int32)(unsafe.Add(b, uint32(c)))
	f = V
	j = e
	goto b
i:
	X = *(*int32)(unsafe.Add(b, uint32(c)))
	I = X
	goto k
m:
	p = J
	q = 9
	r = c
	s = o
	t = 34
	goto c
l:
	L = 0
	m.StepsLeft = a - 1
	Fn24279(m, L, 2, 8757770, L)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
e:
	af = *(*int32)(unsafe.Add(b, _consts[41]))
	m.StepsLeft = a - 1
	ag = Fn737(m, l1, af)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(ai-8))) = P
	m.StepsLeft = a
	return
}
func Fn12267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, q, r, s, f, t, d, g, h, i, j, u, v, w int32
	var x, y, z, k, A, B, l, C, D, n, e int32
	o = m.G0
	b = o - 4192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = l3
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p != 47 {
		goto c
	}
d:
	m.StepsLeft = c - 1
	Fn12268(m, b+4172, l1)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+k))) = uint8(A)
	if 2 <= k {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 48965
	*(*int32)(unsafe.Add(a, uint32(b))) = 8707835
	l = 14
	m.StepsLeft = c - 1
	Fn12224(m, l, 8820234, b)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = l
b:
	m.G0 = b + 4192
	m.StepsLeft = c
	return e
c:
	q = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = c - 1
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, b - -64, 4096)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn12268(m, b+4172, b - -64)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto d
	}
a:
	m.StepsLeft = c
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 48959
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8707835
	f = 14
	m.StepsLeft = c - 1
	Fn12224(m, f, 8820234, b+48)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	if g == 0 {
		goto h
	}
	i = g
i:
	if uint32(d) <= 76 {
		goto j
	}
	j = 0
k:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[17]))))
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.StepsLeft = c - 1
	w = Fn24441(m, u+56375288, v)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b+32))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8741103
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48959
	m.StepsLeft = c - 1
	Fn12224(m, 14, 8526681, b+16)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = f
	goto b
h:
	h = 74433188
	*(*int32)(unsafe.Add(a, _consts[16])) = h
	i = h
	goto i
j:
	j = d
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if D != 0 {
		goto m
	}
	n = 0
n:
	e = n
	goto b
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if B == 0 {
		goto l
	}
	goto f
m:
	n = 512
	goto n
}
func Fn12341(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, o, p, c, g, q, r, h, i, s, t, u, v, w, d int32
	var x, j, k, l, y, z, A, n, B, C, D, E, F, G, H, I int32
	var J, K, L, N int32
	_, _ = B, K
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	switch e {
	case 0:
		goto b
	case 1:
		goto e
	default:
	case 6:
		goto f
	}
	f = *(*int32)(unsafe.Add(a, _consts[48]))
	if f != 0 {
		goto g
	}
	c = e
h:
	if int32(1)<<(uint(c)%32)&67 != 0 {
		goto i
	}
	g = 0
j:
	if g != 0 {
		goto d
	}
	if c != 2 {
		goto k
	}
l:
	h = 0
	m.StepsLeft = b - 1
	i = Fn12330(m, l0, h, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 2 {
		d = i
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if t != 0 {
		d = i
		goto c
	}
	u = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 4
	k = 7817
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = k
d:
	l = *(*int32)(unsafe.Add(a, _consts[49]))
	if l == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12533(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn12533(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if E != 4 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	J = 1024
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(J)
	m.StepsLeft = b - 1
	K = Fn12337(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = H
	goto b
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if A != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = b - 1
	B = Fn12330(m, l0, n, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12533(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
		c = p
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	g = base.B2i32(uint32(c) <= 6)
	goto j
c:
	switch d&255 - 10 {
	case 0, 3:
		goto n
	default:
		goto d
	}
o:
	m.StepsLeft = b - 1
	v = Fn12337(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto c
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		goto o
	}
	goto l
n:
	x = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	if d != 0 {
		goto p
	}
	j = 7818
q:
	k = j
	goto m
p:
	j = 7817
	goto q
}
func Fn12545(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, h, f int64
	var i, d, j, q, r, s, t, u, v, w, x, y, z, k, l, c int32
	var n, e, o, A, B, C, D, E, F, G, H, I, J, g int32
	_, _, _, _ = u, w, E, G
	p = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if l1 < p {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
c:
	if l1 == 0 {
		goto e
	}
	h = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	l = l0 + 12
	f = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	if c != 0 {
		goto g
	}
h:
	if c == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	g = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto l
	}
m:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	g = k
	goto b
l:
	d = i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, _consts[50]))
	if q != 0 {
		goto o
	}
p:
	y = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto n
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		u = 57636660
		v = *(*int32)(unsafe.Add(a, _consts[53]))
		*(*int32)(unsafe.Add(a, _consts[53])) = v - s
		w = 57636696
		x = *(*int32)(unsafe.Add(a, _consts[54]))
		*(*int32)(unsafe.Add(a, _consts[54])) = x - 1
		goto p
	}
a:
	m.StepsLeft = b
	return 0
g:
	if f < l1 {
		l = c
		f = f + h
		goto f
	}
	goto h
i:
	g = 0
	goto b
j:
	e = n
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, _consts[50]))
	if A != 0 {
		goto r
	}
s:
	I = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto q
	}
	goto k
r:
	B = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 57636660
	F = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = F - C
	G = 57636696
	H = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = H - 1
	goto s
}
func Fn12550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, A, b, c, w, d, B, C, D, x, y, z int32
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	f = e & 255
	if 0 <= e {
		b = f
		c = 4
	} else {
		g = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
		h = f<<7&16256 | g&127
		if 0 <= g {
			b = h
			c = 5
		} else {
			i = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
			j = i&127 | h<<7
			if 0 <= i {
				b = j
				c = 6
			} else {
				k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
				l = 7
				n = k&127 | j<<(uint(l)%32)
				if 0 <= k {
					b = n
					c = l
				} else {
					o = int32(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
					p = o&127 | n<<7
					if 0 <= o {
						b = p
						c = 8
					} else {
						q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+9)))
						r = q&127 | p<<7
						if 0 <= q {
							b = r
							c = 9
						} else {
							s = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
							t = s&127 | r<<7
							if 0 <= s {
								b = t
								c = 10
							} else {
								u = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
								v = u&127 | t<<7
								if 0 <= u {
									b = v
									c = 11
								} else {
									A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
									b = A&127 | v<<7
									c = 12
								}
							}
						}
					}
				}
			}
		}
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(b) <= uint32(w) {
		z = c + b + 1
	} else {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
		B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		C = *(*int32)(unsafe.Add(a, uint32(B)+40))
		D = base.I32_rem_u_s(b-d, C-4)
		x = d + D
		if uint32(w) < uint32(x) {
			y = d
		} else {
			y = x
		}
		z = c + y + 5
	}
	return z & 65535
}
func Fn12601(m *base.Module, l0 int32, l1 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, n, o, p, q, f, r, g, s, t, k, u, v, h, l int32
	var w, e, x, y, d, i, z, A int32
	var B int64
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	if j == 0 {
		goto e
	}
	v = j - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(v)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h + 16
	if h == 0 {
		goto a
	}
	d = h
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
a:
	m.StepsLeft = c
	return
b:
	x = 62
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + 24
	d = e + 8
	goto f
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = w + 1
	e = l
	goto b
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+316)))
	if uint32(n) <= 1015 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if f != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if g != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = t + 1
d:
	m.StepsLeft = c - 1
	k = Fn12427(m, b, 1016)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto l
	}
	if k == 0 {
		goto a
	}
	e = k
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if o == 0 {
		goto m
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if q == 0 {
		goto d
	}
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = p + 1
	goto d
j:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = r
	l = f
	goto c
k:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = s
	l = g
	goto c
l:
	m.StepsLeft = c
	return
g:
	B = *(*int64)(unsafe.Add(a, uint32(i)))
	if l1 <= B {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	goto h
n:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	A = z & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+26)) = uint16(A)
	goto o
}
func Fn12631(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, e, n, o, i, p, q, r, s, g, t, f, u, v, w int32
	var x, y, z, A, h, B, d, C, j, k, D int32
	_, _, _ = o, r, z
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, _consts[55]))
	if l < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[56]))
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[56])) = n
	o = 57637028
	i = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = i - 1
	p = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[59])) = base.B2i32(i <= p)
	q = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(q) < uint32(c) {
		goto d
	}
e:
	r = 57636664
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	g = s + 1
	*(*int32)(unsafe.Add(a, _consts[61])) = g
	t = *(*int32)(unsafe.Add(a, _consts[62]))
	if uint32(g) <= uint32(t) {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = g
	d = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = C + 4
	m.StepsLeft = b
	return 0
f:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	base.MemoryFill(m, k, j, int32(200))
	m.StepsLeft = b
	return 7
b:
	m.StepsLeft = b - 1
	f = Fn12235(m, base.I64_extend_i32_s(c))
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if f == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(y) < uint32(c) {
		goto g
	}
h:
	z = 57636668
	A = *(*int32)(unsafe.Add(a, _consts[63]))
	h = A + w
	*(*int32)(unsafe.Add(a, _consts[63])) = h
	B = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(h) <= uint32(B) {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = h
	d = f
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[60])) = c
	goto e
c:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, _consts[60])) = c
	goto h
}
func Fn12646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, u, d, v, w, f, x, g, h, i, y, z int32
	var j, k, e, l, A, B, n, C, D, E, F, G, H, I, o, p int32
	var J, K, L int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = *(*int32)(unsafe.Add(a, uint32(s)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d = u + l1<<1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	f = v<<8 | w
	if uint32(t) < uint32(f+l2) {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	i = Fn12682(m, l0, f, l2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if i != 0 {
		goto d
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	j = z - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(j)
	k = j & 65535
	if k == 0 {
		goto e
	}
	o = (k - l1) << 1
	if o != 0 {
		goto f
	}
g:
	p = g + h
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L + 2
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 81462
	*(*int32)(unsafe.Add(a, uint32(c))) = 8575399
	m.StepsLeft = b - 1
	Fn12224(m, 11, 8820234, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 11
		goto a
	}
c:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	goto a
e:
	e = g + h
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(e)+1)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	n = 8
	C = int32(uint32(B) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	E = *(*int32)(unsafe.Add(a, uint32(D)+40))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	G = *(*int32)(unsafe.Add(a, uint32(F)+40))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G - (H + I) - n
	goto a
f:
	base.MemoryCopy(m, d, d+2, o)
	goto g
}
func Fn13305(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, k int64
	var l, u, c, v, n, w, o, x, f, p, g, q, d, r, y, s int32
	var z, t, A, B, C, D, E, F, G, H, I, J int32
	_, _ = E, G
	h = 256
	i = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+52)))
	j = i << 1
	if uint64(j) <= uint64(h) {
		goto e
	}
	e = j
f:
	if i == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[48]))
	if l == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	k = e << 2
	m.StepsLeft = b - 1
	c = Fn12235(m, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	n = base.I32_wrap_i64(k)
	if n == 0 {
		goto c
	}
	base.MemoryFill(m, c, int32(0), n)
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if w == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[49]))
	if o == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	if c != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
e:
	e = h
	goto f
a:
	m.StepsLeft = b
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if p != 0 {
		goto i
	}
	if f == 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, _consts[50]))
	if A != 0 {
		goto l
	}
m:
	I = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	goto h
i:
	g = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(f+g<<2)))
	if q != 0 {
		goto o
	}
p:
	t = g + 1
	if t != p {
		g = t
		goto n
	}
	goto k
o:
	d = q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = c + y&(base.I32_wrap_i64(e)-1)<<2
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	if r != 0 {
		d = r
		goto q
	}
	goto p
l:
	B = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 57636660
	F = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = F - C
	G = 57636696
	H = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = H - 1
	goto m
}
func Fn13358(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, r, s, f, g, t, u, h, v, c, w, x, y, z, A int32
	var B, C, i, D, E, F, G, H, I, j, J, k, K, L, l, N int32
	var n, O, P, Q, R, S, T, U, V, W, X, e, o, Y, p, Z int32
	_, _, _, _ = x, F, T, W
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = f - 12
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if t != 0 {
		goto d
	}
e:
	h = 0
	m.StepsLeft = b - 1
	Fn4523(m, h, 8772025, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	c = f - 16
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	x = Fn12279(m, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn13355(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != -1 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f-8))))
	if u != 0 {
		goto f
	}
	goto e
i:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	i = Fn12277(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 2 <= uint32(i-100) {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	T = Fn12279(m, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	W = Fn737(m, l1, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(e-16))) = uint8(o)
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e-20))) = c
	*(*int32)(unsafe.Add(a, uint32(e-24))) = Y
	*(*int64)(unsafe.Add(a, uint32(e-12))) = 4294967295
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + o
	goto b
g:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if B == 0 {
		goto i
	}
	goto h
j:
	if i == 1 {
		goto k
	}
l:
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if H == 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn4700(m, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	F = Fn12279(m, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto l
m:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	k = J
p:
	m.StepsLeft = b - 1
	K = Fn12467(m, k)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	n = N
r:
	m.StepsLeft = b - 1
	O = Fn12299(m, n)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	m.StepsLeft = b - 1
	Fn13317(m, I, K, 8522612, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto n
o:
	k = 0
	goto p
q:
	n = 0
	goto r
}
func Fn13517(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, l, a, f, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, g, h, i, j, k, E, e, F, G, H, I int32
	d = 0
	l = m.G0
	a = l - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d
	f = 1
	m.StepsLeft = c - 1
	n = Fn13569(m, l0, a+44, a+40, a+36)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		e = f
		goto b
	}
	m.StepsLeft = c - 1
	p = Fn13569(m, l1, a+32, a+28, a+24)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		e = f
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(a)+44))
	s = *(*int32)(unsafe.Add(b, uint32(a)+40))
	t = *(*int32)(unsafe.Add(b, uint32(a)+36))
	m.StepsLeft = c - 1
	u = Fn13549(m, a+20, a+12, r, s, t)
	b = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		e = f
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(a)+32))
	x = *(*int32)(unsafe.Add(b, uint32(a)+28))
	y = *(*int32)(unsafe.Add(b, uint32(a)+24))
	m.StepsLeft = c - 1
	z = Fn13549(m, a+16, a+8, w, x, y)
	b = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		e = f
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if 0 <= B {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(a))) = 2147483647
	m.StepsLeft = c - 1
	Fn4527(m, 8800472, a)
	b = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = f
b:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if F != 8 {
		goto f
	}
g:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if H != 8 {
		goto h
	}
c:
	m.G0 = a + 48
	m.StepsLeft = c
	return e
a:
	m.StepsLeft = c
	return 0
i:
	g = *(*int32)(unsafe.Add(b, uint32(a)+20))
	h = *(*int32)(unsafe.Add(b, uint32(a)+16))
	i = *(*int32)(unsafe.Add(b, uint32(g)+4))
	j = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if uint32(j) < uint32(i) {
		goto j
	}
	k = j
k:
	m.StepsLeft = c - 1
	E = Fn13485(m, g, h, k, 1)
	b = m.M
	c = m.StepsLeft
	e = E
	goto b
d:
	C = *(*int32)(unsafe.Add(b, uint32(a)+8))
	if 0 <= C {
		goto i
	}
	goto e
j:
	k = i
	goto k
f:
	m.StepsLeft = c - 1
	Fn13476(m, a+20)
	b = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = c - 1
	Fn13476(m, a+16)
	b = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, c, u, v, w, N, O, d, P, Q, R, x, p, y, z, S int32
	var i, q, j, T, U, k, A, B, C, r, s, D, E, V, l, t int32
	var n, W, X, o, F, G, H, g, Y, Z, aa, I, ab, ac, ad, ae int32
	var af, J, K, ag, ah, ai, f, e, aj, ak, al, h int32
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	if l1 != 0 {
		d = l1
		goto d
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w == u {
		d = u
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	O = *(*int32)(unsafe.Add(a, uint32(N+w<<2-4)))
	d = O
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if P != 1 {
		f = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q != 2 {
		e = d
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = R - 178
	if base.B2i32(11 < uint32(x))|base.B2i32(int32(1)<<(uint(x)%32)&2371 == 0) != 0 {
		e = d
		goto c
	}
	p = c + 12
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	i = 1 - z
	q = S + z<<2 - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 181 == T {
		goto o
	}
p:
	i = i + 1
	q = q - 4
	goto m
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
c:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aj != 181 {
		h = e
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ak != 2 {
		h = e
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+92))
	h = al
	goto b
a:
	if f != 0 {
		e = f
		goto c
	}
	h = 0
	goto b
q:
	s = c + 8
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	l = 1 - E
	t = V + E<<2 - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 1 {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(t)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 178 == W {
		goto t
	}
u:
	l = l + 1
	t = t - 4
	goto r
e:
	goto q
f:
	r = C
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	C = B
	goto f
n:
	k = 0
	if p == k {
		r = k
		goto e
	}
	A = k
	B = k
	goto g
v:
	if p == 0 {
		C = j
		goto f
	}
	A = 0 - i
	B = j
	goto g
o:
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if U == 2 {
		goto v
	}
	goto p
w:
	if r != 0 {
		goto x
	}
	if g != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ab == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	f = ad
	goto a
j:
	goto w
k:
	g = H
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	H = G
	goto k
s:
	o = 0
	if s == o {
		g = o
		goto j
	}
	F = o
	G = o
	goto l
y:
	if s == 0 {
		H = n
		goto k
	}
	F = 0 - l
	G = n
	goto l
t:
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if X == 2 {
		goto y
	}
	goto u
i:
	f = 0
	goto a
h:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if ae != 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = af - 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(ag) <= uint32(J) {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+J<<2)))
	f = ai
	goto a
x:
	if g != 0 {
		goto A
	}
B:
	aa = *(*int32)(unsafe.Add(a, uint32(r)+92))
	h = aa
	goto b
A:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(Y) <= uint32(Z) {
		goto h
	}
	goto B
z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	f = g
	goto a
}
func Fn14180(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, r, c, s, t, e, j, f, u, v, h, w, k, x, l int32
	var y, z, n, A, d, B, C, o, D, g, E, F, p, G, H, I int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn2397(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	d = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if uint32(d) < uint32(i) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 27
	g = d
k:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = g - F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = G + p
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if H == 9 {
		goto l
	}
c:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if 10 <= uint32(j-1) {
		goto m
	}
	f = e
n:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	h = Fn2410(m, u, v+1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = x + 1
	if l != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(z)
r:
	n = 0
s:
	if n != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+68)) = c
	goto h
m:
	if j != 11 {
		goto r
	}
	f = e + 32
	goto n
o:
	k = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	n = k
	goto s
p:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, h, y, l)
	goto q
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[66])))
	m.StepsLeft = b - 1
	o = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, d, i)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	g = o
	goto k
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 1 {
		d = g
		goto i
	}
	goto c
	goto c
}
func Fn14268(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, x, e, k, y, l, z, g, A, B, n, o, C, p, q, r int32
	var s, D, t, u, h, v, E, F, G, H, I, c, i, J, d, w int32
	var K, L, N, O, P, Q, f, R, S int32
	j = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	k = 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if y != k {
		goto g
	}
	g = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if A == 6 {
		goto h
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn708(m, g, n)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		t = o
		goto c
	}
	p = g
	q = n
	r = 9
	s = 4
i:
	m.StepsLeft = a - 1
	Fn691(m, r, q, 0, s, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = u - 16
	v = *(*int32)(unsafe.Add(b, uint32(h)))
	if v == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(b, uint32(v)))
	I = m.G0
	c = I - 208
	m.G0 = c
	m.StepsLeft = a - 1
	i = Fn14193(m, c+40, c+16, t, h)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	d = H
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto e
	}
	w = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	K = Fn14033(m, c+16, d, i, c+8)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn14194(m, K)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		f = w
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c)+12)))
	if P == 1 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+20))
	d = Q
	goto k
g:
	l = 1
	m.StepsLeft = a - 1
	Fn690(m, l, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		p = j
		q = j
		r = k
		s = 0
		goto i
	}
a:
	m.StepsLeft = a
	return
h:
	B = *(*int32)(unsafe.Add(b, uint32(g)))
	t = B
	goto c
j:
	E = *(*int32)(unsafe.Add(b, uint32(u)+16))
	F = *(*int32)(unsafe.Add(b, uint32(E)+4))
	*(*int32)(unsafe.Add(b, uint32(e))) = F
	m.StepsLeft = a - 1
	Fn4523(m, 0, 8840991, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
b:
	m.StepsLeft = a - 1
	Fn14195(m, c+40, c+16, i)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
f:
	m.G0 = c + 208
	goto d
e:
	f = 0
	goto b
l:
	f = d
	goto b
m:
	m.StepsLeft = a - 1
	Fn14660(m, f, l1, h)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn14282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, g, i, A, o, j, p, B, k, C, q, D, c, E, h int32
	var r, l, F, s, n, t, G, d, H, I, J, K, L, N, O, e int32
	var P, Q, R, u, S, v, T, U, V, W, X, f, Y, w, x, Z int32
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch y - 9 {
	case 0, 4:
		g = l1
		goto h
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = z
h:
	if l3 == 1 {
		goto i
	}
	m.StepsLeft = b - 1
	c = Fn5467(m, g)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	h = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 == h {
		goto k
	}
	r = l2 + h<<4
	l = *(*int32)(unsafe.Add(a, uint32(r)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if F == 8 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	v = Fn5470(m, g, l+16, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if v != 0 {
		f = v
		goto c
	}
	m.StepsLeft = b - 1
	Fn14285(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn14286(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
m:
	m.StepsLeft = b
	return x
b:
	m.StepsLeft = b - 1
	Fn14285(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
i:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if A == 8 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	q = Fn5470(m, g, i+16, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q != 0 {
		x = q
		goto m
	}
	goto b
n:
	o = i - 16
	j = 0
	if o == j {
		k = j
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		k = j
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	k = B
e:
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b
	return c
f:
	h = h + 1
	goto j
c:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	goto f
l:
	s = l - 16
	n = 0
	if s == n {
		d = n
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		d = n
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	d = G
g:
	if d == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	I = Fn14283(m, l0, c, d, 0, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if K != 0 {
		goto r
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N != 11 {
		f = d
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = O
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	Fn5484(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R == 0 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	e = P
	goto t
q:
	m.StepsLeft = b - 1
	Fn13622(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
r:
	m.StepsLeft = b - 1
	Fn5484(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	goto v
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	goto p
}
func Fn14443(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, Z, aa, ab, v, D, E, ac, ad, ae, F, G, af, ag, ah int32
	var H, I, J, d, e, l, ai, K, n, w, o, aj, L, p, x, q int32
	var ak, y, r, z, s, al, N, O, f, g, j, am, t, A, an, P int32
	var Q, R, S, B, T, C, h, i, u, U, ao, V, W, k, ap, aq int32
	var ar, as, at, X, au, av, aw int32
	Y = m.G0
	c = Y - 32
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	aa = Fn728(m, Z, 8527722, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = v - 16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(v-12)))
	if G == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G)+24)))
	if af != 2 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ag == 13 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(H) < 3 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = H + I
	d = I
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J-3) < uint32(d) {
		goto c
	}
	e = J - 2 - d
	l = 0
	if base.B2i32(d&3 == l)|base.B2i32(e == l) == l {
		goto j
	}
	f = d
	g = e
	j = base.B2i32(e != l)
e:
	if j == 0 {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(93 == am)|base.B2i32(uint32(g) < 4) == 0 {
		goto k
	}
	T = f
	C = g
l:
	if C == 0 {
		goto f
	}
	h = T
	i = C
d:
	u = h
	U = i
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 93 == ao {
		goto n
	}
	V = 1
	W = U - V
	if W != 0 {
		u = u + V
		U = W
		goto m
	}
f:
	k = 0
o:
	if k == 0 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ap == 62 {
		goto p
	}
q:
	d = k + 1
	goto i
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	ac = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
c:
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	X = Fn5471(m, F, as, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if X == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn14660(m, X, l1, D)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = b - 1
	Fn13621(m, 9, 8472795, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn13621(m, 5, 8582006, 1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ai == 93 {
		goto t
	}
	K = 1
	n = e - K
	w = 0
	o = d + K
	if base.B2i32(o&3 == w)|base.B2i32(n == w) != 0 {
		f = o
		g = n
		j = base.B2i32(n != w)
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aj == 93 {
		h = o
		i = n
		goto d
	}
	L = 2
	p = e - L
	x = 0
	q = d + L
	if base.B2i32(q&3 == x)|base.B2i32(p == x) != 0 {
		f = q
		g = p
		j = base.B2i32(p != x)
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ak == 93 {
		h = q
		i = p
		goto d
	}
	y = 3
	r = e - y
	z = 0
	s = d + y
	if base.B2i32(s&y == z)|base.B2i32(r == z) != 0 {
		f = s
		g = r
		j = base.B2i32(r != z)
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if al == 93 {
		h = s
		i = r
		goto d
	}
	N = 4
	O = e - N
	f = d + N
	g = O
	j = base.B2i32(O != 0)
	goto e
t:
	h = d
	i = e
	goto d
k:
	t = f
	A = g
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	P = an ^ 1566399837
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		h = t
		i = A
		goto d
	}
	R = 4
	S = t + R
	B = A - R
	if 3 < uint32(B) {
		t = S
		A = B
		goto u
	}
	T = S
	C = B
	goto l
n:
	k = u
	goto o
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if aq == 93 {
		goto s
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn13622(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14530(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, o, p, q, r, d, s, t, u, v, w, i, j, x, y int32
	var z, k, f, A, B, g, h, l, C, D, E, F, G, H, n, I int32
	var J, K int32
	_ = C
	e = m.G0
	c = e + -64
	m.G0 = c
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e + -4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e + -5
	m.StepsLeft = b - 1
	q = Fn728(m, p, 8807532, e+-32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d-28)))
	if s != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	j = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	f = Fn5594(m, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	g = d - 40
	h = d - 16
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l != 0 {
		goto g
	}
c:
	m.StepsLeft = b - 1
	Fn5587(m, f, 8652139, 8638487, 8793)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5587(m, f, 8581279, 8638487, 8794)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = g
	n = 12
	I = *(*int32)(unsafe.Add(a, uint32(i-n)))
	*(*int32)(unsafe.Add(a, uint32(d-n))) = I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	*(*uint8)(unsafe.Add(a, uint32(d-24))) = uint8(J)
	m.StepsLeft = b - 1
	Fn6235(m, h, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8477803, e+-48)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn13622(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	C = Fn6208(m, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5595(m, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14519(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto c
	goto c
}
func Fn14643(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, u, c, v, w, x, d, y, z, A, B, k, C, D, f, E int32
	var l, g, F, h, G, H, I, i, J, K, L, n, o, N, O, P int32
	var p, q, Q, R, S, e, T, r, U, V, W, X, s, Y, t, Z int32
	var aa int32
	_, _, _, _ = H, K, O, R
	j = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 8
	m.StepsLeft = a - 1
	w = Fn728(m, v, 9026145, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn14728(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	A = Fn5076(m, 8932481)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+60)) = A
	k = 0
	m.StepsLeft = a - 1
	C = Fn5447(m, d, 8619968, k, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn13612(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
	l = 0
f:
	m.StepsLeft = a - 1
	g = Fn13589(m, l)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5466(m, d, g, 8619968, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn5482(m, d, h)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn5466(m, d, g, 8796310, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn5482(m, h, i)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if n != 0 {
		goto g
	}
	p = 1
h:
	m.StepsLeft = a - 1
	q = Fn5466(m, d, g, 8407072, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn5482(m, h, q)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = 0
	if base.B2i32(C == e)|base.B2i32(h == e)|(base.B2i32(i == e)|base.B2i32(q == e)) == e {
		goto i
	}
c:
	m.StepsLeft = a - 1
	Fn13622(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5452(m, d)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13615(m, f)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn13622(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	l = f + 8
	goto f
g:
	m.StepsLeft = a - 1
	o = Fn5466(m, d, g, 8705944, n)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn5482(m, i, o)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = base.B2i32(o == 0)
	goto h
j:
	X = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	s = Fn14700(m, l1, X, d, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(s)+4))
	*(*int32)(unsafe.Add(b, uint32(t)+16)) = 11321660
	Z = 2
	*(*uint8)(unsafe.Add(b, uint32(t)+24)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(b, uint32(s)+4))
	*(*int32)(unsafe.Add(b, uint32(aa)+12)) = f
	goto b
i:
	T = *(*int32)(unsafe.Add(b, uint32(c)+12))
	r = 0
	if p&base.B2i32(T != r) == r {
		goto j
	}
	goto c
	goto c
}
func Fn14760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, r, s, t, u, e, y, z, d, k, l, c, n, A int32
	var v, B, w, o, f, p, C, x, D, g, E, q, F int32
	h = l0
	i = l1
	j = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if i != 0 {
			r = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
			if r != 0 {
				s = 1
			} else {
				s = 4
			}
			if r == 126 {
				t = 2
			} else {
				t = s
			}
			u = 1
			h = h + u
			i = i - u
			j = j + t
			continue
		}
		break
		break
	}
	m.StepsLeft = a - 1
	e = Fn5032(m, (j+4)&-8+24)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		m.StepsLeft = a
		return 0
	}
	z = 126
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(z)
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	d = e + 16
	k = l0
	l = l1
	c = 1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if l != 0 {
			n = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
			if n != 0 {
				if n != 126 {
					o = n
					f = c
				} else {
					A = 92
					*(*uint8)(unsafe.Add(b, uint32(c+d))) = uint8(A)
					o = 126
					f = c + 1
				}
			} else {
				v = c + d
				B = 30812
				*(*uint16)(unsafe.Add(b, uint32(v))) = uint16(B)
				w = 48
				*(*uint8)(unsafe.Add(b, uint32(v+2))) = uint8(w)
				o = w
				f = c + 3
			}
			*(*uint8)(unsafe.Add(b, uint32(f+d))) = uint8(o)
			p = 1
			k = k + p
			l = l - p
			c = f + p
			continue
		}
		break
		break
	}
	C = 126
	*(*uint8)(unsafe.Add(b, uint32(c+d))) = uint8(C)
	x = c + 1
	if l2&8 != 0 {
		D = 105
		*(*uint8)(unsafe.Add(b, uint32(x+d))) = uint8(D)
		g = c + 2
	} else {
		g = x
	}
	if l2&1024 != 0 {
		E = 109
		*(*uint8)(unsafe.Add(b, uint32(g+d))) = uint8(E)
		q = g + 1
	} else {
		q = g
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = q
	F = 0
	*(*uint8)(unsafe.Add(b, uint32(q+d))) = uint8(F)
	m.StepsLeft = a
	return e
}
func Fn14937(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, c, z, A, f, j, k, l, B, C, n, D, o, p, q int32
	var E, F, r, G, d, s, t, H, u, I, J, v, K, g, w, h int32
	var L, N, O, P, x, y, Q, R int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+96))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if A&1 != 0 {
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(z)+68))
	if r != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if d == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	h = d
i:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if N&2 == 0 {
		goto j
	}
	y = h
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32, int32))(m, c, y)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if f == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if j&2 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		goto l
	}
	o = f
	p = j
m:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p & -3
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if q != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	goto d
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, c, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		D = *(*int32)(unsafe.Add(a, uint32(n)+4))
		o = n
		p = D
		goto m
	}
a:
	m.StepsLeft = b
	return
n:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, c, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto o
e:
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	m.StepsLeft = b
	return
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if t != 0 {
		goto p
	}
	g = d
	w = s
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w & -2
	h = g
	goto i
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(H)+100))
	I = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, u, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	K = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = v
	w = K
	goto q
j:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn14911(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = x
	goto k
}
func Fn14978(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, K, o, i, L, c, j, d, p, q, r, s, t, u, v, w int32
	var x, k, e, y, z, A, B, C, D, E, F, l int32
	var h, n, G, H, I, J, f int64
	g = 0
	if l0 == g {
		l = g
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if K == 0 {
		l = g
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if o == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = -1
	j = g
	h = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(L+j<<1))))
	if d <= c {
		f = h
		goto c
	}
	p = i + d<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if (d-c)&1 == 0 {
		goto e
	}
	s = c + 1
	t = i + s<<3
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	w = u
	x = v
	k = s
	n = (base.I64_extend_i32_s(u)-base.I64_extend_i32_s(r))*(base.I64_extend_i32_s(v)+base.I64_extend_i32_s(q)) + h
f:
	if c == d-1 {
		f = n
		goto c
	}
	e = i + 12 + k<<3
	y = w
	z = x
	A = d - k
	G = n
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 4
	H = int64(*(*int32)(unsafe.Add(a, uint32(e-B))))
	C = *(*int32)(unsafe.Add(a, uint32(e+B)))
	D = *(*int32)(unsafe.Add(a, uint32(e+8)))
	I = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	J = (H+base.I64_extend_i32_s(C))*(base.I64_extend_i32_s(D)-I) + ((base.I64_extend_i32_s(z)+H)*(I-base.I64_extend_i32_s(y)) + G)
	E = A - 2
	if E != 0 {
		e = e + 16
		y = D
		z = C
		A = E
		G = J
		goto g
	}
	f = J
c:
	F = j + 1
	if F != o {
		c = d
		j = F
		h = f
		goto d
	}
	if 0 < f {
		goto h
	}
	if f == 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return l
b:
	l = 2
	goto a
e:
	w = r
	x = q
	k = c
	n = h
	goto f
h:
	m.StepsLeft = b
	return 1
}
func Fn15092(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, e, y, g, l, z, n, A, i, B, o, h, C, D, p int32
	var j, E, F, G, q, r, H, s, f, I, t, k, J, K, u, L int32
	var v, N, O, w, d int32
	x = m.G0
	c = x - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	y = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if l1 != 0 {
		goto c
	}
	l = 32
d:
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(g+l))) = uint8(z)
	if l1 != 0 {
		goto e
	}
	n = 1213612370
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	i = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, n, e, c+8)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if i != 0 {
		d = i
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = c + 12
	m.StepsLeft = b - 1
	C = Fn14982(m, e, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		d = p
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn14984(m, e, 2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j != 0 {
		d = j
		goto a
	}
	if C != 1 {
		d = 8
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn14986(m, e, h)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		d = q
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn14986(m, e, h)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != 0 {
		d = s
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn14908(m, y, 40, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if l1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = f
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != 0 {
		d = t
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn15125(m, l0, F+o, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if k != 0 {
		d = k
		goto a
	}
	if r != 0 {
		goto i
	}
j:
	if l1 != 0 {
		goto k
	}
	v = 33
l:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(g+v))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	if l1 != 0 {
		goto m
	}
	w = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = O | w
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	l = 44
	goto d
e:
	n = 1448493394
	goto f
b:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = f
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	u = Fn15124(m, l0, r+o, f+28, f, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if u != 0 {
		d = u
		goto a
	}
	goto j
k:
	v = 45
	goto l
m:
	w = 16
	goto n
}
func Fn15139(m *base.Module, l0 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var g, G, w, x, q, y, h, l, n, o, c, e, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var d, b, ac, z, ad, ae, p, af, ag, ah, r, i, j, k, A, s int32
	var t, u, B, C, D, E, F, ai, aj, ak, al, am, v, an, ao int32
	g = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+789)))
	if G&1 == g {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	x = *(*int32)(unsafe.Add(a, uint32(w)+56))
	q = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if q == 0 {
		s = g
		t = g
		u = g
		goto e
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if y == 0 {
		s = g
		t = g
		u = g
		goto e
	}
	h = q
	l = g
	n = g
	o = g
g:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 0
	if c <= 1935833198 {
		goto h
	}
	if c <= 1970168942 {
		goto i
	}
	if c <= 1986228845 {
		goto j
	}
	if c <= 1986815855 {
		goto k
	}
	if c == 1986815856 {
		goto l
	}
	if c != 2020108148 {
		d = e
		goto b
	}
	b = l0 + 476
a:
	ac = *(*int32)(unsafe.Add(a, uint32(w)+56))
	z = 4
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(h+z))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(h+6))))
	m.StepsLeft = f - 1
	p = Fn15093(m, l0, ac+z, ad, ae)
	a = m.M
	f = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	if base.B2i32(b == 0)|base.B2i32(p == 0) != 0 {
		i = l
		j = n
		k = o
		goto c
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(h+8))))
	ah = ag + p
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ah)
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 1751216995 {
		goto m
	}
	if r != 1751934832 {
		goto n
	}
	i = l
	j = n
	k = p
c:
	A = h + 12
	if uint32(A) < uint32(q+y*12) {
		h = A
		l = i
		n = j
		o = k
		goto g
	}
	s = i
	t = j
	u = k
e:
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+502)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+82)) = uint16(B)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	D = t + C
	*(*uint16)(unsafe.Add(a, uint32(l0)+72)) = uint16(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	F = s + E
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(F)
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+500)))
	aj = base.I32_div_s(B, int32(-2))
	ak = ai + aj
	*(*uint16)(unsafe.Add(a, uint32(l0)+80)) = uint16(ak)
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+74)))
	am = C + (al + u - E) + F - D
	*(*uint16)(unsafe.Add(a, uint32(l0)+74)) = uint16(am)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if v == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if an == 0 {
		goto d
	}
	m.StepsLeft = f - 1
	Fn15014(m, l0+108, 9282, v)
	a = m.M
	f = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto f
	}
d:
	m.StepsLeft = f
	return
b:
	b = d
	goto a
l:
	d = l0 + 316
	goto b
o:
	if c != 1986294627 {
		d = e
		goto b
	}
	b = l0 + 314
	goto a
p:
	b = l0 + 326
	goto a
q:
	b = l0 + 328
	goto a
r:
	b = l0 + 312
	goto a
s:
	b = l0 + 502
	goto a
t:
	b = l0 + 500
	goto a
u:
	b = l0 + 414
	goto a
v:
	b = l0 + 416
	goto a
w:
	b = l0 + 408
	goto a
x:
	b = l0 + 412
	goto a
y:
	b = l0 + 406
	goto a
z:
	b = l0 + 410
	goto a
A:
	b = l0 + 400
	goto a
B:
	b = l0 + 404
	goto a
C:
	b = l0 + 398
	goto a
D:
	b = l0 + 402
	goto a
E:
	b = l0 + 460
	goto a
F:
	b = l0 + 234
	goto a
G:
	b = l0 + 236
	goto a
H:
	if c != 1751347046 {
		d = e
		goto b
	}
	b = l0 + 238
	goto a
I:
	b = l0 + 466
	goto a
J:
	b = l0 + 464
	goto a
K:
	b = l0 + 478
	goto a
L:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(aa) < 11 {
		d = e
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	b = ab + 36
	goto a
M:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(Y) < 10 {
		d = e
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	b = Z + 32
	goto a
N:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(W) < 9 {
		d = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	b = X + 28
	goto a
O:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(U) < 8 {
		d = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	b = V + 24
	goto a
P:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(S) < 7 {
		d = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	b = T + 20
	goto a
Q:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(Q) < 6 {
		d = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	b = R + 16
	goto a
R:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(O) < 5 {
		d = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	b = P + 12
	goto a
S:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(L) < 4 {
		d = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	b = N + 8
	goto a
T:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(J) < 3 {
		d = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	b = K + 4
	goto a
U:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+614)))
	if uint32(H) < 2 {
		d = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	b = I
	goto a
h:
	if c <= 1751346272 {
		goto V
	}
	if c <= 1751347821 {
		goto W
	}
	switch c - 1751347822 {
	case 0:
		goto G
	case 1, 2, 3, 4:
		d = e
		goto b
	case 5:
		goto F
	default:
	}
	if c == 1751413603 {
		goto E
	}
	if c != 1751934832 {
		d = e
		goto b
	}
	b = l0 + 462
	goto a
V:
	switch c - 1735618608 {
	case 0:
		goto U
	case 1:
		goto T
	case 2:
		goto S
	case 3:
		goto R
	case 4:
		goto Q
	case 5:
		goto P
	case 6:
		goto O
	case 7:
		goto N
	case 8:
		goto M
	case 9:
		goto L
	default:
	}
	if c == 1668311156 {
		goto K
	}
	if c != 1751216995 {
		d = e
		goto b
	}
	b = l0 + 458
	goto a
W:
	switch c - 1751346273 {
	case 0:
		goto J
	case 1, 2:
		d = e
		goto b
	case 3:
		goto I
	default:
		goto H
	}
i:
	if c <= 1936750702 {
		goto X
	}
	switch c - 1936750703 {
	case 0:
		goto z
	case 1, 2, 3:
		d = e
		goto b
	case 4:
		goto y
	default:
	}
	switch c - 1936750959 {
	case 0:
		goto x
	case 1, 2, 3:
		d = e
		goto b
	case 4:
		goto w
	default:
	}
	switch c - 1937011311 {
	case 0:
		goto v
	default:
		d = e
		goto b
	case 4:
		goto u
	}
X:
	switch c - 1935833199 {
	case 0:
		goto D
	case 1, 2, 3:
		d = e
		goto b
	case 4:
		goto C
	default:
	}
	switch c - 1935833455 {
	case 0:
		goto B
	default:
		d = e
		goto b
	case 4:
		goto A
	}
j:
	switch c - 1970168943 {
	case 0:
		goto t
	case 1, 2, 3:
		d = e
		goto b
	case 4:
		goto s
	default:
	}
	if c == 1986098019 {
		goto r
	}
	if c != 1986228070 {
		d = e
		goto b
	}
	b = l0 + 330
	goto a
k:
	switch c - 1986228846 {
	case 0:
		goto q
	case 1, 2, 3, 4:
		d = e
		goto b
	case 5:
		goto p
	default:
		goto o
	}
f:
	m.StepsLeft = f
	return
m:
	i = p
	j = n
	k = o
	goto c
n:
	if r != 1751413603 {
		i = l
		j = n
		k = o
		goto c
	}
	i = l
	j = p
	k = o
	goto c
}
func Fn15152(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, E, j, F, G, H, I, k, J, l, n, o, K, L, N int32
	var p, O, P, q, Q, R, S, r, c, T, e, f, h, U, i, s int32
	var V int32
	var t, u, W, v, w, x, y, X, z, A, g, B, C, Y int64
	D = m.G0
	d = D - 16
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if E != 3 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if j == F {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	m.StepsLeft = b - 1
	k = Fn14966(m, G, 4, H, I, j, d+12)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = k
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = n
	o = n << 2
	if o != 0 {
		goto d
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = L
a:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto f
	}
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	base.MemoryCopy(m, k, K, o)
	goto e
f:
	p = l1 << 2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	P = *(*int32)(unsafe.Add(a, uint32(p+O)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if q == 0 {
		goto h
	}
	f = q
i:
	h = 0
	A = base.I64_extend_i32_s(f)
	U = base.B2i32(f < h)
	if f < h {
		goto j
	}
	g = A
k:
	if g == 0 {
		goto l
	}
	B = base.I64_extend_i32_s(l2)
	if l2 < 0 {
		goto m
	}
	C = B
n:
	Y = base.I64_div_u_s(C<<16+int64(uint64(g)>>1), g)
	i = base.I32_wrap_i64(Y)
o:
	if base.B2i32(l2 < 0)^U != 0 {
		goto p
	}
	s = i
q:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	*(*int32)(unsafe.Add(a, uint32(V+p))) = s + P
	goto g
h:
	t = int64(*(*int16)(unsafe.Add(a, uint32(l0)+250)))
	if t == 0 {
		goto r
	}
	u = int64(*(*int16)(unsafe.Add(a, uint32(l0)+248)))
	if u == 0 {
		goto s
	}
	W = int64(*(*int32)(unsafe.Add(a, uint32(l0)+212)))
	v = W * u
	w = 63
	x = -8192
	y = 14
	X = int64(*(*int32)(unsafe.Add(a, uint32(l0)+216)))
	z = X * t
	S = m.G0
	r = 16
	c = S - r
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(int64(uint64(z+z>>(uint(w)%64)-x) >> (uint(y) % 64)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_wrap_i64(int64(uint64(v+v>>(uint(w)%64)-x) >> (uint(y) % 64)))
	m.StepsLeft = b - 1
	T = Fn15005(m, c+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + r
	e = T
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = e
	f = e
	goto i
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	e = Q
	goto b
s:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	e = R
	goto b
j:
	g = 0 - A
	goto k
l:
	i = 2147483647
	goto o
m:
	C = 0 - B
	goto n
p:
	s = h - i
	goto q
}
func Fn15346(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K int32
	var e int64
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+504))
	if d != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	m.StepsLeft = b - 1
	Fn14910(m, c, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	m.StepsLeft = b - 1
	Fn14910(m, c, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	m.StepsLeft = b - 1
	Fn14910(m, c, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	m.StepsLeft = b - 1
	Fn14910(m, c, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	Fn14910(m, c, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	m.StepsLeft = b - 1
	Fn14910(m, c, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+432)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	m.StepsLeft = b - 1
	Fn14910(m, c, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+428)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	m.StepsLeft = b - 1
	Fn14910(m, c, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	m.StepsLeft = b - 1
	Fn14910(m, c, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	m.StepsLeft = b - 1
	Fn14910(m, c, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	m.StepsLeft = b - 1
	Fn14910(m, c, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	m.StepsLeft = b - 1
	Fn14910(m, c, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	m.StepsLeft = b - 1
	Fn14910(m, c, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	m.StepsLeft = b - 1
	Fn14910(m, c, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	m.StepsLeft = b - 1
	Fn14910(m, c, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+556)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e
	goto c
d:
	m.StepsLeft = b - 1
	Fn14952(m, d)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
}
func Fn15430(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	e := m.M
	var i, f, b, c, k, p, q, h, r, j, s, l, n, d, a, o int32
	i = *(*int32)(unsafe.Add(e, uint32(l0)))
	if uint32(i) < uint32(l1) {
		goto b
	}
	o = i
c:
	*(*int32)(unsafe.Add(e, uint32(l0))) = o
	m.StepsLeft = g
	return 3
b:
	f = i
	b = 0
d:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	c = f + 1
	k = int32(*(*uint8)(unsafe.Add(e, uint32(f))))
	switch k - 40 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if k != 92 {
		d = b
		a = c
		goto a
	}
	if l1 == c {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
	switch p - 40 {
	case 0, 1, 52, 58, 62, 70, 74, 76:
		goto h
	default:
	}
	if uint32(l1) <= uint32(c) {
		d = b
		a = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
	if q&248 != 48 {
		d = b
		a = c
		goto a
	}
	h = f + 2
	if uint32(l1) <= uint32(h) {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(e, uint32(h))))
	if r&248 != 48 {
		d = b
		a = h
		goto a
	}
	j = f + 3
	if uint32(l1) <= uint32(j) {
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(e, uint32(f)+3)))
	if s&248 == 48 {
		goto k
	}
	l = j
l:
	d = b
	a = l
a:
	if uint32(a) < uint32(l1) {
		f = a
		b = d
		goto d
	}
	o = a
	goto c
h:
	d = b
	a = f + 2
	goto a
f:
	n = b - 1
	if n != 0 {
		d = n
		a = c
		goto a
	}
	*(*int32)(unsafe.Add(e, uint32(l0))) = c
	m.StepsLeft = g
	return 0
e:
	d = b + 1
	a = c
	goto a
g:
	*(*int32)(unsafe.Add(e, uint32(l0))) = c
	m.StepsLeft = g
	return 3
i:
	d = b
	a = h
	goto a
j:
	d = b
	a = j
	goto a
k:
	l = f + 4
	goto l
}
func Fn15599(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, e, x, l, d, i, y, z, n, A, B, f, o, p, c, q int32
	var g, r, C, D, j, E, s, F, G, H, t, k, h, u, I, J int32
	var K, v int32
	w = m.G0
	e = w - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	i = d + 1
	if uint32(i) <= uint32(l) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	n = Fn14966(m, l1, 4, l, i, z, e+12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	f = n
e:
	if d == 0 {
		goto a
	}
	o = x + 10
	p = 0
	if d != 1 {
		goto f
	}
	h = o
	u = p
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(f+u<<2))) = I | (J<<8 | K<<16)
a:
	*(*int32)(unsafe.Add(a, uint32(f+d<<2))) = 0
	v = f
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return v
d:
	v = 0
	goto h
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = y
	goto e
c:
	m.StepsLeft = b
	return 0
f:
	c = o
	q = p
	g = f
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+r))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	j = 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	s = 16
	*(*int32)(unsafe.Add(a, uint32(g))) = C | (D<<(uint(j)%32) | E<<(uint(s)%32))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	*(*int32)(unsafe.Add(a, uint32(g+4))) = F | (G<<(uint(j)%32) | H<<(uint(s)%32))
	t = c + 22
	k = q + r
	if d&-2 != k {
		c = t
		q = k
		g = g + j
		goto i
	}
	if d&1 == 0 {
		goto a
	}
	h = t
	u = k
	goto g
}
func Fn15631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, l, e, n, f, A, g, o, B, p, C, q, h, D, E int32
	var r, F, G, s, i, j, H, I, t, J, u, v, K, w, k, x int32
	var y, d int32
	z = m.G0
	c = z - 16
	m.G0 = c
	if l2 != 0 {
		goto c
	}
	l = 260
d:
	e = l0 + l
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if l2 != 0 {
		goto e
	}
	n = 264
f:
	f = l0 + n
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(A)
	if l2 != 0 {
		goto g
	}
	g = 1212695873
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if B != 0 {
		goto i
	}
	if l2 != 0 {
		goto j
	}
	q = 1751672161
k:
	m.StepsLeft = b - 1
	h = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, q, l1, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h&255 != 142 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	r = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, l1, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r != 0 {
		d = r
		goto b
	}
m:
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(G)
n:
	if l2 != 0 {
		goto o
	}
	s = 216
p:
	i = l0 + s
	m.StepsLeft = b - 1
	j = Fn15003(m, l1, 22250400, i)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j != 0 {
		d = j
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if I != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	v = Fn14982(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		d = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	k = v
r:
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = 0
	x = 65535
	if uint32(x) <= uint32(k) {
		goto s
	}
	y = k
t:
	*(*uint16)(unsafe.Add(a, uint32(i)+34)) = uint16(y)
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	l = 352
	goto d
e:
	n = 356
	goto f
g:
	g = 1447576897
	goto h
l:
	if h != 0 {
		d = h
		goto b
	}
	goto n
i:
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, l1, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if p == 0 {
		goto m
	}
	d = p
	goto b
a:
	m.StepsLeft = b
	return 0
j:
	q = 1986553185
	goto k
o:
	s = 308
	goto p
q:
	m.StepsLeft = b - 1
	t = Fn14986(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		k = t
		goto r
	}
	d = u
	goto b
s:
	y = x
	goto t
}
func Fn15748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, h, d, p, q, r, j, c, o, P, Q int32
	var R, S, T, U, s, t, u, e, f, g, v, w, x, y, z, A int64
	var B, C, D, E, F, G, H, V, W, X, Y, Z, aa, I, J, k int64
	var l, n, K, L, N, O int64
	i = m.G0
	b = i + -64
	m.G0 = b
	if l2 == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = 281474976710656
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = 65536
		h = i + -16
	} else {
		h = l2
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if l3 != 0 {
		q = l3
		r = l3 + 4
	} else {
		p = 0
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
		q = i + -20
		r = i + -24
	}
	R = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	j = i + -56
	c = i + -40
	o = 0
	if base.B2i32(j == o)|base.B2i32(c == o) == o {
		s = int64(*(*int32)(unsafe.Add(a, uint32(j)+12)))
		t = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
		u = s * t
		e = 63
		f = 32768
		g = 16
		v = int64(*(*int32)(unsafe.Add(a, uint32(j)+8)))
		w = int64(*(*int32)(unsafe.Add(a, uint32(c)+4)))
		x = v * w
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(int64(uint64(u+u>>(uint(e)%64)+f)>>(uint(g)%64))) + base.I32_wrap_i64(int64(uint64(x+x>>(uint(e)%64)+f)>>(uint(g)%64)))
		y = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
		z = s * y
		A = int64(*(*int32)(unsafe.Add(a, uint32(c))))
		B = v * A
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_wrap_i64(int64(uint64(z+z>>(uint(e)%64)+f)>>(uint(g)%64))) + base.I32_wrap_i64(int64(uint64(B+B>>(uint(e)%64)+f)>>(uint(g)%64)))
		C = int64(*(*int32)(unsafe.Add(a, uint32(j)+4)))
		D = t * C
		E = int64(*(*int32)(unsafe.Add(a, uint32(j))))
		F = w * E
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = base.I32_wrap_i64(int64(uint64(D+D>>(uint(e)%64)+f)>>(uint(g)%64))) + base.I32_wrap_i64(int64(uint64(F+F>>(uint(e)%64)+f)>>(uint(g)%64)))
		G = C * y
		H = A * E
		*(*int32)(unsafe.Add(a, uint32(c))) = base.I32_wrap_i64(int64(uint64(G+G>>(uint(e)%64)+f)>>(uint(g)%64))) + base.I32_wrap_i64(int64(uint64(H+H>>(uint(e)%64)+f)>>(uint(g)%64)))
	} else {
	}
	V = int64(*(*int32)(unsafe.Add(a, uint32(h)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	W = int64(*(*int32)(unsafe.Add(a, uint32(h))))
	X = int64(*(*int32)(unsafe.Add(a, uint32(h)+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = aa
	I = int64(*(*int32)(unsafe.Add(a, uint32(d)+64)))
	J = X * I
	k = 63
	l = 32768
	n = 16
	K = int64(*(*int32)(unsafe.Add(a, uint32(d)+60)))
	L = Y * K
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = base.I32_wrap_i64(int64(uint64(J+J>>(uint(k)%64)+l)>>(uint(n)%64))) + (Q + base.I32_wrap_i64(int64(uint64(L+L>>(uint(k)%64)+l)>>(uint(n)%64))))
	N = V * I
	O = K * W
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = base.I32_wrap_i64(int64(uint64(N+N>>(uint(k)%64)+l)>>(uint(n)%64))) + (P + base.I32_wrap_i64(int64(uint64(O+O>>(uint(k)%64)+l)>>(uint(n)%64))))
	m.G0 = b - -64
	return 0
}
func Fn15781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, f, g, q, h, r, c, i, s, j, t, k, u, l, v, n int32
	var d, e int32
	var o, p float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < l4 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l5 < b {
		goto e
	}
	if l5 < c {
		goto f
	}
	if l4 <= c {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(l-v), base.F64_convert_i32_s(c-b)), base.F64_convert_i32_s(c-l4)))
g:
	d = n
	e = l4
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
a:
	return 1
c:
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < l4 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = base.F64_div(base.F64_convert_i32_s(q-g), base.F64_convert_i32_s(f-b))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g - base.I32_trunc_sat_f64_s(base.F64_mul(o, base.F64_convert_i32_s(b-l4)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l4
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h <= l5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = r + base.I32_trunc_sat_f64_s(base.F64_mul(o, base.F64_convert_i32_s(l5-h)))
	e = l5
	goto b
e:
	if l5 < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = base.F64_div(base.F64_convert_i32_s(s-i), base.F64_convert_i32_s(c-b))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + base.I32_trunc_sat_f64_s(base.F64_mul(p, base.F64_convert_i32_s(l5-b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l5
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l4 <= j {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = t - base.I32_trunc_sat_f64_s(base.F64_mul(p, base.F64_convert_i32_s(j-l4)))
	goto g
f:
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = k + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(k-u), base.F64_convert_i32_s(c-b)), base.F64_convert_i32_s(l5-c)))
	e = l5
	goto b
}
func Fn15797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, f, g, c, b, i, x, j, y, z, A, k, l, B, C, D int32
	var h, n, o, p, q, r, s, t, u, E, v, w, e int32
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(l5)))
	if f <= d {
		e = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l6)))
	if g <= 0 {
		e = d
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < b {
		goto b
	}
c:
	i = base.B2i32(b+f <= 0)
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x <= b {
		e = d
		goto a
	}
	if 0 < c {
		goto e
	}
f:
	j = base.B2i32(c+g <= 0)
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j|(base.B2i32(y <= c)|i) != 0 {
		e = d
		goto a
	}
	if b < 0 {
		goto h
	}
	l = b
i:
	if c < 0 {
		goto j
	}
	h = l
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	if n < o+h {
		goto l
	}
	q = o
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l6)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r < s+t {
		goto n
	}
	v = s
	w = q
o:
	if w <= 0 {
		e = d
		goto a
	}
	e = base.B2i32(0 < v)
a:
	return e
b:
	if uint32(b^2147483647) < uint32(f) {
		i = 0
		goto d
	}
	goto c
e:
	if uint32(c^2147483647) < uint32(g) {
		j = 0
		goto g
	}
	goto f
h:
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = z - b
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = A + b
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	l = k
	goto i
j:
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = B - c
	C = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = C + c
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = D
	goto k
l:
	p = n - h
	*(*int32)(unsafe.Add(a, uint32(l5))) = p
	q = p
	goto m
n:
	u = r - t
	*(*int32)(unsafe.Add(a, uint32(l6))) = u
	E = *(*int32)(unsafe.Add(a, uint32(l5)))
	v = u
	w = E
	goto o
}
func Fn16085(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, g, o, p, q, i, c, n, O, P int32
	var Q, R, S, T, r, s, t, d, e, f, u, v, w, x, y, z int64
	var A, B, C, D, E, F, G, U, V, W, X, Y, Z, H, I, j int64
	var k, l, J, K, L, N int64
	h = m.G0
	b = h + -64
	m.G0 = b
	if l1 == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = 281474976710656
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = 65536
		g = h + -16
	} else {
		g = l1
	}
	if l2 != 0 {
		p = l2
		q = l2 + 4
	} else {
		o = 0
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
		p = h + -20
		q = h + -24
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	i = h + -56
	c = h + -40
	n = 0
	if base.B2i32(i == n)|base.B2i32(c == n) == n {
		r = int64(*(*int32)(unsafe.Add(a, uint32(i)+12)))
		s = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
		t = r * s
		d = 63
		e = 32768
		f = 16
		u = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
		v = int64(*(*int32)(unsafe.Add(a, uint32(c)+4)))
		w = u * v
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(int64(uint64(t+t>>(uint(d)%64)+e)>>(uint(f)%64))) + base.I32_wrap_i64(int64(uint64(w+w>>(uint(d)%64)+e)>>(uint(f)%64)))
		x = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
		y = r * x
		z = int64(*(*int32)(unsafe.Add(a, uint32(c))))
		A = u * z
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_wrap_i64(int64(uint64(y+y>>(uint(d)%64)+e)>>(uint(f)%64))) + base.I32_wrap_i64(int64(uint64(A+A>>(uint(d)%64)+e)>>(uint(f)%64)))
		B = int64(*(*int32)(unsafe.Add(a, uint32(i)+4)))
		C = s * B
		D = int64(*(*int32)(unsafe.Add(a, uint32(i))))
		E = v * D
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = base.I32_wrap_i64(int64(uint64(C+C>>(uint(d)%64)+e)>>(uint(f)%64))) + base.I32_wrap_i64(int64(uint64(E+E>>(uint(d)%64)+e)>>(uint(f)%64)))
		F = B * x
		G = z * D
		*(*int32)(unsafe.Add(a, uint32(c))) = base.I32_wrap_i64(int64(uint64(F+F>>(uint(d)%64)+e)>>(uint(f)%64))) + base.I32_wrap_i64(int64(uint64(G+G>>(uint(d)%64)+e)>>(uint(f)%64)))
	} else {
	}
	U = int64(*(*int32)(unsafe.Add(a, uint32(g)+4)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	V = int64(*(*int32)(unsafe.Add(a, uint32(g))))
	W = int64(*(*int32)(unsafe.Add(a, uint32(g)+12)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	X = int64(*(*int32)(unsafe.Add(a, uint32(g)+8)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = Z
	H = int64(*(*int32)(unsafe.Add(a, uint32(l0)+88)))
	I = W * H
	j = 63
	k = 32768
	l = 16
	J = int64(*(*int32)(unsafe.Add(a, uint32(l0)+84)))
	K = X * J
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = base.I32_wrap_i64(int64(uint64(I+I>>(uint(j)%64)+k)>>(uint(l)%64))) + (P + base.I32_wrap_i64(int64(uint64(K+K>>(uint(j)%64)+k)>>(uint(l)%64))))
	L = U * H
	N = J * V
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = base.I32_wrap_i64(int64(uint64(L+L>>(uint(j)%64)+k)>>(uint(l)%64))) + (O + base.I32_wrap_i64(int64(uint64(N+N>>(uint(j)%64)+k)>>(uint(l)%64))))
	m.G0 = b - -64
	return
}
func Fn16164(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, g, z, h, A, k, d, e, f, l, B, C, D, E, i int32
	var F, n, o, G, p, H, I, J, q, r, K, s, L, N, j, O int32
	var t, u, P, v, Q, R, w, x, S, T, U int32
	y = m.G0
	c = y - 96
	m.G0 = c
	m.StepsLeft = b - 1
	g = Fn16143(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn16121(m, l0, 8741784)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn16121(m, l0, 8645255)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
e:
	h = 0
	if l2 == h {
		d = h
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if A == 0 {
		d = h
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn24553(m, l2)
	a = m.M
	b = m.StepsLeft
	if uint32(2147483646-g) < uint32(k) {
		goto f
	}
	d = k
b:
	if l0 != 0 {
		goto g
	}
h:
	m.G0 = c + 96
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 1951942004
	e = g + 1
	f = e + d
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(f)
	l = 8
	B = int32(uint32(f) >> (uint(l) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(B)
	C = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(C)
	D = int32(uint32(f) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(D)
	m.StepsLeft = b - 1
	Fn16133(m, l0, c+88, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 1950701684
	i = 0
	m.StepsLeft = b - 1
	F = Fn2140(m, i, i, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = F
	n = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	o = 768
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if G&32 != 0 {
		goto i
	}
	p = base.B2i32(n&2048 == 0)
j:
	if p == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	I = Fn2140(m, H, c+92, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = I
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 66
	if e != 0 {
		goto l
	}
m:
	j = 0
	if base.B2i32(l2 == j)|base.B2i32(d == j) == j {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 130
	w = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	x = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = base.I32_rotr(w&x, int32(8)) | base.I32_rotr(w, int32(24))&x
	m.StepsLeft = b - 1
	Fn16133(m, l0, c+88, 4)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto h
i:
	p = base.B2i32(n&o != o)
	goto j
l:
	m.StepsLeft = b - 1
	Fn16133(m, l0, c, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	r = 768
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if K&32 != 0 {
		goto p
	}
	s = base.B2i32(q&2048 == 0)
q:
	if s == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	N = Fn2140(m, L, c, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = N
c:
	goto m
p:
	s = base.B2i32(q&r != r)
	goto q
n:
	m.StepsLeft = b - 1
	Fn16133(m, l0, l2, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	u = 768
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if P&32 != 0 {
		goto r
	}
	v = base.B2i32(t&2048 == 0)
s:
	if v == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	R = Fn2140(m, Q, l2, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = R
d:
	goto o
r:
	v = base.B2i32(t&u != u)
	goto s
}
func Fn16201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, i, j, d, B, e, c, C, k, l, D, n, E, F, f int32
	var o, p, q, r, G, H, s, I, J, K, t, u, L, N, O, P int32
	var v, g, h, w, Q, R, x, S, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if z != A {
		*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8777202
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = l3
	if l5 != 0 {
		goto e
	}
	i = 2
f:
	j = l0 + 232
	d = 1024
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if B != 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(d) < uint32(e) {
		goto h
	}
	c = e
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e - c
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = l1
	f = c
	o = base.B2i32(c == 0)
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if p == 0 {
		goto m
	}
	r = p
n:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	s = 0
	if base.B2i32(H == s)|o == s {
		goto o
	}
p:
	if G != 0 {
		goto q
	}
	t = i
r:
	m.StepsLeft = b - 1
	u = Fn2145(m, j, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if u != 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	if O != 0 {
		d = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if P != 0 {
		d = f
		goto a
	}
	v = 0
	g = v
	h = v
c:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = w
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = Q + h
	R = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if R == w {
		goto t
	}
u:
	m.StepsLeft = b
	return
e:
	i = 4
	goto f
g:
	f = d
	o = 0
	goto l
h:
	c = d
	goto i
j:
	m.StepsLeft = b - 1
	Fn16169(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	l = 768
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if D&32 != 0 {
		goto v
	}
	n = base.B2i32(k&2048 == 0)
w:
	if n == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	F = Fn2140(m, E, l1, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = F
d:
	goto k
b:
	m.StepsLeft = b
	return
v:
	n = base.B2i32(k&l != l)
	goto w
m:
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = q
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	r = q
	goto n
o:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	J = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if !(J < 0) {
		K = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+448)) = uint8(K)
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8988024
	g = -3
	h = r
	goto c
q:
	t = 0
	goto r
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	g = u
	h = N
	goto c
t:
	x = g + 7
	if uint32(x) <= 9 {
		goto x
	}
	y = 8732970
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = y
	goto u
x:
	S = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[68])))
	y = S
	goto y
}
func Fn16205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, f, s, g, h, t, i, u, v, d, w, x, j, k, y int32
	var z, A, B, C, D, l, n, o, E, F, G, H, I, J, p, K int32
	var e, L, q int32
	r = m.G0
	b = r - 16
	m.G0 = b
	if l0 != 0 {
		goto b
	}
c:
	d = 0
	m.StepsLeft = c - 1
	w = Fn16176(m, l0, d, d)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	q = d
e:
	m.G0 = b + 16
	m.StepsLeft = c
	return q
b:
	f = b + 7
	m.StepsLeft = c - 1
	Fn16169(m, l0, f, 9)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	h = 768
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if t&32 != 0 {
		goto f
	}
	i = base.B2i32(g&2048 == 0)
g:
	if i == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = c - 1
	v = Fn2140(m, u, f, 9)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = v
h:
	goto c
a:
	m.StepsLeft = c
	return 0
f:
	i = base.B2i32(g&h != h)
	goto g
d:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	k = j & 255
	if j < 0 {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	l = B | (C<<16 | k<<24 | D<<8)
j:
	n = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	o = n & 255
	if n < 0 {
		goto k
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	p = H | (I<<16 | o<<24 | J<<8)
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto m
	}
n:
	q = 3
	goto e
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	l = 0 - (y*2147418112-(z|(A<<8|k<<24)))&2147483647
	goto j
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	p = 0 - (E*2147418112-(F|(G<<8|o<<24)))&2147483647
	goto l
m:
	*(*uint8)(unsafe.Add(a, uint32(l1)+148)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = l
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L | 256
	goto n
}
func Fn16326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, e, r, s, j, t, k, u, v, w, x, y, z, A, B int32
	var C, D, l, E, f, n, o, p, h, i, g, F, G, H, I, J int32
	var K, L, N, c int32
	d = 0
	q = m.G0
	e = q - 16
	m.G0 = e
	if l2 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	z = Fn16105(m, l1+12, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn16106(m, l1+4112, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		c = d
		goto a
	}
f:
	D = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[69])))
	if D != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[70])))
	if 0 <= l {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[70]))) = -1
i:
	f = -1024
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto k
	}
	g = l1 + f
	m.StepsLeft = a - 1
	F = Fn16105(m, g+1040, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn16105(m, g+2064, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn16105(m, g+3088, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		c = d
		goto a
	}
	if l2 != 0 {
		goto l
	}
d:
	f = f + 4
	goto j
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a - 1
	r = Fn16105(m, e+12, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+12))
	t = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[69])))
	if j != t {
		c = d
		goto a
	}
	if j == 0 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	x = Fn16108(m, l1+4112, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto f
	}
	c = d
	goto a
b:
	m.StepsLeft = a
	return 0
m:
	k = l1 + 12
	m.StepsLeft = a - 1
	u = Fn16106(m, k, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(k)))
	if 256 < w {
		c = d
		goto a
	}
	goto n
c:
	c = 1
	goto a
g:
	E = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if l < E {
		goto i
	}
	goto h
k:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	o = 0
	if o < n {
		goto o
	}
	p = o
p:
	h = p
	i = l1 + 3088
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	h = h - 1
	i = i + 4
	goto q
o:
	p = n
	goto p
l:
	m.StepsLeft = a - 1
	L = Fn16105(m, g+7224, l0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		c = d
		goto a
	}
	goto d
	goto d
}
func Fn16354(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var j, t, d, k, u, g, l, n, v, w, o, e, h, x, p, y int32
	var z, A, B, C, f, D, E, q, c, F, r, i, G, s, H, I int32
	var J, K, L, N, O int32
	j = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[69])))
	if t != 0 {
		d = j
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			u = base.I32_div_s(k, int32(2))
			if u <= d {
				break
			}
			g = 2
			l = (d ^ -1) << (uint(g) % 32)
			n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
			v = *(*int32)(unsafe.Add(a, uint32(l+(n+k<<(uint(g)%32)))))
			w = *(*int32)(unsafe.Add(a, uint32(n+d<<(uint(g)%32))))
			o = 0
			e = o
			h = o
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				if h < x {
					p = e + w
					y = *(*int32)(unsafe.Add(a, uint32(p)))
					z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
					A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					B = *(*int32)(unsafe.Add(a, uint32(z+A<<2+l)))
					C = *(*int32)(unsafe.Add(a, uint32(B+e)))
					*(*int32)(unsafe.Add(a, uint32(p))) = C
					*(*int32)(unsafe.Add(a, uint32(e+v))) = y
					e = e + 4
					h = h + 1
					continue
				}
				break
				break
			}
			d = d + 1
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
			D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			E = base.I32_div_s(D, int32(2))
			if E <= f {
				break
			}
			q = (f ^ -1) << 2
			c = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				if c < F {
					r = *(*int32)(unsafe.Add(a, uint32(l0)))
					i = 2
					G = *(*int32)(unsafe.Add(a, uint32(r+f<<(uint(i)%32))))
					s = G + c
					H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
					I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					J = *(*int32)(unsafe.Add(a, uint32(r+I<<(uint(i)%32)+q)))
					K = int32(*(*uint8)(unsafe.Add(a, uint32(J+c))))
					*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(K)
					L = *(*int32)(unsafe.Add(a, uint32(l0)))
					N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					O = *(*int32)(unsafe.Add(a, uint32(L+N<<(uint(i)%32)+q)))
					*(*uint8)(unsafe.Add(a, uint32(O+c))) = uint8(H)
					c = c + 1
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
func Fn16524(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, f, U, V, W, X, g, k, l, h, u, v, w, n, x int32
	var y, z, A, B, C, o, D, E, p, i, F, G, H, j, I, c int32
	var J, d, Y, q, Z, K, aa, L, ab, N, ac, O, ad, P, ae, Q int32
	var R, S, T, r, s int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = e >> 31
	f = e ^ t - t
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U < f {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = X
c:
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	V = Fn16523(m, l0, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		g = V
		goto c
	}
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	h = f - 1
	if h == 0 {
		r = l
		s = g
		goto a
	}
	u = h & 7
	if u != 0 {
		goto f
	}
	p = l
	i = g
	F = h
	G = k
g:
	if uint32(f-2) < 7 {
		r = p
		s = i
		goto a
	}
	H = p
	j = 0
	I = F
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = i + j
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	J = 4
	d = j + G
	Y = *(*int32)(unsafe.Add(a, uint32(d+J)))
	*(*int32)(unsafe.Add(a, uint32(c+J))) = Y
	q = 8
	Z = *(*int32)(unsafe.Add(a, uint32(d+q)))
	*(*int32)(unsafe.Add(a, uint32(c+q))) = Z
	K = 12
	aa = *(*int32)(unsafe.Add(a, uint32(d+K)))
	*(*int32)(unsafe.Add(a, uint32(c+K))) = aa
	L = 16
	ab = *(*int32)(unsafe.Add(a, uint32(d+L)))
	*(*int32)(unsafe.Add(a, uint32(c+L))) = ab
	N = 20
	ac = *(*int32)(unsafe.Add(a, uint32(d+N)))
	*(*int32)(unsafe.Add(a, uint32(c+N))) = ac
	O = 24
	ad = *(*int32)(unsafe.Add(a, uint32(d+O)))
	*(*int32)(unsafe.Add(a, uint32(c+O))) = ad
	P = 28
	ae = *(*int32)(unsafe.Add(a, uint32(d+P)))
	*(*int32)(unsafe.Add(a, uint32(c+P))) = ae
	Q = 32
	R = j + Q
	S = *(*int32)(unsafe.Add(a, uint32(d+Q)))
	T = I - q
	if T != 0 {
		H = S
		j = R
		I = T
		goto h
	}
	r = S
	s = i + R
a:
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	goto e
f:
	v = u
	w = l
	n = g
	x = h
	y = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	z = 1
	A = x - z
	B = 4
	C = n + B
	o = y + B
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = v - z
	if E != 0 {
		v = E
		w = D
		n = C
		x = A
		y = o
		goto i
	}
	p = D
	i = C
	F = A
	G = o
	goto g
}
func Fn16663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var h, n, o, N, d, p, q, r, e, f, s, t, u, i, j, v int32
	var w, k, x, y, z, A, B, C, b, D, c, E, F, l, G, H int32
	var I, J, K, L int32
	if l1 == 1 {
		h = *(*int32)(unsafe.Add(g, uint32(l0)))
		if h != 0 {
			n = base.I32_rem_u_s(h, l2)
			if n != 0 {
				o = l2 - n
			} else {
				o = 0
			}
			m.StepsLeft = a
			return o
		}
		N = base.I32_rem_u_s(0-h, l2)
		m.StepsLeft = a
		return N
	}
	d = 2
	p = int32(*(*uint8)(unsafe.Add(g, uint32(int32(uint32(l2)>>1)&127)+uint32(_consts[72]))))
	q = (d - l2*p) * p
	r = q * (d - l2*q)
	e = int32(uint32(l2) >> 16)
	f = l2 & 65535
	if l1 <= d {
		s = d
	} else {
		s = l1
	}
	t = s - 1
	u = t
	i = l0
	j = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		v = *(*int32)(unsafe.Add(g, uint32(i)))
		w = (v - j) * r
		k = 16
		x = int32(uint32(w) >> (uint(k) % 32))
		y = x * f
		z = w & 65535
		A = y + z*e + int32(uint32(z*f)>>(uint(k)%32))
		B = e * x
		if uint32(A) < uint32(y) {
			C = B + 65536
		} else {
			C = B
		}
		b = int32(uint32(A)>>(uint(k)%32)) + base.B2i32(uint32(v) < uint32(j)) + C
		D = u - 1
		if D != 0 {
			u = D
			i = i + 4
			j = b
			continue
		}
		break
		break
	}
	c = *(*int32)(unsafe.Add(g, uint32(l0+t<<2)))
	if uint32(c) <= uint32(l2) {
		if uint32(b) < uint32(c) {
			E = l2
		} else {
			E = 0
		}
		m.StepsLeft = a
		return b - c + E
	}
	F = (c - b) * r
	l = 16
	G = int32(uint32(F) >> (uint(l) % 32))
	H = G * f
	I = F & 65535
	J = H + I*e + int32(uint32(I*f)>>(uint(l)%32))
	K = G * e
	if uint32(J) < uint32(H) {
		L = K + 65536
	} else {
		L = K
	}
	m.StepsLeft = a
	return int32(uint32(J)>>(uint(l)%32)) + base.B2i32(uint32(c) < uint32(b)) + L
}
func Fn16701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, i, j, k, l, n, o, p, q, d, e, r, f, s, t int32
	var y, z, A, B, u, g, v, C, D, E, F, G, H, I, J, K int32
	var h, w, L int32
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = 31
	k = i >> (uint(j) % 32)
	l = i ^ k - k
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = n >> (uint(j) % 32)
	p = n ^ o - o
	if uint32(p) < uint32(l) {
		goto e
	}
	q = p
f:
	d = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = d << 2
	if uint32(e) <= 32512 {
		goto g
	}
	t = b + 4
	m.StepsLeft = c - 1
	y = Fn16530(m, t, e)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	m.StepsLeft = c - 1
	A = Fn16530(m, t, e)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	u = A
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	g = 0
	v = b + 8
	m.StepsLeft = c - 1
	Fn16700(m, b+20, v, g, l1, l2)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D != 1 {
		h = g
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 1 {
		h = g
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G < 0 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn16524(m, l0, b+8)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	h = 1
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w != 0 {
		goto j
	}
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return h
e:
	q = l
	goto f
g:
	r = (e + 15) & -16
	f = b - r
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	s = f - r
	m.G0 = s
	u = s
	goto h
a:
	m.StepsLeft = c
	return 0
i:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if H < 0 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn16527(m, l0, b+8, l2)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = c - 1
	Fn16528(m, l0, v, l2)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = c - 1
	Fn16531(m, w)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16783(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, c, L, s, N, t, e, O, P, u, Q, v, w, R, x, i int32
	var S, T, U, V, y, h, W, j, k, z, X, Y, l, f, A, B int32
	var Z, C, D, E, F, n, aa, ab, ac, o, G, d, H, ad, I, p int32
	var ae, g, q, J, r, af, ag, ah, ai int32
	_ = ah
	K = m.G0
	c = K - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if L != 1 {
		goto g
	}
	e = l0 + 48
	m.StepsLeft = a - 1
	O = Fn16772(m, e, c+12, 1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto h
	}
	u = 1
	Q = *(*int32)(unsafe.Add(b, _consts[1]))
	if Q != 0 {
		j = e
		k = u
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if v == 10 {
		goto i
	}
	x = e
	i = v
j:
	switch i {
	case 0:
		y = 8620802
		goto d
	default:
	case 2:
		goto k
	case 3:
		goto l
	case 8:
		goto m
	}
	m.StepsLeft = a - 1
	V = Fn686(m, i)
	b = m.M
	a = m.StepsLeft
	h = V
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	m.StepsLeft = a - 1
	Fn697(m, 1, 8599670, c)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	j = e
	k = u
c:
	z = 0
	m.StepsLeft = a - 1
	Fn691(m, 1, k, z, z, j)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
n:
	m.G0 = c + 16
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn16761(m, l1, c+8)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	A = 310243
	B = *(*int32)(unsafe.Add(b, uint32(f)+4))
	switch B {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	if B <= 0 {
		goto q
	}
	E = 1
r:
	F = E
s:
	n = F
e:
	if n < 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn16637(m, l, f, 1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ah = Fn16712(m, l, 10355, 10356)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
u:
	goto n
g:
	s = 1
	m.StepsLeft = a - 1
	Fn690(m, s, s)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		t = 0
		j = t
		k = t
		goto c
	}
a:
	m.StepsLeft = a
	return
i:
	w = *(*int32)(unsafe.Add(b, uint32(e)))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(w)+16)))
	x = w + 8
	i = R
	goto j
d:
	h = y
	goto b
l:
	y = 8667596
	goto d
k:
	h = 8681743
	goto b
m:
	S = *(*int32)(unsafe.Add(b, uint32(x)))
	T = *(*int32)(unsafe.Add(b, uint32(S)+16))
	U = *(*int32)(unsafe.Add(b, uint32(T)+4))
	h = U + 16
	goto b
p:
	Z = *(*int32)(unsafe.Add(b, uint32(f)+8))
	C = *(*int32)(unsafe.Add(b, uint32(Z)))
	if uint32(A) < uint32(C) {
		F = 1
		goto s
	}
	if uint32(C) < uint32(A) {
		goto v
	}
	D = 0
w:
	n = D
	goto e
o:
	n = -1
	goto e
v:
	D = -1
	goto w
q:
	E = -1
	goto r
t:
	aa = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if 0 < aa {
		goto x
	}
	o = 1
y:
	G = 1
	d = o + G | base.B2i32(o != G)
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = base.B2i32(uint32(d) < 9)
	ad = base.I32_rem_u_s(d, int32(3))
	if H|base.B2i32(ad == 0) != 0 {
		r = H
		goto f
	}
	I = 3
	p = 23104976
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	g = I + ae
	q = base.I32_div_u_s(d, g)
	J = base.B2i32(uint32(q) < uint32(g))
	if uint32(q) < uint32(g) {
		r = J
		goto f
	}
	if d != g*q {
		I = g
		p = p + 1
		goto A
	}
	r = J
f:
	if r == 0 {
		d = d + 2
		goto z
	}
	m.StepsLeft = a - 1
	Fn16593(m, l, d)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto u
x:
	ab = *(*int32)(unsafe.Add(b, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(b, uint32(ab)))
	o = ac
	goto y
}
func Fn16805(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, C, c, D, p, E, j, d, F, G, H, q, r, I, s, k int32
	var J, K, L, N, t, h, O, l, e, P, Q, R, u, v, S, w int32
	var n, T, U, V, W, x, i, X, f, g, y, Y, z, Z, A, aa int32
	var B, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	o = 0
	C = m.G0
	c = C - 96
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 2 {
		goto g
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	F = Fn16772(m, d, c+92, j)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto h
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	P = Fn16772(m, e, c+88, l)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if R != 0 {
		f = e
		g = l
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u == 10 {
		goto j
	}
	w = e
	n = u
k:
	switch n {
	case 0:
		x = 8620802
		goto e
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 8:
		goto n
	}
	m.StepsLeft = b - 1
	W = Fn686(m, n)
	a = m.M
	b = m.StepsLeft
	i = W
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn697(m, 2, 8599670, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = e
	g = l
b:
	y = 0
	m.StepsLeft = b - 1
	Fn691(m, 1, g, y, y, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
o:
	m.G0 = c + 96
	m.StepsLeft = b
	return
i:
	z = c + 56
	m.StepsLeft = b - 1
	Fn16761(m, z, c+76)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = c + 40
	m.StepsLeft = b - 1
	Fn16761(m, A, c+80)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	B = c + 24
	m.StepsLeft = b - 1
	Fn16761(m, B, c+84)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	m.StepsLeft = b - 1
	Fn747(m, l1, 8658978, 1, z)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn747(m, l1, 8527722, 1, A)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn747(m, l1, 8466393, 1, B)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+92))
	al = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn16700(m, ah, ai, aj, ak, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
g:
	p = 2
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if H != 0 {
		f = d
		g = j
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto p
	}
	s = d
	k = q
q:
	switch k {
	case 0:
		t = 8620802
		goto f
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	N = Fn686(m, k)
	a = m.M
	b = m.StepsLeft
	h = N
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn697(m, 1, 8599670, c+16)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = d
	g = j
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = I
	goto q
f:
	h = t
	goto d
s:
	t = 8667596
	goto f
r:
	h = 8681743
	goto d
t:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	h = L + 16
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = S
	goto k
e:
	i = x
	goto c
m:
	x = 8667596
	goto e
l:
	i = 8681743
	goto c
n:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	i = V + 16
	goto c
}
func Fn16985(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, l, n, D, E, F, d, e, j, G, o, H, I, J, K int32
	var p, q, L, r, s, N, O, P, f, t, g, u, Q, v, w, R int32
	var x, S, y, T, U, z, h, i, k, V, A, W, X, Y, Z, B int32
	C = m.G0
	c = C - 16
	m.G0 = c
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	n = 2
	D = int32(uint32(l) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	F = E<<3&56 | l<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(F)
	d = c + 8
	e = l1 + 32
	j = n
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto c
	}
	q = 118
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = int32(uint32(L)>>3) & 127
	if uint32(r) < uint32(q) {
		goto d
	}
	s = 246
e:
	m.StepsLeft = b - 1
	Fn16979(m, l1, 23194240, s-r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16979(m, l1, c+6, 10)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = 31
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	u = 992
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P + (f&t | g&u)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = 65011712
	w = -67108864
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Q + int32(uint32(f&v|g&w)>>21)
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = 2031616
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = R + int32(uint32(f&x|g&v)>>16)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = 64512
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = S + int32(uint32(f&y|g&x)>>10)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T + int32(uint32(f&u|g&y)>>5)
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = U + base.I32_rotl(f&w|g&t, z)
	h = l0
	i = l1
	k = z
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto g
	}
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(G)
	o = 1
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = int32(uint32(H) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(K)
	p = 4
	d = d + p
	e = e + p
	j = j - o
	goto b
d:
	s = q
	goto e
a:
	m.StepsLeft = b
	return
g:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(V)
	A = 1
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(h+A))) = uint8(X)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(Z)
	B = 4
	h = h + B
	i = i + B
	k = k - A
	goto f
}
func Fn17147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, i, q, j, k, r, c, h, f, l, s, n, t, u, d, v int32
	var o, w, x, y, z, A, B, C, D, E, F, G, H, I, p, J int32
	var K, e int32
	_ = x
	g = m.G0
	i = g + -64
	m.G0 = i
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < q {
		e = l0
		goto a
	}
	j = 0
	if l1|base.B2i32(l2 == j) != 0 {
		goto d
	}
	k = j
e:
	if k == 0 {
		goto f
	}
	if l2 < 0 {
		goto g
	}
	c = l2
h:
	if c <= 0 {
		e = l0
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = h + f
	if l == l1 {
		goto i
	}
	if base.B2i32(uint32(l1) < uint32(h))|base.B2i32(uint32(l) <= uint32(l1)) != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c < u-f {
		goto c
	}
	d = g + -56
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d))) = g + -47
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = o
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(o)
	m.StepsLeft = b - 1
	x = Fn17147(m, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	B = Fn17147(m, l0, z, A, l3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn17560(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	e = B
a:
	m.G0 = i - -64
	m.StepsLeft = b
	return e
d:
	k = base.B2i32(-1 <= l2)
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	e = l0
	goto a
g:
	m.StepsLeft = b - 1
	r = Fn24553(m, l1)
	a = m.M
	b = m.StepsLeft
	c = r
	goto h
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if !(s-f <= c) {
		n = c + f
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n
		t = 0
		*(*uint8)(unsafe.Add(a, uint32(n+h))) = uint8(t)
		e = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	e = l0
	goto a
c:
	m.StepsLeft = b - 1
	E = Fn17142(m, l0, c+f+1, 0, l3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		e = l0
		goto a
	}
	if c != 0 {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = I + c
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = p
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(J+p))) = uint8(K)
	e = l0
	goto a
b:
	m.StepsLeft = b
	return 0
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	base.MemoryCopy(m, G+H, l1, c)
	goto k
}
func Fn17166(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, e, b, i, j, p, h, d, k, l, q, n, o, r, f, a int32
	if l1 <= 0 {
		a = l1
		goto a
	}
	g = int32(*(*int8)(unsafe.Add(c, uint32(l0+l1))))
	if -65 < g {
		a = l1
		goto a
	}
	e = l1 - 1
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0+e))))
	if uint32((b+62)&255) <= 50 {
		goto d
	}
	if base.B2i32(e <= 0)|base.B2i32(-65 < base.I32_extend8_s(b)) != 0 {
		a = l1
		goto a
	}
	h = l1 - 2
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0+h))))
	if uint32((d+32)&255) <= 20 {
		goto e
	}
	if base.B2i32(h <= 0)|base.B2i32(-65 < base.I32_extend8_s(d)) != 0 {
		a = l1
		goto a
	}
	k = l1 - 3
	l = int32(*(*uint8)(unsafe.Add(c, uint32(l0+k))))
	if 4 < uint32((l+16)&255) {
		a = l1
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(d)>>4))+uint32(_consts[73]))))
	if int32(uint32(q)>>(uint(l&7)%32))&1 != 0 {
		f = k
		goto b
	}
	a = l1
a:
	return a
b:
	a = f
	goto a
d:
	if uint32(b) < 224 {
		f = e
		goto b
	}
	if uint32(b) <= 239 {
		goto f
	}
	i = int32(uint32(g&240)>>4) + 23198528
	j = b & 7
g:
	p = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if int32(uint32(p)>>(uint(j)%32))&1 != 0 {
		f = e
		goto b
	}
	a = l1
	goto a
f:
	i = b&15 + 8971421
	j = int32(uint32(g&224) >> 5)
	goto g
c:
	r = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	if int32(uint32(r)>>(uint(o)%32))&1 == 0 {
		a = l1
		goto a
	}
	f = h
	goto b
h:
	n = int32(uint32(b)>>4) + 23198528
	o = d & 7
	goto c
e:
	if 239 < uint32(d) {
		goto h
	}
	n = d&15 + 8971421
	o = int32(uint32(b) >> 5)
	goto c
}
func Fn17275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, n, f, o, g, y, h, c, G, i, H, z, e, A, d, p int32
	var q, B, r, s, t, C, I, u, D, j, v, k, l, w, J, x int32
	var E, F int32
	_ = H
	if 2 <= l1 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	b = 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l0 + l2*b
	f = 0
	if 9 <= uint32(b) {
		goto g
	}
	p = f
	q = b
	B = f
h:
	r = p
	s = l0 + l2*p
	t = B
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l4, n, s)
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if C == 0 {
		goto j
	}
	if C < 0 {
		j = r
		v = t
		goto b
	}
	u = t
k:
	D = r + 1
	if q != D {
		r = D
		s = l2 + s
		t = u
		goto i
	}
	j = q
	v = u
b:
	if v&255 != 0 {
		goto l
	}
	k = j ^ -1
m:
	if k < 0 {
		goto n
	}
	l = k + 1
o:
	if b <= l {
		goto c
	}
	w = 0
	J = base.B2i32(l2 == w)
	if J == w {
		goto p
	}
q:
	x = l0 + l2*l
	E = (b - l) * l2
	if E != 0 {
		goto r
	}
s:
	if l2 == w {
		goto c
	}
	base.MemoryCopy(m, x, l5, l2)
c:
	F = b + 1
	if F != l1 {
		b = F
		goto f
	}
	goto e
g:
	o = f
	g = b
	y = f
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = base.I32_div_s(o+g, int32(2))
	m.StepsLeft = a - 1
	c = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l4, n, l0+h*l2)
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c != 0 {
		goto u
	}
	i = 1
v:
	H = base.B2i32(c < 0)
	if c < 0 {
		goto w
	}
	z = g
x:
	if c != 0 {
		goto y
	}
	e = g
z:
	if c < 0 {
		goto A
	}
	A = h
B:
	if c != 0 {
		goto C
	}
	d = h + 1
D:
	if 8 < e-d {
		o = d
		g = e
		y = i
		goto t
	}
	if e <= d {
		j = d
		v = i
		goto b
	}
	p = d
	q = e
	B = i
	goto h
a:
	m.StepsLeft = a
	return
u:
	i = y
	goto v
w:
	z = h
	goto x
y:
	e = z
	goto z
A:
	A = o
	goto B
C:
	d = A
	goto D
j:
	u = 1
	goto k
l:
	k = j - 1
	goto m
n:
	l = k ^ -1
	goto o
p:
	base.MemoryCopy(m, l5, n, l2)
	goto q
r:
	base.MemoryCopy(m, l2+x, x, E)
	goto s
}
func Fn17296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, d, k, l, n, ag, e, Q, R, S, o, p, ah, ai, q int32
	var T, U, r, s, t, g, V, u, v, W, w, X, x, y, z, h int32
	var Y, A, B, C, Z, D, E, F, i, aa, G, H, ab, I, ac, ad int32
	var J, K, L, j, ae, N, O, f, af int32
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = l1
		m.StepsLeft = b
		return 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = P
	n = 0
	d = k
	l = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l2 != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if base.B2i32(I == 0)|base.B2i32(I != ac) != 0 {
		N = I
		O = ac
		goto c
	}
	ad = 1
	J = c + ad
	K = ab + ad
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if j == 0 {
		N = j
		O = L
		goto c
	}
	ae = 1
	if j == L {
		J = J + ae
		K = K + ae
		goto j
	}
	N = j
	O = L
c:
	f = N - O
a:
	if 0 <= f {
		goto k
	}
d:
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	m.StepsLeft = b
	return 1
m:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	m.StepsLeft = b
	return 1
b:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if af != 0 {
		k = af
		n = d
		d = k
		l = n
		goto h
	}
	goto m
k:
	if f != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	ag = Fn24553(m, c)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Q = Fn24553(m, e)
	a = m.M
	b = m.StepsLeft
	R = 1
	S = base.B2i32(ag != R)
	if S|base.B2i32(Q != R) == 0 {
		goto n
	}
	if S == 0 {
		goto o
	}
	if Q == 1 {
		goto p
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(q == 0)|base.B2i32(q != T) != 0 {
		u = q
		v = T
		goto e
	}
	U = 1
	r = c + U
	s = e + U
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if g == 0 {
		u = g
		v = t
		goto e
	}
	V = 1
	if g == t {
		r = r + V
		s = s + V
		goto q
	}
	u = g
	v = t
e:
	W = u - v
	if W == 0 {
		goto r
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	X = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if base.B2i32(w == 0)|base.B2i32(w != X) != 0 {
		A = w
		B = X
		goto f
	}
	x = e + 1
	y = 23200219
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if h == 0 {
		A = h
		B = z
		goto f
	}
	Y = 1
	if h == z {
		x = x + Y
		y = y + Y
		goto s
	}
	A = h
	B = z
f:
	if A-B == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if base.B2i32(C == 0)|base.B2i32(C != Z) != 0 {
		G = C
		H = Z
		goto g
	}
	D = c + 1
	E = 23200219
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if i == 0 {
		G = i
		H = F
		goto g
	}
	aa = 1
	if i == F {
		D = D + aa
		E = E + aa
		goto t
	}
	G = i
	H = F
g:
	if G-H != 0 {
		f = W
		goto a
	}
	goto d
n:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o == p {
		goto u
	}
	if o == 120 {
		goto b
	}
	if p == 120 {
		goto d
	}
	f = base.I32_extend8_s(o) - base.I32_extend8_s(p)
	goto a
u:
	m.StepsLeft = b
	return 0
o:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = ah - 117
	goto a
p:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	f = 117 - ai
	goto a
r:
	m.StepsLeft = b
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	m.StepsLeft = b
	return 1
}
func Fn17345(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, D, c, g, E, h, i, F, o, G, H, I, p, J, K, j int32
	var k, L, q, d, f, r, s, N, t, u, l, v, O, w, x, P int32
	var y, z, Q, A, B, C, R, e int32
	n = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E != 0 {
		goto e
	}
	if g <= 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = K
	k = n
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if l1 == L {
		d = k
		goto c
	}
	q = k + 1
	if g != q {
		j = j + 4
		k = q
		goto f
	}
b:
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	f = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r <= d {
		e = f
		goto a
	}
	s = d << 2
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s+N)))
	u = r - 1
	if uint32(d) < uint32(u) {
		goto g
	}
	B = u
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	if t == 0 {
		e = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		e = f
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	e = f
	goto a
e:
	if g <= 0 {
		goto b
	}
	h = 0
	i = n
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(F+h)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	if H != 0 {
		d = i
		goto c
	}
	p = i + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p < J {
		h = h + 4
		i = p
		goto i
	}
	goto b
d:
	m.StepsLeft = b
	return 0
g:
	l = s
	v = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = O + l
	x = 4
	P = *(*int32)(unsafe.Add(a, uint32(w+x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = P
	y = 1
	z = v + y
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = Q - y
	if z < A {
		l = l + x
		v = z
		goto j
	}
	B = A
	goto h
}
func Fn17519(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, at, c, bW, bX, r, bY, au, q, bZ, N, d, b0, av, aw, O int32
	var ax, ay, P, az, aA, Q, aB, e, i, s, aC, aD, aE, R, aF, aG int32
	var S, t, aH, T, u, v, U, aI, aJ, aK, aL, aM, V, b1, W, X int32
	var b2, aN, b3, aO, w, j, b4, aP, aQ, Y, aR, aS, Z, aT, aU, aa int32
	var aV, f, k, x, aW, aX, aY, ab, aZ, a0, ac, y, a1, ad, z, A int32
	var ae, a2, a3, a4, a5, a6, B, l, b5, a7, a8, af, a9, ba, ag, bb int32
	var bc, ah, bd, g, n, C, be, bf, bg, ai, bh, bi, aj, D, bj, ak int32
	var E, F, al, bk, bl, bm, bn, bo, G, o, b6, bp, bq, am, br, bs int32
	var an, bt, bu, ao, bv, h, p, H, bw, bx, by, ap, bz, bA, aq, I int32
	var bB, ar, J, K, as, bC, bD, bE, bF, b7, b8, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	if l0 == l1 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = l0 + 36
	if base.B2i32(L == at)|base.B2i32(L == c) == 0 {
		goto q
	}
	r = at
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 0
	if r != c {
		goto s
	}
	au = r
t:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(q)
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+200)) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l1 + 36
	if N == d {
		goto u
	}
	if N == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	V = Fn17116(m, N)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	if V == 0 {
		goto i
	}
	W = V
k:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if X == b2 {
		goto w
	}
	if X == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aN = Fn17116(m, X)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = aN
	if aN == 0 {
		goto i
	}
l:
	aO = 4
	w = l0 + aO
	j = l1 + aO
	if (j^w)&3 != 0 {
		goto x
	}
	if j&3 == 0 {
		f = j
		k = w
		goto e
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aP)
	if aP == 0 {
		goto a
	}
	bK = 5
	aQ = l0 + bK
	Y = l1 + bK
	if Y&3 == 0 {
		goto y
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(aR)
	if aR == 0 {
		goto a
	}
	bL = 6
	aS = l0 + bL
	Z = l1 + bL
	if Z&3 == 0 {
		goto z
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
	if aT == 0 {
		goto a
	}
	bM = 7
	aU = l0 + bM
	aa = l1 + bM
	if aa&3 == 0 {
		goto A
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(aV)
	if aV == 0 {
		goto a
	}
	bN = 8
	f = l1 + bN
	k = l0 + bN
e:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = -2139062144
	if (16843008-x|x)&aW != aW {
		ad = f
		z = x
		A = k
		goto m
	}
	aX = f
	aY = x
	ab = k
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aY
	aZ = 4
	a0 = ab + aZ
	ac = aX + aZ
	y = *(*int32)(unsafe.Add(a, uint32(ac)))
	a1 = -2139062144
	if (16843008-y|y)&a1 == a1 {
		aX = ac
		aY = y
		ab = a0
		goto B
	}
	ad = ac
	z = y
	A = a0
m:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(z)
	if z&255 == 0 {
		goto a
	}
	ae = ad + 1
	a2 = A
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 1
	a4 = a2 + a3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a5)
	if a5 != 0 {
		ae = ae + a3
		a2 = a4
		goto C
	}
a:
	a6 = 16
	B = l0 + a6
	l = l1 + a6
	if (l^B)&3 != 0 {
		goto D
	}
	if l&3 == 0 {
		g = l
		n = B
		goto f
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(a7)
	if a7 == 0 {
		goto b
	}
	bO = 17
	a8 = l0 + bO
	af = l1 + bO
	if af&3 == 0 {
		goto E
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(a9)
	if a9 == 0 {
		goto b
	}
	bP = 18
	ba = l0 + bP
	ag = l1 + bP
	if ag&3 == 0 {
		goto F
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(bb)
	if bb == 0 {
		goto b
	}
	bQ = 19
	bc = l0 + bQ
	ah = l1 + bQ
	if ah&3 == 0 {
		goto G
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(bd)
	if bd == 0 {
		goto b
	}
	bR = 20
	g = l1 + bR
	n = l0 + bR
f:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	be = -2139062144
	if (16843008-C|C)&be != be {
		ak = g
		E = C
		F = n
		goto n
	}
	bf = g
	bg = C
	ai = n
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bg
	bh = 4
	bi = ai + bh
	aj = bf + bh
	D = *(*int32)(unsafe.Add(a, uint32(aj)))
	bj = -2139062144
	if (16843008-D|D)&bj == bj {
		bf = aj
		bg = D
		ai = bi
		goto H
	}
	ak = aj
	E = D
	F = bi
n:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(E)
	if E&255 == 0 {
		goto b
	}
	al = ak + 1
	bk = F
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = 1
	bm = bk + bl
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(bn)
	if bn != 0 {
		al = al + bl
		bk = bm
		goto I
	}
b:
	bo = 22
	G = l0 + bo
	o = l1 + bo
	if (o^G)&3 != 0 {
		goto J
	}
	if o&3 == 0 {
		h = o
		p = G
		goto g
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bp)
	if bp == 0 {
		goto c
	}
	bS = 23
	bq = l0 + bS
	am = l1 + bS
	if am&3 == 0 {
		goto K
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(br)
	if br == 0 {
		goto c
	}
	bT = 24
	bs = l0 + bT
	an = l1 + bT
	if an&3 == 0 {
		goto L
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(bt)
	if bt == 0 {
		goto c
	}
	bU = 25
	bu = l0 + bU
	ao = l1 + bU
	if ao&3 == 0 {
		goto M
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(bv)
	if bv == 0 {
		goto c
	}
	bV = 26
	h = l1 + bV
	p = l0 + bV
g:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = -2139062144
	if (16843008-H|H)&bw != bw {
		ar = h
		J = H
		K = p
		goto o
	}
	bx = h
	by = H
	ap = p
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = by
	bz = 4
	bA = ap + bz
	aq = bx + bz
	I = *(*int32)(unsafe.Add(a, uint32(aq)))
	bB = -2139062144
	if (16843008-I|I)&bB == bB {
		bx = aq
		by = I
		ap = bA
		goto N
	}
	ar = aq
	J = I
	K = bA
o:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(J)
	if J&255 == 0 {
		goto c
	}
	as = ar + 1
	bC = K
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 1
	bE = bC + bD
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(bF)
	if bF != 0 {
		as = as + bD
		bC = bE
		goto O
	}
c:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+200)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+200)) = uint8(b8)
i:
	m.StepsLeft = b
	return l0
q:
	m.StepsLeft = b - 1
	Fn17080(m, L)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW == 0 {
		bX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		r = bX
		goto r
	}
j:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn17080(m, r)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	au = c
	goto t
u:
	if (d^c)&3 != 0 {
		goto P
	}
	if d&3 == 0 {
		e = d
		i = c
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(av)
	if av == 0 {
		goto d
	}
	bG = 37
	aw = l0 + bG
	O = l1 + bG
	if O&3 == 0 {
		goto Q
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(ax)
	if ax == 0 {
		goto d
	}
	bH = 38
	ay = l0 + bH
	P = l1 + bH
	if P&3 == 0 {
		goto R
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(az)
	if az == 0 {
		goto d
	}
	bI = 39
	aA = l0 + bI
	Q = l1 + bI
	if Q&3 == 0 {
		goto S
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(aB)
	if aB == 0 {
		goto d
	}
	bJ = 40
	e = l1 + bJ
	i = l0 + bJ
h:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = -2139062144
	if (16843008-s|s)&aC != aC {
		T = e
		u = s
		v = i
		goto p
	}
	aD = e
	aE = s
	R = i
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aE
	aF = 4
	aG = R + aF
	S = aD + aF
	t = *(*int32)(unsafe.Add(a, uint32(S)))
	aH = -2139062144
	if (16843008-t|t)&aH == aH {
		aD = S
		aE = t
		R = aG
		goto T
	}
	T = S
	u = t
	v = aG
p:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(u)
	if u&255 == 0 {
		goto d
	}
	U = T + 1
	aI = v
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 1
	aK = aI + aJ
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(aL)
	if aL != 0 {
		U = U + aJ
		aI = aK
		goto U
	}
d:
	W = au
	goto k
P:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	T = d
	u = b0
	v = c
	goto p
Q:
	e = O
	i = aw
	goto h
R:
	e = P
	i = ay
	goto h
S:
	e = Q
	i = aA
	goto h
v:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aM
	W = aM
	goto k
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = W
	goto l
x:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ad = j
	z = b4
	A = w
	goto m
y:
	f = Y
	k = aQ
	goto e
z:
	f = Z
	k = aS
	goto e
A:
	f = aa
	k = aU
	goto e
D:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ak = l
	E = b5
	F = B
	goto n
E:
	g = af
	n = a8
	goto f
F:
	g = ag
	n = ba
	goto f
G:
	g = ah
	n = bc
	goto f
J:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ar = o
	J = b6
	K = G
	goto o
K:
	h = am
	p = bq
	goto g
L:
	h = an
	p = bs
	goto g
M:
	h = ao
	p = bu
	goto g
}
func Fn18164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, p, q, d, r, s, i, e, t, u, v, w, x, y, j int32
	var z, A, B, C, D, k, E, l, F, G, H, I, n, f, J, g int32
	var K, o, L, N, O, P int32
	_, _ = L, O
	h = m.G0
	c = h + -64
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	m.StepsLeft = b - 1
	d = Fn17734(m, q, l1, l2, 0, l4)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < s {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 0 < i {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t <= e {
		goto e
	}
	j = e
f:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(j+z))) = uint8(A)
g:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = B + 1
h:
	if l1 == d {
		goto i
	}
	m.StepsLeft = b - 1
	C = Fn18104(m, 0, l1, (d-l1)>>1, l3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = C
j:
	if l2 != 0 {
		goto k
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if E == 0 {
		goto b
	}
	l = -1
l:
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	m.StepsLeft = b - 1
	Fn17735(m, H, d, l2, c, l, l4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = base.I32_extend16_s(n)
	if n&17 != 0 {
		g = 0
		goto c
	}
	if f&2 != 0 {
		g = h + -58
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = J
c:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f < 0 {
		goto m
	}
	o = f >> 5
n:
	m.StepsLeft = b - 1
	L = Fn18104(m, k, g, o, l3)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn17192(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = i - 1
	goto h
e:
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	j = y
	goto f
i:
	k = 0
	goto j
k:
	if l2 == d {
		goto b
	}
	l = (l2 - d) >> 1
	goto l
m:
	o = K
	goto n
}
func Fn18354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, d, p, q, r, e, f, g, h, s, i, j, t, k, l int32
	var u, v, b, w, c int32
	if 55296 <= uint32(l1) {
		goto c
	}
	e = 1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[75]))))
	g = 31
	h = l1 & g
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f<<3+h<<(uint(e)%32))+uint32(_consts[75]))))
	if s&g == 12 {
		c = e
		goto a
	}
	b = f<<2 + h
b:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[75]))))
	c = base.B2i32(int32(1)<<(uint(w)%32)&-323586 != 0)
a:
	return c
d:
	if uint32(l1) < 56320 {
		goto e
	}
	i = 0
f:
	j = int32(uint32(l1)>>4)&268435454 + i
	t = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[75]))))
	k = 31
	l = l1 & k
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<3+l<<1)+uint32(_consts[75]))))
	if u&k == 12 {
		c = 1
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[75]))))
	b = v<<2 + l
	goto b
c:
	if uint32(l1) < 65536 {
		goto d
	}
	if uint32(l1) <= 1114111 {
		goto g
	}
	d = 4876
h:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[75]))))
	if p&31 == 12 {
		c = 1
		goto a
	}
	if 1114111 < uint32(l1) {
		b = 4876
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[76]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+q<<1)+uint32(_consts[75]))))
	b = l1&31 + r<<2
	goto b
g:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[76]))))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+n<<1)+uint32(_consts[75]))))
	d = l1&31 + o<<2
	goto h
e:
	i = 640
	goto f
}
func Fn18613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, c, f, aX, g, aY, aZ, a0, a1, ak, a2, al, i, am, E, a3 int32
	var a4, t, a5, an, F, a6, a7, j, u, ao, G, ap, a8, aq, a9, ba int32
	var ar, as, at, v, H, au, I, J, K, w, av, L, N, O, aw, P int32
	var Q, R, x, ax, S, T, ay, h, bb, bc, bd, be, az, U, aA, aB int32
	var bf, aC, bg, aD, k, aE, V, bh, bi, y, bj, aF, W, bk, bl, l int32
	var z, aG, X, aH, bm, aI, bn, bo, aJ, aK, Y, d, bp, bq, n, Z int32
	var br, aL, o, aM, aa, bs, bt, A, bu, ab, bv, bw, p, B, aN, ac int32
	var aO, bx, aP, by, bz, aQ, ad, q, e, ae, bA, aR, r, aS, af, bB int32
	var bC, C, bD, ag, bE, bF, s, D, aT, ah, aU, bG, aV, bH, bI, aW int32
	var ai int32
	aj = 0
	c = m.G0
	f = c + -64
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = l1
	aX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aj < aX {
		goto a
	}
	g = c + -28
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+44))
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32, int32, int32))(m, g, l2, l4)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < a1 {
		goto a
	}
	ak = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if a2 <= ak {
		as = ak
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if al != 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = 0
	F = *(*int32)(unsafe.Add(a, uint32(a5+an)))
	if an <= F {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = t
	u = a7 + F&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(c+-4))) = u
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ao != 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+0)))
	ar = ba
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ar
	as = 1
l:
	if as == 0 {
		goto a
	}
	at = aj
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+60))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	au = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if base.B2i32(H == 0)|base.B2i32(H != au) != 0 {
		L = H
		N = au
		goto g
	}
	I = v + 1
	J = 8507900
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if w == 0 {
		L = w
		N = K
		goto g
	}
	av = 1
	if w == K {
		I = I + av
		J = J + av
		goto r
	}
	L = w
	N = K
g:
	if L-N != 0 {
		goto s
	}
	ay = 0
t:
	h = c + -52
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	m.StepsLeft = b - 1
	m.T0[bc].(func(*base.Module, int32, int32, int32))(m, h, l2, l4)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < be {
		goto a
	}
	az = 2
	U = ay << (uint(az) % 32)
	aA = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[78]))) = aA
	m.StepsLeft = b - 1
	aB = Fn17078(m, aA<<(uint(az)%32))
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[79]))) = aB
	if aB == 0 {
		goto u
	}
	aC = 0
	bg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bg <= aC {
		aK = aC
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD != 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = 0
	W = *(*int32)(unsafe.Add(a, uint32(bj+aF)))
	if aF <= W {
		goto x
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = y
	z = bl + W&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(c+-4))) = z
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aG != 0 {
		goto y
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+0)))
	aJ = bo
z:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aJ
	aK = 1
v:
	if aK == 0 {
		goto h
	}
	Y = 0
	d = 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[79])))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(bp+Y))) = bq
	n = c + -52
	Z = 0
	if d < Z {
		ad = Z
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if br <= d {
		ad = Z
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if aL != 0 {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bu+d<<2)))
	if 0 <= ab {
		goto C
	}
	bw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	p = A
	B = bw + ab&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(c+-4))) = B
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aN != 0 {
		goto D
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(by+d<<2)))
	aQ = bz
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aQ
	ad = 1
i:
	if ad != 0 {
		Y = Y + 4
		d = d + 1
		goto A
	}
h:
	q = c + -28
	e = at + 1
	ae = 0
	if e < ae {
		ai = ae
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bA <= e {
		ai = ae
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if aR != 0 {
		goto F
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bD+e<<2)))
	if 0 <= ag {
		goto G
	}
	bF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	s = C
	D = bF + ag&2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(c+-4))) = D
	aT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aT != 0 {
		goto H
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+e<<2)))
	aW = bI
I:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aW
	ai = 1
j:
	if ai != 0 {
		at = e
		goto q
	}
a:
	m.G0 = f - -64
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
m:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	am = *(*int32)(unsafe.Add(a, uint32(i)+20))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(al+0))))
	if !(E < am) {
		a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
		j = i
		u = a4 + E - am
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = i
	u = a3 + E
	goto c
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	j = t
	u = a6 + F
	goto c
o:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(ao+0))))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ap <= G {
		goto J
	}
	aq = G
K:
	ar = aq | 1610612736
	goto p
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aq = a8 + (G - ap)
	goto K
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto a
s:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if base.B2i32(O == 0)|base.B2i32(O != aw) != 0 {
		S = O
		T = aw
		goto k
	}
	P = v + 1
	Q = 8507849
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if x == 0 {
		S = x
		T = R
		goto k
	}
	ax = 1
	if x == R {
		P = P + ax
		Q = Q + ax
		goto L
	}
	S = x
	T = R
k:
	if S-T != 0 {
		goto h
	}
	ay = 1
	goto t
w:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+20))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(aD+0))))
	if !(V < aE) {
		bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
		l = k
		z = bi + V - aE
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = k
	z = bh + V
	goto d
x:
	bk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	l = y
	z = bk + W
	goto d
y:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(aG+0))))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if aH <= X {
		goto M
	}
	aI = X
N:
	aJ = aI | 1610612736
	goto z
M:
	bm = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aI = bm + (X - aH)
	goto N
B:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(aL+d<<1))))
	if !(aa < aM) {
		bt = *(*int32)(unsafe.Add(a, uint32(o)+12))
		p = o
		B = bt + aa - aM
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = o
	B = bs + aa
	goto e
C:
	bv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	p = A
	B = bv + ab
	goto e
D:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(aN+d<<1))))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if aO <= ac {
		goto O
	}
	aP = ac
P:
	aQ = aP | 1610612736
	goto E
O:
	bx = *(*int32)(unsafe.Add(a, uint32(p)+28))
	aP = bx + (ac - aO)
	goto P
F:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(aR+e<<1))))
	if !(af < aS) {
		bC = *(*int32)(unsafe.Add(a, uint32(r)+12))
		s = r
		D = bC + af - aS
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = r
	D = bB + af
	goto f
G:
	bE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	s = C
	D = bE + ag
	goto f
H:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(aT+e<<1))))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if aU <= ah {
		goto Q
	}
	aV = ah
R:
	aW = aV | 1610612736
	goto I
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(s)+28))
	aV = bG + (ah - aU)
	goto R
}
func Fn18619(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, F, G, H, I, g, z, h, i, j, d, A, k, l, n, B int32
	var o, p, q, e, C, r, s, J, K, L, N, O, P, t, D, u int32
	var v, w, f, E, x, y, Q, R, S, T, U int32
	c = l0 + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch F - 48 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 13:
		goto g
	case 54:
		goto h
	case 61:
		goto i
	case 63:
		goto j
	case 68:
		goto k
	case 74:
		goto l
	}
a:
	m.StepsLeft = b
	return -1
f:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return 7
e:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if T != 0 {
		goto a
	}
	m.StepsLeft = b
	return 6
g:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch Q - 48 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		goto a
	}
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if base.B2i32(t == 0)|base.B2i32(t != D) != 0 {
		x = t
		y = D
		goto b
	}
	u = l0 + 2
	v = 8566066
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if f == 0 {
		x = f
		y = w
		goto b
	}
	E = 1
	if f == w {
		u = u + E
		v = v + E
		goto o
	}
	x = f
	y = w
b:
	if x-y != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N != 119 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if O != 111 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if P != 0 {
		goto a
	}
	m.StepsLeft = b
	return 2
j:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if base.B2i32(n == 0)|base.B2i32(n != B) != 0 {
		r = n
		s = B
		goto c
	}
	o = l0 + 2
	p = 8549618
p:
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
	C = 1
	if e == q {
		o = o + C
		p = p + C
		goto p
	}
	r = e
	s = q
c:
	if r-s == 0 {
		goto q
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if J != 110 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if K != 101 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
i:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if base.B2i32(g == 0)|base.B2i32(g != z) != 0 {
		k = g
		l = z
		goto d
	}
	h = l0 + 2
	i = 8398786
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if d == 0 {
		k = d
		l = j
		goto d
	}
	A = 1
	if d == j {
		h = h + A
		i = i + A
		goto r
	}
	k = d
	l = j
d:
	if k-l != 0 {
		goto a
	}
	m.StepsLeft = b
	return 4
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if G != 101 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if H != 119 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return 3
q:
	m.StepsLeft = b
	return 5
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if S != 0 {
		goto a
	}
	m.StepsLeft = b
	return 7
m:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if R != 0 {
		goto a
	}
	m.StepsLeft = b
	return 6
}
func Fn18638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, e, B, f, C, D, E, F, n, G, o, H, I, J, d int32
	var g, p, q, h, i, j, k, K, l, r, L, s, N, t, O, u int32
	var v, P, w, x, y, z int32
	A = l5
	c = l4 - l3
	e = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < e {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	f = B - c
	if f < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = f
	C = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = C + c
	d = f
	g = e
c:
	p = 0
	if base.B2i32(c <= p)|base.B2i32(p < g) != 0 {
		goto a
	}
	q = 1
	h = l3 << (uint(q) % 32)
	i = l3
	j = d << (uint(q) % 32)
	k = d
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if l < 0 {
		goto e
	}
	r = l >> 5
f:
	if uint32(i) < uint32(r) {
		goto g
	}
	t = 65535
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u != 0 {
		goto i
	}
	v = l0 + 4
j:
	*(*uint16)(unsafe.Add(a, uint32(v+j))) = uint16(t)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if u != 0 {
		goto k
	}
	w = l0 + 84
l:
	*(*uint8)(unsafe.Add(a, uint32(w+k))) = uint8(A)
	x = 2
	y = 1
	z = i + y
	if l4 != z {
		h = h + x
		i = z
		j = j + x
		k = k + y
		goto d
	}
a:
	m.StepsLeft = b
	return c
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l1 != D {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F != 0 {
		goto n
	}
	n = 40
o:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	o = G + l1
	if !(n-o < c) {
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + c
		d = o
		g = e
		goto c
	}
m:
	m.StepsLeft = b - 1
	H = Fn18636(m, l0, l1, c, l6)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l6)))
	d = H
	g = J
	goto c
n:
	n = E
	goto o
p:
	m.StepsLeft = b
	return 0
e:
	r = K
	goto f
g:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l&2 != 0 {
		goto q
	}
	s = L
r:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(s+h))))
	t = N
	goto h
q:
	s = l2 + 6
	goto r
i:
	v = O
	goto j
k:
	w = P
	goto l
}
func Fn18678(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, z, c, A, B, o, p, g, h, C, k, l, D, n, q, d int32
	var r, s, t, f, e, E, F, G, H, I, J, K, L, u, N, O int32
	var P, Q, R, S, T, U, i, v, w, V, x, y, W, X, Y int32
	_, _, _, _, _, _, _, _ = F, H, J, N, P, R, T, X
	j = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	A = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(A)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 23198628
	B = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	o = int32(*(*int16)(unsafe.Add(b, uint32(l1)+4)))
	if o < j {
		goto g
	}
	p = o >> 5
h:
	if p <= 0 {
		goto d
	}
	g = j
	h = j
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	k = int32(*(*int16)(unsafe.Add(b, uint32(l1)+4)))
	if k < 0 {
		goto j
	}
	l = k >> 5
k:
	if uint32(l) <= uint32(h) {
		f = 65535
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if k&2 != 0 {
		goto l
	}
	n = D
m:
	q = n + h<<1
	d = int32(*(*uint16)(unsafe.Add(b, uint32(q))))
	if d&63488 != 55296 {
		f = d
		goto b
	}
	if d&1024 == 0 {
		goto n
	}
	if h <= 0 {
		f = d
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(b, uint32(q-2))))
	if t&64512 != 55296 {
		f = d
		goto b
	}
	f = d + t<<10 - 56613888
b:
	e = f
o:
	switch e - 37 {
	case 0, 6, 8:
		goto e
	case 1, 3, 4, 5, 7:
		goto f
	case 2:
		goto p
	default:
	}
	if e == 164 {
		goto e
	}
	if e != 8240 {
		goto f
	}
e:
	if g == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	J = Fn17203(m, l0, e)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = g
c:
	if uint32(e) < 65536 {
		goto r
	}
	v = 2
s:
	w = v + h
	V = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	x = int32(*(*int16)(unsafe.Add(b, uint32(l1)+4)))
	if x < 0 {
		goto t
	}
	y = x >> 5
u:
	if w < y {
		g = i
		h = w
		goto i
	}
	if i == 0 {
		goto d
	}
	W = 39
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(W)
	m.StepsLeft = a - 1
	X = Fn17173(m, l0, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	p = B
	goto h
p:
	m.StepsLeft = a - 1
	T = Fn17173(m, l0, 55394226, 0, -1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 55394226
	i = g
	goto c
f:
	if g == 2 {
		goto v
	}
	m.StepsLeft = a - 1
	R = Fn17203(m, l0, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	i = g
	goto c
j:
	l = C
	goto k
l:
	n = l1 + 6
	goto m
n:
	r = h + 1
	if r == l {
		f = d
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(b, uint32(n+r<<1))))
	if s&64512 != 56320 {
		f = d
		goto b
	}
	e = d<<10 + s - 56613888
	goto o
q:
	E = 39
	*(*uint16)(unsafe.Add(b, uint32(c)+10)) = uint16(E)
	m.StepsLeft = a - 1
	F = Fn17173(m, l0, c+10, 0, 1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn17203(m, l0, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		i = 2
		goto c
	}
a:
	m.StepsLeft = a
	return
v:
	L = 39
	*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(L)
	u = 0
	m.StepsLeft = a - 1
	N = Fn17173(m, l0, c+12, u, 1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn17203(m, l0, e)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = u
	goto c
r:
	v = 1
	goto s
t:
	y = V
	goto u
}
func Fn18682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, w, b, x, l, n, d, g, h, o, p, y, i, j, z, q int32
	var A, B, r, s, C, t, u, k, D, E, F, G, v, e int32
	var H, I int64
	f = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l < f {
		goto c
	}
	n = l >> 5
d:
	if n == 0 {
		e = f
		goto a
	}
	d = 0
	g = f
	h = f
	o = f
	p = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d < 0 {
		e = g
		goto a
	}
	if d != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if t < 0 {
		goto g
	}
	u = t >> 5
h:
	if u <= 0 {
		e = g
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	m.StepsLeft = c - 1
	Fn18680(m, b+32, b, l0, l2)
	a = m.M
	c = m.StepsLeft
	k = 0
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k < D {
		e = k
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if v != l1 {
		d = G
		g = k
		h = E
		o = F
		p = v
		goto e
	}
	e = 1
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
c:
	n = x
	goto d
f:
	switch h {
	case 0:
	default:
		goto b
	case 2:
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if r < 0 {
		goto j
	}
	s = r >> 5
k:
	if d < s {
		goto b
	}
	e = g
	goto a
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if i < 0 {
		goto l
	}
	j = i >> 5
m:
	if base.B2i32(uint32(j) <= uint32(d))|base.B2i32(d != j-1) != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i&2 != 0 {
		goto n
	}
	q = z
o:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+q))))
	if A != 39 {
		goto b
	}
	e = 0
	goto a
l:
	j = y
	goto m
n:
	q = l0 + 6
	goto o
j:
	s = B
	goto k
g:
	u = C
	goto h
}
func Fn18726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, B, b, d, C, h, D, E, F, G, H, I, J, e, q, i int32
	var r, s, K, L, t, u, g, j, v, w, k, x, l, y, z, A int32
	var n, o int32
	var p int64
	f = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == -1 {
		o = f
		goto a
	}
	if 14 <= uint32(d) {
		goto e
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(C)
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	h = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	m.StepsLeft = c - 1
	F = Fn18725(m, l0, b, 0)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	if F != 0 {
		goto g
	}
	if d != 1 {
		n = f
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if J != 0 {
		n = f
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if q <= 0 {
		l = e
		goto c
	}
	i = e + q
	r = e + 1
	if r < i {
		goto h
	}
	s = r
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if L != 0 {
		goto j
	}
	t = l0 + 88
k:
	u = 0
	g = e
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g+t))))
	switch j - 32 {
	case 0, 6:
		k = 1
		goto d
	default:
	}
	v = base.B2i32(j == 34)
	if j == 34 {
		k = v
		goto d
	}
	w = 1
	if (u^w)&w == 0 {
		l = g
		goto c
	}
	k = v
d:
	x = g + 1
	if x < i {
		u = k
		g = x
		goto l
	}
	l = s
c:
	y = l - e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	z = y
	A = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = z
	n = A
b:
	o = n
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return o
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	o = f
	goto a
f:
	m.StepsLeft = c
	return 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = I
	A = 1
	goto m
h:
	s = i
	goto i
j:
	t = K
	goto k
}
func Fn18759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, v, c, P, l, Q, R, w, d, h, x, S, T, U, V, n int32
	var W, y, i, j, z, X, o, k, p, A, B, C, e, Y, D, Z int32
	var q, r, E, F, s, G, t, H, I, J, K, L, f, u, N, g int32
	var aa, ab, ac, ad, ae int32
	var af int64
	O = m.G0
	v = 32
	c = O - v
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = v
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55116764
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 23198628
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55395304
	m.StepsLeft = b - 1
	l = Fn17328(m, l0+112, l2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < R {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 10741
	if l1 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	g = Fn17078(m, 64)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ad {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
d:
	m.StepsLeft = b - 1
	Fn17338(m, l, g, l2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return 0
f:
	w = 1
	d = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = d + 4
	m.StepsLeft = b - 1
	x = Fn17191(m, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < T {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
e:
	m.StepsLeft = b - 1
	Fn17338(m, l, x, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < V {
		goto c
	}
	n = 0
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = int32(*(*int16)(unsafe.Add(a, uint32(d)+8)))
	if y < n {
		goto j
	}
	i = y >> 5
k:
	j = 5
	z = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if z&1 != 0 {
		f = 255
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	o = base.I32_extend16_s(z)
	if o < 0 {
		goto l
	}
	k = o >> 5
m:
	if n < k {
		goto n
	}
	p = k
o:
	A = k - p
	if i < A {
		goto p
	}
	B = A
q:
	C = 0
	if C <= i {
		goto r
	}
	e = C
s:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	D = 55395090
	Z = base.B2i32(e < j)
	q = base.B2i32(j < e) - Z
	if e < j {
		goto t
	}
	r = j
u:
	if r <= 0 {
		f = q
		goto b
	}
	if o&2 != 0 {
		goto v
	}
	E = Y
w:
	F = p<<1 + E
	if F == D {
		f = q
		goto b
	}
	s = F
	G = r + 1
	t = D
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if H == I {
		goto y
	}
	f = int32(uint32(H-I)>>15) | 1
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 55395090
	if base.I32_extend8_s(f) != 0 {
		goto z
	}
	u = 0
A:
	N = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if N != 0 {
		w = u
		d = N
		goto i
	}
	if u&255 == 0 {
		goto c
	}
	goto g
j:
	i = W
	goto k
l:
	k = X
	goto m
n:
	p = n
	goto o
p:
	B = i
	goto q
r:
	e = B
	goto s
t:
	r = e
	goto u
v:
	E = d + 10
	goto w
y:
	J = 2
	K = 1
	L = G - K
	if K < L {
		s = s + J
		G = L
		t = t + J
		goto x
	}
	f = q
	goto b
z:
	u = w
	goto A
h:
	ab = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(g))) = 23198628
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 55395090
	af = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	m.StepsLeft = b - 1
	Fn17231(m, g, c+8)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn18807(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	var C, D int64
	_, _, _, _, _ = f, i, l, p, A
	d = m.G0
	c = d - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	switch l2 + 10 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	A = Fn17186(m, l0, z+388)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
c:
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23198628
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 55396060
	D = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	m.StepsLeft = b - 1
	Fn17231(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
d:
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23198628
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 55396060
	C = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b - 1
	Fn17231(m, l0, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	m.StepsLeft = b - 1
	Fn18626(m, l0, l1+40, t, c+20)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = b - 1
	Fn18625(m, l0, l1+40)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	Fn18808(m, l0, l1, c+20)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	p = Fn17186(m, l0, o+772)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	l = Fn17186(m, l0, k+196)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
j:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	i = Fn17186(m, l0, h+1796)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
k:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	f = Fn17186(m, l0, e+452)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
}
func Fn19109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, y, z, e, A, B, h, C, n, o, D, p, q, i, j int32
	var r, s, c, E, f, F, k, l, t, u, g, v, w int32
	if 65536 <= l1 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	switch y {
	case 0:
		goto e
	case 1:
		goto f
	default:
		w = -1
	}
g:
	m.StepsLeft = b
	return w
a:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if s == 0 {
		goto h
	}
	c = 0
	E = m.G0
	f = E - 16
	m.G0 = f
	m.StepsLeft = b - 1
	F = Fn19099(m, s, l1, c, c, c, c, f+12, l3, 1)
	a = m.M
	b = m.StepsLeft
	if F < 2 {
		g = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = int32(uint32(k)>>24) & 31
	if 3 < uint32(l) {
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k & 16777215
	t = 0
	if k < t {
		goto i
	}
	u = t - l
j:
	g = u
b:
	m.G0 = f + 16
	v = g >> 31
	w = g ^ v - v
	goto g
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+201)))
	if x&1 == 0 {
		goto a
	}
	goto d
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	n = 2
	o = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d+l1>>10<<(uint(o)%32)))))
	p = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>(uint(n)%32))&252+D<<(uint(n)%32))))
	q = l1 & 15
	i = int32(*(*uint16)(unsafe.Add(a, uint32(C+p<<5&2097120+q<<(uint(o)%32)))))
	j = 0
	if base.B2i32(int32(uint32(p)>>(uint(q)%32))&65536 == j)&(base.B2i32(i == j)|base.B2i32(l3|base.B2i32(uint32(l1-57344) < 6400) == j)&base.B2i32(131071 < uint32(l1-983040))) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	if uint32(i) < 256 {
		goto k
	}
	r = 2
l:
	m.StepsLeft = b
	return r
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	e = 1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d+l1>>10<<(uint(e)%32)))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>3)&126+A<<(uint(e)%32)))))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(z+l1&15<<(uint(e)%32)+B<<(uint(e)%32)))))
	if l3 != 0 {
		goto m
	}
	if uint32(h) < 3072 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h & 255
	m.StepsLeft = b
	return 1
m:
	if 2047 < uint32(h) {
		goto n
	}
	goto a
k:
	r = 1
	goto l
h:
	m.StepsLeft = b
	return 0
i:
	u = l
	goto j
}
func Fn19438(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, n, w, x, y, z, j, o, d, A, e, l, k, B, p int32
	var C, D, q, E, F, r, G, H, I, f, s, g, t, h, J, u int32
	var K, L, N, O, P int32
	var i int64
	_, _, _ = A, L, O
	v = m.G0
	c = v - 400
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if n == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if base.B2i32(x != -1)|base.B2i32(4294967294 < uint64(l1+2147483647)) != 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[84]))))
	if y&1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn19432(m, l0, base.I32_wrap_i64(l1), base.I32_wrap_i64(int64(uint64(l1)>>63)), l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	m.G0 = c + 400
	m.StepsLeft = b
	return l2
e:
	m.StepsLeft = b - 1
	Fn17175(m, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = j
	o = 8
	d = c + o
	*(*int32)(unsafe.Add(a, uint32(d))) = 55394524
	m.StepsLeft = b - 1
	A = Fn18628(m, c+12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = j
	*(*uint8)(unsafe.Add(a, uint32(d)+148)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c + 160
	*(*uint8)(unsafe.Add(a, uint32(d)+136)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d))) = 55394668
	e = c + 296
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(e))) = 55390548
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = i
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(l)
	k = c + 360
	B = 16
	*(*uint8)(unsafe.Add(a, uint32(k)+10)) = uint8(B)
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k))) = 55391088
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 9076928
	m.StepsLeft = b - 1
	Fn18518(m, e, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	q = c + 380
	m.StepsLeft = b - 1
	Fn19055(m, D+752, d, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if 0 < F {
		goto b
	}
	r = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	m.StepsLeft = b - 1
	H = Fn18726(m, d, l3, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r < 0 {
		goto f
	}
	f = r >> 5
g:
	s = 0
	if base.B2i32(f == s)|base.B2i32(H == s) != 0 {
		goto b
	}
	g = c + 384
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = 55420876
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	if f == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if J == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if u == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f + u
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K + f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 23198680
	m.StepsLeft = b - 1
	L = Fn18723(m, d, c+384, c+380)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn18735(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
f:
	f = G
	goto g
}
func Fn19489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, C, d, D, E, F, k, G, e, H, I, l, J, K int32
	var L, N, O, n, o, p, q, P, g, r, Q, s, t, u, v, R int32
	var h, w, S, T, i, U, V, W, x, X, Y, y, Z, aa, f, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, z, j, al, am, an, ao, ap int32
	var aq, ar, as, at int32
	_, _, _ = U, ag, as
	A = m.G0
	c = A - 48
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	m.StepsLeft = b - 1
	d = Fn18596(m, c+28, c+24, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < F {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if G == 0 {
		goto k
	}
l:
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if W <= 0 {
		goto m
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	m.StepsLeft = b - 1
	Fn18600(m, y+20, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(aa)
	m.StepsLeft = b - 1
	f = Fn17078(m, 2848)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ai {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
e:
	m.StepsLeft = b - 1
	Fn18446(m, f, d+12, l2)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ak <= 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
p:
	m.StepsLeft = b - 1
	Fn19414(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	as = Fn18589(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
a:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	e = Fn18597(m, c+4, k+20)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == d {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 4
	J = *(*int32)(unsafe.Add(a, uint32(I-l)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(L-l)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if K != O {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n != 0 {
		goto s
	}
	o = -1
	p = int32(*(*int8)(unsafe.Add(a, uint32(e)+10)))
	if p < 0 {
		g = o
		goto f
	}
	q = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	if q < 0 {
		g = o
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[85])))
	g = P + q
f:
	r = g<<2 + 55391216
t:
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s != 0 {
		goto u
	}
	t = -1
	u = int32(*(*int8)(unsafe.Add(a, uint32(d)+10)))
	if u < 0 {
		h = t
		goto g
	}
	v = int32(*(*int16)(unsafe.Add(a, uint32(d)+8)))
	if v < 0 {
		h = t
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[85])))
	h = R + v
g:
	w = h<<2 + 55391216
v:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	T = Fn24546(m, Q, S)
	a = m.M
	b = m.StepsLeft
	i = base.B2i32(T == 0)
h:
	m.StepsLeft = b - 1
	U = Fn18589(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	goto l
q:
	i = 1
	goto h
r:
	i = 0
	goto h
s:
	r = n + 52
	goto t
u:
	w = s + 52
	goto v
m:
	x = l0 + 338
	if l1 == 0 {
		Y = 0
		*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(Y)
		goto d
	}
	m.StepsLeft = b - 1
	Fn17127(m, x, l1, 3)
	a = m.M
	b = m.StepsLeft
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+344)) = uint16(X)
	goto d
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+156))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ag = Fn18450(m, f, ae)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	j = *(*int32)(unsafe.Add(a, uint32(z)+744))
	if j != 0 {
		goto w
	}
i:
	*(*int32)(unsafe.Add(a, uint32(z)+744)) = f
	goto p
w:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn19550(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, h, r, s, t, u, i, v, w, x, y, j, z, d, A int32
	var B, C, D, E, e, F, k, l, G, H, I, J, K, L, N, O int32
	var n, P, f, Q, R, S, T, U, g, V, o, p, W, X, Y, Z int32
	var aa, ab int64
	var ac float64
	_, _, _, _, _, _, _, _ = A, C, G, I, Q, S, W, Y
	q = m.G0
	c = q - 160
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto b
	}
	if l1 <= 9007199254740991 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	m.StepsLeft = b - 1
	ab = m.T0[L].(func(*base.Module, int32, int64) int64)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 23198628
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	n = Fn18557(m, c, ab)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = c + 96
	m.StepsLeft = b - 1
	Q = Fn18459(m, O, n, f, l5)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn18562(m, n)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)+104))
	o = int32(*(*int16)(unsafe.Add(a, uint32(c)+100)))
	if o < g {
		goto e
	}
	p = o >> 5
f:
	m.StepsLeft = b - 1
	W = Fn17228(m, l2, U+l3, g, f, g, p)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Y = Fn17192(m, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+32))
	m.StepsLeft = b - 1
	aa = m.T0[s].(func(*base.Module, int32, int64) int64)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn19653(m, h, aa, l2, t+l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 23198628
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+36))
	m.StepsLeft = b - 1
	ac = m.T0[x].(func(*base.Module, int32, float64) float64)(m, l0, base.F64_convert_i64_s(l1))
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn18556(m, c, ac)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = c + 96
	m.StepsLeft = b - 1
	A = Fn18459(m, i, j, d, l5)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn18562(m, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+104))
	k = int32(*(*int16)(unsafe.Add(a, uint32(c)+100)))
	if k < e {
		goto g
	}
	l = k >> 5
h:
	m.StepsLeft = b - 1
	G = Fn17228(m, l2, E+l3, e, d, e, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn17192(m, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
g:
	l = F
	goto h
e:
	p = V
	goto f
}
func Fn19733(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, I, k, e, r, J, K, L, N, h, l, c, n, s, O, P int32
	var f, Q, i, t, u, v, R, w, S, x, y, o, p, q, d, z int32
	var T, U, A, B, C, D, E, F int32
	var j, G, H int64
	_, _ = L, T
	g = 0
	I = *(*int32)(unsafe.Add(a, uint32(l5)))
	if I <= g {
		goto d
	}
	F = g
e:
	m.StepsLeft = b
	return F
d:
	k = 0
	if base.B2i32(l3 == k)&base.B2i32(l4 != k)|(base.B2i32(l4 < k)|base.B2i32(l2 < l1)) != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	j = int64(*(*int32)(unsafe.Add(a, uint32(l0)+80)))
	if l1 < j {
		goto g
	}
	G = j
h:
	if 0 <= l1 {
		goto i
	}
	r = 0
j:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+64))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, e, r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l2 < j {
		goto k
	}
	H = j
l:
	if 0 <= l2 {
		goto m
	}
	l = 0
n:
	if l <= h {
		goto o
	}
	c = g
	n = h
	s = h
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	m.StepsLeft = b - 1
	f = m.T0[P].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if uint32(f) < 65536 {
		goto q
	}
	i = 2
r:
	t = i + c
	if t <= l4 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	o = t
	p = n + i
	q = s
t:
	if p < l {
		c = o
		n = p
		s = q
		goto p
	}
	d = o
	z = q
u:
	m.StepsLeft = b - 1
	T = Fn19732(m, l0, base.I64_extend_i32_s(z), 1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = 0
	if base.B2i32(l5 == A)|base.B2i32(d < A) != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < B {
		goto b
	}
	if d < l4 {
		goto v
	}
	if l4 == d {
		goto w
	}
	D = 15
x:
	E = D
y:
	*(*int32)(unsafe.Add(a, uint32(l5))) = E
b:
	F = d
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	m.StepsLeft = b
	return 0
g:
	G = l1
	goto h
i:
	r = base.I32_wrap_i64(G)
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	H = l2
	goto l
m:
	l = base.I32_wrap_i64(H)
	goto n
o:
	d = g
	z = h
	goto u
c:
	y = n + i
	o = x
	p = y
	q = y
	goto t
q:
	i = 1
	goto r
s:
	if !(uint32(f) <= 65535) {
		v = l3 + c<<1
		R = int32(uint32(f)>>10) - 10304
		*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(R)
		w = 2
		S = f&1023 | 56320
		*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(S)
		x = c + w
		goto c
	}
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(l3+c<<(uint(u)%32)))) = uint16(f)
	x = c + u
	goto c
v:
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+d<<1))) = uint16(C)
	if B == -124 {
		E = C
		goto y
	}
	goto b
w:
	D = -124
	goto x
}
func Fn19764(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, r, g, h, s, t, i, c, j, k, u, l, n, o, p int32
	var v, w, x, y, z, A, B, G, d, C, H, I, J, K, D, E int32
	var L, e, F int32
	var N, O int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	q = l0 + f<<2
	r = q + 308
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if h != 0 {
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	L = *(*int32)(unsafe.Add(a, uint32(E)))
	if 0 < L {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 66048
	e = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if e == 0 {
		goto a
	}
	F = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+40)) = uint16(F)
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(F)
	O = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(e))) = O
a:
	m.StepsLeft = b
	return
d:
	s = q + 312
	t = 3
	if l1 <= t {
		goto f
	}
	i = l1
g:
	if i <= h {
		goto h
	}
	v = s
	w = h
	x = f
	y = g
	z = r
i:
	if 2 < l1 {
		goto a
	}
	if l1 == w {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	G = *(*int32)(unsafe.Add(a, uint32(B)))
	if 0 < G {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 66055
	d = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if d == 0 {
		goto b
	}
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(C)
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(C)
	N = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(d))) = N
b:
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(z))) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = x - 1
	m.StepsLeft = b - 1
	I = Fn19747(m, y)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17093(m, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = j - 1
	goto e
f:
	i = t
	goto g
h:
	c = s
	j = f
	k = g
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	l = *(*int32)(unsafe.Add(a, uint32(c-8)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if n == 0 {
		goto j
	}
	o = j - 1
	p = c - 4
	if i <= n {
		c = p
		j = o
		k = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = o
	v = p
	w = n
	x = o
	y = l
	z = p - 4
	goto i
c:
	m.StepsLeft = b
	return
}
func Fn20024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, A, i, f, j, r, k, B, s, c, g, t, u, l, n, v int32
	var o, C, w, d, x, D, y, e, E, F, G, H, I, z, p, J int32
	var q int32
	h = 0
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < A {
		q = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	if f == 0 {
		y = -1
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	r = 2
	k = base.I32_div_s(f, r)
	B = *(*int32)(unsafe.Add(a, uint32(j+k<<(uint(r)%32))))
	s = *(*int32)(unsafe.Add(a, uint32(i+B<<3)+4))
	if l1 == s {
		d = k
		goto b
	}
	c = k
	g = h
	t = f
	u = s
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) < uint32(u) {
		goto f
	}
	if c == g {
		goto g
	}
	l = c
	n = t
h:
	v = 2
	o = base.I32_div_s(l+n, v)
	C = *(*int32)(unsafe.Add(a, uint32(j+o<<(uint(v)%32))))
	w = *(*int32)(unsafe.Add(a, uint32(i+C<<3)+4))
	if l1 != w {
		c = o
		g = l
		t = n
		u = w
		goto e
	}
	d = o
b:
	x = 0
	if d < x {
		y = d
		goto c
	}
	if f <= d {
		q = x
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j+d<<2)))
	m.StepsLeft = b
	return D
a:
	m.StepsLeft = b
	return q
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if -1 <= e {
		goto i
	}
j:
	m.StepsLeft = b - 1
	F = Fn18111(m, l0+472, e+1, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if F == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	z = H
	p = I
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = p + 1
	*(*int64)(unsafe.Add(a, uint32(z+p<<3))) = base.I64_extend_i32_u(l1) << 32
k:
	m.StepsLeft = b - 1
	Fn17600(m, l0+452, e, y^-1, l2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	q = e
	goto a
g:
	d = -2 - c
	goto b
f:
	if c == g {
		d = c ^ -1
		goto b
	}
	l = g
	n = c
	goto h
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if e < E {
		z = i
		p = e
		goto l
	}
	goto j
d:
	m.StepsLeft = b
	return 0
}
func Fn20290(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, H, I, J, v, w, K, L, N, O, P, Q, R, G, S int32
	var x, T, y, U, e, z, V, f, g, A, W, h, i, j, B, X int32
	var k, l, n, C, Y, o, p, q, D, Z, r, s, t, E, aa, u int32
	var d int32
	var ab, ac float64
	F = 1
	if l0 == l1 {
		d = F
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn17083(m, l1, 55445732, 55442828, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto i
	}
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	J = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if I == J {
		d = F
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+100))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if w == 0 {
		goto j
	}
	if v == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, w, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto i
	}
	if N == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if P == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	R = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if Q != R {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	ac = *(*float64)(unsafe.Add(a, uint32(c)+104))
	if base.F64_eq(ab, ac) != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return d
i:
	m.StepsLeft = b
	return 0
c:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+88)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	if G != S {
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if x != T {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+70)))
	if y != U {
		goto a
	}
	e = 0
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+72)))
	if z != V {
		d = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if f|g == 0 {
		h = 1
		goto d
	}
	A = 0
	if base.B2i32(f != A)^base.B2i32(g != A) != 0 {
		h = A
		goto d
	}
	if f == g {
		h = 1
		goto d
	}
	m.StepsLeft = b - 1
	W = Fn24540(m, f, g, base.I32_extend16_s(x)<<3)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(W == 0)
d:
	if h == 0 {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if i|j == 0 {
		k = 1
		goto e
	}
	B = 0
	if base.B2i32(i != B)^base.B2i32(j != B) != 0 {
		k = B
		goto e
	}
	if i == j {
		k = 1
		goto e
	}
	m.StepsLeft = b - 1
	X = Fn24540(m, i, j, base.I32_extend16_s(y)<<2)
	a = m.M
	b = m.StepsLeft
	k = base.B2i32(X == 0)
e:
	if k == 0 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if l|n == 0 {
		o = 1
		goto f
	}
	C = 0
	if base.B2i32(l != C)^base.B2i32(n != C) != 0 {
		o = C
		goto f
	}
	if l == n {
		o = 1
		goto f
	}
	m.StepsLeft = b - 1
	Y = Fn24540(m, l, n, base.I32_extend16_s(z)<<3)
	a = m.M
	b = m.StepsLeft
	o = base.B2i32(Y == 0)
f:
	if o == 0 {
		d = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	q = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if p|q == 0 {
		r = 1
		goto g
	}
	D = 0
	if base.B2i32(p != D)^base.B2i32(q != D) != 0 {
		r = D
		goto g
	}
	if p == q {
		r = 1
		goto g
	}
	m.StepsLeft = b - 1
	Z = Fn24540(m, p, q, base.I32_extend16_s(G)<<3)
	a = m.M
	b = m.StepsLeft
	r = base.B2i32(Z == 0)
g:
	if r == 0 {
		d = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if s|t == 0 {
		u = 1
		goto h
	}
	E = 0
	if base.B2i32(s != E)^base.B2i32(t != E) != 0 {
		u = E
		goto h
	}
	if s == t {
		u = 1
		goto h
	}
	m.StepsLeft = b - 1
	aa = Fn24540(m, s, t, base.I32_extend16_s(x+y+z))
	a = m.M
	b = m.StepsLeft
	u = base.B2i32(aa == 0)
h:
	d = u
	goto b
j:
	if v == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn20295(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, C, D, g, p, E, F, G, q, H, r, I, J, s, K, j int32
	var f, d, t, u, L, h, v, N, O, P, k, l, w, x, n, y int32
	var z, Q, A, B, e, o, R, S, T, U, i int32
	c = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c < C {
		i = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if D == 2 {
		goto c
	}
	g = l0 + 148
	p = 0
	E = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if E == p {
		goto g
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H != 1 {
		r = p
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return i
e:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < K {
		i = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j == 0 {
		e = c
		goto b
	}
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+140)))
	if f <= 0 {
		e = c
		goto b
	}
	if 4 <= uint32(f) {
		goto j
	}
	w = c
	x = c
k:
	n = j + x<<2
	y = f & 3
	z = w
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	A = z + base.B2i32(Q != 0)
	B = y - 1
	if B != 0 {
		n = n + 4
		y = B
		z = A
		goto l
	}
	e = A
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if o == 0 {
		i = e
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+36))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	if T != 0 {
		goto m
	}
	i = e + 1
	goto a
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if s <= 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	m.StepsLeft = b
	return 0
n:
	if r == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn20292(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = J
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	goto e
g:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	F = 1
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(F)
	goto h
d:
	goto n
i:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	r = q
	goto d
f:
	m.StepsLeft = b
	return 0
j:
	d = j
	t = c
	u = c
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 0
	v = 4
	N = *(*int32)(unsafe.Add(a, uint32(d+v)))
	O = *(*int32)(unsafe.Add(a, uint32(d+8)))
	P = *(*int32)(unsafe.Add(a, uint32(d+12)))
	k = t + base.B2i32(L != h) + base.B2i32(N != h) + base.B2i32(O != h) + base.B2i32(P != h)
	l = u + v
	if f&32764 != l {
		d = d + 16
		t = k
		u = l
		goto o
	}
	if f&3 == 0 {
		e = k
		goto b
	}
	w = k
	x = l
	goto k
m:
	m.StepsLeft = b
	return e + 2
}
func Fn20296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, d, B, C, e, o, D, E, F, p, G, q, H, I, r, f int32
	var J, K, s, t, g, u, j, h, v, w, k, l, x, y, L, c int32
	var i, n, N, O, P, Q, R, z int32
	A = m.G0
	d = A - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < B {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if C == 2 {
		goto b
	}
	e = l0 + 148
	o = 0
	D = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if D == o {
		goto g
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G != 1 {
		q = o
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	f = 0
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f < J {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	s = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	t = 0
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(s == t)|base.B2i32(g <= t) != 0 {
		c = f
		i = g
		goto e
	}
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+140)))
	if u <= 0 {
		c = f
		i = g
		goto e
	}
	j = s
	h = f
	v = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if w != 0 {
		goto k
	}
	l = h
l:
	x = v - 1
	if x != 0 {
		j = j + 4
		h = l
		v = x
		goto j
	}
	y = l
m:
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = y
	i = L
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if base.B2i32(n == 0)|base.B2i32(i <= c) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i - c
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+72))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32))(m, n, d+12, l2+c<<2, d+8, l4)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Q {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = R + c
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	goto a
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if r <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	goto a
p:
	if q == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn20292(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	goto d
g:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	E = 1
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(E)
	goto h
c:
	goto p
i:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	q = p
	goto c
f:
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l2+h<<2))) = w
	k = h + 1
	if g <= k {
		y = k
		goto m
	}
	l = k
	goto l
n:
	z = c
	goto o
}
func Fn20336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, h, q, d, r, s, k, t, u, e, v, w, f, x, i, y int32
	var z, A, j, l, B, C, D, E, c, F, G, n, H, I, J, K int32
	var L, N, O, g int32
	var o int64
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn20302(m, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	k = Fn17078(m, 24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn17331(m, k, 0, 10739, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < w {
		goto d
	}
	f = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f < x {
		goto i
	}
	m.StepsLeft = b - 1
	c = Fn17078(m, 124)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < J {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
d:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	g = 0
b:
	m.StepsLeft = b
	return g
k:
	m.StepsLeft = b - 1
	Fn20323(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		g = 0
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	d = Fn17078(m, 124)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 32
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d))) = 55116764
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 68
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 23198628
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = 55443128
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = o
	g = d
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	g = 0
	goto b
i:
	i = 0
	if f < i {
		j = i
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if y <= f {
		j = i
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z+f<<2)))
	j = A
e:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	B = Fn17346(m, e, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 0 {
		goto l
	}
m:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E <= 0 {
		f = f + 1
		goto h
	}
	goto d
l:
	m.StepsLeft = b - 1
	Fn17337(m, e, l, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 32
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(c))) = 55116764
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 23198628
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = e
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 55443128
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = e
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n < I {
		goto k
	}
	g = c
	goto b
}
func Fn20418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, d, f, aV, aW, aX, aY, aq, aZ, ar, h, as, x, a0, a1, n int32
	var a2, at, y, a3, a4, i, o, au, z, av, a5, aw, a6, a7, ax, ay int32
	var e, c, A, az, B, C, D, p, aA, E, F, G, aB, H, I, J int32
	var q, aC, K, L, N, aD, O, P, Q, r, aE, R, S, T, aF, U int32
	var V, W, s, aG, X, Y, Z, aH, aa, ab, ac, t, aI, ad, ae, af int32
	var aJ, ag, ah, ai, u, aK, aj, ak, g, a8, a9, ba, bb, bc, bd, aL int32
	var be, aM, bf, aN, j, al, bg, aO, k, aP, am, bh, bi, v, bj, an int32
	var bk, bl, l, w, aQ, ao, aR, bm, aS, bn, bo, aT, ap int32
	aU = m.G0
	d = aU - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l1
	f = d + 4
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32, int32, int32))(m, f, l2, l4)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aY {
		goto b
	}
	aq = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aZ <= aq {
		ay = aq
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar != 0 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = 0
	y = *(*int32)(unsafe.Add(a, uint32(a2+at)))
	if at <= y {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i = n
	o = a4 + y&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = o
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if au != 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+0)))
	ax = a7
r:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ax
	ay = 1
n:
	if ay == 0 {
		goto b
	}
	e = 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if base.B2i32(A == 0)|base.B2i32(A != az) != 0 {
		E = A
		F = az
		goto g
	}
	B = c + 1
	C = 8406301
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if p == 0 {
		E = p
		F = D
		goto g
	}
	aA = 1
	if p == D {
		B = B + aA
		C = C + aA
		goto t
	}
	E = p
	F = D
g:
	if E-F == 0 {
		g = 4
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if base.B2i32(G == 0)|base.B2i32(G != aB) != 0 {
		K = G
		L = aB
		goto h
	}
	H = c + 1
	I = 8670973
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if q == 0 {
		K = q
		L = J
		goto h
	}
	aC = 1
	if q == J {
		H = H + aC
		I = I + aC
		goto u
	}
	K = q
	L = J
h:
	if K-L == 0 {
		goto v
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if base.B2i32(N == 0)|base.B2i32(N != aD) != 0 {
		R = N
		S = aD
		goto i
	}
	O = c + 1
	P = 8510041
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if r == 0 {
		R = r
		S = Q
		goto i
	}
	aE = 1
	if r == Q {
		O = O + aE
		P = P + aE
		goto w
	}
	R = r
	S = Q
i:
	if R-S == 0 {
		goto x
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if base.B2i32(T == 0)|base.B2i32(T != aF) != 0 {
		X = T
		Y = aF
		goto j
	}
	U = c + 1
	V = 8435565
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if s == 0 {
		X = s
		Y = W
		goto j
	}
	aG = 1
	if s == W {
		U = U + aG
		V = V + aG
		goto y
	}
	X = s
	Y = W
j:
	if X-Y == 0 {
		goto z
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if base.B2i32(Z == 0)|base.B2i32(Z != aH) != 0 {
		ad = Z
		ae = aH
		goto k
	}
	aa = c + 1
	ab = 8394224
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if t == 0 {
		ad = t
		ae = ac
		goto k
	}
	aI = 1
	if t == ac {
		aa = aa + aI
		ab = ab + aI
		goto A
	}
	ad = t
	ae = ac
k:
	if ad-ae == 0 {
		goto B
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if base.B2i32(af == 0)|base.B2i32(af != aJ) != 0 {
		aj = af
		ak = aJ
		goto l
	}
	ag = c + 1
	ah = 8448532
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if u == 0 {
		aj = u
		ak = ai
		goto l
	}
	aK = 1
	if u == ai {
		ag = ag + aK
		ah = ah + aK
		goto C
	}
	aj = u
	ak = ai
l:
	if aj-ak != 0 {
		goto d
	}
	g = 3
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+32))
	m.StepsLeft = b - 1
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, l2, d, l4)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bc {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd < 2 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aL)+832))
	if be != 259 {
		goto D
	}
	aM = 0
E:
	bf = *(*int32)(unsafe.Add(a, uint32(ba+aM)))
	if bf == 0 {
		goto d
	}
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(g+aL)+1104)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aN)
d:
	j = d + 4
	al = 0
	if e < al {
		ap = al
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bg <= e {
		ap = al
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if aO != 0 {
		goto F
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bj+e<<2)))
	if 0 <= an {
		goto G
	}
	bl = *(*int32)(unsafe.Add(a, uint32(v)+12))
	l = v
	w = bl + an&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = w
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aQ != 0 {
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+e<<2)))
	aT = bo
I:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aT
	ap = 1
m:
	if ap != 0 {
		e = e + 1
		goto s
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b
	return
o:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	as = *(*int32)(unsafe.Add(a, uint32(h)+20))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(ar+0))))
	if !(x < as) {
		a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
		i = h
		o = a1 + x - as
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = h
	o = a0 + x
	goto c
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i = n
	o = a3 + y
	goto c
q:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(au+0))))
	av = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if av <= z {
		goto J
	}
	aw = z
K:
	ax = aw | 1610612736
	goto r
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aw = a5 + (z - av)
	goto K
v:
	g = 5
	goto a
x:
	g = 0
	goto a
z:
	g = 1
	goto a
B:
	g = 2
	goto a
D:
	aM = 4
	goto E
F:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+20))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(aO+e<<1))))
	if !(am < aP) {
		bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
		l = k
		w = bi + am - aP
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = k
	w = bh + am
	goto e
G:
	bk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l = v
	w = bk + an
	goto e
H:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+e<<1))))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if aR <= ao {
		goto L
	}
	aS = ao
M:
	aT = aS | 1610612736
	goto I
L:
	bm = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aS = bm + (ao - aR)
	goto M
}
func Fn20424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, N, z, O, P, Q, R, S, o, T, A, U, V, W, X, Y int32
	var B, Z, C, aa, D, p, ab, q, E, ac, F, ad, j, G, H, ae int32
	var af, ag, ah, ai, e, f, I, r, aj, c, s, ak, al, am, k, t int32
	var an, ao, ap, u, aq, ar, J, as, g, h, K, v, at, d, w, au int32
	var av, aw, l, x, ax, ay, az, y, aA, aB, L, aC, i int32
	n = 1
	if l0 == l1 {
		i = n
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 4
	O = *(*int32)(unsafe.Add(a, uint32(N-z)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(Q-z)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if P != S {
		goto a
	}
	o = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 4
	U = *(*int32)(unsafe.Add(a, uint32(T-A)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(W-A)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if V != Y {
		j = o
		goto c
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if B&1 != 0 {
		goto k
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if C&1 != 0 {
		j = o
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = base.I32_extend16_s(B)
	if D < 0 {
		goto l
	}
	p = D >> 5
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = base.I32_extend16_s(C)
	if q < 0 {
		goto n
	}
	E = q >> 5
o:
	if p != E {
		j = o
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if q&2 != 0 {
		goto p
	}
	F = ac
q:
	m.StepsLeft = b - 1
	ad = Fn17204(m, l0+4, F, p)
	a = m.M
	b = m.StepsLeft
	j = base.B2i32(ad != 0)
c:
	G = j
r:
	if G == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, H, ae)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	if ah != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if e|f == 0 {
		goto e
	}
	I = 0
	if base.B2i32(e == I)|base.B2i32(f == I) != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r != aj {
		goto a
	}
	if r <= 0 {
		goto e
	}
	c = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 0
	if c < s {
		k = s
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ak <= c {
		k = s
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al+c<<2)))
	k = am
f:
	t = 0
	if c < t {
		u = t
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if an <= c {
		u = t
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+c<<2)))
	u = ap
g:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	m.StepsLeft = b - 1
	J = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	if J == 0 {
		goto t
	}
u:
	if J != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if g|h == 0 {
		i = n
		goto b
	}
	K = 0
	if base.B2i32(g == K)|base.B2i32(h == K) != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if v != at {
		goto a
	}
	if v <= 0 {
		i = n
		goto b
	}
	d = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 0
	if d < w {
		l = w
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if au <= d {
		l = w
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(av+d<<2)))
	l = aw
h:
	x = 0
	if d < x {
		y = x
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ax <= d {
		y = x
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ay+d<<2)))
	y = az
i:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	m.StepsLeft = b - 1
	L = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, l, y)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	if L == 0 {
		goto w
	}
j:
	if L == 0 {
		i = 1
		goto b
	}
a:
	i = 0
b:
	m.StepsLeft = b
	return i
k:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	G = Z & 1
	goto r
l:
	p = aa
	goto m
n:
	E = ab
	goto o
p:
	F = l1 + 10
	goto q
d:
	m.StepsLeft = b
	return 0
t:
	if c != r-1 {
		c = c + 1
		goto s
	}
	goto u
w:
	if d != v-1 {
		d = d + 1
		goto v
	}
	goto j
	goto j
}
func Fn20672(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, p, b, q, c, r, s, t, u, v, w, l, x, e, y, z int32
	var A, B, C, D, E, F, i int32
	var j, n, f, G, k, g float64
	var o int64
	h = 0
	p = m.G0
	b = p - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h < q {
		i = h
		goto c
	}
	j = base.F64_mul(l1, float64(8.64e+07))
	c = b + 8
	if l0 != 0 {
		goto d
	}
	n = base.F64_add(j, float64(-2.88e+07))
e:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*float64)(unsafe.Add(a, uint32(c))) = n
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = o
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(l)
	f = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(b))) = float64(0)
	x = m.G0
	e = x - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 55447960
	G = *(*float64)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = d - 1
	k = Fn20588(m, c, e+12, G, float64(29.530588853), l2)
	a = m.M
	d = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.G0 = e + 16
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < z {
		g = float64(0)
		goto b
	}
	if l0 != 0 {
		goto f
	}
	g = base.F64_floor(base.F64_div(base.F64_add(k, float64(2.88e+07)), float64(8.64e+07)))
b:
	i = base.I32_trunc_sat_f64_s(g)
c:
	m.G0 = b + 80
	m.StepsLeft = d
	return i
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	m.StepsLeft = d - 1
	m.T0[s].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, j, 0, c, b, l3)
	a = m.M
	d = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < u {
		i = h
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = base.F64_sub(j, base.F64_convert_i32_s(v+w))
	goto e
a:
	m.StepsLeft = d
	return 0
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	m.StepsLeft = d - 1
	m.T0[B].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, k, 0, b+76, b+72, l3)
	a = m.M
	d = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < D {
		g = float64(0)
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = base.F64_floor(base.F64_div(base.F64_add(k, base.F64_convert_i32_s(E+F)), float64(8.64e+07)))
	goto b
}
func Fn20772(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var aQ, aR, O, P, c, v, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var Q, a2, a3, R, S, d, w, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, T, be, bf, U, V, e, x, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, W, bq, br, X, Y, f, y, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, Z, bC, bD, aa, ab, g, z, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, ac, bO, bP, ad, ae, h, A, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, af, b0, b1, ag, ah, i, B, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, ai, cc, cd, aj, ak, j, C, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, al, co, cp, am, an, k, D, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, ao, cA, cB, ap, aq, l, E, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, ar, cM, cN, as, at, n, F int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, au, cY, cZ, av, aw, o int32
	var G, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, ax, da, db, ay, az int32
	var p, H, dc, dd, de, df, dg, dh, di, dj, dk, dl, aA, dm, dn, aB int32
	var aC, q, I, do, dp, dq, dr, ds, dt, du, dv, dw, dx, aD, dy, dz int32
	var aE, aF, r, J, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, aG, dK int32
	var dL, aH, aI, s, K, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, aJ int32
	var dW, dX, aK, aL, t, L, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var aM, d8, d9, aN, aO, u, N, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, aP, ek int32
	if l0 == 0 {
		goto s
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, _consts[93])))
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if aR != 0 {
		goto t
	}
	aZ = aQ
u:
	if aZ&255 != 0 {
		goto v
	}
	a0 = 0
w:
	a1 = a0
x:
	Q = a1
a:
	if Q == 0 {
		goto y
	}
	if l0 == 0 {
		goto z
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, _consts[94])))
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if a3 != 0 {
		goto A
	}
	bb = a2
B:
	if bb&255 != 0 {
		goto C
	}
	bc = 0
D:
	bd = bc
E:
	T = bd
b:
	if T == 0 {
		goto F
	}
	if l0 == 0 {
		goto G
	}
	be = int32(*(*uint8)(unsafe.Add(b, _consts[95])))
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bf != 0 {
		goto H
	}
	bn = be
I:
	if bn&255 != 0 {
		goto J
	}
	bo = 0
K:
	bp = bo
L:
	W = bp
c:
	if W == 0 {
		goto M
	}
	if l0 == 0 {
		goto N
	}
	bq = int32(*(*uint8)(unsafe.Add(b, _consts[96])))
	br = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if br != 0 {
		goto O
	}
	bz = bq
P:
	if bz&255 != 0 {
		goto Q
	}
	bA = 0
R:
	bB = bA
S:
	Z = bB
d:
	if Z == 0 {
		goto T
	}
	if l0 == 0 {
		goto U
	}
	bC = int32(*(*uint8)(unsafe.Add(b, _consts[97])))
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bD != 0 {
		goto V
	}
	bL = bC
W:
	if bL&255 != 0 {
		goto X
	}
	bM = 0
Y:
	bN = bM
Z:
	ac = bN
e:
	if ac == 0 {
		goto aa
	}
	if l0 == 0 {
		goto ab
	}
	bO = int32(*(*uint8)(unsafe.Add(b, _consts[98])))
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bP != 0 {
		goto ac
	}
	bX = bO
ad:
	if bX&255 != 0 {
		goto ae
	}
	bY = 0
af:
	bZ = bY
ag:
	af = bZ
f:
	if af == 0 {
		goto ah
	}
	if l0 == 0 {
		goto ai
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, _consts[99])))
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if b1 != 0 {
		goto aj
	}
	b9 = b0
ak:
	if b9&255 != 0 {
		goto al
	}
	ca = 0
am:
	cb = ca
an:
	ai = cb
g:
	if ai == 0 {
		goto ao
	}
	if l0 == 0 {
		goto ap
	}
	cc = int32(*(*uint8)(unsafe.Add(b, _consts[100])))
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if cd != 0 {
		goto aq
	}
	cl = cc
ar:
	if cl&255 != 0 {
		goto as
	}
	cm = 0
at:
	cn = cm
au:
	al = cn
h:
	if al == 0 {
		goto av
	}
	if l0 == 0 {
		goto aw
	}
	co = int32(*(*uint8)(unsafe.Add(b, _consts[101])))
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if cp != 0 {
		goto ax
	}
	cx = co
ay:
	if cx&255 != 0 {
		goto az
	}
	cy = 0
aA:
	cz = cy
aB:
	ao = cz
i:
	if ao == 0 {
		goto aC
	}
	if l0 == 0 {
		goto aD
	}
	cA = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if cB != 0 {
		goto aE
	}
	cJ = cA
aF:
	if cJ&255 != 0 {
		goto aG
	}
	cK = 0
aH:
	cL = cK
aI:
	ar = cL
j:
	if ar == 0 {
		goto aJ
	}
	if l0 == 0 {
		goto aK
	}
	cM = int32(*(*uint8)(unsafe.Add(b, _consts[103])))
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if cN != 0 {
		goto aL
	}
	cV = cM
aM:
	if cV&255 != 0 {
		goto aN
	}
	cW = 0
aO:
	cX = cW
aP:
	au = cX
k:
	if au == 0 {
		goto aQ
	}
	if l0 == 0 {
		goto aR
	}
	cY = int32(*(*uint8)(unsafe.Add(b, _consts[104])))
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if cZ != 0 {
		goto aS
	}
	c7 = cY
aT:
	if c7&255 != 0 {
		goto aU
	}
	c8 = 0
aV:
	c9 = c8
aW:
	ax = c9
l:
	if ax == 0 {
		goto aX
	}
	if l0 == 0 {
		goto aY
	}
	da = int32(*(*uint8)(unsafe.Add(b, _consts[105])))
	db = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if db != 0 {
		goto aZ
	}
	dj = da
a0:
	if dj&255 != 0 {
		goto a1
	}
	dk = 0
a2:
	dl = dk
a3:
	aA = dl
m:
	if aA == 0 {
		goto a4
	}
	if l0 == 0 {
		goto a5
	}
	dm = int32(*(*uint8)(unsafe.Add(b, _consts[106])))
	dn = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if dn != 0 {
		goto a6
	}
	dv = dm
a7:
	if dv&255 != 0 {
		goto a8
	}
	dw = 0
a9:
	dx = dw
ba:
	aD = dx
n:
	if aD == 0 {
		goto bb
	}
	if l0 == 0 {
		goto bc
	}
	dy = int32(*(*uint8)(unsafe.Add(b, _consts[107])))
	dz = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if dz != 0 {
		goto bd
	}
	dH = dy
be:
	if dH&255 != 0 {
		goto bf
	}
	dI = 0
bg:
	dJ = dI
bh:
	aG = dJ
o:
	if aG == 0 {
		goto bi
	}
	if l0 == 0 {
		goto bj
	}
	dK = int32(*(*uint8)(unsafe.Add(b, _consts[108])))
	dL = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if dL != 0 {
		goto bk
	}
	dT = dK
bl:
	if dT&255 != 0 {
		goto bm
	}
	dU = 0
bn:
	dV = dU
bo:
	aJ = dV
p:
	if aJ == 0 {
		goto bp
	}
	if l0 == 0 {
		goto bq
	}
	dW = int32(*(*uint8)(unsafe.Add(b, _consts[109])))
	dX = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if dX != 0 {
		goto br
	}
	d5 = dW
bs:
	if d5&255 != 0 {
		goto bt
	}
	d6 = 0
bu:
	d7 = d6
bv:
	aM = d7
q:
	if aM == 0 {
		goto bw
	}
	if l0 == 0 {
		goto bx
	}
	d8 = int32(*(*uint8)(unsafe.Add(b, _consts[110])))
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if d9 != 0 {
		goto by
	}
	eh = d8
bz:
	if eh&255 != 0 {
		goto bA
	}
	ei = 0
bB:
	ej = ei
bC:
	aP = ej
r:
	if aP != 0 {
		goto bD
	}
	ek = 17
bE:
	m.StepsLeft = a
	return ek
s:
	Q = -1
	goto a
t:
	O = l0 + 1
	P = 55460717
	c = aQ
	v = aR
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c&255 == 0 {
		goto bG
	}
	if uint32((v-65)&255) < 26 {
		goto bH
	}
	aS = v
bI:
	aT = 255
	if uint32((c-65)&aT) < 26 {
		goto bJ
	}
	aU = c
bK:
	aV = aS&aT - aU&255
	if aV != 0 {
		a1 = aV
		goto x
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	aY = 1
	if aX != 0 {
		O = O + aY
		P = P + aY
		c = aW
		v = aX
		goto bF
	}
	aZ = aW
	goto u
bG:
	Q = 1
	goto a
bH:
	aS = v | 32
	goto bI
bJ:
	aU = c | 32
	goto bK
v:
	a0 = -1
	goto w
y:
	m.StepsLeft = a
	return 0
z:
	T = -1
	goto b
A:
	R = l0 + 1
	S = 8681936
	d = a2
	w = a3
bL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d&255 == 0 {
		goto bM
	}
	if uint32((w-65)&255) < 26 {
		goto bN
	}
	a4 = w
bO:
	a5 = 255
	if uint32((d-65)&a5) < 26 {
		goto bP
	}
	a6 = d
bQ:
	a7 = a4&a5 - a6&255
	if a7 != 0 {
		bd = a7
		goto E
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	ba = 1
	if a9 != 0 {
		R = R + ba
		S = S + ba
		d = a8
		w = a9
		goto bL
	}
	bb = a8
	goto B
bM:
	T = 1
	goto b
bN:
	a4 = w | 32
	goto bO
bP:
	a6 = d | 32
	goto bQ
C:
	bc = -1
	goto D
F:
	m.StepsLeft = a
	return 1
G:
	W = -1
	goto c
H:
	U = l0 + 1
	V = 8428357
	e = be
	x = bf
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e&255 == 0 {
		goto bS
	}
	if uint32((x-65)&255) < 26 {
		goto bT
	}
	bg = x
bU:
	bh = 255
	if uint32((e-65)&bh) < 26 {
		goto bV
	}
	bi = e
bW:
	bj = bg&bh - bi&255
	if bj != 0 {
		bp = bj
		goto L
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	bm = 1
	if bl != 0 {
		U = U + bm
		V = V + bm
		e = bk
		x = bl
		goto bR
	}
	bn = bk
	goto I
bS:
	W = 1
	goto c
bT:
	bg = x | 32
	goto bU
bV:
	bi = e | 32
	goto bW
J:
	bo = -1
	goto K
M:
	m.StepsLeft = a
	return 2
N:
	Z = -1
	goto d
O:
	X = l0 + 1
	Y = 8802365
	f = bq
	y = br
bX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f&255 == 0 {
		goto bY
	}
	if uint32((y-65)&255) < 26 {
		goto bZ
	}
	bs = y
b0:
	bt = 255
	if uint32((f-65)&bt) < 26 {
		goto b1
	}
	bu = f
b2:
	bv = bs&bt - bu&255
	if bv != 0 {
		bB = bv
		goto S
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	by = 1
	if bx != 0 {
		X = X + by
		Y = Y + by
		f = bw
		y = bx
		goto bX
	}
	bz = bw
	goto P
bY:
	Z = 1
	goto d
bZ:
	bs = y | 32
	goto b0
b1:
	bu = f | 32
	goto b2
Q:
	bA = -1
	goto R
T:
	m.StepsLeft = a
	return 3
U:
	ac = -1
	goto e
V:
	aa = l0 + 1
	ab = 8607496
	g = bC
	z = bD
b3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g&255 == 0 {
		goto b4
	}
	if uint32((z-65)&255) < 26 {
		goto b5
	}
	bE = z
b6:
	bF = 255
	if uint32((g-65)&bF) < 26 {
		goto b7
	}
	bG = g
b8:
	bH = bE&bF - bG&255
	if bH != 0 {
		bN = bH
		goto Z
	}
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	bK = 1
	if bJ != 0 {
		aa = aa + bK
		ab = ab + bK
		g = bI
		z = bJ
		goto b3
	}
	bL = bI
	goto W
b4:
	ac = 1
	goto e
b5:
	bE = z | 32
	goto b6
b7:
	bG = g | 32
	goto b8
X:
	bM = -1
	goto Y
aa:
	m.StepsLeft = a
	return 4
ab:
	af = -1
	goto f
ac:
	ad = l0 + 1
	ae = 8622634
	h = bO
	A = bP
b9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h&255 == 0 {
		goto ca
	}
	if uint32((A-65)&255) < 26 {
		goto cb
	}
	bQ = A
cc:
	bR = 255
	if uint32((h-65)&bR) < 26 {
		goto cd
	}
	bS = h
ce:
	bT = bQ&bR - bS&255
	if bT != 0 {
		bZ = bT
		goto ag
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	bW = 1
	if bV != 0 {
		ad = ad + bW
		ae = ae + bW
		h = bU
		A = bV
		goto b9
	}
	bX = bU
	goto ad
ca:
	af = 1
	goto f
cb:
	bQ = A | 32
	goto cc
cd:
	bS = h | 32
	goto ce
ae:
	bY = -1
	goto af
ah:
	m.StepsLeft = a
	return 5
ai:
	ai = -1
	goto g
aj:
	ag = l0 + 1
	ah = 8803588
	i = b0
	B = b1
cf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i&255 == 0 {
		goto cg
	}
	if uint32((B-65)&255) < 26 {
		goto ch
	}
	b2 = B
ci:
	b3 = 255
	if uint32((i-65)&b3) < 26 {
		goto cj
	}
	b4 = i
ck:
	b5 = b2&b3 - b4&255
	if b5 != 0 {
		cb = b5
		goto an
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	b8 = 1
	if b7 != 0 {
		ag = ag + b8
		ah = ah + b8
		i = b6
		B = b7
		goto cf
	}
	b9 = b6
	goto ak
cg:
	ai = 1
	goto g
ch:
	b2 = B | 32
	goto ci
cj:
	b4 = i | 32
	goto ck
al:
	ca = -1
	goto am
ao:
	m.StepsLeft = a
	return 6
ap:
	al = -1
	goto h
aq:
	aj = l0 + 1
	ak = 8416222
	j = cc
	C = cd
cl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j&255 == 0 {
		goto cm
	}
	if uint32((C-65)&255) < 26 {
		goto cn
	}
	ce = C
co:
	cf = 255
	if uint32((j-65)&cf) < 26 {
		goto cp
	}
	cg = j
cq:
	ch = ce&cf - cg&255
	if ch != 0 {
		cn = ch
		goto au
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	ck = 1
	if cj != 0 {
		aj = aj + ck
		ak = ak + ck
		j = ci
		C = cj
		goto cl
	}
	cl = ci
	goto ar
cm:
	al = 1
	goto h
cn:
	ce = C | 32
	goto co
cp:
	cg = j | 32
	goto cq
as:
	cm = -1
	goto at
av:
	m.StepsLeft = a
	return 7
aw:
	ao = -1
	goto i
ax:
	am = l0 + 1
	an = 8681878
	k = co
	D = cp
cr:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k&255 == 0 {
		goto cs
	}
	if uint32((D-65)&255) < 26 {
		goto ct
	}
	cq = D
cu:
	cr = 255
	if uint32((k-65)&cr) < 26 {
		goto cv
	}
	cs = k
cw:
	ct = cq&cr - cs&255
	if ct != 0 {
		cz = ct
		goto aB
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	cw = 1
	if cv != 0 {
		am = am + cw
		an = an + cw
		k = cu
		D = cv
		goto cr
	}
	cx = cu
	goto ay
cs:
	ao = 1
	goto i
ct:
	cq = D | 32
	goto cu
cv:
	cs = k | 32
	goto cw
az:
	cy = -1
	goto aA
aC:
	m.StepsLeft = a
	return 8
aD:
	ar = -1
	goto j
aE:
	ap = l0 + 1
	aq = 8607595
	l = cA
	E = cB
cx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l&255 == 0 {
		goto cy
	}
	if uint32((E-65)&255) < 26 {
		goto cz
	}
	cC = E
cA:
	cD = 255
	if uint32((l-65)&cD) < 26 {
		goto cB
	}
	cE = l
cC:
	cF = cC&cD - cE&255
	if cF != 0 {
		cL = cF
		goto aI
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	cI = 1
	if cH != 0 {
		ap = ap + cI
		aq = aq + cI
		l = cG
		E = cH
		goto cx
	}
	cJ = cG
	goto aF
cy:
	ar = 1
	goto j
cz:
	cC = E | 32
	goto cA
cB:
	cE = l | 32
	goto cC
aG:
	cK = -1
	goto aH
aJ:
	m.StepsLeft = a
	return 9
aK:
	au = -1
	goto k
aL:
	as = l0 + 1
	at = 8802953
	n = cM
	F = cN
cD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n&255 == 0 {
		goto cE
	}
	if uint32((F-65)&255) < 26 {
		goto cF
	}
	cO = F
cG:
	cP = 255
	if uint32((n-65)&cP) < 26 {
		goto cH
	}
	cQ = n
cI:
	cR = cO&cP - cQ&255
	if cR != 0 {
		cX = cR
		goto aP
	}
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	cU = 1
	if cT != 0 {
		as = as + cU
		at = at + cU
		n = cS
		F = cT
		goto cD
	}
	cV = cS
	goto aM
cE:
	au = 1
	goto k
cF:
	cO = F | 32
	goto cG
cH:
	cQ = n | 32
	goto cI
aN:
	cW = -1
	goto aO
aQ:
	m.StepsLeft = a
	return 10
aR:
	ax = -1
	goto l
aS:
	av = l0 + 1
	aw = 8803466
	o = cY
	G = cZ
cJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o&255 == 0 {
		goto cK
	}
	if uint32((G-65)&255) < 26 {
		goto cL
	}
	c0 = G
cM:
	c1 = 255
	if uint32((o-65)&c1) < 26 {
		goto cN
	}
	c2 = o
cO:
	c3 = c0&c1 - c2&255
	if c3 != 0 {
		c9 = c3
		goto aW
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	c6 = 1
	if c5 != 0 {
		av = av + c6
		aw = aw + c6
		o = c4
		G = c5
		goto cJ
	}
	c7 = c4
	goto aT
cK:
	ax = 1
	goto l
cL:
	c0 = G | 32
	goto cM
cN:
	c2 = o | 32
	goto cO
aU:
	c8 = -1
	goto aV
aX:
	m.StepsLeft = a
	return 11
aY:
	aA = -1
	goto m
aZ:
	ay = l0 + 1
	az = 8615080
	p = da
	H = db
cP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p&255 == 0 {
		goto cQ
	}
	if uint32((H-65)&255) < 26 {
		goto cR
	}
	dc = H
cS:
	dd = 255
	if uint32((p-65)&dd) < 26 {
		goto cT
	}
	de = p
cU:
	df = dc&dd - de&255
	if df != 0 {
		dl = df
		goto a3
	}
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	dh = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	di = 1
	if dh != 0 {
		ay = ay + di
		az = az + di
		p = dg
		H = dh
		goto cP
	}
	dj = dg
	goto a0
cQ:
	aA = 1
	goto m
cR:
	dc = H | 32
	goto cS
cT:
	de = p | 32
	goto cU
a1:
	dk = -1
	goto a2
a4:
	m.StepsLeft = a
	return 12
a5:
	aD = -1
	goto n
a6:
	aB = l0 + 1
	aC = 8966835
	q = dm
	I = dn
cV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q&255 == 0 {
		goto cW
	}
	if uint32((I-65)&255) < 26 {
		goto cX
	}
	do = I
cY:
	dp = 255
	if uint32((q-65)&dp) < 26 {
		goto cZ
	}
	dq = q
c0:
	dr = do&dp - dq&255
	if dr != 0 {
		dx = dr
		goto ba
	}
	ds = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	du = 1
	if dt != 0 {
		aB = aB + du
		aC = aC + du
		q = ds
		I = dt
		goto cV
	}
	dv = ds
	goto a7
cW:
	aD = 1
	goto n
cX:
	do = I | 32
	goto cY
cZ:
	dq = q | 32
	goto c0
a8:
	dw = -1
	goto a9
bb:
	m.StepsLeft = a
	return 13
bc:
	aG = -1
	goto o
bd:
	aE = l0 + 1
	aF = 8634639
	r = dy
	J = dz
c1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r&255 == 0 {
		goto c2
	}
	if uint32((J-65)&255) < 26 {
		goto c3
	}
	dA = J
c4:
	dB = 255
	if uint32((r-65)&dB) < 26 {
		goto c5
	}
	dC = r
c6:
	dD = dA&dB - dC&255
	if dD != 0 {
		dJ = dD
		goto bh
	}
	dE = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	dG = 1
	if dF != 0 {
		aE = aE + dG
		aF = aF + dG
		r = dE
		J = dF
		goto c1
	}
	dH = dE
	goto be
c2:
	aG = 1
	goto o
c3:
	dA = J | 32
	goto c4
c5:
	dC = r | 32
	goto c6
bf:
	dI = -1
	goto bg
bi:
	m.StepsLeft = a
	return 14
bj:
	aJ = -1
	goto p
bk:
	aH = l0 + 1
	aI = 8816463
	s = dK
	K = dL
c7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s&255 == 0 {
		goto c8
	}
	if uint32((K-65)&255) < 26 {
		goto c9
	}
	dM = K
da:
	dN = 255
	if uint32((s-65)&dN) < 26 {
		goto db
	}
	dO = s
dc:
	dP = dM&dN - dO&255
	if dP != 0 {
		dV = dP
		goto bo
	}
	dQ = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	dR = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	dS = 1
	if dR != 0 {
		aH = aH + dS
		aI = aI + dS
		s = dQ
		K = dR
		goto c7
	}
	dT = dQ
	goto bl
c8:
	aJ = 1
	goto p
c9:
	dM = K | 32
	goto da
db:
	dO = s | 32
	goto dc
bm:
	dU = -1
	goto bn
bp:
	m.StepsLeft = a
	return 15
bq:
	aM = -1
	goto q
br:
	aK = l0 + 1
	aL = 8817872
	t = dW
	L = dX
dd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t&255 == 0 {
		goto de
	}
	if uint32((L-65)&255) < 26 {
		goto df
	}
	dY = L
dg:
	dZ = 255
	if uint32((t-65)&dZ) < 26 {
		goto dh
	}
	d0 = t
di:
	d1 = dY&dZ - d0&255
	if d1 != 0 {
		d7 = d1
		goto bv
	}
	d2 = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	d3 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	d4 = 1
	if d3 != 0 {
		aK = aK + d4
		aL = aL + d4
		t = d2
		L = d3
		goto dd
	}
	d5 = d2
	goto bs
de:
	aM = 1
	goto q
df:
	dY = L | 32
	goto dg
dh:
	d0 = t | 32
	goto di
bt:
	d6 = -1
	goto bu
bw:
	m.StepsLeft = a
	return 16
bx:
	aP = -1
	goto r
by:
	aN = l0 + 1
	aO = 8816082
	u = d8
	N = d9
dj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u&255 == 0 {
		goto dk
	}
	if uint32((N-65)&255) < 26 {
		goto dl
	}
	ea = N
dm:
	eb = 255
	if uint32((u-65)&eb) < 26 {
		goto dn
	}
	ec = u
do:
	ed = ea&eb - ec&255
	if ed != 0 {
		ej = ed
		goto bC
	}
	ee = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	ef = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	eg = 1
	if ef != 0 {
		aN = aN + eg
		aO = aO + eg
		u = ee
		N = ef
		goto dj
	}
	eh = ee
	goto bz
dk:
	aP = 1
	goto r
dl:
	ea = N | 32
	goto dm
dn:
	ec = u | 32
	goto do
bA:
	ei = -1
	goto bB
bD:
	ek = -1
	goto bE
}
func Fn20993(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, e, r, s, t, f, u, g, i, v, d, w, j, x, y int32
	var z, A, B, C, D, E, k, F, G, H, h, I, J, l, K, n int32
	var L, N, O, o, P, Q, R, S, p, T, U int32
	var V, W int64
	var X float64
	_ = T
	q = m.G0
	c = q - 240
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 0
	m.StepsLeft = b - 1
	e = Fn17528(m, c+16, l0+528)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+92))
	m.StepsLeft = b - 1
	f = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = c + 232
	i = 8557786
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	m.StepsLeft = b - 1
	v = Fn24553(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	d = c + 224
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn24553(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
d:
	V = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	j = c + 220
	m.StepsLeft = b - 1
	Fn17551(m, e, c+8, c, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn20875(m, e, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < A {
		goto e
	}
	m.StepsLeft = b - 1
	Fn21029(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	if k != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+732)) = y
	h = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if h == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+204))
	m.StepsLeft = b - 1
	l = m.T0[J].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+768)) = uint8(l)
	if l != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+744)) = 4503599627370496
	p = -1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = p
b:
	m.StepsLeft = b - 1
	T = Fn17523(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.G0 = c + 240
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	F = Fn20883(m, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+208))
	m.StepsLeft = b - 1
	X = m.T0[N].(func(*base.Module, int32) float64)(m, n)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+744)) = X
	o = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+212))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = R
	goto i
}
func Fn20998(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, c, r, h, s, t, i, u, v, w, j, x, y, k, z int32
	var A, e, B, C, D, E, F, f, G, l, H, I, J, n, o, K int32
	var L, p, N, g, O, P, Q, R int32
	_, _, _, _ = s, u, x, I
	m.StepsLeft = b - 1
	d = Fn17078(m, 696)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	c = Fn21017(m, d, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 55466892
	h = 340
	m.StepsLeft = b - 1
	s = Fn17186(m, c+h, l0+h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 404
	m.StepsLeft = b - 1
	u = Fn17186(m, c+i, l0+i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = w
	j = 476
	m.StepsLeft = b - 1
	x = Fn17528(m, c+j, l0+j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+692)) = k
	z = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	*(*int32)(unsafe.Add(a, uint32(c)+688)) = A
	e = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if e != 0 {
		goto e
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	if F != 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)+680))
	if n <= 0 {
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn17078(m, n*12)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = o
	L = *(*int32)(unsafe.Add(a, uint32(c)+680))
	p = L * 12
	if p == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+684))
	base.MemoryCopy(m, o, N, p)
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+692))
	if g != 0 {
		goto i
	}
j:
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = D
	goto f
g:
	m.StepsLeft = b - 1
	f = Fn17078(m, 68)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = f
	goto h
k:
	l = 4
	H = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	m.StepsLeft = b - 1
	I = Fn17186(m, f+l, H+l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
i:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+692)) = Q
	goto j
}
func Fn21077(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, w, c, k, d, h, l, n, i, j, o, x, p, e, y, z int32
	var f, A, q, r, B, C, D, E, F, G, s, H, t, u, I, v int32
	var J int32
	g = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	if l1 < g {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+600))
	d = g
	h = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto d
	}
	i = 0
e:
	j = k + 16 + i<<4
	o = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(j)))
	p = 1
	e = o + p
	switch x - p {
	case 0:
	default:
		j = j + 16
		o = e
		goto f
	case 4:
		goto g
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
h:
	y = *(*int32)(unsafe.Add(b, uint32(l2)))
	z = *(*int32)(unsafe.Add(b, uint32(y)+16))
	m.StepsLeft = a - 1
	f = m.T0[z].(func(*base.Module, int32) int32)(m, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	q = *(*int32)(unsafe.Add(b, uint32(l0)+656))
	if q != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	r = Fn17298(m, 11149, 10740, 13289, c+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+656)) = r
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 0 < C {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(r)+20)) = 10741
	G = *(*int32)(unsafe.Add(b, uint32(l0)+656))
	s = G
k:
	m.StepsLeft = a - 1
	Fn17312(m, s, e, f, c+12)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+660))
	if t == 0 {
		goto m
	}
	v = t
n:
	m.StepsLeft = a - 1
	Fn17314(m, v, e, 1, c+12)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(b, uint32(k+d<<4)+12))
	if d < l {
		goto o
	}
	n = d
p:
	i = n
	goto e
o:
	n = l
	goto p
g:
	if e-1 < -1 {
		goto b
	}
	if l1 != h {
		d = e
		h = h + 1
		goto c
	}
	goto h
a:
	m.StepsLeft = a
	return
i:
	s = q
	goto k
j:
	D = *(*int32)(unsafe.Add(b, uint32(f)))
	E = *(*int32)(unsafe.Add(b, uint32(D)+4))
	m.StepsLeft = a - 1
	m.T0[E].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = a - 1
	u = Fn17298(m, 11149, 10740, 0, c+12)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+660)) = u
	v = u
	goto n
}
func Fn21084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, v, j, w, e, x, k, l, y, z, A, B, C int32
	var D, n, o, E, F, G, p, H, q, f, r, I, g, J, s, K int32
	var L, N, O, P, Q, t, u, R, S int32
	_, _, _, _ = A, F, N, R
	h = m.G0
	c = h + -64
	m.G0 = c
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if 32 <= uint32(d) {
		goto e
	}
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	m.StepsLeft = b - 1
	F = Fn18459(m, l1, l2, c, l4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	if H <= p {
		goto f
	}
g:
	m.StepsLeft = b - 1
	R = Fn17192(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
e:
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if i < v {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&17 != 0 {
		e = i
		goto c
	}
	if d&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	e = w
c:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = base.I32_extend16_s(d)
	if k < 0 {
		goto i
	}
	l = k >> 5
j:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, j, e, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if n < 0 {
		goto k
	}
	o = n >> 5
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C + o
	goto b
h:
	e = l3 + 6
	goto c
i:
	l = x
	goto j
a:
	m.StepsLeft = b
	return
k:
	o = D
	goto l
f:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = base.I32_extend16_s(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q&17 != 0 {
		g = p
		goto d
	}
	if f&2 != 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = I
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f < 0 {
		goto n
	}
	s = f >> 5
o:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, r, g, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if t < 0 {
		goto p
	}
	u = t >> 5
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P + u
	goto g
m:
	g = h + -58
	goto d
n:
	s = J
	goto o
p:
	u = Q
	goto q
}
func Fn21176(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, j, a, k, l, n, o, g, p, d, q, r, s, h, t, e int32
	var i, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	f = 0
	j = m.G0
	a = j - 80
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = f
	k = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+55)) = uint8(k)
	m.StepsLeft = c - 1
	Fn18195(m, f)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	*(*int32)(unsafe.Add(b, uint32(a+32))) = a + 55
	*(*int32)(unsafe.Add(b, uint32(a+28))) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a+24))) = a + 60
	*(*int32)(unsafe.Add(b, uint32(a+20))) = a - -64
	g = 16
	*(*int32)(unsafe.Add(b, uint32(a+g))) = a + 68
	p = *(*int32)(unsafe.Add(b, _consts[111]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = p
	if o == 8 {
		goto c
	}
	d = 0
d:
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 76
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 48
	m.StepsLeft = c - 1
	q = Fn729(m, n, d, 9026296, a)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(a)+48))
	h = *(*int32)(unsafe.Add(b, uint32(s)))
	m.StepsLeft = c - 1
	Fn18195(m, h-16)
	b = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(h-8)))
	if e == 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a)+55)))
	if v == 1 {
		goto f
	}
	C = *(*int32)(unsafe.Add(b, uint32(a)+76))
	D = *(*int32)(unsafe.Add(b, uint32(a)+72))
	E = *(*int32)(unsafe.Add(b, uint32(a)+68))
	F = *(*int32)(unsafe.Add(b, uint32(a)+64))
	G = *(*int32)(unsafe.Add(b, uint32(a)+60))
	H = *(*int32)(unsafe.Add(b, uint32(a)+56))
	m.StepsLeft = c - 1
	Fn20789(m, e, C, D, E, F, G, H)
	b = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = a + 80
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	d = l0 + g
	goto d
e:
	i = 0
	m.StepsLeft = c - 1
	Fn4523(m, i, 8558003, i)
	b = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	w = *(*int32)(unsafe.Add(b, uint32(a)+76))
	x = *(*int32)(unsafe.Add(b, uint32(a)+72))
	y = *(*int32)(unsafe.Add(b, uint32(a)+68))
	z = *(*int32)(unsafe.Add(b, uint32(a)+64))
	A = *(*int32)(unsafe.Add(b, uint32(a)+60))
	m.StepsLeft = c - 1
	Fn20788(m, e, w, x, y, z, A)
	b = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21540(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, l, o, p, c, d, q, f, g, r, h, i, j, s, t int32
	var k, u, v, w, x, y, z, A, B, C, D int32
	_, _, _, _ = w, y, A, C
	n = m.G0
	e = n - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	p = m.G0
	c = p - 272
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn17078(m, 84)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 0
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	g = 23198628
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	r = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = r
	*(*uint16)(unsafe.Add(a, uint32(c)+212)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	h = c + 208
	i = c + 144
	j = c + 80
	m.StepsLeft = b - 1
	Fn21320(m, l0, h, i, j, c+79)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23198628
	k = c + 12
	m.StepsLeft = b - 1
	Fn21321(m, h, i, j, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21444(m, o, k, h, i, j, d, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn17192(m, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn17192(m, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn17192(m, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn17192(m, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.G0 = c + 272
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 7
	goto c
}
func Fn22014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var o, p, B, q, e, b, c, r, g, h, i, f, s, t, j, u int32
	var v, w, x, y, z, k, A, l, n int32
	o = l2 + l3<<2
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = p + B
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
	z = c
	k = b
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - k + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = d
	return (z - l2) >> 2
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	b = l
	c = c + 4
	goto c
b:
	l = r
	n = A
	goto a
d:
	r = b + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = base.I32_extend8_s(g)
	if 0 <= h {
		A = g
		goto b
	}
	if 88 < uint32((h+95)&255) {
		goto g
	}
	i = b + 2
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	s = 255
	if base.B2i32(uint32((f+-64)&s) < 63)|base.B2i32(uint32((f+95)&s) <= 93) == 0 {
		goto h
	}
	if uint32(f) < 127 {
		goto i
	}
	t = -98
j:
	j = int32(*(*uint16)(unsafe.Add(a, uint32((g*157+f+t)<<1)+uint32(_consts[113]))))
	if j != 0 {
		goto k
	}
	u = r
l:
	if h == -56 {
		goto m
	}
	v = i
n:
	if j != 0 {
		goto o
	}
	w = -1
p:
	l = v
	n = w
	goto a
g:
	A = -1
	goto b
h:
	l = i
	n = -1
	goto a
i:
	t = -64
	goto j
k:
	u = i
	goto l
m:
	v = u
	goto n
o:
	w = j
	goto p
e:
	x = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if x < 0 {
		goto q
	}
	y = x & 255
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = c + 4
	k = q
	goto f
q:
	y = -1
	goto r
}
func Fn22134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, j, k, f, e, l, s, n, g, o, h, t, u, v, i, d int32
	var c, w, p, q, x, y, z, A, B, C int32
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch r - 2 {
	case 0, 3:
		f = l1
		e = 55505768
		goto d
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(5 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&44 == 0) != 0 {
		goto e
	}
	k = 55505768
f:
	f = k
	e = l0
d:
	if f == e {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 1 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+28))
	i = v
a:
	d = i
b:
	if d == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	c = Fn5012(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 270582939649
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	if l2 != 0 {
		goto l
	}
	q = 14196
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	m.StepsLeft = b
	return c
e:
	k = l1
	goto f
g:
	if base.B2i32(e == 55505816)|base.B2i32(e == 55505768) != 0 {
		i = 56190128
		goto a
	}
	goto h
i:
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = s
	goto b
j:
	g = -24
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 0
	if g == o {
		d = o
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == t {
		goto o
	}
p:
	g = g + 4
	goto n
o:
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u == l {
		i = h
		goto a
	}
	goto p
k:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
l:
	q = l2
	goto m
}
func Fn22193(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, w, c, x, j, y, g, z, A, k, l, B, h, n, C, o int32
	var D, E, e, F, d, G, H, I, p, i, J, K, L, N, q, O int32
	var r, P, s, t, u, v, Q int32
	var R int64
	f = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto d
	}
	g = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn708(m, g, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		h = l
		goto c
	}
	s = 9
	t = g
	u = 4
	v = k
f:
	m.StepsLeft = b - 1
	Fn691(m, s, v, 0, u, t)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	j = 2
	m.StepsLeft = b - 1
	Fn690(m, j, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		s = 1
		t = f
		u = f
		v = f
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	n = l0 - -64
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	o = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 10 {
		goto g
	}
	d = n
h:
	m.StepsLeft = b - 1
	Fn4701(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = d
i:
	m.StepsLeft = b - 1
	i = Fn5042(m, h+16, C)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	R = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	N = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3
	m.StepsLeft = b - 1
	q = Fn22146(m, c+8, p, i)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = q
	if q != 0 {
		goto j
	}
	r = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, i)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	h = A
	goto c
l:
	m.StepsLeft = b - 1
	H = Fn803(m, e, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto b
	}
	p = e + 8
	goto i
g:
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if F != 0 {
		goto l
	}
	d = e + 8
	goto h
j:
	r = 3
	goto k
}
func Fn22231(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, C, d, n, D, f, E, F, o, p, G, g, h, H, I, q int32
	var J, K, i, r, s, t, L, j, k, l, u, v, w, x, N, O int32
	var e, y, P, z, Q, R, A, S, T, B int32
	c = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 != 2 {
		goto g
	}
	f = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto h
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn708(m, f, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto d
	}
	j = f
	k = o
	l = 4
e:
	u = j
	v = l
	w = k
	x = 9
i:
	m.StepsLeft = b - 1
	Fn691(m, x, w, 0, v, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	y = Fn22196(m, e, 3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 8 <= uint32(z) {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	A = Fn22232(m, z, g+16, R, y)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	T = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if T&64 != 0 {
		goto k
	}
	B = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	goto c
m:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	e = O
	goto b
g:
	m.StepsLeft = b - 1
	Fn690(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		u = c
		v = c
		w = c
		x = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
d:
	h = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto n
	}
	q = 2
	m.StepsLeft = b - 1
	J = Fn715(m, h, d+12, q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto f
	}
	j = h
	k = q
	l = 0
	goto e
h:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	g = F
	goto d
f:
	if n == 2 {
		e = c
		goto b
	}
	i = l0 + 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r == 6 {
		goto m
	}
	if r == 1 {
		e = c
		goto b
	}
	s = 3
	m.StepsLeft = b - 1
	t = Fn708(m, i, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto b
	}
	j = i
	k = s
	l = 5
	goto e
n:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	goto f
j:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8474540, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
k:
	B = 6
	goto l
}
func Fn22240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, G, c, r, s, t, h, e, n, H, u, I, d, i, j, k int32
	var f, v, o, w, J, K, L, N, x, O, y, P, z, A, l, Q int32
	var R, p, B, C, D, E, F, S, T, U, V, q, W int32
	g = 0
	G = m.G0
	c = G - 544
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+540)) = l0 + 16
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	s = l4
	t = r
	h = g
	e = g
	n = g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t != 0 {
		goto i
	}
	if h|e == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	U = Fn22212(m, l0, e, n-(h+e), l5)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	q = U
d:
	m.G0 = c + 544
	m.StepsLeft = a
	return q
k:
	W = *(*int32)(unsafe.Add(b, uint32(c)+12))
	s = d
	t = W
	h = i
	e = k
	n = u + n
	goto h
i:
	H = *(*int32)(unsafe.Add(b, uint32(l5)+32))
	m.StepsLeft = a - 1
	u = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+540, c+12, c+16, 128, c+8)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	d = s
	i = h
	j = 0
	k = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == u {
		goto k
	}
	f = *(*int32)(unsafe.Add(b, uint32(c+16+j<<2)))
	if l1 == 0 {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if K&4 != 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	P = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	z = y + (P|f)<<2
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(z)))
	if A == -1 {
		goto a
	}
	l = A + y
	Q = *(*int32)(unsafe.Add(b, uint32(l)+16))
	if f == Q {
		goto p
	}
q:
	z = l + 12
	goto o
c:
	m.StepsLeft = a
	return 0
e:
	d = D
	i = E
	j = j + 1
	k = F
	goto l
f:
	if d&2 != 0 {
		goto r
	}
	C = i
s:
	D = d & -2
	E = C
	F = k
	goto e
g:
	B = 1
	D = d
	E = i + int32(uint32(d)>>(uint(B)%32))
	F = k + d&B
	goto e
m:
	v = l3 + 1
	o = l2
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = v - 1
	if w == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(b, uint32(o)))
	if f != J {
		v = w
		o = o + 4
		goto t
	}
	goto g
u:
	if p == 0 {
		goto f
	}
	goto g
b:
	goto u
a:
	p = 0
	goto b
n:
	L = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if uint32(L) <= uint32(f) {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	x = N + f<<4
	O = int32(*(*uint8)(unsafe.Add(b, uint32(x)+8)))
	if O != 0 {
		p = x
		goto b
	}
	goto a
p:
	R = *(*int32)(unsafe.Add(b, uint32(l)+20))
	if R == 0 {
		p = l
		goto b
	}
	goto q
r:
	C = 0
	goto s
j:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if S&64 != 0 {
		q = l0
		goto d
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = T + 1
	q = l0
	goto d
}
func Fn22273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, u, I, v, J, d, K, L, N, w, x, y, O, z, e, f int32
	var A, af, ag, P, Q, R, k, l, ah, ai, aj, S, T, B, U, C int32
	var g, h, D, ak, al, V, W, X, n, o, am, an, ao, Y, Z, E int32
	var aa, F, i, j, G, ap, aq, ab, ac, ad, p, q, ar, as, at, r int32
	var H, au, s, t, ae, av int32
	var aw int64
	c = l1 + 16
	if c != 0 {
		goto i
	}
	H = 0
j:
	if H == 0 {
		s = -1
		goto k
	}
	au = *(*int32)(unsafe.Add(b, uint32(H)))
	s = au
k:
	if s == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(b, _consts[119])) = 2
	*(*int32)(unsafe.Add(b, _consts[120])) = 56282816
	*(*int32)(unsafe.Add(b, _consts[121])) = s
	t = -120
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = t + 12
	if ae == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[122])))
	if av != s {
		t = ae
		goto m
	}
	aw = *(*int64)(unsafe.Add(b, uint32(t)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(b, _consts[120])) = aw
n:
	m.StepsLeft = a
	return 0
i:
	u = -52
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = u + 4
	if I == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[124])))
	Z = *(*int32)(unsafe.Add(b, uint32(Y)+4))
	E = 0
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if aa == E {
		p = c
		q = E
		goto a
	}
	F = Z + 1
	i = c
	j = aa
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if G == 0 {
		goto r
	}
	if j == G {
		goto e
	}
	m.StepsLeft = a - 1
	ap = Fn24439(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aq = Fn24439(m, G)
	b = m.M
	a = m.StepsLeft
	if ap == aq {
		goto e
	}
	p = i
	q = j
a:
	m.StepsLeft = a - 1
	ar = Fn24439(m, q)
	b = m.M
	a = m.StepsLeft
	as = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	at = Fn24439(m, as)
	b = m.M
	a = m.StepsLeft
	if ar-at != 0 {
		u = I
		goto o
	}
	r = Y
b:
	H = r
	goto j
p:
	v = -52
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = v + 4
	if J == 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[124])))
	T = *(*int32)(unsafe.Add(b, uint32(S)+8))
	B = 0
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if U == B {
		n = c
		o = B
		goto c
	}
	C = T + 1
	g = c
	h = U
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D == 0 {
		goto v
	}
	if h == D {
		goto f
	}
	m.StepsLeft = a - 1
	ak = Fn24439(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	al = Fn24439(m, D)
	b = m.M
	a = m.StepsLeft
	if ak == al {
		goto f
	}
	n = g
	o = h
c:
	m.StepsLeft = a - 1
	am = Fn24439(m, o)
	b = m.M
	a = m.StepsLeft
	an = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	ao = Fn24439(m, an)
	b = m.M
	a = m.StepsLeft
	if am-ao != 0 {
		v = J
		goto s
	}
	r = S
	goto b
t:
	d = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 12 {
		r = 0
		goto b
	}
	K = d + 1
	L = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[125])))
	N = *(*int32)(unsafe.Add(b, uint32(L)+12))
	if N == 0 {
		d = K
		goto g
	}
	w = N
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x == 0 {
		d = K
		goto g
	}
	y = 0
	O = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if O == y {
		k = c
		l = y
		goto d
	}
	z = x + 1
	e = c
	f = O
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if A == 0 {
		goto y
	}
	if f == A {
		goto h
	}
	m.StepsLeft = a - 1
	af = Fn24439(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ag = Fn24439(m, A)
	b = m.M
	a = m.StepsLeft
	if af == ag {
		goto h
	}
	k = e
	l = f
d:
	m.StepsLeft = a - 1
	ah = Fn24439(m, l)
	b = m.M
	a = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	aj = Fn24439(m, ai)
	b = m.M
	a = m.StepsLeft
	if ah-aj != 0 {
		w = w + 4
		goto w
	}
	r = L
	goto b
z:
	k = Q
	l = y
	goto d
y:
	k = e
	l = f
	goto d
h:
	P = 1
	Q = e + P
	R = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if R != 0 {
		z = z + P
		e = Q
		f = R
		goto x
	}
	goto z
A:
	n = W
	o = B
	goto c
v:
	n = g
	o = h
	goto c
f:
	V = 1
	W = g + V
	X = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if X != 0 {
		C = C + V
		g = W
		h = X
		goto u
	}
	goto A
B:
	p = ac
	q = E
	goto a
r:
	p = i
	q = j
	goto a
e:
	ab = 1
	ac = i + ab
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ad != 0 {
		F = F + ab
		i = ac
		j = ad
		goto q
	}
	goto B
l:
	*(*int32)(unsafe.Add(b, _consts[121])) = 0
	m.StepsLeft = a
	return -1
}
func Fn22560(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, x, c, y, k, l, n, z, o, p, q, r, A int32
	var e, d, B, s, C, D, E, F, f, t, G, H, I, u, J, K int32
	var L, N, v, w, O, P, Q int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		e = g
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch y - 2 {
	case 0:
		goto h
	case 1:
		e = 1
		goto b
	default:
	}
	k = 1
	l = l0 + 48
	m.StepsLeft = b - 1
	n = Fn712(m, l, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 2 {
		goto i
	}
	o = l
	p = 9
	q = k
	r = 2
j:
	m.StepsLeft = b - 1
	Fn691(m, p, q, 0, r, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	d = c - 4104
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if B != 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
i:
	e = base.B2i32(n != 0)
	goto b
h:
	e = 0
	goto b
g:
	i = 1
	j = 0
	m.StepsLeft = b - 1
	Fn690(m, j, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		o = j
		p = i
		q = 0
		r = g
		goto j
	}
a:
	m.StepsLeft = b
	return
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c-8))))
	switch G - 3 {
	case 0:
		goto m
	case 1:
		goto d
	default:
	}
	m.StepsLeft = b - 1
	H = Fn22523(m, c-4168)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto c
	}
	u = c - 4152
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn3051(m, J, 18, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L == 2 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = N & 61440
	if v != 40960 {
		goto n
	}
	if e != 0 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c-4143))))
	if O&64 != 0 {
		goto e
	}
	goto d
k:
	s = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C != 46 {
		f = s
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if D == 0 {
		goto o
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if E != 46 {
		f = s
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	f = base.B2i32(F == 0)
f:
	t = f
p:
	if t == 0 {
		goto l
	}
	goto d
o:
	t = 1
	goto p
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
n:
	if v == 16384 {
		goto q
	}
	w = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	m.StepsLeft = b
	return
q:
	w = 3
	goto r
e:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn3051(m, P, 13, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22587(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, n, b, e, o, p, q, r, s, t, f, u, g, v, w, x int32
	var h, i, y, z, A, j, B, k, l, C, D, E int32
	d = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e-4059))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e-4060))))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	m.StepsLeft = c - 1
	r = Fn728(m, q, 8836224, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e-4128)))
	if t == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if g != 0 {
		goto d
	}
	h = p
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i != 0 {
		goto f
	}
	j = o
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = e - 4168
	m.StepsLeft = c - 1
	l = Fn22588(m, B, k, 3)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l == -500 {
		goto a
	}
	m.StepsLeft = c - 1
	D = Fn22589(m, k, base.I32_extend8_s(h), base.I32_extend8_s(j), l, l1)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	f = 0
	m.StepsLeft = c - 1
	Fn4523(m, f, 8754946, f)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v == 1 {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		h = x
		goto e
	}
	m.StepsLeft = c - 1
	Fn698(m, 1, 8545473, 0)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y == 1 {
		A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		j = A
		goto g
	}
	m.StepsLeft = c - 1
	Fn698(m, 2, 8545473, 0)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn22694(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, i, j, y, z, A, B, e, k, C, D int32
	var E, F, l, n, o, p, q, f, d, r, G, g, s, H, h, I int32
	var J, K, L, N, O int32
	var P int64
	t = m.G0
	c = t - 48
	m.G0 = c
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 43
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	m.StepsLeft = b - 1
	w = Fn728(m, v, 8389955, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i - 24
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if y == 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 <= e {
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	Fn701(m, D, 1, 8716177, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn22679(m, z, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(i-12)))
	l = F & 2
	n = 0
	if l != 0 {
		goto g
	}
	o = 4
h:
	if l != 0 {
		goto i
	}
	p = 0
j:
	q = k + p
	f = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 0
	if base.B2i32(d == r)|base.B2i32(e <= f) == r {
		goto l
	}
	if d != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn4700(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	Fn701(m, N, 1, 8455523, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if e < C {
		goto f
	}
	goto e
g:
	o = n
	goto h
i:
	p = 4
	goto j
l:
	q = d + o
	f = f + 1
	goto k
m:
	P = *(*int64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	if s&65280 != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn4700(m, c+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
n:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	goto o
}
func Fn22708(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, g, l, f, n, o, B, C, D, E, d, F int32
	var G, H, I, p, q, r, s, t, h, e, u, i, j, J, v, K int32
	var k, L, w, N int32
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	z = Fn728(m, y, 8389817, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 <= g {
		goto c
	}
d:
	B = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	Fn701(m, B, 1, 8716177, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	if g == o {
		goto f
	}
	m.StepsLeft = b - 1
	d = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l-12)))
	p = I & 2
	q = 0
	if p != 0 {
		goto g
	}
	r = 4
h:
	if p != 0 {
		goto i
	}
	s = 0
j:
	t = G + s
	h = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 0
	if base.B2i32(e == u)|base.B2i32(H <= h) == u {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	if v&65280 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = N + 1
	goto b
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = l - 24
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if g <= o {
		goto e
	}
	goto d
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn22679(m, n, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	r = q
	goto h
i:
	s = 4
	goto j
l:
	t = e + r
	h = h + 1
	goto k
m:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto n
o:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	goto p
}
func Fn22864(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, c, D, q, E, h, F, G, r, H, I, d, s, t, J int32
	var K, L, e, u, N, O, P, f, Q, R, S, v, T, U, V, i int32
	var w, j, k, l, g, x, n, o, W, X, y, z, A, B, Y int32
	p = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 2 {
		goto f
	}
	h = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 4 {
		goto g
	}
	r = 1
	m.StepsLeft = b - 1
	H = Fn715(m, h, c+12, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		y = h
		z = 9
		A = r
		goto c
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = d - 24
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto i
	}
	e = d - 88
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if N == 0 {
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	f = d - 80
	Q = int32(*(*uint16)(unsafe.Add(a, _consts[127])))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P != 1 {
		goto k
	}
	v = 0
l:
	T = *(*int32)(unsafe.Add(a, uint32(u)+24))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, e, S, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto m
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if base.B2i32(i == 0)|base.B2i32(i != w) != 0 {
		n = i
		o = w
		goto d
	}
	j = f + 1
	k = 8971403
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if g == 0 {
		n = g
		o = l
		goto d
	}
	x = 1
	if g == l {
		j = j + x
		k = k + x
		goto n
	}
	n = g
	o = l
d:
	if n-o != 0 {
		goto o
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	B = 0
	m.StepsLeft = b - 1
	Fn691(m, z, A, B, B, y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
f:
	q = 2
	m.StepsLeft = b - 1
	Fn690(m, q, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		y = p
		z = 1
		A = p
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8754682, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn22899(m, t, e, 8966997, 8502283)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	v = l0 - -64
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
o:
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn22900(m, W, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn23114(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, f, s, t, d, e, u, g, v, w, h, x int32
	var y, i, z, A, B, C, j, D, E, F, G, k, H, I, J, l int32
	var K, L, N, O, P, n, Q, R, S, T, U int32
	_, _, _, _, _ = v, z, F, O, R
	o = m.G0
	c = o - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 40
	m.StepsLeft = b - 1
	q = Fn728(m, p, 8389957, c+32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(f)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	d = f - t
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e)+236)))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if h&128|base.B2i32(x != 1) == 0 {
		goto e
	}
	if h&256 == 0 {
		k = e
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn23004(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if B != -1 {
		k = j
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	F = Fn545(m, E, 0, 8673753, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	u = *(*int32)(unsafe.Add(a, _consts[129]))
	g = 0
	m.StepsLeft = b - 1
	v = Fn545(m, u, g, 8461540, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, _consts[129]))
	i = 0
	m.StepsLeft = b - 1
	z = Fn545(m, y, i, 8399285, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	H = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	I = Fn23115(m, k+208, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l)+236)))
	L = K | 2
	*(*uint16)(unsafe.Add(a, uint32(l)+236)) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	O = Fn23171(m, N, c+44)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	Q = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	R = Fn545(m, Q, 0, 8527702, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4984(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23264(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, d, q, e, r, s, t, f, g, h, u, v, i, j, k int32
	var l, y, z, A, w, n, B, C, o, D, E int32
	var x int64
	_ = z
	p = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = b & 262143
	if b&4194304 != 0 {
		goto g
	}
	e = b & 262141
	if b&25165824 != 0 {
		goto h
	}
	if e == 12 {
		goto a
	}
	if d != 1022 {
		goto i
	}
a:
	g = base.B2i32(d != 1022)
	h = base.B2i32(b&25427967 != 2)
b:
	i = g
	j = h
	k = 1
	l = 57653596
c:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	z = Fn737(m, l1, y)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	n = Fn5006(m)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	C = i & j & (l2 & k)
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(C)
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(n))) = x
	*(*int32)(unsafe.Add(a, uint32(w-16))) = n
	*(*int32)(unsafe.Add(a, uint32(w-8))) = 5
	if b&16777216 == 0 {
		goto e
	}
	o = base.I32_wrap_i64(x)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if D&64 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
e:
	m.StepsLeft = c
	return
g:
	if b&524288 != 0 {
		goto j
	}
	q = 57653600
k:
	i = base.B2i32(d != 1022)
	j = 1
	k = p
	l = q
	goto c
j:
	q = 57653604
	goto k
f:
	i = u
	j = v
	k = p
	l = 57653600
	goto c
i:
	t = base.B2i32(b&262143 != 2)
	f = 1
	if e&(e-f) != 0 {
		u = f
		v = t
		goto f
	}
	g = f
	h = t
	goto b
h:
	if b&2097152 != 0 {
		goto a
	}
	r = base.B2i32(d != 1022)
	s = base.B2i32(b&25427967 != 2)
	if e == 0 {
		g = r
		h = s
		goto b
	}
	u = r
	v = s
	goto f
d:
	m.StepsLeft = c
	return
}
func Fn23492(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, D, E, F, d, p, G, H, q, I, J, r, K, s int32
	var t, L, N, f, e, u, O, P, i, j, Q, v, k, w, g, h int32
	var R, x, S, T, y, l, z, n, o, U, V, W, X, Y, A, Z int32
	var aa, ab, ac, ad, ae, af, ag int32
	_, _, _ = O, X, ad
	B = m.G0
	c = B - 48
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	m.StepsLeft = b - 1
	D = Fn728(m, C, 8851118, c+32)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(F-16)))
	if d == 0 {
		goto h
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if J&1 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if r == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(K+r)))
	if s != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	L = Fn730(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u == 0 {
		goto k
	}
	i = u
l:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = *(*int32)(unsafe.Add(a, uint32(j+(Q|i)<<2)))
	if v == -1 {
		goto e
	}
	k = v + j
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w == e {
		n = k
		goto f
	}
	g = k
	h = w
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(R != i) != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x != S {
		goto g
	}
	m.StepsLeft = b - 1
	T = Fn24540(m, h+16, e+16, x)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		n = g
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y == -1 {
		goto e
	}
	l = y + j
	z = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if z != e {
		g = l
		h = z
		goto m
	}
	n = l
f:
	o = n
n:
	if o == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if Z&64 == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn23493(m, d, af, A, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if p != 0 {
		goto q
	}
r:
	q = 0
	m.StepsLeft = b - 1
	Fn4523(m, q, 8462118, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
q:
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[132]))
	if G == H {
		goto b
	}
	goto r
c:
	f = d + 132
	goto d
i:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 0 {
		f = t
		goto d
	}
	goto j
k:
	m.StepsLeft = b - 1
	O = Fn4538(m, e)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = P
	goto l
e:
	o = 0
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	W = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	X = Fn545(m, W, 0, 8425769, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
p:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	ad = Fn545(m, ac, 0, 8682826, c+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23598(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, o, p, q, r, g, e, f, s, h, i, t, c int32
	var u, v, w, x, y, z, A, B, j, C int32
	var D, E int64
	_ = y
	k = m.G0
	d = k - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	n = Fn728(m, l, 9027415, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn23593(m, 8638886, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[133]))
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	f = Fn5032(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	h = f + 16
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(i)
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == i {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn5009(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(v)
	D = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	w = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	y = Fn335(m, c, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	j = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
d:
	base.MemoryCopy(m, h, g+16, e)
	goto e
}
func Fn23710(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, n, o, p, w, d, x, y, c, z, e, A, q, B, C int32
	var D, E, F, f, G, g, H, I, h, J, K, L, r, s, t, j int32
	var N, u, v, O, P, Q, k, R int32
	i = 0
	l = l0 - 72
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == i {
		d = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		d = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if p == 0 {
		d = i
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = base.B2i32(w&-5 == 9)
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	m.StepsLeft = b - 1
	c = Fn23658(m, x, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	f = F
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	g = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	if g != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if h != 0 {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if s == r {
		k = r
		goto d
	}
	if d != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	P = Fn5498(m, O, f, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = P
d:
	m.StepsLeft = b - 1
	Fn6233(m, c, k, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		m.StepsLeft = b
		return c + 72
	}
a:
	m.StepsLeft = b
	return 0
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	q = Fn5494(m, A, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6235(m, c, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = q
	goto c
g:
	f = 0
	goto c
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if H&64 == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	goto i
m:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	goto n
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if J&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	goto k
o:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
	goto p
l:
	if f == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t == 0 {
		goto e
	}
	j = t
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if N == 1 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if u != 0 {
		j = u
		goto q
	}
e:
	v = 0
s:
	k = v
	goto d
r:
	v = j
	goto s
}
func Fn23927(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, s, t, u, i, v, w, x, y, e, j, z, A, k, B int32
	var C, D, l, E, n, g, F, h, G, o, H, p, q, I, f, r int32
	d = m.G0
	c = d + -64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	if t == 8 {
		goto d
	}
	i = 0
e:
	m.StepsLeft = b - 1
	v = Fn729(m, s, i, 8481205, d+-48)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = *(*int32)(unsafe.Add(a, uint32(y-8)))
	if e == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+60))
	k = 0
	m.StepsLeft = b - 1
	B = Fn24862(m, A, k, k)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g = -1
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	h = Fn23899(m, e, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h == -1 {
		f = g
		goto c
	}
	if n != 0 {
		goto h
	}
	p = h
i:
	m.StepsLeft = b - 1
	q = Fn23880(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q == -1 {
		f = g
		goto c
	}
	f = p + q
c:
	if f == -1 {
		goto j
	}
	r = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	i = l0 + 16
	goto e
a:
	m.StepsLeft = b
	return
f:
	j = 0
	m.StepsLeft = b - 1
	Fn4523(m, j, 8461498, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8457807
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	if C == 8 {
		goto l
	}
	l = 2
m:
	m.StepsLeft = b - 1
	Fn698(m, l, 8604112, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
l:
	l = 1
	goto m
h:
	m.StepsLeft = b - 1
	o = Fn23890(m, e, n)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o == -1 {
		f = g
		goto c
	}
	p = h + o
	goto i
j:
	r = 2
	goto k
}
func Fn23943(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, r, s, t, h, u, v, w, x, f, i, y, z, j, A int32
	var B, C, k, D, E, g, l, n, F, o, G, p, H, e, q int32
	d = m.G0
	c = d + -64
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	if s == 8 {
		goto d
	}
	h = 0
e:
	m.StepsLeft = b - 1
	u = Fn729(m, r, h, 8481205, d+-48)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if f == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	j = 0
	m.StepsLeft = b - 1
	A = Fn24862(m, z, j, j)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g = -1
	l = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if l == 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn23903(m, f, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == -1 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn23890(m, f, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o == -1 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn23885(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == -1 {
		e = g
		goto b
	}
	e = n + o + p
b:
	if e == -1 {
		goto h
	}
	q = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	h = l0 + 16
	goto e
a:
	m.StepsLeft = b
	return
f:
	i = 0
	m.StepsLeft = b - 1
	Fn4523(m, i, 8461498, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8702638
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	if B == 8 {
		goto j
	}
	k = 2
k:
	m.StepsLeft = b - 1
	Fn698(m, k, 8604112, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
j:
	k = 1
	goto k
h:
	q = 2
	goto i
}
func Fn23946(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, r, s, t, h, u, v, w, x, f, i, y, z, j, A int32
	var B, C, k, D, E, g, l, n, F, o, G, p, H, e, q int32
	d = m.G0
	c = d + -64
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	if s == 8 {
		goto d
	}
	h = 0
e:
	m.StepsLeft = b - 1
	u = Fn729(m, r, h, 8481205, d+-48)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if f == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	j = 0
	m.StepsLeft = b - 1
	A = Fn24862(m, z, j, j)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g = -1
	l = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if l == 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn23904(m, f, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == -1 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn23890(m, f, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o == -1 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn23886(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == -1 {
		e = g
		goto b
	}
	e = n + o + p
b:
	if e == -1 {
		goto h
	}
	q = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	h = l0 + 16
	goto e
a:
	m.StepsLeft = b
	return
f:
	i = 0
	m.StepsLeft = b - 1
	Fn4523(m, i, 8461498, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8702638
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	if B == 8 {
		goto j
	}
	k = 2
k:
	m.StepsLeft = b - 1
	Fn698(m, k, 8604112, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
j:
	k = 1
	goto k
h:
	q = 2
	goto i
}
func Fn24051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aD, o, O, p, P, j, q, aE, Q, R, S, T, U, k, r int32
	var aF, V, W, X, Y, Z, w, f, aa, aG, x, y, ab, ac, g, ad int32
	var aH, s, c, aI, aJ, aK, aL, ae, af, aM, z, A, ag, aN, aO, aP int32
	var ah, aQ, aR, ai, aj, B, i, l, ak, al, am, an, ao, e, ap, t int32
	var aq, ar, aS, aT, aU, as, d, at, au, aV, aW, aX, aY, av, aw, C int32
	var aZ, ax, a0, D, E, ay, az, aA, aB, u, v, h, a1, a2, F, a3 int32
	var a4, n int32
	var G, a5, H, a6, I, aC, a7, a8, a9, J, K, L, ba int64
	N = 0
	aD = m.G0
	o = aD - 16
	m.G0 = o
	O = l0 + 52
	p = o + 14
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto f
	}
	j = P
	q = N
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if l1 == aE {
		goto s
	}
	Q = q
t:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if R != 0 {
		j = R
		q = Q
		goto r
	}
f:
	U = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if U == 0 {
		goto g
	}
	k = U
	r = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if l1 == aF {
		goto v
	}
	V = r
w:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if W != 0 {
		k = W
		r = V
		goto u
	}
g:
	Z = 0
	m.StepsLeft = b - 1
	Fn23968(m, N, 9, Z)
	a = m.M
	b = m.StepsLeft
	w = Z
h:
	f = w
i:
	if f == 0 {
		goto x
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(o)+14)))
	if uint32(aa) < 5 {
		goto y
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aG != 1 {
		goto z
	}
	G = base.I64_extend_i32_u(aa) & 65535
	x = 0
	if 4294967295 < uint64(G) {
		s = x
		goto c
	}
	if f == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	ac = Fn24565(m, 24)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		s = x
		goto c
	}
	g = ac
	ad = f
B:
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ad
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(base.B2i32(f == 0))
	s = g
c:
	c = s
C:
	if c == 0 {
		goto D
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aI != 1 {
		goto j
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	H = a5 + 1
	if H == 0 {
		goto j
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(H) <= uint64(a6) {
		goto E
	}
j:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aJ)
k:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aL != 1 {
		goto l
	}
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446744073709551611 < uint64(I) {
		goto l
	}
	aC = I + 4
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(aC) <= uint64(a7) {
		goto F
	}
l:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ae)
	z = ae
m:
	A = 0
	m.StepsLeft = b - 1
	ag = Fn2140(m, A, A, A)
	a = m.M
	b = m.StepsLeft
	if l2 != 0 {
		goto G
	}
	ah = ag
H:
	if z != ah {
		goto I
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aQ == 1 {
		goto J
	}
	J = 0
K:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aR != 1 {
		goto n
	}
	K = *(*int64)(unsafe.Add(a, uint32(c)+16))
	L = J&65535 + K
	if uint64(L) < uint64(K) {
		goto n
	}
	ba = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(L) <= uint64(ba) {
		goto L
	}
n:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ai)
	B = ai
o:
	i = base.I32_wrap_i64(J) & 65535
	l = 0
	if i == l {
		goto M
	}
	ak = 1
	switch int32(0) {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
		an = ak
		ao = ak
	}
Q:
	m.StepsLeft = b - 1
	e = Fn24565(m, 20)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	t = Fn24565(m, i+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t == 0 {
		goto S
	}
	if i != 0 {
		goto T
	}
U:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(i)
	*(*uint8)(unsafe.Add(a, uint32(i+t))) = uint8(ar)
	if an != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	aS = Fn23998(m, e, ao)
	a = m.M
	b = m.StepsLeft
	if aS != 5 {
		goto W
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn24566(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn24566(m, aU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	as = 0
	m.StepsLeft = b - 1
	Fn23968(m, l, 18, as)
	a = m.M
	b = m.StepsLeft
	d = as
a:
	if d == 0 {
		goto X
	}
	if l3 == 0 {
		v = d
		h = l2
		goto d
	}
	if d != 0 {
		goto Y
	}
	at = 0
Z:
	if at == 0 {
		goto aa
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if au == aV {
		goto ab
	}
	av = 1
ac:
	aw = base.B2i32(av == 0)
ad:
	if aw != 0 {
		v = d
		h = l2
		goto d
	}
	C = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ == C {
		u = C
		goto e
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if ax == 0 {
		u = C
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	D = ax - 1
	E = a0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	az = 0
	aA = base.B2i32(az <= ay)
	if ay < az {
		u = aA
		goto e
	}
	aB = 1
	if D != 0 {
		D = D - aB
		E = E + aB
		goto ae
	}
	u = aA
e:
	if u == 0 {
		v = d
		h = l2
		goto d
	}
	v = 0
	h = d
d:
	if h != 0 {
		goto af
	}
ag:
	F = v
p:
	if c != 0 {
		goto ah
	}
ai:
	n = F
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return n
aj:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if p != 0 {
		goto ak
	}
al:
	if S == 0 {
		goto am
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if T != 0 {
		w = T
		goto h
	}
	goto f
s:
	if q&65535 == 0 {
		goto aj
	}
	Q = q + 1
	goto t
ak:
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(S)
	goto al
am:
	f = 56365137
	goto i
an:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if p != 0 {
		goto ao
	}
ap:
	if X == 0 {
		goto aq
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if Y != 0 {
		w = Y
		goto h
	}
	goto g
v:
	if r&65535 == 0 {
		goto an
	}
	V = r + 1
	goto w
ao:
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(X)
	goto ap
aq:
	f = 56365137
	goto i
x:
	n = l2
	goto b
y:
	n = l2
	goto b
z:
	n = l2
	goto b
A:
	m.StepsLeft = b - 1
	y = Fn24565(m, base.I32_wrap_i64(G))
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		s = x
		goto c
	}
	m.StepsLeft = b - 1
	ab = Fn24565(m, 24)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		g = ab
		ad = y
		goto B
	}
	m.StepsLeft = b - 1
	Fn24566(m, y)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto C
D:
	n = l2
	goto b
E:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	goto k
F:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
		aM = *(*int32)(unsafe.Add(a, uint32(af+base.I32_wrap_i64(I))))
		z = aM
		goto m
	}
	z = 0
	goto m
G:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	m.StepsLeft = b - 1
	aP = Fn2140(m, ag, aN, aO)
	a = m.M
	b = m.StepsLeft
	ah = aP
	goto H
I:
	F = l2
	goto p
J:
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	J = a8 - a9
	goto K
L:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aj != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
		B = aj + base.I32_wrap_i64(K)
		goto o
	}
	B = 0
	goto o
M:
	d = 0
	goto a
q:
	an = 0
	ao = am
	goto Q
N:
	am = 2
	goto q
P:
	al = 0
	m.StepsLeft = b - 1
	Fn23968(m, l, 18, al)
	a = m.M
	b = m.StepsLeft
	d = al
	goto a
O:
	am = 4
	goto q
R:
	ap = 0
	m.StepsLeft = b - 1
	Fn23968(m, l, 14, ap)
	a = m.M
	b = m.StepsLeft
	d = ap
	goto a
S:
	aq = 0
	m.StepsLeft = b - 1
	Fn23968(m, l, 14, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	d = aq
	goto a
T:
	base.MemoryCopy(m, t, B, i)
	goto U
V:
	d = e
	goto a
W:
	d = e
	goto a
X:
	F = l2
	goto p
Y:
	at = l2
	goto Z
aa:
	aw = base.B2i32(l2 == d)
	goto ad
ab:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aY = Fn24540(m, aW, aX, au)
	a = m.M
	b = m.StepsLeft
	av = aY
	goto ac
af:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn24566(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn24566(m, a2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24566(m, h)
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a3 == 1 {
		goto ar
	}
as:
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	goto ai
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn24566(m, a4)
	a = m.M
	b = m.StepsLeft
	goto as
}
func Fn24167(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, e, l, w, n, o, d, x, R, y, z, A, S, B, T, U int32
	var V, W, X, Y, p, Z, aa, C, D, E, F, G, H, ab, q, r int32
	var I, s, t, J, ac, h, k, ad, K, ae, af, u, L, b, g, ag int32
	var v, f, N, ah, O, i, P int32
	var ai, j, aj int64
	Q = m.G0
	e = Q - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l2
	l = e + 4
	w = l0 + 8
	n = m.G0
	o = n + -64
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = l2
	m.StepsLeft = c - 1
	d = Fn24419(m, n+-8, n+-56)
	a = m.M
	c = m.StepsLeft
	if d == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if y <= 79 {
		goto h
	}
	A = y
i:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = 5
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = S<<(uint(B)%32) + T<<11 + int32(uint32(U)>>1)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = W + (A<<9 + X<<(uint(B)%32)) + 24608
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(Y)
	p = 0
c:
	m.G0 = o - -64
	if p < 0 {
		goto j
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	C = 18
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(ai) <= uint64(l1) {
		q = C
		goto d
	}
	D = base.I32_wrap_i64(l1)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = *(*int32)(unsafe.Add(a, uint32(E+D<<4)+4))
	if F != 0 {
		r = F
		goto e
	}
	G = E + D<<4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		q = C
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(G)+12)))
	if ab&1 == 0 {
		r = H
		goto e
	}
	q = 23
d:
	m.StepsLeft = c - 1
	Fn23968(m, l0+8, q, 0)
	a = m.M
	c = m.StepsLeft
	r = 0
e:
	if r != 0 {
		goto k
	}
	O = -1
l:
	i = O
a:
	P = i
m:
	m.G0 = e + 16
	m.StepsLeft = c
	return P
g:
	*(*int32)(unsafe.Add(a, uint32(l))) = 2162688
	x = -1
	if w == 0 {
		p = x
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = c - 1
	Fn23968(m, w, 18, R)
	a = m.M
	c = m.StepsLeft
	p = x
	goto c
h:
	z = 80
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	A = z
	goto i
j:
	P = -1
	goto m
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I&2 != 0 {
		goto n
	}
	if I&8 != 0 {
		goto o
	}
	J = e + 8
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = ac + base.I32_wrap_i64(l1)<<4
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k == 0 {
		goto b
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(k)+92)))
	if ad != 1 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if K != 0 {
		goto p
	}
q:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if af != 0 {
		goto b
	}
	u = l0 + 8
	if u != 0 {
		goto r
	}
s:
	i = -1
	goto a
n:
	s = l0 + 8
	if s != 0 {
		goto t
	}
u:
	i = -1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = 25
	goto u
o:
	t = l0 + 8
	if t != 0 {
		goto v
	}
w:
	i = -1
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = 34
	goto w
b:
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if L != 0 {
		f = L
		goto f
	}
	m.StepsLeft = c - 1
	b = Fn24565(m, 112)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	if b != 0 {
		f = b
		goto f
	}
	v = l0 + 8
	if v != 0 {
		goto z
	}
A:
	i = -1
	goto a
p:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ae&64 != 0 {
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = 28
	goto s
f:
	*(*uint16)(unsafe.Add(a, uint32(f)+22)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(Z)
	if J != 0 {
		goto B
	}
	N = 0
C:
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(N)
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ah | 32
	O = 0
	goto l
x:
	if k != 0 {
		goto D
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 656191
	*(*int64)(unsafe.Add(a, uint32(b))) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	m.StepsLeft = c - 1
	Fn2621(m, b+52)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2118778880
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(g)
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = j
E:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto y
D:
	base.MemoryCopy(m, b, k, int32(112))
	goto E
z:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = 14
	goto A
B:
	aj = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(f)+104)) = aj
	N = 1
	goto C
}
func Fn24225(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, d, e, l, f, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J int32
	g = m.G0
	c = g - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 20
	m.StepsLeft = b - 1
	i = Fn728(m, h, 8617530, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-32)))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn4527(m, 8461934, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	q = Fn24139(m, e, f+16, p, c+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	s = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn745(m, l1, 8704108, 4, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn740(m, l1, 8411869, 5, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn740(m, l1, 8802084, 3, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn740(m, l1, 8663011, 4, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn740(m, l1, 8698299, 5, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn740(m, l1, 8662271, 9, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+76)))
	m.StepsLeft = b - 1
	Fn740(m, l1, 8743078, 11, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+78)))
	m.StepsLeft = b - 1
	Fn740(m, l1, 8743104, 17, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto e
	}
	goto d
f:
	m.StepsLeft = b - 1
	Fn703(m, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn24239(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, o, p, q, r, h, f, s, t, u, v, i, j, k, g int32
	var w, x, l, y, d, z, A, B, C, D, E, e, F, G, H, I int32
	var J int32
	var K, L int64
	n = m.G0
	b = n - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 100
	m.StepsLeft = c - 1
	p = Fn728(m, o, 8617462, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-32)))
	if h != 0 {
		goto d
	}
e:
	m.StepsLeft = c - 1
	Fn4527(m, 8461934, 0)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
f:
	K = int64(*(*int32)(unsafe.Add(a, uint32(b)+100)))
	m.StepsLeft = c - 1
	t = Fn24060(m, f, K, 0, b+24)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto g
	}
	L = int64(*(*int32)(unsafe.Add(a, uint32(b)+100)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	i = b + 95
	j = b + 88
	k = 0
	m.StepsLeft = c - 1
	g = Fn24052(m, f, L, v, k)
	a = m.M
	c = m.StepsLeft
	if g == k {
		goto h
	}
	if i != 0 {
		goto i
	}
j:
	if j != 0 {
		goto k
	}
l:
	l = 0
m:
	if l < 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if z != 0 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn4701(m, d+8)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if F != 0 {
		goto q
	}
	m.StepsLeft = c - 1
	Fn4701(m, e+8)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 4
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f != 0 {
		goto f
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	l = -1
	goto m
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(w)
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(g)+72))
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	m.StepsLeft = c - 1
	Fn797(m, d, A)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto p
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m.StepsLeft = c - 1
	Fn797(m, e, G)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24267(m *base.Module, l0 int32, l1 float64, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, B, c, o, f, p, q, C, D, E, F, g, r, s, h, t int32
	var u, G, d, H, I, i, J, K, v, w, L, N, j, O, P, x int32
	var y, k, z, l, A, Q, n, R, S, T int32
	var U int64
	_ = E
	e = 0
	B = m.G0
	c = B - 224
	m.G0 = c
	o = e
	f = e
	p = -1
	q = e
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 1 {
		goto c
	}
	h = q
	t = o
d:
	if t == 0 {
		goto e
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l2+13))) = uint8(T)
f:
	*(*int32)(unsafe.Add(a, _consts[138])) = h
a:
	m.G0 = c + 224
	m.StepsLeft = b
	return
c:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if C != 1 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 5
	*(*float64)(unsafe.Add(a, uint32(c)+192)) = l1
	E = 57623760
	F = *(*int32)(unsafe.Add(a, _consts[138]))
	g = c + 16
	*(*int32)(unsafe.Add(a, _consts[138])) = g
	r = c + 12
	s = 0
	if 0|base.B2i32(r == s) == s {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	h = F
	t = 0
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	goto h
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u)+6)))
	if G&4 != 0 {
		goto i
	}
	v = u
	w = f
j:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = w
	L = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	j = 0
	m.StepsLeft = b - 1
	Fn3258(m, v, L, N, j, 1, c+192, j, j)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto f
	}
k:
	P = int32(m.ExcTag)
	U = int64(m.ExcVals[0])
	m.ExcPending = 0
	if P == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = f
	m.StepsLeft = b - 1
	d = Fn5017(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	base.MemoryCopy(m, d, I, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if J&64 == 0 {
		goto n
	}
o:
	v = d
	w = d
	goto j
n:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	goto o
l:
	x = int32(U)
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	z = c + 12
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if base.B2i32(A == l)|base.B2i32(z == l) == l {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if n != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn24341(m, k, y)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q == z {
		goto s
	}
	n = 0
t:
	goto q
s:
	n = A
	goto t
r:
	R = *(*int32)(unsafe.Add(a, uint32(c)+220))
	o = y
	f = R
	p = n
	q = h
	goto b
}
func Fn24312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, f, u, j, h, k, g, v, w, l, x, y, z, n int32
	var o, A, B, C, D, p, d, e, E, q, r, F, G, i int32
	s = m.G0
	c = s - 32
	m.G0 = c
	if l1 != 0 {
		goto f
	}
	h = 1073741824
	k = *(*int32)(unsafe.Add(a, _consts[140]))
	if uint32(k) < uint32(h) {
		n = h
		o = k
		goto b
	}
	g = h
g:
	m.StepsLeft = b - 1
	v = Fn5050(m, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l5 == 8 {
		goto c
	}
	l = -1
	if v != l {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[33]))
	y = *(*int32)(unsafe.Add(a, uint32(x+140)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4517(m, 2, 8984532, c+16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = l
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
e:
	B = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	C = Fn4554(m, B, 8451507, 16)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	p = *(*int32)(unsafe.Add(a, uint32(D)+20))
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	e = Fn4982(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	r = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(d+r))) = uint8(F)
	G = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[142])) = G
	i = q
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn4517(m, 2, 8984608, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	f = Fn348(m, l1, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[140]))
	if uint32(f) <= uint32(j) {
		g = f
		goto g
	}
	if f == -1 {
		goto e
	}
	n = f
	o = j
	goto b
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, _consts[142])) = g
	i = 0
	goto d
h:
	base.MemoryCopy(m, r, p+16, d)
	goto i
}
func Fn24633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, d, q, f, r, g, s, t, u, v, h, w, i, x, y, e int32
	var z, A, B, j, k, C, D, E, l, F, G, H, I, J, K, L int32
	var N, O, P, Q, n, R, o, S, c int32
	_, _, _ = A, G, O
	p = m.G0
	d = p - 16
	m.G0 = d
	if l3 != 0 {
		goto c
	}
	if l4&1 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, n, l7)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524550, o, o)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = n
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, f, l7)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524550, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		c = f
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	t = Fn10838(m, l0, l1, l2, 408, l8, 0, 5997, l5, l6, 6005, 6006)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto b
e:
	if l2 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn8893(m, y, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	j = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = j
	m.StepsLeft = a - 1
	k = Fn7016(m, l2, d+12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k <= 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	J = Fn6340(m, e, I, k)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn11761(m, L, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn6329(m, e)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.B2i32(0 < J)
	goto b
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, h, 8721931)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 786690, i, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = h
	goto b
g:
	m.StepsLeft = a - 1
	A = Fn6329(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = 0
	goto b
h:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8566676)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524345, l, l)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn6329(m, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn24640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, Q, y, s, R, S, z, A, T, t, u, v, e, B, C int32
	var c, U, f, V, D, E, w, x, F, G, W, X, H, g, I, h int32
	var J, Y, K, L, N, O, Z, i, j, k, l, n, aa, o, p, q int32
	var ab, ac, ad, ae, P, af, ag, ah int32
	_ = ac
	d = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(r) {
		goto h
	}
	if r == 0 {
		goto i
	}
	s = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if R == 6 {
		goto j
	}
	z = 1
	m.StepsLeft = a - 1
	A = Fn708(m, s, z)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if A != 0 {
		t = A
		goto f
	}
	i = 0
	j = 4
	k = s
	l = z
	n = 9
c:
	m.StepsLeft = a - 1
	Fn691(m, n, l, i, j, k)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	m.StepsLeft = a
	return
b:
	ab = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	ac = Fn737(m, l1, ab)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l1)))
	P = 0
	m.StepsLeft = a - 1
	af = Fn1145(m, ae-8, p, q, P, o, P)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4700(m, l1)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto g
d:
	o = e
	p = u
	q = v
	goto b
h:
	m.StepsLeft = a - 1
	Fn690(m, 0, 2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		y = 0
		i = y
		j = y
		k = d
		l = d
		n = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
i:
	o = 0
	p = d
	q = d
	goto b
f:
	u = t + 16
	v = *(*int32)(unsafe.Add(b, uint32(t)+12))
	if r != 2 {
		goto k
	}
	e = l0 - -64
	B = 0
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C == 8 {
		goto l
	}
	K = C
m:
	if K&255 == 1 {
		o = B
		p = u
		q = v
		goto b
	}
	L = 0
	N = 2
	O = *(*int32)(unsafe.Add(b, _consts[143]))
	if O == L {
		goto n
	}
	Z = *(*int32)(unsafe.Add(b, uint32(O)+4))
	i = Z + 16
	j = B
	k = e
	l = N
	n = 4
	goto c
j:
	S = *(*int32)(unsafe.Add(b, uint32(s)))
	t = S
	goto f
k:
	o = 0
	p = u
	q = v
	goto b
l:
	c = *(*int32)(unsafe.Add(b, _consts[143]))
	if c == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(U)+16))
	if f == c {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if V&1 != 0 {
		goto o
	}
	H = f
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(H)+8))
	I = base.B2i32(g == c)
	if g == c {
		h = I
		goto e
	}
	if g != 0 {
		H = g
		goto p
	}
	h = I
e:
	J = h
q:
	if J != 0 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	K = Y
	goto m
o:
	D = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if D == 0 {
		goto r
	}
	E = D + 1
	w = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = E - 1
	F = 0
	G = base.B2i32(x != F)
	if x == F {
		h = G
		goto e
	}
	W = *(*int32)(unsafe.Add(b, uint32(f)+288))
	X = *(*int32)(unsafe.Add(b, uint32(W+w)))
	if X != c {
		E = x
		w = w + 4
		goto s
	}
	h = G
	goto e
r:
	J = 0
	goto q
n:
	i = L
	j = 19
	k = e
	l = N
	n = 9
	goto c
}
func Fn24848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, h, e, n, o, p, c, q, r, s, i, j, t, u, v, w int32
	var x, y, z, A, B, C, D, d, E, F, f int32
	var g, G, k float64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + l
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e == 3 {
		goto f
	}
	if uint32(e) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q - 3 {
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
	d = l2
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = d
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = F
d:
	m.StepsLeft = b
	return f + 28
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+n)+8)) = l3
	f = l1
	goto d
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = l2
	if e != 0 {
		f = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3317(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto p
	}
e:
	m.StepsLeft = b
	return 0
a:
	d = l3
	goto c
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 0 {
		goto b
	}
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	c = B + 8
	goto h
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto b
	}
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if w == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn4740(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if x == 0 {
		goto b
	}
	goto a
k:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < uint32(j) {
		goto a
	}
	if j == 0 {
		d = l2
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if t != 48 {
		goto a
	}
	d = l2
	goto c
j:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(g, g) != 0 {
		goto q
	}
	k = g
r:
	if base.F64_eq(k, float64(0)) != 0 {
		goto b
	}
	goto a
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	Fn4716(m, 18)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	G = *(*float64)(unsafe.Add(a, uint32(c)))
	k = G
	goto r
}
