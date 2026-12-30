package p115

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p109"
	"math"
	"unsafe"
)

func Fn194(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn693(m, e, g, h, i, f)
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
	Fn195(m, l1, l, G, k, j)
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
	Fn692(m, 2, 3)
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
	K = Fn710(m, q, J)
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
	O = *(*int32)(unsafe.Add(a, _consts[1]))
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
	U = *(*int32)(unsafe.Add(a, _consts[0]))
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
func Fn279(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(t+l1<<2)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(n)
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = u
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = base.B2i32(v != -1)
	w = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if w != n {
		k = 0
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if x&128 != 0 {
		goto c
	}
d:
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	h = z << 2
	f = (h + 7) & -8
	e = *(*int32)(unsafe.Add(a, _consts[7]))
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
	d = Fn5034(m, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[7])) = d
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
	B = Fn4591(m, l0+44, l, c+16)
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
	Fn4521(m, 64, 9002814, c)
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
func Fn489(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, B, c, p, C, f, D, E, q, r, F, g, h, G, H, s int32
	var t, I, d, u, J, v, w, x, K, y, e, i, L, N, O, P int32
	var Q, R, z, A, j, k, l, n, S int32
	o = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p&-2 != 2 {
		goto f
	}
	f = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if D == 6 {
		goto g
	}
	q = 1
	m.StepsLeft = a - 1
	r = Fn710(m, f, q)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r == 0 {
		z = f
		A = q
		goto d
	}
	g = r
h:
	h = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if G == 6 {
		goto i
	}
	s = 2
	m.StepsLeft = a - 1
	t = Fn710(m, h, s)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if t == 0 {
		z = h
		A = s
		goto d
	}
	d = t
j:
	u = 0
	if p == 2 {
		e = u
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch J - 2 {
	case 0:
		goto k
	case 1:
		e = u
		goto b
	default:
	}
	v = 3
	w = l0 + 80
	m.StepsLeft = a - 1
	x = Fn714(m, w, v)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if x != 2 {
		goto l
	}
	j = w
	k = 2
	l = v
	n = 9
e:
	m.StepsLeft = a - 1
	Fn693(m, n, l, 0, k, j)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn692(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		j = o
		k = 0
		l = o
		n = 1
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	j = z
	k = 4
	l = A
	n = 9
	goto e
g:
	E = *(*int32)(unsafe.Add(b, uint32(f)))
	g = E
	goto h
i:
	H = *(*int32)(unsafe.Add(b, uint32(h)))
	d = H
	goto j
b:
	m.StepsLeft = a - 1
	i = Fn3264(m, g, 0, e)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if i != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	m.StepsLeft = a - 1
	Fn4519(m, 2, 8744615, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
l:
	if x != 0 {
		goto n
	}
	y = 128
o:
	e = y
	goto b
k:
	e = 128
	goto b
n:
	y = 0
	goto o
m:
	N = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	O = Fn787(m, d+16, N, i, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn706(m, 2, d, i)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto c
}
func Fn515(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, H, I, j, u, v, k, e, l, f, n, w, J, K int32
	var o, x, y, z, p, q, L, N, O, A, P, B, Q, r, C, R int32
	var S, D, T, U, g, d, s, V, t, W, X, Y, Z, h, aa, ab int32
	var ac, i, E int32
	F = m.G0
	c = F - 16
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	H = Fn730(m, G, 8851131, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = 8746901
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if v != 0 {
		goto f
	}
	z = u
g:
	p = z
	q = 0
d:
	m.StepsLeft = b - 1
	L = Fn24442(m, q)
	a = m.M
	b = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	m.StepsLeft = b - 1
	O = Fn24442(m, N)
	a = m.M
	b = m.StepsLeft
	if L-O == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	B = Fn4557(m, 57530296, j)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if B != 0 {
		r = B
		goto e
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	C = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if C != 0 {
		goto j
	}
k:
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	T = *(*int32)(unsafe.Add(a, uint32(D)+20))
	U = *(*int32)(unsafe.Add(a, uint32(D)+16))
	g = U
	d = base.B2i32(C != 0)
	s = T * 24
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto m
	}
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	k = j + 17
	e = u
	l = 4
	f = v
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	w = 0
	if base.B2i32(n == w)|base.B2i32(l == w) != 0 {
		p = e
		q = f
		goto d
	}
	if f != n {
		goto o
	}
p:
	o = 1
	x = e + o
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if y != 0 {
		k = k + o
		e = x
		l = l - o
		f = y
		goto n
	}
	z = x
	goto g
o:
	m.StepsLeft = b - 1
	J = Fn24442(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	K = Fn24442(m, n)
	a = m.M
	b = m.StepsLeft
	if J != K {
		p = e
		q = f
		goto d
	}
	goto p
h:
	m.StepsLeft = b - 1
	A = Fn4556(m, 57530296, 8687052, 4)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	r = P
	goto e
j:
	m.StepsLeft = b - 1
	R = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto k
m:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if V == 0 {
		i = d
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if W != 1 {
		i = d
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if X != r {
		i = d
		goto c
	}
	if d == 0 {
		goto q
	}
r:
	h = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aa&64 == 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn757(m, l1, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = 1
c:
	E = 24
	g = g + E
	d = i
	s = s - E
	goto l
q:
	m.StepsLeft = b - 1
	Y = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	goto r
s:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
	goto t
}
func Fn640(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	U = Fn5067(m, l0, n, 0)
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
	Fn627(m, l0, l1, 0, l2)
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
	O = Fn5067(m, l0, j, 0)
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
	R = int32(*(*uint16)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(R)
	Z = *(*int64)(unsafe.Add(a, _consts[10]))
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
	I = Fn5067(m, l0, f, 0)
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
func Fn713(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[11]))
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
	e = Fn3247(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[11]))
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
	N = Fn3250(m, q, l1)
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
	d = Fn4821(m, c+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	t = 9076941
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
	v = 9076941
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	if f != 0 {
		goto s
	}
	w = 9076941
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4519(m, 8192, 8767444, c)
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
	Fn4986(m, e)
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
	Fn4986(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	U = *(*int32)(unsafe.Add(a, _consts[13]))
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
	F = *(*int32)(unsafe.Add(a, _consts[12]))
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
	L = Fn3244(m, k)
	a = m.M
	b = m.StepsLeft
	q = L
	goto i
k:
	s = r
	goto l
m:
	t = 9004447
	goto n
o:
	u = d + 16
	goto p
q:
	v = f
	goto r
s:
	w = 9014400
	goto t
u:
	m.StepsLeft = b - 1
	Fn24569(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
v:
	m.StepsLeft = b - 1
	Fn24569(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn1042(m *base.Module, l0 int32, l1 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[14]))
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
	Fn693(m, A, z, C, D, B)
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
	aD = Fn1032(m, f)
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
	Fn692(m, F, F)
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
	f = Fn1031(m, l1)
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
	T = Fn1019(m, g, base.I64_extend_i32_s(p>>31)+(aH-aI), S, ar)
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
	au = Fn1019(m, f, aJ, as, (at^-1)&1)
	a = m.M
	b = m.StepsLeft
	h = au
b:
	m.G0 = g + 16
	if h == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1027(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b
	return
o:
	aA = *(*int32)(unsafe.Add(a, _consts[14]))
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
	ao = Fn1019(m, f, base.I64_extend_i32_u(am)+(aF+aG), P, an)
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
	ay = Fn1019(m, f, base.I64_extend_i32_s(q>>31)+(aK-aL), U, ax)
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
func Fn1104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	C = Fn4454(m, l0, l1, l2, l3, l4)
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
	g = 8432574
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
func Fn1425(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8782321
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn1420(m, 2, c)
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
	H = Fn905(m, o, 128, 8521699, c+32)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8773586
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = o
	m.StepsLeft = a - 1
	Fn1420(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l0
	r = *(*int32)(unsafe.Add(b, _consts[15]))
	if r != 0 {
		goto h
	}
	l = 8924963
i:
	m.StepsLeft = a - 1
	Fn1416(m, l, c+48)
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
	y = *(*int32)(unsafe.Add(b, _consts[15]))
	if y == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	B = Fn24556(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	C = Fn1329(m, i, B)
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
	l = 9032301
	goto i
a:
	m.StepsLeft = a
	return
c:
	E = *(*int32)(unsafe.Add(b, _consts[15]))
	if E != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	F = Fn1329(m, 9060264, 11)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	w = Fn1329(m, 9034628, 2)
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
	Fn1429(m, i, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1432(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, x, g, k, l, n, y, o, p, q, r, z, s, t int32
	var u, A, v, B, C, f, d, e, D, w, E, c, F, G, H, I int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto d
	}
	if h == 0 {
		goto b
	}
	g = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k == 6 {
		goto e
	}
	l = 1
	if k == l {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn710(m, g, 1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if n != 0 {
		t = n
		goto c
	}
	o = 9
	p = 5
	q = g
	r = l
f:
	m.StepsLeft = b - 1
	Fn693(m, o, r, 0, p, q)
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
	c = Fn5009(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	I = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(I)
	m.StepsLeft = b
	return
c:
	u = t + 16
	m.StepsLeft = b - 1
	A = Fn24556(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	v = Fn4555(m, 57530296, u, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
	f = 0
h:
	if f == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	d = Fn24556(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5034(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	w = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+w))) = uint8(E)
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == 0 {
		goto b
	}
	t = s
	goto c
d:
	i = 1
	j = 0
	m.StepsLeft = b - 1
	Fn692(m, j, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		o = i
		p = j
		q = 0
		r = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(v)+48))
	f = C
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
j:
	base.MemoryCopy(m, w, f, d)
	goto k
}
func Fn1473(m *base.Module, l0 int32) {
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
	j = *(*int32)(unsafe.Add(b, _consts[18]))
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
	w = *(*int32)(unsafe.Add(b, _consts[15]))
	if w == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	N = *(*int32)(unsafe.Add(b, uint32(l)+12))
	m.StepsLeft = a - 1
	O = Fn1329(m, l+16, N)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn1329(m, 9032327, 4)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1474(m, c, 2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn1329(m, 9032327, 4)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1474(m, c, 1)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn1329(m, 9076890, 1)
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
	Fn1417(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 8671385
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 8671398
	*(*int32)(unsafe.Add(b, uint32(d))) = 8664107
	m.StepsLeft = a - 1
	Fn1418(m, 3, d)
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
	x = Fn1329(m, 8909388, 4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn1329(m, 8925144, 14)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	B = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	C = Fn1329(m, k+16, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn1329(m, 8924994, 19)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1474(m, c, 2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn1329(m, 8924994, 19)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1474(m, c, 1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn1329(m, 9060264, 11)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto l
h:
	m.StepsLeft = a - 1
	Fn1419(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1503(m *base.Module, l0 int32, l1 int32) {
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
	L = Fn720(m, H, ad)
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
	Fn693(m, ag, ae, 0, ah, af)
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
	Fn692(m, ab, ab)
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
func Fn1643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	k = Fn723(m, e, 1)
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
	Fn698(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	q = e
i:
	m.StepsLeft = b - 1
	Fn4702(m, q)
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
	B = Fn718(m, l2, c+12, 2)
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
	Fn698(m, 2, 0, l2)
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
	G = Fn718(m, l3, c+8, 3)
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
	Fn1641(m, l0, h, J, p, o)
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
	Fn698(m, 3, 1, l3)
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
func Fn1721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = *(*int32)(unsafe.Add(b, _consts[13]))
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
	J = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	Fn4525(m, J, 8470879, c)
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
	G = *(*int32)(unsafe.Add(b, _consts[13]))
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
func Fn2212(m *base.Module, l0 int32, l1 int32) {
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
	B = Fn730(m, A, 8617559, f+-32)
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
	d = Fn5042(m, 1, 20)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 9722460
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I & 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	q = Fn100(m, d, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	N = Fn3206(m, L, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	if r != 0 {
		goto i
	}
	i = 57620076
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
	U = Fn24543(m, h+16, e+16, v)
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
	Fn3111(m, d, 0, 8, 2, 1, 45, 8975305, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn96(m, q)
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
	Fn700(m, 2, 8480386, 0)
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
	P = Fn4540(m, e)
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
	Fn3111(m, d, 0, 8, 2, 1, 45, 8979440, f+-48)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn5010(m)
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
	J = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	t = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = t
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	v = Fn3262(m, u, c, d+16, h, h)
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
	Fn4986(m, c)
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
	F = Fn4723(m, k)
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
	Fn4702(m, k)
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
	Fn3112(m, l0, 0, 2, 1, 39, 9026890, d)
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
	Fn4702(m, d+16)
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
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[24]))) = uint8(p)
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
func Fn2279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn2281(m, l1, 1, l0, l2)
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
	l = Fn2281(m, l1, 2, l0+8, l2)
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
	o = Fn2281(m, l1, 16, l0+56, l2)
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
	q = Fn2281(m, l1, 32, l0 - -64, l2)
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
	x = Fn2281(m, l1, 4, l0+16, l2)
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
	P = Fn2281(m, l1, 0, l0+40, l2)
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
	u = Fn2281(m, l1, 4, l0+32, l2)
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
	A = Fn2281(m, l1, 0, e, l2)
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
func Fn2362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, o, p, q, z, A, B, i, r, C, j, s, h, e, D int32
	var E, t, d, F, G, u, f, k, g, v, H, w, l, x, n, I int32
	var J, K, L int32
	m.StepsLeft = b - 1
	c = Fn2332(m, l0, l1)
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
	L = *(*int32)(unsafe.Add(a, _consts[25]))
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
	d = Fn5034(m, h&-8+24)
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
	K = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	m.StepsLeft = b
	return 0
}
func Fn2579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2950(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn4563(m, E)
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
	Fn4702(m, l0)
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
	N = *(*int32)(unsafe.Add(a, _consts[27]))
	O = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	x = Fn104(m, i, 8617313, N, O)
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
	Q = Fn928(m, x, 536870915, f+12, 1)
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
	W = Fn4592(m, k, h, i)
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
	U = Fn4608(m, k, t, i)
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
func Fn2958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	h = Fn5019(m)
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
	Fn3260(m, j, B, C, k, 6, b, k, k)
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
	Fn4986(m, G)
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
	d = Fn24556(m, l3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	e = Fn5034(m, d&-8+24)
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
func Fn3021(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(b, _consts[29]))
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if B == 6 {
		goto g
	}
	t = 1
	m.StepsLeft = a - 1
	u = Fn710(m, f, t)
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
	Fn693(m, l, o, 0, k, n)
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
	Fn692(m, r, 2)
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
	h = Fn714(m, v, 2)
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
	P = Fn1340(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, _consts[29])) = 1
	d = e + 12
	j = 17
	m.StepsLeft = a - 1
	S = Fn343(m, 8444384, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = S
	m.StepsLeft = a - 1
	T = Fn343(m, 8449272, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = T
	m.StepsLeft = a - 1
	U = Fn343(m, 8619971, 14)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = U
	m.StepsLeft = a - 1
	V = Fn343(m, 8741573, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = V
	m.StepsLeft = a - 1
	W = Fn343(m, 8649585, 16)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = W
	m.StepsLeft = a - 1
	y = Fn4530(m, 8733119)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn673(m, g, d, y)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[29])) = s
	m.StepsLeft = a - 1
	aa = Fn1339(m, l1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn1338(m)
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
	*(*int32)(unsafe.Add(b, _consts[29])) = 1
	c = e + 12
	i = 17
	m.StepsLeft = a - 1
	G = Fn343(m, 8444384, i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = G
	m.StepsLeft = a - 1
	H = Fn343(m, 8449272, i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = H
	m.StepsLeft = a - 1
	I = Fn343(m, 8619971, 14)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = I
	m.StepsLeft = a - 1
	J = Fn343(m, 8741573, i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = J
	m.StepsLeft = a - 1
	K = Fn343(m, 8649585, 16)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = K
	m.StepsLeft = a - 1
	w = Fn4530(m, 8733119)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn673(m, g, c, w)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, w)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[29])) = s
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
i:
	x = 0
	m.StepsLeft = a - 1
	Fn4525(m, x, 8547420, x)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3023(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn710(m, f, j)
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
	Fn693(m, l, o, 0, p, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	r = Fn4558(m, D, q)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(E)+20))
	F = *(*int32)(unsafe.Add(a, _consts[25]))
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
	e = Fn5034(m, d&-8+24)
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
	Fn692(m, i, i)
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
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[30])))
	w = I
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	G = *(*int32)(unsafe.Add(a, _consts[25]))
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
func Fn3086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ag = Fn24542(m, 8810875, t, 4)
	a = m.M
	b = m.StepsLeft
	if ag == I {
		goto A
	}
	J = 0
	m.StepsLeft = b - 1
	c = Fn24568(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == J {
		j = J
		goto d
	}
	K = 0
	base.MemoryFill(m, c, K, int32(112))
	m.StepsLeft = b - 1
	ah = Fn24547(m, f, 43)
	a = m.M
	b = m.StepsLeft
	if ah == K {
		goto B
	}
	v = I
C:
	m.StepsLeft = b - 1
	ai = Fn24547(m, f, 101)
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
	am = Fn24385(m, i)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
e:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 15851
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 15852
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 15853
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15854
	m.StepsLeft = b - 1
	an = Fn24521(m, c)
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
	*(*int32)(unsafe.Add(a, _consts[31])) = 28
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
	aj = Fn24347(m, i, 2, h+16)
	a = m.M
	b = m.StepsLeft
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	L = ak
	goto E
F:
	N = 0
	m.StepsLeft = b - 1
	O = Fn24347(m, i, 3, N)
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
	al = Fn24347(m, i, 4, h)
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
	*(*int32)(unsafe.Add(a, _consts[31])) = 8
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
	*(*int32)(unsafe.Add(a, _consts[31])) = 8
	X = -1
	goto Q
l:
	m.StepsLeft = b - 1
	aq = Fn24503(m, Y)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		goto m
	}
	m.StepsLeft = b
	return 0
}
func Fn3131(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, g, w, h, i, x, y, e, z, A, B, C, j, k, l int32
	var n, o, p, q, D, c, E, r, F, s, d, t, G, H, I, J int32
	var K, L, N, O, P, Q, u, R, S int32
	f = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != f {
		goto e
	}
	i = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 9 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	if j != 0 {
		goto h
	}
	k = 9
i:
	if j != 0 {
		goto j
	}
	l = 14
k:
	n = l
	o = k
	p = i
	q = 1
l:
	m.StepsLeft = b - 1
	Fn693(m, o, q, 0, n, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if E&128 != 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if s == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if d == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+24))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
	m.StepsLeft = b - 1
	Fn3104(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn98(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	m.StepsLeft = b - 1
	Fn3105(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn96(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	S = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	m.StepsLeft = b
	return
e:
	g = 1
	m.StepsLeft = b - 1
	Fn692(m, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		h = 0
		n = h
		o = f
		p = 0
		q = h
		goto l
	}
a:
	m.StepsLeft = b
	return
f:
	y = *(*int32)(unsafe.Add(a, _consts[27]))
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[28]))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == B {
		goto b
	}
	m.StepsLeft = b - 1
	Fn699(m, 1, 8734689, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto g
h:
	k = 1
	goto i
j:
	l = 0
	goto k
m:
	r = 0
	m.StepsLeft = b - 1
	Fn24281(m, r, 2, 8771810, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn3104(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	P = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn98(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = u
	m.StepsLeft = b - 1
	Fn3105(m, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3150(m *base.Module, l0 int32, l1 int32) {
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
	p = *(*int32)(unsafe.Add(b, _consts[13]))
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
	Fn693(m, h, g, 0, j, i)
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
	Fn3104(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	P = Fn3183(m, d, 10, v, v)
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
	U = Fn3197(m, d, T)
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
	Fn3107(m, d)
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
	Fn692(m, k, k)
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
	I = Fn717(m, f, c+12, t)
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
	C = *(*int32)(unsafe.Add(b, _consts[27]))
	e = *(*int32)(unsafe.Add(b, uint32(n)))
	D = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if C == D {
		goto e
	}
	E = *(*int32)(unsafe.Add(b, _consts[28]))
	F = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if E == F {
		goto e
	}
	m.StepsLeft = a - 1
	Fn699(m, 1, 8734689, 0)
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
	Fn700(m, 2, 8972761, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	Fn3107(m, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn24281(m, w, 2, 9026256, w)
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
func Fn3224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn3212(m, l0, 8, l2)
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
	C = Fn3213(m, j, i+15)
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
	f = Fn24556(m, w)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn5034(m, f&-8+24)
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
	I = Fn3174(m, j, 3)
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
	Fn4986(m, r)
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
	K = Fn3174(m, j, 3)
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
	Fn24536(m, e, d, 4, l3)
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
	E = Fn5039(m, e, o, 4, 0)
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
	Fn4986(m, O)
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
func Fn3228(m *base.Module, l0 int32, l1 int32) {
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
func Fn3507(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4685(m, f)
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
	A = Fn3328(m, e, h, 1, int32(uint32(z)>>31), d+12)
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
	Fn4701(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn3556(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4724(m, f)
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
	Fn4701(m, S)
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
	Fn4986(m, c)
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
func Fn3595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	if p != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[34])))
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
	Fn4702(m, c)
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
	Fn4685(m, l0)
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
	Fn4685(m, l0)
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
	Fn4424(m, l0)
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
	Fn4702(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn4424(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3702(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn5034(m, e&-8+24)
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
	Fn4986(m, c)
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
func Fn3731(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn3344(m, l0+4, w, e+12, x+y)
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
	d = Fn5010(m)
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
	Fn4701(m, Q)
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
	Fn4701(m, D)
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
func Fn4050(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = *(*int32)(unsafe.Add(a, _consts[13]))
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
	o = Fn711(m, n, 1)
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
	Fn4702(m, c+16)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
k:
	m.StepsLeft = b - 1
	Fn4519(m, 8192, 8768703, 0)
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
	E = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn4702(m, n)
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
		t = 8620815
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
	T = Fn688(m, g)
	a = m.M
	b = m.StepsLeft
	e = T
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4527(m, 8601921, c)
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
	t = 8667609
	goto e
q:
	e = 8681756
	goto b
s:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	e = S + 16
	goto b
}
func Fn4079(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[11])) = b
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
	J = 57528468
n:
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	K = I + ae<<2
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if af == 3 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn161(m, b, K)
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
	X = *(*int32)(unsafe.Add(a, _consts[35]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+n)))
	H = Y
	goto j
k:
	ab = *(*int32)(unsafe.Add(a, _consts[35]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+i)))
	I = ac
	goto l
m:
	J = 57528472
	goto n
o:
	m.StepsLeft = c
	return 0
}
func Fn4088(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4724(m, f)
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
	Fn4701(m, P)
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
	Fn4084(m, e, h, c, l1, l0)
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
	Fn4986(m, d)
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
	Fn3657(m, i, o, l1, l0)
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
func Fn4108(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn3271(m, 0, G)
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
	Fn4701(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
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
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if ab != 1 {
		C = A
		goto e
	}
	D = A
o:
	m.StepsLeft = b - 1
	ad = Fn3348(m, l0, D)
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
	Fn4701(m, L)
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
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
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
func Fn4116(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn212(m, l0+E, r, F, j, f)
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
	N = Fn434(m, 57624908, d+12)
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
func Fn4205(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3323(m, c+12, i, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if l != 0 {
		goto g
	}
	n = 57623504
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
	E = Fn4823(m, D, c+12, c+8, 0)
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
	Fn4525(m, 0, 8583661, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	d = 57623504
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
func Fn4394(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3815(m, p, f, l1, l0)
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
	Fn3811(m, j, f, 14, l1, l0)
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
	Fn3309(m, c)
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
func Fn4406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3317(m, c, l1)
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
	Fn4519(m, 2, 8772439, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn4715(m, c, 0)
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
	Fn3318(m, l2)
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
	Fn4519(m, 2, 8772439, k)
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
	t = Fn4708(m, g+16, s, d+12, j, 1, j, d+11)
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
	Fn3317(m, c, l1)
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
	Fn4519(m, 2, 9022830, d)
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
func Fn4438(m *base.Module, l0 int32) int32 {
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
	h = Fn4563(m, v)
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
	Fn4571(m, h)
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
		L = Fn4541(m, c+16, K)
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
func Fn4568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	N = Fn5034(m, k)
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
	y = Fn5034(m, i)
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
	q = Fn4984(m, g<<4|8)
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
	u = Fn5019(m)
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
	s = Fn5046(m, 136)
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
	w = Fn5046(m, i)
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
	D = Fn4984(m, d<<5)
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
	H = Fn5022(m)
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
	F = Fn5046(m, 256)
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
	K = Fn5046(m, k)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
	goto e
}
func Fn4962(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, b, c, g, f int32
	e = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	b = 0
	c = l0 + 12
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b == e {
			break
		}
		g = *(*int32)(unsafe.Add(d, uint32(c)))
		f = int32(*(*uint16)(unsafe.Add(d, uint32(g))))
		if base.B2i32(f == 258)|base.B2i32(f == 549) != 0 {
			break
		}
		b = b + 1
		c = c + 4
		continue
		break
	}
	m.StepsLeft = a
	return base.B2i32(uint32(b) < uint32(e))
}
func Fn5117(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, w, c, x, d, y, z, k, l, n, f, o, p, A, e int32
	var q, B, C, r, D, E, F, G, H, g, s, I, t, J, K, L int32
	var u, v, N, h int32
	var O, P int64
	i = 0
	if l0 == i {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != -1 {
		h = j
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	c = m.T0[w].(func(*base.Module, int32) int32)(m, 88)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		h = -1
		goto b
	}
	base.MemoryFill(m, c, int32(0), int32(88))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	m.StepsLeft = b - 1
	d = Fn5108(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	if d == 0 {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if l != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	O = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = P
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = L
	m.StepsLeft = b - 1
	u = Fn5121(m, c)
	a = m.M
	b = m.StepsLeft
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	m.StepsLeft = b - 1
	Fn5112(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	h = u
b:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn5112(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if 0 < n {
		goto h
	}
	t = l
i:
	J = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto g
h:
	f = 0
	o = n
	p = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e = *(*int32)(unsafe.Add(a, uint32(A+f)))
	if e != 0 {
		goto k
	}
	g = o
l:
	s = p + 1
	if s < g {
		f = f + 4
		o = g
		p = s
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	t = I
	goto i
k:
	q = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if q != 0 {
		goto m
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if r != 0 {
		goto o
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g = H
	goto l
m:
	B = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto n
o:
	D = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5198(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	c := m.M
	var d, t, n, u, v, o, w, x, g, y, h, a, b, i, j, k int32
	var z, A, p, B, q, r, s, l, e int32
	d = 0
	if l0 == d {
		e = d
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	switch t | 32 - 99 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		e = d
	case 6:
		a = 8564001
		b = l0
		goto a
	case 10:
		goto g
	case 11:
		goto h
	case 15:
		goto i
	case 16:
		goto j
	}
b:
	m.StepsLeft = f
	return e
a:
	i = b + 1
	if i != a {
		goto k
	}
l:
	s = 0
m:
	l = s
d:
	e = base.B2i32(l == 0)
	goto b
c:
	a = h
	b = l0
	goto a
j:
	h = 8765287
	goto c
i:
	h = 8399549
	goto c
h:
	x = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if x&223 != 79 {
		e = d
		goto b
	}
	g = l0 + 2
	y = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	switch y | 32 - 104 {
	case 0:
		a = 8661302
		b = g
		goto a
	default:
		e = d
		goto b
	case 10:
		goto n
	case 11:
		goto o
	case 15:
		goto p
	}
g:
	h = 8706068
	goto c
f:
	v = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	switch v | 32 - 101 {
	case 0:
		goto q
	default:
		e = d
		goto b
	case 4:
		a = 8782350
		b = l0 + 1
		goto a
	}
e:
	n = l0 + 1
	u = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	switch u | 32 - 104 {
	case 0:
		a = 8783195
		b = n
		goto a
	default:
		e = d
		goto b
	case 7:
	}
	a = 8464410
	b = n
	goto a
q:
	o = l0 + 2
	w = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	switch w | 32 - 99 {
	case 0:
		a = 8687582
		b = o
		goto a
	default:
		e = d
		goto b
	case 3:
	}
	a = 8555543
	b = o
	goto a
p:
	a = 8563942
	b = g
	goto a
o:
	a = 8734347
	b = g
	goto a
n:
	a = 8662169
	b = g
	goto a
k:
	if i == 0 {
		goto r
	}
	if a == 0 {
		goto s
	}
	j = i
	k = a
t:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	z = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	A = int32(*(*uint8)(unsafe.Add(c, uint32(z)+uint32(_consts[39]))))
	p = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	B = int32(*(*uint8)(unsafe.Add(c, uint32(p)+uint32(_consts[39]))))
	q = A - B
	if q != 0 {
		s = q
		goto m
	}
	r = 1
	if p != 0 {
		j = j + r
		k = k + r
		goto t
	}
	goto l
r:
	l = -1
	goto d
s:
	l = 1
	goto d
}
func Fn5251(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, e, s, t, u, v, c, w, f, g, x, h, i, y, d int32
	var j, z, A, B, C, D, k, E, F, G, l, n, H, o, p, I int32
	var J, K int32
	if l0 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	t = Fn5428(m, l0+108, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = t & v
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if w != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if g&30 != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	d = y
f:
	if d == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn5078(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	if j != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6065(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if B != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+92))
	n = l | 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = n
	H = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if H != 0 {
		goto j
	}
	p = n
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if I == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = p | 2
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if J&2 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = K | 4
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = x
	goto f
e:
	d = (0 - g&1) & 8932494
	goto f
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+360)))
	if C&4 != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn5449(m, c, 8619981, 8866314, 8741413)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6065(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b
	return
j:
	o = l | 9
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = o
	p = o
	goto k
}
func Fn5459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = Fn5078(m, o)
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
	t = Fn5078(m, 9076941)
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
	c = Fn5175(m, 50)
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
	x = Fn5078(m, 9076941)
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
	T = Fn5177(m, c)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5178(m, c)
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
	Fn5178(m, c)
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
	L = Fn5188(m, c, 9014220, 1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	P = Fn5189(m, c, O)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn5188(m, c, 8925915, 1)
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
	k = Fn5310(m, j, i)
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
	G = Fn5189(m, c, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[38]))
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
	D = Fn5189(m, c, j)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = a - 1
	Fn5457(m, c, d)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, v, G, w, o, H, I, J, K, x, L, d, N, y, e, O int32
	var z, g, p, q, r, A, P, B, h, Q, C, j, s, t, u, D int32
	var R, E, i, S, F, f, T, U, V, W, k, X, Y, l, c int32
	n = 1
	if l2 == 0 {
		c = n
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	if l0 == v {
		c = n
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G == 18 {
		c = n
		goto a
	}
	w = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if base.B2i32(l1 == w)|base.B2i32(o == w) != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if H != 120 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if I != 109 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if J != 108 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if K != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn5497(m, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	if x != 0 {
		l = x
		goto c
	}
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return c
h:
	c = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	goto h
b:
	d = l0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N != 1 {
		goto j
	}
	e = d
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if O == 1 {
		goto l
	}
m:
	f = 0
	if base.B2i32(l1 == f)|o != 0 {
		c = f
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if T != 120 {
		c = f
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if U != 109 {
		c = f
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if V != 108 {
		c = f
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if W != 0 {
		c = f
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn5498(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto g
	}
	if k == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = k
	l = k
	goto c
g:
	m.StepsLeft = b
	return 0
j:
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if y != 0 {
		d = y
		goto i
	}
	goto h
l:
	z = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if z != 0 {
		goto o
	}
p:
	if l0 == e {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if j == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if s == l1 {
		goto q
	}
	if s == 0 {
		goto r
	}
	if l1 == 0 {
		goto s
	}
	t = s
	u = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if D != R {
		goto u
	}
	E = 1
	if D != 0 {
		t = t + E
		u = u + E
		goto t
	}
	i = 1
d:
	if i == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if S != 0 {
		l = j
		goto c
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if F != 0 {
		e = F
		goto k
	}
	goto m
o:
	g = z
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if p == l1 {
		goto w
	}
	if p == 0 {
		goto x
	}
	if l1 == 0 {
		goto y
	}
	q = p
	r = l1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if A != P {
		goto A
	}
	B = 1
	if A != 0 {
		q = q + B
		r = r + B
		goto z
	}
	h = 1
e:
	if h != 0 {
		goto B
	}
C:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if C != 0 {
		g = C
		goto v
	}
	goto p
w:
	h = 1
	goto e
x:
	h = 0
	goto e
y:
	h = 0
	goto e
A:
	h = 0
	goto e
B:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Q != 0 {
		l = g
		goto c
	}
	goto C
q:
	i = 1
	goto d
r:
	i = 0
	goto d
s:
	i = 0
	goto d
u:
	i = 0
	goto d
n:
	m.StepsLeft = b
	return -1
}
func Fn5598(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, d, r, s, g, t, u, v, w, x int32
	var y, z, A, B, C, D, E, h, e, F, i int32
	var f, j int64
	k = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	c = m.T0[k].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	q = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	d = m.T0[q].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	if l1 != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
d:
	if l1 == 0 {
		i = 0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	m.StepsLeft = b - 1
	Fn5536(m, n, 0, o, 12, l1+136)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
i:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = E * 40
	if h != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	if l1 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
b:
	i = c
	goto c
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = 42949672960
	s = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	g = m.T0[s].(func(*base.Module, int32) int32)(m, 400)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	if g != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	m.StepsLeft = b - 1
	Fn5536(m, w, 0, x, 12, l1+136)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
j:
	base.MemoryFill(m, g, int32(0), h)
	goto k
	goto b
}
func Fn5600(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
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
	l = Fn5493(m, B)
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
	D = Fn5604(m, l0, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5577(m, l0, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	G = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5605(m, l0, 1)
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
	Fn5578(m, N, n)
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
	Fn5536(m, P, 0, Q, 12, h+136)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5603(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, H, v, k, I, w, n, x, e, o, y, p, z, q, A, B int32
	var g, h, i, C, r, l, D, f, j, s, J, t, E, u, c, F int32
	var G, K int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H != 9 {
		goto g
	}
	if l0 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto c
	}
	k = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if I == 1 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if w != 0 {
		k = w
		goto h
	}
c:
	n = 0
j:
	if n != 0 {
		e = n
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		c = d
		goto a
	}
	e = x
d:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 18 < uint32(o) {
		c = d
		goto a
	}
	y = int32(1) << (uint(o) % 32)
	if y&408 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if q == 0 {
		c = d
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if A == 0 {
		c = d
		goto a
	}
	F = q
	G = A
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	m.StepsLeft = b
	return K<<8 | G
a:
	m.StepsLeft = b
	return c
g:
	e = l0
	goto d
i:
	n = k
	goto j
m:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == 0 {
		c = d
		goto a
	}
	g = B
	h = d
	i = 2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 1 < uint32(C-3) {
		f = h
		j = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if r == 0 {
		f = h
		j = i
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if l == 0 {
		f = h
		j = i
		goto b
	}
	if i == 1 {
		goto n
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if D != 0 {
		goto o
	}
	f = l
	j = 1
b:
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if s == 0 {
		goto f
	}
	switch C - 5 {
	case 0, 9:
		goto f
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if J != 17 {
		g = s
		h = f
		i = j
		goto e
	}
f:
	if g == e {
		c = f
		goto a
	}
	t = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if E != 0 {
		g = E
		h = f
		i = j
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if u == 0 {
		c = f
		goto a
	}
	if u != e {
		t = u
		goto p
	}
	c = f
	goto a
k:
	if y&6 != 0 {
		goto m
	}
	if o != 18 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p == 0 {
		c = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if z == 0 {
		c = d
		goto a
	}
	F = p
	G = z
	goto l
o:
	c = D<<8 | l
	goto a
n:
	m.StepsLeft = b
	return l<<8 + h
}
func Fn5616(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = 8449618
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
	w = 8449618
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
func Fn6073(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn5295(m, g, f+28, 1)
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
	Fn6070(m, l0, 1, 8883038)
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
		p = 8669706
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
	p = 8718094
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
	Fn6067(m, l0, r, l1, t, j, j, j, j, 9048617, f)
	c = m.M
	d = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	goto c
br:
	a = 8619426
	goto a
bq:
	a = 8400753
	goto a
bp:
	a = 8680413
	goto a
bo:
	a = 8680442
	goto a
bn:
	a = 8627982
	goto a
bm:
	a = 8770424
	goto a
bl:
	a = 8765209
	goto a
bk:
	a = 8457584
	goto a
bj:
	a = 8537328
	goto a
bi:
	a = 8620855
	goto a
bh:
	a = 8423480
	goto a
bg:
	a = 8537406
	goto a
bf:
	a = 8537133
	goto a
be:
	a = 8535892
	goto a
bd:
	a = 8391907
	goto a
bc:
	a = 8629105
	goto a
bb:
	a = 8423855
	goto a
ba:
	a = 8478919
	goto a
a9:
	a = 8629738
	goto a
a8:
	a = 8614694
	goto a
a7:
	a = 8714969
	goto a
a6:
	a = 8695901
	goto a
a5:
	a = 8757979
	goto a
a4:
	a = 8478044
	goto a
a3:
	a = 8586634
	goto a
a2:
	a = 8761235
	goto a
a1:
	a = 8390645
	goto a
a0:
	a = 8394728
	goto a
aZ:
	a = 8762665
	goto a
aY:
	a = 8738473
	goto a
aX:
	a = 8739915
	goto a
aW:
	a = 8711671
	goto a
aV:
	a = 8535544
	goto a
aU:
	a = 8394459
	goto a
aT:
	a = 8738497
	goto a
aS:
	a = 8614621
	goto a
aR:
	a = 8646253
	goto a
aQ:
	a = 8637235
	goto a
aP:
	a = 8496209
	goto a
aO:
	a = 8506970
	goto a
aN:
	a = 8394854
	goto a
aM:
	a = 8535181
	goto a
aL:
	a = 8622087
	goto a
aK:
	a = 8477992
	goto a
aJ:
	a = 8715412
	goto a
aI:
	a = 8478165
	goto a
aH:
	a = 8470286
	goto a
aG:
	a = 8536595
	goto a
aF:
	a = 8786819
	goto a
aE:
	a = 8503309
	goto a
aD:
	a = 8781849
	goto a
aC:
	a = 8393506
	goto a
aB:
	a = 8718285
	goto a
aA:
	a = 8529844
	goto a
az:
	a = 8711292
	goto a
ay:
	a = 8783354
	goto a
ax:
	a = 8538449
	goto a
s:
	a = 8545538
	goto a
A:
	a = 8655864
	goto a
av:
	a = 8391938
	goto a
au:
	a = 8510430
	goto a
e:
	a = 8443174
	goto a
at:
	a = 8787084
	goto a
ah:
	a = 8655525
	goto a
as:
	a = 8646352
	goto a
ar:
	a = 8594000
	goto a
am:
	a = 8628701
	goto a
al:
	a = 8787906
	goto a
o:
	a = 8443443
	goto a
n:
	a = 8390665
	goto a
ae:
	a = 9011081
	goto a
af:
	a = 8703555
	goto a
B:
	a = 9025758
	goto a
C:
	a = 9014090
	goto a
ad:
	a = 9013067
	goto a
ac:
	a = 8744515
	goto a
U:
	a = 8765387
	goto a
x:
	a = 9013084
	goto a
ai:
	a = 8696701
	goto a
R:
	a = 8764925
	goto a
Q:
	a = 8773248
	goto a
S:
	a = 8772113
	goto a
aq:
	a = 8764557
	goto a
T:
	a = 8455822
	goto a
aw:
	a = 8455962
	goto a
aj:
	a = 8764850
	goto a
ab:
	a = 9013054
	goto a
w:
	a = 8455901
	goto a
P:
	a = 8765004
	goto a
O:
	a = 8765042
	goto a
Y:
	a = 8764887
	goto a
N:
	a = 8764964
	goto a
M:
	a = 8587094
	goto a
X:
	a = 8587054
	goto a
L:
	a = 8587012
	goto a
ap:
	a = 8755959
	goto a
ak:
	a = 8773132
	goto a
K:
	a = 8587555
	goto a
J:
	a = 8687237
	goto a
W:
	a = 8704110
	goto a
I:
	a = 8702798
	goto a
ag:
	a = 8987370
	goto a
aa:
	a = 8648083
	goto a
Z:
	a = 8648234
	goto a
V:
	a = 8440136
	goto a
H:
	a = 8765107
	goto a
G:
	a = 8765077
	goto a
E:
	a = 8500208
	goto a
F:
	a = 8765183
	goto a
an:
	a = 8455859
	goto a
D:
	a = 8765154
	goto a
ao:
	a = 8561136
	goto a
z:
	a = 9013109
	goto a
y:
	a = 8703213
	goto a
v:
	a = 8644490
	goto a
u:
	a = 8644460
	goto a
t:
	a = 8443388
	goto a
l:
	a = 8536931
	goto a
r:
	a = 8670667
	goto a
q:
	a = 8669741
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
		w = 8669706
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
	w = 8718094
bF:
	b = w
b:
	i = 0
	*(*int32)(unsafe.Add(c, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(c, uint32(f)+16)) = b
	m.StepsLeft = d - 1
	Fn6067(m, l0, 8, h, n, i, i, i, i, 9048617, f+16)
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
	b = 8619426
	goto b
dw:
	b = 8400753
	goto b
dv:
	b = 8680413
	goto b
du:
	b = 8680442
	goto b
dt:
	b = 8627982
	goto b
ds:
	b = 8770424
	goto b
dr:
	b = 8765209
	goto b
dq:
	b = 8457584
	goto b
dp:
	b = 8537328
	goto b
do:
	b = 8620855
	goto b
dn:
	b = 8423480
	goto b
dm:
	b = 8537406
	goto b
dl:
	b = 8537133
	goto b
dk:
	b = 8535892
	goto b
dj:
	b = 8391907
	goto b
di:
	b = 8629105
	goto b
dh:
	b = 8423855
	goto b
dg:
	b = 8478919
	goto b
df:
	b = 8629738
	goto b
de:
	b = 8614694
	goto b
dd:
	b = 8714969
	goto b
dc:
	b = 8695901
	goto b
db:
	b = 8757979
	goto b
da:
	b = 8478044
	goto b
c9:
	b = 8586634
	goto b
c8:
	b = 8761235
	goto b
c7:
	b = 8390645
	goto b
c6:
	b = 8394728
	goto b
c5:
	b = 8762665
	goto b
c4:
	b = 8738473
	goto b
c3:
	b = 8739915
	goto b
c2:
	b = 8711671
	goto b
c1:
	b = 8535544
	goto b
c0:
	b = 8394459
	goto b
cZ:
	b = 8738497
	goto b
cY:
	b = 8614621
	goto b
cX:
	b = 8646253
	goto b
cW:
	b = 8637235
	goto b
cV:
	b = 8496209
	goto b
cU:
	b = 8506970
	goto b
cT:
	b = 8394854
	goto b
cS:
	b = 8535181
	goto b
cR:
	b = 8622087
	goto b
cQ:
	b = 8477992
	goto b
cP:
	b = 8715412
	goto b
cO:
	b = 8478165
	goto b
cN:
	b = 8470286
	goto b
cM:
	b = 8536595
	goto b
cL:
	b = 8786819
	goto b
cK:
	b = 8503309
	goto b
cJ:
	b = 8781849
	goto b
cI:
	b = 8393506
	goto b
cH:
	b = 8718285
	goto b
cG:
	b = 8529844
	goto b
cF:
	b = 8711292
	goto b
cE:
	b = 8783354
	goto b
cD:
	b = 8538449
	goto b
bI:
	b = 8545538
	goto b
bQ:
	b = 8655864
	goto b
cB:
	b = 8391938
	goto b
cA:
	b = 8510430
	goto b
h:
	b = 8443174
	goto b
cz:
	b = 8787084
	goto b
cn:
	b = 8655525
	goto b
cy:
	b = 8646352
	goto b
cx:
	b = 8594000
	goto b
cs:
	b = 8628701
	goto b
cr:
	b = 8787906
	goto b
bE:
	b = 8443443
	goto b
bD:
	b = 8390665
	goto b
ck:
	b = 9011081
	goto b
cl:
	b = 8703555
	goto b
bR:
	b = 9025758
	goto b
bS:
	b = 9014090
	goto b
cj:
	b = 9013067
	goto b
ci:
	b = 8744515
	goto b
ca:
	b = 8765387
	goto b
bN:
	b = 9013084
	goto b
co:
	b = 8696701
	goto b
b7:
	b = 8764925
	goto b
b6:
	b = 8773248
	goto b
b8:
	b = 8772113
	goto b
cw:
	b = 8764557
	goto b
b9:
	b = 8455822
	goto b
cC:
	b = 8455962
	goto b
cp:
	b = 8764850
	goto b
ch:
	b = 9013054
	goto b
bM:
	b = 8455901
	goto b
b5:
	b = 8765004
	goto b
b4:
	b = 8765042
	goto b
ce:
	b = 8764887
	goto b
b3:
	b = 8764964
	goto b
b2:
	b = 8587094
	goto b
cd:
	b = 8587054
	goto b
b1:
	b = 8587012
	goto b
cv:
	b = 8755959
	goto b
cq:
	b = 8773132
	goto b
b0:
	b = 8587555
	goto b
bZ:
	b = 8687237
	goto b
cc:
	b = 8704110
	goto b
bY:
	b = 8702798
	goto b
cm:
	b = 8987370
	goto b
cg:
	b = 8648083
	goto b
cf:
	b = 8648234
	goto b
cb:
	b = 8440136
	goto b
bX:
	b = 8765107
	goto b
bW:
	b = 8765077
	goto b
bU:
	b = 8500208
	goto b
bV:
	b = 8765183
	goto b
ct:
	b = 8455859
	goto b
bT:
	b = 8765154
	goto b
cu:
	b = 8561136
	goto b
bP:
	b = 9013109
	goto b
bO:
	b = 8703213
	goto b
bL:
	b = 8644490
	goto b
bK:
	b = 8644460
	goto b
bJ:
	b = 8443388
	goto b
bB:
	b = 8536931
	goto b
bH:
	b = 8670667
	goto b
bG:
	b = 8669741
	goto b
}
func Fn6715(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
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
	z = Fn6705(m, l0, l2, f+12)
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
func Fn6777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, v, l, w, x, y, z, c, n, A, B, C, D, E, i, o int32
	var F, d, G, H, I, J, p, j, e, K, q, f, L, N, O, P int32
	var r, g, Q, R, s, S, h, T, t, U, V int32
	var u int64
	k = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if l == k {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	x = m.T0[l].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		m.StepsLeft = b
		return 0
	}
e:
	z = m.G0
	c = z - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = 8428657
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = u
	n = 215
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+80))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, A, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		g = n
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if i == 0 {
		g = n
		goto b
	}
	if l2 == 0 {
		goto f
	}
	o = 214
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l2) < uint32(i) {
		goto g
	}
	d = i
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+40))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, F, l1, d, l3, 0, l4, l5)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		g = o
		goto b
	}
	p = l2 - d
	if p == 0 {
		goto i
	}
	j = l1 + d
	e = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(e) < uint32(q) {
		goto k
	}
	f = q
l:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+40))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, K, j, f, l3, 0, l4, l5)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		g = o
		goto b
	}
	r = e - f
	if r != 0 {
		j = j + f
		e = r
		goto j
	}
	h = 1
c:
	m.G0 = c + 48
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(T)+60))
	if t != 0 {
		goto m
	}
d:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8783044)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = b - 1
	Fn11757(m, 6, g, s, s)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = k
	goto c
f:
	h = 1
	goto c
g:
	d = l2
	goto h
i:
	h = 1
	goto c
k:
	f = e
	goto l
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7055(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, L, q, N, O, P, z, Q, A, d, f, R, i, S, l int32
	var T, n, U, j, V, W, X, B, Y, C, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, D, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, c, g, h, E, aA, F, r, aB, o, s int32
	var p, t, G, u, H, aC, aD, v, w, I, x, aE, aF, y, aG, aH int32
	var J, K, aI int32
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1 != 0 {
		d = l1
		f = e
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	q = Fn6444(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q != 0 {
		d = q
		f = q
		goto c
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8448369)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = b - 1
	Fn11757(m, 16, 524291, z, z)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	A = 0
	c = A
	g = A
	h = e
b:
	if c != 0 {
		goto h
	}
d:
	m.StepsLeft = b - 1
	Fn6448(m, g)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b
	return h
c:
	m.StepsLeft = b - 1
	Fn6449(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn6451(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		c = d
		g = f
		h = e
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(Y)+148))
	if C != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ag = Fn6518(m, i, B)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		c = d
		g = f
		h = e
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	aj = Fn6518(m, l, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		c = d
		g = f
		h = e
		goto b
	}
j:
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = base.B2i32(D == 0)
	if al == 0 {
		goto k
	}
	if D == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	an = Fn6489(m, n, i, k, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		c = d
		g = f
		h = e
		goto b
	}
	m.StepsLeft = b - 1
	ap = Fn6488(m, j, n, i, k, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		c = d
		g = f
		h = e
		goto b
	}
	m.StepsLeft = b - 1
	ar = Fn6473(m, n, j, 2)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		c = d
		g = f
		h = e
		goto b
	}
	m.StepsLeft = b - 1
	at = Fn6489(m, j, l, k, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		c = d
		g = f
		h = e
		goto b
	}
	m.StepsLeft = b - 1
	av = Fn6496(m, j, 27)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		c = d
		g = f
		h = e
		goto b
	}
	m.StepsLeft = b - 1
	ax = Fn6483(m, i, n, j, k, d)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		c = d
		g = f
		h = e
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if az == 0 {
		c = d
		g = f
		h = e
		goto b
	}
e:
	c = d
	g = f
	h = 1
	goto b
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Z = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, i, B, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		c = d
		g = f
		h = e
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+148))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l, ab, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto j
	}
	c = d
	g = f
	h = e
	goto b
k:
	if am == 0 {
		goto e
	}
	c = d
	g = f
	h = e
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if E != 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	F = aA - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	r = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(aB+F<<2)))
	if uint32(r) <= uint32(o) {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = r - o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s - p
	t = 1
	G = (s - t) & 15
	if p&t == 0 {
		v = p
		w = G
		goto g
	}
	u = 1
	H = p - u
	if s&15 != u {
		v = H
		w = G - u
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	v = H
	w = 15
g:
	if r == o+t {
		goto f
	}
	I = v
	x = w
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto n
	}
	y = x - 1
o:
	if y != 0 {
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	J = 15
q:
	K = I - 2
	if K != 0 {
		I = K
		x = J
		goto m
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E - 1
	goto d
n:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aF
	y = 15
	goto o
p:
	J = y - 1
	goto q
}
func Fn7643(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, t, c, d, u, v, w, x, y, z, A, p, B, g, q, C int32
	var D, E, F, G, H, I, J, K, L, h, f, N, r, O, i, j int32
	var k, l, P, Q, R, n, S, T, U, V, s, W, e int32
	o = 0
	t = m.G0
	c = t - 240
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == o {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+76))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		e = o
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn6284(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = c + 8
	m.StepsLeft = b - 1
	p = Fn6276(m, A, c+232, c+4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if p < 0 {
		goto f
	}
	h = p
g:
	m.StepsLeft = b - 1
	f = Fn6269(m, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	if base.B2i32(f == r)|base.B2i32(h < r) != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O <= 0 {
		goto c
	}
	i = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = i + h
	l = 0
	if base.B2i32(j == l)|base.B2i32(k < l) != 0 {
		n = l
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if P <= k {
		n = 0
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q+k<<2)))
	n = R
d:
	S = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	T = Fn8482(m, f, S, 1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto i
	}
	s = i + 1
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s < W {
		i = s
		goto h
	}
c:
	e = f
b:
	m.G0 = c + 240
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b - 1
	u = Fn6269(m, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		e = u
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	g = 0
	m.StepsLeft = b - 1
	q = Fn7639(m, l0, 1, l1, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q <= 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+76))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if base.B2i32(G == 1) == 0 {
		e = g
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn6284(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = c + 8
	m.StepsLeft = b - 1
	K = Fn6276(m, J, c+232, c+4)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K
	goto g
j:
	if q < 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	D = Fn6269(m, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
	goto b
i:
	m.StepsLeft = b - 1
	Fn7700(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn8025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, d, x, y, g, z, h, A, i, B, C, f, j, k, l int32
	var D, E, F, G, n, H, o, I, J, p, K, q, L, r, N, O int32
	var P, s, Q, t, R, S, u, T, v, U, V, W, X, e int32
	w = m.G0
	c = w - 80
	m.G0 = c
	if l4 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn6673(m, 57162784, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if i != 0 {
		goto f
	}
	f = 1
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+8))
	l = *(*int32)(unsafe.Add(b, uint32(j)))
	D = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	m.StepsLeft = a - 1
	E = Fn8024(m, l1, l2, k, l, 1, f, D, c+16, l5, l7, l8)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	p = 0
	if l4 == p {
		goto i
	}
	K = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	q = K
j:
	if q <= 0 {
		u = p
		goto c
	}
	if l4 == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	r = L
l:
	m.StepsLeft = a - 1
	N = Fn8024(m, l1, l2, k, l, 2, f, r, c, l5, l7, l8)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		u = c
		goto c
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, s, 8412980)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11757(m, 35, 106, t, t)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7087(m, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = s
b:
	m.G0 = c + 80
	m.StepsLeft = a
	return e
d:
	e = 0
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, g, 8412980)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11757(m, 35, 101, h, h)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = g
	goto b
f:
	m.StepsLeft = a - 1
	B = Fn6642(m, i)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B
	goto g
h:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, n, 8412980)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11757(m, 35, 107, o, o)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7087(m, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = n
	goto b
c:
	m.StepsLeft = a - 1
	Fn7087(m, d)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = c + 16
	m.StepsLeft = a - 1
	U = Fn8559(m, l0, l4, v, u, l6)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6424(m, v, 64)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6424(m, c, 16)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = U
	goto b
i:
	q = 0
	goto j
k:
	r = 0
	goto l
}
func Fn8064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn8133(m, l1, l2)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, s, 8539820)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 142, t, t)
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
	Fn8134(m, k)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8067(m, j)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8539820)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 524304, o, o)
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
	N = Fn6585(m, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn7002(m, l1, N)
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
	Q = Fn8148(m, d, e)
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
	Fn8067(m, e)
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
	E = Fn7019(m, c+4, c, D)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, q, 8539820)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 142, r, r)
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
func Fn8093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, k, 8617741)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 101, l, l)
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
	I = Fn6921(m, l0, l1, l2, r, c+12, c+8, h)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = I
j:
	m.StepsLeft = a - 1
	Fn6448(m, o)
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
	C = Fn8085(m, l0, l1)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, u, 8617741)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 786691, v, v)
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
	g = Fn6447(m)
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
func Fn8141(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, U, i, V, W, B, C, X, e, t, j, Y, Z, aa, D int32
	var ab, c, ac, E, u, k, ad, l, F, n, G, H, ae, I, af, J int32
	var K, o, v, ag, L, ah, N, ai, w, aj, ak, al, O, P, am, p int32
	var Q, an, ao, R, ap, S, f, g, q, r, s, aq, ar, T, as, at int32
	var x, y, z, A, au, av, aw, ax int32
	_, _ = ac, as
	d = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	i = Fn6446(m, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if i == 0 {
		q = d
		r = d
		s = d
		goto c
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	B = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if B == 0 {
		goto h
	}
	e = B
i:
	t = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if t == 0 {
		goto d
	}
	if W&4 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	D = Fn6517(m, t)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	c = D
k:
	ac = 57121464
	if c == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u != 0 {
		goto m
	}
	k = 1
n:
	ad = *(*int32)(unsafe.Add(b, _consts[40]))
	if u != ad {
		o = k
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	F = *(*int32)(unsafe.Add(b, _consts[41]))
	if F < l {
		o = k
		goto e
	}
	if F <= l {
		goto o
	}
p:
	if u != 0 {
		goto q
	}
	K = -1
r:
	o = K
e:
	v = o
f:
	if v <= 0 {
		goto s
	}
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 0
	m.StepsLeft = a - 1
	aj = Fn6925(m, e, c, i)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		f = w
		g = c
		goto b
	}
	al = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if al == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if O == 0 {
		goto u
	}
	p = O
v:
	Q = 0
	m.StepsLeft = a - 1
	an = Fn8093(m, h, p, e, Q, Q, i)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = e
	R = 1
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = ap + R
	x = w
	y = c
	z = R
	A = d
g:
	m.StepsLeft = a - 1
	Fn8068(m, x)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6513(m, A)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6448(m, i)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, y)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a
	return z
c:
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn6520(m, aq)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if T == 0 {
		x = q
		y = r
		z = d
		A = s
		goto g
	}
	m.StepsLeft = a - 1
	as = Fn8085(m, h, T)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		x = q
		y = r
		z = d
		A = s
		goto g
	}
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	C = Fn6269(m, 9)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if C == 0 {
		q = d
		r = d
		s = d
		goto c
	}
	e = C
	goto i
b:
	q = f
	r = g
	s = e
	goto c
d:
	S = 0
	f = S
	g = S
	goto b
j:
	m.StepsLeft = a - 1
	j = Fn6269(m, 1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Z = Fn6481(m, j, t, 57121464)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		c = j
		goto k
	}
	f = 0
	g = j
	goto b
l:
	if c != 0 {
		goto x
	}
	E = 1
y:
	v = E
	goto f
x:
	E = -1
	goto y
m:
	k = -1
	goto n
o:
	n = l<<2 - 4
	G = l + 1
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G - 1
	if H <= 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)))
	I = *(*int32)(unsafe.Add(b, uint32(ae+n)))
	af = *(*int32)(unsafe.Add(b, _consts[42]))
	J = *(*int32)(unsafe.Add(b, uint32(af+n)))
	if uint32(J) < uint32(I) {
		o = k
		goto e
	}
	if uint32(J) <= uint32(I) {
		n = n - 4
		G = H
		goto z
	}
	goto p
A:
	v = 0
	goto f
q:
	K = 1
	goto r
s:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, L, 8403506)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 122, N, N)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = L
	g = c
	goto b
u:
	m.StepsLeft = a - 1
	P = Fn8071(m, h)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if P == 0 {
		f = w
		g = c
		goto b
	}
	p = P
	goto v
w:
	f = p
	g = c
	goto b
}
func Fn8172(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, g, n, y, z, A, B, C, h, o, D, i, E, F, p int32
	var G, H, e, I, q, J, r, K, L, s, N, O, P, Q, R, d int32
	var f, S, T, U, V, W, t, X, Y, Z, aa, ab, ac, j, ad, ae int32
	var u, af, k, l, ag, v, w, ah int32
	x = m.G0
	c = x - 32
	m.G0 = c
	g = c + 28
	n = c + 8
	if g != 0 {
		goto g
	}
h:
	if n != 0 {
		goto i
	}
j:
	h = c + 16
	o = c + 12
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if i == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if o == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(o))) = F
b:
	p = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G != 16 {
		j = p
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	e = Fn6615(m, g, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if e == 0 {
		j = p
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	s = Fn6585(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if s != 920 {
		goto l
	}
	m.StepsLeft = b - 1
	Q = Fn8163(m, 0, c+24, r)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
m:
	if d == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn6269(m, 9)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
e:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8929023)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = b - 1
	Fn11757(m, 5, 106, t, t)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6513(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
o:
	k = e
	l = d
f:
	m.StepsLeft = b - 1
	Fn7293(m, l)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = k
	w = 0
p:
	m.StepsLeft = b - 1
	Fn6437(m, v)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return w
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = B
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	goto b
c:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8929023)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = b - 1
	Fn11757(m, 5, 104, u, u)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		k = j
		l = 0
		goto f
	}
a:
	m.StepsLeft = b
	return 0
d:
	j = e
	goto c
l:
	if s != 28 {
		goto d
	}
	m.StepsLeft = b - 1
	O = Fn8161(m, 0, c+24, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
	goto m
q:
	m.StepsLeft = b - 1
	ab = Fn7284(m, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		v = e
		w = d
		goto p
	}
	k = e
	l = d
	goto f
r:
	m.StepsLeft = b - 1
	Z = Fn7301(m, d, 0, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto q
	}
	goto o
n:
	m.StepsLeft = b - 1
	T = Fn6644(m, e, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto r
	}
	goto e
	goto e
}
func Fn8261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, z, h, A, d, o, p, B, q, C, r, D, E, F, c, s int32
	var t, i, G, H, j, I, J, e, K, k, u, L, l, N, v, O int32
	var P, w, Q, R, x, S, T, U, V, W, X, Y, f, Z, aa, y int32
	var ab, ac, ad, ae, g int32
	_, _, _, _ = I, Z, ab, ad
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if n != 0 {
		goto e
	}
	h = 0
f:
	A = m.G0
	d = A - 16
	m.G0 = d
	o = 0
	m.StepsLeft = a - 1
	p = Fn6345(m, l0, 81, o, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn6345(m, l0, 80, 16, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q <= 0 {
		goto g
	}
	c = l0
	s = 0
h:
	t = 0
	if t < p {
		goto i
	}
	i = t
j:
	m.StepsLeft = a - 1
	G = Fn6345(m, c, 80, 16, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto k
	}
	m.StepsLeft = a - 1
	e = Fn7244(m, l1, 134, 8828593, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	if e == k {
		l = k
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if u == 0 {
		l = k
		goto d
	}
	m.StepsLeft = a - 1
	L = Fn6281(m, u)
	b = m.M
	a = m.StepsLeft
	l = L
d:
	if l == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	v = Fn7218(m, e, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7234(m, e)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if v != -2 {
		f = v
		goto b
	}
m:
	if h != 0 {
		goto n
	}
	x = 0
	m.StepsLeft = a - 1
	S = Fn6349(m, c, x, 128)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		f = x
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	V = Fn6578(m, U)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = V
	*(*int32)(unsafe.Add(b, uint32(d))) = 8406709
	m.StepsLeft = a - 1
	X = Fn6358(m, c, 9056081, d)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = base.B2i32(0 < X)
b:
	m.StepsLeft = a - 1
	Z = Fn6345(m, c, 80, i, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if s == 0 {
		g = f
		goto c
	}
	y = f
o:
	m.StepsLeft = a - 1
	ab = Fn6353(m, c)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ad = Fn6331(m, c)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = y
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return g
e:
	z = *(*int32)(unsafe.Add(b, uint32(n)+32))
	h = z
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	r = Fn6330(m, 57158336)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if r == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	E = Fn6352(m, r, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
	s = 1
	goto h
p:
	g = 0
	goto c
i:
	i = p
	goto j
k:
	j = 0
	m.StepsLeft = a - 1
	I = Fn6345(m, c, 80, i, j)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q <= 0 {
		y = j
		goto o
	}
	g = j
	goto c
l:
	m.StepsLeft = a - 1
	Fn7234(m, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto m
n:
	w = 0
	m.StepsLeft = a - 1
	Q = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, w, w)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = Q
	goto b
}
func Fn8294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, q, g, r, s, t, u, h, v, c, w, i, x, y, z int32
	var A, B, d, j, C, D, k, E, F, G, e, H, I, J, l, K int32
	var L, N, O, n, P, Q, R, S, o, T int32
	if l2 != 0 {
		goto b
	}
	f = 0
c:
	if f == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if s&8 == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8666403)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 150, k, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return -2
b:
	f = l0
	goto c
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8666403)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 786690, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8666403)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 151, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
f:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(b, uint32(w)+32))
	if l1 == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	A = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return A
i:
	m.StepsLeft = a - 1
	x = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return x
j:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if F&2 != 0 {
		goto k
	}
	n = j
l:
	m.StepsLeft = a - 1
	P = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a
	return P
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)+96))
	if j != 0 {
		goto j
	}
	goto h
m:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8666403)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 155, o, o)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
k:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	e = Fn8270(m, G)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == 0 {
		goto n
	}
	if l1 == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(L) < uint32(e) {
		goto m
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	O = *(*int32)(unsafe.Add(b, uint32(N)+96))
	n = O
	goto l
n:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8666403)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 163, l, l)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
o:
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	m.StepsLeft = a
	return 1
}
func Fn8608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			Fn8610(m, c, l0, 0)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, l0, c, 1)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, c, l0, 2)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, l0, c, 3)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, c, l0, 4)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, l0, c, 5)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, c, l0, 6)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, l0, c, 7)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, c, l0, 8)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, l0, c, 9)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, c, l0, 10)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, l0, c, 11)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, c, l0, 12)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, l0, c, 13)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, c, l0, 14)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, l0, c, 15)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, c, l0, 16)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, l0, c, 17)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, c, l0, 18)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, l0, c, 19)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, c, l0, 20)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, l0, c, 21)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, c, l0, 22)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8610(m, l0, c, 23)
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
func Fn8772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, d, q, r, s, h, t, i, j, u, v, w, x, y, e int32
	var z, A, k, B, C, D, f, E, F, G, l, H, g, I, J, K int32
	var L, n, N, O, P, Q, R, S, T, U, V, W, X, o int32
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	d = Fn6433(m)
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
	j = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	u = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if u == 57197040 {
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn8162(m, j, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
e:
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	if e <= 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 16
	C = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	D = *(*int32)(unsafe.Add(b, uint32(C)+72))
	m.StepsLeft = a - 1
	f = Fn6643(m, D, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	g = Fn6616(m, f, c+12)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6437(m, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g <= 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(b, uint32(O)))
	m.StepsLeft = a - 1
	Q = Fn6575(m, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	T = Fn7907(m, l0, Q, 16, d, S, g)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		o = 1
		goto i
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn11765(m, V, g, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn6434(m, d)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = 0
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return o
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8721993)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11757(m, 5, 524301, h, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	v = Fn8164(m, j, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
	goto e
f:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8721993)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11757(m, 5, 524301, k, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8721993)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11757(m, 5, 106, l, l)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8721993)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11757(m, 5, 106, n, n)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, A, B, r, C, D, k, n, E, l, c, F, s, G, H, t int32
	var I, J, K, u, v, L, N, d, O, w, o, P, p, Q, R, S int32
	var T, e, f, g, U, x, V, y, W, h, i, j, X, Y, z int32
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8630826)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 786690, r, r)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if D&2 == 0 {
		goto h
	}
	z = 1
i:
	m.StepsLeft = a
	return z
e:
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if q != 0 {
		goto g
	}
	goto f
a:
	m.StepsLeft = a
	return 0
h:
	k = 0
	if l1 != 0 {
		l = l1
		c = 0
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn6445(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n != 0 {
		l = n
		c = n
		goto d
	}
	e = k
	f = 0
	g = 524291
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, x, 8630826)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, g, y, y)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = x
	i = e
	j = f
c:
	m.StepsLeft = a - 1
	Fn6448(m, j)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8068(m, i)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = h
	goto i
d:
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(F)+40))
	if s == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	J = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, l)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = J
k:
	if u == 0 {
		e = k
		f = c
		g = 118
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if v == 0 {
		e = k
		f = c
		g = 113
		goto b
	}
	m.StepsLeft = a - 1
	L = Fn8087(m, l0, v, l)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		e = k
		f = c
		g = 107
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn8071(m, l0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if o == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if P == 0 {
		e = d
		f = c
		g = 128
		goto b
	}
	p = 0
	m.StepsLeft = a - 1
	Q = Fn8093(m, l0, d, o, p, p, l)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		h = p
		i = d
		j = c
		goto c
	}
	m.StepsLeft = a - 1
	S = Fn8089(m, l0, d)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto n
	}
	e = d
	f = c
	g = 122
	goto b
j:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8448458)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 786689, t, t)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = 0
	goto k
l:
	w = 0
	h = w
	i = w
	j = c
	goto c
m:
	h = 0
	i = d
	j = c
	goto c
n:
	h = 1
	i = d
	j = c
	goto c
}
func Fn8847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, N, d, g, i, f, O, c, P, Q, R, S, x, y, T, z int32
	var U, V, W, X, o, A, Y, Z, aa, ab, ac, ad, B, C, D, ae int32
	var af, ag, E, j, k, ah, ai, aj, ak, al, am, F, an, G, p, ao int32
	var l, q, n, r, H, s, I, ap, aq, t, u, J, v, ar, as, w int32
	var at, au, K, L, av, h int32
	e = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	if l0 == e {
		h = e
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		h = e
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if i == 0 {
		h = e
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn7071(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f == 0 {
		h = e
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn6444(m, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6449(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn8057(m, i, f, 0, c, d+8)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if y != 0 {
		goto i
	}
	o = 4
j:
	if x != 0 {
		goto k
	}
	C = o
l:
	m.StepsLeft = b - 1
	D = Fn7081(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	af = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l1, C, D)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	j = D
	k = af
d:
	m.StepsLeft = b - 1
	Fn7072(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6902(m, j)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn11763(m, aj, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn11763(m, al, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
e:
	m.StepsLeft = b - 1
	Fn6448(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = k
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
b:
	E = 0
	j = E
	k = E
	goto d
h:
	j = 0
	k = e
	goto d
i:
	T = *(*int32)(unsafe.Add(a, uint32(g)+28))
	m.StepsLeft = b - 1
	z = Fn6946(m, i, y, T, d+12, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	W = Fn7080(m, f, 8808388, V, z)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	o = 6
	goto j
k:
	m.StepsLeft = b - 1
	A = Fn8075(m, i)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if A <= 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Z = Fn7078(m, f, x, int32(uint32(A+7)>>3))
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+36))
	m.StepsLeft = b - 1
	ac = Fn7073(m, f, 8658469, int32(uint32(ab)>>12)&1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		C = o | 129
		goto l
	}
	B = 0
	j = B
	k = B
	goto d
m:
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if F != 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = *(*int32)(unsafe.Add(a, uint32(ao+G<<2)))
	if uint32(p) <= uint32(l) {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = p - l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q - n
	r = 1
	H = (q - r) & 15
	if n&r == 0 {
		t = n
		u = H
		goto g
	}
	s = 1
	I = n - s
	if q&15 != s {
		t = I
		u = H - s
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	t = I
	u = 15
g:
	if p == l+r {
		goto f
	}
	J = t
	v = u
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto p
	}
	w = v - 1
q:
	if w != 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	K = 15
s:
	L = J - 2
	if L != 0 {
		J = L
		v = K
		goto o
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F - 1
	goto e
p:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = as
	w = 15
	goto q
r:
	K = w - 1
	goto s
}
func Fn9036(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn9295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, j, k, l, n, o, e, p, q, f, r, s, t, u int32
	var g, v, w, x, y, c, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = 4
	j = 252645135
	k = (h ^ int32(uint32(i)>>(uint(d)%32))) & j
	l = k<<(uint(d)%32) ^ i
	n = 65535
	o = h ^ k
	e = 16
	p = l&n ^ int32(uint32(o)>>(uint(e)%32))
	q = p ^ l
	f = 2
	r = p<<(uint(e)%32) ^ o
	s = 858993459
	t = (int32(uint32(q)>>(uint(f)%32)) ^ r) & s
	u = t ^ r
	g = 8
	v = t<<(uint(f)%32) ^ q
	w = 16711935
	x = (int32(uint32(u)>>(uint(g)%32)) ^ v) & w
	y = x ^ v
	c = 1
	z = x<<(uint(g)%32) ^ u
	A = 1431655765
	B = (int32(uint32(y)>>(uint(c)%32)) ^ z) & A
	*(*int32)(unsafe.Add(a, uint32(l0))) = B ^ z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B<<(uint(c)%32) ^ y
	m.StepsLeft = b - 1
	Fn9294(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9294(m, l0, l2, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9294(m, l0, l3, c)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = (C ^ int32(uint32(D)>>(uint(c)%32))) & A
	F = E ^ C
	G = E<<(uint(c)%32) ^ D
	H = (int32(uint32(F)>>(uint(g)%32)) ^ G) & w
	I = H ^ G
	J = H<<(uint(g)%32) ^ F
	K = (int32(uint32(I)>>(uint(f)%32)) ^ J) & s
	L = K<<(uint(f)%32) ^ I
	N = J ^ K
	O = L&n ^ int32(uint32(N)>>(uint(e)%32))
	P = O ^ L
	Q = O<<(uint(e)%32) ^ N
	R = (int32(uint32(P)>>(uint(d)%32)) ^ Q) & j
	*(*int32)(unsafe.Add(a, uint32(l0))) = R ^ Q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R<<(uint(d)%32) ^ P
	m.StepsLeft = b
	return
}
func Fn9296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, d, k, l, n, o, p, e, q, r, f, s, t, u int32
	var v, g, w, x, y, z, c, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = 4
	k = 252645135
	l = (i ^ int32(uint32(j)>>(uint(d)%32))) & k
	n = l<<(uint(d)%32) ^ j
	o = 65535
	p = i ^ l
	e = 16
	q = n&o ^ int32(uint32(p)>>(uint(e)%32))
	r = q ^ n
	f = 2
	s = q<<(uint(e)%32) ^ p
	t = 858993459
	u = (int32(uint32(r)>>(uint(f)%32)) ^ s) & t
	v = u ^ s
	g = 8
	w = u<<(uint(f)%32) ^ r
	x = 16711935
	y = (int32(uint32(v)>>(uint(g)%32)) ^ w) & x
	z = y ^ w
	c = 1
	A = y<<(uint(g)%32) ^ v
	B = 1431655765
	C = (int32(uint32(z)>>(uint(c)%32)) ^ A) & B
	*(*int32)(unsafe.Add(a, uint32(l0))) = C ^ A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C<<(uint(c)%32) ^ z
	m.StepsLeft = b - 1
	Fn9294(m, l0, l3, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9294(m, l0, l2, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9294(m, l0, l1, h)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = (D ^ int32(uint32(E)>>(uint(c)%32))) & B
	G = F ^ D
	H = F<<(uint(c)%32) ^ E
	I = (int32(uint32(G)>>(uint(g)%32)) ^ H) & x
	J = I ^ H
	K = I<<(uint(g)%32) ^ G
	L = (int32(uint32(J)>>(uint(f)%32)) ^ K) & t
	N = L<<(uint(f)%32) ^ J
	O = K ^ L
	P = N&o ^ int32(uint32(O)>>(uint(e)%32))
	Q = P ^ N
	R = P<<(uint(e)%32) ^ O
	S = (int32(uint32(Q)>>(uint(d)%32)) ^ R) & k
	*(*int32)(unsafe.Add(a, uint32(l0))) = S ^ R
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S<<(uint(d)%32) ^ Q
	m.StepsLeft = b
	return
}
func Fn9488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8611(m, l0, ah, c, c, ag)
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
	Fn8609(m, l0)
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
	Fn8611(m, l0, g, ad, c, l)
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
func Fn9599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, q, K, r, L, s, i, t, N, u, v, w, g, O, P int32
	var x, Q, y, R, S, z, T, j, U, V, W, X, A, k, B, Y int32
	var C, D, d, Z, aa, ab, E, ac, ad, ae, af, F, ag, h, ah, ai int32
	var G, l, H, aj, I, J, e, n, ak, al, am, an, o, ao, ap, aq int32
	var c int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if q == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(q)+4))
	r = K
h:
	if l1 == 0 {
		c = p
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)))
	if L == 0 {
		c = p
		goto b
	}
	if f == 0 {
		goto i
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto c
	}
	i = l1
	t = s
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	N = Fn24549(m, 8550112, t)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		goto k
	}
	u = i + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		i = u
		t = v
		goto j
	}
c:
	w = 0
l:
	if w != 0 {
		goto m
	}
n:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if A == 0 {
		goto d
	}
	k = l1
	B = A
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Y = Fn24549(m, 8406300, B)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto p
	}
	C = k + 20
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	if D != 0 {
		k = C
		B = D
		goto o
	}
d:
	d = 0
q:
	if d != 0 {
		goto r
	}
s:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	if G == 0 {
		goto e
	}
	l = l1
	H = G
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aj = Fn24549(m, 8417900, H)
	b = m.M
	a = m.StepsLeft
	if aj == 0 {
		goto u
	}
	I = l + 20
	J = *(*int32)(unsafe.Add(b, uint32(I)))
	if J != 0 {
		l = I
		H = J
		goto t
	}
e:
	e = 0
v:
	if e != 0 {
		goto w
	}
f:
	c = 1
b:
	m.StepsLeft = a
	return c
g:
	r = 0
	goto h
i:
	m.StepsLeft = a
	return 0
k:
	w = i
	goto l
m:
	g = l0 + 8
	m.StepsLeft = a - 1
	O = Fn8898(m, g, l1, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto x
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)))
	if x == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(b, uint32(x)+16))
	y = Q & 983047
z:
	if y != 6 {
		goto A
	}
	j = 0
	U = *(*int32)(unsafe.Add(b, uint32(g)))
	V = *(*int32)(unsafe.Add(b, uint32(g)+8))
	m.StepsLeft = a - 1
	W = Fn8567(m, f, U, V, j, j)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		c = j
		goto b
	}
	goto n
a:
	m.StepsLeft = a
	return 0
x:
	m.StepsLeft = a
	return 0
y:
	y = 0
	goto z
A:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8493167)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 125, z, z)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
p:
	d = k
	goto q
r:
	Z = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if Z != 5 {
		goto B
	}
	aa = *(*int32)(unsafe.Add(b, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(b, uint32(d)+12))
	E = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	ac = Fn8593(m, E)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ab != ac {
		goto C
	}
	h = 0
	m.StepsLeft = a - 1
	ah = Fn8567(m, E, h, h, aa, h)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		c = h
		goto b
	}
	goto s
B:
	m.StepsLeft = a
	return 0
C:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8402385)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 105, F, F)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
u:
	e = l
	goto v
w:
	n = 0
	ak = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if ak != 5 {
		c = n
		goto b
	}
	al = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	am = Fn8558(m, f, 9, al, 0)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am <= 0 {
		c = n
		goto b
	}
	o = 0
	ao = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	ap = Fn8567(m, f, o, o, o, ao)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		c = n
		goto b
	}
	goto f
	goto f
}
func Fn9607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c)
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 8
	f = int32(uint32(e) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(h)
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = int32(uint32(j) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(uint32(p) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(s)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = int32(uint32(u) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(x)
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = int32(uint32(z) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(l1)+19)) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(C)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+21)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = int32(uint32(E) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+22)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(l1)+23)) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = int32(uint32(J) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+26)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(N)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Q = int32(uint32(P) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*uint8)(unsafe.Add(a, uint32(l1)+31)) = uint8(R)
	return
}
func Fn9639(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ag, e, ah, B, l, C, ai, D, E, n, aj, ak, f, F, j int32
	var G, o, H, p, g, I, k, J, q, K, r, L, s, N, al, O int32
	var P, t, am, an, Q, u, R, ao, S, T, v, ap, aq, U, w, V int32
	var ar, W, X, h, Y, as, at, c, Z, aa, x, ab, y, ac, ad, ae int32
	var z, d int32
	var au, av, af, A, aw, ax, ay, az, aA, aB, aC, aD int64
	i = 0
	ag = m.G0
	e = ag - 16
	m.G0 = e
	if l1 == i {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah == 0 {
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B == 0 {
		goto d
	}
	l = l1
	C = B
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ai = Fn24549(m, 8663024, C)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto m
	}
	D = l + 20
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		l = D
		C = E
		goto l
	}
d:
	n = 0
n:
	if n != 0 {
		goto o
	}
p:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L == 0 {
		goto e
	}
	s = l1
	N = L
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	al = Fn24549(m, 8511612, N)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto r
	}
	O = s + 20
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 0 {
		s = O
		N = P
		goto q
	}
e:
	t = 0
s:
	if t == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	am = Fn6726(m, t, l0+136)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if am != 0 {
		goto f
	}
	d = 0
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
b:
	d = 1
	goto a
m:
	n = l
	goto n
o:
	m.StepsLeft = b - 1
	aj = Fn6726(m, n, e+12)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if aj == 0 {
		d = i
		goto a
	}
	f = l0 + 8
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F != 0 {
		goto t
	}
	j = 16
u:
	switch j - 8 {
	case 0, 8:
		goto v
	default:
		p = 0
	}
g:
	if p == 0 {
		d = i
		goto a
	}
	g = l0 + 72
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I != 0 {
		goto w
	}
	k = 16
x:
	switch k - 8 {
	case 0, 8:
		goto y
	default:
		r = 0
	}
h:
	if r == 0 {
		d = i
		goto a
	}
	goto p
c:
	m.StepsLeft = b
	return 0
v:
	G = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if G != 0 {
		goto z
	}
	o = 16
A:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = o
	H = 1
	if j == o {
		p = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = j
	au = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = au ^ 238
	p = H
	goto g
t:
	j = F
	goto u
z:
	o = G
	goto A
y:
	J = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if J != 0 {
		goto B
	}
	q = 16
C:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = q
	K = 1
	if k == q {
		r = K
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = k
	av = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = av ^ 238
	r = K
	goto h
w:
	k = I
	goto x
B:
	q = J
	goto C
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q == 0 {
		goto i
	}
	u = l1
	R = Q
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ao = Fn24549(m, 8511603, R)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto E
	}
	S = u + 20
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		u = S
		R = T
		goto D
	}
i:
	v = 0
F:
	if v == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ap = Fn6726(m, v, l0+140)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if ap != 0 {
		goto j
	}
	d = 0
	goto a
r:
	t = s
	goto s
j:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U == 0 {
		goto k
	}
	w = l1
	V = U
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ar = Fn24549(m, 8406300, V)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto H
	}
	W = w + 20
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != 0 {
		w = W
		V = X
		goto G
	}
k:
	h = 0
I:
	if h == 0 {
		goto b
	}
	Y = 0
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if as != 5 {
		d = Y
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if at != 16 {
		d = Y
		goto a
	}
	c = l0 + 8
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if aa != 0 {
		goto J
	}
	x = 2
K:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ab != 0 {
		goto L
	}
	y = 4
M:
	af = *(*int64)(unsafe.Add(a, uint32(Z)))
	A = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	if x != 0 {
		goto N
	}
	ac = 2
O:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ac
	if y != 0 {
		goto P
	}
	ad = 4
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = A ^ 8387220255154660723
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ae != 0 {
		goto R
	}
	z = 16
S:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af ^ 8317987319222330741
	if z == 16 {
		goto T
	}
U:
	aw = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aD
	goto b
E:
	v = u
	goto F
H:
	h = w
	goto I
J:
	x = aa
	goto K
L:
	y = ab
	goto M
N:
	ac = x
	goto O
P:
	ad = y
	goto Q
R:
	z = ae
	goto S
T:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A ^ 7237128888997146499
	goto U
}
func Fn9747(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, j, d, k, l, e, f, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, g, D, E, F, h, G int32
	var H, I, J, K int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	b = Fn11760(m, 64, 9076941, 0)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1074790400
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto h
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = c - 1
	q = Fn8906(m, o, p, b+16, b+20)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	u = Fn8906(m, s, t, b+8, b+12)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		H = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
		I = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
		J = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
		K = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
		w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
		m.StepsLeft = c
		return b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	Fn11763(m, x, 9076941, 0)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.StepsLeft = c - 1
	Fn8447(m, z)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn11763(m, B, 9076941, 0)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn11765(m, D, E, 9076941, g)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1074790400
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1048576
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	m.StepsLeft = c - 1
	Fn11763(m, b, 9076941, h)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k == 0 {
		goto i
	}
j:
	goto g
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l + 1
	goto j
h:
	m.StepsLeft = c - 1
	f = Fn6311(m, e)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn10075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, w, b, p, q, e, i, j, r, f, x, y, z, d, s, g int32
	var A, B, k, C, t, l, u, n, D, E, F, o int32
	var G, H, I, J, v, K, L int64
	h = 0
	w = m.G0
	b = w - 112
	m.G0 = b
	if base.B2i32(l1&3 == h)|base.B2i32(l0 == h) != 0 {
		o = h
		goto a
	}
	if l1&1 == 0 {
		d = h
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if p == 0 {
		goto d
	}
	q = 32
	e = b + q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8785934
	i = b + 52
	j = 1
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if r == 0 {
		d = j
		goto b
	}
	f = b + 12
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 8417768
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	G = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(i))) = H
	d = j + 1
b:
	if l1&2 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if s == 0 {
		goto c
	}
	g = b + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 8808388
	k = b + 32 + d*20
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	I = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(k))) = J
	t = d + 1
f:
	l = b + 12
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l))) = v
	u = b + 32
	n = u + t*20
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = D
	K = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(n))) = L
	m.StepsLeft = c - 1
	E = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, u, l3)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	o = E
a:
	m.G0 = b + 112
	m.StepsLeft = c
	return o
d:
	i = b + 32
	j = 0
	goto e
c:
	if d != 0 {
		t = d
		goto f
	}
	o = 0
	goto a
g:
	m.StepsLeft = c
	return 0
}
func Fn10119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[43])))
	g = 0
	m.StepsLeft = a - 1
	c = Fn11759(m, 124, 9076941, g)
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
	l = Fn8469(m, l0, 8931200, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	m.StepsLeft = a - 1
	n = Fn8469(m, l0, 8935342, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	m.StepsLeft = a - 1
	o = Fn8469(m, l0, 8939010, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = o
	m.StepsLeft = a - 1
	p = Fn8469(m, l0, 8957913, l1)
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
	Fn10120(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8416252)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(e))) = C
	m.StepsLeft = a - 1
	Fn11757(m, 15, 786691, 8403915, e)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, j, 8416252)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = l2
	m.StepsLeft = a - 1
	Fn11757(m, 15, 524550, 8801207, e+16)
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
func Fn10284(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, w, d, x, i, k, y, e, j, l, z, n, f, A, B int32
	var C, o, p, q, r, D, s, t, E, u, g, v, F, G, H, I int32
	var J, K, L, N, O, P int32
	var Q, R, S, T int64
	h = 0
	m.StepsLeft = b - 1
	c = Fn11760(m, 40, 9076941, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	u = 0
f:
	m.StepsLeft = b
	return u
b:
	v = 0
	m.StepsLeft = b - 1
	Fn11763(m, v, 9076941, v)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7293(m, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn7293(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn8447(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn11765(m, L, N, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11763(m, c, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
e:
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		goto g
	}
	e = h
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		goto i
	}
	n = 0
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto k
	}
	o = 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	r = Fn6314(m, p, q)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	if r == 0 {
		g = e
		goto b
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if s != 0 {
		goto m
	}
d:
	u = c
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(i)+84))
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = k + 1
	if base.B2i32(0 < k) == 0 {
		g = h
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = y
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(j)+84))
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = l + 1
	if base.B2i32(0 < l) == 0 {
		g = e
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = z
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if A == 0 {
		goto n
	}
o:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = C
	goto l
n:
	B = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = B + 1
	goto o
m:
	m.StepsLeft = b - 1
	t = Fn6311(m, s)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	if t == 0 {
		g = e
		goto b
	}
	goto d
	goto d
}
func Fn10291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, n, 8666156)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 128, o, o)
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
	t = Fn10292(m, l0, l1, l2, l3)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, j, 8666284)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 106, k, k)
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
	g = Fn6440(m, f, 9076941, 0)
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
	F = Fn10292(m, l0, g, d+12, f)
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
	N = Fn8348(m, l1, H, g, q, I, J, K, L, 0)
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
	Fn6443(m, g, q, 9076941, 0)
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
	C = Fn8082(m, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = int32(uint32(C+7) >> 3)
	goto l
}
func Fn10649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, e, d, q, i, f, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, l, n int32
	var o, p, O, P, Q, R, S, T, U, V, W, X, Y, Z, j, aa int32
	var ab, k int32
	g = 0
	h = m.G0
	c = h + -64
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(e)+148))
	if l5 == g {
		goto d
	}
	l = 1
	n = l4 << (uint(l) % 32)
	o = l5 - l
	p = h + -32
	m.StepsLeft = a - 1
	O = Fn10649(m, l0, l1, l2, l3, n, o, p)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		j = g
		goto b
	}
	m.StepsLeft = a - 1
	Q = Fn10649(m, l0, l1, l2, l3, n|1, o, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		j = g
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.StepsLeft = a - 1
	m.T0[S].(func(*base.Module, int32, int32))(m, l3, l5)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(d)+32))
	m.StepsLeft = a - 1
	m.T0[U].(func(*base.Module, int32, int32))(m, l3, l4)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(e)+152))
	X = *(*int32)(unsafe.Add(b, uint32(W)+16))
	m.StepsLeft = a - 1
	Y = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l2, l3, p, c, l6, 32)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = Y
