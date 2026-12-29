package p122

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p116"
	"math"
	"unsafe"
)

func Fn70(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, p, q, h, F, r, f, G, i, H, I, s, t, d, J int32
	var j, K, L, u, v, N, O, P, Q, R, S, w, x, k, T, y int32
	var g, U, l, V, W, z, A, e, X, n, Y, Z, B, C, aa, D int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, o int32
	E = m.G0
	c = E - 352
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = q
	h = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if F == 0 {
		goto d
	}
	r = c + 348
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	if f != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	t = c + 8
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	if d != 0 {
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn26287(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O = Fn26271(m, v, 0, 10)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Q = Fn10121(m, d, N, O, 1, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+348))
	h = S
	goto e
c:
	m.G0 = c + 352
	m.StepsLeft = b
	return o
a:
	o = -1
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(p)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = w
	x = 0
	k = w
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		o = x
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if T == 0 {
		o = x
		goto c
	}
	y = c + 344
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = g
	A = c + 340
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	if e != 0 {
		goto n
	}
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if C == 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aa == 0 {
		goto a
	}
	D = c + 8
	base.MemoryFill(m, D, int32(0), int32(332))
	m.StepsLeft = b - 1
	ab = Fn26287(m, e)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, e, ab, 1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	af = *(*int32)(unsafe.Add(a, uint32(c)+340))
	m.StepsLeft = b - 1
	ag = Fn69(m, af, 17)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = ag
	m.StepsLeft = b - 1
	ai = Fn9711(m, D)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+344))
	k = ak
	goto k
d:
	goto j
f:
	m.StepsLeft = b - 1
	G = Fn26282(m, f, 9004817)
	a = m.M
	b = m.StepsLeft
	i = G + f
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if H != 0 {
		goto p
	}
	s = 0
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	goto g
p:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(I)
	s = i + 1
	goto q
h:
	m.StepsLeft = b - 1
	J = Fn26282(m, d, 8947878)
	a = m.M
	b = m.StepsLeft
	j = J + d
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if K != 0 {
		goto r
	}
	u = 0
s:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	goto i
r:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(L)
	u = j + 1
	goto s
b:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	U = Fn26282(m, g, 8948209)
	a = m.M
	b = m.StepsLeft
	l = U + g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if V != 0 {
		goto t
	}
	z = 0
u:
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	goto m
t:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(W)
	z = l + 1
	goto u
n:
	m.StepsLeft = b - 1
	X = Fn26282(m, e, 8949350)
	a = m.M
	b = m.StepsLeft
	n = X + e
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Y != 0 {
		goto v
	}
	B = 0
w:
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	goto o
v:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Z)
	B = n + 1
	goto w
}
func Fn331(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, s, b, h, t, u, v, w, x, y, l, f, e, z, A, d int32
	var n, o, p, B, C, i, j, D, g, E, F, G, H, I, q int32
	var r, J, K, L int64
	k = 0
	r = 0
	s = m.G0
	b = s - 160
	m.G0 = b
	h = b + 112
	base.MemoryFill(m, h, k, int32(48))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 88
	m.StepsLeft = c - 1
	u = Fn9652(m, t, 8673841, b+80)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != -1 {
		goto c
	}
d:
	m.G0 = b + 160
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	Fn236(m, w-8)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = 8
	f = *(*int32)(unsafe.Add(a, uint32(y-l)))
	e = b + 32
	base.MemoryCopy(m, e, h, int32(48))
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	J = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	A = m.G0
	d = A - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = 0
	if o < n {
		goto e
	}
	p = o
f:
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = p
	j = C
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 1
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	g = D + j&(B-1)<<4
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	m.StepsLeft = c - 1
	E = Fn10208(m, e, b+l)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn12037(m, g)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(g))) = L
	q = 1
	i = i - q
	j = j + q
	goto g
e:
	p = n
	goto f
h:
	m.G0 = d + 16
	goto d
b:
	goto h
}
func Fn639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, e, p, f, g, q, r, s, t, h, u int32
	var i, v, w, x, y, z, A, B, C, D, E, F, G, H, d int32
	var I float64
	var J int64
	_ = G
	j = m.G0
	c = j - 32
	m.G0 = c
	m.StepsLeft = a - 1
	k = Fn605(m, l2, c+28)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if e <= 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn606(m, c+8, base.I64_extend_i32_u(e))
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn613(m, l2, c+24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	I = Fn26260(m, g)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9680(m, c+8, I)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9527(m, g)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	f = f - 1
	goto g
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
e:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(l2)+128)))
	if n == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn9679(m, l3, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = -1
	goto b
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	d = -1
	goto b
c:
	D = int32(*(*uint16)(unsafe.Add(b, uint32(l2)+128)))
	if D == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	G = Fn11487(m, F, c+8)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	d = 0
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 7
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 24013224
	goto c
h:
	r = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if r != 0 {
		goto m
	}
n:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if t == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	u = *(*int32)(unsafe.Add(b, uint32(h)))
	i = u - 1
	*(*int32)(unsafe.Add(b, uint32(h))) = i
	if i != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn12036(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	x = int32(*(*uint16)(unsafe.Add(b, uint32(l2)+128)))
	if x == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn9679(m, l3, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = -1
	goto b
p:
	m.StepsLeft = a - 1
	Fn9679(m, c+8, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto i
m:
	s = *(*int32)(unsafe.Add(b, uint32(l2)+72))
	if s != -1 {
		goto p
	}
	goto n
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	d = -1
	goto b
k:
	E = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = E
	J = *(*int64)(unsafe.Add(b, uint32(c)+8))
	*(*int64)(unsafe.Add(b, uint32(l1))) = J
	goto l
}
func Fn1488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, y, c, z, n, A, e, B, C, o, D, E, f, F, G, p int32
	var H, I, g, J, q, r, K, L, N, s, t, O, P, u, Q, d int32
	var R, S, T, U, V, W, X, h, i, v, w, x, j, Y, k int32
	l = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 3 {
		goto f
	}
	e = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 4 {
		goto g
	}
	o = 1
	m.StepsLeft = b - 1
	D = Fn9639(m, e, c+12, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		h = e
		i = o
		goto b
	}
h:
	f = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 4 {
		goto i
	}
	p = 2
	m.StepsLeft = b - 1
	H = Fn9639(m, f, c+8, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		h = f
		i = p
		goto b
	}
j:
	g = l0 + 80
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == 4 {
		goto k
	}
	r = 3
	m.StepsLeft = b - 1
	K = Fn9639(m, g, c+4, r)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		h = g
		i = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = N
l:
	t = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O < t {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P < 0 {
		goto c
	}
	if 0 <= s {
		goto m
	}
c:
	u = 0
	m.StepsLeft = b - 1
	Fn9114(m, u, 2, 8677753, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = t
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
e:
	j = 0
	m.StepsLeft = b - 1
	Fn9615(m, x, w, j, j, v)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = j
	goto d
f:
	n = 3
	m.StepsLeft = b - 1
	Fn9614(m, n, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		v = l
		w = l
		x = 1
		goto e
	}
a:
	m.StepsLeft = b
	return 0
b:
	v = h
	w = i
	x = 9
	goto e
g:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	goto j
k:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	s = q
	goto l
m:
	m.StepsLeft = b - 1
	d = Fn1406(m, l2, 8904121, 7)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1410(m, d, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1410(m, d, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn1410(m, d, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = d
	goto d
}
func Fn1556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, E, q, e, F, G, r, s, H, t, f, I, J, u, v, K int32
	var w, g, L, N, x, y, O, z, h, P, Q, A, B, R, d, c int32
	var S, T, U, V, W, X, i, j, k, l, n, o, C, Y, D int32
	_ = T
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(p-5) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if F == 6 {
		goto f
	}
	r = 1
	m.StepsLeft = a - 1
	s = Fn9632(m, e, r)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if s == 0 {
		i = e
		j = r
		goto b
	}
	t = s
g:
	f = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if I == 6 {
		goto h
	}
	u = 2
	m.StepsLeft = a - 1
	v = Fn9632(m, f, u)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if v == 0 {
		i = f
		j = u
		goto b
	}
	w = v
i:
	g = l0 + 80
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if L == 6 {
		goto j
	}
	x = 3
	m.StepsLeft = a - 1
	y = Fn9632(m, g, x)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if y == 0 {
		i = g
		j = x
		goto b
	}
	z = y
k:
	if p == 3 {
		goto l
	}
	h = l0 + 96
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if P == 6 {
		goto m
	}
	A = 4
	m.StepsLeft = a - 1
	B = Fn9632(m, h, A)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if B != 0 {
		d = B
		goto c
	}
	k = h
	l = 9
	n = A
	o = 4
d:
	C = 0
	m.StepsLeft = a - 1
	Fn9615(m, l, n, C, o, k)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = C
n:
	m.StepsLeft = a
	return D
e:
	m.StepsLeft = a - 1
	Fn9614(m, 3, 4)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		q = 0
		k = q
		l = 1
		n = 0
		o = q
		goto d
	}
a:
	m.StepsLeft = a
	return 0
b:
	k = i
	l = 9
	n = j
	o = 4
	goto d
f:
	G = *(*int32)(unsafe.Add(b, uint32(e)))
	t = G
	goto g
h:
	J = *(*int32)(unsafe.Add(b, uint32(f)))
	w = J
	goto i
j:
	N = *(*int32)(unsafe.Add(b, uint32(g)))
	z = N
	goto k
c:
	m.StepsLeft = a - 1
	c = Fn1406(m, l2, 8847710, 7)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn1414(m, c, t)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1409(m, c, w)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1409(m, c, z)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if d == 0 {
		D = c
		goto n
	}
	m.StepsLeft = a - 1
	Fn1409(m, c, d)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
l:
	d = 0
	goto c
m:
	Q = *(*int32)(unsafe.Add(b, uint32(h)))
	d = Q
	goto c
}
func Fn1788(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, A, c, f, B, g, C, D, j, E, F, h, G, H, k, I int32
	var J, i, l, n, o, K, L, e, N, O, P, Q, p, q, R, S int32
	var T, U, V, r, s, t, u, v, w, x, y, z, W int32
	_ = O
	d = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4 <= uint32(f) {
		goto f
	}
	if f == 0 {
		e = d
		goto b
	}
	g = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 4 {
		goto g
	}
	j = 1
	m.StepsLeft = b - 1
	E = Fn9639(m, g, c+12, j)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		r = g
		s = j
		goto c
	}
h:
	if f == 1 {
		e = d
		goto b
	}
	h = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto i
	}
	k = 2
	m.StepsLeft = b - 1
	I = Fn9639(m, h, c+8, k)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		r = h
		s = k
		goto c
	}
j:
	if f != 3 {
		e = d
		goto b
	}
	i = l0 + 80
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if l != 6 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	e = L
b:
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	O = Fn9661(m, l1, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = Q + -64
	q = 0
	base.MemoryFill(m, p, q, int32(64))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	T = Fn1777(m, p, R, q, S, e, 1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn12037(m, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9615(m, z, y, 0, x, w)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto m
f:
	m.StepsLeft = b - 1
	Fn9614(m, 0, 3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		w = d
		x = d
		y = d
		z = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	w = t
	x = v
	y = u
	z = 9
	goto d
c:
	t = r
	u = s
	v = 0
	goto e
g:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	goto j
k:
	if l == 1 {
		e = d
		goto b
	}
	n = 3
	m.StepsLeft = b - 1
	o = Fn9632(m, i, n)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto b
	}
	t = i
	u = n
	v = 5
	goto e
}
func Fn2213(m *base.Module, l0 int32, l1 int32) {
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
	H = Fn9632(m, c, o)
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
	u = Fn2281(m, j, f, 1)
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
	v = Fn2291(m, l0 - -64, 1, L, L, 2)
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
	N = Fn18153(m, u, v)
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
	Fn16633(m, v)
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
	Fn9615(m, q, s, p, t, r)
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
	Fn9614(m, w, w)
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
	K = *(*int32)(unsafe.Add(b, _consts[3]))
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
	d = *(*int32)(unsafe.Add(b, _consts[3]))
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
	Fn2200(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto o
q:
	m.StepsLeft = a - 1
	Fn18216(m, u)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2483(m *base.Module, l0 int32, l1 int32) {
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
	Fn12112(m, h, 8787559, h)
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
	Fn9613(m)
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
	x = Fn13976(m, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn2480(m, c)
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
	i = Fn13974(m, C)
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
	T = Fn13976(m, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	W = Fn9661(m, l1, V)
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
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	if B == 0 {
		goto i
	}
	goto h
j:
	if i == 1 {
		goto k
	}
l:
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	if H == 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn12037(m, l1)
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
	F = Fn13976(m, E)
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
	K = Fn14164(m, k)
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
	O = Fn13996(m, n)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	m.StepsLeft = b - 1
	Fn2442(m, I, K, 8529128, d)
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
func Fn2948(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn9632(m, g, n)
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
	Fn9615(m, r, q, 0, s, p)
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
	i = Fn2874(m, c+40, c+16, t, h)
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
	K = Fn3366(m, c+16, d, i, c+8)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn2875(m, K)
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
	Fn9614(m, l, l)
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
	Fn12112(m, 0, 8860102, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
b:
	m.StepsLeft = a - 1
	Fn2876(m, c+40, c+16, i)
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
	Fn3184(m, f, l1, h)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3005(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, l, s, c, t, u, i, v, e, f, w, n, x, y, z, o int32
	var k, g, h, A, p, q, d, B, r, C int32
	var D int64
	j = 0
	if l0 == j {
		c = j
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		c = j
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	c = s
b:
	if c == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	i = Fn12471(m, u, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if o == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn26287(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn9575(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	p = h + 16
	if g != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(g+p))) = uint8(q)
	m.StepsLeft = b
	return q
d:
	m.StepsLeft = b - 1
	Fn2687(m, 11, 1)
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
e:
	m.StepsLeft = b - 1
	e = Fn26287(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn9575(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	n = f + 16
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
h:
	base.MemoryCopy(m, n, i, e)
	goto i
c:
	m.StepsLeft = b - 1
	d = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	D = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = D
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = C
	m.StepsLeft = b
	return r
f:
	base.MemoryCopy(m, p, k, g)
	goto g
}
func Fn3054(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, Q, c, v, R, w, S, x, e, y, k, d, f, T, z, A int32
	var l, n, B, C, U, V, D, g, E, h, F, W, i, G, X, Y int32
	var Z, aa, H, o, I, J, ab, p, q, r, s, t, ac, K, L, ad int32
	var ae, af, N, ag, j, ah, O, P int32
	u = 0
	Q = m.G0
	c = Q - 32
	m.G0 = c
	v = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != v {
		goto f
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
		goto g
	}
	H = y
h:
	o = 1
	if H&255 == o {
		goto i
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	if J == I {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p = o
	q = 4
	r = e
	s = ab + 16
	t = 0
d:
	m.StepsLeft = b - 1
	Fn9615(m, q, p, s, t, r)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K-16)))
	if L == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	j = ag
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = base.B2i32(N == j)
	if ah == 0 {
		goto n
	}
o:
	if N == j {
		goto p
	}
	P = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	w = 1
	m.StepsLeft = b - 1
	Fn9614(m, w, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		x = 0
		p = x
		q = v
		r = u
		s = u
		t = x
		goto d
	}
b:
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	if d == 0 {
		i = k
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if f == d {
		i = k
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if T&1 != 0 {
		goto r
	}
	D = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(g == d)
	if g == d {
		h = E
		goto c
	}
	if g != 0 {
		D = g
		goto s
	}
	h = E
c:
	F = h
t:
	if F == 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	i = W
e:
	G = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if G != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8860102, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
u:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	H = aa
	goto h
r:
	z = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if z == 0 {
		goto v
	}
	A = z + 1
	l = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = A - 1
	B = 0
	C = base.B2i32(n != B)
	if n == B {
		h = C
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+288))
	V = *(*int32)(unsafe.Add(a, uint32(U+l)))
	if V != d {
		A = n
		l = l + 4
		goto w
	}
	h = C
	goto c
v:
	F = 0
	goto t
j:
	p = o
	q = 9
	r = e
	s = I
	t = 19
	goto d
l:
	ad = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8860102, c+16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
n:
	O = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if O != 0 {
		j = O
		goto m
	}
	goto o
p:
	P = 3
	goto q
}
func Fn3146(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, Q, R, S, k, q, r, T, U, V, s, t, d, u, v int32
	var e, f, w, x, i, W, y, z, X, A, Y, g, l, B, C, D int32
	var h, j, E, F, G, H, I, Z, aa, ab, ac, ad, n, ae, af, ag int32
	var o, J, K, p, L, N, ah, O, ai, aj, ak, al, am, an int32
	P = m.G0
	c = P - 48
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	m.StepsLeft = b - 1
	R = Fn9652(m, Q, 8633025, c+16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = k - 16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if t != 0 {
		goto g
	}
	d = 9104388
h:
	u = 0
	if d == u {
		goto i
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if v == 0 {
		goto j
	}
	e = d
	f = v
	w = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = e + 1
	if 0 <= base.I32_extend8_s(f) {
		g = x
		goto d
	}
	i = -1
	W = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if -65 < W {
		h = i
		goto c
	}
	y = e + 2
	z = 224
	if f&z != z {
		g = y
		goto d
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if -65 < X {
		h = i
		goto c
	}
	A = 240
	if f&A == A {
		goto l
	}
	g = e + 3
d:
	l = w + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if B != 0 {
		e = g
		f = B
		w = l
		goto k
	}
	C = 0
	if C < l {
		goto m
	}
	D = C
n:
	h = D
c:
	j = h
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	F = 0
	if base.B2i32(F <= E)&base.B2i32(E <= j) == F {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	ac = Fn3138(m, q, ab, c+36)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if n <= 0 {
		goto q
	}
	m.StepsLeft = b - 1
	ae = Fn12639(m, d, 0, n)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	o = ag
	J = ae
r:
	K = *(*int32)(unsafe.Add(a, uint32(c)+36))
	p = j - o
	if uint32(K) < uint32(p) {
		goto s
	}
	L = p
t:
	m.StepsLeft = b - 1
	N = Fn12639(m, d, o+L, p)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn12634(m, J, N)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12472(m, s, O)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8860102, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
g:
	d = t
	goto h
i:
	j = -1
	goto e
j:
	j = 0
	goto e
l:
	if f&248 != 240 {
		h = i
		goto c
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	if -65 < Y {
		h = i
		goto c
	}
	g = e + 4
	goto d
m:
	D = l
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(k-12)))
	if G != 0 {
		goto u
	}
v:
	I = 10868552
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	m.StepsLeft = b - 1
	Fn2687(m, 1, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H != 0 {
		I = H
		goto w
	}
	goto v
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	o = n
	J = 0
	goto r
s:
	L = K
	goto t
}
func Fn3167(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn9652(m, v, 9052431, c)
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
	d = Fn3252(m)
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
	A = Fn12620(m, 8954809)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+60)) = A
	k = 0
	m.StepsLeft = a - 1
	C = Fn12411(m, d, 8630199, k, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn3255(m)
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
	g = Fn2688(m, l)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn12430(m, d, g, 8630199, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn12446(m, d, h)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn12430(m, d, g, 8813043, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn12446(m, h, i)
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
	q = Fn12430(m, d, g, 8407709, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn12446(m, h, q)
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
	Fn2687(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12416(m, d)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3258(m, f)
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
	Fn2687(m, 11, 1)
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
	o = Fn12430(m, d, g, 8718976, n)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn12446(m, i, o)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = base.B2i32(o == 0)
	goto h
j:
	X = *(*int32)(unsafe.Add(b, _consts[10]))
	m.StepsLeft = a - 1
	s = Fn3224(m, l1, X, d, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(s)+4))
	*(*int32)(unsafe.Add(b, uint32(t)+16)) = 10887664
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
func Fn3198(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, q, i, j, r, s, t, u, v, w, x, y, z, d int32
	var k, A, l, B, C, g, D, E, n, F, f, G, o, p, H, I int32
	var J, K, L, N, O, P, Q int32
	_ = O
	h = l0 - 16
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	O = Fn2127(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11815(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = q - 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	j = e + 16
	if i == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11381(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if u == 1 {
		goto i
	}
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if x == 1 {
		goto k
	}
l:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if C != 1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if D&64 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	n = E - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if n != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11500(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	p = f + 16
	if o == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if I&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11381(m, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn12154(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto g
h:
	m.StepsLeft = b - 1
	Fn11809(m, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3218(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn3218(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn26301(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
n:
	m.StepsLeft = b - 1
	Fn11809(m, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3268(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, I, J, K, n, p, q, L, N, O, P, Q, d, r, e int32
	var s, t, f, h, u, v, k, R, w, x, S, y, T, i, o, z int32
	var A, B, j, l, C, D, U, E, V, W, X, F, G, Y, Z, aa int32
	var g, ab, ac, ad, ae, af, ag, ah, ai int32
	_ = ag
	H = m.G0
	c = H - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	J = Fn9652(m, I, 8638088, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = n - 16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if P < 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if r != 0 {
		goto i
	}
	e = 9104388
j:
	s = 0
	if e == s {
		goto k
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t == 0 {
		goto l
	}
	f = e
	h = t
	u = s
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = f + 1
	if 0 <= base.I32_extend8_s(h) {
		i = v
		goto d
	}
	k = -1
	R = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if -65 < R {
		j = k
		goto c
	}
	w = f + 2
	x = 224
	if h&x != x {
		i = w
		goto d
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if -65 < S {
		j = k
		goto c
	}
	y = 240
	if h&y == y {
		goto n
	}
	i = f + 3
d:
	o = u + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if z != 0 {
		f = i
		h = z
		u = o
		goto m
	}
	A = 0
	if A < o {
		goto o
	}
	B = A
p:
	j = B
c:
	l = j
e:
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l < C {
		goto q
	}
	m.StepsLeft = b - 1
	W = Fn12638(m, e, C)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	G = Fn12639(m, e, F, l-F)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12472(m, d, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = W
	aa = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	g = Fn12418(m, aa, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = G
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if af != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn3184(m, g, l1, p)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	L = *(*int32)(unsafe.Add(a, uint32(n)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8860102, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = b - 1
	Fn9622(m, 1, 8995924, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
i:
	e = r
	goto j
k:
	l = -1
	goto e
l:
	l = 0
	goto e
n:
	if h&248 != 240 {
		j = k
		goto c
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	if -65 < T {
		j = k
		goto c
	}
	i = f + 4
	goto d
o:
	B = o
	goto p
q:
	D = *(*int32)(unsafe.Add(a, uint32(n-12)))
	if D == 0 {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(D)+24)))
	if U != 2 {
		goto f
	}
	E = 1
	m.StepsLeft = b - 1
	Fn2687(m, E, E)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2687(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	m.StepsLeft = b - 1
	ag = Fn12441(m, d, g)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3
	goto t
}
func Fn3290(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, T, w, U, g, V, x, y, W, z, h, A, X, Y, c, i int32
	var Z, B, C, aa, D, j, E, ab, ac, f, ad, ae, af, ag, ah, d int32
	var ai, F, aj, ak, o, p, al, G, q, H, k, l, am, I, an, ao int32
	var J, r, K, s, e, ap, aq, ar, as, L, at, N, O, t, u, v int32
	var P, Q, R, S, au int32
	_ = aj
	n = 0
	T = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if T != 2 {
		goto k
	}
	g = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if V != 6 {
		goto l
	}
	z = *(*int32)(unsafe.Add(b, uint32(g)))
	if z != 0 {
		h = z
		goto c
	}
	c = 0
m:
	i = l0 - -64
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if Z != 6 {
		goto n
	}
	D = *(*int32)(unsafe.Add(b, uint32(i)))
	if D != 0 {
		j = D
		goto d
	}
	f = 0
o:
	m.StepsLeft = a - 1
	ad = Fn3287(m, c)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	af = Fn3287(m, f)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = ah - 72
	m.StepsLeft = a - 1
	Fn3277(m, d)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if F == 0 {
		goto p
	}
	o = F
q:
	p = *(*int32)(unsafe.Add(b, uint32(d)+16))
	al = *(*int32)(unsafe.Add(b, uint32(d)+12))
	G = *(*int32)(unsafe.Add(b, uint32(p+(al|o)<<2)))
	if G == -1 {
		goto f
	}
	q = G + p
	H = *(*int32)(unsafe.Add(b, uint32(q)+20))
	if H == c {
		s = q
		goto g
	}
	k = q
	l = H
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = *(*int32)(unsafe.Add(b, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(am != o) != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(l)+12))
	an = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if I != an {
		goto h
	}
	m.StepsLeft = a - 1
	ao = Fn26274(m, l+16, c+16, I)
	b = m.M
	a = m.StepsLeft
	if ao == 0 {
		s = k
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if J == -1 {
		goto f
	}
	r = J + p
	K = *(*int32)(unsafe.Add(b, uint32(r)+20))
	if K != c {
		k = r
		l = K
		goto r
	}
	s = r
g:
	e = s
s:
	if e == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	ap = Fn11491(m, d, e, f)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	as = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if as&64 != 0 {
		goto v
	}
	L = 262
w:
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = L
x:
	m.StepsLeft = a - 1
	Fn3286(m, d)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
e:
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	Fn9615(m, S, Q, 0, R, P)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a
	return
k:
	w = 2
	m.StepsLeft = a - 1
	Fn9614(m, w, w)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		P = n
		Q = n
		R = n
		S = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
b:
	P = t
	Q = u
	R = v
	S = 9
	goto i
j:
	t = N
	u = O
	v = 16
	goto b
c:
	A = 16
	X = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	Y = Fn26287(m, h+A)
	b = m.M
	a = m.StepsLeft
	if X == Y {
		c = h
		goto m
	}
	t = g
	u = 1
	v = A
	goto b
l:
	x = 1
	m.StepsLeft = a - 1
	y = Fn9632(m, g, x)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if y != 0 {
		h = y
		goto c
	}
	N = g
	O = x
	goto j
d:
	E = 16
	ab = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a - 1
	ac = Fn26287(m, j+E)
	b = m.M
	a = m.StepsLeft
	if ab == ac {
		f = j
		goto o
	}
	t = i
	u = 2
	v = E
	goto b
n:
	B = 2
	m.StepsLeft = a - 1
	C = Fn9632(m, i, B)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if C == 0 {
		N = i
		O = B
		goto j
	}
	j = C
	goto d
p:
	m.StepsLeft = a - 1
	aj = Fn11997(m, c)
	b = m.M
	a = m.StepsLeft
	ak = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = ak
	goto q
f:
	e = 0
	goto s
t:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
u:
	m.StepsLeft = a - 1
	Fn11493(m, d, e)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto x
v:
	L = 6
	goto w
}
func Fn3340(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn9652(m, p, 8824739, e+-32)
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
	f = Fn13199(m, k)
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
	Fn13192(m, f, 8663500, 8649472, 2171)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13192(m, f, 8589802, 8649472, 2172)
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
	Fn2155(m, h, k)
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
	Fn12112(m, 0, 8482559, e+-48)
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
	Fn12112(m, 0, 8860102, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn2687(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	C = Fn2127(m, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13200(m, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3329(m, g)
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
func Fn3730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = Fn3812(m, l1+12, l0)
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
	B = Fn3813(m, l1+4112, l0)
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
	D = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[11])))
	if D != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[12])))
	if 0 <= l {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[12]))) = -1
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
	F = Fn3812(m, g+1040, l0)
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
	H = Fn3812(m, g+2064, l0)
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
	J = Fn3812(m, g+3088, l0)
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
	r = Fn3812(m, e+12, l0)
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
	t = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[11])))
	if j != t {
		c = d
		goto a
	}
	if j == 0 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	x = Fn3815(m, l1+4112, l0)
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
	u = Fn3813(m, k, l0)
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
	L = Fn3812(m, g+7224, l0)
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
func Fn3885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn3935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, h, c, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, d, J int32
	var f int32
	var K int64
	g = m.G0
	e = g - 32
	m.G0 = e
	if l1 == l2 {
		goto d
	}
	c = l2
e:
	switch l0 - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	default:
		f = -1
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	}
c:
	m.G0 = e + 32
	m.StepsLeft = a
	return f
d:
	h = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = h
	K = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = K
	c = e + 8
	goto e
b:
	if d|base.B2i32(c != e+8) != 0 {
		f = d
		goto c
	}
	m.StepsLeft = a - 1
	Fn12037(m, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = 0
	goto c
q:
	m.StepsLeft = a - 1
	Fn3943(m, l1, e+28)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+28))
	H = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn21619(m, G, H-16)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = 0
	goto b
o:
	m.StepsLeft = a - 1
	D = Fn3945(m, 2460, l1, c, l3)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
	goto b
n:
	m.StepsLeft = a - 1
	B = Fn3945(m, 2459, l1, c, l3)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
	goto b
m:
	m.StepsLeft = a - 1
	z = Fn3945(m, 2458, l1, c, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto b
l:
	m.StepsLeft = a - 1
	x = Fn3946(m, 2457, l1, c, l3, 7)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
	goto b
k:
	m.StepsLeft = a - 1
	v = Fn3946(m, 2456, l1, c, l3, 6)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto b
j:
	m.StepsLeft = a - 1
	t = Fn3945(m, 2455, l1, c, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
	goto b
i:
	m.StepsLeft = a - 1
	r = Fn3945(m, 2454, l1, c, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
	goto b
p:
	m.StepsLeft = a - 1
	p = Fn3946(m, 2453, l1, c, l3, 12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
	goto b
h:
	m.StepsLeft = a - 1
	n = Fn3945(m, 2452, l1, c, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto b
g:
	m.StepsLeft = a - 1
	k = Fn3945(m, 2451, l1, c, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
	goto b
f:
	m.StepsLeft = a - 1
	i = Fn3945(m, 2450, l1, c, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = i
		goto b
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn3965(m *base.Module, l0 int32, l1 int32) {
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
	O = Fn3954(m, e, c+12, 1)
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
	Q = *(*int32)(unsafe.Add(b, _consts[5]))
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
		y = 8631125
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
	V = Fn9610(m, i)
	b = m.M
	a = m.StepsLeft
	h = V
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	m.StepsLeft = a - 1
	Fn9621(m, 1, 8609154, c)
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
	Fn9615(m, 1, k, z, z, j)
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
	Fn3943(m, l1, c+8)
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
	Fn21603(m, l, f, 1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ah = Fn21642(m, l, 14203, 14204)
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
	Fn9614(m, s, s)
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
	y = 8679773
	goto d
k:
	h = 8694171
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
	p = 25311648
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
	Fn21652(m, l, d)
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
func Fn3978(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, c, K, u, L, n, g, N, O, P, v, w, Q, x, o int32
	var R, S, T, U, y, j, V, p, h, W, X, Y, z, A, Z, B int32
	var q, aa, ab, ac, ad, C, k, ae, r, i, af, ag, ah, D, E, ai int32
	var F, s, aj, ak, al, am, G, l, an, e, f, H, ao, I, ap, aq int32
	var J, ar, as, at, au, av, aw, ax int32
	t = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != 3 {
		goto j
	}
	n = 1
	g = l0 + 48
	m.StepsLeft = b - 1
	N = Fn3954(m, g, d+-4, n)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto k
	}
	p = 2
	h = l0 - -64
	m.StepsLeft = b - 1
	W = Fn3954(m, h, d+-8, p)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto l
	}
	r = 3
	i = l0 + 80
	m.StepsLeft = b - 1
	af = Fn3954(m, i, d+-12, r)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	if ah != 0 {
		e = i
		f = r
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if D == 10 {
		goto n
	}
	F = i
	s = D
o:
	switch s {
	case 0:
		G = 8631125
		goto g
	default:
	case 2:
		goto p
	case 3:
		goto q
	case 8:
		goto r
	}
	m.StepsLeft = b - 1
	am = Fn9610(m, s)
	a = m.M
	b = m.StepsLeft
	l = am
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn9621(m, 3, 8609154, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = i
	f = r
b:
	H = 0
	m.StepsLeft = b - 1
	Fn9615(m, 1, f, H, H, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
m:
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ap < 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ar = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ar == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3943(m, l1, d+-16)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn21645(m, av, aw, I, J)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
j:
	u = 3
	m.StepsLeft = b - 1
	Fn9614(m, u, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		e = t
		f = t
		goto b
	}
a:
	m.StepsLeft = b
	return
k:
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	if P != 0 {
		e = g
		f = n
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if v == 10 {
		goto u
	}
	x = g
	o = v
v:
	switch o {
	case 0:
		y = 8631125
		goto h
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 8:
		goto y
	}
	m.StepsLeft = b - 1
	U = Fn9610(m, o)
	a = m.M
	b = m.StepsLeft
	j = U
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	m.StepsLeft = b - 1
	Fn9621(m, 1, 8609154, d+-32)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = g
	f = n
	goto b
u:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	x = w + 8
	o = Q
	goto v
h:
	j = y
	goto e
x:
	y = 8679773
	goto h
w:
	j = 8694171
	goto e
y:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	j = T + 16
	goto e
l:
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	if Y != 0 {
		e = h
		f = p
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if z == 10 {
		goto z
	}
	B = h
	q = z
A:
	switch q {
	case 0:
		C = 8631125
		goto i
	default:
	case 2:
		goto B
	case 3:
		goto C
	case 8:
		goto D
	}
	m.StepsLeft = b - 1
	ad = Fn9610(m, q)
	a = m.M
	b = m.StepsLeft
	k = ad
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	m.StepsLeft = b - 1
	Fn9621(m, 2, 8609154, d+-48)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = h
	f = p
	goto b
z:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	q = Z
	goto A
i:
	k = C
	goto f
C:
	C = 8679773
	goto i
B:
	k = 8694171
	goto f
D:
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	k = ac + 16
	goto f
n:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	F = E + 8
	s = ai
	goto o
g:
	l = G
	goto d
q:
	G = 8679773
	goto g
p:
	l = 8694171
	goto d
r:
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	l = al + 16
	goto d
s:
	m.StepsLeft = b - 1
	Fn9622(m, 2, 8995924, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
t:
	as = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	Fn9625(m, as, 3, 8573746, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4166(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, s, t, C, D, E, d, e, k, F, u, G, H, I, J int32
	var v, w, K, x, y, L, N, O, h, l, i, n, j, o, P, p int32
	var q, Q, R, S, f, g, r, T, z, U, V, W, X, A int32
	B = m.G0
	c = B - 16
	m.G0 = c
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	t = 2
	C = int32(uint32(s) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	E = D<<3&56 | s<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(E)
	d = c + 8
	e = l1 + 32
	k = t
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto c
	}
	w = 118
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = int32(uint32(K)>>3) & 127
	if uint32(x) < uint32(w) {
		goto d
	}
	y = 246
e:
	m.StepsLeft = b - 1
	Fn4162(m, l1, 21767360, y-x)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4162(m, l1, c+6, 10)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = 63
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	n = 520192
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = 4032
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O + (h&l | (i&n | j&o))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = 33030144
	q = -33554432
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = P + int32(uint32(h&n|(j&p|i&q))>>12)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Q + int32(uint32(h&o|(j&n|i&p))>>6)
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = R + base.I32_rotl(h&q|(j&l|i&o), int32(7))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + base.I32_rotl(h&p|(j&q|i&l), int32(13))
	f = l0
	g = l1
	r = 5
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto g
	}
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
	u = 1
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = int32(uint32(G) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(J)
	v = 4
	d = d + v
	e = e + v
	k = k - u
	goto b
d:
	y = w
	goto e
a:
	m.StepsLeft = b
	return
g:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(T)
	z = 1
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = int32(uint32(U) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(V)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(X)
	A = 4
	f = f + A
	g = g + A
	r = r - z
	goto f
}
func Fn4300(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, x, c, y, z, A, B, p, C, D, E, h, j, F, d, G int32
	var H, q, I, J, e, k, K, L, N, O, P, r, l, Q, s, R int32
	var t, n, u, v, o, S, T, U, f, g, V, w, W int32
	i = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	m.StepsLeft = b - 1
	Fn4267(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	B = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if A == 8 {
		goto e
	}
	p = 0
f:
	m.StepsLeft = b - 1
	C = Fn9653(m, z, p, 8637980, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	j = h - 16
	m.StepsLeft = b - 1
	Fn4267(m, j)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if d == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = h - 12
	k = 0
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K <= k {
		goto h
	}
	v = 0
i:
	o = v
j:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[15])) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < T {
		goto k
	}
	m.StepsLeft = b - 1
	f = Fn26287(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn9575(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	w = g + 16
	if f != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(f+w))) = uint8(W)
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	p = l0 + 16
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(h-12)))
	*(*int32)(unsafe.Add(a, _consts[15])) = G
	m.StepsLeft = b - 1
	Fn4275(m, j, 8769943)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn12112(m, q, 8769943, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L != 57603032 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < N {
		n = k
		goto c
	}
	switch J {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	u = 0
q:
	v = u
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 16
	o = 0
	goto j
c:
	u = n
	goto q
d:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+200)))
	if Q != 0 {
		n = k
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+32))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if R != 0 {
		goto r
	}
	t = 8438892
s:
	n = t
	goto c
o:
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+228)))
	if P != 0 {
		goto t
	}
	r = O + 88
u:
	l = r
	goto d
p:
	l = d + 20
	goto d
t:
	r = d + 20
	goto u
r:
	t = s
	goto s
k:
	m.StepsLeft = b - 1
	Fn4275(m, j, 8702075)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	base.MemoryCopy(m, w, o, f)
	goto m
}
func Fn4514(m *base.Module, l0 int32, l1 int32) {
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
	Fn4267(m, f)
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
	p = *(*int32)(unsafe.Add(b, _consts[16]))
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
	q = Fn9653(m, n, d, 9052631, a)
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
	Fn4267(m, h-16)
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
	Fn23460(m, e, C, D, E, F, G, H)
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
	Fn12112(m, i, 8565813, i)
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
	Fn23459(m, e, w, x, y, z, A)
	b = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4633(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, i, y, j, z, g, A, B, k, l, C, n, o, p, q int32
	var D, c, e, h, E, r, F, s, G, d, t, H, I, J, K, u int32
	var L, N, O, P, Q, R, S, v, T, U, V, w int32
	var W int64
	f = 0
	m.StepsLeft = b - 1
	Fn4267(m, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != i {
		goto c
	}
	g = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto d
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn9632(m, g, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto b
	}
	n = 9
	o = g
	p = k
	q = 4
e:
	m.StepsLeft = b - 1
	Fn9615(m, n, p, 0, q, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = e - 40
	m.StepsLeft = b - 1
	Fn4267(m, h)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = e - 32
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if F == 0 {
		goto f
	}
	W = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	d = e - 36
	m.StepsLeft = b - 1
	t = Fn23307(m, 0, c+16, W, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[15])) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < J {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+32))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32, int32))(m, u, t, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23306(m, t)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[15])) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < R {
		goto h
	}
	v = e - 24
	m.StepsLeft = b - 1
	Fn12037(m, v)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&64 != 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
	w = 262
j:
	*(*int32)(unsafe.Add(a, uint32(e-16))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
c:
	j = 1
	m.StepsLeft = b - 1
	Fn9614(m, j, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = i
	o = f
	p = f
	q = 0
	goto e
d:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	c = B
	goto b
f:
	s = 0
	m.StepsLeft = b - 1
	Fn12112(m, s, 8539511, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn4275(m, h, 8425380)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn4275(m, h, 9023159)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
i:
	w = 6
	goto j
}
func Fn4685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, o, c, p, q, r, s, t, f, u, d, v, g, w, x, y int32
	var z, A, h, B, i, C, D, j, E, F, G, H, I, k, l, J int32
	var K, n int32
	_, _ = s, C
	e = 0
	o = m.G0
	c = o - 96
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+88)) = e
	m.StepsLeft = a - 1
	Fn4267(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 2 <= uint32(l2) {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, _consts[17]))
	m.StepsLeft = a - 1
	s = Fn9661(m, l3, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	Fn4267(m, f-16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = f - 12
	m.StepsLeft = a - 1
	Fn4261(m, c+92, c+88, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	if 0 < g {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+92))
	y = *(*int32)(unsafe.Add(b, uint32(c)+88))
	m.StepsLeft = a - 1
	z = Fn26022(m, x, y, l2, 0, -1, c+16, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+92))
	if h != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if 0 < i {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4681(m, l3, z, d)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l <= k {
		n = k
		goto h
	}
	*(*int32)(unsafe.Add(b, _consts[15])) = l
	m.StepsLeft = a - 1
	Fn4269(m, 0, 8795218)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn12037(m, l3)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
i:
	n = -1
h:
	m.G0 = c + 96
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn9622(m, 2, 8908352, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto i
d:
	*(*int32)(unsafe.Add(b, _consts[15])) = g
	m.StepsLeft = a - 1
	Fn4269(m, 0, 8796792)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn9527(m, h)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(b, _consts[15])) = i
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	C = Fn12087(m, c+12, 0, 9047659, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if j == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4269(m, 0, j)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn9527(m, G)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	Fn4269(m, 0, 8538351)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4793(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, E, d, F, l, n, G, f, H, I, o, J, K, L, i, N int32
	var O, p, P, Q, q, r, s, t, u, v, w, R, S, T, U, V int32
	var b, x, W, y, X, Y, Z, g, z, A, B, j, C, e, D, k int32
	var aa int32
	h = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	m.StepsLeft = c - 1
	Fn4267(m, h)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto g
	}
	f = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch H - 4 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	o = 1
	m.StepsLeft = c - 1
	J = Fn9646(m, f, d+4, d, o)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto c
	}
	q = f
	r = o
	s = 28
j:
	t = 9
	u = s
	v = q
	w = r
k:
	m.StepsLeft = c - 1
	Fn9615(m, t, w, 0, u, v)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	m.G0 = d + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	U = Fn4776(m, d+12, S, T)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto l
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = int32(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	if 34 < uint32((x-2)&255) {
		e = -1
		goto b
	}
	if uint32(b) <= 55295 {
		goto m
	}
	if uint32(b) <= 65535 {
		goto n
	}
	if 1114111 < uint32(b) {
		g = 4876
		goto f
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[18]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+Y<<1)+uint32(_consts[19]))))
	g = b&31 + Z<<2
f:
	z = 1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g<<(uint(z)%32))+uint32(_consts[19]))))
	B = int32(uint32(A)>>6) - z
	if 704 <= uint32(A) {
		goto o
	}
	j = B
p:
	if j&128 == 0 {
		e = B
		goto b
	}
	if uint32(b-97) <= 25 {
		goto q
	}
	if uint32(b-65) <= 25 {
		goto r
	}
	if uint32(b-65345) <= 25 {
		goto s
	}
	if uint32(b-65313) < 26 {
		goto t
	}
	C = j
u:
	e = C
b:
	D = base.I32_extend8_s(e)
	if x <= D {
		goto v
	}
	k = D
w:
	if k < 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto d
g:
	n = 1
	m.StepsLeft = c - 1
	Fn9614(m, n, 2)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = n
	u = 0
	v = h
	w = h
	goto k
c:
	if l == 1 {
		goto e
	}
	i = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 4 {
		goto y
	}
	p = 2
	m.StepsLeft = c - 1
	P = Fn9639(m, i, d+8, p)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
	q = i
	r = p
	s = 0
	goto j
i:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	goto c
y:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
m:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[19]))))
	g = b&31 + W<<2
	goto f
n:
	if uint32(b) < 56320 {
		goto z
	}
	y = 0
A:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+y)+uint32(_consts[19]))))
	g = b&31 + X<<2
	goto f
z:
	y = 640
	goto A
o:
	j = -1
	goto p
q:
	e = b - 87
	goto b
r:
	e = b - 55
	goto b
s:
	e = b - 55
	goto b
t:
	C = b - 23
	goto u
v:
	k = -1
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[15])) = 1
	m.StepsLeft = c - 1
	Fn4269(m, 0, 8455537)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
}
func Fn5054(m *base.Module, l0 int32) int32 {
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
	c = Fn4888(m, r)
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
	h = Fn4906(m, u, v+1)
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
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[20])))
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
func Fn5179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, j, y, k, l, n, o, f, g, d, p, q, h, z, i, A int32
	var r, c, s, t, u, v, w, x int32
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	k = 1
	l = e
	n = j - k
	o = k
e:
	f = o
	g = l
	d = n
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = i
	c = A<<8 + d
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto i
	}
	if c&-2048 != 55296 {
		x = c
		goto b
	}
	v = 56320
	if c&v != v {
		goto j
	}
k:
	m.StepsLeft = b
	return 2097151
d:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = y
	n = e
	o = 0
	goto e
l:
	f = 1
	d = q
	goto a
m:
	f = 0
	g = w
	goto a
b:
	m.StepsLeft = b
	return x
c:
	x = 3145727
	goto b
f:
	p = g + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(p) < uint32(l3) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q + 1
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = h
	c = z | d<<8
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(w) < uint32(l3) {
		goto m
	}
	goto c
i:
	t = c - 56320
	if !(uint32(t) <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = r
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d + 1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	u = s<<10 + t - 56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	m.StepsLeft = b
	return u
}
func Fn5499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, f, s, g, t, u int32
	var v, w, x, y, h, z, A, B, C, D, E, F, G, H, I, J int32
	var e int32
	_, _, _ = s, H, J
	i = m.G0
	c = i - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if j&1 != 0 {
		goto i
	}
	switch d - 2 {
	case 0:
		goto j
	case 1:
		goto a
	case 2:
		goto d
	case 3:
		goto k
	default:
	}
	switch d - 24 {
	case 0, 3:
		goto d
	case 1, 2:
		goto a
	default:
	}
	switch d - 97 {
	case 0:
		goto f
	case 1, 2, 3:
		goto a
	case 4:
		goto l
	default:
	}
	switch d - 138 {
	case 0:
		goto d
	case 1:
		goto f
	default:
	}
	if base.B2i32(d == 115)|base.B2i32(d == 124) != 0 {
		goto d
	}
	if d != 173 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	l = Fn5500(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = l
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
c:
	e = 1
	goto e
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	J = Fn4882(m, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3752
	goto c
a:
	m.StepsLeft = b - 1
	Fn5449(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	H = Fn4882(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3752
	e = 0
	goto e
i:
	if d == 139 {
		goto m
	}
	if d == 32 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5449(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return 0
j:
	f = 48
	base.MemoryFill(m, c, int32(0), f)
	base.MemoryCopy(m, c, l1, f)
	m.StepsLeft = b - 1
	s = Fn5334(m, l1)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g == t {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u == g {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x == y {
		goto h
	}
	m.StepsLeft = b - 1
	h = Fn5458(m, l0, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = h
	if h == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if A == 0 {
		goto o
	}
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+144)) = 3
	e = 1
	goto e
f:
	m.StepsLeft = b - 1
	Fn5449(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto c
l:
	m.StepsLeft = b - 1
	p = Fn5490(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = p
	goto e
k:
	m.StepsLeft = b - 1
	Fn5449(m, l0, l1, 16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto c
n:
	base.MemoryFill(m, c, int32(0), int32(48))
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if D == E {
		goto c
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto p
}
func Fn5602(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9632(m, f, o)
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
	Fn9615(m, x, w, 0, v, u)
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
	y = Fn5566(m, e, 3)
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
	A = Fn5603(m, z, g+16, R, y)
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
	Fn9614(m, 2, 3)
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
	J = Fn9639(m, h, d+12, q)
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
	t = Fn9632(m, i, s)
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
	Fn9622(m, 2, 8479069, 0)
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
func Fn5611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	U = Fn5582(m, l0, e, n-(h+e), l5)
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
func Fn5635(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var k, r, d, l, n, o, f, e, p, g, j, s, t, u, q, h int32
	var i, v, w, x, a int32
	if l1 == 22933904 {
		goto c
	}
	v = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	m.StepsLeft = b - 1
	w = Fn5614(m, l0+16, v, l1)
	c = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	a = w
a:
	m.StepsLeft = b
	return a
c:
	k = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if k&512 != 0 {
		a = 1
		goto a
	}
	r = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	d = l0 + 16
	l = r
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto f
	}
	if k&64 != 0 {
		a = 1
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = k | 512
	m.StepsLeft = b
	return 1
f:
	n = l - 1
	o = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	f = base.I32_extend8_s(o)
	if 0 <= f {
		h = d
		i = n
		goto b
	}
	e = 0
	if uint32((f+11)&255) < 203 {
		a = e
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(c, uint32(o&63)+uint32(_consts[21]))))
	if uint32(n) < uint32(p) {
		a = e
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if g&192 != 128 {
		a = e
		goto a
	}
	j = n - p
	switch p - 2 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if o&62 == 0 {
		a = e
		goto a
	}
	h = d + 1
	i = j
b:
	d = h + 1
	l = i
	goto e
h:
	t = int32(*(*int8)(unsafe.Add(c, uint32(d)+2)))
	if -65 < t {
		a = e
		goto a
	}
	u = int32(*(*int8)(unsafe.Add(c, uint32(d)+3)))
	if base.B2i32(g&48 == 0)&base.B2i32(f == -16)|base.B2i32(-65 < u) != 0 {
		a = e
		goto a
	}
	q = d + 3
	if f != -12 {
		h = q
		i = j
		goto b
	}
	if 143 < uint32(g) {
		a = e
		goto a
	}
	h = q
	i = j
	goto b
g:
	s = int32(*(*int8)(unsafe.Add(c, uint32(d)+2)))
	if base.B2i32(g&32 == 0)&base.B2i32(f == -32)|base.B2i32(-65 < s) != 0 {
		a = e
		goto a
	}
	if base.B2i32(f != -19)|base.B2i32(uint32(g) <= 159) != 0 {
		h = d + 2
		i = j
		goto b
	}
	a = e
	goto a
d:
	m.StepsLeft = b
	return 0
}
func Fn5675(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, g, h, l, n, o, p, q, r, s, t, u, i, e, f int32
	var v, w, x, y, z, A, B, C, D, E, j, F, G, H, I, J int32
	var K, L, N, O, P, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch d & 255 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	g = d & -256
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = g
	if 18433 <= uint32(d&65280) {
		goto f
	}
	i = g
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = i + 1024
	e = -1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>18)&63)+uint32(_consts[22]))))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, v, w)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		c = e
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>12)&63)+uint32(_consts[22]))))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, A, B)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		c = e
		goto b
	}
	j = f | l0&255
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&63)+uint32(_consts[22]))))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, F, G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I < 0 {
		c = e
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j&63)+uint32(_consts[22]))))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, K, L)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		c = e
		goto b
	}
c:
	c = 0
b:
	m.StepsLeft = b
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d + 1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = k | l0<<8&65280
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d | 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0 << 16 & 16711680
	goto c
f:
	h = -1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 13, l)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 0 {
		c = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, 10, q)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		c = h
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	i = u & -65281
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn5677(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, o, c, p, q, r, e, s, f, t int32
	var u, v, w, x, y, z, A, B, C, D, E, d int32
	g = 0
	h = l0 - 9
	if int32(1)<<(uint(h)%32)&8388627 != 0 {
		goto e
	}
	i = g
f:
	if base.B2i32(l0 == 61)|i != 0 {
		d = g
		goto a
	}
	j = l0 - 65
	if uint32(j) < 26 {
		c = j
		goto b
	}
	if uint32(l0-97) <= 25 {
		goto g
	}
	if uint32(l0-48) <= 9 {
		goto h
	}
	switch l0 - 43 {
	case 0:
		c = 62
		goto b
	default:
	case 4:
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, -1, k)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	m.StepsLeft = b
	return n >> 31
a:
	m.StepsLeft = b
	return d
e:
	i = base.B2i32(uint32(h) <= 23)
	goto f
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch p {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	e = -1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = s | c
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, int32(uint32(f)>>16)&255, t)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if v < 0 {
		d = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, int32(uint32(f)>>8)&255, x)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z < 0 {
		d = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, f&255, B)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D < 0 {
		d = e
		goto a
	}
d:
	d = 0
	goto a
g:
	c = l0 - 71
	goto b
h:
	c = l0 + 4
	goto b
i:
	c = 63
	goto b
c:
	m.StepsLeft = b
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = r | c<<6
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = q | c<<12
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c << 18
	goto d
}
func Fn5704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var n, o, D, p, f, b, c, g, d, h, E, q, r, F, G, s int32
	var t, u, v, w, i, x, y, z, A, B, j, C, k, l int32
	n = l2 + l3<<2
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = o + D
	f = p - 1
	b = o
	c = l2
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if base.B2i32(uint32(n) <= uint32(c))|base.B2i32(uint32(f) <= uint32(b)) == 0 {
		goto d
	}
	if base.B2i32(b != f)|base.B2i32(uint32(n) <= uint32(c)) == 0 {
		goto e
	}
	B = c
	j = b
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f - j + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = e
	return (B - l2) >> 2
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	b = k
	c = c + 4
	goto c
b:
	k = g
	l = C
	goto a
d:
	g = b + 1
	d = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = d & 255
	if 0 <= d {
		C = h
		goto b
	}
	if uint32((d+95)&255) <= 62 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	q = b + 2
	r = 1
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(r)%32))+uint32(_consts[23]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(h<<(uint(r)%32))+uint32(_consts[24]))))
	s = F + G
	if uint32(s) <= 7807 {
		goto h
	}
	if d&-33 == -128 {
		goto i
	}
	v = q
j:
	if 4294967279 < uint32(d) {
		goto k
	}
	w = v
l:
	k = w
	l = -1
	goto a
g:
	C = h + 65216
	goto b
h:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[25]))))
	if t != 0 {
		goto m
	}
	u = -1
n:
	k = q
	l = u
	goto a
m:
	u = t
	goto n
i:
	v = g
	goto j
k:
	w = g
	goto l
e:
	i = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	x = 255
	y = i & x
	if 63 <= uint32((i+95)&x) {
		goto o
	}
	z = y + 65216
p:
	if i < 0 {
		goto q
	}
	A = y
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	B = c + 4
	j = p
	goto f
o:
	z = -1
	goto p
q:
	A = z
	goto r
}
func Fn5780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, e, l, n, v, w, d, x, y, f, o, z, h, p, A, B int32
	var C, D, E, F, G, H, g, i, q, r, s, t, j, k, I, J int32
	var K, L, N, O, P, Q, R, c int32
	u = m.G0
	e = u - 256
	m.G0 = e
	l = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if uint32(l0) <= 127 {
		goto e
	}
	d = -1
	m.StepsLeft = a - 1
	x = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 38, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		c = d
		goto b
	}
	f = 22924624
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)))
	if o == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(f+4)))
	if l0 != z {
		f = f + 8
		goto f
	}
	h = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	if p == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	B = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, p, A)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 <= C {
		h = h + 1
		goto h
	}
	c = d
b:
	m.G0 = e + 256
	m.StepsLeft = a
	return c
d:
	c = 0
	goto b
e:
	m.StepsLeft = a - 1
	v = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
	c = -1
	goto b
a:
	m.StepsLeft = a
	return 0
c:
	O = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	P = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, 59, O)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 0 {
		c = d
		goto b
	}
	goto d
g:
	E = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	F = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, 35, E)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+252)) = 0
	g = l0
	i = e + 256
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 10
	r = base.I32_div_u_s(g, q)
	s = int32(*(*int8)(unsafe.Add(b, uint32(g-r*q)+uint32(_consts[26]))))
	*(*int32)(unsafe.Add(b, uint32(i-8))) = s
	t = i - 4
	if 9 < uint32(g) {
		g = r
		i = t
		goto i
	}
	j = t
	k = s
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, k, I)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 0 {
		c = d
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(j)))
	j = j + 4
	k = N
	goto j
}
func Fn5838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, e, f, h, k, d, l, u, g, i, v int32
	var n, w, x, y, z, A, B, C, D, o, j, E, F int32
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	s = Fn5594(m, l2, c+12, c+8, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	e = l0
	f = l1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = F
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	h = f - 1
	k = e + 4
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d&-8 == 40 {
		goto f
	}
	if 160 <= uint32(d) {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(d)
	j = o + 1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	e = k
	f = h
	goto c
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(u)
	j = l + 1
	goto d
g:
	g = 0
	i = 22933152
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 96 {
		goto i
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if v != d {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = g - 96
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(w)
	j = n + 1
	goto d
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y
	m.StepsLeft = b - 1
	Fn5881(m, d, 3992, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	m.StepsLeft = b - 1
	C = Fn5594(m, l2, c+12, c+8, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = k
		f = h
		goto c
	}
	goto b
j:
	g = g + 1
	i = i + 2
	goto h
}
func Fn5872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = 22940180
		goto d
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(5 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&44 == 0) != 0 {
		goto e
	}
	k = 22940180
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
	c = Fn9555(m)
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
	q = 4048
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
	if base.B2i32(e == 22940304)|base.B2i32(e == 22940180) != 0 {
		i = 22940276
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
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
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
func Fn6100(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, I, J, K, L, t, u, j, k, N, O, v, e, P, w int32
	var l, x, y, n, f, o, g, p, z, Q, R, q, A, B, C, r int32
	var s, S, T, U, D, c, V, W, X, h, i, Y, E, Z, aa, ab int32
	var F, ac, ad, G, ae int32
	H = m.G0
	d = H - 16
	m.G0 = d
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 15
	m.StepsLeft = b - 1
	K = Fn9652(m, J, 8824740, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == -1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[29]))
	if t != 0 {
		goto f
	}
	u = 75658296
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	if j == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != 0 {
		goto i
	}
j:
	u = j + 32
	goto g
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	if e == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(w) < 7 {
		goto c
	}
	l = e + 16
	x = 8998728
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != 0 {
		goto l
	}
	C = x
m:
	r = C
	s = 0
e:
	m.StepsLeft = b - 1
	S = Fn26169(m, s)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	m.StepsLeft = b - 1
	U = Fn26169(m, T)
	a = m.M
	b = m.StepsLeft
	if S-U != 0 {
		goto c
	}
	D = 0
	m.StepsLeft = b - 1
	c = Fn6219(m, l, w, D, 2, D)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if W == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad&64 != 0 {
		goto o
	}
	G = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	goto a
f:
	v = t
q:
	e = v
	goto d
r:
	O = *(*int32)(unsafe.Add(a, uint32(k)+104))
	v = O
	goto q
h:
	e = 0
	goto d
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if N != 1 {
		goto r
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	P = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ae = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	goto a
l:
	n = e + 17
	f = x
	o = 6
	g = y
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = 0
	if base.B2i32(p == z)|base.B2i32(o == z) != 0 {
		r = f
		s = g
		goto e
	}
	if g != p {
		goto t
	}
u:
	q = 1
	A = f + q
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B != 0 {
		n = n + q
		f = A
		o = o - q
		g = B
		goto s
	}
	C = A
	goto m
t:
	m.StepsLeft = b - 1
	Q = Fn26169(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn26169(m, p)
	a = m.M
	b = m.StepsLeft
	if Q != R {
		r = f
		s = g
		goto e
	}
	goto u
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = X + 7
	m.StepsLeft = b - 1
	i = Fn9575(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	E = i + 16
	if h != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(h+E))) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
v:
	base.MemoryCopy(m, E, l, h)
	goto w
o:
	G = 6
	goto p
}
func Fn6160(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, r, s, t, h, u, v, i, w, x, j, y, z, k, l int32
	var A, B, C, n, D, E, F, o, f, e, G, H, I, J, K, g int32
	var L, p, N, O, P, q, Q, R int32
	_, _, _ = y, E, J
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d + -4
	m.StepsLeft = b - 1
	s = Fn9652(m, r, 9054336, d+-32)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	i = h - v
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+60))
	l = k + 16
	m.StepsLeft = b - 1
	A = Fn26296(m, l, 8998801)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		o = k
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn9100(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if B == 0 {
		o = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	D = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	E = Fn10180(m, D, 0, 8502443, d+-48)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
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
	x = *(*int32)(unsafe.Add(a, _consts[31]))
	j = 0
	m.StepsLeft = b - 1
	y = Fn10180(m, x, j, 8465444, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	f = 0
	m.StepsLeft = b - 1
	e = Fn9469(m, o+16, 8825884, f, f, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
	p = g
g:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e)+64)))
	O = N | 16
	*(*uint16)(unsafe.Add(a, uint32(e)+64)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 265
	P = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	q = d + -24
	m.StepsLeft = b - 1
	Fn6157(m, i, p, 0, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12037(m, q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	I = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	J = Fn10180(m, I, 0, 8678951, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	p = L
	goto g
}
func Fn6333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, x, f, g, y, c, o, p, q, r, i, z, A, B, h, C int32
	var s, j, D, k, l, t, u, n, E, F, G, v, H, w, I, J int32
	var K, d int32
	var L, N, O int64
	e = 0
	x = m.G0
	f = x - 16
	m.G0 = f
	L = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = L
	g = l2 - l1
	y = m.G0
	c = y - 32
	m.G0 = c
	o = f + 8
	p = *(*int32)(unsafe.Add(b, uint32(o)+4))
	q = *(*int32)(unsafe.Add(b, uint32(o)))
	r = e
	i = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, c+16, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, _consts[5]))
	if B != 0 {
		d = e
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(c)+16))
	h = int32(int64(base.I32_wrap_i64(N)<<(uint(i<<3)%32)) | int64(r))
	C = *(*int32)(unsafe.Add(b, uint32(c)+24))
	s = C + i
	if uint32(s) < 4 {
		r = h
		i = s
		goto c
	}
	if g == -1 {
		goto d
	}
	j = g + 1
	if j&g == 0 {
		goto e
	}
	D = base.I32_rem_u_s(int32(-1), j)
	k = h
	l = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(-2-D) < uint32(k) {
		goto g
	}
	I = base.I32_rem_u_s(k, j)
	d = I
a:
	m.G0 = c + 32
	m.G0 = f + 16
	m.StepsLeft = a
	return l1 + d
b:
	m.StepsLeft = a
	return 0
d:
	d = h
	goto a
e:
	d = h & g
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = 50
	J = *(*int32)(unsafe.Add(b, _consts[33]))
	m.StepsLeft = a - 1
	Fn12112(m, J, 8475102, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	d = e
	goto a
g:
	if l == 50 {
		goto h
	}
	t = 0
	u = t
	n = t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, c+16, p)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, _consts[5]))
	if G != 0 {
		d = e
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(c)+16))
	v = int32(int64(base.I32_wrap_i64(O)<<(uint(n<<3)%32)) | int64(u))
	H = *(*int32)(unsafe.Add(b, uint32(c)+24))
	w = H + n
	if uint32(w) < 4 {
		u = v
		n = w
		goto i
	}
	k = v
	l = l + 1
	goto f
}
func Fn6387(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, f, q, i, r, s, j, t, u, v, c, w, x, g, y int32
	var z, h, A, B, C, D, k, E, e, F, l, G, d, H, I, J int32
	var K, L, N, n, O int32
	_ = K
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if q == 0 {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f-24))))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f-32)))
	c = v + 48
	if c == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if w != 2 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if x == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if g&1 != 0 {
		goto g
	}
	h = g
h:
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	C = *(*int32)(unsafe.Add(a, uint32(c)+68))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = 28
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = C + (D*k + E<<17>>31&k) + 16
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if F != 183 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l&6 == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = G + l&-8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	K = Fn11472(m, I, J, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if N == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
d:
	e = e + 28
	goto i
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 24013224
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn12112(m, j, 8466022, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = b
	return
j:
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	s = *(*int32)(unsafe.Add(a, _consts[34]))
	if r == s {
		goto c
	}
	goto k
g:
	y = *(*int32)(unsafe.Add(a, _consts[35]))
	z = *(*int32)(unsafe.Add(a, uint32(y+g)))
	h = z
	goto h
}
func Fn6663(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn9652(m, C, 8870543, c+32)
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
	K = *(*int32)(unsafe.Add(a, _consts[35]))
	s = *(*int32)(unsafe.Add(a, uint32(K+r)))
	if s != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	L = Fn9654(m, d)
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
	T = Fn26274(m, h+16, e+16, x)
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
	Fn6664(m, d, af, A, l1)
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
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	if p != 0 {
		goto q
	}
r:
	q = 0
	m.StepsLeft = b - 1
	Fn12112(m, q, 8466022, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
q:
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[34]))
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
	O = Fn11997(m, e)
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
	W = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	X = Fn10180(m, W, 0, 8428363, c)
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
	ac = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ad = Fn10180(m, ac, 0, 8695320, c+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6711(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, s, t, u, j, v, k, w, x, y, z, i, A, l, c int32
	var e, B, C, D, h, E, F, f, G, n, o, p, q, H, I, J int32
	var g int32
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	s = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if s != 10 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if u != 7 {
		goto c
	}
	j = d + 4
	m.StepsLeft = b - 1
	Fn6712(m, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 8
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	Fn8423(m, d+k, w+k, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn8432(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(i+A)+16)) = uint8(l)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c == l {
		g = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(B) <= uint32(e) {
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn9580(m, c, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F & -513
	g = h
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
c:
	J = *(*int32)(unsafe.Add(a, _consts[30]))
	g = J
	goto b
a:
	m.StepsLeft = b
	return 0
e:
	g = c
	goto b
d:
	m.StepsLeft = b - 1
	f = Fn9575(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(n) {
		goto f
	}
	o = n
g:
	p = o + 1
	if p != 0 {
		goto h
	}
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 != 0 {
		g = f
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I - 1
	g = f
	goto b
f:
	o = e
	goto g
h:
	q = 16
	base.MemoryCopy(m, f+q, c+q, p)
	goto i
}
func Fn6716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, g, f, q, e, d, r, h, s, t, i, j, u, v int32
	var w, x, y, z, A, k, B, C, D, E, l, F, G, H, I, J int32
	var K, L, n int32
	_ = x
	o = m.G0
	c = o - 32
	m.G0 = c
	m.StepsLeft = a - 1
	Fn6714(m, c+28)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l0
	g = l0 + l1
	f = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) <= uint32(f) {
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	e = q & 127
	if uint32(g) <= uint32(f+e) {
		goto f
	}
	m.StepsLeft = a - 1
	d = Fn9575(m, e&120+24)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	h = d + 16
	if e != 0 {
		goto g
	}
h:
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(e+h))) = uint8(s)
	t = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = t + e + 1
	i = c + 28
	m.StepsLeft = a - 1
	j = Fn8408(m, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn8409(m, j, c+24, g, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)))
	l = E - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn9527(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn6717(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	H = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn8402(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = -1
j:
	m.G0 = c + 32
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn6717(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn8402(m, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 0
	goto j
g:
	base.MemoryCopy(m, h, f+1, e)
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	m.StepsLeft = a - 1
	x = Fn6707(m, d, c+8)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if z&64 != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(d)))
	k = A - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9527(m, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	C = *(*int32)(unsafe.Add(b, uint32(c)+24))
	f = C
	goto d
}
func Fn6964(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, d, h, p, i, q, r, s, t, u, f, j, v int32
	var w, x, y, z, A, B, C, D, E, F, k, G, e, H, I, g int32
	var J, K, L int32
	_, _, _, _ = r, x, E, K
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	h = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	i = d - 32
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = q & 16842751
	m.StepsLeft = b - 1
	r = Fn11486(m, h, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if t&1 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d-52)))
	f = *(*int32)(unsafe.Add(a, uint32(d-56)))
	j = *(*int32)(unsafe.Add(a, uint32(d-48)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if j&65280 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	x = Fn11486(m, w, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn11751(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn11529(m, z, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	E = Fn11486(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d-4)))
	G = *(*int32)(unsafe.Add(a, _consts[38]))
	if k == G {
		g = 1
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if H&64 != 0 {
		g = 6
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
	g = 262
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	K = Fn11486(m, J, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
}
func Fn7003(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, k, e, r, h, s, f, t, u, l, c, v, d, w, n, x int32
	var y, z, i, A, B, g, C, o, D, E, F, G, j, p, H, I int32
	var J, K, L int32
	_ = K
	q = m.G0
	k = 16
	e = q - k
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = l1 + k
	s = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	f = Fn9467(m, h, 8, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	if f != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l) < 2 {
		goto c
	}
	c = l - 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
	if v != 47 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn9575(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	n = d + 16
	if c != 0 {
		goto i
	}
j:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(x)
	i = d
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	if A != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if B == 0 {
		goto e
	}
	g = l0 - -64
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn7005(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if r&4096 == 0 {
		goto b
	}
	o = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if D != 46 {
		j = o
		goto f
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if E == 0 {
		goto l
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if F != 46 {
		j = o
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	j = base.B2i32(G == 0)
f:
	p = j
m:
	if p != 0 {
		goto k
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	u = *(*int32)(unsafe.Add(a, uint32(f)+84))
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = u | 128
	goto h
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if y&64 != 0 {
		i = l1
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	i = l1
	goto d
i:
	base.MemoryCopy(m, n, h, c)
	goto j
e:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	J = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	K = Fn10180(m, J, 0, 9048696, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
l:
	p = 1
	goto m
}
func Fn7138(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn9652(m, v, 8389959, c)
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
	D = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	Fn9625(m, D, 1, 8729388, 0)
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
	Fn7122(m, z, A)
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
	Fn12037(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	Fn9625(m, N, 1, 8459059, 0)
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
	Fn12037(m, c+16)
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
func Fn7152(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn9652(m, y, 8389821, c)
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
	B = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	Fn9625(m, B, 1, 8729388, 0)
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
	d = Fn9550(m)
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
	Fn7122(m, n, D)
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
func Fn7419(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var as, d, g, at, au, av, e, aw, ax, ay, az, c, ad, q, aA, C int32
	var r, aB, aC, D, s, aD, aE, t, f, E, ae, h, i, F, aF, af int32
	var u, G, aG, aH, v, H, aI, aJ, j, I, J, ag, aK, aL, K, L int32
	var ah, aM, aN, N, aO, ai, aP, o, p, aj, aQ, O, P, ak, aR, aS int32
	var Q, R, al, aT, aU, S, aV, am, aW, an, w, aX, T, x, aY, aZ int32
	var U, y, a0, a1, z, k, l, V, a2, ao, A, W, a3, a4, B, X int32
	var a5, a6, n, Y, Z, ap, a7, a8, aa, ab, aq, a9, ba, ac, bb, ar int32
	var bc int32
	_ = ay
	as = m.G0
	d = as - 32
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = d + 28
	m.StepsLeft = a - 1
	au = Fn9652(m, at, 8638088, d+16)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	if au == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if 0 <= e {
		goto r
	}
s:
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	ax = *(*int32)(unsafe.Add(b, _consts[42]))
	m.StepsLeft = a - 1
	ay = Fn10180(m, ax, 0, 8729371, d)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto f
	}
a:
	m.G0 = d + 32
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a
	return
t:
	c = g + -64
	if e == 0 {
		goto u
	}
	f = g - 20
	E = *(*int32)(unsafe.Add(b, uint32(f)))
	if E < e {
		goto v
	}
	if uint32(E) <= uint32(e) {
		goto a
	}
	o = g - 16
	if uint32(E-e) <= uint32(e) {
		goto g
	}
	an = 0
	w = *(*int32)(unsafe.Add(b, uint32(c)+20))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if aX&4 != 0 {
		goto w
	}
	U = 8
	y = an
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == w {
		z = w
		goto b
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(a0+U))))
	if a1 != 0 {
		goto y
	}
	U = U + 24
	y = y + 1
	goto x
r:
	aw = *(*int32)(unsafe.Add(b, uint32(g-40)))
	if uint32(e) < uint32(aw) {
		goto t
	}
	goto s
u:
	ad = 0
	q = *(*int32)(unsafe.Add(b, uint32(c)+20))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if aA&4 != 0 {
		goto z
	}
	D = 8
	s = ad
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s == q {
		t = q
		goto c
	}
	aD = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(aD+D))))
	if aE != 0 {
		goto B
	}
	D = D + 24
	s = s + 1
	goto A
C:
	*(*int32)(unsafe.Add(b, uint32(g-20))) = 0
	goto a
c:
	*(*int32)(unsafe.Add(b, uint32(g-16))) = t
	goto C
z:
	C = 8
	r = ad
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == q {
		t = q
		goto c
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(aB+C))))
	if aC == 0 {
		C = C + 16
		r = r + 1
		goto D
	}
	t = r
	goto c
B:
	t = s
	goto c
v:
	ae = g - 16
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+20))
	i = *(*int32)(unsafe.Add(b, uint32(ae)))
	if uint32(i) < uint32(h) {
		goto F
	}
	F = i
G:
	aF = *(*int32)(unsafe.Add(b, uint32(c)+8))
	af = aF & 4
	if af != 0 {
		goto H
	}
	v = i
	H = i*24 + 8
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == F {
		goto d
	}
	aI = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aI+H))))
	if aJ != 0 {
		j = v
		goto h
	}
	v = v + 1
	H = H + 24
	goto I
i:
	aO = *(*int32)(unsafe.Add(b, uint32(f)))
	ai = aO + 1
	*(*int32)(unsafe.Add(b, uint32(f))) = ai
	aP = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if ai < aP {
		goto E
	}
	goto a
F:
	F = h
	goto G
d:
	goto i
h:
	if uint32(h) <= uint32(j) {
		goto d
	}
	if af != 0 {
		goto J
	}
	K = j
	L = j*24 + 32
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K == h-1 {
		goto j
	}
	ah = K + 1
	aM = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(aM+L))))
	if aN == 0 {
		K = ah
		L = L + 24
		goto K
	}
	N = ah
k:
	*(*int32)(unsafe.Add(b, uint32(ae))) = N
	goto i
H:
	u = i
	G = i<<4 | 8
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == F {
		goto d
	}
	aG = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(aG+G))))
	if aH != 0 {
		j = u
		goto h
	}
	u = u + 1
	G = G + 16
	goto L
j:
	N = h
	goto k
J:
	I = j
	J = j<<4 + 24
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I == h-1 {
		goto j
	}
	ag = I + 1
	aK = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(aK+J))))
	if aL == 0 {
		I = ag
		J = J + 16
		goto M
	}
	N = ag
	goto k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	aj = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if uint32(p) < uint32(aj) {
		goto N
	}
O:
	aV = *(*int32)(unsafe.Add(b, uint32(f)))
	am = aV - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = am
	aW = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if aW < am {
		goto g
	}
	goto a
N:
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if aQ&4 != 0 {
		goto P
	}
	Q = p
	R = p*24 - 16
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q == 0 {
		goto l
	}
	al = Q - 1
	aT = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(aT+R))))
	if aU == 0 {
		Q = al
		R = R - 24
		goto Q
	}
	S = al
m:
	*(*int32)(unsafe.Add(b, uint32(o))) = S
	goto O
l:
	S = aj
	goto m
P:
	O = p
	P = p<<4 - 8
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O == 0 {
		goto l
	}
	ak = O - 1
	aR = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(aR+P))))
	if aS == 0 {
		O = ak
		P = P - 16
		goto R
	}
	S = ak
	goto m
S:
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	l = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(l) < uint32(k) {
		goto U
	}
	V = l
V:
	a2 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ao = a2 & 4
	if ao != 0 {
		goto W
	}
	B = l
	X = l*24 + 8
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == V {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(a5+X))))
	if a6 != 0 {
		n = B
		goto n
	}
	B = B + 1
	X = X + 24
	goto X
b:
	*(*int32)(unsafe.Add(b, uint32(o))) = z
	goto S
w:
	T = 8
	x = an
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == w {
		z = w
		goto b
	}
	aY = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(aY+T))))
	if aZ == 0 {
		T = T + 16
		x = x + 1
		goto Y
	}
	z = x
	goto b
y:
	z = y
	goto b
o:
	bb = *(*int32)(unsafe.Add(b, uint32(f)))
	ar = bb + 1
	*(*int32)(unsafe.Add(b, uint32(f))) = ar
	bc = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if ar < bc {
		goto T
	}
	goto a
U:
	V = k
	goto V
e:
	goto o
n:
	if uint32(k) <= uint32(n) {
		goto e
	}
	if ao != 0 {
		goto Z
	}
	aa = n
	ab = n*24 + 32
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aa == k-1 {
		goto p
	}
	aq = aa + 1
	a9 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(a9+ab))))
	if ba == 0 {
		aa = aq
		ab = ab + 24
		goto aa
	}
	ac = aq
q:
	*(*int32)(unsafe.Add(b, uint32(o))) = ac
	goto o
W:
	A = l
	W = l<<4 | 8
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == V {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(a3+W))))
	if a4 != 0 {
		n = A
		goto n
	}
	A = A + 1
	W = W + 16
	goto ab
p:
	ac = k
	goto q
Z:
	Y = n
	Z = n<<4 + 24
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y == k-1 {
		goto p
	}
	ap = Y + 1
	a7 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(a7+Z))))
	if a8 == 0 {
		Y = ap
		Z = Z + 16
		goto ac
	}
	ac = ap
	goto q
}
func Fn7447(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, c, K, f, L, p, q, r, s, N, t, O, P, u, j int32
	var Q, d, e, v, R, k, w, x, S, y, T, z, A, g, h, B int32
	var l, C, D, U, E, i, F, V, n, W, X, Y, o, Z, aa, ab int32
	var G, ac, ad, H, ae, af, ag, ah, ai, aj int32
	var ak, al int64
	_ = ah
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn9575(m, (I-int32(uint32(J^-1)>>30)&1)<<4+112)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(64))
	f = c - -64
	m.StepsLeft = b - 1
	Fn11811(m, f, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == p {
		goto c
	}
	r = f + 32
	s = q << 4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if N&2 == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if t == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[35]))
	P = *(*int32)(unsafe.Add(a, uint32(O+t)))
	u = P
h:
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Q != 1 {
		goto i
	}
	g = j
	h = r
	B = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(h))) = al
	l = 16
	C = B - l
	if C != 0 {
		g = g + l
		h = h + l
		B = C
		goto j
	}
c:
	D = 0
	m.StepsLeft = b - 1
	Fn11437(m, c, D, 5262, D)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[43]))
	i = l0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto b
	}
	if i != E {
		goto l
	}
	if l0 == E {
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn11434(m, l0+44, 8650911, 7)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto m
	}
	n = 0
n:
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = *(*int32)(unsafe.Add(a, _consts[43]))
	if W == X {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
p:
	af = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = af | 3
q:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ag | 4
b:
	if l1 != 0 {
		goto r
	}
e:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
d:
	u = l0 + 32
	goto h
i:
	d = j
	e = r
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	R = *(*int32)(unsafe.Add(a, uint32(d+v)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(d+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = x
	*(*int32)(unsafe.Add(a, uint32(e+v))) = R
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if x&65280 != 0 {
		goto t
	}
u:
	y = 12
	T = *(*int32)(unsafe.Add(a, uint32(d+y)))
	*(*int32)(unsafe.Add(a, uint32(e+y))) = T
	z = 16
	A = d + z
	if A != j+s {
		d = A
		e = e + z
		goto s
	}
	goto c
t:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
	goto u
l:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i = aj
	goto k
m:
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	n = V
	goto n
o:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if Y != 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if o == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if Z == 0 {
		goto v
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ab | 1
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if G == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ac == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ad | 2
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if H == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ae != 0 {
		goto q
	}
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aa == 0 {
		goto f
	}
	goto w
r:
	m.StepsLeft = b - 1
	ah = Fn7406(m, c, l1+-64)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7662(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, z, e, q, r, A, s, f, B, C, t, u, D, g, E, v int32
	var h, F, c, i, G, H, I, J, K, w, L, N, O, P, Q, x int32
	var R, d, j, S, T, U, V, W, y, X, Y, Z, aa, ab, ac, ad int32
	var k, l, n, o, ae int32
	_, _ = aa, ac
	p = 0
	z = m.G0
	e = z - 32
	m.G0 = e
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, _consts[44]))
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if B == 6 {
		goto g
	}
	t = 1
	m.StepsLeft = a - 1
	u = Fn9632(m, f, t)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if u != 0 {
		g = u
		goto d
	}
	k = 4
	l = 9
	n = f
	o = t
e:
	m.StepsLeft = a - 1
	Fn9615(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	m.StepsLeft = a
	return
f:
	r = 1
	m.StepsLeft = a - 1
	Fn9614(m, r, 2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		k = 0
		l = r
		n = p
		o = p
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	if q == 1 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch E - 2 {
	case 0:
		goto c
	case 1:
		goto h
	default:
	}
	v = l0 - -64
	m.StepsLeft = a - 1
	h = Fn9636(m, v, 2)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	switch h {
	case 0:
		goto c
	default:
	case 2:
		k = h
		l = 9
		n = v
		o = h
		goto e
	}
h:
	m.StepsLeft = a - 1
	P = Fn9180(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, _consts[44])) = 1
	d = e + 12
	j = 17
	m.StepsLeft = a - 1
	S = Fn11618(m, 8447693, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = S
	m.StepsLeft = a - 1
	T = Fn11618(m, 8452611, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = T
	m.StepsLeft = a - 1
	U = Fn11618(m, 8630189, 14)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = U
	m.StepsLeft = a - 1
	V = Fn11618(m, 8755741, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = V
	m.StepsLeft = a - 1
	W = Fn11618(m, 8660851, 16)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = W
	m.StepsLeft = a - 1
	y = Fn12117(m, 8747162)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11687(m, g, d, y)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9527(m, y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[44])) = s
	m.StepsLeft = a - 1
	aa = Fn9179(m, l1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn9178(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
g:
	C = *(*int32)(unsafe.Add(b, uint32(f)))
	g = C
	goto d
c:
	*(*int32)(unsafe.Add(b, _consts[44])) = 1
	c = e + 12
	i = 17
	m.StepsLeft = a - 1
	G = Fn11618(m, 8447693, i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = G
	m.StepsLeft = a - 1
	H = Fn11618(m, 8452611, i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = H
	m.StepsLeft = a - 1
	I = Fn11618(m, 8630189, 14)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = I
	m.StepsLeft = a - 1
	J = Fn11618(m, 8755741, i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = J
	m.StepsLeft = a - 1
	K = Fn11618(m, 8660851, 16)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = K
	m.StepsLeft = a - 1
	w = Fn12117(m, 8747162)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11687(m, g, c, w)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9527(m, w)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[44])) = s
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
i:
	x = 0
	m.StepsLeft = a - 1
	Fn12112(m, x, 8554841, x)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7664(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, x, i, y, f, z, A, j, k, B, l, n, o, p, C int32
	var q, D, r, E, s, F, t, c, u, d, G, H, I, J, e, K int32
	var v, L, w int32
	g = 0
	h = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != h {
		goto d
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	k = Fn9632(m, f, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		q = k
		goto b
	}
	l = 9
	n = f
	o = j
	p = 4
f:
	m.StepsLeft = b - 1
	Fn9615(m, l, o, 0, p, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	D = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	r = Fn11436(m, D, q)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(E)+20))
	F = *(*int32)(unsafe.Add(a, _consts[30]))
	if s != 0 {
		goto h
	}
	t = F
i:
	c = t
j:
	if c == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&64 != 0 {
		w = c
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch d {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if u&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	e = Fn9575(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	v = e + 16
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d+v))) = uint8(L)
	m.StepsLeft = b
	return
d:
	i = 1
	m.StepsLeft = b - 1
	Fn9614(m, i, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		l = h
		n = g
		o = g
		p = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	q = A
	goto b
g:
	c = 0
	goto j
h:
	t = s
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[46])))
	w = I
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	G = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	m.StepsLeft = b
	return
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return
o:
	base.MemoryCopy(m, v, c+16, d)
	goto p
}
func Fn7688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = 8566450
	s = 0
	G = int32(*(*int8)(unsafe.Add(b, _consts[47])))
	m.StepsLeft = a - 1
	H = Fn26273(m, 8828135, G, 4)
	b = m.M
	a = m.StepsLeft
	if H == s {
		goto e
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[47])))
	I = base.B2i32(e == 114)
	if e == 114 {
		goto f
	}
	t = 268435456
g:
	m.StepsLeft = a - 1
	J = Fn26278(m, i, 43)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		goto h
	}
	j = t
i:
	m.StepsLeft = a - 1
	K = Fn26278(m, i, 120)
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
	v = Fn26107(m, l0, n+12, 75681456, 75681460, 1)
	b = m.M
	a = m.StepsLeft
	w = -1
	if v == w {
		goto p
	}
	N = *(*int32)(unsafe.Add(b, _consts[48]))
	m.StepsLeft = a - 1
	O = Fn26100(m, v, N, u|base.B2i32(e == 97))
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
	x = Fn26219(m, f, i)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		o = x
		goto d
	}
	m.StepsLeft = a - 1
	P = Fn26090(m, f)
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
	Fn11984(m, c+72, p, l0)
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
	U = Fn9553(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 5893
	q = U
u:
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a - 1
	Fn11437(m, q, 0, y, l2)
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
	Z = Fn9567(m, 131072)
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
	Fn11437(m, B, 8, A, l2)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn11587(m, c+72, l2, 1, 5894, c+16)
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
	Fn9527(m, d)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn11498(m, B)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11993(m, c+72)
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
	*(*int32)(unsafe.Add(b, _consts[49])) = 28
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
	*(*int32)(unsafe.Add(b, _consts[49])) = 44
	f = w
	goto q
s:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn12106(m, 32, 8668461, c)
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
	S = Fn9525(m, 44)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = 5892
	q = S
	goto u
v:
	m.StepsLeft = a - 1
	X = Fn9525(m, 131072)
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
	Fn26301(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn7767(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, c, z, k, A, l, n, B, C, e, D, E, F, G, o, p int32
	var q, r, f, d, H, s, t, I, J, g, h, i, j, K, L, u int32
	var N, O, v, P, Q, R, w, S, T, U, V, x, W int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z != 2 {
		goto f
	}
	n = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if B == 9 {
		goto g
	}
h:
	o = 1
	p = *(*int32)(unsafe.Add(b, _consts[5]))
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
	g = o
	h = q
	i = n
	j = r
c:
	m.StepsLeft = a - 1
	Fn9615(m, h, g, 0, j, i)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	if u < 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn9406(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	P = Fn9438(m, d, 10, v, v)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	U = Fn9452(m, d, T)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto o
	}
	x = 3
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = x
	m.StepsLeft = a - 1
	Fn9409(m, d)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
q:
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	u = L
	goto d
f:
	k = 2
	m.StepsLeft = a - 1
	Fn9614(m, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		l = 0
		g = l
		h = 1
		i = 0
		j = l
		goto c
	}
a:
	m.StepsLeft = a
	return
e:
	f = l0 - -64
	d = *(*int32)(unsafe.Add(b, uint32(e)+16))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if H == 4 {
		goto r
	}
	t = 2
	m.StepsLeft = a - 1
	I = Fn9639(m, f, c+12, t)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto q
	}
	g = t
	h = 9
	i = f
	j = 0
	goto c
g:
	C = *(*int32)(unsafe.Add(b, _consts[50]))
	e = *(*int32)(unsafe.Add(b, uint32(n)))
	D = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if C == D {
		goto e
	}
	E = *(*int32)(unsafe.Add(b, _consts[51]))
	F = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if E == F {
		goto e
	}
	m.StepsLeft = a - 1
	Fn9621(m, 1, 8748732, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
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
	s = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
	u = s
	goto d
m:
	m.StepsLeft = a - 1
	Fn9622(m, 2, 8995924, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	Fn9409(m, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn9114(m, w, 2, 9052578, w)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
o:
	x = 2
	goto p
}
func Fn7772(m *base.Module, l0 int32, l1 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn9615(m, g, f, 0, i, h)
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
	Fn9406(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	j = Fn9436(m, s, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9409(m, s)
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
	Fn9614(m, k, k)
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
	H = Fn9639(m, e, c+12, u)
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
	B = *(*int32)(unsafe.Add(a, _consts[50]))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[51]))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == E {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9621(m, 1, 8748732, 0)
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
	Fn9622(m, 2, 8996536, 0)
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
func Fn7965(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, r, l, s, t, u, n, e, f, d, g, v, h, w int32
	var x, i, y, z, A, B, C, D, j, k, E, F, G, o, H, I int32
	var J, K int32
	_, _, _, _ = w, C, F, H
	p = m.G0
	c = p - 192
	m.G0 = c
	if l1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8798101
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn7960(m, 2, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 192
	m.StepsLeft = a
	return
f:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if q != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l0
	o = c - -64
	m.StepsLeft = a - 1
	H = Fn9305(m, o, 128, 8528202, c+32)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8789226
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = o
	m.StepsLeft = a - 1
	Fn7960(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l0
	r = *(*int32)(unsafe.Add(b, _consts[52]))
	if r != 0 {
		goto h
	}
	l = 8947257
i:
	m.StepsLeft = a - 1
	Fn7956(m, l, c+48)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if t&4 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	e = u * 24
	f = n
	d = 1
	g = n + 20
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if v == 0 {
		j = d
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h == 0 {
		j = d
		goto d
	}
	if d == 0 {
		goto k
	}
l:
	i = h + 16
	y = *(*int32)(unsafe.Add(b, _consts[52]))
	if y == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	B = Fn26287(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	C = Fn9169(m, i, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	j = 0
d:
	k = 24
	e = e - k
	f = f + k
	d = j
	g = g + k
	goto j
h:
	l = 9059263
	goto i
a:
	m.StepsLeft = a
	return
c:
	E = *(*int32)(unsafe.Add(b, _consts[52]))
	if E != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	F = Fn9169(m, 9087377, 11)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	w = Fn9169(m, 9061599, 2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto l
m:
	z = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	Fn7969(m, i, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8033(m *base.Module, l0 int32, l1 int32) {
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
	H = Fn26287(m, i)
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
	Fn9615(m, j, l, 0, n, k)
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
	J = Fn9100(m, i)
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
	c = Fn26115(m, i, d+16, 4095)
	a = m.M
	b = m.StepsLeft
	if c == -1 {
		goto i
	}
	y = d + 16
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(y+c))) = uint8(Q)
	m.StepsLeft = b - 1
	e = Fn9575(m, c&-8+24)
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
	Fn9614(m, p, p)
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
	r = Fn9632(m, f, q)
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
	t = *(*int32)(unsafe.Add(a, _consts[49]))
	u = *(*int32)(unsafe.Add(a, _consts[53]))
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
	L = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[54]))))
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	O = Fn26171(m, L+57620024, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	m.StepsLeft = b - 1
	Fn9114(m, 0, 2, 8534218, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	v = 75681764
	*(*int32)(unsafe.Add(a, _consts[53])) = v
	w = v
	goto m
n:
	x = t
	goto o
j:
	base.MemoryCopy(m, z, y, c)
	goto k
}
func Fn8034(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn9585(m, z, e)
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
	ac = Fn9100(m, c)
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
	af = Fn26525(m, z, d+16, 1)
	b = m.M
	a = m.StepsLeft
	if af == -1 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn9527(m, c)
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
	Fn9615(m, l, k, 0, o, n)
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
	Fn9614(m, s, s)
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
	R = Fn26287(m, g+w)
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
	u = Fn9632(m, f, t)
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
	Fn9627(m, 1)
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
	Fn9527(m, c)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
o:
	F = *(*int32)(unsafe.Add(b, _consts[49]))
	G = *(*int32)(unsafe.Add(b, _consts[53]))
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
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(J<<1)+uint32(_consts[54]))))
	ah = *(*int32)(unsafe.Add(b, uint32(I)+20))
	m.StepsLeft = a - 1
	ai = Fn26171(m, ag+57620024, ah)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = ai
	m.StepsLeft = a - 1
	Fn9114(m, 0, 2, 8534218, d)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9527(m, c)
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
	H = 75681764
	*(*int32)(unsafe.Add(b, _consts[53])) = H
	I = H
	goto t
u:
	J = F
	goto v
}
func Fn8059(m *base.Module, l0 int32, l1 int32) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	s := m.M
	var aa, aW, ab, aX, ac, H, aY, ad, aZ, ae, af, ag, ah, a0, x, ai int32
	var I, j, y, aj, J, k, z, ak, K, l int32
	var a1, L, N, n, d, al, A, B, am, a, O, an, o, ao, ap, aq float64
	var t, ar, as, P, at, au, av, aw, Q, p, e, ax, C, D, ay, b float64
	var R, az, q, aA, aB, aC, u, aD, aE, S, aF, aG, aH, aI, T, h float64
	var f, aJ, E, F, aK, c, U, aL, r, aM, aN, aO, v, aP, aQ, V float64
	var aR, aS, aT, aU, W, i, w, aV float64
	var G, X, Y, Z int64
	aa = 1
	aW = *(*int32)(unsafe.Add(s, uint32(l0)+28))
	if aW != aa {
		goto p
	}
	H = l0 + 48
	aY = int32(*(*uint8)(unsafe.Add(s, uint32(l0)+56)))
	if aY == 5 {
		goto q
	}
	ad = 1
	m.StepsLeft = g - 1
	L = Fn9642(m, H, ad)
	s = m.M
	g = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
	if base.F64_eq(L, L) != 0 {
		N = L
		goto f
	}
	ae = ad
	af = H
	ag = 9
	ah = 20
r:
	m.StepsLeft = g - 1
	Fn9615(m, ag, ae, 0, ah, af)
	s = m.M
	g = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	m.StepsLeft = g
	return
f:
	*(*int32)(unsafe.Add(s, uint32(l1)+8)) = 5
	n = base.F64_abs(N)
	G = base.I64_reinterpret_f64(n)
	if 4603122931675955200 <= uint64(G) {
		goto s
	}
	if 4598272728187797504 <= uint64(G) {
		goto t
	}
	if uint64(G) < 4503599627370496 {
		w = n
		goto d
	}
	f = base.F64_mul(n, float64(-2))
	Z = base.I64_reinterpret_f64(f)
	z = base.I32_wrap_i64(int64(uint64(Z)>>32)) & 2147483647
	if 1078159482 <= uint32(z) {
		goto u
	}
	if uint32(z) < 1071001155 {
		goto v
	}
	if 1072734897 < uint32(z) {
		goto g
	}
	if 0 <= Z {
		goto w
	}
	K = -1
	E = float64(-1.9082149292705877e-10)
	F = base.F64_add(f, float64(0.6931471803691238))
h:
	aK = base.F64_sub(F, E)
	c = aK
	l = K
	U = base.F64_sub(base.F64_sub(F, aK), E)
x:
	aL = base.F64_mul(c, float64(0.5))
	r = base.F64_mul(c, aL)
	aM = base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aN = base.F64_sub(float64(3), base.F64_mul(aM, aL))
	aO = base.F64_mul(r, base.F64_div(base.F64_sub(aM, aN), base.F64_sub(float64(6), base.F64_mul(c, aN))))
	if l == 0 {
		goto y
	}
	v = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(aO, U)), U), r)
	switch l + 1 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	}
	aQ = base.F64_reinterpret_i64(base.I64_extend_i32_u(l+1023) << 52)
	if 57 <= uint32(l) {
		goto B
	}
	aS = float64(1)
	aT = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-l) << 52)
	if uint32(l) <= 19 {
		goto C
	}
	aU = base.F64_add(base.F64_sub(c, base.F64_add(v, aT)), aS)
D:
	W = base.F64_mul(aU, aQ)
i:
	i = W
a:
	w = base.F64_div(base.F64_neg(i), base.F64_add(i, float64(2)))
d:
	if base.I64_reinterpret_f64(N) < 0 {
		goto E
	}
	aV = w
F:
	*(*float64)(unsafe.Add(s, uint32(l1))) = aV
	m.StepsLeft = g
	return
p:
	ab = 1
	m.StepsLeft = g - 1
	Fn9614(m, ab, ab)
	s = m.M
	g = m.StepsLeft
	aX = m.ExcPending
	if aX == 0 {
		ac = 0
		ae = ac
		af = 0
		ag = aa
		ah = ac
		goto r
	}
e:
	m.StepsLeft = g
	return
q:
	a1 = *(*float64)(unsafe.Add(s, uint32(H)))
	N = a1
	goto f
s:
	if 4626322721511309312 <= uint64(G) {
		goto G
	}
	d = base.F64_add(n, n)
	X = base.I64_reinterpret_f64(d)
	x = base.I32_wrap_i64(int64(uint64(X)>>32)) & 2147483647
	if 1078159482 <= uint32(x) {
		goto H
	}
	if uint32(x) < 1071001155 {
		goto I
	}
	if 1072734897 < uint32(x) {
		goto j
	}
	if 0 <= X {
		goto J
	}
	I = -1
	A = float64(-1.9082149292705877e-10)
	B = base.F64_add(d, float64(0.6931471803691238))
k:
	am = base.F64_sub(B, A)
	a = am
	j = I
	O = base.F64_sub(base.F64_sub(B, am), A)
K:
	an = base.F64_mul(a, float64(0.5))
	o = base.F64_mul(a, an)
	ao = base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	ap = base.F64_sub(float64(3), base.F64_mul(ao, an))
	aq = base.F64_mul(o, base.F64_div(base.F64_sub(ao, ap), base.F64_sub(float64(6), base.F64_mul(a, ap))))
	if j == 0 {
		goto L
	}
	t = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(aq, O)), O), o)
	switch j + 1 {
	case 0:
		goto M
	default:
	case 2:
		goto N
	}
	as = base.F64_reinterpret_i64(base.I64_extend_i32_u(j+1023) << 52)
	if 57 <= uint32(j) {
		goto O
	}
	au = float64(1)
	av = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-j) << 52)
	if uint32(j) <= 19 {
		goto P
	}
	aw = base.F64_add(base.F64_sub(a, base.F64_add(t, av)), au)
Q:
	Q = base.F64_mul(aw, as)
l:
	p = Q
b:
	w = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(p, float64(2))))
	goto d
G:
	w = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), n), float64(1))
	goto d
I:
	if uint32(x) < 1016070144 {
		Q = d
		goto l
	}
	a = d
	j = 0
	O = float64(0)
	goto K
j:
	ai = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), d)))
	al = base.F64_convert_i32_s(ai)
	I = ai
	A = base.F64_mul(al, float64(1.9082149292705877e-10))
	B = base.F64_add(d, base.F64_mul(al, float64(-0.6931471803691238)))
	goto k
H:
	if base.F64_ne(d, d) != 0 {
		Q = d
		goto l
	}
	if X < 0 {
		goto R
	}
	if base.F64_gt(d, float64(709.782712893384)) == 0 {
		goto j
	}
	p = base.F64_mul(d, float64(8.98846567431158e+307))
	goto b
R:
	p = float64(-1)
	goto b
J:
	I = 1
	A = float64(1.9082149292705877e-10)
	B = base.F64_add(d, float64(-0.6931471803691238))
	goto k
L:
	p = base.F64_sub(a, base.F64_sub(base.F64_mul(a, aq), o))
	goto b
N:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto S
	}
	ar = base.F64_sub(a, t)
	p = base.F64_add(base.F64_add(ar, ar), float64(1))
	goto b
M:
	p = base.F64_add(base.F64_mul(base.F64_sub(a, t), float64(0.5)), float64(-0.5))
	goto b
S:
	p = base.F64_mul(base.F64_sub(t, base.F64_add(a, float64(0.5))), float64(-2))
	goto b
O:
	P = base.F64_add(base.F64_sub(a, t), float64(1))
	if j == 1024 {
		goto T
	}
	at = base.F64_mul(P, as)
U:
	p = base.F64_add(at, float64(-1))
	goto b
T:
	at = base.F64_mul(base.F64_add(P, P), float64(8.98846567431158e+307))
	goto U
P:
	aw = base.F64_add(base.F64_sub(au, av), base.F64_sub(a, t))
	goto Q
t:
	e = base.F64_add(n, n)
	Y = base.I64_reinterpret_f64(e)
	y = base.I32_wrap_i64(int64(uint64(Y)>>32)) & 2147483647
	if 1078159482 <= uint32(y) {
		goto V
	}
	if uint32(y) < 1071001155 {
		goto W
	}
	if 1072734897 < uint32(y) {
		goto m
	}
	if 0 <= Y {
		goto X
	}
	J = -1
	C = float64(-1.9082149292705877e-10)
	D = base.F64_add(e, float64(0.6931471803691238))
n:
	ay = base.F64_sub(D, C)
	b = ay
	k = J
	R = base.F64_sub(base.F64_sub(D, ay), C)
Y:
	az = base.F64_mul(b, float64(0.5))
	q = base.F64_mul(b, az)
	aA = base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aB = base.F64_sub(float64(3), base.F64_mul(aA, az))
	aC = base.F64_mul(q, base.F64_div(base.F64_sub(aA, aB), base.F64_sub(float64(6), base.F64_mul(b, aB))))
	if k == 0 {
		goto Z
	}
	u = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(aC, R)), R), q)
	switch k + 1 {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	}
	aE = base.F64_reinterpret_i64(base.I64_extend_i32_u(k+1023) << 52)
	if 57 <= uint32(k) {
		goto ac
	}
	aG = float64(1)
	aH = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-k) << 52)
	if uint32(k) <= 19 {
		goto ad
	}
	aI = base.F64_add(base.F64_sub(b, base.F64_add(u, aH)), aG)
ae:
	T = base.F64_mul(aI, aE)
o:
	h = T
c:
	w = base.F64_div(h, base.F64_add(h, float64(2)))
	goto d
W:
	if uint32(y) < 1016070144 {
		T = e
		goto o
	}
	b = e
	k = 0
	R = float64(0)
	goto Y
m:
	aj = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(e, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), e)))
	ax = base.F64_convert_i32_s(aj)
	J = aj
	C = base.F64_mul(ax, float64(1.9082149292705877e-10))
	D = base.F64_add(e, base.F64_mul(ax, float64(-0.6931471803691238)))
	goto n
V:
	if base.F64_ne(e, e) != 0 {
		T = e
		goto o
	}
	if Y < 0 {
		goto af
	}
	if base.F64_gt(e, float64(709.782712893384)) == 0 {
		goto m
	}
	h = base.F64_mul(e, float64(8.98846567431158e+307))
	goto c
af:
	h = float64(-1)
	goto c
X:
	J = 1
	C = float64(1.9082149292705877e-10)
	D = base.F64_add(e, float64(-0.6931471803691238))
	goto n
Z:
	h = base.F64_sub(b, base.F64_sub(base.F64_mul(b, aC), q))
	goto c
ab:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto ag
	}
	aD = base.F64_sub(b, u)
	h = base.F64_add(base.F64_add(aD, aD), float64(1))
	goto c
aa:
	h = base.F64_add(base.F64_mul(base.F64_sub(b, u), float64(0.5)), float64(-0.5))
	goto c
ag:
	h = base.F64_mul(base.F64_sub(u, base.F64_add(b, float64(0.5))), float64(-2))
	goto c
ac:
	S = base.F64_add(base.F64_sub(b, u), float64(1))
	if k == 1024 {
		goto ah
	}
	aF = base.F64_mul(S, aE)
ai:
	h = base.F64_add(aF, float64(-1))
	goto c
ah:
	aF = base.F64_mul(base.F64_add(S, S), float64(8.98846567431158e+307))
	goto ai
ad:
	aI = base.F64_add(base.F64_sub(aG, aH), base.F64_sub(b, u))
	goto ae
v:
	if uint32(z) < 1016070144 {
		W = f
		goto i
	}
	c = f
	l = 0
	U = float64(0)
	goto x
g:
	ak = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(f, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), f)))
	aJ = base.F64_convert_i32_s(ak)
	K = ak
	E = base.F64_mul(aJ, float64(1.9082149292705877e-10))
	F = base.F64_add(f, base.F64_mul(aJ, float64(-0.6931471803691238)))
	goto h
u:
	if base.F64_ne(f, f) != 0 {
		W = f
		goto i
	}
	if Z < 0 {
		goto aj
	}
	if base.F64_gt(f, float64(709.782712893384)) == 0 {
		goto g
	}
	i = base.F64_mul(f, float64(8.98846567431158e+307))
	goto a
aj:
	i = float64(-1)
	goto a
w:
	K = 1
	E = float64(1.9082149292705877e-10)
	F = base.F64_add(f, float64(-0.6931471803691238))
	goto h
y:
	i = base.F64_sub(c, base.F64_sub(base.F64_mul(c, aO), r))
	goto a
A:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto ak
	}
	aP = base.F64_sub(c, v)
	i = base.F64_add(base.F64_add(aP, aP), float64(1))
	goto a
z:
	i = base.F64_add(base.F64_mul(base.F64_sub(c, v), float64(0.5)), float64(-0.5))
	goto a
ak:
	i = base.F64_mul(base.F64_sub(v, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
B:
	V = base.F64_add(base.F64_sub(c, v), float64(1))
	if l == 1024 {
		goto al
	}
	aR = base.F64_mul(V, aQ)
am:
	i = base.F64_add(aR, float64(-1))
	goto a
al:
	aR = base.F64_mul(base.F64_add(V, V), float64(8.98846567431158e+307))
	goto am
C:
	aU = base.F64_add(base.F64_sub(aS, aT), base.F64_sub(c, v))
	goto D
E:
	aV = base.F64_neg(w)
	goto F
}
func Fn8172(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, f, r, D, E, k, F, l, G, H, c, g, n, s, I int32
	var J, K, t, u, h, v, w, L, i, N, O, x, P, Q, R, o int32
	var S, j, T, U, V, W, X, d, Y, Z, e, y, p, aa, z, ab int32
	var A, B, ac int32
	q = 0
	C = m.G0
	f = C - 16
	m.G0 = f
	r = l1 + 4
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	m.StepsLeft = b - 1
	k = Fn11441(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = H
	g = q
	n = G
	s = q
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn12037(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = f + 16
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if I&4 != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = K
	u = g
	h = J
	v = c + 24
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w == 0 {
		goto a
	}
	if w == 10 {
		goto g
	}
	i = c
h:
	N = *(*int32)(unsafe.Add(a, _consts[50]))
	O = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	x = Fn11720(m, i, 8627483, N, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if x == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn9331(m, x, 536870915, f+12, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.B2i32(o == -1)|base.B2i32(1023 < o) != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = r
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r+S<<2) <= uint32(j) {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if o != T {
		j = j + 4
		goto i
	}
	if h == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	W = Fn11470(m, k, h, i)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	d = W
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if Y == 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(Z != 10)|base.B2i32(y != 1) == 0 {
		goto l
	}
	A = y
	B = e
m:
	*(*int32)(unsafe.Add(a, uint32(B))) = A + 1
a:
	c = v
	g = u
	n = n - 1
	s = h
	goto c
e:
	t = g
	u = g + 1
	h = s
	v = c + 16
	goto f
g:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	i = L + 8
	goto h
j:
	m.StepsLeft = b - 1
	U = Fn11488(m, k, t, i)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	d = U
	goto k
l:
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if z&65280 == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	A = ab
	B = p
	goto m
}
func Fn8180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, l, d, e, t, n, u, o, f, v, g, p, w, h, x int32
	var y, i, z, A, j, B, C, k, D, E, q, F, r, G, H int32
	s = m.G0
	b = s - 96
	m.G0 = b
	l = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if l3 != 0 {
		goto d
	}
	o = 1
e:
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if w&f == 0 {
		j = p
		goto b
	}
	m.StepsLeft = c - 1
	h = Fn9560(m)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, h, y, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if z&64 != 0 {
		j = h
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
	j = h
b:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	k = 0
	m.StepsLeft = c - 1
	Fn10210(m, j, B, C, k, 6, b, k, k)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if E == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	r = F - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Fn9527(m, G)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c - 1
	d = Fn26287(m, l3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	e = Fn9575(m, d&-8+24)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto f
	}
g:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	o = 262
	goto e
a:
	m.StepsLeft = c
	return
f:
	base.MemoryCopy(m, n, l3, d)
	goto g
}
func Fn8262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	v = *(*int32)(unsafe.Add(a, _consts[30]))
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
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[46])))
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
	f = Fn9578(m, b, 1, 24)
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
	A = *(*int32)(unsafe.Add(a, _consts[30]))
	g = A
	goto d
j:
	u = 6
	goto k
}
func Fn8264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, d, s, g, t, u, v, j, w, e, k, x, y, f, h int32
	var z, A, B, C, D, l, E, F, i, n, G, H, I, o, p, J int32
	var K, L, q, N int32
	r = m.G0
	c = r - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if s == 6 {
		f = l1
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	if g&65280 != 0 {
		goto f
	}
	j = g
g:
	if j&255 == 6 {
		goto h
	}
	e = c + 16
	m.StepsLeft = b - 1
	k = Fn9645(m, e, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k != 0 {
		f = e
		h = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn9620(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	q = e
i:
	m.StepsLeft = b - 1
	Fn12037(m, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if z == 4 {
		goto k
	}
	m.StepsLeft = b - 1
	B = Fn9640(m, l2, c+12, 2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9620(m, 2, 0, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	if f != c+16 {
		goto j
	}
	q = f
	goto i
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	j = v
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = c + 16
	h = w
	goto b
a:
	m.StepsLeft = b
	return
c:
	l = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch E - l {
	case 0:
		i = 0
		n = l
		goto e
	default:
	case 3:
		goto l
	}
	m.StepsLeft = b - 1
	G = Fn9640(m, l3, c+8, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = I
	p = 0
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn8262(m, l0, h, J, p, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
k:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto c
m:
	m.StepsLeft = b - 1
	Fn9620(m, 3, 1, l3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	o = i
	p = n
	goto n
l:
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = F
	n = 0
	goto e
}
func Fn8386(m *base.Module, l0 int32, l1 int32) {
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
	Fn9615(m, k, n, 0, j, l)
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
	B = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	o = Fn11718(m, A, 8748449, B)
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
	d = Fn9338(m, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	F = Fn11716(m, d, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	H = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	I = Fn9661(m, l1, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn9737(m, K, q, 8460978, 6, c)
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
	Fn9744(m, O, s, 8832192, 4, P, Q)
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
	Fn9741(m, S, t, 8615895, 7, T)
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
	Fn9741(m, V, u, 8649245, 10, W)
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
	Fn9614(m, f, f)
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
func Fn8603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, o, p, q, z, A, B, i, r, C, j, s, h, e, D int32
	var E, t, d, F, G, u, f, k, g, v, H, w, l, x, n, I int32
	var J, K, L int32
	m.StepsLeft = b - 1
	c = Fn8573(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+72))
	p = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if p != 0 {
		goto e
	}
	if o != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	L = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return -1
e:
	if o == 0 {
		goto g
	}
	j = 1
	s = p
h:
	h = j
	e = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn9575(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if j != 0 {
		goto k
	}
	u = d + 16
l:
	f = u
	k = c + 48
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	l = H - w
	if l != 0 {
		goto n
	}
o:
	x = g + 8
	n = f + l
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I == 0 {
		f = n
		k = x
		goto b
	}
	J = 47
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(J)
	f = n + 1
	k = x
	goto b
g:
	if c == 0 {
		goto p
	}
	q = 1
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z != 0 {
		i = q
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A != 0 {
		i = q
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = base.B2i32(B != 0)
c:
	r = i
q:
	C = *(*int32)(unsafe.Add(a, uint32(c)+48))
	j = base.B2i32(r != 0)
	s = C
	goto h
p:
	r = 0
	goto q
k:
	G = 47
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(G)
	u = d + 17
	goto l
j:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = h + D - E + base.B2i32(t != 0)
	e = t
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	m.StepsLeft = b
	return v
n:
	base.MemoryCopy(m, f, w, l)
	goto o
f:
	K = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	m.StepsLeft = b
	return 0
}
func Fn8692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = 9104388
	j = 0
d:
	m.StepsLeft = b - 1
	Fn8636(m)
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
	p = Fn8644(m, l0, l, n, o, 12, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 75654480 {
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
	Fn8641(m, c+24, E)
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
	i = 9104388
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
	Fn8637(m)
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
	Fn8641(m, d, z)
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
	Fn8686(m, l2, 8427109)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = -1
	goto o
}
func Fn8739(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn8760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, j, k, l, n, o, p, g, q, r, s, t, u, v, h int32
	var d, w, x, y, z, i, A, B, C, D, E, F, G, H, I, J int32
	var e, K int32
	f = 0
	c = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(c) {
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch p - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto g
	default:
	case 4:
		goto h
	case 14:
		goto i
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	m.StepsLeft = a - 1
	F = Fn8762(m, l0, E, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(H))) = 0
	m.StepsLeft = a - 1
	I = Fn8764(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = I
d:
	m.StepsLeft = a
	return e
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn8766(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
i:
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	t = Fn8762(m, l0, s, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(v))) = 0
	h = c + 1
	m.StepsLeft = a - 1
	d = Fn8761(m, l0, h, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn8762(m, l0, h, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	i = Fn8763(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i == 0 {
		e = f
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn8764(m, l0, i, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return B
f:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	l = Fn8762(m, l0, k, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(o))) = 0
	m.StepsLeft = a
	return l2
a:
	m.StepsLeft = a
	return 0
g:
	c = c + 1
	goto c
h:
	m.StepsLeft = a - 1
	g = Fn8759(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto c
	}
	goto e
j:
	m.StepsLeft = a - 1
	Fn8766(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn8792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9022(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, q, c, r, s, t, u, v, f, h, w, x, y, z, d, e int32
	var A, B, i, C, l, D, E, F, G, H, I, J, g, n, K, o int32
	var L, N, O, P, Q, R, S, T, p, U, j int32
	_, _, _ = y, G, Q
	k = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	m.StepsLeft = b - 1
	s = Fn9652(m, r, 8637972, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if u == 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = f - 32
	m.StepsLeft = b - 1
	w = Fn9019(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn9020(m, h, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = c + 12
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	e = Fn9021(m, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	i = Fn9088(m, B, e+8, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = c + 12
	m.StepsLeft = b - 1
	n = Fn13514(m, i, J, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n == 0 {
		goto g
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	p = c + 12
	U = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	Fn26301(m, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	j = 3
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	v = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	goto e
f:
	l = f - 8
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f-4))) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn26301(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b - 1
	G = Fn8984(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	j = 4
	goto c
g:
	o = f - 8
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(f-4))) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn26301(m, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	m.StepsLeft = b - 1
	Fn13552(m, i)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn8984(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	j = 4
	goto c
}
func Fn9054(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9652(m, o, 8627645, b)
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
	Fn12116(m, 8465838, 0)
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
	t = Fn13583(m, f, K, 0, b+24)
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
	g = Fn13453(m, f, L, v, k)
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
	Fn12038(m, d+8)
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
	Fn12038(m, e+8)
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
	Fn9725(m, d, A)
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
	Fn9725(m, e, G)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(k) < uint32(h) {
		n = h
		o = k
		goto b
	}
	g = h
g:
	m.StepsLeft = b - 1
	v = Fn9592(m, g)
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
	x = *(*int32)(unsafe.Add(a, _consts[60]))
	y = *(*int32)(unsafe.Add(a, uint32(x+140)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn12106(m, 2, 9008677, c+16)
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
	B = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	C = Fn11434(m, B, 8454944, 16)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	p = *(*int32)(unsafe.Add(a, uint32(D)+20))
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	e = Fn9525(m, d&-8+24)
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
	G = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[61])) = G
	i = q
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn12106(m, 2, 9008753, c)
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
	f = Fn11625(m, l1, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[59]))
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
	*(*int32)(unsafe.Add(a, _consts[61])) = g
	i = 0
	goto d
h:
	base.MemoryCopy(m, r, p+16, d)
	goto i
}
func Fn9273(m *base.Module, l0 int32) {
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
	H = Fn26287(m, r)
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
	v = Fn26279(m, l0, u)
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
	B = Fn26279(m, c, A)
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
	L = Fn26287(m, c)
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
	N = Fn26287(m, c)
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
func Fn9388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, p, e, g, B, f, C, D, E, F, G, k, l, n, q, ac int32
	var o, ad, H, ae, r, s, i, I, af, h, t, ag, J, c, K, ah int32
	var u, v, ai, aj, ak, L, N, O, al, P, Q, am, an, j, R, S int32
	var T, U, ao, w, x, V, W, X, ap, y, Y, aq, ar, z, as, Z int32
	var A, at, au, av, d int32
	var aa int64
	_, _, _ = aj, al, aq
	ab = m.G0
	p = ab - 16
	m.G0 = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = -1
	switch l1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		d = g
	case 3, 5:
		goto h
	case 4:
		goto i
	}
a:
	m.G0 = p + 16
	m.StepsLeft = b
	return d
c:
	d = 0
	goto a
i:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as != 0 {
		d = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Z == -1 {
		d = g
		goto a
	}
	A = 0
	if l2 == A {
		d = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aa
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	av = au & 254
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = at&2 | 1
	d = A
	goto a
g:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if V != 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = ap
k:
	if y == -1 {
		d = g
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y != 0 {
		goto l
	}
m:
	z = 0
	if l2 == z {
		d = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	d = z
	goto a
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if S != 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = ao
o:
	if w == -1 {
		d = g
		goto a
	}
	x = 0
	if l2 == x {
		d = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	d = x
	goto a
f:
	if l2 == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 0 {
		goto p
	}
	R = B
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = -1
	goto c
p:
	f = p + 11
	C = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+66)))
	E = D - 97
	if base.B2i32(22 < uint32(E))|base.B2i32(int32(1)<<(uint(E)%32)&4325377 == C) != 0 {
		goto r
	}
	F = D
s:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(F)
	G = 0
	k = G
	l = G
	n = C
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 3 {
		goto u
	}
v:
	if l != 0 {
		goto w
	}
	o = 1
x:
	if n != 0 {
		goto y
	}
	H = o
z:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(H+f))) = uint8(ae)
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = 0
	af = m.G0
	h = af - 32
	m.G0 = h
	t = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	ag = Fn26273(m, 8828135, t, 4)
	a = m.M
	b = m.StepsLeft
	if ag == I {
		goto A
	}
	J = 0
	m.StepsLeft = b - 1
	c = Fn26300(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == J {
		j = J
		goto d
	}
	K = 0
	base.MemoryFill(m, c, K, int32(112))
	m.StepsLeft = b - 1
	ah = Fn26278(m, f, 43)
	a = m.M
	b = m.StepsLeft
	if ah == K {
		goto B
	}
	v = I
C:
	m.StepsLeft = b - 1
	ai = Fn26278(m, f, 101)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto D
	}
	L = t
E:
	if L&255 == 97 {
		goto F
	}
	Q = v
G:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if Q&8 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	am = Fn26112(m, i)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
e:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 17053
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 17054
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 17055
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 17056
	m.StepsLeft = b - 1
	an = Fn26250(m, c)
	a = m.M
	b = m.StepsLeft
	j = an
d:
	m.G0 = h + 32
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		d = g
		goto a
	}
	R = j
	goto q
r:
	F = 119
	goto s
b:
	k = k + 1
	l = r
	n = s
	goto t
u:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k+(l0+67)))))
	if q != 43 {
		goto H
	}
	r = l
	s = 1
	goto b
I:
	if q != 0 {
		r = l
		s = n
		goto b
	}
	goto v
H:
	if q != 98 {
		goto I
	}
	r = 1
	s = n
	goto b
w:
	ac = 98
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ac)
	o = 2
	goto x
y:
	ad = 43
	*(*uint8)(unsafe.Add(a, uint32(o+f))) = uint8(ad)
	H = o + 1
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[49])) = 28
	j = 0
	goto d
B:
	if t == 114 {
		goto J
	}
	u = 4
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = u
	goto C
J:
	u = 8
	goto K
D:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	m.StepsLeft = b - 1
	aj = Fn26073(m, i, 2, h+16)
	a = m.M
	b = m.StepsLeft
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	L = ak
	goto E
F:
	N = 0
	m.StepsLeft = b - 1
	O = Fn26073(m, i, 3, N)
	a = m.M
	b = m.StepsLeft
	if O&1 == N {
		goto L
	}
M:
	P = v | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = P
	goto G
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = O | 1
	m.StepsLeft = b - 1
	al = Fn26073(m, i, 4, h)
	a = m.M
	b = m.StepsLeft
	goto M
n:
	T = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if T < 0 {
		goto N
	}
	U = T
O:
	w = U
	goto o
N:
	*(*int32)(unsafe.Add(a, _consts[49])) = 8
	U = -1
	goto O
j:
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	if W < 0 {
		goto P
	}
	X = W
Q:
	y = X
	goto k
P:
	*(*int32)(unsafe.Add(a, _consts[49])) = 8
	X = -1
	goto Q
l:
	m.StepsLeft = b - 1
	aq = Fn26232(m, Y)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		goto m
	}
	m.StepsLeft = b
	return 0
}
func Fn9432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn9337(m, l0, l1, l2, u, u)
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
	Fn9340(m, e)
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
	aa = Fn9440(m, l0, Y, Z)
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
	Fn9340(m, d)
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
func Fn9453(m *base.Module, l0 int32) int32 {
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
	D = Fn9438(m, l0, 9, r, r)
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
	H = Fn9438(m, l0, 9, 1, c)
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
	L = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[62])))
	n = L
	e = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, _consts[63]))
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
	o = Fn9169(m, e+l, v)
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
	j = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[62])))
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
	P = Fn9448(m, l0, p, 1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn9438(m, l0, 9, 2, 0)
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
	g = Fn9435(m, l0, d, 8192)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if g <= 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(b, _consts[63]))
	if U != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	V = Fn9169(m, d, g)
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
	*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[62]))) = J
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
func Fn9479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, A, i, u, j, B, v, c, d, e, n, C, D, o, E, F int32
	var p, k, w, f, g, G, x, H, q, y, r, I, J, K, L, z int32
	var N, s, t, O, P, Q, h int32
	_, _ = I, K
	l = 0
	A = m.G0
	i = A - 4112
	m.G0 = i
	u = -1
	if l1 == l {
		h = u
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn9467(m, l0, 8, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j == 0 {
		h = u
		goto b
	}
	v = 0
	c = v
	d = v
	e = l
	n = l
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = Fn9468(m, j, i+15)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	if c == d {
		goto e
	}
	p = c
	k = e
f:
	w = i + 15
	m.StepsLeft = a - 1
	f = Fn26287(m, w)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn9575(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	x = g + 16
	if f != 0 {
		goto g
	}
h:
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(f+x))) = uint8(H)
	*(*int32)(unsafe.Add(b, uint32(k+n))) = g
	q = d + 1
	if 10 <= uint32(p) {
		goto i
	}
j:
	y = q - 1
	r = k
k:
	m.StepsLeft = a - 1
	I = Fn9429(m, j, 3)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = r
	t = y
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn9527(m, r)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = -1
b:
	m.G0 = i + 4112
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	K = Fn9429(m, j, 3)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	z = 0
	if base.B2i32(l3 == z)|base.B2i32(d == z) != 0 {
		h = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn26267(m, e, d, 4, l3)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = d
	goto b
e:
	if c != 0 {
		goto n
	}
	o = 10
o:
	m.StepsLeft = a - 1
	E = Fn9580(m, e, o, 4, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = o
	k = E
	goto f
n:
	if c < 0 {
		y = c
		r = e
		goto k
	}
	o = c << 1
	goto o
g:
	base.MemoryCopy(m, x, w, f)
	goto h
i:
	if q != 0 {
		c = p
		d = q
		e = k
		n = n + 4
		goto c
	}
	goto j
m:
	O = *(*int32)(unsafe.Add(b, uint32(s)))
	m.StepsLeft = a - 1
	Fn9527(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = s + 4
	t = t - 1
	goto l
}
func Fn9497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, i, c, s, h, t, u, v, w, x, y, j, z, f, A int32
	var B, C, D, E, k, F, G, H, l, n, o, g, p, q, I, e int32
	var J int64
	r = m.G0
	d = r - 32
	m.G0 = d
	if l2 != 4097 {
		e = -1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(h)
	J = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	t = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = t
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	v = Fn10212(m, u, c, d+16, h, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	f = -1
	if v == f {
		goto f
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	switch E {
	case 0:
		e = f
		goto b
	default:
	case 2, 3:
		q = 0
		goto d
	case 6:
		goto e
	}
	k = d + 16
	m.StepsLeft = b - 1
	F = Fn11865(m, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn12037(m, k)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = f
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
f:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 16
	m.StepsLeft = b - 1
	Fn9414(m, l0, 0, 2, 1, 39, 9053783, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = f
	goto b
d:
	m.StepsLeft = b - 1
	Fn12037(m, d+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = q
	goto b
e:
	l = 4095
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(l) <= uint32(o) {
		goto g
	}
	g = o
h:
	if g != 0 {
		goto i
	}
j:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[66]))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(g+l1))) = uint8(p)
	q = 4097
	goto d
g:
	g = l
	goto h
i:
	base.MemoryCopy(m, l1, n+16, g)
	goto j
}
func Fn9537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, c, z, A, B, l, n, o, p, h, i, q, r, s, j int32
	var d, t, u, v, e, f, w, C, x, y int32
	k = l1 << 2
	g = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[67])))
	m.StepsLeft = a - 1
	c = Fn9568(m, l0, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == 0 {
		A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		B = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[68])))
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = A - B
		m.StepsLeft = a
		return c
	}
	l = c & -2097152
	n = int32(uint32(c)>>12) & 511
	*(*int32)(unsafe.Add(b, uint32(l|n<<2)+432)) = l1 | -2147483648
	if int32(1)<<(uint(l1)%32)&1072889856 != 0 {
		o = 2
		if uint32(g) <= uint32(o) {
			p = o
		} else {
			p = g
		}
		h = n<<2 + l + 436
		i = 65536
		q = p - 1
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*int32)(unsafe.Add(b, uint32(h))) = i | (l1 | -1073741824)
			r = q - 1
			if r != 0 {
				h = h + 4
				i = i + 65536
				q = r
				continue
			}
			break
			break
		}
	} else {
	}
	s = 2
	j = l1 << (uint(s) % 32)
	d = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[68])))
	t = c + d
	*(*int32)(unsafe.Add(b, uint32(l0+j)+20)) = t
	u = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[69])))
	v = 1
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = e + (c + d<<(uint(v)%32))
		*(*int32)(unsafe.Add(b, uint32(e+t))) = f
		w = f - 4
		C = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		x = 16711935
		*(*int32)(unsafe.Add(b, uint32(w))) = w ^ (C ^ (base.I32_rotr(f, int32(24))&x | base.I32_rotr(f&x, int32(8))))
		y = d + e
		if d*(u-s) != y {
			e = y
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(c+d*(u-v)))) = 0
	m.StepsLeft = a
	return c
}
func Fn9822(m *base.Module, l0 int32) int32 {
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
	Fn12108(m, 1, 8684763, 0)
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
	C = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Fn12108(m, 1, 8485143, 0)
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
	Fn9527(m, c)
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
	e = Fn9525(m, 12)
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
	c = Fn11928(m, J, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	L = Fn11470(m, 75657252, c, d)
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
	Fn26301(m, c)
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
func Fn9909(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, u, L, l, d, N, O, P, Q, n, R, v, w, r, s, x int32
	var y, S, T, z, o, A, p, B, U, t, C, V, D, E, F, W int32
	var G, q, H, I, X, Y, J, K, Z, e, f, g, h, i, aa, j int32
	var k, ab int32
	c = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u&-2 != 2 {
		goto f
	}
	l = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[71]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 8 {
		goto g
	}
	t = d
h:
	C = 1
	if t == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = 3
	f = l
	g = C
	h = V + 16
	i = 0
b:
	m.StepsLeft = b - 1
	Fn9615(m, e, g, h, i, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9910(m, l1, l, G, k, j)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn9614(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		e = 1
		f = c
		g = c
		h = c
		i = 0
		goto b
	}
c:
	m.StepsLeft = b
	return
d:
	D = l0 - -64
	E = 9
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F != 8 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	G = W
k:
	if u == 2 {
		j = P
		k = c
		goto a
	}
	q = l0 + 80
	H = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch I - 6 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	if I == 1 {
		j = H
		k = c
		goto a
	}
m:
	J = 3
	m.StepsLeft = b - 1
	K = Fn9632(m, q, J)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if K != 0 {
		j = K
		k = c
		goto a
	}
	e = E
	f = q
	g = J
	h = c
	i = 35
	goto b
g:
	O = *(*int32)(unsafe.Add(a, _consts[72]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if d == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if n == d {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if R&1 != 0 {
		goto o
	}
	z = n
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(o == d)
	if o == d {
		p = A
		goto e
	}
	if o != 0 {
		z = o
		goto p
	}
	p = A
e:
	B = p
q:
	if B != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[71]))
	t = U
	goto h
o:
	v = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if v == 0 {
		goto r
	}
	w = v + 1
	r = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = w - 1
	x = 0
	y = base.B2i32(s != x)
	if s == x {
		p = y
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+288))
	T = *(*int32)(unsafe.Add(a, uint32(S+r)))
	if T != d {
		w = s
		r = r + 4
		goto s
	}
	p = y
	goto e
r:
	B = 0
	goto q
i:
	e = 9
	f = l
	g = C
	h = c
	i = 18
	goto b
j:
	if F == 1 {
		G = 0
		goto k
	}
	e = E
	f = D
	g = 2
	h = c
	i = 19
	goto b
l:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	j = Y
	k = c
	goto a
n:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	j = H
	k = X
	goto a
}
func Fn10083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, o, p, b, q, d, e, r, s, t, f, g, h, u, v, w int32
	var i, j, x, y, z, k, A, B, l int32
	_, _ = x, z
	n = l1
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967295
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(n)
	q = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(d)
	e = l2 + 8
	if d == 1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	f = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l3 != 0 {
		goto d
	}
e:
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	x = Fn11977(m, 75657828, b+4)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 75657828
	k = *(*int32)(unsafe.Add(a, _consts[74]))
	if k <= 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, _consts[75]))
	B = *(*int32)(unsafe.Add(a, _consts[76]))
	l = A + B*(k-1)
i:
	m.G0 = b + 32
	m.StepsLeft = c
	return l
b:
	m.StepsLeft = c - 1
	r = Fn9972(m, e)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = r
		goto c
	}
a:
	m.StepsLeft = c
	return 0
d:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(g)
	h = l3 + 8
	if g == 1 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	i = w
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	goto e
j:
	m.StepsLeft = c - 1
	u = Fn9972(m, h)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = u
	goto k
f:
	j = 4
	m.StepsLeft = c - 1
	Fn26336(m, l0, b+j, j)
	a = m.M
	c = m.StepsLeft
	goto g
h:
	l = 0
	goto i
}
func Fn10389(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn11907(m, h, j)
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
	Fn12036(m, C)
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
	Fn12036(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[5]))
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if N != 1 {
		t = r
		goto e
	}
	u = r
k:
	m.StepsLeft = b - 1
	P = Fn10297(m, l0, u)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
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
func Fn10505(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, y, f, z, A, g, B, C, D, c, k, E, F, d, G int32
	var H, I, l, J, K, n, o, p, q, L, h, r, N, e, O, s int32
	var t, u, P, i, Q, v, R, w, S, T, U int32
	var V int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	g = Fn11866(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g != 0 {
		c = g
		k = g
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C&6 == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = 0
	u = D
h:
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = t
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if Q == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	w = R - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn12036(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return U + 56
c:
	E = *(*int32)(unsafe.Add(a, uint32(j)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	m.StepsLeft = b - 1
	d = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, k, x, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	l = I - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	n = 0
	if base.B2i32(K == n)|base.B2i32(d == n) != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o&65280 == 0 {
		e = d
		goto f
	}
	if o&255 == 10 {
		goto i
	}
	h = d
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	e = h
f:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+s))) = V
	t = O
	u = s
	goto h
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	k = A
	goto c
a:
	m.StepsLeft = b
	return 0
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = p + 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if L == 0 {
		e = q
		goto f
	}
	h = q
	goto j
}
func Fn10544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, d, o, p, q, g, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, e, h, G, f, H, I, J int32
	var K, i, L, N, O int32
	_ = C
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.StepsLeft = b - 1
	d = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	if p != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[78])))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, d, l3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+27)))
	if E == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	e = l5 + F
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if h&65280 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
c:
	if c+16 == d {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn12037(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = K - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if i == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11381(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if g == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11381(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+27)))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(l5+v)+8)) = 0
	goto b
k:
	m.StepsLeft = b - 1
	Fn11809(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, c, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn12037(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn11809(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10651(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, g, v, o, h, w, x, y, i, e, j, k, p, z, A, B int32
	var d, C, q, r, f, l, n, D, c, s, E, F, G, t, H, I int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(g+v<<2))) = h
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if w != 0 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = y + 1
	e = 0
	j = g
	k = 512
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn9575(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	r = l0 + B
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k | 22
	f = d + 16
	l = q
	n = g
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l) <= uint32(D) {
		goto h
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(I)
	m.StepsLeft = b
	return l1 + 28
c:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
	goto d
f:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	A = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = i - 1
	e = z + e
	j = j + 4
	k = k & A & 512
	goto e
a:
	m.StepsLeft = b
	return 0
h:
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != 0 {
		goto i
	}
j:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	t = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	f = E + f
	l = l + 1
	n = n + 4
	goto g
i:
	base.MemoryCopy(m, f, c+16, s)
	goto j
}
func Fn10679(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn9551(m)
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
	Fn10268(m, l0)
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
func Fn10680(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, v, w, x, y, f, z, A, g, B, j, C, k, D, E int32
	var F, G, h, l, n, H, c, o, p, I, J, d, K, L, q, N int32
	var i, O, r, P, s, Q, R, t int32
	var S int64
	u = m.G0
	e = u - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	f = Fn10293(m, l0+4, w, e+12, x+y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + G
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if l == 12 {
		goto e
	}
	c = h
	o = l
f:
	if o&255 == 10 {
		goto g
	}
	m.StepsLeft = b - 1
	d = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	S = *(*int64)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	q = d
h:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if O == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	s = P - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn12036(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	t = l1 + 28
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return t
a:
	m.StepsLeft = b
	return 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if B == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	k = C - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn12036(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = F
	goto i
e:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	c = n
	o = H
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	q = J
	goto h
}
func Fn11037(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, s, c, e, t, f, u, v, g, w, x, y, h, d, z, A int32
	var i, B, C, D, E, j, F, n, o, G, H, I, J, p, K, L int32
	var k, N, q, O, r, P, Q, R int32
	l = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if u == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn11866(m, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		h = g
		d = g
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x&6 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 0
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if N == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	r = O - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn12036(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return R + 28
d:
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+36))
	m.StepsLeft = b - 1
	i = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, h, 2, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn11033(m, e, h, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I&64 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	h = v
	d = l
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if C == 15 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto i
	}
	o = 0
j:
	m.StepsLeft = b - 1
	Fn10606(m, i, o, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 1
	goto c
i:
	F = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if F&33554431 != 0 {
		goto k
	}
	n = 0
l:
	o = n
	goto j
k:
	n = j
	goto l
}
func Fn11065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, l, d, c, i, n, u, o, j, v, p, w, e, x, y int32
	var q, k, z, A, r, B, C, D, f, E, F, G, H, I, J, g int32
	var K, L, s, N, O int32
	_ = N
	h = 0
	t = m.G0
	l = 16
	d = t - l
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if n == 8 {
		goto d
	}
	o = i
e:
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == -1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = v + c
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if w != j {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	q = l0 + x
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(q))) = e
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return l1 + 28
d:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	o = u + 16
	goto e
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(k)+128))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(z+A<<2)))
	if n != 8 {
		f = h
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if B&16 != 0 {
		f = h
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if C&16 != 0 {
		f = h
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	f = D
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	Fn9926(m, l0+E, r, F, j, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	if c == -1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(H+c+4)))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = L + c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	m.StepsLeft = b - 1
	N = Fn11977(m, 75659380, d+12)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto b
	}
f:
	m.StepsLeft = b
	return 0
}
func Fn11079(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn11866(m, e)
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
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	d = base.B2i32(C == n)
g:
	H = *(*int32)(unsafe.Add(a, _consts[5]))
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
	K = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if K != 1 {
		t = r
		goto c
	}
	u = r
l:
	m.StepsLeft = b - 1
	N = Fn10297(m, l0, u)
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
	Fn10274(m, g, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
		e = 75657976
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
	L = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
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
func Fn11112(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12037(m, c+56)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12037(m, c+72)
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
	r = Fn11105(m, l0, l1)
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
	Fn12106(m, 8, 8750805, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	Fn10274(m, i, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	e = 75657976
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
func Fn11343(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, f, B, g, C, n, o, D, p, E, j, F, c, d, G, H int32
	var I, q, J, r, K, s, t, h, L, N, k, e, u, v, w, O int32
	var l, x, P, i, Q, y, R, S, T, U, V, z int32
	var W int64
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch C - 7 {
	case 0:
		j = g
		goto c
	default:
		p = g
	case 3:
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn10764(m, p, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = V
j:
	m.StepsLeft = b
	return z + 28
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F == 4 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn10760(m, j, f, 14, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = n + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if D == 7 {
		j = o
		goto c
	}
	p = o
	goto i
a:
	m.StepsLeft = b
	return 0
b:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn10258(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
k:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G&4 != 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = r + (K|c)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == -1 {
		goto n
	}
	h = t + r
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if c == L {
		goto o
	}
p:
	s = h + 12
	goto m
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u&65280 == 0 {
		i = e
		goto f
	}
	if u&255 == 10 {
		goto q
	}
	l = e
r:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
	i = l
f:
	W = *(*int64)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(y))) = W
	z = l1
	goto j
l:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(H) <= uint32(c) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = I + c<<4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if J != 0 {
		e = q
		goto e
	}
	goto b
s:
	if k == 0 {
		goto b
	}
	e = k
	goto e
g:
	goto s
n:
	k = 0
	goto g
o:
	N = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if N == 0 {
		k = h
		goto g
	}
	goto p
q:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = v + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if O == 0 {
		i = w
		goto f
	}
	l = w
	goto r
}
func Fn11446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, p, q, r, s, t, u, v, i, w, x, y, z, c, A, B int32
	var j, d, C, D, E, F, G, H, I, e, J, k, K, L, N, O int32
	var f, l, n, h, o int32
	if l1 != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if C&128 != 0 {
		goto g
	}
	if d == 8 {
		goto h
	}
	k = d << 5
	if l2 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	N = Fn9575(m, k)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = N
e:
	if f == 0 {
		goto c
	}
	l = 0
	n = l - d<<1
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 16
	h = d << 3
	o = f + h
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = o
	if h == l {
		goto d
	}
	base.MemoryFill(m, o+n<<2, int32(255), h)
d:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
f:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if p&128 != 0 {
		goto j
	}
	if g == 8 {
		goto k
	}
	i = g<<4 | 8
	if l2 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	y = Fn9575(m, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
b:
	if c == 0 {
		goto c
	}
	A = 20
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(A)
	B = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	j = c - B<<2
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(b, uint32(j-8))) = -1
	goto d
j:
	m.StepsLeft = a - 1
	q = Fn9525(m, g<<4|8)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
a:
	m.StepsLeft = a
	return 0
k:
	if l2 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	u = Fn9560(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
	goto b
m:
	m.StepsLeft = a - 1
	s = Fn9587(m, 136)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
	goto b
l:
	m.StepsLeft = a - 1
	w = Fn9587(m, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
	goto b
g:
	m.StepsLeft = a - 1
	D = Fn9525(m, d<<5)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
	goto e
h:
	if l2 != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	H = Fn9563(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
o:
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = -16
	J = 16
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(J)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e - -64
	base.MemoryFill(m, e, int32(255), int32(64))
	goto d
n:
	m.StepsLeft = a - 1
	F = Fn9587(m, 256)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
	goto o
i:
	m.StepsLeft = a - 1
	K = Fn9587(m, k)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
	goto e
}
func Fn12018(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn12013(m, F+base.B2i32(G < c))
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
func Fn12329(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c := m.M
	var x, f, y, e, o, z, p, a, q, r, s, t, j, A, g, B int32
	var C, D, E, k, u, l, F, h, G, v, n, w, b, i, H, I int32
	var J, K int32
	x = m.G0
	f = x - 32
	m.G0 = f
	y = *(*int32)(unsafe.Add(c, uint32(l0)+84))
	if y != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(c, uint32(e)+16))
	z = *(*int32)(unsafe.Add(c, uint32(e)+20))
	if uint32(o) < uint32(z) {
		goto i
	}
	g = *(*int32)(unsafe.Add(c, uint32(e)))
	if g == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(c, uint32(g)+12))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(c, uint32(e)+12))
	*(*int32)(unsafe.Add(c, uint32(f)+28)) = 64
	m.StepsLeft = d - 1
	D = Fn12180(m, g, f+28, 1)
	c = m.M
	d = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(c, uint32(g)+16))
	u = 0
	if base.B2i32(k == u)|base.B2i32(e == u) != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(c, uint32(k)))
	*(*int32)(unsafe.Add(c, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(c, uint32(e)+16)) = o - C + l
	F = *(*int32)(unsafe.Add(c, uint32(k)+8))
	*(*int32)(unsafe.Add(c, uint32(e)+20)) = l + F
j:
	if D != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(c, uint32(e)+16))
	J = *(*int32)(unsafe.Add(c, uint32(e)+20))
	if uint32(J) <= uint32(I) {
		goto c
	}
	m.StepsLeft = d - 1
	Fn12326(m, l0, 1, 8904096)
	c = m.M
	d = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
c:
	m.G0 = f + 32
	m.StepsLeft = d
	return
i:
	switch l1 - 1 {
	case 0:
		goto l
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		p = 8681942
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 17:
		goto t
	case 18:
		goto u
	case 19:
		goto v
	case 20:
		goto w
	case 22:
		goto x
	case 23:
		goto y
	case 24:
		goto z
	case 31:
		goto A
	case 32:
		goto B
	case 33:
		goto C
	case 35, 36:
		goto D
	case 37:
		goto E
	case 38:
		goto F
	case 42:
		goto G
	case 43:
		goto H
	case 45:
		goto I
	case 47:
		goto J
	case 48:
		goto K
	case 49:
		goto L
	case 50:
		goto M
	case 51:
		goto N
	case 53:
		goto O
	case 54:
		goto P
	case 55:
		goto Q
	case 56:
		goto R
	case 58:
		goto S
	case 59:
		goto T
	case 60:
		goto U
	case 61:
		goto V
	case 63:
		goto W
	case 66:
		goto X
	case 68:
		goto Y
	case 69:
		goto Z
	case 70:
		goto aa
	case 72:
		goto ab
	case 73:
		goto ac
	case 74:
		goto ad
	case 77:
		goto ae
	case 78:
		goto af
	case 79:
		goto ag
	case 80:
		goto ah
	case 81:
		goto ai
	case 82:
		goto aj
	case 83:
		goto ak
	case 84:
		goto al
	case 85:
		goto am
	case 87:
		goto an
	case 88:
		goto ao
	case 91:
		goto ap
	case 94:
		goto aq
	case 95:
		goto ar
	case 109:
		goto as
	case 113:
		goto at
	case 114:
		goto e
	case 115:
		goto au
	case 116:
		goto av
	case 117:
		goto aw
	default:
	}
	switch l1 - 1500 {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	case 4:
		goto aB
	case 5:
		goto aC
	case 6:
		goto aD
	case 7:
		goto aE
	case 8:
		goto aF
	case 9:
		goto aG
	case 10:
		goto aH
	case 11:
		goto aI
	case 12:
		goto aJ
	case 13:
		goto aK
	case 14:
		goto aL
	case 15:
		goto e
	case 16:
		goto aM
	case 17:
		goto aN
	case 18:
		goto aO
	case 19:
		goto aP
	case 20:
		goto aQ
	case 21:
		goto aR
	case 22:
		goto aS
	case 23:
		goto aT
	case 24:
		goto aU
	case 25:
		goto aV
	case 26:
		goto aW
	case 27:
		goto aX
	case 28:
		goto aY
	case 29:
		goto aZ
	case 30:
		goto a0
	case 31:
		goto a1
	case 32:
		goto a2
	case 33:
		goto a3
	case 34:
		goto a4
	case 35:
		goto a5
	case 36:
		goto a6
	case 37:
		goto a7
	case 38:
		goto a8
	case 39:
		goto a9
	case 40:
		goto ba
	case 41:
		goto bb
	case 42:
		goto bc
	case 43:
		goto bd
	case 44:
		goto be
	case 45:
		goto bf
	case 46:
		goto bg
	case 47:
		goto bh
	case 48:
		goto bi
	case 49:
		goto bj
	case 50:
		goto bk
	case 51:
		goto bl
	case 52:
		goto bm
	case 53:
		goto bn
	case 54:
		goto bo
	case 55:
		goto bp
	case 56:
		goto bq
	case 57:
		goto br
	default:
	}
m:
	p = 8731345
p:
	a = p
a:
	q = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	*(*int32)(unsafe.Add(c, uint32(f))) = a
	if q != 0 {
		goto bs
	}
	r = 1
bt:
	if l1 == 32 {
		goto bu
	}
	s = 3
bv:
	if q != 0 {
		goto bw
	}
	t = 3
bx:
	j = 0
	m.StepsLeft = d - 1
	Fn12323(m, l0, r, l1, t, j, j, j, j, 9075588, f)
	c = m.M
	d = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	goto c
br:
	a = 8629644
	goto a
bq:
	a = 8401239
	goto a
bp:
	a = 8692800
	goto a
bo:
	a = 8692829
	goto a
bn:
	a = 8638609
	goto a
bm:
	a = 8785936
	goto a
bl:
	a = 8780576
	goto a
bk:
	a = 8461219
	goto a
bj:
	a = 8544162
	goto a
bi:
	a = 8631165
	goto a
bh:
	a = 8425707
	goto a
bg:
	a = 8544240
	goto a
bf:
	a = 8543967
	goto a
be:
	a = 8542598
	goto a
bd:
	a = 8392027
	goto a
bc:
	a = 8639732
	goto a
bb:
	a = 8426329
	goto a
ba:
	a = 8483731
	goto a
a9:
	a = 8640427
	goto a
a8:
	a = 8624791
	goto a
a7:
	a = 8728108
	goto a
a6:
	a = 8708779
	goto a
a5:
	a = 8773039
	goto a
a4:
	a = 8482815
	goto a
a3:
	a = 8595345
	goto a
a2:
	a = 8776508
	goto a
a1:
	a = 8390682
	goto a
a0:
	a = 8394906
	goto a
aZ:
	a = 8777938
	goto a
aY:
	a = 8752556
	goto a
aX:
	a = 8753998
	goto a
aW:
	a = 8724777
	goto a
aV:
	a = 8542193
	goto a
aU:
	a = 8394637
	goto a
aT:
	a = 8752580
	goto a
aS:
	a = 8624718
	goto a
aR:
	a = 8657400
	goto a
aQ:
	a = 8648207
	goto a
aP:
	a = 8501561
	goto a
aO:
	a = 8513014
	goto a
aN:
	a = 8395032
	goto a
aM:
	a = 8541830
	goto a
aL:
	a = 8632425
	goto a
aK:
	a = 8482748
	goto a
aJ:
	a = 8728551
	goto a
aI:
	a = 8482936
	goto a
aH:
	a = 8474501
	goto a
aG:
	a = 8543429
	goto a
aF:
	a = 8802958
	goto a
aE:
	a = 8509274
	goto a
aD:
	a = 8797621
	goto a
aC:
	a = 8393635
	goto a
aB:
	a = 8731536
	goto a
aA:
	a = 8536403
	goto a
az:
	a = 8724398
	goto a
ay:
	a = 8799195
	goto a
ax:
	a = 8545328
	goto a
s:
	a = 8552926
	goto a
A:
	a = 8667416
	goto a
av:
	a = 8392058
	goto a
au:
	a = 8516641
	goto a
e:
	a = 8446483
	goto a
at:
	a = 8803223
	goto a
ah:
	a = 8667077
	goto a
as:
	a = 8657499
	goto a
ar:
	a = 8603303
	goto a
am:
	a = 8639328
	goto a
al:
	a = 8804144
	goto a
o:
	a = 8446752
	goto a
n:
	a = 8390758
	goto a
ae:
	a = 9036474
	goto a
af:
	a = 8716543
	goto a
B:
	a = 9051838
	goto a
C:
	a = 9040023
	goto a
ad:
	a = 9038888
	goto a
ac:
	a = 8758864
	goto a
U:
	a = 8780768
	goto a
x:
	a = 9038905
	goto a
ai:
	a = 8709579
	goto a
R:
	a = 8780292
	goto a
Q:
	a = 8788888
	goto a
S:
	a = 8787634
	goto a
aq:
	a = 8779924
	goto a
T:
	a = 8459358
	goto a
aw:
	a = 8459498
	goto a
aj:
	a = 8780217
	goto a
ab:
	a = 9038875
	goto a
w:
	a = 8459437
	goto a
P:
	a = 8780371
	goto a
O:
	a = 8780409
	goto a
Y:
	a = 8780254
	goto a
N:
	a = 8780331
	goto a
M:
	a = 8596045
	goto a
X:
	a = 8596005
	goto a
L:
	a = 8595963
	goto a
ap:
	a = 8770943
	goto a
ak:
	a = 8788772
	goto a
K:
	a = 8596506
	goto a
J:
	a = 8700026
	goto a
W:
	a = 8717098
	goto a
I:
	a = 8715786
	goto a
ag:
	a = 9011724
	goto a
aa:
	a = 8659349
	goto a
Z:
	a = 8659500
	goto a
V:
	a = 8443253
	goto a
H:
	a = 8780474
	goto a
G:
	a = 8780444
	goto a
E:
	a = 8505900
	goto a
F:
	a = 8780550
	goto a
an:
	a = 8459395
	goto a
D:
	a = 8780521
	goto a
ao:
	a = 8569017
	goto a
z:
	a = 9038930
	goto a
y:
	a = 8716201
	goto a
v:
	a = 8655637
	goto a
u:
	a = 8655607
	goto a
t:
	a = 8446697
	goto a
l:
	a = 8543765
	goto a
r:
	a = 8682903
	goto a
q:
	a = 8681977
	goto a
bs:
	r = 5
	goto bt
bu:
	s = 2
	goto bv
bw:
	t = s
	goto bx
d:
	m.StepsLeft = d
	return
k:
	h = *(*int32)(unsafe.Add(c, uint32(g)+28))
	switch h - 1524 {
	case 0:
		goto by
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto f
	case 19:
		n = 2
		goto g
	default:
	}
	if h != 1500 {
		goto f
	}
by:
	G = *(*int32)(unsafe.Add(c, uint32(l0)+104))
	if G != 0 {
		goto bz
	}
	v = 1
bA:
	n = v
g:
	switch h - 1 {
	case 0:
		goto bB
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto bC
	case 3:
		goto bD
	case 4:
		goto bE
	case 5:
		w = 8681942
		goto bF
	case 6:
		goto bG
	case 7:
		goto bH
	case 8:
		goto bI
	case 17:
		goto bJ
	case 18:
		goto bK
	case 19:
		goto bL
	case 20:
		goto bM
	case 22:
		goto bN
	case 23:
		goto bO
	case 24:
		goto bP
	case 31:
		goto bQ
	case 32:
		goto bR
	case 33:
		goto bS
	case 35, 36:
		goto bT
	case 37:
		goto bU
	case 38:
		goto bV
	case 42:
		goto bW
	case 43:
		goto bX
	case 45:
		goto bY
	case 47:
		goto bZ
	case 48:
		goto b0
	case 49:
		goto b1
	case 50:
		goto b2
	case 51:
		goto b3
	case 53:
		goto b4
	case 54:
		goto b5
	case 55:
		goto b6
	case 56:
		goto b7
	case 58:
		goto b8
	case 59:
		goto b9
	case 60:
		goto ca
	case 61:
		goto cb
	case 63:
		goto cc
	case 66:
		goto cd
	case 68:
		goto ce
	case 69:
		goto cf
	case 70:
		goto cg
	case 72:
		goto ch
	case 73:
		goto ci
	case 74:
		goto cj
	case 77:
		goto ck
	case 78:
		goto cl
	case 79:
		goto cm
	case 80:
		goto cn
	case 81:
		goto co
	case 82:
		goto cp
	case 83:
		goto cq
	case 84:
		goto cr
	case 85:
		goto cs
	case 87:
		goto ct
	case 88:
		goto cu
	case 91:
		goto cv
	case 94:
		goto cw
	case 95:
		goto cx
	case 109:
		goto cy
	case 113:
		goto cz
	case 114:
		goto h
	case 115:
		goto cA
	case 116:
		goto cB
	case 117:
		goto cC
	default:
	}
	switch h - 1500 {
	case 0:
		goto cD
	case 1:
		goto cE
	case 2:
		goto cF
	case 3:
		goto cG
	case 4:
		goto cH
	case 5:
		goto cI
	case 6:
		goto cJ
	case 7:
		goto cK
	case 8:
		goto cL
	case 9:
		goto cM
	case 10:
		goto cN
	case 11:
		goto cO
	case 12:
		goto cP
	case 13:
		goto cQ
	case 14:
		goto cR
	case 15:
		goto h
	case 16:
		goto cS
	case 17:
		goto cT
	case 18:
		goto cU
	case 19:
		goto cV
	case 20:
		goto cW
	case 21:
		goto cX
	case 22:
		goto cY
	case 23:
		goto cZ
	case 24:
		goto c0
	case 25:
		goto c1
	case 26:
		goto c2
	case 27:
		goto c3
	case 28:
		goto c4
	case 29:
		goto c5
	case 30:
		goto c6
	case 31:
		goto c7
	case 32:
		goto c8
	case 33:
		goto c9
	case 34:
		goto da
	case 35:
		goto db
	case 36:
		goto dc
	case 37:
		goto dd
	case 38:
		goto de
	case 39:
		goto df
	case 40:
		goto dg
	case 41:
		goto dh
	case 42:
		goto di
	case 43:
		goto dj
	case 44:
		goto dk
	case 45:
		goto dl
	case 46:
		goto dm
	case 47:
		goto dn
	case 48:
		goto do
	case 49:
		goto dp
	case 50:
		goto dq
	case 51:
		goto dr
	case 52:
		goto ds
	case 53:
		goto dt
	case 54:
		goto du
	case 55:
		goto dv
	case 56:
		goto dw
	case 57:
		goto dx
	default:
	}
bC:
	w = 8731345
bF:
	b = w
b:
	i = 0
	*(*int32)(unsafe.Add(c, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(c, uint32(f)+16)) = b
	m.StepsLeft = d - 1
	Fn12323(m, l0, 8, h, n, i, i, i, i, 9075588, f+16)
	c = m.M
	d = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	goto c
f:
	n = 3
	goto g
bz:
	v = 2
	goto bA
dx:
	b = 8629644
	goto b
dw:
	b = 8401239
	goto b
dv:
	b = 8692800
	goto b
du:
	b = 8692829
	goto b
dt:
	b = 8638609
	goto b
ds:
	b = 8785936
	goto b
dr:
	b = 8780576
	goto b
dq:
	b = 8461219
	goto b
dp:
	b = 8544162
	goto b
do:
	b = 8631165
	goto b
dn:
	b = 8425707
	goto b
dm:
	b = 8544240
	goto b
dl:
	b = 8543967
	goto b
dk:
	b = 8542598
	goto b
dj:
	b = 8392027
	goto b
di:
	b = 8639732
	goto b
dh:
	b = 8426329
	goto b
dg:
	b = 8483731
	goto b
df:
	b = 8640427
	goto b
de:
	b = 8624791
	goto b
dd:
	b = 8728108
	goto b
dc:
	b = 8708779
	goto b
db:
	b = 8773039
	goto b
da:
	b = 8482815
	goto b
c9:
	b = 8595345
	goto b
c8:
	b = 8776508
	goto b
c7:
	b = 8390682
	goto b
c6:
	b = 8394906
	goto b
c5:
	b = 8777938
	goto b
c4:
	b = 8752556
	goto b
c3:
	b = 8753998
	goto b
c2:
	b = 8724777
	goto b
c1:
	b = 8542193
	goto b
c0:
	b = 8394637
	goto b
cZ:
	b = 8752580
	goto b
cY:
	b = 8624718
	goto b
cX:
	b = 8657400
	goto b
cW:
	b = 8648207
	goto b
cV:
	b = 8501561
	goto b
cU:
	b = 8513014
	goto b
cT:
	b = 8395032
	goto b
cS:
	b = 8541830
	goto b
cR:
	b = 8632425
	goto b
cQ:
	b = 8482748
	goto b
cP:
	b = 8728551
	goto b
cO:
	b = 8482936
	goto b
cN:
	b = 8474501
	goto b
cM:
	b = 8543429
	goto b
cL:
	b = 8802958
	goto b
cK:
	b = 8509274
	goto b
cJ:
	b = 8797621
	goto b
cI:
	b = 8393635
	goto b
cH:
	b = 8731536
	goto b
cG:
	b = 8536403
	goto b
cF:
	b = 8724398
	goto b
cE:
	b = 8799195
	goto b
cD:
	b = 8545328
	goto b
bI:
	b = 8552926
	goto b
bQ:
	b = 8667416
	goto b
cB:
	b = 8392058
	goto b
cA:
	b = 8516641
	goto b
h:
	b = 8446483
	goto b
cz:
	b = 8803223
	goto b
cn:
	b = 8667077
	goto b
cy:
	b = 8657499
	goto b
cx:
	b = 8603303
	goto b
cs:
	b = 8639328
	goto b
cr:
	b = 8804144
	goto b
bE:
	b = 8446752
	goto b
bD:
	b = 8390758
	goto b
ck:
	b = 9036474
	goto b
cl:
	b = 8716543
	goto b
bR:
	b = 9051838
	goto b
bS:
	b = 9040023
	goto b
cj:
	b = 9038888
	goto b
ci:
	b = 8758864
	goto b
ca:
	b = 8780768
	goto b
bN:
	b = 9038905
	goto b
co:
	b = 8709579
	goto b
b7:
	b = 8780292
	goto b
b6:
	b = 8788888
	goto b
b8:
	b = 8787634
	goto b
cw:
	b = 8779924
	goto b
b9:
	b = 8459358
	goto b
cC:
	b = 8459498
	goto b
cp:
	b = 8780217
	goto b
ch:
	b = 9038875
	goto b
bM:
	b = 8459437
	goto b
b5:
	b = 8780371
	goto b
b4:
	b = 8780409
	goto b
ce:
	b = 8780254
	goto b
b3:
	b = 8780331
	goto b
b2:
	b = 8596045
	goto b
cd:
	b = 8596005
	goto b
b1:
	b = 8595963
	goto b
cv:
	b = 8770943
	goto b
cq:
	b = 8788772
	goto b
b0:
	b = 8596506
	goto b
bZ:
	b = 8700026
	goto b
cc:
	b = 8717098
	goto b
bY:
	b = 8715786
	goto b
cm:
	b = 9011724
	goto b
cg:
	b = 8659349
	goto b
cf:
	b = 8659500
	goto b
cb:
	b = 8443253
	goto b
bX:
	b = 8780474
	goto b
bW:
	b = 8780444
	goto b
bU:
	b = 8505900
	goto b
bV:
	b = 8780550
	goto b
ct:
	b = 8459395
	goto b
bT:
	b = 8780521
	goto b
cu:
	b = 8569017
	goto b
bP:
	b = 9038930
	goto b
bO:
	b = 8716201
	goto b
bL:
	b = 8655637
	goto b
bK:
	b = 8655607
	goto b
bJ:
	b = 8446697
	goto b
bB:
	b = 8543765
	goto b
bH:
	b = 8682903
	goto b
bG:
	b = 8681977
	goto b
}
func Fn12421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, r, g, l, n, s, i, e, t, u, v, w, o, x, y int32
	var z, A, c, B, d, C, j, D, E, k, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, p, T, U, V, W, f int32
	_, _, _, _, _ = D, G, L, P, R
	h = 0
	if l1 == h {
		goto h
	}
	if l2 != 0 {
		i = h
		e = h
		goto e
	}
	if l0 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if q == 13 {
		g = 4
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if r == 0 {
		goto f
	}
	g = 0
g:
	l = 1
	n = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if n == 0 {
		i = g
		e = l
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(n)+4))
	i = g | base.B2i32(s == 2)
	e = l
e:
	if l1 == 0 {
		goto i
	}
	if e != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if 1 < uint32(v-3) {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if w != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if o == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	z = Fn12620(m, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
c:
	m.StepsLeft = a
	return f
h:
	m.StepsLeft = a
	return 0
f:
	g = 2
	goto g
i:
	m.StepsLeft = a - 1
	t = Fn12620(m, 9104388)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		f = t
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	c = Fn12133(m, 50)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
l:
	f = 0
	goto c
j:
	m.StepsLeft = a - 1
	x = Fn12620(m, 9104388)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
	goto c
k:
	d = l1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch C - 3 {
	case 0, 1:
		goto n
	case 2:
		goto o
	default:
	}
b:
	p = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if p != 0 {
		d = p
		goto m
	}
	m.StepsLeft = a - 1
	T = Fn12135(m, c)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12136(m, c)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = T
	goto c
p:
	m.StepsLeft = a - 1
	Fn12136(m, c)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto l
o:
	if e == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	L = Fn12146(m, c, 9040153, 1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	P = Fn12147(m, c, O)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn12146(m, c, 8948209, 1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
n:
	j = *(*int32)(unsafe.Add(b, uint32(d)+40))
	if j == 0 {
		goto b
	}
	if e == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	k = Fn12584(m, j, i)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	G = Fn12147(m, c, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	m.T0[I].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = a - 1
	D = Fn12147(m, c, j)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = a - 1
	Fn12419(m, c, d)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12637(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = 8835577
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
	Fn12945(m, c+12, l0, g)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	J = Fn12634(m, ac, 8448950)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = J
	m.StepsLeft = a - 1
	K = Fn12634(m, J, 9098122)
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
	Fn12936(m, l0, 2, w, g, k, K, l3, k, k, k)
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
	ag = *(*int32)(unsafe.Add(b, _consts[6]))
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
	Fn12945(m, c+8, l0, g)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	G = Fn12634(m, V, 8448832)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = G
	m.StepsLeft = a - 1
	H = Fn12634(m, G, 9098122)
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
	Fn12936(m, l0, 2, v, g, h, H, h, h, h, h)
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
	Z = *(*int32)(unsafe.Add(b, _consts[6]))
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
func Fn13203(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, e, z, k, f, o, A, B, l, C, D, E, F, p, G int32
	var H, I, J, g, q, r, s, K, t, u, L, n, N, O, v, w int32
	var h, P, Q, R, i, x, S, d int32
	var j float64
	c = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch y - 1 {
	case 0, 8:
		goto e
	default:
		d = c
	}
b:
	m.StepsLeft = b
	return d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == 0 {
		d = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z <= 0 {
		d = c
		goto b
	}
	k = 0
	f = c
	o = c
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A+k)))
	m.StepsLeft = b - 1
	l = Fn12455(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto h
	}
c:
	i = f
d:
	x = o + 1
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if x < S {
		k = k + 4
		f = i
		o = x
		goto f
	}
	d = i
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	D = Fn13207(m, l0, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13180(m, l0, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13208(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J != 0 {
		d = p
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < g {
		goto i
	}
	n = p
j:
	j = *(*float64)(unsafe.Add(a, uint32(n)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn13181(m, N, n)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if base.F64_eq(j, j) != 0 {
		goto k
	}
	if l3 != 0 {
		goto l
	}
	w = f
m:
	i = w
	goto d
i:
	q = 1
	r = g - q
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != q {
		goto n
	}
	t = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	u = s + r<<2
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	n = L
	goto j
n:
	K = *(*int32)(unsafe.Add(a, uint32(s+g<<2-8)))
	t = K
	goto o
k:
	if l3 != 0 {
		goto p
	}
	v = base.F64_ne(l2, j)
q:
	if v != 0 {
		i = f
		goto d
	}
	m.StepsLeft = b
	return 1
p:
	v = base.F64_eq(l2, j)
	goto q
l:
	w = 1
	goto m
h:
	P = *(*int32)(unsafe.Add(a, uint32(h)+132))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+128))
	m.StepsLeft = b - 1
	Fn12200(m, P, 0, Q, 12, h+136)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13219(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, f, e, g, p, C, h, D, E, i, F, w, q, r, x, G int32
	var y, j, H, I, J, K, s, L, k, t, N, l, O, n, P, z int32
	var u, v, A, Q, B, o, R, b int32
	d = 0
	if l0 == d {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		b = d
		goto a
	}
	if l1 == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if L == l1 {
		goto g
	}
	if s == l1 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 20 < uint32(k) {
		b = d
		goto a
	}
	if int32(1)<<(uint(k)%32)&1823226 != 0 {
		goto h
	}
	if k == 2 {
		goto e
	}
	if k != 18 {
		b = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if N != 18 {
		b = t
		goto a
	}
b:
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return b
e:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = R
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l == 0 {
		b = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if O != 1 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if P == 32 {
		b = d
		goto a
	}
	z = 8452957
	if n == z {
		goto j
	}
	if n == 0 {
		goto k
	}
	u = n
	v = z
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if A != Q {
		goto m
	}
	B = 1
	if A != 0 {
		u = u + B
		v = v + B
		goto l
	}
	o = 1
c:
	if o != 0 {
		b = d
		goto a
	}
	goto e
f:
	e = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e == 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 20 < uint32(g) {
		b = d
		goto a
	}
	if int32(1)<<(uint(g)%32)&1823226 == 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if h == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if E != 1 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if F == 32 {
		b = d
		goto a
	}
	w = 8452957
	if i == w {
		goto q
	}
	if i == 0 {
		goto r
	}
	q = i
	r = w
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if x != G {
		goto t
	}
	y = 1
	if x != 0 {
		q = q + y
		r = r + y
		goto s
	}
	j = 1
d:
	if j != 0 {
		b = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	m.StepsLeft = c
	return J
u:
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = c
	return K
n:
	if g == 2 {
		goto u
	}
	if g != 18 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if C == 18 {
		goto b
	}
	b = p
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = c
	return D
p:
	m.StepsLeft = c
	return h
q:
	j = 1
	goto d
r:
	j = 0
	goto d
t:
	j = 0
	goto d
g:
	m.StepsLeft = c
	return s
i:
	m.StepsLeft = c
	return l
j:
	o = 1
	goto c
k:
	o = 0
	goto c
m:
	o = 0
	goto c
}
func Fn13413(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn13389(m, l0, l1, c)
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
	Fn13313(m, l0, 8755965)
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
	Fn13313(m, l0, 8656415)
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
	k = Fn26287(m, l2)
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
	Fn13398(m, l0, c+88, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 1950701684
	i = 0
	m.StepsLeft = b - 1
	F = Fn13883(m, i, i, i)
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
	I = Fn13883(m, H, c+92, 4)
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
	Fn13398(m, l0, c+88, 4)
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
	Fn13398(m, l0, c, e)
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
	N = Fn13883(m, L, c, e)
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
	Fn13398(m, l0, l2, d)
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
	R = Fn13883(m, Q, l2, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = R
d:
	goto o
r:
	v = base.B2i32(t&u != u)
	goto s
}
func Fn13488(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, j, t, k, l, u, v, n, E, d, w, x, b, e, F, f int32
	var o, G, p, i, y, z, A, B, H, I, q, J, C, K, D, r int32
	var L, s int32
	var N, g int64
	h = l2
	N = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(N) <= uint64(l1) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t&2 != 0 {
		goto e
	}
	if t&8 != 0 {
		goto f
	}
	if h == 0 {
		goto a
	}
	if 3 <= uint32(h-257) {
		goto g
	}
	u = 8291
h:
	v = u
i:
	if v != 0 {
		goto a
	}
	n = l0 + 8
	if n != 0 {
		goto j
	}
k:
	m.StepsLeft = c
	return -1
d:
	j = l0 + 8
	if j != 0 {
		goto l
	}
m:
	m.StepsLeft = c
	return -1
l:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 18
	goto m
e:
	k = l0 + 8
	if k != 0 {
		goto n
	}
o:
	m.StepsLeft = c
	return -1
n:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = 25
	goto o
f:
	l = l0 + 8
	if l != 0 {
		goto p
	}
q:
	m.StepsLeft = c
	return -1
p:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = 34
	goto q
a:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d = E + base.I32_wrap_i64(l1)<<4
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w != 0 {
		f = w
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	b = Fn26300(m, 112)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	if b != 0 {
		f = b
		goto b
	}
t:
	s = l0 + 8
	if s != 0 {
		goto u
	}
v:
	m.StepsLeft = c
	return -1
g:
	if h != 1 {
		u = 0
		goto h
	}
	v = 8289
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 24
	goto k
b:
	if l3 == 0 {
		y = 0
		goto c
	}
	o = 0
	m.StepsLeft = c - 1
	G = Fn26287(m, l3)
	a = m.M
	c = m.StepsLeft
	p = G + 1
	m.StepsLeft = c - 1
	i = Fn26300(m, p)
	a = m.M
	c = m.StepsLeft
	if base.B2i32(i == o)|base.B2i32(p == o) == o {
		goto w
	}
x:
	if i != 0 {
		y = i
		goto c
	}
	goto t
r:
	if x != 0 {
		goto y
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 656191
	*(*int64)(unsafe.Add(a, uint32(b))) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	m.StepsLeft = c - 1
	Fn1645(m, b+52)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2118778880
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(e)
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = g
z:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto s
y:
	base.MemoryCopy(m, b, x, int32(112))
	goto z
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+92)) = uint16(h)
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z | 64
	if z&128 != 0 {
		goto A
	}
B:
	if l3 != 0 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != 0 {
		goto D
	}
	D = 0
E:
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+96)) = D
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = L & -129
	m.StepsLeft = c
	return 0
w:
	base.MemoryCopy(m, i, l3, p)
	goto x
A:
	A = *(*int32)(unsafe.Add(a, uint32(f)+96))
	m.StepsLeft = c - 1
	B = Fn26287(m, A)
	a = m.M
	c = m.StepsLeft
	if B != 0 {
		goto F
	}
G:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+96))
	m.StepsLeft = c - 1
	Fn26301(m, I)
	a = m.M
	c = m.StepsLeft
	goto B
F:
	base.MemoryFill(m, A, int32(0), B)
	goto G
C:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+96)) = y
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = J | 128
	m.StepsLeft = c
	return 0
D:
	K = *(*int32)(unsafe.Add(a, uint32(C)+96))
	D = K
	goto E
u:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = 14
	goto v
}
func Fn13564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, d, e, f, h, i, B, j, C, k, l, D, n, o, E int32
	var F, G, H, p, q, g, I, J, r, K, s, t, L, u, v, N int32
	var O, P int32
	var w, x, y, z int64
	A = m.G0
	c = A - 16
	m.G0 = c
	if l3 == 0 {
	} else {
		if l1 != 0 {
			d = l1
			e = l2
			w = l3
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				f = l0 + 8
				h = *(*int32)(unsafe.Add(a, uint32(f)))
				i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
				*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(i)
				B = *(*int32)(unsafe.Add(a, uint32(l0)))
				j = c + 14
				m.StepsLeft = b - 1
				C = Fn13882(m, B^-1, j, 1)
				a = m.M
				b = m.StepsLeft
				k = -1
				l = C ^ k
				*(*int32)(unsafe.Add(a, uint32(l0))) = l
				D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				n = 1
				o = (D+l&255)*134775813 + n
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
				E = int32(uint32(o) >> 24)
				*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(E)
				F = *(*int32)(unsafe.Add(a, uint32(f)))
				m.StepsLeft = b - 1
				G = Fn13882(m, F^k, j, n)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(f))) = G ^ -1
				H = i ^ int32(uint32((h|2)*(h&65533^3))>>8)
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
				p = 1
				x = w - 1
				if x != 0 {
					d = d + p
					e = e + p
					w = x
					continue
				}
				break
				break
			}
		} else {
			q = l0 + 8
			g = l2
			y = l3
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				I = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(I)
				J = *(*int32)(unsafe.Add(a, uint32(l0)))
				r = c + 15
				m.StepsLeft = b - 1
				K = Fn13882(m, J^-1, r, 1)
				a = m.M
				b = m.StepsLeft
				s = -1
				t = K ^ s
				*(*int32)(unsafe.Add(a, uint32(l0))) = t
				L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				u = 1
				v = (L+t&255)*134775813 + u
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
				N = int32(uint32(v) >> 24)
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(N)
				O = *(*int32)(unsafe.Add(a, uint32(q)))
				m.StepsLeft = b - 1
				P = Fn13882(m, O^s, r, u)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(q))) = P ^ -1
				z = y - 1
				if base.B2i32(z == 0) == 0 {
					g = g + 1
					y = z
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn13565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, i, d, C, D, j, E, k, l, F, n, o, G, H, I int32
	var e, J, f, g, h, K, p, L, q, N, r, s, O, t, u, P int32
	var Q, R, v, w int32
	var x, y, z, A int64
	B = m.G0
	c = B - 16
	m.G0 = c
	if l3 == 0 {
	} else {
		if l1 == 0 {
			i = l0 + 8
			d = l2
			x = l3
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(C)
				D = *(*int32)(unsafe.Add(a, uint32(l0)))
				j = c + 15
				m.StepsLeft = b - 1
				E = Fn13882(m, D^-1, j, 1)
				a = m.M
				b = m.StepsLeft
				k = -1
				l = E ^ k
				*(*int32)(unsafe.Add(a, uint32(l0))) = l
				F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				n = 1
				o = (F+l&255)*134775813 + n
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
				G = int32(uint32(o) >> 24)
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(G)
				H = *(*int32)(unsafe.Add(a, uint32(i)))
				m.StepsLeft = b - 1
				I = Fn13882(m, H^k, j, n)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(i))) = I ^ -1
				y = x - 1
				if base.B2i32(y == 0) == 0 {
					d = d + 1
					x = y
					continue
				}
				break
				break
			}
		} else {
			e = l0 + 8
			J = *(*int32)(unsafe.Add(a, uint32(e)))
			f = l1
			g = l2
			z = l3
			h = J
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
				p = K ^ int32(uint32((h|2)*(h&65533^3))>>8)
				*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(p)
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(p)
				L = *(*int32)(unsafe.Add(a, uint32(l0)))
				q = c + 15
				m.StepsLeft = b - 1
				N = Fn13882(m, L^-1, q, 1)
				a = m.M
				b = m.StepsLeft
				r = -1
				s = N ^ r
				*(*int32)(unsafe.Add(a, uint32(l0))) = s
				O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				t = 1
				u = (O+s&255)*134775813 + t
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
				P = int32(uint32(u) >> 24)
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(P)
				Q = *(*int32)(unsafe.Add(a, uint32(e)))
				m.StepsLeft = b - 1
				R = Fn13882(m, Q^r, q, t)
				a = m.M
				b = m.StepsLeft
				v = R ^ -1
				*(*int32)(unsafe.Add(a, uint32(e))) = v
				w = 1
				A = z - 1
				if A != 0 {
					f = f + w
					g = g + w
					z = A
					h = v
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn13802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, b, g, e, h, i, r, c, j, k, l, n, o, p, f, q int32
	var s int32
	if uint32(l3) < 2 {
		goto c
	}
	if uint32(l2) <= 1119 {
		goto d
	}
	if uint32(l2+-8192) < 1616 {
		goto e
	}
	if uint32(l2-12288) < 560 {
		goto f
	}
	if uint32(l2-19968) < 20208 {
		goto g
	}
	if uint32(l2-40448) < 432 {
		goto h
	}
	if 239 < uint32(l2-65280) {
		goto i
	}
	a = -16320
	b = 24281088
a:
	g = b + int32(uint32(l2)>>2)&1073741820 + a
	if g != 0 {
		e = g
		goto b
	}
	return -1
c:
	return -2
b:
	h = int32(1) << (uint(l2&15) % 32)
	i = int32(*(*uint16)(unsafe.Add(d, uint32(e)+2)))
	if h&i == 0 {
		goto j
	}
	r = int32(*(*uint16)(unsafe.Add(d, uint32(e))))
	c = 1
	j = i & (h - c)
	k = int32(uint32(j)>>(uint(c)%32))&5461 + j&21845
	l = 2
	n = int32(uint32(k)>>(uint(l)%32))&4915 + k&13107
	o = 1799
	p = int32(uint32(n)>>4)&o + n&o
	f = 8
	q = int32(*(*uint16)(unsafe.Add(d, uint32(r<<(uint(c)%32)+(p&15+int32(uint32(p)>>(uint(f)%32)))<<(uint(c)%32))+uint32(_consts[80]))))
	s = q<<(uint(f)%32) | int32(uint32(q)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(d, uint32(l1))) = uint16(s)
	return l
d:
	e = int32(uint32(l2)>>2)&1073741820 + 24275072
	goto b
e:
	a = -2048
	b = 24275360
	goto a
f:
	a = -3072
	b = 24275776
	goto a
g:
	a = -4992
	b = 24275920
	goto a
h:
	a = -10112
	b = 24280976
	goto a
i:
	return -1
j:
	return -1
}
func Fn13964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l3
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p != 47 {
		goto c
	}
d:
	m.StepsLeft = c - 1
	Fn13965(m, b+4172, l1)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+k))) = uint8(A)
	if 2 <= k {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 48965
	*(*int32)(unsafe.Add(a, uint32(b))) = 8720867
	l = 14
	m.StepsLeft = c - 1
	Fn13921(m, l, 8838205, b)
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
	q = *(*int32)(unsafe.Add(a, _consts[85]))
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
	Fn13965(m, b+4172, b - -64)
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8964841
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 48959
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8720867
	f = 14
	m.StepsLeft = c - 1
	Fn13921(m, f, 8838205, b+48)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[49]))
	g = *(*int32)(unsafe.Add(a, _consts[53]))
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
	u = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[54]))))
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.StepsLeft = c - 1
	w = Fn26171(m, u+57620024, v)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b+32))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8755247
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48959
	m.StepsLeft = c - 1
	Fn13921(m, 14, 8533197, b+16)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = f
	goto b
h:
	h = 75681764
	*(*int32)(unsafe.Add(a, _consts[53])) = h
	i = h
	goto i
j:
	j = d
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	if D != 0 {
		goto m
	}
	n = 0
n:
	e = n
	goto b
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	if B == 0 {
		goto l
	}
	goto f
m:
	n = 512
	goto n
}
func Fn14038(m *base.Module, l0 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[87]))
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
	i = Fn14027(m, l0, h, h)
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
	k = 8589
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = k
d:
	l = *(*int32)(unsafe.Add(a, _consts[88]))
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
	Fn14230(m, l0)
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
	Fn14230(m, l0)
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
	K = Fn14034(m, l0, 1)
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
	B = Fn14027(m, l0, n, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14230(m, l0)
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
	v = Fn14034(m, l0, 0)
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
	j = 8590
q:
	k = j
	goto m
p:
	j = 8589
	goto q
}
func Fn14103(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ax, o, v, ay, W, p, X, w, Y, x, y, Z, q, aa, ab, z int32
	var A, B, ac, ad, d, C, r, f, h, ae, az, D, E, i, g, s int32
	var aA, F, e, t, aB, G, H, I, af, ag, ah, ai, k, J, aj, aC int32
	var aD, ak, j, al, u, K, L, N, aE, aF, O, am, an, P, ao, aG int32
	var Q, R, l, aH int32
	var c float64
	var n, ap, S, aq, T, ar, U, as, at, au, av, V, aw int64
	ax = m.G0
	o = ax - 16
	m.G0 = o
	m.StepsLeft = a - 1
	v = Fn14104(m, l0, o+8)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto k
	}
	W = 0
	if base.B2i32(v <= W)|v&16 == W {
		goto l
	}
m:
	m.G0 = o + 16
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a
	return
l:
	c = *(*float64)(unsafe.Add(b, uint32(o)+8))
	if v&2 != 0 {
		goto c
	}
	if base.F64_lt(c, float64(-9.223372036854775e+18)) != 0 {
		n = int64(-9223372036854775807 - 1)
		goto d
	}
	if base.F64_gt(c, float64(9.223372036854775e+18)) != 0 {
		n = 9223372036854775807
		goto d
	}
	n = base.I64_trunc_sat_f64_s(c)
d:
	if (base.B2i32(base.I64_reinterpret_f64(c) != base.I64_reinterpret_f64(base.F64_convert_i64_s(n)))|base.B2i32(uint64(n-2251799813685248) < 18442240474082181120))&base.F64_ne(c, float64(0)) == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
	Y = 0
	ap = 0
	x = 1
	if w == x {
		goto o
	}
	y = 3 - w
	Z = X & -2
	if Z <= y {
		A = y
		B = Y
		goto e
	}
	q = y
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(p+q))))
	ab = base.B2i32(aa != 0)
	if aa != 0 {
		A = q
		B = ab
		goto e
	}
	z = q + 2
	if z < Z {
		q = z
		goto p
	}
	A = z
	B = ab
e:
	ac = 1
	ad = A ^ ac
	d = 2
	C = B
	r = p + w&ac
q:
	f = p + ad
	if uint32(f) <= uint32(r) {
		i = r
		g = x
		goto f
	}
	h = r
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(ae)+uint32(_consts[89]))))
	if az&1 != 0 {
		goto s
	}
	switch ae - 43 {
	case 0:
		goto t
	default:
		E = h
	case 2:
		goto u
	}
g:
	i = E
	g = x
f:
	if uint32(f) <= uint32(i) {
		e = i
		goto h
	}
	s = i
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aA != 48 {
		e = s
		goto h
	}
	F = s + d
	if uint32(F) < uint32(f) {
		s = F
		goto v
	}
	e = F
h:
	if uint32(f) <= uint32(e) {
		goto w
	}
	t = 0
	S = ap
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*int8)(unsafe.Add(b, uint32(t+e))))
	G = aB - 48
	if uint32(G) <= 9 {
		goto y
	}
	I = t
	T = S
z:
	af = base.B2i32(uint32(G) < 10)
	if 0 <= T {
		ag = af
		ah = I
		U = T
		goto i
	}
	if g != 0 {
		goto A
	}
	ar = int64(-9223372036854775807 - 1)
B:
	ai = af
	k = I
	at = ar
C:
	*(*int64)(unsafe.Add(b, uint32(l0))) = at
	if k|base.B2i32(i != e) == 0 {
		goto D
	}
	if ai|C != 0 {
		j = C
		goto b
	}
	J = k + e
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = 1
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(aC)+uint32(_consts[89]))))
	if aD&aj == 0 {
		j = aj
		goto b
	}
	ak = J + d
	if uint32(ak) < uint32(f) {
		J = ak
		goto E
	}
	j = 0
b:
	al = d * 19
	if uint32(k) < uint32(al) {
		P = j
		goto j
	}
	if uint32(al) < uint32(k) {
		goto F
	}
	u = 0
	K = e
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[90]))))
	aE = base.B2i32(L != N)
	if aE == 0 {
		goto H
	}
I:
	if L != N {
		goto J
	}
	aF = int32(*(*int8)(unsafe.Add(b, uint32(e+d*18))))
	O = aF - 56
K:
	if O < 0 {
		P = j
		goto j
	}
	if g != 0 {
		goto L
	}
	au = int64(-9223372036854775807 - 1)
M:
	*(*int64)(unsafe.Add(b, uint32(l0))) = au
	if g != 0 {
		goto N
	}
	am = j
O:
	if O != 0 {
		goto P
	}
	an = am
Q:
	P = an
j:
	ao = P
R:
	if ao != 0 {
		goto c
	}
S:
	aG = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	l = aG | 4
a:
	aH = l & 65533
	*(*uint16)(unsafe.Add(b, uint32(l0)+16)) = uint16(aH)
	goto m
c:
	*(*float64)(unsafe.Add(b, uint32(l0))) = c
	Q = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	R = Q | 8
	if l1 == 0 {
		l = R
		goto a
	}
	if Q&32 == 0 {
		goto T
	}
U:
	l = Q&-3520 | 4
	goto a
n:
	*(*int64)(unsafe.Add(b, uint32(l0))) = n
	goto S
o:
	ad = X
	d = 1
	C = Y
	r = p
	goto q
s:
	D = h + d
	if uint32(D) < uint32(f) {
		h = D
		goto r
	}
	E = D
	goto g
t:
	E = h + d
	goto g
u:
	i = h + d
	g = 0
	goto f
i:
	if g != 0 {
		goto V
	}
	as = 0 - U
W:
	ai = ag
	k = ah
	at = as
	goto C
w:
	ag = 1
	ah = 0
	U = ap
	goto i
y:
	aq = base.I64_extend_i32_u(G) + S*10
	H = t + d
	if uint32(e+H) < uint32(f) {
		t = H
		S = aq
		goto x
	}
	I = H
	T = aq
	goto z
A:
	ar = 9223372036854775807
	goto B
V:
	as = U
	goto W
D:
	j = -1
	goto b
F:
	if g != 0 {
		goto X
	}
	av = int64(-9223372036854775807 - 1)
Y:
	*(*int64)(unsafe.Add(b, uint32(l0))) = av
	ao = 2
	goto R
H:
	if uint32(u) < 17 {
		u = u + 1
		K = K + d
		goto G
	}
	goto I
J:
	O = (base.I32_extend8_s(L) - base.I32_extend8_s(N)) * 10
	goto K
L:
	au = 9223372036854775807
	goto M
N:
	am = 3
	goto O
P:
	an = 2
	goto Q
X:
	av = 9223372036854775807
	goto Y
T:
	if base.F64_ne(c, base.F64_trunc(c))|base.F64_gt(base.F64_abs(c), float64(9.223372036854775e+18)) != 0 {
		l = R
		goto a
	}
	V = base.I64_trunc_sat_f64_s(c)
	aw = 0
	if base.B2i32(18446744073709551613 < uint64(V+9223372036854775807))|base.B2i32(V == aw)&base.B2i32(base.I64_reinterpret_f64(c) < aw) != 0 {
		l = R
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = V
	goto U
}
func Fn14108(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, o, f, p, q, G, r, s, d, H, t, u, v, w, I, J int32
	var g, h, i, x, K, L, y, z, A, B, e, C, N, O, j, k int32
	var l, D, P, Q, E, F, n int32
	c = 0
	if l1 == c {
		d = c
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == 0 {
		d = c
		goto b
	}
	f = l1 + 1
	p = o
	q = c
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p&255)+uint32(_consts[91]))))
	r = G + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if s != 0 {
		f = f + 1
		p = s
		q = r
		goto e
	}
	d = r
b:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+34)))
	t = d & 255
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d&15)+64)))
	w = u + v*12
	I = int32(*(*uint8)(unsafe.Add(a, uint32(w)+7)))
	if t != I {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	g = l1
	h = J
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i == x {
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[91]))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[91]))))
	if K != L {
		goto c
	}
h:
	y = 1
	g = g + y
	h = h + y
	goto f
a:
	m.StepsLeft = b
	return n
c:
	z = 1
	A = base.I32_extend16_s(H)
	if A <= z {
		goto i
	}
	B = A
j:
	e = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = u + e*12
	N = int32(*(*uint8)(unsafe.Add(a, uint32(C)+7)))
	if N != t {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	j = l1
	k = O
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if l == D {
		goto m
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[91]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[91]))))
	if P != Q {
		goto d
	}
n:
	E = 1
	j = j + E
	k = k + E
	goto l
g:
	if i != 0 {
		goto h
	}
	n = v
	goto a
i:
	B = z
	goto j
o:
	n = -1
	goto a
d:
	F = e + 1
	if F != B {
		e = F
		goto k
	}
	goto o
m:
	if l != 0 {
		goto n
	}
	n = e
	goto a
}
func Fn14385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, f, B, g, c, e, n, o, p, h, i, q, C, D, r, j int32
	var s, t, E, u, F, k, l, G, v, H, I, J, w, K, L, N int32
	var O, P, x, d, Q, R, S, T, y, z int32
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	f = l4 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	g = l2 + B
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if c == e {
		goto c
	}
	u = c - e
	F = base.B2i32(7 < uint32(e))
	if F&base.B2i32(8 <= uint32(c)) != 0 {
		d = u
		goto a
	}
	if 7 < uint32(c) {
		goto d
	}
	k = u
e:
	if 7 < uint32(e) {
		goto f
	}
	l = k
g:
	if l <= 0 {
		goto h
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if G < 0 {
		goto i
	}
	v = l
j:
	d = v
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if T != 0 {
		goto k
	}
	y = d
l:
	z = y
m:
	m.StepsLeft = b
	return z
h:
	P = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if P < 0 {
		goto n
	}
	x = k
o:
	d = x
	goto a
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+28))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I)+6)))
	if uint32(J) < 2 {
		z = 0
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K == 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	N = Fn14309(m, l3, l2, w, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto r
	}
	m.StepsLeft = b
	return N
c:
	if uint32((c-7)&255) < 250 {
		goto b
	}
	n = 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))))
	if uint32(o) <= uint32(n) {
		goto s
	}
	p = o
t:
	h = g
	i = f
	q = p
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = C - D
	if r == 0 {
		goto v
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 0 <= base.I32_extend8_s(t^E) {
		d = r
		goto a
	}
	d = t>>7 | 1
	goto a
s:
	p = n
	goto t
v:
	j = 1
	s = q - j
	if s != 0 {
		h = h + j
		i = i + j
		q = s
		goto u
	}
	goto b
d:
	k = -1
	goto e
f:
	l = 1
	goto g
i:
	v = -1
	goto j
p:
	m.StepsLeft = b - 1
	Fn14323(m, l5, l4, w)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 1
		goto q
	}
r:
	m.StepsLeft = b
	return 0
n:
	x = 1
	goto o
k:
	y = 0 - d
	goto l
}
func Fn14409(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, h, t, u, v, d, w, x, y, z, A, e int32
	var B, C, D, f, E, F, i, G, c int32
	var j, k, l, n, g int64
	_ = C
	o = *(*int32)(unsafe.Add(a, _consts[93]))
	if o == 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, _consts[94]))
	if r != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	i = m.T0[F].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto b
	}
c:
	m.StepsLeft = b
	return 7
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	p = Fn13931(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	s = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	h = m.T0[s].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(u) <= 23 {
		goto h
	}
i:
	j = *(*int64)(unsafe.Add(a, _consts[98]))
	if j <= 0 {
		goto d
	}
	k = int64(*(*uint32)(unsafe.Add(a, _consts[99])))
	l = base.I64_extend_i32_s(h)
	if j-l <= k {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
d:
	v = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	d = m.T0[v].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[99]))
	e = y + A
	*(*int32)(unsafe.Add(a, _consts[99])) = e
	B = *(*int32)(unsafe.Add(a, _consts[102]))
	if uint32(B) < uint32(e) {
		goto k
	}
l:
	C = 75669876
	D = *(*int32)(unsafe.Add(a, _consts[103]))
	f = D + 1
	*(*int32)(unsafe.Add(a, _consts[103])) = f
	E = *(*int32)(unsafe.Add(a, _consts[104]))
	if uint32(f) <= uint32(E) {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = f
	c = d
	goto b
h:
	*(*int32)(unsafe.Add(a, _consts[97])) = 24
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[100])) = 1
	n = *(*int64)(unsafe.Add(a, _consts[105]))
	if base.B2i32(n == 0)|base.B2i32(k < n-l) != 0 {
		goto d
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[102])) = e
	goto l
}
func Fn14428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, l, u, n, o, e, v, w, x, p, q, b, y, z, A int32
	var B, C, D, E, f, g, d, F, h, G, i, j, r, s int32
	var t int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l3 - 13 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	p = l1 + 8
	if uint32(c) <= uint32(p) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = q + l1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if B != 0 {
		i = 0
		j = 0
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	f = C<<16 | D<<24 | E<<8
	g = p + q
	d = 9
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = f | F
	t = base.I64_extend_i32_u(d) + (base.I64_extend_i32_u(h) + base.I64_extend_i32_u(l1))
	if uint64(t) <= uint64(base.I64_extend_i32_u(c)) {
		i = d
		j = h
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(c-G)) < uint64(t) {
		goto b
	}
	i = d
	j = h
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	return i
a:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	return s
b:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	return r
f:
	n = l1 + 4
	if uint32(c) <= uint32(n) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = o + l1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	f = v<<16 | w<<24 | x<<8
	g = n + o
	d = 5
	goto d
e:
	k = l1 + 2
	if uint32(c) <= uint32(k) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l+1))))
	f = u << 8
	g = k + l
	d = 3
	goto d
}
func Fn14476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, e, g, u, v, w, x, y, z, c, A, B, h, C, D int32
	var E, i, f, F, G, o, p, j, q, k, H, I, r, l, n, s int32
	var J, K, L, N int32
	t = m.G0
	d = t - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if g == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if u == 1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+200)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<4)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if z&1 != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C <= h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	i = c + h<<4
	*(*int32)(unsafe.Add(a, uint32(i+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(i+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = l1
	f = c
d:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	F = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if F != 0 {
		goto g
	}
	o = l3 - l2 + 1
	p = l2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 1
	q = o - j
	k = p + j
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[89]))))
	if I&j != 0 {
		o = q
		p = k
		goto h
	}
	r = q
	l = l3 - 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 1
	s = r - n
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[89]))))
	if K&n != 0 {
		r = s
		l = l - n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	m.StepsLeft = b - 1
	Fn14486(m, l0, f, d+8)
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
c:
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn13927(m, e, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	A = Fn14493(m, e, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = A
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	D = Fn14562(m, e, c, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
	goto d
g:
	m.StepsLeft = b - 1
	Fn14486(m, l0, f, l0+188)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14843(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, v, j, w, x, y, c, k, z, l, A, B, n, o, C int32
	var D, E, F, G, H, I, J, K, L, p, N, f, O, q, g, h int32
	var i, r, P, Q, s, t, R, S, T, U, V, d int32
	e = 0
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	if u != v {
		d = e
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+52)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if j != w {
		d = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if x != y {
		d = e
		goto a
	}
	if j != 0 {
		goto e
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	U = Fn14712(m, 0, S, T, -1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	d = base.B2i32(U == 0)
a:
	m.StepsLeft = b
	return d
e:
	c = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = c << 1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k+z))))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A+k))))
	if l != B {
		goto h
	}
	if l == 65534 {
		goto i
	}
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+c))))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+c))))
	if J != L {
		goto k
	}
	p = c << 2
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(p+N)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = *(*int32)(unsafe.Add(a, uint32(O+p)))
	if q == 0 {
		goto l
	}
	if f == 0 {
		goto m
	}
	g = f
	h = q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i == r {
		goto o
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[91]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[91]))))
	if P == Q {
		goto b
	}
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b
	return 0
i:
	n = 0
	o = c << 4
	C = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	D = *(*int32)(unsafe.Add(a, uint32(o+C)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(E+o)+8))
	m.StepsLeft = b - 1
	G = Fn14712(m, n, D, F, -1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if G != 0 {
		d = n
		goto a
	}
	goto j
c:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b
	return 0
d:
	t = c + 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if uint32(t) < uint32(R) {
		c = t
		goto g
	}
	goto f
l:
	if f == 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b
	return 0
b:
	s = 1
	g = g + s
	h = h + s
	goto n
o:
	if i == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn15392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	K = Fn15316(m, l0, e)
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
func Fn15405(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = Fn17012(m, B, l, e, 9104388, 0)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8617834)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16185(m, 7, 524550, o, o)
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
	d = Fn17015(m, e, 9104388, 0)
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
	Fn17018(m, f, g, 9104388, 0)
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
func Fn15508(m *base.Module, l0 int32) {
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
func Fn15676(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8404220)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aP = 0
	m.StepsLeft = b - 1
	Fn16185(m, 5, 103, aP, aP)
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
	bU = Fn16747(m, aQ, l1, g)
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
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8413682)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bx = 0
	m.StepsLeft = b - 1
	Fn16185(m, 5, 124, bx, bx)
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
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8413682)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	by = 0
	m.StepsLeft = b - 1
	Fn16185(m, 5, 123, by, by)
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
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8413682)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	bz = 0
	m.StepsLeft = b - 1
	Fn16185(m, 5, 122, bz, bz)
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
func Fn15688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn16752(m, l0+ag, c+ag, e, e)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8670740)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	a7 = 0
	m.StepsLeft = a - 1
	Fn16185(m, 5, 102, a7, a7)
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
	l = Fn17007(m, d, 9104388, 0)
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
	bu = Fn15323(m, bt, l, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	a9 = bu
W:
	if 0 <= a9 {
		bb = l
		goto g
	}
	m.StepsLeft = a - 1
	Fn17011(m, l, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
X:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8670740)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bc = 0
	m.StepsLeft = a - 1
	Fn16185(m, 5, 106, bc, bc)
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
	bx = Fn15323(m, bw, af, d, 0, 1)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8670740)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	a8 = 0
	m.StepsLeft = a - 1
	Fn16185(m, 5, 129, a8, a8)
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
func Fn15768(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn15823(m, z, A, B)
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
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8407240)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn16185(m, 16, 786690, q, q)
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
	V = Fn16635(m, l0, 408, U)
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
	I = Fn15898(m, f, H, o, 0)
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
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8407240)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = b - 1
	Fn16185(m, 16, 524304, r, r)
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
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8746460)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = b - 1
	Fn16185(m, 16, 142, s, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn15878(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = d
	goto b
}
func Fn15823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, u, c, g, n, h, v, w, d, x, y, z, o, A, B, p int32
	var C, D, E, F, G, H, q, I, r, J, K, L, N, O, e, P int32
	var Q, R, S, T, s, U, t, V, i, j, k, W, X, l int32
	f = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	g = c + 12
	n = c + 8
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(g))) = v
	if n == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(h)+4))
	*(*int32)(unsafe.Add(b, uint32(n))) = w
b:
	m.StepsLeft = a - 1
	d = Fn15877(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch B - 6 {
	case 0:
		goto h
	default:
	case 10:
		goto i
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, s, 8546727)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 142, t, t)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = s
c:
	j = i
	k = d
d:
	m.StepsLeft = a - 1
	Fn15878(m, k)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15906(m, j)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = 0
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return l
f:
	*(*int32)(unsafe.Add(b, uint32(g))) = -1
	goto b
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8546727)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 524304, o, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	k = f
	goto d
h:
	L = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	N = Fn17281(m, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn15827(m, l1, N)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = 1
	m.StepsLeft = a - 1
	Q = Fn15892(m, d, e)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		i = e
		goto c
	}
	m.StepsLeft = a - 1
	Fn15906(m, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = d
	goto e
i:
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	C = *(*int32)(unsafe.Add(b, uint32(p)+8))
	*(*int32)(unsafe.Add(b, uint32(c))) = C
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	E = Fn15807(m, c+4, c, D)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, q, 8546727)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 142, r, r)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+4))
	j = q
	k = K
	goto d
k:
	G = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = G
	goto e
j:
	i = 0
	goto c
}
func Fn15930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, f, x, d, i, y, j, z, k, A, l, B, C, D, n int32
	var g, E, F, h, o, p, q, r, s, G, H, I, J, t, K, L int32
	var u, N, v, O, e int32
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f != x {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if i == 0 {
		goto e
	}
	if d != i {
		goto b
	}
e:
	if l3 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l3)))
	if f != y {
		goto b
	}
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if base.B2i32(j == 0)|base.B2i32(d == j) != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, k, 8627911)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 101, l, l)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = k
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	if l2|l4 == 0 {
		goto f
	}
	n = 0
	if l5 == n {
		goto g
	}
	h = l5
	o = n
	p = f
h:
	q = 0
	r = base.B2i32(l3 != q) & base.B2i32(l4 != q)
	s = *(*int32)(unsafe.Add(b, uint32(p)+116))
	if s != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	I = Fn15940(m, l0, l1, l2, r, c+12, c+8, h)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = I
j:
	m.StepsLeft = a - 1
	Fn15289(m, o)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		e = t
		goto d
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	C = Fn15922(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
	goto d
k:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, u, 8627911)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 786691, v, v)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = u
	goto d
g:
	m.StepsLeft = a - 1
	g = Fn15288(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = g
	o = g
	p = F
	goto h
i:
	m.StepsLeft = a - 1
	G = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, r, c+12, c+8, h)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = G
	goto j
}
func Fn16161(m *base.Module, l0 int32, l1 int32) {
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
	L = Fn16140(m, l0)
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
	e = Fn16126(m, l0, w)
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
	y = Fn16833(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	m.StepsLeft = b - 1
	Q = Fn16833(m, aB)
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
	z = 8877336
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	A = Fn16833(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	m.StepsLeft = b - 1
	T = Fn16833(m, aF)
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
	B = 8888455
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	m.StepsLeft = b - 1
	C = Fn16833(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	m.StepsLeft = b - 1
	W = Fn16833(m, aK)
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
	D = Fn16141(m, l0)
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
	aX = Fn16129(m, aW, e)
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
	Fn16127(m, e)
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
	Fn16127(m, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	R = Fn16348(m, Q, w, c, l, h)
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
	f = Fn15232(m, e, r+(c+32), k)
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
	j = Fn15232(m, e, B+w, n)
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
func Fn17048(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var b, h, i, j, k, l, n, o, c int64
	var p, y, f, z, A, B, C, q, d, r, s, t, u, v, w, x int32
	var g int32
	b = l1
	p = 0
	y = m.G0
	f = y - 16
	m.G0 = f
	if 8 < uint32(l2) {
		g = p
		goto b
	}
	m.StepsLeft = e - 1
	z = Fn17038(m, l0, l2, f+12)
	a = m.M
	e = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == 0 {
		g = p
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B + l2
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C + l2
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q == 0 {
		goto d
	}
	if l2 == 0 {
		c = b
		goto a
	}
	d = q + l2
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(d-r))) = uint8(b)
	h = int64(uint64(b) >> 8)
	if l2 == r {
		goto e
	}
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(d-s))) = uint8(h)
	i = int64(uint64(b) >> 16)
	if l2 == s {
		goto f
	}
	t = 3
	*(*uint8)(unsafe.Add(a, uint32(d-t))) = uint8(i)
	j = int64(uint64(b) >> 24)
	if l2 == t {
		goto g
	}
	u = 4
	*(*uint8)(unsafe.Add(a, uint32(d-u))) = uint8(j)
	k = int64(uint64(b) >> 32)
	if l2 == u {
		goto h
	}
	v = 5
	*(*uint8)(unsafe.Add(a, uint32(d-v))) = uint8(k)
	l = int64(uint64(b) >> 40)
	if l2 == v {
		goto i
	}
	w = 6
	*(*uint8)(unsafe.Add(a, uint32(d-w))) = uint8(l)
	n = int64(uint64(b) >> 48)
	if l2 == w {
		goto j
	}
	x = 7
	*(*uint8)(unsafe.Add(a, uint32(d-x))) = uint8(n)
	o = int64(uint64(b) >> 56)
	if l2 == x {
		c = o
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d-8))) = uint8(o)
	c = 0
a:
	g = base.B2i32(c == 0)
b:
	m.G0 = f + 16
	m.StepsLeft = e
	return g
c:
	m.StepsLeft = e
	return 0
d:
	g = 1
	goto b
e:
	c = h
	goto a
f:
	c = i
	goto a
g:
	c = j
	goto a
h:
	c = k
	goto a
i:
	c = l
	goto a
j:
	c = n
	goto a
}
func Fn17241(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, s, d, b, t, e, u, f, v, g, w, h, x, i, y, j int32
	var z, k, A, l, B, n, C, o, D, p, E, q, F, r, G, H int32
	var I int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	s = c << (uint(l1) % 32)
	*(*uint8)(unsafe.Add(a, uint32(l2)+15)) = uint8(s)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	b = 8 - l1
	t = int32(int64(d<<(uint(l1)%32)) | int64(int32(uint32(c)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+14)) = uint8(t)
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	u = int32(int64(e<<(uint(l1)%32)) | int64(int32(uint32(d)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+13)) = uint8(u)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	v = int32(int64(f<<(uint(l1)%32)) | int64(int32(uint32(e)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(v)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	w = int32(int64(g<<(uint(l1)%32)) | int64(int32(uint32(f)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(w)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	x = int32(int64(h<<(uint(l1)%32)) | int64(int32(uint32(g)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+10)) = uint8(x)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	y = int32(int64(i<<(uint(l1)%32)) | int64(int32(uint32(h)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+9)) = uint8(y)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	z = int32(int64(j<<(uint(l1)%32)) | int64(int32(uint32(i)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+8)) = uint8(z)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	A = int32(int64(k<<(uint(l1)%32)) | int64(int32(uint32(j)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+7)) = uint8(A)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	B = int32(int64(l<<(uint(l1)%32)) | int64(int32(uint32(k)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+6)) = uint8(B)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	C = int32(int64(n<<(uint(l1)%32)) | int64(int32(uint32(l)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+5)) = uint8(C)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	D = int32(int64(o<<(uint(l1)%32)) | int64(int32(uint32(n)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(D)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	E = int32(int64(p<<(uint(l1)%32)) | int64(int32(uint32(o)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+3)) = uint8(E)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	F = int32(int64(q<<(uint(l1)%32)) | int64(int32(uint32(p)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(F)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	G = int32(int64(r<<(uint(l1)%32)) | int64(int32(uint32(q)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	I = int32(int64(H<<(uint(l1)%32)) | int64(int32(uint32(r)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(I)
	return
}
func Fn17673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, l, d, e, n, h, o, p, q, r, s, t, u, v, w int32
	var x, y, z, i, A, B, C, D, E, F, f, G, H, I, J, K int32
	var L, N, Q, O, c, j, P int32
	var R int64
	if uint32(l3) <= uint32(l2) {
		k = int32(uint32(l3) >> 3)
		g = l1
		l = l2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if k != 0 {
				d = g
				e = l0
				n = k
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					R = *(*int64)(unsafe.Add(b, uint32(e)))
					h = 4
					o = *(*int32)(unsafe.Add(b, uint32(d+h)))
					p = -1431655766
					q = 3
					r = -858993460
					s = 5
					t = -252645136
					u = o & p * q & r * s & t
					v = 17
					w = *(*int32)(unsafe.Add(b, uint32(d)))
					x = 16
					y = 1431655765
					z = w & y
					i = 1
					A = 858993459
					B = (int32(uint32(z)>>(uint(i)%32)) | z) & A
					C = 2
					D = 252645135
					E = (int32(uint32(B)>>(uint(C)%32)) | B) & D
					F = int32(uint32(E)>>(uint(h)%32)) | E
					f = 8
					G = o & y
					H = (int32(uint32(G)>>(uint(i)%32)) | G) & A
					I = (int32(uint32(H)>>(uint(C)%32)) | H) & D
					J = (int32(uint32(I)>>(uint(h)%32)) | I) & 16711935
					*(*int64)(unsafe.Add(b, uint32(e))) = R ^ (base.I64_extend_i32_u(u*v&-16777216|int32(uint32(w&p*q&r*s&t*v&-16711936*257)>>(uint(x)%32))|u*4352&16711680)<<32 | base.I64_extend_i32_u(F&255|int32(uint32(F)>>(uint(f)%32))&65280|(int32(uint32(J)>>(uint(f)%32))|J)<<(uint(x)%32)))
					K = d + f
					L = n - i
					if L != 0 {
						d = K
						e = e + f
						n = L
						continue
					}
					break
					break
				}
				N = K
			} else {
				N = g
			}
			Q = m.G0
			O = 208
			c = Q - O
			m.G0 = c
			m.StepsLeft = a - 1
			Fn17675(m, c, l0, 0)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, l0, c, 1)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, c, l0, 2)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, l0, c, 3)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, c, l0, 4)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, l0, c, 5)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, c, l0, 6)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, l0, c, 7)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, c, l0, 8)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, l0, c, 9)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, c, l0, 10)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, l0, c, 11)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, c, l0, 12)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, l0, c, 13)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, c, l0, 14)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, l0, c, 15)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, c, l0, 16)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, l0, c, 17)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, c, l0, 18)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, l0, c, 19)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, c, l0, 20)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, l0, c, 21)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, c, l0, 22)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn17675(m, l0, c, 23)
			b = m.M
			a = m.StepsLeft
			m.G0 = c + O
			j = l - l3
			if uint32(l3) <= uint32(j) {
				g = N
				l = j
				continue
			}
			break
			break
		}
		P = j
	} else {
		P = l2
	}
	m.StepsLeft = a
	return P
}
func Fn17820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9104388
	m.StepsLeft = b - 1
	B = Fn15251(m, l2, 9093910, c)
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
	Fn17812(m, l2, d, l3)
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
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 9104388
	m.StepsLeft = b - 1
	i = Fn15251(m, l2, 9069869, c - -64)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9104388
	m.StepsLeft = b - 1
	l = Fn15251(m, l2, 9069928, c+48)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9104388
	m.StepsLeft = b - 1
	p = Fn15251(m, l2, 9086249, c+32)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn17813(m, l2, 8493534, e, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9104388
	m.StepsLeft = b - 1
	t = Fn15251(m, l2, 9069896, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn17843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn18168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, I, f, j, J, t, K, L, N, O, P, k, Q, u, R, l int32
	var g, n, o, S, T, U, c, V, v, p, W, w, x, y, z, A int32
	var X, Y, Z, aa, ab, B, q, ac, C, h, r, s, ad, ae, af, i int32
	var ag, ah, ai, aj, D, E, ak, F, G, al, H, e int32
	var am, an int64
	d = 0
	I = m.G0
	f = I - 48
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == d {
		e = d
		goto a
	}
	if j == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	t = J
h:
	if t == 0 {
		goto i
	}
j:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = an
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	k = Fn17711(m, P, f+8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if k < 0 {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	l = R
l:
	if l <= k {
		e = d
		goto a
	}
	g = k
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = 0
	if base.B2i32(n == o)|base.B2i32(g < o) != 0 {
		c = o
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S <= g {
		c = 0
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T+g<<2)))
	c = U
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = 256
	p = V & v
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p != W&v {
		goto n
	}
	m.StepsLeft = b - 1
	x = Fn15085(m, c, l2)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto o
	}
	y = x
p:
	z = y
q:
	if z != 0 {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A == 0 {
		goto r
	}
	if l3 != 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	B = aa
	q = ab
t:
	if q == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	C = ac
v:
	if C <= 0 {
		goto e
	}
	h = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	s = 0
	if base.B2i32(r == s)|base.B2i32(h < s) != 0 {
		i = s
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad <= h {
		i = 0
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae+h<<2)))
	i = af
f:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if ag == 4 {
		goto x
	}
y:
	D = h + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if E == 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ak
A:
	if D < F {
		h = D
		goto w
	}
e:
	G = g + 1
	if G != l {
		g = G
		goto m
	}
	e = d
a:
	m.G0 = f + 48
	m.StepsLeft = b
	return e
g:
	t = 1
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(L == 1) == 0 {
		e = d
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn17721(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto j
	}
b:
	m.StepsLeft = b
	return 0
k:
	l = -1
	goto l
B:
	if l1 != 0 {
		goto C
	}
D:
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if al == 8 {
		goto E
	}
	H = 1
F:
	e = H
	goto a
n:
	if p != 0 {
		goto G
	}
	w = 1
H:
	z = w
	goto q
G:
	w = -1
	goto H
o:
	y = 0 - x
	goto p
c:
	goto B
r:
	if l3 == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Y = Fn18043(m, l3, X)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto e
	}
	goto c
s:
	B = l3
	q = A
	goto t
u:
	C = -1
	goto v
x:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	ai = Fn18043(m, B, ah)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == 0 {
		goto c
	}
	goto y
z:
	F = -1
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto D
E:
	H = 2
	goto F
}
func Fn18198(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn16437(m, l0, 134, 8877336, 8578199)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn15221(m, 58524676)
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
	J = Fn17718(m, s)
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
	K = Fn16420(m, h, i)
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
	N = Fn15235(m, i, 115, 0, f+12)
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
	Q = Fn15222(m, i)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16430(m, h)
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
	c = Fn15128(m, 58639992)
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
	D = Fn15118(m, c, l1, 58639992)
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
	Fn15123(m, c, 58639992)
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
func Fn18211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn17011(m, w, 9104388, h)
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
	j = Fn17021(m, g)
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
	l = Fn18195(m, k)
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
	e = Fn16654(m, l)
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
	E = Fn18194(m, c+20, e)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16633(m, e)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8827741)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16185(m, 11, 786691, o, o)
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
	Fn15081(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+56))
	m.StepsLeft = a - 1
	Fn17011(m, t, 9104388, 0)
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
	Fn15081(m, p)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8827741)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16185(m, 11, 524294, n, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn18407(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = Fn26280(m, 8670060, o)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, r, 8497792)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 103, s, s)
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
	U = Fn26280(m, 8802002, u)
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
	ae = Fn26280(m, 8615489, A)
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
	V = Fn17075(m, i, d+12)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, x, 8497792)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 103, y, y)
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
	af = Fn17075(m, k, d+8)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, D, 8497792)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 103, E, E)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = D
	goto b
}
func Fn18651(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, x, al, y, z, d, am, an, A, e, B, ao, C, D, f int32
	var ap, aq, E, g, F, ar, G, H, h, I, as, at, J, i, K, au int32
	var L, N, j, av, aw, O, k, P, ax, Q, R, l, ay, az, S, n int32
	var T, aA, U, V, o, aB, aC, W, p, X, aD, Y, Z, q, aE, aF int32
	var aa, r, ab, aG, ac, ad, s, aH, aI, ae, af, t, ag, aJ, ah, ai int32
	var u, aK, aL, aM, aj, aN, ak, aO, v int32
	if base.B2i32(l0 == 0)|0 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	if w == 0 {
		goto c
	}
	c = l0
	x = w
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	al = Fn26280(m, 8735886, x)
	b = m.M
	a = m.StepsLeft
	if al == 0 {
		goto n
	}
	y = c + 20
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 0 {
		c = y
		x = z
		goto m
	}
c:
	d = 0
o:
	if d != 0 {
		goto p
	}
q:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	if A == 0 {
		goto d
	}
	e = l0
	B = A
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ao = Fn26280(m, 8813056, B)
	b = m.M
	a = m.StepsLeft
	if ao == 0 {
		goto s
	}
	C = e + 20
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	if D != 0 {
		e = C
		B = D
		goto r
	}
d:
	f = 0
t:
	if f != 0 {
		goto u
	}
v:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)))
	if E == 0 {
		goto e
	}
	g = l0
	F = E
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ar = Fn26280(m, 8419420, F)
	b = m.M
	a = m.StepsLeft
	if ar == 0 {
		goto x
	}
	G = g + 20
	H = *(*int32)(unsafe.Add(b, uint32(G)))
	if H != 0 {
		g = G
		F = H
		goto w
	}
e:
	h = 0
y:
	if h != 0 {
		goto z
	}
A:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)))
	if J == 0 {
		goto f
	}
	i = l0
	K = J
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	au = Fn26280(m, 8481300, K)
	b = m.M
	a = m.StepsLeft
	if au == 0 {
		goto C
	}
	L = i + 20
	N = *(*int32)(unsafe.Add(b, uint32(L)))
	if N != 0 {
		i = L
		K = N
		goto B
	}
f:
	j = 0
D:
	if j != 0 {
		goto E
	}
F:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	if O == 0 {
		goto g
	}
	k = l0
	P = O
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ax = Fn26280(m, 8643366, P)
	b = m.M
	a = m.StepsLeft
	if ax == 0 {
		goto H
	}
	Q = k + 20
	R = *(*int32)(unsafe.Add(b, uint32(Q)))
	if R != 0 {
		k = Q
		P = R
		goto G
	}
g:
	l = 0
I:
	if l != 0 {
		goto J
	}
K:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)))
	if S == 0 {
		goto h
	}
	n = l0
	T = S
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aA = Fn26280(m, 8403183, T)
	b = m.M
	a = m.StepsLeft
	if aA == 0 {
		goto M
	}
	U = n + 20
	V = *(*int32)(unsafe.Add(b, uint32(U)))
	if V != 0 {
		n = U
		T = V
		goto L
	}
h:
	o = 0
N:
	if o != 0 {
		goto O
	}
P:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)))
	if W == 0 {
		goto i
	}
	p = l0
	X = W
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aD = Fn26280(m, 8615489, X)
	b = m.M
	a = m.StepsLeft
	if aD == 0 {
		goto R
	}
	Y = p + 20
	Z = *(*int32)(unsafe.Add(b, uint32(Y)))
	if Z != 0 {
		p = Y
		X = Z
		goto Q
	}
i:
	q = 0
S:
	if q != 0 {
		goto T
	}
U:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aa == 0 {
		goto j
	}
	r = l0
	ab = aa
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aG = Fn26280(m, 8673880, ab)
	b = m.M
	a = m.StepsLeft
	if aG == 0 {
		goto W
	}
	ac = r + 20
	ad = *(*int32)(unsafe.Add(b, uint32(ac)))
	if ad != 0 {
		r = ac
		ab = ad
		goto V
	}
j:
	s = 0
X:
	if s != 0 {
		goto Y
	}
Z:
	ae = 1
	if base.B2i32(l0 == 0)|0 != 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(b, uint32(l0)))
	if af == 0 {
		goto k
	}
	t = l0
	ag = af
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aJ = Fn26280(m, 8615503, ag)
	b = m.M
	a = m.StepsLeft
	if aJ == 0 {
		goto ab
	}
	ah = t + 20
	ai = *(*int32)(unsafe.Add(b, uint32(ah)))
	if ai != 0 {
		t = ah
		ag = ai
		goto aa
	}
k:
	u = 0
ac:
	if u == 0 {
		v = ae
		goto l
	}
	m.StepsLeft = a - 1
	aK = Fn17078(m, u, int32(uint32(l5)>>3))
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		v = ae
		goto l
	}
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, aj, 8499753)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 104, ak, ak)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	v = aj
l:
	m.StepsLeft = a
	return v
n:
	d = c
	goto o
p:
	m.StepsLeft = a - 1
	am = Fn17078(m, d, l1)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto q
a:
	m.StepsLeft = a
	return 0
s:
	f = e
	goto t
u:
	m.StepsLeft = a - 1
	ap = Fn17072(m, f, base.I32_wrap_i64(l2)&1)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	goto v
x:
	h = g
	goto y
z:
	I = 1
	m.StepsLeft = a - 1
	as = Fn17072(m, h, int32(uint32(base.I32_wrap_i64(l2))>>(uint(I)%32))&I)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto A
C:
	j = i
	goto D
E:
	m.StepsLeft = a - 1
	av = Fn17072(m, j, int32(uint32(base.I32_wrap_i64(l2))>>2)&1)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto F
H:
	l = k
	goto I
J:
	m.StepsLeft = a - 1
	ay = Fn17072(m, l, int32(uint32(base.I32_wrap_i64(l2))>>3)&1)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto K
M:
	o = n
	goto N
O:
	m.StepsLeft = a - 1
	aB = Fn17072(m, o, int32(uint32(base.I32_wrap_i64(l2))>>4)&1)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto b
	}
	goto P
R:
	q = p
	goto S
T:
	m.StepsLeft = a - 1
	aE = Fn17078(m, q, int32(uint32(l3)>>3))
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	goto U
W:
	s = r
	goto X
Y:
	m.StepsLeft = a - 1
	aH = Fn17078(m, s, int32(uint32(l4)>>3))
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto b
	}
	goto Z
ab:
	u = t
	goto ac
}
func Fn18824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, t, ai, o, u, v, aj, w, ak, al, x, p, y, i, j int32
	var z, q, A, B, C, D, E, F, G, H, I, J, K, L, r, N int32
	var O, P, Q, R, S, k, T, U, V, W, X, Y, Z, aa, e, am int32
	var ab, ac, g, f, l, s, ad, ae, af, n, ag, ah, h int32
	var an int64
	if l2 == 0 {
		h = 1
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	t = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	switch ai - 2 {
	case 0:
		h = t
		goto a
	case 1:
		goto c
	default:
	}
	o = l0 + 200
	u = o + d
	v = c - d
	if v != 0 {
		goto d
	}
e:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aj)
	w = c + o - 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	al = ak | 128
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(al)
	if uint32(c) <= uint32(c) {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = 3
	g = l1
	f = l2
	l = t
b:
	if uint32(c) <= uint32(f) {
		goto h
	}
	af = g
	n = f
	ag = l
i:
	ah = l0 + 200
	m.StepsLeft = b - 1
	Fn17676(m, l0, ah, c, c, ag)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = c - n
	h = 1
a:
	m.StepsLeft = b
	return h
c:
	if d == 0 {
		goto l
	}
	if uint32(l2) < uint32(d) {
		goto m
	}
	e = d
n:
	if e != 0 {
		goto o
	}
p:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = am - e
	ab = 1
	ac = l2 - e
	if ac == 0 {
		h = ab
		goto a
	}
	g = l1 + e
	f = ac
	l = ab
	goto b
d:
	base.MemoryFill(m, u, int32(0), v)
	goto e
f:
	x = int32(uint32(c) >> 3)
	p = o
	y = c
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto r
	}
	Z = p
s:
	m.StepsLeft = b - 1
	Fn17674(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = y - c
	if uint32(c) <= uint32(aa) {
		p = Z
		y = aa
		goto q
	}
	goto g
r:
	i = p
	j = l0
	z = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int64)(unsafe.Add(a, uint32(j)))
	q = 4
	A = *(*int32)(unsafe.Add(a, uint32(i+q)))
	B = -1431655766
	C = 3
	D = -858993460
	E = 5
	F = -252645136
	G = A & B * C & D * E & F
	H = 17
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = 16
	K = 1431655765
	L = I & K
	r = 1
	N = 858993459
	O = (int32(uint32(L)>>(uint(r)%32)) | L) & N
	P = 2
	Q = 252645135
	R = (int32(uint32(O)>>(uint(P)%32)) | O) & Q
	S = int32(uint32(R)>>(uint(q)%32)) | R
	k = 8
	T = A & K
	U = (int32(uint32(T)>>(uint(r)%32)) | T) & N
	V = (int32(uint32(U)>>(uint(P)%32)) | U) & Q
	W = (int32(uint32(V)>>(uint(q)%32)) | V) & 16711935
	*(*int64)(unsafe.Add(a, uint32(j))) = an ^ (base.I64_extend_i32_u(G*H&-16777216|int32(uint32(I&B*C&D*E&F*H&-16711936*257)>>(uint(J)%32))|G*4352&16711680)<<32 | base.I64_extend_i32_u(S&255|int32(uint32(S)>>(uint(k)%32))&65280|(int32(uint32(W)>>(uint(k)%32))|W)<<(uint(J)%32)))
	X = i + k
	Y = z - r
	if Y != 0 {
		i = X
		j = j + k
		z = Y
		goto t
	}
	Z = X
	goto s
l:
	g = l1
	f = l2
	l = 1
	goto b
m:
	e = l2
	goto n
o:
	base.MemoryCopy(m, l1, l0+c-d+200, e)
	goto p
h:
	s = base.I32_rem_u_s(f, c)
	ad = f - s
	m.StepsLeft = b - 1
	Fn17676(m, l0, g, ad, c, l)
	a = m.M
	b = m.StepsLeft
	ae = 1
	if s == 0 {
		h = ae
		goto a
	}
	af = g + ad
	n = s
	ag = ae
	goto i
j:
	base.MemoryCopy(m, af, ah, n)
	goto k
}
func Fn18873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, e, i, r, j, s, t, k, g, c, u, l, v, n, w, o int32
	var x, p, y, d, z, A, B, C, D, f int32
	var h int64
	q = m.G0
	e = q - 32
	m.G0 = e
	i = l2 - 1454
	if 3 <= uint32(i) {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[106])))
	g = 0
	m.StepsLeft = a - 1
	c = Fn17007(m, 124, 9104388, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	m.StepsLeft = a - 1
	l = Fn16258(m, l0, 8953515, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	m.StepsLeft = a - 1
	n = Fn16258(m, l0, 8957657, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	m.StepsLeft = a - 1
	o = Fn16258(m, l0, 8961325, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = o
	m.StepsLeft = a - 1
	p = Fn16258(m, l0, 8980951, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+120)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = p
	h = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(b, uint32(c)+40)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	if base.B2i32(l == d)|base.B2i32(n == d)|(base.B2i32(o == d)|base.B2i32(p == d)) == d {
		goto d
	}
	m.StepsLeft = a - 1
	Fn18874(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8417832)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(e))) = C
	m.StepsLeft = a - 1
	Fn16185(m, 15, 786691, 8404464, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = g
b:
	m.G0 = e + 32
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, j, 8417832)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = l2
	m.StepsLeft = a - 1
	Fn16185(m, 15, 524550, 8818297, e+16)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		f = j
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	f = c
	goto b
}
func Fn19048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8560604)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16185(m, 9, 116, o, o)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8560604)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16185(m, 9, 133, n, n)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8560604)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16185(m, 9, 131, l, l)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8560604)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16185(m, 9, 121, k, k)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8560604)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16185(m, 9, 132, f, f)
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
func Fn19120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	g = Fn19376(m, l1, l2, o, n, l5, l6)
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
	Fn15099(m, g)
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
	e = Fn19375(m, l1, l2, l, k, l5, l6)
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
	z = Fn17321(m, l0, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17320(m, e)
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
	Fn17320(m, e)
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
	I = Fn17310(m, 9961, 8841983, l0, g, h, h, h)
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
	Fn15081(m, p)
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
	Fn15042(m, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = i
	goto c
}
func Fn19457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, n, 8678289)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = b - 1
	Fn16185(m, 57, 128, o, o)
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
	t = Fn19458(m, l0, l1, l2, l3, s&1)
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
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, j, 8678437)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn16185(m, 57, 106, k, k)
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
	C = Fn15309(m, p)
	a = m.M
	b = m.StepsLeft
	D = base.I32_div_s(C+7, int32(8))
	e = D
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	f = 0
	m.StepsLeft = b - 1
	g = Fn17015(m, e, 9104388, f)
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
	F = Fn19458(m, l0, g, d+12, e, 1)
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
	Fn17018(m, g, T, 9104388, 0)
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
	Q = Fn16677(m, l1, I, g, J, K, L, N, O, P)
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
func Fn19468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, s, t, u, i, v, j, w, k, x, l, y, z, n, A int32
	var o, B, e, p, C, D, f, g, E, F, G, q, H, I, J, K int32
	var L, N, O, P, h, Q, c int32
	r = m.G0
	d = r - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	switch s {
	case 0:
		goto d
	case 1:
		goto e
	default:
		c = 0
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if l1 == 0 {
		goto f
	}
	if uint32(l3) < uint32(i) {
		goto g
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, n, 8678287)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 128, o, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = n
	goto b
d:
	m.StepsLeft = a - 1
	t = Fn19469(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = t
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	c = 1
	goto b
g:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, j, 8678415)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 106, k, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = j
	goto b
j:
	e = 0
	p = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if p != 0 {
		goto k
	}
	f = e
l:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	m.StepsLeft = a - 1
	g = Fn17015(m, f, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	F = Fn19469(m, l0, g, d+12, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if F == 0 {
		h = e
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	K = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	N = Fn16699(m, l1, H, g, q, I, J, K, L, 0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		h = e
		goto c
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(l2))) = P
	h = 1
c:
	m.StepsLeft = a - 1
	Fn17018(m, g, q, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = h
	goto b
h:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if y != 0 {
		goto j
	}
	goto i
k:
	m.StepsLeft = a - 1
	C = Fn15919(m, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = int32(uint32(C+7) >> 3)
	goto l
}
func Fn19591(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, g, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, i, f, e, j, C, D, k, E, F, l, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U int32
	var V, d int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn17008(m, 52, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	s = Fn18265(m, q, r, c+28, c+32)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	w = Fn18265(m, u, v, c+36, c+40)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	A = Fn18265(m, y, z, c+20, c+24)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	i = 8
	f = c + i
	e = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j != 0 {
		goto g
	}
	k = 0
h:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	l = 1
i:
	if l != 0 {
		V = *(*int64)(unsafe.Add(a, uint32(l0)+44))
		*(*int64)(unsafe.Add(a, uint32(c)+44)) = V
		m.StepsLeft = b
		return c
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn16456(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18258(m, c+8)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn17013(m, K, L, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn17013(m, O, P, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+36))
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn17013(m, R, S, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn17011(m, c, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	h = Fn16526(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if h == 0 {
		goto b
	}
	goto f
g:
	m.StepsLeft = b - 1
	C = Fn16245(m, j)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		D = *(*int32)(unsafe.Add(a, uint32(e)+4))
		k = D
		goto h
	}
	l = 0
	goto i
}
func Fn19785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn16043(m, c, aa)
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
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8689548)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	E = 0
	m.StepsLeft = b - 1
	Fn16185(m, 57, 173, E, E)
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
	ax = Fn16048(m, L, c, K, J)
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
	av = Fn16013(m, L, c, K, J)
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
	Fn16015(m, c, aa)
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
func Fn19923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, d, ah, g, h, A, i, B, ai, C, D, j, aj, ak, al, am int32
	var E, k, F, an, G, H, l, I, n, J, ao, K, L, o, N, O int32
	var ap, P, aq, ar, Q, as, at, p, au, av, R, q, S, aw, T, U int32
	var r, s, ax, ay, az, aA, aB, V, t, W, aC, X, Y, u, aD, aE int32
	var Z, aF, aG, aa, v, ab, aH, ac, ad, w, ae, aI, aJ, af, x, aK int32
	var f, e, aL, y, aM, aN, ag, aO, aP, aQ, aR, c int32
	var aS, aT, aU, aV, aW, aX, aY, aZ int64
	z = 0
	d = l0 + 52
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	g = ah & 61440
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if A == 0 {
		goto f
	}
	i = l1
	B = A
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ai = Fn26280(m, 8480447, B)
	b = m.M
	a = m.StepsLeft
	if ai == 0 {
		goto p
	}
	C = i + 20
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	if D != 0 {
		i = C
		B = D
		goto o
	}
f:
	j = 0
q:
	if j != 0 {
		goto r
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	if I == 0 {
		goto g
	}
	n = l1
	J = I
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ao = Fn26280(m, 8480347, J)
	b = m.M
	a = m.StepsLeft
	if ao == 0 {
		goto t
	}
	K = n + 20
	L = *(*int32)(unsafe.Add(b, uint32(K)))
	if L != 0 {
		n = K
		J = L
		goto s
	}
g:
	o = 0
u:
	if o == 0 {
		goto d
	}
	if h != 0 {
		N = o
		goto h
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return c
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(b, uint32(l1)))
	if R == 0 {
		goto i
	}
	q = l1
	S = R
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aw = Fn26280(m, 8674238, S)
	b = m.M
	a = m.StepsLeft
	if aw == 0 {
		goto w
	}
	T = q + 20
	U = *(*int32)(unsafe.Add(b, uint32(T)))
	if U != 0 {
		q = T
		S = U
		goto v
	}
i:
	r = 0
x:
	if r != 0 {
		goto y
	}
z:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(b, uint32(l1)))
	if V == 0 {
		goto j
	}
	t = l1
	W = V
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aC = Fn26280(m, 8432186, W)
	b = m.M
	a = m.StepsLeft
	if aC == 0 {
		goto B
	}
	X = t + 20
	Y = *(*int32)(unsafe.Add(b, uint32(X)))
	if Y != 0 {
		t = X
		W = Y
		goto A
	}
j:
	u = 0
C:
	if u == 0 {
		goto e
	}
	if g == 4096 {
		goto D
	}
E:
	m.StepsLeft = a - 1
	aF = Fn17091(m, u, 8961019)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
h:
	O = 0
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	P = Fn15309(m, ap)
	b = m.M
	a = m.StepsLeft
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if aq == 1 {
		goto F
	}
G:
	m.StepsLeft = a - 1
	at = Fn17567(m, P)
	b = m.M
	a = m.StepsLeft
	p = at
k:
	m.StepsLeft = a - 1
	au = Fn17072(m, N, p)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
p:
	j = i
	goto q
r:
	if h == 0 {
		c = z
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	ak = Fn15309(m, aj)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	al = Fn17072(m, j, ak)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		c = z
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	if E == 0 {
		goto l
	}
	k = l1
	F = E
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	an = Fn26280(m, 8480347, F)
	b = m.M
	a = m.StepsLeft
	if an == 0 {
		goto I
	}
	G = k + 20
	H = *(*int32)(unsafe.Add(b, uint32(G)))
	if H != 0 {
		k = G
		F = H
		goto H
	}
l:
	l = 0
J:
	if l == 0 {
		goto d
	}
	N = l
	goto h
b:
	m.StepsLeft = a
	return 0
I:
	l = k
	goto J
t:
	o = n
	goto u
F:
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	Q = Fn17718(m, ar)
	b = m.M
	a = m.StepsLeft
	if Q <= 0 {
		p = O
		goto k
	}
	m.StepsLeft = a - 1
	as = Fn17596(m, P)
	b = m.M
	a = m.StepsLeft
	if as < Q+2 {
		p = O
		goto k
	}
	goto G
w:
	r = q
	goto x
y:
	s = 0
	if h == s {
		c = s
		goto a
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	ay = Fn15309(m, ax)
	b = m.M
	a = m.StepsLeft
	az = base.I32_div_s(ay+7, int32(8))
	m.StepsLeft = a - 1
	aA = Fn17072(m, r, az)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA == 0 {
		c = s
		goto a
	}
	goto z
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aa == 0 {
		goto m
	}
	v = l1
	ab = aa
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aH = Fn26280(m, 8432169, ab)
	b = m.M
	a = m.StepsLeft
	if aH == 0 {
		goto L
	}
	ac = v + 20
	ad = *(*int32)(unsafe.Add(b, uint32(ac)))
	if ad != 0 {
		v = ac
		ab = ad
		goto K
	}
m:
	w = 0
M:
	ae = 0
	if base.B2i32(w == ae)|base.B2i32(g != 4096) == ae {
		goto N
	}
	if g != 4096 {
		goto O
	}
n:
	ag = 0
	m.StepsLeft = a - 1
	aO = Fn17540(m, d, ag, l1)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO == 0 {
		c = ag
		goto a
	}
O:
	m.StepsLeft = a - 1
	aQ = Fn17539(m, l0, 0, l1, 1)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	c = base.B2i32(aQ != 0)
	goto a
B:
	u = t
	goto C
D:
	if d == 0 {
		goto P
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	aE = *(*int32)(unsafe.Add(b, _consts[107]))
	aS = *(*int64)(unsafe.Add(b, uint32(d)))
	aT = *(*int64)(unsafe.Add(b, _consts[108]))
	aU = *(*int64)(unsafe.Add(b, _consts[109]))
	aV = *(*int64)(unsafe.Add(b, uint32(l0+60)))
	Z = base.B2i32(base.I64_extend_i32_u(aD^aE)|(aS^aT|(aU^aV)) == 0)
Q:
	if Z == 0 {
		goto e
	}
	goto E
P:
	Z = 1
	goto Q
L:
	w = v
	goto M
N:
	if d == 0 {
		goto R
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	aJ = *(*int32)(unsafe.Add(b, _consts[107]))
	aW = *(*int64)(unsafe.Add(b, uint32(d)))
	aX = *(*int64)(unsafe.Add(b, _consts[108]))
	aY = *(*int64)(unsafe.Add(b, _consts[109]))
	aZ = *(*int64)(unsafe.Add(b, uint32(l0+60)))
	af = base.B2i32(base.I64_extend_i32_u(aI^aJ)|(aW^aX|(aY^aZ)) == 0)
S:
	if af != 0 {
		goto n
	}
	x = 0
	if d == x {
		goto T
	}
	aK = *(*int32)(unsafe.Add(b, uint32(d)))
	f = aK
U:
	switch f - 672 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	default:
	}
	switch f - 1094 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	if f != 64 {
		y = 0
		goto ab
	}
	e = 58623632
c:
	aL = *(*int32)(unsafe.Add(b, uint32(e)+4))
	y = aL
ab:
	if y == 0 {
		c = x
		goto a
	}
	m.StepsLeft = a - 1
	aM = Fn17091(m, w, y)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM != 0 {
		goto n
	}
	c = x
	goto a
R:
	af = 1
	goto S
T:
	f = 64
	goto U
aa:
	e = 58623680
	goto c
Z:
	e = 58623672
	goto c
X:
	e = 58623664
	goto c
W:
	e = 58623656
	goto c
V:
	e = 58623648
	goto c
Y:
	e = 58623640
	goto c
}
func Fn20241(m *base.Module, l0 int32) int32 {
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
	c = Fn17024(m, l0, 364)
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
	n = Fn17024(m, l, C)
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
	Fn16241(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+332))
	m.StepsLeft = b - 1
	Fn16236(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn17011(m, I, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+344))
	m.StepsLeft = b - 1
	Fn17011(m, K, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn15878(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+352))
	m.StepsLeft = b - 1
	Fn15310(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+356))
	m.StepsLeft = b - 1
	Fn15310(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17011(m, c, 9104388, 0)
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
	f = Fn16240(m)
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
	z = Fn16255(m, f, y)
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
	k = Fn17021(m, j)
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
func Fn20632(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn26280(m, 8615489, t)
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
	S = Fn17075(m, j, c+12)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, N, 8498609)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, h, O, O)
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
	W = Fn26280(m, 8615503, x)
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
	X = Fn17075(m, l, c+12)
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
	ab = Fn26280(m, 8813122, B)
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
	ai = Fn26280(m, 8403311, F)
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
	ap = Fn26280(m, 8602824, J)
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
	aq = Fn17075(m, r, l0+84)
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
func Fn20639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cv, gF, cw, u, k, n, gG, j, l, cx, cy, gH, ae, az, cz, af int32
	var ag, U, cA, gI, cB, V, cC, O, gJ, gK, P, cD, cE, gL, ah, aA int32
	var cF, ai, aj, W, cG, gM, cH, X, gN, gO, c, cI, cJ, cK, o, p int32
	var cL, v, cM, ak, g, cN, aB, cO, cP, cQ, gP, gQ, gR, aC, cR, aD int32
	var cS, cT, cU, gS, gT, gU, aE, cV, aF, cW, cX, cY, gV, gW, gX, aG int32
	var cZ, aH, c0, c1, c2, gY, gZ, g0, aI, c3, aJ, c4, c5, c6, g1, g2 int32
	var g3, aK, c7, aL, c8, c9, da, g4, g5, g6, aM, db, aN, dc, dd, de int32
	var g7, g8, g9, aO, aP, df, aQ, aR, dg, dh, ha, hb, hc, di, dj, dk int32
	var B, C, aS, w, Q, dl, dm, aT, dn, aU, aV, do, dp, hd, he, hf int32
	var dq, dr, aW, ds, aX, aY, dt, du, hg, hh, hi, dv, dw, aZ, dx, a0 int32
	var a1, dy, dz, hj, hk, hl, dA, dB, a2, dC, a3, a4, dD, dE, hm, hn int32
	var ho, dF, dG, a5, dH, a6, a7, dI, dJ, hp, hq, hr, dK, dL, a8, dM int32
	var a9, ba, dN, dO, hs, ht, hu, dP, bb, dQ, bc, dR, dS, dT, hv, hw int32
	var hx, D, E, d, dU, dV, dW, q, r, dX, x, dY, al, h, dZ, bd int32
	var d0, d1, d2, hy, hz, hA, be, d3, bf, d4, d5, d6, hB, hC, hD, bg int32
	var d7, bh, d8, d9, ea, hE, hF, hG, bi, eb, bj, ec, ed, ee, hH, hI int32
	var hJ, bk, ef, bl, eg, eh, ei, hK, hL, hM, bm, ej, bn, ek, el, em int32
	var hN, hO, hP, bo, en, bp, eo, ep, eq, hQ, hR, hS, bq, br, er, bs int32
	var bt, es, et, hT, hU, hV, eu, ev, ew, F, G, bu, y, R, ex, ey int32
	var bv, ez, bw, bx, eA, eB, hW, hX, hY, eC, eD, by, eE, bz, bA, eF int32
	var eG, hZ, h0, h1, eH, eI, bB, eJ, bC, bD, eK, eL, h2, h3, h4, eM int32
	var eN, bE, eO, bF, bG, eP, eQ, h5, h6, h7, eR, eS, bH, eT, bI, bJ int32
	var eU, eV, h8, h9, ia, eW, eX, bK, eY, bL, bM, eZ, e0, ib, ic, id int32
	var e1, bN, e2, bO, e3, e4, e5, ie, ig, ih, H, I, f, e6, e7, ii int32
	var am, bP, e8, an, ao, Y, e9, ij, fa, Z, ik, il, S, fb, fc, im int32
	var ap, bQ, fd, aq, ar, aa, fe, in, ff, ab, io, ip, fg, as, fh, at int32
	var iq, au, ir, fi, is, it, fj, iu, iv, fk, iw, ix, fl, fm, fn, fo int32
	var iy, av, bR, fp, aw, ax, ac, fq, iz, fr, ad, e, fs, ft, fu, s int32
	var t, fv, z, fw, ay, i, fx, bS, fy, fz, fA, iA, iB, iC, bT, fB int32
	var bU, fC, fD, fE, iD, iE, iF, bV, fF, bW, fG, fH, fI, iG, iH, iI int32
	var bX, fJ, bY, fK, fL, fM, iJ, iK, iL, bZ, fN, b0, fO, fP, fQ, iM int32
	var iN, iO, b1, fR, b2, fS, fT, fU, iP, iQ, iR, b3, fV, b4, fW, fX int32
	var fY, iS, iT, iU, b5, b6, fZ, b7, b8, f0, f1, iV, iW, iX, f2, f3 int32
	var f4, J, K, b9, A, T, f5, f6, ca, f7, cb, cc, f8, f9, iY, iZ int32
	var i0, ga, gb, cd, gc, ce, cf, gd, ge, i1, i2, i3, gf, gg, cg, gh int32
	var ch, ci, gi, gj, i4, i5, i6, gk, gl, cj, gm, ck, cl, gn, gp, i7 int32
	var i8, i9, gq, gr, cm, gs, cn, co, gt, gu, ja, jb, jc, gv, gw, cp int32
	var gx, cq, cr, gy, gz, jd, je, jf, gA, cs, gB, ct, gC, gD, gE, jg int32
	var jh, ji, L, N, cu int32
	_, _, _, _ = gJ, gN, ik, io
	cv = 0
	gF = m.G0
	cw = 16
	u = gF - cw
	m.G0 = u
	k = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	if base.B2i32(k != -1)&base.B2i32(l3 != k+cw) != 0 {
		cu = cv
		goto j
	}
	n = l0 + 128
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if gG&2 != 0 {
		goto k
	}
	d = l0 + 130
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	dW = int32(uint32(l3) >> 3)
	if dW != 0 {
		goto l
	}
	F = l2
	G = l1
	bu = dU
	y = dV
m:
	R = l3 & 7
	if R == 0 {
		H = bu
		I = y
		goto a
	}
	ex = 1
	ey = y + ex
	bv = 255
	ez = d + ey&bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	bx = bw + bu
	eA = d + bx&bv
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	*(*uint8)(unsafe.Add(a, uint32(ez))) = uint8(eB)
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(bw)
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bw+eB)&bv))))
	hY = hW ^ hX
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(hY)
	if R == ex {
		goto n
	}
	eC = 2
	eD = y + eC
	by = 255
	eE = d + eD&by
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	bA = bz + bx
	eF = d + bA&by
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(eG)
	*(*uint8)(unsafe.Add(a, uint32(eF))) = uint8(bz)
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bz+eG)&by))))
	h1 = hZ ^ h0
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(h1)
	if R == eC {
		goto o
	}
	eH = 3
	eI = y + eH
	bB = 255
	eJ = d + eI&bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	bD = bC + bA
	eK = d + bD&bB
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(eL)
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(bC)
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bC+eL)&bB))))
	h4 = h2 ^ h3
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(h4)
	if R == eH {
		goto p
	}
	eM = 4
	eN = y + eM
	bE = 255
	eO = d + eN&bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	bG = bF + bD
	eP = d + bG&bE
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	*(*uint8)(unsafe.Add(a, uint32(eO))) = uint8(eQ)
	*(*uint8)(unsafe.Add(a, uint32(eP))) = uint8(bF)
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bF+eQ)&bE))))
	h7 = h5 ^ h6
	*(*uint8)(unsafe.Add(a, uint32(G)+3)) = uint8(h7)
	if R == eM {
		goto q
	}
	eR = 5
	eS = y + eR
	bH = 255
	eT = d + eS&bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	bJ = bI + bG
	eU = d + bJ&bH
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	*(*uint8)(unsafe.Add(a, uint32(eT))) = uint8(eV)
	*(*uint8)(unsafe.Add(a, uint32(eU))) = uint8(bI)
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bI+eV)&bH))))
	ia = h8 ^ h9
	*(*uint8)(unsafe.Add(a, uint32(G)+4)) = uint8(ia)
	eW = R - eR
	if eW == 0 {
		goto r
	}
	eX = y + 6
	bK = 255
	eY = d + eX&bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	bM = bL + bJ
	eZ = d + bM&bK
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(e0)
	*(*uint8)(unsafe.Add(a, uint32(eZ))) = uint8(bL)
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(F)+5)))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(d+(e0+bL)&bK))))
	id = ib ^ ic
	*(*uint8)(unsafe.Add(a, uint32(G)+5)) = uint8(id)
	if eW == 1 {
		goto s
	}
	e1 = y + 7
	bN = 255
	e2 = d + e1&bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	e3 = bO + bM
	e4 = d + e3&bN
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	*(*uint8)(unsafe.Add(a, uint32(e2))) = uint8(e5)
	*(*uint8)(unsafe.Add(a, uint32(e4))) = uint8(bO)
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(F)+6)))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bO+e5)&bN))))
	ih = ie ^ ig
	*(*uint8)(unsafe.Add(a, uint32(G)+6)) = uint8(ih)
	H = e3
	I = e1
a:
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(I)
	f = l0 + 576
	if k != -1 {
		goto t
	}
	if l3 == 0 {
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fo = fn + l3<<3
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fo
	iy = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = iy + base.B2i32(uint32(fo) < uint32(fn)) + int32(uint32(l3)>>29)
	av = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if av != 0 {
		goto u
	}
	ax = l1
	ac = l3
v:
	fq = int32(uint32(ac) >> 6)
	if fq != 0 {
		goto w
	}
	fr = ax
	ad = ac
x:
	if ad == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = ad
	if ad == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+600, fr, ad)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = -1
	cu = 1
j:
	m.G0 = u + 16
	m.StepsLeft = b
	return cu
y:
	e = l0 + 130
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	fu = int32(uint32(l3) >> 3)
	if fu != 0 {
		goto z
	}
	J = l2
	K = l1
	b9 = fs
	A = ft
A:
	T = l3 & 7
	if T == 0 {
		L = b9
		N = A
		goto c
	}
	f5 = 1
	f6 = A + f5
	ca = 255
	f7 = e + f6&ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	cc = cb + b9
	f8 = e + cc&ca
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	*(*uint8)(unsafe.Add(a, uint32(f7))) = uint8(f9)
	*(*uint8)(unsafe.Add(a, uint32(f8))) = uint8(cb)
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+(cb+f9)&ca))))
	i0 = iY ^ iZ
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(i0)
	if T == f5 {
		goto B
	}
	ga = 2
	gb = A + ga
	cd = 255
	gc = e + gb&cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	cf = ce + cc
	gd = e + cf&cd
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	*(*uint8)(unsafe.Add(a, uint32(gc))) = uint8(ge)
	*(*uint8)(unsafe.Add(a, uint32(gd))) = uint8(ce)
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+(ce+ge)&cd))))
	i3 = i1 ^ i2
	*(*uint8)(unsafe.Add(a, uint32(K)+1)) = uint8(i3)
	if T == ga {
		goto C
	}
	gf = 3
	gg = A + gf
	cg = 255
	gh = e + gg&cg
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	ci = ch + cf
	gi = e + ci&cg
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	*(*uint8)(unsafe.Add(a, uint32(gh))) = uint8(gj)
	*(*uint8)(unsafe.Add(a, uint32(gi))) = uint8(ch)
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+(ch+gj)&cg))))
	i6 = i4 ^ i5
	*(*uint8)(unsafe.Add(a, uint32(K)+2)) = uint8(i6)
	if T == gf {
		goto D
	}
	gk = 4
	gl = A + gk
	cj = 255
	gm = e + gl&cj
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	cl = ck + ci
	gn = e + cl&cj
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn))))
	*(*uint8)(unsafe.Add(a, uint32(gm))) = uint8(gp)
	*(*uint8)(unsafe.Add(a, uint32(gn))) = uint8(ck)
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+3)))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+(ck+gp)&cj))))
	i9 = i7 ^ i8
	*(*uint8)(unsafe.Add(a, uint32(K)+3)) = uint8(i9)
	if T == gk {
		goto E
	}
	gq = 5
	gr = A + gq
	cm = 255
	gs = e + gr&cm
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(gs))))
	co = cn + cl
	gt = e + co&cm
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	*(*uint8)(unsafe.Add(a, uint32(gs))) = uint8(gu)
	*(*uint8)(unsafe.Add(a, uint32(gt))) = uint8(cn)
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(e+(cn+gu)&cm))))
	jc = ja ^ jb
	*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(jc)
	gv = T - gq
	if gv == 0 {
		goto F
	}
	gw = A + 6
	cp = 255
	gx = e + gw&cp
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	cr = cq + co
	gy = e + cr&cp
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(gy))))
	*(*uint8)(unsafe.Add(a, uint32(gx))) = uint8(gz)
	*(*uint8)(unsafe.Add(a, uint32(gy))) = uint8(cq)
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(J)+5)))
	je = int32(*(*uint8)(unsafe.Add(a, uint32(e+(gz+cq)&cp))))
	jf = jd ^ je
	*(*uint8)(unsafe.Add(a, uint32(K)+5)) = uint8(jf)
	if gv == 1 {
		goto G
	}
	gA = A + 7
	cs = 255
	gB = e + gA&cs
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	gC = ct + cr
	gD = e + gC&cs
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	*(*uint8)(unsafe.Add(a, uint32(gB))) = uint8(gE)
	*(*uint8)(unsafe.Add(a, uint32(gD))) = uint8(ct)
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(J)+6)))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(e+(ct+gE)&cs))))
	ji = jg ^ jh
	*(*uint8)(unsafe.Add(a, uint32(K)+6)) = uint8(ji)
	L = gC
	N = gA
c:
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(N)
	goto b
k:
	j = l0 + 576
	if k == -1 {
		goto H
	}
	l = k
I:
	if l == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cy = cx + l<<3
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cy
	gH = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = gH + base.B2i32(uint32(cy) < uint32(cx)) + int32(uint32(l)>>29)
	ae = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if ae != 0 {
		goto J
	}
	ag = l2
	U = l
K:
	cA = int32(uint32(U) >> 6)
	if cA != 0 {
		goto L
	}
	cB = ag
	V = U
M:
	if V == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = V
	if V == 0 {
		goto e
	}
	base.MemoryCopy(m, l0+600, cB, V)
e:
	if l3 == l {
		goto y
	}
	cC = 0
	if base.B2i32(l == cC)|base.B2i32(l1 == l2) == cC {
		goto N
	}
O:
	O = l1 + l
	m.StepsLeft = b - 1
	gJ = Fn17203(m, O, j)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto f
	}
	base.MemoryCopy(m, j, l0+484, int32(92))
	P = 16
	cD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cE = cD + 128
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cE
	gL = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = gL + base.B2i32(uint32(cE) < uint32(cD)) + 0
	ah = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if ah != 0 {
		goto P
	}
	aj = O
	W = P
Q:
	cG = int32(uint32(W) >> 6)
	if cG != 0 {
		goto R
	}
	cH = aj
	X = W
S:
	if X == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = X
	if X == 0 {
		goto h
	}
	base.MemoryCopy(m, l0+600, cH, X)
h:
	m.StepsLeft = b - 1
	gN = Fn17203(m, O, j)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto f
	}
	c = l0 + 130
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	cK = int32(uint32(l3) >> 3)
	if cK != 0 {
		goto T
	}
	B = l1
	C = l1
	aS = cI
	w = cJ
U:
	Q = l3 & 7
	if Q == 0 {
		D = aS
		E = w
		goto d
	}
	dl = 1
	dm = w + dl
	aT = 255
	dn = c + dm&aT
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	aV = aU + aS
	do = c + aV&aT
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(dp)
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(aU)
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aU+dp)&aT))))
	hf = hd ^ he
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(hf)
	if Q == dl {
		goto V
	}
	dq = 2
	dr = w + dq
	aW = 255
	ds = c + dr&aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	aY = aX + aV
	dt = c + aY&aW
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(du)
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(aX)
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aX+du)&aW))))
	hi = hg ^ hh
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(hi)
	if Q == dq {
		goto W
	}
	dv = 3
	dw = w + dv
	aZ = 255
	dx = c + dw&aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	a1 = a0 + aY
	dy = c + a1&aZ
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(dz)
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(a0)
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(c+(a0+dz)&aZ))))
	hl = hj ^ hk
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(hl)
	if Q == dv {
		goto X
	}
	dA = 4
	dB = w + dA
	a2 = 255
	dC = c + dB&a2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	a4 = a3 + a1
	dD = c + a4&a2
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(dE)
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(a3)
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(c+(a3+dE)&a2))))
	ho = hm ^ hn
	*(*uint8)(unsafe.Add(a, uint32(C)+3)) = uint8(ho)
	if Q == dA {
		goto Y
	}
	dF = 5
	dG = w + dF
	a5 = 255
	dH = c + dG&a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	a7 = a6 + a4
	dI = c + a7&a5
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(dJ)
	*(*uint8)(unsafe.Add(a, uint32(dI))) = uint8(a6)
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(c+(a6+dJ)&a5))))
	hr = hp ^ hq
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(hr)
	dK = Q - dF
	if dK == 0 {
		goto Z
	}
	dL = w + 6
	a8 = 255
	dM = c + dL&a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	ba = a9 + a7
	dN = c + ba&a8
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(dO)
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(a9)
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(c+(dO+a9)&a8))))
	hu = hs ^ ht
	*(*uint8)(unsafe.Add(a, uint32(C)+5)) = uint8(hu)
	if dK == 1 {
		goto aa
	}
	dP = w + 7
	bb = 255
	dQ = c + dP&bb
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	dR = bc + ba
	dS = c + dR&bb
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(dT)
	*(*uint8)(unsafe.Add(a, uint32(dS))) = uint8(bc)
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(c+(bc+dT)&bb))))
	hx = hv ^ hw
	*(*uint8)(unsafe.Add(a, uint32(C)+6)) = uint8(hx)
	D = dR
	E = dP
d:
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(E)
	goto b
H:
	l = l3
	goto I
L:
	m.StepsLeft = b - 1
	Fn17201(m, j, ag, cA)
	a = m.M
	b = m.StepsLeft
	cB = ag + U&-64
	V = U & 63
	goto M
ab:
	if l != 0 {
		goto ac
	}
ad:
	gI = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = gI + l
	goto e
J:
	az = l0 + 600
	cz = az + ae
	if uint32(l+ae|l) < 64 {
		goto ab
	}
	af = 64 - ae
	if af != 0 {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	Fn17201(m, j, az, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, az, int32(0), int32(68))
	ag = l2 + af
	U = l - af
	goto K
ae:
	base.MemoryCopy(m, cz, l2, af)
	goto af
ac:
	base.MemoryCopy(m, cz, l2, l)
	goto ad
N:
	base.MemoryCopy(m, l1, l2, l)
	goto O
f:
	m.StepsLeft = b
	return 0
R:
	m.StepsLeft = b - 1
	Fn17201(m, j, aj, cG)
	a = m.M
	b = m.StepsLeft
	cH = aj + W&-64
	X = W & 63
	goto S
ag:
	base.MemoryCopy(m, cF, O, P)
	gM = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = gM + P
	goto h
P:
	aA = l0 + 600
	cF = aA + ah
	if uint32(P+ah|P) < 64 {
		goto ag
	}
	ai = 64 - ah
	if ai != 0 {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	Fn17201(m, j, aA, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, aA, int32(0), int32(68))
	aj = O + ai
	W = P - ai
	goto Q
ah:
	base.MemoryCopy(m, cF, O, ai)
	goto ai
T:
	o = l1
	p = l1
	cL = cI
	v = cJ
	cM = cK
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 1
	g = 255
	cN = c + (v+ak)&g
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	cO = cL + aB
	cP = c + cO&g
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(cQ)
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(aB)
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aB+cQ)&g))))
	gR = gP ^ gQ
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(gR)
	aC = 2
	cR = c + (v+aC)&g
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	cS = cO + aD
	cT = c + cS&g
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(aD)
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(o+ak))))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aD+cU)&g))))
	gU = gS ^ gT
	*(*uint8)(unsafe.Add(a, uint32(p+ak))) = uint8(gU)
	aE = 3
	cV = c + (v+aE)&g
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	cW = aF + cS
	cX = c + cW&g
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(cY)
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(aF)
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(o+aC))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aF+cY)&g))))
	gX = gV ^ gW
	*(*uint8)(unsafe.Add(a, uint32(p+aC))) = uint8(gX)
	aG = 4
	cZ = c + (v+aG)&g
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	c0 = aH + cW
	c1 = c + c0&g
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(c2)
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(aH)
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(o+aE))))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aH+c2)&g))))
	g0 = gY ^ gZ
	*(*uint8)(unsafe.Add(a, uint32(p+aE))) = uint8(g0)
	aI = 5
	c3 = c + (v+aI)&g
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	c4 = aJ + c0
	c5 = c + c4&g
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(aJ)
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(o+aG))))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aJ+c6)&g))))
	g3 = g1 ^ g2
	*(*uint8)(unsafe.Add(a, uint32(p+aG))) = uint8(g3)
	aK = 6
	c7 = c + (v+aK)&g
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	c8 = aL + c4
	c9 = c + c8&g
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(da)
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(aL)
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(o+aI))))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aL+da)&g))))
	g6 = g4 ^ g5
	*(*uint8)(unsafe.Add(a, uint32(p+aI))) = uint8(g6)
	aM = 7
	db = c + (v+aM)&g
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	dc = aN + c8
	dd = c + dc&g
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(de)
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(aN)
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+aK))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aN+de)&g))))
	g9 = g7 ^ g8
	*(*uint8)(unsafe.Add(a, uint32(p+aK))) = uint8(g9)
	aO = 8
	aP = v + aO
	df = c + aP&g
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	aR = dc + aQ
	dg = c + aR&g
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(dh)
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(aQ)
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(o+aM))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aQ+dh)&g))))
	hc = ha ^ hb
	*(*uint8)(unsafe.Add(a, uint32(p+aM))) = uint8(hc)
	di = p + aO
	dj = o + aO
	dk = cM - ak
	if dk != 0 {
		o = dj
		p = di
		cL = aR
		v = aP
		cM = dk
		goto aj
	}
	B = dj
	C = di
	aS = aR
	w = aP
	goto U
V:
	D = aV
	E = dm
	goto d
W:
	D = aY
	E = dr
	goto d
X:
	D = a1
	E = dw
	goto d
Y:
	D = a4
	E = dB
	goto d
Z:
	D = a7
	E = dG
	goto d
aa:
	D = ba
	E = dL
	goto d
l:
	q = l2
	r = l1
	dX = dU
	x = dV
	dY = dW
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 1
	h = 255
	dZ = d + (x+al)&h
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	d0 = dX + bd
	d1 = d + d0&h
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(d2)
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(bd)
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bd+d2)&h))))
	hA = hy ^ hz
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(hA)
	be = 2
	d3 = d + (x+be)&h
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	d4 = d0 + bf
	d5 = d + d4&h
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	*(*uint8)(unsafe.Add(a, uint32(d3))) = uint8(d6)
	*(*uint8)(unsafe.Add(a, uint32(d5))) = uint8(bf)
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(q+al))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bf+d6)&h))))
	hD = hB ^ hC
	*(*uint8)(unsafe.Add(a, uint32(r+al))) = uint8(hD)
	bg = 3
	d7 = d + (x+bg)&h
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	d8 = bh + d4
	d9 = d + d8&h
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(ea)
	*(*uint8)(unsafe.Add(a, uint32(d9))) = uint8(bh)
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(q+be))))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bh+ea)&h))))
	hG = hE ^ hF
	*(*uint8)(unsafe.Add(a, uint32(r+be))) = uint8(hG)
	bi = 4
	eb = d + (x+bi)&h
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ec = bj + d8
	ed = d + ec&h
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(ee)
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(bj)
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(q+bg))))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bj+ee)&h))))
	hJ = hH ^ hI
	*(*uint8)(unsafe.Add(a, uint32(r+bg))) = uint8(hJ)
	bk = 5
	ef = d + (x+bk)&h
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	eg = bl + ec
	eh = d + eg&h
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(ei)
	*(*uint8)(unsafe.Add(a, uint32(eh))) = uint8(bl)
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(q+bi))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bl+ei)&h))))
	hM = hK ^ hL
	*(*uint8)(unsafe.Add(a, uint32(r+bi))) = uint8(hM)
	bm = 6
	ej = d + (x+bm)&h
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	ek = bn + eg
	el = d + ek&h
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	*(*uint8)(unsafe.Add(a, uint32(ej))) = uint8(em)
	*(*uint8)(unsafe.Add(a, uint32(el))) = uint8(bn)
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(q+bk))))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bn+em)&h))))
	hP = hN ^ hO
	*(*uint8)(unsafe.Add(a, uint32(r+bk))) = uint8(hP)
	bo = 7
	en = d + (x+bo)&h
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	eo = bp + ek
	ep = d + eo&h
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	*(*uint8)(unsafe.Add(a, uint32(en))) = uint8(eq)
	*(*uint8)(unsafe.Add(a, uint32(ep))) = uint8(bp)
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(q+bm))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bp+eq)&h))))
	hS = hQ ^ hR
	*(*uint8)(unsafe.Add(a, uint32(r+bm))) = uint8(hS)
	bq = 8
	br = x + bq
	er = d + br&h
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	bt = eo + bs
	es = d + bt&h
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	*(*uint8)(unsafe.Add(a, uint32(er))) = uint8(et)
	*(*uint8)(unsafe.Add(a, uint32(es))) = uint8(bs)
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(q+bo))))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bs+et)&h))))
	hV = hT ^ hU
	*(*uint8)(unsafe.Add(a, uint32(r+bo))) = uint8(hV)
	eu = r + bq
	ev = q + bq
	ew = dY - al
	if ew != 0 {
		q = ev
		r = eu
		dX = bt
		x = br
		dY = ew
		goto ak
	}
	F = ev
	G = eu
	bu = bt
	y = br
	goto m
n:
	H = bx
	I = ey
	goto a
o:
	H = bA
	I = eD
	goto a
p:
	H = bD
	I = eI
	goto a
q:
	H = bG
	I = eN
	goto a
r:
	H = bJ
	I = eS
	goto a
s:
	H = bM
	I = eX
	goto a
t:
	if k == 0 {
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e7 = e6 + k<<3
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e7
	ii = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ii + base.B2i32(uint32(e7) < uint32(e6)) + int32(uint32(k)>>29)
	am = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if am != 0 {
		goto al
	}
	ao = l1
	Y = k
am:
	e9 = int32(uint32(Y) >> 6)
	if e9 != 0 {
		goto an
	}
	fa = ao
	Z = Y
ao:
	if Z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = Z
	if Z == 0 {
		goto g
	}
	base.MemoryCopy(m, l0+600, fa, Z)
g:
	m.StepsLeft = b - 1
	ik = Fn17203(m, u, f)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto f
	}
	base.MemoryCopy(m, f, l0+484, int32(92))
	S = 16
	fb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fc = fb + 128
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fc
	im = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = im + base.B2i32(uint32(fc) < uint32(fb)) + 0
	ap = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if ap != 0 {
		goto ap
	}
	ar = u
	aa = S
aq:
	fe = int32(uint32(aa) >> 6)
	if fe != 0 {
		goto ar
	}
	ff = ar
	ab = aa
as:
	if ab == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = ab
	if ab == 0 {
		goto i
	}
	base.MemoryCopy(m, l0+600, ff, ab)
i:
	m.StepsLeft = b - 1
	io = Fn17203(m, u, f)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto f
	}
	fg = 0
	as = fg
	fh = fg
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = l1 + k + as
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = u + as
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	fi = 1
	is = int32(*(*uint8)(unsafe.Add(a, uint32(at+fi))))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(au+fi))))
	fj = 2
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(at+fj))))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(au+fj))))
	fk = 3
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(at+fk))))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(au+fk))))
	fl = fh | (iq ^ ir) | (is ^ it) | (iu ^ iv) | (iw ^ ix)
	fm = as + 4
	if 16 != fm {
		as = fm
		fh = fl
		goto at
	}
	if fl&255 == 0 {
		goto b
	}
	cu = cv
	goto j
an:
	m.StepsLeft = b - 1
	Fn17201(m, f, ao, e9)
	a = m.M
	b = m.StepsLeft
	fa = ao + Y&-64
	Z = Y & 63
	goto ao
au:
	if k != 0 {
		goto av
	}
aw:
	ij = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = ij + k
	goto g
al:
	bP = l0 + 600
	e8 = bP + am
	if uint32(k+am|k) < 64 {
		goto au
	}
	an = 64 - am
	if an != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	Fn17201(m, f, bP, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, bP, int32(0), int32(68))
	ao = l1 + an
	Y = k - an
	goto am
ax:
	base.MemoryCopy(m, e8, l1, an)
	goto ay
av:
	base.MemoryCopy(m, e8, l1, k)
	goto aw
ar:
	m.StepsLeft = b - 1
	Fn17201(m, f, ar, fe)
	a = m.M
	b = m.StepsLeft
	ff = ar + aa&-64
	ab = aa & 63
	goto as
az:
	base.MemoryCopy(m, fd, u, S)
	in = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = in + S
	goto i
ap:
	bQ = l0 + 600
	fd = bQ + ap
	if uint32(S+ap|S) < 64 {
		goto az
	}
	aq = 64 - ap
	if aq != 0 {
		goto aA
	}
aB:
	m.StepsLeft = b - 1
	Fn17201(m, f, bQ, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, bQ, int32(0), int32(68))
	ar = u + aq
	aa = S - aq
	goto aq
aA:
	base.MemoryCopy(m, fd, u, aq)
	goto aB
w:
	m.StepsLeft = b - 1
	Fn17201(m, f, ax, fq)
	a = m.M
	b = m.StepsLeft
	fr = ax + ac&-64
	ad = ac & 63
	goto x
aC:
	if l3 != 0 {
		goto aD
	}
aE:
	iz = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = iz + l3
	goto b
u:
	bR = l0 + 600
	fp = bR + av
	if uint32(l3+av|l3) < 64 {
		goto aC
	}
	aw = 64 - av
	if aw != 0 {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	Fn17201(m, f, bR, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, bR, int32(0), int32(68))
	ax = l1 + aw
	ac = l3 - aw
	goto v
aF:
	base.MemoryCopy(m, fp, l1, aw)
	goto aG
aD:
	base.MemoryCopy(m, fp, l1, l3)
	goto aE
z:
	s = l2
	t = l1
	fv = fs
	z = ft
	fw = fu
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 1
	i = 255
	fx = e + (z+ay)&i
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	fy = fv + bS
	fz = e + fy&i
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	*(*uint8)(unsafe.Add(a, uint32(fx))) = uint8(fA)
	*(*uint8)(unsafe.Add(a, uint32(fz))) = uint8(bS)
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(e+(bS+fA)&i))))
	iC = iA ^ iB
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(iC)
	bT = 2
	fB = e + (z+bT)&i
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	fC = fy + bU
	fD = e + fC&i
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	*(*uint8)(unsafe.Add(a, uint32(fB))) = uint8(fE)
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(bU)
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(s+ay))))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(e+(bU+fE)&i))))
	iF = iD ^ iE
	*(*uint8)(unsafe.Add(a, uint32(t+ay))) = uint8(iF)
	bV = 3
	fF = e + (z+bV)&i
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	fG = bW + fC
	fH = e + fG&i
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	*(*uint8)(unsafe.Add(a, uint32(fF))) = uint8(fI)
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(bW)
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(s+bT))))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(e+(bW+fI)&i))))
	iI = iG ^ iH
	*(*uint8)(unsafe.Add(a, uint32(t+bT))) = uint8(iI)
	bX = 4
	fJ = e + (z+bX)&i
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	fK = bY + fG
	fL = e + fK&i
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	*(*uint8)(unsafe.Add(a, uint32(fJ))) = uint8(fM)
	*(*uint8)(unsafe.Add(a, uint32(fL))) = uint8(bY)
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(s+bV))))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(e+(bY+fM)&i))))
	iL = iJ ^ iK
	*(*uint8)(unsafe.Add(a, uint32(t+bV))) = uint8(iL)
	bZ = 5
	fN = e + (z+bZ)&i
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	fO = b0 + fK
	fP = e + fO&i
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	*(*uint8)(unsafe.Add(a, uint32(fN))) = uint8(fQ)
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(b0)
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(s+bX))))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(e+(b0+fQ)&i))))
	iO = iM ^ iN
	*(*uint8)(unsafe.Add(a, uint32(t+bX))) = uint8(iO)
	b1 = 6
	fR = e + (z+b1)&i
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	fS = b2 + fO
	fT = e + fS&i
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	*(*uint8)(unsafe.Add(a, uint32(fR))) = uint8(fU)
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(b2)
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(s+bZ))))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+(b2+fU)&i))))
	iR = iP ^ iQ
	*(*uint8)(unsafe.Add(a, uint32(t+bZ))) = uint8(iR)
	b3 = 7
	fV = e + (z+b3)&i
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	fW = b4 + fS
	fX = e + fW&i
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	*(*uint8)(unsafe.Add(a, uint32(fV))) = uint8(fY)
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(b4)
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(s+b1))))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(e+(b4+fY)&i))))
	iU = iS ^ iT
	*(*uint8)(unsafe.Add(a, uint32(t+b1))) = uint8(iU)
	b5 = 8
	b6 = z + b5
	fZ = e + b6&i
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	b8 = fW + b7
	f0 = e + b8&i
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	*(*uint8)(unsafe.Add(a, uint32(fZ))) = uint8(f1)
	*(*uint8)(unsafe.Add(a, uint32(f0))) = uint8(b7)
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(s+b3))))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(e+(b7+f1)&i))))
	iX = iV ^ iW
	*(*uint8)(unsafe.Add(a, uint32(t+b3))) = uint8(iX)
	f2 = t + b5
	f3 = s + b5
	f4 = fw - ay
	if f4 != 0 {
		s = f3
		t = f2
		fv = b8
		z = b6
		fw = f4
		goto aH
	}
	J = f3
	K = f2
	b9 = b8
	A = b6
	goto A
B:
	L = cc
	N = f6
	goto c
C:
	L = cf
	N = gb
	goto c
D:
	L = ci
	N = gg
	goto c
E:
	L = cl
	N = gl
	goto c
F:
	L = co
	N = gr
	goto c
G:
	L = cr
	N = gw
	goto c
}
func Fn20751(m *base.Module, l0 int32) {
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
	Fn20725(m, O)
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
func Fn20792(m *base.Module, l0 int32) int32 {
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
func Fn21028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, u, v, w, x, y, z, d, k, h, e, l, A, n, f, B int32
	var o, C, D, i, g, p, E, q, r, c, F, G, s, t, H, I int32
	_ = y
	j = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[110])))
	if uint32(l1) < uint32(j) {
		goto d
	}
	h = j
e:
	if uint32(h) < uint32(l1) {
		goto f
	}
	if l3 != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
d:
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	w = Fn20797(m, u, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	y = Fn13895(m, l0+12)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		d = 0
		*(*int32)(unsafe.Add(b, uint32(l0)+28)) = d
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l0 + 72
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d
		k = l0 + 8264
		*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[111]))) = k
		*(*int32)(unsafe.Add(b, uint32(l0)+24)) = l0 + 4168
		*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[112]))) = k
		*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[110]))) = d
		h = d
		goto e
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
b:
	i = l2
	g = l3
	p = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[111])))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[112])))
	r = E - q
	if uint32(r) < uint32(g) {
		goto i
	}
	c = g
j:
	if c != 0 {
		goto k
	}
l:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[112]))) = F + c
	G = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[110]))) = G + c
	s = c + p
	t = g - c
	if t != 0 {
		goto m
	}
c:
	m.StepsLeft = a
	return s
f:
	e = l1 - h
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[112])))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[111])))
	n = A - l
	if uint32(n) < uint32(e) {
		goto o
	}
	f = e
p:
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[112]))) = l + f
	B = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[110]))) = f + B
	o = e - f
	if o == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	C = Fn21031(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = o
		goto n
	}
	m.StepsLeft = a
	return 0
q:
	if l3 != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
o:
	f = n
	goto p
i:
	c = r
	goto j
k:
	base.MemoryCopy(m, i, q, c)
	goto l
m:
	m.StepsLeft = a - 1
	H = Fn21031(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		i = c + i
		g = t
		p = s
		goto h
	}
	goto c
	goto c
}
func Fn21082(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn21127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var d, c, l, n, o, b, e, p, i, q, j, r, s, t, f, u int32
	var v, k, g int32
	var w, x, y, z, h, A, B, C, D int64
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+760))
	base.MemoryFill(m, l0, d, int32(780))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if l3 == d {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l3)+156))
		b = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 56
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 20
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
		w = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
		p = *(*int32)(unsafe.Add(a, uint32(b)+52))
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
		x = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
		y = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+44))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
		*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 0
		i = 0
		if base.B2i32(l2 == i)|base.B2i32(l4 == i) != 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l2)+40))
			j = *(*int32)(unsafe.Add(a, uint32(q)))
			if j == 0 {
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(j)))
				*(*int32)(unsafe.Add(a, uint32(l0)+72)) = r
				s = *(*int32)(unsafe.Add(a, uint32(l3)+156))
				t = *(*int32)(unsafe.Add(a, uint32(s)+36))
				*(*int32)(unsafe.Add(a, uint32(l0)+68)) = t
			}
		}
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
	A = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = A
	B = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = B
	C = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = C
	D = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c
	f = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+732)) = f
	u = *(*int32)(unsafe.Add(a, uint32(c)+1352))
	*(*int32)(unsafe.Add(a, uint32(l0)+748)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+1412))
	if v == 1 {
		g = d
	} else {
		if uint32(f) < 1240 {
			g = 107
		} else {
			if uint32(f) < 33900 {
				k = 1131
			} else {
				k = 32768
			}
			g = k
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+772)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+760)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+740)) = g
	return
}
func Fn21279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, v, w, x, i, T, f, j, k, d, l, y, g, z, A, B int32
	var C, n, o, D, E, c, U, F, G, V, W, p, H, X, Y, Z int32
	var e, q, r, I, J, K, h, L, N, O, P, Q, s, aa, R, ab int32
	var ac, ad, t, ae, S int32
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = 16711935
	i = base.I32_rotr(w&x, int32(8)) | base.I32_rotr(w, int32(24))&x
	if i == u {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = T + l2
	j = i
	k = u
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(uint32(j+k) >> 1)
	l = v + d*12
	y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	g = 16711935
	z = 8
	A = 24
	B = base.I32_rotr(y&g, z) | base.I32_rotr(y, A)&g
	C = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(base.I32_rotr(C&g, z)|base.I32_rotr(C, A)&g) <= uint32(f) {
		goto f
	}
	n = k
	o = d
g:
	if uint32(n) < uint32(o) {
		j = o
		k = n
		goto e
	}
	c = 0
h:
	if l2 != 0 {
		goto i
	}
	S = c
j:
	m.StepsLeft = b
	return S
d:
	m.StepsLeft = b
	return 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(l)+24))
	E = 16711935
	c = base.I32_rotr(D&E, int32(8)) | base.I32_rotr(D, int32(24))&E
	goto h
f:
	if uint32(f) <= uint32(B) {
		goto k
	}
	n = d + 1
	o = j
	goto g
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(f) <= uint32(B) {
		G = d
		goto a
	}
	F = d + 1
	if F != i {
		G = F
		goto a
	}
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(V)
	if c != 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(p) < uint32(H) {
		goto n
	}
o:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ab)
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if ac == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = ad
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	S = t
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	t = c
	goto b
l:
	W = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if uint32(c) < uint32(W) {
		goto r
	}
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = X + p*12
	q = p
	r = Y + 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+16)))
	J = 16711935
	K = base.I32_rotr(I&J, int32(8)) | base.I32_rotr(I, int32(24))&J
	if uint32(K) < uint32(r) {
		goto t
	}
	h = K
u:
	L = *(*int32)(unsafe.Add(a, uint32(e+20)))
	N = 16711935
	if uint32(base.I32_rotr(L&N, int32(8))|base.I32_rotr(L, int32(24))&N) < uint32(h) {
		goto c
	}
	O = 24
	P = *(*int32)(unsafe.Add(a, uint32(e+O)))
	Q = 16711935
	s = base.I32_rotr(P&Q, int32(8)) | base.I32_rotr(P, O)&Q
	if s == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if !(uint32(aa) <= uint32(s)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
		goto p
	}
c:
	R = q + 1
	if H != R {
		e = e + 12
		q = R
		r = h
		goto s
	}
	goto o
t:
	h = r
	goto u
q:
	t = 0
	goto b
}
func Fn21288(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn20780(m, l1, 4, l, i, z, e+12)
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
func Fn21320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn20817(m, l1, 25303744, i)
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
	v = Fn20796(m, l1, c+12)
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
	t = Fn20800(m, l1, c+12)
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
func Fn21398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn21421(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = Fn20796(m, e, h)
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
	j = Fn20798(m, e, 2)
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
	F = Fn20800(m, e, h)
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
	r = Fn20800(m, e, h)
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
	f = Fn20722(m, y, 40, h)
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
	k = Fn21453(m, l0, F+o, f)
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
	u = Fn21452(m, l0, r+o, f+28, f, K)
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
func Fn21524(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, c, f, B, g, p, i, d, q, h, r, C, D, j, s, E int32
	var k, t, F, u, v, G, H, I, J, l, n, w, x, o, y, z int32
	var K, A, L, N, O int32
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if c == e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	if f == 0 {
		goto c
	}
	if f == 1 {
		n = e
		goto a
	}
	g = e
	p = e
	i = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l1 + g
	q = 12
	h = c + g
	r = *(*int32)(unsafe.Add(a, uint32(h+92)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d+q))) = C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h+88))))
	j = 2
	s = 4
	E = *(*int32)(unsafe.Add(a, uint32(r+D<<(uint(j)%32)-s)))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = E
	k = 8
	t = c + i
	F = *(*int32)(unsafe.Add(a, uint32(t+k)))
	*(*int32)(unsafe.Add(a, uint32(d+k))) = F
	u = 24
	v = *(*int32)(unsafe.Add(a, uint32(h+104)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = G
	H = *(*int32)(unsafe.Add(a, uint32(t+q)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h+100))))
	J = *(*int32)(unsafe.Add(a, uint32(v+I<<(uint(j)%32)-s)))
	*(*int32)(unsafe.Add(a, uint32(d+28))) = J
	l = p + j
	if f&-2 != l {
		g = g + u
		p = l
		i = i + k
		goto d
	}
	if f&1 != 0 {
		n = l
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 6
c:
	m.StepsLeft = b
	return 0
a:
	w = n * 12
	x = 8
	o = w + (l1 + x)
	y = c + 88 + w
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = K
	A = 2
	L = *(*int32)(unsafe.Add(a, uint32(c+x+n<<(uint(A)%32))))
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	O = *(*int32)(unsafe.Add(a, uint32(z+N<<(uint(A)%32)-4)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = O
	m.StepsLeft = b
	return 0
}
func Fn21549(m *base.Module, l0 int32) {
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
	Fn20724(m, c, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	m.StepsLeft = b - 1
	Fn20724(m, c, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	m.StepsLeft = b - 1
	Fn20724(m, c, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	m.StepsLeft = b - 1
	Fn20724(m, c, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	Fn20724(m, c, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	m.StepsLeft = b - 1
	Fn20724(m, c, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+432)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	m.StepsLeft = b - 1
	Fn20724(m, c, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+428)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	m.StepsLeft = b - 1
	Fn20724(m, c, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	m.StepsLeft = b - 1
	Fn20724(m, c, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	m.StepsLeft = b - 1
	Fn20724(m, c, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	m.StepsLeft = b - 1
	Fn20724(m, c, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	m.StepsLeft = b - 1
	Fn20724(m, c, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	m.StepsLeft = b - 1
	Fn20724(m, c, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	m.StepsLeft = b - 1
	Fn20724(m, c, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	m.StepsLeft = b - 1
	Fn20724(m, c, J)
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
	Fn20766(m, d)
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
func Fn21650(m *base.Module, l0 int32, l1 int32) {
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
	V = Fn21648(m, l0, f)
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
func Fn21679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = int32(*(*uint8)(unsafe.Add(g, uint32(int32(uint32(l2)>>1)&127)+uint32(_consts[117]))))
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
func Fn21814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a5, L, d, r, N, a6, a7, O, c, P, Q, R, S, T, a8, a9 int32
	var f, ba, U, e, s, t, bb, u, v, V, g, h, i, W, w, X int32
	var Y, Z, x, aa, ab, ac, ad, y, z, ae, af, ag, ah, ai, aj, ak int32
	var A, al, am, an, B, ao, ap, j, aq, ar, as, at, au, k, l, n int32
	var av, C, aw, ax, ay, D, az, aA, aB, aC, E, F, aD, aE, aF, aG int32
	var aH, aI, aJ, G, aK, aL, aM, aN, aO, o, p, q, aP, aQ, aR, bc int32
	var H, aS, I, aT, bd, J, aU, aV, K, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, be, bf, a4, bg, bh int32
	a5 = m.G0
	L = 16
	d = a5 - L
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if L <= l3 {
		goto d
	}
	O = l3
e:
	c = O
b:
	P = 1
	if c>>(uint(P)%32) < l3 {
		goto f
	}
	Q = 0
g:
	R = (l3 + c<<(uint(P)%32) + Q) << 2
	S = R + 16
	if uint32(S) <= 32512 {
		goto h
	}
	m.StepsLeft = b - 1
	a8 = Fn21606(m, d+12, S)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = a8
i:
	m.StepsLeft = b - 1
	Fn21738(m, f, l1, l4, l3)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	U = 2
	e = f + l3<<(uint(U)%32)
	s = c << (uint(U) % 32)
	t = e + s
	m.StepsLeft = b - 1
	Fn21776(m, e, c, f, l3, l2, l3, t)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	u = l3 << 1
	if c < u {
		goto j
	}
	m.StepsLeft = b - 1
	Fn21647(m, 8824337, 70, 8581520)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(l3) <= 60 {
		goto k
	}
	if uint32(l3) <= 120 {
		goto l
	}
	if uint32(l3) <= 598 {
		goto m
	}
	r = 1
	N = int32(uint32(l3+r) >> (uint(r) % 32))
	m.StepsLeft = b - 1
	a6 = Fn21767(m, N, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn21768(m, N, a6)
	a = m.M
	b = m.StepsLeft
	O = a7 << (uint(r) % 32)
	goto e
k:
	c = (l3 + 1) & 126
	goto b
l:
	c = (l3 + 3) & 252
	goto b
m:
	c = (l3 + 7) & 2040
	goto b
f:
	Q = c
	goto g
h:
	T = d - (R+31)&-16
	m.G0 = T
	f = T
	goto i
a:
	m.StepsLeft = b
	return
j:
	v = u - c
	V = 0
	if v != 1 {
		goto n
	}
	ai = t
	aj = e
	ak = l1
	A = V
o:
	al = *(*int32)(unsafe.Add(a, uint32(aj)))
	am = *(*int32)(unsafe.Add(a, uint32(ak)))
	an = al - am
	*(*int32)(unsafe.Add(a, uint32(ai))) = an - A
	B = base.B2i32(uint32(al) < uint32(am)) | base.B2i32(uint32(an) < uint32(A))
p:
	ao = e + u<<2 - s
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap - B
	if uint32(ap) < uint32(B) {
		goto q
	}
r:
	ar = l3 << 2
	as = l1 + ar
	at = e + ar
	au = 0
	if l3 != 1 {
		goto s
	}
	aH = l0
	aI = as
	aJ = at
	G = au
t:
	aK = *(*int32)(unsafe.Add(a, uint32(aI)))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aM = aK - aL
	*(*int32)(unsafe.Add(a, uint32(aH))) = aM - G
	aN = base.B2i32(uint32(aK) < uint32(aL)) | base.B2i32(uint32(aM) < uint32(G))
u:
	if aN != 0 {
		goto v
	}
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a4 != 0 {
		goto x
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
n:
	g = t
	h = e
	i = l1
	W = v & -2
	w = V
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = X - Y
	*(*int32)(unsafe.Add(a, uint32(g))) = Z - w
	x = 4
	aa = *(*int32)(unsafe.Add(a, uint32(h+x)))
	ab = *(*int32)(unsafe.Add(a, uint32(i+x)))
	ac = aa - ab
	ad = base.B2i32(uint32(X) < uint32(Y)) | base.B2i32(uint32(Z) < uint32(w))
	*(*int32)(unsafe.Add(a, uint32(g+x))) = ac - ad
	y = base.B2i32(uint32(aa) < uint32(ab)) | base.B2i32(uint32(ac) < uint32(ad))
	z = 8
	ae = g + z
	af = i + z
	ag = h + z
	ah = W - 2
	if ah != 0 {
		g = ae
		h = ag
		i = af
		W = ah
		w = y
		goto y
	}
	if v&1 == 0 {
		B = y
		goto p
	}
	ai = ae
	aj = ag
	ak = af
	A = y
	goto o
q:
	j = l3*12 - s + f + 4
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aq - 1
	if aq == 0 {
		j = j + 4
		goto z
	}
	goto r
s:
	k = l0
	l = as
	n = at
	av = l3 & -2
	C = au
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	ay = aw - ax
	*(*int32)(unsafe.Add(a, uint32(k))) = ay - C
	D = 4
	az = *(*int32)(unsafe.Add(a, uint32(l+D)))
	aA = *(*int32)(unsafe.Add(a, uint32(n+D)))
	aB = az - aA
	aC = base.B2i32(uint32(aw) < uint32(ax)) | base.B2i32(uint32(ay) < uint32(C))
	*(*int32)(unsafe.Add(a, uint32(k+D))) = aB - aC
	E = base.B2i32(uint32(az) < uint32(aA)) | base.B2i32(uint32(aB) < uint32(aC))
	F = 8
	aD = k + F
	aE = n + F
	aF = l + F
	aG = av - 2
	if aG != 0 {
		k = aD
		l = aF
		n = aE
		av = aG
		C = E
		goto A
	}
	if l3&1 == 0 {
		aN = E
		goto u
	}
	aH = aD
	aI = aF
	aJ = aE
	G = E
	goto t
v:
	aO = 0
	if l3 != 1 {
		goto B
	}
	a0 = l0
	a1 = l0
	a2 = l2
	a3 = aO
C:
	be = *(*int32)(unsafe.Add(a, uint32(a2)))
	bf = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = be + bf + a3
D:
	goto w
B:
	o = l0
	p = l0
	q = l2
	aP = l3 & -2
	aQ = aO
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	H = aR + bc
	aS = aQ + H
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	I = 4
	aT = *(*int32)(unsafe.Add(a, uint32(q+I)))
	bd = *(*int32)(unsafe.Add(a, uint32(p+I)))
	J = aT + bd
	aU = J + (base.B2i32(uint32(H) < uint32(aR)) | base.B2i32(uint32(aS) < uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(o+I))) = aU
	aV = base.B2i32(uint32(J) < uint32(aT)) | base.B2i32(uint32(aU) < uint32(J))
	K = 8
	aW = o + K
	aX = q + K
	aY = p + K
	aZ = aP - 2
	if aZ != 0 {
		o = aW
		p = aY
		q = aX
		aP = aZ
		aQ = aV
		goto E
	}
	if l3&1 == 0 {
		goto D
	}
	a0 = aW
	a1 = aY
	a2 = aX
	a3 = aV
	goto C
x:
	m.StepsLeft = b - 1
	Fn21607(m, a4)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn21960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	au = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if base.B2i32(H == 0)|base.B2i32(H != au) != 0 {
		L = H
		N = au
		goto g
	}
	I = v + 1
	J = 8514012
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
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[119]))) = aA
	m.StepsLeft = b - 1
	aB = Fn21883(m, aA<<(uint(az)%32))
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[120]))) = aB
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
	bp = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[120])))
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
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if base.B2i32(O == 0)|base.B2i32(O != aw) != 0 {
		S = O
		T = aw
		goto k
	}
	P = v + 1
	Q = 8513961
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
func Fn22025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, c, k, C, D, E, F, l, G, H, I, J, K, n, o int32
	var p, q, d, L, N, r, g, s, O, t, e, f, u, v, w, h int32
	var P, Q, i, x, R, S, T, j, y, U, V, W int32
	var z int64
	_, _, _ = L, R, U
	A = 0
	B = m.G0
	c = B - 80
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(k)
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	m.StepsLeft = b - 1
	Fn22816(m, c+24, l1, c+8, l3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < E {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+76))
	l = 3
	if uint32(l) < uint32(F-l) {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(uint32((H&223-65)&255) < 26) == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = int32(*(*int8)(unsafe.Add(a, uint32(I)+1)))
	if base.B2i32(uint32((J&223-65)&255) < 26) == 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if K == 0 {
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	f = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(uint32((f&223-65)&255) < 26) == 0 {
		goto a
	}
	if base.B2i32(uint32((e&223-65)&255) < 26) == 0 {
		goto a
	}
	if uint32((f-97)&255) < 26 {
		goto e
	}
	u = f
f:
	v = 26
	if uint32((e-97)&255) < uint32(v) {
		goto g
	}
	w = e
h:
	h = base.I32_extend8_s(u)*v + base.I32_extend8_s(w) - 1755
	if h < 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&536870908)+uint32(_consts[123])))
	if int32(uint32(P)>>(uint(h)%32))&1 == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	if uint32((i-97)&255) < 26 {
		goto i
	}
	x = i
j:
	m.StepsLeft = b - 1
	R = Fn21878(m, l0, base.I32_extend8_s(x), l3)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = int32(*(*int8)(unsafe.Add(a, uint32(T)+1)))
	if uint32((j-97)&255) < 26 {
		goto k
	}
	y = j
l:
	m.StepsLeft = b - 1
	U = Fn21878(m, l0, base.I32_extend8_s(y), l3)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn21835(m, c+24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		m.G0 = c + 80
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, _consts[124])) = 25349396
	base.MemoryCopy(m, int32(75676260), int32(25349408), int32(88))
	n = *(*int32)(unsafe.Add(a, _consts[125]))
	if n == 0 {
		goto m
	}
	p = n
n:
	q = *(*int32)(unsafe.Add(a, _consts[126]))
	if q == 32 {
		goto o
	}
	r = p
	g = q
p:
	*(*int32)(unsafe.Add(a, _consts[126])) = g + 1
	s = r + g<<2
	*(*int32)(unsafe.Add(a, uint32(s+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 14353
q:
	O = 1
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(O)
	goto d
m:
	o = 75681500
	*(*int32)(unsafe.Add(a, _consts[125])) = o
	p = o
	goto n
o:
	m.StepsLeft = b - 1
	d = Fn26302(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto q
	}
	L = 75681492
	N = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, _consts[125])) = d
	r = d
	g = 0
	goto p
e:
	u = f - 32
	goto f
g:
	w = e - 32
	goto h
i:
	x = i - 32
	goto j
k:
	y = j - 32
	goto l
}
func Fn22286(m *base.Module, l0 int32, l1 int32) {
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
	I = Fn22274(m, y)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23075(m, I)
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
func Fn22350(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, c, aC, aD, t, aE, u, aF, d, G, aG, H, j, i, v, aH int32
	var I, w, aI, J, k, K, L, x, N, aJ, y, O, P, Q, z, l int32
	var R, aK, S, T, n, o, e, A, aL, aM, U, B, p, V, W, q int32
	var X, Y, Z, C, aa, ab, ac, g, ad, ae, aN, af, ag, ah, ai, aj int32
	var ak, al, aO, aP, aQ, aR, aS, aT, aU, f, am, aV, aW, an, D, r int32
	var ao, ap, s, aq, ar, as, E, at, h, au, av, aX, aw, ax, ay, az int32
	var aA, aY, aZ, a0, a1, a2, a3, F, a4, a5, a6, a7, a8, a9, ba int32
	_, _, _, _, _, _, _ = aO, aQ, aS, aY, a0, a6, a8
	aB = m.G0
	c = aB - 272
	m.G0 = c
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aC&1 != 0 {
		goto e
	}
	t = c + 216
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(t))) = c + 225
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = u
	aF = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = u
	d = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 64
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if H < 0 {
		goto g
	}
	j = H >> 5
h:
	if d < j {
		goto i
	}
	i = j
j:
	v = j - i
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if I&2 != 0 {
		goto k
	}
	w = aH
l:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = base.I32_extend16_s(I)
	if J < 0 {
		goto m
	}
	k = J >> 5
n:
	if i < k {
		goto o
	}
	K = k
p:
	L = 0
	if L <= i {
		goto q
	}
	x = L
r:
	N = 0
	aJ = m.G0
	y = aJ - 16
	m.G0 = y
	*(*uint16)(unsafe.Add(a, uint32(y)+14)) = uint16(G)
	O = k - x
	if v < O {
		goto s
	}
	P = O
t:
	Q = 0
	if Q <= v {
		goto u
	}
	z = Q
v:
	if z <= 0 {
		n = N
		goto b
	}
	l = w + x<<1
	R = z << 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if G == aK {
		goto x
	}
	S = 2
	T = R - S
	if T != 0 {
		l = l + S
		R = T
		goto w
	}
	n = N
b:
	m.G0 = y + 16
	if n != 0 {
		goto y
	}
	o = -1
z:
	if 0 <= o {
		goto A
	}
	f = c + 8
	am = 2147483647
	aV = m.G0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	D = base.I32_extend16_s(an)
	if D < 0 {
		goto B
	}
	r = D >> 5
C:
	if d < r {
		goto D
	}
	ao = r
E:
	ap = 0
	if ap <= d {
		goto F
	}
	s = ap
G:
	if an&17 == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677816
	au = c + 12
	av = l0 + s<<1 + 6
J:
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(aX)
	aw = 0
	ay = aw
	az = aw
	aA = av
K:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(aV-16)+12)) = aA
	m.StepsLeft = b - 1
	aY = Fn21881(m, c+216, f, c+212)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a0 = Fn23022(m, f)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if a2 <= 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Fn21988(m, l1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
N:
	m.StepsLeft = b - 1
	Fn21835(m, c+216)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
O:
	m.G0 = c + 272
	m.StepsLeft = b
	return l1
e:
	m.StepsLeft = b - 1
	Fn21988(m, l1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		goto O
	}
a:
	m.StepsLeft = b
	return 0
L:
	F = c + 8
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	Fn22003(m, F, a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a6 = Fn21992(m, l1, F)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn21985(m, F)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto N
g:
	j = aG
	goto h
i:
	i = d
	goto j
k:
	w = l0 + 6
	goto l
m:
	k = aI
	goto n
o:
	K = i
	goto p
q:
	x = K
	goto r
s:
	P = v
	goto t
u:
	z = P
	goto v
x:
	n = l
	goto b
y:
	o = (n - w) >> 1
	goto z
A:
	e = c + 8
	A = o - d
	aL = m.G0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	B = base.I32_extend16_s(U)
	if B < 0 {
		goto P
	}
	p = B >> 5
Q:
	if d < p {
		goto R
	}
	V = p
S:
	W = 0
	if W <= d {
		goto T
	}
	q = W
U:
	if U&17 == 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677816
	ad = c + 12
	ae = l0 + q<<1 + 6
X:
	aN = 1
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(aN)
	af = 0
	ah = af
	ai = af
	aj = ae
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(aL-16)+12)) = aj
	ak = c + 216
	al = c + 212
	m.StepsLeft = b - 1
	aO = Fn21881(m, ak, e, al)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aQ = Fn23022(m, e)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aS = Fn21878(m, ak, 64, al)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if aU <= 0 {
		d = o + 1
		goto f
	}
	goto M
P:
	p = aM
	goto Q
R:
	V = d
	goto S
T:
	q = V
	goto U
Z:
	if uint32(g) <= 1023 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	ag = 65512
ab:
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(ag)
	ah = g
	ai = C
	aj = C
	goto Y
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677816
	Z = c + 12
	C = Y + q<<1
	aa = p - q
	if A < aa {
		goto ac
	}
	ab = aa
ad:
	ac = 0
	if ac <= A {
		goto ae
	}
	g = ac
af:
	if 0 <= g {
		goto Z
	}
	ad = Z
	ae = C
	goto X
V:
	if B&2 != 0 {
		goto ag
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X != 0 {
		Y = X
		goto c
	}
	goto W
ag:
	Y = l0 + 6
	goto c
ac:
	ab = A
	goto ad
ae:
	g = ab
	goto af
aa:
	ag = g<<5 | 8
	goto ab
B:
	r = aW
	goto C
D:
	ao = d
	goto E
F:
	s = ao
	goto G
ah:
	if uint32(h) <= 1023 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	ax = 65512
aj:
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(ax)
	ay = h
	az = E
	aA = E
	goto K
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25677816
	as = c + 12
	E = ar + s<<1
	at = r - s
	if am < at {
		goto ak
	}
	h = at
al:
	if 0 <= h {
		goto ah
	}
	au = as
	av = E
	goto J
H:
	if D&2 != 0 {
		goto am
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aq != 0 {
		ar = aq
		goto d
	}
	goto I
am:
	ar = l0 + 6
	goto d
ak:
	h = am
	goto al
ai:
	ax = h<<5 | 8
	goto aj
}
func Fn22715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	F = Fn22605(m, s, l1, c, c, c, c, f+12, l3, 1)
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
func Fn23015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, v, g, h, i, w, x, y, j, k, l, z, A, n, o int32
	var p, B, C, D, E, q, r, s, F, G, f, t, H, c, u int32
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if d&16 == 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == 0 {
		goto h
	}
	j = -1
	k = base.B2i32(l3 == j)
	l = 0
	if k&base.B2i32(l1 == l)|base.B2i32(l3 < j) == l {
		goto i
	}
j:
	if d&4 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = A - 4
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o - p
	if o != p {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn21885(m, B-4)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
h:
	if d&4 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = v - 4
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h - i
	if h != i {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn21885(m, w-4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(y)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	if d&4 == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = E - 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r - s
	if r != s {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn21885(m, F-4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	if l3 == -1 {
		goto k
	}
	c = l3
l:
	if c <= 1023 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	u = 65512
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + base.B2i32(l1 != 0)
	goto g
i:
	if k|base.B2i32(l1 == 0) != 0 {
		goto d
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e+l3<<1))))
	if z == 0 {
		goto d
	}
	goto j
k:
	f = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = f + 2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(e+f))))
	if H != 0 {
		f = t
		goto o
	}
	c = (t - 2) >> 1
	goto l
m:
	u = c<<5 | 8
	goto n
}
func Fn23103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, d, p, q, r, e, f, g, h, s, i, j, t, k, l int32
	var u, v, b, w, c int32
	if 55296 <= uint32(l1) {
		goto c
	}
	e = 1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[19]))))
	g = 31
	h = l1 & g
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f<<3+h<<(uint(e)%32))+uint32(_consts[19]))))
	if s&g == 12 {
		c = e
		goto a
	}
	b = f<<2 + h
b:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[19]))))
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
	t = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[19]))))
	k = 31
	l = l1 & k
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<3+l<<1)+uint32(_consts[19]))))
	if u&k == 12 {
		c = 1
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[19]))))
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
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[19]))))
	if p&31 == 12 {
		c = 1
		goto a
	}
	if 1114111 < uint32(l1) {
		b = 4876
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[18]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+q<<1)+uint32(_consts[19]))))
	b = l1&31 + r<<2
	goto b
g:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[18]))))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+n<<1)+uint32(_consts[19]))))
	d = l1&31 + o<<2
	goto h
e:
	i = 640
	goto f
}
func Fn23333(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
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
	T = Fn23332(m, l0, base.I64_extend_i32_s(z), 1)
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
func Fn23533(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 57556080
	G = *(*float64)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = d - 1
	k = Fn23518(m, c, e+12, G, float64(29.530588853), l2)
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
func Fn23876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	H = Fn23874(m, l0, l1, c, l6)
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
func Fn24145(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25677816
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
	J = Fn23033(m, l0, e)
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
	X = Fn23003(m, l0, c+14, 0, 1)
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
	T = Fn23003(m, l0, 57575726, 0, -1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 57575726
	i = g
	goto c
f:
	if g == 2 {
		goto v
	}
	m.StepsLeft = a - 1
	R = Fn23033(m, l0, e)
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
	F = Fn23003(m, l0, c+10, 0, 1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn23033(m, l0, e)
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
	N = Fn23003(m, l0, c+12, u, 1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn23033(m, l0, e)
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
func Fn24247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, u, c, v, w, d, k, e, x, l, n, y, o, z, A, B int32
	var h, p, q, f, r, g, s, C, D, t, E, F, G, H int32
	var i int64
	_, _, _ = C, E, G
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < j {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 0 < u {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != v {
		goto e
	}
	if c != 0 {
		goto f
	}
	d = 1024
g:
	if 536870911 < uint32(d) {
		goto h
	}
	k = d << 3
i:
	m.StepsLeft = b - 1
	e = Fn21883(m, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= 0 {
		goto c
	}
	n = l << 3
	if n == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, e, y, n)
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = B
	p = e
	q = A
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 1
	if 0 < q {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	f = base.I32_wrap_i64(int64(uint64(i) >> 32))
	if 65536 <= f {
		goto n
	}
	r = p + h<<3
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if 256 <= f {
		goto o
	}
	t = s
p:
	m.StepsLeft = b - 1
	E = Fn21878(m, g, base.I32_extend8_s(f), l3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	m.StepsLeft = b - 1
	G = Fn21879(m, g, base.I32_wrap_i64(i), f, l3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 30
	m.StepsLeft = b
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = c
	p = w
	q = j
	goto m
f:
	d = c << 2
	goto g
h:
	k = -1
	goto i
a:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn23075(m, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 8
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	C = Fn21878(m, g, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(i)>>40))), l3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = s ^ -1
	goto p
}
func Fn24352(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, d, t, X, u, Y, v, l, Z, n, w, x, aa, y, ab int32
	var ac, z, ad, i, A, B, ae, af, C, o, j, k, D, E, F, p int32
	var G, e, H, I, ag, J, K, L, N, O, P, ah, Q, ai, R, q int32
	var aj, r, S, ak, T, al, am, U, an, ao, s, V, ap, W, aq, f int32
	var ar, as, g int32
	_ = ar
	h = m.G0
	b = h + -64
	m.G0 = b
	d = 1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+200)))
	if t&d != 0 {
		goto d
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	if u&1 != 0 {
		g = d
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	v = base.I32_extend16_s(t)
	if v < 0 {
		goto e
	}
	l = v >> 5
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = base.I32_extend16_s(u)
	if n < 0 {
		goto g
	}
	w = n >> 5
h:
	if l != w {
		g = d
		goto b
	}
	x = l0 + 196
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if n&2 != 0 {
		goto i
	}
	y = aa
j:
	ab = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if ac&2 != 0 {
		goto k
	}
	z = ab
l:
	m.StepsLeft = c - 1
	ad = Fn26274(m, z, y, l<<1)
	a = m.M
	c = m.StepsLeft
	if base.B2i32(ad == 0) == 0 {
		g = d
		goto b
	}
m:
	i = l0 + 132
	A = 1
	B = 2147483647
	ae = m.G0
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	o = base.I32_extend16_s(C)
	if o < 0 {
		goto n
	}
	j = o >> 5
o:
	if A < j {
		goto p
	}
	k = j
q:
	if C&17 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25677816
	H = h + -60
	I = i + k<<1 + 6
t:
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(ag)
	J = 0
	L = J
	N = J
	O = I
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(ae-16)+12)) = O
	P = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if P&1 != 0 {
		goto v
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if Q&1 != 0 {
		f = d
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = base.I32_extend16_s(P)
	if R < 0 {
		goto w
	}
	q = R >> 5
x:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = base.I32_extend16_s(Q)
	if r < 0 {
		goto y
	}
	S = r >> 5
z:
	if q != S {
		f = d
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r&2 != 0 {
		goto A
	}
	T = ak
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if am&2 != 0 {
		goto C
	}
	U = al
D:
	m.StepsLeft = c - 1
	an = Fn26274(m, U, T, q<<1)
	a = m.M
	c = m.StepsLeft
	if base.B2i32(an == 0) == 0 {
		f = d
		goto a
	}
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if s < 0 {
		goto F
	}
	V = s >> 5
G:
	if V == 0 {
		f = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if s&2 != 0 {
		goto H
	}
	W = ap
I:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	f = base.B2i32(aq != 45)
a:
	m.StepsLeft = c - 1
	ar = Fn23022(m, b)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto J
	}
	g = f
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return g
d:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if X&1 != 0 {
		goto m
	}
	g = d
	goto b
e:
	l = Y
	goto f
g:
	w = Z
	goto h
i:
	y = l0 + 74
	goto j
k:
	z = l0 + 202
	goto l
n:
	j = af
	goto o
p:
	k = A
	goto q
K:
	if uint32(e) <= 1023 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	K = 65512
M:
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(K)
	L = e
	N = p
	O = p
	goto u
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25677816
	F = h + -60
	p = E + k<<1
	G = j - k
	if B < G {
		goto N
	}
	e = G
O:
	if 0 <= e {
		goto K
	}
	H = F
	I = p
	goto t
r:
	if o&2 != 0 {
		goto P
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if D != 0 {
		E = D
		goto c
	}
	goto s
P:
	E = l0 + 138
	goto c
N:
	e = B
	goto O
L:
	K = e<<5 | 8
	goto M
v:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ah&1 != 0 {
		goto E
	}
	f = d
	goto a
w:
	q = ai
	goto x
y:
	S = aj
	goto z
A:
	T = l0 + 10
	goto B
C:
	U = h + -58
	goto D
F:
	V = ao
	goto G
H:
	W = l0 + 138
	goto I
J:
	m.StepsLeft = c
	return 0
}
func Fn24444(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	A = Fn23016(m, l0, z+388)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677816
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 57581404
	D = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	m.StepsLeft = b - 1
	Fn23061(m, l0, c+8)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677816
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 57581404
	C = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b - 1
	Fn23061(m, l0, c)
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
	Fn24344(m, l0, l1+40, t, c+20)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = b - 1
	Fn24343(m, l0, l1+40)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	Fn24445(m, l0, l1, c+20)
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
	p = Fn23016(m, l0, o+772)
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
	l = Fn23016(m, l0, k+196)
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
	i = Fn23016(m, l0, h+1796)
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
	f = Fn23016(m, l0, e+452)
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
func Fn24633(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, i, k, e, l, n, o, p, f, j, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = u, w, y, A, C, E, G, I, K, N, P, R, T, V, X, Z
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+1140))
	if c < g {
		goto c
	}
d:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1152)))
	if q != 0 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+300)) = 57585704
	m.StepsLeft = a - 1
	Fn21835(m, l0+1084)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn23022(m, l0+1020)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn23022(m, l0+956)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn23022(m, l0+892)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn23022(m, l0+828)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn23022(m, l0+764)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn23022(m, l0+700)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn23022(m, l0+636)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn23022(m, l0+572)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn23022(m, l0+508)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn23022(m, l0+444)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn23022(m, l0+376)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn23022(m, l0+312)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+228)) = 57587132
	m.StepsLeft = a - 1
	T = Fn23022(m, l0+232)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+156)) = 57587132
	m.StepsLeft = a - 1
	V = Fn23022(m, l0+160)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 57587132
	m.StepsLeft = a - 1
	X = Fn23022(m, l0+84)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 57587132
	m.StepsLeft = a - 1
	Z = Fn23022(m, l0+8)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	h = g
	d = c
	i = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+1144))
	e = *(*int32)(unsafe.Add(b, uint32(k+d)))
	if e != 0 {
		goto g
	}
	f = h
h:
	j = i + 1
	if j < f {
		h = f
		d = d + 4
		i = j
		goto f
	}
	goto d
g:
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(b, uint32(l0)+1140))
		f = p
		goto h
	}
a:
	m.StepsLeft = a
	return
e:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+1144))
	m.StepsLeft = a - 1
	Fn21885(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24770(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25677816
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	n = Fn23839(m, c, ab)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = c + 96
	m.StepsLeft = b - 1
	Q = Fn23863(m, O, n, f, l5)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn23844(m, n)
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
	W = Fn23058(m, l2, U+l3, g, f, g, p)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Y = Fn23022(m, f)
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
	Fn24754(m, h, aa, l2, t+l3, l4, l5)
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
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 25677816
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
	j = Fn23838(m, c, ac)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = c + 96
	m.StepsLeft = b - 1
	A = Fn23863(m, i, j, d, l5)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn23844(m, j)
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
	G = Fn23058(m, l2, E+l3, e, d, e, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn23022(m, d)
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
func Fn24947(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, j, t, u, v, w, e, f, k, l, x, g, h, y, n int32
	var z, A, B, c, o, p, i, q, r, C, D int32
	var E, F int64
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s <= 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if d == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if u == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	k = e + f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k <= l {
		goto f
	}
	g = (k + 3) & -4
	m.StepsLeft = b - 1
	h = Fn21883(m, g<<2+256)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if z != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	c = h
	o = g
j:
	p = 2
	base.MemoryCopy(m, c+o<<(uint(p)%32), d, int32(256))
	i = f << (uint(p) % 32)
	if i != 0 {
		goto k
	}
l:
	q = c + i
	r = e << 2
	if r != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C + D<<2
	goto c
d:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	E = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = F
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = x
	o = l
	goto j
a:
	m.StepsLeft = b
	return
g:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn21885(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
k:
	base.MemoryCopy(m, c, w, i)
	goto l
m:
	base.MemoryCopy(m, q, v, r)
	goto n
}
func Fn24996(m *base.Module, l0 int32) {
	a := m.M
	var ab, h, i, f, b, j, ac, o, x, ad, y, ae, z, d, k, p int32
	var af, A, B, ag, C, l, D, E, q, F, G, H, I, r, J, K int32
	var L, c, ah, s, t, g, N, O, ai, P, aj, Q, e, u, ak, R int32
	var S, al, T, n, U, V, v, W, X, Y, Z, w, aa, am, an int32
	ab = m.G0
	h = ab - 16
	m.G0 = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
		f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
		b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if f < 16 {
			d = 0
		} else {
			j = f - 15
			ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
			o = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
			if o < 0 {
				x = ac
			} else {
				x = o >> 5
			}
			if uint32(x) <= uint32(j) {
				d = j
			} else {
				ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
				if o&2 != 0 {
					y = b + 6
				} else {
					y = ad
				}
				ae = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1+y))))
				if ae&64512 == 56320 {
					z = f - 14
				} else {
					z = j
				}
				d = z
			}
		}
		k = f - d
		p = i + 8
		af = *(*int32)(unsafe.Add(a, uint32(b)+16))
		A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
		if A&2 != 0 {
			B = b + 6
		} else {
			B = af
		}
		ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
		C = base.I32_extend16_s(A)
		if C < 0 {
			l = ag
		} else {
			l = C >> 5
		}
		if d < l {
			D = d
		} else {
			D = l
		}
		E = 0
		if E <= d {
			q = D
		} else {
			q = E
		}
		F = B + q<<1
		if p == F {
		} else {
			G = l - q
			if k < G {
				H = k
			} else {
				H = G
			}
			I = 0
			if I <= k {
				r = H
			} else {
				r = I
			}
			if r <= 0 {
			} else {
				J = r << 1
				if J == 0 {
				} else {
					base.MemoryCopy(m, p, F, J)
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
		K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		L = 0
		*(*uint16)(unsafe.Add(a, uint32(K+k<<1+8))) = uint16(L)
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
		s = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
		if s < L {
			t = ah
		} else {
			t = s >> 5
		}
		g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		N = t - g
		if N < 16 {
			e = N
		} else {
			O = g + 14
			if uint32(t) <= uint32(O) {
				e = 15
			} else {
				ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
				if s&2 != 0 {
					P = c + 6
				} else {
					P = ai
				}
				aj = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1+P))))
				if aj&64512 == 55296 {
					Q = 14
				} else {
					Q = 15
				}
				e = Q
			}
		}
		u = K + 40
		ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
		R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
		if R&2 != 0 {
			S = c + 6
		} else {
			S = ak
		}
		al = *(*int32)(unsafe.Add(a, uint32(c)+8))
		T = base.I32_extend16_s(R)
		if T < 0 {
			n = al
		} else {
			n = T >> 5
		}
		if g < n {
			U = g
		} else {
			U = n
		}
		V = 0
		if V <= g {
			v = U
		} else {
			v = V
		}
		W = S + v<<1
		if u == W {
		} else {
			X = n - v
			if e < X {
				Y = e
			} else {
				Y = X
			}
			Z = 0
			if Z <= e {
				w = Y
			} else {
				w = Z
			}
			if w <= 0 {
			} else {
				aa = w << 1
				if aa == 0 {
				} else {
					base.MemoryCopy(m, u, W, aa)
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
		am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		an = 0
		*(*uint16)(unsafe.Add(a, uint32(am+e<<1+40))) = uint16(an)
	} else {
	}
	m.G0 = h + 16
	return
}
func Fn25001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ap, r, s, h, t, T, u, U, aq, V, ar, c, v, as, w int32
	var W, x, y, at, z, A, B, i, au, av, aw, ax, ay, j, k, e int32
	var f, l, az, C, X, aA, Y, aB, Z, n, aa, ab, ac, ad, ae, g int32
	var aC, D, E, F, af, ag, aD, ah, aE, ai, o, aj, ak, aF, aG, G int32
	var aH, H, I, p, J, al, K, am, aI, an, aJ, d, L, aK, N, ao int32
	var O, P, aL, Q, R, S int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if r < 0 {
		goto h
	}
	s = r >> 5
i:
	if s <= l1 {
		B = l1
		goto b
	}
	h = l1
	t = q
	T = r
	u = l1 << 1
	U = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < uint32(U) {
		goto k
	}
	c = 65535
l:
	v = 0
	if c < v {
		w = v
		goto c
	}
	if uint32(c) <= 255 {
		goto m
	}
	if 27 < uint32(c-8206) {
		w = v
		goto c
	}
	w = base.B2i32(uint32(c-8232) < 4294967272)
c:
	W = w
n:
	if W == 0 {
		B = h
		goto b
	}
	x = h + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(y)+4)))
	if z < 0 {
		goto o
	}
	A = z >> 5
p:
	if x < A {
		h = x
		t = y
		T = z
		u = u + 2
		U = A
		goto j
	}
	B = x
b:
	m.StepsLeft = b - 1
	i = Fn25002(m, l0, B, l2, l3)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < av {
		goto a
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if 31 < uint32(aw) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 8661742
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ax == 0 {
		goto a
	}
	ay = m.G0
	j = ay - 16
	m.G0 = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k != 0 {
		goto r
	}
s:
	m.G0 = j + 16
a:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = int32(*(*int16)(unsafe.Add(a, uint32(G)+4)))
	if H < 0 {
		goto t
	}
	I = H >> 5
u:
	if I <= i {
		S = i
		goto d
	}
	p = i
	J = G
	al = H
	K = i << 1
	am = I
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) < uint32(am) {
		goto w
	}
	d = 65535
x:
	L = 0
	if d < L {
		N = L
		goto e
	}
	if uint32(d) <= 255 {
		goto y
	}
	if 27 < uint32(d-8206) {
		N = L
		goto e
	}
	N = base.B2i32(uint32(d-8232) < 4294967272)
e:
	ao = N
z:
	if ao == 0 {
		S = p
		goto d
	}
	O = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(P)+4)))
	if Q < 0 {
		goto A
	}
	R = Q >> 5
B:
	if O < R {
		p = O
		J = P
		al = Q
		K = K + 2
		am = R
		goto v
	}
	S = O
d:
	m.StepsLeft = b
	return S
h:
	s = ap
	goto i
k:
	aq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if T&2 != 0 {
		goto C
	}
	V = aq
D:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(V+u))))
	c = ar
	goto l
C:
	V = t + 6
	goto D
m:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))))
	W = int32(uint32(as)>>2) & 1
	goto n
o:
	A = at
	goto p
q:
	m.StepsLeft = b
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e < 16 {
		n = 0
		goto f
	}
	l = e - 15
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if C < 0 {
		goto E
	}
	X = C >> 5
F:
	if uint32(X) <= uint32(l) {
		n = l
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if C&2 != 0 {
		goto G
	}
	Y = aA
H:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1+Y))))
	if aB&64512 == 56320 {
		goto I
	}
	Z = l
J:
	n = Z
f:
	aa = e - n
	ab = 8
	ac = k + ab
	m.StepsLeft = b - 1
	Fn23043(m, f, n, aa, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = 0
	*(*uint16)(unsafe.Add(a, uint32(ad+aa<<1+ab))) = uint16(ae)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if D < ae {
		goto K
	}
	E = D >> 5
L:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	af = E - F
	if af < 16 {
		o = af
		goto g
	}
	ag = F + 14
	if uint32(E) <= uint32(ag) {
		o = 15
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if D&2 != 0 {
		goto M
	}
	ah = aD
N:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1+ah))))
	if aE&64512 == 55296 {
		goto O
	}
	ai = 15
P:
	o = ai
g:
	aj = 40
	ak = ad + aj
	m.StepsLeft = b - 1
	Fn23043(m, g, F, o, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ak
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(aF+o<<1+aj))) = uint16(aG)
	goto s
E:
	X = az
	goto F
G:
	Y = f + 6
	goto H
I:
	Z = e - 14
	goto J
K:
	E = aC
	goto L
M:
	ah = g + 6
	goto N
O:
	ai = 14
	goto P
t:
	I = aH
	goto u
w:
	aI = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if al&2 != 0 {
		goto Q
	}
	an = aI
R:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(an+K))))
	d = aJ
	goto x
Q:
	an = J + 6
	goto R
y:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[127]))))
	ao = int32(uint32(aK)>>2) & 1
	goto z
A:
	R = aL
	goto B
}
func Fn25061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var E, h, c, d, i, b, j, k, l, n, o, p, q, r, s, t int32
	var u, v, e, w, x, y, z, A, B, C, D, f int32
	E = *(*int32)(unsafe.Add(g, uint32(l0)))
	h = E + l2<<2
	c = *(*int32)(unsafe.Add(g, uint32(h+4)))
	if c&128 != 0 {
		goto b
	}
	b = c & 127
	if b == 0 {
		f = c
		goto a
	}
	if l1&65535 == 0 {
		goto c
	}
	t = 255
	u = int32(uint32(l1)>>16) & t
	v = int32(uint32(l1)>>8)&t + b - 2
	e = base.I32_div_s(v, int32(254))
	if l3 != 0 {
		goto d
	}
	z = e + u - 2
	A = 254
	B = base.I32_div_s(z, A)
	C = B
	D = (z-B*A)<<16 + 131072
e:
	f = l1&-16777216 + C<<24 | (D | ((v-e*254)<<8 + 512))
a:
	m.StepsLeft = a
	return f
b:
	d = h + 8
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(g, uint32(d)))
	if i&128 != 0 {
		d = d + 4
		goto f
	}
	f = i
	goto a
c:
	j = int32(uint32(l1)>>16) & 255
	if l3 != 0 {
		goto g
	}
	o = j + b - 2
	p = 254
	q = base.I32_div_s(o, p)
	r = q
	s = (o-q*p)<<16 + 131072
h:
	m.StepsLeft = a
	return s | (l1&-16777216 + r<<24)
g:
	k = j + b - 4
	l = 251
	n = base.I32_div_s(k, l)
	r = n
	s = (k-n*l)<<16 + 262144
	goto h
d:
	w = e + u - 4
	x = 251
	y = base.I32_div_s(w, x)
	C = y
	D = (w-y*x)<<16 + 262144
	goto e
}
func Fn25131(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = Fn23034(m, l0+4, F, p)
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
func Fn25219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	d = Fn22131(m, q, l1, l2, 0, l4)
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
	C = Fn25179(m, 0, l1, (d-l1)>>1, l3)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	m.StepsLeft = b - 1
	Fn22132(m, H, d, l2, c, l, l4)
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
	L = Fn25179(m, k, g, o, l3)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn23022(m, c)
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
func Fn25245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var ai, bi, H, aj, q, bj, bk, w, x, y, ak, b, al, d, e, am int32
	var bl, an, bm, z, ao, ap, j, aq, ar, bn, as, I, bo, at, bp, J int32
	var K, L, N, au, A, av, O, P, aw, bq, B, br, Q, ax, ay, az int32
	var bs, aA, bt, aB, aC, aD, aE, R, S, bu, T, aF, aG, bv, aH, C int32
	var f, k, r, aI, aJ, g, aK, aL, bw, aM, aN, bx, by, bz, l, aO int32
	var s, aP, U, bA, bB, V, bC, D, aQ, aR, n, aS, aT, bD, aU, W int32
	var bE, aV, bF, X, Y, Z, aa, aW, E, aX, ab, ac, aY, bG, F, bH int32
	var ad, aZ, a0, a1, bI, a2, bJ, a3, a4, a5, a6, ae, af, bK, ag, a7 int32
	var a8, bL, a9, G, h, o, t, ba, bb, i, bc, bd, bM, be, bf, bN int32
	var bO, bP, p, bg, u, bh, ah, bQ, v int32
	ai = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l9)))
	if ai < bi {
		v = ai
		goto c
	}
	H = 0
	aj = 31
	if base.B2i32(base.B2i32(1 < uint32(l1))|base.B2i32(11 < uint32(l3))|(base.B2i32(l4 <= H)|base.B2i32(86399999 < uint32(l6)))|(base.B2i32(uint32((l5-8)&255) < 249)|base.B2i32(l7 < l4)) == H)&base.B2i32(uint32(aj-l8|(aj-l7)) < 4) == H {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if base.B2i32(bj == 0)|base.B2i32(l1 != 1) != 0 {
		v = q
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l2 < bk {
		v = q
		goto c
	}
	w = 0
	x = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(l0)+84)))
	ak = base.B2i32(y < x)
	b = base.I32_extend8_s(l7)
	al = base.I32_extend8_s(l8)
	d = base.I32_extend8_s(l4)
	e = base.I32_extend8_s(l5)
	am = w - q
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bl == 2 {
		goto j
	}
	an = w
k:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	z = int32(*(*int8)(unsafe.Add(a, uint32(l0)+70)))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = l6 + an
	if 86400000 <= j {
		goto l
	}
	if 0 <= j {
		C = l3
		f = d
		k = e
		r = j
		goto f
	}
	aC = l3
	aD = d
	aE = e
	R = j
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = aD - 1
	bu = base.B2i32(base.I32_extend8_s(S) <= 0)
	if base.I32_extend8_s(S) <= 0 {
		goto n
	}
	T = S
o:
	aF = R + 86400000
	aG = aC - bu
	bv = base.I32_rem_s(base.I32_extend8_s(aE)+5, int32(7))
	aH = bv + 1
	if uint32(R) < 4208567296 {
		aC = aG
		aD = T
		aE = aH
		R = aF
		goto m
	}
	C = aG
	f = T
	k = aH
	r = aF
f:
	aI = base.I32_extend8_s(C)
	if aI < x {
		s = -1
		goto d
	}
	aJ = 1
	if x < aI {
		s = aJ
		goto d
	}
	if ao < b {
		goto p
	}
	g = b
q:
	switch bm - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
		l = 0
	}
a:
	aO = base.I32_extend8_s(f)
	if aO < l {
		goto v
	}
	if l < aO {
		s = aJ
		goto d
	}
	if r < ap {
		s = -1
		goto d
	}
	s = base.B2i32(ap < r)
d:
	aP = s
w:
	U = base.B2i32(0 <= aP)
	if ak != U {
		goto x
	}
	ah = w
y:
	if U&base.B2i32(x <= y)&ah|ak&(U|ah) == 0 {
		v = q
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	v = bQ + q
c:
	m.StepsLeft = c
	return v
i:
	*(*int32)(unsafe.Add(a, uint32(l9))) = 1
	m.StepsLeft = c
	return -1
j:
	an = am
	goto k
l:
	aq = 86400000
	ar = j - aq
	bn = base.I32_div_u_s(ar, aq)
	if bn&1 == 0 {
		goto z
	}
	J = l3
	K = d
	L = e
	N = j
A:
	if uint32(ar) < 86400000 {
		C = J
		f = K
		k = L
		r = N
		goto f
	}
	au = J
	A = K
	av = L
	O = N
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = 1
	aw = 2
	bq = base.B2i32(b < base.I32_extend8_s(A+P))
	if b < base.I32_extend8_s(A+P) {
		goto C
	}
	B = A + aw
D:
	br = base.B2i32(b < base.I32_extend8_s(B))
	if b < base.I32_extend8_s(B) {
		goto E
	}
	Q = B
F:
	ax = au + bq + br
	ay = O - 172800000
	az = 7
	bs = base.I32_rem_s(base.I32_extend8_s(av), az)
	aA = 1
	bt = base.I32_rem_s(base.I32_extend8_s(bs+aA), az)
	aB = bt + aA
	if 259199999 < O {
		au = ax
		A = Q
		av = aB
		O = ay
		goto B
	}
	C = ax
	f = Q
	k = aB
	r = ay
	goto f
z:
	as = 1
	I = d + as
	bo = base.B2i32(b < base.I32_extend8_s(I))
	if b < base.I32_extend8_s(I) {
		goto G
	}
	at = I
H:
	bp = base.I32_rem_s(e, int32(7))
	J = l3 + bo
	K = at
	L = bp + 1
	N = j - 86400000
	goto A
G:
	at = as
	goto H
C:
	B = aw
	goto D
E:
	Q = P
	goto F
n:
	T = al
	goto o
p:
	g = ao
	goto q
u:
	bz = base.I32_rem_s(base.I32_extend8_s(k)+(g-z)-base.I32_extend8_s(f)+49, int32(7))
	l = g - bz
	goto a
t:
	by = base.I32_rem_s(base.I32_extend8_s(f)+(z-(g+base.I32_extend8_s(k)))+49, int32(7))
	l = by + g
	goto a
s:
	aK = g * 7
	if 0 < g {
		goto I
	}
	aM = 7
	aN = b + aM
	bx = base.I32_rem_s(aN+base.I32_extend8_s(k)-(z+base.I32_extend8_s(f)), aM)
	l = aK + aN - bx
	goto a
r:
	l = g
	goto a
I:
	aL = 7
	bw = base.I32_rem_s(base.I32_extend8_s(f)+(z+base.I32_extend8_s(k^-1))+aL, aL)
	l = aK + bw - 6
	goto a
v:
	aP = -1
	goto w
x:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	switch bA {
	case 0:
		goto J
	default:
		V = w
	case 2:
		goto K
	}
h:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	D = int32(*(*int8)(unsafe.Add(a, uint32(l0)+86)))
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+85)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = l6 + V
	if 86400000 <= n {
		goto L
	}
	if 0 <= n {
		G = l3
		h = d
		o = e
		t = n
		goto g
	}
	a4 = l3
	a5 = d
	a6 = e
	ae = n
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = a5 - 1
	bK = base.B2i32(base.I32_extend8_s(af) <= 0)
	if base.I32_extend8_s(af) <= 0 {
		goto N
	}
	ag = af
O:
	a7 = ae + 86400000
	a8 = a4 - bK
	bL = base.I32_rem_s(base.I32_extend8_s(a6)+5, int32(7))
	a9 = bL + 1
	if uint32(ae) < 4208567296 {
		a4 = a8
		a5 = ag
		a6 = a9
		ae = a7
		goto M
	}
	G = a8
	h = ag
	o = a9
	t = a7
g:
	ba = base.I32_extend8_s(G)
	if ba < y {
		u = -1
		goto e
	}
	bb = 1
	if y < ba {
		u = bb
		goto e
	}
	if aQ < b {
		goto P
	}
	i = b
Q:
	switch bC - 1 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	default:
		p = 0
	}
b:
	bg = base.I32_extend8_s(h)
	if bg < p {
		goto V
	}
	if p < bg {
		u = bb
		goto e
	}
	if t < aR {
		u = -1
		goto e
	}
	u = base.B2i32(aR < t)
e:
	bh = u
W:
	ah = int32(uint32(bh) >> 31)
	goto y
K:
	V = am
	goto h
J:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	V = bB
	goto h
L:
	aS = 86400000
	aT = n - aS
	bD = base.I32_div_u_s(aT, aS)
	if bD&1 == 0 {
		goto X
	}
	X = l3
	Y = d
	Z = e
	aa = n
Y:
	if uint32(aT) < 86400000 {
		G = X
		h = Y
		o = Z
		t = aa
		goto g
	}
	aW = X
	E = Y
	aX = Z
	ab = aa
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = 1
	aY = 2
	bG = base.B2i32(b < base.I32_extend8_s(E+ac))
	if b < base.I32_extend8_s(E+ac) {
		goto aa
	}
	F = E + aY
ab:
	bH = base.B2i32(b < base.I32_extend8_s(F))
	if b < base.I32_extend8_s(F) {
		goto ac
	}
	ad = F
ad:
	aZ = aW + bG + bH
	a0 = ab - 172800000
	a1 = 7
	bI = base.I32_rem_s(base.I32_extend8_s(aX), a1)
	a2 = 1
	bJ = base.I32_rem_s(base.I32_extend8_s(bI+a2), a1)
	a3 = bJ + a2
	if 259199999 < ab {
		aW = aZ
		E = ad
		aX = a3
		ab = a0
		goto Z
	}
	G = aZ
	h = ad
	o = a3
	t = a0
	goto g
X:
	aU = 1
	W = d + aU
	bE = base.B2i32(b < base.I32_extend8_s(W))
	if b < base.I32_extend8_s(W) {
		goto ae
	}
	aV = W
af:
	bF = base.I32_rem_s(e, int32(7))
	X = l3 + bE
	Y = aV
	Z = bF + 1
	aa = n - 86400000
	goto Y
ae:
	aV = aU
	goto af
aa:
	F = aY
	goto ab
ac:
	ad = ac
	goto ad
N:
	ag = al
	goto O
P:
	i = aQ
	goto Q
U:
	bP = base.I32_rem_s(base.I32_extend8_s(o)+(i-D)-base.I32_extend8_s(h)+49, int32(7))
	p = i - bP
	goto b
T:
	bO = base.I32_rem_s(base.I32_extend8_s(h)+(D-(i+base.I32_extend8_s(o)))+49, int32(7))
	p = bO + i
	goto b
S:
	bc = i * 7
	if 0 < i {
		goto ag
	}
	be = 7
	bf = b + be
	bN = base.I32_rem_s(bf+base.I32_extend8_s(o)-(D+base.I32_extend8_s(h)), be)
	p = bc + bf - bN
	goto b
R:
	p = i
	goto b
ag:
	bd = 7
	bM = base.I32_rem_s(base.I32_extend8_s(h)+(D+base.I32_extend8_s(o^-1))+bd, bd)
	p = bc + bM - 6
	goto b
V:
	bh = -1
	goto W
}
func Fn25344(m *base.Module, l0 int32) int32 {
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if base.B2i32(t == 0)|base.B2i32(t != D) != 0 {
		x = t
		y = D
		goto b
	}
	u = l0 + 2
	v = 8574075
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
	B = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if base.B2i32(n == 0)|base.B2i32(n != B) != 0 {
		r = n
		s = B
		goto c
	}
	o = l0 + 2
	p = 8557081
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
	z = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if base.B2i32(g == 0)|base.B2i32(g != z) != 0 {
		k = g
		l = z
		goto d
	}
	h = l0 + 2
	i = 8399192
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
func Fn25461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	az = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if base.B2i32(A == 0)|base.B2i32(A != az) != 0 {
		E = A
		F = az
		goto g
	}
	B = c + 1
	C = 8406914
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
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if base.B2i32(G == 0)|base.B2i32(G != aB) != 0 {
		K = G
		L = aB
		goto h
	}
	H = c + 1
	I = 8683242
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
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if base.B2i32(N == 0)|base.B2i32(N != aD) != 0 {
		R = N
		S = aD
		goto i
	}
	O = c + 1
	P = 8516265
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
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if base.B2i32(T == 0)|base.B2i32(T != aF) != 0 {
		X = T
		Y = aF
		goto j
	}
	U = c + 1
	V = 8438471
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
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if base.B2i32(Z == 0)|base.B2i32(Z != aH) != 0 {
		ad = Z
		ae = aH
		goto k
	}
	aa = c + 1
	ab = 8394402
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
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if base.B2i32(af == 0)|base.B2i32(af != aJ) != 0 {
		aj = af
		ak = aJ
		goto l
	}
	ag = c + 1
	ah = 8451841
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
func Fn25735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, d, A, B, u, n, C, o, D, v, E, F, G int32
	var H, h, i, I, J, e, w, K, L, N, O, j, P, x, f, Q int32
	var g, k, R, p, q, y, l, z, S, T, U, V, W, X, Y int32
	_, _, _ = N, V, X
	r = m.G0
	c = r + -64
	m.G0 = c
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if s&1 != 0 {
		goto h
	}
	t = s & 30
i:
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(t)
	if 2 <= uint32(l1) {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn21883(m, 360)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
l:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	n = base.I32_extend16_s(u)
	if u&17 != 0 {
		o = 0
		goto c
	}
	if n&2 != 0 {
		o = l2 + 6
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	o = C
c:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n < 0 {
		goto m
	}
	v = n >> 5
n:
	m.StepsLeft = b - 1
	Fn25723(m, d, o, v, l1, l4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < F {
		goto o
	}
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	h = 0
	if d == h {
		e = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if d != i {
		goto p
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = J
b:
	m.StepsLeft = b - 1
	w = Fn23026(m, c, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if w == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	N = Fn25719(m, d, w, e, 3, l4)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if e < -1 {
		goto d
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if j&16 == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = j & 2
	if x != 0 {
		goto s
	}
	f = P
t:
	if e == -1 {
		goto u
	}
	if e < f {
		goto v
	}
	y = f
w:
	l = y
x:
	if l <= 1023 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	z = j | -32
z:
	S = z & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(S)
d:
	m.StepsLeft = b - 1
	Fn25721(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < U {
		goto e
	}
	m.StepsLeft = b - 1
	V = Fn25734(m, l0, c, l3, l4)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	X = Fn23022(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	m.G0 = c - -64
	m.StepsLeft = b
	return l3
h:
	t = 2
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto f
a:
	m.StepsLeft = b
	return 0
k:
	base.MemoryFill(m, d, int32(0), int32(360))
	B = 257
	*(*uint16)(unsafe.Add(a, uint32(d)+68)) = uint16(B)
	goto l
m:
	v = D
	goto n
o:
	m.StepsLeft = b - 1
	Fn25721(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
p:
	if i == 0 {
		e = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I != i {
		e = h
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b - 1
	Fn25721(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
s:
	f = 29
	goto t
u:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x != 0 {
		goto A
	}
	g = Q
B:
	if f <= 0 {
		q = g
		goto g
	}
	k = g
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if R == 0 {
		q = k
		goto g
	}
	p = k + 2
	if uint32(p) < uint32(g+f<<1) {
		k = p
		goto C
	}
	q = p
g:
	l = (q - g) >> 1
	goto x
A:
	g = r + -58
	goto B
v:
	y = e
	goto w
y:
	z = j&31 | l<<5
	goto z
}
func Fn26019(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[137]))
	p = m.G0
	c = p - 272
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn21883(m, 84)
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
	g = 25677816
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
	Fn25801(m, l0, h, i, j, c+79)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25677816
	k = c + 12
	m.StepsLeft = b - 1
	Fn25802(m, h, i, j, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn25923(m, o, k, h, i, j, d, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn23022(m, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn23022(m, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn23022(m, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn23022(m, h)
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
func Fn26078(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var q, b, r, h, f, s, i, t, g int32
	var c, u, v, w, x, j, d, k, l, n, o, p, y, z, A int64
	q = m.G0
	b = q + -64
	m.G0 = b
	m.StepsLeft = e - 1
	r = m.Wasi_snapshot_preview1.Fd_filestat_get(m, l0, b)
	a = m.M
	e = m.StepsLeft
	h = r & 65535
	if h != 0 {
		*(*int32)(unsafe.Add(a, _consts[49])) = h
		g = -1
	} else {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
		u = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l1)+16)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l1))) = w
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+56)) = c
		x = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l1)+48)) = x
		*(*int64)(unsafe.Add(a, uint32(l1)+64)) = c
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+100)) = f
		*(*int32)(unsafe.Add(a, uint32(l1)+84)) = f
		j = *(*int64)(unsafe.Add(a, uint32(b)+56))
		d = 1000000000
		k = base.I64_div_u_s(j, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+104)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+48))
		n = base.I64_div_u_s(l, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+88)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+40))
		p = base.I64_div_u_s(o, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = p
		y = o - p*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(y)
		z = l - n*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(z)
		A = j - k*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(A)
		*(*int32)(unsafe.Add(a, uint32(l1)+140)) = f
		*(*int64)(unsafe.Add(a, uint32(l1)+132)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+124)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+116)) = c
		s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		i = (s - 2) & 255
		if 5 < uint32(i) {
			g = f
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[138])))
			*(*int32)(unsafe.Add(a, uint32(l1+24))) = t
			g = f
		}
	}
	m.G0 = b - -64
	m.StepsLeft = e
	return g
}
func Fn26342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn10268(m, l0)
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
	if w == 26 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn11885(m, c)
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
	Fn11860(m, 18)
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
func Fn26428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, n, l7)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 524550, o, o)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, f, l7)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 524550, g, g)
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
	t = Fn19082(m, l0, l1, l2, 408, l8, 0, 11368, l5, l6, 11376, 11377)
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
	e = Fn18253(m, y, l1)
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
	k = Fn15806(m, l2, d+12)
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
	J = Fn15232(m, e, I, k)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn17011(m, L, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn15222(m, e)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, h, 8735987)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 786690, i, i)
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
	A = Fn15222(m, e)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8574755)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 524345, l, l)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn15222(m, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn26553(m *base.Module, l0 int32, l1 int32, l2 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, d, t, c, g, h, u, v, w, x, i, y, z, A, B int32
	var j, C, D, e, k, E, l, n, F, o, p, G, H, I, q, J int32
	var K, r, L, N, O int32
	f = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d))) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l2
	t = m.G0
	c = t - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	m.StepsLeft = b - 1
	Fn4267(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if w == 8 {
		goto c
	}
	i = 0
d:
	m.StepsLeft = b - 1
	y = Fn9653(m, v, i, 8637980, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 24 <= uint32(A) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	k = e - 16
	m.StepsLeft = b - 1
	Fn4267(m, k)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if l == 0 {
		goto f
	}
	o = 1
	p = l + g>>(uint(o)%32)
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g&o != 0 {
		goto g
	}
	q = h
h:
	m.StepsLeft = b - 1
	J = m.T0[q].(func(*base.Module, int32, int32) int32)(m, p, G)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = e - 12
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, _consts[15])) = L
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 < N {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
b:
	m.G0 = c + 32
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	i = l0 + 16
	goto d
e:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if B == 8 {
		goto j
	}
	j = 2
k:
	m.StepsLeft = b - 1
	Fn9622(m, j, 8765793, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	j = 1
	goto k
f:
	n = 0
	m.StepsLeft = b - 1
	Fn12112(m, n, 8565813, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, uint32(H+h)))
	q = I
	goto h
i:
	m.StepsLeft = b - 1
	Fn4275(m, k, 8793759)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
