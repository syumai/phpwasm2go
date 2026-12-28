package p108

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p102"
	"unsafe"
)

func Fn159(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, P, c, l, v, w, n, Q, R, x, S, y, T, g, h, o int32
	var p, i, d, j, k, e, f, U, V, z, W, X, A, q, B, C int32
	var D, E, F, Y, r, Z, G, aa, H, ab, ac, ad, I, J, K, L int32
	var s, t, ae, N, O int32
	_ = ac
	u = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == u {
		goto d
	}
	E = v
e:
	F = 2
	Y = *(*int32)(unsafe.Add(a, uint32(l1+l<<(uint(F)%32))))
	if Y != F {
		goto f
	}
	J = E
g:
	K = 4
	L = J
	s = l<<2 - K
	t = l1 + K
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if s == 0 {
		goto a
	}
	N = 4
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if O != 0 {
		L = O
		s = s - N
		t = t + N
		goto h
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if n&1 != 0 {
		goto i
	}
	x = n
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if S == 1 {
		goto k
	}
	y = 57528468
l:
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	g = 2
	h = x + T<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	o = h + l<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	p = 57528272
	i = o
	d = h
	j = u
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(p)))
	if k == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32, int32))(m, c+8, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A != 0 {
		goto n
	}
	q = d
	B = j
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == 0 {
		p = k
		d = q
		j = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	p = k
	i = i + 4
	d = q
	j = 1
	goto c
i:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+n)))
	x = R
	goto j
k:
	y = 57528472
	goto l
p:
	if j == 0 {
		goto q
	}
r:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 3 {
		goto a
	}
	E = D
	goto e
m:
	e = o
	f = i - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(e) {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	z = 4
	e = e + z
	f = f - z
	goto s
b:
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	q = d + 4
	B = 1
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	goto r
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Z == 1 {
		goto t
	}
	G = r + 60
u:
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	H = 4
	ab = *(*int32)(unsafe.Add(a, uint32(r)+44))
	ac = 57623836
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l0+aa<<(uint(H)%32)+ab<<(uint(H)%32)+32))) = ad
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 2 {
		goto a
	}
	J = I
	goto g
t:
	G = l0 + 28
	goto u
}
func Fn189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, F, d, g, G, p, q, H, r, I, s, J, K, t, L, l int32
	var f, i, N, u, v, n, o, w, x, O, P, y, j, z, k, A int32
	var Q, R, S, T, U, V, e, W, X, Y, Z, B, C, D, aa, E int32
	var ab, c int32
	h = 0
	F = m.G0
	d = F - 32
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g&8388608 == h {
		goto h
	}
	if l1 == 0 {
		goto f
	}
	if g&16 == 0 {
		goto g
	}
i:
	q = 0
	m.StepsLeft = b - 1
	Fn4517(m, 2, 8928500, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	c = q
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
b:
	if l2 == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 == W {
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if X != 1 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	m.StepsLeft = b - 1
	Fn4517(m, 2, 8928782, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	c = 0
	goto a
g:
	l = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f == 0 {
		e = l
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i == f {
		e = l
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if N&1 != 0 {
		goto j
	}
	y = i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(j == f)
	if j == f {
		k = z
		goto e
	}
	if j != 0 {
		y = j
		goto k
	}
	k = z
e:
	A = k
l:
	if A != 0 {
		e = l
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = R
	m.StepsLeft = b - 1
	Fn4517(m, 2, 8928865, d+16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	c = 0
	goto a
m:
	if g&131072 == 0 {
		e = h
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if K == 0 {
		e = h
		goto b
	}
	t = 0
	m.StepsLeft = b - 1
	Fn4517(m, 2, 8928340, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	c = t
	goto a
f:
	r = 1
	if g&16 != 0 {
		e = r
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if I == 0 {
		e = r
		goto b
	}
	s = 0
	m.StepsLeft = b - 1
	Fn4517(m, 2, 8928659, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	c = s
	goto a
n:
	if p == 0 {
		goto m
	}
	goto f
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = G & 536870912
	if l1 == 0 {
		goto n
	}
	if g&16 != 0 {
		goto i
	}
	if p == 0 {
		e = h
		goto b
	}
	goto g
c:
	m.StepsLeft = b
	return 0
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if u == 0 {
		goto o
	}
	v = u + 1
	n = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = v - 1
	w = 0
	x = base.B2i32(o != w)
	if o == w {
		k = x
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+288))
	P = *(*int32)(unsafe.Add(a, uint32(O+n)))
	if P != f {
		v = o
		n = n + 4
		goto p
	}
	k = x
	goto e
o:
	A = 0
	goto l
d:
	B = 1
	if e == 0 {
		c = B
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 == C {
		c = B
		goto a
	}
	if C == 0 {
		goto q
	}
	E = 0
	m.StepsLeft = b - 1
	Fn4517(m, 2, 8928576, E)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	c = E
	goto a
q:
	D = 0
	m.StepsLeft = b - 1
	Fn4517(m, 2, 8928415, D)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	c = D
	goto a
}
func Fn293(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, I, c, v, J, w, K, k, d, L, N, g, O, x, y, l int32
	var n, z, A, P, Q, B, h, C, i, D, R, o, E, S, p, q int32
	var r, s, t, T, U, V, W, e, X, Y, Z, aa, ab, F, G, ac int32
	var ad, ae, u, af, H, ag, ah int32
	var j int64
	f = 0
	I = m.G0
	c = I - 32
	m.G0 = c
	v = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != v {
		goto f
	}
	k = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 8 {
		goto g
	}
	o = d
h:
	E = 1
	if o == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = 3
	q = E
	r = k
	s = S + 16
	t = 0
d:
	m.StepsLeft = b - 1
	Fn691(m, p, q, s, t, r)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	if U != 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if X == 2 {
		goto k
	}
l:
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn4523(m, Z, 8786320, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
f:
	w = 1
	m.StepsLeft = b - 1
	Fn690(m, w, w)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		p = v
		q = f
		r = f
		s = f
		t = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	if d == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	g = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if g == d {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if O&1 != 0 {
		goto m
	}
	B = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(h == d)
	if h == d {
		i = C
		goto c
	}
	if h != 0 {
		B = h
		goto n
	}
	i = C
c:
	D = i
o:
	if D != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	o = R
	goto h
m:
	x = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if x == 0 {
		goto p
	}
	y = x + 1
	l = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = y - 1
	z = 0
	A = base.B2i32(n != z)
	if n == z {
		i = A
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+288))
	Q = *(*int32)(unsafe.Add(a, uint32(P+l)))
	if Q != d {
		y = n
		l = l + 4
		goto q
	}
	i = A
	goto c
p:
	D = 0
	goto o
i:
	p = 9
	q = E
	r = k
	s = f
	t = 18
	goto d
j:
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn4523(m, V, 8421322, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
r:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+184))
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = F
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	if G != 0 {
		goto s
	}
t:
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = ac
	*(*int32)(unsafe.Add(a, _consts[7])) = e
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	af = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	if H&65280 != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn288(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if Y == 0 {
		goto r
	}
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(G)+180)) = F
	goto t
u:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
	goto v
}
func Fn415(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, u, v, k, w, l, x, y, f, z, A, n, B, g, C, D int32
	var o, E, d, F, G, p, H, I, J, K, L, j, N, q, h, O int32
	var P, r, i, Q, R, s, e, S, T, t, U, V, W int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if u&1 == 0 {
		goto j
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if L == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	q = N - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	if q != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn24566(m, j)
	a = m.M
	b = m.StepsLeft
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h == 0 {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if O&64 != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	r = P - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn24566(m, h)
	a = m.M
	b = m.StepsLeft
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i == 0 {
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Q&64 != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	s = R - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn24566(m, i)
	a = m.M
	b = m.StepsLeft
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e == 0 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&64 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	t = T - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4616(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if V&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	l = w - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4699(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if z&64 != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	n = A - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4984(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if C&64 != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	o = D - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4984(m, g)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&64 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4616(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn24566(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
k:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn452(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, x, g, y, e, z, l, A, B, C, d, D, E int32
	var F, n, G, o, H, I, J, i, p, K, j, L, f, N, q, r int32
	var s, O, k, t, P, h, Q int32
	var R int64
	u = m.G0
	c = u - 32
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	w = Fn728(m, v, 8627448, c+16)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g < 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if z&1 == 0 {
		goto c
	}
	l = 0
	m.StepsLeft = b - 1
	Fn4523(m, l, 8695769, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8972748, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
c:
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+27)))
	if C&2 != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(I) <= uint32(g) {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(p) <= uint32(g) {
		goto h
	}
	f = e + g<<4 + 48
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q&65280 == 0 {
		h = f
		goto d
	}
	if q&255 == 10 {
		goto j
	}
	k = f
k:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
	h = k
d:
	R = *(*int64)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l1))) = R
	goto a
f:
	m.StepsLeft = b - 1
	d = Fn3245(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8400692, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	if n&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
l:
	m.StepsLeft = b - 1
	Fn24566(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8580964, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(i)+60))
	j = 4
	L = *(*int32)(unsafe.Add(a, uint32(i)+44))
	f = e + K<<(uint(j)%32) + L<<(uint(j)%32) + (g-p)<<(uint(j)%32) + 48
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = r + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if O == 0 {
		h = s
		goto d
	}
	k = s
	goto k
}
func Fn605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, c, f, g, h, i, j, b, k int32
	e = l0
	m.StepsLeft = d - 1
	c = Fn595(m, 20)
	a = m.M
	d = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = d
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	if l1 != 0 {
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
		switch h + -64 {
		case 0:
			b = l1 + 20
		case 1:
			b = l1 + 20
		default:
			b = l1 + 4
		}
	} else {
		if l2 != 0 {
			i = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
			switch i + -64 {
			case 0:
				b = l2 + 20
			case 1:
				b = l2 + 20
			default:
				b = l2 + 4
			}
		} else {
			if l3 == 0 {
				b = 57623088
			} else {
				j = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
				switch j + -64 {
				case 0:
					b = l3 + 20
				case 1:
					b = l3 + 20
				default:
					b = l3 + 4
				}
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	m.StepsLeft = d
	return c
}
func Fn931(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, w, e, f, h, b, l, i, x, j, n, y, o, z, A int32
	var p, q, r, s, B, t, u, C, D, E, F, v, g, G int32
	k = base.I32_div_u_s(l1+2, int32(3))
	m.StepsLeft = c - 1
	d = Fn5035(m, k, 4, 24)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k << 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = l0
	f = l1
	h = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		b = h + d
		if 3 <= uint32(f) {
			l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			i = 2
			x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(i)%32)))+uint32(_consts[9]))))
			*(*uint8)(unsafe.Add(a, uint32(b+16))) = uint8(x)
			j = 4
			n = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l<<(uint(j)%32)&48|int32(uint32(n)>>(uint(j)%32)))+uint32(_consts[9]))))
			*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(y)
			o = int32(*(*uint8)(unsafe.Add(a, uint32(e+i))))
			z = int32(*(*uint8)(unsafe.Add(a, uint32(o&63)+uint32(_consts[9]))))
			*(*uint8)(unsafe.Add(a, uint32(b+19))) = uint8(z)
			A = int32(*(*uint8)(unsafe.Add(a, uint32(n<<(uint(i)%32)&60|int32(uint32(o)>>6))+uint32(_consts[9]))))
			*(*uint8)(unsafe.Add(a, uint32(b+18))) = uint8(A)
			p = 3
			e = e + p
			f = f - p
			h = h + j
			continue
		}
		break
		break
	}
	q = b + 16
	if f == 0 {
		g = q
	} else {
		r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		s = 2
		B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(s)%32)))+uint32(_consts[9]))))
		*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(B)
		t = r << 4 & 48
		if f == s {
			u = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
			C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>4)|t)+uint32(_consts[9]))))
			*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(C)
			D = int32(*(*uint8)(unsafe.Add(a, uint32(u<<2&60)+uint32(_consts[9]))))
			*(*uint8)(unsafe.Add(a, uint32(b+18))) = uint8(D)
			E = 61
			*(*uint8)(unsafe.Add(a, uint32(b+19))) = uint8(E)
			g = b + 20
		} else {
			F = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[9]))))
			*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(F)
			v = 61
			*(*uint8)(unsafe.Add(a, uint32(b+18))) = uint8(v)
			*(*uint8)(unsafe.Add(a, uint32(b+19))) = uint8(v)
			g = b + 20
		}
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g - (d + 16)
	m.StepsLeft = c
	return d
}
func Fn1228(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, y, c, o, z, p, A, h, B, C, q, r, D, s, t, u int32
	var v, E, i, F, d, j, G, H, I, J, K, L, e, N, w, k int32
	var O, P, Q, R, S, T, U, V, W, X, Y, x, f, g, Z, aa int32
	var ab, ac, ad, ae, l, af int32
	_, _ = K, X
	n = 0
	y = m.G0
	c = y - 48
	m.G0 = c
	o = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != o {
		goto f
	}
	h = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto g
	}
	q = 1
	m.StepsLeft = b - 1
	r = Fn708(m, h, q)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if r != 0 {
		i = r
		goto c
	}
	s = 9
	t = h
	u = q
	v = 4
h:
	m.StepsLeft = b - 1
	Fn691(m, s, u, 0, v, t)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	j = i + 16
	m.StepsLeft = b - 1
	Fn1011(m, j, F, c+44, c+40, c+36, c+32, c+28)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if 0 < I {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if w != 0 {
		x = w
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if k == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if O == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn993(m, k, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn993(m, Q, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	U = Fn1076(m, S, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = U
j:
	f = x
	g = 1
b:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn1005(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4984(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4984(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l-8))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l-16))) = f
	*(*int32)(unsafe.Add(a, uint32(l-12))) = 2
	goto d
f:
	p = 1
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		s = o
		t = n
		u = n
		v = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	i = C
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	K = Fn545(m, J, 0, 8985112, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e == 0 {
		f = e
		g = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn1000(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = e
	g = d
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	X = Fn545(m, W, 0, 8985467, c+16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = k
	g = d
	goto b
}
func Fn1449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, c, q, r, C, D, E, F, s, t, k, l, G, H, u, f int32
	var I, d, v, J, g, w, K, h, n, L, o, N, O, P, Q, i int32
	var e, R, x, y, S, j, T, z, U, V, W, A, X, Y, Z, p int32
	B = m.G0
	c = B - 4128
	m.G0 = c
	if l2 != 0 {
		goto h
	}
i:
	if l0 != 0 {
		goto j
	}
k:
	p = 0
c:
	m.G0 = c + 4128
	m.StepsLeft = a
	return p
h:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	goto i
j:
	q = 0
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if base.B2i32(l1 == q)|base.B2i32(r == 46)|base.B2i32(r == 47) == q {
		goto l
	}
m:
	m.StepsLeft = a - 1
	D = Fn1450(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = D
	goto c
n:
	F = *(*int32)(unsafe.Add(b, _consts[6]))
	if base.B2i32(F != 0) == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, _consts[11]))
	if s != 0 {
		goto o
	}
	t = 57623824
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(t)))
	if k == 0 {
		goto q
	}
	l = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if l != 0 {
		goto r
	}
s:
	t = k + 32
	goto p
l:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if C != 0 {
		goto n
	}
	goto m
a:
	m.StepsLeft = a
	return 0
d:
	e = i
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if R == 0 {
		goto e
	}
	x = 58
	m.StepsLeft = a - 1
	y = Fn24545(m, e, x)
	b = m.M
	a = m.StepsLeft
	S = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if S == x {
		goto u
	}
	j = 0
v:
	if j != 0 {
		goto w
	}
	z = 0
x:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	m.StepsLeft = a - 1
	U = Fn903(m, c+32, 4096, 8517196, c+16)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if 4096 <= U {
		goto y
	}
f:
	m.StepsLeft = a - 1
	A = Fn1450(m, c+32, l2)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if A == 0 {
		e = z
		goto t
	}
	m.StepsLeft = a - 1
	Fn4984(m, i)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = A
	goto c
b:
	m.StepsLeft = a - 1
	P = Fn5041(m, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = P
	goto d
g:
	if f == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(f)+12))
	d = I
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto A
	}
	v = d - 1
	J = int32(*(*uint8)(unsafe.Add(b, uint32(f+15+d))))
	if J != 47 {
		d = v
		goto z
	}
	g = v
B:
	if g == 0 {
		goto b
	}
	w = f + 16
	K = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if K == 91 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	n = Fn5032(m, h+d+1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h != 0 {
		goto C
	}
D:
	o = n + h
	N = 58
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(N)
	if g != 0 {
		goto E
	}
F:
	O = 0
	*(*uint8)(unsafe.Add(b, uint32(o+d))) = uint8(O)
	i = n
	goto d
o:
	u = s
G:
	f = u
	goto g
H:
	H = *(*int32)(unsafe.Add(b, uint32(l)+104))
	u = H
	goto G
q:
	f = 0
	goto g
r:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if G != 1 {
		goto H
	}
	goto s
A:
	g = -1
	goto B
C:
	base.MemoryCopy(m, n, l1, h)
	goto D
E:
	base.MemoryCopy(m, o+1, w, g)
	goto F
e:
	m.StepsLeft = a - 1
	Fn4984(m, i)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto k
u:
	j = y
	goto v
w:
	T = 0
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(T)
	z = j + 1
	goto x
y:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4096
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	Fn24279(m, 0, 8, 8799243, c)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1549(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, W, c, C, D, X, q, Y, Z, E, F, aa, r, ab, G, H int32
	var I, ac, s, t, u, v, ad, k, d, w, f, x, J, K, ae, y int32
	var l, L, g, z, N, O, af, h, A, n, P, Q, R, S, T, U int32
	var V, i, o, p, ag, ah, ai, aj, ak, e, al, am, an, j, ao, ap int32
	var aq, ar int64
	B = 0
	W = m.G0
	c = W - 112
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-3) <= 4294967293 {
		goto g
	}
	q = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 6 {
		goto h
	}
	E = 1
	m.StepsLeft = b - 1
	F = Fn708(m, q, E)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if F != 0 {
		r = F
		goto c
	}
	s = 9
	t = q
	u = 4
	v = E
d:
	m.StepsLeft = b - 1
	Fn691(m, s, v, 0, u, t)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	m.G0 = c + 112
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = -1167088121787636991
	d = c + 20
	w = r + 16
	f = *(*int32)(unsafe.Add(a, uint32(r)+12))
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	J = 3
	K = x + f<<(uint(J)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ae + base.B2i32(uint32(K) < uint32(x)) + int32(uint32(f)>>29)
	y = int32(uint32(x)>>(uint(J)%32)) & 63
	l = 64 - y
	if uint32(f) < uint32(l) {
		goto i
	}
	L = c + 48
	if l != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn1553(m, d, L)
	a = m.M
	b = m.StepsLeft
	g = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(g+63) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1553(m, d, w+g)
	a = m.M
	b = m.StepsLeft
	g = g - -64
	goto l
n:
	k = base.B2i32(I != 0)
	goto b
o:
	k = 0
	goto b
g:
	D = 1
	m.StepsLeft = b - 1
	Fn690(m, D, 2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		s = D
		t = B
		u = 0
		v = B
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	if C == 1 {
		k = 0
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ab - 2 {
	case 0:
		goto o
	case 1:
		k = 1
		goto b
	default:
	}
	G = 2
	H = l0 - -64
	m.StepsLeft = b - 1
	I = Fn712(m, H, G)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if I != 2 {
		goto n
	}
	s = 9
	t = H
	u = G
	v = 2
	goto d
h:
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Z
	goto c
p:
	af = m.G0
	h = af - 16
	m.G0 = h
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	n = 16711935
	P = 8
	Q = 24
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = base.I32_rotr(A&n, P) | base.I32_rotr(A, Q)&n
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = base.I32_rotr(R&n, P) | base.I32_rotr(R, Q)&n
	S = 56
	T = int32(uint32(A)>>3) & 63
	if uint32(T) < uint32(S) {
		goto q
	}
	U = 120
r:
	m.StepsLeft = b - 1
	Fn1550(m, d, 9700592, U-T)
	a = m.M
	b = m.StepsLeft
	V = 8
	m.StepsLeft = b - 1
	Fn1550(m, d, h+V, V)
	a = m.M
	b = m.StepsLeft
	i = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 20 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn24538(m, d, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + 16
	if k != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	j = Fn5012(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 171798691840
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	m.StepsLeft = b - 1
	Fn4540(m, j+16, c, 20)
	a = m.M
	b = m.StepsLeft
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(j+56))) = uint8(ap)
	goto e
f:
	O = f - z
	if O != 0 {
		goto v
	}
w:
	goto p
i:
	z = 0
	N = y
	goto f
j:
	base.MemoryCopy(m, y+L, w, l)
	goto k
m:
	z = g
	N = 0
	goto f
v:
	base.MemoryCopy(m, d+N+28, w+z, O)
	goto w
q:
	U = S
	goto r
t:
	o = c + i
	p = d + i
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	*(*uint8)(unsafe.Add(a, uint32(o+1))) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = int32(uint32(ai) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(o+2))) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*uint8)(unsafe.Add(a, uint32(o+3))) = uint8(ak)
	i = i + 4
	goto s
u:
	m.StepsLeft = b - 1
	e = Fn5009(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aq = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ar
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = an
	goto e
}
func Fn1581(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, G, l, H, n, g, I, J, o, p, K, q, r, s, t, L int32
	var h, u, v, N, d, c, O, w, e, f, i, x, y, z, A, j int32
	var B, C, D, E, P, Q, F, R, S int32
	k = 1
	G = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if G != k {
		goto d
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if I == 6 {
		goto e
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn708(m, g, o)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p != 0 {
		h = p
		goto b
	}
	q = o
	r = 9
	s = g
	t = 4
f:
	m.StepsLeft = a - 1
	Fn691(m, r, q, 0, t, s)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	u = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if u&1 != 0 {
		goto g
	}
	d = int32(uint32(u) >> 1)
	m.StepsLeft = a - 1
	c = Fn5032(m, d&2147483640+24)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	w = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	e = w
	f = h + 17
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == d {
		goto i
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(f-1))))
	x = i & 223
	y = x - 65 ^ (x - 71)
	z = 31
	if int32(uint32(y)>>(uint(z)%32))|(i^48-10)>>(uint(z)%32) == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	j = A & 223
	B = j - 65 ^ (j - 71)
	C = 31
	if int32(uint32(B)>>(uint(C)%32))|(A^48-10)>>(uint(C)%32) == 0 {
		goto c
	}
	D = 16
	E = 31
	P = j + B>>(uint(E)%32)&217 - D | (y>>(uint(E)%32)&9+i)<<4
	*(*uint8)(unsafe.Add(b, uint32(e+c+D))) = uint8(P)
	e = e + 1
	f = f + 2
	goto h
d:
	l = 1
	m.StepsLeft = a - 1
	Fn690(m, l, l)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		n = 0
		q = n
		r = k
		s = 0
		t = n
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	J = *(*int32)(unsafe.Add(b, uint32(g)))
	h = J
	goto b
g:
	v = 0
	m.StepsLeft = a - 1
	Fn24279(m, v, 2, 8637316, v)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	S = 0
	*(*uint8)(unsafe.Add(b, uint32(d+(c+16)))) = uint8(S)
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn24279(m, F, 2, 8650601, F)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	goto j
}
func Fn1597(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, h, w, l, x, y, z, n, A, o, B, C, i, d, p int32
	var e, j, q, k, r, D, f, E, F, s, G, H, g, I, t, u int32
	var J int32
	v = m.G0
	c = v - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if w == 6 {
		i = l1
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	if l&65280 != 0 {
		goto g
	}
	n = l
h:
	if n&255 == 6 {
		goto i
	}
	m.StepsLeft = b - 1
	o = Fn721(m, c, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		i = c
		d = o
		goto b
	}
	m.StepsLeft = b - 1
	Fn696(m, 1, 4, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	u = c
j:
	m.StepsLeft = b - 1
	Fn4700(m, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
k:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = p
	j = 16
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto m
	}
	if p == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	g = D
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if I&64 != 0 {
		goto n
	}
	t = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	if i != c {
		goto k
	}
	u = i
	goto j
g:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	n = z
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	i = c
	d = A
	goto b
a:
	m.StepsLeft = b
	return
p:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&64 != 0 {
		g = d
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	g = d
	goto c
e:
	goto p
d:
	s = 1
	e = e - s
	j = j + s
	goto l
f:
	if j == 16 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn5032(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	if e != 0 {
		goto q
	}
r:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(f+e+16))) = uint8(F)
	g = f
	goto c
s:
	if k == 0 {
		goto d
	}
	goto f
m:
	q = d + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if 32 < uint32(k) {
		goto f
	}
	if k&59 == 9 {
		goto d
	}
	r = k - 10
	if base.B2i32(22 < uint32(r))|base.B2i32(int32(1)<<(uint(r)%32)&4194311 == 0) != 0 {
		goto s
	}
	goto d
q:
	base.MemoryCopy(m, f+16, q, e)
	goto r
n:
	t = 6
	goto o
}
func Fn1648(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, D, f, o, p, E, i, F, G, q, r, H, g, j, I, J int32
	var s, t, K, k, L, u, v, N, O, P, d, c, Q, l, w, R int32
	var S, T, e, U, h, V, W, X, x, y, z, A, B, C, Y int32
	n = 0
	D = m.G0
	f = D - 256
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto f
	}
	i = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto g
	}
	q = 1
	m.StepsLeft = b - 1
	r = Fn708(m, i, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if r == 0 {
		x = i
		y = q
		goto c
	}
	g = r
h:
	if o == 1 {
		goto i
	}
	j = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 6 {
		goto j
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn708(m, j, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if t == 0 {
		x = j
		y = s
		goto c
	}
	k = t
k:
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	u = k + 16
	v = L
l:
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if N == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1589(m, u, v, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	c = Fn5032(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	l = c + 16
	if d != 0 {
		goto n
	}
o:
	w = l + d
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(T)
	e = l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w-1) <= uint32(e) {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	h = e + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+f))))
	if V == 0 {
		e = h
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(X)
	e = h
	goto d
b:
	m.G0 = f + 256
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn691(m, z, B, 0, C, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
f:
	p = 1
	m.StepsLeft = b - 1
	Fn690(m, p, 2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		z = p
		A = n
		B = n
		C = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	z = 9
	A = x
	B = y
	C = 4
	goto e
g:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	g = G
	goto h
i:
	u = 9035057
	v = 6
	goto l
j:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	k = J
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	O = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	goto b
n:
	base.MemoryCopy(m, l, g+16, d)
	goto o
}
func Fn1770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var Z, c, j, aa, D, k, E, f, l, F, G, ab, n, ac, ad, g int32
	var H, o, I, J, ae, p, q, d, r, af, K, s, L, t, h, N int32
	var O, ag, u, ah, ai, P, i, v, Q, R, aj, w, x, e, ak, S int32
	var y, z, A, B, al, am, T, U, C, V, W, X, Y int32
	Z = m.G0
	c = Z - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto b
	}
	D = c + 31
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k < 0 {
		goto c
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(ad)
	g = k
	H = D
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = H - 1
	I = 10
	J = base.I32_div_u_s(g, I)
	ae = g - J*I | 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ae)
	if 9 < uint32(g) {
		g = J
		H = o
		goto d
	}
	p = o
e:
	q = p
	d = D - p
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r != 0 {
		goto g
	}
	K = c + 19
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s < 0 {
		goto h
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ai)
	P = K
	i = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = P - 1
	Q = 10
	R = base.I32_div_u_s(i, Q)
	aj = i - R*Q | 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aj)
	if 9 < uint32(i) {
		P = v
		i = R
		goto i
	}
	w = v
j:
	x = w
	e = K - w
k:
	if q == x {
		goto l
	}
	ak = base.B2i32(uint32(d) < uint32(e))
	if uint32(d) < uint32(e) {
		goto m
	}
	S = e
n:
	y = q
	z = x
	A = S
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto p
	}
	B = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[14]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[14]))))
	if T == U {
		y = y + B
		z = z + B
		A = A - B
		goto o
	}
	C = T - U
a:
	m.G0 = c + 32
	V = 0 - C
	if V != 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = base.B2i32(uint32(X) < uint32(W)) - base.B2i32(uint32(W) < uint32(X))
r:
	m.StepsLeft = b
	return Y
b:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = j + 16
	d = aa
	goto f
c:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(E)
	f = E - k
	l = c + 30
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 10
	G = base.I32_div_u_s(f, F)
	ab = f - G*F | 48
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ab)
	n = l - 1
	if 9 < uint32(f) {
		f = G
		l = n
		goto s
	}
	ac = 45
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ac)
	p = n
	goto e
g:
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	x = r + 16
	e = af
	goto k
h:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(L)
	t = c + 18
	h = L - s
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 10
	O = base.I32_div_u_s(h, N)
	ag = h - O*N | 48
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ag)
	u = t - 1
	if 9 < uint32(h) {
		t = u
		h = O
		goto t
	}
	ah = 45
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ah)
	w = u
	goto j
l:
	C = 0
	goto a
m:
	S = d
	goto n
p:
	C = base.B2i32(uint32(e) < uint32(d)) - ak
	goto a
q:
	Y = V
	goto r
}
func Fn1941(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, w, n, x, j, y, o, z, A, B, e, C, D, E, p int32
	var F, k, G, c, f, H, I, J, h, K, L, g, N, q, r, s int32
	var t, O, P, l, Q, i, R, u int32
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	o = Fn1939(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	m.StepsLeft = b - 1
	Fn1931(m, d, l0+48, d+12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1940(m, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	if C != 0 {
		goto g
	}
	if e != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	i = Q
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if R&64 != 0 {
		goto i
	}
	u = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	n = 1
	m.StepsLeft = b - 1
	Fn690(m, n, n)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn691(m, 1, j, j, j, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	if e == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	p = E - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
h:
	k = 0
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(e+G)+16)) = uint8(k)
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == k {
		i = k
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(H) <= uint32(f) {
		goto k
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn5037(m, c, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L & -513
	l = h
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	i = l
	goto c
k:
	i = c
	goto c
d:
	m.StepsLeft = b - 1
	g = Fn5032(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(f) < uint32(q) {
		goto l
	}
	r = q
m:
	s = r + 1
	if s != 0 {
		goto n
	}
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O&64 != 0 {
		l = g
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = P - 1
	l = g
	goto e
l:
	r = f
	goto m
n:
	t = 16
	base.MemoryCopy(m, g+t, c+t, s)
	goto o
i:
	u = 6
	goto j
}
func Fn1997(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, l, B, g, C, D, n, o, E, f, p, q, F int32
	var G, h, i, j, k, H, I, J, K, L, N, O, e, r, s, P int32
	var Q, t, R, S, T, U, u, V, W, v, w, X, x, Y, Z, y int32
	var aa, ab, ac int32
	_ = ab
	d = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto e
	}
	g = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto f
	}
	n = 1
	m.StepsLeft = b - 1
	o = Fn708(m, g, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o != 0 {
		f = o
		goto c
	}
	h = g
	i = n
	j = 4
	k = 9
d:
	m.StepsLeft = b - 1
	Fn691(m, k, i, 0, j, h)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if I == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if L&268435539 != 0 {
		goto i
	}
	O = m.G0
	e = O - 16
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	if r == 0 {
		goto j
	}
	u = r
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = 9704868
	m.StepsLeft = b - 1
	V = Fn4589(m, u, f, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.G0 = e + 16
	if V == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	if v == 0 {
		goto m
	}
	y = v
n:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	m.StepsLeft = b - 1
	ab = Fn4592(m, y, f, c+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
e:
	l = 2
	m.StepsLeft = b - 1
	Fn690(m, l, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		h = d
		i = d
		j = d
		k = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	p = 2
	q = l0 - -64
	m.StepsLeft = b - 1
	F = Fn707(m, q, c+12, p, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto g
	}
	h = q
	i = p
	j = d
	k = 1
	goto d
f:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	f = D
	goto c
h:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8649651, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8480386, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	s = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = s
	Q = *(*int32)(unsafe.Add(a, _consts[18]))
	t = 0
	m.StepsLeft = b - 1
	Fn4557(m, s, Q+1, t, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	Fn4624(m, S, 57531880, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[16]))
	u = U
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	m.StepsLeft = b - 1
	w = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = w
	x = 0
	m.StepsLeft = b - 1
	Fn4557(m, w, 8, x, x)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[17]))
	y = Z
	goto n
}
func Fn2236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, O, c, t, u, v, P, Q, w, R, S, T, e, U, V, W int32
	var X, f, j, x, k, y, p, Y, g, Z, z, aa, q, ab, ac, l int32
	var d, ad, A, ae, B, af, ag, ah, ai, C, aj, ak, D, al, E, F int32
	var am, an, G, ao, ap, H, aq, I, J, ar, K, n, r, as, h, at int32
	var L, au, s, av, aw, o, N int32
	_ = ah
	i = 0
	O = m.G0
	c = O - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	t = 16
	if l4 == i {
		f = t
		j = i
		goto b
	}
	u = 8543394
	v = 8436771
	P = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	Q = Fn24553(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	w = Fn4554(m, P, u, Q)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	S = Fn24553(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	T = Fn4554(m, R, v, S)
	a = m.M
	b = m.StepsLeft
	e = T
j:
	if e == 0 {
		f = t
		j = i
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if U == 4 {
		goto k
	}
	m.StepsLeft = b - 1
	W = Fn4713(m, e, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = W
	j = 1
b:
	x = 8389358
	k = c + 44
	if l1 != 0 {
		p = l1
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if y != 0 {
		p = y
		goto e
	}
	l = 0
c:
	d = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto m
	}
	if l2 != 0 {
		goto n
	}
	A = 0
o:
	if l3 != 0 {
		goto p
	}
	B = 0
q:
	if base.B2i32(A != f)&base.B2i32(B != f) == 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	ag = Fn24553(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ah = Fn868(m, d, d, ag)
	a = m.M
	b = m.StepsLeft
	if l2 == 0 {
		goto f
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	C = Fn1403(m, d, 0, ai&1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if C != 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if D != 0 {
		goto u
	}
	E = 0
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	F = 0
	m.StepsLeft = b - 1
	Fn3109(m, F, E, 8, 2, F, 22, 8985438, c+16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	if l3 == 0 {
		goto g
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	G = Fn1403(m, d, 0, an&1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if G != 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if H != 0 {
		goto x
	}
	I = 0
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	J = 0
	m.StepsLeft = b - 1
	Fn3109(m, J, I, 8, 2, J, 22, 8985438, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	K = 8389358
	n = c + 44
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if r != 0 {
		goto z
	}
	o = 0
d:
	d = o
	goto l
i:
	e = 0
	goto j
k:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	f = V
	j = 1
	goto b
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Y = Fn24560(m, p, x)
	a = m.M
	b = m.StepsLeft
	g = Y + p
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Z == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	aa = Fn24548(m, g, x)
	a = m.M
	b = m.StepsLeft
	q = aa + g
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ab != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	l = g
	goto c
A:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	l = z
	goto c
B:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
	l = g
	goto c
C:
	m.G0 = c + 48
	m.StepsLeft = b
	return N
h:
	goto C
m:
	N = 0
	goto h
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = ad
	goto o
p:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = ae
	goto q
r:
	if j != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16
	m.StepsLeft = b - 1
	Fn4517(m, 8192, 8746936, c+32)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto s
D:
	N = -1
	goto h
t:
	m.StepsLeft = b - 1
	Fn1409(m, l0+8, C)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
u:
	al = *(*int32)(unsafe.Add(a, uint32(D)+16))
	E = al
	goto v
w:
	m.StepsLeft = b - 1
	Fn1409(m, l0+24, G)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto g
x:
	aq = *(*int32)(unsafe.Add(a, uint32(H)+16))
	I = aq
	goto y
z:
	m.StepsLeft = b - 1
	as = Fn24560(m, r, K)
	a = m.M
	b = m.StepsLeft
	h = as + r
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if at == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	au = Fn24548(m, h, K)
	a = m.M
	b = m.StepsLeft
	s = au + h
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if av != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	o = h
	goto d
E:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	o = L
	goto d
F:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(n))) = s + 1
	o = h
	goto d
}
func Fn2246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, j, r, s, k, g, l, n, t, u, o, v, w, x, y, z int32
	var A, N, h, e, f, O, B, P, d, C, c, Q, R, S, T, U int32
	var V, p, i, W, X, Y, Z, aa, D, ab, E, ac, F, G, ad, H int32
	var q, I, ae, af, ag, ah, ai, aj, J, ak, al, am, K int32
	L = m.G0
	j = L - 16
	m.G0 = j
	r = 8975453
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s == 0 {
		goto d
	}
	k = l1 + 1
	g = r
	l = 6
	n = s
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(l == t)|(base.B2i32(n != u)|base.B2i32(u == t)) != 0 {
		x = g
		y = n
		goto f
	}
	o = 1
	v = g + o
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if w != 0 {
		k = k + o
		g = v
		l = l - o
		n = w
		goto e
	}
	x = v
	y = 0
f:
	z = x
	A = y
g:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A-N != 0 {
		d = l1
		goto b
	}
	h = l1 + 7
	if l4 == 0 {
		d = h
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn24553(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5032(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	B = f + 16
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(P)
	d = h
b:
	C = 0
	m.StepsLeft = b - 1
	c = Fn5040(m, 1, 84)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	S = Fn2169(m, d, R&-1073741825, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	switch S + 3 {
	case 0, 3:
		goto j
	default:
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	K = C
k:
	m.G0 = j + 16
	m.StepsLeft = b
	return K
d:
	z = r
	A = 0
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	base.MemoryCopy(m, B, h, e)
	goto i
j:
	if l3&1024 != 0 {
		goto c
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(V)
	p = 0
	i = C
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(W) <= uint32(i) {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X+p)))
	m.StepsLeft = b - 1
	Z = Fn1444(m, Y, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto m
	}
n:
	p = p + 4
	i = i + 1
	goto l
c:
	m.StepsLeft = b - 1
	ad = Fn24553(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	H = Fn24541(m, d, 47, ad+1)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto o
	}
	q = d
p:
	m.StepsLeft = b - 1
	I = Fn24553(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = I
	m.StepsLeft = b - 1
	ae = Fn5042(m, q, I)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ae
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ag | 1
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah != 0 {
		goto q
	}
	J = d
r:
	m.StepsLeft = b - 1
	Fn2243(m, c, J, 1, j+12)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	al = Fn3170(m, 9722704, c, 0, l2)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	K = al
	goto k
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if D == 0 {
		goto s
	}
	F = D
t:
	G = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = G + 1
	*(*int32)(unsafe.Add(a, uint32(F+G<<2))) = i
	goto n
s:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	E = Fn5035(m, ab, 4, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = E
	F = E
	goto t
o:
	q = H + 1
	goto p
q:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	J = aj
	goto r
}
func Fn2554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, r, s, i, j, k, e, f, g, t, c, l, b, n, u, o int32
	var p, d, q, v, w, x int32
	_ = u
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = k + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	g = base.I32_extend8_s(f)
	if 0 <= g {
		goto h
	}
	if uint32((g+1)&255) < 130 {
		goto a
	}
	if uint32(e) < uint32(l2) {
		c = g
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	return 3145727
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c & 255
	return 234
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c & 255
	return 202
a:
	return 2097151
c:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = b + -64
	if base.B2i32(62 < uint32(n))&base.B2i32(94 <= uint32((b+95)&255)) != 0 {
		goto b
	}
	u = base.B2i32(uint32(b) < 127)
	if uint32(b) < 127 {
		goto i
	}
	o = -20351
j:
	if uint32(b) < 127 {
		goto k
	}
	p = b
l:
	d = c&255*157 + o + p
	switch d - 1133 {
	case 0:
		goto m
	case 1:
		goto f
	case 2:
		goto n
	default:
	}
	switch d - 1164 {
	case 0:
		goto o
	case 1:
		goto f
	case 2:
		goto p
	default:
	}
	if d == 0 {
		goto b
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	if q == 2097151 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	return w
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = h
	l = t
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == 0 {
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	return j
h:
	return f
b:
	if 0 <= base.I32_extend8_s(b) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 780
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 772
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 780
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 772
	goto e
i:
	o = -20253
	goto j
k:
	p = n
	goto l
}
func Fn3003(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, w, c, x, y, p, l, d, i, z, A, B, q, f, r, s int32
	var C, n, e, t, g, D, E, F, G, h, H, u, I, J, K, L int32
	var N, O, P, Q, v, j, k, R, S, T, U, V int32
	_, _ = P, U
	o = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = o
	l = x
	d = y
	i = o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto f
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	p = f
	l = l - 1
	d = s
	i = r
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if f != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	U = Fn4606(m, T, q, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
d:
	j = e
	k = v
	goto c
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if z&4 != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = B
	f = A
	r = i
	s = d + 24
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch C - 6 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		goto b
	}
h:
	q = i
	f = p
	r = i + 1
	s = d + 16
	goto i
k:
	m.StepsLeft = b - 1
	J = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn3003(m, L, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	P = Fn4590(m, O, f, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
j:
	n = 6
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t&64 != 0 {
		v = n
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch g {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if t&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	h = Fn5032(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	u = h + 16
	if g != 0 {
		goto o
	}
p:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(u+g))) = uint8(I)
	j = h
	k = 262
	goto c
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	F = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[20])))
	j = F
	k = n
	goto c
l:
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	j = D
	k = n
	goto c
n:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
	v = 262
	goto d
a:
	m.StepsLeft = b
	return
o:
	base.MemoryCopy(m, u, e+16, g)
	goto p
g:
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn747(m, l1, f+16, R, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3048(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, U, c, V, v, W, g, X, w, x, Y, y, h, z, Z, aa int32
	var A, k, ab, ac, B, ad, ae, l, n, o, C, D, E, F, af, d int32
	var G, i, ag, H, p, e, q, f, r, I, ah, ai, s, J, K, L int32
	var t, u, aj, ak, al, am, an, ao, N, ap, aq, O, ar, P, Q, R int32
	var S, T, as, at, au, av int32
	j = 0
	U = m.G0
	c = U - 16
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != 2 {
		goto h
	}
	g = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X != 6 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y != 0 {
		h = y
		goto c
	}
	A = 0
j:
	k = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 4 {
		goto k
	}
	B = 2
	m.StepsLeft = b - 1
	ad = Fn715(m, k, c+12, B)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto d
	}
	l = k
	n = B
	o = 0
e:
	C = l
	D = n
	E = o
	F = 9
l:
	m.StepsLeft = b - 1
	Fn691(m, F, D, 0, E, C)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	d = A + 16
	G = 0
	m.StepsLeft = b - 1
	i = Fn3207(m, d, G, G)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if i == 57120464 {
		goto m
	}
	if i == 0 {
		goto f
	}
n:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	if N == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ap = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, d, 6, c+12, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	v = 2
	m.StepsLeft = b - 1
	Fn690(m, v, v)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		C = j
		D = j
		E = j
		F = 1
		goto l
	}
a:
	m.StepsLeft = b
	return
c:
	z = 16
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	aa = Fn24553(m, h+z)
	a = m.M
	b = m.StepsLeft
	if Z == aa {
		A = h
		goto j
	}
	l = g
	n = 1
	o = z
	goto e
i:
	w = 1
	m.StepsLeft = b - 1
	x = Fn708(m, g, w)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if x != 0 {
		h = x
		goto c
	}
	l = g
	n = w
	o = 16
	goto e
k:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	goto d
p:
	*(*int32)(unsafe.Add(a, _consts[21])) = 52
	P = *(*int32)(unsafe.Add(a, _consts[21]))
	Q = *(*int32)(unsafe.Add(a, _consts[22]))
	if Q == 0 {
		goto q
	}
	S = Q
r:
	if uint32(P) <= 76 {
		goto s
	}
	T = 0
t:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[23]))))
	at = *(*int32)(unsafe.Add(a, uint32(S)+20))
	m.StepsLeft = b - 1
	au = Fn24441(m, as+56375288, at)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8527702, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	O = 0
	m.StepsLeft = b - 1
	Fn24279(m, O, 2, 8617050, O)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if H != 0 {
		goto u
	}
	L = d
v:
	t = L
	u = 0
g:
	m.StepsLeft = b - 1
	aj = Fn24439(m, u)
	a = m.M
	b = m.StepsLeft
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	m.StepsLeft = b - 1
	al = Fn24439(m, ak)
	a = m.M
	b = m.StepsLeft
	if aj-al == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	am = Fn1446(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	p = 8975446
	e = d
	q = 6
	f = H
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	I = 0
	if base.B2i32(r == I)|base.B2i32(q == I) != 0 {
		t = e
		u = f
		goto g
	}
	if f != r {
		goto x
	}
y:
	s = 1
	J = e + s
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if K != 0 {
		p = p + s
		e = J
		q = q - s
		f = K
		goto w
	}
	L = J
	goto v
x:
	m.StepsLeft = b - 1
	ah = Fn24439(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ai = Fn24439(m, r)
	a = m.M
	b = m.StepsLeft
	if ah != ai {
		t = e
		u = f
		goto g
	}
	goto y
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
q:
	R = 74433188
	*(*int32)(unsafe.Add(a, _consts[22])) = R
	S = R
	goto r
s:
	T = P
	goto t
}
func Fn3151(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, p, I, h, J, q, r, K, s, i, t, L, N, u, j, v int32
	var O, w, x, P, y, k, Q, R, z, A, B, C, D, c, d, e int32
	var f, S, l, o, T, U, V, W, E, F, X, g, G, Y, Z, aa int32
	var ab, ac, ad, ae, H, af int32
	n = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p&-2 != 2 {
		goto h
	}
	h = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if J != 6 {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, uint32(h)))
	if s != 0 {
		i = s
		goto d
	}
	u = 0
j:
	j = l0 - -64
	v = 16
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if O != 6 {
		goto k
	}
	y = *(*int32)(unsafe.Add(b, uint32(j)))
	if y != 0 {
		k = y
		goto e
	}
	z = 0
l:
	A = 0
	if p == 2 {
		l = A
		goto c
	}
	B = l0 + 80
	C = 9
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if D == C {
		goto m
	}
	if D == 1 {
		l = A
		goto c
	}
	c = B
	d = C
	e = 15
	f = 3
b:
	m.StepsLeft = a - 1
	Fn691(m, d, f, 0, e, c)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	o = u + 16
	m.StepsLeft = a - 1
	Fn3102(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l != 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(b, _consts[25]))
	if E != 0 {
		g = E
		goto f
	}
	m.StepsLeft = a - 1
	F = Fn3215(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[25])) = F
	g = F
f:
	G = 0
	m.StepsLeft = a - 1
	Y = Fn3207(m, o, G, G)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 57120464 {
		goto g
	}
	m.StepsLeft = a - 1
	aa = Fn1446(m, o)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn3103(m, g)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn690(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		c = n
		d = 1
		e = n
		f = n
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	t = 16
	L = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	N = Fn24553(m, i+t)
	b = m.M
	a = m.StepsLeft
	if L == N {
		u = i
		goto j
	}
	c = h
	d = 9
	e = t
	f = 1
	goto b
i:
	q = 1
	m.StepsLeft = a - 1
	r = Fn708(m, h, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if r != 0 {
		i = r
		goto d
	}
	c = h
	d = 9
	e = 16
	f = q
	goto b
e:
	Q = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	R = Fn24553(m, k+16)
	b = m.M
	a = m.StepsLeft
	if Q == R {
		z = k
		goto l
	}
	c = j
	d = 9
	e = v
	f = 2
	goto b
k:
	w = 2
	m.StepsLeft = a - 1
	x = Fn708(m, j, w)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if x != 0 {
		k = x
		goto e
	}
	c = j
	d = 9
	e = v
	f = w
	goto b
m:
	l = B
	goto c
n:
	U = *(*int32)(unsafe.Add(b, _consts[26]))
	m.StepsLeft = a - 1
	V = Fn101(m, l, 8422293, U)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = V
	goto f
g:
	m.StepsLeft = a - 1
	ad = Fn3152(m, o, z+16, 0, g)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto o
	}
	H = 3
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = H
	m.StepsLeft = a - 1
	Fn3103(m, g)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a
	return
o:
	H = 2
	goto p
}
func Fn3283(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, i, c, j, t, u, v, w, d, k, x, l, y, z, e int32
	var n, A, o, B, C, D, E, F, G, H, I, J, K, p, q, L int32
	var N, r, f int32
	var O, h, P float64
	g = 0
	s = m.G0
	i = 16
	c = s - i
	m.G0 = c
	j = l0 & 32
	if l0&i != 0 {
		goto h
	}
i:
	if j == 0 {
		goto f
	}
j:
	m.StepsLeft = b - 1
	h = Fn717(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c))) = h
	if base.F64_ne(h, h) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4700(m, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = P
b:
	f = 1
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
f:
	if l0&64 != 0 {
		goto k
	}
l:
	p = 12
	if l0&p != p {
		f = g
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn710(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q == 2 {
		f = g
		goto c
	}
	m.StepsLeft = b - 1
	Fn4700(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q != 0 {
		goto m
	}
	r = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	goto b
h:
	if j == 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if t != 6 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	v = Fn4774(m, u, c+12, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	switch v - 4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto j
	}
g:
	m.StepsLeft = b - 1
	C = Fn714(m, l1, c+12, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, _consts[15]))
	if G != 0 {
		f = g
		goto c
	}
	goto i
p:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n&64 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	o = A - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto d
	}
	if n&128 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = O
	goto b
o:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	l = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto e
	}
	if k&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto b
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn24566(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
r:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
q:
	m.StepsLeft = b - 1
	Fn4700(m, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto b
k:
	m.StepsLeft = b - 1
	J = Fn709(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	goto l
m:
	r = 3
	goto n
}
func Fn3389(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, w, g, x, d, c, k, y, l, z, A, n, B, C, o, D int32
	var E, F, p, e, G, q, h, H, r, I, s, J, K, t, L, N int32
	var O, P, Q, i, R, u, S, v, T, U, V, f int32
	_ = O
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if x == 6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	O = Fn4748(m, l0+N, j, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if R == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	v = S - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4699(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = V
a:
	m.StepsLeft = b
	return f + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = F + k
	m.StepsLeft = b - 1
	e = Fn5032(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	q = e + 16
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h != 0 {
		goto f
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = H + 1
	if r != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D&E&512 | 22
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + I
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 262
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		f = l1
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	t = K - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		f = l1
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = l1
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + y
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	n = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		f = l1
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		goto j
	}
	f = l1
	goto a
k:
	n = 6
	goto l
b:
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, q, d+16, h)
	goto g
h:
	base.MemoryCopy(m, q+h, c+16, r)
	goto i
}
func Fn3502(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, x, y, c, z, j, A, B, d, C, D, k, E, F, G int32
	var H, r, I, e, f, J, K, g, l, L, s, N, O, t, P, Q int32
	var R, h, S, T, i, n, U, u, V, W, o, X, v, Y, w, Z int32
	var aa, ab int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	x = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if x == 0 {
		goto e
	}
	c = q
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if A == 12 {
		goto g
	}
	d = j
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if C == 0 {
		h = d
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if D == 10 {
		goto i
	}
	e = d
j:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if J == 10 {
		goto k
	}
	g = c
l:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if s&65280 != 0 {
		goto m
	}
n:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	t = O - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Q&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4683(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
a:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if X == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4699(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ab + 28
e:
	m.StepsLeft = b - 1
	Fn3323(m, p, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		c = 57623504
		goto f
	}
b:
	m.StepsLeft = b
	return 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	d = B
	goto h
c:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S == 10 {
		goto p
	}
	i = c
q:
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	if u&65280 == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if E != 0 {
		goto r
	}
	r = k + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if I == 0 {
		h = r
		goto c
	}
	e = r
	goto j
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = b - 1
	Fn3327(m, d, c, 8, int32(uint32(G)>>31))
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	g = K + 8
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	goto n
o:
	m.StepsLeft = b - 1
	Fn4699(m, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
p:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	i = T + 8
	goto q
}
func Fn3558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, l, n, o, p, D, E, f, q, F, g, G, H, h, I, r int32
	var J, s, K, L, N, O, c, t, P, Q, d, R, S, T, u, U int32
	var V, i, v, w, x, W, j, y, X, e, Y, z, Z, aa, k, ab int32
	var A, ac, B, ad, ae, af int32
	var ag int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if p != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3323(m, n, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	f = 57623504
	q = E
h:
	if q&255 == 6 {
		goto i
	}
	m.StepsLeft = b - 1
	g = Fn4722(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g != 0 {
		c = g
		t = g
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if I == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	s = J - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4699(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N&6 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
b:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return af + 56
d:
	P = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	m.StepsLeft = b - 1
	d = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, t, l0+C, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	u = T - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	i = 0
	if base.B2i32(V == i)|base.B2i32(d == i) == i {
		goto j
	}
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ab == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ac - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4699(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
g:
	f = o
	q = p
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	t = F
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v&65280 == 0 {
		e = d
		goto f
	}
	if v&255 == 10 {
		goto l
	}
	j = d
m:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = X + 1
	e = j
f:
	ag = *(*int64)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(z))) = ag
	goto k
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = w + 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if W == 0 {
		e = x
		goto f
	}
	j = x
	goto m
}
func Fn3724(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, y, c, z, l, g, n, A, o, B, C, D, h, p, q, E int32
	var d, r, s, F, G, e, H, I, t, J, i, K, u, L, v, N int32
	var O, P, j, f, Q, R, S, w, T, U, x, V int32
	var W, X, Y int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = k + y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = z - 1
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(n) <= uint32(l) {
		goto d
	}
	o = l
e:
	B = *(*int32)(unsafe.Add(a, uint32(g)+28))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+o*20)+11)))
	if C&6 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + D
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if p == 12 {
		goto f
	}
	d = h
	r = p
g:
	if r&255 == 10 {
		goto h
	}
	m.StepsLeft = b - 1
	e = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	W = *(*int64)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	t = e
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if K == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	v = L - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4699(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return l1 + 28
c:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + P
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Q == 10 {
		goto j
	}
	Y = *(*int64)(unsafe.Add(a, uint32(j)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto a
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if A&64 == 0 {
		goto c
	}
	o = n
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	d = q
	r = E
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	t = G
	goto i
b:
	m.StepsLeft = b
	return 0
j:
	X = *(*int64)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	w = S - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w == 0 {
		goto k
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if U == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = V + 1
	goto a
k:
	m.StepsLeft = b - 1
	Fn5028(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3747(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, e, r, s, t, u, v, i, w, j, x, y, z, A, B int32
	var g, C, D, E, F, G, H, k, I, l, J, K, n, L, N, O int32
	var P, Q, f, R, S, T, U, V int32
	var c, o, h, p float64
	_, _ = P, T
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + q
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch r - 1 {
	case 0:
		goto g
	case 1:
		f = 0
		goto b
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		n = e
		goto d
	default:
	case 8:
		goto k
	}
	m.StepsLeft = b - 1
	Fn3771(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if H == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	l = I - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4699(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return V + 28
b:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	m.StepsLeft = b - 1
	T = Fn4606(m, S, f, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
d:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	P = Fn4590(m, N, O, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = b - 1
	Fn3314(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	f = F
	goto b
j:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto l
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_s(c)
e:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(g)) != 0 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn4710(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = g
	goto b
g:
	m.StepsLeft = b - 1
	Fn4517(m, 8192, 8790993, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[15]))
	if u == 0 {
		n = 57621664
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4699(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
h:
	f = 1
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn4709(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	goto e
m:
	m.StepsLeft = b - 1
	Fn4709(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), o)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto n
	}
	p = h
o:
	g = base.I32_trunc_sat_f64_u(p)
	goto e
n:
	p = base.F64_add(base.F64_ceil(h), o)
	goto o
}
func Fn3799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, f, v, c, w, g, h, x, i, y, z, A, B, j int32
	var C, k, D, E, F, l, n, G, H, I, o, J, K, L, N, O int32
	var p, P, Q, q, R, S, T, U, V, W, X, r, Y, s, Z, e int32
	_ = D
	t = m.G0
	d = t - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = *(*int32)(unsafe.Add(a, uint32(f)+256))
	m.StepsLeft = b - 1
	c = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, f, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	if g != 0 {
		goto f
	}
	h = c
g:
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)+64))
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if n != 0 {
		goto i
	}
	o = l
j:
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[15]))
	if N == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	p = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4422(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+X)+8)) = 0
	e = 1
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
f:
	h = 0
	goto g
h:
	if c != 0 {
		goto m
	}
	j = g
n:
	if j == 0 {
		goto o
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+F)+8)) = 0
	e = 1
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	i = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4683(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	j = B
	goto n
q:
	m.StepsLeft = b - 1
	Fn4422(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
o:
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	k = 0
	m.StepsLeft = b - 1
	D = Fn545(m, k, k, 8533242, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto p
k:
	r = -1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	s = l3 + Y
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+Z)+12)) = r
	e = base.B2i32(K != 0)
	goto b
l:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if V&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4683(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4683(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+U)+8)) = 0
	e = 1
	goto b
i:
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[15]))
	if H != 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+64))
	o = I
	goto j
s:
	m.StepsLeft = b - 1
	Fn4422(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3847(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, v, c, w, x, y, g, i, z, A, q, B, e, j, d, C int32
	var D, k, E, F, G, f, H, I, h, J, K, L, N, O, l, r int32
	var n, P, Q, R, S, s, T, U, o, V, t, W, u, X, Y, Z int32
	var aa int64
	p = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = l0 + x
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if z == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	q = Fn4725(m, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	e = q
	j = q
g:
	d = l0 + y
	C = *(*int32)(unsafe.Add(a, uint32(g)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+36))
	m.StepsLeft = b - 1
	k = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 1, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if O != 15 {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
a:
	if e == 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if R&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	s = S - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if V == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	u = W - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4699(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return Z + 28
f:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	e = p
	j = A
	goto g
b:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	r = w & 3
	if r == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if P&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3322(m, d, l, n, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
h:
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.StepsLeft = b - 1
	f = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, 1, c, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if d == f {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, _consts[15]))
	if N == 0 {
		l = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
	goto a
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if I != 10 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if J != 1 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(f))) = aa
	m.StepsLeft = b - 1
	Fn5028(m, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, I, J, f, K, L, N, q, O, P, Q, R, S, T int32
	var U, V, r, W, X, e, j, s, Y, t, k, u, g, h, Z, v int32
	var aa, ab, w, l, x, n, y, ac, ad, ae, af, ag, ah, d, ai, aj int32
	var ak, z, al, A, am, B, C, i, an, ao, o int32
	var c, D, p, E float64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch F {
	case 0:
		goto n
	case 1:
		goto f
	case 2:
		d = 0
		goto b
	case 3:
		goto o
	default:
	case 5:
		goto p
	case 9:
		goto q
	}
	af = *(*int32)(unsafe.Add(a, _consts[28]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+184))
	m.StepsLeft = b - 1
	Fn4524(m, ag, l1, 3)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
b:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ai&4 != 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = A + (am|d)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == -1 {
		goto d
	}
	i = C + A
	an = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if d == an {
		goto t
	}
g:
	B = i + 12
	goto s
q:
	m.StepsLeft = b - 1
	Fn3314(m, l1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d = ae
	goto b
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if R&64 == 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn4517(m, 8192, 8790993, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if U&64 != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = V - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if r != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4618(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn3316(m, l2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
o:
	d = 1
	goto b
p:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if G&64 == 0 {
		goto w
	}
x:
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto y
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto z
	}
	f = base.I32_trunc_sat_f64_s(c)
i:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(f)) == 0 {
		goto A
	}
B:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if L&64 != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = N - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4618(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
w:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H + 1
	goto x
y:
	m.StepsLeft = b - 1
	Fn4709(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		f = 0
		goto i
	}
a:
	m.StepsLeft = b
	return 0
z:
	m.StepsLeft = b - 1
	Fn4709(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	D = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), D)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto C
	}
	E = p
D:
	f = base.I32_trunc_sat_f64_u(E)
	goto i
C:
	E = base.F64_add(base.F64_ceil(p), D)
	goto D
A:
	m.StepsLeft = b - 1
	Fn4710(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto B
j:
	P = *(*int32)(unsafe.Add(a, _consts[15]))
	if P == 0 {
		d = f
		goto b
	}
	goto c
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S + 1
	goto v
h:
	X = *(*int32)(unsafe.Add(a, _consts[15]))
	if X != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(j+(s|Y)<<2)))
	if t == -1 {
		goto k
	}
	k = t + j
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u == e {
		n = k
		goto l
	}
	g = k
	h = u
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(Z != s) != 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != aa {
		goto m
	}
	m.StepsLeft = b - 1
	ab = Fn24540(m, h+16, e+16, v)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		n = g
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w == -1 {
		goto k
	}
	l = w + j
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x != e {
		g = l
		h = x
		goto E
	}
	n = l
l:
	y = n
F:
	m.StepsLeft = b
	return y
k:
	y = 0
	goto F
G:
	m.StepsLeft = b
	return o
e:
	goto G
d:
	o = 0
	goto e
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aj) <= uint32(d) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = ak + d<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if al != 0 {
		o = z
		goto e
	}
	goto d
t:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ao == 0 {
		o = i
		goto e
	}
	goto g
	goto g
}
func Fn4089(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, e, x, f, n, o, y, p, g, z, A, B, C, h int32
	var D, E, F, i, d, G, H, j, I, J, K, L, k, N, q, r int32
	var O, P, Q, R, s, S, T, l, U, t, V, u, W, X, Y int32
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch n - 8 {
	case 0:
		p = f
		goto e
	case 1:
		goto c
	case 2:
		goto h
	default:
	}
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3317(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3541(m, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if U == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4699(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return Y + 28
g:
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
		goto i
	}
	m.StepsLeft = b - 1
	Fn4082(m, g, i, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	if d == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	s = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	h = Fn4722(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h != 0 {
		i = h
		d = h
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if E&6 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z != 6 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	i = A
	d = 0
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if y != 8 {
		goto c
	}
	p = o + 8
	goto e
a:
	m.StepsLeft = b
	return 0
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if J == 15 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto l
	}
	r = 0
m:
	m.StepsLeft = b - 1
	Fn3655(m, j, r, l1, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 1
	goto d
l:
	N = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if N&33554431 != 0 {
		goto n
	}
	q = 0
o:
	r = q
	goto m
n:
	q = k
	goto o
}
func Fn4094(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, g, z, A, e, o, p, B, C, f, D, q, E, r int32
	var h, F, G, i, H, I, J, j, d, K, L, k, N, O, P, l int32
	var Q, s, t, R, S, T, U, u, V, W, n, X, v, Y, w, Z int32
	var aa, ab int32
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if z == 12 {
		goto g
	}
	e = g
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + o
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if B == 0 {
		goto i
	}
	f = p
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch D - 8 {
	case 0:
		r = e
		goto c
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3541(m, e, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if X == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4699(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return ab + 28
g:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	e = A
	goto h
i:
	m.StepsLeft = b - 1
	Fn3323(m, o, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		f = 57623504
		goto j
	}
a:
	m.StepsLeft = b
	return 0
e:
	K = *(*int32)(unsafe.Add(a, uint32(h)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+36))
	m.StepsLeft = b - 1
	k = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if k != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4092(m, h, j, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	if d == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if T&64 != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	u = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	i = Fn4722(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i != 0 {
		j = i
		d = i
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 0
	goto b
k:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if E != 8 {
		goto l
	}
	r = q + 8
	goto c
n:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	j = G
	d = 0
	goto e
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if O == 15 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto p
	}
	t = 0
q:
	m.StepsLeft = b - 1
	Fn3657(m, k, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 1
	goto f
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if Q&33554431 != 0 {
		goto r
	}
	s = 0
s:
	t = s
	goto q
r:
	s = l
	goto s
}
func Fn4124(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, j, A, B, C, f, D, E, g, F, d, k, l, G, n, H int32
	var I, J, K, e, L, N, o, O, c, P, h, Q, p, R, q, S int32
	var T, U, i, V, r, W, s, X, Y, Z, aa, t, ab, u, v, ac int32
	var w, ad, x, y, ae, af int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if A != 8 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if D == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	g = Fn4722(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == 0 {
		c = 0
		goto b
	}
	d = g
	k = g
h:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = G & 1
	H = *(*int32)(unsafe.Add(a, uint32(l)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+40))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, k, n, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = J ^ n
	if d == 0 {
		c = e
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		c = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	o = N - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		c = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = e
b:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if Q == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	q = R - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4699(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if V == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	s = W - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4699(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
	if Z != 0 {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t != 18 {
		goto j
	}
	if c != 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if ac != 1 {
		x = v
		goto e
	}
	y = v
l:
	m.StepsLeft = b - 1
	ae = Fn3346(m, l0, y)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b
	return ae
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = B & 1
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	d = 0
	k = E
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aa
e:
	m.StepsLeft = b
	return x
m:
	if c == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if ad == 1 {
		y = w
		goto l
	}
	x = w
	goto e
j:
	if t == 34 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto o
	}
	u = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = u
	m.StepsLeft = b
	return l1 + 28
o:
	u = 3
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4130(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, f, A, j, B, k, g, C, D, E, F, h, G, d, l int32
	var n, H, o, I, J, K, L, e, N, O, p, P, c, Q, i, R int32
	var q, S, r, T, U, V, W, s, X, t, u, Y, v, Z, w, x int32
	var aa, ab int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch A - 8 {
	case 0:
		k = f
		goto c
	default:
	case 2:
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = F & 1
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if R == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	r = S - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4699(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
d:
	V = *(*int32)(unsafe.Add(a, _consts[15]))
	if V != 0 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if s != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if Y != 1 {
		w = u
		goto e
	}
	x = u
k:
	m.StepsLeft = b - 1
	aa = Fn3346(m, l0, x)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	m.StepsLeft = b
	return aa
f:
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = H & 1
	I = *(*int32)(unsafe.Add(a, uint32(n)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+40))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, l, o, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	e = K ^ o
	if d == 0 {
		c = e
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 != 0 {
		c = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	p = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = e
	goto a
l:
	m.StepsLeft = b - 1
	h = Fn4722(m, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if h == 0 {
		c = 0
		goto a
	}
	d = h
	l = h
	goto f
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = E & 1
	goto a
c:
	g = l0 + y
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if C != 6 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	d = 0
	l = D
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if B != 8 {
		goto m
	}
	k = j + 8
	goto c
b:
	m.StepsLeft = b
	return 0
h:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return W
e:
	m.StepsLeft = b
	return w
n:
	if c == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if Z == 1 {
		x = v
		goto k
	}
	w = v
	goto e
i:
	if s == 34 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto p
	}
	t = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0+X)+8)) = t
	m.StepsLeft = b
	return l1 + 28
p:
	t = 3
	goto q
j:
	m.StepsLeft = b
	return l1 + 56
o:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4157(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, w, x, y, z, A, B, C, D, e, k, E, l, f, n, F int32
	var o, g, G, p, q, r, H, I, h, s, J, d, i, K, j, L int32
	var N, t, u, O, P, Q, v int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if w&2 != 0 {
		goto d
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if C&16 != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	if o&65280 == 0 {
		goto b
	}
	g = n
f:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if r != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn3323(m, p, l0)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	h = 57623504
	s = I
h:
	if s&255 == 10 {
		goto i
	}
	d = h
j:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if j&65280 != 0 {
		goto k
	}
	t = j
l:
	if t&255 != 4 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u <= O {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
d:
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
e:
	m.StepsLeft = c - 1
	Fn4517(m, 8, 8736709, 0)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	if l&65280 != 0 {
		g = k
		goto f
	}
	goto b
g:
	h = q
	s = r
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	d = J + 8
	goto j
k:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	t = N
	goto l
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1
	goto n
}
func Fn4205(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, n, B, C, D, o, E, p, g, f, F, G, H, I int32
	var J, K, L, N, O, q, P, Q, e, d, R, r, S, i, T, U int32
	var V, W, X, j, Y, Z, k, aa, ab, s, t, u, ac, l, v, ad int32
	var h, ae, w, x, y, af int32
	var ag int64
	_ = K
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = A & -4
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if B != 1 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch C {
	case 0:
		goto i
	case 1:
		goto c
	default:
	}
b:
	m.StepsLeft = b - 1
	q = Fn3321(m, c+20, n, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = Q
	d = q
e:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if R&28 == 0 {
		k = d
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[30]))
	if r == 0 {
		goto j
	}
	i = r
k:
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if i == T {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if U&8 == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+32))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	m.StepsLeft = b - 1
	X = Fn4445(m, W, i)
	a = m.M
	b = m.StepsLeft
	j = X
g:
	if j != 0 {
		k = d
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Y == 8 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3289(m, e, 8401919)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	k = 57623504
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa))) = k
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ab
	y = 12
o:
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = y
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 32
	m.StepsLeft = b
	return af + 28
n:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s&65280 == 0 {
		h = d
		goto h
	}
	if s&255 == 10 {
		goto p
	}
	l = d
q:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ad + 1
	h = l
h:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0+w))) = ag
	x = w
	y = ae
	goto o
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = E + n
	g = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if g == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(p+8)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if F != 0 {
		e = f
		d = g
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if G&33554431 == 0 {
		e = f
		d = g
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	K = Fn4821(m, J, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8583648, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = 1
	if uint32(o) < uint32(D&15-o) {
		goto b
	}
	goto c
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	S = Fn3252(m)
	a = m.M
	b = m.StepsLeft
	i = S
	goto k
l:
	j = 1
	goto g
m:
	j = 0
	goto g
p:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = t + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if ac == 0 {
		h = u
		goto h
	}
	l = u
	goto q
}
func Fn4478(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, f, x, y, k, z, A, l, B, C, c, D, d, E, n, o int32
	var F, G, h, i, H, p, I, q, r, s, J, j, t, K, g, L int32
	var N, e, u, O, v, P, Q, R int32
	var S, T int64
	w = m.G0
	f = w - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+68))
	l = 0
	B = *(*int32)(unsafe.Add(a, uint32(k)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	m.StepsLeft = b - 1
	c = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, k, A, l, l, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if f == c {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q&65280 == 0 {
		g = c
		goto d
	}
	if q&255 == 10 {
		goto g
	}
	j = c
h:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	g = j
d:
	T = *(*int64)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l1))) = T
a:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(N)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u&64 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	v = O - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto c
	}
	if u&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn4475(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.G0 = f + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if n&255 != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o - 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if p&65280 == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	goto a
j:
	S = *(*int64)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l1))) = S
	m.StepsLeft = b - 1
	Fn5028(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = r + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if J == 0 {
		g = s
		goto d
	}
	j = s
	goto h
i:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn4590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, K, r, L, N, h, s, O, t, i, u, d, e, P, j int32
	var Q, k, l, n, v, w, x, o, y, p, z, q, A, f, B, R int32
	var S, T, U, V, W, X, Y, Z, aa, C, D, ab, E, F, g, G int32
	var ac, H, ad, c, ae, af, ag int32
	_, _, _ = L, S, W
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r&12 != 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(h+(s|O)<<2)))
	if t == -1 {
		goto a
	}
	i = t + h
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if u == l1 {
		f = i
		goto d
	}
	d = i
	e = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(P != s) != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != Q {
		goto e
	}
	k = 0
	if j == k {
		p = k
		goto f
	}
	l = e + 16
	n = l1 + 16
	v = j
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w == x {
		goto l
	}
	p = w - x
f:
	if p == 0 {
		f = d
		goto d
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == -1 {
		goto a
	}
	q = z + h
	A = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if A != l1 {
		d = q
		e = A
		goto j
	}
	f = q
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if B != 0 {
		goto m
	}
n:
	c = f
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	m.StepsLeft = b
	return c
g:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	K = Fn4539(m, l1+16, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	goto h
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if Y&64 == 0 {
		goto p
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C + D
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab + D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = C * 24
	g = E + F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = E + (G|ac)<<2
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	c = g
	goto o
a:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(U) < uint32(V) {
		goto b
	}
	m.StepsLeft = b - 1
	W = Fn4593(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto b
r:
	m.StepsLeft = b - 1
	S = Fn4571(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	goto a
i:
	if r&8 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	L = Fn4570(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
l:
	o = 1
	y = v - o
	if y != 0 {
		l = l + o
		n = n + o
		v = y
		goto k
	}
	p = k
	goto f
m:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto n
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa & -17
	goto q
}
func Fn4735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, d, L, N, b, O, P, e, Q, R, q, r, i, s, S, j int32
	var t, u, T, v, n, o, U, V, W, w, X, Y, Z, aa, ab, x int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, y, f, g, an, ao int32
	var z, A, k, B, ap, l, C, D, aq, E, p, F, ar, as, at, au int32
	var h int32
	var G, av, aw, H, I, ax, ay, J float64
	var az, aA, aB int64
	K = m.G0
	d = K - 48
	m.G0 = d
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L == 10 {
		goto p
	}
	b = l1
q:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O == 10 {
		goto r
	}
	e = l2
s:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	q = Q | R<<4&240
	switch q - 68 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	switch q - 84 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		n = 2
	}
h:
	o = n
x:
	switch o {
	case 0:
		h = o
		goto d
	case 1:
		goto i
	default:
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if U != 8 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	w = *(*int32)(unsafe.Add(a, uint32(W)+92))
	if w == 0 {
		goto j
	}
	m.StepsLeft = c - 1
	X = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, 4, l0, b, e)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto e
	}
k:
	h = 0
d:
	m.G0 = d + 48
	m.StepsLeft = c
	return h
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = N + 8
	goto q
r:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = P + 8
	goto s
i:
	if l0 != b {
		goto y
	}
z:
	at = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = c - 1
	Fn4523(m, at, 8565752, 0)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = -1
	goto d
f:
	o = 1
	goto x
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	n = 0
	goto h
b:
	v = 5
	goto l
u:
	H = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(H, float64(0)) != 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(T), H)
	goto b
v:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == 0 {
		goto f
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(aw, base.F64_convert_i32_s(u))
	goto b
w:
	G = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(G, float64(0)) != 0 {
		goto f
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(av, G)
	goto b
t:
	r = 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	switch i + r {
	case 0:
		goto A
	case 1:
		n = r
		goto h
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	j = S
B:
	t = base.I32_div_s(j, i)
	if j == t*i {
		goto C
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(j), base.F64_convert_i32_s(i))
	goto b
A:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != -2147483648 {
		j = s
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4746794007248502784
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	v = 4
	goto l
e:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ae&254 == 4 {
		goto D
	}
	m.StepsLeft = c - 1
	ag = Fn4728(m, b, d+16)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto E
	}
F:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ai&254 == 4 {
		goto G
	}
	m.StepsLeft = c - 1
	ak = Fn4728(m, e, d)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != -1 {
		goto m
	}
E:
	m.StepsLeft = c - 1
	Fn4729(m, 8976533, b, e)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = -1
	if l0 == b {
		h = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = y
	goto d
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Z != 8 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	x = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	if x == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	ac = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 4, l0, b, e)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto k
	}
	goto e
a:
	m.StepsLeft = c
	return 0
m:
	f = d + 32
	g = d + 16
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	z = an | ao<<4&240
	switch z - 68 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	switch z - 84 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		p = 2
	}
n:
	F = p
L:
	if F != 0 {
		goto i
	}
	if l0 == b {
		goto M
	}
N:
	as = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	aB = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	goto k
D:
	az = *(*int64)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = az
	goto F
G:
	aA = *(*int64)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(d))) = aA
	goto m
g:
	F = 1
	goto L
o:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	p = 0
	goto n
c:
	E = 5
	goto o
I:
	J = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(J, float64(0)) != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_div(base.F64_convert_i32_s(aq), J)
	goto c
J:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D == 0 {
		goto g
	}
	ay = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_div(ay, base.F64_convert_i32_s(D))
	goto c
K:
	I = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(I, float64(0)) != 0 {
		goto g
	}
	ax = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_div(ax, I)
	goto c
H:
	A = 1
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	switch k + A {
	case 0:
		goto O
	case 1:
		p = A
		goto n
	default:
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	l = ap
P:
	C = base.I32_div_s(l, k)
	if l == C*k {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_div(base.F64_convert_i32_s(l), base.F64_convert_i32_s(k))
	goto c
O:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B != -2147483648 {
		l = B
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 4746794007248502784
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	E = 4
	goto o
M:
	m.StepsLeft = c - 1
	Fn4700(m, l0)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto N
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto z
}
func Fn4787(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, H, b, t, I, J, u, v, K, L, w, N, x, j, O, f int32
	var y, z, A, B, P, Q, R, S, k, T, l, n, o, C, D, E int32
	var p, F, q, d int32
	var G int64
	var r, U, V, W, g, s, h, i float64
	e = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	t = l0 + 16
	I = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if 57 < I {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = 0
	m.StepsLeft = c - 1
	v = Fn4706(m, t, J, b+20, b+8, u, b+28, u)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	if v == 0 {
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	if 57 < L {
		goto a
	}
	w = 16
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = 0
	m.StepsLeft = c - 1
	j = Fn4706(m, l1+w, N, b+w, b, x, b+24, x)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if j == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if base.B2i32(f == 0)|base.B2i32(f != y) != 0 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+8))
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(base.F64_sub(r, U), float64(0)) != 0 {
		goto c
	}
	if base.B2i32(f == 1)&base.F64_gt(r, float64(9.007199254740991e+15)) != 0 {
		goto a
	}
	if f != -1 {
		goto c
	}
	if base.F64_lt(r, float64(-9.007199254740991e+15)) != 0 {
		goto a
	}
c:
	z = 5
	A = base.B2i32(v == z)
	B = 0
	if base.B2i32(A == B)&base.B2i32(j != z) == B {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = base.B2i32(R == S)
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return d
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != T {
		d = e
		goto b
	}
	l = 0
	if k == l {
		q = l
		goto f
	}
	n = t
	o = l1 + 16
	C = k
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if D == E {
		goto i
	}
	q = D - E
f:
	d = base.B2i32(q == 0)
	goto b
e:
	m.StepsLeft = c
	return 0
g:
	if A == 0 {
		goto j
	}
	if j != 5 {
		goto k
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+8))
	s = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(g, s) != 0 {
		h = g
		i = s
		goto d
	}
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		goto a
	}
	h = g
	i = s
d:
	d = base.F64_eq(h, i)
	goto b
j:
	if y != 0 {
		d = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	h = base.F64_convert_i32_s(P)
	i = V
	goto d
k:
	if f != 0 {
		d = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = *(*float64)(unsafe.Add(a, uint32(b)+8))
	h = W
	i = base.F64_convert_i32_s(Q)
	goto d
i:
	p = 1
	F = C - p
	if F != 0 {
		n = n + p
		o = o + p
		C = F
		goto h
	}
	q = l
	goto f
}
func Fn4940(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, h, N, O, P, i, j, Q, l, R, x, S, e, T, U, V int32
	var W, c, y, z, X, f, Y, Z, aa, ab, d, n, ac, A, o, p int32
	var q, B, C, D, r, E, s, t, ad, ae, F, af, ag, ah, G, ai int32
	var k, aj, u, ak, al, v, am, w, H, an, I, ao, g, J, ap, aq int32
	var K, ar, as, at, au, av int32
	_, _ = ar, at
	L = m.G0
	h = L - 32
	m.G0 = h
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if N != 256 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if P != 64 {
		goto b
	}
	i = l2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if base.B2i32(uint32(j-512) < 4)|base.B2i32(j == 256) == 0 {
		goto m
	}
	if j == 256 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i = Q
	goto l
c:
	m.G0 = h + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn4868(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
e:
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if R != 64 {
		goto b
	}
	x = l + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if S == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	V = Fn4725(m, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = y + 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if X == 6 {
		goto o
	}
	m.StepsLeft = b - 1
	aa = Fn4725(m, z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = aa
g:
	if c == d {
		t = 1
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != ac {
		t = 0
		goto h
	}
	A = 16
	o = 0
	if n == o {
		s = o
		goto i
	}
	p = c + A
	q = d + A
	B = n
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if C == D {
		goto q
	}
	s = C - D
i:
	t = base.B2i32(s == 0)
h:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ag&64 != 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	G = ah - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
k:
	if t == 0 {
		goto b
	}
	k = 0
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if aj != 256 {
		g = k
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if ak != 64 {
		g = k
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if al != 6 {
		g = k
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	am = *(*int32)(unsafe.Add(a, _consts[28]))
	w = *(*int32)(unsafe.Add(a, uint32(am)+88))
	if v == w {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)+12))
	an = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if H != an {
		g = k
		goto d
	}
	I = 16
	m.StepsLeft = b - 1
	ao = Fn24540(m, v+I, w+I, H)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(ao == 0)
d:
	J = g
s:
	if J != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ap = Fn4870(m, h+8, l1, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto t
	}
	m.StepsLeft = b - 1
	at = Fn4885(m, l0, 31, h+8, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
m:
	if j != 256 {
		goto b
	}
	goto e
n:
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		c = e
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	c = e
	goto f
a:
	m.StepsLeft = b
	return
o:
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Y&64 != 0 {
		d = f
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
	d = f
	goto g
q:
	r = 1
	E = B - r
	if E != 0 {
		p = p + r
		q = q + r
		B = E
		goto p
	}
	s = o
	goto i
r:
	J = 1
	goto s
t:
	K = 0
	m.StepsLeft = b - 1
	ar = Fn4877(m, l0, l1, K, K)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aL, h, l, aM, i, N, O, P, Q, R, n, S, T, o, U int32
	var V, W, X, j, p, Y, Z, q, aa, ab, r, ac, ad, ae, af, ag int32
	var ah, ai, s, t, u, aj, ak, al, am, aN, v, an, w, ao, x, ap int32
	var d, aO, aq, aP, aQ, aR, y, z, aS, ar, A, aT, as, at, e, B int32
	var au, C, D, c, aU, av, aV, aW, aX, aw, aY, aZ, ax, a0, a1, ay int32
	var a2, a3, az, aA, aB, E, aC, F, f, G, H, aD, aE, I, aF, aG int32
	var aH, J, g, a4, aI, K, aJ, aK, a5, k int32
	var a6, a7 int64
	L = 0
	aL = m.G0
	h = aL - 16
	m.G0 = h
	l = -1
	if base.B2i32(l0 == L)|base.B2i32(l1 == L) != 0 {
		k = l
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aM == 0 {
		k = l
		goto c
	}
	i = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = base.I32_rotl(N, int32(15))
	P = N ^ 15104
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Q == i {
		goto i
	}
	R = P
	n = 0
	S = O
	T = Q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = (R + T) * 9
	U = base.I32_rotl(o+S, int32(7)) * 5
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n+(l1+1)))))
	if V != 0 {
		R = o
		n = n + 1
		S = U
		T = V
		goto j
	}
	W = o
	X = U
k:
	j = W * 9
	p = base.I32_rotl(X+j, int32(7)) * 5
	if l2 == 0 {
		ag = j
		ah = p
		goto l
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if Y == 0 {
		goto m
	}
	Z = j
	q = 0
	aa = p
	ab = Y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = (Z + ab) * 9
	ac = base.I32_rotl(r+aa, int32(7)) * 5
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q+(l2+1)))))
	if ad != 0 {
		Z = r
		q = q + 1
		aa = ac
		ab = ad
		goto n
	}
	ae = r
	af = ac
o:
	ag = ae
	ah = af
l:
	ai = ag * 9
	s = base.I32_rotl(ah+ai, int32(7)) * 5
	t = ai ^ s + base.I32_rotl(s, int32(14))
	u = t ^ s + base.I32_rotl(t, int32(26))
	aj = u ^ t + base.I32_rotl(u, int32(5))
	ak = aj ^ u + base.I32_rotl(aj, int32(24))
	al = h + 12
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = aN - 1
	an = v & ak
	w = am + an*20
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if ao == 0 {
		goto p
	}
	x = 0
	ap = ao
	d = w
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap != ak|-2147483648 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(aO == 0)|base.B2i32(aq != l1) != 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aP != l2 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aQ == i {
		goto e
	}
d:
	m.StepsLeft = b - 1
	aR = Fn24546(m, aq, l1)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(l2 == y)|base.B2i32(z == y) == y {
		goto r
	}
	if l2|z != 0 {
		goto a
	}
s:
	ar = 0
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1|base.B2i32(A == ar) == ar {
		goto t
	}
	if i|A != 0 {
		goto a
	}
e:
	C = d
	D = 1
f:
	*(*int32)(unsafe.Add(a, uint32(al))) = D
	c = C
u:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aU == 0 {
		k = l
		goto c
	}
	if l3 == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if av == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[l3].(func(*base.Module, int32, int32))(m, av, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
g:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aX != 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aw != 0 {
		goto v
	}
w:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ax != 0 {
		goto x
	}
y:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ay == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[a2].(func(*base.Module, int32))(m, ay)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
h:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = 1
	aB = az - aA
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = base.I32_div_s(c-E, int32(20))
	F = aC + aA
	f = c
	G = aC ^ -1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F&aB != 0 {
		goto A
	}
	H = E
B:
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	if aD != 0 {
		goto C
	}
D:
	I = c + 20
	if uint32(f) < uint32(c) {
		goto E
	}
	aI = I
	K = c
F:
	aJ = f - K
	if aJ != 0 {
		goto G
	}
H:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a5 - 1
	k = aK
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return k
i:
	W = P
	X = O
	goto k
m:
	ae = j
	af = p
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	c = w
	goto u
a:
	as = 0
	at = x + (an + 1)
	if at&v != 0 {
		goto I
	}
	e = am
J:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 0 {
		C = e
		D = as
		goto f
	}
	au = x + 1
	if uint32(au) <= uint32((at-B)&v) {
		x = au
		ap = B
		d = e
		goto q
	}
	C = e
	D = as
	goto f
r:
	m.StepsLeft = b - 1
	aS = Fn24546(m, z, l2)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto s
	}
	goto a
t:
	m.StepsLeft = b - 1
	aT = Fn24546(m, A, i)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto a
	}
	goto e
I:
	e = d + 20
	goto J
b:
	m.StepsLeft = b
	return 0
v:
	aY = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, aw)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	goto w
x:
	a0 = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[a0].(func(*base.Module, int32))(m, ax)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto y
A:
	H = f + 20
	goto B
C:
	aE = 1
	if (G+aD)&aB != 0 {
		F = F + aE
		f = H
		G = G - aE
		goto z
	}
	goto D
E:
	aF = E + az*20
	aG = aF - I
	if aG != 0 {
		goto K
	}
L:
	aH = 20
	J = aF - aH
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = a4
	a6 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(J))) = a7
	aI = g + aH
	K = g
	goto F
K:
	base.MemoryCopy(m, c, I, aG)
	goto L
G:
	base.MemoryCopy(m, K, aI, aJ)
	goto H
}
func Fn5326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, c, r, H, s, t, e, g, u, v, w, x int32
	var d, y, I, J, K, h, L, z, N, A, O, P, Q, R, B, S int32
	var i, T, U, f, j, V, C, W, X, D, Y, E, k, F, G int32
	l = 0
	if base.B2i32(l0 == l)|base.B2i32(l1 == l) != 0 {
		goto g
	}
	if l2 < 0 {
		goto h
	}
	c = l2
i:
	r = 0
	if c == r {
		k = r
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(H-s) <= uint32(c) {
		goto j
	}
	C = s
k:
	if c != 0 {
		goto l
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = X + c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+D))) = uint8(E)
	k = E
c:
	F = k
n:
	if F != 0 {
		goto o
	}
	G = l2
p:
	m.StepsLeft = b
	return G
g:
	F = 115
	goto n
h:
	if l1 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	n = Fn24553(m, l1)
	a = m.M
	b = m.StepsLeft
	o = 0
	if o < n {
		goto r
	}
	p = o
s:
	q = p
t:
	c = q
	goto i
q:
	q = 0
	goto t
r:
	p = n
	goto s
j:
	t = 0
	if l0 == t {
		j = -1
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) < uint32(e-g) {
		f = t
		goto a
	}
	if uint32(g^2147483647) <= uint32(c) {
		j = -1
		goto d
	}
	if uint32(c) < uint32(e) {
		goto u
	}
	v = c + g
	w = v + 1
	if uint32(w) < 2147483548 {
		goto v
	}
	x = w
w:
	d = x
x:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I != 3 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	h = m.T0[K].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if h == 0 {
		f = -1
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = N + 1
	if A == 0 {
		goto f
	}
	base.MemoryCopy(m, h, z, A)
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	i = h
y:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if T == 3 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = d + (U ^ -1)
a:
	j = f
d:
	if j < 0 {
		k = 2
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = V
	goto k
u:
	if 1073741824 <= uint32(e) {
		goto B
	}
	u = e << 1
C:
	d = u
	goto x
B:
	u = 2147483647
	goto C
v:
	x = v + 101
	goto w
e:
	R = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	B = m.T0[R].(func(*base.Module, int32, int32) int32)(m, y, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if B == 0 {
		f = -1
		goto a
	}
	i = B
	goto y
b:
	m.StepsLeft = b
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	goto A
l:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, W+C, l1, c)
	goto m
o:
	G = -2
	goto p
}
func Fn5347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, v, f, w, i, x, y, j, z, A, k, B, C, D, E int32
	var F, G, g, e, H, h, I, l, J, n, o, K, p, q, d, L int32
	var r, N, O, P, s, Q, R, t, S, T, U, V int32
	_, _ = B, S
	u = *(*int32)(unsafe.Add(b, _consts[33]))
	m.StepsLeft = a - 1
	c = m.T0[u].(func(*base.Module, int32) int32)(m, 100)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	base.MemoryFill(m, c, int32(0), int32(100))
	if l2 != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(b, _consts[35]))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn24553(m, g)
	b = m.M
	a = m.StepsLeft
	if uint32(e-61) < 4294967236 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = e
	H = base.I32_div_u_s(int32(60), e&255)
	*(*int32)(unsafe.Add(b, uint32(c)+88)) = H
	h = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto i
	}
j:
	l = h + 1
	J = *(*int32)(unsafe.Add(b, uint32(c)+88))
	if l < J {
		h = l
		goto h
	}
b:
	n = 1
	if l3&n == 0 {
		goto k
	}
	o = n
l:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = o
m:
	if l3&256 != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(b, _consts[36]))
	if K != 0 {
		goto o
	}
	p = l3
p:
	q = p
q:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = q
	d = c
c:
	if d == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	r = Fn5327(m, l0, 0, l1, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = r
	if r != 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	Fn5295(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	if s != 0 {
		goto t
	}
u:
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if t != 0 {
		goto v
	}
d:
	U = *(*int32)(unsafe.Add(b, _consts[32]))
	m.StepsLeft = a - 1
	m.T0[U].(func(*base.Module, int32))(m, d)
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
	f = 0
	m.StepsLeft = a - 1
	Fn5534(m, f, f, f, 7, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	goto c
f:
	m.StepsLeft = a - 1
	i = Fn5290(m, l2, 1, c+4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	F = Fn5076(m, l2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = F
	goto g
w:
	m.StepsLeft = a - 1
	Fn5346(m, 0, i, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if j != 0 {
		goto x
	}
y:
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if k != 0 {
		goto z
	}
A:
	D = *(*int32)(unsafe.Add(b, _consts[32]))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	goto c
x:
	z = *(*int32)(unsafe.Add(b, _consts[32]))
	m.StepsLeft = a - 1
	m.T0[z].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto y
z:
	m.StepsLeft = a - 1
	B = Fn5317(m, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto A
i:
	I = *(*int32)(unsafe.Add(b, uint32(c)+92))
	base.MemoryCopy(m, c+24+I*h, g, e)
	goto j
k:
	if l3&128 == 0 {
		goto m
	}
	o = 2
	goto l
n:
	q = l3
	goto q
o:
	p = l3 | 4
	goto p
r:
	m.StepsLeft = a
	return 0
s:
	m.StepsLeft = a
	return d
t:
	Q = *(*int32)(unsafe.Add(b, _consts[32]))
	m.StepsLeft = a - 1
	m.T0[Q].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = a - 1
	S = Fn5317(m, t)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, H, d, I, s, J, t, K, u, L, N, v, O, P, Q, R int32
	var w, x, e, f, i, j, k, y, S, z, g, l, n, o, A, T int32
	var B, h, U, c, V, C, W, D, X, E, Y, Z, F, aa, ab, ac int32
	var ad, G int32
	var p, q int64
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if r == 0 {
		goto h
	}
	x = r
i:
	e = x
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l2 != i {
		goto k
	}
l:
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l == l1 {
		goto m
	}
	if l == 0 {
		goto n
	}
	if l1 == 0 {
		goto o
	}
	n = l
	o = l1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A != T {
		goto q
	}
	B = 1
	if A != 0 {
		n = n + B
		o = o + B
		goto p
	}
	h = 1
b:
	if h == 0 {
		e = f
		goto d
	}
	m.StepsLeft = b
	return f
h:
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	d = m.T0[H].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d != 0 {
		goto r
	}
s:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = w
	m.StepsLeft = b
	return w
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	x = d
	goto i
a:
	m.StepsLeft = b
	return 0
r:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 18
	m.StepsLeft = b - 1
	s = Fn5076(m, 8739208)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	if s != 0 {
		goto u
	}
v:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	Q = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto s
u:
	m.StepsLeft = b - 1
	t = Fn5076(m, 8619845)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	if t != 0 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto v
j:
	U = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	c = m.T0[U].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c != 0 {
		goto w
	}
x:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	m.StepsLeft = b
	return G
k:
	if i == l2 {
		goto y
	}
	if i == 0 {
		goto z
	}
	if l2 == 0 {
		goto A
	}
	j = i
	k = l2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if y != S {
		goto C
	}
	z = 1
	if y != 0 {
		j = j + z
		k = k + z
		goto B
	}
	g = 1
c:
	if g == 0 {
		e = f
		goto d
	}
	goto l
y:
	g = 1
	goto c
z:
	g = 0
	goto c
A:
	g = 0
	goto c
C:
	g = 0
	goto c
m:
	h = 1
	goto b
n:
	h = 0
	goto b
o:
	h = 0
	goto b
q:
	h = 0
	goto b
w:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	if l1 != 0 {
		goto D
	}
E:
	if l2 == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	D = Fn5076(m, l2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	if D != 0 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != 0 {
		goto H
	}
g:
	ac = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto x
D:
	m.StepsLeft = b - 1
	C = Fn5076(m, l1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	if C == 0 {
		goto f
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	m.StepsLeft = b
	return c
G:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	m.StepsLeft = b
	return c
H:
	aa = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, v, w, x, y, g, z, A, l, c, B, n, o, p, q, C int32
	var D, E, F, G, h, H, I, J, K, L, N, i, O, P, r, d int32
	var Q, s, e, R, S, j, t, T, f, k, U, V int32
	if l3 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(b, uint32(l3)))
	if u != 1 {
		goto i
	}
	n = *(*int32)(unsafe.Add(b, uint32(l3)+88))
	o = 0
	if base.B2i32(29 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&543358976 == o) == o {
		goto j
	}
	m.StepsLeft = a - 1
	J = Fn5076(m, 9034392)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn5090(m, J, 8817597)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn5090(m, L, 9070996)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch P - 1 {
	case 0:
		goto k
	case 1:
		r = 1818
		goto c
	default:
	}
l:
	if i == 0 {
		f = -1
		goto b
	}
	k = i
d:
	U = *(*int32)(unsafe.Add(b, _consts[32]))
	m.StepsLeft = a - 1
	m.T0[U].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
h:
	m.StepsLeft = a
	return -1
b:
	m.StepsLeft = a
	return f
i:
	m.StepsLeft = a - 1
	v = Fn5076(m, 9034392)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn5090(m, v, 8691586)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn5090(m, x, 9070996)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch A - 1 {
	case 0:
		goto m
	case 1:
		l = 1818
		goto e
	default:
	}
n:
	if g == 0 {
		f = -1
		goto b
	}
	k = g
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	c = 0
	m.StepsLeft = a - 1
	Fn5873(m, l0, 2, l, c, c, g, 8671254, c, c, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto n
m:
	l = 3069
	goto e
o:
	if q == 0 {
		f = p
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(l3)+48))
	if S&64 != 0 {
		goto p
	}
	j = 1824
q:
	t = 0
	m.StepsLeft = a - 1
	Fn5893(m, l0, j, l1, l3, t, l2, t)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = j
	goto b
f:
	if h == 0 {
		f = -1
		goto b
	}
	k = h
	goto d
g:
	e = 0
	m.StepsLeft = a - 1
	Fn5873(m, l0, 2, s, e, e, h, 8671254, e, e, e)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
r:
	s = 3069
	goto g
j:
	p = 0
	m.StepsLeft = a - 1
	q = Fn6041(m, l3, l2, p, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 <= q {
		goto o
	}
	m.StepsLeft = a - 1
	D = Fn5076(m, 9034392)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	F = Fn5090(m, D, 8670259)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5090(m, F, 9070996)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch I - 1 {
	case 0:
		goto r
	case 1:
		s = 1818
		goto g
	default:
		goto f
	}
c:
	d = 0
	m.StepsLeft = a - 1
	Fn5873(m, l0, 2, r, d, d, i, 8671254, d, d, d)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto l
k:
	r = 3069
	goto c
p:
	j = 1825
	goto q
}
func Fn6016(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, s, j, g, t, k, u, f, v, l, n, h, o, i, w int32
	var x, y, c, z, p, q, A, B, C, D, E, F, G, H, I, J int32
	var K int32
	var e int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if r < d {
		goto c
	}
	if d <= 0 {
		goto d
	}
	if 536870911 < uint32(d) {
		goto e
	}
	j = 1
	g = int32(uint32(d+j)>>(uint(j)%32)) + d
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	k = g << 2
	u = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	f = m.T0[u].(func(*base.Module, int32, int32) int32)(m, t, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = f
	if g <= d {
		h = f
		goto b
	}
	l = d << 2
	n = k - l
	if n == 0 {
		h = f
		goto b
	}
	base.MemoryFill(m, l+f, int32(0), n)
	h = f
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	i = *(*int32)(unsafe.Add(a, uint32(h+o<<2)))
	if i != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	c = m.T0[y].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c != 0 {
		e = 0
		*(*int64)(unsafe.Add(a, uint32(c)+52)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+44)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+36)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+28)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+20)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+12)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+4)) = e
		p = 2
		*(*int32)(unsafe.Add(a, uint32(c))) = p
		q = *(*int32)(unsafe.Add(a, uint32(l0)+168))
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = q + 1
		A = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		*(*int32)(unsafe.Add(a, uint32(A+q<<(uint(p)%32)))) = c
		m.StepsLeft = b
		return c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5534(m, H, I, J, 17, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5534(m, C, D, E, 17, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	h = s
	goto b
d:
	g = 5
	goto f
a:
	m.StepsLeft = b
	return 0
h:
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(i))) = 2
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = o + 1
		m.StepsLeft = b
		return i
	}
	m.StepsLeft = b - 1
	Fn5870(m, l0, 8570513, 8774166)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn6155(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, f, g, E, F, u, G, H, I, J, c, K, L, N, h int32
	var v, w, x, O, y, P, Q, z, l, R, n, i, A, j, o, d int32
	var S, p, q, B, C, r, T, D, U, e, k, V, W, X, Y int32
	_, _ = I, S
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if t <= s {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if K != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6151(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
c:
	if c == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if Q == 0 {
		goto a
	}
	z = 0
	if base.B2i32(l0 == z)|base.B2i32(c == z) != 0 {
		e = s
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l != 0 {
		goto h
	}
	r = 0
i:
	if uint32(r) < uint32(l) {
		goto j
	}
e:
	e = 0
d:
	if e == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	V = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = V
	W = *(*int32)(unsafe.Add(a, uint32(k)+36))
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = W + X - Y
a:
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if E != 60 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if F != 47 {
		goto a
	}
	u = 2
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g + u
	G = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = G + u
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
g:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	m.StepsLeft = b - 1
	Fn6159(m, l0, L+t<<4-16)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if h <= 0 {
		goto c
	}
	v = 1
	w = h - v
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if h != v {
		goto k
	}
	y = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = y
	*(*int32)(unsafe.Add(a, uint32(x+w<<2))) = 0
	goto c
k:
	O = *(*int32)(unsafe.Add(a, uint32(x+h<<2-8)))
	y = O
	goto l
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	n = l
	i = 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	j = int32(uint32(n-i)>>(uint(A)%32)) + i
	o = j - A
	d = *(*int32)(unsafe.Add(a, uint32(R+o*20)))
	S = base.B2i32(uint32(d) < uint32(c))
	if c == d {
		goto n
	}
	if uint32(d) < uint32(c) {
		goto o
	}
	p = i
p:
	if uint32(c) < uint32(d) {
		goto q
	}
	q = n
r:
	if uint32(p) <= uint32(q) {
		n = q
		i = p
		goto m
	}
n:
	if uint32(d) < uint32(c) {
		goto s
	}
	B = o
t:
	if j != 0 {
		goto u
	}
	C = 0
v:
	r = C
	goto i
o:
	p = j + 1
	goto p
q:
	q = o
	goto r
s:
	B = j
	goto t
u:
	C = B
	goto v
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	D = T + r*20
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if U == c {
		e = D
		goto d
	}
	goto e
	goto e
}
func Fn6212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, d, x, f, k, l, n, y, z, o, g, p, h, A int32
	var i, B, C, q, D, r, s, t, E, F, G, H, I, J, K, L int32
	var j, N, O, P, e, Q, R, u, S int32
	_ = B
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn4497(m, c+12, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = d - 1
	k = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == -1 {
		goto d
	}
	n = f + l
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y != 10 {
		goto d
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(z)
	o = 1
	f = f - o
	k = o
	goto f
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	g = *(*int32)(unsafe.Add(a, _consts[38]))
	if g != 0 {
		goto h
	}
	i = d
i:
	m.StepsLeft = b - 1
	B = Fn5065(m, 57626016, i, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[38]))
	D = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = i
	s = q
	t = D
j:
	if d != 0 {
		goto k
	}
l:
	E = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = r
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4984(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[40]))
	if H != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[38]))
	j = L + 16
	switch l0 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8527702, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[38]))
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	goto c
d:
	goto g
h:
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = p + d
	A = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(h) < uint32(A) {
		r = h
		s = g
		t = p
		goto j
	}
	i = h
	goto i
k:
	base.MemoryCopy(m, s+t+16, l, d)
	goto l
m:
	I = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	Fn6211(m, 0, I+16, l4, l5)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	Fn6213(m, 8, l1, j, l4)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn6213(m, 2, l1, j, l4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&64 != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	u = R - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	goto q
}
func Fn6291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, g, H, k, I, J, K, v, L, w, N, x, y, O, c, z int32
	var P, d, e, h, l, n, Q, R, S, o, A, T, i, B, f, U int32
	var C, p, q, j, V, D, r, s, W, X, Y, t, u, Z, aa, ab int32
	var ac, ad, E, F, ae, af, ag int32
	G = m.G0
	g = G - 80
	m.G0 = g
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	k = Fn11568(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	if 18 <= uint32(l0) {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(N == 1) == 0 {
		goto b
	}
	x = k + l0<<2
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	c = O
j:
	if c <= 0 {
		goto c
	}
	if 10 <= uint32(c) {
		goto k
	}
	d = g
l:
	e = 0
	h = d
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(x+4)))
	n = 0
	if base.B2i32(l == n)|base.B2i32(e < n) != 0 {
		o = n
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if Q <= e {
		o = 0
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R+e<<2)))
	o = S
d:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = e
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	A = e + 1
	if c != A {
		e = A
		h = h + 8
		goto m
	}
	m.StepsLeft = b - 1
	Fn24533(m, d, c, 8, 3064)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = d
	B = c
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if U == 0 {
		goto e
	}
	C = i + 4
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if q == p {
		u = p
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	if q == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	D = V
p:
	if D <= j {
		u = p
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = 0
	if base.B2i32(r == s)|base.B2i32(j < s) != 0 {
		t = s
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if W <= j {
		t = 0
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X+j<<2)))
	t = Y
g:
	u = t
f:
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l1, u, l2, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	E = B - 1
	if E != 0 {
		i = i + 8
		B = E
		goto n
	}
	if d == g {
		goto b
	}
	F = d
q:
	m.StepsLeft = b - 1
	Fn11761(m, F, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	Fn6263(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		*(*int64)(unsafe.Add(a, uint32(l2))) = 0
		m.G0 = g + 80
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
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
	Fn11754(m, 9076928, 0, 8630184)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn11755(m, 15, 524550, v, v)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
c:
	F = 0
	goto q
i:
	c = -1
	goto j
k:
	m.StepsLeft = b - 1
	z = Fn11757(m, c<<3, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	d = z
	goto l
o:
	D = -1
	goto p
}
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, x, y, j, z, A, c, B, f, k, l, g, n, C, o, p int32
	var D, e, q, r, h, s, E, t, u, F, G, H, v, I, J, K int32
	var w, L, i int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch A - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8438992)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 124, v, v)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8438992)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 786690, j, j)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	if l2 != 0 {
		goto h
	}
i:
	m.StepsLeft = a
	return 1
d:
	if i != 0 {
		goto j
	}
k:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8550415)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 126, w, w)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(e) < uint32(l2) {
		goto l
	}
	r = l2 + d
	if e != l2 {
		goto m
	}
n:
	F = int32(*(*int8)(unsafe.Add(b, uint32(r-1))))
	if F < 0 {
		goto b
	}
	goto c
f:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	B = int32(*(*int8)(unsafe.Add(b, uint32(d+c-1))))
	f = B >> 7
	if uint32(c) < uint32(l2) {
		goto o
	}
	l = l2 + d
	if c != l2 {
		goto p
	}
q:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l-1))))
	if base.I32_extend8_s(D^f) < 0 {
		goto b
	}
	goto c
o:
	k = l2 - c
	if k != 0 {
		goto r
	}
s:
	i = c
	goto d
r:
	base.MemoryFill(m, c+l1, f, k)
	goto s
p:
	g = l
	n = c - l2
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C != f&255 {
		goto b
	}
	o = 1
	p = n - o
	if p != 0 {
		g = g + o
		n = p
		goto t
	}
	goto q
l:
	q = l2 - e
	if q != 0 {
		goto u
	}
v:
	i = e
	goto d
u:
	base.MemoryFill(m, e+l1, int32(0), q)
	goto v
m:
	h = r
	s = e - l2
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E != 0 {
		goto b
	}
	t = 1
	u = s - t
	if u != 0 {
		h = h + t
		s = u
		goto w
	}
	goto n
j:
	base.MemoryCopy(m, l1, d, i)
	goto k
h:
	base.MemoryCopy(m, l1, d, l2)
	goto i
}
func Fn6882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, F, c, d, G, i, H, r, I, s, e, k, t, l, n, J int32
	var K, L, f, N, j, O, P, Q, R, S, u, o, T, U, v, w int32
	var V, x, W, X, y, Y, z, p, Z, aa, ab, ac, ad, ae, A, af int32
	var ag, B, ah, ai, aj, C, ak, al, am, an, D, ao, ap, E, g, aq int32
	var ar, as, h int32
	_ = ak
	q = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	G = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if G == q {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn6267(m, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	if i == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	if r == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(b, uint32(r)))
	s = I
g:
	if s <= 0 {
		goto h
	}
	e = 0
	k = -1
	t = q
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	n = 0
	if base.B2i32(l == n)|base.B2i32(e < n) != 0 {
		f = n
		goto e
	}
	J = *(*int32)(unsafe.Add(b, uint32(l)))
	if J <= e {
		f = 0
		goto e
	}
	K = *(*int32)(unsafe.Add(b, uint32(l)+4))
	L = *(*int32)(unsafe.Add(b, uint32(K+e<<2)))
	f = L
e:
	N = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if k != N {
		goto j
	}
	u = k
	o = t
k:
	m.StepsLeft = a - 1
	T = Fn6275(m, o, f)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	v = e + 1
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	if w == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(b, uint32(w)))
	x = V
m:
	if v < x {
		e = v
		k = u
		t = o
		goto i
	}
h:
	z = -1
	m.StepsLeft = a - 1
	p = Fn6596(m, c+12, 0, 57158664, z, z)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	ab = Fn6661(m, aa, p)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8731702)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 524295, A, A)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(c)+12))
	B = ag
o:
	m.StepsLeft = a - 1
	Fn6278(m, B, 3208)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = -1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
d:
	E = *(*int32)(unsafe.Add(b, uint32(d)+8))
	g = *(*int32)(unsafe.Add(b, uint32(E)))
	if l1 == 0 {
		h = g
		goto c
	}
	if g != 0 {
		goto p
	}
q:
	as = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = as + g
	h = g
	goto c
a:
	m.StepsLeft = a
	return 0
n:
	ai = *(*int32)(unsafe.Add(b, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(b, uint32(ai)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aj
	C = -1
	m.StepsLeft = a - 1
	ak = Fn6596(m, c+12, c+8, 57158664, C, C)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6278(m, am, 3208)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = D
	if p < D {
		h = p
		goto c
	}
	m.StepsLeft = a - 1
	ao = Fn6879(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto d
	}
	h = -1
	goto c
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8731702)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 524303, y, y)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	B = i
	goto o
f:
	s = -1
	goto g
j:
	m.StepsLeft = a - 1
	j = Fn6267(m, 0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	P = Fn6275(m, i, j)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		S = *(*int32)(unsafe.Add(b, uint32(f)+8))
		u = S
		o = j
		goto k
	}
	m.StepsLeft = a - 1
	Fn6263(m, j)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
l:
	x = -1
	goto m
p:
	aq = *(*int32)(unsafe.Add(b, uint32(l1)))
	ar = *(*int32)(unsafe.Add(b, uint32(E)+4))
	base.MemoryCopy(m, aq, ar, g)
	goto q
}
func Fn6914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, aD, p, aE, aF, aG, T, aH, U, aI, q, r, s, aJ, V, aK int32
	var t, h, W, X, Y, u, Z, aa, v, w, ab, ac, x, y, ad, z int32
	var A, ae, B, C, af, ag, ah, ai, aj, ak, al, am, aL, D, an, ao int32
	var E, ap, F, G, aq, H, I, ar, J, K, as, at, f, au, i, aM int32
	var L, j, k, av, aN, aO, c, d, aw, N, e, ax, l, O, n, ay int32
	var az, P, Q, aA, aP, aQ, aR, R, aB, o, aS, aT, aC, aU, S, aV int32
	g = 0
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if aD == g {
		goto h
	}
	if uint32(l1-8) < 4294967289 {
		o = 0
		goto b
	}
	aG = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	T = 0
	aH = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aH == T {
		o = T
		goto b
	}
	U = 0
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if aI == U {
		o = U
		goto b
	}
	q = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	s = r - 1
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if aJ&4 != 0 {
		goto i
	}
	if r == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = *(*int32)(unsafe.Add(b, uint32(aL+s<<2)))
	an = 0
	ao = 16
	E = int32(uint32(D) >> (uint(ao) % 32))
	if E != 0 {
		goto k
	}
	ap = an
l:
	if E != 0 {
		goto m
	}
	F = D
n:
	G = int32(uint32(F) >> 8)
	if G != 0 {
		goto o
	}
	aq = 0
p:
	if G != 0 {
		goto q
	}
	H = F
r:
	I = int32(uint32(H) >> 4)
	if I != 0 {
		goto s
	}
	ar = 0
t:
	if I != 0 {
		goto u
	}
	J = H
v:
	K = int32(uint32(J) >> 2)
	if K != 0 {
		goto w
	}
	as = 0
x:
	if K != 0 {
		goto y
	}
	at = J
z:
	f = s<<5 | base.B2i32(D != an) | ap | aq | ar | as + base.B2i32(1 < uint32(at))
d:
	au = f + 1
	m.StepsLeft = a - 1
	i = Fn11757(m, au, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if i == 0 {
		S = g
		goto e
	}
	L = 1
	j = L << (uint(l1) % 32)
	k = int32(2) << (uint(l1) % 32)
	av = k - L
	aN = *(*int32)(unsafe.Add(b, uint32(l0)))
	aO = *(*int32)(unsafe.Add(b, uint32(aN)))
	c = aO & av
	d = g
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto B
	}
	if c&1 != 0 {
		goto C
	}
	aw = c
D:
	O = aw
	n = 0
f:
	if aG != 0 {
		goto E
	}
	ay = n
F:
	*(*uint8)(unsafe.Add(b, uint32(d+i))) = uint8(ay)
	az = d + 1
	P = az + l1
	Q = 0
	if P < Q {
		R = Q
		goto g
	}
	aA = int32(uint32(P) >> 5)
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if aP <= aA {
		R = Q
		goto g
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(l0)))
	aR = *(*int32)(unsafe.Add(b, uint32(aQ+aA<<2)))
	R = int32(uint32(aR)>>(uint(P)%32)) & 1
g:
	aB = int32(int64(R<<(uint(l1)%32)) + int64(O>>1))
	if aB <= k {
		c = aB
		d = az
		goto A
	}
c:
	o = i
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8884023)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aC = 0
	m.StepsLeft = a - 1
	Fn11755(m, 3, 786691, aC, aC)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	S = o
e:
	m.StepsLeft = a - 1
	Fn11761(m, S, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	p = Fn11757(m, 1, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if p == 0 {
		S = g
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	aF = 0
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(aF)
	m.StepsLeft = a
	return p
a:
	m.StepsLeft = a
	return 0
i:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 0 < V {
		goto G
	}
	al = q
H:
	if r != 0 {
		goto I
	}
	am = 0
J:
	f = am
	goto d
G:
	aK = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = aK
	h = s
	W = q
	X = V
	Y = q
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 0 {
		goto L
	}
	u = -1
M:
	Z = 0
	aa = 16
	v = *(*int32)(unsafe.Add(b, uint32(t)))
	w = int32(uint32(v) >> (uint(aa) % 32))
	if w != 0 {
		goto N
	}
	ab = Z
O:
	ac = 0
	if w != 0 {
		goto P
	}
	x = v
Q:
	y = int32(uint32(x) >> 8)
	if y != 0 {
		goto R
	}
	ad = ac
S:
	if y != 0 {
		goto T
	}
	z = x
U:
	A = int32(uint32(z) >> 4)
	if A != 0 {
		goto V
	}
	ae = 0
W:
	if A != 0 {
		goto X
	}
	B = z
Y:
	C = int32(uint32(B) >> 2)
	if C != 0 {
		goto Z
	}
	af = 0
aa:
	if C != 0 {
		goto ab
	}
	ag = B
ac:
	if h != 0 {
		goto ad
	}
	ah = ab | base.B2i32(v != ac) | ad | ae | af + base.B2i32(1 < uint32(ag))
ae:
	ai = (u^-1)&32 + W + ah
	aj = 1
	ak = X - aj
	if ak != 0 {
		t = t + 4
		h = h - aj
		W = ai
		X = ak
		Y = u
		goto K
	}
	al = ai
	goto H
L:
	u = Y
	goto M
N:
	ab = aa
	goto O
P:
	x = w
	goto Q
R:
	ad = 8
	goto S
T:
	z = y
	goto U
V:
	ae = 4
	goto W
X:
	B = A
	goto Y
Z:
	af = 2
	goto aa
ab:
	ag = C
	goto ac
ad:
	ah = Z
	goto ae
I:
	am = al
	goto J
j:
	f = 0
	goto d
k:
	ap = ao
	goto l
m:
	F = E
	goto n
o:
	aq = 8
	goto p
q:
	H = G
	goto r
s:
	ar = 4
	goto t
u:
	J = I
	goto v
w:
	as = 2
	goto x
y:
	at = K
	goto z
af:
	if uint32(au) < uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	m.StepsLeft = a
	return i
C:
	if c&j == 0 {
		goto ag
	}
	if uint32(l1+d+1) < uint32(f) {
		goto ah
	}
	N = c & int32(uint32(av)>>(uint(L)%32))
ai:
	e = N
	ax = base.B2i32(N&1 == 0)
aj:
	if ax|(base.B2i32(e <= 0-j)|base.B2i32(j <= e)) != 0 {
		goto c
	}
	l = c - e
	if l == 0 {
		goto ak
	}
	if base.B2i32(l == k)|base.B2i32(l == j) != 0 {
		O = l
		n = e
		goto f
	}
	goto c
B:
	if uint32(f) <= uint32(l1+d+1) {
		goto af
	}
	aw = 0
	goto D
ag:
	e = c
	ax = 0
	goto aj
ah:
	N = c - k
	goto ai
ak:
	O = 0
	n = e
	goto f
E:
	ay = 0 - n
	goto F
}
func Fn6969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, J, K, L, d, j, N, O, P, z, q, Q, r, s, k, A int32
	var t, R, f, l, n, S, g, T, u, B, C, h, U, i, D, V int32
	var W, E, X, Y, Z, aa, ab, ac, ad, ae, af, o, v, ag, ah, F int32
	var w, G, ai, aj, ak, al, am, an, ao, ap, aq, p, x, ar, as, H int32
	var y, I, at, e int32
	c = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	K = Fn6516(m, J, l1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		e = c
		goto b
	}
	d = l0 + 44
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if N <= 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	z = P & 1
f:
	if z != 0 {
		goto g
	}
h:
	D = 0
i:
	if D&-3 != 4 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Z = Fn6935(m, Y, l2, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		e = c
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ad = base.I32_div_s(ac+31, int32(32))
	m.StepsLeft = b - 1
	ae = Fn6517(m, ab, ad)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		e = c
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if v < ag {
		goto k
	}
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	ak = Fn6935(m, aj, l3, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = c
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ao = base.I32_div_s(an+31, int32(32))
	m.StepsLeft = b - 1
	ap = Fn6517(m, am, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		e = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	x = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if x < ar {
		goto m
	}
d:
	e = 1
b:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	if i < 6 {
		goto n
	}
o:
	D = i + 1
	goto i
e:
	z = 0
	goto f
g:
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if q <= 0 {
		i = c
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	r = q
	s = c
	k = q << 5
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = r - 1
	t = Q + A<<2
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if R != 0 {
		goto q
	}
	h = s
r:
	if 1 < r {
		r = A
		s = h
		k = k - 32
		goto p
	}
	if h <= 0 {
		i = h
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U <= 661 {
		i = h
		goto c
	}
	goto h
q:
	f = s
	l = -2147483648
	n = 32
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if S&l != 0 {
		goto t
	}
	g = f
u:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if T&int32(uint32(l)>>1) != 0 {
		goto v
	}
	u = g
w:
	B = 2
	C = n - B
	if C != 0 {
		f = u
		l = int32(uint32(l) >> (uint(B) % 32))
		n = C
		goto s
	}
	h = u
	goto r
t:
	if f < 6 {
		goto x
	}
y:
	g = f + 1
	goto u
x:
	*(*int32)(unsafe.Add(a, uint32(d+f<<2))) = k + n - 33
	goto y
v:
	if g < 6 {
		goto z
	}
A:
	u = g + 1
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(d+g<<2))) = k + n - 34
	goto A
n:
	*(*int32)(unsafe.Add(a, uint32(d+i<<2))) = -1
	goto o
j:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8663615)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = b - 1
	Fn11755(m, 16, 131, E, E)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
k:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	F = v
	w = ah + v<<2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	G = F + 1
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if G < ai {
		F = G
		w = w + 4
		goto B
	}
	goto l
m:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	H = x
	y = as + x<<2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	I = H + 1
	at = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if I < at {
		H = I
		y = y + 4
		goto C
	}
	goto d
	goto d
}
func Fn7094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, e, f, w, x, i, y, j, z, k, A, B, C, D, E, F int32
	var G, H, l, I, J, K, L, N, O, P, n, Q, R, S, o, g int32
	var T, p, U, V, W, X, q, Y, r, Z, s, aa, ab, h, ac, ad int32
	var ae, af, ag, ah, ai, aj, t, ak, al, am, u, an, ao, ap, c, d int32
	var aq, ar int32
	_, _, _ = R, V, aa
	v = m.G0
	e = v - 96
	m.G0 = e
	m.StepsLeft = a - 1
	f = Fn6671(m, 57162856, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	k = 0
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	B = *(*int32)(unsafe.Add(b, uint32(A)))
	m.StepsLeft = a - 1
	C = Fn6583(m, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn8030(m, 2, C, 0, e+12)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(b, uint32(f)+4))
	K = *(*int32)(unsafe.Add(b, uint32(J)))
	m.StepsLeft = a - 1
	L = Fn6582(m, e+16, 80, K, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		goto f
	}
	m.StepsLeft = a - 1
	R = Fn6324(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = e + 16
	m.StepsLeft = a - 1
	g = Fn8574(m, l7, o, l8)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if g != 0 {
		s = g
		goto c
	}
	m.StepsLeft = a - 1
	p = Fn8034(m, o)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if p != 0 {
		s = p
		goto c
	}
	m.StepsLeft = a - 1
	V = Fn6327(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, q, 8412955)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 107, r, r)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = 0
	d = q
b:
	m.StepsLeft = a - 1
	Fn8549(m, d)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6654(m, f, 57162856)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		m.G0 = e + 96
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, i, 8412955)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 114, j, j)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 0
	d = i
	goto b
e:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8412955)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 124, l, l)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = 0
	d = k
	goto b
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8412955)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 107, n, n)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = 0
	d = k
	goto b
c:
	m.StepsLeft = a - 1
	aa = Fn6325(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	ac = Fn8557(m, l0, s, h, h, l6)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		c = h
		d = g
		goto b
	}
	ae = *(*int32)(unsafe.Add(b, uint32(f)+4))
	af = *(*int32)(unsafe.Add(b, uint32(ae)+4))
	m.StepsLeft = a - 1
	ag = Fn8580(m, l0, af)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag <= 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(b, uint32(f)))
	am = *(*int32)(unsafe.Add(b, uint32(al)+4))
	u = 0
	an = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, am, u, u, l6, l7, l8)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = ao
	d = g
	goto b
g:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8412955)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 122, t, t)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = h
	d = g
	goto b
}
func Fn7361(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var g, E, F, f, d, h, G, i, j, H, k, l, b, I, c, n int32
	var o, p, q, r, s, t, u, v, w, x, y int32
	var z, J, A, K, B, C, D int64
	g = 0
	E = m.G0
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = g - F&1
	*(*int32)(unsafe.Add(a, uint32(E-16)+12)) = f
	d = g
	z = 0
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		h = l0 + d
		G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
		i = l1 + d
		J = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
		A = base.I64_extend_i32_u(G&f) + (z + J)
		*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(A)
		j = 4
		H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
		K = int64(*(*uint32)(unsafe.Add(a, uint32(i+j))))
		B = 32
		C = base.I64_extend_i32_u(H&f) + (K + int64(uint64(A)>>(uint(B)%64)))
		*(*uint32)(unsafe.Add(a, uint32(h+j))) = uint32(C)
		D = int64(uint64(C) >> (uint(B) % 64))
		k = d + 8
		if k != 56 {
			d = k
			z = D
			continue
		}
		break
		break
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = 31
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l<<(uint(b)%32) | int32(uint32(I)>>(uint(c)%32))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n<<(uint(b)%32) | int32(uint32(o)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o<<(uint(b)%32) | int32(uint32(l)>>(uint(c)%32))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p<<(uint(b)%32) | int32(uint32(n)>>(uint(c)%32))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q<<(uint(b)%32) | int32(uint32(p)>>(uint(c)%32))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r<<(uint(b)%32) | int32(uint32(q)>>(uint(c)%32))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s<<(uint(b)%32) | int32(uint32(r)>>(uint(c)%32))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t<<(uint(b)%32) | int32(uint32(s)>>(uint(c)%32))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = u<<(uint(b)%32) | int32(uint32(t)>>(uint(c)%32))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = v<<(uint(b)%32) | int32(uint32(u)>>(uint(c)%32))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w<<(uint(b)%32) | int32(uint32(v)>>(uint(c)%32))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x<<(uint(b)%32) | int32(uint32(w)>>(uint(c)%32))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = base.I32_wrap_i64(D)<<(uint(b)%32) | int32(uint32(y)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = y<<(uint(b)%32) | int32(uint32(x)>>(uint(c)%32))
	m.StepsLeft = e
	return
}
func Fn7664(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, w, ac, ad, ae, af, c, x, ag, y, i, g, k, l, ah, ai int32
	var aj, d, z, ak, al, A, am, B, n, an, C, ao, ap, aq, D, E int32
	var ar, F, G, o, as, at, H, au, I, av, p, aw, e, J, K, ax int32
	var L, N, ay, O, h, q, r, az, aA, aB, f, P, aC, aD, Q, aE int32
	var R, s, aF, S, aG, aH, aI, T, U, aJ, V, W, t, aK, aL, X int32
	var aM, Y, aN, u, aO, Z, aa, aP, ab, v int32
	j = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == j {
		goto h
	}
	c = w
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ag
k:
	if y <= 0 {
		goto e
	}
	i = j
	g = j
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = 0
	if base.B2i32(k == l)|base.B2i32(g < l) != 0 {
		d = l
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if ah <= g {
		d = 0
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+g<<2)))
	d = aj
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if c != ak {
		e = i
		goto b
	}
	if c == 0 {
		goto m
	}
n:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = base.B2i32(ar == 0)
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G != 0 {
		goto o
	}
	I = F
p:
	if I == 0 {
		goto q
	}
	if i == 2 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	p = Fn7665(m, c, l0, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if p == 0 {
		e = 2
		goto b
	}
	if p != 47 {
		v = p
		goto c
	}
	e = 1
b:
	J = g + 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ax
t:
	if J < L {
		i = e
		g = J
		goto l
	}
	if e != 1 {
		goto e
	}
	m.StepsLeft = b
	return 47
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	ae = Fn6583(m, ad)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		c = base.B2i32(ae == 1208)
		goto i
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return v
e:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if N == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ay
v:
	if 0 < O {
		goto w
	}
x:
	v = 0
	goto c
j:
	y = -1
	goto k
m:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = *(*int32)(unsafe.Add(a, uint32(am)))
	n = *(*int32)(unsafe.Add(a, uint32(A)+12))
	an = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = n - an
	if C != 0 {
		goto y
	}
	if n == 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(B)+16))
	m.StepsLeft = b - 1
	aq = Fn24540(m, ao, ap, n)
	a = m.M
	b = m.StepsLeft
	D = aq
A:
	E = D
B:
	if E != 0 {
		e = i
		goto b
	}
	goto n
y:
	D = C
	goto A
z:
	E = 0
	goto B
o:
	m.StepsLeft = b - 1
	o = Fn6642(m, G, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if o != 0 {
		goto C
	}
D:
	H = 0
E:
	m.StepsLeft = b - 1
	Fn6513(m, o)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	I = H
	goto p
C:
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if at == 0 {
		H = F
		goto E
	}
	goto D
q:
	m.StepsLeft = b
	return 49
r:
	e = 2
	goto b
s:
	L = -1
	goto t
u:
	O = -1
	goto v
w:
	h = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = 0
	if base.B2i32(q == r)|base.B2i32(h < r) != 0 {
		f = r
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if az <= h {
		f = 0
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+h<<2)))
	f = aB
g:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if c != aC {
		goto d
	}
	if c == 0 {
		goto G
	}
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = base.B2i32(aJ == 0)
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if W != 0 {
		goto I
	}
	Y = V
J:
	if Y == 0 {
		goto K
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	u = Fn7665(m, c, l0, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if u == 47 {
		goto d
	}
	if u != 0 {
		v = u
		goto c
	}
	m.StepsLeft = b
	return 48
d:
	Z = h + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aa == 0 {
		goto L
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aP
M:
	if Z < ab {
		h = Z
		goto F
	}
	goto x
G:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aE)))
	s = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = s - aF
	if S != 0 {
		goto N
	}
	if s == 0 {
		goto O
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(R)+16))
	m.StepsLeft = b - 1
	aI = Fn24540(m, aG, aH, s)
	a = m.M
	b = m.StepsLeft
	T = aI
P:
	U = T
Q:
	if U != 0 {
		goto d
	}
	goto H
N:
	T = S
	goto P
O:
	U = 0
	goto Q
I:
	m.StepsLeft = b - 1
	t = Fn6642(m, W, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if t != 0 {
		goto R
	}
S:
	X = 0
T:
	m.StepsLeft = b - 1
	Fn6513(m, t)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Y = X
	goto J
R:
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aL == 0 {
		X = V
		goto T
	}
	goto S
K:
	m.StepsLeft = b
	return 49
L:
	ab = -1
	goto M
}
func Fn7744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, o, c, p, j, e, g, q, r, h, s, t, u, d, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, k, l, Y, n, f int32
	_, _, _, _, _, _, _, _, _ = w, z, B, D, F, J, N, S, U
	i = 0
	o = m.G0
	c = o - 96
	m.G0 = c
	if l1 == i {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = p
e:
	if j <= 0 {
		f = 1
		goto b
	}
	e = l3 + 4
	g = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = 9076928
	m.StepsLeft = a - 1
	q = Fn6356(m, l2, 9067720, c+80)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q <= 0 {
		goto g
	}
	h = 0
	if base.B2i32(l1 == h)|base.B2i32(g < h) != 0 {
		d = h
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s <= g {
		d = 0
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(b, uint32(t+g<<2)))
	d = u
c:
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	if v != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 9076928
	m.StepsLeft = a - 1
	D = Fn6356(m, l2, 9060542, c+48)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 9076928
	m.StepsLeft = a - 1
	F = Fn6356(m, l2, 9033421, c+32)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn7564(m, l2, d+4)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		goto j
	}
	m.StepsLeft = a - 1
	J = Fn6344(m, l2, 9076877)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if L != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 9076928
	m.StepsLeft = a - 1
	U = Fn6356(m, l2, 9060567, c)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
l:
	m.StepsLeft = a - 1
	W = Fn6344(m, l2, 9076877)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		f = 0
		goto b
	}
	k = 1
	l = g + k
	if l1 == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = Y
n:
	if l < n {
		g = l
		goto f
	}
	f = k
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return f
d:
	j = -1
	goto e
a:
	m.StepsLeft = a
	return 0
g:
	f = 0
	goto b
h:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = 9076928
	m.StepsLeft = a - 1
	w = Fn6356(m, l2, 9067829, c - -64)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	z = Fn8518(m, l2, y, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn6344(m, l2, 9076877)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
j:
	f = 0
	goto b
k:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 9076928
	m.StepsLeft = a - 1
	N = Fn6356(m, l2, 9034075, c+16)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	Q = Fn7565(m, l2, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= 0 {
		goto o
	}
	m.StepsLeft = a - 1
	S = Fn6344(m, l2, 9076877)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto l
o:
	f = 0
	goto b
m:
	n = -1
	goto n
}
func Fn7815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, j, q, k, r, s, f, t, u, v, l, w, x, y, z int32
	var A, g, B, C, D, n, E, F, G, H, I, h, J, K, L, o int32
	var N, O, P, Q, R, i, S, T, U, p, V, W, X, Y, c int32
	e = m.G0
	d = e + -64
	m.G0 = d
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if k != 0 {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if s != 0 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if A != 0 {
		goto i
	}
j:
	I = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if I != 0 {
		goto k
	}
l:
	R = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if R != 0 {
		goto m
	}
n:
	c = 1
b:
	m.G0 = d - -64
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn7802(m, l2, j, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn7803(m, l2, 8488494, k, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(d)+48)) = l3
	*(*int32)(unsafe.Add(b, uint32(d)+52)) = 9076928
	f = 0
	m.StepsLeft = a - 1
	t = Fn6356(m, l2, 9034057, e+-16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= 0 {
		c = f
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if v != 0 {
		goto o
	}
	l = 8887378
p:
	m.StepsLeft = a - 1
	w = Fn6344(m, l2, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= 0 {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn6344(m, l2, 9076877)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y <= 0 {
		c = f
		goto b
	}
	goto h
o:
	l = 8885465
	goto p
i:
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = l3
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = 9076928
	g = 0
	m.StepsLeft = a - 1
	B = Fn6356(m, l2, 9032835, e+-32)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		c = g
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if D != 0 {
		goto q
	}
	n = 8887378
r:
	m.StepsLeft = a - 1
	E = Fn6344(m, l2, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		c = g
		goto b
	}
	m.StepsLeft = a - 1
	G = Fn6344(m, l2, 9076877)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		c = g
		goto b
	}
	goto j
q:
	n = 8885465
	goto r
k:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = l3
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = 9076928
	h = 0
	m.StepsLeft = a - 1
	J = Fn6356(m, l2, 9032877, e+-48)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		c = h
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if L != 0 {
		goto s
	}
	o = 8887378
t:
	m.StepsLeft = a - 1
	N = Fn6344(m, l2, o)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N <= 0 {
		c = h
		goto b
	}
	m.StepsLeft = a - 1
	P = Fn6344(m, l2, 9076877)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P <= 0 {
		c = h
		goto b
	}
	goto l
s:
	o = 8885465
	goto t
m:
	*(*int32)(unsafe.Add(b, uint32(d))) = l3
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 9076928
	i = 0
	m.StepsLeft = a - 1
	S = Fn6356(m, l2, 9032771, d)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S <= 0 {
		c = i
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if U != 0 {
		goto u
	}
	p = 8887378
v:
	m.StepsLeft = a - 1
	V = Fn6344(m, l2, p)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V <= 0 {
		c = i
		goto b
	}
	m.StepsLeft = a - 1
	X = Fn6344(m, l2, 9076877)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		c = i
		goto b
	}
	goto n
u:
	p = 8885465
	goto v
}
func Fn7930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, B, c, o, p, C, g, D, E, e, F, G, H, I, J, K int32
	var L, q, N, r, O, P, s, Q, R, t, u, S, T, U, v, w int32
	var V, j, k, x, W, X, y, l, Y, Z, f, h, aa, ab, ac, z int32
	var ad, ae, n, A, af, ag, d int32
	var ah int64
	_, _ = D, G
	i = 0
	B = m.G0
	c = B - 80
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = i
	o = *(*int32)(unsafe.Add(b, uint32(l2)))
	if l0 == i {
		g = i
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn8257(m, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto d
	}
	d = 0
b:
	m.G0 = c + 80
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	D = Fn6324(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn7902(m, l2, l3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn6325(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	j = g
	k = 8804611
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = o
	if l1 == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if y != 0 {
		goto h
	}
	l = c + 72
i:
	m.StepsLeft = a - 1
	Y = Fn7414(m, l, 8857663, k, j, 135, l4, l5)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	f = l
	h = Y
j:
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	aa = Fn7387(m, h, l2, c+76)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7405(m, h)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if aa == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	if z == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	ad = Fn6892(m, z, 1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	if l1 == 0 {
		d = n
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	d = n
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	I = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	J = Fn6636(m, c, I)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, uint32(l2))) = o
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, q, 8552204)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 203, r, r)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7904(m, e)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = q
	goto b
m:
	if g != 0 {
		w = g
		goto n
	}
	s = c + 12
	if s != 0 {
		goto o
	}
p:
	t = c + 16
	u = 0
	S = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	T = Fn6582(m, t, 50, S, u)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto q
	}
	v = u
r:
	w = v
n:
	m.StepsLeft = a - 1
	Fn7904(m, e)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = w
	k = 8569314
	goto f
k:
	ah = *(*int64)(unsafe.Add(b, uint32(c)))
	if uint64(ah) < 2 {
		goto m
	}
	goto l
o:
	Q = *(*int32)(unsafe.Add(b, uint32(e)+4))
	R = *(*int32)(unsafe.Add(b, uint32(Q)))
	*(*int32)(unsafe.Add(b, uint32(s))) = R
	goto p
q:
	v = t
	goto r
g:
	x = c + 72
	m.StepsLeft = a - 1
	W = Fn7414(m, x, 8857663, k, j, 135, l4, l5)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = x
	h = W
	goto j
h:
	l = l1
	goto i
c:
	A = 0
	if f == l1 {
		d = A
		goto b
	}
	af = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn8246(m, af)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = A
	goto b
}
func Fn8267(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, A, B, o, C, c, D, p, q, E, F, r, s, G, t, H int32
	var I, J, K, u, L, N, O, v, P, Q, d, w, R, e, S, i int32
	var j, f, k, T, U, V, l, W, X, x, Y, Z, aa, g, y, z int32
	var ab, ac, ad, ae, af, ag, ah, n int32
	h = 0
	if l0 == h {
		goto h
	}
	m.StepsLeft = a - 1
	c = Fn8242(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		n = h
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if q == 0 {
		goto i
	}
	if p == 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	E = Fn6893(m, c, l0, 135)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
c:
	v = 48
	m.StepsLeft = a - 1
	P = Fn6289(m, 17, c+v, l0+v)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if d != 0 {
		goto l
	}
m:
	n = c
d:
	m.StepsLeft = a
	return n
h:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8560389)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 786690, o, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	y = *(*int32)(unsafe.Add(b, uint32(c)+28))
	z = 1
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = y - z
	if z < y {
		n = h
		goto d
	}
	m.StepsLeft = a - 1
	Fn8241(m, c)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6291(m, 17, c, c+48)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn11771(m, ad)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	Fn6278(m, af, 3454)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
j:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if r != 0 {
		goto n
	}
o:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if G == 0 {
		goto p
	}
q:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8560389)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 224, u, u)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
i:
	if p != 0 {
		goto k
	}
	goto c
r:
	m.StepsLeft = a - 1
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, l0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	goto c
n:
	s = *(*int32)(unsafe.Add(b, uint32(r)+156))
	if s != 0 {
		goto r
	}
	goto o
p:
	t = 0
	m.StepsLeft = a - 1
	H = Fn8237(m, c, q, t, -1, t)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto c
	}
	goto q
l:
	w = 0
	R = m.G0
	e = R - 16
	m.G0 = e
	if d == w {
		goto s
	}
	S = *(*int32)(unsafe.Add(b, uint32(d)))
	i = S
t:
	j = 0
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = j
	if i <= j {
		g = j
		goto e
	}
	f = w
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = 0
	if base.B2i32(d == k)|base.B2i32(f < k) != 0 {
		l = k
		goto f
	}
	T = *(*int32)(unsafe.Add(b, uint32(d)))
	if T <= f {
		l = 0
		goto f
	}
	U = *(*int32)(unsafe.Add(b, uint32(d)+4))
	V = *(*int32)(unsafe.Add(b, uint32(U+f<<2)))
	l = V
f:
	m.StepsLeft = a - 1
	W = Fn7483(m, e+12, l)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	Fn6278(m, Y, 3454)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = 0
e:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = g
	if g == 0 {
		goto b
	}
	goto m
s:
	i = -1
	goto t
g:
	aa = *(*int32)(unsafe.Add(b, uint32(e)+12))
	g = aa
	goto e
v:
	x = f + 1
	if x != i {
		f = x
		goto u
	}
	goto g
	goto g
}
func Fn8331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, z, c, f, A, B, p, C, q, k, d, D, r, E, F, s int32
	var G, H, I, J, K, h, l, L, N, t, O, P, g, i, Q, R int32
	var S, T, U, V, W, u, X, j, v, Y, w, Z, aa, ab, ac, x int32
	var ad, n, ae, e, af, ag, y, ah int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if o != 0 {
		goto e
	}
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8666176)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11755(m, 5, 108, y, y)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	f = Fn8254(m, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	p = Fn8254(m, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f != 0 {
		goto g
	}
	q = 0
h:
	if q == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(p)+68))
	d = 0
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+36)))
	switch D - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		e = d
	}
b:
	m.StepsLeft = a
	return e
e:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if z != 0 {
		goto f
	}
	goto c
a:
	m.StepsLeft = a
	return 0
g:
	q = p
	goto h
j:
	l = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if l == 0 {
		e = d
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if L == 0 {
		e = d
		goto b
	}
	if l1 == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(b, uint32(l2)))
	if N != l {
		e = d
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if t == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	O = Fn6510(m, t)
	b = m.M
	a = m.StepsLeft
	P = base.I32_div_s(O+7, int32(8))
	g = P
m:
	if g <= 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn11757(m, g, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if i == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	R = Fn7281(m, i, k, f)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R <= 0 {
		n = d
		goto d
	}
	T = *(*int32)(unsafe.Add(b, uint32(l2)))
	U = *(*int32)(unsafe.Add(b, uint32(c)+40))
	V = *(*int32)(unsafe.Add(b, uint32(c)+48))
	W = *(*int32)(unsafe.Add(b, uint32(c)+52))
	u = *(*int32)(unsafe.Add(b, uint32(c)+44))
	X = m.G0
	j = X + -64
	m.G0 = j
	v = *(*int32)(unsafe.Add(b, uint32(u)+64))
	if v == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(b, uint32(v)+40))
	w = Y
o:
	m.StepsLeft = a - 1
	Z = Fn6582(m, j, 50, U, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 0 < Z {
		goto p
	}
	x = 0
q:
	m.G0 = j - -64
	if x == 0 {
		n = d
		goto d
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+56))
	*(*int32)(unsafe.Add(b, uint32(l2))) = ad
	n = 1
d:
	m.StepsLeft = a - 1
	Fn11763(m, i, g, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = n
	goto b
i:
	if l1 == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if G != 0 {
		goto s
	}
	m.StepsLeft = a - 1
	J = Fn7280(m, l1, k, f)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = J
t:
	if h <= 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = h
	m.StepsLeft = a
	return 1
r:
	r = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if r == 0 {
		goto v
	}
	m.StepsLeft = a - 1
	E = Fn6510(m, r)
	b = m.M
	a = m.StepsLeft
	F = base.I32_div_s(E+7, int32(8))
	s = F
w:
	*(*int32)(unsafe.Add(b, uint32(l2))) = s
	m.StepsLeft = a
	return 1
v:
	s = -1
	goto w
s:
	m.StepsLeft = a - 1
	H = Fn7281(m, l1, k, f)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = H
	goto t
u:
	m.StepsLeft = a
	return h
k:
	*(*int32)(unsafe.Add(b, uint32(l2))) = l
	m.StepsLeft = a
	return 1
l:
	g = -1
	goto m
n:
	w = 0
	goto o
p:
	m.StepsLeft = a - 1
	ab = Fn8317(m, l1, T, i, g, j, V, W, u, w)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = ab
	goto q
}
func Fn8332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, i, j, f, k, g, l, h, n, o, p, q, r, s, t int32
	var u, v, w, e int32
	c = l2
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	switch l1 - 4097 {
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
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	case 15:
		goto u
	default:
	}
	if l1 == 2 {
		e = 1
		goto b
	}
c:
	e = -2
b:
	m.StepsLeft = d
	return e
a:
	m.StepsLeft = d
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.StepsLeft = d
	return 1
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	goto a
r:
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = d - 1
	Fn6563(m, u)
	a = m.M
	d = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	goto a
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.StepsLeft = d
	return t
p:
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = d - 1
	Fn11761(m, q, 9076928, 0)
	a = m.M
	d = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	if l3 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto a
o:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	goto a
n:
	if c <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	goto a
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	goto a
k:
	h = -2
	if c == h {
		goto w
	}
	if uint32(c-3) < 4294967294 {
		e = h
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(c)
	goto a
t:
	g = -2
	if c <= 0 {
		e = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l == 0 {
		goto d
	}
	e = g
	goto b
h:
	f = -2
	if uint32(c-4) < 4294967293 {
		e = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		e = f
		goto b
	}
	goto d
j:
	if 2 < uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	goto a
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	goto a
f:
	if c < 256 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	goto a
w:
	n = int32(*(*int8)(unsafe.Add(a, uint32(b)+36)))
	m.StepsLeft = d
	return n
e:
	m.StepsLeft = d
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	goto a
}
func Fn8534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, o, p, C, D, h, E, q, r, F, i, G, s, e, H int32
	var I, J, K, j, k, L, N, t, O, P, f, Q, R, c, u, d int32
	var S, T, v, U, V, W, X, Y, w, Z, x, aa, ab, y, ac, ad int32
	var l, g, ae, af, z, ag, ah, n int32
	_, _ = C, Q
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	B = *(*int32)(unsafe.Add(b, uint32(A)))
	if base.B2i32(B == 1) == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if p != 0 {
		n = p
		goto b
	}
	if o == 0 {
		goto f
	}
	c = 0
	u = o
g:
	m.StepsLeft = a - 1
	d = Fn8540(m, l0, u, 256, 3600)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
i:
	l = 0
	if c == l {
		n = l
		goto b
	}
	g = l
j:
	ae = *(*int32)(unsafe.Add(b, uint32(l1)))
	af = *(*int32)(unsafe.Add(b, uint32(ae)))
	if base.B2i32(af == 1) == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if z != 0 {
		goto l
	}
	if c != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	n = g
b:
	m.StepsLeft = a
	return n
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	C = Fn6324(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn11567(m, l0, 5)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(b, uint32(h)+44))
	if q != 0 {
		goto p
	}
	r = 8899797
q:
	F = *(*int32)(unsafe.Add(b, uint32(h)+48))
	m.StepsLeft = a - 1
	i = Fn6768(m, l0, r, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		goto r
	}
	s = 0
	m.StepsLeft = a - 1
	e = Fn6772(m, i, s)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6771(m, i)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if e == 0 {
		j = s
		k = 143
		goto c
	}
	m.StepsLeft = a - 1
	J = Fn6774(m, e, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto s
	}
	j = e
	k = 108
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8785522)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11755(m, 36, k, t, t)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6773(m, j)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = 0
d:
	m.StepsLeft = a - 1
	Q = Fn6325(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		c = f
		u = f
		goto g
	}
a:
	m.StepsLeft = a
	return 0
o:
	f = 0
	goto d
p:
	r = q
	goto q
r:
	j = 0
	k = 144
	goto c
s:
	f = e
	goto d
h:
	T = *(*int32)(unsafe.Add(b, uint32(d)))
	v = *(*int32)(unsafe.Add(b, uint32(T)+52))
	if v != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8654192)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 213, w, w)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = 0
u:
	if x != 0 {
		g = d
		goto j
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8398171)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 212, y, y)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6773(m, d)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto i
t:
	U = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	V = m.T0[v].(func(*base.Module, int32) int32)(m, U)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = V
	goto u
k:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	Fn6773(m, g)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6773(m, c)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a
	return z
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = c
	goto n
}
func Fn9097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, g, y, n, z, ae, af, ag, ah, ai, c, A, B, o, aj, ak int32
	var d, C, h, D, i, al, j, am, E, an, ao, F, ap, aq, G, ar int32
	var as, p, q, r, H, s, t, I, J, at, au, K, u, L, N, O int32
	var P int32
	var v, Q, e, w, f, R, k, S, T, l, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, av, aw, ax, ay int64
	x = 0
	v = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	Q = 3
	e = v << (uint(Q) % 64)
	w = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	f = w << (uint(Q) % 64)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if g != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if ag == 0 {
		c = x
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32, int32))(m, l0 - -64, l0+96)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	c = x
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = f
	A = l0 + 380
	B = A + c
	R = 40
	k = 65280
	S = 24
	T = int64(uint64(e) >> (uint(S) % 64))
	l = 16711680
	U = 8
	V = int64(uint64(e) >> (uint(U) % 64))
	W = 4278190080
	X = 255
	Y = 11
	Z = 27
	aa = 32
	ab = 56
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(e)>>(uint(R)%64))&k | (T&l | V&W | (T&X|(V&k|(v<<(uint(Y)%64)&l|v<<(uint(Z)%64))))<<(uint(aa)%64)) | int64(uint64(e)>>(uint(ab)%64))
	ac = int64(uint64(f) >> (uint(S) % 64))
	ad = int64(uint64(f) >> (uint(U) % 64))
	*(*int64)(unsafe.Add(a, uint32(B))) = int64(uint64(f)>>(uint(R)%64))&k | (ac&l | ad&W | (ac&X|(ad&k|(w<<(uint(Y)%64)&l|w<<(uint(Z)%64))))<<(uint(aa)%64)) | int64(uint64(f)>>(uint(ab)%64))
	o = l0 - -64
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32, int32, int32, int32))(m, o, l0+96, A, c+16)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = av ^ aw
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = ax ^ ay
	if base.B2i32(l1 == 0)|base.B2i32(16 < uint32(l2)) != 0 {
		goto d
	}
	d = 0
	if l2 == d {
		goto e
	}
	C = l2 & 3
	if 4 <= uint32(l2) {
		goto f
	}
	r = d
	H = d
g:
	s = o + r
	t = l1 + r
	I = H
	J = C
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	K = at ^ au | I
	u = 1
	L = J - u
	if L != 0 {
		s = s + u
		t = t + u
		I = K
		J = L
		goto h
	}
	N = K
i:
	O = N & 255
j:
	P = O
k:
	m.StepsLeft = b
	return P
c:
	y = l0 + 380
	n = (g + 15) & -16
	z = n - g
	if z != 0 {
		goto l
	}
m:
	if n != 48 {
		c = n
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, y, 48)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	c = 0
	goto a
l:
	base.MemoryFill(m, y+g, int32(0), z)
	goto m
b:
	m.StepsLeft = b
	return 0
d:
	P = -1
	goto k
e:
	O = 0
	goto j
f:
	h = d
	D = d
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = o + h
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = l1 + h
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	E = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i+E))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j+E))))
	F = 2
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i+F))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j+F))))
	G = 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i+G))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j+G))))
	p = D | (al ^ am) | (an ^ ao) | (ap ^ aq) | (ar ^ as)
	q = h + 4
	if l2&-4 != q {
		h = q
		D = p
		goto n
	}
	if C == 0 {
		N = p
		goto i
	}
	r = q
	H = p
	goto g
}
func Fn9539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, d, g, i, aq, ar, bf, J, ai, as, K, L, t, at, bg, au int32
	var u, av, c, j, aw, ax, bh, N, aj, ay, O, P, v, az, bi, aA int32
	var w, aB, h, e, aC, aD, bj, Q, ak, aE, R, S, x, aF, bk, aG int32
	var y, aH, k, bl, bm, l, aI, aJ, bn, T, al, aK, U, V, z, aL int32
	var bo, aM, A, aN, bp, bq, aO, br, bs, aP, n, aQ, aR, bt, W, am int32
	var aS, X, Y, B, aT, bu, aU, C, aV, o, aW, aX, bv, Z, an, aY int32
	var aa, ab, D, aZ, bw, a0, E, a1, p, a2, a3, bx, ac, ao, a4, ad int32
	var ae, F, a5, by, a6, G, a7, q, a8, a9, bz, af, ap, ba, ag, ah int32
	var H, bb, bA, bc, I, bd, bB, bC, f int32
	var r, s int64
	be = m.G0
	d = be - 96
	m.G0 = d
	if l1 != 29 {
		f = -2
		goto a
	}
	g = 0
	if base.B2i32(l0 == g)|base.B2i32(l2 != 48) != 0 {
		f = g
		goto a
	}
	i = 48
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = aq + 384
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ar
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bf + base.B2i32(uint32(ar) < uint32(aq)) + 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if J != 0 {
		goto k
	}
	L = l3
	t = i
l:
	at = int32(uint32(t) >> 6)
	if at != 0 {
		goto m
	}
	au = L
	u = t
n:
	if u == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = u
	if u == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+24, au, u)
c:
	av = 1
o:
	if av == 0 {
		f = g
		goto a
	}
	c = l0 + 92
	j = 48
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = aw + 384
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bh + base.B2i32(uint32(ax) < uint32(aw)) + 0
	N = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if N != 0 {
		goto p
	}
	P = l3
	v = j
q:
	az = int32(uint32(v) >> 6)
	if az != 0 {
		goto r
	}
	aA = P
	w = v
s:
	if w == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
	if w == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+120, aA, w)
d:
	aB = 1
t:
	if aB <= 0 {
		f = g
		goto a
	}
	r = 3906369333256140342
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = r
	h = 48
	e = d + h
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = aC + 384
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aD
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bj + base.B2i32(uint32(aD) < uint32(aC)) + 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if Q != 0 {
		goto u
	}
	S = e
	x = h
v:
	aF = int32(uint32(x) >> 6)
	if aF != 0 {
		goto w
	}
	aG = S
	y = x
x:
	if y == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = y
	if y == 0 {
		goto e
	}
	base.MemoryCopy(m, l0+24, aG, y)
e:
	aH = 1
y:
	if aH == 0 {
		f = g
		goto a
	}
	k = d + 32
	m.StepsLeft = b - 1
	bl = Fn7153(m, k, l0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl == 0 {
		f = g
		goto a
	}
	l = 40
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = aI + 320
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aJ
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bn + base.B2i32(uint32(aJ) < uint32(aI)) + 0
	T = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if T != 0 {
		goto z
	}
	V = e
	z = l
A:
	aL = int32(uint32(z) >> 6)
	if aL != 0 {
		goto B
	}
	aM = V
	A = z
C:
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = A
	if A == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+120, aM, A)
f:
	aN = 1
D:
	if aN == 0 {
		f = g
		goto a
	}
	m.StepsLeft = b - 1
	bp = Fn8617(m, d, c)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if bp == 0 {
		f = g
		goto a
	}
	base.MemoryFill(m, l0+16, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	base.MemoryFill(m, l0+112, int32(0), int32(76))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1009589776
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c))) = -1167088121787636991
	aO = 48
	m.StepsLeft = b - 1
	br = Fn7150(m, l0, l3, aO)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	bs = Fn8614(m, l0+92, l3, aO)
	a = m.M
	b = m.StepsLeft
	aP = bs
F:
	if aP <= 0 {
		f = g
		goto a
	}
	s = 6655295901103053916
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = s
	n = 48
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = aQ + 384
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aR
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bt + base.B2i32(uint32(aR) < uint32(aQ)) + 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if W != 0 {
		goto G
	}
	Y = e
	B = n
H:
	aT = int32(uint32(B) >> 6)
	if aT != 0 {
		goto I
	}
	aU = Y
	C = B
J:
	if C == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = C
	if C == 0 {
		goto g
	}
	base.MemoryCopy(m, l0+24, aU, C)
g:
	aV = 1
K:
	if aV == 0 {
		f = g
		goto a
	}
	o = 16
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aX = aW + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aX
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bv + base.B2i32(uint32(aX) < uint32(aW)) + 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if Z != 0 {
		goto L
	}
	ab = k
	D = o
M:
	aZ = int32(uint32(D) >> 6)
	if aZ != 0 {
		goto N
	}
	a0 = ab
	E = D
O:
	if E == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = E
	if E == 0 {
		goto h
	}
	base.MemoryCopy(m, l0+24, a0, E)
h:
	a1 = 1
P:
	if a1 == 0 {
		f = g
		goto a
	}
	p = 40
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a3 = a2 + 320
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a3
	bx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bx + base.B2i32(uint32(a3) < uint32(a2)) + 0
	ac = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if ac != 0 {
		goto Q
	}
	ae = e
	F = p
R:
	a5 = int32(uint32(F) >> 6)
	if a5 != 0 {
		goto S
	}
	a6 = ae
	G = F
T:
	if G == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = G
	if G == 0 {
		goto i
	}
	base.MemoryCopy(m, l0+120, a6, G)
i:
	a7 = 1
U:
	if a7 == 0 {
		f = g
		goto a
	}
	q = 20
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = a8 + 160
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a9
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bz + base.B2i32(uint32(a9) < uint32(a8)) + 0
	af = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if af != 0 {
		goto V
	}
	ah = d
	H = q
W:
	bb = int32(uint32(H) >> 6)
	if bb != 0 {
		goto X
	}
	bc = ah
	I = H
Y:
	if I == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = I
	if I == 0 {
		goto j
	}
	base.MemoryCopy(m, l0+120, bc, I)
j:
	bd = 1
Z:
	if bd == 0 {
		f = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn6422(m, k, 16)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6422(m, d, 20)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	f = 1
a:
	m.G0 = d + 96
	m.StepsLeft = b
	return f
m:
	m.StepsLeft = b - 1
	Fn7151(m, l0, L, at)
	a = m.M
	b = m.StepsLeft
	au = L + t&-64
	u = t & 63
	goto n
aa:
	base.MemoryCopy(m, as, l3, i)
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bg + i
	av = 1
	goto o
k:
	ai = l0 + 24
	as = ai + J
	if uint32(i+J|i) < 64 {
		goto aa
	}
	K = 64 - J
	if K != 0 {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	Fn7151(m, l0, ai, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, ai, int32(0), int32(68))
	L = l3 + K
	t = i - K
	goto l
ab:
	base.MemoryCopy(m, as, l3, K)
	goto ac
r:
	m.StepsLeft = b - 1
	Fn8615(m, c, P, az)
	a = m.M
	b = m.StepsLeft
	aA = P + v&-64
	w = v & 63
	goto s
ad:
	base.MemoryCopy(m, ay, l3, j)
	bi = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bi + j
	aB = 1
	goto t
p:
	aj = l0 + 120
	ay = aj + N
	if uint32(j+N|j) < 64 {
		goto ad
	}
	O = 64 - N
	if O != 0 {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	Fn8615(m, c, aj, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, aj, int32(0), int32(68))
	P = l3 + O
	v = j - O
	goto q
ae:
	base.MemoryCopy(m, ay, l3, O)
	goto af
w:
	m.StepsLeft = b - 1
	Fn7151(m, l0, S, aF)
	a = m.M
	b = m.StepsLeft
	aG = S + x&-64
	y = x & 63
	goto x
ag:
	base.MemoryCopy(m, aE, e, h)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bk + h
	aH = 1
	goto y
u:
	ak = l0 + 24
	aE = ak + Q
	if uint32(h+Q|h) < 64 {
		goto ag
	}
	R = 64 - Q
	if R != 0 {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	Fn7151(m, l0, ak, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, ak, int32(0), int32(68))
	S = e + R
	x = h - R
	goto v
ah:
	base.MemoryCopy(m, aE, e, R)
	goto ai
b:
	m.StepsLeft = b
	return 0
B:
	m.StepsLeft = b - 1
	Fn8615(m, c, V, aL)
	a = m.M
	b = m.StepsLeft
	aM = V + z&-64
	A = z & 63
	goto C
aj:
	base.MemoryCopy(m, aK, e, l)
	bo = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bo + l
	aN = 1
	goto D
z:
	al = l0 + 120
	aK = al + T
	if uint32(l+T|l) < 64 {
		goto aj
	}
	U = 64 - T
	if U != 0 {
		goto ak
	}
al:
	m.StepsLeft = b - 1
	Fn8615(m, c, al, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, al, int32(0), int32(68))
	V = e + U
	z = l - U
	goto A
ak:
	base.MemoryCopy(m, aK, e, U)
	goto al
E:
	aP = 0
	goto F
I:
	m.StepsLeft = b - 1
	Fn7151(m, l0, Y, aT)
	a = m.M
	b = m.StepsLeft
	aU = Y + B&-64
	C = B & 63
	goto J
am:
	base.MemoryCopy(m, aS, e, n)
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bu + n
	aV = 1
	goto K
G:
	am = l0 + 24
	aS = am + W
	if uint32(n+W|n) < 64 {
		goto am
	}
	X = 64 - W
	if X != 0 {
		goto an
	}
ao:
	m.StepsLeft = b - 1
	Fn7151(m, l0, am, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, am, int32(0), int32(68))
	Y = e + X
	B = n - X
	goto H
an:
	base.MemoryCopy(m, aS, e, X)
	goto ao
N:
	m.StepsLeft = b - 1
	Fn7151(m, l0, ab, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = ab + D&-64
	E = D & 63
	goto O
ap:
	base.MemoryCopy(m, aY, k, o)
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bw + o
	a1 = 1
	goto P
L:
	an = l0 + 24
	aY = an + Z
	if uint32(o+Z|o) < 64 {
		goto ap
	}
	aa = 64 - Z
	if aa != 0 {
		goto aq
	}
ar:
	m.StepsLeft = b - 1
	Fn7151(m, l0, an, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, an, int32(0), int32(68))
	ab = k + aa
	D = o - aa
	goto M
aq:
	base.MemoryCopy(m, aY, k, aa)
	goto ar
S:
	m.StepsLeft = b - 1
	Fn8615(m, c, ae, a5)
	a = m.M
	b = m.StepsLeft
	a6 = ae + F&-64
	G = F & 63
	goto T
as:
	base.MemoryCopy(m, a4, e, p)
	by = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = by + p
	a7 = 1
	goto U
Q:
	ao = l0 + 120
	a4 = ao + ac
	if uint32(p+ac|p) < 64 {
		goto as
	}
	ad = 64 - ac
	if ad != 0 {
		goto at
	}
au:
	m.StepsLeft = b - 1
	Fn8615(m, c, ao, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, ao, int32(0), int32(68))
	ae = e + ad
	F = p - ad
	goto R
at:
	base.MemoryCopy(m, a4, e, ad)
	goto au
X:
	m.StepsLeft = b - 1
	Fn8615(m, c, ah, bb)
	a = m.M
	b = m.StepsLeft
	bc = ah + H&-64
	I = H & 63
	goto Y
av:
	base.MemoryCopy(m, ba, d, q)
	bA = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bA + q
	bd = 1
	goto Z
V:
	ap = l0 + 120
	ba = ap + af
	if uint32(q+af|q) < 64 {
		goto av
	}
	ag = 64 - af
	if ag != 0 {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	Fn8615(m, c, ap, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, ap, int32(0), int32(68))
	ah = d + ag
	H = q - ag
	goto W
aw:
	base.MemoryCopy(m, ba, d, ag)
	goto ax
}
func Fn9588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, d, L, j, N, A, q, B, O, b, r, C, D, h, P, E int32
	var Q, R, S, k, e, s, l, t, u, F, G, T, U, V, H, I int32
	var v, n, w, o, W, x, X, Y, y, J, Z, aa, ab, K, z, p int32
	var i, f int32
	g = 0
	d = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	L = m.G0
	j = L - 2048
	m.G0 = j
	N = *(*int32)(unsafe.Add(c, uint32(d)+132))
	if N == -1 {
		f = g
		goto a
	}
	if l2 == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(c, uint32(d)))
	q = 0
	if A == q {
		b = q
		goto e
	}
	B = *(*int32)(unsafe.Add(c, uint32(A)))
	if B == 0 {
		b = q
		goto e
	}
	O = *(*int32)(unsafe.Add(c, uint32(B)+4))
	b = O
e:
	if b == 0 {
		f = g
		goto a
	}
	r = *(*int32)(unsafe.Add(c, uint32(d)+132))
	if 0 < r {
		goto f
	}
	k = l1
	e = l2
g:
	s = base.I32_div_u_s(e-1, b)
	l = base.I32_div_s(int32(2048), b)
	if l != 0 {
		goto h
	}
	if uint32(e) <= uint32(b) {
		p = k
		i = e
		goto c
	}
	y = k
	J = e
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = *(*int32)(unsafe.Add(c, uint32(d)))
	m.StepsLeft = a - 1
	aa = Fn8587(m, Z, d+68, y, b)
	c = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa <= 0 {
		f = g
		goto a
	}
	K = y + b
	z = J - b
	if uint32(b) < uint32(z) {
		y = K
		J = z
		goto i
	}
	p = K
	i = z
c:
	if i != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(c, uint32(d)+132)) = i
d:
	f = 1
a:
	m.G0 = j + 2048
	m.StepsLeft = a
	return f
f:
	C = d + 100
	D = b - r
	if uint32(l2) < uint32(D) {
		goto l
	}
	h = D
m:
	if h != 0 {
		goto n
	}
o:
	P = *(*int32)(unsafe.Add(c, uint32(d)+132))
	*(*int32)(unsafe.Add(c, uint32(d)+132)) = P + h
	E = l2 - h
	if E == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(c, uint32(d)))
	m.StepsLeft = a - 1
	R = Fn8587(m, Q, d+68, C, b)
	c = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R <= 0 {
		f = g
		goto a
	}
	k = l1 + h
	e = E
	goto g
l:
	h = l2
	goto m
n:
	base.MemoryCopy(m, r+C, l1, h)
	goto o
b:
	m.StepsLeft = a
	return 0
h:
	if uint32(l) < uint32(s) {
		goto p
	}
	n = k
	w = e
	o = s
q:
	if o == 0 {
		p = n
		i = w
		goto c
	}
	W = *(*int32)(unsafe.Add(c, uint32(d)))
	x = o * b
	m.StepsLeft = a - 1
	X = Fn8587(m, W, j, n, x)
	c = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X <= 0 {
		f = g
		goto a
	}
	if b != 0 {
		goto r
	}
s:
	p = n + x
	i = w - x
	goto c
p:
	t = b * l
	u = k
	F = e
	G = s
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = *(*int32)(unsafe.Add(c, uint32(d)))
	m.StepsLeft = a - 1
	U = Fn8587(m, T, j, u, t)
	c = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U <= 0 {
		f = g
		goto a
	}
	H = u + t
	I = F - t
	v = G - l
	if uint32(l) < uint32(v) {
		u = H
		F = I
		G = v
		goto t
	}
	n = H
	w = I
	o = v
	goto q
r:
	base.MemoryCopy(m, d+68, j+(o-1)*b, b)
	goto s
j:
	base.MemoryCopy(m, d+100, p, i)
	goto k
}
func Fn9835(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var b, d, j, n, h, f, o, p, q, r, k, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, i, g, Z, aa, ab int32
	var ac, l, ad, c, ae int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == b {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if n != 1 {
		m.StepsLeft = e
		return 0
	}
b:
	h = 0
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	f = d + h
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+28))))
	if o != 0 {
		c = b
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f+29))))
	if p != 0 {
		c = b
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f+30))))
	if q != 0 {
		c = b
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f+31))))
	if r != 0 {
		c = b
		goto a
	}
	k = h + 4
	if k != 32 {
		h = k
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	if s != 0 {
		c = b
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+61)))
	if t != 0 {
		c = b
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	if u != 0 {
		c = b
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+63)))
	if v != 0 {
		c = b
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if w != 0 {
		c = b
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+65)))
	if x != 0 {
		c = b
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+66)))
	if y != 0 {
		c = b
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+67)))
	if z != 0 {
		c = b
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	if A != 0 {
		c = b
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if B != 0 {
		c = b
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+70)))
	if C != 0 {
		c = b
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+71)))
	if D != 0 {
		c = b
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if E != 0 {
		c = b
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+73)))
	if F != 0 {
		c = b
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+74)))
	if G != 0 {
		c = b
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+75)))
	if H != 0 {
		c = b
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	if I != 0 {
		c = b
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+77)))
	if J != 0 {
		c = b
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+78)))
	if K != 0 {
		c = b
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if L != 0 {
		c = b
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if N != 0 {
		c = b
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+81)))
	if O != 0 {
		c = b
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+82)))
	if P != 0 {
		c = b
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if Q != 0 {
		c = b
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if R != 0 {
		c = b
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if S != 0 {
		c = b
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+86)))
	if T != 0 {
		c = b
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if U != 0 {
		c = b
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+88)))
	if V != 0 {
		c = b
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+89)))
	if W != 0 {
		c = b
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+90)))
	if X != 0 {
		c = b
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+91)))
	if Y != 0 {
		c = b
		goto a
	}
	i = 0
d:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	g = d + i
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g+96))))
	if Z != 0 {
		c = b
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g+97))))
	if aa != 0 {
		c = b
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g+98))))
	if ab != 0 {
		c = b
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g+99))))
	if ac != 0 {
		c = b
		goto a
	}
	l = i + 4
	if l != 48 {
		i = l
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+92))
	c = base.B2i32(ad == 0)
a:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae == 0 {
	}
e:
	m.StepsLeft = e
	return c
	goto e
}
func Fn9902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ah, ai, t, f, u, aj, v, w, g, ak, al, x, h, y, am, z int32
	var A, i, an, ao, B, j, C, ap, D, E, k, aq, ar, F, l, G int32
	var as, H, I, c, at, n, J, au, av, aw, K, L, ax, N, o, O int32
	var ay, P, Q, p, az, aA, R, q, S, aB, T, U, d, aC, aD, aE int32
	var aF, V, aG, W, r, X, aH, Y, Z, e, aI, aJ, aK, aL, aa, aM int32
	var ab, s, ac, aN, ad, ae, af, aO, aP, ag, aQ int32
	m.StepsLeft = a - 1
	ah = Fn9882(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == 0 {
		goto d
	}
	f = l1
	u = t
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aj = Fn24546(m, 8411637, u)
	b = m.M
	a = m.StepsLeft
	if aj == 0 {
		goto r
	}
	v = f + 20
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w != 0 {
		f = v
		u = w
		goto q
	}
d:
	g = 0
s:
	if g == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	ak = Fn6719(m, g, l0+32)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if x == 0 {
		goto f
	}
	h = l1
	y = x
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	am = Fn24546(m, 8542709, y)
	b = m.M
	a = m.StepsLeft
	if am == 0 {
		goto u
	}
	z = h + 20
	A = *(*int32)(unsafe.Add(b, uint32(z)))
	if A != 0 {
		h = z
		y = A
		goto t
	}
f:
	i = 0
v:
	if i == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	an = Fn6719(m, i, l0+44)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto g
	}
	goto b
r:
	g = f
	goto s
g:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	if B == 0 {
		goto h
	}
	j = l1
	C = B
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ap = Fn24546(m, 8411630, C)
	b = m.M
	a = m.StepsLeft
	if ap == 0 {
		goto x
	}
	D = j + 20
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	if E != 0 {
		j = D
		C = E
		goto w
	}
h:
	k = 0
y:
	if k == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	aq = Fn6719(m, k, l0+48)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto i
	}
	goto b
u:
	i = h
	goto v
i:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)))
	if F == 0 {
		goto j
	}
	l = l1
	G = F
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	as = Fn24546(m, 8785921, G)
	b = m.M
	a = m.StepsLeft
	if as == 0 {
		goto A
	}
	H = l + 20
	I = *(*int32)(unsafe.Add(b, uint32(H)))
	if I != 0 {
		l = H
		G = I
		goto z
	}
j:
	c = 0
B:
	if c == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if at != 5 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	au = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	av = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11763(m, au, av, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = 0
	K = 0
	if base.B2i32(J == K)|base.B2i32(n == K) != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	L = Fn6312(m, J, n)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = L
	if L == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = n
k:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(b, uint32(l1)))
	if N == 0 {
		goto l
	}
	o = l1
	O = N
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ay = Fn24546(m, 8475644, O)
	b = m.M
	a = m.StepsLeft
	if ay == 0 {
		goto D
	}
	P = o + 20
	Q = *(*int32)(unsafe.Add(b, uint32(P)))
	if Q != 0 {
		o = P
		O = Q
		goto C
	}
l:
	p = 0
E:
	if p == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	az = Fn6724(m, p, l0+20)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto m
	}
	goto b
x:
	k = j
	goto y
c:
	m.StepsLeft = a
	return 0
A:
	c = l
	goto B
m:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(b, uint32(l1)))
	if R == 0 {
		goto n
	}
	q = l1
	S = R
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aB = Fn24546(m, 8429822, S)
	b = m.M
	a = m.StepsLeft
	if aB == 0 {
		goto G
	}
	T = q + 20
	U = *(*int32)(unsafe.Add(b, uint32(T)))
	if U != 0 {
		q = T
		S = U
		goto F
	}
n:
	d = 0
H:
	if d != 0 {
		goto I
	}
J:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(b, uint32(l1)))
	if W == 0 {
		goto o
	}
	r = l1
	X = W
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aH = Fn24546(m, 8508458, X)
	b = m.M
	a = m.StepsLeft
	if aH == 0 {
		goto L
	}
	Y = r + 20
	Z = *(*int32)(unsafe.Add(b, uint32(Y)))
	if Z != 0 {
		r = Y
		X = Z
		goto K
	}
o:
	e = 0
M:
	if e != 0 {
		goto N
	}
O:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ab == 0 {
		goto p
	}
	s = l1
	ac = ab
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aN = Fn24546(m, 8533540, ac)
	b = m.M
	a = m.StepsLeft
	if aN == 0 {
		goto Q
	}
	ad = s + 20
	ae = *(*int32)(unsafe.Add(b, uint32(ad)))
	if ae != 0 {
		s = ad
		ac = ae
		goto P
	}
p:
	af = 0
R:
	if af == 0 {
		goto S
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8494126)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524556, ag, ag)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
D:
	p = o
	goto E
G:
	d = q
	goto H
I:
	aC = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if aC != 4 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	Fn11761(m, aD, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	V = Fn6309(m, aF)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = V
	if V == 0 {
		goto c
	}
	goto J
L:
	e = r
	goto M
N:
	aI = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if aI != 4 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn11761(m, aJ, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	aa = Fn6309(m, aL)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = aa
	if aa == 0 {
		goto c
	}
	goto O
Q:
	af = s
	goto R
S:
	m.StepsLeft = a
	return 1
}
func Fn10042(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, b, d, H, I, e, f, k, u, g, h, l, i, v, w, n int32
	var x, o, y, p, z, q, A, r, B, s, C, t, j, D, E, J int32
	var F int32
	G = m.G0
	b = G - 16
	m.G0 = b
	d = 0
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	H = Fn6702(m, l1, 9, b+8)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		goto c
	}
	e = 131072
	f = l0 + d
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	u = e - k
	g = 8511490
	h = 31
	l = u & (k - g) >> (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	i = -1
	v = l ^ i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = 4
	n = *(*int32)(unsafe.Add(a, uint32(f+w)))
	x = e - n
	o = x & (n - g) >> (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	y = o ^ i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	p = *(*int32)(unsafe.Add(a, uint32(f+8)))
	z = e - p
	q = z & (p - g) >> (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	A = q ^ i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	r = *(*int32)(unsafe.Add(a, uint32(f+12)))
	B = e - r
	s = B & (r - g) >> (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	C = s ^ i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = 8511489
	D = x&y | o&(j-n)
	*(*int32)(unsafe.Add(a, uint32(t))) = u&v | l&(j-k) | D<<18
	E = B&C | s&(j-r)
	J = int32(uint32(E) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = (z&A|q&(j-p))<<(uint(w)%32) | int32(uint32(D)>>14) | E<<22
	if uint32(d) < 1008 {
		d = d + 16
		goto a
	}
	F = 1
d:
	m.G0 = b + 16
	m.StepsLeft = c
	return F
c:
	F = 0
	goto d
b:
	m.StepsLeft = c
	return 0
}
func Fn10054(m *base.Module, l0 int32) {
	a := m.StepsLeft
	b := m.M
	var K, c, i, e, f, u, v, h, j, k, g, w, x, y, l, n int32
	var z, d, o, p, A, B, q, C, r, D, s, E, t, F, G, H int32
	var I int32
	var L, N, J int64
	K = m.G0
	c = K - 16
	i = 256
	e = 1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = int32(uint32(i) >> 1)
		if 0 < e {
			u = 2
			v = 0
			h = v
			j = l0
			k = v
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if f != 0 {
					L = int64(*(*uint32)(unsafe.Add(b, uint32(e<<(uint(u)%32)+10933312+k<<2))))
					g = j
					w = h
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						x = *(*int32)(unsafe.Add(b, uint32(g)))
						y = g + f<<(uint(u)%32)
						N = int64(*(*uint32)(unsafe.Add(b, uint32(y))))
						J = N * L
						l = base.I32_wrap_i64(int64(uint64(J*4236238847&4294967295*8380417+J) >> 32))
						n = 8380417
						z = l - n
						d = -1
						o = 31
						p = z & (l ^ d) >> (uint(o) % 32)
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
						A = p ^ d
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = A
						B = z&A | l&p
						q = x + B
						C = q - n
						r = C & (q ^ d) >> (uint(o) % 32)
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = r
						D = r ^ d
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = D
						*(*int32)(unsafe.Add(b, uint32(g))) = D&C | q&r
						s = x - B
						E = s + n
						t = s & (E ^ d) >> (uint(o) % 32)
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = t
						F = t ^ d
						*(*int32)(unsafe.Add(b, uint32(c)+12)) = F
						*(*int32)(unsafe.Add(b, uint32(y))) = F&s | E&t
						G = w + 1
						if uint32(G) < uint32(f+h) {
							g = g + 4
							w = G
							continue
						}
						break
						break
					}
				} else {
				}
				H = k + 1
				if H != e {
					h = h + i&510
					j = j + f<<3
					k = H
					continue
				}
				break
				break
			}
		} else {
		}
		I = e << 1
		if I < 256 {
			i = f
			e = I
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn10151(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, o, b, j, p, q, k, d, r, e, s, t, u, v, w, x int32
	var y, l, z, A, B, C, D, E, F, n, G, H, I, J, K, h int32
	var f, g, L, N, O, P, Q, R, S, T int64
	i = 0
	o = m.G0
	b = o - 112
	m.G0 = b
	j = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if base.B2i32(p == i)|base.B2i32(l1&3 == i) != 0 {
		h = j
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q == 0 {
		h = j
		goto c
	}
	k = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = c - 1
	e = Fn11757(m, r, 9076928, k)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	if l1&1 != 0 {
		goto d
	}
	g = 6148914691236517205
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = c - 1
	x = Fn10132(m, e, w, b+48, b+80, l0)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = x
e:
	if l != 1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = c - 1
	A = Fn10136(m, b+16, e, z, l0)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 1 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	N = *(*int64)(unsafe.Add(a, uint32(b)+48))
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	P = *(*int64)(unsafe.Add(a, uint32(b)+56))
	Q = *(*int64)(unsafe.Add(a, uint32(b+32)))
	R = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	S = *(*int64)(unsafe.Add(a, uint32(b+40)))
	T = *(*int64)(unsafe.Add(a, uint32(b+72)))
	if base.B2i32(L^N|(O^P)|(Q^R|(S^T)) == 0) == 0 {
		goto b
	}
	n = 1
f:
	m.StepsLeft = c - 1
	Fn6422(m, b+80, 32)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6422(m, b+48, 32)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6422(m, b+16, 32)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = c - 1
	Fn11763(m, e, J, 9076928, 0)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = n
c:
	m.G0 = b + 112
	m.StepsLeft = c
	return h
b:
	m.StepsLeft = c - 1
	Fn11753(m)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn11754(m, 9076928, 0, 8429046)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	m.StepsLeft = c - 1
	Fn11755(m, 57, 158, 8674503, b)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		n = k
		goto f
	}
a:
	m.StepsLeft = c
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = c - 1
	u = Fn10135(m, e, t, b+48, l0)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = u
	goto e
}
func Fn10158(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, c, n, f, e, j, g, h, k, t, u, i, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, o, p, Q, R, S, T, U, q, V, W, l, X, Y, r int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	s = m.G0
	d = s - 80
	m.G0 = d
	if l1 != 4 {
		l = 0
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	f = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = n
	if f != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if v == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	w = Fn10127(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	Fn11763(m, f, N, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6422(m, d+16, 64)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = c
j:
	m.G0 = d + 80
	m.StepsLeft = b
	return r
c:
	m.StepsLeft = b - 1
	Fn6422(m, d+16, 64)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10118(m, l)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = 0
	goto j
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		l = c
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	Fn11763(m, f, V, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = c
	goto c
e:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, o)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	m.StepsLeft = b - 1
	Fn11755(m, 57, 158, p, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if y == 0 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if z&4 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	A = Fn10127(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	C = Fn10159(m, f, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	goto b
i:
	e = d + 16
	j = 0
	if c == j {
		k = j
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if g == 0 {
		k = j
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ac
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ad = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ag
	k = 1
h:
	if k == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = f + u - 32
	ah = *(*int64)(unsafe.Add(a, uint32(i+24)))
	ai = *(*int64)(unsafe.Add(a, uint32(i)))
	aj = *(*int64)(unsafe.Add(a, uint32(d)+48))
	ak = *(*int64)(unsafe.Add(a, uint32(i+8)))
	al = *(*int64)(unsafe.Add(a, uint32(d+56)))
	am = *(*int64)(unsafe.Add(a, uint32(i+16)))
	an = *(*int64)(unsafe.Add(a, uint32(d - -64)))
	ao = *(*int64)(unsafe.Add(a, uint32(d+72)))
	if ai^aj|(ak^al)|(am^an|(ao^ah)) == 0 {
		goto f
	}
	o = 8785661
	p = 8785839
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	G = Fn10126(m, f, F, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	J = Fn10151(m, c, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	goto d
k:
	o = 8788536
	p = 8404410
	goto e
}
func Fn11319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	l := m.StepsLeft
	a := m.M
	var aJ, L, c, aK, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, N, O, ak, al, am, n, P, an, aL, aM, o, d, b, aN, aO int32
	var aP, aQ, aR, aS, e, aT, f, g, aU, h, aV, ao, aW, aX, p, aY int32
	var aZ, a0, a1, ap, a2, q, a3, a4, a5, a6, aq, a7, a8, r, a9, ba int32
	var bb, bc, ar, bd, be, s, bf, bg, bh, bi, as, bj, t, bk, bl, bm int32
	var bn, at, bo, bp, u, bq, br, bs, bt, au, bu, bv, v, bw, bx, by int32
	var bz, av, bA, w, bB, bC, bD, bE, aw, bF, bG, x, bH, bI, bJ, bK int32
	var ax, bL, bM, y, bN, bO, bP, bQ, Q, bR, z, bS, bT, bU, bV, R int32
	var bW, bX, bY, A, B, i, bZ, b0, C, b1, D, E, b2, F, b3, ay int32
	var b4, b5, G, b6, b7, b8, b9, az, ca, H, cb, cc, cd, ce, aA, cf int32
	var cg, I, ch, ci, cj, ck, aB, aC, S, J, aD, aE, T, j, k, U int32
	var cl, cm, cn, K, V, aF, aG, co, aH, cp, aI, cq, cr, cs, ct, W int32
	aJ = m.G0
	L = 16
	c = aJ - L
	m.G0 = c
	aK = *(*int32)(unsafe.Add(a, uint32(l5)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ae)
	af = 24
	ag = 8
	ah = X | (Z<<(uint(L)%32) | aa<<(uint(af)%32) | Y<<(uint(ag)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	ai = ab | (ad<<(uint(L)%32) | ae<<(uint(af)%32) | ac<<(uint(ag)%32))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	aj = aK & 7
	if l2 == 0 {
		W = aj
	} else {
		N = l0
		O = l1
		ak = l2
		al = ah
		am = ai
		n = aj
		P = 0
		for {
			l--
			if l < 0 {
				l = base.StepsOut(m, l)
			}
			if n == 0 {
				an = *(*int32)(unsafe.Add(a, uint32(c)+4))
				aL = *(*int32)(unsafe.Add(a, uint32(l3)))
				aM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
				o = base.I32_rotl(an+aL, aM)
				d = 6
				b = 1020
				aN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(d)%32))&b)+uint32(_consts[43])))
				aO = *(*int32)(unsafe.Add(a, uint32(l3)+88))
				aP = *(*int32)(unsafe.Add(a, uint32(l3)+64))
				aQ = *(*int32)(unsafe.Add(a, uint32(l3)+40))
				aR = *(*int32)(unsafe.Add(a, uint32(l3)+16))
				aS = *(*int32)(unsafe.Add(a, uint32(c)))
				e = 14
				aT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(e)%32))&b)+uint32(_consts[44])))
				f = 255
				g = 2
				aU = *(*int32)(unsafe.Add(a, uint32(o&f<<(uint(g)%32))+uint32(_consts[45])))
				h = 22
				aV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(h)%32))&b)+uint32(_consts[46])))
				ao = aS ^ (aT + (aU ^ aN - aV))
				aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
				aX = *(*int32)(unsafe.Add(a, uint32(l3)+12))
				p = base.I32_rotl(ao^aW, aX)
				aY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(e)%32))&b)+uint32(_consts[44])))
				aZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(h)%32))&b)+uint32(_consts[46])))
				a0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(d)%32))&b)+uint32(_consts[43])))
				a1 = *(*int32)(unsafe.Add(a, uint32(p&f<<(uint(g)%32))+uint32(_consts[45])))
				ap = an ^ (aY ^ (aZ + (a0 - a1)))
				a2 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
				q = base.I32_rotl(aR-ap, a2)
				a3 = *(*int32)(unsafe.Add(a, uint32(q&f<<(uint(g)%32))+uint32(_consts[45])))
				a4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(d)%32))&b)+uint32(_consts[43])))
				a5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(h)%32))&b)+uint32(_consts[46])))
				a6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(e)%32))&b)+uint32(_consts[44])))
				aq = a3 + a4 ^ a5 - a6 ^ ao
				a7 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
				a8 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
				r = base.I32_rotl(aq+a7, a8)
				a9 = *(*int32)(unsafe.Add(a, uint32(r&f<<(uint(g)%32))+uint32(_consts[45])))
				ba = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(d)%32))&b)+uint32(_consts[43])))
				bb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(h)%32))&b)+uint32(_consts[46])))
				bc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(e)%32))&b)+uint32(_consts[44])))
				ar = a9 ^ ba - bb + bc ^ ap
				bd = *(*int32)(unsafe.Add(a, uint32(l3)+32))
				be = *(*int32)(unsafe.Add(a, uint32(l3)+36))
				s = base.I32_rotl(ar^bd, be)
				bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(e)%32))&b)+uint32(_consts[44])))
				bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(h)%32))&b)+uint32(_consts[46])))
				bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(d)%32))&b)+uint32(_consts[43])))
				bi = *(*int32)(unsafe.Add(a, uint32(s&f<<(uint(g)%32))+uint32(_consts[45])))
				as = bf ^ (bg + (bh - bi)) ^ aq
				bj = *(*int32)(unsafe.Add(a, uint32(l3)+44))
				t = base.I32_rotl(aQ-as, bj)
				bk = *(*int32)(unsafe.Add(a, uint32(t&f<<(uint(g)%32))+uint32(_consts[45])))
				bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[43])))
				bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(h)%32))&b)+uint32(_consts[46])))
				bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(e)%32))&b)+uint32(_consts[44])))
				at = bk + bl ^ bm - bn ^ ar
				bo = *(*int32)(unsafe.Add(a, uint32(l3)+48))
				bp = *(*int32)(unsafe.Add(a, uint32(l3)+52))
				u = base.I32_rotl(at+bo, bp)
				bq = *(*int32)(unsafe.Add(a, uint32(u&f<<(uint(g)%32))+uint32(_consts[45])))
				br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[43])))
				bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(h)%32))&b)+uint32(_consts[46])))
				bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(e)%32))&b)+uint32(_consts[44])))
				au = bq ^ br - bs + bt ^ as
				bu = *(*int32)(unsafe.Add(a, uint32(l3)+56))
				bv = *(*int32)(unsafe.Add(a, uint32(l3)+60))
				v = base.I32_rotl(au^bu, bv)
				bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(e)%32))&b)+uint32(_consts[44])))
				bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(h)%32))&b)+uint32(_consts[46])))
				by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(d)%32))&b)+uint32(_consts[43])))
				bz = *(*int32)(unsafe.Add(a, uint32(v&f<<(uint(g)%32))+uint32(_consts[45])))
				av = bw ^ (bx + (by - bz)) ^ at
				bA = *(*int32)(unsafe.Add(a, uint32(l3)+68))
				w = base.I32_rotl(aP-av, bA)
				bB = *(*int32)(unsafe.Add(a, uint32(w&f<<(uint(g)%32))+uint32(_consts[45])))
				bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(d)%32))&b)+uint32(_consts[43])))
				bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(h)%32))&b)+uint32(_consts[46])))
				bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(e)%32))&b)+uint32(_consts[44])))
				aw = bB + bC ^ bD - bE ^ au
				bF = *(*int32)(unsafe.Add(a, uint32(l3)+72))
				bG = *(*int32)(unsafe.Add(a, uint32(l3)+76))
				x = base.I32_rotl(aw+bF, bG)
				bH = *(*int32)(unsafe.Add(a, uint32(x&f<<(uint(g)%32))+uint32(_consts[45])))
				bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(d)%32))&b)+uint32(_consts[43])))
				bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(h)%32))&b)+uint32(_consts[46])))
				bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(e)%32))&b)+uint32(_consts[44])))
				ax = bH ^ bI - bJ + bK ^ av
				bL = *(*int32)(unsafe.Add(a, uint32(l3)+80))
				bM = *(*int32)(unsafe.Add(a, uint32(l3)+84))
				y = base.I32_rotl(ax^bL, bM)
				bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(e)%32))&b)+uint32(_consts[44])))
				bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(h)%32))&b)+uint32(_consts[46])))
				bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(d)%32))&b)+uint32(_consts[43])))
				bQ = *(*int32)(unsafe.Add(a, uint32(y&f<<(uint(g)%32))+uint32(_consts[45])))
				Q = bN ^ (bO + (bP - bQ)) ^ aw
				bR = *(*int32)(unsafe.Add(a, uint32(l3)+92))
				z = base.I32_rotl(aO-Q, bR)
				bS = *(*int32)(unsafe.Add(a, uint32(z&f<<(uint(g)%32))+uint32(_consts[45])))
				bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(d)%32))&b)+uint32(_consts[43])))
				bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(h)%32))&b)+uint32(_consts[46])))
				bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(e)%32))&b)+uint32(_consts[44])))
				R = bS + bT ^ bU - bV ^ ax
				bW = *(*int32)(unsafe.Add(a, uint32(l3)+128))
				if bW != 0 {
					aB = Q
					aC = R
				} else {
					bX = *(*int32)(unsafe.Add(a, uint32(l3)+96))
					bY = *(*int32)(unsafe.Add(a, uint32(l3)+100))
					A = base.I32_rotl(bX+R, bY)
					B = 6
					i = 1020
					bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(B)%32))&i)+uint32(_consts[43])))
					b0 = *(*int32)(unsafe.Add(a, uint32(l3)+112))
					C = 14
					b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(C)%32))&i)+uint32(_consts[44])))
					D = 255
					E = 2
					b2 = *(*int32)(unsafe.Add(a, uint32(A&D<<(uint(E)%32))+uint32(_consts[45])))
					F = 22
					b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(F)%32))&i)+uint32(_consts[46])))
					ay = b1 + (b2 ^ bZ - b3) ^ Q
					b4 = *(*int32)(unsafe.Add(a, uint32(l3)+104))
					b5 = *(*int32)(unsafe.Add(a, uint32(l3)+108))
					G = base.I32_rotl(ay^b4, b5)
					b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(C)%32))&i)+uint32(_consts[44])))
					b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(F)%32))&i)+uint32(_consts[46])))
					b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(B)%32))&i)+uint32(_consts[43])))
					b9 = *(*int32)(unsafe.Add(a, uint32(G&D<<(uint(E)%32))+uint32(_consts[45])))
					az = R ^ (b6 ^ (b7 + (b8 - b9)))
					ca = *(*int32)(unsafe.Add(a, uint32(l3)+116))
					H = base.I32_rotl(b0-az, ca)
					cb = *(*int32)(unsafe.Add(a, uint32(H&D<<(uint(E)%32))+uint32(_consts[45])))
					cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(B)%32))&i)+uint32(_consts[43])))
					cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(F)%32))&i)+uint32(_consts[46])))
					ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(C)%32))&i)+uint32(_consts[44])))
					aA = cb + cc ^ cd - ce ^ ay
					cf = *(*int32)(unsafe.Add(a, uint32(l3)+120))
					cg = *(*int32)(unsafe.Add(a, uint32(l3)+124))
					I = base.I32_rotl(aA+cf, cg)
					ch = *(*int32)(unsafe.Add(a, uint32(I&D<<(uint(E)%32))+uint32(_consts[45])))
					ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(B)%32))&i)+uint32(_consts[43])))
					cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(F)%32))&i)+uint32(_consts[46])))
					ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(C)%32))&i)+uint32(_consts[44])))
					aB = aA
					aC = ch ^ ci - cj + ck ^ az
				}
				*(*int32)(unsafe.Add(a, uint32(c))) = aC
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB
				S = *(*int32)(unsafe.Add(a, uint32(c)))
				J = 16711935
				aD = 8
				aE = 24
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(S&J, aD) | base.I32_rotr(S, aE)&J
				T = *(*int32)(unsafe.Add(a, uint32(c)+4))
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(T&J, aD) | base.I32_rotr(T, aE)&J
				j = T
				k = S
				U = P + 1
			} else {
				j = al
				k = am
				U = P
			}
			cl = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+n))))
			cm = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
			cn = cl ^ cm
			*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cn)
			K = 1
			V = (n + K) & 7
			aF = ak - K
			if aF != 0 {
				N = N + K
				O = O + K
				ak = aF
				al = j
				am = k
				n = V
				P = U
				continue
			}
			break
			break
		}
		if U == 0 {
			W = V
		} else {
			*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(j)
			*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(k)
			aG = 8
			co = int32(uint32(j) >> (uint(aG) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(co)
			aH = 16
			cp = int32(uint32(j) >> (uint(aH) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(cp)
			aI = 24
			cq = int32(uint32(j) >> (uint(aI) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(cq)
			cr = int32(uint32(k) >> (uint(aG) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(cr)
			cs = int32(uint32(k) >> (uint(aH) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(cs)
			ct = int32(uint32(k) >> (uint(aI) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(ct)
			W = V
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = W
	m.G0 = c + 16
	m.StepsLeft = l
	return
}
func Fn11341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	C := m.StepsLeft
	a := m.M
	var am, G, d, an, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, H, I, ad, ae, af, D, J, b, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, l, e, c, aE, f, aF, g int32
	var aG, h, i, aH, aI, aJ, n, aK, aL, aM, aN, o, aO, aP, aQ, aR int32
	var p, aS, aT, aU, aV, q, aW, aX, aY, aZ, r, a0, a1, a2, a3, s int32
	var a4, a5, a6, a7, t, a8, a9, ba, bb, u, bc, bd, be, bf, v, bg int32
	var bh, bi, bj, w, bk, bl, bm, bn, x, bo, bp, bq, br, y, bs, bt int32
	var bu, bv, z, bw, bx, by, bz, A, bA, bB, bC, bD, B, bE, bF, bG int32
	var bH, bI, bJ, K, E, ag, ah, L, j, k, N, bK, bL, bM, F, O int32
	var ai, aj, bN, ak, bO, al, bP, bQ, bR, bS, P int32
	am = m.G0
	G = 16
	d = am - G
	m.G0 = d
	an = *(*int32)(unsafe.Add(a, uint32(l5)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(X)
	Y = 24
	Z = 8
	aa = Q | (S<<(uint(G)%32) | T<<(uint(Y)%32) | R<<(uint(Z)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	ab = U | (W<<(uint(G)%32) | X<<(uint(Y)%32) | V<<(uint(Z)%32))
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	ac = an & 7
	if l2 == 0 {
		P = ac
	} else {
		H = l0
		I = l1
		ad = l2
		ae = aa
		af = ab
		D = ac
		J = 0
		for {
			C--
			if C < 0 {
				C = base.StepsOut(m, C)
			}
			if D == 0 {
				b = l3 + 72
				ao = *(*int32)(unsafe.Add(a, uint32(l3)+60))
				ap = *(*int32)(unsafe.Add(a, uint32(l3)+56))
				aq = *(*int32)(unsafe.Add(a, uint32(l3)+52))
				ar = *(*int32)(unsafe.Add(a, uint32(l3)+48))
				as = *(*int32)(unsafe.Add(a, uint32(l3)+44))
				at = *(*int32)(unsafe.Add(a, uint32(l3)+40))
				au = *(*int32)(unsafe.Add(a, uint32(l3)+36))
				av = *(*int32)(unsafe.Add(a, uint32(l3)+32))
				aw = *(*int32)(unsafe.Add(a, uint32(l3)+28))
				ax = *(*int32)(unsafe.Add(a, uint32(l3)+24))
				ay = *(*int32)(unsafe.Add(a, uint32(l3)+20))
				az = *(*int32)(unsafe.Add(a, uint32(l3)+16))
				aA = *(*int32)(unsafe.Add(a, uint32(l3)+12))
				aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
				aC = *(*int32)(unsafe.Add(a, uint32(l3)))
				aD = *(*int32)(unsafe.Add(a, uint32(d)))
				l = aC ^ aD
				e = 14
				c = 1020
				aE = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(e)%32))&c)+1024))
				f = 22
				aF = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(f)%32))&c)))
				g = 6
				aG = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(g)%32))&c)+2048))
				h = 255
				i = 2
				aH = *(*int32)(unsafe.Add(a, uint32(b+l&h<<(uint(i)%32))+3072))
				aI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
				aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
				n = aE + aF ^ aG + aH ^ (aI ^ aJ)
				aK = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(e)%32))&c)+1024))
				aL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(f)%32))&c)))
				aM = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(g)%32))&c)+2048))
				aN = *(*int32)(unsafe.Add(a, uint32(b+n&h<<(uint(i)%32))+3072))
				o = aB ^ (aK + aL ^ aM + aN) ^ l
				aO = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(e)%32))&c)+1024))
				aP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(f)%32))&c)))
				aQ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(g)%32))&c)+2048))
				aR = *(*int32)(unsafe.Add(a, uint32(b+o&h<<(uint(i)%32))+3072))
				p = aA ^ (aO + aP ^ aQ + aR) ^ n
				aS = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(e)%32))&c)+1024))
				aT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(f)%32))&c)))
				aU = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(g)%32))&c)+2048))
				aV = *(*int32)(unsafe.Add(a, uint32(b+p&h<<(uint(i)%32))+3072))
				q = az ^ (aS + aT ^ aU + aV) ^ o
				aW = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(e)%32))&c)+1024))
				aX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(f)%32))&c)))
				aY = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(g)%32))&c)+2048))
				aZ = *(*int32)(unsafe.Add(a, uint32(b+q&h<<(uint(i)%32))+3072))
				r = ay ^ (aW + aX ^ aY + aZ) ^ p
				a0 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(e)%32))&c)+1024))
				a1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(f)%32))&c)))
				a2 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(g)%32))&c)+2048))
				a3 = *(*int32)(unsafe.Add(a, uint32(b+r&h<<(uint(i)%32))+3072))
				s = ax ^ (a0 + a1 ^ a2 + a3) ^ q
				a4 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(e)%32))&c)+1024))
				a5 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(f)%32))&c)))
				a6 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(g)%32))&c)+2048))
				a7 = *(*int32)(unsafe.Add(a, uint32(b+s&h<<(uint(i)%32))+3072))
				t = aw ^ (a4 + a5 ^ a6 + a7) ^ r
				a8 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(e)%32))&c)+1024))
				a9 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(f)%32))&c)))
				ba = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(g)%32))&c)+2048))
				bb = *(*int32)(unsafe.Add(a, uint32(b+t&h<<(uint(i)%32))+3072))
				u = av ^ (a8 + a9 ^ ba + bb) ^ s
				bc = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(e)%32))&c)+1024))
				bd = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(f)%32))&c)))
				be = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(g)%32))&c)+2048))
				bf = *(*int32)(unsafe.Add(a, uint32(b+u&h<<(uint(i)%32))+3072))
				v = au ^ (bc + bd ^ be + bf) ^ t
				bg = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(e)%32))&c)+1024))
				bh = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(f)%32))&c)))
				bi = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(g)%32))&c)+2048))
				bj = *(*int32)(unsafe.Add(a, uint32(b+v&h<<(uint(i)%32))+3072))
				w = at ^ (bg + bh ^ bi + bj) ^ u
				bk = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(e)%32))&c)+1024))
				bl = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(f)%32))&c)))
				bm = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(g)%32))&c)+2048))
				bn = *(*int32)(unsafe.Add(a, uint32(b+w&h<<(uint(i)%32))+3072))
				x = as ^ (bk + bl ^ bm + bn) ^ v
				bo = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(e)%32))&c)+1024))
				bp = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(f)%32))&c)))
				bq = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(g)%32))&c)+2048))
				br = *(*int32)(unsafe.Add(a, uint32(b+x&h<<(uint(i)%32))+3072))
				y = ar ^ (bo + bp ^ bq + br) ^ w
				bs = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(e)%32))&c)+1024))
				bt = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(f)%32))&c)))
				bu = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(g)%32))&c)+2048))
				bv = *(*int32)(unsafe.Add(a, uint32(b+y&h<<(uint(i)%32))+3072))
				z = aq ^ (bs + bt ^ bu + bv) ^ x
				bw = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(e)%32))&c)+1024))
				bx = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(f)%32))&c)))
				by = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(g)%32))&c)+2048))
				bz = *(*int32)(unsafe.Add(a, uint32(b+z&h<<(uint(i)%32))+3072))
				A = ap ^ (bw + bx ^ by + bz) ^ y
				bA = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(e)%32))&c)+1024))
				bB = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(f)%32))&c)))
				bC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(g)%32))&c)+2048))
				bD = *(*int32)(unsafe.Add(a, uint32(b+A&h<<(uint(i)%32))+3072))
				B = ao ^ (bA + bB ^ bC + bD) ^ z
				bE = *(*int32)(unsafe.Add(a, uint32(b+B&h<<(uint(i)%32))+3072))
				bF = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(g)%32))&c)+2048))
				bG = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(e)%32))&c)+1024))
				bH = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(f)%32))&c)))
				bI = *(*int32)(unsafe.Add(a, uint32(l3)+64))
				bJ = *(*int32)(unsafe.Add(a, uint32(l3)+68))
				*(*int32)(unsafe.Add(a, uint32(d))) = bJ ^ B
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = bI ^ (bE + (bF ^ (bH + bG))) ^ A
				K = *(*int32)(unsafe.Add(a, uint32(d)))
				E = 16711935
				ag = 8
				ah = 24
				*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_rotr(K&E, ag) | base.I32_rotr(K, ah)&E
				L = *(*int32)(unsafe.Add(a, uint32(d)+4))
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(L&E, ag) | base.I32_rotr(L, ah)&E
				j = L
				k = K
				N = J + 1
			} else {
				j = ae
				k = af
				N = J
			}
			bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+D))))
			bL = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
			bM = bK ^ bL
			*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bM)
			F = 1
			O = (D + F) & 7
			ai = ad - F
			if ai != 0 {
				H = H + F
				I = I + F
				ad = ai
				ae = j
				af = k
				D = O
				J = N
				continue
			}
			break
			break
		}
		if N == 0 {
			P = O
		} else {
			*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(j)
			*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(k)
			aj = 8
			bN = int32(uint32(j) >> (uint(aj) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(bN)
			ak = 16
			bO = int32(uint32(j) >> (uint(ak) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(bO)
			al = 24
			bP = int32(uint32(j) >> (uint(al) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(bP)
			bQ = int32(uint32(k) >> (uint(aj) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(bQ)
			bR = int32(uint32(k) >> (uint(ak) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(bR)
			bS = int32(uint32(k) >> (uint(al) % 32))
			*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bS)
			P = O
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = P
	m.G0 = d + 16
	m.StepsLeft = C
	return
}
func Fn11510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, g, C, D, j, E, F, r, G, d, H, I, J, K, L int32
	var s, N, t, O, P, u, Q, v, R, w, k, S, x, T, U, V int32
	var y, z, W, l, e, n, o, X, Y, Z, h, aa, ab, ac, ad, A int32
	var p, i, ae, af, ag, q, ah, ai, f int32
	_ = ac
	B = m.G0
	c = B - 16
	m.G0 = c
	g = -1
	if l0 == 0 {
		f = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if C != 0 {
		goto h
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	d = Fn11567(m, G, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8686704)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = b - 1
	Fn11755(m, 15, 786691, u, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = l0 + 16
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	w = R + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	*(*int32)(unsafe.Add(a, uint32(c+12))) = w
k:
	k = 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < S {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	V = U & 253
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(V)
	y = 0
	if base.B2i32(l2 == y)|base.B2i32(d == y) != 0 {
		p = k
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	l = W
n:
	if l <= 0 {
		i = k
		goto d
	}
	e = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = 0
	if base.B2i32(n == o)|base.B2i32(e < o) != 0 {
		h = o
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if X <= e {
		h = 0
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+e<<2)))
	h = Z
e:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, l0, aa)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	A = e + 1
	if l != A {
		e = A
		goto o
	}
	i = k
d:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < ae {
		q = i
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn7413(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = i
f:
	if q == 0 {
		goto p
	}
g:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = ai
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	j = Fn11567(m, D, 5)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if j != 0 {
		goto q
	}
	r = 0
r:
	if r == 0 {
		f = g
		goto b
	}
	goto i
a:
	m.StepsLeft = b
	return 0
q:
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if l0 == F {
		goto s
	}
t:
	r = 1
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	goto t
j:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if base.B2i32(J == 1) == 0 {
		f = g
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(L == 1) != 0 {
		s = l0 + 16
		N = *(*int32)(unsafe.Add(a, uint32(s)))
		t = N + -1
		*(*int32)(unsafe.Add(a, uint32(s))) = t
		*(*int32)(unsafe.Add(a, uint32(c+12))) = t
		goto k
	}
	f = g
	goto b
c:
	if d == 0 {
		q = p
		goto f
	}
	i = p
	goto d
l:
	x = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	p = base.B2i32(l1 == x) | base.B2i32(T&1 == x)
	goto c
m:
	l = -1
	goto n
p:
	m.StepsLeft = b - 1
	Fn8883(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn11974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, x, c, k, y, z, A, B, C, D, E, F, l, n, h, G int32
	var H, I, J, K, L, o, N, O, P, Q, p, R, q, S, e, T int32
	var U, d, V, W, X, Y, Z, r, aa, ab, s, t, ac, ad, ae, af int32
	var u, ag, ah, ai, f, i, aj, ak, al, am, an, g, ao, ap, aq, v int32
	var w, ar, as int64
	_, _, _, _, _ = A, C, O, T, ap
	j = 0
	x = m.G0
	c = x - 144
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = j
	k = c + 140
	if k != 0 {
		goto e
	}
f:
	z = *(*int32)(unsafe.Add(b, uint32(c)+140))
	m.StepsLeft = a - 1
	A = Fn6582(m, c+80, 50, z, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn6324(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l1 != 0 {
		goto g
	}
	l = 0
	n = j
h:
	m.StepsLeft = a - 1
	h = Fn8467(m, n, c+80, l)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h != 0 {
		e = h
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+140))
	m.StepsLeft = a - 1
	I = Fn6583(m, H)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn6575(m, I)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn8037(m, K)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto c
	}
	m.StepsLeft = a - 1
	O = Fn6327(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, p, 8566606)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, 149, q, q)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = p
b:
	m.StepsLeft = a - 1
	Fn8445(m, h)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ap = Fn6329(m, g)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = 0
i:
	m.G0 = c + 144
	m.StepsLeft = a
	return v
e:
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(k))) = y
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	F = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	l = F
	n = E
	goto h
c:
	m.StepsLeft = a - 1
	T = Fn6325(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn6328(m, 57181560)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8566606)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, 119, r, r)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = d
	goto b
l:
	if e == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(b, uint32(e)+12))
	s = 1
	t = int32(uint32(ab)>>(uint(s)%32)) & s
n:
	if t == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	ac = Fn8593(m, e, 8931187)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	ae = Fn8593(m, e, 8935329)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto d
	}
	u = 64
p:
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = u
	m.StepsLeft = a - 1
	ag = Fn6343(m, d, 120, 0, c+72)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag <= 0 {
		g = d
		goto b
	}
	ai = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if ai == 0 {
		g = d
		goto b
	}
	f = c + 32
	*(*int64)(unsafe.Add(b, uint32(f)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = c + 76
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = 2
	*(*int32)(unsafe.Add(b, uint32(f))) = 8606093
	i = c + 12
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = 0
	w = 0
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = w
	*(*int64)(unsafe.Add(b, uint32(i))) = w
	aj = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = aj
	ar = *(*int64)(unsafe.Add(b, uint32(c)+20))
	*(*int64)(unsafe.Add(b, uint32(c)+60)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(c)+12))
	*(*int64)(unsafe.Add(b, uint32(c)+52)) = as
	ak = *(*int32)(unsafe.Add(b, uint32(c)+72))
	m.StepsLeft = a - 1
	al = Fn8461(m, ak, f)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		g = d
		goto b
	}
d:
	m.StepsLeft = a - 1
	Fn8445(m, h)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = d
	goto i
j:
	m.StepsLeft = a - 1
	W = Fn6343(m, d, 111, 0, e)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 < W {
		goto l
	}
	goto k
m:
	t = 0
	goto n
o:
	u = 32
	goto p
}
func Fn12020(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, A, c, k, l, B, h, C, D, n, o, E, d, i, F, p int32
	var q, G, H, r, s, t, u, v, w, x, I, J, y, K, L, N int32
	var O, P, j, Q, R, S, T, U, e, V, W, X, Y, f, Z, aa int32
	var ab, ac, z, ad, ae, af, ag, ah int32
	_, _, _ = T, W, aa
	g = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-3) <= 4294967293 {
		goto h
	}
	h = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto i
	}
	n = 1
	m.StepsLeft = b - 1
	o = Fn708(m, h, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto c
	}
	r = h
	s = n
	t = 4
j:
	u = 9
	v = t
	w = r
	x = s
k:
	m.StepsLeft = b - 1
	Fn691(m, u, x, 0, v, w)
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
l:
	Y = m.G0
	f = Y - 16
	m.G0 = f
	Z = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	aa = Fn737(m, l1, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ac-8))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	z = f + 12
	if z != 0 {
		goto m
	}
n:
	ae = *(*int32)(unsafe.Add(a, _consts[47]))
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn815(m, ae, af, 8754355, 2, e+588, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.G0 = f + 16
	goto b
d:
	V = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	W = Fn524(m, V, 8813052, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	if e != 0 {
		goto l
	}
	goto d
f:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	j = Fn7116(m, d+16, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	R = Fn11813(m, j)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn6329(m, j)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = R
	goto e
g:
	switch y {
	case 0:
		goto o
	default:
	case 2:
		goto f
	}
	m.StepsLeft = b - 1
	Fn698(m, 2, 8867954, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
p:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = J
	goto g
h:
	l = 1
	m.StepsLeft = b - 1
	Fn690(m, l, 2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		u = l
		v = g
		w = g
		x = g
		goto k
	}
a:
	m.StepsLeft = b
	return
c:
	if k == 1 {
		goto f
	}
	i = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 4 {
		goto q
	}
	q = 2
	m.StepsLeft = b - 1
	G = Fn715(m, i, c+12, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto p
	}
	r = i
	s = q
	t = 0
	goto j
i:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	d = D
	goto c
q:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	y = p
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 16
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	N = Fn11789(m, 0, c+8, L)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
	goto e
m:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+584))
	*(*int32)(unsafe.Add(a, uint32(z))) = ad
	goto n
}
func Fn12148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var af, r, E, ag, p, F, f, i, G, ah, H, b, s, t, ai, aj int32
	var v, I, ak, al, am, an, ao, ap, aq, ar, J, as, at, au, av, d int32
	var K, L, N, w, aw, u, O, ax, q, P, g, j, Q, ay, R, S int32
	var h, e, T, U, V, x, y, W, z, X, Y, k, l, az, aA, Z int32
	var aB, A, B, C, aa, D, ab, ac, n, o, aC, aD, ad, aE, ae int32
	af = m.G0
	r = af - 16
	m.G0 = r
	E = -2
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	p = l0
	F = ag + 119
	f = E
	i = 0
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = F & 255
	if uint32(G) <= 6 {
		goto n
	}
	H = 0
o:
	b = H + p + 3
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch s - 118 {
	case 0, 27, 28, 29, 30, 31, 32:
		goto i
	case 1:
		goto p
	case 2, 3, 4, 5, 6, 7, 8, 9, 13, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 33, 34, 35, 37, 39, 41, 43, 45, 46, 47, 48, 50:
		goto f
	case 10, 11, 12, 14:
		goto q
	case 21, 26:
		goto r
	case 36, 38, 40, 42, 44:
		goto s
	case 49:
		goto t
	case 51, 52:
		goto i
	default:
	}
	if 2 <= uint32(s-4) {
		goto f
	}
i:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[49]))))
	b = b + av
	goto c
j:
	m.G0 = r + 16
	m.StepsLeft = c
	return ae
a:
	ae = 0
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	ae = o
	goto j
d:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	ad = aC + (p + aD<<8)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aE == 120 {
		p = ad
		F = 239
		f = n
		i = o
		goto m
	}
	goto u
n:
	ah = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[50])))
	H = ah
	goto o
v:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	K = d - 127
	L = 0
	if base.B2i32(16 < uint32(K))|base.B2i32(int32(1)<<(uint(K)%32)&102353 == L) == L {
		goto w
	}
	switch d - 48 {
	case 0, 1, 8:
		D = b
		goto g
	case 2, 3, 4, 5, 7:
		goto a
	case 6:
		goto x
	default:
	}
	if base.B2i32(d == 29)|base.B2i32(uint32(d-35) < 2) != 0 {
		C = b
		goto k
	}
	if d == 30 {
		D = b
		goto g
	}
	if d != 41 {
		goto y
	}
	C = b + 2
k:
	if l2 == 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if uint32(f) <= 4294967293 {
		goto z
	}
	n = 0
	o = aa
	goto d
f:
	goto v
s:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[49]))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	b = at + (b + au)
	goto c
r:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ap != 149 {
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	J = aq + (b + ar<<8)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if as != 121 {
		goto f
	}
	b = J + 3
	goto c
t:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	b = an + (b + ao<<8) + 4
	goto c
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	b = al + (b + am<<8)
	goto c
q:
	t = b
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	v = ai + (t + aj<<8)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if I == 120 {
		t = v
		goto A
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[49]))))
	b = v + ak
	goto c
w:
	N = r + 12
	w = l2 + (base.B2i32(d == 127) | base.B2i32(d == 131))
	aw = m.G0
	u = aw - 16
	m.G0 = u
	O = -2
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = b
	P = ax + 119
	g = O
	j = 0
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = P & 255
	if uint32(Q) <= 6 {
		goto C
	}
	R = 0
D:
	S = 1
	m.StepsLeft = c - 1
	h = Fn12155(m, R+q+3, S)
	a = m.M
	c = m.StepsLeft
	e = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	T = e - 127
	U = 0
	if base.B2i32(16 < uint32(T))|base.B2i32(S<<(uint(T)%32)&102353 == U) == U {
		goto E
	}
	switch e - 48 {
	case 0, 1, 8:
		z = h
		goto h
	case 2, 3, 4, 5, 7:
		goto b
	case 6:
		goto F
	default:
	}
	if base.B2i32(e == 29)|base.B2i32(uint32(e-35) < 2) != 0 {
		y = h
		goto l
	}
	if e == 30 {
		z = h
		goto h
	}
	if e != 41 {
		goto G
	}
	y = h + 2
l:
	if w == 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if uint32(g) <= 4294967293 {
		goto H
	}
	k = 0
	l = W
e:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	Z = az + (q + aA<<8)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aB == 120 {
		q = Z
		P = 239
		g = k
		j = l
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	A = l
I:
	m.G0 = u + 16
	B = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if 4294967293 < uint32(B) {
		goto a
	}
	if 4294967293 < uint32(f) {
		goto J
	}
	if base.B2i32(A != i)|base.B2i32(B != f) != 0 {
		goto a
	}
	n = f
	o = i
	goto d
b:
	A = 0
	goto I
C:
	ay = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[50])))
	R = ay
	goto D
E:
	m.StepsLeft = c - 1
	V = Fn12148(m, h, u+12, w+(base.B2i32(e == 127)|base.B2i32(e == 131)))
	a = m.M
	c = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if 4294967293 < uint32(x) {
		goto b
	}
	if 4294967293 < uint32(g) {
		goto K
	}
	if base.B2i32(V != j)|base.B2i32(x != g) != 0 {
		goto b
	}
	k = g
	l = j
	goto e
K:
	k = x
	l = V
	goto e
H:
	if W != j {
		goto b
	}
	k = g
	l = j
	goto e
h:
	if w == 0 {
		goto b
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	if X < 0 {
		goto b
	}
	Y = X & 255
	if 4294967293 < uint32(g) {
		goto L
	}
	if Y == j {
		k = g
		l = j
		goto e
	}
	goto b
F:
	z = h + 2
	goto h
G:
	if e == 43 {
		y = h
		goto l
	}
	goto b
L:
	k = 1
	l = Y
	goto e
J:
	n = B
	o = A
	goto d
z:
	if aa != i {
		goto a
	}
	n = f
	o = i
	goto d
g:
	if l2 == 0 {
		goto a
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(D)+1)))
	if ab < 0 {
		goto a
	}
	ac = ab & 255
	if 4294967293 < uint32(f) {
		goto M
	}
	if ac == i {
		n = f
		o = i
		goto d
	}
	goto a
x:
	D = b + 2
	goto g
y:
	if d == 43 {
		C = b
		goto k
	}
	goto a
M:
	n = 1
	o = ac
	goto d
}
func Fn12193(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, L, c, h, N, e, O, P, q, r, Q, s, R, t, u, f int32
	var S, T, v, w, U, x, V, y, z, g, W, X, A, B, Y, C int32
	var Z, D, E, i, F, aa, G, ab, ac, ad, H, I, J, K, ae, j int32
	var k, l, n, o, p, af int32
	d = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-6) <= 4294967292 {
		goto d
	}
	e = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch O - 6 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	q = 1
	m.StepsLeft = b - 1
	r = Fn708(m, e, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if r == 0 {
		j = e
		k = q
		goto b
	}
	s = r
g:
	t = s
	u = 0
h:
	f = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch S - 6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	v = 2
	m.StepsLeft = b - 1
	w = Fn708(m, f, v)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if w == 0 {
		j = f
		k = v
		goto b
	}
	x = w
k:
	y = x
	z = 0
l:
	g = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch W - 6 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	A = 3
	m.StepsLeft = b - 1
	B = Fn708(m, g, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if B == 0 {
		j = g
		k = A
		goto b
	}
	C = B
o:
	D = C
	E = 0
p:
	if h == 3 {
		goto q
	}
	i = l0 + 96
	F = 4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aa == F {
		goto r
	}
	m.StepsLeft = b - 1
	ab = Fn715(m, i, c+12, 4)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = ad
t:
	if h == 5 {
		goto u
	}
	I = 0
v:
	J = H
	K = I
w:
	m.StepsLeft = b - 1
	Fn12194(m, l1, u, t, z, y, E, D, J, K, l2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
x:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn691(m, p, o, 0, l, n)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto x
d:
	m.StepsLeft = b - 1
	Fn690(m, 3, 5)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		l = 0
		n = d
		o = d
		p = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
b:
	l = 26
	n = j
	o = k
	p = 9
	goto c
f:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	t = d
	u = R
	goto h
e:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	s = P
	goto g
j:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	y = d
	z = V
	goto l
i:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	x = T
	goto k
n:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	D = d
	E = Z
	goto p
m:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	C = X
	goto o
q:
	J = -1
	K = 0
	goto w
r:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	H = G
	goto t
s:
	l = 0
	n = i
	o = F
	p = 9
	goto c
u:
	I = l0 + 112
	goto v
}
func Fn12627(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	a := m.M
	var c, k, u int64
	var F, f, g, l, h, G, n, o, H, I, v, w, e, p, i, x int32
	var J, y, z, K, L, N, A, j, B, C, q, r, D, O, s, E int32
	var t, d, P, Q, R, S, T, U, V, W int32
	c = l1
	if !(uint64(c) <= 72057594037927935) {
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c)
		t = base.I32_wrap_i64(c)
		d = 128
		P = int32(uint32(t)>>8) | d
		*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(P)
		Q = int32(uint32(t)>>15) | d
		*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(Q)
		R = int32(uint32(t)>>22) | d
		*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(R)
		S = base.I32_wrap_i64(int64(uint64(c)>>29)) | d
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(S)
		T = base.I32_wrap_i64(int64(uint64(c)>>36)) | d
		*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(T)
		U = base.I32_wrap_i64(int64(uint64(c)>>43)) | d
		*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(U)
		V = base.I32_wrap_i64(int64(uint64(c)>>50)) | d
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(V)
		W = base.I32_wrap_i64(int64(uint64(c)>>57)) | d
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(W)
		m.StepsLeft = b
		return 9
	}
	F = m.G0
	f = F - 16
	k = c
	g = 1
	l = f + 3
	h = 0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = base.I32_wrap_i64(k) | 128
	*(*uint8)(unsafe.Add(a, uint32(h+(f+6)))) = uint8(G)
	n = 1
	o = h + n
	u = int64(uint64(k) >> 7)
	if u != 0 {
		k = u
		g = g + n
		l = l + n
		h = o
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	I = H & 127
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(I)
	v = g & 3
	w = 0
	if 4 <= uint32(g) {
		goto b
	}
	B = h
	C = w
c:
	q = l0 + C
	r = f + 6 + B
	D = v
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(O)
	s = 1
	E = D - s
	if E != 0 {
		q = q + s
		r = r - s
		D = E
		goto d
	}
e:
	m.StepsLeft = b
	return o
b:
	e = l
	p = w
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = l0 + p
	x = 3
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+x))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(J)
	y = 1
	z = 2
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e+y))))
	*(*uint8)(unsafe.Add(a, uint32(i+z))) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(N)
	A = 4
	j = p + A
	if g&-4 != j {
		e = e - A
		p = j
		goto f
	}
	if v == 0 {
		goto e
	}
	B = j ^ -1 + o
	C = j
	goto c
}
func Fn12647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, h, o, p, q, y, z, A, r, s, e, i, t, j, f int32
	var B, C, g, k, D, E, F, G, u, H, v, I, J, K, l, n int32
	var L, w, N, d int32
	x = m.G0
	c = x - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	p = o + 1
	q = h + p
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	r = *(*int32)(unsafe.Add(a, uint32(A)+40))
	s = r - l1
	i = y<<8 | z
	j = p
	e = i
	t = j
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s < e {
		goto d
	}
	f = e + h
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	g = B<<8 | C - l1
	if 0 <= g {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	l = J | K<<8
	if uint32(e) < uint32(l) {
		i = l
		j = e
		e = i
		t = j
		goto c
	}
	n = 0
	if l == n {
		d = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 75951
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8575399
	m.StepsLeft = b - 1
	Fn12224(m, 11, 8820234, c+32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 11
	d = n
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
d:
	w = 0
	if e <= r-4 {
		d = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 75958
	*(*int32)(unsafe.Add(a, uint32(c))) = 8575399
	m.StepsLeft = b - 1
	Fn12224(m, 11, 8820234, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 11
	d = w
	goto a
e:
	if uint32(g) <= 3 {
		goto f
	}
	u = e + g
	if uint32(s) < uint32(u) {
		goto g
	}
	v = 8
	I = g<<(uint(v)%32) | int32(uint32(g&65280)>>(uint(v)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(I)
	d = u + h
	goto a
f:
	k = h + o
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+7)))
	if 57 < uint32(D) {
		d = 0
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(h+t))) = uint16(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k)+7)))
	G = F + g
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(G)
	d = f
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8942513
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 75936
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8575399
	m.StepsLeft = b - 1
	Fn12224(m, 11, 8820234, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 11
		d = 0
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn12651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, q, b, k, r, s, t, u, v, w, x, y, d, l, n, z int32
	var A, B, C, D, e, f, o, p, E, F, G, H, h, i, I, J int32
	var K, L, N, O, P, j, Q, R, S, T int32
	var U, V, W, X int64
	g = 0
	q = m.G0
	b = q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	U = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if s&32 == g {
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if w&32 == 0 {
		goto j
	}
k:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	n = 514
	if l&n != n {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	if z != d&255 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	e = d
	f = A
c:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	p = 514
	if o&p != p {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if E != e&255 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = F
l:
	if f == 0 {
		goto e
	}
	if h != 0 {
		goto m
	}
e:
	i = 0
	if l3 == i {
		j = i
		goto f
	}
	I = 7
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(I)
	j = i
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q != 0 {
		goto n
	}
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S != 0 {
		goto p
	}
g:
	m.G0 = b + 80
	m.StepsLeft = c
	return j
h:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	u = t&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(u)
	goto i
j:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	y = x&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(y)
	goto k
b:
	if l&1 != 0 {
		e = d
		f = 0
		goto c
	}
	m.StepsLeft = c - 1
	B = Fn12242(m, b+40, d&255)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
		e = D
		f = B
		goto c
	}
a:
	m.StepsLeft = c
	return 0
m:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = c - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, J, K, f, L, h)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = O
	goto f
d:
	if o&1 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	G = Fn12242(m, b, e&255)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto l
n:
	m.StepsLeft = c - 1
	Fn12349(m, b+40)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = c - 1
	Fn12349(m, b)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn12768(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var A, aO, k, O, P, j, u, l, Q, aP, f, aQ, R, S, aR, T int32
	var aS, n, o, p, v, q, B, U, V, d, w, aT, aU, aV, g, W int32
	var x, C, aW, X, Y, D, aX, Z, aa, E, aY, ab, F, aZ, ac, ad int32
	var G, a0, ae, af, H, a1, ag, I, a2, ah, ai, aj, J, a3, ak, h int32
	var i, a4, a5, r, a6, K, y, al, L, am, e, N, an, ao, ap, aq int32
	var ar, as, at, au, av, a7, aw, ax, a8, ay, az, aA, aB, s, aC int32
	var t, z, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, c, aN int64
	A = 0
	aO = m.G0
	k = aO - 16
	m.G0 = k
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if O == A {
		goto i
	}
	P = 0
	j = l0 + 1
	u = 67
	l = A
	Q = O
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[51]))))
	f = aP | P<<8
	if f <= 1668050785 {
		goto k
	}
	if base.B2i32(f != 1668050786)&base.B2i32(f != 1952807028) != 0 {
		goto f
	}
	T = 66
l:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	n = T
	o = l
	p = aS
g:
	if p != 0 {
		P = f
		j = j + 1
		u = n
		l = o
		Q = p
		goto j
	}
	v = n
	q = o
h:
	if l1 != 0 {
		goto m
	}
n:
	m.G0 = k + 16
	m.StepsLeft = b
	return base.I32_extend8_s(v)
i:
	v = 67
	q = A
	goto h
f:
	if base.B2i32(f != 1919246700)&base.B2i32(f != 1718382433)&base.B2i32(f != 1685026146)|base.B2i32(u != 67) == 0 {
		goto o
	}
	if f&16777215 != 6909556 {
		T = u
		goto l
	}
	v = 68
	q = l
	goto h
p:
	switch u - 67 {
	case 0, 2:
		goto q
	default:
		goto f
	}
k:
	if f == 1651273570 {
		goto p
	}
	if f != 1667785074 {
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	n = 66
	o = j
	p = aQ
	goto g
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if R == 40 {
		goto r
	}
	S = l
s:
	n = 65
	o = S
	p = R
	goto g
r:
	S = j
	goto s
o:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	n = 69
	o = l
	p = aR
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	B = 1
	if 66 < uint32(v) {
		s = B
		goto d
	}
	if q == 0 {
		goto t
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if U == 0 {
		s = B
		goto d
	}
	V = U
	d = q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 246 <= uint32((V-58)&255) {
		goto v
	}
	aA = d + 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if aB != 0 {
		V = aB
		d = aA
		goto u
	}
	s = B
d:
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(s)
	goto n
t:
	s = 5
	goto d
v:
	t = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if w == 45 {
		goto w
	}
	switch w - 43 {
	case 0:
		goto x
	default:
		K = d
		y = w
		aD = t
	case 5:
		goto y
	}
z:
	if uint32((y-58)&255) < 246 {
		goto c
	}
	if y&255 == 48 {
		goto A
	}
	e = K
	N = y
B:
	if 10 <= uint32((N-48)&255) {
		c = t
		goto a
	}
	aE = base.I64_extend_i32_u(N) & 15
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32((an-48)&255) {
		c = aE
		goto a
	}
	aF = aE*10 + base.I64_extend_i32_u(an)&15
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 9 < uint32((ao-48)&255) {
		c = aF
		goto a
	}
	aG = aF*10 + base.I64_extend_i32_u(ao)&15
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if 9 < uint32((ap-48)&255) {
		c = aG
		goto a
	}
	aH = aG*10 + base.I64_extend_i32_u(ap)&15
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 9 < uint32((aq-48)&255) {
		c = aH
		goto a
	}
	aI = aH*10 + base.I64_extend_i32_u(aq)&15
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 9 < uint32((ar-48)&255) {
		c = aI
		goto a
	}
	aJ = aI*10 + base.I64_extend_i32_u(ar)&15
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if 9 < uint32((as-48)&255) {
		c = aJ
		goto a
	}
	aK = aJ*10 + base.I64_extend_i32_u(as)&15
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if 9 < uint32((at-48)&255) {
		c = aK
		goto a
	}
	aL = aK*10 + base.I64_extend_i32_u(at)&15
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if 9 < uint32((au-48)&255) {
		c = aL
		goto a
	}
	aM = aL*10 + base.I64_extend_i32_u(au)&15
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if 9 < uint32((av-48)&255) {
		c = aM
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if uint32((a7-48)&255) < 10 {
		goto c
	}
	c = aM*10 + base.I64_extend_i32_u(av)&15
a:
	if 2147483647 < c+aD {
		goto c
	}
	if w == 45 {
		goto C
	}
	aN = c
D:
	aw = base.I32_wrap_i64(aN)
E:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aw
c:
	ax = 254
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ay = base.I32_div_s(a8, int32(4))
	if ax <= ay {
		goto F
	}
	az = ay
G:
	s = az + 1
	goto d
e:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	K = r
	y = a6
	aD = z
	goto z
w:
	r = d + 1
	z = -1
	goto e
x:
	r = d + 1
	z = t
	goto e
y:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aT|32 != 120 {
		r = d
		z = t
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[52]))))
	if aV&8 == 0 {
		r = d
		z = t
		goto e
	}
	g = d
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = g + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if x == 48 {
		g = W
		goto H
	}
	C = 0
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[52]))))
	if aW&8 == C {
		h = C
		i = C
		goto b
	}
	X = 1
	Y = (int32(uint32(base.I32_extend8_s(x<<(uint(X)%32)))>>7)&9 + x) & 15
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[52]))))
	if aX&8 == 0 {
		h = Y
		i = X
		goto b
	}
	Z = 4
	aa = (int32(uint32(base.I32_extend8_s(D<<1))>>7)&9+D)&15 | Y<<(uint(Z)%32)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g+Z))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[52]))))
	if aY&8 == 0 {
		goto I
	}
	ab = (int32(uint32(base.I32_extend8_s(E<<1))>>7)&9+E)&15 | aa<<4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[52]))))
	if aZ&8 == 0 {
		h = ab
		i = 3
		goto b
	}
	ac = 4
	ad = (int32(uint32(base.I32_extend8_s(F<<1))>>7)&9+F)&15 | ab<<(uint(ac)%32)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[52]))))
	if a0&8 == 0 {
		h = ad
		i = ac
		goto b
	}
	ae = 7
	af = (int32(uint32(base.I32_extend8_s(G<<1))>>(uint(ae)%32))&9+G)&15 | ad<<4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+ae))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[52]))))
	if a1&8 == 0 {
		goto J
	}
	ag = (int32(uint32(base.I32_extend8_s(H<<1))>>7)&9+H)&15 | af<<4
	aC = 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g+aC))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[52]))))
	if a2&aC == 0 {
		h = ag
		i = 6
		goto b
	}
	ah = 7
	ai = 9
	aj = (int32(uint32(base.I32_extend8_s(I<<1))>>(uint(ah)%32))&ai+I)&15 | ag<<4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g+ai))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[52]))))
	if a3&8 == 0 {
		h = aj
		i = ah
		goto b
	}
	ak = aj << 4
	if ak < 0 {
		goto c
	}
	h = ak | (int32(uint32(base.I32_extend8_s(J<<1))>>7)&9+J)&15
	i = 8
b:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+W+1))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[52]))))
	if a5&8 == 0 {
		aw = h
		goto E
	}
	goto c
I:
	h = aa
	i = 2
	goto b
J:
	h = af
	i = 5
	goto b
A:
	al = K
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = al + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if am == 48 {
		al = L
		goto K
	}
	e = L
	N = am
	goto B
C:
	aN = 0 - c
	goto D
F:
	az = ax
	goto G
}
func Fn12858(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, C, D, l, n, o, g, p, E, q, r, s, F, G, c int32
	var H, e, t, I, J, u, K, L, N, O, P, v, w, f, Q, h int32
	var i, j, x, R, S, y, z, A, T, U, V, k int32
	B = m.G0
	d = B - 16
	m.G0 = d
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if C&1 != 0 {
		goto e
	}
	r = l1 + 52
f:
	s = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	c = Fn12410(m, l0, s, F, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(t)+536))
	if I == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn12226(m, t, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+21)))
	N = L | 1024
	*(*uint16)(unsafe.Add(a, uint32(l1)+21)) = uint16(N)
	if c == 0 {
		k = s
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O + 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if P&2 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != 0 {
		goto i
	}
j:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	m.StepsLeft = b - 1
	Fn12288(m, l0, 8522381, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	V = U | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(V)
	k = A
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return k
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(D)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if n == 0 {
		goto k
	}
	o = -1
	g = l + 12
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = o + 1
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if E != n {
		o = p
		g = g + 16
		goto l
	}
	q = p
m:
	r = l + q<<4
	goto f
k:
	q = -32768
	goto m
a:
	m.StepsLeft = b
	return 0
g:
	J = *(*int32)(unsafe.Add(a, uint32(e)+24))
	u = J - 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	if u != 0 {
		goto b
	}
	goto h
d:
	k = c
	goto c
i:
	f = w
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	h = v
	i = Q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if j == x {
		goto p
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[51]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[51]))))
	if R != S {
		goto q
	}
r:
	y = 1
	h = h + y
	i = i + y
	goto o
q:
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if z != 0 {
		f = z
		goto n
	}
	goto j
p:
	if j != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = f
	goto d
}
func Fn12895(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, g, s, h, t, i, d, j, u, v, w, x, y, k int32
	var l, z, f, A, B, C, D, E, n, F, G, H, I, J, K, L int32
	var N, O, P, Q, o, R, S, p, T, U, V int32
	var e int64
	_ = P
	if l2 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q != 0 {
		goto a
	}
	c = l2
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&3 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 63 < s {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if h != 0 {
		goto d
	}
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i != 44 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn12895(m, l0, l1, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if p == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if V == 0 {
		c = p
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t != 0 {
		goto a
	}
	goto e
f:
	if i != 20 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u != 1 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&8 != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+21)))
	if w&4 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	f = Fn12386(m, l, base.I64_extend_i32_u(z<<2+8))
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
	m.StepsLeft = b - 1
	Fn12923(m, l0, d, -1, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn12251(m, l, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2048
	E = 156
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(E)
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+23)))
	G = F | 4
	*(*uint8)(unsafe.Add(a, uint32(n)+23)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	J = Fn12799(m, l0, H, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = J
	if k != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	m.StepsLeft = b - 1
	P = Fn12876(m, l0, 7871, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn12927(m, l1, o+R*48-40)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
g:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	N = Fn12774(m, l0, 44, L, k)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	goto h
}
func Fn12896(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var c, q, r, N, s, t, O, u, v, P, d, w, j, k, x, y int32
	var z, Q, R, e, A, f, B, l, n, C, D, E, S, T, g, F int32
	var h, G, o, p, H, I, J, U, V, i, K, L int32
	if l0 != 0 {
		c = l0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			q = *(*int32)(unsafe.Add(a, uint32(c)+28))
			if q == 0 {
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(q)+24))
				N = *(*int32)(unsafe.Add(a, uint32(l1)))
				if r <= N {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = r
				}
			}
			s = *(*int32)(unsafe.Add(a, uint32(c)+36))
			if s == 0 {
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(s)+24))
				O = *(*int32)(unsafe.Add(a, uint32(l1)))
				if t <= O {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = t
				}
			}
			u = *(*int32)(unsafe.Add(a, uint32(c)+52))
			if u == 0 {
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(u)+24))
				P = *(*int32)(unsafe.Add(a, uint32(l1)))
				if v <= P {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = v
				}
			}
			d = *(*int32)(unsafe.Add(a, uint32(c)+20))
			if d == 0 {
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(d)))
				if w <= 0 {
				} else {
					j = d + 8
					k = w
					x = 0
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						y = *(*int32)(unsafe.Add(a, uint32(j)))
						if y == 0 {
							e = k
						} else {
							z = *(*int32)(unsafe.Add(a, uint32(y)+24))
							Q = *(*int32)(unsafe.Add(a, uint32(l1)))
							if z <= Q {
								e = k
							} else {
								*(*int32)(unsafe.Add(a, uint32(l1))) = z
								R = *(*int32)(unsafe.Add(a, uint32(d)))
								e = R
							}
						}
						A = x + 1
						if A < e {
							j = j + 16
							k = e
							x = A
							continue
						}
						break
						break
					}
				}
			}
			f = *(*int32)(unsafe.Add(a, uint32(c)+32))
			if f == 0 {
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(f)))
				if B <= 0 {
				} else {
					l = f + 8
					n = B
					C = 0
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						D = *(*int32)(unsafe.Add(a, uint32(l)))
						if D == 0 {
							g = n
						} else {
							E = *(*int32)(unsafe.Add(a, uint32(D)+24))
							S = *(*int32)(unsafe.Add(a, uint32(l1)))
							if E <= S {
								g = n
							} else {
								*(*int32)(unsafe.Add(a, uint32(l1))) = E
								T = *(*int32)(unsafe.Add(a, uint32(f)))
								g = T
							}
						}
						F = C + 1
						if F < g {
							l = l + 16
							n = g
							C = F
							continue
						}
						break
						break
					}
				}
			}
			h = *(*int32)(unsafe.Add(a, uint32(c)+40))
			if h == 0 {
			} else {
				G = *(*int32)(unsafe.Add(a, uint32(h)))
				if G <= 0 {
				} else {
					o = h + 8
					p = G
					H = 0
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						I = *(*int32)(unsafe.Add(a, uint32(o)))
						if I == 0 {
							i = p
						} else {
							J = *(*int32)(unsafe.Add(a, uint32(I)+24))
							U = *(*int32)(unsafe.Add(a, uint32(l1)))
							if J <= U {
								i = p
							} else {
								*(*int32)(unsafe.Add(a, uint32(l1))) = J
								V = *(*int32)(unsafe.Add(a, uint32(h)))
								i = V
							}
						}
						K = H + 1
						if K < i {
							o = o + 16
							p = i
							H = K
							continue
						}
						break
						break
					}
				}
			}
			L = *(*int32)(unsafe.Add(a, uint32(c)+44))
			if L != 0 {
				c = L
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
func Fn13254(m *base.Module, l0 int32) {
	a := m.M
	var t, u, d, g, v, w, h, x, y, b, e, f, i, z, A, B int32
	var j, k, C, l, n, D, o, E, F, G, H, I, p, q, J int32
	var c, r, s int64
	var K float64
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if u == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h-10000) < 4294952583 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = x
	e = h
	f = y
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if i&1 == 0 {
		goto e
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	z = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(z)
	return
a:
	return
e:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(A)
	B = base.B2i32(b < 3)
	if b < 3 {
		goto f
	}
	j = b
g:
	k = 306001
	C = base.I32_div_s(j*k+k, int32(10000))
	l = e - B
	n = 100
	D = base.I32_div_u_s(l*36525+172251900, n)
	o = (l + 4800) & 65535
	E = base.I32_div_u_s(o, n)
	F = base.I32_div_u_s(o, int32(400))
	r = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(f+C+D-E+F+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if G == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	s = base.I64_extend_i32_s(H*60000+I*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(K, float64(1000)), float64(0.5))) + r)
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		goto a
	}
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+41)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	J = i&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(l0))) = s - base.I64_extend_i32_s(p*60000)
	goto a
c:
	d = 1
	g = 2000
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if v == 0 {
		b = d
		e = g
		f = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 24 {
		b = d
		e = g
		f = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	b = d
	e = g
	f = 2
	goto b
f:
	j = b + 12
	goto g
}
func Fn13259(m *base.Module, l0 int32) {
	a := m.M
	var J, K, L, k, N, l, n, O, o, h, p, q, r, s, t, P int32
	var Q, R, S, e, i, T, U, u, V, W, b, f, g, v, X, Y int32
	var Z, w, x, aa, y, z, ab, A, ac, ad, ae, af, ag, B, C, ah int32
	var ai, aj, ak, j, al, D, E, am int32
	var F, c, G, d, H, I, an, ao int64
	var ap float64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if J != 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if K == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 464269060800000 <= uint64(F) {
		goto e
	}
	G = base.I64_div_u_s(F+43200000, int64(86400000))
	k = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(G), float64(32044.75)), float64(36524.25)))
	N = base.I32_div_s(k+48, int32(-4))
	l = base.I32_wrap_i64(G) + k + N + 1498
	n = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(l), float64(-122.1)), float64(365.25)))
	O = base.I32_div_u_s(n&32767*36525, int32(100))
	o = l - O
	h = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(o), float64(30.6001)))
	if h < 14 {
		goto f
	}
	p = -13
g:
	q = p + h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(h), float64(30.6001)))
	if 2 < q {
		goto h
	}
	r = -4715
i:
	s = r + n
	t = 8
j:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0+t))) = s
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if Q == 0 {
		goto k
	}
l:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4294969296
	s = 1
	t = 16
	goto j
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	L = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(L)
	goto c
f:
	p = -1
	goto g
h:
	r = -4716
	goto i
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if S == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u-10000) < 4294952583 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = V
	f = u
	g = W
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if v&1 == 0 {
		goto o
	}
n:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	X = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(X)
p:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	ak = aj & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ak)
	an = *(*int64)(unsafe.Add(a, uint32(l0)))
	ao = base.I64_rem_s(an+43200000, int64(86400000))
	j = base.I32_wrap_i64(ao)
	al = base.I32_div_s(j, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al
	D = 60000
	E = base.I32_div_s(j, D)
	am = base.I32_rem_s(base.I32_extend16_s(E), int32(60))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = base.F64_div(base.F64_convert_i32_s(j-E*D), float64(1000))
	goto l
a:
	goto p
o:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(Y)
	Z = base.B2i32(b < 3)
	if b < 3 {
		goto q
	}
	w = b
r:
	x = 306001
	aa = base.I32_div_s(w*x+x, int32(10000))
	y = f - Z
	z = 100
	ab = base.I32_div_u_s(y*36525+172251900, z)
	A = (y + 4800) & 65535
	ac = base.I32_div_u_s(A, z)
	ad = base.I32_div_u_s(A, int32(400))
	H = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(g+aa+ab-ac+ad+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	I = base.I64_extend_i32_s(af*60000+ag*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(ap, float64(1000)), float64(0.5))) + H)
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B == 0 {
		goto a
	}
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+41)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	ah = v&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(l0))) = I - base.I64_extend_i32_s(B*60000)
	goto a
m:
	e = 1
	i = 2000
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if T == 0 {
		b = e
		f = i
		g = e
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if U != 24 {
		b = e
		f = i
		g = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	b = e
	f = i
	g = 2
	goto b
q:
	w = b + 12
	goto r
}
func Fn13541(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, z, c, h, i, A, e, B, C, j, k, D, l, n, f, E int32
	var o, F, G, p, q, r, s, t, u, v, H, w, I, x, J, g int32
	var y, K, L, N, O, P, Q, R, S, T, U int32
	d = 0
	z = m.G0
	c = z - 288
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+280)) = d
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto g
	}
	e = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if B == 6 {
		goto h
	}
	j = 1
	m.StepsLeft = a - 1
	k = Fn708(m, e, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 0 {
		l = k
		goto c
	}
	p = e
	q = j
	r = 4
i:
	s = 9
	t = r
	u = p
	v = q
j:
	m.StepsLeft = a - 1
	Fn691(m, s, v, 0, t, u)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	m.G0 = c + 288
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, _consts[53])) = c + 16
	y = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	K = Fn13531(m, c+280, l)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto k
	}
	m.StepsLeft = a - 1
	O = Fn13509(m, c+280, y)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn698(m, 1, 8972748, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	Fn13476(m, c+280)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, _consts[53])) = 0
	goto d
f:
	if 0 <= x {
		g = c + 284
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 2147483647
	m.StepsLeft = a - 1
	Fn698(m, 2, 8800524, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
m:
	I = *(*int32)(unsafe.Add(b, uint32(c)+284))
	x = I
	goto f
n:
	*(*int32)(unsafe.Add(b, uint32(c)+284)) = 0
	g = n
	goto b
o:
	w = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+284)) = w
	x = w
	goto f
g:
	i = 1
	m.StepsLeft = a - 1
	Fn690(m, i, 2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		s = i
		t = 0
		u = d
		v = d
		goto j
	}
a:
	m.StepsLeft = a
	return
c:
	n = 57637780
	if h == 1 {
		g = n
		goto b
	}
	f = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch E - 1 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
	o = 2
	m.StepsLeft = a - 1
	F = Fn715(m, f, c+284, o)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto m
	}
	p = f
	q = o
	r = 1
	goto i
h:
	C = *(*int32)(unsafe.Add(b, uint32(e)))
	l = C
	goto c
k:
	m.StepsLeft = a - 1
	Fn698(m, 1, 8777183, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
l:
	Q = *(*int32)(unsafe.Add(b, uint32(c)+280))
	m.StepsLeft = a - 1
	R = Fn13491(m, Q, y)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = R
	goto e
}
func Fn13547(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, j, k, l, x, y, h, z, A, n, B, C, D, o, p int32
	var E, g, c, F, G, H, I, e, J, K, L, q, N, r, O, s int32
	var P, t, Q, f, i, u, v, R int32
	var S int64
	_ = K
	w = m.G0
	d = w - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(j) {
		goto f
	}
	if j == 0 {
		goto g
	}
	h = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch z - 1 {
	case 0:
		goto h
	default:
	case 3:
		goto i
	}
	n = 1
	m.StepsLeft = b - 1
	B = Fn715(m, h, d+12, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		i = n
		u = h
		v = 9
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = D
j:
	if p < 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	c = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(G)
	S = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	H = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e = Fn4719(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn335(m, c, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	r = N - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto c
	}
	if q&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&64 != 0 {
		f = g
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	t = P - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		f = g
		goto b
	}
	if s&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = g
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn691(m, v, i, 0, i, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
f:
	k = 1
	l = 0
	m.StepsLeft = b - 1
	Fn690(m, l, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		i = l
		u = 0
		v = k
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	y = *(*int32)(unsafe.Add(a, _consts[54]))
	f = y
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	p = o
	goto j
h:
	A = *(*int32)(unsafe.Add(a, _consts[54]))
	f = A
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2147483647
	m.StepsLeft = b - 1
	Fn698(m, 1, 8800524, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
l:
	m.StepsLeft = b - 1
	Fn24566(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
m:
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	f = g
	goto b
}
func Fn13605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, c, F, t, G, H, e, u, v, w, I, J, K, n, h int32
	var i, L, N, x, y, O, o, p, P, Q, R, z, g, f, S, q int32
	var A, r, B, T, U, C, V, j, D, E, s, k, W, X, Y, Z int32
	var aa, ab, ac, ad, ae int32
	_, _ = Q, ab
	l = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	F = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(F)
	t = d + -60
	m.StepsLeft = a - 1
	Fn4557(m, t, l, l, l)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4569(m, t)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = l2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if O != 1 {
		goto e
	}
	if l3 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+36))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if p == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	P = Fn24553(m, p)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = o
	m.StepsLeft = a - 1
	Q = Fn4596(m, d+-60, p, P, d+-16)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	z = e + 44
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(z)))
	if g == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(g)+36))
	if f == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if S == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[57]))
	A = 0
	r = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if q == r {
		goto i
	}
	if r&1 != 0 {
		goto j
	}
	B = r
k:
	if B != 0 {
		j = A
		goto d
	}
	T = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	U = Fn5079(m, T, q)
	b = m.M
	a = m.StepsLeft
	if U == 0 {
		j = A
		goto d
	}
	C = 1
	V = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if V != 0 {
		j = C
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = q
	j = C
d:
	D = j
l:
	if D == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if E == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(E)+40))
	if s == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(g)+8))
	m.StepsLeft = a - 1
	W = Fn24553(m, k)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	X = Fn24553(m, s)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Y = Fn13597(m, l1, k, W, s, X)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aa = Fn24553(m, k)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = Y
	m.StepsLeft = a - 1
	ab = Fn4596(m, d+-60, k, aa, d+-16)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	z = g + 24
	goto h
a:
	m.StepsLeft = a
	return
m:
	m.StepsLeft = a - 1
	Fn4616(m, d+-60)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.G0 = c - -64
	m.StepsLeft = a
	return
g:
	u = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = u
	v = 0
	m.StepsLeft = a - 1
	w = Fn5035(m, u, 4, v)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = w
	J = *(*int32)(unsafe.Add(b, uint32(c)+24))
	K = *(*int32)(unsafe.Add(b, uint32(c)+20))
	n = J * 24
	h = v
	i = K
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto m
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(i+8))))
	if L != 0 {
		goto o
	}
	x = h
p:
	y = 24
	n = n - y
	h = x
	i = i + y
	goto n
o:
	N = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(w+h<<2))) = N
	x = h + 1
	goto p
e:
	ad = *(*int32)(unsafe.Add(b, uint32(e)+20))
	e = ad
	goto f
i:
	D = 1
	goto l
j:
	B = 0
	goto k
}
func Fn13816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, p, q, r, s, g, t, u, v, h, w, x, e, y int32
	var z, A, i, B, C, j, D, E, F, G, H, I, J, K, L, N int32
	var k, O, P, Q, l, R, S, f, T, U, V, W, X, d int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c != 0 {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if D != 1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn13804(m, E, F, 13)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if L&16 == 0 {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	if O&1 != 0 {
		goto g
	}
	l = k
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	f = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	if f == 0 {
		goto i
	}
	base.MemoryFill(m, f, int32(0), int32(48))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = V
	m.StepsLeft = b
	return l2
b:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b - 1
	W = Fn13817(m, l0, 8980874, 2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8562
	d = l1
	goto b
d:
	if c != 33 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8567
	m.StepsLeft = b
	return l1 + 1
k:
	i = 1
	m.StepsLeft = b - 1
	B = Fn13817(m, l0, l1, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto l
	}
	j = l1 + i
m:
	m.StepsLeft = b
	return j
j:
	if c == 45 {
		goto k
	}
	if c != 62 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8561
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if r&16 == 0 {
		goto n
	}
o:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if t&1 != 0 {
		goto p
	}
	h = g
q:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto r
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A
	m.StepsLeft = b
	return l1 + 1
n:
	m.StepsLeft = b - 1
	Fn13919(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return 0
p:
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
	goto q
r:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if z != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
l:
	j = l2
	goto m
e:
	m.StepsLeft = b - 1
	Fn13919(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	Fn13920(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = Q
	goto h
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if U != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
}
func Fn13852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, e, v, w, x, y, z, f, o, h, A, p, q, B, C int32
	var D, i, E, F, G, r, H, I, J, g, K, L, N, O, P, j int32
	var Q, R, S, s, T, U, k, V, W, t, X, Y, Z, aa, ab, l int32
	var ac, ad, u, d int32
	_ = A
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	c = l1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto f
	}
	m.StepsLeft = b - 1
	ac = Fn13818(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto g
	}
	u = c
h:
	d = u
b:
	m.StepsLeft = b
	return d
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	B = Fn13818(m, l0, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		d = l2
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if D == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c + 1
	m.StepsLeft = b - 1
	Y = Fn13817(m, l0, 10640976, 3)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		d = l2
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn13804(m, aa, c, 45)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = c
c:
	c = l + 1
	goto e
i:
	if n != 13 {
		l = c
		goto c
	}
	e = c + 1
	if uint32(l2) <= uint32(e) {
		goto k
	}
	m.StepsLeft = b - 1
	x = Fn13818(m, l0, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = l2
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = 10
	*(*uint8)(unsafe.Add(a, uint32(z-1))) = uint8(f)
	o = c + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = o
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	A = base.B2i32(h == f)
	if h == f {
		goto l
	}
	p = e
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = p
	if h == f {
		goto n
	}
	q = c
o:
	l = q
	goto c
k:
	m.StepsLeft = b - 1
	v = Fn13818(m, l0, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 8595
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8566
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
l:
	p = o
	goto m
n:
	q = e
	goto o
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E != 0 {
		goto p
	}
	r = i
q:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = J
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	L = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if K == L {
		t = g
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if N&16 == 0 {
		goto r
	}
	j = g
s:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	if Q&1 != 0 {
		goto t
	}
	s = j
u:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	k = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, l0, s, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	if k != 0 {
		t = k
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if W != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = G
	goto q
d:
	base.MemoryFill(m, t, int32(0), int32(48))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = X
	m.StepsLeft = b
	return l2
r:
	m.StepsLeft = b - 1
	Fn13919(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = P
	goto s
t:
	m.StepsLeft = b - 1
	Fn13920(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = S
	goto u
g:
	u = l2
	goto h
}
func Fn13866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, z, d, A, i, c, B, C, D, E, F int32
	var e, g, j, k, h, l, G, n, o, H, f, I, J, p, K, L int32
	var N, O, P, Q, q, r, R, S, T, s, U, V, W int32
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if t == 0 {
		goto d
	}
e:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(d == 100)|base.B2i32(d == 68) == 0 {
		goto f
	}
	if l2-l1 <= 6 {
		goto g
	}
	i = 7
	c = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != i {
		goto i
	}
j:
	if base.B2i32(uint32(i) <= uint32(c)) == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8615
	m.StepsLeft = b
	return l1 + 7
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(v))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = z
	goto e
a:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if R == 1 {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn13804(m, V, l1, 18)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8594
	m.StepsLeft = b
	return l1
m:
	if l2-l1 <= 6 {
		goto n
	}
	m.StepsLeft = b - 1
	F = Fn24540(m, 8820912, l1, 7)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(F == 0) == 0 {
		goto a
	}
	e = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g == e {
		f = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	k = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if h == 1 {
		goto o
	}
	l = 0
p:
	if l == 0 {
		goto q
	}
	o = j
r:
	H = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f = H
b:
	if f&-3 != 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn13804(m, P, l1, 4)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	q = l1
	r = 8594
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	m.StepsLeft = b
	return q
f:
	if d == 91 {
		goto m
	}
	if d != 45 {
		goto a
	}
	if l2-l1 <= 1 {
		goto u
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if A != 45 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8613
	m.StepsLeft = b
	return l1 + 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8612
	m.StepsLeft = b
	return l1 + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8614
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 8687927
	m.StepsLeft = b
	return l1
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[59]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[59]))))
	if C == E {
		c = c + 1
		goto h
	}
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8616
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 8820912
	m.StepsLeft = b
	return l1
o:
	l = j
	goto p
q:
	if h == 0 {
		f = e
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(G+h<<2-4)))
	if n == 0 {
		f = e
		goto b
	}
	o = n
	goto r
s:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = l1 + 7
	*(*int32)(unsafe.Add(a, uint32(J))) = p
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = O
	q = p
	r = 8617
	goto t
c:
	m.StepsLeft = b
	return 0
k:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = T
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	U = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	goto l
}
func Fn13992(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var i, j, p, c, e, f, q, k, g, r, s, l, d, h, n, t int32
	var u, v, o, w, x int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	c = j
	e = j<<2 + p - 4
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	c = c - 1
	e = e - 4
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	q = base.B2i32(c != 1)
	if q == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s != 2 {
		goto c
	}
	l = f
h:
	d = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch d - 178 {
	case 0:
		goto i
	case 1, 6, 8:
		goto j
	case 2, 7:
		goto k
	case 3:
		goto l
	case 4, 5, 9, 10:
		goto a
	case 11:
		goto m
	default:
	}
	switch d - 31 {
	case 0:
		goto n
	case 1, 2, 3:
		goto a
	case 4:
		goto o
	default:
	}
	switch d - 97 {
	case 0:
		goto p
	case 1, 2, 3:
		goto a
	case 4:
		goto q
	default:
	}
	if d == 41 {
		goto r
	}
	if d != 89 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8657
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		goto s
	}
	g = f
t:
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if r == 2 {
		l = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8655
	m.StepsLeft = b
	return
s:
	g = k
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8655
	goto f
a:
	if c != 1 {
		goto c
	}
	goto b
q:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+128))
	if x == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8666
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8655
	m.StepsLeft = b
	return
p:
	if c == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8658
	m.StepsLeft = b
	return
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n != 0 {
		goto v
	}
	o = 0
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = o
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8659
	m.StepsLeft = b
	return
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8665
	m.StepsLeft = b
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8664
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8661
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8660
	m.StepsLeft = b
	return
k:
	if c == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8662
	m.StepsLeft = b
	return
v:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	v = *(*int32)(unsafe.Add(a, uint32(t+u*(n-1))))
	o = v
	goto w
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8677
	m.StepsLeft = b
	return
}
func Fn14355(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, v, W, w, X, j, d, Y, Z, e, aa, x, y, k, l int32
	var z, A, ab, ac, B, f, C, g, D, n, E, F, ad, ae, af, G int32
	var H, ag, ah, ai, h, i, I, J, K, L, N, aj, ak, al, am, O int32
	var P, an, Q, o, ao, R, S, ap, T, aq, ar, p, as, U, at, au int32
	var q, r, s, t, u, av int32
	V = m.G0
	c = V - 32
	m.G0 = c
	v = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != v {
		goto j
	}
	d = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 8 {
		goto k
	}
	if l2 != 0 {
		goto e
	}
	q = 1
	r = 0
	s = 9
	t = d
	u = 18
f:
	m.StepsLeft = b - 1
	Fn691(m, s, q, r, u, t)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
j:
	w = 1
	m.StepsLeft = b - 1
	Fn690(m, w, w)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		j = 0
		q = j
		r = j
		s = v
		t = 0
		u = j
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = 1
	r = au + 16
	s = 3
	t = d
	u = 0
	goto f
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = n - 16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(G-16)))
	if H == 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	I = n - 12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		goto n
	}
o:
	L = 11323640
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aj != 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn13622(m, 8, N)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	if l2 == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if e == l2 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if aa&1 != 0 {
		goto s
	}
	B = e
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(f == l2)
	if f == l2 {
		g = C
		goto d
	}
	if f != 0 {
		B = f
		goto t
	}
	g = C
d:
	D = g
u:
	if D != 0 {
		goto c
	}
	goto e
s:
	x = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if x == 0 {
		goto v
	}
	y = x + 1
	k = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = y - 1
	z = 0
	A = base.B2i32(l != z)
	if l == z {
		g = A
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+288))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+k)))
	if ac != l2 {
		y = l
		k = k + 4
		goto w
	}
	g = A
	goto d
v:
	D = 0
	goto u
l:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
m:
	ag = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, c+16)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K != 0 {
		L = K
		goto p
	}
	goto o
x:
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = am - 5
	if uint32(O) <= 13 {
		goto y
	}
z:
	an = *(*int32)(unsafe.Add(a, uint32(h)+32))
	Q = base.B2i32(an == 0)
A:
	if Q == 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	Fn13622(m, 7, N)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ak == h {
		goto x
	}
	goto r
g:
	m.StepsLeft = b - 1
	Fn5484(m, i)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	if p == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	U = as + 1
	if U == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = U
h:
	m.StepsLeft = b - 1
	Fn14660(m, i, l1, E)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
y:
	P = 1
	if int32(base.Ui32(int32(16035))>>(uint(O)%32))&P != 0 {
		Q = P
		goto A
	}
	goto z
B:
	o = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if o == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	R = ao - 5
	if uint32(R) <= 13 {
		goto D
	}
i:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+32))
	T = base.B2i32(ap == 0)
E:
	if T == 0 {
		goto g
	}
	goto C
D:
	S = 1
	if int32(base.Ui32(int32(16035))>>(uint(R)%32))&S != 0 {
		T = S
		goto E
	}
	goto i
	goto i
}
func Fn14360(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, c, H, I, J, h, l, t, K, L, N, f, n, o, p int32
	var O, P, Q, R, d, u, S, T, e, U, v, V, i, g, W, w int32
	var x, q, r, y, z, X, Y, A, j, B, k, C, Z, aa, D, ab int32
	var ac, ad, ae, af, s, ag, ah, ai, E, aj, ak int32
	F = 0
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(F)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 31
	m.StepsLeft = b - 1
	I = Fn728(m, H, 8807533, c+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = h - 16
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if p == o {
		d = o
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if O != 2 {
		d = o
		goto c
	}
	switch n - 9 {
	case 0, 4:
		goto g
	default:
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d = R
c:
	if d != 0 {
		goto h
	}
	u = 0
i:
	S = *(*int32)(unsafe.Add(a, uint32(f)+32))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	m.StepsLeft = b - 1
	e = Fn14692(m, u, f, S, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	switch n - 9 {
	case 0, 4:
		goto k
	default:
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ai != 2 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if E == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aj != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = E
d:
	m.StepsLeft = b - 1
	Fn14660(m, e, l1, l)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	P = Fn13612(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = P
	goto c
h:
	u = d + 8
	goto i
j:
	v = 0
	if base.B2i32(d == v)|base.B2i32(n&-5 != 9) == v {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	g = *(*int32)(unsafe.Add(a, _consts[60]))
	if i != g {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn13622(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = b - 1
	Fn13615(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if W&1 != 0 {
		goto q
	}
	A = i
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(j == g)
	if j == g {
		k = B
		goto e
	}
	if j != 0 {
		A = j
		goto r
	}
	k = B
e:
	C = k
s:
	if C == 0 {
		goto p
	}
	goto o
q:
	w = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if w == 0 {
		goto t
	}
	x = w + 1
	q = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = x - 1
	y = 0
	z = base.B2i32(r != y)
	if r == y {
		k = z
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+288))
	Y = *(*int32)(unsafe.Add(a, uint32(X+q)))
	if Y != g {
		x = r
		q = q + 4
		goto u
	}
	k = z
	goto e
t:
	C = 0
	goto s
k:
	if d != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn14660(m, e, l1, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = af - 16
w:
	m.StepsLeft = b - 1
	Fn14662(m, l, s)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = d
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aa == 9 {
		goto x
	}
	D = 57639556
y:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	ac = Fn14700(m, l1, ab, e, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = ac
	goto w
x:
	D = 57639560
	goto y
}
func Fn14368(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c, w, S, x, T, l, e, y, n, z, d, f, U, A, B int32
	var o, p, C, D, V, W, E, g, F, h, G, X, i, H, Y, Z int32
	var aa, ab, I, q, J, K, ac, r, s, t, u, v, ad, L, N, ae int32
	var af, ag, j, k, O, P, ah, ai, aj, Q int32
	R = m.G0
	c = R - 32
	m.G0 = c
	w = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != w {
		goto f
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
		goto g
	}
	I = y
h:
	q = 1
	if I&255 == q {
		goto i
	}
	if l2 != 0 {
		goto j
	}
	J = 57639216
k:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(K)+4))
	r = q
	s = 0
	t = 4
	u = e
	v = ac + 16
d:
	m.StepsLeft = b - 1
	Fn691(m, t, r, v, s, u)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L-16)))
	if N == 0 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	if j == k {
		goto o
	}
	if k != 0 {
		goto p
	}
	O = 0
q:
	if O == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	ah = Fn14369(m, j, k, l2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[15]))
	if aj != 0 {
		goto a
	}
	if ah != 0 {
		goto s
	}
	Q = 2
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	x = 1
	m.StepsLeft = b - 1
	Fn690(m, x, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		l = 0
		r = l
		s = l
		t = w
		u = 0
		v = l
		goto d
	}
b:
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if l2 != 0 {
		goto u
	}
	z = 57639216
v:
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	if d == 0 {
		i = n
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if f == d {
		i = n
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if U&1 != 0 {
		goto w
	}
	E = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(g == d)
	if g == d {
		h = F
		goto c
	}
	if g != 0 {
		E = g
		goto x
	}
	h = F
c:
	G = h
y:
	if G == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	i = X
e:
	H = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if H != 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
z:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	I = ab
	goto h
u:
	z = 57639264
	goto v
w:
	A = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if A == 0 {
		goto A
	}
	B = A + 1
	o = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = B - 1
	C = 0
	D = base.B2i32(p != C)
	if p == C {
		h = D
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+288))
	W = *(*int32)(unsafe.Add(a, uint32(V+o)))
	if W != d {
		B = p
		o = o + 4
		goto B
	}
	h = D
	goto c
A:
	G = 0
	goto y
j:
	J = 57639264
	goto k
l:
	r = q
	s = 19
	t = 9
	u = e
	v = 0
	goto d
n:
	ae = *(*int32)(unsafe.Add(a, uint32(L)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, c+16)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
p:
	O = j
	goto q
r:
	if j|k != 0 {
		goto C
	}
	P = 3
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	goto a
C:
	P = 2
	goto D
s:
	Q = 3
	goto t
}
func Fn14454(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, K, c, L, p, N, f, q, r, s, O, P, e, g, Q, R int32
	var t, u, S, h, i, j, k, T, v, l, n, w, U, V, W, x int32
	var y, z, X, Y, Z, o, A, B, C, D, aa, ab, ac, ad, E, ae int32
	var af, ag, ah, ai, F, G, aj, ak, al, H, I, J, am, an, ao, ap int32
	var aq, ar, as, at int32
	d = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != 2 {
		goto h
	}
	f = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q != 6 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	e = P
b:
	g = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 6 {
		goto j
	}
	t = 2
	m.StepsLeft = b - 1
	u = Fn708(m, g, t)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if u != 0 {
		v = u
		goto c
	}
	h = g
	i = 4
	j = t
	k = 9
d:
	m.StepsLeft = b - 1
	Fn691(m, k, j, 0, i, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = l - 16
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if w == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	m.StepsLeft = b - 1
	z = Fn14713(m, e, v, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if z == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l-12)))
	if H != 0 {
		goto m
	}
f:
	J = 11323640
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	m.StepsLeft = b - 1
	Fn13622(m, z, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
g:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32))(m, ar)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
h:
	p = 2
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		h = d
		i = d
		j = d
		k = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
i:
	r = 1
	if q == r {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	s = Fn708(m, f, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s != 0 {
		e = s
		goto b
	}
	h = f
	i = 5
	j = r
	k = 9
	goto d
j:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	v = R
	goto c
k:
	U = *(*int32)(unsafe.Add(a, uint32(l)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
l:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	A = Fn24553(m, o)
	a = m.M
	b = m.StepsLeft
	B = 0
	if B < A {
		goto p
	}
	C = B
q:
	D = C
r:
	m.StepsLeft = b - 1
	aa = Fn13595(m, Z+8, o, D, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	E = Fn5556(m, ac, ad, -1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if E == 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = E
t:
	m.StepsLeft = b - 1
	G = Fn5465(m, x, aa, F)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if G == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn14660(m, G, l1, n)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto g
o:
	D = 0
	goto r
p:
	C = A
	goto q
s:
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = af
	goto t
u:
	m.StepsLeft = b - 1
	Fn13622(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto g
m:
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I != 0 {
		J = I
		goto n
	}
	goto f
	goto f
}
func Fn14507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, A, e, o, l, B, p, C, k, D, q, r, E, F, s, G int32
	var H, I, J, K, L, N, t, O, P, i, Q, R, u, S, n, T int32
	var v, c, f, U, V, W, j, X, Y, g, Z, w, x, y, z, aa int32
	var ab, ac, d int32
	h = 0
	A = m.G0
	e = A - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	o = e + 8
	m.StepsLeft = b - 1
	l = Fn5347(m, 8787, o, l3, l1|32)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i == 0 {
		d = h
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Q&64 != 0 {
		d = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	u = R - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, i)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = h
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
f:
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n != 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, _consts[12]))
	d = ac
	goto b
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	p = Fn5291(m, l3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn5327(m, 8787, 0, o, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5295(m, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = -1
i:
	m.StepsLeft = b - 1
	O = Fn5362(m, l)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 0 <= O|t {
		goto f
	}
	goto e
h:
	q = 0
	m.StepsLeft = b - 1
	r = Fn14654(m, l0)
	a = m.M
	b = m.StepsLeft
	if r == q {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	s = F
k:
	m.StepsLeft = b - 1
	G = Fn13711(m, l, k, l0, l2, q, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn5318(m, k)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn5317(m, k)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = G | I | K
	goto i
j:
	s = 0
	goto k
g:
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(n+T)+16)) = uint8(v)
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == v {
		d = h
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(U) <= uint32(f) {
		goto l
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	j = Fn5037(m, c, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	Y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Y & -513
	d = j
	goto b
l:
	d = c
	goto b
c:
	m.StepsLeft = b - 1
	g = Fn5032(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(f) < uint32(w) {
		goto m
	}
	x = w
n:
	y = x + 1
	if y != 0 {
		goto o
	}
p:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 != 0 {
		d = g
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab - 1
	d = g
	goto b
m:
	x = f
	goto n
o:
	z = 16
	base.MemoryCopy(m, g+z, c+z, y)
	goto p
}
func Fn14603(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, t, O, f, u, i, P, v, d, Q, w, R, x, n, y, o int32
	var p, z, S, A, j, B, g, T, U, V, W, X, C, Y, Z, aa int32
	var e, ab, ac, ad, ae, q, af, ag, ah, D, ai, k, h, aj, E, ak int32
	var F, al, am, G, an, H, ao, c, ap, aq, ar, as, at, au, I, r int32
	var J, K, L, av, aw, ax, ay, az, s, aA, aB, aC, N, aD, aE int32
	var aF, aG, aH int64
	_ = aB
	l = 0
	if l0 == l {
		f = l
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		f = l
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	f = O
g:
	if f == 0 {
		goto b
	}
	if f == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u == 0 {
		goto h
	}
	i = u
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if P == 1 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if v != 0 {
		i = v
		goto n
	}
h:
	d = 0
p:
	if d == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, _consts[61]))
	w = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if w == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	R = Fn13600(m, w, Q)
	a = m.M
	b = m.StepsLeft
	x = R
s:
	if x == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = 8644037
	if n == y {
		goto t
	}
	if n == 0 {
		goto u
	}
	o = n
	p = y
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if z != S {
		goto w
	}
	A = 1
	if z != 0 {
		o = o + A
		p = p + A
		goto v
	}
	j = 1
c:
	if j == 0 {
		goto i
	}
	B = d + 12
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	if g == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if T != 1 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	V = Fn13601(m, g, U)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	X = Fn5079(m, W, 8705944)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto j
	}
k:
	B = g + 24
	goto x
b:
	m.StepsLeft = b - 1
	Fn13622(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
o:
	d = i
	goto p
q:
	m.StepsLeft = b
	return 0
i:
	am = *(*int32)(unsafe.Add(a, _consts[62]))
	G = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if G == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	an = Fn13600(m, G, am)
	a = m.M
	b = m.StepsLeft
	H = an
z:
	if H == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = ao
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ap != 1 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	ar = Fn13601(m, c, aq)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto A
	}
B:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if au != 1 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I != 0 {
		c = I
		goto e
	}
m:
	r = c
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if J != 0 {
		c = J
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if K != 0 {
		r = K
		goto C
	}
	c = 0
	goto e
r:
	x = 0
	goto s
t:
	j = 1
	goto c
u:
	j = 0
	goto c
w:
	j = 0
	goto c
D:
	if g == 0 {
		goto E
	}
	F = g
F:
	m.StepsLeft = b - 1
	Fn14604(m, f, F, l1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
j:
	goto D
E:
	C = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if Y == 0 {
		k = C
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	m.StepsLeft = b - 1
	e = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 111669149696
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+42)) = uint8(ac)
	aF = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aH
	ad = int32(*(*uint16)(unsafe.Add(a, _consts[66])))
	*(*uint16)(unsafe.Add(a, uint32(e)+40)) = uint16(ad)
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	q = Fn13591(m, aa+8, ae, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ag&64 != 0 {
		k = q
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	D = ah - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		k = q
		goto f
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = q
f:
	m.StepsLeft = b - 1
	h = Fn5464(m, f, k, 8705944, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = h
H:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = d
	F = h
	goto F
a:
	m.StepsLeft = b
	return 0
G:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	goto H
d:
	m.StepsLeft = b
	return 0
y:
	H = 0
	goto z
I:
	m.StepsLeft = b - 1
	L = Fn14594(m, f, 8807)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if c|L == 0 {
		goto d
	}
	if c == 0 {
		goto J
	}
	N = c
K:
	m.StepsLeft = b - 1
	Fn14604(m, f, N, l1)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto d
l:
	goto I
A:
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	at = Fn5079(m, as, 8705944)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto l
	}
	goto B
J:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	m.StepsLeft = b - 1
	ay = Fn13589(m, ax+8)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn5464(m, f, ay, 8705944, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aB = Fn5482(m, L, s)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = s
	goto K
}
func Fn14677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, v, k, l, w, x, N, f, y, z, e, q, r, O, n, A int32
	var i, P, s, t, B, C, g, o, Q, R, D, h, S, p, T, U int32
	var V, W, E, F, X, Y, G, H, Z, aa, ab, ac, j, ad, I, ae int32
	var af, ag, ah, ai, d int32
	var c, J, u, K float64
	L = m.G0
	v = 16
	k = L - v
	m.G0 = k
	l = l0 - v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if w == 10 {
		goto g
	}
	f = l1
	y = w
h:
	switch y&255 - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	m.StepsLeft = b - 1
	Fn4524(m, ah, f, 3)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return d
j:
	c = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto l
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto m
	}
	j = base.I32_trunc_sat_f64_s(c)
e:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(j)) == 0 {
		goto n
	}
f:
	I = 0
	if j < I {
		d = I
		goto b
	}
	m.StepsLeft = b - 1
	ae = Fn14553(m, l)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = base.B2i32(j < ae)
	goto b
i:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H < G {
		d = G
		goto b
	}
	m.StepsLeft = b - 1
	Z = Fn14553(m, l)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = base.B2i32(H < Z)
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < q {
		p = e
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q <= 47 {
		goto o
	}
p:
	n = e + 16
	A = k + 12
	i = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	s = base.B2i32(P == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(n+s))))
	if base.B2i32(t == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		h = i
		goto c
	}
	B = r - s
	C = 10
	if base.B2i32(C < B)|base.B2i32(B == C)&base.B2i32(51 <= t) != 0 {
		h = i
		goto c
	}
	g = t - 48
	o = s + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	if r == o {
		goto r
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n+o))))
	D = (R - 48) & 255
	if 9 < uint32(D) {
		h = i
		goto c
	}
	g = g*10 + D
	o = o + 1
	goto q
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	f = x + 8
	y = N
	goto h
s:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if F < E {
		d = E
		goto b
	}
	m.StepsLeft = b - 1
	X = Fn14553(m, l)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = base.B2i32(F < X)
	goto b
d:
	T = *(*int32)(unsafe.Add(a, uint32(z)+36))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, z, p, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = V
	goto b
o:
	if q != 45 {
		p = e
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((O-58)&255) < 246 {
		p = e
		goto d
	}
	goto p
t:
	if h != 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	p = S
	goto d
c:
	goto t
r:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Q == 45 {
		goto u
	}
	if g < 0 {
		h = i
		goto c
	}
v:
	h = 1
	goto c
u:
	if g-1 < 0 {
		h = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0 - g
	goto v
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn4709(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = 0
	goto e
m:
	m.StepsLeft = b - 1
	Fn4709(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	J = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), J)), c)
	if base.F64_lt(u, float64(0)) != 0 {
		goto w
	}
	K = u
x:
	j = base.I32_trunc_sat_f64_u(K)
	goto e
w:
	K = base.F64_add(base.F64_ceil(u), J)
	goto x
n:
	m.StepsLeft = b - 1
	Fn4710(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn14867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, ag, c, r, ah, ai, aj, s, aZ, ak, al, u, am, an, ao, v int32
	var e, w, f, x, ap, a0, a1, y, aq, ar, as, z, A, a2, a3, a4 int32
	var at, au, B, g, C, h, D, av, a5, a6, E, aw, ax, ay, F, G int32
	var a7, a8, a9, az, aA, H, i, I, j, J, aB, ba, bb, K, aC, aD int32
	var aE, L, N, bc, bd, be, aF, aG, O, k, P, l, Q, aH, bf, bg int32
	var R, aI, aJ, aK, S, T, bh, bi, bj, aL, aM, U, n, V, o, W int32
	var aN, bk, bl, X, aO, aP, aQ, Y, Z, bm, bn, bo, aR, aS, aT, aa int32
	var p, ab, q, ac, aU, bp, bq, ad, aV, aW, aX, ae, af, br, bs, bt int32
	var bu, bv, bw, aY, d, bx int32
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	ag = *(*int32)(unsafe.Add(b, uint32(t)+12))
	c = t + 16
	r = 0 - ag
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == 0 {
		d = 2
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	ai = ah - 9
	if int32(1)<<(uint(ai)%32)&8388631 != 0 {
		goto m
	}
	aj = 0
n:
	if aj == 0 {
		goto o
	}
	aY = 1
	c = c + aY
	r = r + aY
	goto l
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn4700(m, l0)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	goto c
p:
	d = 3
	goto a
e:
	goto p
m:
	aj = base.B2i32(uint32(ai) <= 23)
	goto n
o:
	s = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(t+ag+15+s))))
	ak = aZ - 9
	al = 0
	if base.B2i32(23 < uint32(ak))|base.B2i32(int32(1)<<(uint(ak)%32)&8388631 == al) == al {
		goto r
	}
	u = 2
	switch s - r {
	case 0:
		d = u
		goto a
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	default:
	}
b:
	bu = *(*int32)(unsafe.Add(b, _consts[15]))
	if bu != 0 {
		goto c
	}
	if l1&268435456 != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	Fn4700(m, l0)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto d
	}
	if l1&134217728 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	m.StepsLeft = a
	return 0
r:
	s = s - 1
	goto q
z:
	d = 2
	goto a
A:
	aR = 8566218
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aS != 0 {
		goto B
	}
	aX = aR
C:
	ae = aX
	af = 0
f:
	m.StepsLeft = a - 1
	br = Fn24439(m, af)
	b = m.M
	a = m.StepsLeft
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	m.StepsLeft = a - 1
	bt = Fn24439(m, bs)
	b = m.M
	a = m.StepsLeft
	if br-bt == 0 {
		d = u
		goto a
	}
	goto b
v:
	aL = 8667596
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aM != 0 {
		goto D
	}
	aQ = aL
E:
	Y = aQ
	Z = 0
g:
	m.StepsLeft = a - 1
	bm = Fn24439(m, Z)
	b = m.M
	a = m.StepsLeft
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	m.StepsLeft = a - 1
	bo = Fn24439(m, bn)
	b = m.M
	a = m.StepsLeft
	if bm-bo == 0 {
		goto e
	}
	goto b
w:
	aF = 8681743
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aG != 0 {
		goto F
	}
	aK = aF
G:
	S = aK
	T = 0
h:
	m.StepsLeft = a - 1
	bh = Fn24439(m, T)
	b = m.M
	a = m.StepsLeft
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	m.StepsLeft = a - 1
	bj = Fn24439(m, bi)
	b = m.M
	a = m.StepsLeft
	if bh-bj != 0 {
		goto b
	}
	d = u
	goto a
u:
	at = 8499433
	au = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if au != 0 {
		goto H
	}
	ay = at
I:
	F = ay
	G = 0
i:
	m.StepsLeft = a - 1
	a7 = Fn24439(m, G)
	b = m.M
	a = m.StepsLeft
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	m.StepsLeft = a - 1
	a9 = Fn24439(m, a8)
	b = m.M
	a = m.StepsLeft
	if a7-a9 == 0 {
		d = 3
		goto a
	}
	az = 8661073
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aA != 0 {
		goto J
	}
	aE = az
K:
	L = aE
	N = 0
j:
	m.StepsLeft = a - 1
	bc = Fn24439(m, N)
	b = m.M
	a = m.StepsLeft
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	m.StepsLeft = a - 1
	be = Fn24439(m, bd)
	b = m.M
	a = m.StepsLeft
	if bc-be != 0 {
		goto b
	}
	d = 2
	goto a
t:
	am = 8596385
	an = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if an != 0 {
		goto L
	}
	as = am
M:
	z = as
	A = 0
k:
	m.StepsLeft = a - 1
	a2 = Fn24439(m, A)
	b = m.M
	a = m.StepsLeft
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	m.StepsLeft = a - 1
	a4 = Fn24439(m, a3)
	b = m.M
	a = m.StepsLeft
	if a2-a4 != 0 {
		goto A
	}
	goto e
s:
	switch ah - 48 {
	case 0:
		goto z
	case 1:
		d = 3
		goto a
	default:
		goto b
	}
L:
	ao = 1
	v = c + ao
	e = am
	w = ao
	f = an
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	ap = 0
	if base.B2i32(x == ap)|base.B2i32(w == ap) != 0 {
		z = e
		A = f
		goto k
	}
	if f != x {
		goto O
	}
P:
	y = 1
	aq = e + y
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if ar != 0 {
		v = v + y
		e = aq
		w = w - y
		f = ar
		goto N
	}
	as = aq
	goto M
O:
	m.StepsLeft = a - 1
	a0 = Fn24439(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a1 = Fn24439(m, x)
	b = m.M
	a = m.StepsLeft
	if a0 != a1 {
		z = e
		A = f
		goto k
	}
	goto P
H:
	B = c + 1
	g = at
	C = 2
	h = au
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	av = 0
	if base.B2i32(D == av)|base.B2i32(C == av) != 0 {
		F = g
		G = h
		goto i
	}
	if h != D {
		goto R
	}
S:
	E = 1
	aw = g + E
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ax != 0 {
		B = B + E
		g = aw
		C = C - E
		h = ax
		goto Q
	}
	ay = aw
	goto I
R:
	m.StepsLeft = a - 1
	a5 = Fn24439(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a6 = Fn24439(m, D)
	b = m.M
	a = m.StepsLeft
	if a5 != a6 {
		F = g
		G = h
		goto i
	}
	goto S
J:
	H = c + 1
	i = az
	I = 2
	j = aA
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	aB = 0
	if base.B2i32(J == aB)|base.B2i32(I == aB) != 0 {
		L = i
		N = j
		goto j
	}
	if j != J {
		goto U
	}
V:
	K = 1
	aC = i + K
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if aD != 0 {
		H = H + K
		i = aC
		I = I - K
		j = aD
		goto T
	}
	aE = aC
	goto K
U:
	m.StepsLeft = a - 1
	ba = Fn24439(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bb = Fn24439(m, J)
	b = m.M
	a = m.StepsLeft
	if ba != bb {
		L = i
		N = j
		goto j
	}
	goto V
F:
	O = c + 1
	k = aF
	P = 4
	l = aG
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	aH = 0
	if base.B2i32(Q == aH)|base.B2i32(P == aH) != 0 {
		S = k
		T = l
		goto h
	}
	if l != Q {
		goto X
	}
Y:
	R = 1
	aI = k + R
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if aJ != 0 {
		O = O + R
		k = aI
		P = P - R
		l = aJ
		goto W
	}
	aK = aI
	goto G
X:
	m.StepsLeft = a - 1
	bf = Fn24439(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bg = Fn24439(m, Q)
	b = m.M
	a = m.StepsLeft
	if bf != bg {
		S = k
		T = l
		goto h
	}
	goto Y
D:
	U = c + 1
	n = aL
	V = 3
	o = aM
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	aN = 0
	if base.B2i32(W == aN)|base.B2i32(V == aN) != 0 {
		Y = n
		Z = o
		goto g
	}
	if o != W {
		goto aa
	}
ab:
	X = 1
	aO = n + X
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if aP != 0 {
		U = U + X
		n = aO
		V = V - X
		o = aP
		goto Z
	}
	aQ = aO
	goto E
aa:
	m.StepsLeft = a - 1
	bk = Fn24439(m, o)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bl = Fn24439(m, W)
	b = m.M
	a = m.StepsLeft
	if bk != bl {
		Y = n
		Z = o
		goto g
	}
	goto ab
B:
	aT = 1
	aa = c + aT
	p = aR
	ab = aT
	q = aS
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	aU = 0
	if base.B2i32(ac == aU)|base.B2i32(ab == aU) != 0 {
		ae = p
		af = q
		goto f
	}
	if q != ac {
		goto ad
	}
ae:
	ad = 1
	aV = p + ad
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if aW != 0 {
		aa = aa + ad
		p = aV
		ab = ab - ad
		q = aW
		goto ac
	}
	aX = aV
	goto C
ad:
	m.StepsLeft = a - 1
	bp = Fn24439(m, q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bq = Fn24439(m, ac)
	b = m.M
	a = m.StepsLeft
	if bp != bq {
		ae = p
		af = q
		goto f
	}
	goto ae
x:
	m.StepsLeft = a - 1
	Fn4700(m, l0)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
		m.StepsLeft = a
		return -1
	}
d:
	m.StepsLeft = a
	return 0
y:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
	m.StepsLeft = a
	return 0
}
func Fn14891(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, c, i, q, v, j, w, x, r, y, z, f, A, B, s int32
	var C, D, k, l, n, o, E, F, e, g, G, h, p, H, I, J int32
	var K, t, L, N, O int32
	d = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 516
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-4) <= 4294967292 {
		goto f
	}
	if i == 1 {
		e = d
		goto b
	}
	j = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 4 {
		goto g
	}
	r = 2
	m.StepsLeft = b - 1
	y = Fn715(m, j, c+12, r)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	k = 9
	l = j
	n = r
	o = 0
d:
	m.StepsLeft = b - 1
	Fn691(m, k, n, 0, o, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(uint32(g-512) < 12)|base.B2i32(g == 1024)|base.B2i32(uint32(g-256) < 22) == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if p&255 == 7 {
		goto i
	}
	if p&65280 != 0 {
		goto j
	}
k:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	t = p
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn14889(m, l1, L, e, N, 33554432, 3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
m:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	e = F
	goto b
f:
	q = 1
	m.StepsLeft = b - 1
	Fn690(m, q, 3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		k = q
		l = d
		n = d
		o = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	if i != 3 {
		e = d
		goto b
	}
	f = l0 + 80
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch A - 4 {
	case 0:
		goto n
	default:
	case 3:
		goto m
	}
	s = 3
	m.StepsLeft = b - 1
	C = Fn715(m, f, c+8, s)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		e = d
		goto b
	}
	k = 9
	l = f
	n = s
	o = 8
	goto d
g:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	e = d
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8800776, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
i:
	m.StepsLeft = b - 1
	H = Fn4586(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	t = 775
	goto l
j:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
	goto k
}
func Fn15071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, c, n, aa, o, p, q, g, ab, r, s, e, t, ac, at, ad int32
	var ae, au, u, af, v, w, x, h, ag, y, z, av, aw, ax, A, ah int32
	var B, C, D, i, ai, E, F, ay, G, aj, H, I, J, j, ak, K int32
	var L, f, N, al, az, am, an, aA, O, ao, P, Q, R, k, ap, S int32
	var T, aB, aC, aD, aE, aF, aG, aH, aI, U, aq, V, W, X, l, ar int32
	var Y, Z, aJ, d int32
	as = m.G0
	c = as - 16
	m.G0 = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if base.B2i32(n == 0)|base.B2i32(n != aa) != 0 {
		r = n
		s = aa
		goto c
	}
	o = l1 + 1
	p = 8564061
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if g == 0 {
		r = g
		s = q
		goto c
	}
	ab = 1
	if g == q {
		o = o + ab
		p = p + ab
		goto j
	}
	r = g
	s = q
c:
	if r-s == 0 {
		goto k
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	af = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if base.B2i32(u == 0)|base.B2i32(u != af) != 0 {
		y = u
		z = af
		goto d
	}
	v = l1 + 1
	w = 8435302
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if h == 0 {
		y = h
		z = x
		goto d
	}
	ag = 1
	if h == x {
		v = v + ag
		w = w + ag
		goto l
	}
	y = h
	z = x
d:
	if y-z == 0 {
		goto m
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if base.B2i32(A == 0)|base.B2i32(A != ah) != 0 {
		E = A
		F = ah
		goto e
	}
	B = l1 + 1
	C = 8435287
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if i == 0 {
		E = i
		F = D
		goto e
	}
	ai = 1
	if i == D {
		B = B + ai
		C = C + ai
		goto n
	}
	E = i
	F = D
e:
	if E-F == 0 {
		goto o
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if base.B2i32(G == 0)|base.B2i32(G != aj) != 0 {
		K = G
		L = aj
		goto f
	}
	H = l1 + 1
	I = 8454095
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if j == 0 {
		K = j
		L = J
		goto f
	}
	ak = 1
	if j == J {
		H = H + ak
		I = I + ak
		goto p
	}
	K = j
	L = J
f:
	if K-L == 0 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if base.B2i32(O == 0)|base.B2i32(O != ao) != 0 {
		S = O
		T = ao
		goto g
	}
	P = l1 + 1
	Q = 8482945
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if k == 0 {
		S = k
		T = R
		goto g
	}
	ap = 1
	if k == R {
		P = P + ap
		Q = Q + ap
		goto r
	}
	S = k
	T = R
g:
	if S-T == 0 {
		goto s
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if base.B2i32(U == 0)|base.B2i32(U != aq) != 0 {
		Y = U
		Z = aq
		goto h
	}
	V = l1 + 1
	W = 8653710
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if l == 0 {
		Y = l
		Z = X
		goto h
	}
	ar = 1
	if l == X {
		V = V + ar
		W = W + ar
		goto t
	}
	Y = l
	Z = X
h:
	if Y-Z != 0 {
		d = 12
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aJ)
b:
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
k:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == 0 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	if t == 0 {
		goto v
	}
	ae = t
w:
	au = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = au
	goto b
u:
	d = 35
	goto a
v:
	m.StepsLeft = b - 1
	ac = Fn15063(m, e, c+8, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto i
	}
	if ac != 0 {
		d = ac
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = 9223
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = ad
	ae = ad
	goto w
i:
	m.StepsLeft = b
	return 0
m:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[73])))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax
	goto b
o:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay
	goto b
q:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	if N == 0 {
		goto y
	}
	an = N
z:
	aA = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aA
	goto b
x:
	d = 35
	goto a
y:
	m.StepsLeft = b - 1
	al = Fn15063(m, f, c+12, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto i
	}
	if al != 0 {
		d = al
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 9223
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = am
	an = am
	goto z
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = aI
	goto b
}
func Fn15461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var D, f, E, F, g, d, h, G, H, bA, I, aw, ax, J, c, K int32
	var e, i, L, bB, N, ay, O, P, j, k, bC, Q, R, az, S, aA int32
	var aB, T, U, bD, V, aC, aD, W, bE, X, aE, Y, Z, l, n, bF int32
	var aa, ab, aF, ac, aG, aH, ad, ae, bG, af, aI, o, ag, bH, ah, aJ int32
	var ai, aj, p, q, bI, ak, al, aK, am, aL, aM, an, ao, bJ, ap, aN int32
	var aq, ar, bK, as, aO, b, at, au, bL, av, aP, aQ, bM int32
	var aR, aS, aT, aU, r, aV, aW, bN, aX, s, aY, aZ, bO, a0, t, a1 int64
	var a2, a3, a4, bP, a5, u, a6, a7, bQ, a8, v, a9, ba, bR, bb, w int64
	var bc, bd, be, bf, bS, bg, x, bh, bi, bT, bj, y, bk, bl, bU, bm int64
	var z, bn, bo, bp, bq, bV, br, A, bs, bt, bW, bu, B, bv, bw, bX int64
	var bx, C, by, bz, bY int64
	_, _, _ = bC, bF, bI
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	if base.B2i32(l4|l5 == D)|base.B2i32(l0 < 655) == D {
		goto d
	}
e:
	return
d:
	if l5 != 0 {
		goto f
	}
	aQ = 0
g:
	bM = base.I32_div_s(l4, int32(2))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aQ + bM
	goto e
f:
	f = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l6)))
	F = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	aR = base.I64_extend_i32_s(l2+l4) * base.I64_extend_i32_u(l0)
	aS = int64(uint64(aR+aR>>63+32768) >> 16)
	g = base.I32_wrap_i64(aS)
	if 15 <= base.I32_clz(l1)^31-base.I32_clz(g) {
		goto h
	}
	aT = base.I64_extend_i32_u(l1) * base.I64_extend32_s(aS)
	d = base.I32_wrap_i64(int64(uint64(aT+aT>>63+32768) >> 16))
i:
	h = E << 16
	if d < h {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l6)+28))
	J = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	i = e << 16
	if d < i {
		goto k
	}
	aD = c << 16
	if aD <= d {
		goto l
	}
m:
	W = 0
	a8 = base.I64_extend_i32_s(l1)
	bE = base.B2i32(l1 < W)
	if l1 < W {
		goto n
	}
	v = a8
o:
	if v == 0 {
		goto p
	}
	a9 = base.I64_extend_i32_s(i)
	if i < 0 {
		goto q
	}
	ba = a9
r:
	bR = base.I64_div_u_s(ba<<16+int64(uint64(v)>>1), v)
	X = base.I32_wrap_i64(bR)
s:
	if base.B2i32(i < 0)^bE != 0 {
		goto t
	}
	aE = X
u:
	if c == e {
		goto v
	}
	Y = g - aE
	Z = J - K
	l = c - e
	n = 0
	bb = base.I64_extend_i32_s(l)
	bF = base.B2i32(l < n)
	if l < n {
		goto w
	}
	w = bb
x:
	if w == 0 {
		goto y
	}
	bc = base.I64_extend_i32_s(Z)
	if Z < 0 {
		goto z
	}
	bd = bc
A:
	be = base.I64_extend_i32_s(Y)
	if Y < 0 {
		goto B
	}
	bf = be
C:
	bS = base.I64_div_u_s(bd*bf+int64(uint64(w)>>1), w)
	aa = base.I32_wrap_i64(bS)
D:
	ab = 0
	aF = Y>>31 | 1
	if Z < ab {
		goto E
	}
	ac = aF
F:
	if l < n {
		goto G
	}
	aG = ac
H:
	if aG < 0 {
		goto I
	}
	aH = aa
J:
	ad = K << 16
	ae = 0
	bg = base.I64_extend_i32_s(l1)
	bG = base.B2i32(l1 < ae)
	if l1 < ae {
		goto K
	}
	x = bg
L:
	if x == 0 {
		goto M
	}
	bh = base.I64_extend_i32_s(ad)
	if ad < 0 {
		goto N
	}
	bi = bh
O:
	bT = base.I64_div_u_s(bi<<16+int64(uint64(x)>>1), x)
	af = base.I32_wrap_i64(bT)
P:
	if base.B2i32(ad < 0)^bG != 0 {
		goto Q
	}
	aI = af
R:
	b = aH + aI
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	at = l0 << 1
	au = 0
	bx = base.I64_extend_i32_s(at)
	bL = base.B2i32(at < au)
	if at < au {
		goto S
	}
	C = bx
T:
	if C == 0 {
		goto U
	}
	by = base.I64_extend_i32_s(b)
	if b < 0 {
		goto V
	}
	bz = by
W:
	bY = base.I64_div_u_s(bz<<16+int64(uint64(C)>>1), C)
	av = base.I32_wrap_i64(bY)
X:
	if base.B2i32(b < 0)^bL != 0 {
		goto Y
	}
	aP = av
Z:
	aQ = aP
	goto g
h:
	d = f << 16
	goto i
j:
	G = F << 16
	H = 0
	aU = base.I64_extend_i32_s(l1)
	bA = base.B2i32(l1 < H)
	if l1 < H {
		goto aa
	}
	r = aU
ab:
	if r == 0 {
		goto ac
	}
	aV = base.I64_extend_i32_s(G)
	if G < 0 {
		goto ad
	}
	aW = aV
ae:
	bN = base.I64_div_u_s(aW<<16+int64(uint64(r)>>1), r)
	I = base.I32_wrap_i64(bN)
af:
	if base.B2i32(G < 0)^bA != 0 {
		goto ag
	}
	aw = I
ah:
	b = aw
	goto a
aa:
	r = 0 - aU
	goto ab
ac:
	I = 2147483647
	goto af
ad:
	aW = 0 - aV
	goto ae
ag:
	aw = H - I
	goto ah
b:
	aq = ax << 16
	ar = 0
	bu = base.I64_extend_i32_s(l1)
	bK = base.B2i32(l1 < ar)
	if l1 < ar {
		goto ai
	}
	B = bu
aj:
	if B == 0 {
		goto ak
	}
	bv = base.I64_extend_i32_s(aq)
	if aq < 0 {
		goto al
	}
	bw = bv
am:
	bX = base.I64_div_u_s(bw<<16+int64(uint64(B)>>1), B)
	as = base.I32_wrap_i64(bX)
an:
	if base.B2i32(aq < 0)^bK != 0 {
		goto ao
	}
	aO = as
ap:
	b = aO
	goto a
c:
	ag = 0
	bj = base.I64_extend_i32_s(l1)
	bH = base.B2i32(l1 < ag)
	if l1 < ag {
		goto aq
	}
	y = bj
ar:
	if y == 0 {
		goto as
	}
	bk = base.I64_extend_i32_s(o)
	if o < 0 {
		goto at
	}
	bl = bk
au:
	bU = base.I64_div_u_s(bl<<16+int64(uint64(y)>>1), y)
	ah = base.I32_wrap_i64(bU)
av:
	if base.B2i32(o < 0)^bH != 0 {
		goto aw
	}
	aJ = ah
ax:
	if c == f {
		goto b
	}
	ai = g - aJ
	aj = ax - J
	p = f - c
	q = 0
	bm = base.I64_extend_i32_s(p)
	bI = base.B2i32(p < q)
	if p < q {
		goto ay
	}
	z = bm
az:
	if z == 0 {
		goto aA
	}
	bn = base.I64_extend_i32_s(aj)
	if aj < 0 {
		goto aB
	}
	bo = bn
aC:
	bp = base.I64_extend_i32_s(ai)
	if ai < 0 {
		goto aD
	}
	bq = bp
aE:
	bV = base.I64_div_u_s(bo*bq+int64(uint64(z)>>1), z)
	ak = base.I32_wrap_i64(bV)
aF:
	al = 0
	aK = ai>>31 | 1
	if aj < al {
		goto aG
	}
	am = aK
aH:
	if p < q {
		goto aI
	}
	aL = am
aJ:
	if aL < 0 {
		goto aK
	}
	aM = ak
aL:
	an = J << 16
	ao = 0
	br = base.I64_extend_i32_s(l1)
	bJ = base.B2i32(l1 < ao)
	if l1 < ao {
		goto aM
	}
	A = br
aN:
	if A == 0 {
		goto aO
	}
	bs = base.I64_extend_i32_s(an)
	if an < 0 {
		goto aP
	}
	bt = bs
aQ:
	bW = base.I64_div_u_s(bt<<16+int64(uint64(A)>>1), A)
	ap = base.I32_wrap_i64(bW)
aR:
	if base.B2i32(an < 0)^bJ != 0 {
		goto aS
	}
	aN = ap
aT:
	b = aM + aN
	goto a
l:
	if f<<16 <= d {
		goto b
	}
	o = aD
	goto c
k:
	L = 0
	aX = base.I64_extend_i32_s(l1)
	bB = base.B2i32(l1 < L)
	if l1 < L {
		goto aU
	}
	s = aX
aV:
	if s == 0 {
		goto aW
	}
	aY = base.I64_extend_i32_s(h)
	if h < 0 {
		goto aX
	}
	aZ = aY
aY:
	bO = base.I64_div_u_s(aZ<<16+int64(uint64(s)>>1), s)
	N = base.I32_wrap_i64(bO)
aZ:
	if base.B2i32(h < 0)^bB != 0 {
		goto a0
	}
	ay = N
a1:
	if e == E {
		goto m
	}
	O = g - ay
	P = K - F
	j = e - E
	k = 0
	a0 = base.I64_extend_i32_s(j)
	bC = base.B2i32(j < k)
	if j < k {
		goto a2
	}
	t = a0
a3:
	if t == 0 {
		goto a4
	}
	a1 = base.I64_extend_i32_s(P)
	if P < 0 {
		goto a5
	}
	a2 = a1
a6:
	a3 = base.I64_extend_i32_s(O)
	if O < 0 {
		goto a7
	}
	a4 = a3
a8:
	bP = base.I64_div_u_s(a2*a4+int64(uint64(t)>>1), t)
	Q = base.I32_wrap_i64(bP)
a9:
	R = 0
	az = O>>31 | 1
	if P < R {
		goto ba
	}
	S = az
bb:
	if j < k {
		goto bc
	}
	aA = S
bd:
	if aA < 0 {
		goto be
	}
	aB = Q
bf:
	T = F << 16
	U = 0
	a5 = base.I64_extend_i32_s(l1)
	bD = base.B2i32(l1 < U)
	if l1 < U {
		goto bg
	}
	u = a5
bh:
	if u == 0 {
		goto bi
	}
	a6 = base.I64_extend_i32_s(T)
	if T < 0 {
		goto bj
	}
	a7 = a6
bk:
	bQ = base.I64_div_u_s(a7<<16+int64(uint64(u)>>1), u)
	V = base.I32_wrap_i64(bQ)
bl:
	if base.B2i32(T < 0)^bD != 0 {
		goto bm
	}
	aC = V
bn:
	b = aB + aC
	goto a
aU:
	s = 0 - aX
	goto aV
aW:
	N = 2147483647
	goto aZ
aX:
	aZ = 0 - aY
	goto aY
a0:
	ay = L - N
	goto a1
a2:
	t = 0 - a0
	goto a3
a4:
	Q = 2147483647
	goto a9
a5:
	a2 = 0 - a1
	goto a6
a7:
	a4 = 0 - a3
	goto a8
ba:
	S = R - az
	goto bb
bc:
	aA = R - S
	goto bd
be:
	aB = k - Q
	goto bf
bg:
	u = 0 - a5
	goto bh
bi:
	V = 2147483647
	goto bl
bj:
	a7 = 0 - a6
	goto bk
bm:
	aC = U - V
	goto bn
n:
	v = 0 - a8
	goto o
p:
	X = 2147483647
	goto s
q:
	ba = 0 - a9
	goto r
t:
	aE = W - X
	goto u
v:
	o = c << 16
	goto c
w:
	w = 0 - bb
	goto x
y:
	aa = 2147483647
	goto D
z:
	bd = 0 - bc
	goto A
B:
	bf = 0 - be
	goto C
E:
	ac = ab - aF
	goto F
G:
	aG = ab - ac
	goto H
I:
	aH = n - aa
	goto J
K:
	x = 0 - bg
	goto L
M:
	af = 2147483647
	goto P
N:
	bi = 0 - bh
	goto O
Q:
	aI = ae - af
	goto R
aq:
	y = 0 - bj
	goto ar
as:
	ah = 2147483647
	goto av
at:
	bl = 0 - bk
	goto au
aw:
	aJ = ag - ah
	goto ax
ay:
	z = 0 - bm
	goto az
aA:
	ak = 2147483647
	goto aF
aB:
	bo = 0 - bn
	goto aC
aD:
	bq = 0 - bp
	goto aE
aG:
	am = al - aK
	goto aH
aI:
	aL = al - am
	goto aJ
aK:
	aM = q - ak
	goto aL
aM:
	A = 0 - br
	goto aN
aO:
	ap = 2147483647
	goto aR
aP:
	bt = 0 - bs
	goto aQ
aS:
	aN = ao - ap
	goto aT
ai:
	B = 0 - bu
	goto aj
ak:
	as = 2147483647
	goto an
al:
	bw = 0 - bv
	goto am
ao:
	aO = ar - as
	goto ap
S:
	C = 0 - bx
	goto T
U:
	av = 2147483647
	goto X
V:
	bz = 0 - by
	goto W
Y:
	aP = au - av
	goto Z
}
func Fn15646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, j, x, y, p, g, S, d, z, k, A, e, T, U, B, l int32
	var V, W, q, C, D, X, Y, Z, E, h, aa, r, s, t, F, G int32
	var H, n, ab, u, v, o, I, J, K, L, N, O, w, P, c, Q int32
	var R, i int32
	_ = ab
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+864))
	if j == f {
		i = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+872))
	if x == 0 {
		i = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+868))
	if uint32(y) < 10 {
		i = f
		goto b
	}
	p = j + y
	g = l1<<16 | l2
	S = *(*int32)(unsafe.Add(a, uint32(l0)+876))
	d = j + 4
	z = j + 10
	k = 1
	A = x
	e = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	B = T + (d + U<<8)
	if uint32(p) < uint32(B) {
		goto e
	}
	l = B
f:
	if k&S == 0 {
		c = e
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if V != 0 {
		c = e
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	q = d + 14
	C = l - q
	D = 6
	X = base.I32_div_s(C, D)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	E = Y | Z<<8
	if C < E*D {
		goto g
	}
	h = E
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+880))
	if aa&k != 0 {
		goto i
	}
	if h == 0 {
		c = e
		goto a
	}
	o = q
	I = h
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	K = 16711935
	if g == base.I32_rotr(J&K, int32(8))|base.I32_rotr(J, int32(24))&K {
		goto k
	}
	L = I - 1
	if L != 0 {
		o = o + 6
		I = L
		goto j
	}
	c = e
a:
	Q = A - 1
	if Q == 0 {
		i = c
		goto b
	}
	R = l + 6
	if uint32(R) <= uint32(p) {
		d = l
		z = R
		k = k << 1
		A = Q
		e = c
		goto d
	}
	i = c
b:
	m.StepsLeft = b
	return i
e:
	l = p
	goto f
g:
	h = X
	goto h
c:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	w = 8
	if W&w != 0 {
		goto l
	}
	P = e
m:
	c = base.I32_extend16_s(O<<(uint(w)%32)|int32(uint32(O)>>(uint(w)%32))) + P
	goto a
i:
	if h == 0 {
		c = e
		goto a
	}
	r = h
	s = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(uint32(r+s) >> 1)
	F = q + t*6
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = 16711935
	n = base.I32_rotr(G&H, int32(8)) | base.I32_rotr(G, int32(24))&H
	if n == g {
		N = F
		goto c
	}
	ab = base.B2i32(uint32(n) < uint32(g))
	if uint32(n) < uint32(g) {
		goto o
	}
	u = s
p:
	if uint32(n) < uint32(g) {
		goto q
	}
	v = t
r:
	if uint32(u) < uint32(v) {
		r = v
		s = u
		goto n
	}
	c = e
	goto a
o:
	u = t + 1
	goto p
q:
	v = r
	goto r
k:
	N = o
	goto c
l:
	P = 0
	goto m
}
func Fn15706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bw, bx, by, bz, bA, x, dP, y, dQ, bB, aY, bC, aZ, bD, bE, a0 int32
	var dR, bF, bG, bH, a1, bI, bJ, bK, bL, bM, a2, bN, bO, a3, bP, a4 int32
	var bQ, bR, bS, bT, bU, Q, R, aw, bV, z, F, c, d, bW, S, ax int32
	var A, bX, g, G, dS, dT, dU, dV, bY, bZ, b0, b1, T, b2, ay, b3 int32
	var b4, a5, i, dW, dX, b5, a6, dY, U, a7, az, dZ, d0, a8, d1, d2 int32
	var d3, b6, b7, b8, b9, V, aA, ca, cb, cc, a9, j, d4, d5, H, cd int32
	var ce, cf, I, W, X, Y, aB, cg, ch, d6, d7, aC, ci, d8, d9, cj int32
	var aD, ck, cl, ea, eb, aE, ec, ed, cm, k, l, Z, aa, ee, ef, eg int32
	var cn, co, cp, cq, ab, aF, cr, cs, ct, ba, n, eh, ei, ac, ej, ad int32
	var bb, cu, ek, el, ae, em, en, eo, cv, cw, cx, cy, af, aG, cz, cA int32
	var cB, bc, o, ep, eq, J, B, aH, aI, cC, cD, er, es, cE, et, aJ int32
	var cF, C, K, e, f, cG, ag, aK, D, cH, h, L, eu, ev, ew, ex int32
	var cI, cJ, cK, cL, ah, cM, aL, cN, cO, bd, p, ey, ez, cP, be, eA int32
	var ai, bf, aM, eB, eC, bg, eD, eE, eF, cQ, cR, cS, cT, aj, aN, cU int32
	var cV, cW, bh, q, eG, eH, N, cX, cY, cZ, O, ak, al, am, aO, c0 int32
	var c1, eI, eJ, aP, c2, eK, eL, c3, aQ, c4, c5, eM, eN, aR, eO, eP int32
	var c6, r, s, an, ao, eQ, eR, eS, c7, c8, c9, da, ap, aS, db, dc int32
	var dd, bi, t, eT, eU, aq, eV, ar, bj, de, eW, eX, as, eY, eZ, e0 int32
	var df, dg, dh, di, at, aT, dj, dk, dl, bk, u, e1, e2, P, E, aU int32
	var aV, dm, dn, e3, e4, e5 int32
	var do, bl, dp, dq, dr, ds, dt, bm, du, bn, dv, dw, dx, dy, dz, dA int64
	var e6, bo, dB, e7, bp, bq, dC, v, au, dD, dE, dF, br, dG, aW, dH int64
	var dI, e8, bs, dJ, e9, bt, bu, dK, w, av, dL, dM, dN, bv, dO, aX int64
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = 6
	bz = bx >> (uint(by) % 32)
	bA = 2
	x = bx << (uint(bA) % 32)
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = dP << (uint(bA) % 32)
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	bC = aY >> 8
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bE = bD >> (uint(by) % 32)
	if base.B2i32(base.B2i32(bC < aZ)|base.B2i32(bE < aZ) == bw)&base.B2i32(aZ <= bz) == bw {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = y
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b
	return dR
o:
	bF = 2
	bG = dQ << (uint(bF) % 32)
	bH = bG - bB
	a1 = y - (bH + bG)
	bI = 31
	bJ = a1 >> (uint(bI) % 32)
	bK = a1 ^ bJ - bJ
	bL = bD << (uint(bF) % 32)
	bM = bL - aY
	a2 = x - (bM + bL)
	bN = a2 >> (uint(bI) % 32)
	bO = a2 ^ bN - bN
	if uint32(bO) < uint32(bK) {
		goto p
	}
	a3 = bO
q:
	if 65 <= uint32(a3) {
		goto r
	}
	dH = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	cF = 8
	C = aJ >> (uint(cF) % 32)
	K = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	e = x >> (uint(cF) % 32)
	if base.B2i32(K <= C)&base.B2i32(K <= e) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if base.B2i32(C < f)&base.B2i32(e < f) != 0 {
		goto a
	}
	cG = 255
	ag = aJ & cG
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	D = aK & cG
	cH = 8
	h = aK >> (uint(cH) % 32)
	L = y >> (uint(cH) % 32)
	if base.B2i32(C != e)|base.B2i32(h != L) == 0 {
		goto s
	}
	if x == aJ {
		goto t
	}
	be = x - aJ
	if y == aK {
		goto u
	}
	cY = y - aK
	dI = base.I64_extend_i32_s(cY)
	if h != L {
		goto v
	}
	bs = dH
w:
	dJ = base.I64_extend_i32_s(be)
	if C != e {
		goto x
	}
	bt = dH
y:
	cZ = 8
	bu = base.I64_extend_i32_s(be << (uint(cZ) % 32))
	dK = base.I64_extend_i32_s(cY << (uint(cZ) % 32))
	O = ag
	ak = C
	al = h
	am = D
	w = dI*base.I64_extend_i32_u(ag) - base.I64_extend_i32_u(D)*dJ
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = w - dK
	dL = 0
	if base.B2i32(av <= dL)|base.B2i32(dL < w) == 0 {
		goto A
	}
	dM = av + bu
	dN = 0
	if base.B2i32(dM <= dN)|base.B2i32(dN < av) == 0 {
		goto B
	}
	bv = w + bu
	dO = 0
	if base.B2i32(bv < dO)|base.B2i32(dO < dM) == 0 {
		goto C
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	eO = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = eO - O
	eP = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	c6 = base.I32_wrap_i64(int64(uint64(0-w*bt) >> 32))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = eP - (am+c6)*O
	r = ak - 1
	s = al
	an = c6
	aX = w + dK
	ao = 256
c:
	if base.B2i32(r < f)|base.B2i32(K <= r) == 0 {
		goto D
	}
E:
	eR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aq = eR
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = aq
	if base.B2i32(s != L)|base.B2i32(r != e) != 0 {
		O = ao
		ak = r
		al = s
		am = an
		w = aX
		goto z
	}
	E = aq
	aU = ao
	aV = an
e:
	dm = 255
	dn = x&dm - aU
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = dn + e3
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = e4 + (aV+y&dm)*dn
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = y
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b
	return e5
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if base.B2i32(a0 <= bC)|base.B2i32(a0 <= bE)|base.B2i32(a0 <= bz) != 0 {
		goto o
	}
	goto n
p:
	a3 = bK
	goto q
r:
	bP = 16
	a4 = a3
	bQ = 32
	do = 33
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = 2
	bS = bQ - bR
	bl = do - 1
	bT = bP - 1
	if 259 < uint32(a4) {
		bP = bT
		a4 = int32(uint32(a4) >> (uint(bR) % 32))
		bQ = bS
		do = bl
		goto F
	}
	dp = base.I64_extend_i32_u(bS)
	dq = base.I64_extend_i32_s(a2) << (uint(dp) % 64)
	dr = base.I64_extend_i32_s(a1) << (uint(dp) % 64)
	ds = 32
	dt = 1
	bU = int32(base.Ui32(int32(65536)) >> (uint(bT) % 32))
	bm = dr + base.I64_extend_i32_s(bH)<<(uint(bl)%64)
	du = base.I64_extend_i32_u(aY) << (uint(ds) % 64)
	bn = dq + base.I64_extend_i32_s(bM)<<(uint(bl)%64)
	dv = base.I64_extend_i32_u(bB) << (uint(ds) % 64)
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = bm + dv
	dx = 32
	Q = base.I32_wrap_i64(int64(uint64(dw) >> (uint(dx) % 64)))
	dy = du + bn
	R = base.I32_wrap_i64(int64(uint64(dy) >> (uint(dx) % 64)))
	dz = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	bV = 8
	z = aw >> (uint(bV) % 32)
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c = R >> (uint(bV) % 32)
	if base.B2i32(F <= z)&base.B2i32(F <= c) != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if base.B2i32(z < d)&base.B2i32(c < d) != 0 {
		goto b
	}
	bW = 255
	S = aw & bW
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	A = ax & bW
	bX = 8
	g = ax >> (uint(bX) % 32)
	G = Q >> (uint(bX) % 32)
	if base.B2i32(z != c)|base.B2i32(g != G) == 0 {
		goto H
	}
	if R == aw {
		goto I
	}
	a6 = R - aw
	if Q == ax {
		goto J
	}
	ce = Q - ax
	dA = base.I64_extend_i32_s(ce)
	if g != G {
		goto K
	}
	bo = dz
L:
	dB = base.I64_extend_i32_s(a6)
	if z != c {
		goto M
	}
	bp = dz
N:
	cf = 8
	bq = base.I64_extend_i32_s(a6 << (uint(cf) % 32))
	dC = base.I64_extend_i32_s(ce << (uint(cf) % 32))
	I = S
	W = z
	X = g
	Y = A
	v = dA*base.I64_extend_i32_u(S) - base.I64_extend_i32_u(A)*dB
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = v - dC
	dD = 0
	if base.B2i32(au <= dD)|base.B2i32(dD < v) == 0 {
		goto P
	}
	dE = au + bq
	dF = 0
	if base.B2i32(dE <= dF)|base.B2i32(dF < au) == 0 {
		goto Q
	}
	br = v + bq
	dG = 0
	if base.B2i32(br < dG)|base.B2i32(dG < dE) == 0 {
		goto R
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ec = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ec - I
	ed = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	cm = base.I32_wrap_i64(int64(uint64(0-v*bp) >> 32))
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = ed - (Y+cm)*I
	k = W - 1
	l = X
	Z = cm
	aW = v + dC
	aa = 256
f:
	if base.B2i32(k < d)|base.B2i32(F <= k) == 0 {
		goto S
	}
T:
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ac = ef
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = ac
	if base.B2i32(l != G)|base.B2i32(k != c) != 0 {
		I = aa
		W = k
		X = l
		Y = Z
		v = aW
		goto O
	}
	B = ac
	aH = aa
	aI = Z
h:
	cC = 255
	cD = R&cC - aH
	er = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cD + er
	es = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = es + (aI+Q&cC)*cD
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = Q
	cE = bU - 1
	if cE != 0 {
		bU = cE
		bm = bm + dr<<(uint(dt)%64)
		du = dy
		bn = dq<<(uint(dt)%64) + bn
		dv = dw
		goto G
	}
	et = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b
	return et
H:
	dS = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	B = dS
	aH = S
	aI = A
	goto h
I:
	if base.B2i32(c < d)|base.B2i32(F <= c) == 0 {
		goto U
	}
V:
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = dU
	goto b
W:
	dV = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	bY = dV + (c-d)<<2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G < b1 {
		goto X
	}
	T = G
Y:
	if b0 <= T {
		goto Z
	}
	a5 = bY
aa:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if i == dW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = i + 16
	dX = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dX
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = i
	b5 = i
ac:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = b5
	goto b
U:
	dT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G < dT {
		goto W
	}
	goto V
X:
	T = b1 - 1
	goto Y
Z:
	b2 = b0
	ay = bZ
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b2 == T {
		b5 = ay
		goto ac
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4 <= T {
		b2 = b4
		ay = b3
		goto ad
	}
	a5 = ay + 12
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 98
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = i
	goto b
ae:
	ej = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ad = ej
	bb = 256 - S
	cu = z
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ek + bb
	el = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = el + bb*(A<<1)
	ae = cu + 1
	if base.B2i32(ae < d)|base.B2i32(F <= ae) == 0 {
		goto ag
	}
ah:
	en = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	J = en
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = J
	if ae != c {
		ad = J
		bb = 256
		cu = ae
		goto af
	}
	B = J
	aH = 0
	aI = A
	goto h
J:
	if 0 < a6 {
		goto ae
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	U = dY
	a7 = S
	az = z
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = dZ - a7
	d0 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = d0 + a7*(0-A<<1)
	a8 = az - 1
	if base.B2i32(az <= d)|base.B2i32(F < az) == 0 {
		goto aj
	}
ak:
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = d2
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = H
	cd = 256
	if a8 != c {
		U = H
		a7 = cd
		az = a8
		goto ai
	}
	B = H
	aH = cd
	aI = A
	goto h
al:
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	b6 = d3 + (a8-d)<<2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < b9 {
		goto am
	}
	V = g
an:
	if b8 <= V {
		goto ao
	}
	a9 = b6
ap:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if j == d4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = j + 16
	d5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d5
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a9))) = j
	H = j
	goto j
aj:
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g < d1 {
		goto al
	}
	goto ak
am:
	V = b9 - 1
	goto an
ao:
	aA = b7
	ca = b8
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == ca {
		H = aA
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if cc <= V {
		aA = cb
		ca = cc
		goto ar
	}
	a9 = aA + 12
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 98
	H = j
	goto j
K:
	e6 = base.I64_div_s(int64(4294967295), dA)
	bo = e6
	goto L
M:
	e7 = base.I64_div_s(int64(4294967295), dB)
	bp = e7
	goto N
P:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cg = base.I32_wrap_i64(int64(uint64(v*bo) >> 32))
	ch = cg - I
	d6 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ch + d6
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = d7 + ch*Y
	k = W
	l = X - 1
	Z = 256
	aW = v - bq
	aa = cg
	goto f
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ci = 256 - I
	d8 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ci + d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	cj = base.I32_wrap_i64(int64(uint64(0-au*bp) >> 32))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = d9 + (Y+cj)*ci
	k = W + 1
	l = X
	Z = cj
	aW = au
	aa = 0
	goto f
R:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ck = base.I32_wrap_i64(int64(uint64(br*bo) >> 32))
	cl = ck - I
	ea = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cl + ea
	eb = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = eb + cl*(Y+256)
	k = W
	l = X + 1
	Z = 0
	aW = br
	aa = ck
	goto f
as:
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	cn = eg + (k-d)<<2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l < cq {
		goto at
	}
	ab = l
au:
	if cp <= ab {
		goto av
	}
	ba = cn
aw:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eh = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if n == eh {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = n + 16
	ei = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ei
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = n
	ac = n
	goto g
S:
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l < ee {
		goto as
	}
	goto T
at:
	ab = cq - 1
	goto au
av:
	aF = co
	cr = cp
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cr == ab {
		ac = aF
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if ct <= ab {
		aF = cs
		cr = ct
		goto ay
	}
	ba = aF + 12
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 98
	ac = n
	goto g
az:
	eo = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	cv = eo + (ae-d)<<2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < cy {
		goto aA
	}
	af = g
aB:
	if cx <= af {
		goto aC
	}
	bc = cv
aD:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if o == ep {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = o + 16
	eq = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = eq
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = o
	J = o
	goto i
ag:
	em = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g < em {
		goto az
	}
	goto ah
aA:
	af = cy - 1
	goto aB
aC:
	aG = cw
	cz = cx
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == cz {
		J = aG
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if cB <= af {
		aG = cA
		cz = cB
		goto aF
	}
	bc = aG + 12
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 98
	J = o
	goto i
s:
	eu = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	E = eu
	aU = ag
	aV = D
	goto e
t:
	if base.B2i32(e < f)|base.B2i32(K <= e) == 0 {
		goto aG
	}
aH:
	ew = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = ew
	goto a
aI:
	ex = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	cI = ex + (e-f)<<2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if L < cL {
		goto aJ
	}
	ah = L
aK:
	if cK <= ah {
		goto aL
	}
	bd = cI
aM:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ey = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if p == ey {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = p + 16
	ez = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ez
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = p
	cP = p
aO:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = cP
	goto a
aG:
	ev = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L < ev {
		goto aI
	}
	goto aH
aJ:
	ah = cL - 1
	goto aK
aL:
	cM = cK
	aL = cJ
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cM == ah {
		cP = aL
		goto aO
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cO <= ah {
		cM = cO
		aL = cN
		goto aP
	}
	bd = aL + 12
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 98
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = p
	goto a
aQ:
	eV = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ar = eV
	bj = 256 - ag
	de = C
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = eW + bj
	eX = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = eX + bj*(D<<1)
	as = de + 1
	if base.B2i32(as < f)|base.B2i32(K <= as) == 0 {
		goto aS
	}
aT:
	eZ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	P = eZ
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = P
	if as != e {
		ar = P
		bj = 256
		de = as
		goto aR
	}
	E = P
	aU = 0
	aV = D
	goto e
u:
	if 0 < be {
		goto aQ
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ai = eA
	bf = ag
	aM = C
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = eB - bf
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = eC + bf*(0-D<<1)
	bg = aM - 1
	if base.B2i32(aM <= f)|base.B2i32(K < aM) == 0 {
		goto aV
	}
aW:
	eE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	N = eE
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = N
	cX = 256
	if bg != e {
		ai = N
		bf = cX
		aM = bg
		goto aU
	}
	E = N
	aU = cX
	aV = D
	goto e
aX:
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	cQ = eF + (bg-f)<<2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < cT {
		goto aY
	}
	aj = h
aZ:
	if cS <= aj {
		goto a0
	}
	bh = cQ
a1:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if q == eG {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = q + 16
	eH = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = eH
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = q
	N = q
	goto l
aV:
	eD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h < eD {
		goto aX
	}
	goto aW
aY:
	aj = cT - 1
	goto aZ
a0:
	aN = cR
	cU = cS
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == cU {
		N = aN
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	if cW <= aj {
		aN = cV
		cU = cW
		goto a3
	}
	bh = aN + 12
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 98
	N = q
	goto l
v:
	e8 = base.I64_div_s(int64(4294967295), dI)
	bs = e8
	goto w
x:
	e9 = base.I64_div_s(int64(4294967295), dJ)
	bt = e9
	goto y
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	c0 = base.I32_wrap_i64(int64(uint64(w*bs) >> 32))
	c1 = c0 - O
	eI = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = c1 + eI
	eJ = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = eJ + c1*am
	r = ak
	s = al - 1
	an = 256
	aX = w - bu
	ao = c0
	goto c
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	c2 = 256 - O
	eK = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = c2 + eK
	eL = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	c3 = base.I32_wrap_i64(int64(uint64(0-av*bt) >> 32))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = eL + (am+c3)*c2
	r = ak + 1
	s = al
	an = c3
	aX = av
	ao = 0
	goto c
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	c4 = base.I32_wrap_i64(int64(uint64(bv*bs) >> 32))
	c5 = c4 - O
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = c5 + eM
	eN = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = eN + c5*(am+256)
	r = ak
	s = al + 1
	an = 0
	aX = bv
	ao = c4
	goto c
a4:
	eS = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	c7 = eS + (r-f)<<2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s < da {
		goto a5
	}
	ap = s
a6:
	if c9 <= ap {
		goto a7
	}
	bi = c7
a8:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eT = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if t == eT {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = t + 16
	eU = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = eU
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = t
	aq = t
	goto d
D:
	eQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s < eQ {
		goto a4
	}
	goto E
a5:
	ap = da - 1
	goto a6
a7:
	aS = c8
	db = c9
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if db == ap {
		aq = aS
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if dd <= ap {
		aS = dc
		db = dd
		goto ba
	}
	bi = aS + 12
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 98
	aq = t
	goto d
bb:
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	df = e0 + (as-f)<<2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < di {
		goto bc
	}
	at = h
bd:
	if dh <= at {
		goto be
	}
	bk = df
bf:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if u == e1 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = u + 16
	e2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e2
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = u
	P = u
	goto k
aS:
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h < eY {
		goto bb
	}
	goto aT
bc:
	at = di - 1
	goto bd
be:
	aT = dg
	dj = dh
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == dj {
		P = aT
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if dl <= at {
		aT = dk
		dj = dl
		goto bh
	}
	bk = aT + 12
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 98
	P = u
	goto k
}
func Fn15760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, v, w, x, y, z, A, c, B, o, C, D, g, p, h, e int32
	var E, F, G, H, I, k, l, J, K, L, N, O, P, q, i, j int32
	var n, r, s, f int32
	var t, u int64
	d = 0
	m.StepsLeft = a - 1
	v = Fn15752(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	x = Fn15752(m, 4, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	z = Fn15752(m, 1, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn5045(m, 1, 7300)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn5044(m, l1<<2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	if o == 0 {
		goto c
	}
	t = 0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[74]))) = t
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[75]))) = g
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[76]))) = t
	if g < l1 {
		goto d
	}
	p = g
e:
	h = g
	e = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != p {
		goto g
	}
	q = 0
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[77]))) = q
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[78]))) = 4294967296
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[79]))) = -1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	i = 1040
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 2064 {
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[80]))) = 412316860512
	u = 0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[81]))) = u
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[82]))) = u
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[83]))) = 3
	s = 1
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[84]))) = l1 - s
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[85]))) = l0 - s
	f = c
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	p = l1
	goto e
g:
	m.StepsLeft = a - 1
	E = Fn5045(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(G+e))) = E
	H = *(*int32)(unsafe.Add(b, uint32(c)))
	I = *(*int32)(unsafe.Add(b, uint32(H+e)))
	if I != 0 {
		goto j
	}
	k = e - 4
	l = h
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < l {
		goto l
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4984(m, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
j:
	h = h + 1
	e = e + 4
	goto f
l:
	J = *(*int32)(unsafe.Add(b, uint32(c)))
	K = *(*int32)(unsafe.Add(b, uint32(J+k)))
	m.StepsLeft = a - 1
	Fn4984(m, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = k - 4
	l = l - 1
	goto k
i:
	j = c + i
	n = 0
	*(*int32)(unsafe.Add(b, uint32(j))) = n
	r = 1024
	*(*int32)(unsafe.Add(b, uint32(j+r))) = n
	*(*int32)(unsafe.Add(b, uint32(j-r))) = n
	*(*int32)(unsafe.Add(b, uint32(j+2048))) = 1
	i = i + 4
	goto h
}
func Fn16160(m *base.Module, l0 int32) int32 {
	e := m.M
	var u, v, b, R, a, w, d, c, g, x, y, h, z, i, A, B int32
	var j, k, C, D, E, l, F, n, G, H, o, p, I, J, K, q int32
	var r, L, N, s, t, O, P, Q, f int32
	u = -1
	v = *(*int32)(unsafe.Add(e, uint32(l0)+376))
	if 32767 < uint32(v) {
		f = u
		goto a
	}
	b = *(*int32)(unsafe.Add(e, uint32(l0)+364))
	if 32767 < uint32(b) {
		f = u
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+436)))
	if R != 0 {
		goto b
	}
	f = (v + 1) * b
a:
	return f
b:
	a = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+442)))
	w = 3
	d = int32(uint32(a) >> (uint(w) % 32))
	c = *(*int32)(unsafe.Add(e, uint32(l0)+360))
	g = int32(uint32(c+7) >> (uint(w) % 32))
	if g != 0 {
		goto c
	}
	h = 0
d:
	z = 3
	i = int32(uint32(c+z) >> (uint(z) % 32))
	if i != 0 {
		goto e
	}
	j = h
f:
	k = int32(uint32(c+3) >> 2)
	if k != 0 {
		goto g
	}
	l = j
h:
	F = c + 1
	n = int32(uint32(F) >> 2)
	if n != 0 {
		goto i
	}
	o = l
j:
	p = int32(uint32(F) >> 1)
	if p != 0 {
		goto k
	}
	q = o
l:
	r = int32(uint32(c) >> 1)
	if r != 0 {
		goto m
	}
	t = q
n:
	if c == 0 {
		f = t
		goto a
	}
	O = 7
	if uint32(O) < uint32(a) {
		goto o
	}
	P = int32(uint32(c*a+O) >> 3)
p:
	Q = 1
	return (P+Q)*int32(uint32(b)>>(uint(Q)%32)) + t
c:
	x = 7
	if uint32(x) < uint32(a) {
		goto q
	}
	y = int32(uint32(g*a+x) >> 3)
r:
	h = (y + 1) * int32(uint32(b+7)>>3)
	goto d
q:
	y = g * d
	goto r
e:
	A = 7
	if uint32(A) < uint32(a) {
		goto s
	}
	B = int32(uint32(a*i+A) >> 3)
t:
	j = (B+1)*int32(uint32(b+7)>>3) + h
	goto f
s:
	B = i * d
	goto t
g:
	C = 7
	if uint32(C) < uint32(a) {
		goto u
	}
	D = int32(uint32(a*k+C) >> 3)
v:
	E = 3
	l = (D+1)*int32(uint32(b+E)>>(uint(E)%32)) + j
	goto h
u:
	D = k * d
	goto v
i:
	G = 7
	if uint32(G) < uint32(a) {
		goto w
	}
	H = int32(uint32(a*n+G) >> 3)
x:
	o = (H+1)*int32(uint32(b+3)>>2) + l
	goto j
w:
	H = n * d
	goto x
k:
	I = 7
	if uint32(I) < uint32(a) {
		goto y
	}
	J = int32(uint32(a*p+I) >> 3)
z:
	K = 1
	q = (J+K)*int32(uint32(b+K)>>2) + o
	goto l
y:
	J = p * d
	goto z
m:
	L = 7
	if uint32(L) < uint32(a) {
		goto A
	}
	N = int32(uint32(a*r+L) >> 3)
B:
	s = 1
	t = (N+s)*int32(uint32(b+s)>>(uint(s)%32)) + q
	goto n
A:
	N = r * d
	goto B
o:
	P = c * d
	goto p
}
func Fn16189(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, h, l, s, t, u, v, n, o, w, j, x, p, K, L, y int32
	var k, N, e, f, O, z, P, Q, g, R, A, c, S, T, B, q int32
	var i, C, D, E, U, V, W, X, Y, d, r, Z, F, aa, G, H int32
	var I int64
	J = m.G0
	h = J + -64
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if l != 0 {
		goto f
	}
g:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+244)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = I
	y = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	k = 12
	N = base.B2i32(y&k != k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+448)) = uint8(N)
	if y&k != k {
		goto h
	}
	e = 15
i:
	f = l0 + 232
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if O&2 == 0 {
		goto j
	}
	g = -2
	if f == 0 {
		d = g
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if R == 0 {
		d = g
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if A == 0 {
		d = g
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if c == 0 {
		d = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != f {
		d = g
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 31 < uint32(T-16180) {
		d = g
		goto a
	}
	if e < 0 {
		goto k
	}
	if uint32(e) < 48 {
		goto l
	}
	B = e
m:
	q = int32(uint32(e)>>4) + 5
	i = B
n:
	C = 8
	if i != 0 {
		goto o
	}
	D = 0
p:
	if D != 0 {
		d = g
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if E == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if U == i {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+40))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, V, E)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	m.StepsLeft = b - 1
	X = Fn2143(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	d = X
a:
	if d != 0 {
		r = d
		goto d
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = l1
	H = 0
r:
	m.G0 = h - -64
	m.StepsLeft = b
	return H
f:
	s = 16711935
	*(*int32)(unsafe.Add(a, uint32(h))) = base.I32_rotr(l, int32(24))&s | base.I32_rotr(l&s, int32(8))
	t = 4
	u = 0
	if base.B2i32(h == u)|0 == u {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn16128(m, l0, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	goto g
s:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if v == 0 {
		p = t
		goto e
	}
	n = 8616227
	o = t
	w = v
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(h+o))) = uint8(w)
	j = o + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x == 0 {
		p = j
		goto e
	}
	if uint32(j) < 63 {
		n = n + 1
		o = j
		w = x
		goto u
	}
	p = j
e:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(h+p))) = uint8(K)
	goto t
b:
	m.StepsLeft = b
	return 0
h:
	e = 0
	goto i
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if Z == 0 {
		goto v
	}
w:
	H = r
	goto r
j:
	m.StepsLeft = b - 1
	z = Fn2144(m, f, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if z != 0 {
		r = z
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = Q | 2
	goto q
k:
	if uint32(e) < 4294967281 {
		d = g
		goto a
	}
	q = 0
	i = 0 - e
	goto n
l:
	B = e & 15
	goto m
o:
	D = base.B2i32(uint32(C) <= uint32(i-C))
	goto p
v:
	F = r + 7
	if uint32(F) <= 9 {
		goto x
	}
	G = 8732970
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = G
	goto w
x:
	aa = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[87])))
	G = aa
	goto y
}
func Fn16216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, i, d, q, r, j, e, H, k, I, J, l, s, t int32
	var K, u, L, f, v, w, n, N, g, O, o, P, Q, R, x, y int32
	var S, z, p, h, A, T, B, U, V, W, C, X, D, E int32
	F = m.G0
	c = F - 1024
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if l1 == G {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8777202
	E = -2
e:
	m.G0 = c + 1024
	m.StepsLeft = b
	return E
a:
	if l4 == 0 {
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	B = T + p
	if B != 0 {
		goto h
	}
i:
	if A != 0 {
		goto j
	}
k:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if W == 0 {
		goto l
	}
m:
	E = h
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8988024
	p = z
	h = -3
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = l2
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l4 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = c
	q = 1024
	if uint32(q) <= uint32(d) {
		goto o
	}
	r = d
p:
	j = r
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = j
	e = d - j
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	k = 0
	if base.B2i32(H == k)|base.B2i32(i == k) == k {
		goto r
	}
s:
	l = l0 + 232
	if e != 0 {
		goto t
	}
	s = 4
u:
	m.StepsLeft = b - 1
	t = Fn2145(m, l, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if t != 0 {
		p = e
		h = t
		goto a
	}
	u = e
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	f = L + u
	if l4 == 0 {
		goto w
	}
	n = f
x:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = n
	g = f - n
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	o = 0
	if base.B2i32(O == o)|base.B2i32(N == o) == o {
		goto y
	}
z:
	if g != 0 {
		goto A
	}
	x = 4
B:
	m.StepsLeft = b - 1
	y = Fn2145(m, l, x)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if y == 0 {
		u = g
		goto v
	}
	p = g
	h = y
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = i
	j = d
	goto q
o:
	r = q
	goto p
r:
	I = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if I < 0 {
		z = e
		goto b
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+448)) = uint8(J)
	goto s
t:
	s = 0
	goto u
c:
	m.StepsLeft = b
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = c
	v = 1024
	if uint32(v) <= uint32(f) {
		goto C
	}
	w = f
D:
	n = w
	goto x
C:
	w = v
	goto D
y:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if Q < 0 {
		z = g
		goto b
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+448)) = uint8(R)
	goto z
A:
	x = 0
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 0
	goto g
h:
	U = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = U - B
	goto i
j:
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = V - A
	goto k
l:
	C = h + 7
	if uint32(C) <= 9 {
		goto E
	}
	D = 8732970
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = D
	goto m
E:
	X = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[87])))
	D = X
	goto F
}
func Fn16320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, A, c, B, C, r, e, h, i, D, E, F, s, t, G, H int32
	var u, o, f, d, I, p, J, q, v, K, w, x, y, L, z, N int32
	var j, g, k, O, P, Q, l int32
	_ = P
	n = 0
	A = m.G0
	c = A - 65888
	m.G0 = c
	base.MemoryFill(m, c+12, n, int32(65872))
	m.StepsLeft = a - 1
	B = Fn16111(m, c+65887, 1, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 1 {
		l = n
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[88]))))
	if 12 < uint32(r) {
		l = n
		goto b
	}
	e = l4
	h = -1024
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 256
	t = 0
	m.StepsLeft = a - 1
	G = Fn16322(m, l1, c+12, 1, r, l6)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 0 {
		l = t
		goto b
	}
	u = 0
	o = u
	f = t
	d = u
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[88]))))
	m.StepsLeft = a - 1
	p = Fn16322(m, l1, c+12, 0, I, l6)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p < 0 {
		goto d
	}
	if uint32(p) <= 255 {
		goto h
	}
	q = 0
i:
	v = l0 + 3088 + q<<2
	K = *(*int32)(unsafe.Add(b, uint32(v)))
	if K != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	Fn15774(m, l0, o, f, q)
	b = m.M
	a = m.StepsLeft
	w = o + 1
	if w != l2 {
		j = w
		g = f
		k = d
		goto c
	}
	if l5 != 0 {
		goto l
	}
	j = 0
	g = f + 1
	k = d
c:
	if g < l3 {
		o = j
		f = g
		d = k
		goto g
	}
d:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[88]))))
	m.StepsLeft = a - 1
	P = Fn16322(m, l1, c+12, 0, O, l6)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = 1
b:
	m.G0 = c + 65888
	m.StepsLeft = a
	return l
a:
	m.StepsLeft = a
	return 0
f:
	i = l0 + h
	D = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	*(*int32)(unsafe.Add(b, uint32(i+1040))) = D
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e+256))))
	*(*int32)(unsafe.Add(b, uint32(i+2064))) = E
	F = int32(*(*uint8)(unsafe.Add(b, uint32(e+512))))
	s = 1
	*(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[79]))) = s
	*(*int32)(unsafe.Add(b, uint32(i+3088))) = F
	e = e + s
	h = h + 4
	goto e
h:
	q = p
	goto i
j:
	*(*int32)(unsafe.Add(b, uint32(v))) = 0
	goto k
l:
	x = 0
	y = d << 2
	L = *(*int32)(unsafe.Add(b, uint32(y)+uint32(_consts[89])))
	z = f + L
	if z < l3 {
		j = x
		g = z
		k = d
		goto c
	}
	if 3 <= uint32(d) {
		goto d
	}
	N = *(*int32)(unsafe.Add(b, uint32(y)+uint32(_consts[90])))
	j = x
	g = N
	k = d + 1
	goto c
}
func Fn16390(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, L, c, N, v, O, k, d, P, Q, l, R, w, x, p, q int32
	var y, z, S, T, A, n, B, o, C, U, r, D, V, W, E, F int32
	var G, X, s, t, Y, H, I, Z, aa, f, g, h, i, j, ab, ac int32
	var J, ad, ae, u, af, ag, ah, K, ai int32
	e = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 3 {
		goto h
	}
	k = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[91]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 8 {
		goto i
	}
	r = d
j:
	D = 1
	if r == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = 0
	g = k
	h = D
	i = V + 16
	j = 3
b:
	m.StepsLeft = b - 1
	Fn691(m, j, h, i, f, g)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	if J <= 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	u = *(*int32)(unsafe.Add(a, uint32(ae-40)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92]))) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[93]))) = 0
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ag = Fn16266(m, u, s, af, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto m
	}
	K = 0
	m.StepsLeft = b - 1
	Fn24279(m, K, 2, 8673278, K)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
n:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = ac
	goto f
h:
	v = 3
	m.StepsLeft = b - 1
	Fn690(m, v, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		f = 0
		g = e
		h = e
		i = e
		j = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch W - 2 {
	case 0:
		goto o
	case 1:
		s = 1
		goto g
	default:
	}
	E = 2
	F = l0 - -64
	m.StepsLeft = b - 1
	G = Fn712(m, F, E)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if G == 2 {
		goto p
	}
	s = base.B2i32(G != 0)
g:
	t = l0 + 80
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Y == 4 {
		goto q
	}
	I = 3
	m.StepsLeft = b - 1
	Z = Fn715(m, t, c+12, I)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto n
	}
	f = 0
	g = t
	h = I
	i = e
	j = 9
	goto b
i:
	if d == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if l == d {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if R&1 != 0 {
		goto r
	}
	A = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(n == d)
	if n == d {
		o = B
		goto e
	}
	if n != 0 {
		A = n
		goto s
	}
	o = B
e:
	C = o
t:
	if C != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[91]))
	r = U
	goto j
r:
	w = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if w == 0 {
		goto u
	}
	x = w + 1
	p = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = x - 1
	y = 0
	z = base.B2i32(q != y)
	if q == y {
		o = z
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+288))
	T = *(*int32)(unsafe.Add(a, uint32(S+p)))
	if T != d {
		x = q
		p = p + 4
		goto v
	}
	o = z
	goto e
u:
	C = 0
	goto t
k:
	f = 18
	g = k
	h = D
	i = e
	j = 9
	goto b
o:
	s = 0
	goto g
p:
	f = 2
	g = F
	h = E
	i = e
	j = 9
	goto b
q:
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	J = H
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn698(m, 3, 8800245, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn16677(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, e, d, q, A, r, B, C, D, i, s, t, j, u, k int32
	var E, l, F, v, n, g, G, w, x, o, p, y, h, z, H int32
	f = int32(1) << (uint(l1) % 32)
	c = int32(uint32(l1) >> 5)
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 0 <= d {
		goto d
	}
	t = 0 - d
	if uint32(t) <= uint32(c) {
		goto a
	}
	j = e
	u = -1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = u + 1
	E = *(*int32)(unsafe.Add(b, uint32(j)))
	if E == 0 {
		j = j + 4
		u = k
		goto e
	}
	if uint32(k) < uint32(c) {
		goto f
	}
	o = e + c<<2
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if c == k {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = p - f
	if uint32(p) < uint32(f) {
		goto h
	}
b:
	H = *(*int32)(unsafe.Add(b, uint32(e+(d^-1)<<2)))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d + base.B2i32(H == 0)
a:
	m.StepsLeft = a
	return
d:
	if uint32(c) < uint32(d) {
		goto i
	}
	r = c + 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	if B <= c {
		goto j
	}
	i = e
k:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = r
	if c == d {
		goto c
	}
	s = (c - d) << 2
	if s == 0 {
		goto c
	}
	base.MemoryFill(m, i+d<<2, int32(0), s)
c:
	*(*int32)(unsafe.Add(b, uint32(i+c<<2))) = f
	m.StepsLeft = a
	return
i:
	q = e + c<<2
	A = *(*int32)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(q))) = int32(int64(A) | int64(f))
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	C = Fn16523(m, l0, r)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		i = C
		goto k
	}
	m.StepsLeft = a
	return
f:
	l = e + c<<2
	F = *(*int32)(unsafe.Add(b, uint32(l)))
	v = F & int32(int64(f)^int64(int32(-1)))
	*(*int32)(unsafe.Add(b, uint32(l))) = v
	if c+base.B2i32(v == 0) != t {
		goto a
	}
	n = l - 4
	g = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(n)))
	if G != 0 {
		x = g
		goto m
	}
	w = 1
	if w < g {
		n = n - 4
		g = g - w
		goto l
	}
	x = 0
m:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0 - x
	m.StepsLeft = a
	return
g:
	y = 1
	*(*int32)(unsafe.Add(b, uint32(o))) = (p-y)&int32(int64(f)^int64(int32(-1))) + y
	m.StepsLeft = a
	return
h:
	h = c<<2 + e + 4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(h))) = z - 1
	if z == 0 {
		h = h + 4
		goto n
	}
	goto b
	goto b
}
func Fn16704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, e, j, t, u, v, Z, aa, f, w, k, l, g, x, y, z int32
	var A, n, B, C, D, E, F, o, G, H, I, p, h, J, K, i int32
	var L, c, N, d, ab, q, ac, O, ad, P, ae, Q, af, R, ag, S int32
	var ah, T, U, V, W, r, s, ai, X, aj int32
	Y = m.G0
	e = Y - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	j = l2 + l4
	t = (l2 + j) << 2
	u = t + 4
	if uint32(u) <= 32512 {
		goto e
	}
	m.StepsLeft = b - 1
	Z = Fn16530(m, e+12, u)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = Z
f:
	if l4 == 0 {
		goto b
	}
	w = l4 << 2
	if w == 0 {
		goto b
	}
	base.MemoryFill(m, f, int32(0), w)
b:
	if l2 != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn16618(m, j<<2+f, l0, f, j, l3, l4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != 0 {
		goto i
	}
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	v = e - (t+19)&-16
	m.G0 = v
	f = v
	goto f
a:
	m.StepsLeft = b
	return
g:
	k = f + l4<<2
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = l2 - 1
	if g == 0 {
		r = l
		s = k
		goto d
	}
	x = g & 7
	if x != 0 {
		goto j
	}
	I = l1
	p = l
	h = k
	J = g
k:
	if uint32(l2-2) < 7 {
		r = p
		s = h
		goto d
	}
	K = p
	i = 0
	L = J
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = h + i
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	N = 4
	d = I + i
	ab = *(*int32)(unsafe.Add(a, uint32(d+N)))
	*(*int32)(unsafe.Add(a, uint32(c+N))) = ab
	q = 8
	ac = *(*int32)(unsafe.Add(a, uint32(d+q)))
	*(*int32)(unsafe.Add(a, uint32(c+q))) = ac
	O = 12
	ad = *(*int32)(unsafe.Add(a, uint32(d+O)))
	*(*int32)(unsafe.Add(a, uint32(c+O))) = ad
	P = 16
	ae = *(*int32)(unsafe.Add(a, uint32(d+P)))
	*(*int32)(unsafe.Add(a, uint32(c+P))) = ae
	Q = 20
	af = *(*int32)(unsafe.Add(a, uint32(d+Q)))
	*(*int32)(unsafe.Add(a, uint32(c+Q))) = af
	R = 24
	ag = *(*int32)(unsafe.Add(a, uint32(d+R)))
	*(*int32)(unsafe.Add(a, uint32(c+R))) = ag
	S = 28
	ah = *(*int32)(unsafe.Add(a, uint32(d+S)))
	*(*int32)(unsafe.Add(a, uint32(c+S))) = ah
	T = 32
	U = i + T
	V = *(*int32)(unsafe.Add(a, uint32(d+T)))
	W = L - q
	if W != 0 {
		K = V
		i = U
		L = W
		goto l
	}
	r = V
	s = h + U
d:
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	goto h
j:
	y = l1
	z = x
	A = l
	n = k
	B = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	C = 1
	D = B - C
	E = 4
	F = n + E
	o = y + E
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	H = z - C
	if H != 0 {
		y = o
		z = H
		A = G
		n = F
		B = D
		goto m
	}
	I = o
	p = G
	h = F
	J = D
	goto k
i:
	m.StepsLeft = b - 1
	Fn16531(m, X)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, r, h, aK, aL, aM, d, s, e, i, aN, t, k, N, u, O int32
	var P, Q, R, S, v, T, U, V, W, X, Y, w, Z, x, aa, f int32
	var g, ab, ac, ad, ae, y, af, ag, ah, ai, aj, ak, al, am, z, A int32
	var aO, aP, B, C, l, an, ao, n, ap, aQ, aq, c, aR, ar, aS, o int32
	var D, p, as, j, aT, aU, aV, aW, E, aX, at, au, F, G, av, H int32
	var aw, ax, ay, az, q, aA, aB, I, aC, aD, aE, J, aF, aG, K, aH int32
	var aI, L, aY, aZ int32
	aJ = m.G0
	r = aJ - 16
	m.G0 = r
	h = l2 - 1
	m.StepsLeft = b - 1
	Fn16637(m, l3, l1, h)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16592(m, l0, l3, l3)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16527(m, l0, l0, l1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = 1
	i = 31
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(uint32(aN) >> (uint(e) % 32))
	k = s - e
	if k == 0 {
		z = d
		A = t
		goto b
	}
	N = k & 3
	if N != 0 {
		goto d
	}
	w = d
	Z = d
	x = t
	aa = k
e:
	if uint32(s-2) < 3 {
		z = w
		A = x
		goto b
	}
	f = w
	g = Z + 16
	ab = x
	ac = aa
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 12
	ae = *(*int32)(unsafe.Add(a, uint32(g-ad)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae<<(uint(i)%32) + ab
	y = 4
	af = 8
	ag = *(*int32)(unsafe.Add(a, uint32(g-af)))
	*(*int32)(unsafe.Add(a, uint32(f+y))) = ag<<(uint(i)%32) | int32(uint32(ae)>>(uint(e)%32))
	ah = *(*int32)(unsafe.Add(a, uint32(g-y)))
	*(*int32)(unsafe.Add(a, uint32(f+af))) = ah<<(uint(i)%32) | int32(uint32(ag)>>(uint(e)%32))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f+ad))) = ai<<(uint(i)%32) | int32(uint32(ah)>>(uint(e)%32))
	aj = 16
	ak = f + aj
	al = int32(uint32(ai) >> (uint(e) % 32))
	am = ac - y
	if am != 0 {
		f = ak
		g = g + aj
		ab = al
		ac = am
		goto f
	}
	z = ak
	A = al
b:
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(d+s<<2-4)))
	B = aO - base.B2i32(aP == 0)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	C = h&1 + h
	if uint32(l2) <= 65537 {
		goto g
	}
	aq = 4
	c = r + aq
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	aR = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	ar = m.T0[aR].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = base.B2i32(C != o)
	D = int32(uint32(h) >> 1)
	if D == o {
		L = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p == 0 {
		L = o
		goto c
	}
	as = p >> 31
	j = p ^ as - as
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT <= j {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = aW
i:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = int32(uint32(D) >> 16)
	au = D & 65535
	F = E
	G = aX
	av = j
	H = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	ax = 65535
	ay = aw & ax
	az = ay * au
	q = 16
	aA = int32(uint32(aw) >> (uint(q) % 32))
	aB = aA * au
	I = aB + ay*at + int32(uint32(az)>>(uint(q)%32))
	aC = az&ax + H + I<<(uint(q)%32)
	*(*int32)(unsafe.Add(a, uint32(F))) = aC
	aD = aA * at
	if uint32(I) < uint32(aB) {
		goto k
	}
	aE = aD
l:
	J = int32(uint32(I)>>(uint(q)%32)) + aE + base.B2i32(uint32(aC) < uint32(H))
	aF = 4
	aG = av - 1
	if aG != 0 {
		F = F + aF
		G = G + aF
		av = aG
		H = J
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E+j<<2))) = J
	K = 0
	aH = j + base.B2i32(J != K)
	if p < K {
		goto m
	}
	aI = aH
n:
	L = aI
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	m.StepsLeft = b - 1
	Fn16528(m, l0, l0, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16517(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
o:
	m.G0 = r + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	u = d
	O = d
	P = N
	Q = t
	R = k
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 4
	v = O + S
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + T<<(uint(i)%32)
	U = 1
	V = R - U
	W = u + S
	X = int32(uint32(T) >> (uint(e) % 32))
	Y = P - U
	if Y != 0 {
		u = W
		O = v
		P = Y
		Q = X
		R = V
		goto p
	}
	w = W
	Z = v
	x = X
	aa = V
	goto e
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = C * int32(uint32(h)>>1)
	*(*int32)(unsafe.Add(a, uint32(l))) = an - ao
	if uint32(an) < uint32(ao) {
		goto q
	}
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(l+B<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B - base.B2i32(aQ == 0)
	goto o
q:
	n = l + 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ap - 1
	if ap == 0 {
		n = n + 4
		goto s
	}
	goto r
h:
	m.StepsLeft = b - 1
	aU = Fn16523(m, c, j+1)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	E = aU
	goto i
k:
	aE = aD + 65536
	goto l
m:
	aI = K - aH
	goto n
}
func Fn16784(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ac, d, y, ad, j, f, ae, af, ag, z, A, ah, B, k, ai int32
	var aj, ak, al, C, h, am, l, n, D, an, c, E, F, ao, G, H int32
	var I, J, o, ap, p, K, L, aq, N, O, P, Q, q, R, S, ar int32
	var T, U, V, W, r, as, at, au, s, e, X, av, Y, t, aw, g int32
	var u, Z, v, ax, ay, az, aA, w, i, aB, aC, aD, aa, ab, aE int32
	x = 0
	ac = m.G0
	d = ac - 16
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(y-3) <= 4294967293 {
		goto k
	}
	j = 1
	f = l0 + 48
	m.StepsLeft = b - 1
	ae = Fn16772(m, f, d+12, j)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, _consts[15]))
	if ag != 0 {
		l = f
		n = j
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z == 10 {
		goto m
	}
	B = f
	k = z
n:
	switch k {
	case 0:
		C = 8620802
		goto e
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	al = Fn686(m, k)
	a = m.M
	b = m.StepsLeft
	h = al
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.StepsLeft = b - 1
	Fn697(m, 1, 8599670, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = f
	n = j
d:
	D = 0
	m.StepsLeft = b - 1
	Fn691(m, 1, n, D, D, l)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
l:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = 2
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch F {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	if F <= 0 {
		goto t
	}
	I = 1
u:
	J = I
v:
	o = J
f:
	if 0 < o {
		goto w
	}
	m.StepsLeft = b - 1
	Fn698(m, 1, 8959490, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	Fn690(m, 1, 2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		l = x
		n = x
		goto d
	}
a:
	m.StepsLeft = b
	return
m:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	k = ah
	goto n
e:
	h = C
	goto c
p:
	C = 8667596
	goto e
o:
	h = 8681743
	goto c
q:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	h = ak + 16
	goto c
s:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(E) < uint32(G) {
		J = 1
		goto v
	}
	if uint32(G) < uint32(E) {
		goto x
	}
	H = 0
y:
	o = H
	goto f
r:
	o = -1
	goto f
x:
	H = -1
	goto y
t:
	I = -1
	goto u
w:
	m.StepsLeft = b - 1
	Fn16761(m, l1, d+8)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = 2
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch L {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	if L <= 0 {
		goto B
	}
	P = 1
C:
	Q = P
D:
	q = Q
g:
	if q <= 0 {
		w = 0
		goto h
	}
	R = 310243
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch S {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	if S <= 0 {
		goto G
	}
	V = 1
H:
	W = V
I:
	r = W
i:
	if r < 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn16638(m, p, c, 2)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn16712(m, p, 10357, 10358)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = az
h:
	if y == 1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aB != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4701(m, i+8)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aa = 2
	if w == aa {
		goto L
	}
	ab = aa
M:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ab
	goto b
A:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(K) < uint32(N) {
		Q = 1
		goto D
	}
	if uint32(N) < uint32(K) {
		goto N
	}
	O = 0
O:
	q = O
	goto g
z:
	q = -1
	goto g
N:
	O = -1
	goto O
B:
	P = -1
	goto C
F:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(R) < uint32(T) {
		W = 1
		goto I
	}
	if uint32(T) < uint32(R) {
		goto P
	}
	U = 0
Q:
	r = U
	goto i
E:
	r = -1
	goto i
P:
	U = -1
	goto Q
G:
	V = -1
	goto H
J:
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if au != 0 {
		goto R
	}
	s = 0
S:
	e = s | 1 + base.B2i32(s == 3) - 2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = base.B2i32(uint32(e) < 9)
	av = base.I32_rem_u_s(e, int32(3))
	if X|base.B2i32(av == 0) != 0 {
		v = X
		goto j
	}
	Y = 3
	t = 23104976
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	g = Y + aw
	u = base.I32_div_u_s(e, g)
	Z = base.B2i32(uint32(u) < uint32(g))
	if uint32(u) < uint32(g) {
		v = Z
		goto j
	}
	if e != g*u {
		Y = g
		t = t + 1
		goto U
	}
	v = Z
j:
	if v == 0 {
		e = e - 2
		goto T
	}
	m.StepsLeft = b - 1
	Fn16593(m, p, e)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	w = 2
	goto h
R:
	s = at
	goto S
K:
	m.StepsLeft = b - 1
	Fn796(m, i, 1)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
L:
	ab = 3
	goto M
}
func Fn17056(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, d, b, v, w, x, i, e, y, z, f, A, B, j, k, l int32
	var C, n, D, E, F, G, H, g, I, o, p, q, r, s, J, K int32
	var t, L, N, O, u int32
	h = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -16
	m.StepsLeft = c - 1
	w = Fn728(m, v, 9025899, d+-48)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if i == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(A) < 64 {
		j = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 64
	m.StepsLeft = c - 1
	Fn24279(m, 0, 2, 8484388, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 <= k {
		o = k
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	C = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = c - 1
	n = Fn17051(m, d+-12, l+16, C, j)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if n != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	g = G + H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if 0 <= g {
		o = g
		goto d
	}
	m.StepsLeft = c - 1
	Fn698(m, 3, 8987763, 0)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, _consts[95]))
	if e != 0 {
		goto h
	}
i:
	m.StepsLeft = c - 1
	z = Fn24828(m, 57654976)
	a = m.M
	c = m.StepsLeft
	f = z
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	j = f
	goto c
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if y != 0 {
		f = e
		goto j
	}
	goto i
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = 16
	J = *(*int32)(unsafe.Add(a, uint32(r)+12))
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.StepsLeft = c - 1
	t = Fn17057(m, d+-28, r+s, J, p+s, q, o, K, 0)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.StepsLeft = c - 1
	Fn17052(m, t, 23196384, N)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if u == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.StepsLeft = c - 1
	Fn17052(m, n, 23196384, E)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn17073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, F, i, G, H, t, u, I, o, v, w, J, p, j, K, x int32
	var L, k, y, e, f, z, q, A, B, l, N, O, P, Q, R, n int32
	var S, T, U, V, W, c, r, C, h, s, X, Y, D, E, Z, aa int32
	var ab, ac, ad, ae, af, ag, d int32
	g = 0
	F = m.G0
	i = F - 16
	m.G0 = i
	m.StepsLeft = a - 1
	G = Fn1405(m, l1, i+12)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		d = g
		goto b
	}
	t = 46
	m.StepsLeft = a - 1
	u = Fn24545(m, l0, t)
	b = m.M
	a = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if I == t {
		goto c
	}
	o = 0
d:
	if o == 0 {
		d = g
		goto b
	}
	v = 46
	m.StepsLeft = a - 1
	w = Fn24545(m, o+1, v)
	b = m.M
	a = m.StepsLeft
	J = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if J == v {
		goto e
	}
	p = 0
f:
	if p == 0 {
		d = g
		goto b
	}
	j = p + 1
	m.StepsLeft = a - 1
	K = Fn24548(m, j, 8980547)
	b = m.M
	a = m.StepsLeft
	x = K + j
	L = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if L != 0 {
		goto g
	}
	k = 0
h:
	if k == 0 {
		d = g
		goto b
	}
	y = k + 1
	m.StepsLeft = a - 1
	e = Fn24553(m, y)
	b = m.M
	a = m.StepsLeft
	f = k - j
	z = 63
	if base.B2i32(uint32(z) < uint32(f))|base.B2i32(uint32(z) < uint32(e)) != 0 {
		d = g
		goto b
	}
	q = 1
	A = f + q
	B = e + q
	if l2 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	n = Fn4982(m, 156)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn4982(m, B)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(n)+8)) = T
	m.StepsLeft = a - 1
	V = Fn4982(m, A)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = n
	r = n + 8
	C = q
	h = V
j:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = h
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e != 0 {
		goto k
	}
l:
	X = 0
	*(*uint8)(unsafe.Add(b, uint32(e+s))) = uint8(X)
	if f != 0 {
		goto m
	}
n:
	Y = 0
	*(*uint8)(unsafe.Add(b, uint32(f+h))) = uint8(Y)
	m.StepsLeft = a - 1
	D = Fn15809(m, s, h)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = D
	if D == -1 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(c)+152)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = C
	ae = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	af = Fn1404(m, 23198200, c, l2, 1, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = af
b:
	m.G0 = i + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	o = u
	goto d
e:
	p = w
	goto f
g:
	k = x
	goto h
i:
	m.StepsLeft = a - 1
	l = Fn5017(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn5032(m, B)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(l)+8)) = O
	m.StepsLeft = a - 1
	Q = Fn5032(m, A)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = l
	r = l + 8
	C = 0
	h = Q
	goto j
k:
	base.MemoryCopy(m, s, y, e)
	goto l
m:
	base.MemoryCopy(m, h, j, f)
	goto n
o:
	E = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if l2 != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn4984(m, E)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	Fn4984(m, ab)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = 0
	goto b
p:
	m.StepsLeft = a - 1
	Fn24566(m, E)
	b = m.M
	a = m.StepsLeft
	Z = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	Fn24566(m, Z)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	d = 0
	goto b
}
func Fn17394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, k, l, e, n, f, o, g, E, p, F, G, q, r, s int32
	var t, h, H, I, u, v, i, w, J, x, y, z, A, B, j, K int32
	var C, D, L, b int32
	c = -1
	if l2 < 0 {
		b = c
		goto a
	}
	d = l1 & 268435455
	switch int32(uint32(l1)>>28) - 2 {
	case 0:
		goto b
	default:
		b = c
	case 2:
		goto c
	case 3:
		goto d
	}
a:
	return b
c:
	if d == 0 {
		b = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = y + d<<2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A <= l2 {
		b = c
		goto a
	}
	B = z + 4
	if l3 != 0 {
		goto e
	}
f:
	D = 2
	L = *(*int32)(unsafe.Add(a, uint32(B+A<<(uint(D)%32)+l2<<(uint(D)%32))))
	b = L
	goto a
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = G + d<<1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if uint32(r) <= uint32(l2) {
		b = c
		goto a
	}
	s = q + 2
	if l3 != 0 {
		goto g
	}
h:
	v = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(s+l2<<(uint(v)%32)+r<<(uint(v)%32)))))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w <= i {
		goto i
	}
	x = i
j:
	return x | 1610612736
b:
	if d == 0 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = k + d<<2
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if uint32(e) <= uint32(l2) {
		b = c
		goto a
	}
	n = l + 2
	f = 1
	if l3 != 0 {
		goto k
	}
l:
	F = *(*int32)(unsafe.Add(a, uint32(n+e<<(uint(f)%32)+(e^-1)&f<<(uint(f)%32)+l2<<2)))
	return F
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(n+l2<<1))))
	if g < o {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = E + g - o
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	goto l
m:
	p = g + k
	goto n
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(s+l2<<1))))
	if h < t {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = I + h - t
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	goto h
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = H + h
	goto p
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J + (i - w)
	goto j
e:
	j = *(*int32)(unsafe.Add(a, uint32(B+l2<<2)))
	if 0 <= j {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = K + j&2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	goto f
q:
	C = j + y
	goto r
}
func Fn17649(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var G, H, I, u, v, p, w, x, e, J, c, K, y, z, A, i int32
	var q, L, j, k, B, g, r, f, N, d, O, C, l, D, E, s int32
	var P, n, o, F, h, t int32
	_, _ = L, P
	if uint32(l1) <= 255 {
		goto d
	}
	if uint32(l1) <= 2047 {
		goto e
	}
	if base.B2i32(l1&-8192 != 57344)&base.B2i32(55296 <= uint32(l1)) == 0 {
		goto f
	}
	if 1114111 < uint32(l1) {
		t = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+848))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	N = *(*int32)(unsafe.Add(a, uint32(r+f<<2)))
	if l1 < N {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+844))
	if d <= f {
		h = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(r+d<<2-4)))
	if O <= l1 {
		h = d
		goto a
	}
	C = (d + f) >> 1
	if C == f {
		h = d
		goto a
	}
	l = C
	D = d
	E = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r+l<<2)))
	P = base.B2i32(l1 < s)
	if l1 < s {
		goto i
	}
	n = l
j:
	if l1 < s {
		goto k
	}
	o = D
l:
	F = (n + o) >> 1
	if n != F {
		l = F
		D = o
		E = n
		goto h
	}
	h = o
a:
	t = h & 1
c:
	m.StepsLeft = b
	return base.I32_extend8_s(t)
d:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1)+4)))
	m.StepsLeft = b
	return base.I32_extend8_s(G)
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0+l1&63<<2)+264))
	m.StepsLeft = b
	return base.I32_extend8_s(int32(uint32(H)>>(uint(int32(uint32(l1)>>6))%32)) & 1)
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0+int32(uint32(l1)>>4)&252)+520))
	u = int32(uint32(l1) >> 12)
	v = int32(uint32(I)>>(uint(u)%32)) & 65537
	if uint32(v) <= 1 {
		t = v
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+848))
	w = 2
	x = l0 + u<<(uint(w)%32)
	e = *(*int32)(unsafe.Add(a, uint32(x)+776))
	J = *(*int32)(unsafe.Add(a, uint32(p+e<<(uint(w)%32))))
	if l1 < J {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(x+780)))
	if c <= e {
		g = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(p+c<<2-4)))
	if K <= l1 {
		g = c
		goto b
	}
	y = (e + c) >> 1
	if y == e {
		g = c
		goto b
	}
	z = e
	A = c
	i = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+i<<2)))
	L = base.B2i32(l1 < q)
	if l1 < q {
		goto o
	}
	j = i
p:
	if l1 < q {
		goto q
	}
	k = A
r:
	B = (j + k) >> 1
	if j != B {
		z = j
		A = k
		i = B
		goto n
	}
	g = k
b:
	m.StepsLeft = b
	return base.I32_extend8_s(g & 1)
m:
	g = e
	goto b
o:
	j = z
	goto p
q:
	k = i
	goto r
g:
	h = f
	goto a
i:
	n = E
	goto j
k:
	o = l
	goto l
}
func Fn17723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, ab, ac, e, ad, E, F, f, n, ae, G, h, af, i, o int32
	var ag, u, v, H, p, I, ah, w, J, K, ai, aj, x, y, L, q int32
	var ak, N, al, am, O, j, an, P, Q, z, ao, ap, R, aq, A, r int32
	var ar, B, k, as, S, T, c, U, at, g, au, av, aw, ax, ay, az int32
	var aA, s, V, W, X, t, Y, aB, C, l, aC, Z, aD, aa int32
	D = l1
	d = l2
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ab == 0 {
		goto i
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto k
	}
l:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(D)
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(d)
	P = 2
	Q = j + P
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q
	if uint32(d) < uint32(P) {
		Z = Q
		goto e
	}
f:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD - aa
	m.StepsLeft = b
	return aa
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = ad - E
	f = F >> 1
	if f < -1 {
		goto g
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if n&16 == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = n & 2
	if G != 0 {
		goto m
	}
	h = ae
n:
	if f == -1 {
		goto o
	}
	if f < h {
		goto p
	}
	H = h
q:
	p = H
r:
	if p <= 1023 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	I = n | -32
t:
	ah = I & 65519
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ah)
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 1
	K = f + J
	ai = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if aj&2 != 0 {
		goto u
	}
	x = ai << (uint(J) % 32)
v:
	if x < K {
		goto w
	}
	y = x
x:
	if y <= 256 {
		goto y
	}
	L = y
z:
	m.StepsLeft = b - 1
	q = Fn17196(m, w, L)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	if q == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q + F
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + (ac - E)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(N)+12))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if am&2 != 0 {
		goto C
	}
	O = al
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O - f
	goto j
m:
	h = 29
	goto n
o:
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if G != 0 {
		goto E
	}
	i = af
F:
	if h <= 0 {
		v = i
		goto h
	}
	o = i
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if ag == 0 {
		v = o
		goto h
	}
	u = o + 2
	if uint32(u) < uint32(i+h<<1) {
		o = u
		goto G
	}
	v = u
h:
	p = (v - i) >> 1
	goto r
E:
	i = e + 6
	goto F
p:
	H = f
	goto q
s:
	I = n&31 | p<<5
	goto t
u:
	x = 58
	goto v
w:
	y = K
	goto x
y:
	L = 256
	goto z
A:
	m.StepsLeft = b
	return 0
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return 0
C:
	O = 29
	goto D
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	z = j - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if ao&64512 != 56320 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(ap) {
		goto a
	}
	R = j - 4
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if aq&64512 != 55296 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) <= uint32(ar) {
		t = A
		goto b
	}
	B = r - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B
	k = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if k&64512 != 56320 {
		c = k
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(B) <= uint32(as) {
		c = k
		goto c
	}
	S = r - 4
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if T&64512 != 55296 {
		c = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = S
	c = k + T<<10 - 56613888
c:
	if c&-1024 == 55296 {
		t = A
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(U)+6)))
	if uint32(c) < uint32(at) {
		t = A
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(U)+32))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(c) <= 65535 {
		goto I
	}
	if uint32(c) <= 1114111 {
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = aA - 1
d:
	V = 1
	W = int32(*(*uint16)(unsafe.Add(a, uint32(au+s<<(uint(V)%32)))))
	if 64511 < uint32(W) {
		goto K
	}
	X = 0
L:
	t = X
b:
	if uint32(d) < uint32(t&255) {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Y + 2
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = Y
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = C - 2
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(aC)
	if l != aB {
		C = l
		goto M
	}
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(D)
	if 1 < uint32(d) {
		goto f
	}
	Z = l + 2
	goto e
k:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if uint32(d) < uint32(an) {
		goto H
	}
	goto l
I:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av+int32(uint32(c)>>5)&134217726))))
	s = aw + c&63
	goto d
J:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if !(ax <= c) {
		m.StepsLeft = b - 1
		az = Fn17626(m, g, c)
		a = m.M
		b = m.StepsLeft
		s = az
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = ay - 2
	goto d
K:
	X = int32(uint32(W) >> (uint(V) % 32))
	goto L
}
func Fn18357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, S, b, v, w, T, U, d, V, W, x, y, z, X, Y, Z int32
	var aa, A, q, ab, h, ac, B, C, ad, ae, D, e, af, i, j, ag int32
	var E, f, ah, g, k, ai, r, s, F, l, G, aj, n, ak, H, al int32
	var I, am, J, t, an, u, K, L, ao, N, ap, aq, O, ar, o, P int32
	var as, at, au, av, Q int32
	var R int64
	_, _, _ = ad, as, au
	p = 0
	S = m.G0
	b = S - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p
	v = b + 172
	m.StepsLeft = c - 1
	w = Fn18320(m, v)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if U <= 0 {
		goto f
	}
	Q = p
g:
	m.G0 = b + 176
	m.StepsLeft = c
	return Q
a:
	m.StepsLeft = c
	return 0
f:
	d = b + 108
	V = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23198628
	if uint32(l1) <= 65535 {
		goto h
	}
	if 1114111 < uint32(l1) {
		goto i
	}
	W = int32(uint32(l1)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(W)
	x = l1&1023 | -9216
	y = 8
	z = 66
j:
	*(*uint16)(unsafe.Add(a, uint32(d+y))) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(z)
i:
	X = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 23198628
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 44
	m.StepsLeft = c - 1
	Z = Fn17718(m, b+8, 5, v)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto k
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D != 0 {
		goto m
	}
n:
	n = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ak <= n {
		goto o
	}
	P = n
p:
	m.StepsLeft = c - 1
	as = Fn17192(m, b+44)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	au = Fn17192(m, d)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Q = P
	goto g
h:
	x = l1
	y = 6
	z = 34
	goto j
k:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	q = base.I32_extend16_s(A)
	if A&17 != 0 {
		h = p
		goto c
	}
	if q&2 != 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = ab
c:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q < 0 {
		goto r
	}
	B = q >> 5
s:
	C = 1
	m.StepsLeft = c - 1
	ad = Fn17743(m, w, h, h+B<<(uint(C)%32), 0, C, b+8, b+172)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto l
q:
	h = b + 114
	goto c
r:
	B = ac
	goto s
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = (af - D) >> 1
	if i < -1 {
		goto d
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if j&16 == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = j & 2
	if E != 0 {
		goto t
	}
	f = ag
u:
	if i == -1 {
		goto v
	}
	if i < f {
		goto w
	}
	F = f
x:
	l = F
y:
	if l <= 1023 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	G = j | -32
A:
	aj = G & 65519
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aj)
d:
	goto n
t:
	f = 29
	goto u
v:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if E != 0 {
		goto B
	}
	g = ah
C:
	if f <= 0 {
		s = g
		goto e
	}
	k = g
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ai == 0 {
		s = k
		goto e
	}
	r = k + 2
	if uint32(r) < uint32(g+f<<1) {
		k = r
		goto D
	}
	s = r
e:
	l = (s - g) >> 1
	goto y
B:
	g = e + 6
	goto C
w:
	F = i
	goto x
z:
	G = j&31 | l<<5
	goto A
o:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if H&1 != 0 {
		goto E
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if I&1 != 0 {
		o = n
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J = base.I32_extend16_s(H)
	if J < 0 {
		goto F
	}
	t = J >> 5
G:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = base.I32_extend16_s(I)
	if u < 0 {
		goto H
	}
	K = u >> 5
I:
	if t != K {
		o = n
		goto b
	}
	L = b + 44
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u&2 != 0 {
		goto J
	}
	N = ao
K:
	ap = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if aq&2 != 0 {
		goto L
	}
	O = ap
M:
	m.StepsLeft = c - 1
	ar = Fn24540(m, O, N, t<<1)
	a = m.M
	c = m.StepsLeft
	o = base.B2i32(base.B2i32(ar == 0) != 0)
b:
	P = o ^ 1
	goto p
E:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	o = al & 1
	goto b
F:
	t = am
	goto G
H:
	K = an
	goto I
J:
	N = b + 114
	goto K
L:
	O = b + 50
	goto M
}
func Fn18430(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, t, e, u, f, v, g, w, h, x, i, y, j, z, k int32
	var A, l, B, n, C, o, D, p, E, d, q, F, G, r int32
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, _consts[96]))
	if c != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[97]))
	if e != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, _consts[98]))
	if f != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, _consts[99]))
	if g != 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, _consts[100]))
	if h != 0 {
		goto k
	}
l:
	i = *(*int32)(unsafe.Add(a, _consts[101]))
	if i != 0 {
		goto m
	}
n:
	j = *(*int32)(unsafe.Add(a, _consts[102]))
	if j != 0 {
		goto o
	}
p:
	k = *(*int32)(unsafe.Add(a, _consts[103]))
	if k != 0 {
		goto q
	}
r:
	l = *(*int32)(unsafe.Add(a, _consts[104]))
	if l != 0 {
		goto s
	}
t:
	n = *(*int32)(unsafe.Add(a, _consts[105]))
	if n != 0 {
		goto u
	}
v:
	o = *(*int32)(unsafe.Add(a, _consts[106]))
	if o != 0 {
		goto w
	}
x:
	p = *(*int32)(unsafe.Add(a, _consts[107]))
	if p != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	d = *(*int32)(unsafe.Add(a, _consts[109]))
	if d != 0 {
		goto A
	}
B:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[110])) = r
	*(*int32)(unsafe.Add(a, _consts[109])) = r
	m.StepsLeft = b
	return 1
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[96])) = s
	m.StepsLeft = b - 1
	Fn17093(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn18435(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn18435(m, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 0
	goto h
i:
	m.StepsLeft = b - 1
	Fn18435(m, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 0
	goto j
k:
	m.StepsLeft = b - 1
	Fn18435(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
	goto l
m:
	m.StepsLeft = b - 1
	Fn18435(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
	goto n
o:
	m.StepsLeft = b - 1
	Fn18435(m, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = 0
	goto p
q:
	m.StepsLeft = b - 1
	Fn18435(m, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
	goto r
s:
	m.StepsLeft = b - 1
	Fn18435(m, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 0
	goto t
u:
	m.StepsLeft = b - 1
	Fn18435(m, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = 0
	goto v
w:
	m.StepsLeft = b - 1
	Fn18435(m, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = 0
	goto x
y:
	m.StepsLeft = b - 1
	Fn17303(m, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = 0
	goto z
A:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 0 {
		goto C
	}
b:
	m.StepsLeft = b - 1
	Fn17093(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn17303(m, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18448(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, e, g, i, k, n, p, r, t, v, x, z, B, D, F, H
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = J, L, O, Q, S, U, W, Y, aa, ac, ae, ag, ai, ak, am, ao
	_, _, _, _, _ = aq, as, au, aw, ay
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55387952
	m.StepsLeft = a - 1
	c = Fn17192(m, l0+2772)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn17192(m, l0+2708)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn17192(m, l0+2644)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn17192(m, l0+2580)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn17192(m, l0+2516)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn17192(m, l0+2452)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn17523(m, l0+1928)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn17192(m, l0+1860)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn17192(m, l0+1796)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn17192(m, l0+1732)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn17192(m, l0+1668)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn17192(m, l0+1604)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn17192(m, l0+1540)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn17192(m, l0+1476)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	F = Fn17192(m, l0+1412)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn17192(m, l0+1348)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn17192(m, l0+1284)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn17192(m, l0+1220)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn17192(m, l0+1156)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn17192(m, l0+1092)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	S = Fn17192(m, l0+1028)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	U = Fn17192(m, l0+964)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn17192(m, l0+900)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn17192(m, l0+836)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aa = Fn17192(m, l0+772)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn17192(m, l0+708)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ae = Fn17192(m, l0+644)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ag = Fn17192(m, l0+580)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ai = Fn17192(m, l0+516)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ak = Fn17192(m, l0+452)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn17192(m, l0+388)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ao = Fn17192(m, l0+324)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aq = Fn17192(m, l0+260)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	as = Fn17192(m, l0+196)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	au = Fn17192(m, l0+132)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aw = Fn17192(m, l0+68)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ay = Fn17192(m, l0+4)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		m.StepsLeft = a
		return l0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn18880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, A, d, B, C, D, E, l, n, o, p, q, F, j, r, s int32
	var f, t, G, u, H, g, k, v, e, h, I, J, K, w, i, L int32
	var N, x, y, O, z int32
	c = l1
	A = m.G0
	d = A - 16
	m.G0 = d
	if uint32(c) <= 64 {
		goto c
	}
	if 16777216 <= uint32(c) {
		goto d
	}
	if uint32(c) <= 6911 {
		goto e
	}
	n = int32(uint32(c) >> 16)
	if uint32(c) <= 1179647 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(n)
	o = 126
	p = d + 13
	q = 3
g:
	F = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(F)
	j = q
	r = o
h:
	*(*uint8)(unsafe.Add(a, uint32(d+11+j))) = uint8(c)
	s = 1
	f = j + s
	t = r << (uint(s) % 32)
i:
	G = t | l2
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(G)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = H + f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k < g {
		goto j
	}
	x = k
	y = u
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	if f == 0 {
		goto a
	}
	base.MemoryCopy(m, y+(x-g), d+11, f)
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = O
l:
	m.G0 = d + 16
	m.StepsLeft = b
	return z
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+60))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, c<<1+32|l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		z = D
		goto l
	}
b:
	m.StepsLeft = b
	return 0
d:
	l = 16711935
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = base.I32_rotr(c, int32(24))&l | base.I32_rotr(c&l, int32(8))
	f = 5
	t = 254
	goto i
e:
	j = 1
	r = int32(uint32(c)>>8) + 81
	goto h
f:
	o = n + 108
	p = d + 12
	q = 2
	goto g
j:
	v = k
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = v << 1
	if e <= g {
		v = e
		goto m
	}
	m.StepsLeft = b - 1
	h = Fn17078(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn17080(m, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	x = e
	y = h
	goto k
n:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn17080(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto a
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	base.MemoryCopy(m, h+(e-i), w+(L-i), i)
	goto p
}
func Fn19317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, g, r, h, s, t, u, v, l, w, x, d, i, y, z int32
	var A, B, n, C, D, E, e, j, F, G, H, I, o, J, K, L int32
	var f, k, N, O, P, Q, p, R, S, T, U, V int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(c == 0)|base.B2i32(l3 <= l2) != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < q {
		goto b
	}
	g = l0 + 16
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if -1 <= h {
		goto d
	}
e:
	m.StepsLeft = b - 1
	t = Fn17602(m, c, h+1, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = v
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(w+l<<2))) = r
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 1
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if -1 <= i {
		goto h
	}
i:
	m.StepsLeft = b - 1
	z = Fn17602(m, d, i+1, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = B
k:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(C+n<<2))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D + 1
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if -1 <= j {
		goto l
	}
m:
	m.StepsLeft = b - 1
	G = Fn17602(m, e, j+1, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = I
o:
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(J+o<<2))) = l2 + E
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K + 1
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if -1 <= k {
		goto p
	}
c:
	m.StepsLeft = b - 1
	O = Fn17602(m, f, k+1, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = Q
r:
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(R+p<<2))) = l3 + L
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S + 1
q:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T <= 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn17598(m, U, h)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h < s {
		l = h
		goto g
	}
	goto e
a:
	m.StepsLeft = b
	return
h:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i < y {
		n = i
		goto k
	}
	goto i
l:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j < F {
		o = j
		goto o
	}
	goto m
p:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if k < N {
		p = k
		goto r
	}
	goto c
	goto c
}
func Fn19768(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aE, w, aF, K, L, e, x, N, aG, o, O, aH, aI, aJ, aK int32
	var aL, P, aM, Q, aN, R, S, aO, k, y, aP, f, aQ, aR, p, q int32
	var aS, z, A, aT, B, T, d, U, V, W, i, X, Y, aU, C, aV int32
	var Z, aa, g, D, ab, aW, r, ac, aX, aY, aZ, a0, a1, ad, a2, ae int32
	var a3, af, ag, a4, l, E, a5, j, a6, s, a7, a8, ah, ai, aj, a9 int32
	var F, ba, ak, al, h, G, am, bb, t, an, bc, bd, be, bf, bg, ao int32
	var bh, ap, bi, aq, ar, bj, n, H, bk, c, as, at, au, bl, I, bm int32
	var bn, av, aw, bo, bp, J, bq, ax, br, bs, bt, bu, ay, az, aA, bv int32
	var u, aB, bw, bx, aC, aD int32
	var by, bz, bA, bB int64
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(w)+4)))
	if K < 0 {
		goto r
	}
	L = K >> 5
s:
	if L <= v {
		goto t
	}
	m.StepsLeft = b - 1
	e = Fn17209(m, w, v)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&-2048 == 55296 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	aJ = Fn17212(m, aH, aI, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aJ
	switch e - 10 {
	case 0:
		goto v
	case 1, 2:
		goto w
	case 3:
		goto e
	default:
	}
	if base.B2i32(e == 133)|base.B2i32(e == 8232) != 0 {
		goto e
	}
w:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	f = e
b:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if f == 39 {
		goto x
	}
	s = f
y:
	if s == -1 {
		goto l
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if a7 != 0 {
		goto z
	}
	ah = l0 + 12
	if s != 35 {
		J = s
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(F)+4)))
	if ak < 0 {
		goto B
	}
	al = ak >> 5
C:
	if al <= aj {
		goto D
	}
	m.StepsLeft = b - 1
	h = Fn17209(m, F, aj)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h&-2048 == 55296 {
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	be = Fn17212(m, bc, bd, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = be
	switch h - 10 {
	case 0:
		goto F
	case 1, 2:
		goto G
	case 3:
		goto f
	default:
	}
	if base.B2i32(h == 133)|base.B2i32(h == 8232) != 0 {
		goto f
	}
G:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bf + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	c = h
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	as = 1
	at = c + as
	if as<<(uint(at)%32)&18433 != 0 {
		goto H
	}
	au = 0
I:
	if base.B2i32(c == 8232)|au != 0 {
		goto J
	}
	if c != 133 {
		goto A
	}
J:
	bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bl-1 <= ai {
		J = c
		goto m
	}
	I = ai
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17226(m, bm+20, I, 32)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto n
	}
	av = 1
	aw = I + av
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aw < bo-av {
		I = aw
		goto K
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = bp
m:
	if J != 92 {
		goto l
	}
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(bq)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+16))
	m.StepsLeft = b - 1
	bt = Fn17202(m, bs, ah)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bt
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ax != ay {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 0 < bv {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = 66049
	u = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if u == 0 {
		goto g
	}
	aB = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+40)) = uint16(aB)
	*(*uint16)(unsafe.Add(a, uint32(u)+8)) = uint16(aB)
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(u))) = bB
g:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bw + (ay - ax)
l:
	m.StepsLeft = b
	return
r:
	L = aF
	goto s
t:
	f = -1
	goto b
u:
	N = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 0 < aG {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 12
	o = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if o == 0 {
		goto M
	}
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+40)) = uint16(O)
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(O)
	by = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(o))) = by
	f = -1
	goto b
L:
	f = -1
	goto b
M:
	f = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	f = e
	goto b
e:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = P
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = aM + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aN == P {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 0 < aO {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 66056
	k = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if k == 0 {
		goto o
	}
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+40)) = uint16(y)
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
o:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aP)
	goto h
v:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aL == 13 {
		goto h
	}
	goto e
N:
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(bx)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aC != 0 {
		goto O
	}
	aD = 40
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(base.B2i32(aC == 0))
	m.StepsLeft = b
	return
x:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if z < 0 {
		goto Q
	}
	A = z >> 5
R:
	if uint32(A) <= uint32(q) {
		i = 65535
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if z&2 != 0 {
		goto S
	}
	B = aT
T:
	T = B + q<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if d&63488 != 55296 {
		i = d
		goto a
	}
	if d&1024 == 0 {
		goto U
	}
	if q <= 0 {
		i = d
		goto a
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(T-2))))
	if W&64512 != 55296 {
		i = d
		goto a
	}
	i = d + W<<10 - 56613888
a:
	X = i
V:
	if X != 39 {
		goto N
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(C)+8))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if Z < 0 {
		goto W
	}
	aa = Z >> 5
X:
	if aa <= Y {
		goto Y
	}
	m.StepsLeft = b - 1
	g = Fn17209(m, C, Y)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g&-2048 == 55296 {
		goto Z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	aZ = Fn17212(m, aX, aY, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aZ
	switch g - 10 {
	case 0:
		goto aa
	case 1, 2:
		goto ab
	case 3:
		goto i
	default:
	}
	if base.B2i32(g == 133)|base.B2i32(g == 8232) != 0 {
		goto i
	}
ab:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	j = g
d:
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	s = j
	goto y
Q:
	A = aS
	goto R
S:
	B = p + 6
	goto T
U:
	U = q + 1
	if U == A {
		i = d
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(B+U<<1))))
	if V&64512 != 56320 {
		i = d
		goto a
	}
	X = d<<10 + V - 56613888
	goto V
W:
	aa = aV
	goto X
Y:
	j = -1
	goto d
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 0 < aW {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 12
	r = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if r == 0 {
		goto ad
	}
	ac = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+40)) = uint16(ac)
	*(*uint16)(unsafe.Add(a, uint32(r)+8)) = uint16(ac)
	bz = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(r))) = bz
	j = -1
	goto d
ac:
	j = -1
	goto d
ad:
	j = -1
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	j = g
	goto d
i:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if a3 == ad {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 0 < a4 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 66056
	l = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if l == 0 {
		goto p
	}
	E = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+40)) = uint16(E)
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
p:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(a5)
	goto j
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a1 == 13 {
		goto j
	}
	goto i
z:
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(a8)
	m.StepsLeft = b
	return
B:
	al = ba
	goto C
D:
	c = -1
	goto c
E:
	am = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 0 < bb {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 12
	t = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if t == 0 {
		goto af
	}
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(t)+40)) = uint16(an)
	*(*uint16)(unsafe.Add(a, uint32(t)+8)) = uint16(an)
	bA = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(t))) = bA
	c = -1
	goto c
ae:
	c = -1
	goto c
af:
	c = -1
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	c = h
	goto c
f:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = bh + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ap
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bi == ao {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 0 < bj {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 66056
	n = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if n == 0 {
		goto q
	}
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+40)) = uint16(H)
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
q:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bk)
	goto k
F:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bg == 13 {
		goto k
	}
	goto f
H:
	au = base.B2i32(uint32(at) <= 14)
	goto I
n:
	m.StepsLeft = b
	return
O:
	aD = 41
	goto P
}
func Fn19992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, d, u, k, v, w, x, y, g, h, l, n, e, o, i, p int32
	var z, A, B, C, c int32
	var D, j, q, r, f, s int64
	t = m.G0
	d = t - 128
	m.G0 = d
	u = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < u {
		goto f
	}
	if 32 <= uint32(l2) {
		goto g
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if k != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 27
	c = 0
a:
	m.G0 = d + 128
	m.StepsLeft = a
	return c
f:
	c = 0
	goto a
g:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 1
	c = 0
	goto a
j:
	switch l2 {
	case 0:
		c = l2
		goto a
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
b:
	g = d
	h = l1
	l = l2
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int64)(unsafe.Add(b, uint32(h)))
	s = int64(uint64(f) >> 32)
	n = base.I32_wrap_i64(s)
	e = base.I32_wrap_i64(f)
	if base.B2i32(f&281470698455295 == 0) == 0 {
		goto n
	}
	o = int32(uint32(e)>>8)&255 | int32(uint32(e)>>16) | n
	if o == 1 {
		goto c
	}
	i = o
d:
	*(*int32)(unsafe.Add(b, uint32(g))) = i
	p = l - 1
	if p != 0 {
		g = g + 4
		h = h + 8
		l = p
		goto m
	}
	m.StepsLeft = a - 1
	z = Fn19991(m, l0, d, l2, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	c = z
	goto a
h:
	v = *(*int32)(unsafe.Add(b, uint32(k)+52))
	if base.B2i32(v == 0) == 0 {
		goto j
	}
	goto i
l:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+457)))
	if y != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	if j&72057594037862655 != 83886080 {
		goto b
	}
	q = int64(uint64(j) >> 32)
	if q == 0 {
		goto b
	}
	r = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if r&-4278190081 != 1280 {
		goto b
	}
	c = base.I32_wrap_i64(int64(uint64(r)>>16)) | (base.I32_wrap_i64(q) | base.I32_wrap_i64(j)<<8) | 196
	goto a
k:
	D = *(*int64)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	w = Fn19988(m, l0, D, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		c = w
		goto a
	}
e:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	B = Fn19990(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	c = B
	goto a
n:
	if f&1099511627775 == 83887360 {
		goto o
	}
	if e&255|base.B2i32(s != 0) != 0 {
		goto c
	}
	i = e | 194
	goto d
o:
	i = n | 193
	goto d
}
func Fn20133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, l, U, V, W, c, X, d, v, Y, w, Z, aa, n, ab, ac int32
	var ad, E, ae, af, F, G, ag, ah, ai, H, g, aj, o, p, ak, I int32
	var i, al, j, q, am, x, y, J, r, K, an, e, z, ao, s, ap int32
	var L, N, aq, ar, as, at, h, t, O, au, av, aw, ax, ay, az, aA int32
	var P, aB, u, f, aC, Q, k, aD, A, aE, B, aF, R, S, aG, aH int32
	var aI, C int32
	var T int64
	_, _, _ = ax, az, aH
	D = 0
	m.StepsLeft = b - 1
	l = Fn20135(m, l0, l5)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < V {
		goto l
	}
	W = m.G0
	c = W - 144
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < X {
		C = D
		goto d
	}
	if l1 == 0 {
		goto m
	}
	if l2 < -1 {
		goto c
	}
n:
	if l3 == 0 {
		goto o
	}
	if l4 < 0 {
		goto c
	}
p:
	if base.B2i32(l1 == 0)|base.B2i32(l1 != l3) != 0 {
		goto q
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	C = D
d:
	m.G0 = c + 144
	m.StepsLeft = b
	return C
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b
	return -1
q:
	d = c + 80
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23198628
	if l3 == v {
		goto r
	}
	w = 0
	if base.B2i32(0|base.B2i32(l4 < v) == w)&base.B2i32(w <= l4) == w {
		goto s
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l3
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
e:
	if l2 == 0 {
		goto b
	}
	if l == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	n = Fn17083(m, l, 55148480, 55148516, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	ac = *(*int32)(unsafe.Add(a, uint32(n)+4))
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = T
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(ad)
	E = c + 16
	m.StepsLeft = b - 1
	ae = Fn17718(m, E, l2, l5)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto t
	}
u:
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if H == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o = (aj - H) >> 1
	if o < -1 {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if p&16 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	I = p & 2
	if I != 0 {
		goto v
	}
	i = ak
w:
	if o == -1 {
		goto x
	}
	if o < i {
		goto y
	}
	J = i
z:
	r = J
A:
	if r <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	K = p | -32
C:
	an = K & 65519
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(an)
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	P = c + 8
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if u < 0 {
		goto D
	}
	f = u >> 5
E:
	aC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aC <= 0 {
		goto F
	}
	R = f
G:
	S = R
H:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	m.StepsLeft = b - 1
	aH = Fn17192(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	C = S
	goto d
m:
	if l2 == 0 {
		goto n
	}
	goto c
o:
	if l4 == 0 {
		goto p
	}
	goto c
r:
	Y = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(Y)
	goto e
s:
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	e = c + 16
	z = int32(uint32(l2) >> 31)
	ao = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23198628
	s = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if s == 0 {
		goto I
	}
	L = -1
	N = base.B2i32(l2 == L)
	if N&base.B2i32(z == 0)|base.B2i32(l2 < L) != 0 {
		goto g
	}
	if N|base.B2i32(z == 0) != 0 {
		goto J
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(s+l2<<1))))
	if aq != 0 {
		goto g
	}
	h = l2
	t = 8
h:
	if h <= 1023 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	O = t | -32
L:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h + base.B2i32(z != 0)
i:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, e, d, l5)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn17192(m, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
t:
	F = 0
	if F <= l2 {
		goto M
	}
	G = F
N:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32))(m, n, l1, G, E, l5)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto u
M:
	G = l1 + l2<<1
	goto N
v:
	i = 29
	goto w
x:
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if I != 0 {
		goto O
	}
	j = al
P:
	if i <= 0 {
		y = j
		goto j
	}
	q = j
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if am == 0 {
		y = q
		goto j
	}
	x = q + 2
	if uint32(x) < uint32(j+i<<1) {
		q = x
		goto Q
	}
	y = x
j:
	r = (y - j) >> 1
	goto A
O:
	j = g + 6
	goto P
y:
	J = o
	goto z
B:
	K = p&31 | r<<5
	goto C
I:
	ap = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ap)
	goto i
J:
	if l2 != -1 {
		h = l2
		t = 8
		goto h
	}
	m.StepsLeft = b - 1
	as = Fn17119(m, s)
	a = m.M
	b = m.StepsLeft
	at = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	h = as
	t = at
	goto h
g:
	ar = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto i
K:
	O = t&31 | h<<5
	goto L
D:
	f = aB
	goto E
F:
	Q = 0
	if u&1|base.B2i32(l4 < Q) == Q {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	S = f
	goto H
T:
	if base.B2i32(l4 < f)|base.B2i32(f <= 0) != 0 {
		B = k
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u&2 != 0 {
		goto U
	}
	A = aD
V:
	if A == k {
		B = k
		goto k
	}
	m.StepsLeft = b - 1
	Fn17129(m, k, A, f)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	B = aE
k:
	m.StepsLeft = b - 1
	aF = Fn17133(m, B, l4, f, l5)
	a = m.M
	b = m.StepsLeft
	R = aF
	goto G
R:
	k = *(*int32)(unsafe.Add(a, uint32(P)))
	if k|base.B2i32(l4 == 0) != 0 {
		goto T
	}
	goto S
U:
	A = c + 86
	goto V
}
func Fn20509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, f, l, g, h, n, o, p, q, r, s, t, u int32
	var v, d, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, e, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae int32
	_, _, _, _, _, _, _, _, _, _, _, _ = n, r, w, A, D, G, K, P, S, V, Z, ad
	i = m.G0
	c = i - 16
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l4)+4)))
	if j&1 != 0 {
		goto d
	}
e:
	f = 0
	l = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	g = int32(*(*int16)(unsafe.Add(b, uint32(l4)+4)))
	if g < f {
		goto f
	}
	h = g >> 5
g:
	m.StepsLeft = a - 1
	n = Fn17189(m, l4, f, h, 55445724, 0, 3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l0|l1|l2 == 0 {
		goto b
	}
	if l3 != 0 {
		goto h
	}
	q = 43
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(q)
i:
	m.StepsLeft = a - 1
	r = Fn17173(m, l4, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l0 <= 9 {
		goto j
	}
	u = base.I32_div_u_s(l0, int32(10))
	v = u + 48
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(v)
k:
	d = c + 14
	m.StepsLeft = a - 1
	w = Fn17173(m, l4, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = base.I32_rem_s(l0, int32(10))
	z = y + 48
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(z)
	m.StepsLeft = a - 1
	A = Fn17173(m, l4, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 58
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(C)
	m.StepsLeft = a - 1
	D = Fn17173(m, l4, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l1 <= 9 {
		goto l
	}
	I = base.I32_div_u_s(l1, int32(10))
	J = I + 48
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(J)
	m.StepsLeft = a - 1
	K = Fn17173(m, l4, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
m:
	N = base.I32_rem_s(l1, int32(10))
	O = N + 48
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(O)
	e = c + 14
	m.StepsLeft = a - 1
	P = Fn17173(m, l4, e, 0, 1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	R = 58
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(R)
	m.StepsLeft = a - 1
	S = Fn17173(m, l4, e, 0, 1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l2 <= 9 {
		goto n
	}
	X = base.I32_div_u_s(l2, int32(10))
	Y = X + 48
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(Y)
	m.StepsLeft = a - 1
	Z = Fn17173(m, l4, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	ab = base.I32_rem_s(l2, int32(10))
	ac = ab + 48
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(ac)
	m.StepsLeft = a - 1
	ad = Fn17173(m, l4, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return l4
d:
	k = 2
	*(*uint16)(unsafe.Add(b, uint32(l4)+4)) = uint16(k)
	goto e
f:
	h = l
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	p = 45
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(p)
	goto i
j:
	t = 48
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(t)
	goto k
l:
	F = 48
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(F)
	m.StepsLeft = a - 1
	G = Fn17173(m, l4, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto m
n:
	U = 48
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(U)
	m.StepsLeft = a - 1
	V = Fn17173(m, l4, e, 0, 1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn20850(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, g, O, P, Q, R, S, T, n, o, h, e, p, U, q, V int32
	var r, f, i, s, t, u, v, w, j, W, X, b, k, l, x, y int32
	var Y, z, c, A, Z, B int32
	var C, D, E float64
	var d, F, aa, G, ab, H, I, ac, J, ad, K, L int64
	N = m.G0
	g = N - 16
	m.G0 = g
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if O <= 0 {
		P = *(*int32)(unsafe.Add(a, uint32(l0)+624))
		if P <= l1 {
			Q = *(*int32)(unsafe.Add(a, uint32(l0)+280))
			R = *(*int32)(unsafe.Add(a, uint32(l0)+288))
			S = *(*int32)(unsafe.Add(a, uint32(l0)+292))
			T = *(*int32)(unsafe.Add(a, uint32(l0)+284))
			b = Q
			k = R
			l = T
			x = S
			y = 0
		} else {
			n = l1 - 1721424
			C = base.F64_add(base.F64_mul(base.F64_convert_i32_s(n), float64(4)), float64(1464))
			o = g + 12
			D = base.F64_convert_i32_s(int32(1461))
			E = base.F64_floor(base.F64_div(C, D))
			if o != 0 {
				*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(C), base.F64_mul(E, D)))
			} else {
			}
			h = base.I32_trunc_sat_f64_s(E)
			e = h - 1
			p = 4
			if 0 <= e {
				U = base.I32_div_s(e, p)
				r = U
			} else {
				q = 1
				V = base.I32_div_s(e+q, p)
				r = V - q
			}
			f = n - r + e*-365
			i = h & 3
			if i != 0 {
				s = 55461184
			} else {
				s = 55461152
			}
			if i != 0 {
				t = 2
			} else {
				t = 1
			}
			if i != 0 {
				u = 59
			} else {
				u = 60
			}
			if u <= f {
				v = t
			} else {
				v = 0
			}
			w = base.I32_div_s((f+v)*12+6, int32(367))
			j = 1
			W = int32(*(*int16)(unsafe.Add(a, uint32(s+w<<(uint(j)%32)))))
			X = *(*int32)(unsafe.Add(a, uint32(l0)+624))
			b = h
			k = f + j
			l = w
			x = f - W + j
			y = base.B2i32(l1 < X)
		}
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+640))
		if y|base.B2i32(b != Y) == 0 {
			d = base.I64_extend_i32_s(b) - 1
			F = 400
			if 0 <= d {
				aa = base.I64_div_s(d, F)
				H = aa
			} else {
				G = 1
				ab = base.I64_div_s(d+G, F)
				H = ab - G
			}
			I = 100
			if 0 <= d {
				ac = base.I64_div_s(d, I)
				K = ac
			} else {
				J = 1
				ad = base.I64_div_s(d+J, I)
				K = ad - J
			}
			z = k + base.I32_wrap_i64(H-K) + 2
		} else {
			z = k
		}
		c = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
		*(*uint8)(unsafe.Add(a, uint32(l0)+106)) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+220)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l
		*(*uint8)(unsafe.Add(a, uint32(l0)+127)) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
		L = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+148)) = L
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
		A = 257
		*(*uint16)(unsafe.Add(a, uint32(l0)+109)) = uint16(A)
		*(*int32)(unsafe.Add(a, uint32(l0)+204)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(c)
		*(*int64)(unsafe.Add(a, uint32(l0)+128)) = L
		*(*uint16)(unsafe.Add(a, uint32(l0)+104)) = uint16(A)
		Z = base.B2i32(0 < b)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
		if 0 < b {
			B = b
		} else {
			B = c - b
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	} else {
	}
	m.G0 = g + 16
	return
}
func Fn21272(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, d, b, A, B, C, D, j, E, F, G, k, l, H, I, n int32
	var J, o, K, p, L, N, O, h, q, r, P, s, i, Q, R, S int32
	var T, t, g, u, U, v, V, w, x, y, W, X, z, f, Y, Z int32
	var aa, ab, ac int32
	e = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	m.StepsLeft = c - 1
	Fn18195(m, e)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	D = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -8
	if C == 8 {
		goto e
	}
	j = 0
f:
	m.StepsLeft = c - 1
	E = Fn729(m, B, j, 9025820, d+-48)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	l = k - 32
	m.StepsLeft = c - 1
	Fn18195(m, l)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(k-24)))
	if I == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	p = Fn4707(m, o, d+-21)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if N == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(v) < uint32(p) {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if V != 0 {
		goto k
	}
	w = 0
l:
	x = v
	y = w
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.StepsLeft = c - 1
	Fn21273(m, l, W, x, y, 0, l1)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if Y != 0 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn4701(m, f+8)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 4
	ac = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ac
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	j = l0 + 16
	goto f
g:
	n = 0
	m.StepsLeft = c - 1
	Fn4523(m, n, 8542274, n)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	x = K
	y = 0
	goto m
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if q == 10 {
		goto o
	}
	s = h
	i = q
p:
	switch i {
	case 0:
		t = 8620802
		goto d
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 8:
		goto s
	}
	m.StepsLeft = c - 1
	T = Fn686(m, i)
	a = m.M
	c = m.StepsLeft
	g = T
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if O == 8 {
		goto t
	}
	u = 3
u:
	m.StepsLeft = c - 1
	Fn697(m, u, 8600374, b)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
o:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	i = P
	goto p
d:
	g = t
	goto c
r:
	t = 8667596
	goto d
q:
	g = 8681743
	goto c
s:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	g = S + 16
	goto c
t:
	u = 2
	goto u
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	w = d + -16
	goto l
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	m.StepsLeft = c - 1
	Fn797(m, f, Z)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21639(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, z, A, B, C, D, E, F, G, H, h, n, I, o, J, p int32
	var K, L, N, O, P, Q, j, q, k, r, e, R, S, T, U, V int32
	var W, X, l, s, t, f, i, g, u, Y, Z, aa, ab, v int32
	var d, w, ac, x, ad, ae, af, ag, ah, y int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	d = base.I64_extend_i32_s(l1)
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if w <= d {
		goto e
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	m.StepsLeft = c - 1
	B = m.T0[A].(func(*base.Module, int32, int64, int32) int32)(m, b, d, 1)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		i = -1
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = D
d:
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h + n
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(I+h<<(uint(n)%32)))))
	if o&63488 != 55296 {
		f = o
		goto b
	}
	m.StepsLeft = c - 1
	Fn19698(m, b, d)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if K <= p {
		goto g
	}
	j = p
h:
	q = 1
	k = j + q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(r+j<<(uint(q)%32)))))
	if e&64512 != 55296 {
		f = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if R <= k {
		goto i
	}
	l = k
	s = r
j:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s+l<<1))))
	if t&64512 != 56320 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l + 1
	f = e<<10 + t - 56613888
b:
	i = f
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = i
	if i != -1 {
		goto k
	}
	v = -1
l:
	m.StepsLeft = c
	return v
m:
	x = d - w
	ad = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	if x <= ad {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F = *(*int32)(unsafe.Add(a, uint32(E)+44))
	m.StepsLeft = c - 1
	G = m.T0[F].(func(*base.Module, int32, int64) int32)(m, b, d)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto d
e:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if d < ac {
		goto m
	}
	goto f
a:
	m.StepsLeft = c
	return 0
n:
	h = base.I32_wrap_i64(x)
	goto d
g:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	m.StepsLeft = c - 1
	O = m.T0[N].(func(*base.Module, int32, int64, int32) int32)(m, b, ae, 1)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		i = -1
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = Q
	goto h
i:
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	T = *(*int32)(unsafe.Add(a, uint32(S)+24))
	m.StepsLeft = c - 1
	U = m.T0[T].(func(*base.Module, int32, int64, int32) int32)(m, b, af, 1)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		f = e
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+48))
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = X
	s = W
	goto j
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	u = *(*int32)(unsafe.Add(a, uint32(g)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if u <= Y {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	m.StepsLeft = c - 1
	ah = m.T0[aa].(func(*base.Module, int32) int64)(m, g)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = ah
p:
	v = base.I32_wrap_i64(y)
	goto l
o:
	ag = *(*int64)(unsafe.Add(a, uint32(g)+32))
	y = ag + base.I64_extend_i32_u(u)
	goto p
}
func Fn21675(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, y, d, z, k, l, A, h, B, n, o, C, D, p, q, r int32
	var s, E, F, t, G, e, u, H, I, v, J, K, L, N, O, P int32
	var c, w, Q, R, i, S, j, x, T, U, V, f, W, X, Y, Z int32
	var aa, ab, ac int32
	_ = N
	g = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	m.StepsLeft = b - 1
	Fn18195(m, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(k) {
		goto e
	}
	if k == 0 {
		goto c
	}
	h = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 4 {
		goto f
	}
	o = 1
	m.StepsLeft = b - 1
	C = Fn715(m, h, d+12, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto g
	}
	p = 9
	q = h
	r = o
h:
	s = 0
	m.StepsLeft = b - 1
	Fn691(m, p, r, s, s, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	e = l0 + 16
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn18195(m, u-40)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(u-32)))
	if I == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	N = Fn737(m, l1, L)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = P - 8
	m.StepsLeft = b - 1
	w = Fn5016(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b - 1
	Fn115(m, w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = i
	if x&65280 != 0 {
		goto j
	}
k:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = 55484852
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(V)+68)) = f
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(W)+104)) = 13775
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(X)+96)) = f
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Y)+80)) = f
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(Z)+116)) = aa - 40
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ab)+112)) = K
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ac)+120)) = f
	goto b
d:
	if uint32(t) < 3 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn698(m, 1, 8834162, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = F
	goto d
e:
	l = 1
	m.StepsLeft = b - 1
	Fn690(m, 0, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = l
	q = g
	r = 0
	goto h
f:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	t = n
	goto d
i:
	v = 0
	m.StepsLeft = b - 1
	Fn4523(m, v, 8532916, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
j:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	goto k
}
func Fn21807(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, D, l, n, o, E, F, v, G, H, I, p, J, q, f, w int32
	var K, r, L, x, N, c, d, g, s, O, P, Q, t, y, h, R int32
	var S, T, i, z, U, A, V, j, k, W, X int32
	var B, u, C int64
	_ = W
	e = 0
	D = m.G0
	l = D - 288
	m.G0 = l
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+3128))
	if o == e {
		goto e
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn21798(m, o, H, n, l1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = o
f:
	J = *(*int32)(unsafe.Add(b, uint32(l1)))
	if J <= 0 {
		goto g
	}
h:
	m.G0 = l + 288
	m.StepsLeft = a
	return
e:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+3112))
	F = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	v = Fn21793(m, E, F, n, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+3128)) = v
		p = v
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+1052))
	f = l0 + 1056
	w = 0
	if base.B2i32(q == f)|base.B2i32(q == w) == w {
		goto i
	}
j:
	m.StepsLeft = a - 1
	r = Fn21790(m, l, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	B = Fn21796(m, r, x, x, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if B == 9223372036854775807 {
		goto k
	}
	c = f
	d = e
	g = 256
	s = e
	u = B
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 0 < O {
		j = c
		k = s
		goto c
	}
	m.StepsLeft = a - 1
	P = Fn18115(m, p)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = s + 1
	if g == t {
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(c+d))) = u
	T = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 0 < T {
		goto b
	}
	i = c
	z = g
n:
	if base.B2i32(i == c)|base.B2i32(c == f) == 0 {
		goto o
	}
d:
	A = 0
	m.StepsLeft = a - 1
	C = Fn21796(m, r, A, A, l1)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if C != 9223372036854775807 {
		c = i
		d = d + 8
		g = z
		s = t
		u = C
		goto l
	}
	j = i
	k = t
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+1052)) = j
	*(*int32)(unsafe.Add(b, uint32(l0)+1048)) = k
	*(*int64)(unsafe.Add(b, uint32(j+k<<3))) = 0
b:
	m.StepsLeft = a - 1
	W = Fn21792(m, r)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn17080(m, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
k:
	j = f
	k = e
	goto c
m:
	y = g + (n + 1) - P
	m.StepsLeft = a - 1
	h = Fn17078(m, y<<3)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if h == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 0 < S {
		goto b
	}
	if d != 0 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(b, uint32(h+d))) = u
	i = h
	z = y
	goto n
p:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 7
	goto b
q:
	base.MemoryCopy(m, h, c, d)
	goto r
o:
	m.StepsLeft = a - 1
	Fn17080(m, c)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn22116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, e, f, g, i, d, h, j, u, v, w int32
	var x, y, z, A, B, k, l, C, D, E, F, G, H, n, I, o int32
	var J, K int32
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	s = Fn21896(m, l2, c+12, c+8, l1)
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
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = K
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	g = f - 1
	i = e + 4
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if 256 <= uint32(d) {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = 0
	if base.B2i32(base.B2i32(d == 157)|base.B2i32(d == 144)|(base.B2i32(d&253 == 141)|base.B2i32(d == 129)) == l)&base.B2i32(4294967263 < uint32(d-160)) == l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = C
	m.StepsLeft = b - 1
	Fn22143(m, d, 14166, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	m.StepsLeft = b - 1
	G = Fn21896(m, l2, c+12, c+8, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		e = i
		f = g
		goto c
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + 1
	e = i
	f = g
	goto c
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = h | 128
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(I)
	o = n
	goto d
f:
	h = 0
	j = 56188112
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 32 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = w
	m.StepsLeft = b - 1
	Fn22143(m, d, 14166, l2)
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
	A = Fn21896(m, l2, c+12, c+8, g)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = i
		f = g
		goto c
	}
	goto b
j:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if d == u {
		goto h
	}
	h = h + 1
	j = j + 2
	goto i
g:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(d)
	o = k
	goto d
}
func Fn22446(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, p, q, c, r, k, s, f, t, u, v, w, x, g, y int32
	var h, z, A, l, i, B, j, C, D, n, d, E, F, G, H int32
	_ = w
	o = m.G0
	e = o - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if r == -1 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c-40)))
	if f&15 == 0 {
		goto f
	}
	if f&2 != 0 {
		goto g
	}
	if f&4 != 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-36)))
	if d != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	k = 0
	m.StepsLeft = b - 1
	Fn4523(m, k, 8777365, k)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	v = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	w = Fn545(m, v, 0, 8983857, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
c:
	m.StepsLeft = b - 1
	Fn4718(m, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
g:
	g = *(*int32)(unsafe.Add(a, uint32(c-72)))
	y = *(*int32)(unsafe.Add(a, uint32(c-68)))
	h = *(*int32)(unsafe.Add(a, uint32(c+-64)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if h&65280 != 0 {
		goto j
	}
	l = h
k:
	if l&255 == 6 {
		goto a
	}
	goto c
j:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	l = A
	goto k
h:
	i = *(*int32)(unsafe.Add(a, uint32(c-88)))
	B = *(*int32)(unsafe.Add(a, uint32(c-84)))
	j = *(*int32)(unsafe.Add(a, uint32(c-80)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if j&65280 != 0 {
		goto l
	}
	n = j
m:
	if n&255 != 6 {
		goto c
	}
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	n = D
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
}
func Fn22854(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, J, c, i, z, K, j, A, L, N, B, C, O, k, l, n int32
	var o, P, Q, e, d, D, R, S, T, U, g, V, W, p, X, q int32
	var Y, E, F, r, Z, aa, ab, G, s, ac, ad, t, H, u, v, w int32
	var h, I, x, y, ae, af int32
	f = 0
	J = m.G0
	c = J - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(i) {
		goto h
	}
	if i == 0 {
		e = f
		goto b
	}
	j = 1
	A = l0 + 48
	m.StepsLeft = b - 1
	L = Fn707(m, A, c+12, j, j)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto i
	}
	B = 2
	if i != B {
		goto j
	}
	C = l0 - -64
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O == 7 {
		goto k
	}
	k = 6
	l = C
	n = 9
	o = B
e:
	m.StepsLeft = b - 1
	Fn691(m, n, o, 0, k, l)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = d - 24
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if R == 0 {
		goto l
	}
	g = d - 80
	V = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	W = int32(*(*uint16)(unsafe.Add(a, _consts[115])))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(W)
	p = d - 48
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	q = d - 44
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		goto m
	}
	r = E
n:
	if e == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if Z == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if aa != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn698(m, 2, 8530953, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
k:
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	e = Q
	goto b
h:
	z = 0
	m.StepsLeft = b - 1
	Fn690(m, z, 2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		k = z
		l = f
		n = 1
		o = f
		goto e
	}
a:
	m.StepsLeft = b
	return
i:
	k = 0
	l = A
	n = j
	o = 1
	goto e
j:
	e = 0
	goto b
l:
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8754682, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
m:
	F = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	r = F
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	G = d - 88
	s = 0
	m.StepsLeft = b - 1
	ac = Fn22850(m, G, l1, 8, s, s, s)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	goto c
o:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	H = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if base.B2i32(t == 0)|base.B2i32(t != H) != 0 {
		x = t
		y = H
		goto f
	}
	u = g + 1
	v = 8971403
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if h == 0 {
		x = h
		y = w
		goto f
	}
	I = 1
	if h == w {
		u = u + I
		v = v + I
		goto q
	}
	x = h
	y = w
f:
	if x-y != 0 {
		goto r
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto p
r:
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn22900(m, ae, G)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn22981(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, p, b, j, k, q, r, s, t, u, v, w, x, l, y, z int32
	var A, B, n, C, D, E, F, G, d, H, e, f, I, J, K, h int32
	var o, g, L, N, O, P int32
	var Q int64
	i = 0
	p = m.G0
	b = p - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8597790
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j-8)))
	q = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if q == i {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+60))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+56))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 108
	m.StepsLeft = c - 1
	w = Fn728(m, v, 8618751, b+32)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = int64(*(*int32)(unsafe.Add(a, uint32(b)+84)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	n = B & 2
	m.StepsLeft = c - 1
	C = Fn12409(m, l, y, z, A, Q, int32(uint32(n)>>1), b+76)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	d = Fn5006(m)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	if f == e {
		h = e
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if J == 0 {
		h = e
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	h = K
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	if n != 0 {
		goto f
	}
	o = 8808670
g:
	m.StepsLeft = c - 1
	g = Fn3170(m, 56319836, d, 0, o)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(j)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	m.StepsLeft = c - 1
	Fn4523(m, 0, 8754682, b)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	E = Fn12299(m, l)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	m.StepsLeft = c - 1
	Fn4517(m, 2, 8525697, b+16)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	o = 8810697
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g)+64)))
	P = O | 16
	*(*uint16)(unsafe.Add(a, uint32(g)+64)) = uint16(P)
	goto b
}
func Fn23092(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, s, c, t, u, v, i, w, x, e, y, j, z, A, f, B int32
	var C, k, D, E, F, l, G, H, d, I, J, n, K, L, N, g int32
	var o, O, p, P, Q, q, R, S, T, r, U, V int32
	_, _, _, _, _, _ = z, D, G, K, R, U
	h = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	m.StepsLeft = b - 1
	u = Fn728(m, t, 9025871, c)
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
	e = *(*int32)(unsafe.Add(a, uint32(i-x)))
	if e == 0 {
		goto d
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e)+236)))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if f&128|base.B2i32(B != 1) == 0 {
		goto e
	}
	if f&32 != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		g = d
		goto c
	}
	if d != 8192 {
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if N == 0 {
		goto h
	}
	g = 2097152
c:
	if f&64 != 0 {
		goto i
	}
	o = 1
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	p = Fn23075(m, e, o, O, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if p == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	y = *(*int32)(unsafe.Add(a, _consts[113]))
	j = 0
	m.StepsLeft = b - 1
	z = Fn545(m, y, j, 8461540, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	C = *(*int32)(unsafe.Add(a, _consts[119]))
	k = 0
	m.StepsLeft = b - 1
	D = Fn545(m, C, k, 8399823, k)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	F = *(*int32)(unsafe.Add(a, _consts[119]))
	l = 0
	m.StepsLeft = b - 1
	G = Fn545(m, F, l, 8592567, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
l:
	T = *(*int32)(unsafe.Add(a, _consts[113]))
	r = 0
	m.StepsLeft = b - 1
	U = Fn545(m, T, r, 8955027, r)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
h:
	Q = *(*int32)(unsafe.Add(a, _consts[113]))
	q = 0
	m.StepsLeft = b - 1
	R = Fn545(m, Q, q, 8633739, q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
g:
	if d != 4096 {
		goto l
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if I != 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, _consts[113]))
	n = 0
	m.StepsLeft = b - 1
	K = Fn545(m, J, n, 8633597, n)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
m:
	g = 1048576
	goto c
i:
	o = 2
	goto j
}
func Fn23100(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, f, u, v, d, e, w, g, x, y, z, A, B int32
	var h, C, D, E, F, G, i, H, I, j, k, J, K, l, L, N int32
	var O, P, n, Q, R, o, S, T, U, V, p, W, X, Y, Z, aa int32
	var q, ab, ac, ad, ae, af int32
	_, _, _, _, _, _, _ = x, C, H, O, T, Z, ac
	r = m.G0
	c = r - 48
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = f - v
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if z != 1 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+236)))
	if A&128 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[113]))
	h = 0
	m.StepsLeft = b - 1
	C = Fn545(m, B, h, 8592633, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, _consts[113]))
	g = 0
	m.StepsLeft = b - 1
	x = Fn545(m, w, g, 8461540, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	E = Fn23095(m, e+36)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j)+236)))
	if k&64 != 0 {
		goto i
	}
	if k&256 == 0 {
		n = j
		goto d
	}
	m.StepsLeft = b - 1
	J = Fn23004(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if J != -1 {
		n = l
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	N = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	O = Fn545(m, N, 0, 8673753, c+32)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
h:
	G = *(*int32)(unsafe.Add(a, _consts[113]))
	i = 0
	m.StepsLeft = b - 1
	H = Fn545(m, G, i, 8770654, i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	m.StepsLeft = b - 1
	Q = Fn23096(m, n+36, 0, c+44)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(p)+236)))
	X = W | 2
	*(*uint16)(unsafe.Add(a, uint32(p)+236)) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Z = Fn23171(m, Y, c+44)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if q != 0 {
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	S = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	T = Fn545(m, S, 0, 8527702, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4984(m, o)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	ab = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	ac = Fn545(m, ab, 0, 8527702, c+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4984(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn23105(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, D, c, E, n, F, G, H, I, J, o, K, L, p, e, N int32
	var q, O, P, Q, R, S, r, T, U, d, V, g, h, s, t, u int32
	var i, v, w, W, X, Y, Z, j, k, x, y, z, l, A, B, aa int32
	var ab, ac, ad, ae, af, ag, C, ah, ai, aj, ak, al int32
	_, _, _, _, _ = O, T, Y, ac, ah
	f = 0
	D = m.G0
	c = D - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 76
	m.StepsLeft = b - 1
	F = Fn723(m, E, 8558580, c+48)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(o)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = o - L
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if Q != 1 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+236)))
	if R&128 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[113]))
	r = 0
	m.StepsLeft = b - 1
	T = Fn545(m, S, r, 8399285, r)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	m.StepsLeft = b - 1
	I = Fn728(m, H, 8846034, c+32)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto b
	}
	goto f
g:
	N = *(*int32)(unsafe.Add(a, _consts[113]))
	q = 0
	m.StepsLeft = b - 1
	O = Fn545(m, N, q, 8461540, q)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+72))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch V - 14 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
d:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	af = Fn22997(m, d+16, ae)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	Fn23106(m, p, d, aj, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
i:
	j = d + 16
	k = 8420586
	x = 15
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if y == z {
		goto l
	}
	B = y - z
m:
	if B != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	ac = Fn545(m, ab, 0, 8513182, c+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
h:
	g = d + 16
	h = 8563100
	s = 14
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t == u {
		goto o
	}
	w = t - u
p:
	if w != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	X = *(*int32)(unsafe.Add(a, _consts[113]))
	m.StepsLeft = b - 1
	Y = Fn545(m, X, 0, 8807647, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
o:
	i = 1
	v = s - i
	if v != 0 {
		g = g + i
		h = h + i
		s = v
		goto n
	}
	w = 0
	goto p
l:
	l = 1
	A = x - l
	if A != 0 {
		j = j + l
		k = k + l
		x = A
		goto k
	}
	B = 0
	goto m
j:
	ag = *(*int32)(unsafe.Add(a, _consts[113]))
	C = 0
	m.StepsLeft = b - 1
	ah = Fn545(m, ag, C, 8395206, C)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23235(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, j, d, l, v, w, n, x, y, z, o, A, B int32
	var C, e, h, p, D, E, F, G, H, I, f, g, J, K, k, L int32
	var q, i, N, O, r, P, Q, R int32
	_, _ = H, Q
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if d == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = y + int32(uint32(z)>>14)&1
	if o == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	B = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	e = 0
	h = A
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == o {
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn23236(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j-24))))
	F = *(*int32)(unsafe.Add(a, uint32(d)+24))
	G = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	H = Fn737(m, c, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	g = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(base.B2i32(uint32(e) < uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f-8))) = 4
	*(*int32)(unsafe.Add(a, uint32(f-16))) = g
	K = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(f-12))) = K
	if E != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = i
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if N&64 != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	r = 262
j:
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = r
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Q = Fn4605(m, P, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = e + 1
	h = h + 20
	goto f
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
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
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	if l != 0 {
		goto k
	}
l:
	n = 0
	m.StepsLeft = b - 1
	Fn4523(m, n, 8462118, n)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(l)+16))
	w = *(*int32)(unsafe.Add(a, _consts[123]))
	if v == w {
		goto b
	}
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10715036
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(j-32)))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	*(*int32)(unsafe.Add(a, uint32(f-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(f-32))) = k
	goto h
i:
	r = 6
	goto j
}
func Fn23340(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, c, n, y, z, o, A, B, C, D, h, E, F, p int32
	var G, H, I, J, K, d, i, L, N, e, j, O, k, P, Q, q int32
	var R, l, S, T, f, U, r, s, V, g, W, t, X, Y, Z, aa int32
	var u int32
	_ = Z
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(x-16)))
	if c == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	B = Fn733(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if D == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if h&1 != 0 {
		goto g
	}
	p = h
h:
	if p == 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	H = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	J = *(*int32)(unsafe.Add(a, uint32(c)+108))
	K = *(*int32)(unsafe.Add(a, uint32(c)+104))
	d = K
	i = J * 24
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if L == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+20)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j&4 != 0 {
		goto l
	}
	if j&16 == 0 {
		goto b
	}
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if k&1 != 0 {
		goto n
	}
	q = k
o:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	l = q + R<<4
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if S == 12 {
		goto p
	}
	f = l
q:
	U = *(*int32)(unsafe.Add(a, uint32(e)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if r != 0 {
		goto r
	}
	s = U & 33554431
s:
	if s != 0 {
		goto b
	}
	if r == 10 {
		goto t
	}
	g = f
u:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if W != 0 {
		goto v
	}
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Z = Fn4590(m, Y, N, g)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	u = 24
	d = d + u
	i = i - u
	goto k
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	if n != 0 {
		goto x
	}
y:
	o = 0
	m.StepsLeft = b - 1
	Fn4523(m, o, 8462118, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
x:
	y = *(*int32)(unsafe.Add(a, uint32(n)+16))
	z = *(*int32)(unsafe.Add(a, _consts[123]))
	if y == z {
		goto c
	}
	goto y
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10715036
	m.StepsLeft = b
	return
g:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(E+h)))
	p = F
	goto h
i:
	m.StepsLeft = b - 1
	Fn4483(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
l:
	if j&16 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if O == c {
		goto m
	}
	goto b
n:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+k)))
	q = Q
	goto o
p:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	f = T
	goto q
r:
	s = 0
	goto s
t:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	g = V + 8
	goto u
v:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = X + 1
	goto w
}
func Fn23370(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, d, K, L, N, O, f, u, P, Q, v, R, S, w, T, x int32
	var y, U, V, e, W, X, g, k, Y, l, Z, aa, ab, ac, ad, z int32
	var c, A, ae, af, n, o, ag, B, p, C, h, i, ah, D, ai, aj int32
	var E, q, F, r, s, ak, t, j, al, G, H, I, am, an int32
	_ = ae
	J = m.G0
	d = J - 16
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	L = Fn728(m, K, 8851118, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == -1 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(O-16)))
	if f == 0 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if S&1 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if w == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(T+w)))
	if x != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	U = Fn730(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	e = U
d:
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = X
	k = W * 24
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A == 0 {
		goto n
	}
	n = A
o:
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, uint32(o+(ag|n)<<2)))
	if B == -1 {
		goto e
	}
	p = B + o
	C = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if C == c {
		r = p
		goto f
	}
	h = p
	i = C
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(ah != n) != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D != ai {
		goto g
	}
	m.StepsLeft = b - 1
	aj = Fn24540(m, i+16, c+16, D)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		r = h
		goto f
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E == -1 {
		goto e
	}
	q = E + o
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F != c {
		h = q
		i = F
		goto p
	}
	r = q
f:
	s = r
q:
	if s == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	al = *(*int32)(unsafe.Add(a, uint32(t)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if G&65280 == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if H&15 != 8 {
		goto s
	}
	I = 0
t:
	if I == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4704(m, l1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
i:
	u = *(*int32)(unsafe.Add(a, _consts[15]))
	if u != 0 {
		goto v
	}
w:
	v = 0
	m.StepsLeft = b - 1
	Fn4523(m, v, 8462118, v)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
v:
	P = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Q = *(*int32)(unsafe.Add(a, _consts[123]))
	if P == Q {
		goto a
	}
	goto w
c:
	e = f + 132
	goto d
j:
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y != 0 {
		e = y
		goto d
	}
	goto k
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if Y == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if Z != 11 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+24))
	m.StepsLeft = b - 1
	ac = Fn732(m, l, aa, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		goto a
	}
h:
	z = 24
	g = g + z
	k = k - z
	goto l
n:
	m.StepsLeft = b - 1
	ae = Fn4538(m, c)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = af
	goto o
e:
	s = 0
	goto q
r:
	m.StepsLeft = b - 1
	Fn4517(m, 8192, 8469861, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
s:
	I = H & 128
	goto t
u:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
	goto a
}
func Fn23506(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, J, e, q, K, r, L, s, k, N, O, t, u, P, v, w int32
	var x, y, Q, d, R, S, z, f, c, T, A, B, g, l, C, D int32
	var U, n, E, o, h, F, V, W, X, i, G, H, Y, Z, aa, I int32
	var ab, ac, ad, ae, j, af, ag, ah int32
	_ = ad
	p = 0
	J = m.G0
	e = J - 16
	m.G0 = e
	q = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != q {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto f
	}
	t = 1
	m.StepsLeft = b - 1
	u = Fn708(m, k, t)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u != 0 {
		d = u
		goto c
	}
	v = 9
	w = k
	x = t
	y = 4
g:
	m.StepsLeft = b - 1
	Fn691(m, v, x, 0, y, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	z = base.B2i32(S == 92)
	f = R - z
	m.StepsLeft = b - 1
	c = Fn5032(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	B = d + 16
	g = B + z
	l = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto i
	}
	C = l - 1
	D = C + g
	U = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if U != 92 {
		l = C
		goto h
	}
	n = D
j:
	if n != 0 {
		goto k
	}
	i = A
l:
	G = f - i
	if G != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	H = Fn428(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	if H == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(s-16))) = H
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4700(m, j+32)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = d
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ag&64 != 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 262
	goto b
e:
	r = 1
	m.StepsLeft = b - 1
	Fn690(m, r, r)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		v = q
		w = p
		x = p
		y = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	d = O
	goto c
i:
	n = 0
	goto j
k:
	E = c + 16
	o = n - B
	h = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = g + h
	if !(uint32(F) < uint32(g+o)) {
		X = 0
		*(*uint8)(unsafe.Add(a, uint32(E+o))) = uint8(X)
		i = o
		goto l
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(E+h))) = uint8(W)
	h = h + 1
	goto q
m:
	base.MemoryCopy(m, c+i+16, i+g, G)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	ac = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	ad = Fn545(m, ac, 0, 8425989, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 6
	goto b
}
func Fn23705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, f, v, k, w, J, l, n, x, K, L, d, N, O, P int32
	var Q, R, S, T, U, o, p, e, V, q, W, h, y, X, z, Y int32
	var A, Z, i, r, s, t, B, aa, C, g, ab, ac, D, E, ad, ae int32
	var F, af, G, ag, ah, ai, u, H, aj, ak, al, am, an, j int32
	I = m.G0
	c = I - 48
	m.G0 = c
	if l3 != 0 {
		goto k
	}
l:
	f = l0 - 72
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v != 0 {
		goto m
	}
n:
	w = 0
	m.StepsLeft = b - 1
	Fn4523(m, w, 8754710, w)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 57623520
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return j
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto l
o:
	l = l0 - 44
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	switch n {
	case 0:
		goto p
	default:
	case 3:
		o = k
		goto d
	}
q:
	m.StepsLeft = b - 1
	x = Fn23653(m, f, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 1 {
		o = x
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	d = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N != 1 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+20))
	P = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	Q = Fn23654(m, d, O, P)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	S = Fn5079(m, R, L+16)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto g
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d = T
	goto r
m:
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	if k != 0 {
		goto o
	}
	goto n
a:
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ac&64 != 0 {
		goto s
	}
	D = 262
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	E = 0
	m.StepsLeft = b - 1
	ad = Fn23718(m, l0, c+8, E, E, c+44)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = 57623520
	if ad == F {
		j = F
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+44))
	G = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	m.StepsLeft = b - 1
	Fn23661(m, f, af, c+24, G, G, ag, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = l0 - 24
	H = l0 - 16
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aj != 0 {
		goto u
	}
j:
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l0-20))) = an
	j = u
	goto c
d:
	p = l1 + 16
	e = o
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if V != 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	W = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	h = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if q == 0 {
		goto w
	}
	if h == 0 {
		goto x
	}
y:
	if W != 0 {
		goto z
	}
	z = 8
A:
	Y = *(*int32)(unsafe.Add(a, uint32(h+z)))
	if q != 0 {
		goto B
	}
	A = 0
C:
	m.StepsLeft = b - 1
	Z = Fn5079(m, Y, A)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		i = 1
		goto f
	}
x:
	i = 0
f:
	if i == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if r == p {
		goto D
	}
	if r == 0 {
		goto E
	}
	if p == 0 {
		goto F
	}
	s = r
	t = p
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if B != aa {
		goto H
	}
	C = 1
	if B != 0 {
		s = s + C
		t = t + C
		goto G
	}
	g = 1
b:
	if g == 0 {
		goto e
	}
	j = 0
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	goto q
I:
	if d == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = U
	goto d
g:
	goto I
e:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+24))
	e = ab
	goto v
w:
	y = 1
	if h == 0 {
		i = y
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if X != 0 {
		goto y
	}
	i = y
	goto f
z:
	z = 12
	goto A
B:
	A = q + 16
	goto C
D:
	g = 1
	goto b
E:
	g = 0
	goto b
F:
	g = 0
	goto b
H:
	g = 0
	goto b
s:
	D = 6
	goto t
u:
	m.StepsLeft = b - 1
	Fn4700(m, u)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn23879(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, n, I, J, g, K, h, L, o, N, O, i, P, j, Q int32
	var p, R, q, S, r, s, T, U, V, t, W, X, Y, u, v, w int32
	var x, y, z, k, A, B, Z, aa, ab, ac, C, D, f, ad, E, ae int32
	var af, ag, F, ah, ai, G, aj, l, ak, al, am, an, H, ao, ap, c int32
	var aq, ar int32
	e = 0
	d = -1
	if l0 == e {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	g = J
i:
	if g == 0 {
		goto d
	}
	if g == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = K
k:
	if h == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch L - 1 {
	case 0:
		r = e
		goto f
	case 1:
		goto l
	case 2:
		goto m
	default:
		c = d
	}
b:
	m.StepsLeft = b
	return c
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn5368(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return -1
h:
	g = 0
	goto i
j:
	h = 0
	goto k
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak != 0 {
		goto n
	}
	H = l
o:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5372(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = H
	goto b
m:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		f = e
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Y == 0 {
		f = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = v
	x = -1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = x + 1
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if z != v {
		w = z
		x = y
		goto q
	}
	k = y
r:
	if k <= 0 {
		goto s
	}
	if k == 1 {
		f = e
		goto c
	}
	A = k - 1
	B = A
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	ab = Fn5341(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == -1 {
		D = -1
		goto u
	}
	C = B - 1
	if C != 0 {
		B = C
		goto t
	}
	D = A
u:
	f = D
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	E = Fn5341(m, ad, 8974049)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if E < 0 {
		c = d
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	F = Fn5341(m, af, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if F < 0 {
		c = d
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	G = Fn5341(m, ai, 8925144)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if G < 0 {
		c = d
		goto b
	}
	l = E + f + F + G
	goto g
f:
	m.StepsLeft = b - 1
	s = Fn23883(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if s < 0 {
		c = d
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U != 0 {
		goto v
	}
w:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	t = Fn5341(m, V, 8924939)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if t < 0 {
		c = d
		goto b
	}
	l = s + r + t
	goto g
l:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	i = O
y:
	if i == 0 {
		goto e
	}
	if i == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = P
A:
	if j == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if Q != 2 {
		goto e
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	q = Fn5310(m, R, p, l0+28)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 0 <= q {
		r = q
		goto f
	}
e:
	goto d
x:
	i = 0
	goto y
z:
	j = 0
	goto A
a:
	m.StepsLeft = b
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	goto w
p:
	k = -1
	goto r
s:
	f = -1
	goto c
n:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	am = Fn5341(m, al, 9076877)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	H = am + l
	goto o
}
func Fn24105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, w, V, x, y, c, j, k, l, z, n, A, B, o, p, q int32
	var h, C, r, s, D, t, d, u, E, F, G, H, f, e, W, I int32
	var J, K, v, L, g, N, O, X, P, Q, R int32
	var Y, S, Z, aa, ab, ac, ad, T, U, ae, af, ag int64
	i = 0
	if l1 != 0 {
		goto h
	}
	w = i
i:
	if w == 0 {
		goto j
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if Y == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn24103(m, l1, l0+20)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
	aa = base.I64_rem_u_s(S, Z)
	x = V + base.I32_wrap_i64(aa)<<2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto a
	}
	j = y
	l = i
	c = j
	k = l
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if ab != S {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(n == 0)|base.B2i32(n != A) != 0 {
		r = n
		s = A
		goto c
	}
	B = 1
	o = l1 + B
	p = z + B
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if h == 0 {
		r = h
		s = q
		goto c
	}
	C = 1
	if h == q {
		o = o + C
		p = p + C
		goto l
	}
	r = h
	s = q
c:
	if r-s != 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if ac == -1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -1
d:
	m.StepsLeft = b
	return 1
h:
	w = l0
	goto i
j:
	if l2 != 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 18
	goto o
e:
	m.StepsLeft = b
	return 0
a:
	if l2 != 0 {
		goto p
	}
q:
	goto e
b:
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if R != 0 {
		j = R
		l = c
		c = j
		k = l
		goto k
	}
	goto a
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D
s:
	m.StepsLeft = b - 1
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	T = ad - 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(uint32(t) < 257)|base.B2i32(base.F64_lt(base.F64_convert_i64_u(T), base.F64_mul(base.F64_convert_i32_u(t), float64(0.01))) == 0) != 0 {
		goto d
	}
	d = int32(uint32(t) >> 1)
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != u {
		goto t
	}
u:
	Q = 1
v:
	if Q != 0 {
		goto d
	}
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = D
	goto s
t:
	E = 4
	F = 0
	if d == F {
		f = F
		goto f
	}
	U = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(E)
	G = base.I32_wrap_i64(U)
	if uint32(d|E) < 65536 {
		f = G
		goto f
	}
	if base.I32_wrap_i64(int64(uint64(U)>>32)) != 0 {
		goto w
	}
	H = G
x:
	f = H
f:
	m.StepsLeft = b - 1
	e = Fn24565(m, f)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto g
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	I = 0
	if base.B2i32(W&3 == I)|base.B2i32(f == I) != 0 {
		goto g
	}
	base.MemoryFill(m, e, int32(0), f)
g:
	if e == 0 {
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = 0
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(u == K)|base.B2i32(ae == 0) == K {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn24566(m, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	goto u
w:
	H = -1
	goto x
y:
	if l2 != 0 {
		goto B
	}
C:
	Q = 0
	goto v
B:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 14
	goto C
z:
	v = i
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(J+v<<2)))
	if L != 0 {
		goto E
	}
F:
	P = v + 1
	if P != u {
		v = P
		goto D
	}
	goto A
E:
	g = L
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+24))
	af = *(*int64)(unsafe.Add(a, uint32(g)+32))
	ag = base.I64_rem_u_s(af, base.I64_extend_i32_u(d))
	O = e + base.I32_wrap_i64(ag)<<2
	X = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(O))) = g
	if N != 0 {
		g = N
		goto G
	}
	goto F
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9
	goto q
}
func Fn24395(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, d, C, p, g, D, q, E, F, r, h, G, H, I, e, J int32
	var s, t, i, u, v, j, f, K, w, x, c, L, y, l, N, n int32
	var k, O, z, o int32
	var A int64
	B = m.G0
	d = B - 16
	m.G0 = d
	C = int32(*(*uint8)(unsafe.Add(b, _consts[124])))
	p = C & 1
	if p|p != 0 {
		goto b
	}
	g = 3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	D = m.Wasi_snapshot_preview1.Fd_prestat_get(m, g, d+8)
	b = m.M
	a = m.StepsLeft
	q = D & 65535
	if q != 0 {
		goto h
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if F == 0 {
		goto i
	}
j:
	g = g + 1
	goto g
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn24346(m, 70)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = a - 1
	Fn24346(m, 71)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto k
h:
	if q != 8 {
		goto d
	}
	E = 1
	*(*uint8)(unsafe.Add(b, _consts[124])) = uint8(E)
	goto b
i:
	r = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	h = Fn24565(m, r+1)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	G = m.Wasi_snapshot_preview1.Fd_prestat_dir_name(m, g, h, r)
	b = m.M
	a = m.StepsLeft
	if G&65535 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+12))
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(h+H))) = uint8(I)
	e = *(*int32)(unsafe.Add(b, _consts[125]))
	J = *(*int32)(unsafe.Add(b, _consts[126]))
	if e == J {
		goto l
	}
m:
	c = h
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch L - 46 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
p:
	l = 0
	m.StepsLeft = a - 1
	N = Fn24553(m, c)
	b = m.M
	a = m.StepsLeft
	n = N + 1
	m.StepsLeft = a - 1
	k = Fn24565(m, n)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(k == l)|base.B2i32(n == l) == l {
		goto q
	}
r:
	if k == 0 {
		o = -1
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[125])) = e + 1
	O = *(*int32)(unsafe.Add(b, _consts[127]))
	z = O + e<<3
	*(*int32)(unsafe.Add(b, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(z))) = k
	o = 0
e:
	m.StepsLeft = a - 1
	Fn24566(m, h)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		goto c
	}
	goto j
l:
	s = *(*int32)(unsafe.Add(b, _consts[127]))
	t = 8
	if e != 0 {
		goto s
	}
	i = 4
t:
	A = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(i)
	u = base.I32_wrap_i64(A)
	if uint32(t|i) < 65536 {
		j = u
		goto u
	}
	if base.I32_wrap_i64(int64(uint64(A)>>32)) != 0 {
		goto v
	}
	v = u
w:
	j = v
u:
	m.StepsLeft = a - 1
	f = Fn24565(m, j)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(f-4))))
	w = 0
	if base.B2i32(K&3 == w)|base.B2i32(j == w) != 0 {
		goto f
	}
	base.MemoryFill(m, f, int32(0), j)
f:
	if f == 0 {
		o = -1
		goto e
	}
	x = e << 3
	if x != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(b, _consts[126])) = i
	*(*int32)(unsafe.Add(b, _consts[127])) = f
	m.StepsLeft = a - 1
	Fn24566(m, s)
	b = m.M
	a = m.StepsLeft
	goto m
s:
	i = e << 1
	goto t
v:
	v = -1
	goto w
x:
	base.MemoryCopy(m, f, s, x)
	goto y
n:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if y == 0 {
		c = c + 1
		goto a
	}
	if y != 47 {
		goto p
	}
	c = c + 2
	goto a
o:
	c = c + 1
	goto a
q:
	base.MemoryCopy(m, k, c, n)
	goto r
}
func Fn24627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, i, u, c, v, g, e, j, w, k, x, l, y, f, n int32
	var o, p, z, q, A, B, C, D, r, E, F, G, H, h, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, d, W, X int32
	_ = W
	if l3 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn8893(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	g = m.G0
	e = g + -64
	m.G0 = e
	if l2 != 0 {
		goto g
	}
	j = 0
h:
	if j == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(b, uint32(l2)+148))
	o = *(*int32)(unsafe.Add(b, uint32(l2)+152))
	p = *(*int32)(unsafe.Add(b, uint32(l2)+144))
	if p == 0 {
		goto j
	}
	if l4&1 != 0 {
		goto k
	}
	if l4&2 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = Q
	m.StepsLeft = a - 1
	R = Fn6356(m, c, 9067399, g+-48)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 0 < R {
		goto c
	}
	d = 0
b:
	m.G0 = e - -64
	m.StepsLeft = a - 1
	W = Fn6329(m, c)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a
	return d
e:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, l5)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524550, i, i)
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
f:
	m.StepsLeft = a
	return 0
g:
	j = c
	goto h
i:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, k, 8422496)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 786690, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = k
	goto b
j:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, q, 8422496)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(e))) = B
	m.StepsLeft = a - 1
	Fn11755(m, 57, 128, 8711760, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = q
	goto b
c:
	T = *(*int32)(unsafe.Add(b, uint32(f)+52))
	m.StepsLeft = a - 1
	U = Fn7223(m, c, 8926769, p, T)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = base.B2i32(U != 0)
	goto b
k:
	if n == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(e)+48)) = H
	h = 0
	m.StepsLeft = a - 1
	I = Fn6356(m, c, 9067379, g+-16)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= 0 {
		d = h
		goto b
	}
	if o != 0 {
		goto m
	}
d:
	N = *(*int32)(unsafe.Add(b, uint32(f)+48))
	m.StepsLeft = a - 1
	O = Fn7223(m, c, 8925955, n, N)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		d = h
		goto b
	}
	goto c
l:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, r, 8422496)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(e)+32)) = F
	m.StepsLeft = a - 1
	Fn11755(m, 57, 128, 8711760, g+-32)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = r
	goto b
m:
	m.StepsLeft = a - 1
	K = Fn7223(m, c, 8926715, o, 32)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		d = h
		goto b
	}
	goto d
	goto d
}