b:
	m.StepsLeft = a - 1
	Fn6424(m, h+-32, 32)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6424(m, c, 32)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = j
c:
	m.G0 = c - -64
	m.StepsLeft = a
	return k
d:
	q = *(*int32)(unsafe.Add(b, uint32(e)+144))
	i = *(*int32)(unsafe.Add(b, uint32(q)+12))
	f = h + -32
	r = *(*int32)(unsafe.Add(b, uint32(d)+40))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, f, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, f, 6)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, f, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+32))
	m.StepsLeft = a - 1
	m.T0[x].(func(*base.Module, int32, int32))(m, f, l4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)+152))
	A = *(*int32)(unsafe.Add(b, uint32(z)+4))
	m.StepsLeft = a - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l2, l1, f, c, 32)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.StepsLeft = a - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, l3, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(d)+32))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, l3, l4)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)+152))
	J = *(*int32)(unsafe.Add(b, uint32(I)+12))
	m.StepsLeft = a - 1
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l2, l3, c, i, l6, 32)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6424(m, c, i)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		k = K
		goto c
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn6424(m, c, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = g
	goto c
}
func Fn11080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, g, p, c, q, r, s, t, u, v, d, w, x, y int32
	var h, z, e, A, B, C, D, i, E, F, f, G, H, I, J, K int32
	var L, N, O, j, P, k, Q int32
	_, _ = w, G
	if l3 != 0 {
		goto h
	}
	if l4&1 != 0 {
		goto i
	}
	if l4&2 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8731616)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	k = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524550, k, k)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8731616)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8721944)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 786690, j, j)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8721944)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
