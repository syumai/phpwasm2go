package p29

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p23"
	"math"
	"unsafe"
)

func Fn174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	G = Fn170(m, d, l2, e)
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
	Fn171(m, l0, d+48, e, w, l2, int32(uint32(J&8388608)>>23), K&805306368)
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
	Fn174(m, c+16, f, l2, l3, l4)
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
	Fn4530(m, g)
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
	v = Fn3112(m, l4)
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
	Fn4365(m, 2, 8497312, c)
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
	Fn4270(m, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn214(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, q, F, f, G, c, H, I, J, r, K, d, s, t, u, k int32
	var L, N, O, g, h, P, l, Q, v, R, S, T, w, U, e, x int32
	var y, z, n, V, W, X, i, Y, o, A, B, C, Z, p, D, aa int32
	var j, ab int32
	var ac int64
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn209(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if I == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if J == 0 {
		g = c
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if r == 0 {
		goto h
	}
	k = r
i:
	L = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if L != 0 {
		g = k
		goto d
	}
	m.StepsLeft = b - 1
	N = Fn203(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if h == 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+196)))
	if P&1 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if v&65280 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
b:
	m.StepsLeft = b - 1
	Fn205(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if T == 0 {
		i = c
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if w == 0 {
		goto j
	}
	n = w
k:
	V = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if V != 0 {
		i = n
		goto e
	}
	m.StepsLeft = b - 1
	W = Fn203(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = W
e:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if Y == 0 {
		goto c
	}
	o = i + 56
	A = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if A&65280 == 0 {
		j = o
		goto f
	}
	if A&255 == 10 {
		goto l
	}
	p = o
m:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
	j = p
f:
	ac = *(*int64)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
c:
	m.StepsLeft = b
	return
g:
	q = 1
	m.StepsLeft = b - 1
	Fn660(m, q, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn661(m, 1, f, f, f, f)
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
h:
	K = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = K
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if s != 0 {
		d = s
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if t != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	k = d
	goto i
o:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(t)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = u
	goto p
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)+128))
	e = U
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if x != 0 {
		e = x
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if y != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e
	n = e
	goto k
r:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = z
	goto s
l:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = B + 8
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if Z == 0 {
		j = C
		goto f
	}
	p = C
	goto m
}
func Fn239(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, D, c, h, E, l, i, n, o, p, F, G, d, q, j, r int32
	var s, t, H, u, v, w, x, y, z, I, J, e, K, A, f, k int32
	var L, N, O, P, Q, R, S, B, C, T, U, V, W, X int32
	g = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(h) {
		goto f
	}
	l = 1
	if h == 0 {
		goto g
	}
	i = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if n != 6 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	d = G
d:
	q = 0
	if h != 2 {
		e = q
		goto b
	}
	j = l0 - -64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if r == 6 {
		goto i
	}
	if r == 1 {
		e = q
		goto b
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn678(m, j, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto b
	}
	u = j
	v = s
j:
	w = 5
	x = u
	y = v
	z = 9
k:
	m.StepsLeft = b - 1
	Fn661(m, z, y, 0, w, x)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+112))
	m.StepsLeft = b - 1
	Fn768(m, L, N, P, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	if R != 0 {
		goto e
	}
	if f != 0 {
		goto l
	}
	C = 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+340))
	m.StepsLeft = b - 1
	Fn768(m, T, U, W, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
b:
	if d == 0 {
		f = e
		k = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		goto n
	}
	A = 262
o:
	f = e
	k = A
	goto c
i:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	e = J
	goto b
f:
	m.StepsLeft = b - 1
	Fn660(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		w = 0
		x = g
		y = g
		z = 1
		goto k
	}
a:
	m.StepsLeft = b
	return
g:
	f = 0
	k = l
	goto c
h:
	o = 1
	if n == o {
		d = g
		goto d
	}
	m.StepsLeft = b - 1
	p = Fn678(m, i, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto d
	}
	u = i
	v = o
	goto j
n:
	A = 6
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if S&64 != 0 {
		goto p
	}
	B = 262
q:
	C = B
	goto m
p:
	B = 6
	goto q
}
func Fn248(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, v, g, k, w, l, x, h, n, y, o, z, d, p, A, q int32
	var B, r, e, i, C, f, s, D, t, E, F, j, G, u, H, I int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if k&64 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	l = w - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l != 0 {
		goto d
	}
	if k&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if n&64 != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	o = y - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	if o != 0 {
		goto e
	}
	if n&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	q = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	if p&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	r = v & 1
	e = c + 40
	i = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(C) <= uint32(i) {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if s&64 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	t = D - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto c
	}
	if s&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	if r != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4547(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	e = e + 24
	i = i + 1
	goto k
h:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn6405(m, h)
	a = m.M
	b = m.StepsLeft
	goto e
j:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
o:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	if r == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if F == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	u = G - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if u != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6405(m, j)
	a = m.M
	b = m.StepsLeft
g:
	goto f
	goto f
}
func Fn258(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, l, n, u, v, w, x, y, z, h, f, e, o, i int32
	var p, q, j, d, A, r, g, k, B, C, D, E int32
	s = m.G0
	c = s - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(t+l1<<2)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(n)
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = u
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = base.B2i32(v != -1)
	w = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if w != n {
		k = 0
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if x&128 != 0 {
		goto c
	}
d:
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	h = z << 2
	f = (h + 7) & -8
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(f) <= uint32(o-i) {
		goto e
	}
	p = f + 16
	q = o - e
	if uint32(q) < uint32(p) {
		goto f
	}
	j = q
g:
	m.StepsLeft = b - 1
	d = Fn4873(m, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[9])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + j
	r = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = r + f
	g = r
h:
	if h == 0 {
		k = g
		goto b
	}
	base.MemoryFill(m, g, int32(0), h)
	k = g
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	m.StepsLeft = b - 1
	B = Fn4436(m, l0+44, l, c+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto i
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y | 1024
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = i + f
	g = i
	goto h
f:
	j = p
	goto g
a:
	m.StepsLeft = b
	return
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8572732, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn370(m, O, s, l0, 0, l3)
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
	Fn4463(m, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn4870(m, H)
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
	Fn370(m, A, n, l0, E, l3)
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
func Fn379(m *base.Module, l0 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn367(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak&-524297 | 8
	m.StepsLeft = b - 1
	al = Fn4462(m, d, l0)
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
	aa = Fn342(m, Y, Z)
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
	Fn341(m, ac)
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
	ah = Fn360(m, ae, af, ag, t, t)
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
	S = Fn365(m, Q, R)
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
	Fn366(m, U, V, W)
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
	s = Fn381(m, q, J, r, K)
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
	Fn382(m, q, N, r, O, s)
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
	G = 11295232
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = p << 8 >> 31 & j
	m.StepsLeft = b - 1
	Fn379(m, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		*(*int32)(unsafe.Add(a, _consts[11])) = H
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn467(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn696(m, l, b+32, b+12, b+8)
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
	Fn661(m, r, t, s, q, p)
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
	Fn697(m, b+12)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if E == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	u = *(*int32)(unsafe.Add(a, _consts[12]))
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
	H = Fn408(m, 11295904, 11295856)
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
	*(*int32)(unsafe.Add(a, _consts[12])) = v
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[14])) = K
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[13])) = h
	if v&65280 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	goto b
e:
	k = 1
	m.StepsLeft = c - 1
	Fn660(m, k, k)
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
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	goto b
}
func Fn474(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, s, t, u, v, w, x, y, z, h, A int32
	var B, e, f, C, d, D, E, F, i, G, j, H, k, I, g, J int32
	var l, K, L, N, O, P, Q, R int32
	_ = Q
	n = m.G0
	c = n - 48
	m.G0 = c
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	m.StepsLeft = b - 1
	q = Fn698(m, p, 8519184, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != -1 {
		goto e
	}
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 1 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	u = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	m.StepsLeft = b - 1
	w = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	m.StepsLeft = b - 1
	y = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	A = *(*int32)(unsafe.Add(a, uint32(h)+20))
	B = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = B
	f = A * 24
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4446(m, K, 8465124, 8, c+32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+140))
	m.StepsLeft = b - 1
	Q = Fn4439(m, N, P, c+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8564034, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if C == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if d == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if D == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch F - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	l = 24
	e = e + l
	f = f - l
	goto i
c:
	m.StepsLeft = b - 1
	Fn722(m, g, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
d:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	g = k
	goto c
l:
	j = c + 16
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		g = j
		goto c
	}
	k = j
	goto d
k:
	i = c + 32
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&64 == 0 {
		k = i
		goto d
	}
	g = i
	goto c
}
func Fn487(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, f, aj, ak, al, q, K, L, r, i, s, j, t, N, am, an int32
	var u, O, P, Q, v, w, ao, ap, aq, ar, x, y, R, d, c, k int32
	var S, as, at, au, av, aw, ax, ay, az, e, T, g, aA, U, z, aB int32
	var V, A, aC, W, B, aD, X, C, aE, Y, D, aF, Z, aa, aG, E int32
	var ab, aH, ac, ad, l, aI, F, aJ, aK, G, aL, ae, aM, H, af, aN int32
	var aO, ag, aP, aQ, n, h, I, aR, J, aS, aT, aU, aV, o, aW, aX int32
	var aY, p, ah int32
	_ = ar
	ai = m.G0
	f = ai - 16
	m.G0 = f
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	m.StepsLeft = b - 1
	ak = Fn698(m, aj, 8532791, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = 8498823
	L = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if L != 0 {
		goto n
	}
	Q = K
o:
	v = Q
	w = 0
e:
	m.StepsLeft = b - 1
	ao = Fn6299(m, w)
	a = m.M
	b = m.StepsLeft
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	m.StepsLeft = b - 1
	aq = Fn6299(m, ap)
	a = m.M
	b = m.StepsLeft
	if ao-aq == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ae = Fn4403(m, 11202132, q)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ae != 0 {
		H = ae
		goto f
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	af = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if af != 0 {
		goto r
	}
s:
	ag = *(*int32)(unsafe.Add(a, _consts[16]))
	aP = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	n = aQ
	h = base.B2i32(af != 0)
	I = aP * 24
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto u
	}
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	r = q + 17
	i = K
	s = 4
	j = L
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	N = 0
	if base.B2i32(t == N)|base.B2i32(s == N) != 0 {
		v = i
		w = j
		goto e
	}
	if j != t {
		goto w
	}
x:
	u = 1
	O = i + u
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if P != 0 {
		r = r + u
		i = O
		s = s - u
		j = P
		goto v
	}
	Q = O
	goto o
w:
	m.StepsLeft = b - 1
	am = Fn6299(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	an = Fn6299(m, t)
	a = m.M
	b = m.StepsLeft
	if am != an {
		v = i
		w = j
		goto e
	}
	goto x
p:
	ar = 11202132
	x = 8482436
	y = 4
	R = 0
	d = 5381
	c = R
	k = R
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = y + k
	if 8 <= uint32(S) {
		goto z
	}
	g = x - k
	switch S - 1 {
	case 0:
		goto A
	case 1:
		Y = d
		D = g
		goto g
	case 2:
		goto B
	case 3:
		W = d
		B = g
		goto h
	case 4:
		goto C
	case 5:
		U = d
		z = g
		goto i
	case 6:
		goto D
	default:
		E = d
	}
E:
	ab = *(*int32)(unsafe.Add(a, _consts[17]))
	aH = *(*int32)(unsafe.Add(a, _consts[18]))
	ac = ab + (aH|E)<<2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == -1 {
		goto G
	}
	l = ad + ab
	aI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aI != E|-2147483648 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if F == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if aJ != y {
		goto c
	}
	m.StepsLeft = b - 1
	aK = Fn6380(m, F+16, x, y)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		G = l
		goto j
	}
c:
	ac = l + 12
	goto F
H:
	if G == 0 {
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aL
	goto f
z:
	as = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	at = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	au = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	av = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	az = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	e = 33
	T = 8
	d = as + (at+(au+(av+(aw+(ax+(ay+(az+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + T
	k = k - T
	goto y
k:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	E = aG + Z*33
	goto E
g:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	Z = aF + Y*33
	aa = D + 1
	goto k
l:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	Y = aE + X*33
	D = C + 1
	goto g
h:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	X = aD + W*33
	C = B + 1
	goto l
m:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	W = aC + V*33
	B = A + 1
	goto h
i:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	V = aB + U*33
	A = z + 1
	goto m
D:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	U = aA + d*33
	z = x - k + 1
	goto i
A:
	Z = d
	aa = g
	goto k
B:
	X = d
	C = g
	goto l
C:
	V = d
	A = g
	goto m
j:
	goto H
G:
	G = 0
	goto j
r:
	m.StepsLeft = b - 1
	aN = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aN
	goto s
u:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if aR == 0 {
		p = h
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aS != 1 {
		p = h
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(J)+60))
	if aT != H {
		p = h
		goto d
	}
	if h == 0 {
		goto I
	}
J:
	o = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aW&64 == 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	Fn722(m, l1, o)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	p = 1
d:
	ah = 24
	n = n + ah
	h = p
	I = I - ah
	goto t
I:
	m.StepsLeft = b - 1
	aU = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aU
	goto J
K:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aX + 1
	goto L
}
func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, d, G, e, H, f, I, J, K, g, o, L, h, p int32
	var i, N, j, O, P, q, Q, r, s, t, u, R, v, S, w, c int32
	var k, x, l, T, n, U, V, y, W, z, A, B, C, X, Y int32
	var Z int64
	_, _, _ = I, O, U
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if D != 64 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if E != 6 {
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	switch F {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto g
	}
	n = c
h:
	m.StepsLeft = b - 1
	U = Fn4905(m, l0, n, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = n
	A = y
	B = W
i:
	if c != 0 {
		goto j
	}
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = z
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn596(m, l0, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = v
	goto f
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = p + 10
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(N) {
		r = i
		s = h
		t = p
		goto m
	}
	j = i
n:
	m.StepsLeft = b - 1
	O = Fn4905(m, l0, j, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = j
	s = q
	t = Q
m:
	u = s + t
	R = int32(*(*uint16)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(R)
	Z = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = Z
	v = r
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(H) {
		g = e
		o = d
		goto p
	}
	f = e
q:
	m.StepsLeft = b - 1
	I = Fn4905(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = f
	o = K
p:
	L = 92
	*(*uint8)(unsafe.Add(a, uint32(g+o+15))) = uint8(L)
	v = g
	goto c
o:
	f = 1
	goto q
a:
	m.StepsLeft = b
	return
l:
	j = 10
	goto n
g:
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = x + c
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(T) {
		z = l
		A = k
		B = x
		goto i
	}
	n = l
	goto h
j:
	C = 16
	base.MemoryCopy(m, A+B+C, w+C, c)
	goto k
}
func Fn617(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, d, B, h, C, i, D, j, E, F, G, k, x, c, H, I int32
	var l, J, n, K, o, L, p, N, q, O, P, Q, r, y, e, R int32
	var S, s, T, t, U, z, f, u, V, W, X, g, v, w, Y int32
	_, _, _ = E, O, V
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == A {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d+16))))
	if 31 < uint32(B) {
		d = d + 1
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(D) {
		k = i
		x = h
		goto h
	}
	j = i
i:
	m.StepsLeft = b - 1
	E = Fn4905(m, l0, j, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = j
	x = G
h:
	c = 34
	*(*uint8)(unsafe.Add(a, uint32(k+x+15))) = uint8(c)
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	m.StepsLeft = b - 1
	Fn610(m, l0, c, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		z = c
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) <= uint32(n) {
		f = n
		u = c
		goto b
	}
	g = n
	v = l
	w = c
d:
	*(*uint8)(unsafe.Add(a, uint32(g+v+15))) = uint8(w)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = g
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	V = Fn4905(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = f
	v = X
	w = u
	goto d
c:
	f = 1
	u = z
	goto b
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(N) {
		r = p
		y = o
		goto k
	}
	q = p
l:
	m.StepsLeft = b - 1
	O = Fn4905(m, l0, q, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = q
	y = Q
k:
	e = 39
	*(*uint8)(unsafe.Add(a, uint32(r+y+15))) = uint8(e)
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = r
	m.StepsLeft = b - 1
	Fn618(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		z = e
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = T + 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(t) < uint32(U) {
		g = t
		v = s
		w = e
		goto d
	}
	f = t
	u = e
	goto b
g:
	j = 1
	goto i
a:
	m.StepsLeft = b
	return
j:
	q = 1
	goto l
}
func Fn681(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, g, l, C, h, D, n, E, F, G, H, i, j, o, I int32
	var e, J, k, p, K, L, q, N, f, r, s, d, O, t, u, v int32
	var w, P, x, Q, y, R, z, S, A, T, U int32
	var V int64
	B = m.G0
	c = B - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[29]))
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if C != 1 {
		goto e
	}
	j = l
f:
	o = *(*int32)(unsafe.Add(a, uint32(j)+20))
	I = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.StepsLeft = b - 1
	e = Fn3094(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[29]))
	if k == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if K != 1 {
		goto h
	}
	q = p
i:
	m.StepsLeft = b - 1
	N = Fn3097(m, q, l1)
	a = m.M
	b = m.StepsLeft
	f = N
j:
	r = l1 - 1
	if uint32(r) < uint32(o) {
		goto k
	}
	s = o
l:
	V = *(*int64)(unsafe.Add(a, uint32(I+s*20)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	m.StepsLeft = b - 1
	d = Fn4662(m, c+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	t = 8593637
n:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = t
	if d != 0 {
		goto o
	}
	u = l0
p:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = u
	if f != 0 {
		goto q
	}
	v = 8593637
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	if f != 0 {
		goto s
	}
	w = 8593637
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8504938, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&64 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	y = Q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto c
	}
	if x&128 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&64 != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	A = S - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto b
	}
	if z&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(U == 0)
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D == 1 {
		i = h
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if E&252 != 204 {
		i = h
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[30]))
	G = *(*int32)(unsafe.Add(a, uint32(n)+16))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<2)))
	i = H
d:
	j = i
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	f = 0
	goto j
h:
	m.StepsLeft = b - 1
	L = Fn3091(m, k)
	a = m.M
	b = m.StepsLeft
	q = L
	goto i
k:
	s = r
	goto l
m:
	t = 8573162
	goto n
o:
	u = d + 16
	goto p
q:
	v = f
	goto r
s:
	w = 8574352
	goto t
u:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
v:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, H, g, e, r, h, s, t, d, u, I, J, v, K, L, w int32
	var N, f, x, l, y, O, n, P, z, A, i, Q, B, C, R, S int32
	var T, D, E, j, U, V, W, o, p, q, X, Y, Z, aa, c int32
	var ab, F, G, ac, ad int64
	k = 0
	H = m.G0
	g = H - 16
	m.G0 = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == k {
		c = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == -1 {
		c = k
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if ab != -1 {
		goto e
	}
	h = 0
f:
	s = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 0
	m.StepsLeft = b - 1
	d = Fn6263(m, s, l1, l2, t)
	a = m.M
	b = m.StepsLeft
	if d <= t {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if D == 0 {
		c = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if E == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	if j == 0 {
		c = d
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if U&1 == 0 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = V + d
	W = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	o = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if o == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		c = d
		goto a
	}
	q = 0
	X = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+20))
	m.StepsLeft = b - 1
	Fn3028(m, o, 7, q, q, q, X, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	c = d
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
e:
	h = e + 8
	goto f
i:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	s = aa
	goto g
h:
	u = *(*int32)(unsafe.Add(a, _consts[31]))
	if u != 6 {
		i = u
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if I != 1 {
		goto j
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(J)
	v = 6
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = 2
	w = 0
	N = m.G0
	f = N - 16
	m.G0 = f
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	x = -1
	if h == w {
		l = x
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(h)))
	if 2147482 < uint64(F) {
		l = x
		goto d
	}
	G = 1000
	ac = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ad = base.I64_div_s(ac, G)
	l = base.I32_wrap_i64(F*G + ad)
d:
	m.StepsLeft = b - 1
	y = Fn6220(m, f+8, 1, l)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*int16)(unsafe.Add(a, uint32(f)+14)))
	m.G0 = f + 16
	if 0 < y {
		goto l
	}
	n = y
m:
	if n == 0 {
		goto n
	}
	if 0 < n {
		goto i
	}
	z = 27
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	if A == z {
		v = z
		goto k
	}
	i = A
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if Q&1 != 0 {
		c = d
		goto a
	}
	B = 0
	m.StepsLeft = b - 1
	C = Fn808(m, i, B, B)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	m.StepsLeft = b - 1
	Fn2961(m, l0, 0, 2, 1, 54, 8431282, g)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, C)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	c = d
	goto a
j:
	c = 0
	goto a
l:
	n = O
	goto m
n:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(P)
	i = v
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, f, h, p, z, e, j, A, q, c, r, B, k, l, C int32
	var D, E, s, t, u, F, v, w, G, H, i, x, y, I, n, J int32
	var K, L, N, g int32
	var O, P int64
	_, _ = D, F
	o = -1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		g = o
		goto a
	}
	switch l1 {
	case 0:
		goto d
	case 1, 2, 3, 5:
		goto e
	case 4:
		goto f
	default:
		g = o
	}
a:
	m.StepsLeft = b
	return g
f:
	n = 0
	if l2 == n {
		g = n
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = P
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	N = K | L&254
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(N)
	g = n
	goto a
e:
	y = 0
	if l2 == y {
		g = y
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	m.StepsLeft = b
	return 0
d:
	if l2 == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	h = l0 + 66
	p = 0
	z = m.G0
	e = z - 32
	m.G0 = e
	j = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	m.StepsLeft = b - 1
	A = Fn6379(m, 8519534, j, 4)
	a = m.M
	b = m.StepsLeft
	if A == p {
		goto h
	}
	q = 0
	m.StepsLeft = b - 1
	c = Fn6404(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == q {
		i = q
		goto b
	}
	r = 0
	base.MemoryFill(m, c, r, int32(112))
	m.StepsLeft = b - 1
	B = Fn6384(m, h, 43)
	a = m.M
	b = m.StepsLeft
	if B == r {
		goto i
	}
	l = p
j:
	m.StepsLeft = b - 1
	C = Fn6384(m, h, 101)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto k
	}
	s = j
l:
	if s&255 == 97 {
		goto m
	}
	w = l
n:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if w&8 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn6249(m, f)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
c:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3874
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3875
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3876
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3877
	m.StepsLeft = b - 1
	H = Fn6360(m, c)
	a = m.M
	b = m.StepsLeft
	i = H
b:
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	if i != 0 {
		goto o
	}
	x = -1
p:
	m.StepsLeft = b
	return x
g:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, _consts[31])) = 28
	i = 0
	goto b
i:
	if j == 114 {
		goto q
	}
	k = 4
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	l = k
	goto j
q:
	k = 8
	goto r
k:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	m.StepsLeft = b - 1
	D = Fn6219(m, f, 2, e+16)
	a = m.M
	b = m.StepsLeft
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = E
	goto l
m:
	t = 0
	m.StepsLeft = b - 1
	u = Fn6219(m, f, 3, t)
	a = m.M
	b = m.StepsLeft
	if u&1 == t {
		goto s
	}
t:
	v = l | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = v
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = u | 1
	m.StepsLeft = b - 1
	F = Fn6219(m, f, 4, e)
	a = m.M
	b = m.StepsLeft
	goto t
o:
	x = 0
	goto p
}
func Fn794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bq = Fn4348(m, 0, 8574883, g)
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
	v = Fn4855(m)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf == 0 {
		*(*int64)(unsafe.Add(b, uint32(v)+8)) = 171798691840
		*(*int64)(unsafe.Add(b, uint32(v))) = 94489280513
		base.MemoryCopy(m, v+16, int32(8424100), int32(40))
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
	bF = Fn796(m, ac+1, l2)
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
	bJ = Fn4882(m, l0, ac-l0)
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
	bs = Fn796(m, y+2, l2)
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
	bw = Fn4882(m, w, y+(l0^-1))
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
	bu = Fn4348(m, 0, 8574817, A+-48)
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
	bL = Fn4348(m, 0, 8574854, A+-32)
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
	bH = Fn4348(m, 0, 8574817, A+-16)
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
func Fn820(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, s, j, t, d, u, v, k, w, e, x, y, l, z, f int32
	var A, B, n, C, g, D, E, o, F, h, G, H, p, I, i, J int32
	var K, q, L, N int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	l = y - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if A&64 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if D&64 != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if G&64 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	if p != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto h
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if J&64 != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	q = K - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4827(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn860(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, e, ac, H, ad, ae, n, aL, af, c, aM, ag, aN, ah, ai, aO int32
	var I, J, aP, K, L, aj, ak, f, d, al, am, aQ, o, r, an, s int32
	var N, ao, O, t, ap, aq, u, P, ar, Q, v, as, w, R, S, T int32
	var x, at, au, av, g, h, p, i, aR, y, U, z, V, aw, W, ax int32
	var ay, X, A, B, C, j, k, l, D, az, E, aA, Y, aB, aC, aD int32
	var F, G, aS, aE, aT, aU, aF, aG, aV, aW, aH, Z, aI, aa, ab, aJ int32
	var aX, aY, q int32
	_ = aT
	aK = m.G0
	e = aK - 16
	m.G0 = e
	ac = l1 >> 31
	H = l1 ^ ac - ac + 1
	if base.F64_eq(l0, float64(0)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	c = Fn304(m, l0, l4|2, l1, l2, l3, e+12)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ag == 9999 {
		goto h
	}
	aj = 0
	if l4 != 0 {
		goto i
	}
	ak = aj
j:
	f = ak + H
	m.StepsLeft = b - 1
	d = Fn6404(m, f+1)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto k
	}
	if f == 0 {
		goto l
	}
	o = f - 1
	if (d^c)&3 != 0 {
		goto m
	}
	r = 0
	if base.B2i32(c&3 == r)|base.B2i32(o == r) == r {
		goto n
	}
	g = c
	h = o
	p = base.B2i32(o != r)
	i = d
b:
	if p == 0 {
		F = g
		G = i
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(aR == 0)|base.B2i32(uint32(h) < 4) != 0 {
		A = g
		B = h
		C = i
		goto e
	}
	y = g
	U = h
	z = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	aw = -2139062144
	if (16843008-V|V)&aw != aw {
		j = y
		k = U
		l = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	W = 4
	ax = z + W
	ay = y + W
	X = U - W
	if 3 < uint32(X) {
		y = ay
		U = X
		z = ax
		goto o
	}
	A = ay
	B = X
	C = ax
e:
	if B == 0 {
		F = A
		G = C
		goto d
	}
	j = A
	k = B
	l = C
a:
	D = j
	az = k
	E = l
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aA)
	if aA == 0 {
		F = D
		G = E
		goto d
	}
	Y = 1
	aB = E + Y
	aC = D + Y
	aD = az - Y
	if aD != 0 {
		D = aC
		az = aD
		E = aB
		goto p
	}
	F = aC
	G = aB
d:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aS)
	aE = F
q:
	m.StepsLeft = b - 1
	aT = Fn6393(m, aE)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d + (aU - c)
	aF = c - 4
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(1) << (uint(aG) % 32)
	m.StepsLeft = b - 1
	Fn293(m, aF)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, _consts[32]))
	if aV == c {
		goto r
	}
s:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = aW
	Z = d
	aI = f
t:
	aa = Z + aI + (aH ^ -1)
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa != 0 {
		goto v
	}
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aY)
	q = Z
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 ^ 1
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ad)
	if l1 != 0 {
		goto w
	}
	ae = 2
x:
	m.StepsLeft = b - 1
	n = Fn6404(m, ae)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		q = ad
		goto c
	}
	aL = 48
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aL)
	af = n + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	if l1 != 0 {
		aH = af
		Z = n
		aI = H
		goto t
	}
	q = n
	goto c
w:
	ae = H
	goto x
g:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ah = c - 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(1) << (uint(ai) % 32)
	m.StepsLeft = b - 1
	Fn293(m, ah)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, _consts[32]))
	if aO == c {
		goto y
	}
z:
	if aN == 73 {
		goto A
	}
	I = 8536348
B:
	J = 0
	m.StepsLeft = b - 1
	aP = Fn6393(m, I)
	a = m.M
	b = m.StepsLeft
	K = aP + 1
	m.StepsLeft = b - 1
	L = Fn6404(m, K)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(L == J)|base.B2i32(K == J) == J {
		goto C
	}
D:
	q = L
	goto c
y:
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	goto z
A:
	I = 8538843
	goto B
C:
	base.MemoryCopy(m, L, I, K)
	goto D
i:
	ak = ag
	goto j
k:
	al = c - 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(1) << (uint(am) % 32)
	m.StepsLeft = b - 1
	Fn293(m, al)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, _consts[32]))
	if aQ == c {
		goto E
	}
F:
	q = aj
	goto c
E:
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	goto F
l:
	aE = c
	goto q
m:
	A = c
	B = o
	C = d
	goto e
n:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(an)
	if an == 0 {
		goto G
	}
	s = f - 2
	N = 0
	ao = 1
	O = d + ao
	t = c + ao
	if base.B2i32(t&3 == N)|base.B2i32(s == N) != 0 {
		g = t
		h = s
		p = base.B2i32(s != N)
		i = O
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ap)
	if ap == 0 {
		j = t
		k = s
		l = O
		goto a
	}
	aq = 3
	u = f - aq
	P = 0
	ar = 2
	Q = d + ar
	v = c + ar
	if base.B2i32(v&aq == P)|base.B2i32(u == P) != 0 {
		g = v
		h = u
		p = base.B2i32(u != P)
		i = Q
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(as)
	if as == 0 {
		j = v
		k = u
		l = Q
		goto a
	}
	w = f - 4
	R = 0
	S = 3
	T = d + S
	x = c + S
	if base.B2i32(x&S == R)|base.B2i32(w == R) != 0 {
		g = x
		h = w
		p = base.B2i32(w != R)
		i = T
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(at)
	if at == 0 {
		j = x
		k = w
		l = T
		goto a
	}
	au = 4
	av = f - 5
	g = c + au
	h = av
	p = base.B2i32(av != 0)
	i = d + au
	goto b
G:
	j = c
	k = o
	l = d
	goto a
r:
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	goto s
v:
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab + aJ
	aX = 48
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aX)
	aa = aa - aJ
	goto u
}
func Fn922(m *base.Module, l0 int32, l1 int64) int64 {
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
	t = c*48 + 8662416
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
func Fn1000(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, E, Y, F, Z, G, i, e, aa, ab, s, j, ac, H, I, t int32
	var u, J, K, ad, ae, L, k, N, l, O, af, v, f, ag, ah, w int32
	var g, c, ai, d, aj, ak, al, n, am, P, an, ao, Q, R, o, ap int32
	var aq, p, S, ar, T, as, at, au, x, av, aw, q, U, ax, ay, h int32
	var az, aA, y, V, aB, z, A, B, C, D, aC, aD, aE int32
	var aF, aG, W, X, aH, aI, aJ, aK, aL int64
	_ = aD
	r = 0
	E = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != E {
		goto g
	}
	i = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[33]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa == 8 {
		goto h
	}
	y = e
i:
	V = 1
	if y == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = V
	A = 3
	B = i
	C = aB + 16
	D = 0
e:
	m.StepsLeft = b - 1
	Fn661(m, A, z, C, D, B)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	aD = Fn990(m, f)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	F = 1
	m.StepsLeft = b - 1
	Fn660(m, F, F)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		G = 0
		z = G
		A = E
		B = r
		C = r
		D = G
		goto e
	}
a:
	m.StepsLeft = b
	return
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if e == 0 {
		v = s
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if j == e {
		v = s
		goto f
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ac&1 != 0 {
		goto l
	}
	L = j
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(k == e)
	if k == e {
		l = N
		goto c
	}
	if k != 0 {
		L = k
		goto m
	}
	l = N
c:
	O = l
n:
	if O == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	v = af
f:
	m.StepsLeft = b - 1
	f = Fn989(m, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = m.G0
	w = 16
	g = ah - w
	m.G0 = g
	c = ab - w
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	d = v - w
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if ai != aj {
		goto p
	}
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	X = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(W) < uint64(X) {
		o = -1
		goto d
	}
	if uint64(X) < uint64(W) {
		o = 1
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(Q) < uint32(R) {
		o = -1
		goto d
	}
	o = base.B2i32(uint32(R) < uint32(Q))
d:
	switch o {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = ap - aq
	aH = *(*int64)(unsafe.Add(a, uint32(d)))
	aI = *(*int64)(unsafe.Add(a, uint32(c)))
	if p < 0 {
		goto s
	}
	S = p
t:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	T = Fn977(m, g, base.I64_extend_i32_s(p>>31)+(aH-aI), S, ar)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		h = T
		goto b
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	m.StepsLeft = b - 1
	au = Fn977(m, f, aJ, as, (at^-1)&1)
	a = m.M
	b = m.StepsLeft
	h = au
b:
	m.G0 = g + 16
	if h == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn985(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b
	return
o:
	aA = *(*int32)(unsafe.Add(a, _consts[33]))
	y = aA
	goto i
l:
	H = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if H == 0 {
		goto u
	}
	I = H + 1
	t = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = I - 1
	J = 0
	K = base.B2i32(u != J)
	if u == J {
		l = K
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+288))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+t)))
	if ae != e {
		I = u
		t = t + 4
		goto v
	}
	l = K
	goto c
u:
	O = 0
	goto n
p:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = ak + al
	am = base.B2i32(999999999 < uint32(n))
	aF = *(*int64)(unsafe.Add(a, uint32(d)))
	aG = *(*int64)(unsafe.Add(a, uint32(c)))
	if 999999999 < uint32(n) {
		goto w
	}
	P = n
x:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	ao = Fn977(m, f, base.I64_extend_i32_u(am)+(aF+aG), P, an)
	a = m.M
	b = m.StepsLeft
	h = ao
	goto b
w:
	P = n - 1000000000
	goto x
r:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = av - aw
	aK = *(*int64)(unsafe.Add(a, uint32(c)))
	aL = *(*int64)(unsafe.Add(a, uint32(d)))
	if q < 0 {
		goto y
	}
	U = q
z:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	m.StepsLeft = b - 1
	ay = Fn977(m, f, base.I64_extend_i32_s(q>>31)+(aK-aL), U, ax)
	a = m.M
	b = m.StepsLeft
	h = ay
	goto b
q:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(x)
	h = x
	goto b
s:
	S = p + 1000000000
	goto t
y:
	U = q + 1000000000
	goto z
j:
	z = V
	A = 9
	B = i
	C = r
	D = 18
	goto e
}
func Fn1064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, e, s, t, u, v, w, f, g, i, j, k, h, l int32
	var n, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, N, d, o int64
	var p float64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0-8))))
	if q == 0 {
		goto b
	}
	c = l0 - 16
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch r - 1 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 5:
		goto f
	}
b:
	m.StepsLeft = b - 1
	C = Fn4300(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	m.StepsLeft = b
	return C
h:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 2
	m.StepsLeft = b
	return l4
c:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(o)
	m.StepsLeft = b
	return l4
a:
	if d == -9999999 {
		goto h
	}
	o = d
	goto c
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int64)(unsafe.Add(a, uint32(B)+8))
	d = N
	goto a
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int64)(unsafe.Add(a, uint32(A)+48))
	p = base.F64_div(base.F64_convert_i64_s(L), float64(1e+06))
	if base.F64_eq(p, float64(-1)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l4))) = p
	m.StepsLeft = b
	return l4
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y != 1937334628 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int64)(unsafe.Add(a, uint32(z)+72))
	d = K
	goto a
f:
	f = l1 + 16
	g = 8402475
	i = 6
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if j == k {
		goto m
	}
	n = j - k
n:
	if n != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	J = int64(*(*int32)(unsafe.Add(a, uint32(x)+68)))
	d = J
	goto a
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	switch e - 100 {
	case 0:
		goto o
	case 1, 3, 6, 7, 8:
		goto b
	case 2:
		goto j
	case 4:
		goto p
	case 5:
		goto q
	case 9:
		goto i
	default:
	}
	if e == 115 {
		goto r
	}
	if e != 121 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int64)(unsafe.Add(a, uint32(s)))
	d = E
	goto a
r:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int64)(unsafe.Add(a, uint32(w)+40))
	d = I
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int64)(unsafe.Add(a, uint32(v)+32))
	d = H
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int64)(unsafe.Add(a, uint32(u)+24))
	d = G
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int64)(unsafe.Add(a, uint32(t)+16))
	d = F
	goto a
m:
	h = 1
	l = i - h
	if l != 0 {
		f = f + h
		g = g + h
		i = l
		goto l
	}
	n = 0
	goto n
k:
	o = -1
	goto c
g:
	m.StepsLeft = b
	return 0
}
func Fn1123(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a4, p, D, E, h, d, t, ah, a5, a6, a7, a8, a9, ba, bb int32
	var bc, k, ai, q, bd, aj, F, be, ak, G, bf, al, H, bg, am, I int32
	var bh, an, J, bi, ao, ap, bj, K, aq, bk, ar, as, y, bl, L, bm int32
	var bn, u, bo, N, O, at, i, e, v, au, bp, bq, br, bs, bt, bu int32
	var bv, bw, l, av, r, bx, aw, P, by, ax, Q, bz, ay, R, bA, az int32
	var S, bB, aA, T, bC, aB, aC, bD, U, aD, bE, aE, aF, z, bF, V int32
	var bG, bH, A, bI, W, X, aG, j, f, w, aH, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, n, aI, s, bR, aJ, Y, bS, aK, Z, bT, aL, aa, bU int32
	var aM, ab, bV, aN, ac, bW, aO, aP, bX, ad, aQ, bY, aR, aS, B, bZ int32
	var ae, b0, b1, x, b2, b3, aT, aU, b4, aV, b5, o, b6, b7, b8, af int32
	var C, b9, aW, ca, aX, cb, cc, aY, aZ, a0, cd, ce, cf, cg, ag, a1 int32
	var ch, ci, a2, cj, a3, ck, cl, cm, c int32
	_ = cf
	g = 0
	a4 = m.G0
	p = a4 - 16
	m.G0 = p
	D = 8480796
	E = 4
	h = 5381
	d = g
	t = g
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = E + t
	if 8 <= uint32(ah) {
		goto B
	}
	q = D - t
	switch ah - 1 {
	case 0:
		goto C
	case 1:
		an = h
		J = q
		goto f
	case 2:
		goto D
	case 3:
		al = h
		H = q
		goto g
	case 4:
		goto E
	case 5:
		aj = h
		F = q
		goto h
	case 6:
		goto F
	default:
		K = h
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = aq + (bk|K)<<2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == -1 {
		goto I
	}
	y = as + aq
	bl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bl != K|-2147483648 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if L == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bm != E {
		goto c
	}
	m.StepsLeft = b - 1
	bn = Fn6380(m, L+16, D, E)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		u = y
		goto i
	}
c:
	ar = y + 12
	goto H
a:
	m.G0 = p + 16
	m.StepsLeft = b
	return c
J:
	if u == 0 {
		c = g
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bo != 6 {
		c = g
		goto a
	}
	N = 8482992
	O = 13
	at = 0
	i = 5381
	e = at
	v = at
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = O + v
	if 8 <= uint32(au) {
		goto L
	}
	r = N - v
	switch au - 1 {
	case 0:
		goto M
	case 1:
		aA = i
		T = r
		goto j
	case 2:
		goto N
	case 3:
		ay = i
		R = r
		goto k
	case 4:
		goto O
	case 5:
		aw = i
		P = r
		goto l
	case 6:
		goto P
	default:
		U = i
	}
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = aD + (bE|U)<<2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == -1 {
		goto S
	}
	z = aF + aD
	bF = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bF != U|-2147483648 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if V == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bG != O {
		goto d
	}
	m.StepsLeft = b - 1
	bH = Fn6380(m, V+16, N, O)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		A = z
		goto m
	}
d:
	aE = z + 12
	goto R
B:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))))
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))))
	k = 33
	ai = 8
	h = a5 + (a6+(a7+(a8+(a9+(ba+(bb+(bc+h*k)*k)*k)*k)*k)*k)*k)*k
	d = d + ai
	t = t - ai
	goto A
n:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	K = bj + ao*33
	goto G
f:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	ao = bi + an*33
	ap = J + 1
	goto n
o:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	an = bh + am*33
	J = I + 1
	goto f
g:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	am = bg + al*33
	I = H + 1
	goto o
p:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	al = bf + ak*33
	H = G + 1
	goto g
h:
	be = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	ak = be + aj*33
	G = F + 1
	goto p
F:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))))
	aj = bd + h*33
	F = D - t + 1
	goto h
C:
	ao = h
	ap = q
	goto n
D:
	am = h
	I = q
	goto o
E:
	ak = h
	G = q
	goto p
i:
	goto J
I:
	u = 0
	goto i
T:
	if A == 0 {
		c = g
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if bI != 4 {
		c = g
		goto a
	}
	W = 8484910
	X = 8
	aG = 0
	j = 5381
	f = aG
	w = aG
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = X + w
	if 8 <= uint32(aH) {
		goto V
	}
	s = W - w
	switch aH - 1 {
	case 0:
		goto W
	case 1:
		aN = j
		ac = s
		goto q
	case 2:
		goto X
	case 3:
		aL = j
		aa = s
		goto r
	case 4:
		goto Y
	case 5:
		aJ = j
		Y = s
		goto s
	case 6:
		goto Z
	default:
		ad = j
	}
aa:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = aQ + (bY|ad)<<2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == -1 {
		goto ac
	}
	B = aS + aQ
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bZ != ad|-2147483648 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ae == 0 {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if b0 != X {
		goto e
	}
	m.StepsLeft = b - 1
	b1 = Fn6380(m, ae+16, W, X)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		x = B
		goto t
	}
e:
	aR = B + 12
	goto ab
L:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))))
	br = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))))
	bs = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[45]))))
	bt = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))))
	bv = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))))
	bw = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))))
	l = 33
	av = 8
	i = bp + (bq+(br+(bs+(bt+(bu+(bv+(bw+i*l)*l)*l)*l)*l)*l)*l)*l
	e = e + av
	v = v - av
	goto K
u:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	U = bD + aB*33
	goto Q
j:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	aB = bC + aA*33
	aC = T + 1
	goto u
v:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aA = bB + az*33
	T = S + 1
	goto j
k:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	az = bA + ay*33
	S = R + 1
	goto v
w:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	ay = bz + ax*33
	R = Q + 1
	goto k
l:
	by = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	ax = by + aw*33
	Q = P + 1
	goto w
P:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))))
	aw = bx + i*33
	P = N - v + 1
	goto l
M:
	aB = i
	aC = r
	goto u
N:
	az = i
	S = r
	goto v
O:
	ax = i
	Q = r
	goto w
m:
	goto T
S:
	A = 0
	goto m
ad:
	if x == 0 {
		c = g
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if b2 != 6 {
		c = g
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	switch b3 - 1 {
	case 0, 1:
		goto ae
	case 2:
		goto af
	default:
		c = g
		goto a
	}
V:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[51]))))
	bL = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[52]))))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[53]))))
	bN = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))))
	bO = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))))
	bP = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))))
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))))
	n = 33
	aI = 8
	j = bJ + (bK+(bL+(bM+(bN+(bO+(bP+(bQ+j*n)*n)*n)*n)*n)*n)*n)*n
	f = f + aI
	w = w - aI
	goto U
x:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	ad = bX + aO*33
	goto aa
q:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	aO = bW + aN*33
	aP = ac + 1
	goto x
y:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	aN = bV + aM*33
	ac = ab + 1
	goto q
r:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aM = bU + aL*33
	ab = aa + 1
	goto y
z:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aL = bT + aK*33
	aa = Z + 1
	goto r
s:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aK = bS + aJ*33
	Z = Y + 1
	goto z
Z:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))))
	aJ = bR + j*33
	Y = W - w + 1
	goto s
W:
	aO = j
	aP = s
	goto x
X:
	aM = j
	ab = s
	goto y
Y:
	aK = j
	Z = s
	goto z
t:
	goto ad
ac:
	x = 0
	goto t
af:
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	aY = *(*int32)(unsafe.Add(a, _consts[58]))
	if aY != 0 {
		goto ag
	}
	aZ = 9024116
ah:
	m.StepsLeft = b - 1
	a0 = Fn1085(m, cc+16, aZ)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	if a0 == 0 {
		c = g
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	cf = Fn707(m, p, ce)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = 16
	*(*int32)(unsafe.Add(a, uint32(ag-a1))) = a0
	*(*int32)(unsafe.Add(a, uint32(ag-20))) = 3
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(ag-24))) = uint8(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	cj = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a3 = 0
	m.StepsLeft = b - 1
	ck = Fn1107(m, ci, a2+a1, cj, a3, p, a3)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4547(m, p)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	c = ck
	goto a
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	aU = 16
	b4 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	m.StepsLeft = b - 1
	o = Fn4400(m, aT+aU, b4, 8581092, 1, aV+aU, b5)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	af = 0
	m.StepsLeft = b - 1
	C = Fn1107(m, b7, o+16, b8, af, af, af)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aW&64 != 0 {
		c = C
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = ca - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		c = C
		goto a
	}
	if aW&128 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb == 0 {
		c = C
		goto a
	}
b:
	m.StepsLeft = b
	return 0
ai:
	m.StepsLeft = b - 1
	Fn6405(m, o)
	a = m.M
	b = m.StepsLeft
	c = C
	goto a
ag:
	aZ = aY
	goto ah
}
func Fn1126(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, ad, C, ae, af, D, ag, ah, E, ai, aj, ak, al, o, am int32
	var an, d, ao, p, ap, q, aq, F, r, ar, v, f, G, H, I, J int32
	var w, K, L, N, x, O, P, as, j, g, k, at, Q, au, av, aw int32
	var e, ax, s, ay, t, az, R, u, aA, y, h, S, T, U, V, z int32
	var W, X, Y, A, Z, aa, aB, l, i, n, aC, ab, aD, B, aE, aF int32
	var aG int64
	_, _, _ = ag, ak, aE
	ac = m.G0
	c = ac - 16
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	C = Fn1087(m, 8397796, 13, ad, 1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	af = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if af&64 != 0 {
		goto g
	}
	D = 262
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	m.StepsLeft = b - 1
	ag = Fn4444(m, l1, 8480796, 4, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(E)+212))
	if ai != 0 {
		goto i
	}
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	D = 6
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	aj = *(*int32)(unsafe.Add(a, uint32(E)+216))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	m.StepsLeft = b - 1
	ak = Fn4444(m, l1, 8482992, 13, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(o)+216))
	switch am - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
n:
	m.StepsLeft = b - 1
	aE = Fn4444(m, l1, 8484910, 8, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	goto n
l:
	e = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if e&3 == 0 {
		h = e
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ax == 0 {
		goto o
	}
	s = e + 1
	if s&3 == 0 {
		h = s
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ay == 0 {
		l = s
		goto c
	}
	t = e + 2
	if t&3 == 0 {
		h = t
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if az == 0 {
		l = t
		goto c
	}
	R = 3
	u = e + R
	if u&R == 0 {
		h = u
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aA == 0 {
		l = u
		goto c
	}
	y = e + 4
	if y&3 != 0 {
		l = y
		goto c
	}
	h = y
b:
	S = h - 5
	T = h - 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 4
	V = S + U
	z = T + U
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = z
		goto p
	}
	Y = V
	A = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aB != 0 {
		Y = aa
		A = A + Z
		goto q
	}
	l = aa
c:
	i = l - e
r:
	m.StepsLeft = b - 1
	n = Fn4873(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ab = n + 16
	if i != 0 {
		goto s
	}
t:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(i+ab))) = uint8(aD)
	B = n
	goto f
k:
	aG = int64(*(*int32)(unsafe.Add(a, uint32(o)+56)))
	m.StepsLeft = b - 1
	av = Fn1128(m, aG)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	B = av
	goto f
m:
	an = *(*int32)(unsafe.Add(a, uint32(o)+64))
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	if d&3 == 0 {
		f = d
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ao == 0 {
		goto u
	}
	p = d + 1
	if p&3 == 0 {
		f = p
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ap == 0 {
		j = p
		goto e
	}
	q = d + 2
	if q&3 == 0 {
		f = q
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aq == 0 {
		j = q
		goto e
	}
	F = 3
	r = d + F
	if r&F == 0 {
		f = r
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ar == 0 {
		j = r
		goto e
	}
	v = d + 4
	if v&3 != 0 {
		j = v
		goto e
	}
	f = v
d:
	G = f - 5
	H = f - 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 4
	J = G + I
	w = H + I
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = w
		goto v
	}
	N = J
	x = w
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = N + O
	as = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if as != 0 {
		N = P
		x = x + O
		goto w
	}
	j = P
e:
	g = j - d
x:
	m.StepsLeft = b - 1
	k = Fn4873(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	Q = k + 16
	if g != 0 {
		goto y
	}
z:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(g+Q))) = uint8(au)
	B = k
	goto f
u:
	g = 0
	goto x
y:
	base.MemoryCopy(m, Q, d, g)
	goto z
o:
	i = 0
	goto r
s:
	base.MemoryCopy(m, ab, e, i)
	goto t
}
func Fn1160(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, c, g, w, h, x, y, l, z, A, i, B, C, n, D int32
	var E, j, F, G, o, H, I, k, J, K, p, L, N, e, f, q int32
	var r, s, t, O, P, u, Q, R, S, T, U, V int32
	d = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-5) <= 4294967292 {
		goto d
	}
	h = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto e
	}
	l = 1
	m.StepsLeft = b - 1
	z = Fn685(m, h, c+12, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = h
		f = l
		goto c
	}
f:
	i = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B == 4 {
		goto g
	}
	n = 2
	m.StepsLeft = b - 1
	D = Fn685(m, i, c+8, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		e = i
		f = n
		goto c
	}
h:
	if g == 2 {
		goto b
	}
	j = l0 + 80
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if F == 4 {
		goto i
	}
	o = 3
	m.StepsLeft = b - 1
	H = Fn685(m, j, c+4, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		e = j
		f = o
		goto c
	}
j:
	if g != 4 {
		goto b
	}
	k = l0 + 96
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if J == 4 {
		goto k
	}
	p = 4
	m.StepsLeft = b - 1
	L = Fn685(m, k, c, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto b
	}
	e = k
	f = p
c:
	q = e
	r = f
	s = 9
l:
	t = 0
	m.StepsLeft = b - 1
	Fn661(m, s, r, t, t, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
m:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	u = Fn1049(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1159(m, c+16, R, S, T, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto m
d:
	m.StepsLeft = b - 1
	Fn660(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		q = d
		r = d
		s = 1
		goto l
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	goto b
}
func Fn1195(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, r, T, s, U, V, t, u, v, w, W, X, e, Y, Z, aa int32
	var d, x, g, ab, ac, c, y, z, A, B, h, i, C, D, E, j int32
	var F, G, k, l, H, I, J, n, K, L, ad, N, o, p, O, P int32
	var Q, q, R, S, ae, af, ag int32
	f = 0
	r = 1
	T = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if T != r {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if V == 7 {
		goto e
	}
	t = 9
	u = 6
	v = 1
	w = l0 + 48
f:
	m.StepsLeft = a - 1
	Fn661(m, t, v, 0, u, w)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
g:
	m.StepsLeft = a
	return
e:
	X = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn1192(m, X-16, e)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(b, uint32(e)+20))
	aa = *(*int32)(unsafe.Add(b, uint32(e)+16))
	d = aa
	x = f
	g = Z
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto g
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if ab&4 != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(b, uint32(d)+20))
	c = ac
	y = d + 24
j:
	if c == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if base.B2i32(z == 0)|base.B2i32(z == 10) != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch A - 1 {
	case 0:
		goto k
	case 1, 2, 4:
		goto b
	case 3:
		goto l
	case 5:
		goto m
	default:
	}
	if A != 11 {
		goto b
	}
	B = c + 16
	h = B
	i = 8470904
	C = 11
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if D == E {
		goto o
	}
	G = D - E
p:
	if G == 0 {
		goto a
	}
	k = B
	l = 8470836
	H = 11
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if I == J {
		goto r
	}
	L = I - J
s:
	if L != 0 {
		goto b
	}
a:
	d = y
	x = c
	g = g - 1
	goto h
d:
	s = 1
	m.StepsLeft = a - 1
	Fn660(m, s, s)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		t = r
		u = f
		v = f
		w = 0
		goto f
	}
c:
	m.StepsLeft = a
	return
i:
	c = x
	y = d + 16
	goto j
b:
	af = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn1130(m, af, c, d)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	goto a
l:
	ae = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if ae == 1937334628 {
		goto a
	}
	goto b
m:
	o = c + 16
	p = 8402475
	O = 6
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if P == Q {
		goto u
	}
	S = P - Q
v:
	if S != 0 {
		goto b
	}
	goto a
k:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	N = ad - 100
	if base.B2i32(21 < uint32(N))|base.B2i32(int32(1)<<(uint(N)%32)&2130485 == 0) != 0 {
		goto b
	}
	goto a
o:
	j = 1
	F = C - j
	if F != 0 {
		h = h + j
		i = i + j
		C = F
		goto n
	}
	G = 0
	goto p
r:
	n = 1
	K = H - n
	if K != 0 {
		k = k + n
		l = l + n
		H = K
		goto q
	}
	L = 0
	goto s
u:
	q = 1
	R = O - q
	if R != 0 {
		o = o + q
		p = p + q
		O = R
		goto t
	}
	S = 0
	goto v
}
func Fn1197(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, w, c, i, x, j, y, g, z, A, k, l, B, n, o, p int32
	var q, C, d, D, r, s, e, E, t, F, h, u, G, H, v, I int32
	var J, K, L, N, O, P, Q, R int32
	f = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	i = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != i {
		goto e
	}
	g = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn678(m, g, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto c
	}
	n = 9
	o = g
	p = k
	q = 4
g:
	m.StepsLeft = b - 1
	Fn661(m, n, p, 0, q, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, _consts[58]))
	if r != 0 {
		goto i
	}
	s = 9024116
j:
	m.StepsLeft = b - 1
	e = Fn1016(m, d+16, D, c+28, s)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 0 < F {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if J != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if K != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if L == 0 {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8415667, c+16)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.StepsLeft = b - 1
	Fn956(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn965(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
e:
	j = 1
	m.StepsLeft = b - 1
	Fn660(m, j, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		n = i
		o = f
		p = f
		q = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	d = A
	goto c
i:
	s = r
	goto j
k:
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(h)+8)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if u != 0 {
		goto m
	}
	v = 32
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_extend8_s(v)
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8432219, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	v = u
	goto n
l:
	m.StepsLeft = b - 1
	Fn1198(m, l1, e, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1199(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, w, c, i, x, j, y, g, z, A, k, l, B, n, o, p int32
	var q, C, d, D, r, s, e, E, t, F, h, u, G, H, v, I int32
	var J, K, L, N, O, P, Q, R, S, T int32
	f = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	i = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != i {
		goto e
	}
	g = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn678(m, g, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto c
	}
	n = 9
	o = g
	p = k
	q = 4
g:
	m.StepsLeft = b - 1
	Fn661(m, n, p, 0, q, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, _consts[58]))
	if r != 0 {
		goto i
	}
	s = 9024116
j:
	m.StepsLeft = b - 1
	e = Fn1016(m, d+16, D, c+28, s)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 0 < F {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if K != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if L != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if N == 0 {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	O = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	Fn4371(m, O, 8415667, c+16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn956(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn965(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
e:
	j = 1
	m.StepsLeft = b - 1
	Fn660(m, j, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		n = i
		o = f
		p = f
		q = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	d = A
	goto c
i:
	s = r
	goto j
k:
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(h)+8)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if u != 0 {
		goto m
	}
	v = 32
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_extend8_s(v)
	I = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	Fn4371(m, I, 8432219, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
m:
	v = u
	goto n
l:
	m.StepsLeft = b - 1
	Fn1198(m, l1, e, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		h = 9145504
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
	h = 9146528
	goto c
m:
	o = 128
	h = 9146016
	goto c
l:
	if l0 == 127 {
		c = d
		goto b
	}
	o = 128
	h = 9144992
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
	A = 9144880
	B = 9144988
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
	v = 9144768
	w = 9144876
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
func Fn1359(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, L, s, k, N, g, O, P, Q, t, u, v, l, d, w, x int32
	var R, c, S, y, T, z, U, V, W, X, Y, h, Z, i, aa, A int32
	var j, ab, n, e, B, C, D, E, o, F, G, H, p, I, J, ac int32
	var f, q, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, K int32
	_, _, _, _, _, _, _, _ = P, U, W, ae, ag, aj, al, an
	r = 0
	L = m.G0
	s = 16
	k = L - s
	m.G0 = k
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = l1
	N = m.G0
	g = N - s
	m.G0 = g
	O = *(*int32)(unsafe.Add(b, _consts[61]))
	if O == r {
		goto g
	}
h:
	t = 0
	if t < l0 {
		goto i
	}
	u = t
j:
	v = l0 - 1
	l = l1
	d = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, _consts[61]))
	if d == u {
		goto l
	}
	if w == 0 {
		goto m
	}
n:
	c = *(*int32)(unsafe.Add(b, uint32(l)))
	if c == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(b, _consts[61]))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if T != 0 {
		goto p
	}
	z = y
q:
	if z == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	W = Fn1284(m, 8581092, 1)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	ai = *(*int32)(unsafe.Add(b, _consts[61]))
	if ai == 0 {
		goto s
	}
	if d != v {
		goto e
	}
	m.StepsLeft = a - 1
	al = Fn1284(m, 8593619, 1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	l = l + 4
	d = d + 1
	goto k
g:
	m.StepsLeft = a - 1
	P = Fn1284(m, 8542837, 4)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return
i:
	u = l0
	goto j
l:
	if w == 0 {
		goto t
	}
f:
	K = 16
	m.G0 = g + K
	m.G0 = k + K
	m.StepsLeft = a
	return
m:
	if d != 0 {
		goto u
	}
	x = 8496430
v:
	*(*int32)(unsafe.Add(b, uint32(g))) = x
	m.StepsLeft = a - 1
	Fn1355(m, 8557958, g)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
u:
	x = 8397220
	goto v
p:
	if c&3 == 0 {
		e = c
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if Y == 0 {
		goto w
	}
	h = c + 1
	if h&3 == 0 {
		e = h
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if Z == 0 {
		f = h
		goto d
	}
	i = c + 2
	if i&3 == 0 {
		e = i
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aa == 0 {
		f = i
		goto d
	}
	A = 3
	j = c + A
	if j&A == 0 {
		e = j
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ab == 0 {
		f = j
		goto d
	}
	n = c + 4
	if n&3 != 0 {
		f = n
		goto d
	}
	e = n
c:
	B = e - 5
	C = e - 4
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 4
	E = B + D
	o = C + D
	F = *(*int32)(unsafe.Add(b, uint32(o)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = o
		goto x
	}
	H = E
	p = o
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 1
	J = H + I
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ac != 0 {
		H = J
		p = p + I
		goto y
	}
	f = J
d:
	q = f - c
z:
	if y == 0 {
		goto A
	}
	m.StepsLeft = a - 1
	ae = Fn1284(m, c, q)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if v <= d {
		goto b
	}
	m.StepsLeft = a - 1
	ag = Fn1284(m, 8580457, 4)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
o:
	S = *(*int32)(unsafe.Add(b, _consts[61]))
	z = S
	goto q
r:
	m.StepsLeft = a - 1
	U = Fn1284(m, 8542934, 15)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
w:
	q = 0
	goto z
A:
	m.StepsLeft = a - 1
	Fn1368(m, c, q)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = a - 1
	aj = Fn1284(m, 8543277, 6)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
t:
	m.StepsLeft = a - 1
	an = Fn1284(m, 8584853, 6)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1371(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, C, ai, t, D, E, F, aj, G, H, I, J, ak, K, d int32
	var i, al, n, am, o, an, p, ao, u, e, L, N, O, P, v, Q int32
	var R, S, w, T, U, ap, j, V, W, aq, ar, c, as, q, at, r int32
	var au, X, s, av, x, f, Y, Z, aa, ab, y, ac, ad, ae, z, af int32
	var ag, aw, k, g, l, ax, ah, ay, h, az, aA, aB, aC int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(A) {
		goto h
	}
	if A == 0 {
		goto f
	}
	t = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto i
	}
	E = 1
	if D == E {
		goto f
	}
	m.StepsLeft = b - 1
	F = Fn678(m, t, 1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if F != 0 {
		d = F
		goto g
	}
	G = 9
	H = 5
	I = t
	J = E
j:
	m.StepsLeft = b - 1
	Fn661(m, G, J, 0, H, I)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	h = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aB = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aB
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(aC)
	m.StepsLeft = b
	return
g:
	i = d + 16
	if i&3 == 0 {
		e = i
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if al == 0 {
		goto k
	}
	n = d + 17
	if n&3 == 0 {
		e = n
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if am == 0 {
		j = n
		goto c
	}
	o = d + 18
	if o&3 == 0 {
		e = o
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if an == 0 {
		j = o
		goto c
	}
	p = d + 19
	if p&3 == 0 {
		e = p
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ao == 0 {
		j = p
		goto c
	}
	u = d + 20
	if u&3 != 0 {
		j = u
		goto c
	}
	e = u
b:
	L = e - 5
	N = e - 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 4
	P = L + O
	v = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = v
		goto l
	}
	S = P
	w = v
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	U = S + T
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ap != 0 {
		S = U
		w = w + T
		goto m
	}
	j = U
c:
	V = j - i
n:
	m.StepsLeft = b - 1
	W = Fn4401(m, 11202132, i, V)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if W != 0 {
		goto o
	}
	c = 0
p:
	if c == 0 {
		goto q
	}
	if c&3 == 0 {
		f = c
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as == 0 {
		goto r
	}
	q = c + 1
	if q&3 == 0 {
		f = q
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if at == 0 {
		k = q
		goto e
	}
	r = c + 2
	if r&3 == 0 {
		f = r
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if au == 0 {
		k = r
		goto e
	}
	X = 3
	s = c + X
	if s&X == 0 {
		f = s
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if av == 0 {
		k = s
		goto e
	}
	x = c + 4
	if x&3 != 0 {
		k = x
		goto e
	}
	f = x
d:
	Y = f - 5
	Z = f - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 4
	ab = Y + aa
	y = Z + aa
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = y
		goto s
	}
	ae = ab
	z = y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = ae + af
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aw != 0 {
		ae = ag
		z = z + af
		goto t
	}
	k = ag
e:
	g = k - c
u:
	m.StepsLeft = b - 1
	l = Fn4873(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	ah = l + 16
	if g != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(g+ah))) = uint8(ay)
	m.StepsLeft = b
	return
i:
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K == 0 {
		goto f
	}
	d = K
	goto g
h:
	B = 1
	C = 0
	m.StepsLeft = b - 1
	Fn660(m, C, B)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		G = B
		H = C
		I = 0
		J = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
k:
	V = 0
	goto n
o:
	ar = *(*int32)(unsafe.Add(a, uint32(W)+48))
	c = ar
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
r:
	g = 0
	goto u
v:
	base.MemoryCopy(m, ah, c, g)
	goto w
}
func Fn1392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, an, c, D, ao, j, ap, k, aq, E, l, ar, t, d, F, G int32
	var H, I, u, J, K, L, v, N, O, as, f, w, at, P, au, x int32
	var Q, av, aw, R, n, ax, y, S, T, ay, az, z, U, g, aA, aB int32
	var aC, V, aD, aE, aF, aG, aH, aI, o, aJ, p, aK, W, q, aL, A int32
	var e, X, Y, Z, aa, B, ab, ac, ad, C, ae, af, aM, h, ag, aN int32
	var aO, aP, aQ, ah, ai, aj, r, aR, aS, aT, aU, aV, aW, ak, al, aX int32
	var am, s int32
	_ = aD
	i = 0
	an = m.G0
	c = an - 4112
	m.G0 = c
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if D == i {
		s = i
		goto g
	}
	if l0&3 == 0 {
		d = l0
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ao == 0 {
		goto i
	}
	j = l0 + 1
	if j&3 == 0 {
		d = j
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ap == 0 {
		f = j
		goto d
	}
	k = l0 + 2
	if k&3 == 0 {
		d = k
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if aq == 0 {
		f = k
		goto d
	}
	E = 3
	l = l0 + E
	if l&E == 0 {
		d = l
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ar == 0 {
		f = l
		goto d
	}
	t = l0 + 4
	if t&3 != 0 {
		f = t
		goto d
	}
	d = t
c:
	F = d - 5
	G = d - 4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 4
	I = F + H
	u = G + H
	J = *(*int32)(unsafe.Add(b, uint32(u)))
	K = -2139062144
	if (16843008-J|J)&K == K {
		F = I
		G = u
		goto j
	}
	L = I
	v = u
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 1
	O = L + N
	as = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if as != 0 {
		L = O
		v = v + N
		goto k
	}
	f = O
d:
	w = f - l0
l:
	if D == 47 {
		goto m
	}
	if l2 != 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(b, _consts[64]))
	x = *(*int32)(unsafe.Add(b, _consts[65]))
	if c == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	av = Fn6393(m, x)
	b = m.M
	a = m.StepsLeft
	if 4096 < uint32(av+1) {
		goto p
	}
	m.StepsLeft = a - 1
	aw = Fn6387(m, c, x)
	b = m.M
	a = m.StepsLeft
	R = aw
q:
	n = R
h:
	if n|base.B2i32(l0 == au) == 0 {
		goto r
	}
	if n != 0 {
		goto b
	}
	aF = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aF)
b:
	m.StepsLeft = a - 1
	aG = Fn4881(m, c)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[66]))) = aG
	if c&3 == 0 {
		e = c
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aI == 0 {
		goto s
	}
	o = c + 1
	if o&3 == 0 {
		e = o
		goto e
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aJ == 0 {
		h = o
		goto f
	}
	p = c + 2
	if p&3 == 0 {
		e = p
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aK == 0 {
		h = p
		goto f
	}
	W = 3
	q = c + W
	if q&W == 0 {
		e = q
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aL == 0 {
		h = q
		goto f
	}
	A = c + 4
	if A&3 != 0 {
		h = A
		goto f
	}
	e = A
e:
	X = e - 5
	Y = e - 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = 4
	aa = X + Z
	B = Y + Z
	ab = *(*int32)(unsafe.Add(b, uint32(B)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = B
		goto t
	}
	ad = aa
	C = B
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 1
	af = ad + ae
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aM != 0 {
		ad = af
		C = C + ae
		goto u
	}
	h = af
f:
	ag = h - c
v:
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[67]))) = ag
	m.StepsLeft = a - 1
	aN = Fn1380(m, c+4104, l0, l4)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto w
	}
	if l1 != 0 {
		goto x
	}
	aS = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[66])))
	aT = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[67])))
	m.StepsLeft = a - 1
	aU = Fn4882(m, aS, aT)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[66])))
	ak = aW
	al = aU
y:
	m.StepsLeft = a - 1
	Fn4827(m, ak)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	am = al
z:
	s = am
g:
	m.G0 = c + 4112
	m.StepsLeft = a
	return s
i:
	w = 0
	goto l
m:
	at = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(at)
	goto b
n:
	if 4095 < uint32(l3) {
		s = i
		goto g
	}
	P = l3 + 1
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, c, l2, P)
	goto b
o:
	m.StepsLeft = a - 1
	Q = Fn6389(m, x)
	b = m.M
	a = m.StepsLeft
	if Q != 0 {
		R = Q
		goto q
	}
	*(*int32)(unsafe.Add(b, _consts[31])) = 48
	n = 0
	goto h
p:
	*(*int32)(unsafe.Add(b, _consts[31])) = 68
	n = 0
	goto h
r:
	ax = m.G0
	y = ax - 16
	m.G0 = y
	m.StepsLeft = a - 1
	S = Fn6245(m, l0, y+12, 28076588, 28076592, 1)
	b = m.M
	a = m.StepsLeft
	T = -1
	if S == T {
		goto A
	}
	ay = *(*int32)(unsafe.Add(b, _consts[68]))
	m.StepsLeft = a - 1
	az = Fn6241(m, S, ay, 67108864)
	b = m.M
	a = m.StepsLeft
	z = az
B:
	m.G0 = y + 16
	if z != -1 {
		goto C
	}
	aE = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aE)
	goto b
A:
	*(*int32)(unsafe.Add(b, _consts[31])) = 44
	z = T
	goto B
C:
	U = 4095
	if uint32(U) <= uint32(w) {
		goto D
	}
	g = w
E:
	if l1 != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	aB = Fn4882(m, l0, g)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	V = aB
G:
	m.StepsLeft = a - 1
	aD = Fn6233(m, z)
	b = m.M
	a = m.StepsLeft
	am = V
	goto z
D:
	g = U
	goto E
F:
	if g != 0 {
		goto H
	}
I:
	aA = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+g))) = uint8(aA)
	V = l1
	goto G
H:
	base.MemoryCopy(m, l1, l0, g)
	goto I
a:
	m.StepsLeft = a
	return 0
s:
	ag = 0
	goto v
w:
	aP = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[66])))
	m.StepsLeft = a - 1
	Fn4827(m, aP)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	s = i
	goto g
x:
	ah = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[66])))
	ai = 4095
	aj = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[67])))
	if uint32(ai) <= uint32(aj) {
		goto J
	}
	r = aj
K:
	if r != 0 {
		goto L
	}
M:
	aR = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+r))) = uint8(aR)
	ak = ah
	al = l1
	goto y
J:
	r = ai
	goto K
L:
	base.MemoryCopy(m, l1, ah, r)
	goto M
}
func Fn1412(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, p, i, j, q, r, f, e, g, s, c, t, u, v, w int32
	var x, y, z, A, k, B, C, D, E, F, G, H, I, J, K, L int32
	var l, N, O, P, Q, R, S, T, U, V, W, X, h, n, Y int32
	_, _, _, _, _, _, _, _, _, _ = x, z, C, E, H, K, O, Q, T, W
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 != 0 {
		goto d
	}
	i = 0
e:
	j = *(*int32)(unsafe.Add(b, _consts[69]))
	q = *(*int32)(unsafe.Add(b, uint32(j)+20))
	r = *(*int32)(unsafe.Add(b, uint32(j)+16))
	f = r
	e = 1
	g = q * 24
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto g
	}
	if e == 0 {
		goto h
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
d:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	i = p
	goto e
g:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f+8))))
	if s == 0 {
		h = e
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	t = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if t != i {
		h = e
		goto c
	}
	if e != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(b, _consts[61]))
	if w == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	N = *(*int32)(unsafe.Add(b, uint32(l)+12))
	m.StepsLeft = a - 1
	O = Fn1284(m, l+16, N)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn1284(m, 8580457, 4)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1413(m, c, 2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn1284(m, 8580457, 4)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1413(m, c, 1)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn1284(m, 8593619, 1)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	h = 0
c:
	n = 24
	f = f + n
	e = h
	g = g - n
	goto f
i:
	m.StepsLeft = a - 1
	Fn1356(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 8479070
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 8479083
	*(*int32)(unsafe.Add(b, uint32(d))) = 8476301
	m.StepsLeft = a - 1
	Fn1357(m, 3, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto j
	}
a:
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	x = Fn1284(m, 8542837, 4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn1284(m, 8558088, 14)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	B = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	C = Fn1284(m, k+16, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn1284(m, 8557938, 19)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1413(m, c, 2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn1284(m, 8557938, 19)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1413(m, c, 1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn1284(m, 8584848, 11)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto l
h:
	m.StepsLeft = a - 1
	Fn1358(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1529(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4873(m, d&-8+24)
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
	D = *(*int32)(unsafe.Add(b, _consts[70]))
	k = D
	goto b
o:
	m.StepsLeft = a
	return 0
p:
	base.MemoryCopy(m, y, c, d)
	goto q
}
func Fn1564(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, bh, au, bi, Y, bj, bk, av, aw, bl, h, Z, bm, bn, ax, ay int32
	var bo, az, aA, aB, aC, aD, aE, bp, B, aF, v, f, d, c, o, C int32
	var bq, D, aa, E, br, F, ab, G, bs, aG, H, ac, I, bt, aH, i int32
	var j, w, aI, bu, J, ad, bv, aJ, aK, aL, aM, ae, aN, af, p, q int32
	var K, aO, bw, aP, aQ, aR, ag, aS, aT, aU, aV, bx, e, r, g, L int32
	var by, aW, N, ah, O, bz, aX, P, ai, Q, bA, aj, R, ak, S, bB int32
	var aY, aZ, k, l, x, a0, bC, T, al, bD, a1, a2, a3, a4, am, a5 int32
	var an, s, t, U, a6, bE, a7, a8, u, bF, ao, ap, aq, a9, ba, bb int32
	var ar, bc, as, bG, y, V, W, at, bH, bd, be, n, z, bI, bJ, bK int32
	var bL, bf, A, bg int32
	X = 0
	bh = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if bh != 2 {
		goto n
	}
	Y = l0 + 48
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bj == 6 {
		goto o
	}
	av = 1
	m.StepsLeft = a - 1
	aw = Fn678(m, Y, av)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto f
	}
	if aw == 0 {
		az = Y
		aA = av
		goto p
	}
	h = aw
q:
	Z = l0 - -64
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bm == 6 {
		goto r
	}
	ax = 2
	m.StepsLeft = a - 1
	ay = Fn678(m, Z, ax)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto f
	}
	if ay != 0 {
		B = ay
		goto i
	}
	az = Z
	aA = ax
p:
	aB = az
	aC = 4
	aD = aA
	aE = 9
s:
	m.StepsLeft = a - 1
	Fn661(m, aE, aD, 0, aC, aB)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto f
	}
	m.StepsLeft = a
	return
i:
	aF = 16
	v = B + aF
	f = h + aF
	d = *(*int32)(unsafe.Add(b, uint32(h)+12))
	c = *(*int32)(unsafe.Add(b, uint32(B)+12))
	switch c {
	case 0:
		A = f
		goto a
	case 1:
		goto t
	default:
	}
	if uint32(d) < uint32(c) {
		goto g
	}
	ag = f + d
	if base.B2i32(1023 < uint32(d))&base.B2i32(9 <= uint32(c)) == 0 {
		goto u
	}
	bG = m.G0
	y = bG - 1024
	m.G0 = y
	if uint32(ag-f) <= uint32(c-1) {
		goto h
	}
	V = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if V == 1024 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(V+y))) = c + 1
	V = V + 4
	goto v
n:
	au = 2
	m.StepsLeft = a - 1
	Fn660(m, au, au)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi == 0 {
		aB = X
		aC = X
		aD = X
		aE = 1
		goto s
	}
f:
	m.StepsLeft = a
	return
o:
	bk = *(*int32)(unsafe.Add(b, uint32(Y)))
	h = bk
	goto q
r:
	bn = *(*int32)(unsafe.Add(b, uint32(Z)))
	B = bn
	goto i
a:
	if A != 0 {
		goto x
	}
	bg = 2
y:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = bg
	m.StepsLeft = a
	return
t:
	o = int32(*(*int8)(unsafe.Add(b, uint32(v))))
	C = 0
	if base.B2i32(f&3 == C)|base.B2i32(d == C) == C {
		goto z
	}
	i = f
	j = d
	w = base.B2i32(d != C)
d:
	if w == 0 {
		goto j
	}
	aI = o & 255
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(aI == bu)|base.B2i32(uint32(j) < 4) == 0 {
		goto A
	}
	aN = i
	af = j
B:
	if af == 0 {
		goto j
	}
	p = aN
	q = af
b:
	K = p
	aO = q
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if o&255 == bw {
		goto D
	}
	aP = 1
	aQ = aO - aP
	if aQ != 0 {
		K = K + aP
		aO = aQ
		goto C
	}
j:
	aR = 0
E:
	A = aR
	goto a
z:
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if bq == o&255 {
		goto F
	}
	D = d - 1
	aa = 0
	E = h + 17
	if base.B2i32(E&3 == aa)|base.B2i32(D == aa) != 0 {
		i = E
		j = D
		w = base.B2i32(D != aa)
		goto d
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if br == o&255 {
		p = E
		q = D
		goto b
	}
	F = d - 2
	ab = 0
	G = h + 18
	if base.B2i32(G&3 == ab)|base.B2i32(F == ab) != 0 {
		i = G
		j = F
		w = base.B2i32(F != ab)
		goto d
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bs == o&255 {
		p = G
		q = F
		goto b
	}
	aG = 3
	H = d - aG
	ac = 0
	I = h + 19
	if base.B2i32(I&aG == ac)|base.B2i32(H == ac) != 0 {
		i = I
		j = H
		w = base.B2i32(H != ac)
		goto d
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bt == o&255 {
		p = I
		q = H
		goto b
	}
	aH = d - 4
	i = h + 20
	j = aH
	w = base.B2i32(aH != 0)
	goto d
F:
	p = f
	q = d
	goto b
A:
	J = i
	ad = j
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = *(*int32)(unsafe.Add(b, uint32(J)))
	aJ = bv ^ aI*16843009
	aK = -2139062144
	if (16843008-aJ|aJ)&aK != aK {
		p = J
		q = ad
		goto b
	}
	aL = 4
	aM = J + aL
	ae = ad - aL
	if 3 < uint32(ae) {
		J = aM
		ad = ae
		goto G
	}
	aN = aM
	af = ae
	goto B
D:
	aR = K
	goto E
g:
	A = 0
	goto a
u:
	aS = c - 2
	aT = ag - c
	aU = 1
	aV = c - aU
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(v+aV))))
	e = f
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aT) < uint32(e) {
		goto g
	}
	r = int32(*(*int8)(unsafe.Add(b, uint32(v))))
	g = aT + aU - e
	L = 0
	if base.B2i32(e&3 == L)|base.B2i32(g == L) == L {
		goto I
	}
	k = e
	l = g
	x = base.B2i32(g != L)
e:
	if x == 0 {
		goto k
	}
	a0 = r & 255
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(a0 == bC)|base.B2i32(uint32(l) < 4) == 0 {
		goto J
	}
	a5 = k
	an = l
K:
	if an == 0 {
		goto k
	}
	s = a5
	t = an
c:
	U = s
	a6 = t
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if r&255 == bE {
		goto M
	}
	a7 = 1
	a8 = a6 - a7
	if a8 != 0 {
		U = U + a7
		a6 = a8
		goto L
	}
k:
	u = 0
N:
	if u == 0 {
		goto g
	}
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(u+aV))))
	if bF == bx {
		goto O
	}
P:
	e = u + 1
	goto H
I:
	by = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if by == r&255 {
		goto Q
	}
	aW = 1
	N = g - aW
	ah = 0
	O = e + aW
	if base.B2i32(O&3 == ah)|base.B2i32(N == ah) != 0 {
		k = O
		l = N
		x = base.B2i32(N != ah)
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bz == r&255 {
		s = O
		t = N
		goto c
	}
	aX = 2
	P = g - aX
	ai = 0
	Q = e + aX
	if base.B2i32(Q&3 == ai)|base.B2i32(P == ai) != 0 {
		k = Q
		l = P
		x = base.B2i32(P != ai)
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bA == r&255 {
		s = Q
		t = P
		goto c
	}
	aj = 3
	R = g - aj
	ak = 0
	S = e + aj
	if base.B2i32(S&aj == ak)|base.B2i32(R == ak) != 0 {
		k = S
		l = R
		x = base.B2i32(R != ak)
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bB == r&255 {
		s = S
		t = R
		goto c
	}
	aY = 4
	aZ = g - aY
	k = e + aY
	l = aZ
	x = base.B2i32(aZ != 0)
	goto e
Q:
	s = e
	t = g
	goto c
J:
	T = k
	al = l
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = *(*int32)(unsafe.Add(b, uint32(T)))
	a1 = bD ^ a0*16843009
	a2 = -2139062144
	if (16843008-a1|a1)&a2 != a2 {
		s = T
		t = al
		goto c
	}
	a3 = 4
	a4 = T + a3
	am = al - a3
	if 3 < uint32(am) {
		T = a4
		al = am
		goto R
	}
	a5 = a4
	an = am
	goto K
M:
	u = U
	goto N
O:
	ao = 0
	if aS == ao {
		as = ao
		goto l
	}
	ap = B + 17
	aq = u + 1
	a9 = aS
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if ba == bb {
		goto T
	}
	as = ba - bb
l:
	if as == 0 {
		A = u
		goto a
	}
	goto P
T:
	ar = 1
	bc = a9 - ar
	if bc != 0 {
		ap = ap + ar
		aq = aq + ar
		a9 = bc
		goto S
	}
	as = ao
	goto l
U:
	A = bf
	goto a
m:
	m.G0 = y + 1024
	goto U
h:
	bf = 0
	goto m
w:
	W = c
	at = v
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W != 0 {
		goto W
	}
	be = ag - c
	n = f
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(be) < uint32(n) {
		goto h
	}
	z = 0
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == z {
		bf = n
		goto m
	}
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(v+z))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(n+z))))
	if bI == bJ {
		z = z + 1
		goto Y
	}
	if n == be {
		goto h
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(n+c))))
	bL = *(*int32)(unsafe.Add(b, uint32(y+bK<<2)))
	n = n + bL
	goto X
W:
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	*(*int32)(unsafe.Add(b, uint32(y+bH<<2))) = W
	bd = 1
	W = W - bd
	at = at + bd
	goto V
x:
	bg = 3
	goto y
}
func Fn1567(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, b, d, J, j, K, L, N, v, O, e, w, P, Q, f, g int32
	var h, R, k, S, T, U, x, V, y, W, X, l, i, n, Y, z int32
	var o, p, q, A, B, C, r, D, s, E, F, t, G, H, Z, u int32
	var aa int32
	I = m.G0
	b = I - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J == 6 {
		f = l1
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	if j&65280 != 0 {
		goto f
	}
	v = j
g:
	if v&255 == 6 {
		goto h
	}
	e = b + 16
	m.StepsLeft = c - 1
	w = Fn691(m, e, 1)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if w != 0 {
		f = e
		g = w
		goto b
	}
	m.StepsLeft = c - 1
	Fn666(m, 1, 4, e)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	G = e
	H = l2
i:
	m.StepsLeft = c - 1
	Fn4547(m, G)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = H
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if R == 6 {
		l = l2
		i = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if k&65280 != 0 {
		goto l
	}
	x = k
m:
	if x&255 == 6 {
		goto n
	}
	m.StepsLeft = c - 1
	y = Fn691(m, b, 2)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if y != 0 {
		l = b
		i = y
		goto c
	}
	m.StepsLeft = c - 1
	Fn666(m, 2, 4, b)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = b
o:
	if f != b+16 {
		u = t
		goto j
	}
	G = f
	H = t
	goto i
f:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	v = N
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = b + 16
	g = O
	goto b
a:
	m.StepsLeft = c
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(n) <= uint32(Y) {
		goto p
	}
	F = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	t = l
	goto o
l:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = T + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	x = U
	goto m
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	l = b
	i = V
	goto c
p:
	z = 16
	o = 0
	if n == o {
		s = o
		goto e
	}
	p = g + z
	q = i + z
	A = n
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if B == C {
		goto s
	}
	s = B - C
e:
	if s != 0 {
		goto t
	}
	E = 3
u:
	F = E
	goto q
s:
	r = 1
	D = A - r
	if D != 0 {
		p = p + r
		q = q + r
		A = D
		goto r
	}
	s = o
	goto e
t:
	E = 2
	goto u
k:
	m.StepsLeft = c - 1
	Fn4547(m, u)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1569(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	w = Fn691(m, e, 1)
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
	Fn666(m, 1, 4, e)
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
	Fn4547(m, H)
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
	y = Fn691(m, b, 2)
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
	Fn666(m, 2, 4, b)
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
	Fn4547(m, u)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1605(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn678(m, i, o)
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
	Fn661(m, r, q, 0, t, s)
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
	c = Fn4873(m, g&-8+24)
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
	Fn660(m, l, l)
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
func Fn1630(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, A, l, B, n, g, C, D, o, p, E, q, r, s, t, F int32
	var d, h, G, e, H, u, I, f, v, w, c, x, y, i, J, j int32
	var K, z int32
	k = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != k {
		goto d
	}
	g = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto e
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn678(m, g, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto b
	}
	q = o
	r = 9
	s = g
	t = 4
f:
	m.StepsLeft = b - 1
	Fn661(m, r, q, 0, t, s)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn4873(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	u = 16
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = u
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = f + e
	w = d + f
	if uint32(w) < uint32(d+I+u) {
		goto i
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(J)
	j = e
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if K&64 != 0 {
		goto k
	}
	z = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	m.StepsLeft = b
	return
d:
	l = 1
	m.StepsLeft = b - 1
	Fn660(m, l, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		n = 0
		q = n
		r = k
		s = 0
		t = n
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	d = D
	goto b
g:
	G = *(*int32)(unsafe.Add(a, _consts[70]))
	j = G
	goto j
i:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if uint32((c-97)&255) <= 25 {
		goto m
	}
	if 25 < uint32((c-65)&255) {
		i = c
		goto c
	}
	if uint32(c&255) < 78 {
		goto n
	}
	y = -78
o:
	i = c + y + 65
c:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(i)
	f = f + 1
	goto h
m:
	if uint32(c&255) < 110 {
		goto p
	}
	x = -110
q:
	i = c + x + 97
	goto c
p:
	x = -84
	goto q
n:
	y = -52
	goto o
k:
	z = 6
	goto l
}
func Fn1645(m *base.Module, l0 int32, l1 int32) {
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
	E = Fn685(m, e, c+28, k)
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
	H = Fn685(m, f, c+24, n)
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
	L = *(*int32)(unsafe.Add(a, _consts[71]))
	if p != L {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[72]))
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
	T = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn661(m, w, v, x, x, u)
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
	Fn660(m, i, i)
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
	Fn668(m, 2, 8569468, 0)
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
func Fn1662(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, G, aa, ab, ac, cb int64
	var cc, d, c, cd, e, ce, p, cf, cg, ad, ae, a8, ch, af, H, a9 int32
	var q, ag, ba, bb, i, ah, ai, bc, ci, aj, I, bd, r, ak, be, bf int32
	var bg, al, am, bh, cj, an, J, bi, s, ao, bj, bk, j, ap, aq, bl int32
	var ck, ar, K, bm, t, as, bn, bo, at, au, bp, cl, av, L, bq, u int32
	var aw, br, bs, cm, v, cn, co, ax, ay, bt, cp, az, N, bu, w, aA int32
	var bv, bw, O, cq, P, cr, x, bx, by, bz, bA, aB, cs, Q, ct, R int32
	var cu, bB, S, cv, aC, k, bC, bD, bE, bF, aD, bG, bH, bI, aE, bJ int32
	var bK, cw, y, l, aF, bL, bM, cx, aG, T, bN, z, aH, bO, bP, cy int32
	var cz, f, aI, aJ, bQ, cA, aK, U, bR, A, aL, bS, bT, n, cB, B int32
	var cC, cD, g, aM, aN, bU, cE, aO, V, bV, C, aP, bW, bX, cF, h int32
	var aQ, aR, aS, bY, cG, aT, W, bZ, D, aU, b0, b1, b2, o, cH, E int32
	var aV, X, b3, b4, b5, b6, b7, b8, b9, F, Y, Z, cI, cJ, cK, cL int32
	var cM, cN, ca, cO, aW, aX int32
	_, _, _ = cf, cn, cC
	aY = 0
	cc = m.G0
	d = cc - 192
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+188)) = l0
	c = d + 96
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 3285377520
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(b, uint32(c))) = -1167088121787636991
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	e = d + 80
	ce = m.G0
	p = ce - 16
	m.G0 = p
	if e != 0 {
		goto p
	}
q:
	m.G0 = p + 16
	ad = 16
	ae = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a8 = ae + 128
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = a8
	ch = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = ch + base.B2i32(uint32(a8) < uint32(ae)) + 0
	af = int32(uint32(ae)>>3) & 63
	H = 64 - af
	if uint32(ad) < uint32(H) {
		goto r
	}
	a9 = d + 124
	if H != 0 {
		goto s
	}
t:
	m.StepsLeft = a - 1
	Fn1494(m, c, a9)
	b = m.M
	a = m.StepsLeft
	q = H
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ad) <= uint32(q+63) {
		goto v
	}
	m.StepsLeft = a - 1
	Fn1494(m, c, e+q)
	b = m.M
	a = m.StepsLeft
	q = q - -64
	goto u
p:
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = 0
	m.StepsLeft = a - 1
	cf = Fn6234(m, 0, 1000, p+8)
	b = m.M
	a = m.StepsLeft
	aZ = *(*int64)(unsafe.Add(b, uint32(p)+8))
	a0 = 1000000000
	a1 = base.I64_div_u_s(aZ, a0)
	*(*int64)(unsafe.Add(b, uint32(e))) = a1
	cg = base.I32_div_u_s(base.I32_wrap_i64(aZ-a1*a0), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = base.I64_extend_i32_u(cg)
	goto q
w:
	if cd == 0 {
		goto x
	}
	h = d + 96
	aQ = l0 + 1
	aR = 20
	aS = *(*int32)(unsafe.Add(b, uint32(h)+20))
	bY = aS + 160
	*(*int32)(unsafe.Add(b, uint32(h)+20)) = bY
	cG = *(*int32)(unsafe.Add(b, uint32(h)+24))
	*(*int32)(unsafe.Add(b, uint32(h)+24)) = cG + base.B2i32(uint32(bY) < uint32(aS)) + 0
	aT = int32(uint32(aS)>>3) & 63
	W = 64 - aT
	if uint32(aR) < uint32(W) {
		goto y
	}
	bZ = d + 124
	if W != 0 {
		goto z
	}
A:
	m.StepsLeft = a - 1
	Fn1494(m, h, bZ)
	b = m.M
	a = m.StepsLeft
	D = W
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aR) <= uint32(D+63) {
		goto C
	}
	m.StepsLeft = a - 1
	Fn1494(m, h, aQ+D)
	b = m.M
	a = m.StepsLeft
	D = D - -64
	goto B
c:
	bb = ad - ag
	if bb != 0 {
		goto D
	}
E:
	goto w
r:
	ag = 0
	ba = af
	goto c
s:
	base.MemoryCopy(m, af+a9, e, H)
	goto t
v:
	ag = q
	ba = 0
	goto c
D:
	base.MemoryCopy(m, c+ba+28, e+ag, bb)
	goto E
d:
	o = d + 96
	cH = m.G0
	E = cH - 16
	m.G0 = E
	aV = *(*int32)(unsafe.Add(b, uint32(o)+20))
	X = 16711935
	b3 = 8
	b4 = 24
	*(*int32)(unsafe.Add(b, uint32(E)+12)) = base.I32_rotr(aV&X, b3) | base.I32_rotr(aV, b4)&X
	b5 = *(*int32)(unsafe.Add(b, uint32(o)+24))
	*(*int32)(unsafe.Add(b, uint32(E)+8)) = base.I32_rotr(b5&X, b3) | base.I32_rotr(b5, b4)&X
	b6 = 56
	b7 = int32(uint32(aV)>>3) & 63
	if uint32(b7) < uint32(b6) {
		goto F
	}
	b8 = 120
G:
	m.StepsLeft = a - 1
	Fn1491(m, o, 9216784, b8-b7)
	b = m.M
	a = m.StepsLeft
	b9 = 8
	m.StepsLeft = a - 1
	Fn1491(m, o, E+b9, b9)
	b = m.M
	a = m.StepsLeft
	F = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F != 20 {
		goto I
	}
	m.StepsLeft = a - 1
	Fn6378(m, o, 92)
	b = m.M
	a = m.StepsLeft
	m.G0 = E + 16
	cN = *(*int32)(unsafe.Add(b, uint32(d)+188))
	ca = 1
	*(*uint8)(unsafe.Add(b, uint32(cN))) = uint8(ca)
	cO = *(*int32)(unsafe.Add(b, uint32(d)+188))
	aX = cO + ca
	aa = aY
	ac = aY
	aW = aX
	G = aa
	ab = ac
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == 64 {
		goto K
	}
	cb = int64(*(*uint8)(unsafe.Add(b, uint32(aW))))
	aX = aW + 1
	aa = G + 8
	ac = cb<<(uint(G)%64) | ab
	aW = aX
	G = aa
	ab = ac
	goto J
x:
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = 1
	i = d + 72
	ah = 4
	ai = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bc = ai + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bc
	ci = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = ci + base.B2i32(uint32(bc) < uint32(ai)) + 0
	aj = int32(uint32(ai)>>3) & 63
	I = 64 - aj
	if uint32(ah) < uint32(I) {
		goto L
	}
	bd = d + 124
	if I != 0 {
		goto M
	}
N:
	m.StepsLeft = a - 1
	Fn1494(m, c, bd)
	b = m.M
	a = m.StepsLeft
	r = I
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ah) <= uint32(r+63) {
		goto P
	}
	m.StepsLeft = a - 1
	Fn1494(m, c, i+r)
	b = m.M
	a = m.StepsLeft
	r = r - -64
	goto O
Q:
	bg = 0
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = bg
	al = 4
	am = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bh = am + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bh
	cj = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = cj + base.B2i32(uint32(bh) < uint32(am)) + bg
	an = int32(uint32(am)>>3) & 63
	J = 64 - an
	if uint32(al) < uint32(J) {
		goto R
	}
	bi = d + 124
	if J != 0 {
		goto S
	}
T:
	m.StepsLeft = a - 1
	Fn1494(m, c, bi)
	b = m.M
	a = m.StepsLeft
	s = J
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(al) <= uint32(s+63) {
		goto V
	}
	m.StepsLeft = a - 1
	Fn1494(m, c, i+s)
	b = m.M
	a = m.StepsLeft
	s = s - -64
	goto U
e:
	bf = ah - ak
	if bf != 0 {
		goto W
	}
X:
	goto Q
L:
	ak = 0
	be = aj
	goto e
M:
	base.MemoryCopy(m, aj+bd, i, I)
	goto N
P:
	ak = r
	be = 0
	goto e
W:
	base.MemoryCopy(m, c+be+28, i+ak, bf)
	goto X
Y:
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = d + 188
	j = d + 76
	ap = 4
	aq = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bl = aq + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bl
	ck = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = ck + base.B2i32(uint32(bl) < uint32(aq)) + 0
	ar = int32(uint32(aq)>>3) & 63
	K = 64 - ar
	if uint32(ap) < uint32(K) {
		goto Z
	}
	bm = d + 124
	if K != 0 {
		goto aa
	}
ab:
	m.StepsLeft = a - 1
	Fn1494(m, c, bm)
	b = m.M
	a = m.StepsLeft
	t = K
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ap) <= uint32(t+63) {
		goto ad
	}
	m.StepsLeft = a - 1
	Fn1494(m, c, j+t)
	b = m.M
	a = m.StepsLeft
	t = t - -64
	goto ac
f:
	bk = al - ao
	if bk != 0 {
		goto ae
	}
af:
	goto Y
R:
	ao = 0
	bj = an
	goto f
S:
	base.MemoryCopy(m, an+bi, i, J)
	goto T
V:
	ao = s
	bj = 0
	goto f
ae:
	base.MemoryCopy(m, c+bj+28, i+ao, bk)
	goto af
ag:
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = c
	at = 4
	au = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bp = au + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bp
	cl = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = cl + base.B2i32(uint32(bp) < uint32(au)) + 0
	av = int32(uint32(au)>>3) & 63
	L = 64 - av
	if uint32(at) < uint32(L) {
		goto ah
	}
	bq = d + 124
	if L != 0 {
		goto ai
	}
aj:
	m.StepsLeft = a - 1
	Fn1494(m, c, bq)
	b = m.M
	a = m.StepsLeft
	u = L
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(at) <= uint32(u+63) {
		goto al
	}
	m.StepsLeft = a - 1
	Fn1494(m, c, j+u)
	b = m.M
	a = m.StepsLeft
	u = u - -64
	goto ak
g:
	bo = ap - as
	if bo != 0 {
		goto am
	}
an:
	goto ag
Z:
	as = 0
	bn = ar
	goto g
aa:
	base.MemoryCopy(m, ar+bm, j, K)
	goto ab
ad:
	as = t
	bn = 0
	goto g
am:
	base.MemoryCopy(m, c+bn+28, j+as, bo)
	goto an
ao:
	cm = m.G0
	v = cm - 16
	m.G0 = v
	if e != 0 {
		goto ap
	}
aq:
	m.G0 = v + 16
	ax = 16
	ay = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bt = ay + 128
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bt
	cp = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = cp + base.B2i32(uint32(bt) < uint32(ay)) + 0
	az = int32(uint32(ay)>>3) & 63
	N = 64 - az
	if uint32(ax) < uint32(N) {
		goto ar
	}
	bu = d + 124
	if N != 0 {
		goto as
	}
at:
	m.StepsLeft = a - 1
	Fn1494(m, c, bu)
	b = m.M
	a = m.StepsLeft
	w = N
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ax) <= uint32(w+63) {
		goto av
	}
	m.StepsLeft = a - 1
	Fn1494(m, c, e+w)
	b = m.M
	a = m.StepsLeft
	w = w - -64
	goto au
h:
	bs = at - aw
	if bs != 0 {
		goto aw
	}
ax:
	goto ao
ah:
	aw = 0
	br = av
	goto h
ai:
	base.MemoryCopy(m, av+bq, j, L)
	goto aj
al:
	aw = u
	br = 0
	goto h
aw:
	base.MemoryCopy(m, c+br+28, j+aw, bs)
	goto ax
ap:
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = 0
	m.StepsLeft = a - 1
	cn = Fn6234(m, 0, 1000, v+8)
	b = m.M
	a = m.StepsLeft
	a2 = *(*int64)(unsafe.Add(b, uint32(v)+8))
	a3 = 1000000000
	a4 = base.I64_div_u_s(a2, a3)
	*(*int64)(unsafe.Add(b, uint32(e))) = a4
	co = base.I32_div_u_s(base.I32_wrap_i64(a2-a4*a3), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = base.I64_extend_i32_u(co)
	goto aq
ay:
	base.MemoryFill(m, d, int32(0), int32(65))
	O = 64
	cq = m.G0
	P = cq - 400
	m.G0 = P
	m.StepsLeft = a - 1
	cr = Fn6272(m, P+10)
	b = m.M
	a = m.StepsLeft
	if cr != 0 {
		aB = -1
		goto i
	}
	x = 0
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(x+(P+75)))))
	*(*uint8)(unsafe.Add(b, uint32(d+x))) = uint8(bx)
	if bx == 0 {
		bz = x
		goto aA
	}
	by = x + 1
	if O != by {
		x = by
		goto az
	}
	bz = O
aA:
	if bz != O {
		aB = 0
		goto i
	}
	bA = 0
	*(*uint8)(unsafe.Add(b, uint32(d+O-1))) = uint8(bA)
	aB = bA
i:
	m.G0 = P + 400
	if aB == 0 {
		goto aB
	}
aC:
	m.StepsLeft = a - 1
	cy = Fn1661(m, d, 16)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto aD
	}
	if cy == 0 {
		goto aE
	}
aF:
	n = d + 80
	cB = m.G0
	B = cB - 16
	m.G0 = B
	if n != 0 {
		goto aG
	}
aH:
	m.G0 = B + 16
	g = d + 96
	aM = 16
	aN = *(*int32)(unsafe.Add(b, uint32(g)+20))
	bU = aN + 128
	*(*int32)(unsafe.Add(b, uint32(g)+20)) = bU
	cE = *(*int32)(unsafe.Add(b, uint32(g)+24))
	*(*int32)(unsafe.Add(b, uint32(g)+24)) = cE + base.B2i32(uint32(bU) < uint32(aN)) + 0
	aO = int32(uint32(aN)>>3) & 63
	V = 64 - aO
	if uint32(aM) < uint32(V) {
		goto aI
	}
	bV = d + 124
	if V != 0 {
		goto aJ
	}
aK:
	m.StepsLeft = a - 1
	Fn1494(m, g, bV)
	b = m.M
	a = m.StepsLeft
	C = V
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aM) <= uint32(C+63) {
		goto aM
	}
	m.StepsLeft = a - 1
	Fn1494(m, g, n+C)
	b = m.M
	a = m.StepsLeft
	C = C - -64
	goto aL
j:
	bw = ax - aA
	if bw != 0 {
		goto aN
	}
aO:
	goto ay
ar:
	aA = 0
	bv = az
	goto j
as:
	base.MemoryCopy(m, az+bu, e, N)
	goto at
av:
	aA = w
	bv = 0
	goto j
aN:
	base.MemoryCopy(m, c+bv+28, e+aA, bw)
	goto aO
aB:
	if d&3 == 0 {
		k = d
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if cs == 0 {
		goto aP
	}
	Q = d + 1
	if Q&3 == 0 {
		k = Q
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if ct == 0 {
		y = Q
		goto b
	}
	R = d + 2
	if R&3 == 0 {
		k = R
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if cu == 0 {
		y = R
		goto b
	}
	bB = 3
	S = d + bB
	if S&bB == 0 {
		k = S
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if cv == 0 {
		y = S
		goto b
	}
	aC = d + 4
	if aC&3 != 0 {
		y = aC
		goto b
	}
	k = aC
a:
	bC = k - 5
	bD = k - 4
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = 4
	bF = bC + bE
	aD = bD + bE
	bG = *(*int32)(unsafe.Add(b, uint32(aD)))
	bH = -2139062144
	if (16843008-bG|bG)&bH == bH {
		bC = bF
		bD = aD
		goto aQ
	}
	bI = bF
	aE = aD
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bJ = 1
	bK = bI + bJ
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if cw != 0 {
		bI = bK
		aE = aE + bJ
		goto aR
	}
	y = bK
b:
	l = y - d
aS:
	aF = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bL = 3
	bM = aF + l<<(uint(bL)%32)
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bM
	cx = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = cx + base.B2i32(uint32(bM) < uint32(aF)) + int32(uint32(l)>>29)
	aG = int32(uint32(aF)>>(uint(bL)%32)) & 63
	T = 64 - aG
	if uint32(l) < uint32(T) {
		goto aT
	}
	bN = d + 124
	if T != 0 {
		goto aU
	}
aV:
	m.StepsLeft = a - 1
	Fn1494(m, c, bN)
	b = m.M
	a = m.StepsLeft
	z = T
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l) <= uint32(z+63) {
		goto aX
	}
	m.StepsLeft = a - 1
	Fn1494(m, c, d+z)
	b = m.M
	a = m.StepsLeft
	z = z - -64
	goto aW
aP:
	l = 0
	goto aS
k:
	bP = l - aH
	if bP != 0 {
		goto aY
	}
aZ:
	goto aC
aT:
	aH = 0
	bO = aG
	goto k
aU:
	base.MemoryCopy(m, aG+bN, d, T)
	goto aV
aX:
	aH = z
	bO = 0
	goto k
aY:
	base.MemoryCopy(m, c+bO+28, d+aH, bP)
	goto aZ
aD:
	m.StepsLeft = a
	return 0
aE:
	f = d + 96
	aI = 16
	aJ = *(*int32)(unsafe.Add(b, uint32(f)+20))
	bQ = aJ + 128
	*(*int32)(unsafe.Add(b, uint32(f)+20)) = bQ
	cA = *(*int32)(unsafe.Add(b, uint32(f)+24))
	*(*int32)(unsafe.Add(b, uint32(f)+24)) = cA + base.B2i32(uint32(bQ) < uint32(aJ)) + 0
	aK = int32(uint32(aJ)>>3) & 63
	U = 64 - aK
	if uint32(aI) < uint32(U) {
		goto a0
	}
	bR = d + 124
	if U != 0 {
		goto a1
	}
a2:
	m.StepsLeft = a - 1
	Fn1494(m, f, bR)
	b = m.M
	a = m.StepsLeft
	A = U
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aI) <= uint32(A+63) {
		goto a4
	}
	m.StepsLeft = a - 1
	Fn1494(m, f, d+A)
	b = m.M
	a = m.StepsLeft
	A = A - -64
	goto a3
l:
	bT = aI - aL
	if bT != 0 {
		goto a5
	}
a6:
	goto aF
a0:
	aL = 0
	bS = aK
	goto l
a1:
	base.MemoryCopy(m, aK+bR, d, U)
	goto a2
a4:
	aL = A
	bS = 0
	goto l
a5:
	base.MemoryCopy(m, f+bS+28, d+aL, bT)
	goto a6
aG:
	*(*int64)(unsafe.Add(b, uint32(B)+8)) = 0
	m.StepsLeft = a - 1
	cC = Fn6234(m, 0, 1000, B+8)
	b = m.M
	a = m.StepsLeft
	a5 = *(*int64)(unsafe.Add(b, uint32(B)+8))
	a6 = 1000000000
	a7 = base.I64_div_u_s(a5, a6)
	*(*int64)(unsafe.Add(b, uint32(n))) = a7
	cD = base.I32_div_u_s(base.I32_wrap_i64(a5-a7*a6), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = base.I64_extend_i32_u(cD)
	goto aH
a7:
	cF = *(*int32)(unsafe.Add(b, uint32(d)+188))
	b2 = cF
	goto d
m:
	bX = aM - aP
	if bX != 0 {
		goto a8
	}
a9:
	goto a7
aI:
	aP = 0
	bW = aO
	goto m
aJ:
	base.MemoryCopy(m, aO+bV, n, V)
	goto aK
aM:
	aP = C
	bW = 0
	goto m
a8:
	base.MemoryCopy(m, g+bW+28, n+aP, bX)
	goto a9
ba:
	b2 = l0
	goto d
n:
	b1 = aR - aU
	if b1 != 0 {
		goto bb
	}
bc:
	goto ba
y:
	aU = 0
	b0 = aT
	goto n
z:
	base.MemoryCopy(m, aT+bZ, aQ, W)
	goto A
C:
	aU = D
	b0 = 0
	goto n
bb:
	base.MemoryCopy(m, h+b0+28, aQ+aU, b1)
	goto bc
F:
	b8 = b6
	goto G
I:
	Y = b2 + 1 + F
	Z = o + F
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+3)))
	*(*uint8)(unsafe.Add(b, uint32(Y))) = uint8(cI)
	cJ = int32(*(*uint16)(unsafe.Add(b, uint32(Z)+2)))
	*(*uint8)(unsafe.Add(b, uint32(Y+1))) = uint8(cJ)
	cK = *(*int32)(unsafe.Add(b, uint32(Z)))
	cL = int32(uint32(cK) >> 8)
	*(*uint8)(unsafe.Add(b, uint32(Y+2))) = uint8(cL)
	cM = *(*int32)(unsafe.Add(b, uint32(Z)))
	*(*uint8)(unsafe.Add(b, uint32(Y+3))) = uint8(cM)
	F = F + 4
	goto H
o:
	m.StepsLeft = a
	return ab
K:
	m.G0 = d + 192
	goto o
	goto o
}
func Fn1666(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, c, g, z, h, i, A, B, q, r, s, C, D, j, k int32
	var E, t, u, F, G, l, n, o, p, H, I, v, J, K, L, N int32
	var e, f, w, x, O int32
	d = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(g) {
		goto i
	}
	if g == 0 {
		goto j
	}
	h = l0 + 48
	i = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch A - i {
	case 0:
		q = i
		r = d
		goto c
	default:
	case 3:
		goto k
	}
	s = 1
	m.StepsLeft = b - 1
	C = Fn685(m, h, c+12, s)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		l = h
		n = i
		o = s
		p = 9
		goto d
	}
	j = 0
l:
	if g != 2 {
		goto e
	}
	k = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto m
	}
	u = 2
	m.StepsLeft = b - 1
	F = Fn685(m, k, c+8, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto n
	}
	l = k
	n = 0
	o = u
	p = 9
d:
	m.StepsLeft = b - 1
	Fn661(m, p, o, 0, n, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
o:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	O = 1
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(O)
	goto o
g:
	L = 11208132
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[74])) = N
	e = 1
	f = 11208144
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 624 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 624
	m.StepsLeft = b - 1
	Fn1479(m, L)
	a = m.M
	b = m.StepsLeft
	goto f
b:
	m.StepsLeft = b - 1
	Fn1484(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
r:
	*(*int32)(unsafe.Add(a, _consts[76])) = 1
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8506075, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, _consts[76])) = 0
	if j != 0 {
		goto b
	}
	goto g
h:
	if v == 1 {
		goto r
	}
	goto e
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = I
	goto h
i:
	m.StepsLeft = b - 1
	Fn660(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		l = d
		n = d
		o = d
		p = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, _consts[76])) = 0
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	j = q
	goto l
k:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	q = 0
	r = B
	goto c
m:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	v = t
	goto h
q:
	w = 4
	x = *(*int32)(unsafe.Add(a, uint32(f-w)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e + (int32(uint32(x)>>30)^x)*1812433253
	e = e + 1
	f = f + w
	goto p
}
func Fn1712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, c, s, h, t, d, i, u, v, L, j, N, O, e, w, k int32
	var x, y, P, l, z, n, A, o, f, B, C, Q, p, R, S, D int32
	var g, q, E, F, T, r, U, V, G, H, I, J int32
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
	U = *(*int32)(unsafe.Add(b, _consts[77]))
	if U == 0 {
		*(*int32)(unsafe.Add(b, _consts[77])) = 28076628
	} else {
	}
	m.StepsLeft = a - 1
	V = Fn6386(m, l, r)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	G = 0 - V
	if G != 0 {
		J = G
	} else {
		H = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		I = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		J = base.B2i32(uint32(I) < uint32(H)) - base.B2i32(uint32(H) < uint32(I))
	}
	m.StepsLeft = a
	return J
}
func Fn1720(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = *(*int32)(unsafe.Add(b, _consts[77]))
	if U == 0 {
		*(*int32)(unsafe.Add(b, _consts[77])) = 28076628
	} else {
	}
	m.StepsLeft = a - 1
	G = Fn6386(m, l, r)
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
func Fn1725(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, q, r, s, d, t, h, u, v, w, e, x, y, z int32
	var A, B, C, D, E, F, f, i, j, k, G, H, I, J, g, l int32
	var n int32
	var K, L, N, O int64
	_, _ = r, z
	o = m.G0
	b = o - 48
	m.G0 = b
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[78])) = 2
	*(*int32)(unsafe.Add(a, _consts[79])) = b
	*(*int32)(unsafe.Add(a, _consts[80])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	m.StepsLeft = c - 1
	r = Fn3105(m, 11290968, 11291016)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d&254 != 2 {
		k = d
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if t == 0 {
		goto c
	}
	e = d
d:
	if e != 2 {
		k = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	m.StepsLeft = c - 1
	z = Fn3105(m, 11290968, 11291016)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B == 4 {
		goto e
	}
	m.StepsLeft = c - 1
	D = Fn4559(m, b, 0)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4547(m, b)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = D
f:
	if 0 <= f {
		goto g
	}
	i = 1
h:
	if f != 0 {
		goto i
	}
	j = 0
j:
	n = j
k:
	m.G0 = b + 48
	m.StepsLeft = c
	return n
a:
	m.StepsLeft = c
	return 0
b:
	if k == 4 {
		goto l
	}
	m.StepsLeft = c - 1
	H = Fn4559(m, b, 0)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4547(m, b)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = H
m:
	l = 0
	n = base.B2i32(l < g) - base.B2i32(g < l)
	goto k
c:
	h = 0
	m.StepsLeft = c - 1
	Fn6150(m, h, 8192, 8446429, h)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	e = w
	goto d
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	f = C
	goto f
g:
	i = -1
	goto h
i:
	j = i
	goto j
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	g = G
	goto m
}
func Fn1759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, h, i, y, f, j, z, A, k, B, l, n, C, D int32
	var E, F, G, H, I, o, J, K, g, p, L, N, q, O, r, s int32
	var P, Q, t, R, u, S, c int32
	var v, T, e float64
	w = m.G0
	d = w - 32
	m.G0 = d
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch x - 5 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(h)
	c = 4
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
c:
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto f
	}
	if base.F64_eq(e, e) != 0 {
		c = 5
		goto a
	}
	u = 0
	m.StepsLeft = b - 1
	Fn668(m, l1, 8511295, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	c = u
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if y == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	E = Fn4619(m, i, l2, l3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	switch E - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if K != 1 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	c = 6
	goto a
d:
	v = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = v
	e = v
	goto c
g:
	f = *(*int32)(unsafe.Add(a, _consts[29]))
	if f == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if z != 1 {
		goto m
	}
	k = j
n:
	m.StepsLeft = b - 1
	B = Fn3097(m, k, l1)
	a = m.M
	b = m.StepsLeft
	l = B
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	n = 0
	m.StepsLeft = b - 1
	Fn6150(m, n, 2, 8564264, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if D != 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	c = 4
	goto a
l:
	l = 0
	goto o
m:
	m.StepsLeft = b - 1
	A = Fn3091(m, f)
	a = m.M
	b = m.StepsLeft
	k = A
	goto n
b:
	m.StepsLeft = b
	return 0
i:
	T = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = T
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 1 {
		goto p
	}
	o = 4
q:
	c = o
	goto a
p:
	o = 7
	goto q
j:
	g = *(*int32)(unsafe.Add(a, _consts[29]))
	if g == 0 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if L != 1 {
		goto s
	}
	q = p
t:
	m.StepsLeft = b - 1
	O = Fn3097(m, q, l1)
	a = m.M
	b = m.StepsLeft
	r = O
u:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	s = 0
	m.StepsLeft = b - 1
	Fn6150(m, s, 2, 8507553, d+16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	if Q != 0 {
		c = s
		goto a
	}
	goto k
r:
	r = 0
	goto u
s:
	m.StepsLeft = b - 1
	N = Fn3091(m, g)
	a = m.M
	b = m.StepsLeft
	q = N
	goto t
f:
	t = 0
	m.StepsLeft = b - 1
	Fn668(m, l1, 8511333, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	c = t
	goto a
}
func Fn1763(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, n, A, o, p, q, r, B, C, c, D, d, E, F, G int32
	var H, I, J, K, s, t, g, h, i, j, L, k, u, v, w, N int32
	var x, O, l, P, Q, R, S, y, T, z, U, V, W int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == e {
		goto d
	}
	o = l0 + 48
	p = 1
	q = 6
	r = 9
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 10 {
		goto e
	}
	c = o
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 7 {
		g = c
		h = r
		i = p
		j = q
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(E) < 2 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn4433(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I - 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if J != 7 {
		g = c
		h = r
		i = p
		j = q
		goto b
	}
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if K&8 == 0 {
		goto g
	}
	s = 1
	if f == s {
		goto h
	}
	t = f
i:
	g = c
	h = 10
	i = t
	j = 0
b:
	m.StepsLeft = b - 1
	Fn661(m, h, i, 0, j, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	k = l0 + 73
	u = f
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = u - 1
	if v == 0 {
		goto k
	}
	w = k - 9
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if N != 0 {
		goto l
	}
m:
	l = k + 16
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Q = Fn4451(m, P, w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		k = l
		u = v
		goto j
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l-16))))
	if S != 0 {
		goto n
	}
o:
	z = 0
	m.StepsLeft = b - 1
	Fn4371(m, z, 8510261, z)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	n = 1
	m.StepsLeft = b - 1
	Fn660(m, n, -1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		g = e
		h = n
		i = e
		j = e
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	c = C + 8
	goto f
h:
	t = s
	goto i
k:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	m.StepsLeft = b
	return
l:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(l-25)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = T - 1
	goto o
}
func Fn1783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, O, P, Q, R, S, c, v, T, U, V, W, w, X, Y, Z int32
	var aa, x, ab, ac, k, ad, ae, af, e, ag, y, ah, d, z, ai, A int32
	var aj, f, B, ak, al, p, q, am, C, r, D, l, n, an, E, ao int32
	var ap, F, s, G, t, H, aq, ar, as, I, at, J, au, K, L, o int32
	var av, aw, u, h, ax, ay, i, az, N, aA, g int32
	_ = ak
	j = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch O - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		g = j
	}
a:
	m.StepsLeft = b
	return g
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 != 0 {
		goto m
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aq&4 != 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = J + (au|l2)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == -1 {
		goto d
	}
	o = L + J
	av = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if l2 == av {
		goto p
	}
q:
	K = o + 12
	goto o
l:
	if l1 == 0 {
		goto r
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if R&64 != 0 {
		c = l1
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + 1
	c = l1
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(v)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+40))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, c, 2, l4)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		goto s
	}
t:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	m.StepsLeft = b - 1
	k = m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, x, c, 0, l4, l5)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if k == 0 {
		d = j
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ae != 10 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	e = af + 8
v:
	if e == l5 {
		d = e
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ag == 0 {
		d = e
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ah + 1
	d = e
c:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&64 != 0 {
		g = d
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ai - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		g = d
		goto a
	}
	if z&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	m.StepsLeft = b
	return d
r:
	m.StepsLeft = b - 1
	P = Fn4564(m, l2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		c = P
		goto f
	}
b:
	m.StepsLeft = b
	return 0
s:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(w)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, c, 0, l4)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		d = j
		goto c
	}
	goto t
u:
	e = k
	goto v
w:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return d
g:
	if h == 0 {
		g = j
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ax != 10 {
		goto x
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	i = ay + 8
y:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if az == 0 {
		g = i
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aA + 1
	g = i
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		goto z
	}
	p = B
A:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = *(*int32)(unsafe.Add(a, uint32(q+(am|p)<<2)))
	if C == -1 {
		goto h
	}
	r = C + q
	D = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if D == l1 {
		t = r
		goto i
	}
	l = r
	n = D
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(an != p) != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if E != ao {
		goto j
	}
	m.StepsLeft = b - 1
	ap = Fn6380(m, n+16, l1+16, E)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		t = l
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if F == -1 {
		goto h
	}
	s = F + q
	G = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if G != l1 {
		l = s
		n = G
		goto B
	}
	t = s
i:
	H = t
C:
	h = H
	goto g
z:
	m.StepsLeft = b - 1
	ak = Fn4386(m, l1)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = al
	goto A
h:
	H = 0
	goto C
D:
	h = u
	goto g
e:
	goto D
d:
	u = 0
	goto e
n:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(ar) <= uint32(l2) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	I = as + l2<<4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if at != 0 {
		u = I
		goto e
	}
	goto d
p:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aw == 0 {
		u = o
		goto e
	}
	goto q
x:
	i = h
	goto y
}
func Fn1939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, aa, l, ab, ac, y, n, o, z, e, d, i, A, ad, ae int32
	var af, ag, ah, ai, aj, ak, f, B, h, al, C, p, am, D, q, an int32
	var E, r, ao, F, s, ap, G, t, aq, H, I, ar, u, J, as, K int32
	var L, j, at, v, au, av, w, aw, N, O, P, Q, ax, ay, R, az int32
	var S, T, aA, x, U, aB, aC, aD, aE, aF, V, g, W, aG, aH, aI int32
	var X, aJ, Y, aK, aL, k int32
	Z = m.G0
	c = Z - 80
	m.G0 = c
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if aa != 0 {
		goto l
	}
	l = l1 + 8
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	y = ac + 44
	n = 8466350
	o = 4
	z = 0
	e = 5381
	d = z
	i = z
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = o + i
	if 8 <= uint32(A) {
		goto n
	}
	h = n - i
	switch A - 1 {
	case 0:
		goto o
	case 1:
		G = e
		t = h
		goto e
	case 2:
		goto p
	case 3:
		E = e
		r = h
		goto f
	case 4:
		goto q
	case 5:
		C = e
		p = h
		goto g
	case 6:
		goto r
	default:
		u = e
	}
s:
	J = *(*int32)(unsafe.Add(a, uint32(y)+16))
	as = *(*int32)(unsafe.Add(a, uint32(y)+12))
	K = J + (as|u)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == -1 {
		goto u
	}
	j = L + J
	at = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if at != u|-2147483648 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if au != o {
		goto d
	}
	m.StepsLeft = b - 1
	av = Fn6380(m, v+16, n, o)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		w = j
		goto h
	}
d:
	K = j + 12
	goto t
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return k
l:
	k = -1
	goto b
v:
	if w == 0 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	O = 128
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = N | O
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	P = -1
	Q = N & O
	m.StepsLeft = b - 1
	ax = Fn1937(m, l0, l, c+12, Q)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == -1 {
		k = P
		goto b
	}
	R = 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	az = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if az == l0+8 {
		goto x
	}
	S = 2
y:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(T)+16))
	x = c - -64
	U = 0
	m.StepsLeft = b - 1
	Fn3107(m, aw, T, aA, x, 3, c+16, U, U)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aC != 0 {
		goto z
	}
	V = P
A:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn770(m, aG, W, g+16, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if X&64 != 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto c
	}
	if X&128 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aL&-129 | Q
	k = V
	goto b
n:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[84]))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))))
	f = 33
	B = 8
	e = ad + (ae+(af+(ag+(ah+(ai+(aj+(ak+e*f)*f)*f)*f)*f)*f)*f)*f
	d = d + B
	i = i - B
	goto m
i:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	u = ar + H*33
	goto s
e:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	H = aq + G*33
	I = t + 1
	goto i
j:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	G = ap + F*33
	t = s + 1
	goto e
f:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	F = ao + E*33
	s = r + 1
	goto j
k:
	an = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	E = an + D*33
	r = q + 1
	goto f
g:
	am = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	D = am + C*33
	q = p + 1
	goto k
r:
	al = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[90]))))
	C = al + e*33
	p = n - i + 1
	goto g
o:
	H = e
	I = h
	goto i
p:
	F = e
	s = h
	goto j
q:
	D = e
	q = h
	goto k
h:
	goto v
u:
	w = 0
	goto h
w:
	k = 0
	goto b
a:
	m.StepsLeft = b
	return 0
x:
	S = 1
	goto y
z:
	m.StepsLeft = b - 1
	aD = Fn4584(m, x)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, x)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	V = aD - 1
	goto A
B:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn2009(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var R, S, bN, l, aK, aL, cq, o, bO, bP, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, bQ, T, U, V, W, X, Y, Z, aa, aM, p, bR, ab int32
	var q, aN, d, aO, ac, aP, e, aQ, r, aR, s, aS, t, aT, aU, aV int32
	var aW, aX, cA, cB, bS, u, cC, cD, aY, bT, aZ, bU, bV, cE, a0, n int32
	var c, bW, ad, a1, bX, cF, v, bY, bZ, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, b0, ae, af, ag, ah, ai, aj, ak, al, a2, w, b1, am, x int32
	var a3, f, a4, an, a5, g, a6, y, a7, z, a8, A, a9, ba, bb, bc int32
	var bd, cP, cQ, b2, B, cR, cS, be, b3, bf, b4, b5, b6, bg, cT, C int32
	var b7, b8, cU, cV, cW, cX, cY, cZ, c0, c1, c2, b9, ao, ap, aq, ar int32
	var as, at, au, av, bh, D, ca, aw, E, bi, h, bj, ax, bk, i, bl int32
	var F, bm, G, bn, H, bo, bp, bq, br, bs, c3, c4, cb, I, c5, c6 int32
	var bt, cc, bu, cd, ce, cf, bv, cg, ay, bw, ch, bx, c7, J, ci, cj int32
	var c8, c9, da, db, dc, dd, de, df, dg, ck, az, aA, aB, aC, aD, aE int32
	var aF, aG, by, K, cl, aH, L, bz, j, bA, aI, bB, k, bC, N, bD int32
	var O, bE, P, bF, bG, bH, bI, bJ, dh, di, cm, Q, dj, dk, bK, cn int32
	var bL, co, cp, aJ, bM int32
	R = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if R != 0 {
		goto d
	}
	n = l0
	c = l1
e:
	if 64 <= uint32(c) {
		goto f
	}
	cf = n
	bv = c
g:
	if bv != 0 {
		cg = cf
		ay = bv
		goto a
	}
h:
	m.StepsLeft = b
	return
d:
	S = l2 + 44
	bN = 128 - R
	if uint32(bN) < uint32(l1) {
		goto i
	}
	l = l1
j:
	if l != 0 {
		goto k
	}
l:
	aK = l + R
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = aK
	if uint32(aK) < 65 {
		goto b
	}
	aL = aK & -64
	cq = m.G0
	o = cq - 256
	m.G0 = o
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bP = bO + aL
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = bP
	if uint32(bP) < uint32(bO) {
		goto m
	}
n:
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(l2)))
	bQ = S
	T = cs
	U = ct
	V = cu
	W = cv
	X = cw
	Y = cx
	Z = cy
	aa = cz
	aM = int32(uint32(aL) >> 2)
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	m.G0 = o + 256
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	a0 = cE & 63
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = a0
	if a0 == 0 {
		goto b
	}
	base.MemoryCopy(m, S, S+aL, a0)
b:
	n = l0 + l
	c = l1 - l
	goto e
i:
	l = bN
	goto j
k:
	base.MemoryCopy(m, S+R, l0, l)
	goto l
m:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cr + 1
	goto n
p:
	p = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = bQ + p
	if p != 64 {
		bU = *(*int32)(unsafe.Add(a, uint32(bR)))
		bV = 16711935
		*(*int32)(unsafe.Add(a, uint32(p+o))) = base.I32_rotr(bU&bV, int32(8)) | base.I32_rotr(bU, int32(24))&bV
		p = p + 4
		goto q
	}
	ab = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != 192 {
		u = ab + o
		cC = *(*int32)(unsafe.Add(a, uint32(u)))
		cD = *(*int32)(unsafe.Add(a, uint32(u+36)))
		aY = *(*int32)(unsafe.Add(a, uint32(u+56)))
		bT = 4
		aZ = *(*int32)(unsafe.Add(a, uint32(u+bT)))
		*(*int32)(unsafe.Add(a, uint32(u - -64))) = cC + (cD + (base.I32_rotl(aY, int32(15)) ^ base.I32_rotl(aY, int32(13)) ^ int32(uint32(aY)>>10))) + (base.I32_rotl(aZ, int32(25)) ^ base.I32_rotl(aZ, int32(14)) ^ int32(uint32(aZ)>>3))
		ab = ab + bT
		goto r
	}
	aN = 0
	aO = W
	aP = V
	aQ = aa
	aR = Z
	aS = Y
	aT = U
	aV = T
	aX = X
	q = aN
	d = aO
	ac = aP
	e = aQ
	r = aR
	s = aS
	t = aT
	aU = aV
	aW = aX
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 256 {
		bQ = bR
		T = T + aU
		U = t + U
		V = ac + V
		W = d + W
		X = X + aW
		Y = s + Y
		Z = r + Z
		aa = e + aa
		aM = aM - 16
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q+o)))
	cB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[91])))
	bS = cA + (cB + ((ac^t)&d ^ t + aU + (base.I32_rotl(d, int32(26)) ^ base.I32_rotl(d, int32(21)) ^ base.I32_rotl(d, int32(7)))))
	aN = q + 4
	aO = bS + aW
	aP = d
	aQ = base.I32_rotl(e, int32(30)) ^ base.I32_rotl(e, int32(19)) ^ base.I32_rotl(e, int32(10)) + (r&s ^ e&(r^s)) + bS
	aR = e
	aS = r
	aT = ac
	aV = t
	aX = s
	q = aN
	d = aO
	ac = aP
	e = aQ
	r = aR
	s = aS
	t = aT
	aU = aV
	aW = aX
	goto s
a:
	bw = l2 + 44
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if ay != 0 {
		goto t
	}
u:
	bx = ay + ch
	if uint32(bx) < 64 {
		bM = bx
		goto c
	}
	c7 = m.G0
	J = c7 - 256
	m.G0 = J
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cj = ci + 64
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = cj
	if uint32(cj) < uint32(ci) {
		goto v
	}
w:
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	da = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	db = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	de = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	df = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	ck = bw
	az = c9
	aA = da
	aB = db
	aC = dc
	aD = dd
	aE = de
	aF = df
	aG = dg
	by = 16
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	m.G0 = J + 256
	aJ = bx + -64
	if aJ == 0 {
		bM = aJ
		goto c
	}
	base.MemoryCopy(m, bw, l2+108, aJ)
	bM = aJ
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bM
	goto h
z:
	cg = ad
	ay = c - (c-1)&-64
	goto a
f:
	if n&3 != 0 {
		goto A
	}
	bg = c & -64
	cT = m.G0
	C = cT - 256
	m.G0 = C
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	b8 = b7 + bg
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = b8
	if uint32(b8) < uint32(b7) {
		goto B
	}
C:
	cV = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b9 = n
	ao = cV
	ap = cW
	aq = cX
	ar = cY
	as = cZ
	at = c0
	au = c1
	av = c2
	bh = int32(uint32(bg) >> 2)
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l2))) = av
	m.G0 = C + 256
	cf = n + bg
	bv = c & 63
	goto g
A:
	bW = l2 + 44
	ad = n
	a1 = c
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a1) < 65 {
		goto z
	}
	bX = 64
	base.MemoryCopy(m, bW, ad, bX)
	cF = m.G0
	v = cF - 256
	m.G0 = v
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bZ = bY + bX
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = bZ
	if uint32(bZ) < uint32(bY) {
		goto G
	}
H:
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(l2)))
	b0 = bW
	ae = cH
	af = cI
	ag = cJ
	ah = cK
	ai = cL
	aj = cM
	ak = cN
	al = cO
	a2 = 16
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	m.G0 = v + 256
	b6 = -64
	ad = ad - b6
	a1 = a1 + b6
	goto F
G:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cG + 1
	goto H
J:
	w = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = b0 + w
	if w != 64 {
		b4 = *(*int32)(unsafe.Add(a, uint32(b1)))
		b5 = 16711935
		*(*int32)(unsafe.Add(a, uint32(w+v))) = base.I32_rotr(b4&b5, int32(8)) | base.I32_rotr(b4, int32(24))&b5
		w = w + 4
		goto K
	}
	am = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am != 192 {
		B = am + v
		cR = *(*int32)(unsafe.Add(a, uint32(B)))
		cS = *(*int32)(unsafe.Add(a, uint32(B+36)))
		be = *(*int32)(unsafe.Add(a, uint32(B+56)))
		b3 = 4
		bf = *(*int32)(unsafe.Add(a, uint32(B+b3)))
		*(*int32)(unsafe.Add(a, uint32(B - -64))) = cR + (cS + (base.I32_rotl(be, int32(15)) ^ base.I32_rotl(be, int32(13)) ^ int32(uint32(be)>>10))) + (base.I32_rotl(bf, int32(25)) ^ base.I32_rotl(bf, int32(14)) ^ int32(uint32(bf)>>3))
		am = am + b3
		goto L
	}
	a3 = 0
	a4 = ah
	a5 = ag
	a6 = al
	a7 = ak
	a8 = aj
	a9 = af
	bb = ae
	bd = ai
	x = a3
	f = a4
	an = a5
	g = a6
	y = a7
	z = a8
	A = a9
	ba = bb
	bc = bd
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 256 {
		b0 = b1
		ae = ae + ba
		af = A + af
		ag = an + ag
		ah = f + ah
		ai = ai + bc
		aj = z + aj
		ak = y + ak
		al = g + al
		a2 = a2 - 16
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(x+v)))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[91])))
	b2 = cP + (cQ + ((an^A)&f ^ A + ba + (base.I32_rotl(f, int32(26)) ^ base.I32_rotl(f, int32(21)) ^ base.I32_rotl(f, int32(7)))))
	a3 = x + 4
	a4 = b2 + bc
	a5 = f
	a6 = base.I32_rotl(g, int32(30)) ^ base.I32_rotl(g, int32(19)) ^ base.I32_rotl(g, int32(10)) + (y&z ^ g&(y^z)) + b2
	a7 = g
	a8 = y
	a9 = an
	bb = A
	bd = z
	x = a3
	f = a4
	an = a5
	g = a6
	y = a7
	z = a8
	A = a9
	ba = bb
	bc = bd
	goto M
B:
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cU + 1
	goto C
E:
	D = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = b9 + D
	if D != 64 {
		cd = *(*int32)(unsafe.Add(a, uint32(ca)))
		ce = 16711935
		*(*int32)(unsafe.Add(a, uint32(D+C))) = base.I32_rotr(cd&ce, int32(8)) | base.I32_rotr(cd, int32(24))&ce
		D = D + 4
		goto N
	}
	aw = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw != 192 {
		I = aw + C
		c5 = *(*int32)(unsafe.Add(a, uint32(I)))
		c6 = *(*int32)(unsafe.Add(a, uint32(I+36)))
		bt = *(*int32)(unsafe.Add(a, uint32(I+56)))
		cc = 4
		bu = *(*int32)(unsafe.Add(a, uint32(I+cc)))
		*(*int32)(unsafe.Add(a, uint32(I - -64))) = c5 + (c6 + (base.I32_rotl(bt, int32(15)) ^ base.I32_rotl(bt, int32(13)) ^ int32(uint32(bt)>>10))) + (base.I32_rotl(bu, int32(25)) ^ base.I32_rotl(bu, int32(14)) ^ int32(uint32(bu)>>3))
		aw = aw + cc
		goto O
	}
	bi = 0
	bj = ar
	bk = aq
	bl = av
	bm = au
	bn = at
	bo = ap
	bq = ao
	bs = as
	E = bi
	h = bj
	ax = bk
	i = bl
	F = bm
	G = bn
	H = bo
	bp = bq
	br = bs
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 256 {
		b9 = ca
		ao = ao + bp
		ap = H + ap
		aq = ax + aq
		ar = h + ar
		as = as + br
		at = G + at
		au = F + au
		av = i + av
		bh = bh - 16
		goto D
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(E+C)))
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[91])))
	cb = c3 + (c4 + ((ax^H)&h ^ H + bp + (base.I32_rotl(h, int32(26)) ^ base.I32_rotl(h, int32(21)) ^ base.I32_rotl(h, int32(7)))))
	bi = E + 4
	bj = cb + br
	bk = h
	bl = base.I32_rotl(i, int32(30)) ^ base.I32_rotl(i, int32(19)) ^ base.I32_rotl(i, int32(10)) + (F&G ^ i&(F^G)) + cb
	bm = i
	bn = F
	bo = ax
	bq = H
	bs = G
	E = bi
	h = bj
	ax = bk
	i = bl
	F = bm
	G = bn
	H = bo
	bp = bq
	br = bs
	goto P
t:
	base.MemoryCopy(m, bw+ch, cg, ay)
	goto u
v:
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = c8 + 1
	goto w
y:
	K = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = ck + K
	if K != 64 {
		co = *(*int32)(unsafe.Add(a, uint32(cl)))
		cp = 16711935
		*(*int32)(unsafe.Add(a, uint32(K+J))) = base.I32_rotr(co&cp, int32(8)) | base.I32_rotr(co, int32(24))&cp
		K = K + 4
		goto Q
	}
	aH = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH != 192 {
		Q = aH + J
		dj = *(*int32)(unsafe.Add(a, uint32(Q)))
		dk = *(*int32)(unsafe.Add(a, uint32(Q+36)))
		bK = *(*int32)(unsafe.Add(a, uint32(Q+56)))
		cn = 4
		bL = *(*int32)(unsafe.Add(a, uint32(Q+cn)))
		*(*int32)(unsafe.Add(a, uint32(Q - -64))) = dj + (dk + (base.I32_rotl(bK, int32(15)) ^ base.I32_rotl(bK, int32(13)) ^ int32(uint32(bK)>>10))) + (base.I32_rotl(bL, int32(25)) ^ base.I32_rotl(bL, int32(14)) ^ int32(uint32(bL)>>3))
		aH = aH + cn
		goto R
	}
	bz = 0
	bA = aC
	bB = aB
	bC = aG
	bD = aF
	bE = aE
	bF = aA
	bH = az
	bJ = aD
	L = bz
	j = bA
	aI = bB
	k = bC
	N = bD
	O = bE
	P = bF
	bG = bH
	bI = bJ
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 256 {
		ck = cl
		az = az + bG
		aA = P + aA
		aB = aI + aB
		aC = j + aC
		aD = aD + bI
		aE = O + aE
		aF = N + aF
		aG = k + aG
		by = by - 16
		goto x
	}
	dh = *(*int32)(unsafe.Add(a, uint32(L+J)))
	di = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[91])))
	cm = dh + (di + ((aI^P)&j ^ P + bG + (base.I32_rotl(j, int32(26)) ^ base.I32_rotl(j, int32(21)) ^ base.I32_rotl(j, int32(7)))))
	bz = L + 4
	bA = cm + bI
	bB = j
	bC = base.I32_rotl(k, int32(30)) ^ base.I32_rotl(k, int32(19)) ^ base.I32_rotl(k, int32(10)) + (N&O ^ k&(N^O)) + cm
	bD = k
	bE = N
	bF = aI
	bH = P
	bJ = O
	L = bz
	j = bA
	aI = bB
	k = bC
	N = bD
	O = bE
	P = bF
	bG = bH
	bI = bJ
	goto S
}
func Fn2032(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, A, c, l, B, f, C, D, n, o, E, g, d, F, p, G int32
	var q, H, I, J, h, r, K, i, j, k, s, t, u, v, L, N int32
	var w, O, P, x, Q, y, R, S, T, U, z int32
	e = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l&-2 != 2 {
		goto h
	}
	f = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto i
	}
	n = 1
	m.StepsLeft = b - 1
	o = Fn678(m, f, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o != 0 {
		g = o
		goto d
	}
	i = f
	j = n
	k = 4
e:
	s = k
	t = i
	u = j
	v = 9
j:
	m.StepsLeft = b - 1
	Fn661(m, v, u, 0, s, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	x = Fn2033(m, O, P, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if x == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	y = Fn2030(m, g, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x != y {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, g, w)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto m
	}
	z = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto b
o:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	w = N
	goto f
h:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		s = 0
		t = e
		u = e
		v = 1
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	d = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch F - 1 {
	case 0:
		goto p
	default:
	case 3:
		goto q
	case 5:
		goto r
	}
	q = 2
	m.StepsLeft = b - 1
	H = Fn692(m, d, c+12, c+8, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto g
	}
	i = d
	j = q
	k = 29
	goto e
i:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	g = D
	goto d
c:
	if l == 2 {
		w = 0
		goto f
	}
	r = l0 + 80
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if K == 7 {
		goto o
	}
	i = r
	j = 3
	k = 6
	goto e
g:
	h = 0
	goto c
r:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = 1
	goto c
q:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	h = p
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
m:
	z = 3
	goto n
}
func Fn2047(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, Z, f, z, A, aa, q, ab, ac, B, ad, ae, C, af, D, E int32
	var F, ag, r, s, t, u, ah, j, g, G, ai, aj, ak, al, H, am int32
	var I, an, J, K, k, ao, ap, l, aq, L, ar, N, c, as, n, at int32
	var o, au, O, p, av, v, d, P, Q, R, S, w, T, U, V, x int32
	var W, X, aw, h, e, i, ax, Y, ay int32
	_ = ai
	y = 0
	Z = m.G0
	f = Z - 16
	m.G0 = f
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(z-3) <= 4294967293 {
		goto j
	}
	q = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 4 {
		goto k
	}
	B = 1
	m.StepsLeft = b - 1
	ad = Fn685(m, q, f+12, B)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto g
	}
	r = 9
	s = q
	t = 0
	u = B
h:
	m.StepsLeft = b - 1
	Fn661(m, r, u, 0, t, s)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
i:
	m.G0 = f + 16
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = g - 1
	if 20 <= uint32(G) {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[92])))
	N = ar
m:
	c = N + j
	if c&3 == 0 {
		d = c
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as == 0 {
		goto n
	}
	n = c + 1
	if n&3 == 0 {
		d = n
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if at == 0 {
		h = n
		goto d
	}
	o = c + 2
	if o&3 == 0 {
		d = o
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if au == 0 {
		h = o
		goto d
	}
	O = 3
	p = c + O
	if p&O == 0 {
		d = p
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if av == 0 {
		h = p
		goto d
	}
	v = c + 4
	if v&3 != 0 {
		h = v
		goto d
	}
	d = v
c:
	P = d - 5
	Q = d - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 4
	S = P + R
	w = Q + R
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	U = -2139062144
	if (16843008-T|T)&U == U {
		P = S
		Q = w
		goto o
	}
	V = S
	x = w
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 1
	X = V + W
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aw != 0 {
		V = X
		x = x + W
		goto p
	}
	h = X
d:
	e = h - c
q:
	m.StepsLeft = b - 1
	i = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	Y = i + 16
	if e != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(e+Y))) = uint8(ay)
	goto i
t:
	j = base.B2i32(F == 0)
	goto b
u:
	j = 1
	goto b
j:
	A = 1
	m.StepsLeft = b - 1
	Fn660(m, A, 2)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		r = A
		s = y
		t = 0
		u = y
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	C = 0
	if z == 1 {
		j = C
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch af - 2 {
	case 0:
		goto u
	case 1:
		j = C
		goto b
	default:
	}
	D = 2
	E = l0 - -64
	m.StepsLeft = b - 1
	F = Fn682(m, E, D)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if F != 2 {
		goto t
	}
	r = 9
	s = E
	t = D
	u = 2
	goto h
k:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ac
	goto g
l:
	ai = 11289800
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if aj&4 != 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, _consts[94]))
	an = *(*int32)(unsafe.Add(a, _consts[95]))
	J = I + (an|g)<<2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == -1 {
		goto e
	}
	k = K + I
	ao = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if g == ao {
		goto x
	}
y:
	J = k + 12
	goto w
z:
	if l != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto i
f:
	goto z
e:
	l = 0
	goto f
v:
	ak = *(*int32)(unsafe.Add(a, _consts[96]))
	if uint32(ak) <= uint32(g) {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[94]))
	H = al + g<<4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if am != 0 {
		l = H
		goto f
	}
	goto e
x:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ap == 0 {
		l = k
		goto f
	}
	goto y
A:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	L = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if L != 0 {
		N = L
		goto m
	}
	goto B
n:
	e = 0
	goto q
r:
	base.MemoryCopy(m, Y, c, e)
	goto s
}
func Fn2049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, V, c, I, W, X, e, d, q, f, Y, Z, g, aa, ab, ac int32
	var ad, h, ae, af, ag, ah, ai, J, i, r, K, s, t, u, l, L int32
	var v, w, n, x, N, y, z, A, o, O, B, C, j, k, aj, ak int32
	var P, Q, al, R, S, am, D, E, F, T, U, G, an, H int32
	p = 0
	V = m.G0
	c = V - 16
	m.G0 = c
	if l1 != 0 {
		goto g
	}
h:
	I = 0
	m.StepsLeft = a - 1
	W = Fn3042(m, l0, I, I)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		H = p
		goto c
	}
	e = p
	d = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 0
	m.StepsLeft = a - 1
	f = Fn3038(m, l0, q, q, q)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(b, _consts[97]))
	if Z != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	g = Fn4881(m, f)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 8
	m.StepsLeft = a - 1
	ab = Fn6364(m, f, 8459878, c)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 1 {
		j = e
		k = d
		goto b
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[31])) = 0
	m.StepsLeft = a - 1
	h = Fn6377(m, ad+f, c+12, 10)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if af == f+ag {
		j = e
		k = d
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, _consts[31]))
	if ah|base.B2i32(h <= 0) != 0 {
		j = e
		k = d
		goto b
	}
	m.StepsLeft = a - 1
	ai = Fn6393(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	J = Fn6381(m, g, 95, ai+1)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		goto l
	}
	i = g
m:
	r = int32(*(*uint8)(unsafe.Add(b, _consts[98])))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(r == 0)|base.B2i32(r != K) != 0 {
		v = r
		w = K
		goto d
	}
	s = 8468402
	t = i + 1
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if l == 0 {
		v = l
		w = u
		goto d
	}
	L = 1
	if l == u {
		s = s + L
		t = t + L
		goto n
	}
	v = l
	w = u
d:
	if v-w != 0 {
		n = e
		goto e
	}
	if d == 0 {
		n = h
		goto e
	}
	P = h
	Q = d
o:
	m.StepsLeft = a - 1
	Fn4827(m, g)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	R = P
	S = Q
p:
	m.StepsLeft = a - 1
	Fn4827(m, f)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = R
	E = S
q:
	F = 0
	T = base.B2i32(D == F) | base.B2i32(E == F)
	if T != 0 {
		goto r
	}
	U = 16
s:
	if base.B2i32(l1 == 0)|T != 0 {
		H = U
		goto c
	}
	m.StepsLeft = a - 1
	G = Fn4880(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(b, uint32(G))) = D
	*(*int32)(unsafe.Add(b, uint32(l1))) = G
	H = 16
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return H
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	goto h
a:
	m.StepsLeft = a
	return 0
j:
	D = e
	E = d
	goto q
k:
	R = e
	S = d
	goto p
b:
	m.StepsLeft = a - 1
	Fn4827(m, f)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, g)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = j
	d = k
	goto i
e:
	x = int32(*(*uint8)(unsafe.Add(b, _consts[99])))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(x == 0)|base.B2i32(x != N) != 0 {
		B = x
		C = N
		goto f
	}
	y = 8407754
	z = i + 1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if o == 0 {
		B = o
		C = A
		goto f
	}
	O = 1
	if o == A {
		y = y + O
		z = z + O
		goto t
	}
	B = o
	C = A
f:
	if B-C != 0 {
		goto u
	}
	if n != 0 {
		P = n
		Q = h
		goto o
	}
	j = 0
	k = h
	goto b
l:
	i = J + 1
	goto m
u:
	j = n
	k = d
	goto b
r:
	U = F
	goto s
}
func Fn2102(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, c, A, B, C, D, E, F, d, G, H, I, J, q, K int32
	var L, N, O, r, i, e, s, P, Q, j, k, R, t, l, u, g int32
	var h, S, v, T, U, w, n, x, o, y, V, W, X, Y, Z, z int32
	var aa, ab int32
	_ = P
	p = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f + -4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f + -8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f + -12
	m.StepsLeft = b - 1
	B = Fn698(m, A, 8461895, f+-32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if E&268435539 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	d = Fn4880(m, 1, 20)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 9230060
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I & 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d
	J = *(*int32)(unsafe.Add(a, _consts[100]))
	m.StepsLeft = b - 1
	q = Fn81(m, d, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	N = Fn3055(m, L, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[101]))
	if r != 0 {
		goto i
	}
	i = 11291900
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s == 0 {
		goto k
	}
	j = s
l:
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = *(*int32)(unsafe.Add(a, uint32(k+(R|j)<<2)))
	if t == -1 {
		goto c
	}
	l = t + k
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if u == e {
		o = l
		goto d
	}
	g = l
	h = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(S != j) != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != T {
		goto e
	}
	m.StepsLeft = b - 1
	U = Fn6380(m, h+16, e+16, v)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		o = g
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w == -1 {
		goto c
	}
	n = w + k
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x != e {
		g = n
		h = x
		goto m
	}
	o = n
d:
	y = o
n:
	if y != 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	z = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z + z
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + z
	m.StepsLeft = b - 1
	Fn2960(m, d, 0, 8, 2, 1, 45, 8564966, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn77(m, q)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8417685, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	goto b
i:
	i = r
	goto j
k:
	m.StepsLeft = b - 1
	P = Fn4386(m, e)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = Q
	goto l
c:
	y = 0
	goto n
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V + 16
	m.StepsLeft = b - 1
	Fn2960(m, d, 0, 8, 2, 1, 45, 8566594, f+-48)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, r, G, H, I, j, J, k, K, s, l, L, n, f, t int32
	var u, v, w, o, x, y, z, p, A, B, N, h, g, i, O, C int32
	var P, c, Q, R, S, T, U, V, W, X, Y, D, Z, aa, ab, ac int32
	var ad, ae, E, q, af, F int32
	e = m.G0
	d = e + -64
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn2118(m, r, l3, e+-48)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if H == 0 {
		goto f
	}
	if l1&3 == 0 {
		f = l1
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if I == 0 {
		goto g
	}
	j = l1 + 1
	if j&3 == 0 {
		f = j
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if J == 0 {
		h = j
		goto c
	}
	k = l1 + 2
	if k&3 == 0 {
		f = k
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if K == 0 {
		h = k
		goto c
	}
	s = 3
	l = l1 + s
	if l&s == 0 {
		f = l
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if L == 0 {
		h = l
		goto c
	}
	n = l1 + 4
	if n&3 != 0 {
		h = n
		goto c
	}
	f = n
b:
	t = f - 5
	u = f - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	w = t + v
	o = u + v
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = o
		goto h
	}
	z = w
	p = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if N != 0 {
		z = B
		p = p + A
		goto i
	}
	h = B
c:
	g = h - l1
j:
	m.StepsLeft = b - 1
	i = Fn4873(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	C = i + 16
	if g != 0 {
		goto k
	}
l:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(g+C))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	m.StepsLeft = b - 1
	c = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	T = int32(*(*uint16)(unsafe.Add(a, _consts[103])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	V = Fn3109(m, U, c, e+-16, 1, e+-32)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	D = Y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn4547(m, e+-32)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, e+-48)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if V == -1 {
		goto m
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if E&254 != 2 {
		q = 0
		goto e
	}
	q = base.B2i32(E == 3)
e:
	m.StepsLeft = b - 1
	Fn4547(m, e+-16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = q
n:
	m.G0 = d - -64
	m.StepsLeft = b
	return F
a:
	m.StepsLeft = b
	return 0
f:
	F = 0
	goto n
g:
	g = 0
	goto j
k:
	base.MemoryCopy(m, C, l1, g)
	goto l
m:
	ac = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 16
	m.StepsLeft = b - 1
	Fn2960(m, l0, l3, 8, 2, 1, 39, 8578231, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = 0
	goto e
}
func Fn2170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, e, A, B, C, D, f, E, h, F, G, H, I, J, g int32
	var K, L, N, O, P, Q, c int32
	var R int64
	d = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	j = Fn2172(m, l1, 1, l0, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn2172(m, l1, 2, l0+8, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn2172(m, l1, 16, l0+56, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn2172(m, l1, 32, l0 - -64, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = d
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if s&4 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if t != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if w == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	x = Fn2172(m, l1, 4, l0+16, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = d
		goto b
	}
c:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if z&8 == 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	P = Fn2172(m, l1, 0, l0+40, l2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	u = Fn2172(m, l1, 4, l0+32, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		c = d
		goto b
	}
	R = *(*int64)(unsafe.Add(b, uint32(l0)+32))
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = R
	goto c
f:
	e = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		O = *(*int32)(unsafe.Add(b, uint32(l1)))
		*(*int32)(unsafe.Add(b, uint32(l1))) = O | 8
		goto g
	}
	m.StepsLeft = a - 1
	A = Fn2172(m, l1, 0, e, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	f = D
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != e {
		goto k
	}
	g = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+48)) = 0
	m.StepsLeft = a
	return 0
i:
	C = *(*int32)(unsafe.Add(b, uint32(e)+8))
	e = C
	goto h
k:
	E = *(*int32)(unsafe.Add(b, uint32(f)+8))
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	if h == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if uint32(F) <= uint32(h) {
		goto d
	}
	G = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, l2, h)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	I = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	m.StepsLeft = a - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, l2, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = E
	goto j
m:
	K = *(*int32)(unsafe.Add(b, uint32(g)+8))
	L = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	m.StepsLeft = a - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, l2, g)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = K
	goto l
}
func Fn2253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, o, p, q, z, A, B, i, r, C, j, s, h, e, D int32
	var E, t, d, F, G, u, f, k, g, v, H, w, l, x, n, I int32
	var J, K, L int32
	m.StepsLeft = b - 1
	c = Fn2223(m, l0, l1)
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
	L = *(*int32)(unsafe.Add(a, _consts[70]))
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
	d = Fn4873(m, h&-8+24)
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
	K = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	m.StepsLeft = b
	return 0
}
func Fn2284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, i, f, e, o, g, p, q, x, r, h, y, s, z int32
	var A, t, B, j, u, k, v, w, C, l, D, E, F int32
	_ = E
	c = (l2 + 3) & -4
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l1 - 4
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(i) < uint32(e) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	g = i - e
	if o+g != l1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = c + g
	if uint32(q) < uint32(p) {
		goto e
	}
	if g == 4 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = (e - i + p) & -4
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
d:
	if uint32(c) < uint32(e) {
		goto g
	}
	m.StepsLeft = b - 1
	l = Fn2282(m, l0, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	if e != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	E = Fn2285(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return l
b:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return l1
e:
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
		*(*int32)(unsafe.Add(a, uint32(f))) = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g - 4
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(n)+8))
	r = (c + x + 7) & -4
	m.StepsLeft = b - 1
	h = Fn2268(m, o, r)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	s = 4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + s
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	m.StepsLeft = b
	return h + s
a:
	m.StepsLeft = b
	return 0
g:
	if c == 0 {
		goto j
	}
	j = (e - c) & -4
	if uint32(j) < 5 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	u = l1 + j
	k = 4
	v = j - k
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn2279(m, w, w+k, v, u+k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A - 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn2279(m, t, t+4, e, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	base.MemoryCopy(m, l, l1, e)
	goto i
}
func Fn2337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, u, k, e, l, v, n, o, w, p, f, g, x, q, h int32
	var r, y, s, z, b, c, t, i int32
	if uint32(l3) <= 127 {
		goto d
	}
	if uint32(l3) <= 2047 {
		goto e
	}
	if uint32(l3) <= 65535 {
		goto f
	}
	if 1114111 < uint32(l3) {
		goto g
	}
	p = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+p) {
		goto a
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + g
	x = int32(uint32(l3)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + g
	h = 63
	r = 128
	y = int32(uint32(l3)>>12)&h | r
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(y)
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + g
	z = int32(uint32(l3)>>6)&h | r
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(z)
	b = p
	c = l3&h | -128
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(c)
	i = b
c:
	return base.I32_extend8_s(i)
a:
	i = 254
	goto c
d:
	b = 1
	c = l3
	goto b
e:
	j = 2
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(d+j) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	u = int32(uint32(l3)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(u)
	b = j
	c = l3&63 | -128
	goto b
f:
	k = 3
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(e+k) {
		goto a
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + l
	v = int32(uint32(l3)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(v)
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + l
	o = 63
	w = int32(uint32(l3)>>6)&o | 128
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(w)
	b = k
	c = l3&o | -128
	goto b
g:
	i = 255
	goto c
}
func Fn2364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var b, x, y, d, o, p, Y, g, q, z, A, B, C, Z, r, s int32
	var aa, ab, D, E, h, e, i, ac, c, k, l, ad, F, G, H, n int32
	var I, t, u, ae, v, J, K, L, af, N, w, O, P, Q, R, S int32
	var ag, T, U, V, W, ah, X, ai, f int32
	b = l3
	if uint32(b) <= 127 {
		goto g
	}
	if b == 58853 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 65510 < uint32(b) {
		g = 65535
		goto b
	}
	if uint32(b) <= 40891 {
		goto i
	}
	if uint32(b) < 57344 {
		g = 65535
		goto b
	}
	if b == 65510 {
		g = 65535
		goto b
	}
	o = 11123280
	p = -114688
d:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(p+(o+b<<1)))))
	g = Y
b:
	q = g & 65535
	if q != 65535 {
		goto j
	}
	D = 4
	if uint32(l2) < uint32(d+D) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	E = 0
	if b != 59335 {
		goto k
	}
	v = 7457
l:
	J = 12600
	K = base.I32_div_u_s(v, J)
	L = 127
	af = K - L
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(af)
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + w
	O = v - K*J
	P = 65535
	Q = 1260
	R = base.I32_div_u_s(O&P, Q)
	S = 48
	ag = R | S
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ag)
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + w
	U = O - R*Q
	V = 10
	W = base.I32_div_u_s(U&P, V)
	ah = W - L
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ah)
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = X + w
	ai = U - W*V | S
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ai)
	f = D
a:
	m.StepsLeft = j
	return base.I32_extend8_s(f)
g:
	x = 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + x
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(b)
	f = x
	goto a
h:
	f = 255
	goto a
e:
	f = 254
	goto a
i:
	if uint32(b-164) < 942 {
		goto m
	}
	if uint32(b) <= 7742 {
		g = 65535
		goto b
	}
	o = 11056976
	p = -15486
	goto d
m:
	o = 11055088
	p = -328
	goto d
j:
	if uint32(l2) < uint32(d+2) {
		goto e
	}
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + z
	A = 65535
	B = 190
	C = base.I32_div_u_s(q&A, B)
	Z = C - 127
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Z)
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + z
	s = q - C*B
	if !(uint32(s&A) <= 62) {
		ab = s + 65
		*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ab)
		f = 2
		goto a
	}
	aa = s | 64
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aa)
	f = 2
	goto a
k:
	h = 207
	e = E
	i = E
c:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if uint32(h) <= uint32(i) {
		goto n
	}
	c = int32(uint32(h-i)>>1) + i
	k = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[105])))
	if uint32(k) < uint32(b) {
		goto o
	}
	if uint32(b) < uint32(k) {
		goto p
	}
	F = c
	G = k
q:
	t = G
	u = F
f:
	ae = *(*int32)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[106])))
	v = ae + b - t
	goto l
p:
	H = 0
	n = c - 1
	if n == H {
		h = H
		e = c
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[105])))
	if uint32(b) < uint32(I) {
		h = n
		e = c
		goto c
	}
	t = I
	u = n
	goto f
n:
	ac = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[105])))
	F = e
	G = ac
	goto q
o:
	l = c + 1
	if uint32(h) <= uint32(l) {
		e = c
		i = l
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[105])))
	if uint32(ad) <= uint32(b) {
		e = c
		i = l
		goto c
	}
	t = k
	u = c
	goto f
}
func Fn2444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, s, n, f, b, g, o, h, d, p, i, j, q, c, k, r int32
	var t, e int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(b) < 129 {
		goto e
	}
	if uint32((b+95)&255) <= 62 {
		goto f
	}
	g = b & 255
	if base.B2i32(uint32(g) < 160)|base.B2i32(g == 252) == 0 {
		goto g
	}
h:
	if uint32(f) < uint32(l2) {
		o = b
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	return 3145727
a:
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	p = o & 255
	if uint32(p) < 160 {
		goto i
	}
	i = 193
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	if uint32(d) < 127 {
		goto k
	}
	j = 65
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	q = base.I32_extend8_s(d)
	if base.B2i32(62 < uint32((d+-64)&255))&base.B2i32(-3 <= q) != 0 {
		goto c
	}
	c = d - j + (p-i)*188
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	if 11103 < uint32(c) {
		goto c
	}
	if uint32(c-8836) <= 1879 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	if k != 2097151 {
		e = k
		goto a
	}
c:
	r = 2097151
	if q < 0 {
		e = r
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t - 1
	e = r
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = l
	h = s
	goto b
e:
	return b
f:
	return b + 65216
g:
	if g != 224 {
		e = 2097151
		goto a
	}
	goto h
i:
	i = 129
	goto j
k:
	j = 64
	goto l
m:
	return c + 48508
}
func Fn2464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, A, B, n, e, f, o, C, p, b, D, E, F, q, G int32
	var H, r, h, g, I, s, J, k, l, K, t, L, u, N, v, i int32
	var O, w, P, Q, R, x, S, y, z, T int32
	var U, V int64
	d = l1
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l0) < uint32(d) {
		goto h
	}
	e = l0 + 8
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) < uint32(l2) {
		goto j
	}
	m.StepsLeft = c
	return
h:
	j = d - 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if uint32(A) <= uint32(B) {
		d = j
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	V = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d))) = V
	*(*int64)(unsafe.Add(a, uint32(j))) = U
	if uint32(d) < uint32(l1) {
		goto k
	}
	n = j
l:
	d = n
	goto e
k:
	n = d + 8
	goto l
b:
	e = e + 8
	goto i
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(z)
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(e+4))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097151
	goto b
j:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 2097151 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	if o != 0 {
		goto m
	}
n:
	p = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1114110 < uint32(b) {
		h = 9394976
		goto d
	}
	if uint32(b) <= 210041 {
		goto o
	}
	if uint32(b) < 917505 {
		goto a
	}
	if uint32(b) <= 983040 {
		goto p
	}
	if uint32(b) < 1048573 {
		goto a
	}
	r = 9395200
	if uint32(b) < 1048577 {
		h = r
		goto d
	}
	if uint32(b) < 1114109 {
		goto a
	}
	if b != 1114110 {
		h = r
		goto d
	}
a:
	h = 9394976
d:
	g = h
c:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	s = 3
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(s)%32))+uint32(_consts[109]))))
	k = J << (uint(s) % 32)
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	if uint32(f) < uint32(l) {
		i = p
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[111]))))
	if uint32(l+K) <= uint32(f) {
		i = p
		goto g
	}
	t = 3
	L = int32(*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[112]))))
	u = (f-l)<<(uint(t)%32) + L<<(uint(t)%32)
	N = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[113])))
	if N != 0 {
		goto q
	}
	v = 0
r:
	i = v
g:
	if i != 0 {
		goto s
	}
	if base.B2i32(20 < uint32(f-4449))|base.B2i32(18 < uint32(b-4352)) != 0 {
		goto t
	}
	y = (f+b*21)*28 - 2639516
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	z = 0
	goto f
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if uint32(C) <= uint32(o) {
		goto b
	}
	goto n
o:
	if uint32(b) <= 83526 {
		goto v
	}
	if uint32(b) < 90368 {
		goto a
	}
	if uint32(b) <= 101874 {
		goto w
	}
	if uint32(b) < 110576 {
		goto a
	}
	q = 2
	G = *(*int32)(unsafe.Add(a, uint32(b<<(uint(q)%32))+uint32(_consts[114])))
	g = G<<(uint(q)%32) + 9394976
	goto c
v:
	if uint32(b) <= 57344 {
		goto x
	}
	if uint32(b) < 63743 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[115]))))
	g = E<<2 + 9394976
	goto c
x:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[108]))))
	g = D<<2 + 9394976
	goto c
w:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[116]))))
	g = F<<2 + 9394976
	goto c
p:
	if uint32(b) <= 917999 {
		goto y
	}
	if b != 983040 {
		goto a
	}
	h = 9395200
	goto d
y:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[117]))))
	g = H<<2 + 9394976
	goto c
q:
	v = u + 10105776
	goto r
s:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if O != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	P = Fn2470(m, w)
	a = m.M
	c = m.StepsLeft
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q<<3)+uint32(_consts[118]))))
	z = R
	goto f
t:
	x = b - 44032
	S = base.I32_rem_u_s(x&65535, int32(28))
	if base.B2i32(11171 < uint32(x))|(S|base.B2i32(26 < uint32(f-4520))) != 0 {
		goto b
	}
	y = f + b - 4519
	goto u
}
func Fn2484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119])))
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
	I = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119]))) = I + 1
	Y = 46
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119])))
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
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[120])))
	x = 2
	n = g + (w-l)<<(uint(x)%32) + x
	if l == l2 {
		goto s
	}
	m.StepsLeft = b - 1
	A = Fn2268(m, l, n)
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
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66]))) = e + n
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[120]))) = e
	R = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119]))) = e + (R - Q)
	goto l
s:
	m.StepsLeft = b - 1
	i = Fn2267(m, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	if i == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119])))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[120])))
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
	o = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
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
	r = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119])))
	if uint32(o) < uint32(r+4) {
		goto c
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119]))) = r + s
	V = int32(uint32(c)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(V)
	E = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119]))) = E + s
	t = 63
	F = 128
	W = int32(uint32(c)>>12)&t | F
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(W)
	G = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119]))) = G + s
	X = int32(uint32(c)>>6)&t | F
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(X)
	k = c&t | -128
d:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119]))) = H + 1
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
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119])))
	if uint32(o) < uint32(p+2) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119]))) = p + 1
	S = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(S)
	k = c&63 | -128
	goto d
v:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119])))
	if uint32(o) < uint32(q+3) {
		goto c
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119]))) = q + B
	T = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(T)
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[119]))) = C + B
	D = 63
	U = int32(uint32(c)>>6)&D | 128
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(U)
	k = c&D | -128
	goto d
	goto b
}
func Fn2555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, c, Y, o, x, g, p, y, z, Z, q, aa, ab, h, A, r int32
	var B, C, ac, d, ad, ae, i, af, j, ag, D, k, ah, s, e, E int32
	var F, G, H, t, I, J, K, u, L, N, ai, f, O, aj, ak, al int32
	var am, P, Q, R, an, v, w, ao, ap, aq, ar, l, S, T, U, as int32
	var at, n, V, au, W int32
	X = m.G0
	c = X - 32
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if Y == 4 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 8593637
h:
	m.StepsLeft = a - 1
	Fn2496(m)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	R = 0
	an = m.G0
	v = an - 32
	m.G0 = v
	w = 1
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	switch ao {
	case 0, 5:
		l = w
		goto d
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
f:
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	l = base.B2i32(ar == 7)
d:
	if l != 0 {
		n = R
		goto e
	}
	if Q != 0 {
		goto k
	}
	S = 0
l:
	if S == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	U = Fn2504(m, l0, 0, P, Q, 13, 1)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if v != 11289968 {
		n = U
		goto e
	}
	m.StepsLeft = a - 1
	Fn2497(m)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = U
e:
	m.G0 = v + 32
	V = 0
	if n == V {
		W = V
		goto n
	}
	m.StepsLeft = a - 1
	Fn2546(m, l2, 8402371)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
o:
	W = -1
n:
	m.G0 = c + 32
	m.StepsLeft = a
	return W
g:
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o < 0 {
		goto p
	}
	ab = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(ab)
	h = o
	A = c + 31
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = A - 1
	B = 10
	C = base.I32_div_u_s(h, B)
	ac = h - C*B | 48
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(ac)
	if 9 < uint32(h) {
		h = C
		A = r
		goto q
	}
	d = r
r:
	ad = *(*int32)(unsafe.Add(b, _consts[121]))
	if d&3 == 0 {
		e = d
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ae == 0 {
		goto s
	}
	i = d + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if af == 0 {
		f = i
		goto c
	}
	j = d + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ag == 0 {
		f = j
		goto c
	}
	D = 3
	k = d + D
	if k&D == 0 {
		e = k
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ah == 0 {
		f = k
		goto c
	}
	s = d + 4
	if s&3 != 0 {
		f = s
		goto c
	}
	e = s
b:
	E = e - 5
	F = e - 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 4
	H = E + G
	t = F + G
	I = *(*int32)(unsafe.Add(b, uint32(t)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = t
		goto t
	}
	K = H
	u = t
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 1
	N = K + L
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if ai != 0 {
		K = N
		u = u + L
		goto u
	}
	f = N
c:
	O = f - d
v:
	m.StepsLeft = a - 1
	aj = Fn2489(m, c+8, ad, d, O)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4901(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto o
p:
	x = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(x)
	g = x - o
	p = c + 30
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 10
	z = base.I32_div_u_s(g, y)
	Z = g - z*y | 48
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(Z)
	q = p - 1
	if 9 < uint32(g) {
		g = z
		p = q
		goto w
	}
	aa = 45
	*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(aa)
	d = q
	goto r
s:
	O = 0
	goto v
a:
	m.StepsLeft = a
	return 0
i:
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if aq == 0 {
		l = w
		goto d
	}
	goto f
j:
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if ap != 0 {
		goto f
	}
	l = w
	goto d
k:
	S = P
	goto l
m:
	T = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+50)) = uint8(T)
	*(*uint16)(unsafe.Add(b, uint32(l0)+48)) = uint16(T)
	n = R
	goto e
}
func Fn2735(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, w, c, x, g, y, d, z, A, h, i, B, j, e, C, D int32
	var k, l, E, n, o, p, q, r, s, F, t, u, v, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa int32
	f = 0
	w = m.G0
	c = w - 48
	m.G0 = c
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != 2 {
		goto d
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn678(m, d, h)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		n = d
		o = h
		goto f
	}
	j = i
g:
	e = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C == 6 {
		goto h
	}
	k = 2
	m.StepsLeft = a - 1
	l = Fn678(m, e, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		t = l
		goto b
	}
	n = e
	o = k
f:
	p = 9
	q = n
	r = o
	s = 4
i:
	m.StepsLeft = a - 1
	Fn661(m, p, r, 0, s, q)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = a
	return
b:
	base.MemoryFill(m, c, int32(0), int32(48))
	u = 16
	m.StepsLeft = a - 1
	v = Fn6284(m, j+u, t+u, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	H = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = H
	J = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn710(m, l1, 8518676, 6, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn710(m, l1, 8454837, 6, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn710(m, l1, 8432927, 7, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn710(m, l1, 8394774, 7, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn710(m, l1, 8448967, 6, S)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn710(m, l1, 8443503, 7, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn710(m, l1, 8394666, 7, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn710(m, l1, 8394658, 7, Y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn715(m, l1, 8506490, 8, v)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
d:
	g = 2
	m.StepsLeft = a - 1
	Fn660(m, g, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		p = 1
		q = f
		r = f
		s = 0
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	A = *(*int32)(unsafe.Add(b, uint32(d)))
	j = A
	goto g
h:
	D = *(*int32)(unsafe.Add(b, uint32(e)))
	t = D
	goto b
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
}
func Fn2739(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, N, f, u, O, v, P, g, Q, w, x, R, y, S, c, z int32
	var A, h, T, i, U, j, V, k, W, n, d, B, C, D, E, o int32
	var F, G, H, p, I, J, X, e, K, q, r, s, t, Y, L, Z int32
	l = 0
	N = m.G0
	f = N + -64
	m.G0 = f
	u = 1
	O = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if O != u {
		goto g
	}
	g = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if Q != 6 {
		goto h
	}
	y = *(*int32)(unsafe.Add(b, uint32(g)))
	if y != 0 {
		c = y
		goto e
	}
	S = *(*int32)(unsafe.Add(b, 12))
	L = S
i:
	if 256 <= uint32(L) {
		goto j
	}
	*(*int32)(unsafe.Add(b, _consts[31])) = 52
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
f:
	m.G0 = f - -64
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn661(m, q, r, 0, t, s)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto f
g:
	v = 1
	m.StepsLeft = a - 1
	Fn660(m, v, v)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		q = u
		r = l
		s = l
		t = l
		goto c
	}
d:
	m.StepsLeft = a
	return
e:
	z = 16
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = c + z
	if h&3 == 0 {
		d = h
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if T == 0 {
		goto k
	}
	i = c + 17
	if i&3 == 0 {
		d = i
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if U == 0 {
		e = i
		goto b
	}
	j = c + 18
	if j&3 == 0 {
		d = j
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if V == 0 {
		e = j
		goto b
	}
	k = c + 19
	if k&3 == 0 {
		d = k
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if W == 0 {
		e = k
		goto b
	}
	n = c + 20
	if n&3 != 0 {
		e = n
		goto b
	}
	d = n
a:
	B = d - 5
	C = d - 4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 4
	E = B + D
	o = C + D
	F = *(*int32)(unsafe.Add(b, uint32(o)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = o
		goto l
	}
	H = E
	p = o
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 1
	J = H + I
	X = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if X != 0 {
		H = J
		p = p + I
		goto m
	}
	e = J
b:
	K = e - h
n:
	if A == K {
		L = A
		goto i
	}
	q = 9
	r = 1
	s = g
	t = z
	goto c
h:
	w = 1
	m.StepsLeft = a - 1
	x = Fn678(m, g, w)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	if x != 0 {
		c = x
		goto e
	}
	q = 9
	r = w
	s = g
	t = 16
	goto c
k:
	K = 0
	goto n
j:
	*(*int32)(unsafe.Add(b, uint32(f))) = 255
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8418940, f)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto f
}
func Fn2755(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, x, d, y, n, z, o, A, B, i, C, D, E, F, p, q int32
	var r, s, j, G, H, I, t, u, J, k, v, K, e, f, g, h int32
	var L, N, O, w, P, Q, c, R, S, T, U, V, W, X int32
	_ = U
	l = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 3 {
		goto f
	}
	o = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 9 {
		goto g
	}
h:
	p = 1
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if q != 0 {
		goto i
	}
	r = 9
j:
	if q != 0 {
		goto k
	}
	s = 14
l:
	e = r
	f = o
	g = p
	h = s
b:
	m.StepsLeft = b - 1
	Fn661(m, e, g, 0, h, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
m:
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	w = Fn2751(m, O, d+12)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	c = Fn2745(m, k+16, N, w, Q, -1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	U = Fn3033(m, G, c+16, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
f:
	n = 3
	m.StepsLeft = b - 1
	Fn660(m, n, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		e = 1
		f = l
		g = l
		h = 0
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	j = l0 - -64
	G = *(*int32)(unsafe.Add(a, uint32(i)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 6 {
		goto n
	}
	t = 2
	m.StepsLeft = b - 1
	u = Fn678(m, j, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if u != 0 {
		k = u
		goto e
	}
	e = 9
	f = j
	g = t
	h = 4
	goto b
g:
	B = *(*int32)(unsafe.Add(a, _consts[122]))
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B == C {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[123]))
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if D == E {
		goto d
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
i:
	r = p
	goto j
k:
	s = 0
	goto l
e:
	v = l0 + 80
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if K == 7 {
		goto m
	}
	e = 9
	f = v
	g = 3
	h = 6
	goto b
n:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	k = I
	goto e
}
func Fn2809(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, ay, j, s, t, e, c, n, S, az, aA, aB, aC, aD, aE, aF int32
	var aG, g, T, k, aH, U, u, aI, V, v, aJ, W, w, aK, X, x int32
	var aL, Y, y, aM, Z, aa, aN, z, ab, aO, ac, ad, q, aP, A, aQ int32
	var aR, B, ae, aS, C, h, aT, aU, aV, aW, af, aX, ag, D, aY, E int32
	var aZ, ah, a0, a1, a2, F, G, H, f, d, o, ai, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, i, aj, l, bb, ak, I, bc, al, J, bd, am, K int32
	var be, an, L, bf, ao, N, bg, ap, aq, bh, O, ar, bi, as, at, r int32
	var bj, P, bk, bl, p, au, av, bm, aw, ax, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, Q int32
	R = 0
	ay = m.G0
	j = ay - 16
	m.G0 = j
	s = 8452970
	t = 12
	e = 5381
	c = R
	n = R
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = t + n
	if 8 <= uint32(S) {
		goto u
	}
	k = s - n
	switch S - 1 {
	case 0:
		goto v
	case 1:
		Y = e
		y = k
		goto e
	case 2:
		goto w
	case 3:
		W = e
		w = k
		goto f
	case 4:
		goto x
	case 5:
		U = e
		u = k
		goto g
	case 6:
		goto y
	default:
		z = e
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = ab + (aO|z)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == -1 {
		goto B
	}
	q = ad + ab
	aP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aP != z|-2147483648 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if A == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aQ != t {
		goto b
	}
	m.StepsLeft = b - 1
	aR = Fn6380(m, A+16, s, t)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		B = q
		goto h
	}
b:
	ac = q + 12
	goto A
c:
	m.G0 = j + 16
	m.StepsLeft = b
	return Q
i:
	Q = -1
	goto c
C:
	br = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	m.StepsLeft = b - 1
	Fn667(m, 1, 8432385, j)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	Fn4827(m, bu)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto i
D:
	if B != 0 {
		goto E
	}
F:
	F = 0
	G = 8420908
	H = 7
	f = 5381
	d = F
	o = F
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = H + o
	if 8 <= uint32(ai) {
		goto H
	}
	l = G - o
	switch ai - 1 {
	case 0:
		goto I
	case 1:
		ao = f
		N = l
		goto j
	case 2:
		goto J
	case 3:
		am = f
		K = l
		goto k
	case 4:
		goto K
	case 5:
		ak = f
		I = l
		goto l
	case 6:
		goto L
	default:
		O = f
	}
M:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = ar + (bi|O)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == -1 {
		goto O
	}
	r = at + ar
	bj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bj != O|-2147483648 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if P == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bk != H {
		goto d
	}
	m.StepsLeft = b - 1
	bl = Fn6380(m, P+16, G, H)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		p = r
		goto m
	}
d:
	as = r + 12
	goto N
u:
	az = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))))
	aA = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))))
	aB = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[131]))))
	g = 33
	T = 8
	e = az + (aA+(aB+(aC+(aD+(aE+(aF+(aG+e*g)*g)*g)*g)*g)*g)*g)*g
	c = c + T
	n = n - T
	goto t
n:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	z = aN + Z*33
	goto z
e:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	Z = aM + Y*33
	aa = y + 1
	goto n
o:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	Y = aL + X*33
	y = x + 1
	goto e
f:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	X = aK + W*33
	x = w + 1
	goto o
p:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	W = aJ + V*33
	w = v + 1
	goto f
g:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	V = aI + U*33
	v = u + 1
	goto p
y:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[131]))))
	U = aH + e*33
	u = s - n + 1
	goto g
v:
	Z = e
	aa = k
	goto n
w:
	X = e
	x = k
	goto o
x:
	V = e
	v = k
	goto p
h:
	goto D
B:
	B = 0
	goto h
E:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae != 0 {
		goto P
	}
Q:
	C = 0
	m.StepsLeft = b - 1
	h = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aU = Fn753(m, B, C, C, C, h, j+12)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if aW == 11296320 {
		goto R
	}
S:
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if D != 0 {
		goto T
	}
U:
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if E != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	ah = Fn963(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1138
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = h
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = 1139
	goto F
P:
	m.StepsLeft = b - 1
	Fn3064(m, ae)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto Q
	}
a:
	m.StepsLeft = b
	return 0
R:
	m.StepsLeft = b - 1
	af = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, af, ag, int32(156))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	goto S
T:
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aY + 1
	goto U
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ + 1
	goto W
X:
	if p == 0 {
		Q = F
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if au == 10 {
		goto Y
	}
	aw = p
	ax = au
Z:
	if ax&255 == 7 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4373(m, 8439030, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto i
H:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[132]))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[133]))))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[134]))))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[135]))))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[136]))))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[137]))))
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[138]))))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[139]))))
	i = 33
	aj = 8
	f = a3 + (a4+(a5+(a6+(a7+(a8+(a9+(ba+f*i)*i)*i)*i)*i)*i)*i)*i
	d = d + aj
	o = o - aj
	goto G
q:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	O = bh + ap*33
	goto M
j:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	ap = bg + ao*33
	aq = N + 1
	goto q
r:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ao = bf + an*33
	N = L + 1
	goto j
k:
	be = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	an = be + am*33
	L = K + 1
	goto r
s:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	am = bd + al*33
	K = J + 1
	goto k
l:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	al = bc + ak*33
	J = I + 1
	goto s
L:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[139]))))
	ak = bb + f*33
	I = G - o + 1
	goto l
I:
	ap = f
	aq = l
	goto q
J:
	an = f
	L = l
	goto r
K:
	al = f
	J = l
	goto s
m:
	goto X
O:
	p = 0
	goto m
Y:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	aw = av + 8
	ax = bm
	goto Z
aa:
	bn = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.StepsLeft = b - 1
	bo = Fn2806(m, l0, bn)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Q = bo
	goto c
}
func Fn2832(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, A, k, B, l, n, C, D, e, E, F, G, H, o, p int32
	var q, r, f, s, I, t, u, J, K, g, h, i, j, L, N, v int32
	var O, P, Q, R, c, w, S, T, U, V, x, y, W int32
	z = m.G0
	d = z - 16
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto f
	}
	n = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 9 {
		goto g
	}
h:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[3]))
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
b:
	m.StepsLeft = b - 1
	Fn661(m, h, g, 0, j, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	if 3 <= uint32(v) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = m.G0
	c = R - 80
	m.G0 = c
	w = 0
	base.MemoryFill(m, c+12, w, int32(68))
	S = Q << 3 & 24
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9
	m.StepsLeft = b - 1
	T = Fn3032(m, s, 7, w, c+8)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.G0 = c + 80
	if T != 0 {
		goto n
	}
	x = V
o:
	if x != 0 {
		goto p
	}
	y = 3
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	m.StepsLeft = b - 1
	Fn2956(m, s)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
r:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = N
	goto d
f:
	k = 2
	m.StepsLeft = b - 1
	Fn660(m, k, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		l = 0
		g = l
		h = 1
		i = 0
		j = l
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	f = l0 - -64
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 4 {
		goto s
	}
	u = 2
	m.StepsLeft = b - 1
	J = Fn685(m, f, d+12, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto r
	}
	g = u
	h = 9
	i = f
	j = 0
	goto b
g:
	D = *(*int32)(unsafe.Add(a, _consts[122]))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D == E {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[123]))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F == G {
		goto e
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
i:
	q = o
	goto j
k:
	r = 0
	goto l
s:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	v = t
	goto d
m:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8532835, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
n:
	x = -1
	goto o
p:
	y = 2
	goto q
}
func Fn2853(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, c, v, g, w, d, x, y, h, z, A, e, B, C, i int32
	var D, E, j, k, l, n, o, p, F, q, G, r, H, s, t, I int32
	var J, K, L, N, O, P, Q int32
	f = 0
	u = m.G0
	c = u - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 2 {
		goto d
	}
	d = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto e
	}
	h = 1
	m.StepsLeft = b - 1
	z = Fn685(m, d, c+44, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		j = d
		k = h
		goto f
	}
g:
	e = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B == 4 {
		goto h
	}
	i = 2
	m.StepsLeft = b - 1
	D = Fn685(m, e, c+40, i)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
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
	m.StepsLeft = b - 1
	Fn661(m, o, n, p, p, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if q < 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if r < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(q)
	m.StepsLeft = b - 1
	s = Fn6227(m, c+24)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto l
	}
	t = 0
m:
	if t == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, _consts[31]))
	switch I - 27 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	g = 2
	m.StepsLeft = b - 1
	Fn660(m, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		l = f
		n = f
		o = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	goto c
j:
	m.StepsLeft = b - 1
	Fn668(m, 1, 8564229, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8564229, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[31])) = s
	t = -1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
p:
	m.StepsLeft = b - 1
	Fn4375(m, 8476962, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	J = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8427670, 7, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8427620, 11, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2898(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, B, r, C, e, s, D, t, E, f, g, F, j, c, G int32
	var H, I, k, l, n, u, v, w, o, x, p, J, y, K, L, N int32
	var O, P, z, h, A, Q, i, R int32
	d = *(*int32)(unsafe.Add(b, _consts[140]))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(b, _consts[141]))
	if e != 0 {
		goto h
	}
i:
	if l0 != 0 {
		goto j
	}
k:
	m.StepsLeft = a
	return
f:
	q = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if q&64 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	r = B - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = r
	if r != 0 {
		goto a
	}
	if q&128 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4827(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(b, _consts[140])) = 0
	goto g
l:
	m.StepsLeft = a - 1
	Fn6405(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a
	return
h:
	s = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if s&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(e)))
	t = D - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = t
	if t != 0 {
		goto b
	}
	if s&128 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4827(m, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
b:
	*(*int32)(unsafe.Add(b, _consts[141])) = 0
	goto i
m:
	m.StepsLeft = a - 1
	Fn6405(m, e)
	b = m.M
	a = m.StepsLeft
	goto b
j:
	if l1 != 0 {
		goto n
	}
	h = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 1024 {
		goto p
	}
	*(*int32)(unsafe.Add(b, _consts[142])) = 0
	goto k
n:
	f = l1
	g = -2128831035
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) < uint32(l1+l2) {
		goto r
	}
	j = g&1023<<2 + 11203784
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(j)))
	if c != 0 {
		goto t
	}
u:
	m.StepsLeft = a
	return
r:
	F = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	f = f + 1
	g = F ^ g*16777619
	goto q
c:
	j = c + 12
	goto s
t:
	G = *(*int32)(unsafe.Add(b, uint32(c)))
	if g != G {
		goto c
	}
	H = int32(*(*uint16)(unsafe.Add(b, uint32(c)+24)))
	if l2 != H {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+4))
	k = 0
	if l2 == k {
		p = k
		goto e
	}
	l = l1
	n = I
	u = l2
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if v == w {
		goto w
	}
	p = v - w
e:
	if p != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(j))) = J
	y = int32(*(*uint16)(unsafe.Add(b, uint32(c)+24)))
	K = *(*int32)(unsafe.Add(b, uint32(c)+4))
	L = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if K == L {
		goto x
	}
	O = *(*int32)(unsafe.Add(b, _consts[142]))
	P = int32(*(*uint16)(unsafe.Add(b, uint32(c)+26)))
	z = O - (y + P) - 34
y:
	*(*int32)(unsafe.Add(b, _consts[142])) = z
	m.StepsLeft = a - 1
	Fn6405(m, c)
	b = m.M
	a = m.StepsLeft
	goto u
w:
	o = 1
	x = u - o
	if x != 0 {
		l = l + o
		n = n + o
		u = x
		goto v
	}
	p = k
	goto e
x:
	N = *(*int32)(unsafe.Add(b, _consts[142]))
	z = N - y - 33
	goto y
p:
	A = h << 2
	Q = *(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[143])))
	i = Q
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		*(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[143]))) = 0
		h = h + 1
		goto o
	}
	R = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	Fn6405(m, i)
	b = m.M
	a = m.StepsLeft
	i = R
	goto z
}
func Fn2962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, R, aG, aH, aI, c, aJ, h, aK, aL, aM, S, aN, T, U int32
	var aO, aP, aQ, A, aR, s, aS, t, aT, V, u, aU, B, i, W, X int32
	var Y, Z, C, aa, ab, ac, D, ad, ae, aV, n, v, af, e, E, o int32
	var f, ag, aW, aX, aY, aZ, a0, a1, a2, a3, g, ah, j, a4, ai, F int32
	var a5, aj, G, a6, ak, H, a7, al, I, a8, am, J, a9, an, ao, ba int32
	var K, ap, bb, aq, ar, w, bc, L, bd, be, N, bf, p, as, bg, x int32
	var bh, y, bi, at, z, bj, O, k, au, av, aw, ax, P, ay, az, aA int32
	var Q, aB, aC, bk, q, aD, aE, bl, bm, bn, bo, bp, l, bq, br, bs int32
	var bt, aF, bu int32
	var bv, bw, bx int64
	r = m.G0
	d = r + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	m.StepsLeft = b - 1
	R = Fn4347(m, 0, l4, l5)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if l0 != 0 {
		goto p
	}
	c = 8520934
q:
	if l2&8 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	h = Fn4880(m, 1, 28)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = h
	if c != 0 {
		goto s
	}
	S = 0
t:
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	T = *(*int32)(unsafe.Add(a, _consts[144]))
	if T != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	U = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = U
	m.StepsLeft = b - 1
	Fn4405(m, U, 8, 1706, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[144]))
	A = aQ
v:
	if c&3 == 0 {
		i = c
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aR == 0 {
		goto w
	}
	s = c + 1
	if s&3 == 0 {
		i = s
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aS == 0 {
		n = s
		goto c
	}
	t = c + 2
	if t&3 == 0 {
		i = t
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aT == 0 {
		n = t
		goto c
	}
	V = 3
	u = c + V
	if u&V == 0 {
		i = u
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aU == 0 {
		n = u
		goto c
	}
	B = c + 4
	if B&3 != 0 {
		n = B
		goto c
	}
	i = B
b:
	W = i - 5
	X = i - 4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 4
	Z = W + Y
	C = X + Y
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	ab = -2139062144
	if (16843008-aa|aa)&ab == ab {
		W = Z
		X = C
		goto x
	}
	ac = Z
	D = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	ae = ac + ad
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aV != 0 {
		ac = ae
		D = D + ad
		goto y
	}
	n = ae
c:
	v = n - c
z:
	af = 0
	e = 5381
	E = af
	o = af
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = c + E
	ag = v + o
	if 8 <= uint32(ag) {
		goto B
	}
	j = c - o
	switch ag - 1 {
	case 0:
		goto C
	case 1:
		am = e
		J = j
		goto g
	case 2:
		goto D
	case 3:
		ak = e
		H = j
		goto h
	case 4:
		goto E
	case 5:
		ai = e
		F = j
		goto i
	case 6:
		goto F
	default:
		K = e
	}
G:
	ap = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aq = ap + (bb|K)<<2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == -1 {
		goto I
	}
	w = ar + ap
	bc = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bc != K|-2147483648 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if L == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bd != v {
		goto f
	}
	m.StepsLeft = b - 1
	be = Fn6380(m, L+16, c, v)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		N = w
		goto j
	}
f:
	aq = w + 12
	goto H
a:
	m.StepsLeft = b
	return
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	c = aI
	goto q
k:
	m.G0 = d - -64
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	Fn2958(m, c, l1, 0, 2, 1, l3, R)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto k
s:
	m.StepsLeft = b - 1
	aL = Fn4881(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	S = aL
	goto t
l:
	m.StepsLeft = b - 1
	Fn70(m, aF, r+-20)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto k
u:
	A = T
	goto v
w:
	v = 0
	goto z
J:
	if N != 0 {
		goto K
	}
	p = r + -48
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1707
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	if c&3 == 0 {
		k = c
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bg == 0 {
		goto L
	}
	x = c + 1
	if x&3 == 0 {
		k = x
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bh == 0 {
		q = x
		goto e
	}
	y = c + 2
	if y&3 == 0 {
		k = y
		goto d
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bi == 0 {
		q = y
		goto e
	}
	at = 3
	z = c + at
	if z&at == 0 {
		k = z
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bj == 0 {
		q = z
		goto e
	}
	O = c + 4
	if O&3 != 0 {
		q = O
		goto e
	}
	k = O
d:
	au = k - 5
	av = k - 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 4
	ax = au + aw
	P = av + aw
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	az = -2139062144
	if (16843008-ay|ay)&az == az {
		au = ax
		av = P
		goto M
	}
	aA = ax
	Q = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 1
	aC = aA + aB
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bk != 0 {
		aA = aC
		Q = Q + aB
		goto N
	}
	q = aC
e:
	aD = q - c
O:
	aE = *(*int32)(unsafe.Add(a, _consts[144]))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if bl&128 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bo = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	l = bo
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bq
	bv = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l
	m.StepsLeft = b - 1
	br = Fn4444(m, aE, c, aD, r+-16)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(br)))
	aF = bt
	goto l
B:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(f+7))))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(f+4))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	g = 33
	ah = 8
	e = aW + (aX+(aY+(aZ+(a0+(a1+(a2+(a3+e*g)*g)*g)*g)*g)*g)*g)*g
	E = E + ah
	o = o - ah
	goto A
m:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	K = ba + an*33
	goto G
g:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	an = a9 + am*33
	ao = J + 1
	goto m
n:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	am = a8 + al*33
	J = I + 1
	goto g
h:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	al = a7 + ak*33
	I = H + 1
	goto n
o:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ak = a6 + aj*33
	H = G + 1
	goto h
i:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	aj = a5 + ai*33
	G = F + 1
	goto o
F:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	ai = a4 + e*33
	F = c - o + 1
	goto i
C:
	an = e
	ao = j
	goto m
D:
	al = e
	I = j
	goto n
E:
	aj = e
	G = j
	goto o
j:
	goto J
I:
	N = 0
	goto j
K:
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	aF = bf
	goto l
L:
	aD = 0
	goto O
P:
	m.StepsLeft = b - 1
	bm = Fn4825(m, 28)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	l = bm
	goto Q
}
func Fn2975(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, av, k, aw, G, ax, l, ay, H, I, az, J, c, K, aA, n int32
	var aB, o, aC, p, aD, q, aE, w, f, L, N, O, P, x, Q, R int32
	var S, y, T, U, aF, h, V, W, r, aG, X, Y, aH, Z, aa, ab int32
	var aI, d, ac, i, aJ, s, aK, t, aL, u, aM, z, g, ad, ae, af int32
	var ag, A, ah, ai, aj, B, ak, al, aN, j, am, an, ao, C, D, E int32
	var F, aO, ap, e, aP, aQ, aR, aq, ar, aS, aT, as, aU, at, aV, aW int32
	var au, aX int32
	_ = aT
	v = 0
	av = m.G0
	k = av - 16
	m.G0 = k
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if aw != 2 {
		goto k
	}
	l = l0 + 48
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ay != 6 {
		goto l
	}
	J = *(*int32)(unsafe.Add(b, uint32(l)))
	if J != 0 {
		c = J
		goto g
	}
	W = 0
m:
	r = l0 - -64
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aG == 6 {
		goto n
	}
	X = 2
	m.StepsLeft = a - 1
	Y = Fn678(m, r, X)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if Y != 0 {
		d = Y
		goto h
	}
	Z = r
	aa = X
	ab = 16
o:
	C = Z
	D = aa
	E = ab
	F = 9
i:
	m.StepsLeft = a - 1
	Fn661(m, F, D, 0, E, C)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	m.G0 = k + 16
	m.StepsLeft = a
	return
p:
	ap = 0
	m.StepsLeft = a - 1
	e = Fn1553(m, i, ac, ap, ap)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if 64 <= uint32(aQ) {
		goto q
	}
r:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	aq = 16
	m.StepsLeft = a - 1
	ar = Fn6190(m, W+aq, e+aq, k+12, 5)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if 0 <= ar {
		goto s
	}
t:
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if aV&64 != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(b, uint32(e)))
	au = aW - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = au
	if au != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4827(m, e)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto f
k:
	G = 2
	m.StepsLeft = a - 1
	Fn660(m, G, G)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		C = v
		D = v
		E = v
		F = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
j:
	C = an
	D = ao
	E = 16
	F = 9
	goto i
h:
	ac = *(*int32)(unsafe.Add(b, uint32(d)+12))
	i = d + 16
	if i&3 == 0 {
		g = i
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aJ == 0 {
		goto u
	}
	s = d + 17
	if s&3 == 0 {
		g = s
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aK == 0 {
		j = s
		goto c
	}
	t = d + 18
	if t&3 == 0 {
		g = t
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aL == 0 {
		j = t
		goto c
	}
	u = d + 19
	if u&3 == 0 {
		g = u
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aM == 0 {
		j = u
		goto c
	}
	z = d + 20
	if z&3 != 0 {
		j = z
		goto c
	}
	g = z
b:
	ad = g - 5
	ae = g - 4
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = 4
	ag = ad + af
	A = ae + af
	ah = *(*int32)(unsafe.Add(b, uint32(A)))
	ai = -2139062144
	if (16843008-ah|ah)&ai == ai {
		ad = ag
		ae = A
		goto v
	}
	aj = ag
	B = A
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = 1
	al = aj + ak
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if aN != 0 {
		aj = al
		B = B + ak
		goto w
	}
	j = al
c:
	am = j - i
x:
	if ac == am {
		goto p
	}
	an = r
	ao = 2
	goto j
n:
	aI = *(*int32)(unsafe.Add(b, uint32(r)))
	d = aI
	goto h
g:
	K = 16
	aA = *(*int32)(unsafe.Add(b, uint32(c)+12))
	n = c + K
	if n&3 == 0 {
		f = n
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if aB == 0 {
		goto y
	}
	o = c + 17
	if o&3 == 0 {
		f = o
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aC == 0 {
		h = o
		goto e
	}
	p = c + 18
	if p&3 == 0 {
		f = p
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aD == 0 {
		h = p
		goto e
	}
	q = c + 19
	if q&3 == 0 {
		f = q
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aE == 0 {
		h = q
		goto e
	}
	w = c + 20
	if w&3 != 0 {
		h = w
		goto e
	}
	f = w
d:
	L = f - 5
	N = f - 4
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = 4
	P = L + O
	x = N + O
	Q = *(*int32)(unsafe.Add(b, uint32(x)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = x
		goto z
	}
	S = P
	y = x
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = 1
	U = S + T
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if aF != 0 {
		S = U
		y = y + T
		goto A
	}
	h = U
e:
	V = h - n
B:
	if aA == V {
		W = c
		goto m
	}
	Z = l
	aa = 1
	ab = K
	goto o
l:
	H = 1
	m.StepsLeft = a - 1
	I = Fn678(m, l, H)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if I == 0 {
		an = l
		ao = H
		goto j
	}
	c = I
	goto g
y:
	V = 0
	goto B
u:
	am = 0
	goto x
q:
	aR = 0
	*(*uint8)(unsafe.Add(b, uint32(e)+79)) = uint8(aR)
	goto r
s:
	m.StepsLeft = a - 1
	aT = Fn6233(m, ar)
	b = m.M
	a = m.StepsLeft
	as = *(*int32)(unsafe.Add(b, uint32(k)+12))
	*(*int32)(unsafe.Add(b, uint32(l1))) = as
	aU = *(*int32)(unsafe.Add(b, uint32(as)+4))
	if aU&64 != 0 {
		goto C
	}
	at = 262
D:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = at
	goto t
C:
	at = 6
	goto D
}
func Fn2989(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, l, y, n, z, A, e, B, C, D, E, o, p, q int32
	var r, f, s, F, G, t, H, I, g, J, K, u, L, N, v, w int32
	var h, i, j, k, O, P, Q, R, S, T, U int32
	d = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l&-2 != 2 {
		goto e
	}
	n = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 9 {
		goto f
	}
g:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if p != 0 {
		goto h
	}
	q = 9
i:
	if p != 0 {
		goto j
	}
	r = 14
k:
	h = q
	i = n
	j = o
	k = r
c:
	m.StepsLeft = b - 1
	Fn661(m, h, j, 0, k, i)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	S = Fn3042(m, s, Q, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	m.StepsLeft = b - 1
	Fn2956(m, s)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto l
e:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		h = 1
		i = d
		j = d
		k = 0
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	f = l0 - -64
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 4 {
		goto m
	}
	t = 2
	m.StepsLeft = b - 1
	H = Fn685(m, f, c+12, t)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		v = f
		w = t
		goto n
	}
o:
	if l == 2 {
		goto b
	}
	g = l0 + 80
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == 4 {
		goto p
	}
	u = 3
	m.StepsLeft = b - 1
	L = Fn685(m, g, c+8, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto b
	}
	v = g
	w = u
n:
	h = 9
	i = v
	j = w
	k = 0
	goto c
f:
	A = *(*int32)(unsafe.Add(a, _consts[122]))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == B {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[123]))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C == D {
		goto d
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
h:
	q = o
	goto i
j:
	r = 0
	goto k
m:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	goto o
p:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	goto b
}
func Fn2999(m *base.Module, l0 int32, l1 int32) {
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
	p = *(*int32)(unsafe.Add(b, _consts[3]))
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
	Fn661(m, h, g, 0, j, i)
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
	Fn2953(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	P = Fn3032(m, d, 10, v, v)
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
	U = Fn3046(m, d, T)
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
	Fn2956(m, d)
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
	Fn660(m, k, k)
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
	I = Fn685(m, f, c+12, t)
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
	C = *(*int32)(unsafe.Add(b, _consts[122]))
	e = *(*int32)(unsafe.Add(b, uint32(n)))
	D = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if C == D {
		goto e
	}
	E = *(*int32)(unsafe.Add(b, _consts[123]))
	F = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if E == F {
		goto e
	}
	m.StepsLeft = a - 1
	Fn667(m, 1, 8493847, 0)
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
	Fn668(m, 2, 8564229, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	Fn2956(m, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn6150(m, w, 2, 8577889, w)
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
func Fn3003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, c, e, B, C, D, s, E, F, G, H, t, I, f, J, g int32
	var K, L, j, u, v, k, l, n, h, w, o, p, N, O, q, P int32
	var i, Q, R, S, r, T, U, V, W, x, d int32
	var y, z, X, Y int64
	_ = T
	A = m.G0
	c = A - 288
	m.G0 = c
	e = -1
	m.StepsLeft = a - 1
	B = Fn3059(m, l0, int32(uint32(l2)>>8)&4, c+144, l3)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	switch B + 1 {
	case 0:
		goto c
	case 1:
		goto f
	default:
		d = e
	}
b:
	m.G0 = c + 288
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	q = Fn3062(m, l0, 8519340, l2|8, 0, l3)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if q == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn3062(m, l1, 8519192, 8, 0, l3)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
	r = -1
h:
	m.StepsLeft = a - 1
	T = Fn3023(m, q, 3)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if i == 0 {
		d = r
		goto b
	}
	m.StepsLeft = a - 1
	V = Fn3023(m, i, 3)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto i
	}
	x = r
j:
	d = x
	goto b
f:
	D = *(*int32)(unsafe.Add(b, uint32(c)+168))
	if D&61440 == 16384 {
		goto k
	}
	m.StepsLeft = a - 1
	F = Fn3059(m, l1, 2, c, l3)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	switch F + 1 {
	case 0:
		goto c
	case 1:
		goto l
	default:
		d = e
		goto b
	}
a:
	m.StepsLeft = a
	return 0
k:
	s = 0
	m.StepsLeft = a - 1
	Fn6150(m, s, 2, 8390959, s)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = e
	goto b
l:
	H = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if H&61440 == 16384 {
		goto m
	}
	y = *(*int64)(unsafe.Add(b, uint32(c)+152))
	if y == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if z == 0 {
		goto d
	}
	if y != z {
		goto c
	}
	X = *(*int64)(unsafe.Add(b, uint32(c)+144))
	Y = *(*int64)(unsafe.Add(b, uint32(c)))
	if X != Y {
		goto c
	}
	d = e
	goto b
m:
	t = 0
	m.StepsLeft = a - 1
	Fn6150(m, t, 2, 8391019, t)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = e
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn1384(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn1384(m, l1, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		goto n
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(j == 0)|base.B2i32(j != u) != 0 {
		o = j
		p = u
		goto e
	}
	v = 1
	k = f + v
	l = g + v
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if h == 0 {
		o = h
		p = n
		goto e
	}
	w = 1
	if h == n {
		k = k + w
		l = l + w
		goto o
	}
	o = h
	p = n
e:
	m.StepsLeft = a - 1
	Fn4827(m, f)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, g)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if o-p == 0 {
		d = e
		goto b
	}
	goto c
n:
	m.StepsLeft = a - 1
	Fn4827(m, f)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = a - 1
	R = Fn3049(m, q, i, -1, 0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = R
	goto h
i:
	x = -1
	goto j
}
func Fn3015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, E, c, i, d, F, G, u, H, v, w, I, k, J, x, y int32
	var K, L, e, q, z, N, g, O, r, l, n, P, Q, f, s, A int32
	var R, h, S, B, t, o, p int32
	var C, D, T, U int64
	j = 0
	E = m.G0
	c = E - 65552
	m.G0 = c
	i = l2
	d = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		o = d
		p = j
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if F != 2 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if G&1 == 0 {
		goto c
	}
	C = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if uint64(C) <= 2147482 {
		goto h
	}
	u = -1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	v = 1
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[145]))) = v
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[146]))) = H
	m.StepsLeft = a - 1
	w = Fn6220(m, c+65544, v, u)
	b = m.M
	a = m.StepsLeft
	I = int32(*(*int16)(unsafe.Add(b, uint32(c)+uint32(_consts[147]))))
	if 0 < w {
		goto i
	}
	k = w
j:
	if k != -1 {
		goto k
	}
	J = *(*int32)(unsafe.Add(b, _consts[31]))
	if J == 27 {
		goto d
	}
k:
	if k == 0 {
		o = d
		p = j
		goto a
	}
	if k < 0 {
		t = d
		goto b
	}
c:
	x = 65536
	if uint32(x) <= uint32(i) {
		goto l
	}
	y = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)))
	L = m.G0
	e = L - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = c
	m.StepsLeft = a - 1
	q = Fn6236(m, K, e+8, 1, e+4)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)+4))
	g = N
n:
	m.G0 = e + 16
	if g < 0 {
		goto o
	}
p:
	if g < 0 {
		t = d
		goto b
	}
	if g == 0 {
		o = d
		p = j
		goto a
	}
	r = c
	l = g
	n = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l != 0 {
		goto f
	}
	if l2 != -1 {
		goto r
	}
	B = 0
s:
	i = i - B
	d = n
	goto g
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = o
	m.G0 = c + 65552
	m.StepsLeft = a
	return p
t:
	o = t
	p = -1
	goto a
b:
	goto t
h:
	D = 1000
	T = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	U = base.I64_div_s(T, D)
	u = base.I32_wrap_i64(C*D + U)
	goto d
i:
	k = I
	goto j
l:
	y = x
	goto e
m:
	if q == 76 {
		goto u
	}
	z = q
v:
	*(*int32)(unsafe.Add(b, _consts[31])) = z
	g = -1
	goto n
u:
	z = 8
	goto v
o:
	O = *(*int32)(unsafe.Add(b, _consts[31]))
	if O == 27 {
		goto e
	}
	goto p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)))
	Q = m.G0
	f = Q - 16
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = r
	m.StepsLeft = a - 1
	s = Fn6238(m, P, f+8, 1, f+4)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(b, uint32(f)+4))
	h = R
x:
	m.G0 = f + 16
	if h < 0 {
		goto y
	}
z:
	if h <= 0 {
		t = n
		goto b
	}
	r = r + h
	l = l - h
	n = h + n
	goto q
w:
	if s == 76 {
		goto A
	}
	A = s
B:
	*(*int32)(unsafe.Add(b, _consts[31])) = A
	h = -1
	goto x
A:
	A = 8
	goto B
y:
	S = *(*int32)(unsafe.Add(b, _consts[31]))
	if S == 27 {
		goto f
	}
	goto z
r:
	B = g
	goto s
}
func Fn3038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aj = Fn3027(m, l0, T)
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
	Fn4827(m, d)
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
	ab = Fn6379(m, o, 10, n)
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
	q = Fn6379(m, o, 13, n)
	b = m.M
	a = m.StepsLeft
	C = 0
	m.StepsLeft = a - 1
	j = Fn6379(m, o, 10, n)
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
	aa = Fn6379(m, o, 13, n)
	b = m.M
	a = m.StepsLeft
	e = aa
	goto b
u:
	f = e - E + 1
	goto v
w:
	ac = *(*int32)(unsafe.Add(b, _consts[97]))
	if ac != 0 {
		r = i
		s = d
		k = g
		goto a
	}
	H = f + v + 1
	m.StepsLeft = a - 1
	I = Fn4874(m, d, H)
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
func Fn3075(m *base.Module, l0 int32, l1 int32) {
	f := m.StepsLeft
	a := m.M
	var aq, cI, cJ, cD, c7, cK, b9, cL, c8, c9, da, db, b, cM, g, i int32
	var ar, cE, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, ca, j, k, cb, l, cc, n, o, p, q int32
	var r, s, t, u, v, w, aM, x, y, cd, z, ce, A, cf, B, C int32
	var D, E, F, G, H, I, J, K, L, aN, cg, cN, aO, aP, ch, aQ int32
	var aR, ci, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, d int32
	var cj, a5, ck, a6, cl, a7, cm, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, cn, cF, cO, cP, cQ, cR, cS, cT, dc, cU, cV, cW, cX, cY, dd int32
	var de, df, dg, dh, c, cZ, h, N, bi, cG, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, co, O int32
	var P, cp, Q, cq, R, S, T, U, V, W, X, Y, Z, aa, bD, ab int32
	var ac, cr, ad, cs, ae, ct, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, bE, cu, c0, bF, bG, cv, bH, bI, cw, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, e, cx, bW, cy, bX, cz, bY, cA, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, cB, cH, c1, c2, c3, c4, c5 int32
	var c6, di, dj, cC, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB int32
	aq = l1 + 24
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = 63
	cD = cI & cJ
	c7 = 128
	*(*uint8)(unsafe.Add(a, uint32(aq+cD))) = uint8(c7)
	cK = cD + 1
	b9 = cD ^ cJ
	if 7 < uint32(b9) {
		cU = cK
		cV = b9
		cW = cI
	} else {
		if b9 != 0 {
			base.MemoryFill(m, cK+aq, int32(0), b9)
		} else {
		}
		cL = 64
		c8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		c9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		da = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		b = aq
		cM = cL
		g = da
		i = c9
		ar = c8
		cE = db
		for {
			f--
			if f < 0 {
				f = base.StepsOut(m, f)
			}
			as = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(l1)+88)) = as
			at = 4
			au = *(*int32)(unsafe.Add(a, uint32(b+at)))
			*(*int32)(unsafe.Add(a, uint32(l1)+92)) = au
			av = *(*int32)(unsafe.Add(a, uint32(b+8)))
			*(*int32)(unsafe.Add(a, uint32(l1)+96)) = av
			aw = 12
			ax = *(*int32)(unsafe.Add(a, uint32(b+aw)))
			*(*int32)(unsafe.Add(a, uint32(l1)+100)) = ax
			ay = 16
			az = *(*int32)(unsafe.Add(a, uint32(b+ay)))
			*(*int32)(unsafe.Add(a, uint32(l1)+104)) = az
			aA = 20
			aB = *(*int32)(unsafe.Add(a, uint32(b+aA)))
			*(*int32)(unsafe.Add(a, uint32(l1)+108)) = aB
			aC = *(*int32)(unsafe.Add(a, uint32(b+24)))
			*(*int32)(unsafe.Add(a, uint32(l1)+112)) = aC
			aD = *(*int32)(unsafe.Add(a, uint32(b+28)))
			*(*int32)(unsafe.Add(a, uint32(l1)+116)) = aD
			aE = *(*int32)(unsafe.Add(a, uint32(b+32)))
			*(*int32)(unsafe.Add(a, uint32(l1)+120)) = aE
			aF = *(*int32)(unsafe.Add(a, uint32(b+36)))
			*(*int32)(unsafe.Add(a, uint32(l1)+124)) = aF
			aG = *(*int32)(unsafe.Add(a, uint32(b+40)))
			*(*int32)(unsafe.Add(a, uint32(l1)+128)) = aG
			aH = *(*int32)(unsafe.Add(a, uint32(b+44)))
			*(*int32)(unsafe.Add(a, uint32(l1)+132)) = aH
			aI = *(*int32)(unsafe.Add(a, uint32(b+48)))
			*(*int32)(unsafe.Add(a, uint32(l1)+136)) = aI
			aJ = *(*int32)(unsafe.Add(a, uint32(b+52)))
			*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aJ
			aK = *(*int32)(unsafe.Add(a, uint32(b+56)))
			*(*int32)(unsafe.Add(a, uint32(l1)+144)) = aK
			aL = *(*int32)(unsafe.Add(a, uint32(b+60)))
			*(*int32)(unsafe.Add(a, uint32(l1)+148)) = aL
			ca = 7
			j = base.I32_rotl(as+(cE+(g&(i^ar)^ar))-680876936, ca) + g
			k = base.I32_rotl(ar+au+(j&(g^i)^i)-389564586, aw) + j
			cb = 17
			l = base.I32_rotl(i+av+(k&(j^g)^g)+606105819, cb) + k
			cc = 22
			n = base.I32_rotl(g+ax+(l&(j^k)^j)-1044525330, cc) + l
			o = base.I32_rotl(j+az+(n&(k^l)^k)-176418897, ca) + n
			p = base.I32_rotl(k+aB+(o&(n^l)^l)+1200080426, aw) + o
			q = base.I32_rotl(aC+l+(p&(n^o)^n)-1473231341, cb) + p
			r = base.I32_rotl(n+aD+(q&(o^p)^o)-45705983, cc) + q
			s = base.I32_rotl(o+aE+(r&(p^q)^p)+1770035416, ca) + r
			t = base.I32_rotl(p+aF+(s&(r^q)^q)-1958414417, aw) + s
			u = base.I32_rotl(aG+q+(t&(r^s)^r)-42063, cb) + t
			v = base.I32_rotl(r+aH+(u&(s^t)^s)-1990404162, cc) + u
			w = base.I32_rotl(s+aI+(v&(t^u)^t)+1804603682, ca) + v
			aM = base.I32_rotl(t+aJ+(w&(v^u)^u)-40341101, aw) + w
			x = base.I32_rotl(aK+u+(aM&(v^w)^v)-1502002290, cb) + aM
			y = base.I32_rotl(v+aL+(x&(w^aM)^w)+1236535329, cc) + x
			cd = 5
			z = base.I32_rotl(w+au+((y^x)&aM^x)-165796510, cd) + y
			ce = 9
			A = base.I32_rotl(aM+aC+((z^y)&x^y)-1069501632, ce) + z
			cf = 14
			B = base.I32_rotl(aH+x+((A^z)&y^z)+643717713, cf) + A
			C = base.I32_rotl(y+as+((A^B)&z^A)-373897302, aA) + B
			D = base.I32_rotl(z+aB+((C^B)&A^B)-701558691, cd) + C
			E = base.I32_rotl(A+aG+((D^C)&B^C)+38016083, ce) + D
			F = base.I32_rotl(aL+B+((E^D)&C^D)-660478335, cf) + E
			G = base.I32_rotl(C+az+((E^F)&D^E)-405537848, aA) + F
			H = base.I32_rotl(D+aF+((G^F)&E^F)+568446438, cd) + G
			I = base.I32_rotl(E+aK+((H^G)&F^G)-1019803690, ce) + H
			J = base.I32_rotl(ax+F+((I^H)&G^H)-187363961, cf) + I
			K = base.I32_rotl(G+aE+((I^J)&H^I)+1163531501, aA) + J
			L = base.I32_rotl(H+aJ+((K^J)&I^J)-1444681467, cd) + K
			aN = base.I32_rotl(I+av+((L^K)&J^K)-51403784, ce) + L
			cg = base.I32_rotl(aD+J+((aN^L)&K^L)+1735328473, cf) + aN
			cN = aN ^ cg
			aO = base.I32_rotl(K+aI+(L&cN^aN)-1926607734, aA) + cg
			aP = base.I32_rotl(L+aB+(cN^aO)-378558, at) + aO
			ch = 11
			aQ = base.I32_rotl(aN+aE+(aO^cg^aP)-2022574463, ch) + aP
			aR = base.I32_rotl(aH+cg+(aP^aO^aQ)+1839030562, ay) + aQ
			ci = 23
			aS = base.I32_rotl(aO+aK+(aP^aQ^aR)-35309556, ci) + aR
			aT = base.I32_rotl(aP+au+(aS^(aQ^aR))-1530992060, at) + aS
			aU = base.I32_rotl(aQ+az+(aS^aR^aT)+1272893353, ch) + aT
			aV = base.I32_rotl(aD+aR+(aT^aS^aU)-155497632, ay) + aU
			aW = base.I32_rotl(aS+aG+(aT^aU^aV)-1094730640, ci) + aV
			aX = base.I32_rotl(aT+aJ+(aW^(aU^aV))+681279174, at) + aW
			aY = base.I32_rotl(aU+as+(aW^aV^aX)-358537222, ch) + aX
			aZ = base.I32_rotl(ax+aV+(aX^aW^aY)-722521979, ay) + aY
			a0 = base.I32_rotl(aW+aC+(aX^aY^aZ)+76029189, ci) + aZ
			a1 = base.I32_rotl(aX+aF+(a0^(aY^aZ))-640364487, at) + a0
			a2 = base.I32_rotl(aY+aI+(a0^aZ^a1)-421815835, ch) + a1
			a3 = base.I32_rotl(aL+aZ+(a1^a0^a2)+530742520, ay) + a2
			a4 = base.I32_rotl(a0+av+(a1^a2^a3)-995338651, ci) + a3
			d = -1
			cj = 6
			a5 = base.I32_rotl(a1+as+(a4|(a2^d)^a3)-198630844, cj) + a4
			ck = 10
			a6 = base.I32_rotl(a2+aD+(a5|(a3^d)^a4)+1126891415, ck) + a5
			cl = 15
			a7 = base.I32_rotl(aK+a3+(a6|(a4^d)^a5)-1416354905, cl) + a6
			cm = 21
			a8 = base.I32_rotl(a4+aB+(a7|(a5^d)^a6)-57434055, cm) + a7
			a9 = base.I32_rotl(a5+aI+(a8|(a6^d)^a7)+1700485571, cj) + a8
			ba = base.I32_rotl(a6+ax+(a9|(a7^d)^a8)-1894986606, ck) + a9
			bb = base.I32_rotl(aG+a7+(ba|(a8^d)^a9)-1051523, cl) + ba
			bc = base.I32_rotl(a8+au+(bb|(a9^d)^ba)-2054922799, cm) + bb
			bd = base.I32_rotl(a9+aE+(bc|(ba^d)^bb)+1873313359, cj) + bc
			be = base.I32_rotl(ba+aL+(bd|(bb^d)^bc)-30611744, ck) + bd
			bf = base.I32_rotl(aC+bb+(be|(bc^d)^bd)-1560198380, cl) + be
			bg = base.I32_rotl(bc+aJ+(bf|(bd^d)^be)+1309151649, cm) + bf
			bh = base.I32_rotl(bd+az+(bg|(be^d)^bf)-145523070, cj) + bg
			cn = base.I32_rotl(be+aH+(bh|(bf^d)^bg)-1120210379, ck) + bh
			cF = base.I32_rotl(av+bf+(cn|(bg^d)^bh)+718787259, cl) + cn
			cO = g + cF + base.I32_rotl(bg+aF+(cF|(bh^d)^cn)-343485551, cm)
			cP = cF + i
			cQ = cn + ar
			cR = bh + cE
			cS = -64
			cT = cM + cS
			if cT != 0 {
				b = b - cS
				cM = cT
				g = cO
				i = cP
				ar = cQ
				cE = cR
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cQ
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = cP
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cO
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cR
		dc = *(*int32)(unsafe.Add(a, uint32(l1)))
		cU = 0
		cV = cL
		cW = dc
	}
	cX = cV - 8
	if cX != 0 {
		base.MemoryFill(m, cU+aq, int32(0), cX)
	} else {
	}
	cY = cW << 3
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = cY
	*(*int32)(unsafe.Add(a, uint32(l1))) = cY
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = aq
	cZ = 64
	h = dg
	N = df
	bi = de
	cG = dh
	for {
		f--
		if f < 0 {
			f = base.StepsOut(m, f)
		}
		bj = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bj
		bk = 4
		bl = *(*int32)(unsafe.Add(a, uint32(c+bk)))
		*(*int32)(unsafe.Add(a, uint32(l1)+92)) = bl
		bm = *(*int32)(unsafe.Add(a, uint32(c+8)))
		*(*int32)(unsafe.Add(a, uint32(l1)+96)) = bm
		bn = 12
		bo = *(*int32)(unsafe.Add(a, uint32(c+bn)))
		*(*int32)(unsafe.Add(a, uint32(l1)+100)) = bo
		bp = 16
		bq = *(*int32)(unsafe.Add(a, uint32(c+bp)))
		*(*int32)(unsafe.Add(a, uint32(l1)+104)) = bq
		br = 20
		bs = *(*int32)(unsafe.Add(a, uint32(c+br)))
		*(*int32)(unsafe.Add(a, uint32(l1)+108)) = bs
		bt = *(*int32)(unsafe.Add(a, uint32(c+24)))
		*(*int32)(unsafe.Add(a, uint32(l1)+112)) = bt
		bu = *(*int32)(unsafe.Add(a, uint32(c+28)))
		*(*int32)(unsafe.Add(a, uint32(l1)+116)) = bu
		bv = *(*int32)(unsafe.Add(a, uint32(c+32)))
		*(*int32)(unsafe.Add(a, uint32(l1)+120)) = bv
		bw = *(*int32)(unsafe.Add(a, uint32(c+36)))
		*(*int32)(unsafe.Add(a, uint32(l1)+124)) = bw
		bx = *(*int32)(unsafe.Add(a, uint32(c+40)))
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = bx
		by = *(*int32)(unsafe.Add(a, uint32(c+44)))
		*(*int32)(unsafe.Add(a, uint32(l1)+132)) = by
		bz = *(*int32)(unsafe.Add(a, uint32(c+48)))
		*(*int32)(unsafe.Add(a, uint32(l1)+136)) = bz
		bA = *(*int32)(unsafe.Add(a, uint32(c+52)))
		*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bA
		bB = *(*int32)(unsafe.Add(a, uint32(c+56)))
		*(*int32)(unsafe.Add(a, uint32(l1)+144)) = bB
		bC = *(*int32)(unsafe.Add(a, uint32(c+60)))
		*(*int32)(unsafe.Add(a, uint32(l1)+148)) = bC
		co = 7
		O = base.I32_rotl(bj+(cG+(h&(N^bi)^bi))-680876936, co) + h
		P = base.I32_rotl(bi+bl+(O&(h^N)^N)-389564586, bn) + O
		cp = 17
		Q = base.I32_rotl(N+bm+(P&(O^h)^h)+606105819, cp) + P
		cq = 22
		R = base.I32_rotl(h+bo+(Q&(O^P)^O)-1044525330, cq) + Q
		S = base.I32_rotl(O+bq+(R&(P^Q)^P)-176418897, co) + R
		T = base.I32_rotl(P+bs+(S&(R^Q)^Q)+1200080426, bn) + S
		U = base.I32_rotl(bt+Q+(T&(R^S)^R)-1473231341, cp) + T
		V = base.I32_rotl(R+bu+(U&(S^T)^S)-45705983, cq) + U
		W = base.I32_rotl(S+bv+(V&(T^U)^T)+1770035416, co) + V
		X = base.I32_rotl(T+bw+(W&(V^U)^U)-1958414417, bn) + W
		Y = base.I32_rotl(bx+U+(X&(V^W)^V)-42063, cp) + X
		Z = base.I32_rotl(V+by+(Y&(W^X)^W)-1990404162, cq) + Y
		aa = base.I32_rotl(W+bz+(Z&(X^Y)^X)+1804603682, co) + Z
		bD = base.I32_rotl(X+bA+(aa&(Z^Y)^Y)-40341101, bn) + aa
		ab = base.I32_rotl(bB+Y+(bD&(Z^aa)^Z)-1502002290, cp) + bD
		ac = base.I32_rotl(Z+bC+(ab&(aa^bD)^aa)+1236535329, cq) + ab
		cr = 5
		ad = base.I32_rotl(aa+bl+((ac^ab)&bD^ab)-165796510, cr) + ac
		cs = 9
		ae = base.I32_rotl(bD+bt+((ad^ac)&ab^ac)-1069501632, cs) + ad
		ct = 14
		af = base.I32_rotl(by+ab+((ae^ad)&ac^ad)+643717713, ct) + ae
		ag = base.I32_rotl(ac+bj+((ae^af)&ad^ae)-373897302, br) + af
		ah = base.I32_rotl(ad+bs+((ag^af)&ae^af)-701558691, cr) + ag
		ai = base.I32_rotl(ae+bx+((ah^ag)&af^ag)+38016083, cs) + ah
		aj = base.I32_rotl(bC+af+((ai^ah)&ag^ah)-660478335, ct) + ai
		ak = base.I32_rotl(ag+bq+((ai^aj)&ah^ai)-405537848, br) + aj
		al = base.I32_rotl(ah+bw+((ak^aj)&ai^aj)+568446438, cr) + ak
		am = base.I32_rotl(ai+bB+((al^ak)&aj^ak)-1019803690, cs) + al
		an = base.I32_rotl(bo+aj+((am^al)&ak^al)-187363961, ct) + am
		ao = base.I32_rotl(ak+bv+((am^an)&al^am)+1163531501, br) + an
		ap = base.I32_rotl(al+bA+((ao^an)&am^an)-1444681467, cr) + ao
		bE = base.I32_rotl(am+bm+((ap^ao)&an^ao)-51403784, cs) + ap
		cu = base.I32_rotl(bu+an+((bE^ap)&ao^ap)+1735328473, ct) + bE
		c0 = bE ^ cu
		bF = base.I32_rotl(ao+bz+(ap&c0^bE)-1926607734, br) + cu
		bG = base.I32_rotl(ap+bs+(c0^bF)-378558, bk) + bF
		cv = 11
		bH = base.I32_rotl(bE+bv+(bF^cu^bG)-2022574463, cv) + bG
		bI = base.I32_rotl(by+cu+(bG^bF^bH)+1839030562, bp) + bH
		cw = 23
		bJ = base.I32_rotl(bF+bB+(bG^bH^bI)-35309556, cw) + bI
		bK = base.I32_rotl(bG+bl+(bJ^(bH^bI))-1530992060, bk) + bJ
		bL = base.I32_rotl(bH+bq+(bJ^bI^bK)+1272893353, cv) + bK
		bM = base.I32_rotl(bu+bI+(bK^bJ^bL)-155497632, bp) + bL
		bN = base.I32_rotl(bJ+bx+(bK^bL^bM)-1094730640, cw) + bM
		bO = base.I32_rotl(bK+bA+(bN^(bL^bM))+681279174, bk) + bN
		bP = base.I32_rotl(bL+bj+(bN^bM^bO)-358537222, cv) + bO
		bQ = base.I32_rotl(bo+bM+(bO^bN^bP)-722521979, bp) + bP
		bR = base.I32_rotl(bN+bt+(bO^bP^bQ)+76029189, cw) + bQ
		bS = base.I32_rotl(bO+bw+(bR^(bP^bQ))-640364487, bk) + bR
		bT = base.I32_rotl(bP+bz+(bR^bQ^bS)-421815835, cv) + bS
		bU = base.I32_rotl(bC+bQ+(bS^bR^bT)+530742520, bp) + bT
		bV = base.I32_rotl(bR+bm+(bS^bT^bU)-995338651, cw) + bU
		e = -1
		cx = 6
		bW = base.I32_rotl(bS+bj+(bV|(bT^e)^bU)-198630844, cx) + bV
		cy = 10
		bX = base.I32_rotl(bT+bu+(bW|(bU^e)^bV)+1126891415, cy) + bW
		cz = 15
		bY = base.I32_rotl(bB+bU+(bX|(bV^e)^bW)-1416354905, cz) + bX
		cA = 21
		bZ = base.I32_rotl(bV+bs+(bY|(bW^e)^bX)-57434055, cA) + bY
		b0 = base.I32_rotl(bW+bz+(bZ|(bX^e)^bY)+1700485571, cx) + bZ
		b1 = base.I32_rotl(bX+bo+(b0|(bY^e)^bZ)-1894986606, cy) + b0
		b2 = base.I32_rotl(bx+bY+(b1|(bZ^e)^b0)-1051523, cz) + b1
		b3 = base.I32_rotl(bZ+bl+(b2|(b0^e)^b1)-2054922799, cA) + b2
		b4 = base.I32_rotl(b0+bv+(b3|(b1^e)^b2)+1873313359, cx) + b3
		b5 = base.I32_rotl(b1+bC+(b4|(b2^e)^b3)-30611744, cy) + b4
		b6 = base.I32_rotl(bt+b2+(b5|(b3^e)^b4)-1560198380, cz) + b5
		b7 = base.I32_rotl(b3+bA+(b6|(b4^e)^b5)+1309151649, cA) + b6
		b8 = base.I32_rotl(b4+bq+(b7|(b5^e)^b6)-145523070, cx) + b7
		cB = base.I32_rotl(b5+by+(b8|(b6^e)^b7)-1120210379, cy) + b8
		cH = base.I32_rotl(bm+b6+(cB|(b7^e)^b8)+718787259, cz) + cB
		c1 = h + cH + base.I32_rotl(b7+bw+(cH|(b8^e)^cB)-343485551, cA)
		c2 = cH + N
		c3 = cB + bi
		c4 = b8 + cG
		c5 = -64
		c6 = cZ + c5
		if c6 != 0 {
			c = c - c5
			cZ = c6
			h = c1
			N = c2
			bi = c3
			cG = c4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c2
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c4
	di = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(di)
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cC = 8
	dk = int32(uint32(dj) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(dk)
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(dl)
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(dm)
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(dn)
	do = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dp = int32(uint32(do) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(dp)
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(dq)
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	du = int32(uint32(dt) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(du)
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(dv)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(dw)
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dz = int32(uint32(dy) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(dz)
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(dA)
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(dB)
	base.MemoryFill(m, l1, int32(0), int32(152))
	m.StepsLeft = f
	return
}
func Fn3102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = Fn587(m, d+16, c+8, l1, d+15, l2)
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
	Fn4546(m, c)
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
	Fn4546(m, O)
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
	g = Fn406(m, v, l1, w)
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
	Fn4546(m, A)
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
	Fn4551(m, l0)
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
func Fn3292(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, y, z, A, B, C, D, E, F, e, f, G, H, h int32
	var I, q, i, j, k, r, s, t, l, u, n, J, K, g, L, v int32
	var N, w, O, P, Q, R, S, T int32
	var U, V, W, X, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 4 {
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
	Q = Fn3291(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return Q
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G <= 57 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != I {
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if L == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	w = N - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4827(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	o = U
	p = base.F64_convert_i32_s(C)
	goto e
r:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if A != B {
		goto d
	}
	goto c
p:
	X = *(*float64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(E)
	p = X
	goto e
q:
	V = *(*float64)(unsafe.Add(a, uint32(d)))
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	o = V
	p = W
	goto e
s:
	m.StepsLeft = b - 1
	J = Fn4630(m, e, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	g = J
	goto f
l:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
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
func Fn3293(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = Fn3291(m, l0, l1, c, d)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3194(m, l0, x)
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
	Fn4827(m, Q)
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
	L = Fn4630(m, e, f)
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
func Fn3294(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = Fn3291(m, l0, l1, c, d)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3194(m, l0, x)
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
	Fn4827(m, Q)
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
	L = Fn4630(m, e, f)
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
func Fn3301(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn3291(m, l0, l1, d, c)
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
	Fn4827(m, P)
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
	K = Fn4630(m, e, f)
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
func Fn3302(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn3291(m, l0, l1, d, c)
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3194(m, l0, x)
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
	Fn4827(m, R)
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
	N = Fn4630(m, e, f)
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
func Fn3303(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn3291(m, l0, l1, d, c)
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3194(m, l0, x)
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
	Fn4827(m, R)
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
	N = Fn4630(m, e, f)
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
func Fn3309(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, y, z, A, B, C, D, E, F, e, f, G, H, h int32
	var I, q, i, j, k, r, s, t, l, u, n, J, K, g, L, v int32
	var N, w, O, P, Q, R, S, T int32
	var U, V, W, X, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 4 {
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
	Q = Fn3308(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return Q
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_ne(o, p) != 0 {
		goto c
	}
	goto d
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G <= 57 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != I {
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if L == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	w = N - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4827(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
h:
	if g == 0 {
		goto c
	}
	goto d
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	o = U
	p = base.F64_convert_i32_s(C)
	goto e
r:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == B {
		goto d
	}
	goto c
p:
	X = *(*float64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(E)
	p = X
	goto e
q:
	V = *(*float64)(unsafe.Add(a, uint32(d)))
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	o = V
	p = W
	goto e
s:
	m.StepsLeft = b - 1
	J = Fn4630(m, e, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	g = J
	goto f
l:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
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
func Fn3310(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = Fn3308(m, l0, l1, c, d)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3194(m, l0, x)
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
	Fn4827(m, Q)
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
	L = Fn4630(m, e, f)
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
func Fn3311(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = Fn3308(m, l0, l1, c, d)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3194(m, l0, x)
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
	Fn4827(m, Q)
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
	L = Fn4630(m, e, f)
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
func Fn3318(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn3308(m, l0, l1, d, c)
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
	Fn4827(m, P)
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
	K = Fn4630(m, e, f)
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
func Fn3319(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn3308(m, l0, l1, d, c)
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3194(m, l0, x)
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
	Fn4827(m, R)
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
	N = Fn4630(m, e, f)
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
func Fn3320(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn3308(m, l0, l1, d, c)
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3194(m, l0, x)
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
	Fn4827(m, R)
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
	N = Fn4630(m, e, f)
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
func Fn3353(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, t, d, h, u, e, v, w, i, x, y, z, A, B, p, C int32
	var j, D, c, k, E, q, F, g, l, G, H, n, r, I, f, J int32
	var s, K, L, N, O int32
	o = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == o {
		c = e
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w == 10 {
		goto e
	}
	j = e
f:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	c = j
b:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if q&65280 == 0 {
		g = c
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	g = c
c:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + H
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if r&65280 != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	s = J - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if L&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4530(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return O + 28
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if x != 0 {
		goto j
	}
	p = i + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if C == 0 {
		c = p
		goto b
	}
	j = p
	goto f
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	A = Fn3174(m, e, h, 1, int32(uint32(z)>>31), d+12)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		g = A
		goto c
	}
d:
	m.StepsLeft = b
	return 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
	goto h
i:
	m.StepsLeft = b - 1
	Fn4546(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn3356(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, t, u, c, v, d, w, x, j, y, z, A, B, p, C int32
	var e, f, D, E, g, k, F, q, G, H, r, I, J, K, h, L int32
	var N, i, l, O, s, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	t = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if t == 0 {
		goto d
	}
	c = o
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		h = d
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x == 10 {
		goto f
	}
	e = d
g:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D == 10 {
		goto h
	}
	g = c
i:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if q&65280 != 0 {
		goto j
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	r = H - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4530(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q + 28
d:
	m.StepsLeft = b - 1
	Fn3171(m, n, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = 11295328
		goto e
	}
b:
	m.StepsLeft = b
	return 0
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if L == 10 {
		goto m
	}
	i = c
n:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if s&65280 == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if y != 0 {
		goto o
	}
	p = j + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if C == 0 {
		h = p
		goto c
	}
	e = p
	goto g
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	Fn3175(m, d, c, 8, int32(uint32(A)>>31))
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	g = E + 8
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
	goto k
l:
	m.StepsLeft = b - 1
	Fn4546(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	i = N + 8
	goto n
}
func Fn3402(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4567(m, f)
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
	Fn4546(m, S)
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
	Fn4827(m, c)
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
func Fn3407(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn4567(m, g)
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
	Fn3171(m, j, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		e = 11295328
		goto g
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn3171(m, n, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	g = 11295328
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
	Fn4827(m, c)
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
func Fn3454(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, w, d, x, f, y, z, k, A, l, B, n, C, e, D, g int32
	var E, F, h, o, G, c, H, p, I, q, J, r, K, s, t, L int32
	var N, i, O, u, P, v, Q, R, S int32
	j = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if y == j {
		goto e
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if A != 12 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn3453(m, n, f, d+12)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = n
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if D == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + F
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if o&65280 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 26 {
		goto j
	}
	s = c
	t = q
k:
	if t&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if O == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	v = P - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4546(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return S + 28
e:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	goto f
g:
	l = 0
	m.StepsLeft = b - 1
	Fn4371(m, l, 8410396, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		e = 11295328
		goto h
	}
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn4546(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if J&2 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = r
	t = K
	goto k
}
func Fn3455(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, v, g, w, x, e, y, h, z, A, B, C, D, f, E int32
	var i, F, G, j, l, H, c, I, n, J, o, K, p, L, q, r int32
	var N, O, k, P, s, Q, t, R, S, T int32
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w == 12 {
		goto f
	}
	e = g
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if z != 1 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A == 10 {
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn3452(m, h, e, d+12, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if E == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + G
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if l&65280 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 26 {
		goto j
	}
	q = c
	r = o
k:
	if r&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if P == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	t = Q - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return T + 28
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	e = x
	goto g
c:
	m.StepsLeft = b - 1
	Fn3453(m, h, e, d+12)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		f = h
		goto h
	}
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn4546(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if K&2 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = p
	r = L
	goto k
}
func Fn3498(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, l, n, w, c, o, x, y, p, q, r, z, g, A, B int32
	var e, C, h, D, d, i, E, F, j, s, G, H, I, J, K, k int32
	var L, t, N, u, O, P, Q int32
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + v
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if l == 12 {
		goto c
	}
	c = f
	o = l
d:
	if o == 4 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 12 {
		goto f
	}
	e = g
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C == 10 {
		goto h
	}
	d = e
i:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + F
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if s&65280 != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn4618(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if L == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = N - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q + 28
c:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	c = n
	o = w
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = q + 1
	if r < q {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
n:
	m.StepsLeft = b
	return l1 + 28
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
	goto n
f:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	e = B
	goto g
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn4253(m, h, l0+I, l1, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
h:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if D != 0 {
		goto o
	}
	d = h + 8
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G + 1
	goto k
a:
	m.StepsLeft = b
	return 0
}
func Fn3500(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, l, n, w, c, o, x, y, p, q, r, z, g, A, B int32
	var e, C, h, D, d, i, E, F, j, s, G, H, I, J, K, k int32
	var L, t, N, u, O, P, Q int32
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + v
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if l == 12 {
		goto c
	}
	c = f
	o = l
d:
	if o == 4 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 12 {
		goto f
	}
	e = g
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C == 10 {
		goto h
	}
	d = e
i:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + F
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if s&65280 != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn4620(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if L == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = N - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q + 28
c:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	c = n
	o = w
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = q - 1
	if q <= r {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
n:
	m.StepsLeft = b
	return l1 + 28
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
	goto n
f:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	e = B
	goto g
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn4253(m, h, l0+I, l1, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
h:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if D != 0 {
		goto o
	}
	d = h + 8
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G + 1
	goto k
a:
	m.StepsLeft = b
	return 0
}
func Fn3502(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, j, s, t, u, k, v, l, f, e, w, x, y, z, A int32
	var B, C, D, E, n, F, G, d, g, H, o, I, h, J, K, L int32
	var N, O, i, P, Q, R, S, p, T, U, V, W, X, q int32
	_ = B
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if s != 1 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch t {
	case 0:
		goto i
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	n = Fn3169(m, c+20, j, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = G
	g = n
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if H&28 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[150]))
	if o == 0 {
		goto j
	}
	h = o
k:
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h == J {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if K&8 == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+32))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	O = Fn4293(m, N, h)
	a = m.M
	b = m.StepsLeft
	i = O
h:
	if i != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3137(m, d, 8392687)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q&6 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 0
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = X
n:
	m.G0 = c + 32
	m.StepsLeft = b
	return q
e:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto c
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = v + j
	f = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if f == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+8)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 0 {
		d = e
		g = f
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if x&33554431 == 0 {
		d = e
		g = f
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	B = Fn4664(m, A, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8451884, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 1
	if uint32(k) < uint32(u&15-k) {
		goto b
	}
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	S = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if S&33554431 != 0 {
		goto o
	}
	p = 0
p:
	m.StepsLeft = b - 1
	Fn3503(m, g, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = U + 28
	goto n
j:
	m.StepsLeft = b - 1
	I = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	h = I
	goto k
l:
	i = 1
	goto h
m:
	i = 0
	goto h
o:
	p = d
	goto p
}
func Fn3504(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, j, s, t, u, k, v, l, f, e, w, x, y, z, A int32
	var B, C, D, E, n, F, G, d, g, H, o, I, h, J, K, L int32
	var N, O, i, P, Q, R, S, p, T, U, V, W, X, q int32
	_ = B
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if s != 1 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch t {
	case 0:
		goto i
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	n = Fn3169(m, c+20, j, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = G
	g = n
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if H&28 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[150]))
	if o == 0 {
		goto j
	}
	h = o
k:
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h == J {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if K&8 == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+32))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	O = Fn4293(m, N, h)
	a = m.M
	b = m.StepsLeft
	i = O
h:
	if i != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3137(m, d, 8392687)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q&6 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 0
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = X
n:
	m.G0 = c + 32
	m.StepsLeft = b
	return q
e:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto c
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = v + j
	f = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if f == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+8)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 0 {
		d = e
		g = f
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if x&33554431 == 0 {
		d = e
		g = f
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	B = Fn4664(m, A, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8451884, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 1
	if uint32(k) < uint32(u&15-k) {
		goto b
	}
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	S = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if S&33554431 != 0 {
		goto o
	}
	p = 0
p:
	m.StepsLeft = b - 1
	Fn3505(m, g, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = U + 28
	goto n
j:
	m.StepsLeft = b - 1
	I = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	h = I
	goto k
l:
	i = 1
	goto h
m:
	i = 0
	goto h
o:
	p = d
	goto p
}
func Fn3505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, p, c, q, d, r, s, t, i, e, u, j, k, v, w int32
	var g, x, l, y, z, A, B, n, C, D, E, F int32
	var o float64
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h != 4 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	i = l3 + t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if u&1 == 0 {
		goto e
	}
	k = e - 1
	if k < e {
		n = k
		goto c
	}
	o = float64(-2.147483649e+09)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
g:
	if l1 == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if D&32 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn4254(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if C == 4 {
		goto b
	}
	goto g
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if l&65280 != 0 {
		goto i
	}
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if z&1 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4620(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
l:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	Fn4253(m, f, l3+v, l2, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	if h == 10 {
		goto m
	}
	c = l0
n:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d = l3 + q
	if l1 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4255(m, l1, c, d, l2, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if p != 0 {
		goto l
	}
	c = f + 8
	goto n
a:
	m.StepsLeft = b
	return
e:
	j = e + 1
	if e <= j {
		n = j
		goto c
	}
	o = float64(2.147483648e+09)
	goto f
i:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	goto j
k:
	m.StepsLeft = b - 1
	Fn4618(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn3508(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4546(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
d:
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	if L != 0 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if O != 1 {
		f = e
		goto e
	}
	o = e
r:
	m.StepsLeft = b - 1
	P = Fn3194(m, l0, o)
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
	r = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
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
	y = Fn4585(m, c)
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
	Fn4562(m, 18)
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
func Fn3509(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, d, p, q, i, r, c, s, t, j, k, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, e, H, I, l, J, K, f int32
	var L int32
	var g, N, n float64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + o
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d == 3 {
		goto f
	}
	if uint32(d) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = h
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
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if H != 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if I != 1 {
		f = e
		goto e
	}
	l = e
q:
	m.StepsLeft = b - 1
	J = Fn3194(m, l0, l)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = J
e:
	m.StepsLeft = b
	return f
f:
	m.StepsLeft = b
	return l1 + 28
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return L
g:
	if d == 0 {
		goto r
	}
s:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if r == 1 {
		l = i
		goto q
	}
	f = i
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if q != 0 {
		goto d
	}
	goto s
c:
	m.StepsLeft = b
	return 0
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
	y = Fn4585(m, c)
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
		goto t
	}
	n = g
u:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	n = N
	goto u
}
func Fn3511(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4546(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
d:
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	if L != 0 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if O != 1 {
		f = e
		goto e
	}
	o = e
r:
	m.StepsLeft = b - 1
	P = Fn3194(m, l0, o)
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
	r = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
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
	y = Fn4585(m, c)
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
	Fn4562(m, 18)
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
func Fn3512(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, d, i, p, q, r, c, s, t, j, k, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, e, H, I, l, J, K, f int32
	var L int32
	var g, N, n float64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + o
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d == 3 {
		goto f
	}
	if uint32(d) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = h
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
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if H != 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if I != 1 {
		f = e
		goto e
	}
	l = e
q:
	m.StepsLeft = b - 1
	J = Fn3194(m, l0, l)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = J
e:
	m.StepsLeft = b
	return f
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return L
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if p == 1 {
		l = i
		goto q
	}
	f = i
	goto e
g:
	if d == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return l1 + 28
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if r != 0 {
		goto d
	}
	goto s
c:
	m.StepsLeft = b
	return 0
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
	y = Fn4585(m, c)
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
		goto t
	}
	n = g
u:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	n = N
	goto u
}
func Fn3513(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	if I != 0 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if K != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	L = Fn3194(m, l0, l)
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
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
	x = Fn4585(m, c)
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
	Fn4562(m, 18)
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
func Fn3516(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	if I != 0 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if K != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	L = Fn3194(m, l0, l)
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
	p = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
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
	x = Fn4585(m, c)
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
	Fn4562(m, 18)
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
func Fn3573(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4851(m)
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
	Fn4546(m, G)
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
	Fn4869(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3575(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, e, x, n, h, o, y, p, z, A, B, c, q, d, C int32
	var D, E, f, i, F, G, r, s, H, j, t, I, g, J, u, K int32
	var L, v, k int32
	var N, O int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = x - 1
	h = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(o) <= uint32(n) {
		goto e
	}
	p = n
f:
	z = *(*int32)(unsafe.Add(a, uint32(h)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+p*20)+11)))
	if A&6 == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + B
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 10 {
		goto g
	}
	if q == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	d = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	N = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = N
	v = d
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	k = l1
c:
	m.StepsLeft = b
	return k + 28
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	v = L
	goto j
a:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + E
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i == 0 {
		goto k
	}
	if i&65280 == 0 {
		g = f
		goto d
	}
	if i&255 == 10 {
		goto l
	}
	j = f
m:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
	g = j
d:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(e))) = O
	k = l1
	goto c
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if y&64 == 0 {
		goto a
	}
	p = o
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto i
b:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = G
	goto c
l:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = r + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if H == 0 {
		g = s
		goto d
	}
	j = s
	goto m
}
func Fn3716(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, t, c, u, v, g, i, w, x, o, y, d, j, e, z, A int32
	var k, B, C, D, f, E, F, h, G, H, I, J, K, p, L, N int32
	var q, O, P, l, Q, r, R, s, S, T, U int32
	var V int64
	n = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = l0 + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if w == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	o = Fn4570(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = o
	j = o
g:
	e = l0 + v
	z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+36))
	m.StepsLeft = b - 1
	k = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 2, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k == 0 {
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if K != 15 {
		p = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
b:
	if d == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	q = N - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Q == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	s = R - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return U + 28
f:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	d = n
	j = x
	goto g
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(g)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	m.StepsLeft = b - 1
	f = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, 2, c, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == f {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if J == 0 {
		p = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F != 10 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G != 1 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	m.StepsLeft = b - 1
	Fn4869(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3717(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, l, n, o, v, w, p, i, x, q, g, y, r, z, d int32
	var j, e, A, B, k, C, D, E, f, F, G, h, H, I, J, K int32
	var L, s, N, O, t, P, Q int32
	var R int64
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == 0 {
		goto e
	}
	p = o
	i = n
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&255 == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn4570(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = r
	j = r
h:
	e = l0 + x
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	m.StepsLeft = b - 1
	k = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 2, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if L != 15 {
		s = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
a:
	if d == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	t = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return Q + 28
e:
	m.StepsLeft = b - 1
	Fn3171(m, l, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
		p = w
		i = 11295328
		goto f
	}
b:
	m.StepsLeft = b
	return 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	d = q
	j = y
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	goto a
i:
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	m.StepsLeft = b - 1
	f = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, 2, c, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if e == f {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	if K == 0 {
		s = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
	goto a
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if G != 10 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H != 1 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(h)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(f))) = R
	m.StepsLeft = b - 1
	Fn4869(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3831(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, I, g, J, o, p, q, K, e, L, r, N, O, P, s int32
	var t, Q, u, k, R, S, T, U, v, h, V, w, l, x, W, y int32
	var X, Y, Z, c, z, aa, i, ab, A, B, C, j, f, D, ac, E int32
	var ad, ae, af, ag, F, ah, ai, n, aj, ak, G int32
	H = m.G0
	d = H - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch J - 8 {
	case 0:
		w = g
		goto e
	default:
		e = g
	case 2:
		goto g
	}
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = r
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if N == r {
		goto i
	}
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if s == 10 {
		goto k
	}
	u = e
	k = s
l:
	switch k {
	case 0:
		v = 8463158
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
	U = Fn656(m, k)
	a = m.M
	b = m.StepsLeft
	h = U
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.StepsLeft = b - 1
	Fn4373(m, 8456344, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = ak
p:
	m.G0 = d + 32
	m.StepsLeft = b
	return G
e:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if y == 0 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if c == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&1 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == ab {
		goto c
	}
	if z&4 == 0 {
		goto r
	}
s:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4327(m, c, ae, i)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = 0
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = 8
	q = o + p
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if K == p {
		w = q
		goto e
	}
	e = q
	goto h
i:
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	if P != 0 {
		goto b
	}
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	k = Q
	goto l
f:
	h = v
	goto d
n:
	v = 8477279
	goto f
m:
	h = 8481381
	goto d
o:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	h = T + 16
	goto d
q:
	X = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8528708, d+16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	goto b
c:
	m.StepsLeft = b - 1
	F = m.T0[y].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + ai
	if F == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = aj + 28
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A != 0 {
		goto u
	}
	B = c
v:
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	j = C
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto x
	}
	if i != j {
		goto y
	}
	E = 1
z:
	if E != 0 {
		goto c
	}
	goto s
u:
	B = A
	goto v
y:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	j = ad
	goto w
x:
	f = i
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 0
	if base.B2i32(f == D)|base.B2i32(C == f) != 0 {
		E = base.B2i32(f != D)
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f = ac
	goto A
t:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	goto b
}
func Fn3896(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, d, v, w, x, y, i, z, A, B, C, D, j, k, E int32
	var F, f, G, l, H, n, o, I, J, K, p, L, N, O, q, r int32
	var P, s, g, Q, R, S, T, t, e, U, V, W, h int32
	u = m.G0
	c = u - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 6 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if 0 <= A {
		goto g
	}
h:
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	if O == 0 {
		goto i
	}
j:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 0
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = W + 28
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	h = l1 + 28
	goto d
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B == 1 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if l&65280 != 0 {
		goto l
	}
m:
	n = c + 16
	m.StepsLeft = b - 1
	o = Fn679(m, n, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
k:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8505786, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	k = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if E == k {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = F
	goto d
a:
	m.StepsLeft = b
	return 0
l:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	goto m
n:
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + K
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	m.StepsLeft = b - 1
	Fn4547(m, n)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto o
	}
	s = d
	g = q
p:
	switch g {
	case 0:
		t = 8463158
		goto e
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	T = Fn656(m, g)
	a = m.M
	b = m.StepsLeft
	e = T
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4373(m, 8457106, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto j
o:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	g = P
	goto p
e:
	e = t
	goto b
r:
	t = 8477279
	goto e
q:
	e = 8481381
	goto b
s:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	e = S + 16
	goto b
}
func Fn3925(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, L, N, O, p, q, e, P, j, h, f, Q, R, r, S int32
	var T, s, k, t, U, u, g, v, w, x, y, z, A, B, C, D int32
	var V, W, E, l, F, G, n, X, Y, H, Z, o, aa, i, ab, ac int32
	var I, ad, J, ae, K, af, ag int32
	var ah int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N != 0 {
		goto d
	}
	p = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	q = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(P) < uint32(e) {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if W&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q + e*28
b:
	E = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(e) < uint32(E) {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 != 0 {
		goto i
	}
	H = n
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, _consts[29])) = b
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if aa&260 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if i == 0 {
		goto a
	}
	if i&1 != 0 {
		goto k
	}
	I = i
l:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ad == 1 {
		goto m
	}
	J = 11200352
n:
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	K = I + ae<<2
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if af == 3 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn140(m, b, K)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto o
	}
a:
	m.StepsLeft = c
	return Z | 1
d:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + O
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if Q&1 == 0 {
		goto p
	}
q:
	r = j << 4
	S = *(*int32)(unsafe.Add(a, uint32(h)+44))
	T = *(*int32)(unsafe.Add(a, uint32(h)+60))
	s = S + T
	if f == s {
		goto r
	}
	g = b + r
	v = 0
	w = f - j
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = g + (s-f)<<4
	y = 40
	z = g + y
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(x+y))) = A
	B = 32
	ah = *(*int64)(unsafe.Add(a, uint32(g+B)))
	*(*int64)(unsafe.Add(a, uint32(x+B))) = ah
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	C = v | A
	D = w + 1
	if D != 0 {
		g = g - 16
		v = C
		w = D
		goto s
	}
	if C&65280 == 0 {
		goto c
	}
t:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V | 524288
c:
	goto b
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R + f*28
	goto q
r:
	k = b + r + 41
	t = f - j
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if U != 0 {
		goto t
	}
	u = t + 1
	if u != 0 {
		k = k - 16
		t = u
		goto u
	}
	goto c
g:
	l = e<<4 + b + 56
	F = e - E
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	G = F + 1
	if G != 0 {
		l = l + 16
		F = G
		goto v
	}
	goto h
i:
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+n)))
	H = Y
	goto j
k:
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+i)))
	I = ac
	goto l
m:
	J = 11200356
	goto n
o:
	m.StepsLeft = c
	return 0
}
func Fn3948(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, v, c, w, f, n, o, x, y, e, p, q, z, r, g, A int32
	var B, C, D, h, E, F, i, d, G, H, j, I, J, K, k, L int32
	var s, t, N, O, P, Q, u, R, S int32
	l = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + w
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if x == l {
		goto g
	}
	e = o
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch p - 8 {
	case 0:
		r = f
		goto d
	case 1:
		goto c
	case 2:
		goto i
	default:
	}
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3389(m, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return S + 28
g:
	m.StepsLeft = b - 1
	Fn3171(m, n, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = 11295328
		goto h
	}
a:
	m.StepsLeft = b
	return 0
e:
	G = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	m.StepsLeft = b - 1
	j = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, i, 2, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3940(m, g, i, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	if d == 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P&64 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	u = Q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	h = Fn4567(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h != 0 {
		i = h
		d = h
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A != 6 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	i = B
	d = 0
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if z != 8 {
		goto c
	}
	r = q + 8
	goto d
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if J == 15 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto m
	}
	t = 0
n:
	m.StepsLeft = b - 1
	Fn3505(m, j, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
l:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 1
	goto f
m:
	L = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if L&33554431 != 0 {
		goto o
	}
	s = 0
p:
	t = s
	goto n
o:
	s = k
	goto p
}
func Fn3954(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, l, F, G, c, H, I, h, J, n, K, o, L, N, O, P int32
	var e, Q, p, q, i, j, r, s, R, S, t, f, u, g, v, d int32
	var T, k, U, w, V, x, W, X, Y, Z, y, aa, z, A, ab, B int32
	var ac, C, D, ad, ae int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F != 8 {
		d = 0
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	c = Fn3118(m, 0, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	e = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if c == e {
		d = 1
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Q&1 != 0 {
		goto h
	}
	t = e
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(f == c)
	if f == c {
		g = u
		goto b
	}
	if f != 0 {
		t = f
		goto i
	}
	g = u
b:
	v = g
j:
	d = v
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if U == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	x = V - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	if Y == 0 {
		goto k
	}
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Z
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if y != 18 {
		goto m
	}
	if d != 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if ab != 1 {
		C = A
		goto e
	}
	D = A
o:
	m.StepsLeft = b - 1
	ad = Fn3194(m, l0, D)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		m.StepsLeft = b
		return ad
	}
a:
	m.StepsLeft = b
	return 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if J == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4546(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
	goto l
h:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto p
	}
	q = p + 1
	i = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = q - 1
	r = 0
	s = base.B2i32(j != r)
	if j == r {
		g = s
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+288))
	S = *(*int32)(unsafe.Add(a, uint32(R+i)))
	if S != c {
		q = j
		i = i + 4
		goto q
	}
	g = s
	goto b
p:
	v = 0
	goto j
e:
	m.StepsLeft = b
	return C
r:
	if d == 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if ac == 1 {
		D = B
		goto o
	}
	C = B
	goto e
m:
	if y == 34 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto t
	}
	z = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = z
	m.StepsLeft = b
	return l1 + 28
t:
	z = 3
	goto u
n:
	m.StepsLeft = b
	return l1 + 56
s:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3975(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, v, w, f, x, c, h, i, y, j, z, A, B, C, D int32
	var E, k, F, d, G, g, H, l, I, n, J, K, L, N, o, O int32
	var p, q, P, r, Q, s, t, R, S int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 6 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn4567(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		d = 1
		goto f
	}
	c = f
	h = f
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = y & 1
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+40))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, h, j, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	k = E - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	d = base.B2i32(j == B)
f:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if H == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4546(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	if L != 0 {
		goto h
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if o != 18 {
		goto i
	}
	if d == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if P != 1 {
		s = q
		goto d
	}
	t = q
k:
	m.StepsLeft = b - 1
	R = Fn3194(m, l0, t)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b
	return R
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	h = w
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N
d:
	m.StepsLeft = b
	return s
l:
	if d != 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if Q == 1 {
		t = r
		goto k
	}
	s = r
	goto d
i:
	if o == 34 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto n
	}
	p = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = p
	m.StepsLeft = b
	return l1 + 28
n:
	p = 2
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3996(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, e, z, f, q, r, A, B, C, D, g, h, E, s, t int32
	var F, G, H, I, i, j, J, u, K, k, L, N, v, O, l, P int32
	var d, n, Q, o, w, x, p int32
	y = m.G0
	c = y - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if f == 0 {
		goto e
	}
	switch e - 2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + D
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if E&64 == 0 {
		d = h
		n = g
		goto a
	}
	o = g
b:
	w = o
	x = 6
h:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	p = l1 + 28
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if e == 2 {
		goto i
	}
	q = 8518138
j:
	if e == 1 {
		goto k
	}
	r = q
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8484519, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = C
	goto c
i:
	q = 8404732
	goto j
k:
	r = 8475289
	goto l
d:
	m.StepsLeft = b
	return 0
a:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
	w = n
	x = 262
	goto h
g:
	u = l0 + 16
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L == 8 {
		goto m
	}
	v = u
n:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	l = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if P&64 != 0 {
		o = k
		goto b
	}
	d = l
	n = k
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + I
	j = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if J&64 != 0 {
		o = i
		goto b
	}
	d = j
	n = i
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = 0
	m.StepsLeft = b - 1
	Fn4371(m, t, 8404610, t)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = H
	goto c
m:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	v = N + 16
	goto n
}
func Fn4001(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4547(m, b+56)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4547(m, b+72)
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
	s = Fn4002(m, l0, l1)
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
	Fn4365(m, 8, 8494935, 0)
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
func Fn4051(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, i, v, w, x, j, y, k, e, z, g, A, B, C int32
	var D, E, F, G, H, l, I, n, d, o, p, q, J, h, r, K int32
	var f, L, s, N, O int32
	var P int64
	_ = E
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = u & -4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if v != 1 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch w {
	case 0:
		goto f
	case 1:
		goto d
	default:
	}
a:
	m.StepsLeft = b - 1
	l = Fn3169(m, c+12, i, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if l != 0 {
		goto g
	}
	n = 11295328
h:
	d = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o&65280 == 0 {
		f = d
		goto e
	}
	if o&255 == 10 {
		goto i
	}
	h = d
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
	f = h
e:
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + L
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(s))) = P
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return O + 28
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = y + i
	e = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if e == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z != 0 {
		d = e
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(k+8)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if A&33554431 == 0 {
		d = e
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	E = Fn4664(m, D, c+12, c+8, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8451884, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	d = 11295328
	goto c
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = 1
	if uint32(j) < uint32(x&15-j) {
		goto a
	}
	goto d
b:
	m.StepsLeft = b
	return 0
g:
	n = l
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = p + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if J == 0 {
		f = q
		goto e
	}
	h = q
	goto j
}
func Fn4056(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, g, D, k, E, F, G, l, H, n, o, p, q, I, r, c int32
	var d, J, s, K, h, L, N, O, P, Q, i, t, u, R, v, w int32
	var x, S, j, y, T, e, U, z, f, V, W, A, B, X int32
	var Y int64
	C = m.G0
	g = C - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = D & -4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if E != 1 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch F {
	case 0:
		goto i
	case 1:
		goto c
	default:
	}
a:
	p = g + 12
	m.StepsLeft = b - 1
	q = Fn3169(m, p, k, 5, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	if q != 0 {
		r = p
		c = q
		goto e
	}
	f = 11295328
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V))) = f
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = W
	B = 12
j:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = B
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return X + 28
e:
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if J&28 == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[150]))
	if s == 0 {
		goto k
	}
	h = s
l:
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h == L {
		goto m
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if N&8 == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+32))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	m.StepsLeft = b - 1
	Q = Fn4293(m, P, h)
	a = m.M
	b = m.StepsLeft
	i = Q
g:
	if i != 0 {
		goto f
	}
	t = 11295328
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 0 {
		f = t
		goto b
	}
	if u != 8 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v&65280 == 0 {
		e = c
		goto h
	}
	if v&255 == 10 {
		goto p
	}
	j = c
q:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
	e = j
h:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+z))) = Y
	A = z
	B = U
	goto j
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = H + k
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if o == 0 {
		goto a
	}
	r = n + 8
	c = o
	goto e
i:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = 1
	if uint32(l) < uint32(G&15-l) {
		goto a
	}
	goto c
d:
	m.StepsLeft = b
	return 0
f:
	f = c
	goto b
k:
	m.StepsLeft = b - 1
	K = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	h = K
	goto l
m:
	i = 1
	goto g
n:
	i = 0
	goto g
o:
	m.StepsLeft = b - 1
	Fn3137(m, d, 8392687)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	f = t
	goto b
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = w + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if S == 0 {
		e = x
		goto h
	}
	j = x
	goto q
}
func Fn4117(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, j, d, e, f, r, s, g, k, t, u, c, v, w, x, h int32
	var y, l, z, n, A, B, C, D, E, F, G, H, I, i, J, o int32
	var K, p, L, N, O, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if e&6 != 0 {
		goto f
	}
	if e != 8 {
		goto g
	}
	g = l0 + d
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3623(m, d, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = 11295328
a:
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if v != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, _consts[151]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<2)))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32))(m, j, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if H&6 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if J == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	p = K - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4546(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
c:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if O == 1 {
		goto j
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q + 28
f:
	if e == 2 {
		goto k
	}
	f = l0 + d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if r != 10 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	c = s + 8
	goto a
k:
	c = l0 + d
	goto a
g:
	if e != 1 {
		c = 0
		goto a
	}
	c = d
	goto a
h:
	if k != 10 {
		c = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	c = t + 8
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if y == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4546(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return C
j:
	m.StepsLeft = b - 1
	Fn3180(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn4239(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, B, g, C, n, o, D, p, E, q, F, j, G, d, e, H int32
	var I, J, r, K, s, L, t, u, h, N, O, k, f, v, w, x int32
	var P, l, y, Q, i, R, z, S, T, U, V, W, A int32
	var X int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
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
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 1 {
		goto j
	}
	q = 0
k:
	m.StepsLeft = b - 1
	Fn3661(m, p, c+q, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = W
l:
	m.StepsLeft = b
	return A + 28
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G == 4 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3657(m, j, c, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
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
j:
	q = 16
	goto k
a:
	m.StepsLeft = b
	return 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3155(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
m:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if H&4 != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = s + (L|d)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == -1 {
		goto p
	}
	h = u + s
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d == N {
		goto q
	}
r:
	t = h + 12
	goto o
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if v&65280 == 0 {
		i = f
		goto f
	}
	if v&255 == 10 {
		goto s
	}
	l = f
t:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
	i = l
f:
	X = *(*int64)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + R
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(z))) = X
	A = l1
	goto l
n:
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(I) <= uint32(d) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = J + d<<4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if K != 0 {
		f = r
		goto e
	}
	goto b
u:
	if k == 0 {
		goto b
	}
	f = k
	goto e
g:
	goto u
p:
	k = 0
	goto g
q:
	O = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if O == 0 {
		k = h
		goto g
	}
	goto r
s:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = w + 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if P == 0 {
		i = x
		goto f
	}
	l = x
	goto t
}
func Fn4252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, c, p, q, i, g, r, s, j, t, u, v, w, x, y int32
	var z, k, A, B, C, D, E, F, G, e int32
	var f, l, h, n float64
	o = m.G0
	d = o - 16
	m.G0 = d
	c = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch p {
	case 0:
		goto f
	case 1, 2, 3:
		goto c
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	default:
	case 10:
		goto j
	}
	m.StepsLeft = a - 1
	Fn3163(m, c, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
j:
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	c = F + 8
	goto e
c:
	m.StepsLeft = a - 1
	Fn4365(m, 2, 8507241, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn4559(m, c, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
	goto b
f:
	m.StepsLeft = a - 1
	Fn3164(m, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
h:
	k = 0
	m.StepsLeft = a - 1
	Fn4365(m, 2, 8507241, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(b, uint32(c)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(f)&9223372036854775807) {
		e = k
		goto b
	}
	if base.F64_lt(f, float64(-2.147483648e+09))|base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto k
	}
	e = base.I32_trunc_sat_f64_s(f)
	goto b
i:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d)+11)) = uint8(i)
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	r = int32(*(*int8)(unsafe.Add(b, uint32(g)+16)))
	if 57 < r {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(g)+12))
	j = 0
	m.StepsLeft = a - 1
	t = Fn4553(m, g+16, s, d+12, j, 1, j, d+11)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 4 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d)+11)))
	if base.B2i32(l1 == 5)|base.B2i32(v != 1) == 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = y
	goto b
g:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	e = q
	goto b
d:
	m.StepsLeft = a - 1
	Fn3163(m, c, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		e = i
		goto b
	}
a:
	m.StepsLeft = a
	return 0
l:
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(d))) = w
	m.StepsLeft = a - 1
	Fn4365(m, 2, 8575782, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto m
k:
	l = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), l)), f)
	if base.F64_lt(h, float64(0)) != 0 {
		goto n
	}
	n = h
o:
	e = base.I32_trunc_sat_f64_u(n)
	goto b
n:
	n = base.F64_add(base.F64_ceil(h), l)
	goto o
}
func Fn4261(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, D, d, E, F, G, k, H, l, I, n, o, f, J, K, g int32
	var p, e, q, L, N, h, i, O, r, P, s, Q, R, S, T, U int32
	var V, W, X, t, u, v, w, j, Y, x, Z, c, y, aa, ab, ac int32
	var z, ad, A, ae, af, B, ag, ah int32
	_, _ = D, T
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if C&128 != 0 {
		goto e
	}
f:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 1073741824 <= uint32(V) {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn4258(m, l0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = l0 + 32
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(b, uint32(u)+24))
	if v != 0 {
		goto i
	}
	c = t
	y = u
j:
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(y)+19)))
	if aa&64 == 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch ab - 6 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	m.StepsLeft = a
	return
e:
	D = 11296504
	d = int32(uint32(l0) >> 3)
	E = int32(*(*uint8)(unsafe.Add(b, _consts[152])))
	if E&4 != 0 {
		goto m
	}
	l = *(*int32)(unsafe.Add(b, _consts[153]))
	I = *(*int32)(unsafe.Add(b, _consts[154]))
	n = l + (I|d)<<2
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o == -1 {
		goto c
	}
	f = o + l
	J = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if d == J {
		goto o
	}
p:
	n = f + 12
	goto n
q:
	if g != 0 {
		goto r
	}
s:
	goto f
d:
	goto q
c:
	g = 0
	goto d
m:
	F = *(*int32)(unsafe.Add(b, _consts[155]))
	if uint32(F) <= uint32(d) {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, _consts[153]))
	k = G + d<<4
	H = int32(*(*uint8)(unsafe.Add(b, uint32(k)+8)))
	if H != 0 {
		g = k
		goto d
	}
	goto c
o:
	K = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if K == 0 {
		g = f
		goto d
	}
	goto p
r:
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	e = p & -4
	q = p & 3
	if q == 2 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn4497(m, e, q, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
u:
	m.StepsLeft = a - 1
	T = Fn4462(m, 11296504, d)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto s
t:
	L = *(*int32)(unsafe.Add(b, uint32(e)+20))
	N = *(*int32)(unsafe.Add(b, uint32(e)+16))
	h = N
	i = L * 24
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn4463(m, e)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4870(m, e)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto u
w:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(h+8))))
	if O != 0 {
		goto x
	}
y:
	s = 24
	h = h + s
	i = i - s
	goto v
x:
	r = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn4497(m, r&-4, r&3, l0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto y
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn4275(m, l0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto h
i:
	w = v << 4
	j = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn4259(m, l0, l0+j+32)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = j + 16
	if w != x {
		j = x
		goto z
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = t + w
	y = Z
	goto j
l:
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4463(m, B)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4870(m, B)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
k:
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(c)+9)))
	if ac == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	ad = *(*int32)(unsafe.Add(b, uint32(z)))
	A = ad - 1
	*(*int32)(unsafe.Add(b, uint32(z))) = A
	if A != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4827(m, ae)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn4267(m *base.Module, l0 int32) int32 {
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
	e = Fn4263(m, W)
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
	Fn4265(m, e, l0)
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
	s = Fn4475(m, 11295964, G)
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
	c = Fn4263(m, g)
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
	T = Fn707(m, d, S)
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
	B = Fn4279(m, l0)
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
	E = Fn4267(m, l0)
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
	l = Fn4853(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.MemoryCopy(m, l, f, int32(48))
	K = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	L = Fn4267(m, K)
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
	Fn4278(m, c, l)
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
func Fn4280(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, j, k, h, i, q, r, d, s, e, t, u, l, v, w int32
	var x, y, z, c, A, B, n, C, D, E, o, F, G, H, p, I int32
	var J int32
	var K, L int64
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if j == f {
		goto e
	}
	k = j
	h = f
	i = f
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k <= h {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+184))
	d = *(*int32)(unsafe.Add(a, uint32(r+i)))
	if d == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	e = l0 + 32 + (s-32)&-16
	m.StepsLeft = b - 1
	Fn4259(m, l0, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	l = l1 + (u-32)&-16
	K = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e))) = L
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v != 10 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if w&33554431 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn3172(m, x+24, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	k = z
	h = h + 1
	i = i + 4
	goto g
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l2 != 0 {
		goto i
	}
	if c == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4465(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J | -2147483648
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn4827(m, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
i:
	if c != l2 {
		goto j
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4465(m, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
j:
	if c == 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4465(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	goto b
}
func Fn4284(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, f, v, h, w, x, y, i, j, z, A, g, o, B, p int32
	var C, D, q, c, d, r, s, E, e, F, G, H, I, J, K, L int32
	var t, N, u, O, P, Q, R, S, k int32
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n != 0 {
		k = n
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	h = Fn4409(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	x = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if x == 0 {
		k = h
		goto a
	}
	m.StepsLeft = b - 1
	Fn4417(m, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	i = l
	j = l
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if i < z {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = S
a:
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b
	return 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(f)+184))
	g = *(*int32)(unsafe.Add(a, uint32(A+j)))
	if g != 0 {
		goto e
	}
f:
	i = i + 1
	j = j + 4
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o)+8)))
	if B == 0 {
		goto g
	}
	q = o
h:
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r + 1
	s = r * 24
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = s + E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + q
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G & -17
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 == 0 {
		goto j
	}
k:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.StepsLeft = b - 1
		L = Fn4387(m, c+16, K)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = (t | N) << 2
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(u+O)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(Q+u))) = s
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R + 1
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C | 32
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	q = D
	goto h
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
	goto k
}
func Fn4285(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, v, c, w, x, y, i, j, z, A, k, B, h, n, o int32
	var C, p, e, D, q, E, d, r, s, F, f, G, H, I, J, K int32
	var L, N, O, t, P, u, Q, R, S, T int32
	var U int64
	l = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(g)+24))
	m.StepsLeft = b - 1
	c = Fn4409(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4417(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = l
	j = l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if z <= i {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+184))
	k = *(*int32)(unsafe.Add(a, uint32(A+j)))
	if k == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	h = l0 + B
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if n != 10 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C == 1 {
		goto f
	}
	p = h
g:
	e = p
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if D != 0 {
		goto i
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(k)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r + 1
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	s = r * 24
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = s + F
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(f))) = U
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I & -17
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 == 0 {
		goto l
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(d)+12))
		m.StepsLeft = b - 1
		O = Fn4387(m, d+16, N)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = (t | P) << 2
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = *(*int32)(unsafe.Add(a, uint32(u+Q)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(S+u))) = s
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T + 1
c:
	i = i + 1
	j = j + 4
	goto d
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return c
e:
	if n != 0 {
		e = h
		goto h
	}
	goto c
f:
	p = o + 8
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	goto j
l:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	goto m
}
func Fn4315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, j, e, p, q, r, f, s, t, k, u, v, w, x, d int32
	var l, y, z, h, i, n, A, B, C, D, E, F, G, g int32
	var H, I int64
	o = m.G0
	c = o - 32
	m.G0 = c
	if l2 != 18 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
g:
	g = 0
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
f:
	j = -1
	if l2 != 6 {
		g = j
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(e)+224))
	if p == 0 {
		g = j
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	r = *(*int32)(unsafe.Add(a, uint32(e)+224))
	f = 0
	m.StepsLeft = b - 1
	Fn3107(m, r, l0, e, c+16, f, f, f, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = t - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	if k == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch x - 6 {
	case 0:
		goto b
	default:
	case 4:
		goto i
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if E == 0 {
		goto j
	}
e:
	g = -1
	goto c
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn4270(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
b:
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = I
	goto g
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l - 1
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	n = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	if n&65280 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	goto b
k:
	H = *(*int64)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	m.StepsLeft = b - 1
	Fn4869(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8478493, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4340(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, h, r, i, d, s, t, u, v, w, x, y, j, z, k, l int32
	var A, B, n, C, D, f, E, F, G, g, H, I, J, K, L, o int32
	var N, p, O, P, Q, R, S, T, U, e, V, W, c int32
	q = m.G0
	h = q - 16
	m.G0 = h
	switch l1 - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2, 3, 4:
		goto d
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(r)+80))
	if i == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, h+12)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if d == 0 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if t != 0 {
		c = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	c = d
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
c:
	c = 0
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(K) < 1073741824 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	o = Fn4475(m, 11295964, L)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	p = N
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p)+40)))
	if O&8 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	P = Fn4287(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = P
k:
	if e == 0 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if V&64 != 0 {
		c = e
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
	c = e
	goto a
g:
	m.StepsLeft = b - 1
	g = Fn4287(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if g == 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if I&64 != 0 {
		c = g
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	c = g
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+280))
	if x != 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+56))
	m.StepsLeft = b - 1
	f = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if F&64 != 0 {
		c = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	c = f
	goto a
b:
	m.StepsLeft = b
	return 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(y) < 1073741824 {
		k = l0
		goto f
	}
	m.StepsLeft = b - 1
	j = Fn4279(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if j != 0 {
		k = j
		goto f
	}
	n = 10215564
m:
	c = n
	goto a
f:
	l = 0
	m.StepsLeft = b - 1
	A = Fn102(m, k, l, l, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	n = A
	goto m
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+56))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	e = T
	goto k
i:
	p = 0
	goto j
}
func Fn4370(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, k, l, i, j, n, t, c, e, o, u, p, v, f, q, w int32
	var r, x, d, y, z, A, B, C, g, D, s, E, F, G int32
	h = 0
	k = *(*int32)(unsafe.Add(a, _consts[156]))
	if k == h {
		goto d
	}
	l = k
	i = h
	j = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, _consts[157]))
	if uint32(l) <= uint32(i) {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(n+j)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	p = u - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	r = w - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto c
	}
	if q&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, _consts[158]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c&-2097152)))
	if d == B {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4824(m, 8502842)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn4827(m, n)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, _consts[157])) = 0
		*(*int64)(unsafe.Add(a, _consts[156])) = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
e:
	G = *(*int32)(unsafe.Add(a, _consts[156]))
	l = G
	i = i + 1
	j = j + 4
	goto f
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)+212))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
l:
	m.StepsLeft = b - 1
	Fn4824(m, 8569732)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C - 16
	g = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c == g {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D ^ (c + 12 ^ (base.I32_rotr(g, int32(24))&s | base.I32_rotr(g&s, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	goto e
}
func Fn4414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	N = Fn4873(m, k)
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
	y = Fn4873(m, i)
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
	q = Fn4825(m, g<<4|8)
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
	u = Fn4859(m)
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
	s = Fn4884(m, 136)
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
	w = Fn4884(m, i)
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
	D = Fn4825(m, d<<5)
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
	H = Fn4862(m)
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
	F = Fn4884(m, 256)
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
	K = Fn4884(m, k)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
	goto e
}
func Fn4429(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, p, q, A, c, h, i, B, j, C, e, r, D, E, s, t int32
	var f, F, k, u, v, G, H, g, l, n, d, I, o, w, x, y int32
	z = *(*int32)(unsafe.Add(a, _consts[159]))
	p = *(*int32)(unsafe.Add(a, _consts[160]))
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
	E = *(*int32)(unsafe.Add(a, _consts[159]))
	s = E*12 + 96
	t = *(*int32)(unsafe.Add(a, _consts[160]))
	if t == 11296124 {
		goto g
	}
	m.StepsLeft = b - 1
	v = Fn4874(m, t, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = v
	H = *(*int32)(unsafe.Add(a, _consts[159]))
	g = H
	l = v
b:
	*(*int32)(unsafe.Add(a, _consts[159])) = g + 8
	n = 12
	d = l + g*n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	base.MemoryFill(m, d+n, int32(0), int32(84))
	I = *(*int32)(unsafe.Add(a, _consts[160]))
	o = base.I32_div_s(d-I, n)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	w = o
	x = o + 1
h:
	*(*int32)(unsafe.Add(a, _consts[161])) = x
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
	C = *(*int32)(unsafe.Add(a, _consts[160]))
	e = base.I32_div_s(0-(C+i), int32(12))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	r = e + 1
	D = *(*int32)(unsafe.Add(a, _consts[161]))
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
	f = Fn4873(m, s)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = f
	k = *(*int32)(unsafe.Add(a, _consts[159]))
	u = k * 12
	if u == 0 {
		g = k
		l = f
		goto b
	}
	base.MemoryCopy(m, f, int32(11296124), u)
	g = k
	l = f
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn4442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, r, J, K, g, s, L, t, h, u, d, e, N, i int32
	var O, j, k, l, v, w, x, n, y, o, z, p, A, P, Q, R int32
	var S, T, U, V, W, X, B, q, Y, C, D, c, E, Z, F, aa int32
	var f int32
	_, _, _ = J, P, T
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r&12 != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(g+(s|L)<<2)))
	if t == -1 {
		goto a
	}
	h = t + g
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if u == l1 {
		f = h
		goto b
	}
	d = h
	e = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(N != s) != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != O {
		goto d
	}
	j = 0
	if i == j {
		o = j
		goto e
	}
	k = e + 16
	l = l1 + 16
	v = i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if w == x {
		goto l
	}
	o = w - x
e:
	if o == 0 {
		f = d
		goto b
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == -1 {
		goto a
	}
	p = z + g
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A != l1 {
		d = p
		e = A
		goto j
	}
	f = p
b:
	m.StepsLeft = b
	return f
g:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	I = Fn4387(m, l1+16, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto h
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if V&64 == 0 {
		goto m
	}
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + q
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Y + q
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = B * 24
	c = C + D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = C + (E|Z)<<2
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	f = c
	goto b
a:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(R) < uint32(S) {
		goto c
	}
	m.StepsLeft = b - 1
	T = Fn4440(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	goto c
o:
	m.StepsLeft = b - 1
	P = Fn4419(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	goto a
i:
	if r&8 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	J = Fn4418(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto c
	}
f:
	m.StepsLeft = b
	return 0
l:
	n = 1
	y = v - n
	if y != 0 {
		k = k + n
		l = l + n
		v = y
		goto k
	}
	o = j
	goto e
m:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X & -17
	goto n
}
func Fn4493(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, A, B, r, h, i, j, C, D, k, E, F, G, s, H, I int32
	var J, c, l, e, t, K, L, N, u, v, f, w, O, d, P, Q int32
	var R, n, x, o, S, y, T, g, z, U, p, V, W int32
	_ = V
	q = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A&4 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = B * 24
	i = r + 20
	j = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto h
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if E&64 == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return l0
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	s = Fn4409(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = J
	l = I
	e = q
	t = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if K&4 != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = N
	v = e
	f = L
	w = c + 24
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O != 0 {
		goto o
	}
c:
	c = w
	l = l - 1
	e = v
	t = f
	goto k
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if C != 0 {
		goto p
	}
q:
	k = 24
	h = h - k
	i = i + k
	j = j + k
	goto g
p:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D == 0 {
		goto b
	}
	goto q
i:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + 1
	goto j
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b
	return s
m:
	u = e
	v = e + 1
	f = t
	w = c + 16
	goto n
o:
	if f != 0 {
		n = f
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn4564(m, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		n = d
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R - 1
	n = d
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x&65280 == 0 {
		p = c
		goto e
	}
	if x&255 != 10 {
		g = c
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if S != 1 {
		g = c
		goto f
	}
	y = o + 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if T == 0 {
		p = y
		goto e
	}
	g = y
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	p = g
e:
	m.StepsLeft = b - 1
	V = Fn4437(m, s, n, p)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4520(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, j, A, B, C, D, E, e, k, F, G, H, I, l, J int32
	var K, c, q, n, L, N, r, s, h, O, o, p, t, u, f, i int32
	var P, Q, v, g, R, S, T, U, V, W, w, X, Y, Z, aa, x int32
	var y int32
	_, _, _, _ = N, S, U, Z
	z = m.G0
	d = z - 16
	m.G0 = d
	if l1 != 0 {
		y = 0
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	m.StepsLeft = b - 1
	Fn4405(m, j, B, 131, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	E = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	e = E
	k = D * 24
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		y = j
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if F != 0 {
		goto g
	}
h:
	x = 24
	e = e + x
	k = k - x
	goto f
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return y
a:
	m.StepsLeft = b
	return 0
g:
	G = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	H = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	l = G << 3
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	n = int32(*(*int8)(unsafe.Add(a, _consts[162])))
	if 57 < n {
		goto c
	}
	if n <= 47 {
		goto i
	}
j:
	N = 8393087
	r = 3
	s = c + 28
	h = 0
	O = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	o = base.B2i32(O == 45)
	p = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[162]))))
	if base.B2i32(p == 48)&1 != 0 {
		g = h
		goto b
	}
	t = r - o
	u = 10
	if base.B2i32(u < t)|base.B2i32(t == u)&base.B2i32(51 <= p) != 0 {
		g = h
		goto b
	}
	f = p - 48
	i = o + 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	if r == i {
		goto l
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[162]))))
	v = (Q - 48) & 255
	if 9 < uint32(v) {
		g = h
		goto b
	}
	f = f*10 + v
	i = i + 1
	goto k
e:
	m.G0 = c + 32
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if W != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn717(m, d, 8478871, 5, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn4452(m, j, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
c:
	m.StepsLeft = b - 1
	U = Fn4444(m, q, 8393087, 3, c+8)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
i:
	if n != 45 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if uint32((L-58)&255) < 246 {
		goto c
	}
	goto j
o:
	if g == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	S = Fn4453(m, q, R, c+8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
b:
	goto o
l:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	if P == 45 {
		goto p
	}
	if f < 0 {
		g = h
		goto b
	}
q:
	g = 1
	goto b
p:
	if f-1 < 0 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0 - f
	goto q
m:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
	goto n
}
func Fn4577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, e, l, n, c, o, p, d, q, r, s, t, u, h, v int32
	var w, x, y, z, i, A, B, C, D, E, F, G, H, I, J, K int32
	var j, L, N, O, f int32
	var P, Q int64
	_ = N
	g = 0
	k = m.G0
	e = k - 32
	m.G0 = e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l == 10 {
		goto g
	}
	c = l1
h:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if o == 10 {
		goto i
	}
	d = l2
j:
	m.StepsLeft = b - 1
	q = Fn4578(m, l0, c, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		f = g
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 8 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	h = *(*int32)(unsafe.Add(a, uint32(u)+92))
	if h == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	v = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12, l0, c, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	f = g
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return f
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = n + 8
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = p + 8
	goto j
a:
	m.StepsLeft = b
	return 0
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C&254 == 4 {
		goto k
	}
	m.StepsLeft = b - 1
	E = Fn4573(m, c, e+16)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto l
	}
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G&254 == 4 {
		goto n
	}
	m.StepsLeft = b - 1
	I = Fn4573(m, d, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto e
	}
l:
	m.StepsLeft = b - 1
	Fn4574(m, 8566968, c, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = -1
	if l0 == c {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = j
	goto b
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 8 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	i = *(*int32)(unsafe.Add(a, uint32(z)+92))
	if i == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	A = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12, l0, c, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		f = g
		goto b
	}
	goto c
e:
	if l0 == c {
		goto o
	}
f:
	m.StepsLeft = b - 1
	N = Fn4578(m, l0, e+16, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = g
	goto b
k:
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
	goto m
n:
	Q = *(*int64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	goto e
o:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	W = Fn4403(m, l4, l0)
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
	k = Fn4873(m, j&-8+24)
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
	aQ = Fn4702(m, l0)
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
	ah = *(*int32)(unsafe.Add(a, _consts[164]))
	if ah == 0 {
		goto c
	}
	L = K - d
	m.StepsLeft = b - 1
	N = Fn4401(m, ah, d, L)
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
	aN = Fn4753(m, N+16, aL, d+L+1, aM+(L^-1))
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
	aw = Fn6380(m, o+16, l0+16, T)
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
	ar = Fn4386(m, l0)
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
func Fn4789(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, V, W, X, Y, c, q, r, s, l, t, Z, aa, ab, h int32
	var n, u, ac, v, ad, ae, af, j, w, x, ag, y, ah, z, e, ai int32
	var A, aj, ak, B, al, am, C, D, an, ao, E, ap, aq, ar, as, at int32
	var F, au, av, G, f, H, I, J, o, K, aw, ax, ay, i, p, L int32
	var az, N, aA, aB, aC, k, O, P, aD, Q, aE, R, g, aF, S, aG int32
	var aH, T, aI, aJ, aK int32
	U = m.G0
	d = U - 32
	m.G0 = d
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if V != 64 {
		goto e
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if as == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+260))
	o = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if H == o {
		goto g
	}
	i = H
	p = I
h:
	L = *(*int32)(unsafe.Add(a, uint32(p)+264))
	az = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if az == i {
		goto i
	}
	k = i
	O = p
j:
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if aD != k {
		goto k
	}
	Q = 16
	m.StepsLeft = b - 1
	aE = Fn4594(m, f+Q, k, P+Q, k)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto l
	}
	R = 3
m:
	g = R
c:
	if g == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4774(m, g)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2 | g
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8487158, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn4711(m, d+8, l1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if X == 1 {
		goto p
	}
	m.StepsLeft = b - 1
	aq = Fn4673(m, l0, 109, 0, d+8)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		*(*int32)(unsafe.Add(a, uint32(aq)+4)) = l2
		goto b
	}
a:
	m.StepsLeft = b
	return
p:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if Y != 6 {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+260))
	l = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if q == l {
		goto q
	}
	h = q
	n = r
r:
	u = *(*int32)(unsafe.Add(a, uint32(n)+264))
	ac = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ac == h {
		goto s
	}
	j = h
	w = n
t:
	x = *(*int32)(unsafe.Add(a, uint32(w)+84))
	ag = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ag != j {
		goto u
	}
	y = 16
	m.StepsLeft = b - 1
	ah = Fn4594(m, c+y, j, x+y, j)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto v
	}
	z = 3
w:
	e = z
d:
	if e == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4774(m, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(am)
	C = l2 | e
	D = 8
y:
	*(*int32)(unsafe.Add(a, uint32(D+l0))) = C
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if an&64 != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ao - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
q:
	t = 16
	m.StepsLeft = b - 1
	Z = Fn4594(m, c+t, l, s+t, l)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[0]))
		ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
		h = ab
		n = aa
		goto r
	}
	e = 1
	goto d
s:
	v = 16
	m.StepsLeft = b - 1
	ad = Fn4594(m, c+v, h, u+v, h)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		ae = *(*int32)(unsafe.Add(a, _consts[0]))
		af = *(*int32)(unsafe.Add(a, uint32(c)+12))
		j = af
		w = ae
		goto t
	}
	e = 2
	goto d
u:
	e = 0
	goto d
v:
	z = 0
	goto w
x:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ai)
	m.StepsLeft = b - 1
	A = Fn4760(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if ak&64 != 0 {
		goto z
	}
	B = 262
A:
	C = B
	D = 16
	goto y
z:
	B = 6
	goto A
f:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(at)
	m.StepsLeft = b - 1
	F = Fn4691(m, l1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	av = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if av&64 != 0 {
		goto B
	}
	G = 262
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	goto b
B:
	G = 6
	goto C
g:
	K = 16
	m.StepsLeft = b - 1
	aw = Fn4594(m, f+K, o, J+K, o)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		ax = *(*int32)(unsafe.Add(a, _consts[0]))
		ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
		i = ay
		p = ax
		goto h
	}
	g = 1
	goto c
i:
	N = 16
	m.StepsLeft = b - 1
	aA = Fn4594(m, f+N, i, L+N, i)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		aB = *(*int32)(unsafe.Add(a, _consts[0]))
		aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
		k = aC
		O = aB
		goto j
	}
	g = 2
	goto c
k:
	g = 0
	goto c
l:
	R = 0
	goto m
n:
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aF)
	m.StepsLeft = b - 1
	S = Fn4691(m, l1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	aH = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aH&64 != 0 {
		goto D
	}
	T = 262
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	goto b
D:
	T = 6
	goto E
}
func Fn4793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, f, g, F, c, G, H, h, i, o, p, q, j, r, s int32
	var I, J, k, l, t, u, v, n, w, x, y, d, z, K, L, N int32
	var O, P, A, B, C, Q, R, S, T, U, D, V, W, X int32
	E = m.G0
	e = E - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	m.StepsLeft = b - 1
	c = Fn4689(m, g, F, e+15)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H == 24 {
		goto e
	}
f:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if I == 2 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if J != 24 {
		goto b
	}
	k = g + 16
	l = 10217216
	t = 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u == v {
		goto h
	}
	x = u - v
i:
	if x != 0 {
		goto b
	}
j:
	y = 11295172
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if d == 0 {
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if z != 132 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B == 0 {
		goto b
	}
	y = d + 8 + B<<2
	goto k
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto a
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	m.StepsLeft = b - 1
	Q = Fn4690(m, l0+8, c, C)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, _consts[165]))
	m.StepsLeft = b - 1
	Fn4797(m, l0, c, (C^-1)&base.B2i32(V != 0), l2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
e:
	h = c + 16
	i = 10217216
	o = 24
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if p == q {
		goto o
	}
	s = p - q
p:
	if s == 0 {
		goto j
	}
	goto f
o:
	j = 1
	r = o - j
	if r != 0 {
		h = h + j
		i = i + j
		o = r
		goto n
	}
	s = 0
	goto p
h:
	n = 1
	w = t - n
	if w != 0 {
		k = k + n
		l = l + n
		t = w
		goto g
	}
	x = 0
	goto i
l:
	if z != 281 {
		goto b
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O&64 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	A = P - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	goto d
m:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	D = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn4844(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, A, n, o, d, e, h, p, i, q, r, B, j, s, t, u int32
	var f, k, C, v, D, w, x, E, F, G, H, I, J, g, l, y int32
	var K, L, N, z, O, P int32
	c = *(*int32)(unsafe.Add(a, _consts[158]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+232)))
	n = A << 1
	if uint32(l0) <= uint32(n^-1) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4824(m, 8452889)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn4824(m, 8502842)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = 8
	d = l0 + n
	if uint32(d) <= uint32(o) {
		goto e
	}
	e = d
f:
	if uint32(d) <= 3072 {
		goto g
	}
	if uint32(d) <= 2093056 {
		goto h
	}
	m.StepsLeft = b - 1
	I = Fn4839(m, c, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = I
b:
	if g == 0 {
		z = 0
		goto i
	}
	l = g
j:
	y = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+228)))
	if base.B2i32(d == y)|base.B2i32(K != 1) == y {
		goto k
	}
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+232)))
	z = l + N
i:
	m.StepsLeft = b
	return z
e:
	e = o
	goto f
g:
	h = e - 1
	if uint32(d) <= 64 {
		goto m
	}
	p = base.I32_clz(h)
	i = int32(uint32(h)>>(uint(29-p)%32)) - p<<2 + 104
n:
	q = i << 2
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[166])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = r + B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j) < uint32(s) {
		goto o
	}
	t = j
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	u = c + q + 20
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	if f != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	E = Fn4837(m, c, i)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
	goto b
m:
	i = int32(uint32(h) >> 3)
	goto n
o:
	t = s
	goto p
q:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	l = f
	goto j
r:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = f + r - 4
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	w = C ^ (D ^ v)
	x = 16711935
	if k != base.I32_rotr(w&x, int32(8))|base.I32_rotr(w, int32(24))&x {
		goto d
	}
	goto s
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	G = Fn4838(m, c, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
	goto b
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+229)))
	base.MemoryFill(m, l, L, d)
	goto l
}
func Fn4899(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, d, h, t, i, u, v, j, w, g, x, k, e, y, l int32
	var n, o, f, p, z, q, A, r, B, C, D, E, F int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[158]))
	if l0 == c {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+232)))
	d = l0 - s
	m.StepsLeft = b - 1
	h = Fn4845(m, c, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+230)))
	if base.B2i32(h == i)|base.B2i32(u != 1) == i {
		goto c
	}
d:
	j = d & 2097151
	if j == 0 {
		goto e
	}
	g = d & -2097152
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != c {
		goto f
	}
	k = int32(uint32(j) >> 12)
	e = *(*int32)(unsafe.Add(a, uint32(g|k<<2)+432))
	if e < 0 {
		goto g
	}
	if uint32(e) <= 1073741823 {
		goto h
	}
	if d&4095 != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = e & 1023
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A - r<<12
	m.StepsLeft = b - 1
	Fn4841(m, c, g, k, r)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn4824(m, 8502842)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn4824(m, 8502842)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	Fn4824(m, 8569732)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn4824(m, 8502842)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+231)))
	base.MemoryFill(m, d, v, h)
	goto d
e:
	m.StepsLeft = b - 1
	Fn4840(m, c, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = e << 2 & 124
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y - n
	o = c + l
	f = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if d == f {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	p = d + n - 4
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = 16711935
	*(*int32)(unsafe.Add(a, uint32(p))) = z ^ (p ^ (base.I32_rotr(f, int32(24))&q | base.I32_rotr(f&q, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(o+20))) = d
	m.StepsLeft = b
	return
}
func Fn4928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var g, a, c, r, s, t, u, v, h, i, j, w, x, k, y, l int32
	var z, n, A, o, B, p, d, C, f, q, D int32
	g = 0
	a = l0
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if c != 112 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	a = s + (a + t<<8)
	goto a
b:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[167]))))
	f = d + C
	if base.B2i32(l1 == 0)|base.B2i32(55 < uint32((c-29)&255)) != 0 {
		a = f
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f-1))))
	if uint32(q) < 192 {
		a = f
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(q&63)+uint32(_consts[168]))))
	a = f + D
	goto a
f:
	o = 2
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if uint32((B-15)&255) < uint32(o) {
		goto g
	}
	p = 0
h:
	d = a + p
	goto b
i:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	d = a + A
	goto b
j:
	if int32(1)<<(uint(h)%32)&3647 != 0 {
		goto f
	}
	l = 2
	z = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if uint32((z-15)&255) < uint32(l) {
		goto k
	}
	n = 0
l:
	d = a + n
	goto b
m:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[167]))))
	a = a + y
	goto a
c:
	m.StepsLeft = e
	return k
d:
	k = a
	goto c
n:
	h = c - 85
	if uint32(h) <= 12 {
		goto j
	}
	i = c - 137
	if 25 < uint32(i) {
		d = a
		goto b
	}
	j = int32(1) << (uint(i) % 32)
	if j&44695552 != 0 {
		goto i
	}
	if j&99 == 0 {
		d = a
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(a)+4)))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if w|x<<8 != l2 {
		goto m
	}
	goto d
o:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(a)+6)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a)+5)))
	a = u + (a + v<<8)
	goto a
e:
	if c == 119 {
		goto o
	}
	if c == 0 {
		k = g
		goto c
	}
	if 1 < uint32((c-125)&255) {
		goto n
	}
	if l2 < g {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[167]))))
	a = a + r
	goto a
k:
	n = l
	goto l
g:
	p = o
	goto h
}
func Fn4951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[167]))))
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
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[167]))))
	m.StepsLeft = b - 1
	u = Fn4959(m, D+ca, 0)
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
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[167]))))
	m.StepsLeft = b - 1
	s = Fn4959(m, C+bR, 0)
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
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[167]))))
	m.StepsLeft = b - 1
	q = Fn4959(m, B+bv, 0)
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
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[167]))))
	m.StepsLeft = b - 1
	o = Fn4959(m, A+bc, 0)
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
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[167]))))
	m.StepsLeft = b - 1
	l = Fn4959(m, z+aR, 0)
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
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[167]))))
	c = c + aP
	goto m
s:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[167]))))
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
	a1 = Fn4951(m, l, l1, l2, l3+1, l4)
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
	a0 = Fn4951(m, l, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto l
	}
	d = k
	goto f
ak:
	m.StepsLeft = b - 1
	aW = Fn4951(m, l, l1, l2, l3, 1)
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
	aV = Fn4951(m, l, R|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto l
	}
	d = k
	goto f
am:
	m.StepsLeft = b - 1
	aS = Fn4951(m, l, l1, l2, l3, l4)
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
	bm = Fn4951(m, o, v, l2, l3+1, l4)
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
	bl = Fn4951(m, o, v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto k
	}
	e = n
	goto e
ac:
	m.StepsLeft = b - 1
	bh = Fn4951(m, o, v, l2, l3, 1)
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
	bg = Fn4951(m, o, ab|v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto k
	}
	e = n
	goto e
ae:
	m.StepsLeft = b - 1
	bd = Fn4951(m, o, v, l2, l3, l4)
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
	bF = Fn4951(m, q, l1, l2, l3+w, w)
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
	bE = Fn4951(m, q, l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		goto j
	}
	f = p
	goto d
S:
	m.StepsLeft = b - 1
	bA = Fn4951(m, q, l1, l2, l3, 1)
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
	bz = Fn4951(m, q, ai|l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto j
	}
	f = p
	goto d
U:
	m.StepsLeft = b - 1
	bw = Fn4951(m, q, l1, l2, l3, w)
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
	b1 = Fn4951(m, s, l1, l2, l3+1, l4)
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
	b0 = Fn4951(m, s, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		goto i
	}
	g = r
	goto c
K:
	m.StepsLeft = b - 1
	bW = Fn4951(m, s, l1, l2, l3, 1)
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
	bV = Fn4951(m, s, ap|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		goto i
	}
	g = r
	goto c
M:
	m.StepsLeft = b - 1
	bS = Fn4951(m, s, l1, l2, l3, l4)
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
	ck = Fn4951(m, u, l1, l2, l3+2, l4)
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
	cj = Fn4951(m, u, l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto h
	}
	h = t
	goto b
C:
	m.StepsLeft = b - 1
	cf = Fn4951(m, u, l1, l2, x, 1)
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
	ce = Fn4951(m, u, aw|l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		goto h
	}
	h = t
	goto b
E:
	m.StepsLeft = b - 1
	cb = Fn4951(m, u, l1, l2, x, l4)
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
func Fn4971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, o, p, q, r, f, s, b, t, g, u, v, w, x, h, y int32
	var i, z, j, A, B, k, C, D, e, l, E, F, G, H, n, I int32
	var J, K, L int32
	var N int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o == 118 {
		p = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
		f = p
	} else {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
		f = q | r<<8
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	s = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if s == 0 {
		m.StepsLeft = c
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(t)>>(uint(g)%32)) + g
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 80
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w - x
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	i = 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y<<(uint(i)%32) | z
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A<<(uint(i)%32) | B
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if C == 118 {
		D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
		n = e
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
		F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = E<<8 | F
		G = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = G + 10
		H = *(*int32)(unsafe.Add(a, uint32(l2)))
		n = H - 11
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	N = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	m.StepsLeft = c - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, b, I)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	m.StepsLeft = c
	return K
}
func Fn5007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, c, l, e, f, n, o, p, q, r, s, t, u, g int32
	var v, w, x, y, z, A, h, B, C, D, E, i, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n, p, r, t, v, x, z, B, D, F, H, J, L, O, Q, T
	_, _ = V, X
	m.StepsLeft = a - 1
	Fn313(m, 10352640, l1, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 11
	m.StepsLeft = a - 1
	k = Fn4973(m, d, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn6404(m, k+1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn4973(m, d, c)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6405(m, c)
	b = m.M
	a = m.StepsLeft
	e = 0
c:
	*(*int32)(unsafe.Add(b, _consts[170])) = e
	f = 1
	m.StepsLeft = a - 1
	n = Fn395(m, 8534424, 18, f, f, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn395(m, 8534409, 14, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn395(m, 8539763, 19, 256, 1, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn395(m, 8536833, 22, 512, 1, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 1
	m.StepsLeft = a - 1
	v = Fn395(m, 8522949, 19, g, g, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn395(m, 8539783, 24, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn395(m, 8539737, 25, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 1
	m.StepsLeft = a - 1
	B = Fn395(m, 8524145, 16, h, h, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn395(m, 8533265, 13, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 1
	m.StepsLeft = a - 1
	F = Fn395(m, 8533328, 19, i, i, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn395(m, 8533172, 26, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn395(m, 8533145, 26, 3, 1, l1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn395(m, 8533397, 19, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn395(m, 8533225, 26, 5, 1, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn395(m, 8533199, 25, 6, 1, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, _consts[170]))
	m.StepsLeft = a - 1
	T = Fn397(m, 8536112, 12, S, 1, l1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn395(m, 8533447, 18, 10, 1, l1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn395(m, 8533428, 18, 44, 1, l1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn396(m, 8524112, 16, 0, l1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	e = c
	goto c
}
func Fn5083(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5084(m, l0)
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
	Fn5084(m, l0)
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
func Fn5085(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, j, o, p, q, g, k, l, i, n, f, c, d int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	h = l1 + 104
	e = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	j = h + e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	q = o | int32(base.Ui32(int32(128))>>(uint(p&7)%32))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(q)
	g = l1 - -64
	k = e + 1
	if 32 <= e {
		goto c
	}
	if e == 31 {
		goto a
	}
	i = k
d:
	n = 32 - i
	if n == 0 {
		goto a
	}
	base.MemoryFill(m, i+h, int32(0), n)
a:
	r = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+160)) = r
	s = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+152)) = s
	t = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+144)) = t
	u = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l1)+136)) = u
	m.StepsLeft = b - 1
	Fn5084(m, l1)
	a = m.M
	b = m.StepsLeft
	f = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 64 {
		goto f
	}
	base.MemoryFill(m, l1, int32(0), int32(168))
	m.StepsLeft = b
	return
c:
	if 62 < uint32(e) {
		goto b
	}
	l = 63 - e
	if l == 0 {
		goto b
	}
	base.MemoryFill(m, k+h, int32(0), l)
b:
	m.StepsLeft = b - 1
	Fn5084(m, l1)
	a = m.M
	b = m.StepsLeft
	i = 0
	goto d
f:
	c = l0 + f
	d = l1 + f
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	w = int64(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(w)
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	y = int64(uint64(x) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(y)
	z = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(z)
	A = *(*int64)(unsafe.Add(a, uint32(d)))
	B = int64(uint64(A) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(B)
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	D = int64(uint64(C) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(D)
	E = *(*int64)(unsafe.Add(a, uint32(d)))
	F = int64(uint64(E) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c+6))) = uint8(F)
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(c+7))) = uint8(G)
	f = f + 8
	goto e
}
func Fn5178(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, s, t, F, G, H, d, e, o, I, u, J, K, L, N int32
	var v, w, O, x, y, P, Q, R, h, p, i, j, k, l, n, q int32
	var S, z, T, A, B, U, f, g, r, V, C, W, X, Y, Z, D int32
	E = m.G0
	c = E - 16
	m.G0 = c
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	t = 2
	F = int32(uint32(s) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	H = G<<3&56 | s<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(H)
	d = c + 8
	e = l1 + 32
	o = t
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto c
	}
	w = 118
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = int32(uint32(O)>>3) & 127
	if uint32(x) < uint32(w) {
		goto d
	}
	y = 246
e:
	m.StepsLeft = b - 1
	Fn5177(m, l1, 10412160, y-x)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5177(m, l1, c+6, 10)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = 255
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = 65280
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	l = 16711680
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	q = -16777216
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = R + (h&p | (i&j | (k&l | n&q)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = S + ((k&p|n&j)<<(uint(z)%32) | int32(uint32(h&l|i&q)>>(uint(z)%32)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = 8
	B = 24
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T + ((i&p|(k&j|n&l))<<(uint(A)%32) | int32(uint32(h)>>(uint(B)%32)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U + (n<<(uint(B)%32) | int32(uint32(h&j|(i&l|k&q))>>(uint(A)%32)))
	f = l0
	g = l1
	r = 4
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
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(I)
	u = 1
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = int32(uint32(J) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(K)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(N)
	v = 4
	d = d + v
	e = e + v
	o = o - u
	goto b
d:
	y = w
	goto e
a:
	m.StepsLeft = b
	return
g:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(V)
	C = 1
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f+C))) = uint8(X)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(Z)
	D = 4
	f = f + D
	g = g + D
	r = r - C
	goto f
}
func Fn5279(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, o, p, q, f, r, s, d, t, u, e, v, w int32
	var g, x, y, z, A, h, B, C, i, D, E, F, G, j, H int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	n = Fn698(m, l, 8465502, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto c
	}
	m.StepsLeft = a - 1
	p = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f&64 != 0 {
		goto e
	}
	d = f
f:
	if d&32 != 0 {
		goto g
	}
	e = d
h:
	if e&512 != 0 {
		goto i
	}
	g = e
j:
	switch g&7 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 3:
		goto m
	}
b:
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = A & 7168
	if h != 4096 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn724(m, l1, 8567953, 12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if i&16 != 0 {
		goto o
	}
	j = i
p:
	if j&65664 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn724(m, l1, 8392012, 8)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn724(m, l1, 8411746, 8)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = s
	goto f
g:
	m.StepsLeft = a - 1
	Fn724(m, l1, 8465340, 5)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = u
	goto h
l:
	m.StepsLeft = a - 1
	Fn724(m, l1, 8503326, 9)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Fn724(m, l1, 8480352, 7)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	Fn724(m, l1, 8518399, 6)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = a - 1
	Fn724(m, l1, 8464405, 7)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = w
	goto j
n:
	if h != 2048 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn724(m, l1, 8567966, 14)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
o:
	D = *(*int32)(unsafe.Add(b, _consts[0]))
	E = *(*int32)(unsafe.Add(b, uint32(D)+84))
	m.StepsLeft = a - 1
	Fn722(m, l1, E)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = G
	goto p
}
func Fn5433(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, u, f, d, i, v, w, j, x, y, z int32
	var A, B, e, g, C, D, E, F, G, H, k, I, l, n, J, K int32
	var o, L, h, N, O, P, Q, R, S, T int32
	_, _ = G, J
	p = m.G0
	c = p - 32
	m.G0 = c
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 27
	m.StepsLeft = b - 1
	s = Fn698(m, r, 8577942, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if u == 1 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if d == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	y = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	A = *(*int32)(unsafe.Add(a, uint32(d)+64))
	B = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e = B
	g = A * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, _consts[171]))
	if d != I {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f-24))))
	if l != 0 {
		goto i
	}
	n = c + 8
	m.StepsLeft = b - 1
	J = Fn707(m, n, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = n
j:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	h = Fn180(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Q = Fn5434(m, h, d, O, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5326(m, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 119
	goto e
f:
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	if i != 0 {
		goto k
	}
l:
	j = 0
	m.StepsLeft = b - 1
	Fn4371(m, j, 8410174, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	w = *(*int32)(unsafe.Add(a, _consts[172]))
	if v == w {
		goto b
	}
	goto l
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if C != 0 {
		goto m
	}
n:
	k = 24
	e = e + k
	g = g - k
	goto g
m:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	G = Fn5434(m, D, d, E, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto n
i:
	o = f - 32
	goto j
}
func Fn5455(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, d, f, s, t, g, u, v, w, x, y, h, z, A int32
	var e, B, C, D, E, F, G, i, H, I, j, k, J, K, l, n int32
	var L, o, N, O, p, P, Q, R, S, T, U int32
	_, _, _ = x, F, T
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if d == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	v = Fn707(m, l1, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	x = 11295652
	y = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, _consts[150])) = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+64))
	m.StepsLeft = b - 1
	e = m.T0[A].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = y
	if e != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	S = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	T = Fn519(m, S, 0, 8415016, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	if f != 0 {
		goto e
	}
f:
	g = 0
	m.StepsLeft = b - 1
	Fn4371(m, g, 8410174, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = *(*int32)(unsafe.Add(a, _consts[172]))
	if s == t {
		goto b
	}
	goto f
a:
	m.StepsLeft = b
	return
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if C&1 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto h
	}
	k = 0
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if J&8 != 0 {
		goto j
	}
	l = 0
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = 0
	m.StepsLeft = b - 1
	Fn3107(m, e, n, L, o, j, k, l, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	if O == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = P | 256
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	F = Fn519(m, E, 0, 8528759, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H | 256
	m.StepsLeft = b - 1
	Fn4547(m, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
h:
	k = l0 + 48
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = K
	goto k
}
func Fn5466(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, K, c, p, L, N, q, O, r, P, s, Q, t, i, R, u int32
	var e, S, v, w, j, k, x, y, T, U, z, f, A, g, B, V int32
	var l, W, X, C, D, E, F, Y, Z, G, aa, H, h, d, ab, ac int32
	var I, ad, n, ae, J, af int32
	o = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(K-16)))
	if c == o {
		goto f
	}
	r = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != r {
		goto g
	}
	i = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R != 8 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if c != e {
		goto h
	}
	l = u
i:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if p != 0 {
		goto k
	}
l:
	q = 0
	m.StepsLeft = b - 1
	Fn4371(m, q, 8410174, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.StepsLeft = b
	return
k:
	L = *(*int32)(unsafe.Add(a, uint32(p)+16))
	N = *(*int32)(unsafe.Add(a, _consts[172]))
	if L == N {
		goto a
	}
	goto l
b:
	m.StepsLeft = b
	return
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	G = Fn4475(m, 11295964, Z)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aa
n:
	h = H + 24
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ab != 10 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if J&65280 == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	goto a
e:
	m.StepsLeft = b - 1
	Fn661(m, E, F, C, 0, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	m.StepsLeft = b
	return
g:
	s = 1
	m.StepsLeft = b - 1
	Fn660(m, s, s)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	t = 0
	C = t
	D = o
	E = r
	F = t
	goto e
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = X + 16
	D = i
	E = 3
	F = 1
	goto e
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if S&1 != 0 {
		goto p
	}
	z = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(f == c)
	if f == c {
		g = A
		goto c
	}
	if f != 0 {
		z = f
		goto q
	}
	g = A
c:
	B = g
r:
	if B == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	l = V
	goto i
p:
	v = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if v == 0 {
		goto s
	}
	w = v + 1
	j = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		g = y
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+288))
	U = *(*int32)(unsafe.Add(a, uint32(T+j)))
	if U != c {
		w = k
		j = j + 4
		goto t
	}
	g = y
	goto c
s:
	B = 0
	goto r
m:
	H = 0
	goto n
o:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if I&65280 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
	m.StepsLeft = b
	return
}
func Fn5507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if D == 2728 {
		h = j
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = *(*int32)(unsafe.Add(a, _consts[173]))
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
	I = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	J = Fn519(m, I, 0, 8528587, e+-48)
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
	p = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	q = Fn519(m, p, 0, 8527353, c)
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
	u = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	v = Fn519(m, u, 0, 8527261, e+-16)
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
	z = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	A = Fn519(m, z, 0, 8526955, e+-32)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5510(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, k, B, S, T, C, U, D, V, E, W, l, e, n, c int32
	var X, o, f, Y, F, G, p, q, H, I, Z, aa, J, g, K, h int32
	var L, ab, ac, r, N, ad, s, t, u, v, w, ae, x, d, af, ag int32
	var ah, ai, O, i, aj, ak, P, al, Q, am, y, j, an, ao, ap, R int32
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(A-16)))
	if k == z {
		goto g
	}
	D = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != D {
		goto h
	}
	e = l0 + 48
	n = A - 12
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 8 {
		goto i
	}
	r = c
j:
	N = 1
	if r == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = ad + 16
	t = N
	u = 3
	v = e
	w = 0
d:
	m.StepsLeft = b - 1
	Fn661(m, u, t, s, w, v)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b
	return
g:
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if B != 0 {
		goto l
	}
m:
	C = 0
	m.StepsLeft = b - 1
	Fn4371(m, C, 8410174, C)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	S = *(*int32)(unsafe.Add(a, uint32(B)+16))
	T = *(*int32)(unsafe.Add(a, _consts[172]))
	if S == T {
		goto e
	}
	goto m
a:
	m.StepsLeft = b
	return
b:
	d = x
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af&-1073741824 == 1073741824 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ak == P {
		y = i
		goto f
	}
	if i != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Q = Fn4404(m, P+88, aj)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	y = am
f:
	j = y
s:
	if j != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
h:
	E = 1
	m.StepsLeft = b - 1
	Fn660(m, E, E)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = 0
	s = l
	t = l
	u = D
	v = z
	w = l
	goto d
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		x = o
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if f == c {
		x = o
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Y&1 != 0 {
		goto v
	}
	J = f
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(g == c)
	if g == c {
		h = K
		goto c
	}
	if g != 0 {
		J = g
		goto w
	}
	h = K
c:
	L = h
x:
	if L != 0 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	r = ac
	goto j
v:
	F = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if F == 0 {
		goto z
	}
	G = F + 1
	p = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = G - 1
	H = 0
	I = base.B2i32(q != H)
	if q == H {
		h = I
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+288))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+p)))
	if aa != c {
		G = q
		p = p + 4
		goto A
	}
	h = I
	goto c
z:
	L = 0
	goto x
y:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ab
	goto b
k:
	s = 0
	t = N
	u = 9
	v = e
	w = 18
	goto d
o:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if ag&64 != 0 {
		goto B
	}
	O = d
C:
	d = O
	goto n
B:
	m.StepsLeft = b - 1
	ah = Fn4273(m, d)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	O = ai
	goto C
D:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = *(*int32)(unsafe.Add(a, uint32(d+ao)+12))
	if ap&4 != 0 {
		goto E
	}
	R = 2
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto e
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if al&4 != 0 {
		y = i
		goto f
	}
	goto q
r:
	j = 0
	goto s
t:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if an&528 == 0 {
		goto D
	}
	goto u
E:
	R = 3
	goto F
}
func Fn5536(m *base.Module, l0 int32, l1 int32) {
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
	K = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	w = *(*int32)(unsafe.Add(a, _consts[69]))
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
	Fn659(m)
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
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if u != 0 {
		goto n
	}
o:
	v = 0
	m.StepsLeft = b - 1
	Fn4371(m, v, 8410174, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto c
n:
	H = *(*int32)(unsafe.Add(a, uint32(u)+16))
	I = *(*int32)(unsafe.Add(a, _consts[172]))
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
	ab = Fn4437(m, x, g, c+8)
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
	Z = Fn4453(m, x, Y, c+8)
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
func Fn5588(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, f, J, K, L, n, u, N, O, v, P, Q, o, R, S, i int32
	var p, T, q, U, c, V, j, W, k, X, w, l, Y, r, d, x int32
	var y, z, A, s, B, C, D, t, E, F, Z, g, e, h, aa, G int32
	var ab, ac, H, ad, ae, af, ag int32
	_ = af
	I = m.G0
	f = I - 16
	m.G0 = f
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(L-16)))
	if n == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = int32(uint32(Q) >> 8)
	if o == 8388607 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, _consts[174]))
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	i = S
	p = R * 24
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	af = Fn519(m, ae, 0, 8527784, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if u != 0 {
		goto k
	}
l:
	v = 0
	m.StepsLeft = b - 1
	Fn4371(m, v, 8410174, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
k:
	N = *(*int32)(unsafe.Add(a, uint32(u)+16))
	O = *(*int32)(unsafe.Add(a, _consts[172]))
	if N == O {
		goto a
	}
	goto l
h:
	if l2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if T == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if U != o {
		goto e
	}
	if l2 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5311(m, l1, q)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
e:
	H = 24
	i = i + H
	p = p - H
	goto i
m:
	c = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if c&3 == 0 {
		d = c
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if V == 0 {
		goto n
	}
	j = c + 1
	if j&3 == 0 {
		d = j
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W == 0 {
		g = j
		goto d
	}
	k = c + 2
	if k&3 == 0 {
		d = k
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X == 0 {
		g = k
		goto d
	}
	w = 3
	l = c + w
	if l&w == 0 {
		d = l
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Y == 0 {
		g = l
		goto d
	}
	r = c + 4
	if r&3 != 0 {
		g = r
		goto d
	}
	d = r
c:
	x = d - 5
	y = d - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 4
	A = x + z
	s = y + z
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = s
		goto o
	}
	D = A
	t = s
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 1
	F = D + E
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Z != 0 {
		D = F
		t = t + E
		goto p
	}
	g = F
d:
	e = g - c
q:
	m.StepsLeft = b - 1
	h = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	G = h + 16
	if e != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(e+G))) = uint8(ab)
	goto a
n:
	e = 0
	goto q
r:
	base.MemoryCopy(m, G, c, e)
	goto s
}
func Fn5614(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, d, F, Y, r, Z, aa, G, ab, i, ac, ad, ae, af, ag, c int32
	var ah, e, H, ai, aj, s, t, ak, I, u, J, k, l, al, K, am int32
	var an, L, v, N, w, n, ao, j, ap, aq, ar, as, at, O, P, au int32
	var av, Q, aw, R, f, g, x, ax, S, o, y, ay, az, p, z, aA int32
	var aB, h, A, B, T, aC, aD, C, D, U, aE, aF, E, q, V, aG int32
	var aH, W, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	_, _, _, _ = ai, aI, aM, aQ
	X = m.G0
	d = X - 32
	m.G0 = d
	if l0 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	if F == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = 0
	m.StepsLeft = b - 1
	Fn3107(m, F, l1, Y, r, 1, l2, r, r)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
e:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1-28))))
	if aa != 0 {
		goto n
	}
	i = l1 - 56
	m.StepsLeft = b - 1
	ac = Fn5602(m, d+20, i, l2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto o
	}
	m.StepsLeft = b - 1
	c = Fn5601(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if e != 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aQ = Fn4462(m, c, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
n:
	G = 0
	m.StepsLeft = b - 1
	Fn4371(m, G, 8503093, G)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.StepsLeft = b - 1
	Fn4372(m, af, l2, 5)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
p:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H == 0 {
		goto q
	}
	s = H
r:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(t+(ak|s)<<2)))
	if I == -1 {
		goto f
	}
	u = I + t
	J = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if J == e {
		w = u
		goto g
	}
	k = u
	l = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(al != s) != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if K != am {
		goto h
	}
	m.StepsLeft = b - 1
	an = Fn6380(m, l+16, e+16, K)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		w = k
		goto g
	}
h:
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if L == -1 {
		goto f
	}
	v = L + t
	N = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if N != e {
		k = v
		l = N
		goto s
	}
	w = v
g:
	n = w
t:
	if n == 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ao == 12 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	aM = Fn4459(m, c, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn5603(m, d+20)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	ai = Fn4386(m, e)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = aj
	goto r
f:
	n = 0
	goto t
u:
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ap == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at | 32
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	O = l1 - 36
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == -1 {
		goto v
	}
	Q = P
w:
	aw = *(*int32)(unsafe.Add(a, _consts[160]))
	R = aw + Q*12 + 4
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(g) < uint32(f) {
		goto x
	}
	x = g
y:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = ax & 4
	if S != 0 {
		goto z
	}
	p = g
	z = g*24 + 8
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == x {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+z))))
	if aB != 0 {
		h = p
		goto i
	}
	p = p + 1
	z = z + 24
	goto A
v:
	m.StepsLeft = b - 1
	Fn5615(m, c, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = av
	goto w
j:
	q = i
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if V&33554432 != 0 {
		goto C
	}
	if V&16777216 != 0 {
		goto D
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	W = base.B2i32(aH == 8)
E:
	if W != 0 {
		goto F
	}
k:
	m.StepsLeft = b - 1
	Fn4547(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
x:
	x = f
	goto y
d:
	goto j
i:
	if uint32(f) <= uint32(h) {
		goto d
	}
	if S != 0 {
		goto G
	}
	C = h
	D = h*24 + 32
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == f-1 {
		goto l
	}
	U = C + 1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+D))))
	if aF == 0 {
		C = U
		D = D + 24
		goto H
	}
	E = U
m:
	*(*int32)(unsafe.Add(a, uint32(R))) = E
	goto j
z:
	o = g
	y = g<<4 | 8
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == x {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+y))))
	if az != 0 {
		h = o
		goto i
	}
	o = o + 1
	y = y + 16
	goto I
l:
	E = f
	goto m
G:
	A = h
	B = h<<4 + 24
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == f-1 {
		goto l
	}
	T = A + 1
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+B))))
	if aD == 0 {
		A = T
		B = B + 16
		goto J
	}
	E = T
	goto m
C:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	q = aG - 56
	goto B
D:
	W = 1
	goto E
F:
	m.StepsLeft = b - 1
	aI = Fn5616(m, i, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn5653(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn5601(m, z)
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
	Y = *(*int32)(unsafe.Add(a, _consts[160]))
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
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
i:
	m.StepsLeft = b - 1
	Fn5615(m, d, z)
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
	at = Fn708(m, l1, as, 2, c, 0)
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
func Fn5740(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, o, p, d, q, h, r, s, t, e, i, u, v, w, x int32
	var y, f, z, A, j, B, g, C, D, E, F, G, H, I, J, k int32
	var K, l, L, N int32
	var O int64
	_, _ = u, G
	n = m.G0
	b = n - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if q == -1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d-120)))
	t = *(*int32)(unsafe.Add(a, uint32(d-104)))
	e = 0
	i = b + 80
	m.StepsLeft = c - 1
	u = Fn112(m, s, t, e, 8458767, 11, i, e, e, e)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if w != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	O = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	f = *(*int32)(unsafe.Add(a, uint32(d-28)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if z&64 != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	j = 262
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	B = *(*int32)(unsafe.Add(a, uint32(d-24)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int32)(unsafe.Add(a, uint32(d-40)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int32)(unsafe.Add(a, uint32(d-36)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	m.StepsLeft = c - 1
	G = Fn708(m, l1, F, 5, b, 0)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4547(m, b)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if J == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	l = K - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn4827(m, L)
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
c:
	m.StepsLeft = c - 1
	Fn659(m)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
d:
	h = 0
	m.StepsLeft = c - 1
	Fn4371(m, h, 8508962, h)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = c - 1
	Fn4547(m, i)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	j = 6
	goto g
}
func Fn5812(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, y, z, A, B, C, D, l, E, F, G, g, H, n, I int32
	var o, J, K, h, L, N, f, O, i, j, p, q, r, k, s, t int32
	var u, P, Q, e, v, R, w, S, T, x, U, V int32
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l1 & 8190
	if l1&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l1 | 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -4
	m.StepsLeft = b - 1
	C = Fn698(m, B, 8535364, d+-48)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = C
f:
	if l == -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if F == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(g-4160)))
	if H != 0 {
		goto h
	}
	o = g - 4168
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(g-4144))) = J
	K = *(*int32)(unsafe.Add(a, _consts[175]))
	h = d + -16
	if h != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[176])) = K
	*(*int32)(unsafe.Add(a, _consts[177])) = 1
	f = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l1&2 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 7 <= uint32(O) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	u = Fn4348(m, 0, 8526224, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	m.StepsLeft = b - 1
	Fn5813(m, o, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	w = R - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto b
	}
	if v&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	x = d + -16
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, _consts[177])) = U
	V = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, _consts[176])) = V
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d + -4
	m.StepsLeft = b - 1
	z = Fn698(m, y, 8461885, d+-32)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		l = z
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn673(m, 1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
h:
	n = 0
	m.StepsLeft = b - 1
	Fn4371(m, n, 8500341, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
i:
	L = *(*int32)(unsafe.Add(a, _consts[177]))
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	N = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	goto j
d:
	m.StepsLeft = b - 1
	Fn5813(m, o, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
k:
	i = f + 16
	j = 8565112
	p = 7
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q == r {
		goto o
	}
	t = q - r
p:
	if t == 0 {
		goto d
	}
	goto l
o:
	k = 1
	s = p - k
	if s != 0 {
		i = i + k
		j = j + k
		p = s
		goto n
	}
	t = 0
	goto p
m:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn5855(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn5831(m, i-4168)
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
	Fn4375(m, 8389690, 0)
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
	Fn659(m)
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
	G = Fn6252(m, l, c+4112, 4095)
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
	e = Fn4873(m, d&-8+24)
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
	C = Fn1392(m, l, c+16, h, h, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		m.StepsLeft = b - 1
		F = Fn6252(m, c+16, c+4112, 4095)
		a = m.M
		b = m.StepsLeft
		d = F
		goto f
	}
	n = 0
	m.StepsLeft = b - 1
	Fn6150(m, n, 2, 8390908, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	H = *(*int32)(unsafe.Add(a, _consts[178]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, _consts[31]))
	p = *(*int32)(unsafe.Add(a, _consts[77]))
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
	J = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[179]))))
	K = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.StepsLeft = b - 1
	L = Fn6301(m, J+10453308, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	N = Fn519(m, H, 0, 8431532, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	q = 28076628
	*(*int32)(unsafe.Add(a, _consts[77])) = q
	r = q
	goto k
l:
	s = o
	goto m
h:
	base.MemoryCopy(m, u, t, d)
	goto i
}
func Fn5960(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, r, D, E, F, e, n, G, H, I, s, J, t, K, u int32
	var v, j, L, N, f, g, o, O, P, Q, w, R, x, S, y, z int32
	var k, T, U, h, V, W, X, Y, Z, l, aa, ab, ac, ad, ae, af int32
	var ag, d, i, p, A, ah, ai, aj, ak, al, am, B, an, ao, q, ap int32
	var aq int32
	_, _, _ = Y, ac, aj
	C = m.G0
	c = C - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	E = Fn698(m, D, 8469514, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if G&4 != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = t + (K|n)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == -1 {
		goto c
	}
	j = v + t
	L = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if n == L {
		goto k
	}
l:
	u = j + 12
	goto j
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
m:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if aa&1 != 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+20))
	d = af
	i = 0
	p = ag
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn706(m, r, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
d:
	X = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	Y = Fn498(m, X, 8520075, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if O&4 != 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+16))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	y = x + (S|o)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == -1 {
		goto e
	}
	k = z + x
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if o == T {
		goto t
	}
u:
	y = k + 12
	goto s
f:
	goto q
c:
	f = 0
	goto f
i:
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(H) <= uint32(n) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = I + 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if J != 0 {
		f = s
		goto f
	}
	goto c
k:
	N = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if N == 0 {
		f = j
		goto f
	}
	goto l
v:
	if base.B2i32(f == 0)|base.B2i32(h == 0) != 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V != 7 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if W == 7 {
		goto m
	}
	goto d
g:
	goto v
e:
	h = 0
	goto g
r:
	P = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(P) <= uint32(o) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = Q + 16
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if R != 0 {
		h = w
		goto g
	}
	goto e
t:
	U = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if U == 0 {
		h = k
		goto g
	}
	goto u
n:
	ab = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	ac = Fn498(m, ab, 8415644, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
p:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if A == 0 {
		goto w
	}
	if i == 0 {
		q = d
		goto h
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ah != 8 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 10 {
		goto y
	}
	B = d
z:
	m.StepsLeft = b - 1
	an = Fn5933(m, r+-64, al, B)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto b
	}
	q = 0
h:
	d = d + (ae<<1&8 ^ 24)
	i = q
	p = p - 1
	goto o
w:
	q = i
	goto h
x:
	ai = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	aj = Fn498(m, ai, 8393076, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
y:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	B = am + 8
	goto z
}
func Fn5961(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, d, s, t, j, u, v, f, w, x, k, y, z int32
	var A, B, e, g, C, h, D, E, i, F, G, l, H, n, I, o int32
	var J, K, L, N, O int32
	_ = K
	p = m.G0
	c = p - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+56))
	m.StepsLeft = b - 1
	j = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+24))
	m.StepsLeft = b - 1
	f = Fn4409(m, v+1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4471(m, f, j, 303)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	z = *(*int32)(unsafe.Add(a, uint32(d-56)))
	A = *(*int32)(unsafe.Add(a, uint32(d-48)))
	B = *(*int32)(unsafe.Add(a, uint32(d-44)))
	e = A
	g = B
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	Fn5597(m, N, 8491599, 7, f, c+16)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if C != 0 {
		goto f
	}
g:
	e = e + (z<<1&8 ^ 24)
	g = g - 1
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	D = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn717(m, c+32, 8466692, 3, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = h + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if H != 0 {
		goto h
	}
i:
	o = c + 32
	m.StepsLeft = b - 1
	Fn717(m, o, 8474610, 3, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn4451(m, k, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	goto i
}
func Fn6005(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, v, w, x, f, g, d, y, z, A, B, j, k, l, n int32
	var o, h, c, p, i, q, C, D, E, F, G, H, r, I, J, s int32
	var K, L, N, t, O, P, Q int32
	u = m.G0
	e = u - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	m.StepsLeft = b - 1
	w = Fn698(m, v, 8465502, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= f {
		goto d
	}
e:
	z = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = b - 1
	Fn671(m, z, 1, 8491134, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	B = *(*int32)(unsafe.Add(a, uint32(g-12)))
	j = B & 2
	k = 0
	if j != 0 {
		goto g
	}
	l = 4
h:
	if j != 0 {
		goto i
	}
	n = 0
j:
	o = d + n
	h = k
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	p = 0
	if base.B2i32(c == p)|base.B2i32(f <= h) == p {
		goto l
	}
	if c != 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = b - 1
	Fn671(m, P, 1, 8408305, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(g-24)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f < y {
		goto f
	}
	goto e
g:
	l = k
	goto h
i:
	n = 4
	goto j
l:
	o = c + l
	h = h + 1
	goto k
m:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q != 0 {
		goto n
	}
o:
	if i != 0 {
		goto p
	}
q:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D == c {
		goto r
	}
s:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F == c {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H - 1
	r = g - 20
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if c == I {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn4547(m, c+8)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = N - 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	goto o
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	goto q
r:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	goto s
t:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	goto u
v:
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = J - 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	if s == 0 {
		goto x
	}
c:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto w
x:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6015(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, i, q, r, s, t, j, k, u, l, v, w, e, x, y int32
	var n, f, z, A, B, C, D, E, o, p, F, G, g, h, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	_ = V
	d = m.G0
	c = d + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -4
	m.StepsLeft = b - 1
	r = Fn698(m, q, 8432874, d+-48)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if t == 0 {
		goto b
	}
	j = i - 24
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < u {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	m.StepsLeft = b - 1
	x = Fn1847(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	n = d + -12
	m.StepsLeft = b - 1
	f = Fn1853(m, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	B = Fn1854(m, f, d+-32, e+A, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if D != 4 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i-12))) = E
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p != 58 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o + 1
	g = d + -12
	m.StepsLeft = b - 1
	h = Fn1853(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	J = Fn1854(m, h, d+-32, e+I, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1852(m, g, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5989(m, N, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	l = d + -32
	m.StepsLeft = b - 1
	Fn5992(m, k, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
c:
	P = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn1848(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = S - T
	U = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	V = Fn519(m, U, 0, 8424141, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
g:
	if p != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn1848(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6042(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, y, z, p, A, i, g, f, d, c, h, B, C, D int32
	var q, E, F, r, s, G, j, k, t, u, l, H, n, o, I, J int32
	var K, L, v, N, O int32
	w = m.G0
	e = w - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(e))) = e + 12
	m.StepsLeft = a - 1
	y = Fn698(m, x, 8465502, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if p < 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = i - 12
	f = i - 8
	d = i - 16
	c = p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == h {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(f)))
	if 0 <= B {
		goto g
	}
	if h != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	N = Fn6034(m, d, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn668(m, 1, 8564229, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(b, uint32(f))) = c
	goto c
h:
	*(*int32)(unsafe.Add(b, uint32(f))) = c
	if c == 0 {
		goto i
	}
	if h < c {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	u = 4
	l = c << (uint(u) % 32)
	H = *(*int32)(unsafe.Add(b, uint32(g)))
	n = H + l
	o = h<<(uint(u)%32) - l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o != 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	K = Fn4874(m, J, l)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = K
d:
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = -1
	if c != v {
		c = v
		goto f
	}
	goto c
i:
	m.StepsLeft = a - 1
	Fn6043(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
j:
	D = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	q = Fn4889(m, D, c, 16, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if q == 0 {
		*(*int32)(unsafe.Add(b, uint32(f))) = -1
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = q
	F = *(*int32)(unsafe.Add(b, uint32(d)))
	r = 4
	s = F << (uint(r) % 32)
	G = *(*int32)(unsafe.Add(b, uint32(d)+4))
	j = c<<(uint(r)%32) - s
	k = G + s
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		*(*int32)(unsafe.Add(b, uint32(d))) = c
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 1
	t = 16
	j = j - t
	k = k + t
	goto m
l:
	m.StepsLeft = a - 1
	Fn4547(m, n)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = n + 16
	o = o - 16
	goto k
}
func Fn6046(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, j, d, B, k, o, p, C, l, t, h, D, q, r, u, v int32
	var f, n, E, F, w, g, G, H, I, i, J, K, L, N, O, P int32
	var x, Q, R, S, e int32
	var c, y, s, z float64
	A = m.G0
	j = A - 16
	m.G0 = j
	d = l0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 2 {
	case 0:
		e = 0
		goto a
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	default:
	case 7:
		goto k
	case 8:
		goto l
	}
c:
	x = 0
	Q = *(*int32)(unsafe.Add(a, _consts[182]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.StepsLeft = b - 1
	Fn4372(m, R, d, x)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	e = x
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return e
g:
	e = 1
	goto a
k:
	m.StepsLeft = b - 1
	Fn3162(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	e = P
	goto a
l:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	d = L + 8
	goto f
h:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	e = K
	goto a
i:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto m
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto n
	}
	i = base.I32_trunc_sat_f64_s(c)
e:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(i)) != 0 {
		e = i
		goto a
	}
	m.StepsLeft = b - 1
	Fn4556(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	e = i
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < o {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if o <= 47 {
		goto o
	}
p:
	l = k + 16
	t = j + 12
	h = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	q = base.B2i32(D == 45)
	r = int32(*(*int8)(unsafe.Add(a, uint32(l+q))))
	if base.B2i32(r == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		g = h
		goto b
	}
	u = p - q
	v = 10
	if base.B2i32(v < u)|base.B2i32(u == v)&base.B2i32(51 <= r) != 0 {
		g = h
		goto b
	}
	f = r - 48
	n = q + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	if p == n {
		goto r
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	w = (F - 48) & 255
	if 9 < uint32(w) {
		g = h
		goto b
	}
	f = f*10 + w
	n = n + 1
	goto q
o:
	if o != 45 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((C-58)&255) <= 245 {
		goto c
	}
	goto p
s:
	if g == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e = G
	goto a
b:
	goto s
r:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if E == 45 {
		goto t
	}
	if f < 0 {
		g = h
		goto b
	}
u:
	g = 1
	goto b
t:
	if f-1 < 0 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0 - f
	goto u
m:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		i = 0
		goto e
	}
d:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	y = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), y)), c)
	if base.F64_lt(s, float64(0)) != 0 {
		goto v
	}
	z = s
w:
	i = base.I32_trunc_sat_f64_u(z)
	goto e
v:
	z = base.F64_add(base.F64_ceil(s), y)
	goto w
}
func Fn6074(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = Fn4877(m, s, 2, e, 0)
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
	F = *(*int32)(unsafe.Add(a, _consts[3]))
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
func Fn6222(m *base.Module, l0 int32, l1 int64, l2 int32) {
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
func Fn6243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var r, b, h, i, f, s, j, t, g int32
	var c, u, v, w, x, k, d, l, n, o, p, q, y, z, A int64
	r = m.G0
	b = r + -64
	m.G0 = b
	h = -1
	m.StepsLeft = e - 1
	i = Fn6239(m, l0, (l3^h)&1, l1, b)
	a = m.M
	e = m.StepsLeft
	if i != 0 {
		*(*int32)(unsafe.Add(a, _consts[31])) = i
		g = h
	} else {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l2)+24)) = c
		u = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l2)+16)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = w
		*(*int64)(unsafe.Add(a, uint32(l2)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+56)) = c
		x = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l2)+48)) = x
		*(*int64)(unsafe.Add(a, uint32(l2)+64)) = c
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l2)+100)) = f
		*(*int32)(unsafe.Add(a, uint32(l2)+84)) = f
		k = *(*int64)(unsafe.Add(a, uint32(b)+56))
		d = 1000000000
		l = base.I64_div_u_s(k, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+104)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+48))
		o = base.I64_div_u_s(n, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+88)) = o
		p = *(*int64)(unsafe.Add(a, uint32(b)+40))
		q = base.I64_div_u_s(p, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+72)) = q
		y = p - q*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(y)
		z = n - o*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(z)
		A = k - l*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(A)
		*(*int32)(unsafe.Add(a, uint32(l2)+140)) = f
		*(*int64)(unsafe.Add(a, uint32(l2)+132)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+124)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+116)) = c
		s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		j = (s - 2) & 255
		if 5 < uint32(j) {
			g = f
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[183])))
			*(*int32)(unsafe.Add(a, uint32(l2+24))) = t
			g = f
		}
	}
	m.G0 = b - -64
	m.StepsLeft = e
	return g
}
func Fn6269(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, v, w, h, x, y, z, i, j, A, B, k, d, C, D int32
	var l, E, F, G, n, o, H, I, e, J, K, p, L, N, O, q int32
	var r, P, Q, f, R, S, s, T, U, V, t, u, W, X int32
	var Y, Z, aa, ab int64
	_, _, _, _, _, _, _, _ = y, F, N, U, Y, Z, aa, ab
	g = *(*int32)(unsafe.Add(a, _consts[184]))
	if g != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, _consts[185]))
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if C != D {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n == o {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	Z = m.T0[H].(func(*base.Module, int32, int64, int32) int64)(m, d, base.I64_extend_i32_s(n-o), 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[186]))
	if e == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	K = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if J != K {
		goto j
	}
k:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q == r {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+36))
	m.StepsLeft = b - 1
	aa = m.T0[P].(func(*base.Module, int32, int64, int32) int64)(m, e, base.I64_extend_i32_s(q-r), 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, _consts[187]))
	if f == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	S = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if R != S {
		goto l
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t == u {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = b - 1
	ab = m.T0[W].(func(*base.Module, int32, int64, int32) int64)(m, f, base.I64_extend_i32_s(t-u), 1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn6221(m, l0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v != w {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != j {
		goto p
	}
q:
	k = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if k != 0 {
		c = k
		goto m
	}
	goto g
n:
	h = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, h, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return
p:
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Y = m.T0[A].(func(*base.Module, int32, int64, int32) int64)(m, c, base.I64_extend_i32_s(i-j), 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto q
h:
	l = 0
	E = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, d, l, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
j:
	p = 0
	L = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, e, p, p)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto k
l:
	s = 0
	T = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, f, s, s)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var h, L, y, i, r, j, N, z, k, s, l, O, t, n, u, o int32
	var P, A, B, b, c, g, C, Q, p, v, R, D, E, F, G, w int32
	var H, x, e, f, q, I, S, J, K int32
	h = 0
	if base.B2i32(l0&3 == h)|base.B2i32(l2 == h) == h {
		goto d
	}
	b = l0
	c = l2
	g = base.B2i32(l2 != h)
b:
	if g == 0 {
		goto c
	}
	C = l1 & 255
	Q = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	if base.B2i32(C == Q)|base.B2i32(uint32(c) < 4) == 0 {
		goto e
	}
	H = b
	x = c
f:
	if x == 0 {
		goto c
	}
	e = H
	f = x
a:
	q = e
	I = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(d, uint32(q))))
	if l1&255 == S {
		goto h
	}
	J = 1
	K = I - J
	if K != 0 {
		q = q + J
		I = K
		goto g
	}
c:
	m.StepsLeft = a
	return 0
d:
	L = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if L == l1&255 {
		goto i
	}
	y = 1
	i = l2 - y
	r = 0
	j = l0 + y
	if base.B2i32(j&3 == r)|base.B2i32(i == r) != 0 {
		b = j
		c = i
		g = base.B2i32(i != r)
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(d, uint32(j))))
	if N == l1&255 {
		e = j
		f = i
		goto a
	}
	z = 2
	k = l2 - z
	s = 0
	l = l0 + z
	if base.B2i32(l&3 == s)|base.B2i32(k == s) != 0 {
		b = l
		c = k
		g = base.B2i32(k != s)
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if O == l1&255 {
		e = l
		f = k
		goto a
	}
	t = 3
	n = l2 - t
	u = 0
	o = l0 + t
	if base.B2i32(o&t == u)|base.B2i32(n == u) != 0 {
		b = o
		c = n
		g = base.B2i32(n != u)
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(d, uint32(o))))
	if P == l1&255 {
		e = o
		f = n
		goto a
	}
	A = 4
	B = l2 - A
	b = l0 + A
	c = B
	g = base.B2i32(B != 0)
	goto b
i:
	e = l0
	f = l2
	goto a
e:
	p = b
	v = c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(d, uint32(p)))
	D = R ^ C*16843009
	E = -2139062144
	if (16843008-D|D)&E != E {
		e = p
		f = v
		goto a
	}
	F = 4
	G = p + F
	w = v - F
	if 3 < uint32(w) {
		p = G
		v = w
		goto j
	}
	H = G
	x = w
	goto f
h:
	m.StepsLeft = a
	return q
}
func Fn6385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var w, x, V, g, W, h, X, y, i, Y, o, d, z, A, B, C int32
	var p, D, E, F, q, G, H, Z, e, I, j, J, k, K, L, l int32
	var N, c, r, O, s, P, Q, R, t, u, S, v, T, n, U, f int32
	w = l1 & 255
	if w != 0 {
		goto f
	}
	if l0&3 == 0 {
		d = l0
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if V == 0 {
		goto g
	}
	g = l0 + 1
	if g&3 == 0 {
		d = g
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if W == 0 {
		e = g
		goto d
	}
	h = l0 + 2
	if h&3 == 0 {
		d = h
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if X == 0 {
		e = h
		goto d
	}
	y = 3
	i = l0 + y
	if i&y == 0 {
		d = i
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if Y == 0 {
		e = i
		goto d
	}
	o = l0 + 4
	if o&3 != 0 {
		e = o
		goto d
	}
	d = o
c:
	z = d - 5
	A = d - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	p = A + B
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = p
		goto h
	}
	F = C
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if Z != 0 {
		F = H
		q = q + G
		goto i
	}
	e = H
d:
	I = e - l0
j:
	m.StepsLeft = a
	return I + l0
a:
	m.StepsLeft = a
	return f
b:
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	O = -2139062144
	if (16843008-r|r)&O != O {
		v = c
		goto e
	}
	s = c
	P = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = P ^ w*16843009
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		v = s
		goto e
	}
	t = s + 4
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	S = -2139062144
	if (16843008-u|u)&S == S {
		s = t
		P = u
		goto k
	}
	v = t
e:
	T = v - 1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = T + 1
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if U == 0 {
		f = n
		goto a
	}
	if U != l1&255 {
		T = n
		goto l
	}
	f = n
	goto a
m:
	j = l0 + 1
	if j&3 == 0 {
		goto n
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(J == 0)|base.B2i32(J == l1&255) != 0 {
		f = j
		goto a
	}
	k = l0 + 2
	if k&3 == 0 {
		goto o
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(K == 0)|base.B2i32(K == l1&255) != 0 {
		f = k
		goto a
	}
	L = 3
	l = l0 + L
	if l&L == 0 {
		goto p
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if base.B2i32(N == 0)|base.B2i32(N == l1&255) != 0 {
		f = l
		goto a
	}
	c = l0 + 4
	goto b
f:
	if l0&3 == 0 {
		c = l0
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if x == 0 {
		goto q
	}
	if x != l1&255 {
		goto m
	}
	m.StepsLeft = a
	return l0
q:
	m.StepsLeft = a
	return l0
g:
	I = 0
	goto j
n:
	c = j
	goto b
o:
	c = k
	goto b
p:
	c = l
	goto b
}
func Fn6387(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, r, s, t, i, u, v, w, j, x, k, y, l, z, A, c int32
	var d, e, B, C, D, n, E, F, o, f, G, p, g, h, q, H int32
	var I, J, K int32
	if (l1^l0)&3 != 0 {
		goto d
	}
	if l1&3 == 0 {
		c = l1
		d = l0
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	if r == 0 {
		goto a
	}
	s = 1
	t = l0 + s
	i = l1 + s
	if i&3 == 0 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	if u == 0 {
		goto a
	}
	v = 2
	w = l0 + v
	j = l1 + v
	if j&3 == 0 {
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	if x == 0 {
		goto a
	}
	k = 3
	y = l0 + k
	l = l1 + k
	if l&k == 0 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	if z == 0 {
		goto a
	}
	A = 4
	c = l1 + A
	d = l0 + A
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = -2139062144
	if (16843008-e|e)&B != B {
		p = c
		g = e
		h = d
		goto c
	}
	C = c
	D = e
	n = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	E = 4
	F = n + E
	o = C + E
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	G = -2139062144
	if (16843008-f|f)&G == G {
		C = o
		D = f
		n = F
		goto h
	}
	p = o
	g = f
	h = F
c:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(g)
	if g&255 == 0 {
		goto a
	}
	q = p + 1
	H = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	if K != 0 {
		q = q + I
		H = J
		goto i
	}
a:
	m.StepsLeft = b
	return l0
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = l1
	g = L
	h = l0
	goto c
e:
	c = i
	d = t
	goto b
f:
	c = j
	d = w
	goto b
g:
	c = l
	d = y
	goto b
}
func Fn6431(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, E, e, l, F, n, G, o, H, p, q, r, s, I, t, J int32
	var f, K, L, u, N, O, P, d, v, h, Q, R, c, w, x, y int32
	var S, i, j, z, A, B, k, C, D, T, U int32
	var V int64
	g = 0
	E = m.G0
	e = E - 16
	m.G0 = e
	l = 1
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if F != l {
		goto e
	}
	o = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 7 {
		goto f
	}
	p = 6
	q = 9
	r = o
	s = 1
g:
	m.StepsLeft = a - 1
	Fn661(m, q, s, 0, p, r)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	m.G0 = e + 16
	m.StepsLeft = a
	return
f:
	t = l0 + 16
	J = *(*int32)(unsafe.Add(b, uint32(t)))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = J - 8
	f = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	K = Fn1123(m, e+12, f)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(b, uint32(f)+20))
	P = *(*int32)(unsafe.Add(b, uint32(f)+16))
	d = P
	v = g
	h = O
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 0 {
		goto j
	}
	goto d
e:
	n = 1
	m.StepsLeft = a - 1
	Fn660(m, n, n)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		p = g
		q = l
		r = g
		s = 0
		goto g
	}
b:
	m.StepsLeft = a
	return
h:
	u = 0
	m.StepsLeft = a - 1
	Fn4371(m, u, l1, u)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto d
j:
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if Q&4 != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(b, uint32(d)+20))
	c = R
	w = d + 24
l:
	if c == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if base.B2i32(x == 0)|base.B2i32(x == 10) != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch y - 4 {
	case 0:
		goto m
	case 1, 2, 3:
		goto c
	case 4:
		goto n
	default:
	}
	if y != 13 {
		goto c
	}
	i = c + 16
	j = 8482992
	z = 13
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A == B {
		goto p
	}
	D = A - B
q:
	if D == 0 {
		goto a
	}
c:
	T = *(*int32)(unsafe.Add(b, uint32(t)))
	m.StepsLeft = a - 1
	Fn1130(m, T, c, d)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
a:
	d = w
	v = c
	h = h - 1
	goto i
k:
	c = v
	w = d + 16
	goto l
n:
	V = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if V != 7308901816747256180 {
		goto c
	}
	goto a
m:
	S = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if S != 1702125924 {
		goto c
	}
	goto a
p:
	k = 1
	C = z - k
	if C != 0 {
		i = i + k
		j = j + k
		z = C
		goto o
	}
	D = 0
	goto q
}
func Fn6437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, B, p, d, C, g, h, D, c, q, r, s, t, j, E, F int32
	var G, i, H, u, k, I, l, n, v, w, o, J, K, L, x, N int32
	var y, O, P, Q, e, z int32
	var A, R, S int64
	f = 0
	B = m.G0
	p = 16
	d = B - p
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l3
	A = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*int64)(unsafe.Add(b, uint32(d))) = A
	C = m.G0
	g = C - p
	m.G0 = g
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = A
	h = l2 - l1
	D = m.G0
	c = D - 32
	m.G0 = c
	q = g + 8
	r = *(*int32)(unsafe.Add(b, uint32(q)+4))
	s = *(*int32)(unsafe.Add(b, uint32(q)))
	t = f
	j = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(s)+4))
	m.StepsLeft = a - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, c+16, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, _consts[3]))
	if G != 0 {
		e = f
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(c)+16))
	i = int32(int64(base.I32_wrap_i64(R)<<(uint(j<<3)%32)) | int64(t))
	H = *(*int32)(unsafe.Add(b, uint32(c)+24))
	u = H + j
	if uint32(u) < 4 {
		t = i
		j = u
		goto c
	}
	if h == -1 {
		goto d
	}
	k = h + 1
	if k&h == 0 {
		goto e
	}
	I = base.I32_rem_u_s(int32(-1), k)
	l = i
	n = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(-2-I) < uint32(l) {
		goto g
	}
	O = base.I32_rem_u_s(l, k)
	e = O
a:
	m.G0 = c + 32
	z = 16
	m.G0 = g + z
	m.G0 = d + z
	m.StepsLeft = a
	return e + l1
b:
	m.StepsLeft = a
	return 0
d:
	e = i
	goto a
e:
	e = i & h
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = 50
	P = *(*int32)(unsafe.Add(b, _consts[188]))
	m.StepsLeft = a - 1
	Fn4371(m, P, 8414534, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = f
	goto a
g:
	if n == 50 {
		goto h
	}
	v = 0
	w = v
	o = v
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(s)+4))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, c+16, r)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, _consts[3]))
	if L != 0 {
		e = f
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(c)+16))
	x = int32(int64(base.I32_wrap_i64(S)<<(uint(o<<3)%32)) | int64(w))
	N = *(*int32)(unsafe.Add(b, uint32(c)+24))
	y = N + o
	if uint32(y) < 4 {
		w = x
		o = y
		goto i
	}
	l = x
	n = n + 1
	goto f
}
func Fn6441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, z, d, n, A, o, B, C, c, p, e, D, E, F, G, H int32
	var q, r, s, t, I, J, g, u, v, w, h, i, j, k, l, K int32
	var L, N, x, O, P, y, Q, R int32
	_ = Q
	f = 0
	z = m.G0
	d = z - 80
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	if n&-2 != 2 {
		goto e
	}
	o = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 10 {
		goto f
	}
	c = o
g:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 7 {
		goto h
	}
	r = p
i:
	if r == 8 {
		goto b
	}
	h = 1
	i = c
	j = 6
	k = 0
	l = 9
c:
	m.StepsLeft = b - 1
	Fn661(m, l, h, k, j, i)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	m.G0 = d + 80
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn697(m, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if N == 8 {
		goto k
	}
l:
	if n != 2 {
		goto m
	}
	y = 0
n:
	m.StepsLeft = b - 1
	Q = Fn1745(m, d+8, c, y, l2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
e:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		h = 0
		i = f
		j = f
		k = f
		l = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	c = C + 8
	goto g
b:
	s = l0 - -64
	t = d + 56
	m.StepsLeft = b - 1
	I = Fn696(m, s, d+8, t, d+4)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != 0 {
		goto o
	}
	u = 12
p:
	v = 2
	if g != 0 {
		goto q
	}
	w = 9
r:
	h = v
	i = s
	j = u
	k = g
	l = w
	goto c
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(D) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn4433(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H - 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 7 {
		goto b
	}
	r = q
	goto i
o:
	u = 0
	goto p
q:
	w = v
	goto r
k:
	x = 0
	m.StepsLeft = b - 1
	Fn6150(m, x, 8192, l3, x)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	if P != 0 {
		goto d
	}
	goto l
m:
	y = l0 + 80
	goto n
}
func Fn6465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, h, c, r, s, t, i, j, u, v, w, x, y, z, A int32
	var B, C, D, E, k, F, d, G, H, e, I, l, J, n, K, L int32
	var N, o int32
	var f, O, p float64
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + q
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == 3 {
		k = l2
		goto c
	}
	if uint32(h) < 4 {
		k = l3
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r - 3 {
	case 0:
		goto a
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
	case 7:
		goto m
	default:
		d = l3
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = d
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if I == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	n = J - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4546(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto e
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = N
n:
	m.StepsLeft = b
	return o + 28
c:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = k
	o = l1
	goto n
a:
	d = l2
	goto b
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		d = l3
		goto b
	}
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B == 0 {
		d = l3
		goto b
	}
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4585(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if y == 0 {
		d = l3
		goto b
	}
	goto a
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < uint32(j) {
		goto a
	}
	if j == 0 {
		d = l3
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if u != 48 {
		goto a
	}
	d = l3
	goto b
h:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(f, f) != 0 {
		goto o
	}
	p = f
p:
	if base.F64_eq(p, float64(0)) != 0 {
		d = l3
		goto b
	}
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto a
	}
	d = l3
	goto b
o:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		O = *(*float64)(unsafe.Add(a, uint32(c)))
		p = O
		goto p
	}
e:
	m.StepsLeft = b
	return 0
}
func Fn6491(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, w, x, S, T, y, U, V, W, z, X, Y, e, n int32
	var Z, f, i, aa, j, ab, A, B, C, o, D, p, g, h, q, ac int32
	var ad, E, F, G, k, l, ae, af, ag, d, H, ah, I, J, K, r int32
	var s, t, u, ai, aj, L, N, v, ak, c, al, am, an, ao, ap, aq int32
	var ar, O int32
	_ = an
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(R-16)))
	if w == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	V = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	z = *(*int32)(unsafe.Add(a, _consts[189]))
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(z)+16))
	e = Y
	n = X * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if Z != 0 {
		goto k
	}
l:
	O = 24
	e = e + O
	n = n - O
	goto j
c:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
i:
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if x != 0 {
		goto m
	}
n:
	y = 0
	m.StepsLeft = b - 1
	Fn4371(m, y, 8410174, y)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	S = *(*int32)(unsafe.Add(a, uint32(x)+16))
	T = *(*int32)(unsafe.Add(a, _consts[172]))
	if S == T {
		goto c
	}
	goto n
k:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aa = m.G0
	j = aa - 16
	m.G0 = j
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ab != 1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+324))
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	C = *(*int32)(unsafe.Add(a, uint32(w)+20))
	o = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if D == o {
		k = C
		l = o
		goto d
	}
	p = B + 1
	g = C
	h = D
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q == 0 {
		goto p
	}
	if h == q {
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn6299(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ad = Fn6299(m, q)
	a = m.M
	b = m.StepsLeft
	if ac == ad {
		goto e
	}
	k = g
	l = h
d:
	m.StepsLeft = b - 1
	ae = Fn6299(m, l)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	ag = Fn6299(m, af)
	a = m.M
	b = m.StepsLeft
	if ae-ag != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if d != ah {
		c = i
		goto f
	}
	I = 16
	J = H + I
	K = i + I
	if J == K {
		goto q
	}
	r = J
	s = K
	t = d
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto s
	}
	u = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[190]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[190]))))
	if L == N {
		r = r + u
		s = s + u
		t = t - u
		goto r
	}
	v = L - N
g:
	if v != 0 {
		c = i
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ak
f:
	if l2 != 0 {
		goto t
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ap&64 == 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn722(m, l1, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = j + 16
	goto l
w:
	k = F
	l = o
	goto d
p:
	k = g
	l = h
	goto d
e:
	E = 1
	F = g + E
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if G != 0 {
		p = p + E
		g = F
		h = G
		goto o
	}
	goto w
q:
	v = 0
	goto g
s:
	v = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto g
t:
	m.StepsLeft = b - 1
	Fn5277(m, f, j)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	an = Fn4437(m, am, c, j)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
u:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
	goto v
}
func Fn6503(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	w = Fn4284(m, d)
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
	f = Fn4409(m, y+3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4471(m, f, h, 303)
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
	Fn5597(m, g, 8423479, 5, f, o)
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
	Fn5597(m, g, 8502865, 11, f, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn4406(m)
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
	Fn5597(m, g, 8445753, 4, f, c+16)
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
	Fn659(m)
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
	u = Fn4282(m, d)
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
	K = *(*int32)(unsafe.Add(a, _consts[191]))
	if K == g {
		goto h
	}
	m.StepsLeft = b - 1
	P = Fn4453(m, j, e, i)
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
	Fn6083(m, c, i, 3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn4453(m, j, e, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