i:
	if l2 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l2)+92))
	if o&61440 != 4096 {
		goto d
	}
	g = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn8895(m, p, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		d = g
		goto e
	}
	if l5 != 0 {
		goto k
	}
l:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	u = Fn7178(m, 5999, l0, 8823582, c, l2, t, 5987, l0+16)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = base.B2i32(0 < u)
e:
	m.StepsLeft = a - 1
	w = Fn6331(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return d
k:
	m.StepsLeft = a - 1
	r = Fn7190(m, l0+16, l5, l6)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		d = g
		goto e
	}
	goto l
j:
	if l2 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l2)+92))
	if y&61440 != 4096 {
		goto d
	}
	h = 0
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn8895(m, z, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		f = h
		goto f
	}
	if l5 != 0 {
		goto m
	}
g:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = 0
	m.StepsLeft = a - 1
	E = Fn7178(m, 6000, l0, 8824272, e, l2, D, i, i)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = base.B2i32(0 < E)
f:
	m.StepsLeft = a - 1
	G = Fn6331(m, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return f
m:
	m.StepsLeft = a - 1
	B = Fn7190(m, l0+16, l5, l6)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		f = h
		goto f
	}
	goto g
	goto g
}
func Fn11828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, e, p, g, h, q, r, s, i, t, u, v, E, F, j, G int32
	var H, w, I, c, J, K, x, L, N, O, y, P, k, l, Q, z int32
	var R, d, S, T, A, U, V, W, B, X, n, C, o, Y, Z, aa int32
	var ab, f int32
	D = m.G0
	e = D - 4096
	m.G0 = e
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(p) < 8 {
		goto c
	}
	g = l0 + 16
	h = 8975458
	q = 7
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if r == s {
		goto h
	}
	u = r - s
i:
	if u != 0 {
		goto c
	}
	v = 0
	m.StepsLeft = a - 1
	E = Fn11829(m, l0, e, l1, 1, l2, l3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		f = v
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn6796(m, e, 8558653)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j == 0 {
		goto j
	}
	w = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	J = *(*int32)(unsafe.Add(b, _consts[44]))
	K = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	x = Fn7826(m, J, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = x
	if x == 0 {
		k = w
		goto d
	}
	m.StepsLeft = a - 1
	N = Fn7151(m, 7586, 8886961, j, c+12, 0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if N != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn7823(m, y)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = w
d:
	m.G0 = c + 16
	C = j
	o = k
l:
	m.StepsLeft = a - 1
	Y = Fn6331(m, C)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto m
	}
e:
	if o != 0 {
		f = o
		goto b
	}
n:
	m.StepsLeft = a - 1
	Fn12044(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = e + 4096
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	l = Fn7118(m, l0+16, p)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l == 0 {
		goto n
	}
	z = 0
	R = m.G0
	d = R - 16
	m.G0 = d
	S = *(*int32)(unsafe.Add(b, _consts[44]))
	T = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	A = Fn7826(m, S, T)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = A
	if A == 0 {
		n = z
		goto f
	}
	m.StepsLeft = a - 1
	V = Fn7151(m, 7586, 8886961, l, d+12, 0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if V != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn7823(m, B)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = z
f:
	m.G0 = d + 16
	C = l
	o = n
	goto l
h:
	i = 1
	t = q - i
	if t != 0 {
		g = g + i
		h = h + i
		q = t
		goto g
	}
	u = 0
	goto i
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn12044(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = v
	goto b
k:
	k = y
	goto d
o:
	n = B
	goto f
m:
	m.StepsLeft = a - 1
	Fn12044(m)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn11987(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, v, g, h, w, x, i, y, l, n, z, A, B, j, C, o int32
	var p, D, E, d, F, c, G, H, I, J, K, q, L, N, O, P int32
	var r, s, t, Q, u, e, f, R, S, T, U int32
	k = 0
	v = m.G0
	g = v - 16
	m.G0 = g
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = k
	m.StepsLeft = a - 1
	h = Fn7071(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	if h == 0 {
		e = k
		f = k
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	i = Fn4556(m, x, 8402944, 8)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	if y != 6 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(i)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if n == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn7080(m, h, 8417768, l+16, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
c:
	B = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	j = Fn4556(m, B, 8403680, 7)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j)+8)))
	if C != 6 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(j)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if p == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	D = Fn7080(m, h, 8808388, o+16, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
d:
	m.StepsLeft = a - 1
	d = Fn7081(m, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn11985(m, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if base.B2i32(d == 0)|base.B2i32(c == 0) != 0 {
		e = c
		f = d
		goto b
	}
	if j|i != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	L = Fn6905(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		e = c
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn6909(m, c, g+12)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		e = c
		f = d
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if r == 0 {
		e = c
		f = d
		goto b
	}
	s = r
	t = 1
g:
	m.StepsLeft = a - 1
	Fn12019(m, l0, s, t)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = c
	f = d
b:
	m.StepsLeft = a - 1
	Fn12044(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8427(m, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6902(m, f)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7072(m, h)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.G0 = g + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	u = 0
	e = u
	f = u
	goto b
f:
	m.StepsLeft = a - 1
	H = Fn6912(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		e = c
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	J = Fn6913(m, c, g+12, 135, d)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		e = c
		f = d
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if q == 0 {
		e = c
		f = d
		goto b
	}
	s = q
	t = base.B2i32(i != 0)
	goto g
}
func Fn12170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		p = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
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
func Fn12408(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn12409(m, l0, o+8)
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
	az = int32(*(*uint8)(unsafe.Add(b, uint32(ae)+uint32(_consts[47]))))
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
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(aC)+uint32(_consts[47]))))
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
	N = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[48]))))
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
func Fn12413(m *base.Module, l0 int32, l1 int32) int32 {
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
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p&255)+uint32(_consts[49]))))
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[49]))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[49]))))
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
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[49]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[49]))))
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
func Fn12457(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, i, r, j, k, l, s, t, n, u, o, v, e, c, w int32
	var g, x, f, y, z, A, p, B, C, D, E, F, d int32
	var G int64
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if q != 0 {
		d = h
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if i == 0 {
		goto f
	}
	if i&3 != 0 {
		d = h
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+28)))
	if j&8 != 0 {
		d = h
		goto a
	}
	k = j
g:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l
	s = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = s + 1
	if k&8 == l {
		goto h
	}
i:
	m.StepsLeft = b - 1
	n = Fn12329(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if n != 0 {
		f = n
		goto c
	}
j:
	m.StepsLeft = b - 1
	o = Fn12330(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if o != 0 {
		f = o
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l1 == w {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if g == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = e
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
e:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+28)))
	A = z&65520 | 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+28)) = uint16(A)
	p = 0
	G = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if G != 0 {
		d = p
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if B == 0 {
		d = p
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+52))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32, int32))(m, C, D, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return d
f:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+28)))
	k = r
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = g
	goto e
c:
	switch f&255 - 10 {
	case 0, 3:
		goto n
	default:
		d = f
		goto a
	}
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if t != 3 {
		goto j
	}
	goto i
b:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	goto l
o:
	x = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e == 0 {
		goto o
	}
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 7817
	y = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	d = f
	goto a
}
func Fn12594(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, f, n, o, g, p, q, r, h, s, i, t, u, v int32
	var w, x, y, z int32
	var d float64
	var e, j int64
	_ = v
	if 67 <= l1 {
		goto d
	}
	if l1 != 66 {
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if f&2|base.B2i32(f&44 == 0) != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 32 <= n {
		goto e
	}
	m.StepsLeft = b - 1
	p = Fn12291(m, l0, 32, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = r
g:
	m.StepsLeft = b - 1
	Fn12587(m, h, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(i)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	u = t&64977 | 514
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(u)
	if l2 == i {
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn12367(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
b:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	z = y & 65491
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(z)
a:
	m.StepsLeft = b
	return
d:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if c&4 != 0 {
		goto a
	}
	if c&40 == 0 {
		goto h
	}
	if 69 < uint32(l1) {
		goto a
	}
	if c&32 == 0 {
		goto i
	}
j:
	l = c&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(l)
	m.StepsLeft = b
	return
h:
	if c&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12408(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
i:
	d = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_lt(d, float64(-9.223372036854775e+18)) == 0 {
		goto k
	}
	e = int64(-9223372036854775807 - 1)
l:
	j = 0
	if base.B2i32(e == j)&base.B2i32(base.I64_reinterpret_f64(d) < j)|(base.B2i32(e == 9223372036854775807)|base.F64_ne(d, base.F64_convert_i64_s(e))) != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto j
k:
	if base.F64_gt(d, float64(9.223372036854775e+18)) != 0 {
		goto a
	}
	e = base.I64_trunc_sat_f64_s(d)
	goto l
f:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(x)
	goto b
e:
	o = f & 45
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(o)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	h = g
	goto g
}
func Fn12690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	N = Fn12614(m, l3, l2, w, 1)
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
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))))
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
	Fn12628(m, l5, l4, w)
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
func Fn12714(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, h, t, u, v, d, w, x, y, z, A, e int32
	var B, C, D, f, E, F, i, G, c int32
	var j, k, l, n, g int64
	_ = C
	o = *(*int32)(unsafe.Add(a, _consts[52]))
	if o == 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, _consts[53]))
	if r != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[55]))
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
	p = Fn12236(m)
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
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	h = m.T0[s].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(u) <= 23 {
		goto h
	}
i:
	j = *(*int64)(unsafe.Add(a, _consts[57]))
	if j <= 0 {
		goto d
	}
	k = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	l = base.I64_extend_i32_s(h)
	if j-l <= k {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
d:
	v = *(*int32)(unsafe.Add(a, _consts[55]))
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
	x = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[58]))
	e = y + A
	*(*int32)(unsafe.Add(a, _consts[58])) = e
	B = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(B) < uint32(e) {
		goto k
	}
l:
	C = 57636696
	D = *(*int32)(unsafe.Add(a, _consts[62]))
	f = D + 1
	*(*int32)(unsafe.Add(a, _consts[62])) = f
	E = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(f) <= uint32(E) {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = f
	c = d
	goto b
h:
	*(*int32)(unsafe.Add(a, _consts[56])) = 24
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[59])) = 1
	n = *(*int64)(unsafe.Add(a, _consts[64]))
	if base.B2i32(n == 0)|base.B2i32(k < n-l) != 0 {
		goto d
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[61])) = e
	goto l
}
func Fn12733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn12781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[47]))))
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[47]))))
	if K&n != 0 {
		r = s
		l = l - n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	m.StepsLeft = b - 1
	Fn12791(m, l0, f, d+8)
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
	Fn12232(m, e, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	A = Fn12798(m, e, l1)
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
	D = Fn12867(m, e, c, l1)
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
	Fn12791(m, l0, f, l0+188)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12972(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, j, o, p, d, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, g, H, h, k, f, l, i, n int32
	_, _ = B, D
	e = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+146)))
	if j == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = b - 1
	Fn12234(m, o, j<<1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if d == 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(q) <= uint32(d) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(r) <= uint32(d) {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(d) < uint32(t) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
a:
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(l0)+146)) = uint16(e)
	m.StepsLeft = b - 1
	g = Fn12251(m, c, base.I64_extend_i32_u(e*80))
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = g
	h = 0
	if base.B2i32(g == h)|base.B2i32(e <= h) == h {
		goto g
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	x = *(*int32)(unsafe.Add(a, _consts[53]))
	if x != 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
d:
	v = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if v == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12231(m, c, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = d
	goto a
h:
	y = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = 57636660
	C = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = C - z
	D = 57636696
	E = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = E - 1
	goto i
g:
	k = 1
	f = g + 24
	l = e<<(uint(k)%32) | k
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f-4))) = c
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(f-8))) = uint16(i)
	n = l - i
	if uint32(i) < uint32(n) {
		f = f + 40
		l = n
		goto j
	}
	goto e
	goto e
}
func Fn13009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, d, c, k, u, v, l, n, w, x, y, z, A, B, i int32
	var o, C, p, q, D, e, r, E, f, j, F, g, G, H, s int32
	_ = z
	h = 0
	t = m.G0
	d = t - 32
	m.G0 = d
	if l1 == h {
		i = h
		goto c
	}
	c = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&532480 == 0 {
		goto d
	}
	if k&524288 != 0 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if v != 114 {
		goto d
	}
	l = c + 12
h:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		c = n
		goto f
	}
	i = h
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if o == 0 {
		goto i
	}
	q = o - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(q)
	D = *(*int32)(unsafe.Add(a, uint32(l0+q&255<<2)+132))
	e = D
j:
	m.StepsLeft = b - 1
	r = Fn12967(m, l0, i, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == r {
		goto k
	}
	f = 0
	if e == f {
		g = f
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(j) {
		g = f
		goto b
	}
	F = j + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0+j<<2)+132)) = e
	g = f
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	s = r
l:
	m.G0 = d + 32
	m.StepsLeft = b
	return s
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b - 1
	G = Fn13012(m, l0, c, -1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = G
	goto l
n:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if w&128 == 0 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x == 176 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7825
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7826
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(y)
	m.StepsLeft = b - 1
	z = Fn12416(m, d+4, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if B != 0 {
		goto m
	}
e:
	i = c
	goto c
d:
	goto n
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = u + 8
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = C + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = p
	e = p
	goto j
k:
	g = e
	goto b
}
func Fn13118(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, f, i, j, g, k, l, d, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O int32
	_, _, _, _ = r, t, I, K
	e = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < h {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if l != 0 {
		goto f
	}
g:
	if l0 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(x) <= uint32(l1) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(y) <= uint32(l1) {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(A) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
d:
	c = l1 + 92
	f = e
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12349(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	g = f + 1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < k {
		c = c + 4
		f = g
		goto i
	}
	goto e
a:
	m.StepsLeft = b
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if d != 0 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto g
j:
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	if n != 0 {
		goto l
	}
m:
	v = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto k
l:
	o = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 57636660
	s = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = s - p
	t = 57636696
	u = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = u - 1
	goto m
b:
	E = *(*int32)(unsafe.Add(a, _consts[53]))
	if E != 0 {
		goto n
	}
o:
	N = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if C == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn12231(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
n:
	F = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 57636660
	J = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = J - G
	K = 57636696
	L = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = L - 1
	goto o
}
func Fn13148(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = Fn13017(m, 0, S, T, -1)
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
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[49]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[49]))))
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
	G = Fn13017(m, n, D, F, -1)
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
func Fn13288(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, e, q, f, r, d, j, k, s, t, u, v, c, w, g int32
	var x, l, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var n, h, N, O, o, P, Q, R, S, T int32
	_, _, _ = z, F, H
	i = 0
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	f = Fn13272(m, l0, q, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	if l1 != 2 {
		o = i
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d == 0 {
		goto b
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	k = 514
	if j&k != k {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if s != 1 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = t
g:
	if c == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if w != 36 {
		goto h
	}
	n = 0
	m.StepsLeft = b - 1
	h = Fn12731(m, f, n, c+1, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if uint32(h) < 4294967291 {
		o = h
		goto c
	}
	if h == -2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn12742(m, l0, c, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn12767(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
c:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+o))))
	R = *(*int32)(unsafe.Add(a, uint32(Q&15<<2)+uint32(_consts[66])))
	m.StepsLeft = b - 1
	Fn12364(m, l0, R, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	if j&1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn12244(m, d, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	m.StepsLeft = b - 1
	g = Fn12256(m, 8859144, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if g != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn12366(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
i:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	z = Fn12294(m, y, g, -1, l, -1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[53]))
	if B != 0 {
		goto j
	}
k:
	J = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
j:
	C = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 57636660
	G = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = G - D
	H = 57636696
	I = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = I - 1
	goto k
}
func Fn13667(m *base.Module, l0 int32, l1 int32) {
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
	ad = Fn13664(m, c)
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
	af = Fn13664(m, f)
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
	Fn13654(m, d)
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
	ao = Fn24543(m, l+16, c+16, I)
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
	ap = Fn4611(m, d, e, f)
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
	Fn13663(m, d)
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
	Fn693(m, S, Q, 0, R, P)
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
	Fn692(m, w, w)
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
	Y = Fn24556(m, h+A)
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
	y = Fn710(m, g, x)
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
	ac = Fn24556(m, j+E)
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
	C = Fn710(m, i, B)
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
	aj = Fn4540(m, c)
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
	Fn4613(m, d, e)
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
func Fn13940(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn13957(m, l0, l1)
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
	J = Fn2393(m, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8658
	goto c
a:
	m.StepsLeft = b - 1
	Fn13980(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	H = Fn2393(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8658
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
	Fn13980(m, l0, l1, 0)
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
	s = Fn13813(m, l1)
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
	h = Fn13989(m, l0, c)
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
	Fn13980(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto c
l:
	m.StepsLeft = b - 1
	p = Fn13965(m, l0, l1)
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
	Fn13980(m, l0, l1, 16)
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
func Fn14341(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5509(m, u, c)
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
	g = Fn24556(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn5034(m, g&-8+24)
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
	Fn13624(m, 11, 1)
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
	e = Fn24556(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5034(m, e&-8+24)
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
	y = *(*int32)(unsafe.Add(a, _consts[38]))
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
	d = Fn5010(m)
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
	D = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = D
	C = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = C
	m.StepsLeft = b
	return r
f:
	base.MemoryCopy(m, p, k, g)
	goto g
}
func Fn14390(m *base.Module, l0 int32, l1 int32) {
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
	J = *(*int32)(unsafe.Add(a, _consts[69]))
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
	Fn693(m, q, p, s, t, r)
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
	Fn692(m, w, w)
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
	d = *(*int32)(unsafe.Add(a, _consts[69]))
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
	Fn4525(m, 0, 8841004, c)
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
	Fn4525(m, 0, 8841004, c+16)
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
func Fn14447(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ad, c, ae, F, af, ag, w, G, H, ah, ai, aj, ak, al, I int32
	var am, J, K, L, an, ao, N, k, O, P, d, e, l, ap, Q, n int32
	var x, o, aq, R, p, y, q, ar, z, r, A, s, as, S, T, f int32
	var g, j, at, t, B, au, U, V, W, X, C, Y, D, h, i, u int32
	var Z, av, aa, ab, v, aw, ax, ay, ac, az, aA, aB int32
	E = 0
	ad = m.G0
	c = ad - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 44
	if l2 != 0 {
		goto g
	}
	F = 8466399
h:
	m.StepsLeft = b - 1
	af = Fn730(m, ae, F, c+16)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = w - 16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+36))
	I = 0
	m.StepsLeft = b - 1
	am = Fn24865(m, al, I, I)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto j
	}
	N = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(l2 == N)|base.B2i32(k == N) != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(O) < 2 {
		goto d
	}
	P = O + k
	d = k
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P-2) < uint32(d) {
		goto d
	}
	e = P - 1 - d
	l = 0
	if base.B2i32(d&3 == l)|base.B2i32(e == l) == l {
		goto l
	}
	f = d
	g = e
	j = base.B2i32(e != l)
e:
	if j == 0 {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(63 == at)|base.B2i32(uint32(g) < 4) == 0 {
		goto m
	}
	Y = f
	D = g
n:
	if D == 0 {
		goto f
	}
	h = Y
	i = D
c:
	u = h
	Z = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 63 == av {
		goto p
	}
	aa = 1
	ab = Z - aa
	if ab != 0 {
		u = u + aa
		Z = ab
		goto o
	}
f:
	v = 0
q:
	if v == 0 {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if aw != 62 {
		d = v + 1
		goto k
	}
	m.StepsLeft = b - 1
	Fn13623(m, 5, 8580181, 1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
g:
	F = 8481206
	goto h
a:
	m.StepsLeft = b
	return
i:
	ah = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8841004, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(w-12)))
	if J != 0 {
		goto r
	}
s:
	L = 11323640
t:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	m.StepsLeft = b - 1
	Fn13624(m, 5, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K != 0 {
		L = K
		goto t
	}
	goto s
d:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	ac = Fn5465(m, ak, ay, k)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ac == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn14662(m, ac, l1, G)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
l:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ap == 63 {
		goto v
	}
	Q = 1
	n = e - Q
	x = 0
	o = d + Q
	if base.B2i32(o&3 == x)|base.B2i32(n == x) != 0 {
		f = o
		g = n
		j = base.B2i32(n != x)
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aq == 63 {
		h = o
		i = n
		goto c
	}
	R = 2
	p = e - R
	y = 0
	q = d + R
	if base.B2i32(q&3 == y)|base.B2i32(p == y) != 0 {
		f = q
		g = p
		j = base.B2i32(p != y)
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ar == 63 {
		h = q
		i = p
		goto c
	}
	z = 3
	r = e - z
	A = 0
	s = d + z
	if base.B2i32(s&z == A)|base.B2i32(r == A) != 0 {
		f = s
		g = r
		j = base.B2i32(r != A)
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if as == 63 {
		h = s
		i = r
		goto c
	}
	S = 4
	T = e - S
	f = d + S
	g = T
	j = base.B2i32(T != 0)
	goto e
v:
	h = d
	i = e
	goto c
m:
	t = f
	B = g
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	U = au ^ 1061109567
	V = -2139062144
	if (16843008-U|U)&V != V {
		h = t
		i = B
		goto c
	}
	W = 4
	X = t + W
	C = B - W
	if 3 < uint32(C) {
		t = X
		B = C
		goto w
	}
	Y = X
	D = C
	goto n
p:
	v = u
	goto q
u:
	m.StepsLeft = b - 1
	Fn13624(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14618(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	R = Fn730(m, Q, 8622629, c+16)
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
	d = 9076941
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
	ac = Fn14610(m, q, ab, c+36)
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
	ae = Fn5097(m, d, 0, n)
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
	N = Fn5097(m, d, o+L, p)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn5092(m, J, N)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5510(m, s, O)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[38]))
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
	Fn4525(m, 0, 8841004, c)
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
	I = 11323640
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	m.StepsLeft = b - 1
	Fn13624(m, 1, Z)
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
func Fn14625(m *base.Module, l0 int32, l1 int32) {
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
	J = Fn730(m, I, 8627461, c+16)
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
	e = 9076941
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
	W = Fn5096(m, e, C)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	G = Fn5097(m, e, F, l-F)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5510(m, d, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = W
	aa = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	g = Fn5456(m, aa, 0)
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
	Fn14662(m, g, l1, p)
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
	Fn4525(m, 0, 8841004, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = b - 1
	Fn700(m, 1, 8972761, 0)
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
	Fn13624(m, E, E)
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
	ac = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13624(m, 11, 1)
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
	ag = Fn5479(m, d, g)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3
	goto t
}
func Fn14676(m *base.Module, l0 int32) {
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
	O = Fn6210(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4415(m, l0)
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
	Fn4685(m, j)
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
	Fn4986(m, d)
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
	Fn4620(m, g)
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
	Fn4685(m, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn5553(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4986(m, c)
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
	Fn4424(m, j)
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
	Fn14696(m, v)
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
	Fn14696(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn24569(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
n:
	m.StepsLeft = b - 1
	Fn4424(m, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15200(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn15375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, u, v, w, x, y, z, d, k, h, e, l, A, n, f, B int32
	var o, C, D, i, g, p, E, q, r, c, F, G, s, t, H, I int32
	_ = y
	j = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[70])))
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
	w = Fn14985(m, u, v)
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
	y = Fn2145(m, l0+12)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		d = 0
		*(*int32)(unsafe.Add(b, uint32(l0)+28)) = d
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l0 + 72
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d
		k = l0 + 8264
		*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[71]))) = k
		*(*int32)(unsafe.Add(b, uint32(l0)+24)) = l0 + 4168
		*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[72]))) = k
		*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[70]))) = d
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
	E = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[71])))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[72])))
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
	F = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[72]))) = F + c
	G = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[70]))) = G + c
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
	l = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[72])))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[71])))
	n = A - l
	if uint32(n) < uint32(e) {
		goto o
	}
	f = e
p:
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[72]))) = l + f
	B = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[70]))) = f + B
	o = e - f
	if o == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	C = Fn15378(m, l0)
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
	H = Fn15378(m, l0)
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
func Fn15387(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, p, q, r, s, g, t, e, h, i, d, j, u, v, k int32
	var w, x, y, l, z, A, n, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, o, P, Q, R int32
	f = 0
	if l0 == f {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	m.StepsLeft = b - 1
	Fn14912(m, c, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	m.StepsLeft = b - 1
	Fn14912(m, c, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if g != 0 {
		goto d
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	m.StepsLeft = b - 1
	Fn14912(m, c, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn14912(m, c, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn14912(m, c, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn14912(m, c, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	m.StepsLeft = b - 1
	Fn14912(m, c, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	Fn14912(m, c, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	o = l0 + 132
	P = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if o != P {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14932(m, o)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = R
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if 0 < t {
		goto f
	}
	n = g
g:
	m.StepsLeft = b - 1
	Fn14912(m, c, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = 0
	goto e
f:
	e = 8
	h = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if i == 0 {
		goto c
	}
	d = e + i
	j = d - 8
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn14912(m, c, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	if w == k {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn14912(m, c, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
c:
	l = h + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if l < z {
		e = e + 12
		h = l
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	n = A
	goto g
}
func Fn15476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	A = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = A
	B = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = B
	C = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = C
	D = *(*int64)(unsafe.Add(a, _consts[76]))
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
func Fn15592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn15635(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, c, u, e, v, w, l, x, f, g, n, y, z, o, h int32
	var A, p, q, r, i, B, C, D, E, s, F, G, H, I, J, d int32
	var j int64
	k = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	e = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1296128080, l1, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if e&255 == 142 {
		goto d
	}
	f = e
e:
	if f != 0 {
		d = f
		goto b
	}
	g = l0 + 268
	if e == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	i = Fn15005(m, l1, 22250480, g)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if i != 0 {
		d = i
		goto b
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+272)))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = C
g:
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+298)) = uint16(D)
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+290)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+282)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+274)) = j
	E = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if E < 65536 {
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn15005(m, l1, 22250496, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if s != 0 {
		d = s
		goto b
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+288)))
	if uint32(G) <= 63 {
		goto h
	}
i:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+284)))
	if uint32(I) < 65532 {
		goto c
	}
	J = 65531
	*(*uint16)(unsafe.Add(a, uint32(l0)+284)) = uint16(J)
c:
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	l = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1835104368, l1, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	f = l
	goto e
f:
	n = c + 12
	m.StepsLeft = b - 1
	y = Fn14988(m, l1, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		d = o
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn15003(m, l1, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		d = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = h
	q = 65535
	if uint32(q) <= uint32(h) {
		goto j
	}
	r = h
k:
	*(*uint16)(unsafe.Add(a, uint32(l0)+272)) = uint16(r)
	goto g
j:
	r = q
	goto k
h:
	H = 64
	*(*uint16)(unsafe.Add(a, uint32(l0)+288)) = uint16(H)
	goto i
}
func Fn15674(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, y, b, l, z, n, A, o, p, B, d, C, D, f, q, j int32
	var E, r, s, g, k, t, u, v, w, F, h, i, G, H, I, x int32
	e = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	z = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = c - 1
	n = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1398163232, l1, b+8)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if n != 0 {
		i = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(o) < 24 {
		h = e
		goto c
	}
	m.StepsLeft = c - 1
	p = Fn14992(m, l1, o, b+4)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if p != 0 {
		i = e
		goto b
	}
	m.StepsLeft = c - 1
	d = Fn14910(m, l, 16, b+12)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D != 0 {
		i = d
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	j = 8
	E = q<<(uint(j)%32) | int32(uint32(q)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(E)
	r = *(*int32)(unsafe.Add(a, uint32(f)+2))
	s = 16711935
	g = base.I32_rotr(r&s, j) | base.I32_rotr(r, int32(24))&s
	if uint32(g) < 10 {
		h = d
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(k-14) < uint32(g) {
		h = d
		goto c
	}
	t = f + g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	v = 8
	w = u<<(uint(v)%32) | int32(uint32(u)>>(uint(v)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(w)
	if uint32(k) < uint32(g+w&65535*12+2) {
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F | 65536
	x = 0
d:
	m.G0 = b + 16
	m.StepsLeft = c
	return x
a:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	Fn14994(m, l1, b+4)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn14912(m, l, i)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = I
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8
	i = h
	goto b
}
func Fn15730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var o, f, S, g, v, p, T, h, U, w, V, b, c, d, q, i int32
	var r, W, x, s, X, t, y, z, A, Y, B, j, C, D, E, F int32
	var G, Z, H, I, J, k, K, L, N, O, P, aa, ab, ac, Q, R int32
	var l, n, u int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o < l2 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+24)+4))
	if l3 < f {
		goto a
	}
	if o <= l3 {
		goto d
	}
	g = l3
e:
	if l2 <= f {
		goto f
	}
	p = l2
g:
	if p == f {
		goto h
	}
	h = p
i:
	if g < h {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(U) <= uint32(w+int32(uint32(g-h)>>(uint(V)%32))<<2+4) {
		goto j
	}
	b = l1
	c = h
	d = w
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c < i {
		goto l
	}
	if c == i {
		goto m
	}
	Q = c
	R = d
n:
	l = Q
	n = R
	u = b - 24
b:
	if l <= g {
		b = u
		c = l
		d = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
a:
	m.StepsLeft = e
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 98
	m.StepsLeft = e
	return 1
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = o & (0 - S)
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = (f + v - 1) & (0 - v)
	goto g
h:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = T + f
	goto i
l:
	r = b + 24
	W = *(*int32)(unsafe.Add(a, uint32(r)+4))
	x = i - W
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s < x {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	t = q - X
	if s < t {
		goto c
	}
	if 0-t <= s {
		goto o
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	B = A + Y
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B >> (uint(j) % 32)
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = y + C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D >> (uint(j) % 32)
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = z + E
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F >> (uint(j) % 32)
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = G + Z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H >> (uint(j) % 32)
	I = A + C
	J = I + B
	k = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J >> (uint(k) % 32)
	K = I + D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K >> (uint(k) % 32)
	L = E + G
	N = F + L
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N >> (uint(k) % 32)
	O = L + H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O >> (uint(k) % 32)
	P = 3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = (K + J) >> (uint(P) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = (O + N) >> (uint(P) % 32)
	l = c
	n = d
	u = r
	goto b
o:
	aa = base.I32_div_s(t*(i-c), x)
	*(*int32)(unsafe.Add(a, uint32(d))) = q - aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = ab + c
	n = d + 4
	u = b - 24
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = ac + c
	R = d + 4
	goto n
}
func Fn15828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, e, c, r, k, f, l, n, g, o, p, q, j, h, i, b int32
	a = int32(*(*int8)(unsafe.Add(d, uint32(l2))))
	e = a & 255
	c = -1
	if 0 <= a {
		h = e
		i = 1
		goto b
	}
	if uint32(a) < 4294967234 {
		b = c
		goto a
	}
	if uint32(a) <= 4294967263 {
		goto c
	}
	if uint32(a) <= 4294967279 {
		goto d
	}
	if 4294967287 < uint32(a) {
		b = c
		goto a
	}
	if uint32(l3) < 4 {
		goto e
	}
	g = int32(*(*int8)(unsafe.Add(d, uint32(l2)+1)))
	if -65 < g {
		b = c
		goto a
	}
	o = int32(*(*int8)(unsafe.Add(d, uint32(l2)+2)))
	if -65 < o {
		b = c
		goto a
	}
	p = -12
	q = int32(*(*int8)(unsafe.Add(d, uint32(l2)+3)))
	if (base.B2i32(a != p)|base.B2i32(4294967183 < uint32(g)))&base.B2i32(uint32(p) <= uint32(a))|(base.B2i32(a == -16)&base.B2i32(uint32(g) < 4294967184)|base.B2i32(-65 < q)) != 0 {
		b = c
		goto a
	}
	j = 63
	h = q&j | (e<<18&1835008 | g&j<<12 | o&j<<6)
	i = 4
b:
	*(*int32)(unsafe.Add(d, uint32(l1))) = h
	b = i
a:
	return b
c:
	if uint32(l3) < 2 {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(d, uint32(l2)+1)))
	k = (r ^ -128) & 255
	if 63 < uint32(k) {
		b = c
		goto a
	}
	h = e<<6&1984 | k
	i = 2
	goto b
f:
	return -2
d:
	if uint32(l3) < 3 {
		goto g
	}
	f = int32(*(*int8)(unsafe.Add(d, uint32(l2)+1)))
	if -65 < f {
		b = c
		goto a
	}
	l = int32(*(*int8)(unsafe.Add(d, uint32(l2)+2)))
	if base.B2i32(a == -19)&base.B2i32(4294967199 < uint32(f))|(base.B2i32(a == -32)&base.B2i32(uint32(f) < 4294967200)|base.B2i32(-65 < l)) != 0 {
		b = c
		goto a
	}
	n = 63
	h = l&n | (e<<12&61440 | f&n<<6)
	i = 3
	goto b
g:
	return -2
e:
	return -2
}
func Fn15842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var o, p, b, c, j, k, e, q, u, v, f, g, r, l, s, t int32
	var w, x, n, h, i int32
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(l3) < 2 {
		h = p
		i = o
		goto a
	}
	b = p
	c = o
	j = -1
	k = -2
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e = l2 + c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b != 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	f = v | q<<8
e:
	if f != 65279 {
		goto f
	}
	g = b
g:
	r = 2
	l = c + r
	if uint32(l3+k) < uint32(r) {
		h = g
		i = l
		goto a
	}
	if uint32(c) < 1073741821 {
		b = g
		c = l
		j = j - 4
		k = k - 2
		goto c
	}
	h = g
	i = l
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	m.StepsLeft = d
	return (i ^ -1) << 1
h:
	s = f & 64512
	if s == 56320 {
		goto b
	}
	if s == 55296 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	m.StepsLeft = d
	return c + 2
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	f = u<<8 | q
	goto e
f:
	if f != 65534 {
		goto h
	}
	g = b ^ 1
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	m.StepsLeft = d
	return j
i:
	if uint32(l3-c) < 4 {
		goto j
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if b != 0 {
		goto k
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	n = x | t<<8
l:
	if n&64512 != 56320 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f<<10 + n - 56613888
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	m.StepsLeft = d
	return c + 4
j:
	h = b
	i = c
	goto a
k:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	n = w<<8 | t
	goto l
}
func Fn15995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = 22380816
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
	q = int32(*(*uint16)(unsafe.Add(d, uint32(r<<(uint(c)%32)+(p&15+int32(uint32(p)>>(uint(f)%32)))<<(uint(c)%32))+uint32(_consts[77]))))
	s = q<<(uint(f)%32) | int32(uint32(q)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(d, uint32(l1))) = uint16(s)
	return l
d:
	e = int32(uint32(l2)>>2)&1073741820 + 22374800
	goto b
e:
	a = -2048
	b = 22375088
	goto a
f:
	a = -3072
	b = 22375504
	goto a
g:
	a = -4992
	b = 22375648
	goto a
h:
	a = -10112
	b = 22380704
	goto a
i:
	return -1
j:
	return -1
}
func Fn16210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, c, y, z, A, h, l, B, C, D, i, E, n, o, F int32
	var p, G, H, q, I, J, r, j, K, s, t, L, d, N, O, P int32
	var Q, R, u, v, w, k, e, S, T, U, f int32
	_ = B
	g = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if y != 3 {
		goto e
	}
	h = 8
	l = 3
f:
	if l != l2 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h * 16843009
	i = c + 12
	m.StepsLeft = b - 1
	Fn16171(m, l0, i, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	o = 768
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if F&32 != 0 {
		goto h
	}
	p = base.B2i32(n&2048 == 0)
i:
	if p == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	H = Fn2142(m, G, i, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = H
c:
	q = 0
	m.StepsLeft = b - 1
	I = Fn16178(m, l0, q, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		f = g
		goto b
	}
	if l2 == 0 {
		goto d
	}
	r = l2
	j = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((K-1)&255) < uint32(h) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn16133(m, l0, 8753008)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = g
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+443)))
	h = z
	l = A
	goto f
g:
	m.StepsLeft = b - 1
	B = Fn16178(m, l0, l2, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16133(m, l0, 8638095)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		f = g
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	p = base.B2i32(n&o != o)
	goto i
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if N&2 != 0 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+571)) = uint8(d)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	u = R
	v = d
	w = d
m:
	*(*uint8)(unsafe.Add(a, uint32(l0)+572)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(l0)+570)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(l0)+569)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(l0)+568)) = uint8(d)
	k = l0 + 568
	e = 0
	if base.B2i32(k == e)|(base.B2i32(l0 == e)|base.B2i32(l1 == e)) == e {
		goto n
	}
o:
	f = 3
	goto b
k:
	s = 1
	t = r - s
	if t != 0 {
		r = t
		j = j + s
		goto j
	}
	goto d
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	u = O
	v = P
	w = Q
	goto m
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+112)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U | 2
	goto o
}
func Fn16445(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, H, c, I, v, J, f, d, K, L, g, N, w, x, r, s int32
	var y, z, O, P, A, h, B, i, C, Q, t, D, R, u, S, T int32
	var E, U, V, j, k, l, n, o, W, X, p, Y, q, F, G, Z int32
	var aa int32
	e = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != 2 {
		goto h
	}
	f = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[78]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 8 {
		goto i
	}
	t = d
j:
	D = 1
	if t == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+4))
	j = D
	k = f
	l = 0
	n = R + 16
	o = 3
a:
	m.StepsLeft = b - 1
	Fn693(m, o, j, n, l, k)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(X-40)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[79])))
	if Y != 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if base.B2i32(q < F)|base.B2i32(G <= q) == F {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn700(m, 2, 8800537, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto c
h:
	v = 2
	m.StepsLeft = b - 1
	Fn692(m, v, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		j = 0
		k = e
		l = e
		n = e
		o = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	u = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 4 {
		goto n
	}
	E = 2
	m.StepsLeft = b - 1
	U = Fn717(m, u, c+12, E)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto f
	}
	j = E
	k = u
	l = 0
	n = e
	o = 9
	goto a
i:
	if d == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if g == d {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if N&1 != 0 {
		goto o
	}
	A = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(h == d)
	if h == d {
		i = B
		goto e
	}
	if h != 0 {
		A = h
		goto p
	}
	i = B
e:
	C = i
q:
	if C != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[78]))
	t = Q
	goto j
o:
	w = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if w == 0 {
		goto r
	}
	x = w + 1
	r = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = x - 1
	y = 0
	z = base.B2i32(s != y)
	if s == y {
		i = z
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+288))
	P = *(*int32)(unsafe.Add(a, uint32(O+r)))
	if P != d {
		x = s
		r = r + 4
		goto s
	}
	i = z
	goto e
r:
	C = 0
	goto q
k:
	j = D
	k = f
	l = 18
	n = e
	o = 9
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
m:
	if 255 < uint32(q) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[79])))
	if Z != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p+q<<2)+3088)) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn16553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var z, A, d, e, f, B, C, D, ak, i, E, j, F, al, k, G int32
	var l, n, H, I, J, K, L, N, O, P, Q, am, o, R, S, T int32
	var U, p, q, r, an, V, W, X, Y, c, s, Z, t, aa, u, ao int32
	var ab, ac, v, ad, w, x, ae, g, h, ap, y, aq, af, ar, ag, as int32
	var ah, ai, aj int32
	z = 0
	if l4 == z {
		c = z
		goto a
	}
	A = 0
	if l4 != 1 {
		goto c
	}
	L = l0
	N = l1
	O = l3
	P = A
d:
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	o = Q + am
	R = o + P
	*(*int32)(unsafe.Add(a, uint32(L))) = R
	S = base.B2i32(uint32(o) < uint32(Q)) | base.B2i32(uint32(R) < uint32(o))
e:
	if S == 0 {
		goto f
	}
	if l2 < l4 {
		goto g
	}
	T = l2
h:
	U = l4 << 2
	p = l0 + U
	q = l4
	r = l1 + U
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == T {
		aj = 1
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	V = 1
	W = an + V
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	X = 4
	Y = q + V
	if W == 0 {
		p = p + X
		q = Y
		r = r + X
		goto i
	}
	c = Y
a:
	if base.B2i32(l0 == l1)|base.B2i32(l2 <= c) != 0 {
		goto b
	}
	s = (l2 - c) & 3
	if s != 0 {
		goto k
	}
	v = c
l:
	if 4294967292 < uint32(c-l2) {
		goto b
	}
	ad = v << 2
	w = l0
	x = l1
	ae = l2 - v
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = w + ad
	h = x + ad
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	y = 4
	aq = *(*int32)(unsafe.Add(a, uint32(h+y)))
	*(*int32)(unsafe.Add(a, uint32(g+y))) = aq
	af = 8
	ar = *(*int32)(unsafe.Add(a, uint32(h+af)))
	*(*int32)(unsafe.Add(a, uint32(g+af))) = ar
	ag = 12
	as = *(*int32)(unsafe.Add(a, uint32(h+ag)))
	*(*int32)(unsafe.Add(a, uint32(g+ag))) = as
	ah = 16
	ai = ae - y
	if ai != 0 {
		w = w + ah
		x = x + ah
		ae = ai
		goto m
	}
b:
	aj = 0
j:
	m.StepsLeft = b
	return aj
c:
	d = l0
	e = l1
	f = l3
	B = l4 & -2
	C = A
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	i = D + ak
	E = C + i
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	j = 4
	F = *(*int32)(unsafe.Add(a, uint32(f+j)))
	al = *(*int32)(unsafe.Add(a, uint32(e+j)))
	k = F + al
	G = k + (base.B2i32(uint32(i) < uint32(D)) | base.B2i32(uint32(E) < uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d+j))) = G
	l = base.B2i32(uint32(k) < uint32(F)) | base.B2i32(uint32(G) < uint32(k))
	n = 8
	H = d + n
	I = f + n
	J = e + n
	K = B - 2
	if K != 0 {
		d = H
		e = J
		f = I
		B = K
		C = l
		goto n
	}
	if l4&1 == 0 {
		S = l
		goto e
	}
	L = H
	N = J
	O = I
	P = l
	goto d
f:
	c = l4
	goto a
g:
	T = l4
	goto h
k:
	Z = c << 2
	t = l1 + Z
	aa = s
	u = l0 + Z
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	ab = 4
	ac = aa - 1
	if ac != 0 {
		t = t + ab
		aa = ac
		u = u + ab
		goto o
	}
	v = s + c
	goto l
}
func Fn16587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var y, z, d, e, f, A, i, B, C, D, j, E, F, G, H, k int32
	var l, I, J, K, L, N, O, P, n, Q, R, S, T, U, V, o int32
	var p, q, W, X, Y, Z, c, r, aa, s, ab, t, al, ac, ad, u int32
	var ae, v, w, af, g, h, am, x, an, ag, ao, ah, ap, ai, aj, ak int32
	y = 0
	if l4 == y {
		c = y
		goto a
	}
	z = 0
	if l4 != 1 {
		goto c
	}
	N = l0
	O = l1
	P = l3
	n = z
d:
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	R = *(*int32)(unsafe.Add(a, uint32(P)))
	S = Q - R
	*(*int32)(unsafe.Add(a, uint32(N))) = S - n
	T = base.B2i32(uint32(Q) < uint32(R)) | base.B2i32(uint32(S) < uint32(n))
e:
	if T == 0 {
		goto f
	}
	if l2 < l4 {
		goto g
	}
	U = l2
h:
	V = l4 << 2
	o = l0 + V
	p = l4
	q = l1 + V
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == U {
		ak = 1
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = W - X
	Y = 4
	Z = p + X
	if W == 0 {
		o = o + Y
		p = Z
		q = q + Y
		goto i
	}
	c = Z
a:
	if base.B2i32(l0 == l1)|base.B2i32(l2 <= c) != 0 {
		goto b
	}
	r = (l2 - c) & 3
	if r != 0 {
		goto k
	}
	u = c
l:
	if 4294967292 < uint32(c-l2) {
		goto b
	}
	ae = u << 2
	v = l0
	w = l1
	af = l2 - u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = v + ae
	h = w + ae
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	x = 4
	an = *(*int32)(unsafe.Add(a, uint32(h+x)))
	*(*int32)(unsafe.Add(a, uint32(g+x))) = an
	ag = 8
	ao = *(*int32)(unsafe.Add(a, uint32(h+ag)))
	*(*int32)(unsafe.Add(a, uint32(g+ag))) = ao
	ah = 12
	ap = *(*int32)(unsafe.Add(a, uint32(h+ah)))
	*(*int32)(unsafe.Add(a, uint32(g+ah))) = ap
	ai = 16
	aj = af - x
	if aj != 0 {
		v = v + ai
		w = w + ai
		af = aj
		goto m
	}
b:
	ak = 0
j:
	m.StepsLeft = b
	return ak
c:
	d = l0
	e = l1
	f = l3
	A = l4 & -2
	i = z
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = B - C
	*(*int32)(unsafe.Add(a, uint32(d))) = D - i
	j = 4
	E = *(*int32)(unsafe.Add(a, uint32(e+j)))
	F = *(*int32)(unsafe.Add(a, uint32(f+j)))
	G = E - F
	H = base.B2i32(uint32(B) < uint32(C)) | base.B2i32(uint32(D) < uint32(i))
	*(*int32)(unsafe.Add(a, uint32(d+j))) = G - H
	k = base.B2i32(uint32(E) < uint32(F)) | base.B2i32(uint32(G) < uint32(H))
	l = 8
	I = d + l
	J = f + l
	K = e + l
	L = A - 2
	if L != 0 {
		d = I
		e = K
		f = J
		A = L
		i = k
		goto n
	}
	if l4&1 == 0 {
		T = k
		goto e
	}
	N = I
	O = K
	P = J
	n = k
	goto d
f:
	c = l4
	goto a
g:
	U = l4
	goto h
k:
	aa = c << 2
	s = l1 + aa
	ab = r
	t = l0 + aa
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	ac = 4
	ad = ab - 1
	if ad != 0 {
		s = s + ac
		ab = ad
		t = t + ac
		goto o
	}
	u = r + c
	goto l
}
func Fn16705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	a8 = Fn16532(m, d+12, S)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = a8
i:
	m.StepsLeft = b - 1
	Fn16645(m, f, l1, l4, l3)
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
	Fn16590(m, e, c, f, l3, l2, l3, t)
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
	Fn16554(m, 8807143, 70, 8573426)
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
	a6 = Fn16579(m, N, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn16580(m, N, a6)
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
	Fn16533(m, a4)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16798(m *base.Module, l0 int32, l1 int32) {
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
	N = Fn16774(m, g, d+-4, n)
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
	W = Fn16774(m, h, d+-8, p)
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
	af = Fn16774(m, i, d+-12, r)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, _consts[13]))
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
		G = 8620815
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
	am = Fn688(m, s)
	a = m.M
	b = m.StepsLeft
	l = am
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn699(m, 3, 8599683, c)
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
	Fn693(m, 1, f, H, H, e)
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
	Fn16763(m, l1, d+-16)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn16709(m, av, aw, I, J)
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
	Fn692(m, u, u)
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
	P = *(*int32)(unsafe.Add(a, _consts[13]))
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
		y = 8620815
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
	U = Fn688(m, o)
	a = m.M
	b = m.StepsLeft
	j = U
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	m.StepsLeft = b - 1
	Fn699(m, 1, 8599683, d+-32)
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
	y = 8667609
	goto h
w:
	j = 8681756
	goto e
y:
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	j = T + 16
	goto e
l:
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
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
		C = 8620815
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
	ad = Fn688(m, q)
	a = m.M
	b = m.StepsLeft
	k = ad
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	m.StepsLeft = b - 1
	Fn699(m, 2, 8599683, d+-48)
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
	C = 8667609
	goto i
B:
	k = 8681756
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
	G = 8667609
	goto g
p:
	l = 8681756
	goto d
r:
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	l = al + 16
	goto d
s:
	m.StepsLeft = b - 1
	Fn700(m, 2, 8972761, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
t:
	as = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	Fn703(m, as, 3, 8565750, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16985(m *base.Module, l0 int32, l1 int32) {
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
	Fn16981(m, l1, 23194240, y-x)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16981(m, l1, c+6, 10)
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
func Fn17090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, G, H, I, c, u, g, v, w, h, i, j, d, x, k int32
	var l, J, K, y, z, n, A, B, o, p, q, e, C, r, s, L int32
	var N, O, P, D, Q, R, S, T, U, V, E, W, X, Y, F, Z int32
	var aa, ab int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l4 == 0 {
		goto i
	}
	if l0 == f {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if base.B2i32(g == 0)|base.B2i32(g != v) != 0 {
		k = g
		l = v
		goto d
	}
	w = 1
	h = c + w
	i = u + w
j:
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
	x = 1
	if d == j {
		h = h + x
		i = i + x
		goto j
	}
	k = d
	l = j
d:
	if k-l != 0 {
		goto k
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 != J {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if K == 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l3
	m.StepsLeft = b
	return
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32, int32, int32, int32, int32))(m, F, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if L != l2 {
		goto l
	}
m:
	if l3 != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 1
	m.StepsLeft = b
	return
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l0 == y {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(n == 0)|base.B2i32(n != A) != 0 {
		r = n
		s = A
		goto g
	}
	B = 1
	o = c + B
	p = z + B
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if e == 0 {
		r = e
		s = q
		goto g
	}
	C = 1
	if e == q {
		o = o + C
		p = p + C
		goto n
	}
	r = e
	s = q
g:
	if r-s != 0 {
		goto e
	}
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if t == G {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if t == I {
		goto b
	}
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l3
	O = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if O == 4 {
		goto h
	}
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+52)) = uint16(P)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, D, l1, l2, l2, 1, l4)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto f
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if T == 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 4
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	V = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = V + E
	W = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if W != E {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if X != 2 {
		goto a
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(Y)
	goto a
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l2 != N {
		goto o
	}
	goto m
f:
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if U == 0 {
		goto h
	}
	goto a
	goto a
}
func Fn17187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn17082(m, B-4)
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
	Fn17082(m, w-4)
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
	Fn17082(m, F-4)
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
func Fn17214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var B, p, q, d, n, r, j, C, e, b, s, D, t, u, h, E int32
	var v, k, w, x, y, o, i, z, l, F, G, A, f, g int32
	B = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	p = int32(*(*uint16)(unsafe.Add(c, uint32(l0)+4)))
	q = base.I32_extend16_s(p)
	if q < 0 {
		goto d
	}
	d = q >> 5
e:
	if l1 < d {
		goto f
	}
	n = d
g:
	r = 0
	if r <= l1 {
		goto h
	}
	j = r
i:
	C = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if p&2 != 0 {
		goto j
	}
	e = C
k:
	if 0 < l2 {
		goto l
	}
	y = 0
	if base.B2i32(l2 == y)|base.B2i32(j <= y) != 0 {
		g = j
		goto a
	}
	o = 0 - l2
	i = n
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 1
	l = i - z
	F = int32(*(*uint16)(unsafe.Add(c, uint32(e+l<<(uint(z)%32)))))
	if F&64512 != 56320 {
		goto n
	}
	if uint32(i) < 2 {
		f = l
		goto b
	}
	G = int32(*(*uint16)(unsafe.Add(c, uint32(e+i<<1-4))))
	if G&64512 == 55296 {
		goto o
	}
	A = l
p:
	f = A
b:
	if o < 2 {
		g = f
		goto a
	}
	if 0 < f {
		o = o - 1
		i = f
		goto m
	}
	g = f
a:
	m.StepsLeft = a
	return g
d:
	d = B
	goto e
f:
	n = l1
	goto g
h:
	j = n
	goto i
j:
	e = l0 + 6
	goto k
l:
	b = j
	s = l2 + 1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b < d {
		goto r
	}
	if 0 <= d {
		g = b
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(c, uint32(e+b<<1))))
	if t == 0 {
		g = b
		goto a
	}
	u = t
s:
	h = b + 1
	if u&64512 != 55296 {
		k = h
		goto c
	}
	if h == d {
		k = h
		goto c
	}
	E = int32(*(*uint16)(unsafe.Add(c, uint32(e+h<<1))))
	if E&64512 == 56320 {
		goto t
	}
	v = h
u:
	k = v
c:
	w = 1
	x = s - w
	if w < x {
		b = k
		s = x
		goto q
	}
	g = k
	goto a
r:
	D = int32(*(*uint16)(unsafe.Add(c, uint32(e+b<<1))))
	u = D
	goto s
t:
	v = b + 2
	goto u
n:
	f = l
	goto b
o:
	A = i - 2
	goto p
}
func Fn17495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn17568(m, c+24, l1, c+8, l3)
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
	K = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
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
	P = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&536870908)+uint32(_consts[82])))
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
	R = Fn17148(m, l0, base.I32_extend8_s(x), l3)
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
	U = Fn17148(m, l0, base.I32_extend8_s(y), l3)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn17562(m, c+24)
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
	*(*int32)(unsafe.Add(a, _consts[83])) = 55116612
	base.MemoryCopy(m, int32(57644628), int32(55116624), int32(88))
	n = *(*int32)(unsafe.Add(a, _consts[84]))
	if n == 0 {
		goto m
	}
	p = n
n:
	q = *(*int32)(unsafe.Add(a, _consts[85]))
	if q == 32 {
		goto o
	}
	r = p
	g = q
p:
	*(*int32)(unsafe.Add(a, _consts[85])) = g + 1
	s = r + g<<2
	*(*int32)(unsafe.Add(a, uint32(s+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 10744
q:
	O = 1
	*(*uint8)(unsafe.Add(a, _consts[81])) = uint8(O)
	goto d
m:
	o = 74432924
	*(*int32)(unsafe.Add(a, _consts[84])) = o
	p = o
	goto n
o:
	m.StepsLeft = b - 1
	d = Fn24570(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto q
	}
	L = 74432916
	N = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, _consts[84])) = d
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
func Fn17612(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = Fn17080(m, g<<2+256)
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
	Fn17082(m, A)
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
func Fn17630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, f, h, T, q, i, e, j, k, c, u, v, w, U, x, l int32
	var d, y, V, g, z, A, B, C, W, D, E, X, F, G, n, H int32
	var r, b, Y, Z, aa, ab, ac, o, ad, I, ae, J, K, s, L, N int32
	var af, t, O, P, ag, Q, ah, R, ai, p int32
	_ = T
	S = m.G0
	f = S - 16
	m.G0 = f
	h = l3 - l2
	T = base.B2i32(h < 8)
	if h < 8 {
		goto f
	}
	q = 7
g:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	if h < 8 {
		goto h
	}
	i = l3 - 7
i:
	e = f + 12
	if l1&192 != 128 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j <= 0 {
		goto a
	}
	k = j - 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(i+k))))
	if uint32((c+62)&255) <= 50 {
		goto j
	}
	if base.B2i32(k <= 0)|base.B2i32(-65 < base.I32_extend8_s(c)) != 0 {
		goto a
	}
	x = l1 & 63
	l = j - 2
	d = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	if uint32((d+32)&255) <= 20 {
		goto k
	}
	if base.B2i32(l <= 0)|base.B2i32(-65 < base.I32_extend8_s(d)) != 0 {
		goto a
	}
	D = j - 3
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i+D))))
	if 4 < uint32((E+16)&255) {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4))+uint32(_consts[86]))))
	F = E & 7
	if int32(uint32(X)>>(uint(F)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	G = d<<12&258048 | F<<18
	n = G | (c<<6&4032 | x)
	H = 65534
	if base.B2i32(uint32(n) < 64976)|1|(base.B2i32(n&H != H)|base.B2i32(1114111 < uint32(G)))&base.B2i32(65008 <= uint32(n)) != 0 {
		r = n
		goto c
	}
	b = 1114111
b:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(b) <= 65535 {
		goto l
	}
	if uint32(b) <= 1114111 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = ai - 1
d:
	m.G0 = f + 16
	return q - Y | p<<3
f:
	q = h
	goto g
h:
	i = l2
	goto i
e:
	b = -1
	goto b
c:
	b = r
	goto b
n:
	r = -1
	goto c
a:
	goto n
j:
	if uint32(c) <= 223 {
		goto o
	}
	if uint32(c) <= 239 {
		goto p
	}
	v = c & 7
	w = int32(uint32(l1)>>4)&11 + 23198528
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if int32(uint32(U)>>(uint(v)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	b = l1&63 | c<<6 - 12288
	goto b
p:
	u = 5
	v = int32(uint32(l1)>>(uint(u)%32)) & u
	w = c&15 + 8971434
	goto q
k:
	if uint32(d) <= 239 {
		goto r
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[86]))))
	if int32(uint32(W)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	goto e
r:
	y = d & 15
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[87]))))
	if int32(uint32(V)>>(uint(int32(uint32(c)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	g = c<<6&4032 | y<<12 | x
	if base.B2i32(uint32(g) < 64976)|1 != 0 {
		r = g
		goto c
	}
	z = 65535
	A = 65534
	if g&A == A {
		goto s
	}
	B = g
t:
	if uint32(g) < 65008 {
		goto u
	}
	C = B
v:
	b = C
	goto b
s:
	B = z
	goto t
u:
	C = z
	goto v
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z+int32(uint32(b)>>5)&134217726))))
	p = aa + b&63
	goto d
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab <= b {
		goto w
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if ad != 0 {
		goto x
	}
	I = 2040
y:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(o+int32(uint32(b)>>13)&524286+I))))
	J = int32(*(*int16)(unsafe.Add(a, uint32(o+int32(uint32(b)>>8)&62+ae<<1))))
	K = J & 65535
	s = int32(uint32(b) >> 4)
	L = s & 31
	if 0 <= J {
		goto z
	}
	t = 1
	O = 2
	P = o + K&32767<<(uint(t)%32) + s&24<<(uint(t)%32) + int32(uint32(L)>>(uint(O)%32))&6
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	Q = s & 7 << (uint(t) % 32)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(P+Q)+2)))
	R = ag<<(uint(Q+O)%32)&196608 | ah
A:
	p = R + b&15
	goto d
w:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = ac - 2
	goto d
x:
	I = 128
	goto y
z:
	N = 1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(o+L<<(uint(N)%32)+K<<(uint(N)%32)))))
	R = af
	goto A
}
func Fn17712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, E, q, r, l, h, s, d, t, e, u, b, f, v, w, i int32
	var g, x, F, y, j, k, z, n, A, G, H, I, J, K, L, N int32
	var B, C, D, O, P, o int32
	_ = L
	p = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if E != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	O = Fn17713(m, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	o = O
f:
	m.StepsLeft = c
	return o
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q <= 0 {
		o = l1
		goto f
	}
	r = q
	l = p
	h = p
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = 1
	d = h + s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(t+h<<(uint(s)%32)))))
	if e&64512 != 55296 {
		b = e
		f = d
		goto d
	}
	if d == r {
		b = e
		f = d
		goto d
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t+d<<1))))
	if u&64512 != 56320 {
		b = e
		f = d
		goto d
	}
	b = e<<10 + u - 56613888
	f = h + 2
d:
	if l2 != 0 {
		goto i
	}
	v = 0
	if b < 32 {
		goto j
	}
	if uint32(b) < 127 {
		i = v
		goto e
	}
	if uint32(b) < 160 {
		goto k
	}
	if uint32(b) < 55296 {
		i = v
		goto e
	}
	w = 65534
	if b&w == w {
		goto l
	}
	if uint32(b) < 57344 {
		goto m
	}
	if uint32(b-64976) < 32 {
		i = 1
		goto e
	}
	i = base.B2i32(1114111 < uint32(b))
e:
	g = i
a:
	x = g
n:
	if x != 0 {
		goto o
	}
	m.StepsLeft = c - 1
	L = Fn17205(m, l1, b)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if b == 92 {
		goto p
	}
	B = 0
q:
	C = B
r:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f < D {
		r = D
		l = C
		h = f
		goto h
	}
	o = l1
	goto f
i:
	x = base.B2i32(uint32(b-127) < 4294967201)
	goto n
j:
	g = 1
	goto a
k:
	g = 1
	goto a
l:
	g = 1
	goto a
m:
	g = 1
	goto a
o:
	if l&-2147483647 != 1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	j = base.I32_extend16_s(y)
	if j < 0 {
		goto s
	}
	k = j >> 5
t:
	z = 1
	n = k - z
	A = 0
	if n|base.B2i32(y&z == A) == A {
		goto u
	}
	if k == 0 {
		goto b
	}
	if k <= 1024 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	J = j | 65504
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(J)
b:
	m.StepsLeft = c - 1
	Fn17253(m, l1, b)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	C = 0
	goto r
s:
	k = F
	goto t
u:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if G&1 != 0 {
		goto w
	}
x:
	goto b
w:
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(H)
	goto x
v:
	I = j&31 | n<<5
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(I)
	goto b
c:
	m.StepsLeft = c
	return 0
p:
	B = l + 1
	goto q
}
func Fn17722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, w, x, l, n, q, d, b, r, s, o, y, t, u, f, g int32
	var h, i, z, A, v, B, C, p, D, E, j, k int32
	e = l2 - l1
	w = base.I32_div_s(e, int32(3))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = (x - l) >> 1
	if base.B2i32(e < n)|base.B2i32(n < w) != 0 {
		goto b
	}
	q = 0
	d = q
	b = q
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n <= d {
		goto d
	}
	if e <= b {
		goto b
	}
	r = 1
	s = d + r
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l+d<<(uint(r)%32)))))
	if o&64512 != 55296 {
		goto e
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l+s<<1))))
	t = y + o<<10 - 56613888
	u = d + 2
f:
	f = l1 + b
	g = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	h = g & 255
	i = b + 1
	if 0 <= g {
		j = h
		k = i
		goto a
	}
	if uint32(g) <= 4294967263 {
		goto g
	}
	if uint32(g) <= 4294967279 {
		goto h
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	p = 63
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	j = C&p | (h<<18&1835008 | D&p<<12 | E&p<<6)
	k = b + 4
a:
	if j == t {
		d = u
		b = k
		goto c
	}
b:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c
	return base.B2i32(e <= b)
e:
	t = o
	u = s
	goto f
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	j = h<<6&1984 | z&63
	k = b + 2
	goto a
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	v = 63
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	j = A&v | (h<<12&61440 | B&v<<6)
	k = b + 3
	goto a
}
func Fn17816(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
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
	aY = Fn17151(m, c+216, f, c+212)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a0 = Fn17194(m, f)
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
	Fn17528(m, l1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
N:
	m.StepsLeft = b - 1
	Fn17562(m, c+216)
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
	Fn17528(m, l1)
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
	Fn17544(m, F, a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a6 = Fn17532(m, l1, F)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn17525(m, F)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 23198628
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
	aO = Fn17151(m, ak, e, al)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aQ = Fn17194(m, e)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aS = Fn17148(m, ak, 64, al)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 23198628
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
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
func Fn17987(m *base.Module, l0 int32) int32 {
	b := m.M
	var l, g, h, e, d, i, c, f, n, z, o, p, A, q, k, B int32
	var r, s, t, u, v, w, j, C, x, y, a int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if l != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if h <= g {
		a = -1
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = int32(*(*int8)(unsafe.Add(b, uint32(e+g))))
	i = d & 255
	if 0 <= d {
		goto c
	}
	c = 65533
	f = g + 1
	if f == h {
		a = c
		goto a
	}
	if 4294967264 <= uint32(d) {
		goto d
	}
	if uint32(d) < 4294967234 {
		a = c
		goto a
	}
	w = f
	j = i & 31
e:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(w+e))))
	x = (C ^ -128) & 255
	if 63 < uint32(x) {
		a = c
		goto a
	}
	if uint32(j) < 1024 {
		goto f
	}
	y = int32(uint32(j)>>4) + 55232
g:
	a = y
a:
	return a
b:
	return l&1023 | 56320
c:
	return i
d:
	if uint32(d) <= 4294967279 {
		goto h
	}
	if 4294967284 < uint32(d) {
		a = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f+e))))
	A = int32(*(*int8)(unsafe.Add(b, uint32(int32(uint32(p)>>4))+uint32(_consts[88]))))
	q = i - 240
	if int32(uint32(A)>>(uint(q)%32))&1 == 0 {
		a = c
		goto a
	}
	k = g + 2
	if k == h {
		a = c
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(k+e))))
	r = B ^ -128
	if 63 < uint32(r&255) {
		a = c
		goto a
	}
	s = r
	t = k
	u = p&63 | q<<6
i:
	v = t + 1
	if v == h {
		a = c
		goto a
	}
	w = v
	j = s&255 | u<<6
	goto e
h:
	n = i & 15
	z = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[87]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f+e))))
	if int32(uint32(z)>>(uint(int32(uint32(o)>>5))%32))&1 == 0 {
		a = c
		goto a
	}
	s = o & 63
	t = f
	u = n
	goto i
f:
	y = j<<6 | x
	goto g
}
func Fn18237(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, e, s, f, t, u, v, w, x, y, z, g, A int32
	var B, C, h, D, i, E, j, F, k, G, H, I, l, J, n, K int32
	var L, N, o, d int32
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if q != 8 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, f, l1, 6)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto g
	}
	if l1 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	j = Fn18192(m, i+16, E, c+12)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < k {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if I == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	n = J - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4986(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if N&64 != 0 {
		goto j
	}
	o = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	d = l1
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	d = l0
	goto e
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
	goto b
c:
	d = 0
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn4702(m, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	if y != 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if z == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	if B != 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if C == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	goto b
i:
	m.StepsLeft = b - 1
	Fn18236(m, k, 8940708)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4702(m, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
j:
	o = 6
	goto k
}
func Fn18256(m *base.Module, l0 int32, l1 int32) {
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
	Fn18197(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	B = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if A == 8 {
		goto e
	}
	p = 0
f:
	m.StepsLeft = b - 1
	C = Fn731(m, z, p, 8627353, c)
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
	Fn18197(m, j)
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
	*(*int32)(unsafe.Add(a, _consts[90])) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < T {
		goto k
	}
	m.StepsLeft = b - 1
	f = Fn24556(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn5034(m, f&-8+24)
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
	*(*int32)(unsafe.Add(a, _consts[90])) = G
	m.StepsLeft = b - 1
	Fn18205(m, j, 8754959)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn4525(m, q, 8754959, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L != 55173476 {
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
	t = 8435968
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
	Fn18205(m, j, 8689254)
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
func Fn18587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, d, e, x, i, y, j, k, f, z, A, g, l, W, B, C int32
	var D, n, X, Y, o, p, E, q, F, G, H, h, I, J, K, r int32
	var s, t, u, Z, c, aa, L, N, v, O, P, ab, Q, ac, ad, w int32
	var R, ae, af, ag, ah, S, T int32
	var U int64
	V = m.G0
	d = V - 32
	m.G0 = d
	U = *(*int64)(unsafe.Add(b, uint32(l0)))
	e = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 5 {
		goto a
	}
	x = e << 2
	i = *(*int32)(unsafe.Add(b, uint32(x)+uint32(_consts[91])))
	y = *(*int32)(unsafe.Add(b, uint32(x)+uint32(_consts[92])))
	if y <= i {
		goto a
	}
	j = y
	k = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = d + 24
	z = j + k
	A = 2
	g = base.I32_div_s(z, A)
	l = *(*int32)(unsafe.Add(b, uint32(g<<(uint(A)%32))+uint32(_consts[93])))
	*(*int32)(unsafe.Add(b, uint32(f))) = l
	if l == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	W = Fn24556(m, l)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = W
h:
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = U
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = U
	B = d + 8
	C = 0
	D = *(*int32)(unsafe.Add(b, uint32(B)+4))
	n = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if C < n {
		goto i
	}
	J = 0
j:
	if J < D {
		goto k
	}
	K = C
l:
	r = K
c:
	s = r
m:
	if s < 0 {
		goto n
	}
	if s == 0 {
		goto o
	}
	t = g
	u = k
p:
	if u < t {
		j = t
		k = u
		goto f
	}
a:
	S = e + 1
	if S != 23 {
		e = S
		goto e
	}
	T = 0
q:
	m.G0 = d + 32
	m.StepsLeft = a
	return T
o:
	if z < -1 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l1)+10)) = uint8(e)
	Z = g - i
	*(*uint16)(unsafe.Add(b, uint32(l1)+8)) = uint16(Z)
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if c != 0 {
		goto r
	}
s:
	T = 1
	goto q
g:
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = 0
	goto h
i:
	X = *(*int32)(unsafe.Add(b, uint32(B)))
	Y = *(*int32)(unsafe.Add(b, uint32(f)))
	o = D
	p = X
	E = n
	q = Y
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 1
	if o == 0 {
		r = F
		goto c
	}
	G = int32(*(*int8)(unsafe.Add(b, uint32(q))))
	H = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	if G < H {
		goto u
	}
	if H < G {
		r = F
		goto c
	}
	h = 1
	I = E - h
	if I != 0 {
		o = o - h
		p = p + h
		E = I
		q = q + h
		goto t
	}
	J = n
	goto j
u:
	s = -1
	goto m
k:
	K = -1
	goto l
n:
	t = j
	u = g + 1
	goto p
r:
	m.StepsLeft = a - 1
	Fn17562(m, c+52)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if 0 < L {
		goto v
	}
w:
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if ae != 0 {
		goto x
	}
d:
	m.StepsLeft = a - 1
	Fn17095(m, c)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+4)) = 0
		goto s
	}
b:
	m.StepsLeft = a
	return 0
v:
	N = 0
	v = N
	O = L
	P = N
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(b, uint32(ab+v)))
	if Q != 0 {
		goto z
	}
	w = O
A:
	R = P + 1
	if R < w {
		v = v + 4
		O = w
		P = R
		goto y
	}
	goto w
z:
	m.StepsLeft = a - 1
	Fn17095(m, Q)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+4))
	w = ad
	goto A
x:
	af = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn17082(m, af)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn18686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, y, b, z, k, l, d, g, n, o, A, h, i, p, B, q int32
	var C, D, r, s, E, t, u, j, F, G, v, w, x, H, I, e int32
	var J, K int64
	f = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if k < f {
		goto d
	}
	l = k >> 5
e:
	if l == 0 {
		goto c
	}
	d = 0
	g = f
	n = f
	o = f
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if t < 0 {
		goto h
	}
	u = t >> 5
i:
	if u <= 0 {
		e = 1
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	m.StepsLeft = c - 1
	Fn18682(m, b+32, b, l0, l2)
	a = m.M
	c = m.StepsLeft
	j = 0
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < F {
		e = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if x == 0 {
		goto j
	}
k:
	if 0 <= w {
		d = w
		g = G
		n = v
		o = x
		goto f
	}
c:
	e = 1
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
d:
	l = z
	goto e
g:
	switch g {
	case 0:
	default:
		goto b
	case 2:
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if r < 0 {
		goto m
	}
	s = r >> 5
n:
	if d < s {
		goto b
	}
	goto c
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if h < 0 {
		goto o
	}
	i = h >> 5
p:
	if base.B2i32(uint32(i) <= uint32(d))|base.B2i32(d != i-1) != 0 {
		goto b
	}
	p = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h&2 != 0 {
		goto q
	}
	q = B
r:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d<<(uint(p)%32)+q))))
	if C != 39 {
		goto b
	}
	e = p
	goto a
o:
	i = A
	goto p
q:
	q = l0 + 6
	goto r
m:
	s = D
	goto n
h:
	u = E
	goto i
j:
	m.StepsLeft = c - 1
	H = Fn17679(m, l1, v)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto s
	}
	if H == 0 {
		e = j
		goto a
	}
	goto k
s:
	m.StepsLeft = c
	return 0
}
func Fn18800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, B, c, C, D, d, g, E, p, F, G, H, h, I, q, J int32
	var e, K, L, r, N, f, i, O, s, P, Q, R, S, k, T, t int32
	var U, u, V, W, X, Y, Z, l, aa, ab, ac, ad, n, v, j, w int32
	var x, y, ae, af, z, A, ag, ah int32
	_, _ = ac, ag
	o = 0
	B = m.G0
	c = B + -64
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch D {
	case 0, 3:
		goto i
	case 1, 4:
		goto j
	case 2:
		p = o
		goto f
	case 5, 6:
		goto k
	case 7, 8:
		goto l
	default:
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	h = l0 + 264
	m.StepsLeft = b - 1
	Fn19308(m, C, 1, p, F, G, H, 0, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = l0 + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	m.StepsLeft = b - 1
	e = Fn18681(m, h, l1, l2, q, J, l4)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch N {
	case 0, 3:
		goto n
	case 1, 4:
		goto o
	case 2:
		s = r
		goto g
	case 5, 6:
		goto p
	case 7, 8:
		goto q
	default:
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto m
d:
	E = *(*int32)(unsafe.Add(a, uint32(g+d<<2)))
	p = E
	goto f
l:
	if 4 <= uint32(d) {
		goto b
	}
	g = 55420852
	goto d
k:
	if 4 <= uint32(d) {
		goto b
	}
	g = 55420836
	goto d
j:
	if 4 <= uint32(d) {
		goto b
	}
	g = 55420820
	goto d
i:
	if 4 <= uint32(d) {
		goto b
	}
	g = 55420804
	goto d
a:
	m.StepsLeft = b
	return 0
r:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	m.StepsLeft = b - 1
	Fn19308(m, L, r, s, P, Q, R, 0, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = l3 + e
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	m.StepsLeft = b - 1
	t = Fn18681(m, h, l1, k, q, T, l4)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+40))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto s
	}
	n = o
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = 0
	w = k + n
	x = l2 + e
	y = w - x
	if base.B2i32(e <= j)|base.B2i32(y <= j) == j {
		goto u
	}
	z = j
v:
	A = 0
	if base.B2i32(t <= A)|base.B2i32(y <= A) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ag = Fn18672(m, l1, z+w, 1, v, l4)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	m.G0 = c - -64
	m.StepsLeft = b
	return t + e + n
g:
	goto r
e:
	O = *(*int32)(unsafe.Add(a, uint32(i+f<<2)))
	s = O
	goto g
q:
	if 4 <= uint32(f) {
		goto c
	}
	i = 55420852
	goto e
p:
	if 4 <= uint32(f) {
		goto c
	}
	i = 55420836
	goto e
o:
	if 4 <= uint32(f) {
		goto c
	}
	i = 55420820
	goto e
n:
	if 4 <= uint32(f) {
		goto c
	}
	i = 55420804
	goto e
s:
	Z = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	l = 0
	m.StepsLeft = b - 1
	aa = Fn18641(m, l1, l2+e, k, c, l, l, l, l4)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = aa
	goto t
u:
	m.StepsLeft = b - 1
	ae = Fn18672(m, l1, x, 0, v, l4)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = ae
	goto v
	goto h
}
func Fn18867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	e = Fn17080(m, k)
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
	E = Fn17148(m, g, base.I32_extend8_s(f), l3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	m.StepsLeft = b - 1
	G = Fn17149(m, g, base.I32_wrap_i64(i), f, l3)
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
	Fn17095(m, o)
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
	C = Fn17148(m, g, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(i)>>40))), l3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = s ^ -1
	goto p
}
func Fn18921(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, w, f, x, l, n, o, c, y, z, p, g, h, A, q, B int32
	var C, d, i, D, r, j, s, t, E, F, G, H, I, e, J, u int32
	var K, v, L int32
	_ = y
	k = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k < w {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	f = k
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(x+f<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = base.B2i32(c <= 0)
	if c <= 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = c
	g = z
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if o != A {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B + l2*n
a:
	v = f + 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v < L {
		f = v
		goto g
	}
	goto f
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C == c {
		goto j
	}
k:
	m.StepsLeft = b - 1
	e = Fn17080(m, 8)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if e != 0 {
		goto l
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(K+u<<2))) = e
	goto a
i:
	q = p - 1
	if q != 0 {
		p = q
		g = g + 4
		goto h
	}
	goto c
j:
	if c == 8 {
		goto n
	}
	d = c << 1
o:
	if d <= 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn17080(m, d<<2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if i == 0 {
		goto a
	}
	if c <= 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < r {
		goto p
	}
	j = r
q:
	if j < d {
		goto r
	}
	s = d
s:
	t = s << 2
	if t == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, i, E, t)
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if F != 0 {
		goto t
	}
u:
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto k
n:
	d = 32
	goto o
b:
	m.StepsLeft = b
	return
p:
	j = c
	goto q
r:
	s = j
	goto s
t:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17082(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto u
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 * n
	goto m
}
func Fn19040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, q, r, g, s, t, j, h, u, k, c, v, e, w, l int32
	var i, x, y int32
	var n, o, d int64
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(p)
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(f)
	q = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 55400692
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 23198628
	m.StepsLeft = b - 1
	Fn17177(m, l0+36)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = -2
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = g
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = g
	t = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+156)) = uint16(t)
	j = l0 + 200
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j))) = 55398780
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = h
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 55396452
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+224)) = uint8(u)
	k = 55400552
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = k
	*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = k
	c = l0 + 248
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(h)
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c))) = 55393716
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 23198628
	e = l0 + 344
	w = 16
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(w)
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = 55391088
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+416)) = d
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(l0)+400)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+368)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l0 + 376
	*(*int64)(unsafe.Add(a, uint32(l0)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+456)) = d
	m.StepsLeft = b - 1
	x = Fn19041(m, l0, l1, 1, l2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = x
		m.StepsLeft = b
		return l0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn19103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, g, d, r, h, i, j, k, s, t, u, v, l, n, e, f int32
	var o, w, c, x, y, z, A, p int32
	q = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	g = l0 + q + l7<<2
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = l0 + r + l7<<1
	i = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	if l2 == 0 {
		goto d
	}
	if d&536870912 != 0 {
		goto b
	}
e:
	if uint32(int32(uint32(d)>>24)&31) < uint32(l3) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(l4) < 65536 {
		goto f
	}
	k = 2
g:
	if k == l6 {
		goto h
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, j, l5, l6)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
b:
	if i != 0 {
		goto i
	}
j:
	m.StepsLeft = a
	return
d:
	if d&-1610612736 == -2147483648 {
		goto e
	}
	goto b
f:
	k = 1
	goto g
h:
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	m.T0[s].(func(*base.Module, int32, int32))(m, j, l4)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
i:
	l = 1
	n = l6 + l
	e = g + 4
	f = h + 2
	o = i
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	*(*uint16)(unsafe.Add(b, uint32(l5+l6<<(uint(l)%32)))) = uint16(w)
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto a
	}
	if uint32(c) <= 16777215 {
		goto l
	}
	if l2 == 0 {
		goto m
	}
	if c&536870912 != 0 {
		goto a
	}
n:
	if uint32(int32(uint32(c)>>24)&31) < uint32(l3) {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	m.T0[z].(func(*base.Module, int32, int32, int32))(m, y, l5, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
a:
	p = o - 1
	if p != 0 {
		e = e + 4
		f = f + 2
		o = p
		goto k
	}
	goto j
l:
	m.StepsLeft = a - 1
	Fn19103(m, l0, l1, l2, l3, l4, l5, n, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	goto a
m:
	if c&-1610612736 == -2147483648 {
		goto n
	}
	goto a
	goto a
}
func Fn19270(m *base.Module, l0 int32) int32 {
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
	ad = Fn24543(m, z, y, l<<1)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23198628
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
	an = Fn24543(m, U, T, q<<1)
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
	ar = Fn17194(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23198628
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
func Fn19289(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, am, an, ao, ap, r, n, aq, F, G, ar, t, u, as, v, H int32
	var c, I, J, K, g, L, o, h, at, N, O, au, w, x, av, y int32
	var P, d, Q, R, S, i, T, U, aw, ax, j, V, W, p, ay, X int32
	var Y, az, z, A, aA, B, Z, e, aa, ab, ac, k, ad, aB, aC, aD int32
	var s, q, aE, ae, af, aF, C, D, aG, E, ag, f, ah, ai, aj, l int32
	var ak int32
	_ = am
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < al {
		goto e
	}
	m.StepsLeft = b - 1
	am = Fn17200(m, l0+4, l1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = l0 + 72
	m.StepsLeft = b - 1
	Fn19290(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ap {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if F < 0 {
		goto h
	}
	G = F >> 5
i:
	if r == G {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if t < 0 {
		goto j
	}
	u = t >> 5
k:
	if uint32(u) <= uint32(r) {
		g = 65535
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if t&2 != 0 {
		goto l
	}
	v = as
m:
	H = v + r<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if c&63488 != 55296 {
		g = c
		goto a
	}
	if c&1024 == 0 {
		goto n
	}
	if r <= 0 {
		g = c
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(H-2))))
	if K&64512 != 55296 {
		g = c
		goto a
	}
	g = c + K<<10 - 56613888
a:
	L = g
o:
	if L != 59 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if N < 0 {
		goto p
	}
	O = N >> 5
q:
	if o != O {
		goto r
	}
	j = h
	V = o
	W = 2
s:
	p = V + W
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = p
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	X = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if X < 0 {
		goto t
	}
	Y = X >> 5
u:
	if p == Y {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if z < 0 {
		goto v
	}
	A = z >> 5
w:
	if uint32(A) <= uint32(p) {
		k = 65535
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if z&2 != 0 {
		goto x
	}
	B = aA
y:
	Z = B + p<<1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if e&63488 != 55296 {
		k = e
		goto b
	}
	if e&1024 == 0 {
		goto z
	}
	if p <= 0 {
		k = e
		goto b
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(Z-2))))
	if ac&64512 != 55296 {
		k = e
		goto b
	}
	k = e + ac<<10 - 56613888
b:
	ad = k
A:
	if ad == -1 {
		goto f
	}
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+404)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = l0 + 232
	m.StepsLeft = b - 1
	Fn19290(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aD {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if ae < 0 {
		goto B
	}
	af = ae >> 5
C:
	if s == af {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if C < 0 {
		goto D
	}
	D = C >> 5
E:
	if uint32(D) <= uint32(s) {
		l = 65535
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if C&2 != 0 {
		goto F
	}
	E = aG
G:
	ag = E + s<<1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if f&63488 != 55296 {
		l = f
		goto c
	}
	if f&1024 == 0 {
		goto H
	}
	if s <= 0 {
		l = f
		goto c
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ag-2))))
	if aj&64512 != 55296 {
		l = f
		goto c
	}
	l = f + aj<<10 - 56613888
c:
	ak = l
I:
	if ak == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65555
e:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b
	return
h:
	G = aq
	goto i
j:
	u = ar
	goto k
l:
	v = n + 6
	goto m
n:
	I = r + 1
	if I == u {
		g = c
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(v+I<<1))))
	if J&64512 != 56320 {
		g = c
		goto a
	}
	L = c<<10 + J - 56613888
	goto o
p:
	O = at
	goto q
r:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if w < 0 {
		goto J
	}
	x = w >> 5
K:
	if uint32(x) <= uint32(o) {
		i = 65535
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if w&2 != 0 {
		goto L
	}
	y = av
M:
	P = y + o<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if d&63488 != 55296 {
		i = d
		goto d
	}
	if d&1024 == 0 {
		goto N
	}
	if o <= 0 {
		i = d
		goto d
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(P-2))))
	if S&64512 != 55296 {
		i = d
		goto d
	}
	i = d + S<<10 - 56613888
d:
	T = i
O:
	if uint32(T) < 65536 {
		goto P
	}
	U = 2
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	j = ax
	V = aw
	W = U
	goto s
J:
	x = au
	goto K
L:
	y = h + 6
	goto M
N:
	Q = o + 1
	if Q == x {
		i = d
		goto d
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(y+Q<<1))))
	if R&64512 != 56320 {
		i = d
		goto d
	}
	T = d<<10 + R - 56613888
	goto O
P:
	U = 1
	goto Q
t:
	Y = ay
	goto u
v:
	A = az
	goto w
x:
	B = j + 6
	goto y
z:
	aa = p + 1
	if aa == A {
		k = e
		goto b
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(B+aa<<1))))
	if ab&64512 != 56320 {
		k = e
		goto b
	}
	ad = e<<10 + ab - 56613888
	goto A
B:
	af = aE
	goto C
D:
	D = aF
	goto E
F:
	E = q + 6
	goto G
H:
	ah = s + 1
	if ah == D {
		l = f
		goto c
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(E+ah<<1))))
	if ai&64512 != 56320 {
		l = f
		goto c
	}
	ak = f<<10 + ai - 56613888
	goto I
}
func Fn19403(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(b, uint32(l0)+300)) = 55422796
	m.StepsLeft = a - 1
	Fn17562(m, l0+1084)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn17194(m, l0+1020)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn17194(m, l0+956)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn17194(m, l0+892)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn17194(m, l0+828)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn17194(m, l0+764)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn17194(m, l0+700)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn17194(m, l0+636)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn17194(m, l0+572)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn17194(m, l0+508)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn17194(m, l0+444)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn17194(m, l0+376)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn17194(m, l0+312)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+228)) = 55421848
	m.StepsLeft = a - 1
	T = Fn17194(m, l0+232)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+156)) = 55421848
	m.StepsLeft = a - 1
	V = Fn17194(m, l0+160)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 55421848
	m.StepsLeft = a - 1
	X = Fn17194(m, l0+84)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 55421848
	m.StepsLeft = a - 1
	Z = Fn17194(m, l0+8)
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
	Fn17082(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19436(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, v, l, w, x, y, n, c, z, h, e, i, g, A, o int32
	var B, C, D, E, p, F, j, G, q, H, I, J, K, L, N, O int32
	var r, f int64
	var s, k, t float64
	_, _, _, _ = z, I, K, N
	u = m.G0
	d = u - 400
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < v {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if l == 0 {
		goto f
	}
	if l3|base.F64_ne(l1, l1) != 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[94]))))
	if x&1 == 0 {
		goto c
	}
	r = base.I64_reinterpret_f64(l1)
	if 9218868437227405312 < uint64(r&9223372036854775807) {
		k = math.Float64frombits(uint64(0x7ff8000000000000))
		goto d
	}
	s = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(base.F64_abs(l1), s) != 0 {
		k = s
		goto d
	}
	if r < 0 {
		goto g
	}
	k = base.F64_floor(l1)
d:
	t = k
h:
	if base.F64_le(l1, float64(-2.147483648e+09))|base.F64_gt(l1, float64(2.147483647e+09))|base.F64_ne(t, l1) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn19434(m, l0, base.I32_trunc_sat_f64_s(l1), base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l1))>>63)), l2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = d + 400
	m.StepsLeft = b
	return l2
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b - 1
	Fn17177(m, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
c:
	n = 8
	c = d + n
	*(*int32)(unsafe.Add(a, uint32(c))) = 55394524
	m.StepsLeft = b - 1
	z = Fn18630(m, d+12)
	a = m.M
	b = m.StepsLeft
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d + 160
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c))) = 55394668
	e = d + 296
	f = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = f
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(e))) = 55390548
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = f
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(i)
	g = d + 360
	A = 16
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(A)
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g))) = 55391088
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 9076941
	m.StepsLeft = b - 1
	Fn18541(m, e, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	m.StepsLeft = b - 1
	Fn19057(m, C+752, c, l4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l3 == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < E {
		goto e
	}
	p = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	j = Fn19316(m, d+376, l3, l4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p < 0 {
		goto i
	}
	q = p >> 5
j:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	m.StepsLeft = b - 1
	Fn18729(m, c, j)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn19317(m, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+380)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = 23198680
	m.StepsLeft = b - 1
	K = Fn18725(m, c, d+376, l4)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn18737(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
g:
	t = base.F64_ceil(l1)
	goto h
i:
	q = F
	goto j
}
func Fn19952(m *base.Module, l0 int32) {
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
func Fn19957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn19958(m, l0, B, l2, l3)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 8650439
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
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))))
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
	Fn17215(m, f, n, aa, ac)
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
	Fn17215(m, g, F, o, ak)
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
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[95]))))
	ao = int32(uint32(aK)>>2) & 1
	goto z
A:
	R = aL
	goto B
}
func Fn20008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn20055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, d, O, l, P, Q, n, R, S, T, U, w, V, W, X, Y int32
	var c, Z, o, aa, g, x, y, ab, z, p, A, q, f, B, C, ac int32
	var D, ad, e, E, F, G, h, ae, i, H, r, af, s, j, t, I int32
	var J, K, k, ag, L, ah, u, ai, aj, ak, al, am, an, ao, v, ap int32
	var aq, ar, as int32
	_, _, _, _, _, _, _ = P, ah, ai, al, an, ap, ar
	N = m.G0
	d = N - 160
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < O {
		goto e
	}
	if l2 < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+600))
	if n == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T <= l2 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+600))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = X
	c = d + 96
	Z = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	o = *(*int32)(unsafe.Add(a, uint32(d+92)))
	if o == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn17121(m, o)
	a = m.M
	b = m.StepsLeft
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if g <= 1023 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	y = x | -32
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 1
i:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	A = p >> 5
	if p < 0 {
		goto j
	}
	q = A
k:
	f = q + 1
	B = 0
	if 64 <= q {
		goto l
	}
	e = d + 16
	E = p
	F = A
	G = z
m:
	if E < 0 {
		goto n
	}
	h = F
o:
	ae = m.G0
	i = ae - 16
	m.G0 = i
	if f != 0 {
		goto p
	}
	H = 1
q:
	r = 0
	if base.B2i32(H == r)|base.B2i32(f < r) == r {
		goto r
	}
s:
	m.G0 = i + 16
	u = 0
	m.StepsLeft = b - 1
	ai = Fn17529(m, l0, e, u, u, u)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if d+16 != e {
		goto t
	}
d:
	m.StepsLeft = b - 1
	al = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	m.G0 = d + 160
	m.StepsLeft = b
	return
e:
	l = 0
	m.StepsLeft = b - 1
	P = Fn17529(m, l0, 9076941, l, l, l)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	v = 0
	m.StepsLeft = b - 1
	ap = Fn17529(m, l0, 9076941, v, v, v)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ar = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b - 1
	an = Fn17527(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
f:
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aa)
	goto i
g:
	y = x&31 | g<<5
	goto h
j:
	q = z
	goto k
l:
	m.StepsLeft = b - 1
	C = Fn17080(m, f)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if C == 0 {
		goto u
	}
	D = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = C
	E = D
	F = D >> 5
	G = ad
	goto m
n:
	h = G
	goto o
p:
	H = e
	goto q
r:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if s < 0 {
		goto v
	}
	j = s >> 5
w:
	if B < j {
		goto x
	}
	t = j
y:
	I = j - t
	if h < I {
		goto z
	}
	J = I
A:
	K = 0
	if K <= h {
		goto B
	}
	k = K
C:
	if k <= f {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	m.StepsLeft = b - 1
	ah = Fn17136(m, e, f, k, i+12)
	a = m.M
	b = m.StepsLeft
	goto s
v:
	j = af
	goto w
x:
	t = B
	goto y
z:
	J = h
	goto A
B:
	k = J
	goto C
D:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s&2 != 0 {
		goto F
	}
	L = ag
G:
	m.StepsLeft = b - 1
	Fn17108(m, t<<1+L, e, k)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	L = d + 102
	goto G
t:
	m.StepsLeft = b - 1
	Fn17082(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
func Fn20274(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, c, v, h, w, x, y, z, A, B, C, D, E, F, G int32
	var i, j, k, l, H, I, J, K, L, N, n, o, O, P, Q, R int32
	var p, S, q, r, T, U, V, W, d int32
	var s, f, g, X, t float64
	_ = B
	e = 0
	u = m.G0
	c = u - 32
	m.G0 = c
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if v == e {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	h = 57648308
	w = *(*int32)(unsafe.Add(a, _consts[96]))
	if w != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[96]))
	if x != 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if y == 0 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(a, _consts[96]))
	if A != 0 {
		goto c
	}
	B = 57644176
	C = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = h
	*(*int32)(unsafe.Add(a, _consts[99])) = C
	*(*int32)(unsafe.Add(a, _consts[96])) = h
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if D == 0 {
		goto i
	}
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	s = *(*float64)(unsafe.Add(a, uint32(G)+8))
	if base.F64_lt(l1, s)|base.B2i32(l2 == 0)&base.F64_eq(l1, s) != 0 {
		d = e
		goto a
	}
	i = l0 + 132
	j = l0 + 128
	k = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	H = *(*int32)(unsafe.Add(a, uint32(l)+68))
	I = *(*int32)(unsafe.Add(a, uint32(l)+72))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+40))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, k, l1, H, I, l2, c+16)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	O = *(*int32)(unsafe.Add(a, uint32(o)+68))
	P = *(*int32)(unsafe.Add(a, uint32(o)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	m.StepsLeft = b - 1
	p = m.T0[R].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, n, l1, O, P, l2, c+8)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if L != 0 {
		goto k
	}
	if p != 0 {
		goto l
	}
	d = 0
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
g:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(z)
	goto h
i:
	m.StepsLeft = b - 1
	Fn20273(m, l0, c+28)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < F {
		d = e
		goto a
	}
	goto j
b:
	m.StepsLeft = b
	return 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn20193(m, l3, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn20194(m, l3, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	d = 1
	goto a
e:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = t
	q = j
	r = i
	goto d
l:
	X = *(*float64)(unsafe.Add(a, uint32(c)+8))
	t = X
	goto e
m:
	if base.F64_gt(g, f) != 0 {
		t = g
		goto e
	}
	d = 0
	goto a
k:
	f = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if p != 0 {
		goto n
	}
f:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = f
	q = i
	r = j
	goto d
n:
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_gt(f, g) == 0 {
		goto m
	}
	goto f
	goto f
}
func Fn20772(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, an, ao, bc, bd, be, bf, D, bg, bh, bi, E, bj, bk, bl, bm int32
	var bn, bo, bp, ap, n, o, F, aq, G, ar, as, H, at, I, au, av int32
	var J, aw, K, ax, ay, L, az, c, i, d, p, bq, N, t, u, O int32
	var aA, P, aB, aC, Q, v, R, w, aD, aE, aF, S, T, x, aG, U int32
	var aH, aI, V, e, j, aJ, q, r, W, aK, X, aL, aM, Y, aN, Z int32
	var aO, aP, aa, aQ, ab, aR, aS, ac, aT, f, k, g, s, br, ad, y int32
	var z, ae, aU, af, aV, aW, ag, A, ah, B, aX, aY, aZ, ai, aj, C int32
	var a0, ak, a1, a2, al, h, l, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bs, bt, bu, bv, bw, bx int64
	var by float64
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55456836
	if l0 != l1 {
		goto i
	}
j:
	m.StepsLeft = b
	return l0
i:
	am = 8
	an = 96
	base.MemoryCopy(m, l0+am, l1+am, an)
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = bu
	ao = 128
	base.MemoryCopy(m, l0+ao, l1+ao, an)
	by = *(*float64)(unsafe.Add(a, uint32(l1)+232))
	*(*float64)(unsafe.Add(a, uint32(l0)+232)) = by
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bc)
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(bd)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+240)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+240)) = uint8(bf)
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = bv
	D = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if D != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+244))
	if E != 0 {
		goto m
	}
n:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+260)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(bo)
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+264)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+272)) = bx
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bp
	ap = 296
	n = l0 + ap
	o = l1 + ap
	F = 157
	if (n^o)&3 != 0 {
		goto o
	}
	if o&3 == 0 {
		goto p
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aq)
	if aq == 0 {
		goto q
	}
	a4 = 297
	G = l0 + a4
	ar = 156
	as = 0
	H = l1 + a4
	if base.B2i32(H&3 == as)|0 == as {
		goto r
	}
	c = ar
	i = H
	d = G
	p = 1
c:
	if p == 0 {
		V = d
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bq == 0 {
		goto s
	}
	if uint32(c) < 4 {
		v = c
		R = i
		w = d
		goto f
	}
	N = c
	t = i
	u = d
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	aA = -2139062144
	if (16843008-O|O)&aA != aA {
		aD = N
		aE = t
		aF = u
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	P = 4
	aB = u + P
	aC = t + P
	Q = N - P
	if 3 < uint32(Q) {
		N = Q
		t = aC
		u = aB
		goto t
	}
	v = Q
	R = aC
	w = aB
f:
	if v == 0 {
		V = w
		goto e
	}
	aD = v
	aE = R
	aF = w
u:
	S = aD
	T = aE
	x = aF
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aG)
	if aG == 0 {
		goto w
	}
	U = 1
	aH = x + U
	aI = S - U
	if aI != 0 {
		S = aI
		T = T + U
		x = aH
		goto v
	}
	V = aH
e:
	e = 0
	j = V
a:
	if e != 0 {
		goto x
	}
y:
	aJ = 453
	q = l0 + aJ
	r = l1 + aJ
	W = 157
	if (q^r)&3 != 0 {
		goto z
	}
	if r&3 == 0 {
		goto A
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aK)
	if aK == 0 {
		goto B
	}
	a8 = 454
	X = l0 + a8
	aL = 156
	aM = 0
	Y = l1 + a8
	if base.B2i32(Y&3 == aM)|0 == aM {
		goto C
	}
	f = aL
	k = Y
	g = X
	s = 1
d:
	if s == 0 {
		al = g
		goto g
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if br == 0 {
		goto D
	}
	if uint32(f) < 4 {
		A = f
		ah = k
		B = g
		goto h
	}
	ad = f
	y = k
	z = g
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	aU = -2139062144
	if (16843008-ae|ae)&aU != aU {
		aX = ad
		aY = y
		aZ = z
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
	af = 4
	aV = z + af
	aW = y + af
	ag = ad - af
	if 3 < uint32(ag) {
		ad = ag
		y = aW
		z = aV
		goto E
	}
	A = ag
	ah = aW
	B = aV
h:
	if A == 0 {
		al = B
		goto g
	}
	aX = A
	aY = ah
	aZ = B
F:
	ai = aX
	aj = aY
	C = aZ
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(a0)
	if a0 == 0 {
		goto H
	}
	ak = 1
	a1 = C + ak
	a2 = ai - ak
	if a2 != 0 {
		ai = a2
		aj = aj + ak
		C = a1
		goto G
	}
	al = a1
g:
	h = 0
	l = al
b:
	if h != 0 {
		goto I
	}
J:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+609)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(l0)+452)) = uint8(a3)
	goto j
k:
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi == 0 {
		goto l
	}
K:
	m.StepsLeft = b
	return 0
m:
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+48))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = bl
	goto n
o:
	v = F
	R = o
	w = n
	goto f
p:
	c = F
	i = o
	d = n
	p = 1
	goto c
q:
	e = F
	j = n
	goto a
r:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(at)
	if at == 0 {
		e = ar
		j = G
		goto a
	}
	a5 = 298
	I = l0 + a5
	au = 155
	av = 0
	J = l1 + a5
	if base.B2i32(J&3 == av)|0 != av {
		c = au
		i = J
		d = I
		p = 1
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aw)
	if aw == 0 {
		e = au
		j = I
		goto a
	}
	a6 = 299
	K = l0 + a6
	ax = 154
	ay = 0
	L = l1 + a6
	if base.B2i32(L&3 == ay)|0 != ay {
		c = ax
		i = L
		d = K
		p = 1
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(az)
	if az == 0 {
		e = ax
		j = K
		goto a
	}
	a7 = 300
	c = 153
	i = l1 + a7
	d = l0 + a7
	p = 1
	goto c
s:
	e = c
	j = d
	goto a
w:
	e = S
	j = x
	goto a
x:
	base.MemoryFill(m, j, int32(0), e)
	goto y
z:
	A = W
	ah = r
	B = q
	goto h
A:
	f = W
	k = r
	g = q
	s = 1
	goto d
B:
	h = W
	l = q
	goto b
C:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aN)
	if aN == 0 {
		h = aL
		l = X
		goto b
	}
	a9 = 455
	Z = l0 + a9
	aO = 155
	aP = 0
	aa = l1 + a9
	if base.B2i32(aa&3 == aP)|0 != aP {
		f = aO
		k = aa
		g = Z
		s = 1
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aQ)
	if aQ == 0 {
		h = aO
		l = Z
		goto b
	}
	ba = 456
	ab = l0 + ba
	aR = 154
	aS = 0
	ac = l1 + ba
	if base.B2i32(ac&3 == aS)|0 != aS {
		f = aR
		k = ac
		g = ab
		s = 1
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aT)
	if aT == 0 {
		h = aR
		l = ab
		goto b
	}
	bb = 457
	f = 153
	k = l1 + bb
	g = l0 + bb
	s = 1
	goto d
D:
	h = f
	l = g
	goto b
H:
	h = ai
	l = C
	goto b
I:
	base.MemoryFill(m, l, int32(0), h)
	goto J
}
func Fn21550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn18197(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 2 <= uint32(l2) {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	s = Fn739(m, l3, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	Fn18197(m, f-16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = f - 12
	m.StepsLeft = a - 1
	Fn18191(m, c+92, c+88, l0, l1, d)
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
	z = Fn21545(m, x, y, l2, 0, -1, c+16, d)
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
	Fn21558(m, l3, z, d)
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
	*(*int32)(unsafe.Add(b, _consts[90])) = l
	m.StepsLeft = a - 1
	Fn18199(m, 0, 8779464)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4702(m, l3)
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
	Fn700(m, 2, 8887048, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto i
d:
	*(*int32)(unsafe.Add(b, _consts[90])) = g
	m.StepsLeft = a - 1
	Fn18199(m, 0, 8781020)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn4986(m, h)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(b, _consts[90])) = i
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	C = Fn4500(m, c+12, 0, 9021579, c)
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
	Fn18199(m, 0, j)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4986(m, G)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	Fn18199(m, 0, 8531792)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = Fn17080(m, 360)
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
	Fn21587(m, d, o, v, l1, l4)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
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
	w = Fn17198(m, c, e)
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
	N = Fn21583(m, d, w, e, 3, l4)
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
	Fn21585(m, d)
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
	V = Fn21598(m, l0, c, l3, l4)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	X = Fn17194(m, c)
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
	Fn21585(m, d)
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
	Fn21585(m, d)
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
func Fn21665(m *base.Module, l0 int32, l1 int32) {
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
	Fn18197(m, f)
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
	l = Fn710(m, g, k)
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
	Fn693(m, n, p, 0, q, o)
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
	Fn18197(m, h)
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
	t = Fn19709(m, 0, c+16, W, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[90])) = I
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
	Fn19708(m, t)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[90])) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < R {
		goto h
	}
	v = e - 24
	m.StepsLeft = b - 1
	Fn4702(m, v)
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
	Fn692(m, j, j)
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
	Fn4525(m, s, 8532929, s)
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
	Fn18205(m, h, 8423153)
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
	Fn18205(m, h, 8998289)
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
func Fn21750(m *base.Module, l0 int32, l1 int32) {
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
	Fn18197(m, h)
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
	J = Fn724(m, f, d+4, d, o)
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
	Fn693(m, t, w, 0, u, v)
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
	U = Fn21733(m, d+12, S, T)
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
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[101]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+Y<<1)+uint32(_consts[102]))))
	g = b&31 + Z<<2
f:
	z = 1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g<<(uint(z)%32))+uint32(_consts[102]))))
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
	Fn692(m, n, 2)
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
	P = Fn717(m, i, d+8, p)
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
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[102]))))
	g = b&31 + W<<2
	goto f
n:
	if uint32(b) < 56320 {
		goto z
	}
	y = 0
A:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+y)+uint32(_consts[102]))))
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
	*(*int32)(unsafe.Add(a, _consts[90])) = 1
	m.StepsLeft = c - 1
	Fn18199(m, 0, 8452068)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
}
func Fn21854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, d, D, q, E, h, F, e, r, G, s, f, c, t, i int32
	var u, j, v, H, w, x, I, y, z, k, A, l, B, J, n, K int32
	var L, N, o, O, g int32
	_ = K
	p = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(l6)))
	if p < D {
		g = p
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if q&17 != 0 {
		h = 0
		goto b
	}
	if q&2 != 0 {
		h = l1 + 6
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = E
b:
	if 5 <= l3 {
		goto c
	}
d:
	J = 65533
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(J)
	n = 0
	m.StepsLeft = b - 1
	K = Fn17191(m, l1, l2+l3, n, d+14, n, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if N&1 != 0 {
		goto f
	}
	g = l3 + 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
g:
	o = 0
	if base.B2i32(l == o)|(base.B2i32(l4 == o)|base.B2i32(l3 < 64)) == o {
		goto h
	}
i:
	g = l3
	goto a
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = 1
	r = h + l2<<(uint(e)%32)
	G = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	s = e
	f = r + 8
	c = G
	t = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(i) <= 127 {
		goto k
	}
	y = c
l:
	z = 0
	k = z
	A = y
	l = z
m:
	B = f + 2
	if uint32(B) < uint32(r+l3<<(uint(e)%32)) {
		s = k
		f = B
		c = A
		t = l
		goto j
	}
	if k&255 == 0 {
		goto g
	}
	goto d
k:
	if i == 46 {
		goto n
	}
	j = 0
	v = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[103]))))
	H = base.B2i32(j <= v)
	if j <= v {
		goto o
	}
	w = j
p:
	if H|base.B2i32(F&2 == 0) != 0 {
		k = w
		A = c
		l = t
		goto m
	}
	x = c
q:
	I = 65533
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(I)
	y = x
	goto l
n:
	u = c | 512
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = u
	x = u
	goto q
o:
	w = s
	goto p
e:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	g = n
	goto a
h:
	O = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = O | 2
	goto i
}
func Fn21903(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>18)&63)+uint32(_consts[104]))))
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>12)&63)+uint32(_consts[104]))))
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&63)+uint32(_consts[104]))))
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j&63)+uint32(_consts[104]))))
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
func Fn21905(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn21912(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = 55506112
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
	s = int32(*(*int8)(unsafe.Add(b, uint32(g-r*q)+uint32(_consts[105]))))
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
func Fn21919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var i, v, f, e, a, c, j, k, g, l, n, o, h, p, q, r int32
	var s, t, u int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = i + v
	e = i
	a = l2
a:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c = e
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(uint32(f) <= uint32(c))|base.B2i32(uint32(l2+l3<<2-8) <= uint32(a)) != 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	k = c + 1
	if base.B2i32(j != 61)|base.B2i32(uint32(f) <= uint32(k)) != 0 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	l = 2
	n = *(*int32)(unsafe.Add(b, uint32(g<<(uint(l)%32))+uint32(_consts[106])))
	o = 0
	h = c + l
	if base.B2i32(n < o)|base.B2i32(uint32(f) <= uint32(h)) == o {
		goto e
	}
	if base.B2i32(g != 13)|base.B2i32(uint32(f) <= uint32(h)) == 0 {
		goto f
	}
	if g == 10 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(a))) = 61
	e = h
	a = a + 8
	goto a
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f - c
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = d
	return (a - l2) >> 2
d:
	*(*int32)(unsafe.Add(b, uint32(a))) = j
	e = k
	a = a + 4
	goto a
e:
	p = c + 3
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	r = *(*int32)(unsafe.Add(b, uint32(q<<2)+uint32(_consts[106])))
	if !(0 <= r) {
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = q
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
		*(*int32)(unsafe.Add(b, uint32(a))) = 61
		e = p
		a = a + 12
		goto a
	}
	s = 4
	*(*int32)(unsafe.Add(b, uint32(a))) = r | n<<(uint(s)%32)
	e = p
	a = a + s
	goto a
f:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	u = c + 3
	if t == 10 {
		c = u
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = t
	e = u
	a = a + 4
	goto a
}
func Fn21977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(r)%32))+uint32(_consts[107]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(h<<(uint(r)%32))+uint32(_consts[108]))))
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
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[109]))))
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
func Fn22130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	s = Fn21898(m, l2, c+12, c+8, l1)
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(u)
	j = l + 1
	goto d
g:
	g = 0
	i = 56189456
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
	Fn22145(m, d, 14172, l2)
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
	C = Fn21898(m, l2, c+12, c+8, h)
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
func Fn22188(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, e, k, l, n, A, g, o, p, q, B, r, h, i, f, C int32
	var s, t, u, v, w, D, E, x, c, d, F, y, G, H, I, j int32
	var J, K int32
	z = m.G0
	e = z - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(k) {
		goto e
	}
	if k == 0 {
		goto c
	}
	g = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o != 6 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == 0 {
		goto c
	}
	h = r
g:
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = h + 16
	m.StepsLeft = b - 1
	C = Fn24556(m, f)
	a = m.M
	b = m.StepsLeft
	if i == C {
		goto h
	}
	s = 1
i:
	t = 9
	u = 17
	v = g
	w = s
j:
	m.StepsLeft = b - 1
	Fn693(m, t, w, 0, u, v)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
h:
	if i != 4 {
		goto d
	}
	m.StepsLeft = b - 1
	H = Fn24558(m, f, 8479283, 4)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto d
	}
	j = 56190080
k:
	if j == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = j
	K = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
c:
	E = *(*int32)(unsafe.Add(a, _consts[111]))
	x = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	c = Fn24556(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5034(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	y = d + 16
	if c != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c+y))) = uint8(G)
	goto b
e:
	l = 1
	n = 0
	m.StepsLeft = b - 1
	Fn692(m, n, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		t = l
		u = n
		v = 0
		w = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
f:
	p = 1
	if o == p {
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn710(m, g, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if q != 0 {
		h = q
		goto g
	}
	s = p
	goto i
m:
	base.MemoryCopy(m, y, x, c)
	goto n
d:
	m.StepsLeft = b - 1
	I = Fn22132(m, f, i)
	a = m.M
	b = m.StepsLeft
	j = I
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	m.StepsLeft = b - 1
	Fn700(m, 1, 8604213, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22266(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var k, r, d, l, n, o, f, e, p, g, j, s, t, u, q, h int32
	var i, v, w, x, a int32
	if l1 == 56177744 {
		goto c
	}
	v = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	m.StepsLeft = b - 1
	w = Fn22245(m, l0+16, v, l1)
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
	p = int32(*(*uint8)(unsafe.Add(c, uint32(o&63)+uint32(_consts[113]))))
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
func Fn22332(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn4560(m)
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
	r = Fn4606(m, h, c)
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
	x = Fn4606(m, w, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn4440(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn4649(m, z, 1)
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
	E = Fn4606(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d-4)))
	G = *(*int32)(unsafe.Add(a, _consts[114]))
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
	K = Fn4606(m, J, c)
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
	Fn691(m)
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
func Fn22433(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn133(m, s, t, e, 8604879, 11, i, e, e, e)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[13]))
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
	G = Fn740(m, l1, F, 5, b, 0)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4702(m, b)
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
	Fn4986(m, L)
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
	Fn691(m)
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
	Fn4525(m, h, 8777378, h)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = c - 1
	Fn4702(m, i)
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
func Fn22507(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	f = Fn3212(m, h, 8, s)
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
	d = Fn5034(m, c&-8+24)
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
	A = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn22509(m, l0)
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
	I = *(*int32)(unsafe.Add(a, _consts[13]))
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	J = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	K = Fn547(m, J, 0, 9022616, e)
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
func Fn22648(m *base.Module, l0 int32, l1 int32) {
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
	au = Fn730(m, at, 8627461, d+16)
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
	ax = *(*int32)(unsafe.Add(b, _consts[117]))
	m.StepsLeft = a - 1
	ay = Fn547(m, ax, 0, 8716173, d)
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
func Fn22653(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn4563(m, v+1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4626(m, f, j, 303)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn4560(m)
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
	N = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	Fn22290(m, N, 8718528, 7, f, c+16)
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
	Fn691(m)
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
	D = Fn4560(m)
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
	Fn749(m, c+32, 8632313, 3, c)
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
	Fn749(m, o, 8659847, 3, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn4606(m, k, o)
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
func Fn22677(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn5034(m, (I-int32(uint32(J^-1)>>30)&1)<<4+112)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(64))
	f = c - -64
	m.StepsLeft = b - 1
	Fn4411(m, f, l0)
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
	Fn4559(m, c, D, 14574, D)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[118]))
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
	F = Fn4556(m, l0+44, 8639874, 7)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto m
	}
	n = 0
n:
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = *(*int32)(unsafe.Add(a, _consts[118]))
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
	ah = Fn22635(m, c, l1+-64)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn23052(m *base.Module, l0 int32, l1 int32) {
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
	K = Fn730(m, J, 8807546, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == -1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[119]))
	if t != 0 {
		goto f
	}
	u = 57623824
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
	x = 8975421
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
	S = Fn24442(m, s)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	m.StepsLeft = b - 1
	U = Fn24442(m, T)
	a = m.M
	b = m.StepsLeft
	if S-U != 0 {
		goto c
	}
	D = 0
	m.StepsLeft = b - 1
	c = Fn23190(m, l, w, D, 2, D)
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
	P = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ae = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Q = Fn24442(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn24442(m, p)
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
	i = Fn5034(m, h&-8+24)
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
	Fn4986(m, c)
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
func Fn23111(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn730(m, r, 9027411, d+-32)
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
	A = Fn24564(m, l, 8975494)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		o = k
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn1448(m, l)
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
	D = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	E = Fn547(m, D, 0, 8497091, d+-48)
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
	x = *(*int32)(unsafe.Add(a, _consts[120]))
	j = 0
	m.StepsLeft = b - 1
	y = Fn547(m, x, j, 8461540, j)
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
	e = Fn3214(m, o+16, 8808683, f, f, f)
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
	Fn23108(m, i, p, 0, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4702(m, q)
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
	I = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	J = Fn547(m, I, 0, 8666820, c)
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
func Fn23209(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn730(m, l, 8627461, c)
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
	p = Fn4560(m)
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
	Fn759(m, l1, 8983830, 12)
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
	Fn759(m, l1, 8399539, 8)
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
	Fn759(m, l1, 8464352, 8)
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
	Fn759(m, l1, 8626509, 5)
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
	Fn759(m, l1, 8764289, 9)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Fn759(m, l1, 8674750, 7)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	Fn759(m, l1, 8803844, 6)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = a - 1
	Fn759(m, l1, 8624589, 7)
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
	Fn759(m, l1, 8983843, 14)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
o:
	D = *(*int32)(unsafe.Add(b, _consts[1]))
	E = *(*int32)(unsafe.Add(b, uint32(D)+84))
	m.StepsLeft = a - 1
	Fn757(m, l1, E)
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
func Fn23219(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn4560(m)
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
	K = Fn4594(m, I, J, d)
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10715036
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn691(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4525(m, j, 8462118, j)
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
	s = *(*int32)(unsafe.Add(a, _consts[122]))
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
func Fn23568(m *base.Module) int32 {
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if s != 10 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[124]))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if u != 7 {
		goto c
	}
	j = d + 4
	m.StepsLeft = b - 1
	Fn23569(m, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 8
	w = *(*int32)(unsafe.Add(a, _consts[124]))
	m.StepsLeft = b - 1
	Fn1933(m, d+k, w+k, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn1942(m, y)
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
	h = Fn5039(m, c, 1, e, 24)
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
	J = *(*int32)(unsafe.Add(a, _consts[25]))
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
	f = Fn5034(m, e&-8+24)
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
func Fn23573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, g, f, q, e, d, r, h, s, t, i, j, u, v int32
	var w, x, y, z, k, A, B, C, D, l, E, F, G, H, I, J int32
	var K, n int32
	o = m.G0
	c = o - 32
	m.G0 = c
	m.StepsLeft = a - 1
	Fn23571(m, c+28)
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
	d = Fn5034(m, e&120+24)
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
	j = Fn1917(m, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn1918(m, j, c+24, g, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto i
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if C&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)))
	l = D - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4986(m, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn23574(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	G = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn1912(m, G)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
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
	Fn23574(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn1912(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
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
	Fn23564(m, d, c+8)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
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
	Fn4986(m, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(b, uint32(c)+24))
	f = B
	goto d
}
func Fn24068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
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
				C = Fn2141(m, B^-1, j, 1)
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
				G = Fn2141(m, F^k, j, n)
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
				K = Fn2141(m, J^-1, r, 1)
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
				P = Fn2141(m, O^s, r, u)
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
func Fn24069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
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
				E = Fn2141(m, D^-1, j, 1)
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
				I = Fn2141(m, H^k, j, n)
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
				N = Fn2141(m, L^-1, q, 1)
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
				R = Fn2141(m, Q^r, q, t)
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
func Fn24160(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, af, y, a9, ba, bb, bc, z, bd, be, bf, ag, bg, bh, bi, bj int64
	var bk, ah, bl, bm, bn, bo, ai, bp, bq, br, bs, bt, aj, bu, bv, bw int64
	var A, bx, ak, B, al, by, bz, am, an, bA, C, n, ao, bB, bC, u int32
	var ap, bD, f, D, aq, ar, bE, bF, E, o, e, p, v, as, bG, at int32
	var bH, F, j, au, G, k, bI, bJ, av, aw, i, H, I, J, K, ax int32
	var q, ay, az, bK, aA, L, aB, aC, r, c, N, O, aD, aE, bL, aF int32
	var aG, g, P, Q, R, bM, bN, aH, S, w, T, U, aI, aJ, aK, V int32
	var aL, s, aM, aN, bO, aO, aP, aQ, W, d, l, aR, bP, aS, aT, h int32
	var X, Y, Z, bQ, bR, aU, aa, x, ab, ac, aV, aW, aX, ad, aY, t int32
	var aZ, a0, bS, a1, a2, a3, a4, bT, ae, a5, bU, a6, bV, a7 int32
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(a8) <= uint64(l1) {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ak = base.I32_wrap_i64(l1)
	B = bx + ak<<4
	al = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if al != 0 {
		goto u
	}
	if l2 != 0 {
		goto a
	}
v:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	if bz != 1 {
		goto a
	}
	am = 0
w:
	an = 0
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if bA == an {
		f = an
		goto f
	}
	C = 8
	n = l0 + C
	m.StepsLeft = b - 1
	ao = Fn24054(m, l0, l1, C, n)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	m.StepsLeft = b - 1
	bC = Fn24028(m, bB, 0, C, n)
	a = m.M
	b = m.StepsLeft
	u = bC
y:
	if u == 0 {
		a7 = -1
		goto g
	}
	ap = 0
	m.StepsLeft = b - 1
	af = Fn24140(m, l0, u, ap, ap)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto h
	}
	if base.B2i32(af < 0)|base.B2i32(l1 == af) != 0 {
		f = u
		goto f
	}
	if n != 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return -1
t:
	A = l0 + 8
	if A != 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return -1
B:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = 18
	goto C
g:
	m.StepsLeft = b
	return a7
a:
	a4 = ak << 4
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = *(*int32)(unsafe.Add(a, uint32(a4+bT)+4))
	if ae != 0 {
		goto D
	}
E:
	a5 = 0
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a6 = bU + a4
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a5
	m.StepsLeft = b - 1
	Fn23997(m, a6)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto h
	}
	a7 = a5
	goto g
u:
	if l2 != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if by&2 == 0 {
		goto v
	}
	am = 1
	goto w
f:
	if am == 0 {
		o = 0
		goto i
	}
	D = 0
	aq = l0 + 8
	m.StepsLeft = b - 1
	ar = Fn24054(m, l0, l1, D, aq)
	a = m.M
	b = m.StepsLeft
	if ar == D {
		goto F
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	m.StepsLeft = b - 1
	bF = Fn24028(m, bE, 0, D, aq)
	a = m.M
	b = m.StepsLeft
	E = bF
G:
	if E != 0 {
		o = E
		goto i
	}
	m.StepsLeft = b
	return -1
x:
	u = 0
	goto y
h:
	m.StepsLeft = b
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 10
	goto A
i:
	if f == 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	p = 0
	v = l0 + 8
	if base.B2i32(base.B2i32(e == p)|base.B2i32(f == p) == p)&base.B2i32(0 <= l1) == p {
		goto H
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if bG == 0 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	y = Fn24105(m, f, e+20)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = base.I64_rem_u_s(y, base.I64_extend_i32_u(j))
	au = F + base.I32_wrap_i64(a9)<<2
	G = *(*int32)(unsafe.Add(a, uint32(au)))
	if G != 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	i = Fn24568(m, 40)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i
	bc = *(*int64)(unsafe.Add(a, uint32(e)+8))
	z = bc + 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	H = 0
	if base.B2i32(j == H)|(base.B2i32(base.F64_gt(base.F64_convert_i64_u(z), base.F64_mul(base.F64_convert_i32_u(j), float64(0.75))) == H)|base.B2i32(j < H)) != 0 {
		L = i
		goto l
	}
	I = j << 1
	m.StepsLeft = b - 1
	J = Fn24570(m, I, 4)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto M
	}
	if base.B2i32(z == 0) == 0 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Fn24569(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	L = i
l:
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = l1
	r = 1
b:
	if r != 0 {
		goto j
	}
	m.StepsLeft = b
	return -1
F:
	E = 0
	goto G
j:
	if o == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	N = l0 + 8
	O = 0
	if o != 0 {
		goto P
	}
	aD = O
Q:
	if aD == 0 {
		goto R
	}
	bf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if bf == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ag = Fn24105(m, o, c+20)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	bh = base.I64_rem_u_s(ag, bg)
	aF = bL + base.I32_wrap_i64(bh)<<2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == 0 {
		goto d
	}
	P = aG
	R = O
	g = P
	Q = R
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if bi != ag {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	bN = Fn24549(m, o, bM)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto m
	}
	bj = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if bj == -1 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -1
n:
	W = 1
o:
	if W != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	l = 0
	if f != 0 {
		goto U
	}
	aR = l
V:
	if aR == 0 {
		goto W
	}
	bo = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if bo == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ai = Fn24105(m, f, d+20)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	bq = base.I64_rem_u_s(ai, bp)
	aS = bP + base.I32_wrap_i64(bq)<<2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == 0 {
		goto e
	}
	X = aT
	Z = l
	h = X
	Y = Z
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int64)(unsafe.Add(a, uint32(h)+32))
	if br != ai {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	bR = Fn24549(m, f, bQ)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		goto p
	}
	bs = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if bs == -1 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = -1
c:
	m.StepsLeft = b
	return -1
H:
	as = 0
	m.StepsLeft = b - 1
	Fn23970(m, v, 18, as)
	a = m.M
	b = m.StepsLeft
	r = as
	goto b
k:
	aC = 0
	m.StepsLeft = b - 1
	Fn23970(m, v, 14, aC)
	a = m.M
	b = m.StepsLeft
	r = aC
	goto b
I:
	m.StepsLeft = b - 1
	at = Fn24570(m, 256, 4)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn24569(m, bH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 256
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at
	goto J
M:
	aB = 0
	m.StepsLeft = b - 1
	Fn23970(m, v, 14, aB)
	a = m.M
	b = m.StepsLeft
	r = aB
	goto b
K:
	k = G
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int64)(unsafe.Add(a, uint32(k)+32))
	if ba != y {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	bJ = Fn24549(m, f, bI)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto q
	}
	bb = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if bb == -1 {
		L = k
		goto l
	}
	av = 0
	m.StepsLeft = b - 1
	Fn23970(m, v, 10, av)
	a = m.M
	b = m.StepsLeft
	r = av
	goto b
q:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aw != 0 {
		k = aw
		goto Z
	}
	goto L
N:
	K = p
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(F+K<<2)))
	if ax != 0 {
		goto ab
	}
ac:
	aA = K + 1
	if aA != j {
		K = aA
		goto aa
	}
	goto O
ab:
	q = ax
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)+24))
	bd = *(*int64)(unsafe.Add(a, uint32(q)+32))
	be = base.I64_rem_u_s(bd, base.I64_extend_i32_u(I))
	az = J + base.I32_wrap_i64(be)<<2
	bK = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bK
	*(*int32)(unsafe.Add(a, uint32(az))) = q
	if ay != 0 {
		q = ay
		goto ad
	}
	goto ac
P:
	aD = c
	goto Q
R:
	aE = 0
	m.StepsLeft = b - 1
	Fn23970(m, N, 18, aE)
	a = m.M
	b = m.StepsLeft
	W = aE
	goto o
r:
	W = 0
	goto o
d:
	m.StepsLeft = b - 1
	Fn23970(m, N, 9, 0)
	a = m.M
	b = m.StepsLeft
	goto r
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aQ != 0 {
		P = aQ
		R = g
		g = P
		Q = R
		goto S
	}
	goto d
T:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if Q != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH
af:
	m.StepsLeft = b - 1
	Fn24569(m, g)
	a = m.M
	b = m.StepsLeft
	bk = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ah = bk - 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(uint32(S) < 257)|base.B2i32(base.F64_lt(base.F64_convert_i64_u(ah), base.F64_mul(base.F64_convert_i32_u(S), float64(0.01))) == 0) != 0 {
		goto n
	}
	w = int32(uint32(S) >> 1)
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if w != T {
		goto ag
	}
ah:
	aP = 1
ai:
	if aP != 0 {
		goto n
	}
	goto r
ae:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = aH
	goto af
ag:
	m.StepsLeft = b - 1
	U = Fn24570(m, w, 4)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto aj
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = 0
	bl = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(T == aK)|base.B2i32(bl == 0) == aK {
		goto ak
	}
al:
	m.StepsLeft = b - 1
	Fn24569(m, aJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	goto ah
aj:
	aI = 0
	m.StepsLeft = b - 1
	Fn23970(m, N, 14, aI)
	a = m.M
	b = m.StepsLeft
	aP = aI
	goto ai
ak:
	V = O
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aJ+V<<2)))
	if aL != 0 {
		goto an
	}
ao:
	aO = V + 1
	if aO != T {
		V = aO
		goto am
	}
	goto al
an:
	s = aL
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bm = *(*int64)(unsafe.Add(a, uint32(s)+32))
	bn = base.I64_rem_u_s(bm, base.I64_extend_i32_u(w))
	aN = U + base.I32_wrap_i64(bn)<<2
	bO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = bO
	*(*int32)(unsafe.Add(a, uint32(aN))) = s
	if aM != 0 {
		s = aM
		goto ap
	}
	goto ao
U:
	aR = d
	goto V
W:
	m.StepsLeft = b - 1
	Fn23970(m, l, 18, 0)
	a = m.M
	b = m.StepsLeft
	goto c
s:
	goto c
e:
	m.StepsLeft = b - 1
	Fn23970(m, l, 9, 0)
	a = m.M
	b = m.StepsLeft
	goto s
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if a3 != 0 {
		X = a3
		Z = h
		h = X
		Y = Z
		goto X
	}
	goto e
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if Y != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU
ar:
	m.StepsLeft = b - 1
	Fn24569(m, h)
	a = m.M
	b = m.StepsLeft
	bt = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aj = bt - 1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(uint32(aa) < 257)|base.B2i32(base.F64_lt(base.F64_convert_i64_u(aj), base.F64_mul(base.F64_convert_i32_u(aa), float64(0.01))) == 0) != 0 {
		goto c
	}
	x = int32(uint32(aa) >> 1)
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if x != ab {
		goto as
	}
at:
	a2 = 1
au:
	if a2 != 0 {
		goto c
	}
	goto s
aq:
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = aU
	goto ar
as:
	m.StepsLeft = b - 1
	ac = Fn24570(m, x, 4)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto av
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = 0
	bu = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(ab == aX)|base.B2i32(bu == 0) == aX {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	Fn24569(m, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	goto at
av:
	aV = 0
	m.StepsLeft = b - 1
	Fn23970(m, l, 14, aV)
	a = m.M
	b = m.StepsLeft
	a2 = aV
	goto au
aw:
	ad = l
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aW+ad<<2)))
	if aY != 0 {
		goto az
	}
aA:
	a1 = ad + 1
	if a1 != ab {
		ad = a1
		goto ay
	}
	goto ax
az:
	t = aY
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bv = *(*int64)(unsafe.Add(a, uint32(t)+32))
	bw = base.I64_rem_u_s(bv, base.I64_extend_i32_u(x))
	a0 = ac + base.I32_wrap_i64(bw)<<2
	bS = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = bS
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	if aZ != 0 {
		t = aZ
		goto aB
	}
	goto aA
D:
	m.StepsLeft = b - 1
	Fn24049(m, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn24569(m, ae)
	a = m.M
	b = m.StepsLeft
	goto E
}
func Fn24168(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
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
	u = 15655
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
	b = Fn24568(m, 112)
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
	v = 15653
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
	G = Fn24556(m, l3)
	a = m.M
	c = m.StepsLeft
	p = G + 1
	m.StepsLeft = c - 1
	i = Fn24568(m, p)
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
	Fn2623(m, b+52)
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
	B = Fn24556(m, A)
	a = m.M
	c = m.StepsLeft
	if B != 0 {
		goto F
	}
G:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+96))
	m.StepsLeft = c - 1
	Fn24569(m, I)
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
func Fn24240(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, q, r, s, h, f, t, u, v, w, x, y, i, j int32
	var k, g, z, A, l, B, d, C, D, E, F, G, H, e, I, J int32
	var K, L, N int32
	var n int64
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	m.StepsLeft = c - 1
	q = Fn730(m, p, 8617469, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s-32)))
	if h != 0 {
		goto d
	}
e:
	m.StepsLeft = c - 1
	Fn4529(m, 8461934, 0)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if u == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	n = Fn24139(m, f, w, 0)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 <= n {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f != 0 {
		goto f
	}
	goto e
g:
	m.StepsLeft = c - 1
	Fn705(m, 1)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if C != 0 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn4703(m, d+8)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if I != 0 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn4703(m, e+8)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 4
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = b + 27
	j = b + 20
	k = 0
	m.StepsLeft = c - 1
	g = Fn24054(m, f, n, y, k)
	a = m.M
	c = m.StepsLeft
	if g == k {
		goto n
	}
	if i != 0 {
		goto o
	}
p:
	if j != 0 {
		goto q
	}
r:
	l = 0
s:
	if 0 <= l {
		goto j
	}
	goto i
n:
	l = -1
	goto s
o:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(z)
	goto p
q:
	A = *(*int32)(unsafe.Add(a, uint32(g)+72))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	goto r
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	m.StepsLeft = c - 1
	Fn799(m, d, D)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto l
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	Fn799(m, e, J)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24352(m *base.Module, l0 int32, l1 int32) int32 {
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
		*(*int32)(unsafe.Add(a, _consts[31])) = h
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
			t = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[125])))
			*(*int32)(unsafe.Add(a, uint32(l1+24))) = t
			g = f
		}
	}
	m.G0 = b - -64
	m.StepsLeft = e
	return g
}
func Fn24375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn24369(m, l0, (l3^h)&1, l1, b)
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
			t = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[126])))
			*(*int32)(unsafe.Add(a, uint32(l2+24))) = t
			g = f
		}
	}
	m.G0 = b - -64
	m.StepsLeft = e
	return g
}
func Fn24637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, g, p, c, q, r, s, t, u, v, d, w, x, y int32
	var h, z, e, A, B, C, D, i, E, F, f, G, H, I, J, K int32
	var L, N, O, j, P, k, Q int32
	_, _ = w, G
	if l3 != 0 {
		goto h
	}
	if l4&1 != 0 {
		goto i
	}
	if l4&2 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, l7)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	k = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524550, k, k)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, l7)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8721944)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 786690, j, j)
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
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8721944)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
i:
	if l2 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l2)+92))
	if o&61440 != 0 {
		goto d
	}
	g = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn8895(m, p, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		d = g
		goto e
	}
	if l5 != 0 {
		goto k
	}
l:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	u = Fn7178(m, 5999, l0, 8823660, c, l2, t, 5987, l0+16)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = base.B2i32(0 < u)
e:
	m.StepsLeft = a - 1
	w = Fn6331(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return d
k:
	m.StepsLeft = a - 1
	r = Fn7190(m, l0+16, l5, l6)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		d = g
		goto e
	}
	goto l
j:
	if l2 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l2)+92))
	if y&61440 != 0 {
		goto d
	}
	h = 0
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn8895(m, z, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		f = h
		goto f
	}
	if l5 != 0 {
		goto m
	}
g:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = 0
	m.StepsLeft = a - 1
	E = Fn7178(m, 6000, l0, 8824325, e, l2, D, i, i)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = base.B2i32(0 < E)
f:
	m.StepsLeft = a - 1
	G = Fn6331(m, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return f
m:
	m.StepsLeft = a - 1
	B = Fn7190(m, l0+16, l5, l6)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		f = h
		goto f
	}
	goto g
	goto g
}
func Fn24640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, o, d, p, q, r, s, t, u, e, v, w, i, x, f, y int32
	var z, A, B, j, C, D, g, E, F, G, c, H, I, J, K, k int32
	var L, N, O, P, Q, R, l, S, T, U, n, V int32
	_, _, _, _ = v, E, I, O
	if l3 != 0 {
		goto e
	}
	if l4&1 != 0 {
		goto f
	}
	if l4&2 != 0 {
		goto g
	}
	if l4&132 != 0 {
		goto h
	}
e:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, l7)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524550, n, n)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8721944)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 786690, l, l)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	if l2 == 0 {
		goto b
	}
	h = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn8895(m, o, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		e = h
		goto c
	}
	if l5 != 0 {
		goto i
	}
j:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	t = Fn7178(m, 6002, l0, 8823676, d, l2, s, 5987, l0+16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = base.B2i32(0 < t)
c:
	m.StepsLeft = a - 1
	v = Fn6331(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	q = Fn7190(m, l0+16, l5, l6)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		e = h
		goto c
	}
	goto j
g:
	if l2 == 0 {
		goto b
	}
	i = 0
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn8895(m, x, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		g = i
		goto d
	}
	if l5 != 0 {
		goto k
	}
l:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	j = 0
	m.StepsLeft = a - 1
	C = Fn7178(m, 6003, l0, 8824340, f, l2, B, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = base.B2i32(0 < C)
d:
	m.StepsLeft = a - 1
	E = Fn6331(m, f)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return g
k:
	m.StepsLeft = a - 1
	z = Fn7190(m, l0+16, l5, l6)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		g = i
		goto d
	}
	goto l
h:
	if l2 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn8895(m, G, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = 0
	m.StepsLeft = a - 1
	L = Fn7178(m, 6004, l0, 8845524, c, l2, K, k, k)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn6331(m, c)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(0 < L)
m:
	m.StepsLeft = a - 1
	I = Fn6331(m, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn24649(m *base.Module, l0 int32, l1 int32) {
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
	Fn693(m, q, s, 0, p, r)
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
	K = Fn1163(m, e+12, f)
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
	Fn692(m, n, n)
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
	Fn4525(m, u, l1, u)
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
	j = 8688539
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
	Fn1170(m, T, c, d)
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
func Fn24778(m *base.Module, l0 int32, l1 int32, l2 int64) {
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
	Fn18197(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if w == 8 {
		goto c
	}
	i = 0
d:
	m.StepsLeft = b - 1
	y = Fn731(m, v, i, 8627353, c)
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
	Fn18197(m, k)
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
	*(*int32)(unsafe.Add(a, _consts[90])) = L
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
	Fn700(m, j, 8751105, 0)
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
	Fn4525(m, n, 8558016, n)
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
	Fn18205(m, k, 8778058)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn24824(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	V = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	z = *(*int32)(unsafe.Add(a, _consts[128]))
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
	Fn691(m)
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
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	if x != 0 {
		goto m
	}
n:
	y = 0
	m.StepsLeft = b - 1
	Fn4525(m, y, 8462118, y)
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
	T = *(*int32)(unsafe.Add(a, _consts[122]))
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
	ac = Fn24442(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ad = Fn24442(m, q)
	a = m.M
	b = m.StepsLeft
	if ac == ad {
		goto e
	}
	k = g
	l = h
d:
	m.StepsLeft = b - 1
	ae = Fn24442(m, l)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	ag = Fn24442(m, af)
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[129]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[129]))))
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
	Fn757(m, l1, c)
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
	Fn23207(m, f, j)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	an = Fn4592(m, am, c, j)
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
func Fn24850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4701(m, K)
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
	y = Fn4742(m, c)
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
	Fn4718(m, 18)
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
