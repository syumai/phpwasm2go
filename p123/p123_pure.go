package p123

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p117"
	"math"
	"unsafe"
)

func Fn101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, g, d, h, x, V, y, W, z, A, i, B, X, C, j int32
	var Y, k, l, D, Z, n, aa, E, F, G, ab, o, H, ac, ad, p int32
	var e, q, I, ae, J, af, K, L, r, N, ag, O, s, ah, t, u int32
	var P, ai, v, aj, Q, R, S, ak, w, T, al, am, an, ao, f int32
	U = m.G0
	c = U - 48
	m.G0 = c
	if l0 == 0 {
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ad != 9 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	an = Fn100(m, am, l1, l2)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	f = an
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
m:
	g = 0
	if l1 == g {
		f = g
		goto a
	}
	d = c + 44
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if V != 1 {
		goto p
	}
	A = x
q:
	i = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if d != 0 {
		goto r
	}
s:
	if i == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = X + 16
e:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l == k {
		o = k
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if Z == 1 {
		G = D
		goto g
	}
	m.StepsLeft = b - 1
	n = Fn3240(m, l)
	a = m.M
	b = m.StepsLeft
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch aa - 1 {
	case 0:
		G = n
		goto g
	case 1:
		goto t
	default:
		o = k
	}
f:
	H = o
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4523(m, 8773584, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	f = g
	goto a
c:
	j = 9059171
	goto e
h:
	C = 9059171
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	j = C
	goto e
o:
	if d != 0 {
		goto h
	}
	goto c
v:
	if d == 0 {
		goto c
	}
	goto h
p:
	m.StepsLeft = b - 1
	y = Fn3240(m, h)
	a = m.M
	b = m.StepsLeft
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = 1
	if uint32(z) < uint32((W-z)&255) {
		goto v
	}
	A = y
	goto q
r:
	if i != 0 {
		goto w
	}
	B = 9059171
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	goto s
w:
	B = 8913241
	goto x
g:
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	o = ab + 16
	goto f
t:
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if E != 0 {
		goto y
	}
	F = 8593089
z:
	H = F
	goto u
y:
	F = E + 16
	goto z
b:
	m.StepsLeft = b
	return 0
n:
	p = 0
	if l1 == p {
		f = p
		goto a
	}
	e = c + 44
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q == 0 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ae != 1 {
		goto B
	}
	L = I
C:
	r = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if e != 0 {
		goto D
	}
E:
	if r == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = ag + 16
i:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if u == t {
		w = t
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ai == 1 {
		S = P
		goto k
	}
	m.StepsLeft = b - 1
	v = Fn3240(m, u)
	a = m.M
	b = m.StepsLeft
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch aj - 1 {
	case 0:
		S = v
		goto k
	case 1:
		goto F
	default:
		w = t
	}
j:
	T = w
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	m.StepsLeft = b - 1
	Fn4523(m, 8726394, c+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	f = p
	goto a
d:
	s = 9059171
	goto i
l:
	O = 9059171
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	s = O
	goto i
A:
	if e != 0 {
		goto l
	}
	goto d
H:
	if e == 0 {
		goto d
	}
	goto l
B:
	m.StepsLeft = b - 1
	J = Fn3240(m, q)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = 1
	if uint32(K) < uint32((af-K)&255) {
		goto H
	}
	L = J
	goto C
D:
	if r != 0 {
		goto I
	}
	N = 9059171
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	goto E
I:
	N = 8913241
	goto J
k:
	ak = *(*int32)(unsafe.Add(a, uint32(S)+8))
	w = ak + 16
	goto j
F:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if Q != 0 {
		goto K
	}
	R = 8593089
L:
	T = R
	goto G
K:
	R = Q + 16
	goto L
}
func Fn102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, g, d, h, x, V, y, W, z, A, i, B, X, C, j int32
	var Y, k, l, D, Z, n, aa, E, F, G, ab, o, H, ac, ad, p int32
	var e, q, I, ae, J, af, K, L, r, N, ag, O, s, ah, t, u int32
	var P, ai, v, aj, Q, R, S, ak, w, T, al, am, an, ao, f int32
	U = m.G0
	c = U - 48
	m.G0 = c
	if l0 == 0 {
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ad != 9 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	an = Fn99(m, am, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	f = an
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
m:
	g = 0
	if l1 == g {
		f = g
		goto a
	}
	d = c + 44
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if V != 1 {
		goto p
	}
	A = x
q:
	i = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if d != 0 {
		goto r
	}
s:
	if i == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = X + 16
e:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l == k {
		o = k
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if Z == 1 {
		G = D
		goto g
	}
	m.StepsLeft = b - 1
	n = Fn3240(m, l)
	a = m.M
	b = m.StepsLeft
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch aa - 1 {
	case 0:
		G = n
		goto g
	case 1:
		goto t
	default:
		o = k
	}
f:
	H = o
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4523(m, 8773584, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	f = g
	goto a
c:
	j = 9059171
	goto e
h:
	C = 9059171
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	j = C
	goto e
o:
	if d != 0 {
		goto h
	}
	goto c
v:
	if d == 0 {
		goto c
	}
	goto h
p:
	m.StepsLeft = b - 1
	y = Fn3240(m, h)
	a = m.M
	b = m.StepsLeft
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = 1
	if uint32(z) < uint32((W-z)&255) {
		goto v
	}
	A = y
	goto q
r:
	if i != 0 {
		goto w
	}
	B = 9059171
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	goto s
w:
	B = 8913241
	goto x
g:
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	o = ab + 16
	goto f
t:
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if E != 0 {
		goto y
	}
	F = 8593089
z:
	H = F
	goto u
y:
	F = E + 16
	goto z
b:
	m.StepsLeft = b
	return 0
n:
	p = 0
	if l1 == p {
		f = p
		goto a
	}
	e = c + 44
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q == 0 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ae != 1 {
		goto B
	}
	L = I
C:
	r = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if e != 0 {
		goto D
	}
E:
	if r == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = ag + 16
i:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if u == t {
		w = t
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ai == 1 {
		S = P
		goto k
	}
	m.StepsLeft = b - 1
	v = Fn3240(m, u)
	a = m.M
	b = m.StepsLeft
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch aj - 1 {
	case 0:
		S = v
		goto k
	case 1:
		goto F
	default:
		w = t
	}
j:
	T = w
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	m.StepsLeft = b - 1
	Fn4523(m, 8726394, c+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	f = p
	goto a
d:
	s = 9059171
	goto i
l:
	O = 9059171
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	s = O
	goto i
A:
	if e != 0 {
		goto l
	}
	goto d
H:
	if e == 0 {
		goto d
	}
	goto l
B:
	m.StepsLeft = b - 1
	J = Fn3240(m, q)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = 1
	if uint32(K) < uint32((af-K)&255) {
		goto H
	}
	L = J
	goto C
D:
	if r != 0 {
		goto I
	}
	N = 9059171
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	goto E
I:
	N = 8913241
	goto J
k:
	ak = *(*int32)(unsafe.Add(a, uint32(S)+8))
	w = ak + 16
	goto j
F:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if Q != 0 {
		goto K
	}
	R = 8593089
L:
	T = R
	goto G
K:
	R = Q + 16
	goto L
}
func Fn139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, c, o, p, h, q, r, s, i, e, f, t, j, u, v int32
	var w, k, x, l, y, z, A, B, g, C int32
	_ = y
	d = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	Fn3256(m, p, h, q, c+16, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if s != 8 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+256))
	if f == 0 {
		goto b
	}
	if f != 18 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != t {
		goto c
	}
b:
	j = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	if u != 0 {
		g = j
		goto d
	}
	if l0 != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	k = w
f:
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	l = 0
	m.StepsLeft = b - 1
	y = Fn545(m, l, l, 8529649, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = j
d:
	m.StepsLeft = b - 1
	Fn4698(m, c+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.G0 = c + 32
		m.StepsLeft = b
		return g
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	A = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, c+16, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
	goto d
e:
	k = l0
	goto f
}
func Fn154(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, p, q, r, i, j, k, f, g, l, s, t, n, u int32
	var v, h, w, x, y, z, A, B, C, D, e int32
	o = m.G0
	c = o - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+264))
	if p == 0 {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if j == i {
		goto f
	}
	k = j + 1
	f = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = k - 1
	l = 0
	if g == l {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+288))
	t = *(*int32)(unsafe.Add(a, uint32(s+f)))
	if t != r {
		k = g
		f = f + 4
		goto g
	}
h:
	n = base.B2i32(g != l)
i:
	if n == 0 {
		e = -1
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	if u == 0 {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if v == 0 {
		goto l
	}
m:
	h = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if w&64 != 0 {
		e = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	if x != 0 {
		goto n
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	m.StepsLeft = b - 1
	Fn4515(m, 8192, 8967448, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if B == 0 {
		e = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b - 1
	Fn547(m, 8701872, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if q == 0 {
		goto b
	}
	goto e
f:
	n = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+264)) = 28
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = 29
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	if y != 0 {
		e = h
		goto a
	}
	goto o
c:
	m.StepsLeft = b
	return 0
}
func Fn173(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, g, e, h, l, f, n, o, c, i, p, j, q int32
	var r int64
	k = m.G0
	d = k - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g&4194304 != 0 {
		goto c
	}
	if g&16777216 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i&64 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	j = p - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j != 0 {
		goto a
	}
	if i&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = e + 4
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	f = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) < uint32(h+l<<3) {
		goto f
	}
	if g&1048576 != 0 {
		goto a
	}
	if l1 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
f:
	r = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = r
	m.StepsLeft = a - 1
	Fn173(m, d+8, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		f = f + 8
		goto e
	}
b:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn23726(m, e)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn236(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, f, g, h, r, i, s, t, u int32
	var d, v, w, j, x, y, z, A, B int32
	_ = A
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	e = *(*int32)(unsafe.Add(a, uint32(o)+192))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 != 0 {
		j = 6
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
e:
	j = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	A = Fn4588(m, x, z, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = 16
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	t = Fn4550(m, g+h, r, 8913241, 2, i+h, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto e
}
func Fn451(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, e, l, f, n, o, p, c, q, r, s, g, t int32
	var h, u, v int32
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if l&1 == 0 {
		goto c
	}
	f = 0
	m.StepsLeft = b - 1
	Fn4521(m, f, 8420202, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+27)))
	if p&2 == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(e)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = v
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn3243(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8400341, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	if g&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	Fn23726(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn491(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, o, p, q, r, f, s, t, d, u, g int32
	var v, w, x, h, y, z, e, A, B, C int32
	var D, E int64
	_, _, _, _, _ = n, r, v, x, B
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if l != 0 {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	if q == 0 {
		goto d
	}
	r = 46102032
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	if f <= 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	d = s + t*(f-1)
f:
	if d != 0 {
		goto g
	}
	g = -1
h:
	*(*int32)(unsafe.Add(a, _consts[10])) = g
	v = 46102032
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = w - 1
	x = 46102048
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	if h <= 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	e = y + z*(h-1)
j:
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[4])) = A
	*(*int64)(unsafe.Add(a, _consts[5])) = E
	B = 46102048
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = C - 1
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
b:
	n = 46102008
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	D = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn4698(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto m
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	goto k
e:
	d = 0
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	g = u
	goto h
i:
	e = 0
	goto j
}
func Fn586(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, o, p, q, c, g, h, r, i, s, j, t, k, u, d, v int32
	var w, x, y, z, A, l, B, C, n, e, D, E, F, G, H, I int32
	f = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if o == f {
		n = f
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn609(m, 128)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = l0 + 49
	g = p
	h = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if uint32(r) <= uint32(h) {
		n = g
		goto b
	}
	i = c - 9
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if s != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	k = Fn597(m, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c-17)))
	if d != 0 {
		goto f
	}
	l = k
g:
	m.StepsLeft = a - 1
	B = Fn614(m, g, l)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = c + 24
	g = B
	h = h + 1
	goto c
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if D&64 == 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	F = Fn598(m, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn602(m, 546, F, n)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		m.StepsLeft = a
		return H
	}
a:
	m.StepsLeft = a
	return 0
d:
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	t = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(j))) = t + 1
	goto e
f:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if v&64 == 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	x = Fn598(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn602(m, 549, x, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = z
	goto g
j:
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = w + 1
	goto k
h:
	E = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = E + 1
	goto i
}
func Fn640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, o, c, p, d, q, e, r, s, t, f, l, u, v, w, g int32
	var x, h, y, i, z, A, B, j, n, C, D int32
	_, _ = r, z
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(k != 256)&base.B2i32(k != 64) == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = p + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(q) {
		f = d
		l = c
		goto d
	}
	e = d
e:
	m.StepsLeft = b - 1
	r = Fn5063(m, l0, e, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = e
	l = t
d:
	u = 40
	*(*uint8)(unsafe.Add(a, uint32(f+l+15))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	m.StepsLeft = b - 1
	Fn625(m, l0, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(y) {
		j = h
		n = g
		goto g
	}
	i = h
h:
	m.StepsLeft = b - 1
	z = Fn5063(m, l0, i, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = i
	n = B
g:
	C = 41
	*(*uint8)(unsafe.Add(a, uint32(j+n+15))) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn638(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	e = 1
	goto e
f:
	i = 1
	goto h
}
func Fn654(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, h, o, p, i, q, j, f, d, k, e, g, r, l, s int32
	var t, u, v, w int32
	_ = o
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	h = *(*int32)(unsafe.Add(b, _consts[13]))
	if h != 0 {
		goto d
	}
	j = l0
	f = l0 + l1
e:
	d = j
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(f) {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, _consts[13]))
	if u != 0 {
		goto g
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	o = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+12, c+8, l0, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		i = *(*int32)(unsafe.Add(b, uint32(c)+12))
		q = *(*int32)(unsafe.Add(b, uint32(c)+8))
		j = i
		f = i + q
		goto e
	}
b:
	m.StepsLeft = a
	return
f:
	k = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if k == 32 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn653(m, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = d + 1
	goto a
h:
	e = d + 1
	g = f - 1 - d
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn653(m, 32)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if g == 0 {
		goto j
	}
	l = 1
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if s == 32 {
		e = e + l
		g = g - l
		goto i
	}
	d = e
	goto a
j:
	d = e
	goto a
g:
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4982(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn667(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, g, n, c, o, p, q, h, r, s, i, t, e, f, u int32
	var v, w, j, x, y, z, A, B, C int32
	var k int64
	_ = v
	l = m.G0
	d = l - 128
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	c = Fn5015(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn168(m, c, l0&255)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = c
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q | 67108864
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	if h != 0 {
		goto b
	}
c:
	i = d + 60
	m.StepsLeft = b - 1
	Fn4795(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = d + 4
	f = 0
	u = 46101148
	base.MemoryCopy(m, e, u, int32(56))
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(f)
	*(*int64)(unsafe.Add(a, _consts[18])) = -1
	*(*int64)(unsafe.Add(a, _consts[19])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[20])) = 64
	*(*uint16)(unsafe.Add(a, _consts[21])) = uint16(f)
	k = 0
	*(*int64)(unsafe.Add(a, _consts[22])) = k
	*(*int64)(unsafe.Add(a, _consts[23])) = k
	*(*int32)(unsafe.Add(a, _consts[24])) = -1
	v = 46101152
	w = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = c
	if w != 0 {
		goto d
	}
	j = f
e:
	*(*int32)(unsafe.Add(a, _consts[26])) = j
	x = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	Fn4853(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = g
	m.StepsLeft = b - 1
	Fn4826(m, base.B2i32(l0 == 2))
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 1
	m.StepsLeft = b - 1
	Fn181(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4794(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4796(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		*(*int32)(unsafe.Add(a, _consts[15])) = n
		m.G0 = d + 128
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
b:
	r = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
d:
	j = e
	goto e
}
func Fn709(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, f, j, k, l, n, o, p, c, q, r, s, t, u, g int32
	var v, w, x, h, e int32
	var y int64
	i = m.G0
	d = i - 16
	m.G0 = d
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(f) <= 5 {
		goto e
	}
	if f != 8 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+72))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, d, 6)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		e = 0
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	g = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4681(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = y
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	e = h
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
b:
	e = 0
	goto c
e:
	if f == 1 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn4716(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
i:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = p
	goto c
g:
	m.StepsLeft = b - 1
	j = Fn711(m, 8645522, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l == 6 {
		goto i
	}
	goto h
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn4420(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn717(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, d, e, i, j, f, k, l, n, o int32
	var p, g, b float64
	h = m.G0
	d = h - 16
	m.G0 = d
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+8)))
	switch e - 4 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	if uint32(e) <= 2 {
		goto e
	}
	if e == 3 {
		goto f
	}
	g = math.Float64frombits(uint64(0x7ff8000000000000))
g:
	b = g
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return b
d:
	j = *(*int32)(unsafe.Add(c, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn4772(m, j, d+12, d)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f != 5 {
		goto h
	}
	p = *(*float64)(unsafe.Add(c, uint32(d)))
	b = p
	goto a
c:
	i = *(*int32)(unsafe.Add(c, uint32(l0)))
	b = base.F64_convert_i32_s(i)
	goto a
b:
	m.StepsLeft = a
	return float64(0)
h:
	if f != 0 {
		l = *(*int32)(unsafe.Add(c, uint32(d)+12))
		b = base.F64_convert_i32_s(l)
		goto a
	}
	b = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
e:
	if e == 1 {
		goto i
	}
j:
	b = float64(0)
	goto a
i:
	m.StepsLeft = a - 1
	n = Fn711(m, 8462480, l1)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		b = math.Float64frombits(uint64(0x7ff8000000000000))
		goto a
	}
	goto j
f:
	g = float64(1)
	goto g
}
func Fn746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, f, t, l, u, n, i, v, o, g, w, j, k, p, q int32
	var d, h, x, y, r, e, z, A, B, C, D int32
	_, _ = A, C
	s = m.G0
	c = s - 32
	m.G0 = c
	m.StepsLeft = b - 1
	f = Fn5030(m, l4&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	l = f + 16
	if l4 != 0 {
		goto e
	}
f:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+l))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < i {
		goto b
	}
	if i <= 47 {
		goto g
	}
h:
	o = c + 28
	g = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = base.B2i32(w == 45)
	k = int32(*(*int8)(unsafe.Add(a, uint32(l1+j))))
	if base.B2i32(k == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = g
		goto a
	}
	p = l2 - j
	q = 10
	if base.B2i32(q < p)|base.B2i32(p == q)&base.B2i32(51 <= k) != 0 {
		e = g
		goto a
	}
	d = k - 48
	h = j + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	if l2 == h {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	r = (y - 48) & 255
	if 9 < uint32(r) {
		e = g
		goto a
	}
	d = d*10 + r
	h = h + 1
	goto i
c:
	m.StepsLeft = b
	return
e:
	base.MemoryCopy(m, l, l3, l4)
	goto f
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	C = Fn4595(m, n, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	goto d
g:
	if i != 45 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((v-58)&255) < 246 {
		goto b
	}
	goto h
k:
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	A = Fn4604(m, n, z, c+8)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	goto d
a:
	goto k
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x == 45 {
		goto l
	}
	if d < 0 {
		e = g
		goto a
	}
m:
	e = 1
	goto a
l:
	if d-1 < 0 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0 - d
	goto m
}
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, C, D, i, d, j, k, E, F, l, G, H, I, J, K, L int32
	var aA, N, O, P, Q, n, e, o, p, R, S, q, T, U, V, W int32
	var X, Y, aB, Z, aa, ab, ac, r, f, s, t, ad, ae, u, af, ag int32
	var ah, ai, aj, ak, aC, al, am, an, ao, ap, v, g, w, x, aq, ar int32
	var y, as, at, au, av, aw, ax, aD, ay, h, aE, aF, aG, aH, c, aI int32
	var az, aJ, aK, z int32
	var A, aL int64
	B = 8559402
	if l1 == 0 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if C == 0 {
		goto e
	}
	D = 1
	i = l0 + D
	d = B
	j = l1 - D
	k = C
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 0
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(j == E)|(base.B2i32(k != F)|base.B2i32(F == E)) != 0 {
		I = d
		J = k
		goto g
	}
	l = 1
	G = d + l
	H = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if H != 0 {
		i = i + l
		d = G
		j = j - l
		k = H
		goto f
	}
	I = G
	J = 0
g:
	K = I
	L = J
h:
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	N = L - aA
i:
	if N == 0 {
		h = 9127392
		goto a
	}
	O = 8559362
	if l1 == 0 {
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if P == 0 {
		goto k
	}
	Q = 1
	n = l0 + Q
	e = O
	o = l1 - Q
	p = P
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 0
	S = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(o == R)|(base.B2i32(p != S)|base.B2i32(S == R)) != 0 {
		V = e
		W = p
		goto m
	}
	q = 1
	T = e + q
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if U != 0 {
		n = n + q
		e = T
		o = o - q
		p = U
		goto l
	}
	V = T
	W = 0
m:
	X = V
	Y = W
n:
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	Z = Y - aB
o:
	if Z == 0 {
		h = 9127428
		goto a
	}
	aa = 8410326
	if l1 == 0 {
		goto p
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ab == 0 {
		goto q
	}
	ac = 1
	r = l0 + ac
	f = aa
	s = l1 - ac
	t = ab
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = 0
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(s == ad)|(base.B2i32(t != ae)|base.B2i32(ae == ad)) != 0 {
		ah = f
		ai = t
		goto s
	}
	u = 1
	af = f + u
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ag != 0 {
		r = r + u
		f = af
		s = s - u
		t = ag
		goto r
	}
	ah = af
	ai = 0
s:
	aj = ah
	ak = ai
t:
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	al = ak - aC
u:
	if al == 0 {
		h = 9127464
		goto a
	}
	am = 0
	an = 8651258
	if l1 == am {
		goto v
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ao == 0 {
		goto w
	}
	ap = 1
	v = l0 + ap
	g = an
	w = l1 - ap
	x = ao
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = 0
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(w == aq)|(base.B2i32(x != ar)|base.B2i32(ar == aq)) != 0 {
		au = g
		av = x
		goto y
	}
	y = 1
	as = g + y
	at = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if at != 0 {
		v = v + y
		g = as
		w = w - y
		x = at
		goto x
	}
	au = as
	av = 0
y:
	aw = au
	ax = av
z:
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	ay = ax - aD
A:
	if ay != 0 {
		z = am
		goto c
	}
	h = 9127500
a:
	if l4 != 0 {
		goto B
	}
	m.StepsLeft = a - 1
	aG = Fn5006(m)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	c = aG
C:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = A
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = A
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = A
	aI = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(aI)
	aL = int64(*(*int32)(unsafe.Add(b, _consts[28])))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = aL
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	m.StepsLeft = a - 1
	az = Fn3169(m, h, c, l4, 8966698)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if az != 0 {
		z = az
		goto c
	}
	if l4 != 0 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
E:
	z = 0
c:
	m.StepsLeft = a
	return z
d:
	N = 0
	goto i
e:
	K = B
	L = 0
	goto h
j:
	Z = 0
	goto o
k:
	X = O
	Y = 0
	goto n
p:
	al = 0
	goto u
q:
	aj = aa
	ak = 0
	goto t
v:
	ay = 0
	goto A
w:
	aw = an
	ax = 0
	goto z
B:
	m.StepsLeft = a - 1
	aE = Fn4980(m, 32)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		c = aE
		goto C
	}
b:
	m.StepsLeft = a
	return 0
D:
	m.StepsLeft = a - 1
	Fn23726(m, c)
	b = m.M
	a = m.StepsLeft
	goto E
}
func Fn945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, l, g, h, n, o, i, p, d, q, j, r, k, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, f, G, H int32
	_, _, _ = u, x, D
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 9128320 {
		f = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+104))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(l2+g) < uint32(n) {
		f = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	d = Fn3073(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	u = Fn3181(m, d, i+16, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	x = Fn3170(m, w, 3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = l0
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	A = z | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = B | 128
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	D = Fn3190(m, C, g, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	f = F
b:
	m.StepsLeft = b - 1
	G = Fn3181(m, f, l1, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return G
c:
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if j != 0 {
		goto e
	}
	k = 0
f:
	m.StepsLeft = b - 1
	Fn3108(m, 0, k, 8, 2, 1, 17, 8962458, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = r
	goto f
}
func Fn968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, f, o, p, q, r, c, g, h, i, s, j, t, d, u int32
	var v, e, w, x, y, z int32
	var k int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = 20
	*(*int32)(unsafe.Add(a, uint32(l+n*f))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(o+p*f)+4)) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	r = Fn23713(m, l3)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = r + c
	h = g + 1
	m.StepsLeft = b - 1
	i = Fn5031(m, q, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = i
	m.StepsLeft = b - 1
	j = Fn23713(m, l3)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		base.MemoryCopy(m, c+i, l3, j)
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = base.I64_extend_i32_u(h)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(t+g))) = uint8(d)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = 20
	*(*int32)(unsafe.Add(a, uint32(u+v*e)+8)) = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(w+x*e)+12)) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(y+z*e)+16)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = k + 1
	m.StepsLeft = b
	return base.I32_wrap_i64(k)
}
func Fn969(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, n, e, o, f, p, g, q, h, r, i, s, j, t int32
	var k, u, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if g != 0 {
		goto k
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if h != 0 {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if i != 0 {
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j != 0 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if k != 0 {
		goto s
	}
b:
	m.StepsLeft = b - 1
	Fn4982(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto h
i:
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto j
k:
	m.StepsLeft = b - 1
	Fn4982(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	goto l
m:
	m.StepsLeft = b - 1
	Fn4982(m, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	goto n
o:
	m.StepsLeft = b - 1
	Fn4982(m, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto p
q:
	m.StepsLeft = b - 1
	Fn4982(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	goto r
s:
	m.StepsLeft = b - 1
	Fn956(m, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, i, j, k, H, l, n, o, p, W, X, I, J, q, r, s int32
	var t, K, u, v, w, x, Y, Z, L, N, y, O, e, g, c, h int32
	var z, A, P, B, C, D, E, aa, ab, Q, R, F, S, T, U, d int32
	var ac, ad, f int32
	var V, ae, af float32
	G = 9512208
	i = 8790610
	m.StepsLeft = a - 1
	j = Fn23713(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	if i == l0 {
		goto g
	}
	if uint32(j) < uint32(k) {
		goto h
	}
	H = k
i:
	l = i
	n = l0
	o = H
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto k
	}
	p = 1
	W = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[29]))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(W)+uint32(_consts[29]))))
	if I == J {
		l = l + p
		n = n + p
		o = o - p
		goto j
	}
	q = I - J
b:
	if q == 0 {
		f = G
		goto a
	}
	r = 8447199
	m.StepsLeft = a - 1
	s = Fn23713(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	if r == l0 {
		goto l
	}
	if uint32(s) < uint32(t) {
		goto m
	}
	K = t
n:
	u = r
	v = l0
	w = K
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == 0 {
		goto p
	}
	x = 1
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[29]))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[29]))))
	if L == N {
		u = u + x
		v = v + x
		w = w - x
		goto o
	}
	y = L - N
c:
	if y == 0 {
		f = G
		goto a
	}
	V = base.F32_convert_i32_s(l1)
	O = 0
	e = O
	g = O
	c = 9492128
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	if h != 0 {
		goto r
	}
	if e != 0 {
		f = g
		goto a
	}
	d = 9512224
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(d)))
	if ac == 0 {
		goto t
	}
	af = *(*float32)(unsafe.Add(b, uint32(d+8)))
	if base.F32_eq(V, af) != 0 {
		goto u
	}
d:
	d = d + 16
	goto s
e:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return f
g:
	q = 0
	goto b
h:
	H = j
	goto i
k:
	q = j - k
	goto b
l:
	y = 0
	goto c
m:
	K = s
	goto n
p:
	y = s - t
	goto c
r:
	m.StepsLeft = a - 1
	z = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn23713(m, h)
	b = m.M
	a = m.StepsLeft
	if l0 == h {
		goto v
	}
	if uint32(z) < uint32(A) {
		goto w
	}
	P = A
x:
	B = l0
	C = h
	D = P
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D == 0 {
		goto z
	}
	E = 1
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[29]))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+uint32(_consts[29]))))
	if Q == R {
		B = B + E
		C = C + E
		D = D - E
		goto y
	}
	F = Q - R
f:
	if F == 0 {
		goto A
	}
	T = e
	U = g
B:
	e = T
	g = U
	c = c + 16
	goto q
v:
	F = 0
	goto f
w:
	P = z
	goto x
z:
	F = z - A
	goto f
A:
	if base.B2i32(l1 == -1)&base.B2i32(e == 0) != 0 {
		goto e
	}
	ae = *(*float32)(unsafe.Add(b, uint32(c+8)))
	if base.F32_eq(ae, V) != 0 {
		goto e
	}
	if e != 0 {
		goto C
	}
	S = c
D:
	T = 1
	U = S
	goto B
C:
	S = g
	goto D
t:
	f = 0
	goto a
u:
	ad = *(*int32)(unsafe.Add(b, uint32(d+4)))
	if ad == l2 {
		f = d
		goto a
	}
	goto d
	goto d
}
func Fn1064(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, e, h, f, d, i, j, n, g, o, k, p, q int32
	var r, s float64
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = l + 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c-1))))
	h = 58
	if base.B2i32(e == h)|base.B2i32(e == 46)|base.B2i32(245 < uint32((e-h)&255)) == 0 {
		goto c
	}
	f = e
	d = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = 0
	if base.B2i32(base.B2i32(f == 46)|base.B2i32(f == 58) == i)&base.B2i32(9 < uint32((f-48)&255)) == i {
		goto e
	}
	m.StepsLeft = a - 1
	g = Fn5038(m, 1, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	k = d - 1
	if k != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	r = Fn46(m, g, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn23636(m, float64(10), base.F64_convert_i32_s(7-d))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return base.I64_trunc_sat_f64_s(base.F64_mul(r, s))
c:
	if e == 0 {
		m.StepsLeft = a
		return -9999999
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	c = c + 1
	goto b
e:
	j = c + d
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	n = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	f = n
	d = d + 1
	goto d
a:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, g, c, k)
	goto g
}
func Fn1107(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, d, q, e, r, f, s, g, t, h, u, i, v int32
	var w, j, x, y, k, z, A, l, B, C int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn1105(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4415(m, c, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0-d))))
	*(*uint8)(unsafe.Add(a, uint32(c-d))) = uint8(q)
	e = 12
	r = *(*int32)(unsafe.Add(a, uint32(l0-e)))
	*(*int32)(unsafe.Add(a, uint32(c-e))) = r
	f = 7
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0-f))))
	*(*uint8)(unsafe.Add(a, uint32(c-f))) = uint8(s)
	g = 6
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0-g))))
	*(*uint8)(unsafe.Add(a, uint32(c-g))) = uint8(t)
	h = 28
	u = *(*int32)(unsafe.Add(a, uint32(l0-h)))
	*(*int32)(unsafe.Add(a, uint32(c-h))) = u
	i = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if i != 0 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if j != 0 {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	if k != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if l != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	v = Fn998(m, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-32))) = v
	goto c
d:
	m.StepsLeft = b - 1
	x = Fn998(m, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-24))) = x
	goto e
f:
	m.StepsLeft = b - 1
	z = Fn998(m, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-20))) = z
	goto g
h:
	m.StepsLeft = b - 1
	B = Fn1001(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-16))) = B
	goto i
}
func Fn1196(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, b, i, j, k, f, g, l, n, o, p, q, r, s, t int32
	var u, e, v int32
	d = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = 16
	*(*int32)(unsafe.Add(a, uint32(b+f))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if j == 8 {
		goto b
	}
	g = d
c:
	m.StepsLeft = c - 1
	l = Fn729(m, i, g, 8614486, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto d
	}
e:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	g = l0 + f
	goto c
a:
	m.StepsLeft = c
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn1197(m, o, p, q, r, s)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto e
}
func Fn1210(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, c, r, s, t, h, u, v, w, i, j, d, x, y, z int32
	var A, B, f, e, k, l, n, C, D, E int32
	var o, F, p int64
	q = m.G0
	g = 16
	c = q - g
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if s == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	u = Fn729(m, r, h, 8849953, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	j = i - 8
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if z != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn993(m, d, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	f = B
g:
	e = c + 8
	o = *(*int64)(unsafe.Add(a, uint32(f)+176))
	if uint64(o-2147483648) <= 18446744069414584319 {
		goto h
	}
	if e != 0 {
		goto i
	}
	p = o
j:
	l = base.I32_wrap_i64(p)
k:
	n = l
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	h = l0 + g
	goto d
a:
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn1154(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	f = d
	goto g
h:
	k = 0
	if e == k {
		l = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	n = 0
	goto l
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	F = *(*int64)(unsafe.Add(a, uint32(f)+176))
	p = F
	goto j
m:
	D = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	Fn4521(m, D, 8546981, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1265(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, ad, e, f, x, y, z, g, A, B, h, i, C, D, E, j int32
	var F, G, k, l, H, I, J, n, K, L, o, p, N, O, P, q int32
	var Q, R, S, r, s, T, U, V, t, W, X, c, u, v, Y, Z int32
	var aa, w, ab, ac int32
	var ae int64
	d = 0
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	switch ad - 3 {
	case 0:
		goto c
	default:
		c = d
	case 2:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 8:
		goto g
	case 13:
		goto h
	case 15:
		goto i
	}
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 1
i:
	u = l0 + 16
	v = 8670346
	Y = 18
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if Z == aa {
		goto k
	}
	ac = Z - aa
l:
	m.StepsLeft = a
	return base.B2i32(ac == 0)
h:
	S = 16
	r = l0 + S
	s = 8670378
	T = S
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if U == V {
		goto n
	}
	X = U - V
o:
	c = base.B2i32(X == 0)
	goto a
g:
	o = l0 + 16
	p = 8507494
	N = 11
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if O == P {
		goto q
	}
	R = O - P
r:
	if R == 0 {
		goto b
	}
	c = d
	goto a
f:
	ae = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	if ae == 7809653462537629289 {
		goto b
	}
	c = d
	goto a
c:
	k = l0 + 16
	l = 8738968
	H = 3
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if I == J {
		goto t
	}
	L = I - J
u:
	if L == 0 {
		goto b
	}
	c = d
	goto a
e:
	h = l0 + 16
	i = 8440373
	C = 7
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if D == E {
		goto w
	}
	G = D - E
x:
	if G == 0 {
		goto b
	}
	c = d
	goto a
d:
	e = l0 + 16
	f = 8432405
	x = 5
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if y == z {
		goto z
	}
	B = y - z
A:
	if B != 0 {
		c = d
		goto a
	}
	goto b
z:
	g = 1
	A = x - g
	if A != 0 {
		e = e + g
		f = f + g
		x = A
		goto y
	}
	B = 0
	goto A
w:
	j = 1
	F = C - j
	if F != 0 {
		h = h + j
		i = i + j
		C = F
		goto v
	}
	G = 0
	goto x
t:
	n = 1
	K = H - n
	if K != 0 {
		k = k + n
		l = l + n
		H = K
		goto s
	}
	L = 0
	goto u
q:
	q = 1
	Q = N - q
	if Q != 0 {
		o = o + q
		p = p + q
		N = Q
		goto p
	}
	R = 0
	goto r
n:
	t = 1
	W = T - t
	if W != 0 {
		r = r + t
		s = s + t
		T = W
		goto m
	}
	X = 0
	goto o
k:
	w = 1
	ab = Y - w
	if ab != 0 {
		u = u + w
		v = v + w
		Y = ab
		goto j
	}
	ac = 0
	goto l
}
func Fn1277(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, w, c, i, j, k, x, l, g, n, o, p, y, q, h, z int32
	var e, f, r, A, B, s, t, u, v, C int32
	_ = A
	d = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(i) {
		goto e
	}
	l = 0
	if i == l {
		e = d
		f = l
		goto a
	}
	g = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n != 6 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)))
	if q != 0 {
		h = q
		goto c
	}
	e = d
	f = 0
a:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e != 0 {
		goto g
	}
	r = 4
h:
	m.StepsLeft = a - 1
	A = Fn1381(m, r, c+4)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn691(m, t, v, 0, s, u)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto i
e:
	j = 1
	k = 0
	m.StepsLeft = a - 1
	Fn690(m, k, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		s = 0
		t = j
		u = k
		v = d
		goto d
	}
b:
	m.StepsLeft = a
	return
c:
	z = *(*int32)(unsafe.Add(b, uint32(h)+12))
	e = h + 16
	f = z
	goto a
f:
	o = 1
	if n == o {
		e = d
		f = 0
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn708(m, g, 1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if p != 0 {
		h = p
		goto c
	}
	s = 5
	t = 9
	u = g
	v = o
	goto d
g:
	r = 2
	goto h
}
func Fn1291(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, e, i, f, g, j, k, l, n, o, r, p, s, h int32
	q = m.G0
	c = q - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = base.B2i32(e|32 == 120)
	if i == 0 {
		goto e
	}
	f = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if i == 0 {
		goto a
	}
	if base.B2i32(uint32(g-48) < 10)|base.B2i32(uint32(g|32-97) < 6) == 0 {
		goto b
	}
	if e|32 != 120 {
		goto a
	}
	l = 16
	n = f
f:
	m.StepsLeft = b - 1
	o = Fn23697(m, n, c+12, l)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	s = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(s != 59)|base.B2i32(1114111 < o) != 0 {
		h = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	h = 0
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
b:
	h = -1
	goto c
d:
	if 9 < uint32((j-48)&255) {
		goto b
	}
	l = 10
	n = k
	goto f
e:
	j = e
	k = d
	goto d
a:
	j = g
	k = f
	goto d
g:
	m.StepsLeft = b
	return 0
}
func Fn1329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, q, r, s, i, t, u, v, j, k, w, e, x, l, f int32
	var n, y, z, g, A, o, p, d int32
	var B, C int64
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if q&32 == h {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != 0 {
		d = h
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = v
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j & k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = w&k | j&1
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return d
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&1 == 0 {
		g = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 0 {
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = z
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	C = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = C
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = o & p
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g&p | o&1
	d = l
	goto a
f:
	e = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == e {
		d = e
		goto a
	}
	l = e
	goto b
e:
	m.StepsLeft = b - 1
	r = Fn1330(m, c, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	switch r - 1 {
	case 0:
	case 1:
		d = 1
		goto a
	default:
		goto f
	}
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		l = i
		goto b
	}
	d = i
	goto a
d:
	m.StepsLeft = b
	return 0
}
func Fn1525(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, n, i, o, p, q, r, f, e, c, s, j, g, h, t int32
	var k int32
	l = m.G0
	d = l - 16
	m.G0 = d
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if n == 4 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn716(m, l1, d+12, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = r
d:
	if f != 0 {
		goto e
	}
	e = 1
f:
	m.StepsLeft = a - 1
	c = Fn5030(m, e&8+24)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	j = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*uint8)(unsafe.Add(b, uint32(e+c+16))) = uint8(j)
	g = f
	h = e + 15
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g&15)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(b, uint32(h+c))) = uint8(t)
	k = int32(uint32(g) >> 4)
	if k != 0 {
		g = k
		h = h - 1
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
h:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = i
	f = i
	goto d
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn696(m, 1, 0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto h
e:
	e = int32(uint32(35-base.I32_clz(f)) >> 2)
	goto f
}
func Fn1547(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, f, l, n, o, g, p, q, e, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, h, G, H int32
	_, _ = y, G
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = d - 8
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741824 <= uint32(l) {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if g != 0 {
		e = g
		goto c
	}
	m.StepsLeft = b - 1
	p = Fn4434(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
c:
	m.StepsLeft = b - 1
	r = Fn4584(m, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn4594(m, x, 8499827, 8, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d-4)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, A, B)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	h = 0
	m.StepsLeft = b - 1
	G = Fn524(m, h, 8770329, h)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	n = Fn4432(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
	goto c
}
func Fn1579(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, x, n, y, f, z, A, o, p, B, q, r, s, t, C int32
	var g, h, c, D, u, v, d, e, i, E, F, j, G, H, I, J int32
	var w int32
	k = 0
	l = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != l {
		goto c
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto d
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn708(m, f, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto b
	}
	q = f
	r = 9
	s = o
	t = 4
e:
	m.StepsLeft = b - 1
	Fn691(m, r, s, 0, t, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	c = Fn5033(m, h, 2, 24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	u = h << 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	v = c + 16
	d = v
	e = g + 16
	i = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto g
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(u+v))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J&64 != 0 {
		goto h
	}
	w = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	m.StepsLeft = b
	return
c:
	n = 1
	m.StepsLeft = b - 1
	Fn690(m, n, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		q = k
		r = l
		s = k
		t = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	g = A
	goto b
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>4))+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
	j = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G&15)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(H)
	d = d + 2
	e = e + j
	i = i - j
	goto f
h:
	w = 6
	goto i
}
func Fn1608(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, d, o, f, p, q, r, h, s, i, t, u, e, g, j int32
	var v, w, k, l, x int32
	n = m.G0
	b = n - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o == 6 {
		e = l1
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if f&65280 != 0 {
		goto c
	}
	h = f
d:
	if h&255 == 6 {
		goto e
	}
	m.StepsLeft = c - 1
	i = Fn721(m, b, 1)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i != 0 {
		e = b
		g = i
		goto b
	}
	m.StepsLeft = c - 1
	Fn696(m, 1, 4, b)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = b
f:
	m.StepsLeft = c - 1
	Fn4698(m, l)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c - 1
	j = Fn4781(m, g, 0)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if w&64 != 0 {
		goto h
	}
	k = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	if e != b {
		goto g
	}
	l = e
	goto f
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	h = r
	goto d
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	e = b
	g = s
	goto b
a:
	m.StepsLeft = c
	return
h:
	k = 6
	goto i
}
func Fn1712(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, i, w, j, k, x, l, n, o, p, y, c, z, e, g int32
	var A, B, C, q, D, r, E, s, t, f, F, G, d, H, I, J int32
	var K, L, N, O, P, Q, u, R, S int32
	_ = R
	h = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != h {
		goto f
	}
	k = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 7 {
		goto g
	}
	l = k
	n = 9
	o = 6
	p = 1
h:
	m.StepsLeft = b - 1
	Fn691(m, n, p, 0, o, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if z != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A&4 != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = r + (E|g)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == -1 {
		goto c
	}
	f = t + r
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if g == F {
		goto k
	}
l:
	s = f + 12
	goto j
f:
	i = 1
	m.StepsLeft = b - 1
	Fn690(m, i, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		j = 0
		l = j
		n = h
		o = 0
		p = j
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	u = 0
	m.StepsLeft = b - 1
	R = Fn524(m, u, 8459329, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn736(m, e, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	N = Fn817(m, L, e, 8690219, 6, 1, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn1701(m, e-16, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	if d != 0 {
		goto o
	}
e:
	goto b
d:
	goto n
c:
	d = 0
	goto d
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(B) <= uint32(g) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = C + 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if D != 0 {
		d = q
		goto d
	}
	goto c
k:
	G = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if G == 0 {
		d = f
		goto d
	}
	goto l
o:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H == 7 {
		goto m
	}
	goto e
	goto e
}
func Fn1774(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, d, e, g, s, h, t, u, v, i, w, j, x, k, l int32
	var y, z, f, n, o, p, q int32
	r = m.G0
	b = r - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto d
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	t = Fn4755(m, e, d)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
b:
	m.G0 = b + 32
	n = 0 - f
	if n != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = base.B2i32(uint32(p) < uint32(o)) - base.B2i32(uint32(o) < uint32(p))
g:
	m.StepsLeft = c
	return q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	m.StepsLeft = c - 1
	y = Fn4754(m, b+16, b)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w&64 != 0 {
		goto h
	}
	j = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = x
	l = 4
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 != 0 {
		goto k
	}
	i = 262
l:
	k = d
	l = i
	goto c
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s < g {
		goto m
	}
	h = -1
n:
	f = h
	goto b
m:
	h = 1
	goto n
a:
	m.StepsLeft = c
	return 0
k:
	i = 6
	goto l
h:
	j = 6
	goto i
f:
	q = n
	goto g
}
func Fn2040(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, F, u, G, e, c, H, i, f, I, v, w, j, k, x int32
	var y, J, K, z, g, A, h, B, L, l, N, O, P, C, D, Q int32
	var n, E, R, o, p, q, r, s, S int32
	d = 0
	t = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != t {
		goto d
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[35]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto e
	}
	n = c
f:
	E = 1
	if n == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = 3
	p = E
	q = e
	r = R + 16
	s = 0
b:
	m.StepsLeft = b - 1
	Fn691(m, o, p, r, s, q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto h
	}
	m.StepsLeft = b
	return
d:
	u = 1
	m.StepsLeft = b - 1
	Fn690(m, u, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		o = t
		p = d
		q = d
		r = d
		s = 0
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		l = i
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f == c {
		l = i
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if I&1 != 0 {
		goto i
	}
	z = f
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto a
	}
	if g != 0 {
		z = g
		goto j
	}
	h = A
a:
	B = h
k:
	if B == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	l = L
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N-48)))
	P = *(*int32)(unsafe.Add(a, uint32(l-8)))
	C = 1
	if int32(uint32(O)>>(uint(P-C)%32))&C != 0 {
		goto m
	}
	D = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	m.StepsLeft = b
	return
l:
	Q = *(*int32)(unsafe.Add(a, _consts[35]))
	n = Q
	goto f
i:
	v = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if v == 0 {
		goto o
	}
	w = v + 1
	j = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		h = y
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+288))
	K = *(*int32)(unsafe.Add(a, uint32(J+j)))
	if K != c {
		w = k
		j = j + 4
		goto p
	}
	h = y
	goto a
o:
	B = 0
	goto k
m:
	D = 3
	goto n
g:
	o = 9
	p = E
	q = e
	r = d
	s = 18
	goto b
}
func Fn2057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, f, l, n, o, c, p, q, r, s, g, h, t, u int32
	var v, d, w, i, x int32
	e = 46102712
	j = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[37])) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0-31))))
	if k != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	if g != 0 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	x = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (x - i) >> 4
	m.StepsLeft = b
	return 0
a:
	f = *(*int32)(unsafe.Add(a, _consts[37]))
	l = *(*int32)(unsafe.Add(a, _consts[38]))
	if f == l {
		goto e
	}
	c = f
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0-36)))
	q = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	r = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	s = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = s + 16
	goto b
e:
	m.StepsLeft = b - 1
	Fn4694(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[37]))
		c = o
		goto f
	}
g:
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, _consts[37]))
	t = *(*int32)(unsafe.Add(a, _consts[38]))
	if h == t {
		goto h
	}
	d = h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 8
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = w + 16
	goto d
h:
	m.StepsLeft = b - 1
	Fn4694(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[37]))
	d = v
	goto i
}
func Fn2060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, n, o, c, e, g, p, q, h, r, s, t, f int32
	var u, v, i, w int32
	var x int64
	j = 46102712
	k = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[37])) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = n
	e = o
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto a
	}
	g = c + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	if q == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[37]))
	r = *(*int32)(unsafe.Add(a, _consts[38]))
	if h == r {
		goto d
	}
	f = h
e:
	x = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(f))) = x
	v = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = v + 16
b:
	c = c + (l<<1&8 ^ 24)
	e = e - 1
	goto c
a:
	i = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (w - i) >> 4
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn4694(m, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[37]))
		f = t
		goto e
	}
	m.StepsLeft = b
	return 0
}
func Fn2286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aj, o, h, p, c, ak, L, N, q, al, O, r, am, s, t int32
	var an, P, ao, i, ap, d, aq, ar, as, at, au, av, aw, ax, u, ay int32
	var Q, R, az, S, v, aA, T, U, w, aB, x, y, aC, V, aD, j int32
	var aE, e, aF, W, aG, aH, aI, aJ, aK, aL, aM, z, aN, X, Y, aO int32
	var Z, A, aP, aa, ab, B, aQ, C, D, aR, ac, aS, k, aT, f, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, E, a2, ad, ae, a3, af, F, a4, ag int32
	var ah, G, a5, H, I, a6, ai, a7, l, a8, n, a9, ba, bb, bc, bd int32
	var be, bf, J, bg, g int32
	K = 0
	aj = m.G0
	o = aj - 16
	m.G0 = o
	h = 1
	if base.B2i32(l0 == K)|base.B2i32(l1 == K)|base.B2i32(uint32(l2) <= uint32(l1)) != 0 {
		g = h
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(p)
	c = o + 12
	if uint32(l2) <= uint32(l1) {
		i = p
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	L = ak - 48
	switch L {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3, 4, 5, 6, 7, 8, 9:
		goto y
	default:
		i = p
	}
b:
	d = i
f:
	if base.B2i32(d == 0)|base.B2i32(uint32(l2) <= uint32(d)) != 0 {
		g = h
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aq != 46 {
		g = h
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ar - 1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
C:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ay)
	Q = d + 1
	R = 0
	if uint32(l2) <= uint32(Q) {
		j = R
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	S = az - 48
	switch S {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3, 4, 5, 6, 7, 8, 9:
		goto G
	default:
		j = R
	}
c:
	e = j
g:
	if base.B2i32(e == 0)|base.B2i32(uint32(l2) <= uint32(e)) != 0 {
		g = h
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aF != 46 {
		g = h
		goto a
	}
	W = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aG - W {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
K:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aN)
	X = e + 1
	Y = 0
	if uint32(l2) <= uint32(X) {
		k = Y
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Z = aO - 48
	switch Z {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3, 4, 5, 6, 7, 8, 9:
		goto O
	default:
		k = Y
	}
d:
	f = k
h:
	if base.B2i32(f == 0)|base.B2i32(uint32(l2) <= uint32(f)) != 0 {
		g = h
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aU != 46 {
		g = h
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aV - 1 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	default:
	}
S:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a2)
	ad = f + 1
	ae = 0
	if uint32(l2) <= uint32(ad) {
		l = ae
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	af = a3 - 48
	switch af {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3, 4, 5, 6, 7, 8, 9:
		goto W
	default:
		l = ae
	}
e:
	n = l
i:
	if n != l2 {
		g = h
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch a9 - 1 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
aa:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bg)
	g = 0
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return g
n:
	m.StepsLeft = b - 1
	ap = Fn2288(m, c, l1+2, l2)
	a = m.M
	b = m.StepsLeft
	d = ap
	goto f
y:
	m.StepsLeft = b - 1
	Fn2285(m, c, L&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ao = Fn2288(m, c, l1+1, l2)
	a = m.M
	b = m.StepsLeft
	i = ao
	goto b
ab:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = am - 48
	switch s {
	case 0, 1, 2, 3, 4:
		goto ac
	case 5:
		goto ad
	case 6, 7, 8, 9:
		goto ae
	default:
		i = r
		goto b
	}
o:
	d = l2
	goto f
x:
	m.StepsLeft = b - 1
	Fn2285(m, c, 2)
	a = m.M
	b = m.StepsLeft
	r = l1 + 1
	if uint32(r) < uint32(l2) {
		goto ab
	}
	goto o
w:
	N = 1
	m.StepsLeft = b - 1
	Fn2285(m, c, N)
	a = m.M
	b = m.StepsLeft
	q = l1 + N
	if uint32(l2) <= uint32(q) {
		goto o
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	O = (al - 48) & 255
	if 9 < uint32(O) {
		i = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn2285(m, c, O)
	a = m.M
	b = m.StepsLeft
	goto n
v:
	m.StepsLeft = b - 1
	Fn2285(m, c, 0)
	a = m.M
	b = m.StepsLeft
	d = l1 + 1
	goto f
ae:
	m.StepsLeft = b - 1
	Fn2285(m, c, s&255)
	a = m.M
	b = m.StepsLeft
	d = l1 + 2
	goto f
ad:
	m.StepsLeft = b - 1
	Fn2285(m, c, 5)
	a = m.M
	b = m.StepsLeft
	t = l1 + 2
	if uint32(l2) <= uint32(t) {
		i = l2
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	P = (an - 48) & 255
	if 5 < uint32(P) {
		i = t
		goto b
	}
	m.StepsLeft = b - 1
	Fn2285(m, c, P)
	a = m.M
	b = m.StepsLeft
	d = l1 + 3
	goto f
ac:
	m.StepsLeft = b - 1
	Fn2285(m, c, s&255)
	a = m.M
	b = m.StepsLeft
	goto n
j:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	goto C
B:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	u = av + (aw*10 + ax*100)
	goto j
A:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	u = at + au*10
	goto j
z:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	u = as
	goto j
p:
	m.StepsLeft = b - 1
	aE = Fn2288(m, c, d+3, l2)
	a = m.M
	b = m.StepsLeft
	e = aE
	goto g
G:
	m.StepsLeft = b - 1
	Fn2285(m, c, S&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aD = Fn2288(m, c, d+2, l2)
	a = m.M
	b = m.StepsLeft
	j = aD
	goto c
af:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	x = aB - 48
	switch x {
	case 0, 1, 2, 3, 4:
		goto ag
	case 5:
		goto ah
	case 6, 7, 8, 9:
		goto ai
	default:
		j = w
		goto c
	}
q:
	e = l2
	goto g
F:
	U = 2
	m.StepsLeft = b - 1
	Fn2285(m, c, U)
	a = m.M
	b = m.StepsLeft
	w = d + U
	if uint32(w) < uint32(l2) {
		goto af
	}
	goto q
E:
	m.StepsLeft = b - 1
	Fn2285(m, c, 1)
	a = m.M
	b = m.StepsLeft
	v = d + 2
	if uint32(l2) <= uint32(v) {
		goto q
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	T = (aA - 48) & 255
	if 9 < uint32(T) {
		j = v
		goto c
	}
	m.StepsLeft = b - 1
	Fn2285(m, c, T)
	a = m.M
	b = m.StepsLeft
	goto p
D:
	m.StepsLeft = b - 1
	Fn2285(m, c, 0)
	a = m.M
	b = m.StepsLeft
	e = d + 2
	goto g
ai:
	m.StepsLeft = b - 1
	Fn2285(m, c, x&255)
	a = m.M
	b = m.StepsLeft
	e = d + 3
	goto g
ah:
	m.StepsLeft = b - 1
	Fn2285(m, c, 5)
	a = m.M
	b = m.StepsLeft
	y = d + 3
	if uint32(l2) <= uint32(y) {
		j = l2
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	V = (aC - 48) & 255
	if 5 < uint32(V) {
		j = y
		goto c
	}
	m.StepsLeft = b - 1
	Fn2285(m, c, V)
	a = m.M
	b = m.StepsLeft
	e = d + 4
	goto g
ag:
	m.StepsLeft = b - 1
	Fn2285(m, c, x&255)
	a = m.M
	b = m.StepsLeft
	goto p
k:
	*(*uint8)(unsafe.Add(a, uint32(l0+W))) = uint8(z)
	goto K
J:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = aK + (aL*10 + aM*100)
	goto k
I:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = aI + aJ*10
	goto k
H:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = aH
	goto k
r:
	m.StepsLeft = b - 1
	aT = Fn2288(m, c, e+3, l2)
	a = m.M
	b = m.StepsLeft
	f = aT
	goto h
O:
	m.StepsLeft = b - 1
	Fn2285(m, c, Z&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aS = Fn2288(m, c, e+2, l2)
	a = m.M
	b = m.StepsLeft
	k = aS
	goto d
aj:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = aQ - 48
	switch C {
	case 0, 1, 2, 3, 4:
		goto ak
	case 5:
		goto al
	case 6, 7, 8, 9:
		goto am
	default:
		k = B
		goto d
	}
s:
	f = l2
	goto h
N:
	ab = 2
	m.StepsLeft = b - 1
	Fn2285(m, c, ab)
	a = m.M
	b = m.StepsLeft
	B = e + ab
	if uint32(B) < uint32(l2) {
		goto aj
	}
	goto s
M:
	m.StepsLeft = b - 1
	Fn2285(m, c, 1)
	a = m.M
	b = m.StepsLeft
	A = e + 2
	if uint32(l2) <= uint32(A) {
		goto s
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aa = (aP - 48) & 255
	if 9 < uint32(aa) {
		k = A
		goto d
	}
	m.StepsLeft = b - 1
	Fn2285(m, c, aa)
	a = m.M
	b = m.StepsLeft
	goto r
L:
	m.StepsLeft = b - 1
	Fn2285(m, c, 0)
	a = m.M
	b = m.StepsLeft
	f = e + 2
	goto h
am:
	m.StepsLeft = b - 1
	Fn2285(m, c, C&255)
	a = m.M
	b = m.StepsLeft
	f = e + 3
	goto h
al:
	m.StepsLeft = b - 1
	Fn2285(m, c, 5)
	a = m.M
	b = m.StepsLeft
	D = e + 3
	if uint32(l2) <= uint32(D) {
		k = l2
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ac = (aR - 48) & 255
	if 5 < uint32(ac) {
		k = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn2285(m, c, ac)
	a = m.M
	b = m.StepsLeft
	f = e + 4
	goto h
ak:
	m.StepsLeft = b - 1
	Fn2285(m, c, C&255)
	a = m.M
	b = m.StepsLeft
	goto r
l:
	*(*uint8)(unsafe.Add(a, uint32(l0+2))) = uint8(E)
	goto S
R:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = aZ + (a0*10 + a1*100)
	goto l
Q:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = aX + aY*10
	goto l
P:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = aW
	goto l
t:
	m.StepsLeft = b - 1
	a8 = Fn2288(m, c, f+3, l2)
	a = m.M
	b = m.StepsLeft
	n = a8
	goto i
W:
	m.StepsLeft = b - 1
	Fn2285(m, c, af&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn2288(m, c, f+2, l2)
	a = m.M
	b = m.StepsLeft
	l = a7
	goto e
an:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = a5 - 48
	switch H {
	case 0, 1, 2, 3, 4:
		goto ao
	case 5:
		goto ap
	case 6, 7, 8, 9:
		goto aq
	default:
		l = G
		goto e
	}
u:
	n = l2
	goto i
V:
	ah = 2
	m.StepsLeft = b - 1
	Fn2285(m, c, ah)
	a = m.M
	b = m.StepsLeft
	G = f + ah
	if uint32(G) < uint32(l2) {
		goto an
	}
	goto u
U:
	m.StepsLeft = b - 1
	Fn2285(m, c, 1)
	a = m.M
	b = m.StepsLeft
	F = f + 2
	if uint32(l2) <= uint32(F) {
		goto u
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ag = (a4 - 48) & 255
	if 9 < uint32(ag) {
		l = F
		goto e
	}
	m.StepsLeft = b - 1
	Fn2285(m, c, ag)
	a = m.M
	b = m.StepsLeft
	goto t
T:
	m.StepsLeft = b - 1
	Fn2285(m, c, 0)
	a = m.M
	b = m.StepsLeft
	n = f + 2
	goto i
aq:
	m.StepsLeft = b - 1
	Fn2285(m, c, H&255)
	a = m.M
	b = m.StepsLeft
	n = f + 3
	goto i
ap:
	m.StepsLeft = b - 1
	Fn2285(m, c, 5)
	a = m.M
	b = m.StepsLeft
	I = f + 3
	if uint32(l2) <= uint32(I) {
		l = l2
		goto e
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ai = (a6 - 48) & 255
	if 5 < uint32(ai) {
		l = I
		goto e
	}
	m.StepsLeft = b - 1
	Fn2285(m, c, ai)
	a = m.M
	b = m.StepsLeft
	n = f + 4
	goto i
ao:
	m.StepsLeft = b - 1
	Fn2285(m, c, H&255)
	a = m.M
	b = m.StepsLeft
	goto t
m:
	*(*uint8)(unsafe.Add(a, uint32(l0+3))) = uint8(J)
	goto aa
Z:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	J = bd + (be*10 + bf*100)
	goto m
Y:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	J = bb + bc*10
	goto m
X:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	J = ba
	goto m
}
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, g, d, h, i, j, e, k, l, n int32
	b = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(b) {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	switch g - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto e
	default:
	case 25:
		goto f
	case 31:
		goto g
	}
	m.StepsLeft = a - 1
	Fn2299(m, l0, b)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
g:
	i = *(*int32)(unsafe.Add(c, uint32(l0)))
	*(*int32)(unsafe.Add(c, uint32(i)+12)) = b
	j = *(*int32)(unsafe.Add(c, uint32(l0)))
	e = b + 1
	*(*int32)(unsafe.Add(c, uint32(j)+16)) = e
	m.StepsLeft = a - 1
	k = Fn2306(m, l0, e, l2)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
d:
	m.StepsLeft = a - 1
	Fn2299(m, l0, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	b = b + 1
	goto c
e:
	m.StepsLeft = a - 1
	d = Fn2303(m, l0, b, l2)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto c
	}
	goto b
	goto b
}
func Fn2312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, d, e, q, r, s, t, u, f, g, v, h, w, i, x int32
	var k, y, z, A, B, C, l, D, n, E, F, G, o, c int32
	j = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	if base.B2i32(l0 == j)|base.B2i32(base.B2i32(l1 == j) == base.B2i32(l2 != j)) != 0 {
		c = 2
		goto a
	}
	e = 0
	q = *(*int32)(unsafe.Add(a, _consts[39]))
	if q == e {
		f = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[40]))
	if r == 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[41]))
	if s == 0 {
		f = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[42]))
	if t == 0 {
		f = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[43]))
	f = base.B2i32(u != 0)
b:
	if f != 1 {
		goto g
	}
	if l1 == 0 {
		goto e
	}
	g = 0
	if base.B2i32(l1 == g)|base.B2i32(uint32(l2) <= uint32(l1)) != 0 {
		i = g
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch v - 65 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto h
	default:
		i = g
	}
d:
	if i != 0 {
		goto e
	}
	c = 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
g:
	c = 10
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if x != 1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == y {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, 9705424, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if l1 == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if D == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	m.StepsLeft = b - 1
	F = Fn2254(m, l0, d+8)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != 0 {
		goto l
	}
	o = 3
m:
	c = o
	goto a
h:
	h = l1 + 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(h) {
		goto o
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch w - 43 {
	case 0, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
		goto p
	default:
		i = g
		goto d
	}
o:
	i = 1
	goto d
p:
	h = h + 1
	goto n
c:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	B = Fn2262(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 1 {
		goto q
	}
	l = 0
r:
	c = l
	goto a
q:
	l = 3
	goto r
j:
	m.StepsLeft = b - 1
	n = Fn2277(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if n != 0 {
		c = n
		goto a
	}
	goto k
l:
	o = 0
	goto m
}
func Fn2652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, r, s, t, i, j, k, e, u, f, v, g, l, n int32
	var w, x, o, y, z, p, A, q int32
	d = 0
	c = l0 + 52
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if r == d {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = l2 + 2
	if uint32(j^-1) < uint32(i) {
		g = d
		goto a
	}
	k = i + j
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if uint32(k) <= uint32(u) {
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn2411(m, h, e, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	if f == 0 {
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	g = f
a:
	l = g
e:
	n = l
f:
	if n == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = w + x
	y = 47
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(y)
	if l2 != 0 {
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = l2 + z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = p
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(A+p))) = uint8(q)
	m.StepsLeft = b
	return q
b:
	m.StepsLeft = b - 1
	s = Fn2618(m, c, h, l2+1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		n = s
		goto f
	}
d:
	m.StepsLeft = b
	return 0
c:
	l = e
	goto e
g:
	m.StepsLeft = b
	return 2
h:
	base.MemoryCopy(m, o+1, l1, l2)
	goto i
}
func Fn2673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	d := m.M
	var f, l, n, g, o, h, a int64
	var i, t, u, j, p, q, r, k, s, e, v, b int32
	f = 0
	if uint32(l1) <= uint32(l0) {
		goto c
	}
	i = l0 + 1
	if uint32(l1) <= uint32(i) {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if t != 48 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(d, uint32(i))))
	if u|32 != 120 {
		goto d
	}
	j = l0 + 2
	l = 16
	p = 10623488
e:
	q = 20
	if uint32(l1) <= uint32(j) {
		b = q
		a = f
		goto a
	}
	r = j
	k = q
	s = p
	n = l
f:
	e = r
	g = f
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l1) <= uint32(e) {
		b = k
		a = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	o = int64(*(*uint8)(unsafe.Add(d, uint32(s+v))))
	if o == 255 {
		goto h
	}
	h = n*g + o
	if uint64(h) < 4294967296 {
		e = e + 1
		g = h
		goto g
	}
	b = k
	a = h
a:
	*(*int64)(unsafe.Add(d, uint32(l2))) = a
	m.StepsLeft = c
	return b
c:
	b = 1
	a = f
	goto a
b:
	r = l0
	k = 0
	s = 10623232
	n = 10
	goto f
d:
	j = i
	l = 8
	p = 10632304
	goto e
h:
	b = 1
	a = 0
	goto a
}
func Fn2766(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, n, f, g, o, p, d, q, r, s, h, t int32
	var u, i, v, w, x, y, z, A, B, C int32
	_, _ = y, B
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(e-4)))
	f = 0
	g = e - 8
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	d = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, f, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&64 != 0 {
		goto e
	}
	h = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	m.StepsLeft = b - 1
	t = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b - 1
	i = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn4597(m, i, 8626918, 3, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn4602(m, x, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10696252
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	B = Fn4602(m, A, c)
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
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2762(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	h = 6
	goto f
}
func Fn2787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, r, h, s, c, t, u, i, j, v, k, l, n, o, w int32
	var d, x, y, p, z, A, e, B, q, C int32
	f = 0
	g = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != g {
		goto d
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	j = Fn708(m, c, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto c
	}
	k = 9
	l = c
	n = i
	o = 4
f:
	m.StepsLeft = b - 1
	Fn691(m, k, n, 0, o, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	x = m.T0[l4].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	Fn813(m, z, p, l2, l3, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if q&65280 == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
	goto b
d:
	h = 1
	m.StepsLeft = b - 1
	Fn690(m, h, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = g
		l = f
		n = f
		o = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	d = u
	goto c
}
func Fn2897(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, n, s, c, t, u, o, p, v, g, h, w, q, i, j int32
	var k, l, x, y, r, d, z, A, B, C, D int32
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == e {
		goto d
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto e
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn708(m, c, o)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto b
	}
	i = 9
	j = o
	k = c
	l = 4
c:
	m.StepsLeft = a - 1
	Fn691(m, i, j, 0, l, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	y = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h != 0 {
		goto g
	}
	r = 0
h:
	m.StepsLeft = a - 1
	d = Fn2890(m, g+16, y, r, h, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
j:
	m.StepsLeft = a
	return
d:
	n = 1
	m.StepsLeft = a - 1
	Fn690(m, n, -1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		i = n
		j = e
		k = e
		l = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	h = f - 1
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if w&8 == 0 {
		goto f
	}
	if h != 0 {
		goto k
	}
	q = 1
l:
	i = 10
	j = q
	k = c
	l = 0
	goto c
e:
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	g = u
	goto b
k:
	q = f
	goto l
g:
	r = l0 - -64
	goto h
i:
	A = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	B = Fn1327(m, d+16, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = B
	goto j
}
func Fn2982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, e, i, j, k, l, n, o, p, q, f, r, s, c int32
	var t, u, v, w, x int32
	_ = r
	d = *(*int32)(unsafe.Add(b, _consts[44]))
	if d != 0 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(b, _consts[45]))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn4614(m, 46097668)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4614(m, 46097804)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3202(m, 8558979)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3202(m, 8556461)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3202(m, 8556481)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1947(m, 46021476, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[46]))
	if f != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	r = Fn1309(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = -48
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4614(m, 46095916)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4614(m, 46095960)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4614(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(b, _consts[44]))
		m.StepsLeft = a - 1
		Fn23726(m, h)
		b = m.M
		a = m.StepsLeft
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn4614(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	Fn23726(m, j)
	b = m.M
	a = m.StepsLeft
	goto e
f:
	m.StepsLeft = a - 1
	Fn23726(m, f)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[46])) = 0
	goto g
i:
	t = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[47])))
	u = *(*int32)(unsafe.Add(b, uint32(t)+12))
	m.StepsLeft = a - 1
	Fn1395(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = c + 8
	goto h
}
func Fn3005(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, e, l, f, n, g, d, h, o, i, p, q int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	if c == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[49])) = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = g
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	if d == g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	i = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	if h&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
d:
	m.StepsLeft = b - 1
	Fn4698(m, 46101760)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn23726(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	m.StepsLeft = b - 1
	Fn23726(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn3034(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, t, b, u, g, h, v, i, j, w, x, f, k, l, n, o int32
	var p, q, r, y, s, z, A int32
	var d int64
	e = 0
	t = m.G0
	b = t - 96
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(c, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+64)) = d
	u = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = e
	g = 1
	if u != g {
		goto c
	}
	j = l0 + 48
	m.StepsLeft = a - 1
	w = Fn726(m, j, b+16, b - -64, b+12)
	c = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if f != 0 {
		goto e
	}
	k = 9
f:
	if f != 0 {
		goto g
	}
	l = 12
h:
	n = j
	o = k
	p = f
	q = 1
	r = l
i:
	m.StepsLeft = a - 1
	Fn691(m, o, q, p, r, n)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
j:
	m.G0 = b + 96
	m.StepsLeft = a
	return
d:
	s = *(*int32)(unsafe.Add(c, _consts[52]))
	if s != 0 {
		goto k
	}
b:
	m.StepsLeft = a - 1
	Fn727(m, b - -64)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
c:
	h = 1
	m.StepsLeft = a - 1
	Fn690(m, h, h)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		i = 0
		n = i
		o = g
		p = e
		q = e
		r = i
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	k = 2
	goto f
g:
	l = 0
	goto h
k:
	m.StepsLeft = a - 1
	Fn86(m, s, b - -64, 1155)
	c = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, g, v, w, o, e, j, k, x, h, p, f, y, l, n, q int32
	var r, c, i, z, A, s, d, B, C, D, E, F, G, t, H int32
	_, _ = C, E
	u = m.G0
	g = u - 16
	m.G0 = g
	if l3 == 2 {
		goto e
	}
	if l1 == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if G != 0 {
		goto f
	}
	t = l4
g:
	m.StepsLeft = b - 1
	Fn3040(m, l0, l1, l2, l3, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
d:
	m.G0 = g + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	v = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 775
	*(*int32)(unsafe.Add(a, _consts[54])) = v
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < j {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j <= 47 {
		goto h
	}
i:
	h = e + 16
	p = g + 12
	f = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = base.B2i32(y == 45)
	n = int32(*(*int8)(unsafe.Add(a, uint32(h+l))))
	if base.B2i32(n == 48)&base.B2i32(2 <= uint32(k)) != 0 {
		d = f
		goto a
	}
	q = k - l
	r = 10
	if base.B2i32(r < q)|base.B2i32(q == r)&base.B2i32(51 <= n) != 0 {
		d = f
		goto a
	}
	c = n - 48
	i = l + 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	if k == i {
		goto k
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	s = (A - 48) & 255
	if 9 < uint32(s) {
		d = f
		goto a
	}
	c = c*10 + s
	i = i + 1
	goto j
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	E = Fn4588(m, o, e, 46097200)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto d
h:
	if j != 45 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((x-58)&255) < 246 {
		goto c
	}
	goto i
l:
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	C = Fn4604(m, o, B, 46097200)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto d
a:
	goto l
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if z == 45 {
		goto m
	}
	if c < 0 {
		d = f
		goto a
	}
n:
	d = 1
	goto a
m:
	if c-1 < 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0 - c
	goto n
f:
	t = 46097200
	goto g
}
func Fn3107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, k, f, l, c, n, o, p, g, q, r, h, i, s int32
	j = l5
	d = *(*int32)(unsafe.Add(a, _consts[55]))
	if d == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if l1 != 0 {
		goto d
	}
	g = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if l3 != 0 {
		goto f
	}
	h = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s + 1
b:
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4982(m, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn23726(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	o = Fn5039(m, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = o
	goto e
f:
	m.StepsLeft = b - 1
	q = Fn5039(m, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = q
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	goto i
}
func Fn3136(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, e, s, f, g, t, u, c, v, w, x, y, h, i, j int32
	var k, l, n, o, z, p, A, q, B int32
	d = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != d {
		goto c
	}
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	m.StepsLeft = b - 1
	Fn691(m, l, o, 0, k, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn3101(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+104))
	m.StepsLeft = b - 1
	Fn3104(m, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if q == -1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	m.StepsLeft = b
	return
c:
	e = 1
	m.StepsLeft = b - 1
	Fn690(m, e, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[57]))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = b - 1
	Fn697(m, 1, 8726504, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
}
func Fn3141(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, c, g, h, o, e, p, q, i, j, r, s, t, k, l int32
	var f, u int32
	d = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		goto a
	}
	e = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch p - 1 {
	case 0:
		i = d
		goto b
	default:
	case 3:
		goto f
	}
	j = 1
	m.StepsLeft = b - 1
	r = Fn715(m, e, c+12, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r == 0 {
		k = 9
		l = e
		f = j
		goto d
	}
a:
	t = *(*int32)(unsafe.Add(a, _consts[58]))
	if t == -1 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 63
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn691(m, k, f, 0, f, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	goto i
e:
	h = 1
	m.StepsLeft = b - 1
	Fn690(m, 0, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		k = h
		l = 0
		f = d
		goto d
	}
c:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	i = q
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[58])) = 63
	goto h
}
func Fn3223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	a := m.M
	var cC, cK, c5, cD, cL, cM, aq, c6, c7, c8, c9, b, cN, g, i, ar int32
	var cE, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, ca, j, k, cb, l, cc, n, o, p, q, r int32
	var s, t, u, v, w, aM, x, y, cd, z, ce, A, cf, B, C, D int32
	var E, F, G, H, I, J, K, L, aN, cg, cO, aO, aP, ch, aQ, aR int32
	var ci, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, d, cj int32
	var a5, ck, a6, cl, a7, cm, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var cn, cF, cP, cQ, cR, cS, cT, cU, cG, bi, da, db, dc, dd, c, cV int32
	var h, N, bj, cH, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, co, O, P, cp, Q, cq, R, S int32
	var T, U, V, W, X, Y, Z, aa, bE, ab, ac, cr, ad, cs, ae, ct int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, bF, cu, cW, bG, bH int32
	var cv, bI, bJ, cw, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, e, cx, bX, cy, bY, cz, bZ, cA, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, cB, cI, cX, cY, cZ, c0, c1, c2, c3, c4, cJ int32
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = (cC + l2) & 536870911
	*(*int32)(unsafe.Add(a, uint32(l0))) = cK
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c5 + base.B2i32(uint32(cK) < uint32(cC)) + int32(uint32(l2)>>29)
	cD = cC & 63
	if cD != 0 {
		goto b
	}
	cG = l1
	bi = l2
c:
	if uint32(bi) < 64 {
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = cG
	cV = bi & -64
	h = dc
	N = db
	bj = da
	cH = dd
e:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bk
	bl = 4
	bm = *(*int32)(unsafe.Add(a, uint32(c+bl)))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bn
	bo = 12
	bp = *(*int32)(unsafe.Add(a, uint32(c+bo)))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bp
	bq = 16
	br = *(*int32)(unsafe.Add(a, uint32(c+bq)))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = br
	bs = 20
	bt = *(*int32)(unsafe.Add(a, uint32(c+bs)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c+36)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c+48)))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c+56)))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c+60)))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bD
	co = 7
	O = base.I32_rotl(bk+(cH+(h&(N^bj)^bj))-680876936, co) + h
	P = base.I32_rotl(bj+bm+(O&(h^N)^N)-389564586, bo) + O
	cp = 17
	Q = base.I32_rotl(N+bn+(P&(O^h)^h)+606105819, cp) + P
	cq = 22
	R = base.I32_rotl(h+bp+(Q&(O^P)^O)-1044525330, cq) + Q
	S = base.I32_rotl(O+br+(R&(P^Q)^P)-176418897, co) + R
	T = base.I32_rotl(P+bt+(S&(R^Q)^Q)+1200080426, bo) + S
	U = base.I32_rotl(bu+Q+(T&(R^S)^R)-1473231341, cp) + T
	V = base.I32_rotl(R+bv+(U&(S^T)^S)-45705983, cq) + U
	W = base.I32_rotl(S+bw+(V&(T^U)^T)+1770035416, co) + V
	X = base.I32_rotl(T+bx+(W&(V^U)^U)-1958414417, bo) + W
	Y = base.I32_rotl(by+U+(X&(V^W)^V)-42063, cp) + X
	Z = base.I32_rotl(V+bz+(Y&(W^X)^W)-1990404162, cq) + Y
	aa = base.I32_rotl(W+bA+(Z&(X^Y)^X)+1804603682, co) + Z
	bE = base.I32_rotl(X+bB+(aa&(Z^Y)^Y)-40341101, bo) + aa
	ab = base.I32_rotl(bC+Y+(bE&(Z^aa)^Z)-1502002290, cp) + bE
	ac = base.I32_rotl(Z+bD+(ab&(aa^bE)^aa)+1236535329, cq) + ab
	cr = 5
	ad = base.I32_rotl(aa+bm+((ac^ab)&bE^ab)-165796510, cr) + ac
	cs = 9
	ae = base.I32_rotl(bE+bu+((ad^ac)&ab^ac)-1069501632, cs) + ad
	ct = 14
	af = base.I32_rotl(bz+ab+((ae^ad)&ac^ad)+643717713, ct) + ae
	ag = base.I32_rotl(ac+bk+((ae^af)&ad^ae)-373897302, bs) + af
	ah = base.I32_rotl(ad+bt+((ag^af)&ae^af)-701558691, cr) + ag
	ai = base.I32_rotl(ae+by+((ah^ag)&af^ag)+38016083, cs) + ah
	aj = base.I32_rotl(bD+af+((ai^ah)&ag^ah)-660478335, ct) + ai
	ak = base.I32_rotl(ag+br+((ai^aj)&ah^ai)-405537848, bs) + aj
	al = base.I32_rotl(ah+bx+((ak^aj)&ai^aj)+568446438, cr) + ak
	am = base.I32_rotl(ai+bC+((al^ak)&aj^ak)-1019803690, cs) + al
	an = base.I32_rotl(bp+aj+((am^al)&ak^al)-187363961, ct) + am
	ao = base.I32_rotl(ak+bw+((am^an)&al^am)+1163531501, bs) + an
	ap = base.I32_rotl(al+bB+((ao^an)&am^an)-1444681467, cr) + ao
	bF = base.I32_rotl(am+bn+((ap^ao)&an^ao)-51403784, cs) + ap
	cu = base.I32_rotl(bv+an+((bF^ap)&ao^ap)+1735328473, ct) + bF
	cW = bF ^ cu
	bG = base.I32_rotl(ao+bA+(ap&cW^bF)-1926607734, bs) + cu
	bH = base.I32_rotl(ap+bt+(cW^bG)-378558, bl) + bG
	cv = 11
	bI = base.I32_rotl(bF+bw+(bG^cu^bH)-2022574463, cv) + bH
	bJ = base.I32_rotl(bz+cu+(bH^bG^bI)+1839030562, bq) + bI
	cw = 23
	bK = base.I32_rotl(bG+bC+(bH^bI^bJ)-35309556, cw) + bJ
	bL = base.I32_rotl(bH+bm+(bK^(bI^bJ))-1530992060, bl) + bK
	bM = base.I32_rotl(bI+br+(bK^bJ^bL)+1272893353, cv) + bL
	bN = base.I32_rotl(bv+bJ+(bL^bK^bM)-155497632, bq) + bM
	bO = base.I32_rotl(bK+by+(bL^bM^bN)-1094730640, cw) + bN
	bP = base.I32_rotl(bL+bB+(bO^(bM^bN))+681279174, bl) + bO
	bQ = base.I32_rotl(bM+bk+(bO^bN^bP)-358537222, cv) + bP
	bR = base.I32_rotl(bp+bN+(bP^bO^bQ)-722521979, bq) + bQ
	bS = base.I32_rotl(bO+bu+(bP^bQ^bR)+76029189, cw) + bR
	bT = base.I32_rotl(bP+bx+(bS^(bQ^bR))-640364487, bl) + bS
	bU = base.I32_rotl(bQ+bA+(bS^bR^bT)-421815835, cv) + bT
	bV = base.I32_rotl(bD+bR+(bT^bS^bU)+530742520, bq) + bU
	bW = base.I32_rotl(bS+bn+(bT^bU^bV)-995338651, cw) + bV
	e = -1
	cx = 6
	bX = base.I32_rotl(bT+bk+(bW|(bU^e)^bV)-198630844, cx) + bW
	cy = 10
	bY = base.I32_rotl(bU+bv+(bX|(bV^e)^bW)+1126891415, cy) + bX
	cz = 15
	bZ = base.I32_rotl(bC+bV+(bY|(bW^e)^bX)-1416354905, cz) + bY
	cA = 21
	b0 = base.I32_rotl(bW+bt+(bZ|(bX^e)^bY)-57434055, cA) + bZ
	b1 = base.I32_rotl(bX+bA+(b0|(bY^e)^bZ)+1700485571, cx) + b0
	b2 = base.I32_rotl(bY+bp+(b1|(bZ^e)^b0)-1894986606, cy) + b1
	b3 = base.I32_rotl(by+bZ+(b2|(b0^e)^b1)-1051523, cz) + b2
	b4 = base.I32_rotl(b0+bm+(b3|(b1^e)^b2)-2054922799, cA) + b3
	b5 = base.I32_rotl(b1+bw+(b4|(b2^e)^b3)+1873313359, cx) + b4
	b6 = base.I32_rotl(b2+bD+(b5|(b3^e)^b4)-30611744, cy) + b5
	b7 = base.I32_rotl(bu+b3+(b6|(b4^e)^b5)-1560198380, cz) + b6
	b8 = base.I32_rotl(b4+bB+(b7|(b5^e)^b6)+1309151649, cA) + b7
	b9 = base.I32_rotl(b5+br+(b8|(b6^e)^b7)-145523070, cx) + b8
	cB = base.I32_rotl(b6+bz+(b9|(b7^e)^b8)-1120210379, cy) + b9
	cI = base.I32_rotl(bn+b7+(cB|(b8^e)^b9)+718787259, cz) + cB
	cX = h + cI + base.I32_rotl(b8+bx+(cI|(b9^e)^cB)-343485551, cA)
	cY = cI + N
	cZ = cB + bj
	c0 = b9 + cH
	c1 = -64
	c2 = c - c1
	c3 = cV + c1
	if c3 != 0 {
		c = c2
		cV = c3
		h = cX
		N = cY
		bj = cZ
		cH = c0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cZ
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c0
	c4 = c2
	cJ = bi & 63
f:
	if cJ == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+24, c4, cJ)
a:
	m.StepsLeft = f
	return
b:
	cL = l0 + 24
	cM = cL + cD
	aq = 64 - cD
	if uint32(l2) < uint32(aq) {
		goto g
	}
	if aq != 0 {
		goto h
	}
i:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = cL
	cN = 64
	g = c8
	i = c7
	ar = c6
	cE = c9
j:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = as
	at = 4
	au = *(*int32)(unsafe.Add(a, uint32(b+at)))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = au
	av = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = av
	aw = 12
	ax = *(*int32)(unsafe.Add(a, uint32(b+aw)))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ax
	ay = 16
	az = *(*int32)(unsafe.Add(a, uint32(b+ay)))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = az
	aA = 20
	aB = *(*int32)(unsafe.Add(a, uint32(b+aA)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b+24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(b+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b+56)))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b+60)))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = aL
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
	cO = aN ^ cg
	aO = base.I32_rotl(K+aI+(L&cO^aN)-1926607734, aA) + cg
	aP = base.I32_rotl(L+aB+(cO^aO)-378558, at) + aO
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
	cP = g + cF + base.I32_rotl(bg+aF+(cF|(bh^d)^cn)-343485551, cm)
	cQ = cF + i
	cR = cn + ar
	cS = bh + cE
	cT = -64
	cU = cN + cT
	if cU != 0 {
		b = b - cT
		cN = cU
		g = cP
		i = cQ
		ar = cR
		cE = cS
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cR
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cS
	cG = l1 + aq
	bi = l2 - aq
	goto c
g:
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, cM, l1, l2)
	m.StepsLeft = f
	return
h:
	base.MemoryCopy(m, cM, l1, aq)
	goto i
d:
	c4 = cG
	cJ = bi
	goto f
}
func Fn3273(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, j, B, c, f, s, e, k, t, C, u, l, v, g, h int32
	var D, w, E, F, x, n, y, o, d, p, G, H, I, J, K, i int32
	var z, A int32
	var L, N int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+60))
	if r != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = *(*int32)(unsafe.Add(a, uint32(q)+80))
	c = l0 + 48
	f = B
	s = r << 2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k+(t|C)<<2)))
	if u == -1 {
		goto a
	}
	l = u + k
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == e {
		o = l
		goto b
	}
	g = l
	h = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(D != t) != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w != E {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn23700(m, h+16, e+16, w)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		o = g
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == -1 {
		goto a
	}
	n = x + k
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != e {
		g = n
		h = y
		goto h
	}
	o = n
b:
	d = o
i:
	if d != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	J = Fn4590(m, j, I, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto k
	}
	i = J
d:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	z = 4
	A = s - z
	if A != 0 {
		c = c + 16
		f = f + z
		s = A
		goto g
	}
	goto f
a:
	d = 0
	goto i
j:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G != 12 {
		N = *(*int64)(unsafe.Add(a, uint32(d)+4))
		*(*int64)(unsafe.Add(a, uint32(c+4))) = N
		*(*int32)(unsafe.Add(a, uint32(c))) = p
		i = d
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(p)))
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = H
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	i = d
	goto d
k:
	m.StepsLeft = b
	return
}
func Fn3293(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, d, l, n, e, o, p, f, q, g, r, h, s, i int32
	var t int32
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	d = Fn3244(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3279(m, l0, k-20, l1, c+28, c+24)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	e = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	o = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = o
	m.StepsLeft = a - 1
	Fn4523(m, 8765828, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if f&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	g = q - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if h&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	i = s - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = i
	if i != 0 {
		goto c
	}
	if h&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn23726(m, e)
	b = m.M
	a = m.StepsLeft
	goto b
e:
	m.StepsLeft = a - 1
	Fn23726(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn3328(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, f, l, g, d, i, n, j, k, o, e, p, q, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h&1 == 0 {
		goto b
	}
	c = h & -2
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f == 1 {
		goto c
	}
	g = c + 8
	d = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = d + 4
	if uint32(g+f<<2) <= uint32(d) {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	if l1 != n {
		d = i
		goto d
	}
e:
	j = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	k = 4
	o = *(*int32)(unsafe.Add(b, uint32(g+j<<2)))
	*(*int32)(unsafe.Add(b, uint32(i-k))) = o
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if uint32(e) < uint32(k) {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if p != e<<2 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e << 1
	m.StepsLeft = a - 1
	q = Fn5031(m, c, e<<3+8)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = q | 1
a:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = 0
		m.StepsLeft = a
		return
	}
f:
	m.StepsLeft = a
	return
}
func Fn3428(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, n, o, p, c, q, r, g, s, h, i, t, j, u int32
	var k, l, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e != n {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn4760(m, d, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = o
a:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if q != 0 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if c != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	v = Fn3344(m, l0, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return v
	}
c:
	m.StepsLeft = b
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return r
b:
	m.StepsLeft = b
	return k
h:
	if c == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if u == 1 {
		l = j
		goto g
	}
	k = j
	goto b
e:
	if g == 34 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto j
	}
	h = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = h
	m.StepsLeft = b
	return l1 + 28
j:
	h = 3
	goto k
f:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3434(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, n, o, p, c, q, r, g, s, h, i, t, j, u int32
	var k, l, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e != n {
		c = 1
		goto a
	}
	if uint32(e) < 4 {
		c = 0
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn4760(m, d, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = o ^ 1
a:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if q != 0 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if c != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	v = Fn3344(m, l0, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return v
	}
c:
	m.StepsLeft = b
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return r
b:
	m.StepsLeft = b
	return k
h:
	if c == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if u == 1 {
		l = j
		goto g
	}
	k = j
	goto b
e:
	if g == 34 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto j
	}
	h = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = h
	m.StepsLeft = b
	return l1 + 28
j:
	h = 3
	goto k
f:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3778(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, e, o, p, f, h, i, q, g, r, s, c, j, t, u int32
	var v, w, x, k, y, z, A, l, B, C int32
	_ = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e != 6 {
		goto d
	}
	i = d
e:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	c = 0
	j = q
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if t&10 != 0 {
		goto g
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if u&16 == 0 {
		goto h
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = x
i:
	m.StepsLeft = b - 1
	Fn4611(m, k, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return C + 28
j:
	m.StepsLeft = b - 1
	g = Fn4720(m, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		c = g
		j = g
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
d:
	if e == 0 {
		goto k
	}
	f = d
	h = e
l:
	if h&255 != 6 {
		goto j
	}
	i = f
	goto e
k:
	m.StepsLeft = b - 1
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
		f = 46101488
		h = p
		goto l
	}
a:
	m.StepsLeft = b
	return 0
g:
	k = 46101656
	goto i
h:
	m.StepsLeft = b - 1
	v = Fn3272(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3836(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 12 {
		goto d
	}
	h = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3833(m, h, l0+p, 8, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4697(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3857(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 12 {
		goto d
	}
	h = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3854(m, h, l0+p, 8, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4697(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3937(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 12 {
		goto d
	}
	h = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3935(m, h, l0+p, 8, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4697(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn4109(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, e, n, b, o, d, p, q, f, r, s, g, h, t, i, j int32
	var k int32
	var u, v int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n == 12 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+i))) = v
	j = t
	k = i
b:
	*(*int32)(unsafe.Add(a, uint32(l0+k)+8)) = j
	m.StepsLeft = c
	return l1 + 28
a:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o != 10 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	g = s
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+h))) = g
	j = 778
	k = h
	goto b
c:
	m.StepsLeft = c - 1
	d = Fn5006(m)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
		u = *(*int64)(unsafe.Add(a, uint32(b)))
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		g = d
		goto d
	}
	m.StepsLeft = c
	return 0
}
func Fn4110(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, g, e, k, h, l, n, d, o, p, f, q, i int32
	var r int64
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g != 10 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l + 1
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	f = n
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	m.StepsLeft = c
	return l1 + 28
c:
	m.StepsLeft = c - 1
	d = Fn5006(m)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	f = d
	goto a
b:
	if g != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	e = Fn5006(m)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
		f = e
		goto a
	}
d:
	m.StepsLeft = c
	return 0
}
func Fn4139(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, e, l, n, f, g, o, p, h, i, q, r, c, j, s int32
	var t int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + k
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if uint32(e) < 2 {
		goto b
	}
	if e == 10 {
		goto c
	}
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 34 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if o != 1 {
		c = g
		goto a
	}
	j = g
f:
	m.StepsLeft = b - 1
	s = Fn3344(m, l0, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	m.StepsLeft = b
	return s
h:
	m.StepsLeft = b
	return l1 + 56
a:
	m.StepsLeft = b
	return c
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if h == 34 {
		goto h
	}
	if h == 18 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	c = l1 + 28
	goto a
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if n == 1 {
		goto b
	}
	goto d
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
e:
	if f != 18 {
		goto j
	}
	m.StepsLeft = b
	return l1 + 56
i:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if q == 1 {
		j = i
		goto f
	}
	c = i
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn4232(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, t, c, u, v, g, w, x, e, y, z, l, n, A, o int32
	var h, B, C, D, E, p, f, F, G, i, j, H, k, I, q, J int32
	var r, K, L, N int32
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 8 {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 10 {
		goto g
	}
	o = c
	h = l
h:
	switch h {
	case 0:
		p = 8615200
		goto b
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 8:
		goto k
	}
	m.StepsLeft = b - 1
	E = Fn686(m, h)
	a = m.M
	b = m.StepsLeft
	f = E
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4523(m, 8595673, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + G
	j = 0
d:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if I == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4697(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return N + 28
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + v
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y&64 != 0 {
		i = g
		j = 6
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	i = g
	j = 262
	goto d
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	h = A
	goto h
b:
	f = p
	goto a
j:
	p = 8660671
	goto b
i:
	f = 8674610
	goto a
k:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = D + 16
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn4239(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, l, n, o, p, q, c, r, s, f, t, g, h, u, i int32
	var v, j, k, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l == 7 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4241(m, d, e, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
d:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if r != 0 {
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 18 {
		goto f
	}
	if c != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if u != 1 {
		j = h
		goto b
	}
	k = h
h:
	m.StepsLeft = b - 1
	w = Fn3344(m, l0, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return w
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	o = Fn4240(m, n, e, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		c = o
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
b:
	m.StepsLeft = b
	return j
i:
	if c == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if v == 1 {
		k = i
		goto h
	}
	j = i
	goto b
f:
	if f == 34 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	g = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = g
	m.StepsLeft = b
	return l1 + 28
k:
	g = 3
	goto l
g:
	m.StepsLeft = b
	return l1 + 56
j:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4252(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, e, f, o, p, q, c, r, s, g, t, h, i, u, j int32
	var v, k, l, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e != o {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn4760(m, d, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = p
a:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if r != 0 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if c != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if u != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	w = Fn3344(m, l0, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = b
		return w
	}
c:
	m.StepsLeft = b
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
b:
	m.StepsLeft = b
	return k
h:
	if c == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if v == 1 {
		l = j
		goto g
	}
	k = j
	goto b
e:
	if g == 34 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto j
	}
	h = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = h
	m.StepsLeft = b
	return l1 + 28
j:
	h = 3
	goto k
f:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4522(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, r, s, H, t, d, I, J, K, L, g, N, O, h, i int32
	var P, u, j, k, l, v, w, x, n, y, o, z, Q, A, B, R int32
	var C, e, S, T, U, V, p, W, D, E, X, F, f, Y, Z, aa int32
	var ab, q, ac int32
	G = m.G0
	c = G - 48
	m.G0 = c
	switch l2 - 3 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if D == 10 {
		goto j
	}
	F = l1
	f = D
k:
	if f == 0 {
		goto l
	}
	if f == 8 {
		goto m
	}
	m.StepsLeft = b - 1
	ab = Fn686(m, f)
	a = m.M
	b = m.StepsLeft
	q = ab
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn4523(m, 8828324, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(O)+120))
	if h != l0 {
		goto n
	}
o:
	z = 0
	m.StepsLeft = b - 1
	Fn4521(m, z, 8473742, z)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r == 10 {
		goto p
	}
	t = l1
	d = r
q:
	if d == 0 {
		goto r
	}
	if d == 8 {
		goto s
	}
	m.StepsLeft = b - 1
	L = Fn686(m, d)
	a = m.M
	b = m.StepsLeft
	g = L
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4523(m, 8390893, c+16)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	t = s + 8
	d = H
	goto q
r:
	g = 8615200
	goto d
s:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g = K + 16
	goto d
a:
	m.StepsLeft = b
	return
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A == 10 {
		goto t
	}
	C = l1
	e = A
u:
	if e == 0 {
		goto v
	}
	if e == 8 {
		goto w
	}
	m.StepsLeft = b - 1
	V = Fn686(m, e)
	a = m.M
	b = m.StepsLeft
	p = V
f:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	m.StepsLeft = b - 1
	Fn4523(m, 8828286, c+32)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != P {
		goto e
	}
	u = 16
	j = 0
	if i == j {
		o = j
		goto g
	}
	k = l0 + u
	l = h + u
	v = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if w == x {
		goto y
	}
	o = w - x
g:
	if o != 0 {
		goto e
	}
	goto o
y:
	n = 1
	y = v - n
	if y != 0 {
		k = k + n
		l = l + n
		v = y
		goto x
	}
	o = j
	goto g
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	e = R
	goto u
v:
	p = 8615200
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	p = U + 16
	goto f
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	F = E + 8
	f = X
	goto k
l:
	q = 8615200
	goto c
m:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	q = aa + 16
	goto c
}
func Fn4574(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, n, h, o, p, q, r, s, e, i, j, t, c, f, d int32
	var u, k, v, w, x int32
	var y int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = l<<4 | 8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if o&128 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn5030(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
c:
	i = n<<2 + h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -2
	*(*int64)(unsafe.Add(a, uint32(e))) = -1
	j = e + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t | 20
	c = j
	f = 0
	d = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(f) < uint32(u) {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if w&128 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4982(m, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	p = Fn4980(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		e = p
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	k = 8
	v = *(*int32)(unsafe.Add(a, uint32(d+k)))
	*(*int32)(unsafe.Add(a, uint32(c+k))) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	c = c + 16
	f = f + 1
	d = d + 24
	goto d
f:
	m.StepsLeft = b - 1
	Fn23726(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn4646(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, k, e, l, n, f, o, g, p, q, r, s int32
	var t int32
	_, _, _ = l, q, s
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i | 128
	m.StepsLeft = b - 1
	d = Fn4606(m, 46102664, int32(uint32(l0)>>3))
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k == 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e&3 == 2 {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4555(m, f, g, g, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	q = Fn4601(m, f, e, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	s = Fn4601(m, f, l1, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = f | 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	l = Fn4601(m, e&-4, l1, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4688(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, g, l, e, n, o, f, p, c, q, h, r, i, j, s int32
	var t int32
	_ = s
	d = *(*int32)(unsafe.Add(a, _consts[61]))
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[64]))
	n = *(*int32)(unsafe.Add(a, _consts[65]))
	if e != n {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4682(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[64]))
	p = *(*int32)(unsafe.Add(a, _consts[65]))
	if f == p {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = f + 1
	c = f
a:
	q = *(*int32)(unsafe.Add(a, _consts[62]))
	h = 2
	*(*int32)(unsafe.Add(a, uint32(q+c<<(uint(h)%32)))) = l0 | h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 524288
	if uint32(i) <= uint32(c) {
		goto f
	}
	j = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r&1023 | j<<10
	s = 46100976
	t = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = t + 1
e:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, _consts[62]))
	g = 2
	l = *(*int32)(unsafe.Add(a, uint32(k+d<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, _consts[61])) = int32(uint32(l) >> (uint(g) % 32))
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[64])) = e + 1
	c = e
	goto a
d:
	m.StepsLeft = b
	return
f:
	j = c&524287 | i
	goto g
}
func Fn4695(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, g, k, e, l, n, f, o, c, p, q, h, i, r, s int32
	_ = r
	d = *(*int32)(unsafe.Add(a, _consts[61]))
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[64]))
	l = *(*int32)(unsafe.Add(a, _consts[65]))
	if e != l {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4682(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[64]))
	o = *(*int32)(unsafe.Add(a, _consts[65]))
	if f == o {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = f + 1
	c = f
a:
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(p+c<<2))) = l0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 524288
	if uint32(h) <= uint32(c) {
		goto f
	}
	i = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q&-1073740801 + i<<10
	r = 46100976
	s = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = s + 1
e:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, _consts[62]))
	g = 2
	k = *(*int32)(unsafe.Add(a, uint32(j+d<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, _consts[61])) = int32(uint32(k) >> (uint(g) % 32))
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[64])) = e + 1
	c = e
	goto a
d:
	m.StepsLeft = b
	return
f:
	i = c&524287 | h
	goto g
}
func Fn4737(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, g, h, d, n, o, p, q, r, s, t, u, v int32
	var w, e, x int32
	var f, y, i float64
	c = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch j - 3 {
	case 0:
		goto a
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
	default:
	}
k:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a
	return 1
a:
	goto l
j:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	c = x + 8
	goto c
b:
	m.StepsLeft = a
	return e
i:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+8))
	e = base.B2i32(w != 0)
	goto b
h:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+20))
	s = *(*int32)(unsafe.Add(b, uint32(r)+72))
	if s == 17 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn4738(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto m
	}
	m.StepsLeft = a
	return t
g:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+24))
	m.StepsLeft = a
	return base.B2i32(p != 0)
f:
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if 1 < uint32(h) {
		goto a
	}
	d = 0
	if h == d {
		e = d
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if n == 48 {
		e = d
		goto b
	}
	goto a
e:
	f = *(*float64)(unsafe.Add(b, uint32(c)))
	if base.F64_ne(f, f) != 0 {
		goto n
	}
	i = f
o:
	if base.F64_ne(i, float64(0)) != 0 {
		goto a
	}
	goto k
d:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a
	return base.B2i32(k != 0)
n:
	m.StepsLeft = a - 1
	Fn4714(m, 18)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		y = *(*float64)(unsafe.Add(b, uint32(c)))
		i = y
		goto o
	}
m:
	m.StepsLeft = a
	return 0
}
func Fn4914(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f, g, h, i, j, k int32
	_ = j
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0
	m.StepsLeft = a - 1
	e = Fn4863(m, b+12)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+12))
	m.StepsLeft = a - 1
	h = Fn4781(m, g, 0)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = h
	m.StepsLeft = a - 1
	j = Fn4863(m, b+8)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = b + 16
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn4941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[14]))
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
	x = Fn432(m, 46101340, b+4)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 46101340
	k = *(*int32)(unsafe.Add(a, _consts[66]))
	if k <= 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, _consts[67]))
	B = *(*int32)(unsafe.Add(a, _consts[68]))
	l = A + B*(k-1)
i:
	m.G0 = b + 32
	m.StepsLeft = c
	return l
b:
	m.StepsLeft = c - 1
	r = Fn4830(m, e)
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
	u = Fn4830(m, h)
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
	Fn24000(m, l0, b+j, j)
	a = m.M
	c = m.StepsLeft
	goto g
h:
	l = 0
	goto i
}
func Fn4973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, d, p, q, r, e, f, s, t, u, g, h int32
	var i, v, w, x, j int32
	m.StepsLeft = b - 1
	c = Fn4829(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	o = 55
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(o)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(d)
	if d == 1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
b:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(e)
	f = l2 + 8
	if e == 1 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	g = u
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(h)
	i = l0 + 8
	if h == 1 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	j = x
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	n = 54
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(n)
	goto b
d:
	m.StepsLeft = b - 1
	p = Fn4830(m, l0+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	goto b
e:
	m.StepsLeft = b - 1
	s = Fn4830(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
	goto f
g:
	m.StepsLeft = b - 1
	v = Fn4830(m, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
	goto h
}
func Fn5086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, c, l, n, f, i, g, j, o, d, p, q, h, r, s int32
	e = 0
	if l1 == e {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	if l2 < 0 {
		goto f
	}
	if l0 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	f = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	if l2^2147483647 < f {
		goto a
	}
	i = 0
	if i < f {
		goto h
	}
	g = i
i:
	j = g + l2
	o = *(*int32)(unsafe.Add(b, _consts[71]))
	m.StepsLeft = a - 1
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, j+1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	if l2 != 0 {
		goto j
	}
k:
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(d+j))) = uint8(q)
	h = d
c:
	m.StepsLeft = a
	return h
d:
	m.StepsLeft = a
	return l0
e:
	m.StepsLeft = a
	return l0
a:
	r = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
f:
	if l0 == 0 {
		h = e
		goto c
	}
	goto a
g:
	k = *(*int32)(unsafe.Add(b, _consts[70]))
	m.StepsLeft = a - 1
	c = m.T0[k].(func(*base.Module, int32) int32)(m, l2+1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c == 0 {
		h = e
		goto c
	}
	if l2 != 0 {
		goto l
	}
m:
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c+l2))) = uint8(n)
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
l:
	base.MemoryCopy(m, c, l1, l2)
	goto m
h:
	g = f
	goto i
j:
	base.MemoryCopy(m, d+g, l1, l2)
	goto k
}
func Fn5127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, k, h, i, l, n, o, p, q, r, g, f, s int32
	var d int64
	e = 0
	if base.B2i32(l3 == e)|(base.B2i32(l0 == e)|base.B2i32(l1 == e)) != 0 {
		g = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	c = m.T0[j].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	m.StepsLeft = b - 1
	i = Fn5074(m, l3)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	if i == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn5128(m, l0, l1, l2, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 0 {
		goto e
	}
	if l2 != 0 {
		g = l2
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = r
b:
	m.StepsLeft = b
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	f = 0
	m.StepsLeft = b - 1
	Fn5532(m, f, f, f, 14, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn5114(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = b - 1
	Fn5114(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn5204(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, o, e, D, p, q, f, h, E, i, r, s, t, u, v int32
	var w, d, j, F, k, x, y, z, A, G, H, I, g, B, J, K int32
	var L, N, O, l, n int32
	C = m.G0
	c = C - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if D == 47 {
		goto k
	}
	if l0 == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A != 0 {
		goto l
	}
	g = o
m:
	if g != e {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	n = 0
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return n
k:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + p
	q = c + 12
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	E = Fn5206(m, l0, f)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto a
	}
	i = h - 33
	if 31 < uint32(i) {
		goto b
	}
	if int32(1)<<(uint(i)%32)&-1778380823 != 0 {
		goto a
	}
	if i != 4 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((r-48)&255) < 10 {
		goto g
	}
	switch r - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto g
	default:
	}
b:
	z = 0
o:
	if z == 0 {
		goto j
	}
	n = p
	goto f
a:
	t = 0
	if h == t {
		goto b
	}
	u = f
	v = h
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 37 {
		goto q
	}
	w = 1
r:
	d = u + w
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	m.StepsLeft = b - 1
	F = Fn5206(m, l0, d)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto c
	}
	k = j - 33
	if 31 < uint32(k) {
		goto d
	}
	if int32(1)<<(uint(k)%32)&-1778380823 != 0 {
		goto c
	}
	if k != 4 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((x-48)&255) < 10 {
		goto h
	}
	switch x - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto h
	default:
	}
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	z = 0
	goto o
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((s-48)&255) < 10 {
		goto a
	}
	switch s - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto a
	default:
		goto b
	}
q:
	w = 3
	goto r
c:
	if t != j {
		u = d
		v = j
		goto p
	}
	goto d
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32((y-48)&255) < 10 {
		goto c
	}
	switch y - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto c
	default:
		goto d
	}
l:
	G = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(l1)))
		g = I
		goto m
	}
i:
	m.StepsLeft = b
	return 0
n:
	B = e - g
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if J&2 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	N = Fn5208(m, g, B)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto i
	}
	l = N
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if l != 0 {
		goto e
	}
	n = -1
	goto f
s:
	m.StepsLeft = b - 1
	K = Fn5073(m, g, B)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	l = K
	goto t
}
func Fn5239(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, R, h, S, d, T, U, V, W, X, Y, e, f, c, Z, aa int32
	var q, r, s, t, ab, u, v, w, ac, n, ad, x, y, z, ae, A int32
	var B, C, af, j, i, D, E, F, G, ag, H, I, J, ah, k, l int32
	var ai, aj, K, L, N, ak, O, P, Q, al, o, g int32
	p = 0
	R = m.G0
	h = R - 16
	m.G0 = h
	if l0 == p {
		g = p
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if S == 0 {
		goto q
	}
r:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Z != 1 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if aa == 2 {
		goto s
	}
	if c == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if x == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+48))
	if y == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	z = Fn5160(m, y, l1)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		j = z
		goto j
	}
i:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ae == 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+48))
	if B == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	C = Fn5160(m, B, l1)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		j = C
		goto j
	}
c:
	m.StepsLeft = b - 1
	af = Fn5224(m, l1)
	a = m.M
	b = m.StepsLeft
	j = af
j:
	if j != 0 {
		g = j
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = D
	if i == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if E == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+48))
	if F == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	G = Fn5160(m, F, l1)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		k = G
		goto l
	}
k:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if ag == 1 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if H == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if I == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	J = Fn5160(m, I, l1)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		k = J
		goto l
	}
d:
	m.StepsLeft = b - 1
	ah = Fn5224(m, l1)
	a = m.M
	b = m.StepsLeft
	k = ah
l:
	if k != 0 {
		goto t
	}
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = 1
	g = k
b:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
q:
	d = 0
	if l1 == d {
		e = d
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch T - 97 {
	case 0:
		goto v
	default:
		e = d
	case 6:
		goto w
	case 11:
		goto x
	case 16:
		goto y
	}
a:
	f = e
e:
	if f != 0 {
		g = f
		goto b
	}
	goto r
y:
	m.StepsLeft = b - 1
	Y = Fn5077(m, l1, 8434555)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		e = d
		goto a
	}
	e = 45599808
	goto a
v:
	m.StepsLeft = b - 1
	W = Fn5077(m, l1, 8557873)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	X = Fn5077(m, l1, 8485571)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		e = d
		goto a
	}
	f = 45599728
	goto e
w:
	m.StepsLeft = b - 1
	V = Fn5077(m, l1, 8452363)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		e = d
		goto a
	}
	f = 45599568
	goto e
x:
	m.StepsLeft = b - 1
	U = Fn5077(m, l1, 8448115)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		e = d
		goto a
	}
	f = 45599488
	goto e
z:
	f = 45599648
	goto e
h:
	if c == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if K == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if L == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	N = Fn5160(m, L, l1)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		o = N
		goto n
	}
m:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ak == 1 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if O == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+48))
	if P == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Q = Fn5160(m, P, l1)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		o = Q
		goto n
	}
f:
	m.StepsLeft = b - 1
	al = Fn5224(m, l1)
	a = m.M
	b = m.StepsLeft
	o = al
n:
	g = o
	goto b
s:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	if c == q {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if r == 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if s == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	t = Fn5160(m, s, l1)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		n = t
		goto p
	}
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ab == 1 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if u == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if v == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	w = Fn5160(m, v, l1)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		n = w
		goto p
	}
g:
	m.StepsLeft = b - 1
	ac = Fn5224(m, l1)
	a = m.M
	b = m.StepsLeft
	n = ac
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+40)) = 1
	g = n
	goto b
t:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	m.StepsLeft = b - 1
	Fn6063(m, l0, 1, 103, 3, l1, l, l, l, 9023794, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		goto u
	}
	m.StepsLeft = b
	return 0
}
func Fn5294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var c, i, t, j, e, a, f, u, k, v, g, h, l, n, o, p int32
	var q, r, s int32
	c = 0
	if base.B2i32(l4 == c)|base.B2i32(l2 == c)|(base.B2i32(l1 == c)|base.B2i32(l3 == c)) == c {
		goto b
	}
	s = -1
c:
	m.StepsLeft = d
	return s
b:
	i = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < i {
		goto d
	}
	l = l3
	n = l1
e:
	o = n - l1
	p = l
	q = o
	r = o
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = q
	*(*int32)(unsafe.Add(b, uint32(l4))) = p - l3
	s = r
	goto c
a:
	p = e
	q = a - l1
	r = -3
	goto f
d:
	t = *(*int32)(unsafe.Add(b, uint32(l2)))
	j = l1 + t
	e = l3
	a = l1
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if 0 <= f {
		goto h
	}
	if j-a < 2 {
		goto a
	}
	u = f & 191
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(u)
	k = 192
	v = int32(uint32(f&k)>>6) | k
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(v)
	g = a + 2
i:
	h = e + 1
	if uint32(h) < uint32(l3+i) {
		e = h
		a = g
		goto g
	}
	l = h
	n = g
	goto e
h:
	if uint32(j) <= uint32(a) {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(f)
	g = a + 1
	goto i
}
func Fn5342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, l, h, n, o, d, i, e, f, j, p, k, c, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	_, _, _, _, _, _ = s, v, y, A, C, G
	g = 0
	if base.B2i32(l0 == g)|base.B2i32(l1 == g) != 0 {
		goto b
	}
	if l2 != 0 {
		goto f
	}
g:
	h = 3
h:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if n != 18 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if o == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = 8614254
	if d == i {
		goto i
	}
	if d == 0 {
		goto j
	}
	e = d
	f = i
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if j != p {
		goto l
	}
	k = 1
	if j != 0 {
		e = e + k
		f = f + k
		goto k
	}
	c = 1
c:
	if c != 0 {
		goto b
	}
	if l2 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	if q != 2 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5343(m, l2, 2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
m:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if u != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	A = Fn5308(m, l0, 5, 8488963)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	C = Fn5308(m, l0, 2, 9007116)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn5307(m, l0, E, -1, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn5308(m, l0, 1, 9009239)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
f:
	l = *(*int32)(unsafe.Add(b, uint32(l2)))
	if l != 0 {
		h = 1
		goto h
	}
	goto g
i:
	c = 1
	goto c
j:
	c = 0
	goto c
l:
	c = 0
	goto c
d:
	m.StepsLeft = a - 1
	s = Fn5308(m, l0, 1, 9018264)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto m
	}
a:
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	v = Fn5308(m, l0, 6, 8912512)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	y = Fn5339(m, l0, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5453(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, r, s, t, u, v, h, d, f, i, j, k, w, l, n int32
	var o, x, e, c, y, z, A, B, p, C, D, E, F, G int32
	_, _, _ = u, A, F
	g = 0
	if base.B2i32(l0 == g)|base.B2i32(l1 == g) != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	switch q - 1 {
	case 0, 8, 10, 12, 16:
		goto f
	case 1:
		goto g
	case 2, 3, 6, 7:
		goto h
	case 4:
		goto i
	default:
	case 17:
		goto j
	}
b:
	m.StepsLeft = a
	return
j:
	E = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	F = Fn5185(m, l0, E)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if h == 0 {
		goto k
	}
	c = h
l:
	y = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if y == 6 {
		goto m
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if p&8 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = p | 8
	m.StepsLeft = a - 1
	Fn5454(m, l0, c, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+72))
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = D & -9
	m.StepsLeft = a
	return
h:
	t = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	m.StepsLeft = a - 1
	u = Fn5185(m, l0, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn5454(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn5454(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
k:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+44))
	if i == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+48))
	if j == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn5160(m, j, f)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		e = k
		goto e
	}
d:
	w = *(*int32)(unsafe.Add(b, uint32(d)+40))
	if w == 1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+48))
	if n == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn5160(m, n, f)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		e = o
		goto e
	}
c:
	m.StepsLeft = a - 1
	x = Fn5224(m, f)
	b = m.M
	a = m.StepsLeft
	e = x
e:
	if e == 0 {
		goto b
	}
	c = e
	goto l
m:
	z = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	A = Fn5185(m, l0, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, e, n, i, f, g, o, j, p, h, q, r, s, t, u int32
	var k, v, w, x, y, d int32
	c = 0
	l = m.G0
	e = l - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if n != 1 {
		d = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if i == 58 {
		goto c
	}
	f = 1
	g = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto c
	}
	if g != 58 {
		goto e
	}
	j = l1 + f
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if p == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn5073(m, l1, f-1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if h == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn5486(m, l0, h, e+12)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if r < 0 {
		d = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if k == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	v = Fn5500(m, l0, k, j, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = v
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	x = Fn5500(m, l0, 0, l1, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	d = x
	goto a
e:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1+f))))
	f = f + 1
	g = o
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn5579(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, z, p, A, q, i, r, g, B, h, C, s, t, D, j, k int32
	var l, n, u, E, v, e, F, f, w, o, x, G, y, d int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		d = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z != 18 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q <= 0 {
		d = c
		goto a
	}
	i = c
	r = c
	g = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(B+i)))
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if C != 18 {
		f = g
		goto c
	}
	s = 1
	if l1 == h {
		d = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == 0 {
		f = g
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D != t {
		f = g
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if j == k {
		goto f
	}
	if j == 0 {
		goto g
	}
	if k == 0 {
		goto h
	}
	l = j
	n = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if u != E {
		goto j
	}
	v = 1
	if u != 0 {
		l = l + v
		n = n + v
		goto i
	}
	e = 1
b:
	if e != 0 {
		d = s
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = F
c:
	w = r + 1
	if w < f {
		i = i + 4
		r = w
		g = f
		goto e
	}
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return d
k:
	o = A
	x = p
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if l1 != G {
		goto m
	}
	d = 1
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p <= 0 {
		d = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	goto k
f:
	e = 1
	goto b
g:
	e = 0
	goto b
h:
	e = 0
	goto b
j:
	e = 0
	goto b
m:
	y = x - 1
	if y != 0 {
		o = o + 4
		x = y
		goto l
	}
	d = c
	goto a
}
func Fn5589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, n, i, d, o, j, p, q, e, r, f, s, k, t, l int32
	var u, v, w, x, y, c, z, A, B int32
	g = 0
	h = -1
	if base.B2i32(l0 == g)|base.B2i32(l1 == g) != 0 {
		c = h
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if n == 0 {
		c = h
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	if i != 0 {
		j = i
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn5148(m, 10)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+88)) = d
	if d != 0 {
		j = d
		goto c
	}
d:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	m.StepsLeft = a - 1
	Fn5532(m, z, 0, A, 12, l0+136)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	m.StepsLeft = a
	return c
c:
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	e = Fn5074(m, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	f = 0
	s = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	k = Fn5153(m, s, l1, f, f, e, 2915, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k != 1 {
		goto f
	}
	l = 0
g:
	if 0 <= l {
		c = f
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	m.StepsLeft = a - 1
	Fn5532(m, u, 0, v, 12, l0+136)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, _consts[69]))
	m.StepsLeft = a - 1
	m.T0[x].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		c = -1
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	p = Fn5168(m, j, l1, 2915)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return p
f:
	l = k
	goto g
}
func Fn5610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, c, j, s, k, t, f, u, d, l, e, v, n, o, p, g int32
	var q, r, h int32
	if l0 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if i == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if l1 == 0 {
		goto e
	}
	if c == 0 {
		goto a
	}
	j = 0
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	k = s - 2
	if base.B2i32(k == j)|base.B2i32(k == 16) != 0 {
		h = j
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if t == 18 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if f == 0 {
		d = l1
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(f)+4))
	switch u - 14 {
	case 0:
		goto f
	default:
		h = f
	case 3:
		d = l1
		goto b
	}
c:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return c
b:
	if d == c {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if l != 0 {
		goto g
	}
	o = d
h:
	p = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(p)+20))
	if base.B2i32(g == 0)|base.B2i32(g == c) != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if q == 0 {
		p = g
		goto i
	}
	r = q
j:
	h = r
	goto c
f:
	d = f
	goto b
g:
	e = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)+4))
	switch v - 14 {
	case 0, 3:
		goto l
	default:
		r = e
		goto j
	}
d:
	o = e
	goto h
l:
	n = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if n != 0 {
		e = n
		goto k
	}
	goto d
	goto d
}
func Fn5680(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, l, e, n, o, f, p, q, g, r, s, h int32
	var t, u, v, w int32
	i = m.G0
	c = i - 32
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j == 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[72]))
	if k == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5681(m, 9021237, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto k
	}
d:
	v = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	Fn5681(m, 9027406, c+16)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn5681(m, 9027406, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
g:
	p = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto h
i:
	r = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto j
k:
	t = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, c, e, g, n, o, p, q, r, s, h, t, u, i, v int32
	var j, w, x, y, k, d int32
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	e = -1
	if base.B2i32(l5 == f)|(base.B2i32(l1 == f)|base.B2i32(l2 == f)) != 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6036(m, l1, 8806347)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g == 0 {
		d = e
		goto b
	}
	if l4 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l4
d:
	m.StepsLeft = a - 1
	r = Fn6039(m, g, l5, c+8, l6)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if r != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	i = Fn6049(m, h, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if l4 != j {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn6035(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == -2 {
		goto h
	}
	k = base.B2i32(i == 0)
i:
	d = k
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	o = Fn6039(m, g, l2, c+12, l3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if q != 0 {
		goto d
	}
	d = e
	goto b
e:
	if h == l4 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn6035(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = e
	goto b
f:
	m.StepsLeft = a - 1
	Fn6035(m, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
h:
	k = -1
	goto i
}
func Fn5791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, s, t, u, J, af, K, i, j, v, ag, w, x, y, L int32
	var ah, N, k, p, ai, O, P, l, d, Q, aj, ak, z, A, al, am int32
	var an, q, ao, R, S, B, ap, T, U, C, aq, V, e, D, W, X int32
	var n, f, Y, ar, as, E, F, at, au, av, r, aw, Z, aa, G, ax int32
	var ab, ac, H, ay, ad, g, I, ae, h int32
	c = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if o == c {
		goto q
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if o == s {
		goto r
	}
	if o == 0 {
		goto s
	}
	if s == 0 {
		goto t
	}
	t = o
	u = s
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if J != af {
		goto v
	}
	K = 1
	if J != 0 {
		t = t + K
		u = u + K
		goto u
	}
	i = 1
d:
	if i == 0 {
		m.StepsLeft = a
		return 0
	}
q:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ag == 0 {
		goto w
	}
	if v == 0 {
		h = c
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if j == w {
		goto x
	}
	if j == 0 {
		goto y
	}
	if w == 0 {
		goto z
	}
	x = j
	y = w
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if L != ah {
		goto B
	}
	N = 1
	if L != 0 {
		x = x + N
		y = y + N
		goto A
	}
	k = 1
e:
	if k == 0 {
		h = c
		goto a
	}
i:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(b, uint32(p)))
	O = ai - 2
	if O != 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(b, uint32(p)+24))
	if P == 0 {
		goto f
	}
	l = P
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = 0
	Q = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if Q == d {
		goto j
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	ak = Fn5077(m, Q, aj)
	b = m.M
	a = m.StepsLeft
	if ak != 0 {
		goto j
	}
	D = 0
k:
	if D != 0 {
		h = c
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(l)+32))
	if W != 0 {
		l = W
		goto D
	}
f:
	h = 1
a:
	m.StepsLeft = a
	return h
r:
	i = 1
	goto d
s:
	i = 0
	goto d
t:
	i = 0
	goto d
v:
	i = 0
	goto d
w:
	if v == 0 {
		goto i
	}
	m.StepsLeft = a
	return 0
x:
	k = 1
	goto e
y:
	k = 0
	goto e
z:
	k = 0
	goto e
B:
	k = 0
	goto e
E:
	X = *(*int32)(unsafe.Add(b, uint32(p)+40))
	if X == 0 {
		h = c
		goto a
	}
	n = X
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	Y = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if Y == f {
		goto l
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	as = Fn5077(m, Y, ar)
	b = m.M
	a = m.StepsLeft
	if as != 0 {
		goto l
	}
	I = 0
m:
	if I != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(b, uint32(n)+32))
	if ae != 0 {
		n = ae
		goto F
	}
	h = c
	goto a
C:
	if O == 15 {
		goto E
	}
	h = c
	goto a
j:
	z = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if z == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if al == 0 {
		goto G
	}
	if A == 0 {
		e = d
		goto b
	}
	am = *(*int32)(unsafe.Add(b, uint32(A)+8))
	m.StepsLeft = a - 1
	an = Fn5077(m, z, am)
	b = m.M
	a = m.StepsLeft
	if an == 0 {
		e = d
		goto b
	}
n:
	q = *(*int32)(unsafe.Add(b, uint32(l)+40))
	if q == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(b, uint32(q)))
	R = ao - 2
	if R != 0 {
		goto H
	}
	S = *(*int32)(unsafe.Add(b, uint32(q)+24))
	if S == 0 {
		goto g
	}
	B = S
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ap = Fn5791(m, B, l1)
	b = m.M
	a = m.StepsLeft
	if ap != 0 {
		e = d
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(B)+32))
	if T != 0 {
		B = T
		goto I
	}
g:
	e = 1
b:
	D = e
	goto k
G:
	if A == 0 {
		goto n
	}
	D = 0
	goto k
J:
	U = *(*int32)(unsafe.Add(b, uint32(q)+40))
	if U == 0 {
		e = d
		goto b
	}
	C = U
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aq = Fn5791(m, C, l1)
	b = m.M
	a = m.StepsLeft
	if aq != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(b, uint32(C)+32))
	if V != 0 {
		C = V
		goto K
	}
	e = d
	goto b
H:
	if R == 15 {
		goto J
	}
	e = d
	goto b
l:
	E = *(*int32)(unsafe.Add(b, uint32(n)+12))
	if E == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if at == 0 {
		goto L
	}
	if F == 0 {
		g = f
		goto c
	}
	au = *(*int32)(unsafe.Add(b, uint32(F)+8))
	m.StepsLeft = a - 1
	av = Fn5077(m, E, au)
	b = m.M
	a = m.StepsLeft
	if av == 0 {
		g = f
		goto c
	}
o:
	r = *(*int32)(unsafe.Add(b, uint32(n)+40))
	if r == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(b, uint32(r)))
	Z = aw - 2
	if Z != 0 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(b, uint32(r)+24))
	if aa == 0 {
		goto h
	}
	G = aa
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ax = Fn5791(m, G, l1)
	b = m.M
	a = m.StepsLeft
	if ax != 0 {
		g = f
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(G)+32))
	if ab != 0 {
		G = ab
		goto N
	}
h:
	g = 1
c:
	I = g
	goto m
L:
	if F == 0 {
		goto o
	}
	I = 0
	goto m
p:
	ac = *(*int32)(unsafe.Add(b, uint32(r)+40))
	if ac == 0 {
		g = f
		goto c
	}
	H = ac
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ay = Fn5791(m, H, l1)
	b = m.M
	a = m.StepsLeft
	if ay != 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(b, uint32(H)+32))
	if ad != 0 {
		H = ad
		goto O
	}
	g = f
	goto c
M:
	if Z == 15 {
		goto p
	}
	g = f
	goto c
	goto p
}
func Fn5813(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, q, k, l, r, s, t, f, n, o, g, h, u, v, w int32
	var x, i, c, d, p int32
	_, _ = r, w
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 2 {
		goto c
	}
	p = 0
d:
	m.StepsLeft = b
	return p
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e == 0 {
		goto e
	}
	if j != 4 {
		goto f
	}
	f = e
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if n != 0 {
		i = n
		goto b
	}
	o = 1
	g = 2
	h = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if h == 0 {
		c = o
		d = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u == 9 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v - 1
	m.StepsLeft = b - 1
	w = Fn5813(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto i
	}
	c = o
	d = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	p = c
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i
	c = 1
	d = 0
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if k != 0 {
		i = k
		goto b
	}
	c = 0
	d = 2
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l != 0 {
		i = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	m.StepsLeft = b - 1
	r = Fn5802(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		f = t
		goto g
	}
i:
	m.StepsLeft = b
	return 0
h:
	c = 0
	d = g
	goto a
}
func Fn5840(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, g, q, r, j, s, k, t, e, u, l, n, v, o int32
	var w, p, x, f, y, c int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if h == 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if i != 0 {
		goto d
	}
	g = h
e:
	q = *(*int32)(unsafe.Add(b, uint32(g)+4))
	switch q - 1 {
	case 0, 1:
		goto f
	default:
		c = d
	case 17:
		goto g
	}
a:
	m.StepsLeft = a
	return c
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	c = 0
	goto a
f:
	l = *(*int32)(unsafe.Add(b, uint32(g)+36))
	if l == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if n == 0 {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	o = Fn5554(m, v, n, -1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if o != 0 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if p != 0 {
		goto h
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5532(m, f, f, f, 1, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto c
g:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	j = Fn5554(m, r, 8959686, -1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if j != 0 {
		c = j
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if k != 0 {
		goto i
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5532(m, e, e, e, 1, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto c
d:
	g = i
	goto e
b:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn6061(m, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto c
h:
	m.StepsLeft = a - 1
	Fn6061(m, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, d, l, t, n, g, u, o, e, v, h, i, j, p, w, q int32
	var f, r, k, x, y, c int32
	s = m.G0
	d = s - 16
	m.G0 = d
	if l3 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(l3)))
	if t != 1 {
		goto f
	}
	if l2 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if o == 0 {
		goto c
	}
	e = o
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)+36))
	if v == 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if r != 0 {
		e = r
		goto g
	}
c:
	k = 0
	if l4 == k {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	c = k
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
e:
	l = -1
	if l4 == 0 {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	c = l
	goto a
f:
	if l4 != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	g = 0
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	m.StepsLeft = a - 1
	Fn5887(m, l0, l1, 3069, 2, n, g, g, 9052024, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	c = -1
	goto a
j:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	goto k
d:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	x = Fn5890(m, l0, e, l3, l4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	c = x
	goto a
h:
	h = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if h == l2 {
		goto m
	}
	if h == 0 {
		goto n
	}
	if l2 == 0 {
		goto o
	}
	i = h
	j = l2
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if p != w {
		goto q
	}
	q = 1
	if p != 0 {
		i = i + q
		j = j + q
		goto p
	}
	f = 1
b:
	if f != 0 {
		goto l
	}
	goto i
m:
	f = 1
	goto b
n:
	f = 0
	goto b
o:
	f = 0
	goto b
q:
	f = 0
	goto b
}
func Fn5925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, h, c, q, d, r, i, e, s, j, k, g, l, t, u, n int32
	var o, p int32
	if l2 != 0 {
		goto d
	}
e:
	p = 0
f:
	m.StepsLeft = a
	return p
d:
	f = l2
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if h == 0 {
		goto a
	}
	c = h
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	if q == 1 {
		goto a
	}
	if l1 == c {
		goto i
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if i&65664 == 128 {
		goto j
	}
b:
	n = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if n != 0 {
		c = n
		goto h
	}
a:
	o = *(*int32)(unsafe.Add(b, uint32(f)))
	if o != 0 {
		f = o
		goto g
	}
	goto e
i:
	d = 0
	m.StepsLeft = a - 1
	Fn5896(m, l0, 3003, l1, d, 8552366, d, d, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return 3003
	}
k:
	m.StepsLeft = a
	return 0
j:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = i | 65536
	e = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	if s != 4 {
		g = 0
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+92))
	if j != 0 {
		g = j
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+64))
	if k != 0 {
		e = k
		goto l
	}
	g = 0
c:
	m.StepsLeft = a - 1
	l = Fn5925(m, l0, l1, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+48))
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = u ^ 65536
	if l != 0 {
		p = l
		goto f
	}
	goto b
	goto b
}
func Fn5991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x int32
	var d int64
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
b:
	f = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	c = m.T0[f].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	p = Fn5909(m, o+48, 10, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 0 <= p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5532(m, s, t, u, 16, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5532(m, i, j, k, 16, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return c
}
func Fn6150(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, z, A, B, C, D, c, e, l, f, g, h, n, o, p int32
	var i, q, r, s, E, j, k, t, u, v, w, F, x, G int32
	_ = B
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if y&64 != 0 {
		c = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 249 < z-A {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn6068(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = D
a:
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l != 0 {
		goto c
	}
	r = l1
	s = e
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	j = 0
	k = s
	t = E
e:
	if t == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	w = Fn6110(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if w == l1 {
		goto h
	}
	x = w
i:
	m.StepsLeft = b
	return x
b:
	m.StepsLeft = b
	return 0
c:
	f = l1
	g = l
	h = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g != n {
		j = g
		k = h
		t = n
		goto e
	}
	o = 1
	p = f + o
	i = h + o
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != 0 {
		f = p
		g = q
		h = i
		goto j
	}
	r = p
	s = i
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	G = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G + (k - e)
	m.StepsLeft = b
	return 1
f:
	u = j - 9
	if int32(1)<<(uint(u)%32)&8388627 != 0 {
		goto l
	}
	v = 0
m:
	if base.B2i32(j == 62)|v != 0 {
		goto k
	}
	goto g
l:
	v = base.B2i32(uint32(u) <= 23)
	goto m
h:
	x = 1
	goto i
}
func Fn6176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, o, p, g, q, r, h, d, i, s, j, k, l, t, u int32
	var v, n, w, f int32
	e = 0
	if l1 < e {
		f = e
		goto b
	}
	m.StepsLeft = c - 1
	b = Fn6093(m)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		f = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p != 0 {
		goto d
	}
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2 & d
	i = int32(uint32(l2) >> (uint(d) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i & d
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = int32(uint32(l2)>>7) & d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = int32(uint32(l2)>>4) & d
	s = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = s&8087648 | l2&133921791
	j = 8
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = i&6 | int32(uint32(l2)>>24)&j
	k = l2 ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = int32(uint32(k)>>12) & d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = int32(uint32(k)>>(uint(j)%32)) & d
e:
	m.StepsLeft = c - 1
	l = Fn6085(m, b, l0, l1, 2)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		goto f
	}
	n = 0
g:
	m.StepsLeft = c - 1
	Fn6092(m, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = n
b:
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
d:
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 1
	g = l2 & 256
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = base.B2i32(int32(uint32(g)>>8) == 0)
	q = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = q&6889572 | l2&74000869
	if g != 0 {
		goto i
	}
j:
	if l2&524288 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if h == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn5551(m, h, 0)
	a = m.M
	c = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
h:
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = 2862
	goto j
f:
	m.StepsLeft = c - 1
	u = Fn6174(m, b, l)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = u
	goto g
}
func Fn6178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, n, e, o, p, f, c, g, q, h, i, j, r, s, t int32
	var k int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l2 < d) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6171(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n != 0 {
		goto d
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = l3 & c
	g = int32(uint32(l3) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g & c
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = int32(uint32(l3)>>7) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = int32(uint32(l3)>>4) & c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = q&8087648 | l3&133921791
	h = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = g&6 | int32(uint32(l3)>>24)&h
	i = l3 ^ -1
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = int32(uint32(i)>>12) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = int32(uint32(i)>>(uint(h)%32)) & c
e:
	m.StepsLeft = b - 1
	j = Fn6085(m, l0, l1, l2, 2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn6174(m, l0, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = s
g:
	m.StepsLeft = b
	return k
c:
	k = 0
	goto g
a:
	m.StepsLeft = b
	return 0
d:
	if l0 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
	e = l3 & 256
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(e)>>8) == 0)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = o&6889572 | l3&74000869
	if e != 0 {
		goto i
	}
j:
	if l3&524288 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5551(m, f, 0)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
h:
	goto e
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = 2862
	goto j
f:
	m.StepsLeft = b
	return 0
}
func Fn6191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, s, g, t, c, u, j, k, l, v, n, o, h, p, i, w int32
	var x, q, y, d, r, z, A, B, e int32
	_ = A
	f = 0
	if l0 == f {
		e = f
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, _consts[73])))
	if s&1 != 0 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6237(m, l0, 8797458, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g == 0 {
		e = f
		goto b
	}
	if l1 != 0 {
		d = l1
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn6187(m, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	j = 0
	k = c + 16
	if k == j {
		h = j
		goto d
	}
	m.StepsLeft = a - 1
	l = Fn23690(m, k, 10750400, 157, 8, 2868)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l == 0 {
		h = -1
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if n == 23 {
		goto f
	}
	o = n
g:
	h = o
d:
	p = 0
	if p < h {
		goto h
	}
	i = p
i:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if w&64 != 0 {
		d = i
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	q = x - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = q
	if q != 0 {
		d = i
		goto c
	}
	m.StepsLeft = a - 1
	Fn4982(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = i
c:
	m.StepsLeft = a - 1
	r = Fn5331(m, 3035, 3036, g, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if r != 0 {
		e = r
		goto b
	}
	m.StepsLeft = a - 1
	A = Fn6216(m, g)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
e:
	d = 0
	goto c
f:
	o = 2
	goto g
h:
	i = h
	goto i
}
func Fn6373(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, d, h, f, i, g, p, j, q, k, l, e, r int32
	n = m.G0
	c = n - 128
	m.G0 = c
	if l0 != 0 {
		goto b
	}
c:
	m.G0 = c + 128
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	d = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = d << 2
	f = *(*int32)(unsafe.Add(b, uint32(c+h)))
	i = c - -64 + h
	g = *(*int32)(unsafe.Add(b, uint32(i)))
	if 16 <= g {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = g + 1
	if f == 0 {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(f+g<<2)))
	if j == 0 {
		e = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if q-1 <= d {
		e = d
		goto a
	}
	k = d + 1
	l = k << 2
	*(*int32)(unsafe.Add(b, uint32(c+l))) = j
	*(*int32)(unsafe.Add(b, uint32(c - -64 + l))) = 0
	e = k
a:
	if 0 <= e {
		d = e
		goto d
	}
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	goto c
e:
	if f != 0 {
		goto g
	}
h:
	e = d - 1
	goto a
g:
	m.StepsLeft = a - 1
	Fn11758(m, f, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto h
	}
f:
	m.StepsLeft = a
	return
}
func Fn6381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, n, d, o, e, y, f, z, p, A, B, q, C, D, r, E int32
	var F, g, h, i, s, j, k, t, u, G, H, v, l, w, x int32
	c = 0
	if l2 == c {
		goto a
	}
	n = l2 & 3
	if 4 <= uint32(l2) {
		goto b
	}
	i = c
	s = c
c:
	j = l0 + i
	k = l1 + i
	t = s
	u = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	v = G ^ H | t
	l = 1
	w = u - l
	if w != 0 {
		j = j + l
		k = k + l
		t = v
		u = w
		goto d
	}
	x = v
e:
	m.StepsLeft = a
	return x & 255
a:
	m.StepsLeft = a
	return 0
b:
	d = c
	o = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = l0 + d
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	f = l1 + d
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	p = 1
	A = int32(*(*uint8)(unsafe.Add(b, uint32(e+p))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f+p))))
	q = 2
	C = int32(*(*uint8)(unsafe.Add(b, uint32(e+q))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(f+q))))
	r = 3
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e+r))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(f+r))))
	g = o | (y ^ z) | (A ^ B) | (C ^ D) | (E ^ F)
	h = d + 4
	if l2&-4 != h {
		d = h
		o = g
		goto f
	}
	if n == 0 {
		x = g
		goto e
	}
	i = h
	s = g
	goto c
}
func Fn6523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, h, i, ap, E, aq, j, g, F, G, H, k, I, J, l, n int32
	var K, L, o, p, N, q, r, O, s, t, P, Q, R, S, T, U int32
	var V, W, ar, u, X, Y, v, Z, w, x, aa, y, z, ab, A, B int32
	var ac, ad, c, d, ae, af, ag, as, ah, C, ai, D, e, aj, at, au int32
	var ak, al, am, an, ao int32
	f = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = h - 1
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if ap&4 != 0 {
		goto b
	}
	if h == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = *(*int32)(unsafe.Add(b, uint32(ar+i<<2)))
	X = 0
	Y = 16
	v = int32(uint32(u) >> (uint(Y) % 32))
	if v != 0 {
		goto d
	}
	Z = X
e:
	if v != 0 {
		goto f
	}
	w = u
g:
	x = int32(uint32(w) >> 8)
	if x != 0 {
		goto h
	}
	aa = 0
i:
	if x != 0 {
		goto j
	}
	y = w
k:
	z = int32(uint32(y) >> 4)
	if z != 0 {
		goto l
	}
	ab = 0
m:
	if z != 0 {
		goto n
	}
	A = y
o:
	B = int32(uint32(A) >> 2)
	if B != 0 {
		goto p
	}
	ac = 0
q:
	if B != 0 {
		goto r
	}
	ad = A
s:
	c = i<<5 | base.B2i32(u != X) | Z | aa | ab | ac + base.B2i32(1 < uint32(ad))
a:
	d = base.I32_div_s(c+7, int32(8))
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if ae == 0 {
		goto t
	}
	if uint32(c+14) < 15 {
		goto u
	}
	af = 1
	ag = 0
	as = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	ah = 2
	C = ag - as<<(uint(ah)%32)
	ai = ag
	D = d
	e = f
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = 31
	at = *(*int32)(unsafe.Add(b, uint32(l0)))
	au = *(*int32)(unsafe.Add(b, uint32(at+e&-4)))
	ak = 255
	al = C >> (uint(aj) % 32) & int32(uint32(au)>>(uint(e<<3)%32)) & ak
	am = al + ai
	*(*uint8)(unsafe.Add(b, uint32(D+(l1-af)))) = uint8(am)
	an = 1
	ao = D - an
	if ao != 0 {
		C = C + an
		ai = base.B2i32(uint32(am&ak) < uint32(al))
		D = ao
		e = int32(uint32(e+(af-ae<<(uint(ah)%32)))>>(uint(aj)%32)) + e
		goto v
	}
w:
	m.StepsLeft = a
	return d
b:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 0 < E {
		goto x
	}
	V = f
y:
	if h != 0 {
		goto z
	}
	W = 0
A:
	c = W
	goto a
x:
	aq = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = aq
	g = i
	F = f
	G = E
	H = f
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto C
	}
	k = -1
D:
	I = 0
	J = 16
	l = *(*int32)(unsafe.Add(b, uint32(j)))
	n = int32(uint32(l) >> (uint(J) % 32))
	if n != 0 {
		goto E
	}
	K = I
F:
	L = 0
	if n != 0 {
		goto G
	}
	o = l
H:
	p = int32(uint32(o) >> 8)
	if p != 0 {
		goto I
	}
	N = L
J:
	if p != 0 {
		goto K
	}
	q = o
L:
	r = int32(uint32(q) >> 4)
	if r != 0 {
		goto M
	}
	O = 0
N:
	if r != 0 {
		goto O
	}
	s = q
P:
	t = int32(uint32(s) >> 2)
	if t != 0 {
		goto Q
	}
	P = 0
R:
	if t != 0 {
		goto S
	}
	Q = s
T:
	if g != 0 {
		goto U
	}
	R = K | base.B2i32(l != L) | N | O | P + base.B2i32(1 < uint32(Q))
V:
	S = (k^-1)&32 + F + R
	T = 1
	U = G - T
	if U != 0 {
		j = j + 4
		g = g - T
		F = S
		G = U
		H = k
		goto B
	}
	V = S
	goto y
C:
	k = H
	goto D
E:
	K = J
	goto F
G:
	o = n
	goto H
I:
	N = 8
	goto J
K:
	q = p
	goto L
M:
	O = 4
	goto N
O:
	s = r
	goto P
Q:
	P = 2
	goto R
S:
	Q = t
	goto T
U:
	R = I
	goto V
z:
	W = V
	goto A
c:
	c = 0
	goto a
d:
	Z = Y
	goto e
f:
	w = v
	goto g
h:
	aa = 8
	goto i
j:
	y = x
	goto k
l:
	ab = 4
	goto m
n:
	A = z
	goto o
p:
	ac = 2
	goto q
r:
	ad = B
	goto s
t:
	if uint32(c+14) < 15 {
		goto W
	}
	if d == 0 {
		goto w
	}
	base.MemoryFill(m, l1, int32(0), d)
	m.StepsLeft = a
	return d
W:
	m.StepsLeft = a
	return 0
u:
	m.StepsLeft = a
	return 0
}
func Fn6554(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, o, p, e, q, r, d, s, f, t, u, g, v, h int32
	var i, w, j, k, x, y int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
c:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if l&1 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn6562(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = r | 13
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 0 < d {
		goto g
	}
	g = d
h:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = v
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 0 {
		goto i
	}
j:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	k = Fn6307(m, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	if k == 0 {
		goto b
	}
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8556331)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 8, 524301, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn6561(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
g:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	f = Fn6310(m, s, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = f
	if f == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = u
	goto h
i:
	m.StepsLeft = a - 1
	i = Fn6307(m, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	if i == 0 {
		goto b
	}
	goto j
k:
	m.StepsLeft = a
	return c
}
func Fn6728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, d, n, e, f, c, o, g, h, p, q, i, r int32
	j = int32(*(*int8)(unsafe.Add(b, uint32(l2+l3-1))))
	if j < 0 {
		goto d
	}
	if uint32(l3) < uint32(l1) {
		goto e
	}
	if l1 == l3 {
		goto b
	}
	f = l3 - l1
	c = l1 + l2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if o == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8546499)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 126, i, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8766752)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 125, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 1
e:
	e = l1 - l3
	if e != 0 {
		goto h
	}
i:
	if l3 == 0 {
		goto c
	}
	base.MemoryCopy(m, l0, l2, l3)
	m.StepsLeft = a
	return 1
h:
	base.MemoryFill(m, l0+l3, int32(0), e)
	goto i
b:
	if l1 == 0 {
		goto c
	}
	base.MemoryCopy(m, l0, l2, l1)
	goto c
g:
	g = 1
	h = f - g
	if h != 0 {
		f = h
		c = c + g
		goto f
	}
	goto b
	goto b
}
func Fn6732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, f, k, l, n, o, p, q, r, s, g, t, u int32
	var v, w, x, e, y, z, h, A int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) == c {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8854056)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch l - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8854056)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 129, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
h:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8854056)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 524291, h, h)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
i:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a
	return 1
b:
	if e != 0 {
		goto i
	}
	goto h
g:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	w = Fn6524(m, d, u, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
	goto b
f:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	p = Fn6520(m, d, n, o, 1, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
	goto b
}
func Fn6841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, v, c, i, n, w, d, o, j, p, e, q, r, s, k, t int32
	var x, y, z, l, f, u, A, B, g int32
	h = 0
	v = m.G0
	c = v - 80
	m.G0 = c
	if l1 == h {
		goto b
	}
	i = 1
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n <= 0 {
		g = i
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = h
	o = n
	j = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j+w))))
	if p == 127 {
		k = 46
		goto c
	}
	e = base.I32_extend8_s(p)
	if 31 < e {
		k = e
		goto c
	}
	q = 10
	if e == q {
		goto f
	}
	r = 46
g:
	if e == 13 {
		goto h
	}
	s = r
i:
	k = s
c:
	*(*uint8)(unsafe.Add(b, uint32(d+c))) = uint8(k)
	t = d + 1
	if d < 79 {
		goto j
	}
	m.StepsLeft = a - 1
	x = Fn6338(m, l0, c, t)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x <= 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = z
	f = 0
k:
	u = j + 1
	if u < l {
		d = f
		o = l
		j = u
		goto e
	}
	if f <= 0 {
		g = i
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn6338(m, l0, c, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	if 0 < A {
		g = i
		goto a
	}
b:
	g = 0
a:
	m.G0 = c + 80
	m.StepsLeft = a
	return g
f:
	r = q
	goto g
h:
	s = 13
	goto i
j:
	l = o
	f = t
	goto k
d:
	m.StepsLeft = a
	return 0
}
func Fn6949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fA, aZ, fB, c, cb, fC, fD, a0, cc, fE, d, U, V, fF, fG, o int32
	var p, i, a1, a2, cd, ce, y, z, cf, cg, a3, ch, ci, a4, cj, ck int32
	var cl, cm, cn, a5, fH, co, cp, a6, cq, a7, cr, cs, ct, cu, cv, W int32
	var cw, fI, X, cx, cy, a8, a9, Y, cz, cA, fJ, Z, cB, cC, fK, aa int32
	var cD, cE, cF, cG, A, cH, fL, ab, cI, ba, bb, ac, cJ, cK, fM, ad int32
	var cL, cM, fN, ae, cN, cO, cP, B, bc, fO, bd, cQ, fP, e, af, ag int32
	var fQ, fR, q, r, j, be, bf, cR, cS, C, D, cT, cU, bg, cV, cW int32
	var bh, cX, cY, cZ, c0, c1, bi, fS, c2, c3, bj, c4, bk, c5, c6, c7 int32
	var c8, c9, ah, da, fT, ai, db, dc, bl, bm, aj, dd, de, fU, ak, df int32
	var dg, fV, al, dh, di, dj, dk, E, dl, fW, am, dm, bn, bo, an, dn int32
	var do, fX, ao, dp, dq, fY, ap, dr, ds, dt, F, bp, fZ, bq, du, f0 int32
	var f, aq, ar, f1, f2, s, t, k, br, bs, dv, dw, G, H, dx, dy int32
	var bt, dz, dA, bu, dB, dC, dD, dE, dF, bv, f3, dG, dH, bw, dI, bx int32
	var dJ, dK, dL, dM, dN, as, dO, f4, at, dP, dQ, by, bz, au, dR, dS int32
	var f5, av, dT, dU, f6, aw, dV, dW, dX, dY, I, dZ, f7, ax, d0, bA int32
	var bB, ay, d1, d2, f8, az, d3, d4, f9, aA, d5, d6, d7, J, bC, ga int32
	var bD, d8, gb, g, aB, aC, gc, gd, u, v, l, bE, bF, d9, ea, K int32
	var L, eb, ec, bG, ed, ee, bH, ef, eg, eh, ei, ej, bI, ge, ek, el int32
	var bJ, em, bK, en, eo, ep, eq, er, aD, es, gf, aE, et, eu, bL, bM int32
	var aF, ev, ew, gg, aG, ex, ey, gh, aH, ez, eA, eB, eC, N, eD, gi int32
	var aI, eE, bN, bO, aJ, eF, eG, gj, aK, eH, eI, gk, aL, eJ, eK, eL int32
	var O, bP, gl, bQ, eM, gm, h, aM, aN, gn, gp, w, x, n, bR, bS int32
	var eN, eO, P, Q, eP, eQ, bT, eR, eS, bU, eT, eU, eV, eW, eX, bV int32
	var gq, eY, eZ, bW, e0, bX, e1, e2, e3, e4, e5, aO, e6, gr, aP, e7 int32
	var e8, bY, bZ, aQ, e9, fa, gs, aR, fb, fc, gt, aS, fd, fe, ff, fg int32
	var R, fh, gu, aT, fi, b0, b1, aU, fj, fk, gv, aV, fl, fm, gw, aW int32
	var fn, fo, fp, S, b2, gx, fq, gy, fr, gz, T, gA, gB, fs, ft, gC int32
	var fu, b3, gD, aX, b4, aY, b5, fv, b6, fw, gE, gF, b7, b8, fx, b9 int32
	var gG, gH, ca, gI, gJ, fy, fz, gK int32
	if l4 != 0 {
		c = l4
		cb = 0
		goto h
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	aZ = Fn6440(m, fA)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if aZ != 0 {
		c = aZ
		cb = aZ
		goto h
	}
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn6445(m, c)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	fD = 45637416
	a0 = 0
	if l1 != 0 {
		goto v
	}
	cc = a0
w:
	if cc == 0 {
		goto x
	}
	fE = m.G0
	d = fE - 16
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, _consts[74]))
	fF = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if fF&4 == 0 {
		goto y
	}
z:
	o = *(*int32)(unsafe.Add(a, _consts[76]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o < p {
		goto A
	}
	i = p
B:
	if i <= 0 {
		W = a0
		goto C
	}
	a1 = V
	a2 = U
	cd = i
	ce = a0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(a1)))
	z = *(*int32)(unsafe.Add(a, uint32(a2)))
	cf = y ^ z
	cg = 31
	a3 = (y - z ^ z | cf ^ y) >> (uint(cg) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a3
	ch = -1
	ci = a3 ^ ch
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ci
	a4 = (z ^ (y ^ (z - y) | cf)) >> (uint(cg) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a4
	cj = a4 ^ ch
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cj
	ck = 1
	cl = cj&(a3|ce&ci) | a4&ck
	cm = 4
	cn = cd - ck
	if cn != 0 {
		a1 = a1 + cm
		a2 = a2 + cm
		cd = cn
		ce = cl
		goto D
	}
	W = cl
C:
	if o <= p {
		A = W
		goto i
	}
	cw = o - i
	if cw&1 != 0 {
		goto E
	}
	a8 = W
	a9 = i
F:
	if cw == 1 {
		A = a8
		goto i
	}
	Y = V + a9<<2
	cz = o - a9
	cA = a8
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fJ != 0 {
		goto H
	}
	Z = -1
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	cB = -1
	cC = Z ^ cB
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cC
	fK = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if fK != 0 {
		goto J
	}
	aa = cB
K:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	cD = aa ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cD
	cE = 1
	cF = cD&cE | aa&(cC&cE|cA&Z)
	cG = cz - 2
	if cG != 0 {
		Y = Y + 8
		cz = cG
		cA = cF
		goto G
	}
	A = cF
i:
	if p <= o {
		B = A
		goto c
	}
	cH = p - i
	if cH&1 != 0 {
		goto L
	}
	ba = i
	bb = A
M:
	if cH == 1 {
		B = bb
		goto c
	}
	ac = U + ba<<2
	cJ = p - ba
	cK = bb
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if fM != 0 {
		goto O
	}
	ad = -1
P:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	cL = -1
	cM = ad ^ cL
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cM
	fN = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if fN != 0 {
		goto Q
	}
	ae = cL
R:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	cN = ae ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cN
	cO = cN | ae&(cM|cK&ad)
	cP = cJ - 2
	if cP != 0 {
		ac = ac + 8
		cJ = cP
		cK = cO
		goto N
	}
	B = cO
c:
	bc = B
j:
	if bc == 0 {
		T = 3226
		goto b
	}
	fO = 45637436
	bd = 0
	if l1 != 0 {
		goto S
	}
	cQ = bd
T:
	if cQ == 0 {
		goto U
	}
	fP = m.G0
	e = fP - 16
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, _consts[77]))
	fQ = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if fQ&4 == 0 {
		goto V
	}
W:
	q = *(*int32)(unsafe.Add(a, _consts[79]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q < r {
		goto X
	}
	j = r
Y:
	if j <= 0 {
		ah = bd
		goto Z
	}
	be = ag
	bf = af
	cR = j
	cS = bd
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(be)))
	D = *(*int32)(unsafe.Add(a, uint32(bf)))
	cT = C ^ D
	cU = 31
	bg = (C - D ^ D | cT ^ C) >> (uint(cU) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bg
	cV = -1
	cW = bg ^ cV
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cW
	bh = (D ^ (C ^ (D - C) | cT)) >> (uint(cU) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bh
	cX = bh ^ cV
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cX
	cY = 1
	cZ = cX&(bg|cS&cW) | bh&cY
	c0 = 4
	c1 = cR - cY
	if c1 != 0 {
		be = be + c0
		bf = bf + c0
		cR = c1
		cS = cZ
		goto aa
	}
	ah = cZ
Z:
	if q <= r {
		E = ah
		goto k
	}
	da = q - j
	if da&1 != 0 {
		goto ab
	}
	bl = ah
	bm = j
ac:
	if da == 1 {
		E = bl
		goto k
	}
	aj = ag + bm<<2
	dd = q - bm
	de = bl
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if fU != 0 {
		goto ae
	}
	ak = -1
af:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	df = -1
	dg = ak ^ df
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dg
	fV = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if fV != 0 {
		goto ag
	}
	al = df
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = al
	dh = al ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dh
	di = 1
	dj = dh&di | al&(dg&di|de&ak)
	dk = dd - 2
	if dk != 0 {
		aj = aj + 8
		dd = dk
		de = dj
		goto ad
	}
	E = dj
k:
	if r <= q {
		F = E
		goto d
	}
	dl = r - j
	if dl&1 != 0 {
		goto ai
	}
	bn = j
	bo = E
aj:
	if dl == 1 {
		F = bo
		goto d
	}
	an = af + bn<<2
	dn = r - bn
	do = bo
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = *(*int32)(unsafe.Add(a, uint32(an)))
	if fX != 0 {
		goto al
	}
	ao = -1
am:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	dp = -1
	dq = ao ^ dp
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dq
	fY = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if fY != 0 {
		goto an
	}
	ap = dp
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap
	dr = ap ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dr
	ds = dr | ap&(dq|do&ao)
	dt = dn - 2
	if dt != 0 {
		an = an + 8
		dn = dt
		do = ds
		goto ak
	}
	F = ds
d:
	bp = F
l:
	if bp == 0 {
		T = 3227
		goto b
	}
	fZ = 45637456
	bq = 0
	if l1 != 0 {
		goto ap
	}
	du = bq
aq:
	if du == 0 {
		goto ar
	}
	f0 = m.G0
	f = f0 - 16
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, _consts[80]))
	f1 = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if f1&4 == 0 {
		goto as
	}
at:
	s = *(*int32)(unsafe.Add(a, _consts[82]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s < t {
		goto au
	}
	k = t
av:
	if k <= 0 {
		as = bq
		goto aw
	}
	br = ar
	bs = aq
	dv = k
	dw = bq
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(br)))
	H = *(*int32)(unsafe.Add(a, uint32(bs)))
	dx = G ^ H
	dy = 31
	bt = (G - H ^ H | dx ^ G) >> (uint(dy) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bt
	dz = -1
	dA = bt ^ dz
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dA
	bu = (H ^ (G ^ (H - G) | dx)) >> (uint(dy) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bu
	dB = bu ^ dz
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dB
	dC = 1
	dD = dB&(bt|dw&dA) | bu&dC
	dE = 4
	dF = dv - dC
	if dF != 0 {
		br = br + dE
		bs = bs + dE
		dv = dF
		dw = dD
		goto ax
	}
	as = dD
aw:
	if s <= t {
		I = as
		goto m
	}
	dO = s - k
	if dO&1 != 0 {
		goto ay
	}
	by = as
	bz = k
az:
	if dO == 1 {
		I = by
		goto m
	}
	au = ar + bz<<2
	dR = s - bz
	dS = by
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if f5 != 0 {
		goto aB
	}
	av = -1
aC:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = av
	dT = -1
	dU = av ^ dT
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dU
	f6 = *(*int32)(unsafe.Add(a, uint32(au+4)))
	if f6 != 0 {
		goto aD
	}
	aw = dT
aE:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aw
	dV = aw ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dV
	dW = 1
	dX = dV&dW | aw&(dU&dW|dS&av)
	dY = dR - 2
	if dY != 0 {
		au = au + 8
		dR = dY
		dS = dX
		goto aA
	}
	I = dX
m:
	if t <= s {
		J = I
		goto e
	}
	dZ = t - k
	if dZ&1 != 0 {
		goto aF
	}
	bA = k
	bB = I
aG:
	if dZ == 1 {
		J = bB
		goto e
	}
	ay = aq + bA<<2
	d1 = t - bA
	d2 = bB
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if f8 != 0 {
		goto aI
	}
	az = -1
aJ:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = az
	d3 = -1
	d4 = az ^ d3
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d4
	f9 = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	if f9 != 0 {
		goto aK
	}
	aA = d3
aL:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aA
	d5 = aA ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d5
	d6 = d5 | aA&(d4|d2&az)
	d7 = d1 - 2
	if d7 != 0 {
		ay = ay + 8
		d1 = d7
		d2 = d6
		goto aH
	}
	J = d6
e:
	bC = J
n:
	if bC == 0 {
		T = 3228
		goto b
	}
	ga = 45637476
	bD = 0
	if l1 != 0 {
		goto aM
	}
	d8 = bD
aN:
	if d8 == 0 {
		goto aO
	}
	gb = m.G0
	g = gb - 16
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, _consts[83]))
	gc = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if gc&4 == 0 {
		goto aP
	}
aQ:
	u = *(*int32)(unsafe.Add(a, _consts[85]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u < v {
		goto aR
	}
	l = v
aS:
	if l <= 0 {
		aD = bD
		goto aT
	}
	bE = aC
	bF = aB
	d9 = l
	ea = bD
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(bE)))
	L = *(*int32)(unsafe.Add(a, uint32(bF)))
	eb = K ^ L
	ec = 31
	bG = (K - L ^ L | eb ^ K) >> (uint(ec) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bG
	ed = -1
	ee = bG ^ ed
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ee
	bH = (L ^ (K ^ (L - K) | eb)) >> (uint(ec) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bH
	ef = bH ^ ed
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ef
	eg = 1
	eh = ef&(bG|ea&ee) | bH&eg
	ei = 4
	ej = d9 - eg
	if ej != 0 {
		bE = bE + ei
		bF = bF + ei
		d9 = ej
		ea = eh
		goto aU
	}
	aD = eh
aT:
	if u <= v {
		N = aD
		goto o
	}
	es = u - l
	if es&1 != 0 {
		goto aV
	}
	bL = aD
	bM = l
aW:
	if es == 1 {
		N = bL
		goto o
	}
	aF = aC + bM<<2
	ev = u - bM
	ew = bL
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if gg != 0 {
		goto aY
	}
	aG = -1
aZ:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aG
	ex = -1
	ey = aG ^ ex
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ey
	gh = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if gh != 0 {
		goto a0
	}
	aH = ex
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aH
	ez = aH ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ez
	eA = 1
	eB = ez&eA | aH&(ey&eA|ew&aG)
	eC = ev - 2
	if eC != 0 {
		aF = aF + 8
		ev = eC
		ew = eB
		goto aX
	}
	N = eB
o:
	if v <= u {
		O = N
		goto f
	}
	eD = v - l
	if eD&1 != 0 {
		goto a2
	}
	bN = l
	bO = N
a3:
	if eD == 1 {
		O = bO
		goto f
	}
	aJ = aB + bN<<2
	eF = v - bN
	eG = bO
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if gj != 0 {
		goto a5
	}
	aK = -1
a6:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aK
	eH = -1
	eI = aK ^ eH
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eI
	gk = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if gk != 0 {
		goto a7
	}
	aL = eH
a8:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	eJ = aL ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eJ
	eK = eJ | aL&(eI|eG&aK)
	eL = eF - 2
	if eL != 0 {
		aJ = aJ + 8
		eF = eL
		eG = eK
		goto a4
	}
	O = eK
f:
	bP = O
p:
	if bP == 0 {
		T = 3229
		goto b
	}
	gl = 45637496
	bQ = 0
	if l1 != 0 {
		goto a9
	}
	eM = bQ
ba:
	if eM == 0 {
		goto bb
	}
	gm = m.G0
	h = gm - 16
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, _consts[86]))
	gn = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if gn&4 == 0 {
		goto bc
	}
bd:
	w = *(*int32)(unsafe.Add(a, _consts[88]))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w < x {
		goto be
	}
	n = x
bf:
	if n <= 0 {
		aO = bQ
		goto bg
	}
	bR = aN
	bS = aM
	eN = n
	eO = bQ
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(bR)))
	Q = *(*int32)(unsafe.Add(a, uint32(bS)))
	eP = P ^ Q
	eQ = 31
	bT = (P - Q ^ Q | eP ^ P) >> (uint(eQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bT
	eR = -1
	eS = bT ^ eR
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = eS
	bU = (Q ^ (P ^ (Q - P) | eP)) >> (uint(eQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bU
	eT = bU ^ eR
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = eT
	eU = 1
	eV = eT&(bT|eO&eS) | bU&eU
	eW = 4
	eX = eN - eU
	if eX != 0 {
		bR = bR + eW
		bS = bS + eW
		eN = eX
		eO = eV
		goto bh
	}
	aO = eV
bg:
	if w <= x {
		R = aO
		goto q
	}
	e6 = w - n
	if e6&1 != 0 {
		goto bi
	}
	bY = aO
	bZ = n
bj:
	if e6 == 1 {
		R = bY
		goto q
	}
	aQ = aN + bZ<<2
	e9 = w - bZ
	fa = bY
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if gs != 0 {
		goto bl
	}
	aR = -1
bm:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aR
	fb = -1
	fc = aR ^ fb
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fc
	gt = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if gt != 0 {
		goto bn
	}
	aS = fb
bo:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aS
	fd = aS ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fd
	fe = 1
	ff = fd&fe | aS&(fc&fe|fa&aR)
	fg = e9 - 2
	if fg != 0 {
		aQ = aQ + 8
		e9 = fg
		fa = ff
		goto bk
	}
	R = ff
q:
	if x <= w {
		S = R
		goto g
	}
	fh = x - n
	if fh&1 != 0 {
		goto bp
	}
	b0 = n
	b1 = R
bq:
	if fh == 1 {
		S = b1
		goto g
	}
	aU = aM + b0<<2
	fj = x - b0
	fk = b1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if gv != 0 {
		goto bs
	}
	aV = -1
bt:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aV
	fl = -1
	fm = aV ^ fl
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fm
	gw = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if gw != 0 {
		goto bu
	}
	aW = fl
bv:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aW
	fn = aW ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fn
	fo = fn | aW&(fm|fk&aV)
	fp = fj - 2
	if fp != 0 {
		aU = aU + 8
		fj = fp
		fk = fo
		goto br
	}
	S = fo
g:
	b2 = S
r:
	if b2 == 0 {
		T = 3230
		goto b
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	fq = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, fq, 8656730)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	fr = 0
	m.StepsLeft = b - 1
	Fn11752(m, 16, 135, fr, fr)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	fs = fq
bw:
	if c != 0 {
		goto bx
	}
s:
	m.StepsLeft = b - 1
	Fn6444(m, cb)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK == 0 {
		m.StepsLeft = b
		return fs
	}
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = T
	m.StepsLeft = b - 1
	gA = Fn7048(m, l0, l1, l2, l3, c)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	fs = gA
	goto bw
v:
	cc = fD
	goto w
x:
	bc = base.B2i32(l1 == 0) - 0
	goto j
by:
	a5 = *(*int32)(unsafe.Add(a, _consts[76]))
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = a5 - fH
	if co != 0 {
		B = co
		goto c
	}
	cp = a5<<2 - 4
	a6 = cp + U
	cq = a5 + 1
	a7 = V + cp
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = cq - 1
	if cr <= 0 {
		goto bA
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a6)))
	ct = *(*int32)(unsafe.Add(a, uint32(a7)))
	cu = 4
	if ct == cs {
		a6 = a6 - cu
		cq = cr
		a7 = a7 - cu
		goto bz
	}
	if uint32(cs) < uint32(ct) {
		goto bB
	}
	cv = -1
bC:
	B = cv
	goto c
y:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if fG&4 == 0 {
		goto by
	}
	goto z
A:
	i = o
	goto B
bA:
	bc = 0
	goto j
bB:
	cv = 1
	goto bC
E:
	fI = *(*int32)(unsafe.Add(a, uint32(V+i<<2)))
	if fI != 0 {
		goto bD
	}
	X = -1
bE:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	cx = X ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cx
	cy = 1
	a8 = cx&cy | X&W
	a9 = i + cy
	goto F
bD:
	X = 0
	goto bE
H:
	Z = 0
	goto I
J:
	aa = 0
	goto K
L:
	fL = *(*int32)(unsafe.Add(a, uint32(U+i<<2)))
	if fL != 0 {
		goto bF
	}
	ab = -1
bG:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	cI = ab ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cI
	ba = i + 1
	bb = cI | ab&A
	goto M
bF:
	ab = 0
	goto bG
O:
	ad = 0
	goto P
Q:
	ae = 0
	goto R
S:
	cQ = fO
	goto T
U:
	bp = base.B2i32(l1 == 0) - 0
	goto l
bH:
	bi = *(*int32)(unsafe.Add(a, _consts[79]))
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = bi - fS
	if c2 != 0 {
		F = c2
		goto d
	}
	c3 = bi<<2 - 4
	bj = c3 + af
	c4 = bi + 1
	bk = ag + c3
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = c4 - 1
	if c5 <= 0 {
		goto bJ
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	c8 = 4
	if c7 == c6 {
		bj = bj - c8
		c4 = c5
		bk = bk - c8
		goto bI
	}
	if uint32(c6) < uint32(c7) {
		goto bK
	}
	c9 = -1
bL:
	F = c9
	goto d
V:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if fR&4 == 0 {
		goto bH
	}
	goto W
X:
	j = q
	goto Y
bJ:
	bp = 0
	goto l
bK:
	c9 = 1
	goto bL
ab:
	fT = *(*int32)(unsafe.Add(a, uint32(ag+j<<2)))
	if fT != 0 {
		goto bM
	}
	ai = -1
bN:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai
	db = ai ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = db
	dc = 1
	bl = db&dc | ai&ah
	bm = j + dc
	goto ac
bM:
	ai = 0
	goto bN
ae:
	ak = 0
	goto af
ag:
	al = 0
	goto ah
ai:
	fW = *(*int32)(unsafe.Add(a, uint32(af+j<<2)))
	if fW != 0 {
		goto bO
	}
	am = -1
bP:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	dm = am ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dm
	bn = j + 1
	bo = dm | am&E
	goto aj
bO:
	am = 0
	goto bP
al:
	ao = 0
	goto am
an:
	ap = 0
	goto ao
ap:
	du = fZ
	goto aq
ar:
	bC = base.B2i32(l1 == 0) - 0
	goto n
bQ:
	bv = *(*int32)(unsafe.Add(a, _consts[82]))
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dG = bv - f3
	if dG != 0 {
		J = dG
		goto e
	}
	dH = bv<<2 - 4
	bw = dH + aq
	dI = bv + 1
	bx = ar + dH
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = dI - 1
	if dJ <= 0 {
		goto bS
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bw)))
	dL = *(*int32)(unsafe.Add(a, uint32(bx)))
	dM = 4
	if dL == dK {
		bw = bw - dM
		dI = dJ
		bx = bx - dM
		goto bR
	}
	if uint32(dK) < uint32(dL) {
		goto bT
	}
	dN = -1
bU:
	J = dN
	goto e
as:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if f2&4 == 0 {
		goto bQ
	}
	goto at
au:
	k = s
	goto av
bS:
	bC = 0
	goto n
bT:
	dN = 1
	goto bU
ay:
	f4 = *(*int32)(unsafe.Add(a, uint32(ar+k<<2)))
	if f4 != 0 {
		goto bV
	}
	at = -1
bW:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	dP = at ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dP
	dQ = 1
	by = dP&dQ | at&as
	bz = k + dQ
	goto az
bV:
	at = 0
	goto bW
aB:
	av = 0
	goto aC
aD:
	aw = 0
	goto aE
aF:
	f7 = *(*int32)(unsafe.Add(a, uint32(aq+k<<2)))
	if f7 != 0 {
		goto bX
	}
	ax = -1
bY:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	d0 = ax ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d0
	bA = k + 1
	bB = d0 | ax&I
	goto aG
bX:
	ax = 0
	goto bY
aI:
	az = 0
	goto aJ
aK:
	aA = 0
	goto aL
aM:
	d8 = ga
	goto aN
aO:
	bP = base.B2i32(l1 == 0) - 0
	goto p
bZ:
	bI = *(*int32)(unsafe.Add(a, _consts[85]))
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ek = bI - ge
	if ek != 0 {
		O = ek
		goto f
	}
	el = bI<<2 - 4
	bJ = el + aB
	em = bI + 1
	bK = aC + el
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = em - 1
	if en <= 0 {
		goto b1
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ep = *(*int32)(unsafe.Add(a, uint32(bK)))
	eq = 4
	if ep == eo {
		bJ = bJ - eq
		em = en
		bK = bK - eq
		goto b0
	}
	if uint32(eo) < uint32(ep) {
		goto b2
	}
	er = -1
b3:
	O = er
	goto f
aP:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if gd&4 == 0 {
		goto bZ
	}
	goto aQ
aR:
	l = u
	goto aS
b1:
	bP = 0
	goto p
b2:
	er = 1
	goto b3
aV:
	gf = *(*int32)(unsafe.Add(a, uint32(aC+l<<2)))
	if gf != 0 {
		goto b4
	}
	aE = -1
b5:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aE
	et = aE ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = et
	eu = 1
	bL = et&eu | aE&aD
	bM = l + eu
	goto aW
b4:
	aE = 0
	goto b5
aY:
	aG = 0
	goto aZ
a0:
	aH = 0
	goto a1
a2:
	gi = *(*int32)(unsafe.Add(a, uint32(aB+l<<2)))
	if gi != 0 {
		goto b6
	}
	aI = -1
b7:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	eE = aI ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eE
	bN = l + 1
	bO = eE | aI&N
	goto a3
b6:
	aI = 0
	goto b7
a5:
	aK = 0
	goto a6
a7:
	aL = 0
	goto a8
a9:
	eM = gl
	goto ba
bb:
	b2 = base.B2i32(l1 == 0) - 0
	goto r
b8:
	bV = *(*int32)(unsafe.Add(a, _consts[88]))
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eY = bV - gq
	if eY != 0 {
		S = eY
		goto g
	}
	eZ = bV<<2 - 4
	bW = eZ + aM
	e0 = bV + 1
	bX = aN + eZ
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = e0 - 1
	if e1 <= 0 {
		goto ca
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	e3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	e4 = 4
	if e3 == e2 {
		bW = bW - e4
		e0 = e1
		bX = bX - e4
		goto b9
	}
	if uint32(e2) < uint32(e3) {
		goto cb
	}
	e5 = -1
cc:
	S = e5
	goto g
bc:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if gp&4 == 0 {
		goto b8
	}
	goto bd
be:
	n = w
	goto bf
ca:
	b2 = 0
	goto r
cb:
	e5 = 1
	goto cc
bi:
	gr = *(*int32)(unsafe.Add(a, uint32(aN+n<<2)))
	if gr != 0 {
		goto cd
	}
	aP = -1
ce:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aP
	e7 = aP ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e7
	e8 = 1
	bY = e7&e8 | aP&aO
	bZ = n + e8
	goto bj
cd:
	aP = 0
	goto ce
bl:
	aR = 0
	goto bm
bn:
	aS = 0
	goto bo
bp:
	gu = *(*int32)(unsafe.Add(a, uint32(aM+n<<2)))
	if gu != 0 {
		goto cf
	}
	aT = -1
cg:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aT
	fi = aT ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fi
	b0 = n + 1
	b1 = fi | aT&R
	goto bq
cf:
	aT = 0
	goto cg
bs:
	aV = 0
	goto bt
bu:
	aW = 0
	goto bv
bx:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ft != 0 {
		goto ch
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fu = gC - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fu
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(gD+fu<<2)))
	if uint32(b3) <= uint32(aX) {
		goto t
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = b3 - aX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b4 - aY
	b5 = 1
	fv = (b4 - b5) & 15
	if aY&b5 == 0 {
		b7 = aY
		b8 = fv
		goto u
	}
	b6 = 1
	fw = aY - b6
	if b4&15 != b6 {
		b7 = fw
		b8 = fv - b6
		goto u
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gF
	b7 = fw
	b8 = 15
u:
	if b3 == aX+b5 {
		goto t
	}
	fx = b7
	b9 = b8
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b9 == 0 {
		goto cj
	}
	ca = b9 - 1
ck:
	if ca != 0 {
		goto cl
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gJ
	fy = 15
cm:
	fz = fx - 2
	if fz != 0 {
		fx = fz
		b9 = fy
		goto ci
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aX
	goto s
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ft - 1
	goto s
cj:
	gG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gH
	ca = 15
	goto ck
cl:
	fy = ca - 1
	goto cm
}
func Fn7214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, c, e, k, f, l, n, o, p, q, r, s, i, t, u int32
	var v, g int32
	var h int64
	d = 0
	j = m.G0
	c = j - 48
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = d
	h = 0
	*(*int64)(unsafe.Add(b, uint32(c)+36)) = h
	*(*int64)(unsafe.Add(b, uint32(c)+28)) = h
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	if l0 == d {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e == 0 {
		goto b
	}
	if e == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)))
	f = k
f:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = f
	if f != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562545)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11752(m, 59, 101, 8894962, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = d
c:
	m.G0 = c + 48
	m.StepsLeft = a
	return g
g:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if p != 0 {
		goto h
	}
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562545)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11752(m, 59, 786693, i, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = d
	goto c
e:
	f = -1
	goto f
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	u = Fn7215(m, c+8)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = base.B2i32(0 < u)
	goto c
h:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if q != 0 {
		goto i
	}
	goto d
	goto d
}
func Fn7378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, l, h, n, o, e, p, q, i, r, j, k, s, t int32
	var d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	f = 1
	switch l1 - f {
	case 0:
		goto b
	case 1:
		goto e
	case 2:
		goto c
	case 3, 4, 5, 6, 7, 8:
		goto d
	case 9:
		goto f
	case 10, 11:
		d = f
		goto a
	default:
	}
	switch l1 - 128 {
	case 0:
		goto b
	default:
	case 5:
		goto c
	}
d:
	d = 0
a:
	m.StepsLeft = a
	return d
f:
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if j != 0 {
		d = j
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if k == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	s = Fn6341(m, k, 10, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	m.StepsLeft = a
	return s
c:
	r = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a
	return r
b:
	e = 0
	if l2 < e {
		d = e
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = *(*int32)(unsafe.Add(b, uint32(c)+16))
	i = p + q
	if i < l2 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i - l2
	m.StepsLeft = a
	return 1
e:
	g = 0
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g < l {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if h == 0 {
		d = 1
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn6341(m, h, 2, l2, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return n
	}
g:
	m.StepsLeft = a
	return 0
}
func Fn7443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, u, v, w, x, c, e, y, z, n, g, o, A, B, C int32
	var D, p, j, E, q, k, r, s, h, F, l, t, G, f int32
	d = 0
	if l0 == d {
		f = d
		goto a
	}
	switch l1 + 1 {
	case 0:
		goto e
	default:
		c = l1
	case 4:
		goto f
	}
b:
	e = -588
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[89])))
	if y == c {
		goto h
	}
i:
	s = e + 12
	if s != 0 {
		e = s
		goto g
	}
	f = d
a:
	m.StepsLeft = a
	return f
c:
	G = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = G | t
	f = 1
	goto a
e:
	m.StepsLeft = a - 1
	x = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	c = x
	goto b
f:
	i = 3
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if u != 68 {
		c = i
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if v != 73 {
		c = i
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if w != 82 {
		c = i
		goto b
	}
	t = 10502
	goto c
j:
	h = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[90])))
	if base.B2i32(h == 0)|h&65536 != 0 {
		f = d
		goto a
	}
	if uint32(h) <= 30 {
		goto k
	}
	l = 0
l:
	if l == 0 {
		f = d
		goto a
	}
	t = l
	goto c
h:
	z = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[91])))
	n = 0
	if c == n {
		goto m
	}
	g = n
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = z + g
	A = int32(*(*int8)(unsafe.Add(b, uint32(o))))
	m.StepsLeft = a - 1
	B = Fn6294(m, A)
	b = m.M
	a = m.StepsLeft
	C = int32(*(*int8)(unsafe.Add(b, uint32(l0+g))))
	m.StepsLeft = a - 1
	D = Fn6294(m, C)
	b = m.M
	a = m.StepsLeft
	p = B - D
	if p != 0 {
		k = p
		goto d
	}
	j = 0
	E = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if E == j {
		k = j
		goto d
	}
	q = g + 1
	if uint32(q) < uint32(c) {
		g = q
		goto n
	}
	k = j
d:
	r = k
o:
	if r == 0 {
		goto j
	}
	goto i
m:
	r = 0
	goto o
k:
	F = *(*int32)(unsafe.Add(b, uint32(h<<2)+uint32(_consts[92])))
	l = F
	goto l
}
func Fn7480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, x, e, l, y, z, n, A, c, o, B, g, p, q, d, h int32
	var C, D, E, i, r, s, j, F, t, G, H, I, u, v, J, w int32
	var K, L, N, O, P, Q, R, S, T, k int32
	f = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	if l1 != 0 {
		goto e
	}
	l = f
f:
	if l == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	g = B
i:
	p = 0
	if p < g {
		goto j
	}
	q = p
k:
	d = f
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == q {
		goto b
	}
	h = 0
	if base.B2i32(c == h)|base.B2i32(d < h) != 0 {
		i = h
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)))
	if C <= d {
		i = 0
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+4))
	E = *(*int32)(unsafe.Add(b, uint32(D+d<<2)))
	i = E
c:
	r = d + 1
	s = *(*int32)(unsafe.Add(b, uint32(i)))
	j = *(*int32)(unsafe.Add(b, uint32(s)+12))
	F = *(*int32)(unsafe.Add(b, uint32(o)+12))
	t = j - F
	if t != 0 {
		goto m
	}
	if j == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(b, uint32(s)+16))
	H = *(*int32)(unsafe.Add(b, uint32(o)+16))
	m.StepsLeft = a - 1
	I = Fn23700(m, G, H, j)
	b = m.M
	a = m.StepsLeft
	u = I
o:
	v = u
p:
	if v != 0 {
		d = r
		goto l
	}
	if r == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, w, 8524494)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	N = Fn6581(m, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn6573(m, N)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = P
	m.StepsLeft = a - 1
	Fn11752(m, 11, 140, 8512693, e)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = w
d:
	m.G0 = e + 16
	m.StepsLeft = a
	return k
e:
	l = l0
	goto f
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8524494)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 786690, n, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		k = f
		goto d
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	S = Fn7479(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = S
	goto d
h:
	g = -1
	goto i
j:
	q = g
	goto k
m:
	u = t
	goto o
n:
	v = 0
	goto p
}
func Fn7483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, w, e, x, y, n, z, c, g, A, B, h, o, p, d, i int32
	var C, D, E, j, q, r, k, F, s, G, H, I, t, u, J, v int32
	var K, L, N, O, P, Q, l int32
	f = 0
	w = m.G0
	e = w - 16
	m.G0 = e
	if l0 == f {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6571(m, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, v, 8882808)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn6573(m, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = L
	m.StepsLeft = a - 1
	Fn11752(m, 11, 140, 8512693, e)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = v
c:
	m.G0 = e + 16
	m.StepsLeft = a
	return l
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8882808)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 786690, n, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		l = f
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	P = Fn7482(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = P
	goto c
f:
	if c == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	h = B
i:
	o = 0
	if o < h {
		goto j
	}
	p = o
k:
	d = f
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == p {
		goto b
	}
	i = 0
	if base.B2i32(c == i)|base.B2i32(d < i) != 0 {
		j = i
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)))
	if C <= d {
		j = 0
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+4))
	E = *(*int32)(unsafe.Add(b, uint32(D+d<<2)))
	j = E
d:
	q = d + 1
	r = *(*int32)(unsafe.Add(b, uint32(j)))
	k = *(*int32)(unsafe.Add(b, uint32(r)+12))
	F = *(*int32)(unsafe.Add(b, uint32(g)+12))
	s = k - F
	if s != 0 {
		goto m
	}
	if k == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(b, uint32(r)+16))
	H = *(*int32)(unsafe.Add(b, uint32(g)+16))
	m.StepsLeft = a - 1
	I = Fn23700(m, G, H, k)
	b = m.M
	a = m.StepsLeft
	t = I
o:
	u = t
p:
	if u != 0 {
		d = q
		goto l
	}
	if q == 0 {
		goto b
	}
	goto g
h:
	h = -1
	goto i
j:
	p = h
	goto k
m:
	t = s
	goto o
n:
	u = 0
	goto p
}
func Fn7518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, r, d, s, e, f, t, c, i, u, v, w, g, l, x, j int32
	var n, y, z, A, o, B, C, D, E, p, F, G, q, H, I, k int32
	_ = D
	h = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	if l2 == h {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(l2)))
	e = s
e:
	m.StepsLeft = a - 1
	f = Fn6263(m, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f != 0 {
		goto f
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
	Fn11751(m, 9059171, 0, 8878963)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524303, q, q)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6261(m, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = h
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return k
d:
	e = -1
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	if 0 < e {
		goto g
	}
h:
	k = f
	goto b
g:
	c = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = 0
	if base.B2i32(l2 == i)|base.B2i32(c < i) != 0 {
		g = i
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	if u <= c {
		g = 0
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	w = *(*int32)(unsafe.Add(b, uint32(v+c<<2)))
	g = w
c:
	l = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if l == 0 {
		goto j
	}
	j = l
k:
	m.StepsLeft = a - 1
	n = Fn6575(m, j, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	D = Fn6273(m, f, n)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = c + 1
	if e != p {
		c = p
		goto i
	}
	goto h
j:
	x = *(*int32)(unsafe.Add(b, uint32(g)+4))
	j = x
	goto k
l:
	m.StepsLeft = a - 1
	Fn6276(m, f, 3480)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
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
	Fn11751(m, 9059171, o, 8878963)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	m.StepsLeft = a - 1
	Fn11752(m, 34, 110, 8524179, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = o
	goto b
}
func Fn7631(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, s, k, e, f, t, u, v, d, g, l, w, x int32
	var n, o, p, y, z, q, A, r, B, C, D, E, F, G, H, I int32
	var J int32
	_ = w
	h = 0
	if l0 == h {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	j = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = i - j
	if j < i {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	k = s
f:
	if 0 < k {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn6261(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6276(m, C, 3556)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6289(m, 4, l0, l0 - -64)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn7590(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	Fn11768(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
e:
	k = -1
	goto f
g:
	e = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	if base.B2i32(c == f)|base.B2i32(e < f) != 0 {
		d = f
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	if t <= e {
		d = 0
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	v = *(*int32)(unsafe.Add(b, uint32(u+e<<2)))
	d = v
d:
	g = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if g == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if l != 0 {
		goto j
	}
	o = g
k:
	p = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if p == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn11758(m, d, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = e + 1
	if c == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	r = A
m:
	if q < r {
		e = q
		goto i
	}
	goto h
j:
	m.StepsLeft = a - 1
	w = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if n == 0 {
		goto b
	}
	o = n
	goto k
a:
	m.StepsLeft = a
	return
l:
	r = -1
	goto m
}
func Fn7643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, i, d, c, j, k, g, l, n, o, p, q, h, r, s int32
	var t int32
	e = 0
	if l0|l1 == e {
		goto c
	}
	if l1 == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn6554(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn11755(m, 16, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn6265(m, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	if g == 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
g:
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if l0 == 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
i:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn6561(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6561(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8415862)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524303, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = 16
	goto g
h:
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto j
}
func Fn7671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, p, g, h, q, r, s, t, u, v, w, x, y, z, e int32
	var A, B, i, d, C, j, k, l, n, D, o, E int32
	f = *(*int32)(unsafe.Add(b, uint32(l2)+28))
	m.StepsLeft = a - 1
	c = Fn11755(m, 8, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	if c == g {
		goto e
	}
	m.StepsLeft = a - 1
	h = Fn7634(m, l1, 1, f, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == 1 {
		goto f
	}
	o = h
g:
	m.StepsLeft = a - 1
	Fn7632(m, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = a
		return o
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto d
e:
	m.StepsLeft = a
	return -1
f:
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	s = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, r)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	w = Fn7672(m, l1, v, -1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(l0))) = y
	m.StepsLeft = a - 1
	Fn7632(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	e = Fn7638(m, l1, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	i = 0
	m.StepsLeft = a - 1
	d = Fn7673(m, l1, i, e, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	if d != 0 {
		goto i
	}
	n = i
j:
	m.StepsLeft = a - 1
	Fn7695(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = n
	goto g
h:
	m.StepsLeft = a - 1
	Fn7632(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
i:
	j = 1
	k = *(*int32)(unsafe.Add(b, uint32(d)+112))
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = k + j
	if 0 < k {
		goto k
	}
	l = -1
l:
	n = l
	goto j
k:
	l = j
	goto l
}
func Fn7941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, i, d, j, f, g, e, h, k, l, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+132))
	if a&4 == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+140)))
	if i&2 == 0 {
		return 0
	}
c:
	d = a & 2
	if l2 != 0 {
		goto d
	}
	if d == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if k&136 != 0 {
		goto b
	}
	return 0
a:
	return c
d:
	if d == 0 {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if j&4 == 0 {
		return 0
	}
e:
	f = 1
	if a&f != 0 {
		goto f
	}
	g = 8256
	if base.B2i32(a&g == g)|d != 0 {
		c = f
		goto a
	}
	e = 0
	if a&8 == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+144))
	if h&7 == 0 {
		c = e
		goto a
	}
	return int32(uint32(h)>>2) & 1
f:
	return int32(uint32(a)>>4) & 1
b:
	if a&8 == 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+144)))
	if l&128 == 0 {
		return 0
	}
g:
	c = 1
	goto a
}
func Fn7942(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, i, e, j, f, g, d, h, k, l, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+132))
	if a&4 == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+140)))
	if i&17 == 0 {
		return 0
	}
c:
	if l2 != 0 {
		goto d
	}
	if a&8 == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+144)))
	if k&64 != 0 {
		goto b
	}
	return 0
a:
	return c
d:
	e = a & 2
	if e == 0 {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if j&4 == 0 {
		return 0
	}
e:
	f = 1
	if a&f != 0 {
		goto f
	}
	g = 8256
	if base.B2i32(a&g == g)|e != 0 {
		c = f
		goto a
	}
	d = 0
	if a&8 == d {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+144))
	if h&7 == 0 {
		c = d
		goto a
	}
	return int32(uint32(h)>>2) & 1
f:
	return int32(uint32(a)>>4) & 1
b:
	if a&2 == 0 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if l&168 == 0 {
		return 0
	}
g:
	c = 1
	goto a
}
func Fn7981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, n, c, f, o, i, p, j, d, q, r, s, t, k, u, v int32
	var g, w, x, y, z, A, B, C, D, l, E, F, e int32
	h = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	f = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if f == h {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	i = o
d:
	if f == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = p
f:
	m.StepsLeft = b - 1
	d = Fn8423(m, i, l3, j)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn7965(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	g = Fn7967(m, d, c+12, c+8, l4, u, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 < g {
		goto i
	}
	m.StepsLeft = b - 1
	Fn8422(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g != 0 {
		e = g
		goto b
	}
	l = 0
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn11758(m, E, 9059171, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = l
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	i = 0
	goto d
e:
	j = 0
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	e = -1
	goto b
h:
	m.StepsLeft = b - 1
	Fn8422(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = -1
	goto b
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn11760(m, x, y, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b - 1
	Fn8422(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 1
	goto b
}
func Fn8124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, f, p, g, h, q, c, r, e, s, t, u, v, i, w int32
	var x, y, j, z, A, B, C, k, l, D, E, d int32
	m.StepsLeft = a - 1
	n = Fn8114(m, l2, base.B2i32(l1 == 8192))
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn8115(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f <= 0 {
		d = f
		goto b
	}
	if l3 != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = l1
	m.StepsLeft = a - 1
	D = Fn8116(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
e:
	g = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	h = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	q = *(*int32)(unsafe.Add(b, uint32(l2)+48))
	m.StepsLeft = a - 1
	c = Fn6440(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	e = 0
	if base.B2i32(g == e)|base.B2i32(h == e) == e {
		goto h
	}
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
	Fn11751(m, 9059171, 0, 8492116)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 203, i, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6444(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn6444(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	z = Fn8114(m, l3, base.B2i32(l1 == 4096))
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		d = j
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8129(m, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = k
	l = *(*int32)(unsafe.Add(b, uint32(l3)+32))
	*(*int32)(unsafe.Add(b, uint32(l3)+32)) = l + 1
	if base.B2i32(k < l) == 0 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l3
	goto f
h:
	m.StepsLeft = a - 1
	s = Fn8078(m, g, h, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	goto c
	goto c
}
func Fn8154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, c, n, d, o, p, q, e, f, r, g, h, s, t int32
	var i, u, v, w int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	if k != 45643204 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	c = Fn7315(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	if l1&4 != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = t
	if l1&3 != 0 {
		goto b
	}
d:
	i = 84
	m.StepsLeft = a - 1
	u = Fn6287(m, 7, c+i, l0+i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn7316(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
f:
	d = 8
	m.StepsLeft = a - 1
	o = Fn7207(m, c+d, l0+d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = q
	if l1&2 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	f = Fn6513(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = f
	if f == 0 {
		goto b
	}
e:
	if l1&1 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	h = Fn6513(m, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = h
	if h == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn8193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, f, p, i, q, r, j, s, t, e, u, v, w, x, y int32
	var k, z, g, A, B, C, D, h, E, F, G, l, H, I, d, J int32
	var n int32
	c = 0
	o = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	f = Fn7248(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = i
	if f == i {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(f)+48))
	m.StepsLeft = a - 1
	e = Fn6440(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	n = c
e:
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8794036)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11752(m, 6, 224, j, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	v = *(*int32)(unsafe.Add(b, uint32(f)+16))
	w = *(*int32)(unsafe.Add(b, uint32(f)+12))
	x = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	y = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if y != 2 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn6447(m, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn6447(m, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	B = Fn8083(m, w, v, k, g, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		d = c
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	h = *(*int32)(unsafe.Add(b, uint32(D)))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if E != 113 {
		d = c
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h)+1)))
	if F != 120 {
		goto f
	}
	l = k
g:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = l
	m.StepsLeft = a - 1
	H = Fn8169(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = H
b:
	m.StepsLeft = a - 1
	Fn6444(m, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = d
	goto e
f:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(h)+1)))
	if G != 121 {
		d = c
		goto b
	}
	l = g
	goto g
}
func Fn8359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, e, c, l, n, o, p, q, r, h, s, t, u, g, v int32
	var w, x, i, y, z, A, B, C, D, E, F, j, G, d int32
	f = 0
	k = m.G0
	e = k - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if l == 1 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if q != r {
		d = f
		goto a
	}
	h = e + 12
	m.StepsLeft = b - 1
	s = Fn8360(m, l0, 0, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		d = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	g = Fn11754(m, u, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if g == 0 {
		d = f
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn8360(m, l0, g, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w != 0 {
		goto e
	}
	j = f
f:
	m.StepsLeft = b - 1
	Fn11760(m, g, i, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = j
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b - 1
	n = Fn8360(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		d = n
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	d = 1
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	E = Fn8343(m, l1, y, g, i, z, A, B, C, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	j = base.B2i32(E != 0)
	goto f
}
func Fn8477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, t, j, c, g, u, v, w, h, x, y, k, z, l, n, A int32
	var o, p, e, B, C, q, D, i, E, r, F, s, G, f int32
	d = 0
	if l0 == d {
		goto h
	}
	if l1 == 0 {
		f = d
		goto b
	}
	if l2&4 == 0 {
		goto c
	}
	if l0 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = t
j:
	if j <= 0 {
		goto c
	}
	c = d
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = 0
	if base.B2i32(l0 == g)|base.B2i32(c < g) != 0 {
		h = g
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	if u <= c {
		h = 0
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(b, uint32(v+c<<2)))
	h = w
e:
	m.StepsLeft = a - 1
	x = Fn8475(m, h, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto l
	}
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, r, 8431625)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, i, s, s)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = r
	goto b
h:
	i = 786690
	goto d
c:
	if l2&8 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	n = Fn7664(m, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	m.StepsLeft = a
	return base.B2i32(0 < n)
i:
	j = -1
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	k = c + 1
	if l0 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = z
n:
	if k < l {
		c = k
		goto k
	}
	goto c
m:
	l = -1
	goto n
f:
	o = l2 & 1
	if o != 0 {
		goto o
	}
g:
	e = 1
	m.StepsLeft = a - 1
	B = Fn6267(m, l0, l1, int32(uint32(l2)>>(uint(e)%32))&e-e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		f = e
		goto b
	}
	q = 524303
	if o == 0 {
		i = q
		goto d
	}
	m.StepsLeft = a - 1
	Fn7818(m, l1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = q
	goto d
o:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+112))
	*(*int32)(unsafe.Add(b, uint32(l1)+112)) = p + 1
	if base.B2i32(0 < p) == 0 {
		f = d
		goto b
	}
	goto g
	goto g
}
func Fn8505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, q, r, b, i, A, B, e, d, f, s, t, u, v, j, k int32
	var l, n, w, x, y, o, z, p, g int32
	h = 0
	if l1 != l3 {
		g = h
		goto a
	}
	q = l0 + l1
	r = l1 + l2
	b = -1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = l1 + b
	if i == -1 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(c, uint32(b+q))))
	if A != 64 {
		goto e
	}
f:
	if b != 0 {
		goto g
	}
h:
	if i != 0 {
		j = i
		goto i
	}
d:
	j = l1
i:
	k = 0
	if j == k {
		p = k
		goto b
	}
	l = l0
	n = l2
	w = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(l))))
	y = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	if x == y {
		goto k
	}
	p = x - y
b:
	g = base.B2i32(p == 0)
a:
	m.StepsLeft = a
	return g
e:
	B = int32(*(*uint8)(unsafe.Add(c, uint32(b+r))))
	if B != 64 {
		b = b - 1
		goto c
	}
	goto f
g:
	e = b
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(e+q))))
	if d == 0 {
		g = h
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(e+r))))
	if uint32((f-65)&255) < 26 {
		goto m
	}
	s = f
n:
	t = 255
	if uint32((d-65)&t) < 26 {
		goto o
	}
	u = d
p:
	if base.B2i32(f != d)&base.B2i32(s&t != u) != 0 {
		g = h
		goto a
	}
	v = e + 1
	if v != 0 {
		e = v
		goto l
	}
	goto h
m:
	s = f | 32
	goto n
o:
	u = d | 32
	goto p
k:
	o = 1
	z = w - o
	if z != 0 {
		l = l + o
		n = n + o
		w = z
		goto j
	}
	p = k
	goto b
}
func Fn8582(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var h, b, f, c, g, k, l, i, n, j, d int32
	h = 0
	if l0 == h {
		c = h
		goto a
	}
	b = *(*int32)(unsafe.Add(e, uint32(l0)))
	if b <= 649 {
		goto j
	}
	switch b - 650 {
	case 0, 3:
		goto c
	case 1, 4:
		goto d
	case 2, 5:
		goto e
	case 6, 7:
		goto f
	case 8, 9:
		goto g
	default:
		c = b
	}
a:
	m.StepsLeft = a - 1
	g = Fn6571(m, c)
	e = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	if g == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(e, uint32(g)+16))
	i = l
l:
	m.StepsLeft = a - 1
	Fn6561(m, g)
	e = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	if i != 0 {
		goto m
	}
	j = 0
n:
	d = j
b:
	m.StepsLeft = a
	return d
g:
	m.StepsLeft = a
	return 61
o:
	if b == 166 {
		d = f
		goto b
	}
	c = b
	goto a
f:
	m.StepsLeft = a
	return 30
e:
	m.StepsLeft = a
	return 429
d:
	m.StepsLeft = a
	return 425
c:
	m.StepsLeft = a
	return 421
i:
	m.StepsLeft = a
	return 5
j:
	f = 37
	if b <= 96 {
		goto p
	}
	switch b - 421 {
	case 0:
		goto c
	case 1, 2, 3, 5, 6, 7:
		c = b
		goto a
	case 4:
		goto d
	case 8:
		goto e
	default:
	}
	switch b - 97 {
	case 0:
		goto i
	case 1:
		d = f
		goto b
	default:
		goto o
	}
p:
	switch b - 30 {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6:
		c = b
		goto a
	case 7:
		d = f
		goto b
	default:
	}
	if b == 5 {
		goto i
	}
	if b != 61 {
		c = b
		goto a
	}
	goto g
h:
	m.StepsLeft = a
	return 0
k:
	i = 0
	goto l
m:
	j = c
	goto n
}
func Fn8748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, e, f, l, n, o, p, g, q, r, h, s, t, u int32
	var i, v, w, x, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	if l1 != 3 {
		d = -2
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(b, uint32(k)+72))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 672
	d = 1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	m.StepsLeft = a - 1
	l = Fn7912(m, e, c+8, c+4, c, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8612546)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786691, i, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = f
	goto b
f:
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = x
	d = 2
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	if o < 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if p == 1 {
		goto f
	}
	g = 139
h:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8610326)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, g, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
g:
	g = 150
	goto h
}
func Fn8811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, j, k, l, n, o, d, q, r, s, t, u, v, w, x int32
	var y, g, z, A, p, h, B, C, D, E, e, F, i int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(b, uint32(f)+8))
	k = *(*int32)(unsafe.Add(b, uint32(f)+64))
	l = *(*int32)(unsafe.Add(b, uint32(f)+68))
	n = *(*int32)(unsafe.Add(b, uint32(f)+16))
	o = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if base.B2i32(n == c)|(base.B2i32(j == c)|base.B2i32(o == c)) != 0 {
		i = c
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn7067(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		i = c
		goto c
	}
	m.StepsLeft = a - 1
	r = Fn7072(m, d, 8560527, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn7072(m, d, 8555379, o)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn7072(m, d, 8652248, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		e = c
		goto b
	}
	if k != 0 {
		goto d
	}
	g = 4
e:
	if l != 0 {
		goto f
	}
	p = g
g:
	m.StepsLeft = a - 1
	h = Fn7077(m, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	C = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l1, p, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6898(m, h)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = C
b:
	m.StepsLeft = a - 1
	Fn7068(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = e
c:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	x = Fn7072(m, d, 8797163, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		e = c
		goto b
	}
	g = 6
	goto e
f:
	m.StepsLeft = a - 1
	z = Fn7072(m, d, 8417031, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = c
		goto b
	}
	p = g | 1
	goto g
}
func Fn8871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, t, e, i, u, v, j, w, f, k, l, x, g, y, n, o int32
	var z, h, p, A, q, B, r, C, D, E, F, s, d int32
	c = 0
	t = m.G0
	e = t - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	i = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if i == c {
		goto c
	}
	h = i
d:
	if 8388607 < uint32(h) {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if uint32(p-256) < 4294967041 {
		d = c
		goto a
	}
	if l0 == 0 {
		goto e
	}
	r = l0
f:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	m.StepsLeft = a - 1
	D = Fn6397(m, r, h<<8+p, C, l1, e+12)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if D != 0 {
		goto g
	}
	s = 0
h:
	d = s
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
c:
	u = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if u == 0 {
		d = c
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	j = Fn8852(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	k = 58
	m.StepsLeft = a - 1
	l = Fn23705(m, f, k)
	b = m.M
	a = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if x == k {
		goto i
	}
	g = 0
j:
	if g == 0 {
		goto k
	}
	n = g - f
l:
	if j == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn8856(m, j, f, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if o == 0 {
		d = c
		goto a
	}
	h = o
	goto d
b:
	m.StepsLeft = a
	return 0
i:
	g = l
	goto j
k:
	m.StepsLeft = a - 1
	y = Fn23713(m, f)
	b = m.M
	a = m.StepsLeft
	n = y
	goto l
e:
	A = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	q = Fn11564(m, A, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if q == 0 {
		d = c
		goto a
	}
	r = q
	goto f
g:
	s = F
	goto h
}
func Fn8900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, f, k, w, l, n, c, x, y, d, o, g, p, z, q, r int32
	var e, A, B, h, i, C, D, E, F, G, s, H, t, u, v, I int32
	var J, K, L int32
	if l2 != 0 {
		d = l2
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto c
	}
	f = l1
	k = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn23706(m, 8795468, k)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto h
	}
	l = f + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		f = l
		k = n
		goto g
	}
c:
	c = 0
i:
	if c == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if x != 4 {
		goto k
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = y
b:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto d
	}
	g = l1
	p = o
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn23706(m, 8505588, p)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto m
	}
	q = g + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		g = q
		p = r
		goto l
	}
d:
	e = 0
n:
	if e != 0 {
		goto o
	}
	h = 0
p:
	if d != 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	if u != 0 {
		v = u
		goto e
	}
	m.StepsLeft = a
	return 1
h:
	c = f
	goto i
j:
	d = 0
	goto b
k:
	m.StepsLeft = a
	return 0
m:
	e = g
	goto n
o:
	A = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if A == 4 {
		B = *(*int32)(unsafe.Add(b, uint32(e)+8))
		h = B
		goto p
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	I = Fn8899(m, v, l1, 0, l3, h)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn7028(m, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto f
q:
	m.StepsLeft = a - 1
	i = Fn8662(m, l4, d, h)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn7028(m, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i != 0 {
		goto s
	}
	s = 0
t:
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	m.StepsLeft = a - 1
	Fn6769(m, i)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	if t == 0 {
		goto f
	}
	v = t
	goto e
a:
	m.StepsLeft = a
	return 0
s:
	m.StepsLeft = a - 1
	F = Fn8665(m, i)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = F
	goto t
r:
	m.StepsLeft = a
	return 1
}
func Fn8962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, e, f, g, i, s, t, u, j, d, k, l, n, o int32
	var p, h, v, w, x, y, z int32
	q = m.G0
	c = q - 16
	m.G0 = c
	if 1073741824 <= uint32(l3) {
		goto b
	}
	o = l1
	p = l2
	h = l3
c:
	if h != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	e = l1
	f = l2
	g = l3
	i = r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn8946(m, f, e, 1073741824, s, l0+32, c+8, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = j
	d = 1073741824
	k = e + d
	l = f + d
	n = g - d
	if g < d {
		e = k
		f = l
		g = n
		i = j
		goto f
	}
	o = k
	p = l
	h = n
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn8946(m, p, o, h, w, l0+32, c+12, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = z
	goto e
}
func Fn9043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, j, k, e, l, n, o, p, q, r, f, s, t int32
	var u, v, w, x, y, c int32
	d = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+788)) = 0
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	h = g&253 | l6<<1
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(h)
	if l3 != 0 {
		goto c
	}
d:
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	x = Fn9054(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
b:
	m.StepsLeft = a
	return c
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if i != l4 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	n = Fn8927(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+776)) = 1
	goto d
g:
	if !(uint32(l4-16) <= 4294967280) {
		*(*int32)(unsafe.Add(b, uint32(l0)+64)) = l4
		goto h
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8449530)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 109, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if p != l2 {
		goto i
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = d
		goto b
	}
	goto f
i:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8449530)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 105, f, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, i, j, k, l, f, g, n, o, p, h, q, r, s, t int32
	var u, v, w, x, y, d int32
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = c
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	i = e&253 | l6<<1
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(i)
	if l3 != 0 {
		goto d
	}
	if e&4 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	f = 2
	if uint32(f) < uint32(l-f) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+32, l0, g)
b:
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	x = Fn8911(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = base.B2i32(x != 0)
c:
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	j = Fn8927(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	d = c
	goto c
a:
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if n != l2 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		d = c
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	w = v | 8
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(w)
	goto f
g:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8448895)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 105, h, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn9317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, g, aC, e, o, p, q, H, aD, r, c, aE, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, s, t, V, h, u, W, X, Y int32
	var Z, v, w, x, aF, aG, aH, i, aa, ab, j, ac, ad, ae, af, ag int32
	var k, f, ah, aI, y, d, aJ, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, z, A, av, l, B, aw, ax, ay, az, C, D, E int32
	var aK, aL, aM, n, F, aA, G, aN int32
	aB = m.G0
	g = aB - 16
	m.G0 = g
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aC
	if 1073741824 <= uint32(l3) {
		e = l0 + 32
		o = l1
		p = l2
		q = l3
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			H = g + 12
			aD = m.G0
			r = 16
			c = aD - r
			m.G0 = c
			aE = *(*int32)(unsafe.Add(a, uint32(H)))
			I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
			*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(I)
			J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
			*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(J)
			K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
			*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(K)
			L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
			*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(L)
			N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
			*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(N)
			O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
			*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(O)
			P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
			*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(P)
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Q)
			R = 8
			S = 24
			T = L | K<<(uint(R)%32) | J<<(uint(r)%32) | I<<(uint(S)%32)
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
			U = Q | P<<(uint(R)%32) | O<<(uint(r)%32) | N<<(uint(S)%32)
			*(*int32)(unsafe.Add(a, uint32(c))) = U
			s = p
			t = o
			V = 1073741824
			h = aE & 7
			u = 0
			W = T
			X = U
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if h == 0 {
					m.StepsLeft = b - 1
					Fn9290(m, c, l0+128, l0+256, l0+384)
					a = m.M
					b = m.StepsLeft
					Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
					Z = *(*int32)(unsafe.Add(a, uint32(c)))
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
					v = u + 1
					w = Y
					x = Z
				} else {
					v = u
					w = W
					x = X
				}
				aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+h))))
				aG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
				aH = aF ^ aG
				*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aH)
				i = 1
				aa = (h + i) & 7
				ab = V - i
				if ab != 0 {
					s = s + i
					t = t + i
					V = ab
					h = aa
					u = v
					W = w
					X = x
					continue
				}
				break
				break
			}
			if v == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
				*(*int32)(unsafe.Add(a, uint32(e))) = x
			}
			*(*int32)(unsafe.Add(a, uint32(H))) = aa
			m.G0 = c + 16
			j = 1073741824
			ac = o + j
			ad = p + j
			ae = q - j
			if q < j {
				o = ac
				p = ad
				q = ae
				continue
			}
			break
			break
		}
		af = ac
		ag = ad
		k = ae
	} else {
		af = l1
		ag = l2
		k = l3
	}
	if k != 0 {
		f = l0 + 32
		ah = g + 12
		aI = m.G0
		y = 16
		d = aI - y
		m.G0 = d
		aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
		*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ai)
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
		*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(aj)
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
		*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(ak)
		al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
		*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(al)
		am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
		*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(am)
		an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
		*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(an)
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
		*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ao)
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ap)
		aq = 8
		ar = 24
		as = al | ak<<(uint(aq)%32) | aj<<(uint(y)%32) | ai<<(uint(ar)%32)
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
		at = ap | ao<<(uint(aq)%32) | an<<(uint(y)%32) | am<<(uint(ar)%32)
		*(*int32)(unsafe.Add(a, uint32(d))) = at
		au = aJ & 7
		if k == 0 {
			G = au
		} else {
			z = ag
			A = af
			av = k
			l = au
			B = 0
			aw = as
			ax = at
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if l == 0 {
					m.StepsLeft = b - 1
					Fn9290(m, d, l0+128, l0+256, l0+384)
					a = m.M
					b = m.StepsLeft
					ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
					*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
					az = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
					C = B + 1
					D = ay
					E = az
				} else {
					C = B
					D = aw
					E = ax
				}
				aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+l))))
				aL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
				aM = aK ^ aL
				*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aM)
				n = 1
				F = (l + n) & 7
				aA = av - n
				if aA != 0 {
					z = z + n
					A = A + n
					av = aA
					l = F
					B = C
					aw = D
					ax = E
					continue
				}
				break
				break
			}
			if C == 0 {
				G = F
			} else {
				*(*int32)(unsafe.Add(a, uint32(f)+4)) = D
				*(*int32)(unsafe.Add(a, uint32(f))) = E
				G = F
			}
		}
		*(*int32)(unsafe.Add(a, uint32(ah))) = G
		m.G0 = d + 16
	} else {
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aN
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
}
func Fn9319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, o, c, p, f, e, i, q, j, g, d, k, r, s, l, t int32
	var u, v, n int32
	h = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+14)) = uint8(h)
	p = int32(*(*int8)(unsafe.Add(b, uint32(l0)+80)))
	if p < h {
		f = l3
	} else {
		f = l3 << 3
	}
	if f != 0 {
		e = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = int32(uint32(e) >> 3)
			q = int32(*(*uint8)(unsafe.Add(b, uint32(l2+i))))
			j = 7
			g = e & j
			d = 1
			k = 128
			r = (0 - int32(uint32(q)>>(uint(g^j)%32))&d) & k
			*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(r)
			s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			m.StepsLeft = a - 1
			Fn9316(m, c+15, c+14, d, d, l0+128, l0+256, l0+384, l0+32, int32(uint32(s)>>(uint(d)%32))&d)
			b = m.M
			a = m.StepsLeft
			l = l1 + i
			t = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
			u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+14)))
			v = t&(int32(-129)>>(uint(g)%32)) | int32(uint32(u&k)>>(uint(g)%32))
			*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(v)
			n = e + d
			if f != n {
				e = n
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return 1
}
func Fn9684(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, e, f, k, l, n, o, p, q, r, g, h, s, t, u int32
	var v, w int32
	var d, i int64
	j = m.G0
	c = j - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l0 + 32
	m.StepsLeft = b - 1
	Fn8894(m, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn11758(m, l, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn11760(m, o, p, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = r
d:
	h = 8951619
	m.StepsLeft = b - 1
	s = Fn23713(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8428640
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = i
	m.StepsLeft = b - 1
	t = Fn8897(m, f, c, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 2048
	w = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = w
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	g = 0
	goto d
e:
	m.StepsLeft = b - 1
	Fn8894(m, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, z, d, n, A, B, C, o, D, p, f, q, E, r, s, g int32
	var h, t, F, G, H, I, u, i, v, J, w, x, j, k, y, K int32
	var L, N, O, P, Q, c, R, e int32
	l = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	m.StepsLeft = a - 1
	A = Fn9774(m, l0, l1, d+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = l
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if C != 0 {
		e = 1
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o != 0 {
		goto g
	}
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto d
	}
	f = l1
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	E = Fn23706(m, 8795468, q)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		goto j
	}
	r = f + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		f = r
		q = s
		goto i
	}
d:
	g = 0
k:
	if g != 0 {
		goto l
	}
m:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto e
	}
	i = l1
	v = u
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	J = Fn23706(m, 8428640, v)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto o
	}
	w = i + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		i = w
		v = x
		goto n
	}
e:
	j = 0
p:
	if j != 0 {
		goto q
	}
f:
	m.StepsLeft = a - 1
	P = Fn9773(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
c:
	R = *(*int32)(unsafe.Add(b, uint32(l0)))
	if R == 0 {
		e = c
		goto b
	}
	e = c
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
g:
	D = *(*int32)(unsafe.Add(b, uint32(o)))
	if base.B2i32(D == 1) == 0 {
		e = 0
		goto b
	}
	goto h
j:
	g = f
	goto k
l:
	h = 0
	t = *(*int32)(unsafe.Add(b, uint32(n)))
	if t == h {
		c = h
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(t)))
	G = *(*int32)(unsafe.Add(b, uint32(F)+8))
	m.StepsLeft = a - 1
	H = Fn6738(m, g, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		c = h
		goto c
	}
	goto m
o:
	j = i
	goto p
q:
	k = 0
	y = *(*int32)(unsafe.Add(b, uint32(n+4)))
	if y == k {
		c = k
		goto c
	}
	m.StepsLeft = a - 1
	K = Fn8591(m, y)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn6738(m, j, K)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		c = k
		goto c
	}
	goto f
	goto f
}
func Fn9925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, z, k, e, l, A, n, o, f, p, B, C, D, E, F, q int32
	var G, r, g, s, H, t, u, h, I, J, v, i, w, K, x, y int32
	var j, L, N, O, P, Q, R, c int32
	d = 1
	if l1 == 0 {
		c = d
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		c = d
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	e = l1
	l = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	A = Fn23706(m, 8473559, l)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		goto j
	}
	n = e + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		e = n
		l = o
		goto i
	}
c:
	f = 0
k:
	if f == 0 {
		goto d
	}
	p = l0 + 12
	m.StepsLeft = a - 1
	B = Fn6722(m, f, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	if 511 < uint32(D) {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8491700)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 171, q, q)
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
	return c
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto e
	}
	g = l1
	s = r
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn23706(m, 8503117, s)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto n
	}
	t = g + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		g = t
		s = u
		goto m
	}
e:
	h = 0
o:
	if h == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	I = Fn6722(m, h, l0+20)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
j:
	f = e
	goto k
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a
	return 0
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto g
	}
	i = l1
	w = v
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	K = Fn23706(m, 8732752, w)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto q
	}
	x = i + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		i = x
		w = y
		goto p
	}
g:
	j = 0
r:
	if j == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	L = Fn6732(m, j, l0+16)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
	m.StepsLeft = a
	return 0
n:
	h = g
	goto o
h:
	O = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if O != 4096 {
		c = d
		goto b
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Q = Fn7909(m, l0+24, l0+44, l1, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = base.B2i32(Q != 0)
	goto b
q:
	j = i
	goto r
}
func Fn9927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, n, q, r, o, p, s, c, t, d, u, v, w, x, y int32
	var z, g, h, A, B, C, D, i, j, k, E, F, f int32
	var G, H, I, J, K, L int64
	e = 0
	if l0 == e {
		f = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 4096 {
		goto c
	}
	if l != 0 {
		f = e
		goto b
	}
	n = l0 + 24
	if n == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	r = *(*int32)(unsafe.Add(a, _consts[94]))
	G = *(*int64)(unsafe.Add(a, uint32(n)))
	H = *(*int64)(unsafe.Add(a, _consts[95]))
	I = *(*int64)(unsafe.Add(a, _consts[96]))
	J = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	o = base.B2i32(base.I64_extend_i32_u(q^r)|(G^H|(I^J)) == 0)
g:
	if o != 0 {
		goto c
	}
	p = 0
	i = p
	j = e
	k = p
d:
	m.StepsLeft = b - 1
	Fn6547(m, i)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8691(m, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = j
b:
	m.StepsLeft = b
	return f
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn8690(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	m.StepsLeft = b - 1
	d = Fn6546(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	y = Fn7881(m, c, v, w, x, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		i = d
		j = e
		k = c
		goto d
	}
	g = c + 52
	h = l0 + 24
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	K = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g))) = L
	B = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = B & -61441
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = D | C
	i = d
	j = c
	k = 0
	goto d
f:
	o = 1
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 5195
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	goto e
	goto e
}
func Fn9975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, o, p, g, q, r, s, t, e, u, f, v, w int32
	var x, y, z, A, d, B, h, i, C, D, E, F, G, H, j, I int32
	var J int32
	if l0 == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn8128(m, k, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
g:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if n == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f == 0 {
		goto e
	}
	if f == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	v = Fn6318(m, f, 8761160)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	x = Fn6318(m, f, 8761437)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	z = Fn6318(m, f, 8743282)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto o
	}
	d = -1
c:
	if d < 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	*(*int32)(unsafe.Add(b, uint32(B)+28)) = d
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if h != 0 {
		goto p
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
	Fn11751(m, 9059171, 0, 8555630)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 177, j, j)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn8129(m, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	o = Fn9954(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	goto b
j:
	if g == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	q = Fn6318(m, g, 8450430)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	s = Fn6318(m, g, 8657007)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto s
	}
	e = -1
d:
	if e < 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	*(*int32)(unsafe.Add(b, uint32(u)+20)) = e
	goto k
q:
	e = 1
	goto d
r:
	r = *(*int32)(unsafe.Add(b, _consts[97]))
	e = r
	goto d
s:
	t = *(*int32)(unsafe.Add(b, _consts[98]))
	e = t
	goto d
l:
	d = 4
	goto c
m:
	w = *(*int32)(unsafe.Add(b, _consts[99]))
	d = w
	goto c
n:
	y = *(*int32)(unsafe.Add(b, _consts[100]))
	d = y
	goto c
o:
	A = *(*int32)(unsafe.Add(b, _consts[101]))
	d = A
	goto c
p:
	m.StepsLeft = a - 1
	i = Fn8143(m, c, h)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+60)))
	if D&3 != 0 {
		goto t
	}
	if i <= 0 {
		goto b
	}
	m.StepsLeft = a
	return c
t:
	if i <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn8132(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	m.StepsLeft = a
	return c
}
func Fn9985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, w, c, x, l, h, n, y, o, p, e, i, z, A, B, C int32
	var D, E, F, G, H, q, j, r, I, s, t, f, J, u, K, k int32
	var v, g int32
	d = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	if l0 == d {
		g = d
		goto a
	}
	if l1 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if x == 0 {
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto c
	}
	h = l1
	n = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn23706(m, 8690837, n)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		goto g
	}
	o = h + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		h = o
		n = p
		goto f
	}
c:
	e = 0
h:
	if e != 0 {
		goto i
	}
j:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto d
	}
	j = l1
	r = q
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	I = Fn23706(m, 8582311, r)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		goto l
	}
	s = j + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		j = s
		r = t
		goto k
	}
d:
	f = 0
m:
	if f == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if J != 4 {
		g = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if u == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	K = Fn6318(m, u, 8855587)
	b = m.M
	a = m.StepsLeft
	k = base.B2i32(K == 0)
o:
	if k == 0 {
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = k
b:
	v = 1
p:
	g = v
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
g:
	e = h
	goto h
i:
	i = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = i
	z = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if z == i {
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if A == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	B = Fn6737(m, e, c+12, 0, c+8)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto q
	}
	if B == 0 {
		v = d
		goto p
	}
e:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11760(m, D, E, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(b, uint32(c)+12))
		*(*int32)(unsafe.Add(b, uint32(l0)+24)) = G
		H = *(*int32)(unsafe.Add(b, uint32(c)+8))
		*(*int32)(unsafe.Add(b, uint32(l0)+28)) = H
		goto j
	}
q:
	m.StepsLeft = a
	return 0
l:
	f = j
	goto m
n:
	k = 0
	goto o
}
func Fn10048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, n, c, o, p, q, r, s, t, d, h, j, u, v, g, w int32
	var x, i, k, l, y, z, e, A int32
	f = 0
	n = m.G0
	c = n - 144
	m.G0 = c
	m.StepsLeft = a - 1
	o = Fn8448(m, l0, l1, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 1 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn8454(m, l0, l3, 66)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 1 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn8459(m, l0, c, 136)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1 {
		e = f
		goto b
	}
	d = 0
	h = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(h+c))))
	m.StepsLeft = a - 1
	u = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, j&15, l4+d<<2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto d
	}
	g = d
e:
	m.StepsLeft = a - 1
	w = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, int32(uint32(j)>>4), l4+g<<2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	i = g
g:
	k = h + 1
	if k != 136 {
		d = i
		h = k
		goto c
	}
	l = 0
	m.StepsLeft = a - 1
	y = Fn8459(m, l0, c, 136)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		d = i
		h = l
		goto c
	}
	e = l
b:
	m.StepsLeft = a - 1
	Fn6420(m, c, 136)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.G0 = c + 144
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
d:
	if !(254 < d) {
		g = d + 1
		goto e
	}
	e = 1
	goto b
f:
	if !(254 < g) {
		i = g + 1
		goto g
	}
	e = 1
	goto b
}
func Fn10129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, g, l, i, n, e, o, p, q, r, s, t, u, v int32
	var w, x, y, h, z, j, A, f int32
	d = 0
	k = m.G0
	c = k - 4096
	m.G0 = c
	if l4 == d {
		f = d
		goto b
	}
	g = 0
	l = *(*int32)(unsafe.Add(b, uint32(l4)+32))
	if base.B2i32(l2 == g)|(base.B2i32(l3 == g)|(base.B2i32(l == g)|base.B2i32(l0 == g))) != 0 {
		f = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l4)))
	n = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if l1 != n {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn8446(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(i)+32))
	switch p - 1454 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
g:
	m.StepsLeft = a - 1
	Fn6420(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
h:
	m.StepsLeft = a - 1
	Fn8447(m, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = j
b:
	m.G0 = c + 4096
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	if h != 0 {
		j = 1
		goto h
	}
	goto g
f:
	m.StepsLeft = a - 1
	w = Fn10130(m, l0, l2, l3, c, e, l4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, c, 4096)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = w
	goto c
e:
	m.StepsLeft = a - 1
	t = Fn10130(m, l0, l2, l3, c, e, l4)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, c, 3072)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = t
	goto c
d:
	m.StepsLeft = a - 1
	q = Fn10130(m, l0, l2, l3, c, e, l4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, c, 2048)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = q
	goto c
}
func Fn10222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, g, n, c, o, p, q, i, r, j, h, s, t, u, v int32
	var w, x, f, y, k, z, A, e int32
	l = m.G0
	d = l - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(g)+144))
	c = *(*int32)(unsafe.Add(b, uint32(n)+12))
	if l3 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)+148))
	i = *(*int32)(unsafe.Add(b, uint32(q)+28))
	r = *(*int32)(unsafe.Add(b, uint32(g)+152))
	j = *(*int32)(unsafe.Add(b, uint32(r)+12))
	h = 0
	m.StepsLeft = a - 1
	s = Fn6700(m, l6, c, d+12)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		e = h
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, l5, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	w = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, l1, c, v, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		e = h
		goto b
	}
	f = l2 + 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2+l3) <= uint32(f) {
		goto e
	}
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, l5, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	z = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, k, c, k, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		f = f + 1
		goto d
	}
	e = h
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	o = Fn6712(m, l6, l1, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		e = o
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	e = 1
	goto b
}
func Fn10240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, l, n, o, i, j, p, k, q, r, s, t, u, v, w int32
	var x, y, e, z, A, B, C, f, D, E, F, G, H, g, I, h int32
	c = 0
	if base.B2i32(l1&3 == c)|base.B2i32(l0 == c) != 0 {
		h = c
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn7067(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		h = c
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if n == 0 {
		g = c
		goto b
	}
	if l1&1 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if o != 0 {
		goto f
	}
	i = 0
g:
	if i == 0 {
		goto d
	}
	j = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if p != 0 {
		goto h
	}
	k = j
i:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	r = *(*int32)(unsafe.Add(b, uint32(q)+12))
	m.StepsLeft = a - 1
	s = Fn7080(m, d, j, 8417031, k, r<<2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1 {
		g = c
		goto b
	}
d:
	if l1&2 != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	e = Fn7077(m, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		g = c
		goto b
	}
	m.StepsLeft = a - 1
	A = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, e, l3)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)))
	if C != 0 {
		goto l
	}
e:
	m.StepsLeft = a - 1
	Fn6898(m, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = A
b:
	m.StepsLeft = a - 1
	Fn7068(m, d)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = g
c:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
f:
	i = l0
	goto g
h:
	k = l0
	goto i
j:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	w = *(*int32)(unsafe.Add(b, uint32(v)+12))
	m.StepsLeft = a - 1
	x = Fn7080(m, d, 0, 8797163, u, w<<1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		g = c
		goto b
	}
	goto k
l:
	f = e + 20
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(f-12)))
	E = *(*int32)(unsafe.Add(b, uint32(f-8)))
	m.StepsLeft = a - 1
	Fn6420(m, D, E)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(f)))
	if G != 0 {
		f = f + 20
		goto m
	}
	goto e
	goto e
}
func Fn10813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, l, n, g, o, p, q, r, s, e, h, i, t, u int32
	var v, w, j, x, y, f int32
	d = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if l4 == d {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	q = *(*int32)(unsafe.Add(b, uint32(l4)))
	m.StepsLeft = a - 1
	r = Fn10812(m, l0, l2, l3, p, q, c+12, c+4, 0, l5, l6)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		f = d
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	i = Fn6673(m, 0, c+8, h, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6420(m, e, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
c:
	m.StepsLeft = a - 1
	Fn11758(m, e, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = i
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8412528)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 35, 786690, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		f = d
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
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8412528)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11752(m, 35, 101, j, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, d, I, J, K, L, N, O, P, k, e, Q, l, y, n int32
	var R, f, z, o, p, q, A, r, c, g, B, C, s, t, D, E int32
	var F, S, h, u, T, G, U, V, W, X, Y, Z, i int32
	var v, w, x, aa, ab, ac, ad int64
	j = 0
	H = m.G0
	d = H - 32
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if I == j {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	e = Fn11754(m, k, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if e == 0 {
		i = j
		goto b
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if y == l {
		u = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if k != R {
		u = l
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if 0 < z {
		goto f
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(n)+24))
	h = e + S
	aa = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ad
	u = 1
c:
	if u != 0 {
		i = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, G, 8402462)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	m.StepsLeft = b - 1
	Fn11752(m, 59, 786691, 8405069, d+16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn11758(m, Y, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = G
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return i
e:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8402462)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	m.StepsLeft = b - 1
	Fn11752(m, 57, 220, 8703960, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		i = j
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	o = y
	p = z
	q = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 0
	r = A
	c = A
	v = 0
	g = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = c + 12
	w = int64(*(*uint16)(unsafe.Add(a, uint32(r+o))))
	if c <= 51 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = w<<(uint(base.I64_extend_i32_u(c))%64) | v
	C = g + 8
	if B == 64 {
		goto k
	}
	x = int64(uint64(w) >> (uint(base.I64_extend_i32_u(64-c)) % 64))
	s = C
	t = c - 52
d:
	D = 2
	E = r + D
	if uint32(E-D) < 510 {
		r = E
		c = t
		v = x
		g = s
		goto i
	}
	F = 1
	if F < p {
		o = o + 512
		p = p - F
		q = q + 384
		goto h
	}
	goto g
j:
	x = w<<(uint(base.I64_extend_i32_u(c))%64) | v
	s = g
	t = B
	goto d
k:
	x = 0
	s = C
	t = 0
	goto d
}
func Fn11474(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, s, t, u, g, f, e, h, v int32
	var w, i, x, y, j, z, A, B, C, D, E, F int32
	var G, d int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn11755(m, 40, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	p = Fn8901(m, n, o, c+24, c+28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	t = Fn8901(m, r, s, c+16, c+20)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	g = 4
	f = c + g
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	j = 1
g:
	if j != 0 {
		G = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = G
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b - 1
	Fn8894(m, c+4)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn11758(m, A, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn11760(m, C, D, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn8451(m, h)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = w
		goto f
	}
	j = 0
	goto g
}
func Fn11731(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, k, l, n, d, g, o, p, h, i, q, r, j, s int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	e = -64
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = l0 + e
	f = c + 384
	k = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if k&1 != 0 {
		goto e
	}
f:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c+256))) = d
	*(*int32)(unsafe.Add(b, uint32(f))) = d
	*(*int32)(unsafe.Add(b, uint32(c+320))) = d
	*(*int32)(unsafe.Add(b, uint32(c+128))) = d
	*(*int32)(unsafe.Add(b, uint32(c+512))) = -1
	*(*int32)(unsafe.Add(b, uint32(c+192))) = d
	*(*int32)(unsafe.Add(b, uint32(c - -64))) = d
	g = c + 448
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	Fn11758(m, o, 9059171, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(g))) = h
	i = c + 576
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn11758(m, q, 9059171, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	j = e + 4
	if j != 0 {
		e = j
		goto d
	}
	m.StepsLeft = a - 1
	Fn11758(m, l0, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
e:
	l = *(*int32)(unsafe.Add(b, uint32(c+256)))
	m.StepsLeft = a - 1
	Fn11758(m, l, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
}
func Fn11770(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var c, a, g, h, l, n, o, p, i, j, f, e, k int32
	c = 3
	a = -2048
	g = 0
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	h = g << 3
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))))
	if l == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))))
	if n == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))))
	if o == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))))
	if p == 0 {
		goto f
	}
	i = 4
	j = a + 32
	if j != 0 {
		c = c + i
		a = j
		g = g + i
		goto b
	}
	m.StepsLeft = d
	return 0
a:
	k = 1
	*(*uint8)(unsafe.Add(b, uint32(e)+4)) = uint8(k)
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	m.StepsLeft = d
	return k
f:
	f = c
	e = a + 46109032
	goto a
e:
	f = c - 1
	e = h + 46106976
	goto a
d:
	f = c - 2
	e = h + 46106968
	goto a
c:
	f = c - 3
	e = h + 46106960
	goto a
}
func Fn11872(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, i, v, j, w, k, c, l, g, n, o, e, p, q, x int32
	var r, y, s, h, t, u, z int32
	d = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if f == 0 {
		goto b
	}
	if f == 34 {
		goto e
	}
	j = base.I32_extend8_s(f)
	if uint32(j) <= 127 {
		goto f
	}
	k = 0
g:
	if k == 0 {
		c = d
		goto c
	}
	d = d + 1
	goto d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	l = Fn23713(m, c)
	b = m.M
	a = m.StepsLeft
	if l <= 0 {
		goto a
	}
	g = c + l
	n = g - 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if o != 34 {
		goto h
	}
	t = n
	u = g
i:
	if u-2 == c {
		goto a
	}
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(z)
	m.StepsLeft = a
	return c
b:
	goto a
e:
	i = d + 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if v == 0 {
		goto b
	}
	c = i
	goto c
f:
	w = int32(*(*uint16)(unsafe.Add(b, uint32(j<<1)+uint32(_consts[106]))))
	k = base.B2i32(8&w != 0)
	goto g
h:
	e = g - 2
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = base.I32_extend8_s(p)
	if uint32(q) <= 127 {
		goto k
	}
	r = 0
l:
	if r == 0 {
		goto m
	}
	y = 0
	*(*uint8)(unsafe.Add(b, uint32(e+1))) = uint8(y)
	if uint32(e) < uint32(c) {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	h = e - 1
	if s != 34 {
		e = h
		p = s
		goto j
	}
	t = h + 1
	u = h + 2
	goto i
k:
	x = int32(*(*uint16)(unsafe.Add(b, uint32(q<<1)+uint32(_consts[106]))))
	r = base.B2i32(8&x != 0)
	goto l
m:
	m.StepsLeft = a
	return c
}
func Fn11965(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, j, k, l, n, o, p, q, e, r, s, f, t, g int32
	var u, h, v, w, x, y int32
	c = l0 + 4
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn6581(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d <= 204 {
		goto d
	}
	if d == 205 {
		goto e
	}
	if d == 786 {
		goto f
	}
	if d != 1059 {
		goto b
	}
g:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+12))
	m.StepsLeft = a
	return w + 8
h:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	y = *(*int32)(unsafe.Add(b, uint32(x)+8))
	m.StepsLeft = a
	return y + 4
c:
	m.StepsLeft = a
	return h
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	if r == 4 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, f, 8438558)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 46, 152, g, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = f
	goto c
f:
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+12))
	m.StepsLeft = a
	return q + 4
e:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+20))
	m.StepsLeft = a
	return o + 4
j:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a
	return l + 8
a:
	m.StepsLeft = a
	return 0
d:
	switch d - 21 {
	case 0:
		h = c
		goto c
	case 1, 4:
		goto h
	case 2:
		goto g
	default:
		goto b
	case 5:
		goto j
	}
i:
	m.StepsLeft = a
	return e + 4
}
func Fn12139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, j, k, f, g, h, i, b, c int32
	d = l0 - 6
	if 5 < uint32(d) {
		goto b
	}
	e = d << 2
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	f = j
	g = base.B2i32(k&l3 == 0)
c:
	if g != 0 {
		goto d
	}
	h = 0
e:
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	i = l1 + 4
	if 11 < uint32(l0) {
		c = i
		goto a
	}
	b = int32(1) << (uint(l0) % 32)
	if b&192 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 196621
	return l1 + 8
b:
	f = -2145910768
	g = 1
	goto c
d:
	h = l2 & 131072
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 - 2145910784
	return l1 + 4
a:
	return c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 458752
	c = l1 + 8
	goto a
g:
	if b&768 != 0 {
		goto h
	}
	if b&3072 == 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 589824
	return l1 + 8
}
func Fn12359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, U, c, d, V, y, h, i, j, z, A, B, k, C, l, D int32
	var W, X, n, o, E, F, G, p, H, I, Y, e, Z, J, q, r int32
	var s, K, L, N, t, O, u, v, w, P, Q, R, x, S, T, f int32
	g = 1
	U = *(*int32)(unsafe.Add(b, _consts[3]))
	c = *(*int32)(unsafe.Add(b, uint32(U)+92))
	if l2 != g {
		goto a
	}
	if l1 != c {
		goto f
	}
g:
	D = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	W = *(*int32)(unsafe.Add(b, uint32(D)+4))
	m.StepsLeft = a - 1
	X = Fn12319(m, D, W)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return X ^ 1
a:
	if l1 == c {
		f = g
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e == Z {
		goto h
	}
i:
	if e != 5 {
		f = 0
		goto b
	}
	v = l1 + 16
	w = 8705543
	P = 5
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if Q == R {
		goto k
	}
	T = Q - R
l:
	f = base.B2i32(T == 0)
b:
	m.StepsLeft = a
	return f
c:
	if d != 5 {
		goto a
	}
	n = l1 + 16
	o = 8705543
	E = 5
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if F == G {
		goto n
	}
	I = F - G
o:
	if I != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l0-12)))
	m.StepsLeft = a
	return base.B2i32(Y != 0)
f:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d != V {
		goto c
	}
	y = 16
	h = 0
	if d == h {
		l = h
		goto d
	}
	i = l1 + y
	j = c + y
	z = d
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A == B {
		goto q
	}
	l = A - B
d:
	if l != 0 {
		goto c
	}
	goto g
q:
	k = 1
	C = z - k
	if C != 0 {
		i = i + k
		j = j + k
		z = C
		goto p
	}
	l = h
	goto d
n:
	p = 1
	H = E - p
	if H != 0 {
		n = n + p
		o = o + p
		E = H
		goto m
	}
	I = 0
	goto o
h:
	J = 16
	q = 0
	if e == q {
		u = q
		goto e
	}
	r = l1 + J
	s = c + J
	K = e
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if L == N {
		goto s
	}
	u = L - N
e:
	if u == 0 {
		f = g
		goto b
	}
	goto i
s:
	t = 1
	O = K - t
	if O != 0 {
		r = r + t
		s = s + t
		K = O
		goto r
	}
	u = q
	goto e
k:
	x = 1
	S = P - x
	if S != 0 {
		v = v + x
		w = w + x
		P = S
		goto j
	}
	T = 0
	goto l
}
func Fn12769(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, g, k, l, n, o, p, q, d, f, r, h, s, t, u int32
	var v, w, x, i, y, z, A, e int32
	j = m.G0
	c = j - 48
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch g - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto a
	case 3:
		goto i
	case 4:
		goto d
	default:
	}
	if g != 101 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	z = Fn12799(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	e = z
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
e:
	e = 1
	goto c
a:
	i = 0
	m.StepsLeft = b - 1
	Fn12814(m, l0, l1, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8238
	e = i
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w == x {
		goto d
	}
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if t == 0 {
		goto l
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+144)) = 3
	e = 1
	goto c
h:
	base.MemoryCopy(m, c, l1, int32(48))
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = d + q
	if uint32(p) <= uint32(f) {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	h = r - 9
	if base.B2i32(23 < uint32(h))|base.B2i32(int32(1)<<(uint(h)%32)&8388627 == 0) != 0 {
		goto f
	}
	d = d + 1
	goto n
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto e
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	l = Fn12825(m, l0, l1, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto k
	}
	goto e
b:
	m.StepsLeft = b
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s + d
	goto o
f:
	goto p
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto m
}
func Fn12925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, i, j, d, k, e, l, n, o, p, q, r, s, c, t, u int32
	var v, w, h, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	switch i - 10 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	m.StepsLeft = b - 1
	u = Fn13017(m, l0, 8311, 8312, l2, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto g
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	h = 1
h:
	f = h
d:
	m.StepsLeft = b
	return f
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch d - 124 {
	case 0:
		goto i
	case 1:
		goto a
	case 2:
		goto j
	default:
	}
	if d == 62 {
		c = 2
		goto c
	}
	if d != 43 {
		goto a
	}
	c = 3
c:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	m.StepsLeft = b - 1
	Fn12963(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	Fn12963(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
		f = 1
		goto d
	}
b:
	m.StepsLeft = b
	return 0
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	e = Fn13016(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if q != 12 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r != 124 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12963(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 5
	goto c
j:
	c = 4
	goto c
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+52))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = o
	f = 1
	goto d
g:
	h = 1
	goto h
}
func Fn12930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, c, F, G, H, I, h, p, g, f, q, r, s, t, J int32
	var K, u, k, v, L, i, w, j, N, x, O, y, P, z, Q, d int32
	var R, S, T, l, A, U, n, V, W, X, o, Y, Z, aa, B, C int32
	var ab, ac, D, ad int32
	_, _ = H, S
	E = m.G0
	e = E - 32
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if F == 27 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = 0
	if base.B2i32(h == p)|base.B2i32(l2 == h) == p {
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	i = l2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if w != 0 {
		i = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	if j != 0 {
		goto k
	}
	z = 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	if h == 0 {
		goto m
	}
n:
	m.G0 = e + 32
	m.StepsLeft = b
	return 0
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 11273732
	m.StepsLeft = b - 1
	H = Fn12900(m, G, 8576412, e+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	g = *(*int32)(unsafe.Add(a, uint32(h)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	r = 511
	s = 261632
	t = 133955584
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == q {
		k = g&r + f&r | (g&s + f&s | (g&t + f&t | f&-134217728))
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K == 1 {
		k = f | g
		goto b
	}
	if uint32(f) < uint32(g) {
		goto o
	}
	u = f
p:
	k = u
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = k
	goto g
o:
	u = g
	goto p
h:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = v
	goto i
k:
	N = *(*int32)(unsafe.Add(a, uint32(j)+24))
	x = N * 36
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if O == 7 {
		goto q
	}
	y = x + 11273696
r:
	P = *(*int32)(unsafe.Add(a, uint32(y)+16))
	z = P
	goto l
q:
	y = x + 11272992
	goto r
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = 11273732
	m.StepsLeft = b - 1
	S = Fn12900(m, R, 8988129, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+44))
	A = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if A != 0 {
		goto s
	}
t:
	if l != 0 {
		goto u
	}
v:
	n = *(*int32)(unsafe.Add(a, uint32(d)+48))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == V {
		goto w
	}
	o = n
x:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if d == Y {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn12948(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = B - 52
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(C) <= uint32(ab) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(ac) <= uint32(C) {
		goto c
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(B-D))) = uint8(D)
c:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(ad)
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = l
	goto t
u:
	U = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = U
	goto v
w:
	W = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+48))
	o = X
	goto x
y:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Z
	goto z
}
func Fn12938(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, c, z, A, l, e, n, B, C, D, o, p, E, F, q int32
	var G, H, i, f, I, J, K, r, L, N, g, j, s, t, O, P int32
	var h, Q, k, u, R, S, T, U, V, W, v, X, w, x, Y, Z int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn12947(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	o = 8
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = c + o
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	q = Fn12904(m, l1, p, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	w = q
h:
	m.StepsLeft = b
	return w
a:
	m.StepsLeft = b
	return 0
d:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if n != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	B = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = c
	goto j
c:
	x = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = x
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+51)) = uint8(Z)
	m.StepsLeft = b
	return x
g:
	H = 11272000
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i+f-1))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[109]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[109]))))
	L = *(*int32)(unsafe.Add(a, _consts[110]))
	N = base.I32_rem_u_s(J*(r*r)+f, L)
	g = N<<4 + 11272016
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == j {
		h = j
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f == t {
		goto l
	}
	if uint32(f) < uint32(t) {
		h = j
		goto b
	}
m:
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	g = H + P<<4
	goto k
n:
	if h != 0 {
		goto o
	}
	k = 0
p:
	if k == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(u-1) <= 11 {
		goto q
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	m.StepsLeft = b - 1
	Fn12963(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = v
	goto h
b:
	goto n
l:
	m.StepsLeft = b - 1
	O = Fn2630(m, s, i, f)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto m
	}
	h = g
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = Q
	goto p
q:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	T = Fn12901(m, R, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto c
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	W = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	m.StepsLeft = b
	return W
}
func Fn12945(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, r, s, h, d, i, e, j, t, u, f, k, v, w, x int32
	var y, z, A, B, l, C, D, g, E, F, G, n, o, H, I, p int32
	var J, K int64
	m.StepsLeft = b - 1
	c = Fn12962(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if h != 12 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A != 42 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn12963(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = K
	l = 2
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	g = Fn2409(m, D, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	if g == 0 {
		p = l
		goto c
	}
	F = 42
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 1
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+52))
	m.StepsLeft = b
	return s
c:
	m.StepsLeft = b
	return p
b:
	o = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = o
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+51)) = uint8(I)
	p = o
	goto c
f:
	if h != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+24))
	j = e & -512
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t == 0 {
		f = j | (e&511 + 1)
		goto d
	}
	if uint32(e) < 512 {
		f = 1
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != 1 {
		goto g
	}
	f = j | 1
d:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = f
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = J
	k = l1 + 8
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	x = Fn12904(m, c, k, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12963(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return x
}
func Fn12997(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, e, q, i, j, f, k, l, z, A, r, s, t, g, n int32
	var o, B, u, C, v, D, p, w, x, h, c int32
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	if uint32(l1) <= uint32(l0) {
		goto d
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	q = base.I32_extend8_s(e)
	if 0 <= q {
		goto f
	}
	m.StepsLeft = b - 1
	u = Fn12977(m, d+12, l1)
	a = m.M
	b = m.StepsLeft
	if u != 2097151 {
		goto g
	}
	v = 1
h:
	c = v
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
d:
	c = 0
	goto a
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if D != 92 {
		h = 0
		goto b
	}
	p = 1
	w = l0 + p
	if uint32(l1) <= uint32(w) {
		h = p
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 13 < uint32(x) {
		h = p
		goto b
	}
	h = int32(base.Ui32(int32(3071)) >> (uint(x) % 32))
b:
	c = h & 1
	goto a
f:
	if e != 45 {
		goto j
	}
	i = l0 + 1
	if uint32(l1) <= uint32(i) {
		goto d
	}
	j = 0
	f = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	k = base.I32_extend8_s(f)
	if k < j {
		n = f
		o = j
		goto e
	}
	if k == 45 {
		goto k
	}
	l = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[111]))))
	if z == l {
		c = l
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if A != 92 {
		g = 0
		goto c
	}
	r = 1
	s = l0 + 2
	if uint32(l1) <= uint32(s) {
		g = r
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 13 < uint32(t) {
		g = r
		goto c
	}
	g = int32(base.Ui32(int32(3071)) >> (uint(t) % 32))
c:
	if g&1|base.B2i32(k == 0) != 0 {
		c = l
		goto a
	}
	n = f
	o = j
e:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[111]))))
	c = o | base.B2i32(B == 1)
	goto a
j:
	if e == 92 {
		goto i
	}
	n = e
	o = base.B2i32(q == 0)
	goto e
k:
	c = 1
	goto a
g:
	m.StepsLeft = b - 1
	C = Fn12987(m, u)
	a = m.M
	b = m.StepsLeft
	v = C
	goto h
}
func Fn13148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, i, h, n, o, p, j, q, r, s, d, t, k, u, g int32
	var l, v, e, w, x int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	c = Fn23713(m, f)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if i == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if h == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn23713(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn13147(m, c, f, n, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = o
c:
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return g
a:
	if c == 1 {
		goto f
	}
	m.StepsLeft = a - 1
	d = Fn5030(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto g
	}
h:
	u = 0
	*(*uint8)(unsafe.Add(b, uint32(c+k))) = uint8(u)
	g = d
	goto c
b:
	m.StepsLeft = a
	return 0
f:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if l1 == 0 {
		s = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[113])))
		m.StepsLeft = a
		return s
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[112]))))
	r = *(*int32)(unsafe.Add(b, uint32(q<<2)+uint32(_consts[113])))
	m.StepsLeft = a
	return r
g:
	base.MemoryCopy(m, k, f, c)
	goto h
d:
	l = g + 16
	v = *(*int32)(unsafe.Add(b, uint32(g)+12))
	e = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(e) < uint32(l+v)) {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[112]))))
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(x)
	e = e + 1
	goto i
}
func Fn13225(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, e, f, g, u, h, i, j, k, l, n, o, v, p, q int32
	var r, w, x, y, z, d, s, A int32
	t = m.G0
	c = t - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto d
	}
	if e == 0 {
		goto c
	}
	i = 7
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if base.B2i32(j == i)|base.B2i32(j == 1) != 0 {
		goto c
	}
	k = 9
	l = l0 + 48
	n = i
	o = 1
e:
	m.StepsLeft = a - 1
	Fn691(m, k, o, 0, n, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = p - 16
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(b, uint32(r)))
	d = z
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if s != 0 {
		d = s
		goto g
	}
	m.StepsLeft = a - 1
	Fn13496(m, d, l1, q)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	f = 1
	g = 0
	m.StepsLeft = a - 1
	Fn690(m, g, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		h = 0
		k = f
		l = g
		n = h
		o = h
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	w = *(*int32)(unsafe.Add(b, uint32(p)+16))
	x = *(*int32)(unsafe.Add(b, uint32(w)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = x
	m.StepsLeft = a - 1
	Fn4521(m, 0, 8829032, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13277(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, t, c, f, u, g, v, d, w, x, h, i, y, j, k, l int32
	var n, z, o, p, q, r, A, B, C, D, s, E, F, G int32
	e = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	f = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != f {
		goto d
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn708(m, d, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		o = i
		goto c
	}
	j = 9
	k = d
	l = h
	n = 4
f:
	m.StepsLeft = a - 1
	Fn691(m, j, l, 0, n, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = p - 16
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	s = Fn5452(m, D, o+16)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if s == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn13496(m, s, l1, q)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	g = 1
	m.StepsLeft = a - 1
	Fn690(m, g, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		j = f
		k = e
		l = e
		n = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	o = x
	goto c
g:
	A = *(*int32)(unsafe.Add(b, uint32(p)+16))
	B = *(*int32)(unsafe.Add(b, uint32(A)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = B
	m.StepsLeft = a - 1
	Fn4521(m, 0, 8829032, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn12458(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, d, f, j, e, k, l int32
	g = m.G0
	b = g - 48
	m.G0 = b
	if l2 != 1 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if h != 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 4 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(f) <= 35 {
		goto c
	}
	e = 8532413
d:
	if uint32(l4) <= 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l3 + l4 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	m.StepsLeft = c - 1
	Fn6212(m, d, l2, l3, 9021775, b+16)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[114])))
	e = j
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c - 1
	Fn6212(m, d, l2, l3, 9021874, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
f:
	m.StepsLeft = c
	return
}
func Fn13435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, l, s, c, t, u, v, n, d, o, w, x, p, h, i, y int32
	var z, A, j, B, C, D, q, e, E, r, k, F, G, H, I, J int32
	var K, f int32
	_, _, _ = z, G, I
	g = 0
	if l0 == g {
		c = g
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l == 0 {
		c = g
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l)))
	c = s
e:
	if c == 0 {
		goto g
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if u == 1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(v-16)))
	if n == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(n)))
	o = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	w = Fn5077(m, o, 8406698)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	x = Fn5077(m, o, 8453790)
	b = m.M
	a = m.StepsLeft
	p = base.B2i32(x != 0)
i:
	if p == 0 {
		goto d
	}
	h = 0
	m.StepsLeft = a - 1
	i = Fn13430(m, c, 8389)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == d {
		f = h
		goto b
	}
	if i != 0 {
		goto j
	}
	if c == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if q == 0 {
		goto f
	}
	e = q
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if E == 1 {
		goto l
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if r != 0 {
		e = r
		goto k
	}
f:
	k = 0
m:
	if k == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	G = Fn13293(m, d, l0, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn5480(m, k, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return f
c:
	f = -1
	goto b
g:
	m.StepsLeft = a - 1
	Fn12458(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn12457(m, 3, 8651611, 1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
h:
	p = 1
	goto i
j:
	m.StepsLeft = a - 1
	z = Fn13293(m, d, l0, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn5483(m, i, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j == 0 {
		f = h
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(j)))
	if C != 0 {
		f = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn6234(m, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
l:
	k = e
	goto m
n:
	m.StepsLeft = a - 1
	Fn12457(m, 3, 8444881, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, p, q, r, j, g, s, t, k, u, h, l, n, o, e int32
	var f, d, v, w, x int32
	_ = s
	i = 0
	m.StepsLeft = a - 1
	c = Fn5496(m, l1, l2, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = q
	r = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if r != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if j != 0 {
		goto e
	}
	n = i
f:
	o = l1 + 44
	e = n
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(o)))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn5496(m, f, l2, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn5443(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
e:
	g = j
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	s = Fn12435(m, l0, c, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	if k != 0 {
		g = k
		goto i
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+44))
	h = u
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if l != 0 {
		h = l
		goto j
	}
	n = h
	goto f
h:
	if e == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = e
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = d
l:
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = c
	w = *(*int32)(unsafe.Add(b, uint32(f)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = w
	o = f + 24
	e = d
	goto g
k:
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = d
	goto l
}
func Fn13647(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var b, j, d, e, f, g, k, l, n, o, h, p, q, i, r, s int32
	var x, t, u, v, w int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 == b) == b {
		j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
		if j == 0 {
			t = 0
			u = b
			v = b
			w = b
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			e = *(*int32)(unsafe.Add(a, uint32(d)+4))
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			if j == 1 {
				t = e
				u = e
				v = f
				w = f
			} else {
				g = d + 8
				k = e
				l = e
				n = f
				o = f
				for {
					c--
					if c < 0 {
						c = base.StepsOut(m, c)
					}
					h = *(*int32)(unsafe.Add(a, uint32(g+4)))
					if k < h {
						p = h
					} else {
						p = k
					}
					if h < l {
						q = h
					} else {
						q = l
					}
					i = *(*int32)(unsafe.Add(a, uint32(g)))
					if o < i {
						r = i
					} else {
						r = o
					}
					if i < n {
						s = i
					} else {
						s = n
					}
					x = g + 8
					if uint32(x) < uint32(d+j<<3) {
						g = x
						k = p
						l = q
						n = s
						o = r
						continue
					}
					break
					break
				}
				t = p
				u = q
				v = s
				w = r
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
		*(*int32)(unsafe.Add(a, uint32(l1))) = v
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = t
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	} else {
	}
	m.StepsLeft = c
	return
}
func Fn13653(m *base.Module, l0 int32) int32 {
	k := m.M
	var l, a, b, p, c, q, d, r, e, s, n, f, g, h, i, j int32
	var t, u, v, w, x, o int32
	l = 0
	if l0 == l {
		o = l
	} else {
		a = *(*int32)(unsafe.Add(k, uint32(l0)+8))
		b = 31
		p = a >> (uint(b) % 32)
		c = *(*int32)(unsafe.Add(k, uint32(l0)+4))
		q = c >> (uint(b) % 32)
		d = *(*int32)(unsafe.Add(k, uint32(l0)))
		r = d >> (uint(b) % 32)
		e = *(*int32)(unsafe.Add(k, uint32(l0)+12))
		s = e >> (uint(b) % 32)
		n = a ^ p - p | (c ^ q - q | (d ^ r - r)) | (e ^ s - s)
		if n <= 0 {
			o = l
		} else {
			if 32768 <= uint32(n) {
				f = 17 - base.I32_clz(n)
				g = e >> (uint(f) % 32)
				h = a >> (uint(f) % 32)
				i = c >> (uint(f) % 32)
				j = d >> (uint(f) % 32)
			} else {
				g = e
				h = a
				i = c
				j = d
			}
			t = 0
			u = h * i
			v = g * j
			w = v - u
			if w < t {
				x = t - (u + v)
			} else {
				x = w
			}
			o = base.B2i32(uint32(int32(uint32(h*h+g*g+i*i+j*j)>>5)) < uint32(x))
		}
	}
	return o
}
func Fn13654(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var h, g, i, b, j, k int32
	var s, t, u, v, l, n, d, e, f, o, p, q, r int64
	h = 0
	if base.B2i32(l0 == h)|base.B2i32(l1 == h) != 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if g == 0 {
		} else {
			i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
			if i == 0 {
			} else {
				s = int64(*(*int32)(unsafe.Add(a, uint32(l1)+12)))
				t = int64(*(*int32)(unsafe.Add(a, uint32(l1)+8)))
				u = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
				v = int64(*(*int32)(unsafe.Add(a, uint32(l1))))
				b = g
				for {
					c--
					if c < 0 {
						c = base.StepsOut(m, c)
					}
					j = b + 4
					l = int64(*(*int32)(unsafe.Add(a, uint32(j))))
					n = s * l
					d = 63
					e = 32768
					f = 16
					o = int64(*(*int32)(unsafe.Add(a, uint32(b))))
					p = t * o
					*(*int32)(unsafe.Add(a, uint32(j))) = base.I32_wrap_i64(int64(uint64(n+n>>(uint(d)%64)+e)>>(uint(f)%64))) + base.I32_wrap_i64(int64(uint64(p+p>>(uint(d)%64)+e)>>(uint(f)%64)))
					q = l * u
					r = o * v
					*(*int32)(unsafe.Add(a, uint32(b))) = base.I32_wrap_i64(int64(uint64(q+q>>(uint(d)%64)+e)>>(uint(f)%64))) + base.I32_wrap_i64(int64(uint64(r+r>>(uint(d)%64)+e)>>(uint(f)%64)))
					k = b + 8
					if uint32(k) < uint32(g+i<<3) {
						b = k
						continue
					}
					break
					break
				}
			}
		}
	}
	m.StepsLeft = c
	return
}
func Fn13800(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, c, j, k, l, n, f, d, o, p, q, r, g, s, t int32
	var u, v, w, x, y int32
	var h int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(i)+100))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if c != 0 {
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	m.StepsLeft = b - 1
	Fn13624(m, e, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = 0
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn13624(m, e, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)+368))
	m.StepsLeft = b - 1
	Fn13624(m, e, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = f
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+348))
	m.StepsLeft = b - 1
	Fn13624(m, d, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+444))
	m.StepsLeft = b - 1
	Fn13624(m, d, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+440)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = g
	s = *(*int32)(unsafe.Add(a, uint32(c)+400))
	m.StepsLeft = b - 1
	Fn13624(m, d, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+356))
	m.StepsLeft = b - 1
	Fn13624(m, d, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn13624(m, d, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 0
		goto c
	}
a:
	m.StepsLeft = b
	return
}
func Fn13879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, j, k, l, c, n, o, d, p, q, e, r, s, t, f, u int32
	var v, g, w, x int32
	var h, i int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	if b != 0 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	if e != 0 {
		goto d
	}
e:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if j != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l + l2<<3
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.I64_extend_i32_s(b) * base.I64_extend_i32_s(l3)
	*(*int32)(unsafe.Add(a, uint32(c))) = n + base.I32_wrap_i64(int64(uint64(h+h>>63+32768)>>16))
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = o + l2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	q = p | 8
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q)
	goto c
f:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+250)))
	if k != 0 {
		goto h
	}
	goto g
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if r == 7 {
		goto i
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = t + l2<<3
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = base.I64_extend_i32_s(e) * base.I64_extend_i32_s(l3)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u + base.I32_wrap_i64(int64(uint64(i+i>>63+32768)>>16))
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = v + l2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	x = w | 16
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(x)
	goto e
i:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+250)))
	if s != 0 {
		goto j
	}
	goto a
	goto a
}
func Fn14043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, o, c, j, p, q, k, d, i, r, l, h, s, n, t, u int32
	var e, f int32
	g = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	j = *(*int32)(unsafe.Add(b, uint32(l3)))
	if j != 0 {
		goto b
	}
c:
	if l1 == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0+l1-1))))
	k = 0
	d = l1 - base.B2i32(q == k)
	if d == k {
		goto e
	}
	i = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*int8)(unsafe.Add(b, uint32(l0+i))))
	if 32 <= r {
		goto g
	}
	e = 0
	f = g
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = e
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a - 1
	Fn13624(m, l2, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(b, uint32(l3))) = 0
		goto c
	}
h:
	m.StepsLeft = a
	return 0
d:
	e = 0
	f = g
	goto a
e:
	e = 0
	f = g
	goto a
i:
	m.StepsLeft = a - 1
	h = Fn13669(m, l2, d+1, c+12)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if n != 0 {
		e = h
		f = n
		goto a
	}
	if d != 0 {
		goto j
	}
k:
	t = 0
	*(*uint8)(unsafe.Add(b, uint32(h+d))) = uint8(t)
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = h
	f = u
	goto a
g:
	l = i + 1
	if l != d {
		i = l
		goto f
	}
	goto i
j:
	base.MemoryCopy(m, h, l0, d)
	goto k
}
func Fn14160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, e, h, i, b, c, j, f, k, l, n, o int32
	var p, q, r, s, d, t, u, v, w int64
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(g)
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if l3 == e {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l3)+156))
		b = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 56
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 20
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
		p = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
		j = *(*int32)(unsafe.Add(a, uint32(b)+52))
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
		q = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
		r = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)+44))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f
		k = *(*int32)(unsafe.Add(a, uint32(l2)+40))
		l = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l
		if l4 == f {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l3)+156))
			o = *(*int32)(unsafe.Add(a, uint32(n)+36))
			*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o
		}
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	t = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = t
	u = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = u
	v = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = v
	w = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = w
	return
}
func Fn14183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, h, i, b, c, j, e, k, f, l, n, o int32
	var p, q, r, s, d, t, u, v, w int64
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	g = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(g)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if l3 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l3)+156))
		b = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 56
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 20
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
		p = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
		j = *(*int32)(unsafe.Add(a, uint32(b)+52))
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
		q = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
		r = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)+44))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
		*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 0
		e = 0
		if base.B2i32(l2 == e)|base.B2i32(l4 == e) != 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l2)+40))
			f = *(*int32)(unsafe.Add(a, uint32(k)))
			if f == 0 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(f)))
				*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l
				n = *(*int32)(unsafe.Add(a, uint32(l3)+156))
				o = *(*int32)(unsafe.Add(a, uint32(n)+36))
				*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o
			}
		}
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	t = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = t
	u = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = u
	v = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = v
	w = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = w
	return
}
func Fn14288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, f, g, h, i, d, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, e int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[123])))
	h = 16711935
	i = base.I32_rotr(g&h, int32(8)) | base.I32_rotr(g, int32(24))&h
	if i == c {
		e = c
		goto a
	}
	d = f + 8219
	j = i
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = d - 11
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	n = 16711935
	o = base.I32_rotr(l&n, int32(8)) | base.I32_rotr(l, int32(24))&n
	if uint32(l1) < uint32(o) {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(k+4)))
	q = 16711935
	if uint32(base.I32_rotr(p&q, int32(8))|base.I32_rotr(p, int32(24))&q) < uint32(l1) {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(d-3)))
	t = 16711935
	u = base.I32_rotr(s&t, int32(8)) | base.I32_rotr(s, int32(24))&t
	v = l1 - o
	if uint32(u) <= uint32(v^-1) {
		goto d
	}
	w = 0
e:
	e = w
a:
	m.StepsLeft = a
	return e
c:
	r = j - 1
	if r == 0 {
		e = c
		goto a
	}
	d = d + 12
	j = r
	goto b
d:
	w = u + v
	goto e
}
func Fn14293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, j, g, k, l, c, d, n, o, p, q, e, f, v, w, r int32
	var h, s, t, u int32
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if i == -1 {
		goto a
	}
	j = i + 1
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(g)+12))
	l = 16711935
	c = base.I32_rotr(k&l, int32(8)) | base.I32_rotr(k, int32(24))&l
	if uint32(c) < uint32(j) {
		goto b
	}
	d = c
c:
	n = d - c
	o = *(*int32)(unsafe.Add(b, uint32(g)+16))
	p = 16711935
	q = base.I32_rotr(o&p, int32(8)) | base.I32_rotr(o, int32(24))&p
	if uint32(n) < uint32(q) {
		goto d
	}
	s = d
e:
	t = s
	u = 0
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	m.StepsLeft = a
	return u
a:
	m.StepsLeft = a
	return 0
b:
	d = j
	goto c
d:
	e = g + n<<1 + 20
	f = d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e+1))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	r = v | w<<8
	if r != 0 {
		t = f
		u = r
		goto f
	}
	if f == -1 {
		goto h
	}
	h = f + 1
	if uint32(0-c+h) < uint32(q) {
		e = e + 2
		f = h
		goto g
	}
	s = h
	goto e
h:
	m.StepsLeft = a
	return 0
}
func Fn14369(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var i, f, u, j, v, w, k, x, y, l, g, h, n, o, z, b int32
	var c, A, p, B, q, C, r, D, s, t, d int32
	i = 6
	f = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	if f == 0 {
		d = i
	} else {
		u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+700)))
		if uint32(u) <= uint32(l1) {
			d = i
		} else {
			j = 8
			v = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
			w = *(*int32)(unsafe.Add(a, uint32(f)+8))
			k = w + l1<<1
			x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
			l = x<<(uint(j)%32) | y
			g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+712)))
			if uint32(v) < uint32(l+g) {
				d = j
			} else {
				h = 0
				if g == h {
					d = h
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(l0)+724))
					o = 2
					z = *(*int32)(unsafe.Add(a, uint32(f)+4))
					b = n
					c = z + l<<(uint(o)%32)
					for {
						e--
						if e < 0 {
							e = base.StepsOut(m, e)
						}
						A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
						*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
						p = 1
						B = int32(*(*uint8)(unsafe.Add(a, uint32(c+p))))
						*(*uint8)(unsafe.Add(a, uint32(b+p))) = uint8(B)
						q = 2
						C = int32(*(*uint8)(unsafe.Add(a, uint32(c+q))))
						*(*uint8)(unsafe.Add(a, uint32(b+q))) = uint8(C)
						r = 3
						D = int32(*(*uint8)(unsafe.Add(a, uint32(c+r))))
						*(*uint8)(unsafe.Add(a, uint32(b+r))) = uint8(D)
						s = 4
						t = b + s
						if uint32(t) < uint32(n+g<<(uint(o)%32)) {
							b = t
							c = c + s
							continue
						}
						break
						break
					}
					d = h
				}
			}
		}
	}
	m.StepsLeft = e
	return d
}
func Fn14377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, l, e, b, i, f, n, o, p, j, q, r, s, t, u int32
	var h, v, k, c int32
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == l {
		c = d
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+928))
		if e == 0 {
			c = d
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			i = b - g<<2 - 4
			f = *(*int32)(unsafe.Add(a, uint32(e)+28))
			if base.B2i32(uint32(i) < uint32(f))|base.B2i32(uint32(b) < uint32(f)) != 0 {
				c = d
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(e)+24))
				if uint32(f+n<<2+4) <= uint32(i) {
					c = d
				} else {
					o = *(*int32)(unsafe.Add(a, uint32(e)+80))
					p = *(*int32)(unsafe.Add(a, uint32(e)+84))
					j = o + p
					if uint32(j-4) < uint32(b) {
						c = d
					} else {
						q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
						r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
						s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
						t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
						u = 0
						*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(u)
						h = q + (f + s<<24 + t<<16 + r<<8)
						v = *(*int32)(unsafe.Add(a, uint32(e)+36))
						if base.B2i32(uint32(h) < uint32(v))|base.B2i32(uint32(j) <= uint32(h)) != 0 {
							c = d
						} else {
							*(*int32)(unsafe.Add(a, uint32(l2))) = h
							*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b + 4
							k = 1
							*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g + k
							c = k
						}
					}
				}
			}
		}
	}
	return c
}
func Fn14442(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, v, g, b, h, i, j, k, l, w, n, o, p, c int32
	var q, r, s, t, u int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = f + v
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g >> (uint(b) % 32)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = d + h
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i >> (uint(b) % 32)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = e + j
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k >> (uint(b) % 32)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = l + w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n >> (uint(b) % 32)
	o = f + h
	p = o + g
	c = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p >> (uint(c) % 32)
	q = o + i
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q >> (uint(c) % 32)
	r = j + l
	s = k + r
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s >> (uint(c) % 32)
	t = r + n
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t >> (uint(c) % 32)
	u = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (q + p) >> (uint(u) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (t + s) >> (uint(u) % 32)
	return
}
func Fn14456(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, e, h, d, l, n, o, p, i, b, q, j, r, g int32
	var f, s, t, u int64
	k = m.G0
	e = k - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == n {
		goto b
	}
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	if h == i {
		goto d
	}
	m.StepsLeft = c - 1
	b = Fn13669(m, h, 40, e+12)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j != 0 {
		g = j
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	g = 0
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return g
b:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == p {
		g = 0
		goto a
	}
	goto c
d:
	g = 6
	goto a
e:
	m.StepsLeft = c
	return 0
}
func Fn14470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var x, o, c, j, p, q, k, y, d, r, z, s, e, t, A, f int32
	var l, u, g, v, B, C, w, n, D, E, h, i int32
	x = m.G0
	o = 256
	c = x - o
	m.G0 = c
	base.MemoryFill(m, c, int32(0), o)
	j = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if p != 0 {
		goto c
	}
	k = 0
	if l0 == k {
		goto d
	}
	d = l0
e:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if r == 0 {
		h = d
		i = k
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(r+c))))
	if z != 0 {
		goto f
	}
	f = d
g:
	l = f
	u = 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u&255 == 0 {
		h = l
		i = f
		goto a
	}
	g = l + 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c+v))))
	if B == 0 {
		l = g
		u = v
		goto h
	}
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(C)
	w = g
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = w + 1
	D = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c+D))))
	if E != 0 {
		w = n
		goto i
	}
	h = n
	i = f
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = h
	m.G0 = c + 256
	m.StepsLeft = a
	return i
c:
	q = 1
	*(*uint8)(unsafe.Add(b, uint32(c+p))) = uint8(q)
	j = j + q
	goto b
d:
	y = *(*int32)(unsafe.Add(b, uint32(l2)))
	d = y
	goto e
f:
	s = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = s + 1
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c+t))))
	if A != 0 {
		s = e
		goto j
	}
	if t == 0 {
		h = e
		i = k
		goto a
	}
	f = e
	goto g
}
func Fn14479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var g, y, i, j, k, a, d, h, e, f, z, A, l, B, n, C int32
	var o, D, p, q, r, s, t, u, v, w, x int32
	g = 0
	y = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[124])))
	if y == g {
		i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		j = 0
		if j < i {
			k = i
		} else {
			k = j
		}
		a = l0 + 6200
		d = -1
		h = 1
		e = g
		f = g
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			if e == k {
				x = d
				break
			}
			z = *(*int32)(unsafe.Add(b, uint32(a-3112)))
			if z == 0 {
				A = *(*int32)(unsafe.Add(b, uint32(a-5160)))
				l = A - l2
				B = *(*int32)(unsafe.Add(b, uint32(a-6184)))
				n = B - l1
				C = *(*int32)(unsafe.Add(b, uint32(a-4136)))
				o = C - l3
				D = *(*int32)(unsafe.Add(b, uint32(a)))
				p = D - l4
				q = l*l + n*n + o*o + p*p
				r = h | base.B2i32(q < f)
				if r != 0 {
					s = q
				} else {
					s = f
				}
				if r != 0 {
					t = e
				} else {
					t = d
				}
				u = t
				v = 0
				w = s
			} else {
				u = d
				v = h
				w = f
			}
			a = a + 4
			d = u
			h = v
			e = e + 1
			f = w
			continue
			break
		}
	} else {
		x = l2<<8 + l1<<16 + l3 + l4<<24
	}
	m.StepsLeft = c
	return x
}
func Fn14588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, i, j, k, f, c, l, s, n, o, g, p, q, h, r int32
	e = l4
	d = l5
	i = l6
	j = l7
	k = l8
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) == f {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l1)+26)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	c = 255
	l = d & c
	m.StepsLeft = b - 1
	Fn14684(m, l0, l2, l3, e&c, l, i&c, j&c, k&c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if l == 3 {
		goto d
	}
	n = d & 2
	o = n | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(o)
	if d&4 == 0 {
		p = o
		goto e
	}
	g = n + 2
f:
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(g)
	p = g
e:
	q = p * e
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(q)
	h = q & 255
	if 8 <= uint32(h) {
		goto g
	}
	r = int32(uint32(h*l2+7) >> 3)
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = r
	goto b
c:
	m.StepsLeft = b
	return
d:
	g = 1
	goto f
g:
	r = int32(uint32(h)>>3) * l2
	goto h
}
func Fn14633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var e, j, c, d, k, z, A, B, l, n, C, D, E, o, p, F int32
	var G, H, q, r, I, J, K, g, s, t, u, v, w, x, f, h int32
	var L, N, O, i, y int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto a
	}
	j = e & 3
	if 4 <= uint32(e) {
		goto b
	}
	v = l1
	w = l2
c:
	x = j
	f = v
	h = w
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	O = L + N
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(O)
	i = 1
	y = x - i
	if y != 0 {
		x = y
		f = f + i
		h = h + i
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	c = l1
	d = l2
	k = e & -4
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = z + A
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(B)
	l = 1
	n = c + l
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d+l))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	E = C + D
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(E)
	o = 2
	p = c + o
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d+o))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	H = F + G
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(H)
	q = 3
	r = c + q
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+q))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	K = I + J
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(K)
	g = 4
	s = d + g
	t = c + g
	u = k - g
	if u != 0 {
		c = t
		d = s
		k = u
		goto e
	}
	if j == 0 {
		goto a
	}
	v = t
	w = s
	goto c
}
func Fn14942(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, d, i, j, k, l, n, o, p, b, e, q, r, g int32
	var f int64
	h = m.G0
	d = h - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	j = Fn728(m, 1, 8849953, d)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n-40)))
	p = m.G0
	b = p - 48
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	e = -1082130432
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1082130432
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c - 1
	q = Fn14821(m, o, b, float32(1), float32(127))
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = b + 48
	if q == 1 {
		goto d
	}
	g = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto c
d:
	g = 3
	goto e
}
func Fn14960(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, E, u, F, v, d, c, G, i, e, H, w, x, j, k int32
	var y, z, I, J, A, f, B, g, C, K, l, L, N, O, n, D int32
	var P, o, p, q, r, s, Q int32
	h = 0
	t = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != t {
		goto d
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[125]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto e
	}
	n = c
f:
	D = 1
	if n == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = D
	p = 3
	q = d
	r = P + 16
	s = 0
b:
	m.StepsLeft = b - 1
	Fn691(m, p, o, r, s, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
	m.StepsLeft = b
	return
d:
	u = 1
	m.StepsLeft = b - 1
	Fn690(m, u, u)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		v = 0
		o = v
		p = t
		q = h
		r = h
		s = v
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		l = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == c {
		l = i
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if H&1 != 0 {
		goto i
	}
	A = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(f == c)
	if f == c {
		g = B
		goto a
	}
	if f != 0 {
		A = f
		goto j
	}
	g = B
a:
	C = g
k:
	if C == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	l = K
c:
	L = *(*int32)(unsafe.Add(a, uint32(l-40)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	m.StepsLeft = b
	return
l:
	O = *(*int32)(unsafe.Add(a, _consts[125]))
	n = O
	goto f
i:
	w = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if w == 0 {
		goto m
	}
	x = w + 1
	j = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = x - 1
	y = 0
	z = base.B2i32(k != y)
	if k == y {
		g = z
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+288))
	J = *(*int32)(unsafe.Add(a, uint32(I+j)))
	if J != c {
		x = k
		j = j + 4
		goto n
	}
	g = z
	goto a
m:
	C = 0
	goto k
g:
	o = D
	p = 9
	q = d
	r = h
	s = 18
	goto b
}
func Fn15236(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, c, A, p, B, j, d, C, D, E, q, r, F, s, k int32
	var G, H, I, J, t, h, K, l, e, L, N, O, u, v, P, w int32
	var n, Q, R, S, T, x, i, U, f, g, y, V, W, X, Y, Z int32
	var aa int32
	o = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto g
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	C = Fn15223(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	L = Fn15223(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if O != 0 {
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
		x = 8615200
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
	T = Fn686(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn697(m, 2, 8594966, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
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
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn15212(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn14978(m, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
g:
	p = 2
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E != 0 {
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
		t = 8615200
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
	J = Fn686(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn697(m, 1, 8594966, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
	g = j
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = F
	goto q
f:
	h = t
	goto d
s:
	t = 8660671
	goto f
r:
	h = 8674610
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = I + 16
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = P
	goto k
e:
	i = x
	goto c
m:
	x = 8660671
	goto e
l:
	i = 8674610
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn15237(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, c, A, p, B, j, d, C, D, E, q, r, F, s, k int32
	var G, H, I, J, t, h, K, l, e, L, N, O, u, v, P, w int32
	var n, Q, R, S, T, x, i, U, f, g, y, V, W, X, Y, Z int32
	var aa int32
	o = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto g
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	C = Fn15223(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	L = Fn15223(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if O != 0 {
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
		x = 8615200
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
	T = Fn686(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn697(m, 2, 8594966, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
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
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn15212(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn14979(m, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
g:
	p = 2
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E != 0 {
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
		t = 8615200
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
	J = Fn686(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn697(m, 1, 8594966, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
	g = j
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = F
	goto q
f:
	h = t
	goto d
s:
	t = 8660671
	goto f
r:
	h = 8674610
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = I + 16
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = P
	goto k
e:
	i = x
	goto c
m:
	x = 8660671
	goto e
l:
	i = 8674610
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn15238(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, c, A, p, B, j, d, C, D, E, q, r, F, s, k int32
	var G, H, I, J, t, h, K, l, e, L, N, O, u, v, P, w int32
	var n, Q, R, S, T, x, i, U, f, g, y, V, W, X, Y, Z int32
	var aa int32
	o = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto g
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	C = Fn15223(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	L = Fn15223(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if O != 0 {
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
		x = 8615200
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
	T = Fn686(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn697(m, 2, 8594966, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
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
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn15212(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn15043(m, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
g:
	p = 2
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E != 0 {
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
		t = 8615200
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
	J = Fn686(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn697(m, 1, 8594966, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
	g = j
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = F
	goto q
f:
	h = t
	goto d
s:
	t = 8660671
	goto f
r:
	h = 8674610
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = I + 16
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = P
	goto k
e:
	i = x
	goto c
m:
	x = 8660671
	goto e
l:
	i = 8674610
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn15239(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, c, A, p, B, j, d, C, D, E, q, r, F, s, k int32
	var G, H, I, J, t, h, K, l, e, L, N, O, u, v, P, w int32
	var n, Q, R, S, T, x, i, U, f, g, y, V, W, X, Y, Z int32
	var aa int32
	o = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto g
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	C = Fn15223(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	L = Fn15223(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if O != 0 {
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
		x = 8615200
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
	T = Fn686(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn697(m, 2, 8594966, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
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
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn15212(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn15168(m, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
g:
	p = 2
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E != 0 {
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
		t = 8615200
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
	J = Fn686(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn697(m, 1, 8594966, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
	g = j
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = F
	goto q
f:
	h = t
	goto d
s:
	t = 8660671
	goto f
r:
	h = 8674610
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = I + 16
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = P
	goto k
e:
	i = x
	goto c
m:
	x = 8660671
	goto e
l:
	i = 8674610
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn15241(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, c, A, p, B, j, d, C, D, E, q, r, F, s, k int32
	var G, H, I, J, t, h, K, l, e, L, N, O, u, v, P, w int32
	var n, Q, R, S, T, x, i, U, f, g, y, V, W, X, Y, Z int32
	var aa int32
	o = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto g
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	C = Fn15223(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	L = Fn15223(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if O != 0 {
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
		x = 8615200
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
	T = Fn686(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn697(m, 2, 8594966, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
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
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn15212(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn15075(m, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
g:
	p = 2
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E != 0 {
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
		t = 8615200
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
	J = Fn686(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn697(m, 1, 8594966, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
	g = j
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = F
	goto q
f:
	h = t
	goto d
s:
	t = 8660671
	goto f
r:
	h = 8674610
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = I + 16
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = P
	goto k
e:
	i = x
	goto c
m:
	x = 8660671
	goto e
l:
	i = 8674610
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn15242(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, c, A, p, B, j, d, C, D, E, q, r, F, s, k int32
	var G, H, I, J, t, h, K, l, e, L, N, O, u, v, P, w int32
	var n, Q, R, S, T, x, i, U, f, g, y, V, W, X, Y, Z int32
	var aa int32
	o = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto g
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	C = Fn15223(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	L = Fn15223(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if O != 0 {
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
		x = 8615200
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
	T = Fn686(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn697(m, 2, 8594966, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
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
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn15212(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn15076(m, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
g:
	p = 2
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E != 0 {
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
		t = 8615200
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
	J = Fn686(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn697(m, 1, 8594966, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
	g = j
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = F
	goto q
f:
	h = t
	goto d
s:
	t = 8660671
	goto f
r:
	h = 8674610
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = I + 16
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = P
	goto k
e:
	i = x
	goto c
m:
	x = 8660671
	goto e
l:
	i = 8674610
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn15243(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, c, A, p, B, j, d, C, D, E, q, r, F, s, k int32
	var G, H, I, J, t, h, K, l, e, L, N, O, u, v, P, w int32
	var n, Q, R, S, T, x, i, U, f, g, y, V, W, X, Y, Z int32
	var aa int32
	o = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto g
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	C = Fn15223(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	L = Fn15223(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if O != 0 {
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
		x = 8615200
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
	T = Fn686(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn697(m, 2, 8594966, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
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
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn15212(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn15074(m, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
g:
	p = 2
	m.StepsLeft = b - 1
	Fn690(m, p, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E != 0 {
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
		t = 8615200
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
	J = Fn686(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn697(m, 1, 8594966, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
	g = j
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = F
	goto q
f:
	h = t
	goto d
s:
	t = 8660671
	goto f
r:
	h = 8674610
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = I + 16
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = P
	goto k
e:
	i = x
	goto c
m:
	x = 8660671
	goto e
l:
	i = 8674610
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn15274(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, D, k, E, l, n, F, o, p, q, r, G, c, h, H, I int32
	var J, s, K, t, L, u, v, f, N, O, d, P, Q, w, R, S int32
	var T, x, U, V, i, W, X, Y, y, Z, z, aa, A, B, g, ab int32
	var ac, e, ad, C, ae, af, ag, ah, ai int32
	_, _ = U, ae
	j = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != j {
		goto g
	}
	n = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 7 {
		goto h
	}
	o = n
	p = 9
	q = 6
	r = 1
i:
	m.StepsLeft = b - 1
	Fn691(m, p, r, 0, q, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	h = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H&4 != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = t + (L|h)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == -1 {
		goto b
	}
	f = v + t
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if h == N {
		goto l
	}
m:
	u = f + 12
	goto k
g:
	k = 1
	m.StepsLeft = b - 1
	Fn690(m, k, k)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		l = 0
		o = l
		p = j
		q = 0
		r = l
		goto i
	}
a:
	m.StepsLeft = b
	return
n:
	i = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if W&4 != 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = z + (aa|i)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto c
	}
	g = B + z
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if i == ab {
		goto q
	}
r:
	A = g + 12
	goto p
d:
	x = 0
	m.StepsLeft = b - 1
	U = Fn524(m, x, 8550238, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return
s:
	if d == 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if P != 6 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = 16
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	S = Fn15213(m, Q-w, R, w, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != -1 {
		goto n
	}
	goto d
e:
	goto s
b:
	d = 0
	goto e
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(I) <= uint32(h) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = J + 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if K != 0 {
		d = s
		goto e
	}
	goto b
l:
	O = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if O == 0 {
		d = f
		goto e
	}
	goto m
t:
	if e != 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
f:
	goto t
c:
	e = 0
	goto f
o:
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(X) <= uint32(i) {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = Y + 16
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if Z != 0 {
		e = y
		goto f
	}
	goto c
q:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ac == 0 {
		e = g
		goto f
	}
	goto r
u:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ad != 7 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn736(m, ag, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto v
w:
	C = 0
	m.StepsLeft = b - 1
	ae = Fn524(m, C, 8505232, C)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn15282(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var i, o, A, U, B, e, C, D, p, j, q, k, r, E, V, W int32
	var F, X, f, G, H, Y, Z, aa, I, s, J, ab, ac, ad, ae, t int32
	var u, c, d, K, g, L, N, v, l, w, n, x, O, af, ag, P int32
	var ah, h, Q, R, ai, aj, ak, S, y, T, al, am, z int32
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if i != 0 {
		goto b
	}
	t = l1
c:
	u = l1 + l2
	c = u - t
	d = t
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = d + 16
	if uint32(K) <= uint32(u) {
		goto e
	}
	if uint32(u) <= uint32(d) {
		goto f
	}
	if c == 0 {
		z = c
		goto a
	}
	base.MemoryCopy(m, l0 - -64, d, c)
	z = c
a:
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(z)
f:
	m.StepsLeft = a
	return
b:
	o = l0 - -64
	A = o + i
	if uint32(l2+i) <= 15 {
		goto g
	}
	B = 16 - i
	if B != 0 {
		goto h
	}
i:
	e = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 16 {
		goto k
	}
	s = l0 + e
	J = int32(*(*uint8)(unsafe.Add(b, uint32(o+e))))
	*(*uint8)(unsafe.Add(b, uint32(s+16))) = uint8(J)
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	ac = J ^ ab
	*(*uint8)(unsafe.Add(b, uint32(s+32))) = uint8(ac)
	e = e + 1
	goto j
g:
	if l2 != 0 {
		goto l
	}
m:
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	z = U + l2
	goto a
l:
	base.MemoryCopy(m, A, l1, l2)
	goto m
h:
	base.MemoryCopy(m, A, l1, B)
	goto i
n:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	ae = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(ae)
	t = l1 - ad + 16
	goto c
k:
	C = 0
	p = C
	q = C
	D = p
	j = q
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(j&255) <= 17 {
		goto p
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+63)))
	f = 0
	G = X
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 16 {
		goto r
	}
	goto n
p:
	k = 0
	r = D
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 48 {
		p = r + j
		q = j + 1
		D = p
		j = q
		goto o
	}
	E = l0 + k
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r&255)+uint32(_consts[127]))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	F = V ^ W
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(F)
	k = k + 1
	r = F
	goto s
r:
	H = f + (l0 + 48)
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(o+f))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z^G&255)+uint32(_consts[127]))))
	I = Y ^ aa
	*(*uint8)(unsafe.Add(b, uint32(H))) = uint8(I)
	f = f + 1
	G = I
	goto q
e:
	g = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 16 {
		goto u
	}
	y = l0 + g
	T = int32(*(*uint8)(unsafe.Add(b, uint32(d+g))))
	*(*uint8)(unsafe.Add(b, uint32(y+16))) = uint8(T)
	al = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	am = T ^ al
	*(*uint8)(unsafe.Add(b, uint32(y+32))) = uint8(am)
	g = g + 1
	goto t
v:
	c = c - 16
	d = K
	goto d
u:
	L = 0
	v = L
	w = L
	N = v
	l = w
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l&255) <= 17 {
		goto x
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+63)))
	h = 0
	Q = ah
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 16 {
		goto z
	}
	goto v
x:
	n = 0
	x = N
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 48 {
		v = x + l
		w = l + 1
		N = v
		l = w
		goto w
	}
	O = l0 + n
	af = int32(*(*uint8)(unsafe.Add(b, uint32(x&255)+uint32(_consts[127]))))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	P = af ^ ag
	*(*uint8)(unsafe.Add(b, uint32(O))) = uint8(P)
	n = n + 1
	x = P
	goto A
z:
	R = h + (l0 + 48)
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(d+h))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj^Q&255)+uint32(_consts[127]))))
	S = ai ^ ak
	*(*uint8)(unsafe.Add(b, uint32(R))) = uint8(S)
	h = h + 1
	Q = S
	goto y
}
func Fn15308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aB, aC, c, d, f, g, u, h, l, T, i, n, v, aD, w, x int32
	var U, V, y, W, X, Y, z, o, Z, aa, A, p, ab, ac, ad, B int32
	var C, D, E, ae, af, ag, aE, ah, e, ai, j, q, F, aF, G, H int32
	var aj, ak, I, al, am, an, J, r, ao, ap, K, s, aq, ar, as, L int32
	var N, O, P, at, au, av, aG, Q, R, k, S, aw, t, aH, ax, ay int32
	var az, aA int32
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if aB != 0 {
		aA = 1
	} else {
		aC = *(*int32)(unsafe.Add(b, uint32(l0)+200))
		c = int32(uint32(aC) >> 3)
		d = l1
		f = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(f) {
				aA = 0
				break
			}
			g = *(*int32)(unsafe.Add(b, uint32(l0)+204))
			u = l2 - f
			if g|base.B2i32(uint32(u) < uint32(c)) == 0 {
				h = d
				l = 0 - f
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if uint32(c) <= uint32(l2+l) {
						T = int32(uint32(c) >> 3)
						i = l0
						n = h
						v = T - 1
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							if 0 <= v {
								aD = *(*int32)(unsafe.Add(b, uint32(i)))
								w = *(*int32)(unsafe.Add(b, uint32(n)))
								x = 1
								U = 572662306
								V = 3
								y = (int32(uint32(w)>>(uint(x)%32))^w)&U*V ^ w
								W = 2
								X = 202116108
								Y = 5
								z = (int32(uint32(y)>>(uint(W)%32))^y)&X*Y ^ y
								o = 4
								Z = 15728880
								aa = 17
								A = (int32(uint32(z)>>(uint(o)%32))^z)&Z*aa ^ z
								p = 8
								ab = 65280
								ac = 257
								ad = (int32(uint32(A)>>(uint(p)%32))^A)&ab*ac ^ A
								B = *(*int32)(unsafe.Add(b, uint32(n+o)))
								C = (int32(uint32(B)>>(uint(x)%32))^B)&U*V ^ B
								D = (int32(uint32(C)>>(uint(W)%32))^C)&X*Y ^ C
								E = (int32(uint32(D)>>(uint(o)%32))^D)&Z*aa ^ D
								ae = (int32(uint32(E)>>(uint(p)%32))^E)&ab*ac ^ E
								af = 16
								*(*int32)(unsafe.Add(b, uint32(i))) = aD ^ (ad&65535 | ae<<(uint(af)%32))
								ag = i + o
								aE = *(*int32)(unsafe.Add(b, uint32(ag)))
								*(*int32)(unsafe.Add(b, uint32(ag))) = aE ^ (ae&-65536 | int32(uint32(ad)>>(uint(af)%32)))
								i = i + p
								n = n + p
								v = v - x
								continue
							}
							break
							break
						}
						m.StepsLeft = a - 1
						Fn15303(m, l0, T, h+c&-8, 0, c&7)
						b = m.M
						a = m.StepsLeft
						m.StepsLeft = a - 1
						Fn15307(m, l0)
						b = m.M
						a = m.StepsLeft
						h = h + c
						l = l - c
						continue
					}
					break
					break
				}
				d = h
				f = 0 - l
				continue
			}
			ah = c - g
			if uint32(u) < uint32(ah) {
				e = u
			} else {
				e = ah
			}
			if g == 0 {
				ai = int32(uint32(e) >> 3)
				j = l0
				q = d
				F = ai - 1
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if 0 <= F {
						aF = *(*int32)(unsafe.Add(b, uint32(j)))
						G = *(*int32)(unsafe.Add(b, uint32(q)))
						H = 1
						aj = 572662306
						ak = 3
						I = (int32(uint32(G)>>(uint(H)%32))^G)&aj*ak ^ G
						al = 2
						am = 202116108
						an = 5
						J = (int32(uint32(I)>>(uint(al)%32))^I)&am*an ^ I
						r = 4
						ao = 15728880
						ap = 17
						K = (int32(uint32(J)>>(uint(r)%32))^J)&ao*ap ^ J
						s = 8
						aq = 65280
						ar = 257
						as = (int32(uint32(K)>>(uint(s)%32))^K)&aq*ar ^ K
						L = *(*int32)(unsafe.Add(b, uint32(q+r)))
						N = (int32(uint32(L)>>(uint(H)%32))^L)&aj*ak ^ L
						O = (int32(uint32(N)>>(uint(al)%32))^N)&am*an ^ N
						P = (int32(uint32(O)>>(uint(r)%32))^O)&ao*ap ^ O
						at = (int32(uint32(P)>>(uint(s)%32))^P)&aq*ar ^ P
						au = 16
						*(*int32)(unsafe.Add(b, uint32(j))) = aF ^ (as&65535 | at<<(uint(au)%32))
						av = j + r
						aG = *(*int32)(unsafe.Add(b, uint32(av)))
						*(*int32)(unsafe.Add(b, uint32(av))) = aG ^ (at&-65536 | int32(uint32(as)>>(uint(au)%32)))
						j = j + s
						q = q + s
						F = F - H
						continue
					}
					break
					break
				}
				m.StepsLeft = a - 1
				Fn15303(m, l0, ai, d+e&-8, 0, e&7)
				b = m.M
				a = m.StepsLeft
			} else {
				Q = d
				R = int32(uint32(g) >> 3)
				k = e
				S = g & 7
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if k == 0 {
						break
					}
					aw = 8 - S
					if uint32(aw) < uint32(k) {
						t = aw
					} else {
						t = k
					}
					m.StepsLeft = a - 1
					Fn15303(m, l0, R, Q, S, t)
					b = m.M
					a = m.StepsLeft
					Q = Q + t
					R = R + 1
					k = k - t
					S = 0
					continue
					break
				}
			}
			aH = *(*int32)(unsafe.Add(b, uint32(l0)+204))
			ax = aH + e
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = ax
			ay = d + e
			az = f + e
			if c != ax {
				d = ay
				f = az
				continue
			}
			m.StepsLeft = a - 1
			Fn15307(m, l0)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
			d = ay
			f = az
			continue
			break
		}
	}
	m.StepsLeft = a
	return aA
}
func Fn15418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, r, h, s, t, e, i, j, k, c, u, v, l, w, f int32
	var d, x, y, n, o, p, z int32
	var B, A int64
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = l5 + g<<3
	r = l2 - g
	if uint32(l4) < uint32(r) {
		f = l3
		d = l4
		x = q
		y = g
	} else {
		h = l3
		s = l4
		t = q
		e = r
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = h
			j = t
			k = e
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if k != 0 {
					m.StepsLeft = a - 1
					Fn15425(m, l0, i, j)
					b = m.M
					a = m.StepsLeft
					i = i - -64
					j = j + 8
					k = k - 1
					continue
				}
				break
				break
			}
			c = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if c != 64 {
					u = l0 + c
					B = *(*int64)(unsafe.Add(b, uint32(l5+l6+c)))
					A = *(*int64)(unsafe.Add(b, uint32(u)))
					*(*int64)(unsafe.Add(b, uint32(u))) = (B ^ int64(uint64(A)>>47) ^ A) * 2654435761
					c = c + 8
					continue
				}
				break
				break
			}
			v = h + e<<6
			l = s - e
			if uint32(l2) <= uint32(l) {
				h = v
				s = l
				t = l5
				e = l2
				continue
			}
			break
			break
		}
		w = 0
		*(*int32)(unsafe.Add(b, uint32(l1))) = w
		f = v
		d = l
		x = l5
		y = w
	}
	if d != 0 {
		n = f
		o = x
		p = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if p != 0 {
				m.StepsLeft = a - 1
				Fn15425(m, l0, n, o)
				b = m.M
				a = m.StepsLeft
				n = n - -64
				o = o + 8
				p = p - 1
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(b, uint32(l1))) = d + y
		z = f + d<<6
	} else {
		z = f
	}
	m.StepsLeft = a
	return z
}
func Fn15507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	a := m.M
	var d, u, v, k, l, e, n, o, f, g, h, c, p, i, j, w int32
	var x, y, q, r, z, s, t, A, B, C int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l5 == 0 {
		goto e
	}
	if l0 == d {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(e == 0)|base.B2i32(e != n) != 0 {
		i = e
		j = n
		goto c
	}
	o = 1
	f = k + o
	g = l + o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if c == 0 {
		i = c
		j = h
		goto c
	}
	p = 1
	if c == h {
		f = f + p
		g = g + p
		goto f
	}
	i = c
	j = h
c:
	if i-j != 0 {
		goto a
	}
b:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+53)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 != x {
		goto a
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(y)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q == 0 {
		goto g
	}
	if q == l2 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = B + 1
d:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(C)
a:
	m.StepsLeft = b
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u == v {
		goto b
	}
	goto a
g:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	if l4 != r {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if z == 1 {
		goto d
	}
	goto a
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if s == 2 {
		goto i
	}
	t = s
j:
	if t != 1 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if A == 1 {
		goto d
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	t = l4
	goto j
}
func Fn15543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var b, i, e, j, k, l, n, v, o, g, p, f, h, q, w, x int32
	var r, s, t, u, c int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 < -1) != 0 {
		c = b
		goto a
	}
	if l1 < 0 {
		goto c
	}
	if l1 == 0 {
		c = b
		goto a
	}
	f = l0
	h = l1
	q = b
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 1 {
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(d, uint32(f))))
	if w&-1024 != 55296 {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(d, uint32(f)+2)))
	if x&64512 != 56320 {
		goto b
	}
	r = 4
	s = -2
e:
	t = q + 1
	u = h + s
	if u != 0 {
		f = f + r
		h = u
		q = t
		goto d
	}
	c = t
a:
	m.StepsLeft = a
	return c
c:
	i = int32(*(*uint16)(unsafe.Add(d, uint32(l0))))
	if i == 0 {
		c = b
		goto a
	}
	e = l0
	j = i
	k = b
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = e + 2
	n = k + 1
	if j&64512 != 55296 {
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(d, uint32(e)+2)))
	if v&64512 == 56320 {
		goto h
	}
	o = l
i:
	g = o
j:
	p = int32(*(*uint16)(unsafe.Add(d, uint32(g))))
	if p != 0 {
		e = g
		j = p
		k = n
		goto f
	}
	c = n
	goto a
g:
	g = l
	goto j
h:
	o = e + 4
	goto i
b:
	r = 2
	s = -1
	goto e
}
func Fn15597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, d, l, g, h, n, o, f, i, p, q, c, e, j int32
	k = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11519572
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		goto c
	}
	g = -1
	h = base.B2i32(l3 == g)
	if h&base.B2i32(l1 == 0)|base.B2i32(l3 < g) != 0 {
		goto a
	}
	if h|base.B2i32(l1 == 0) != 0 {
		goto d
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d+l3<<1))))
	if n != 0 {
		goto a
	}
	c = l3
	e = 8
b:
	if c <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	j = e | -32
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + base.B2i32(l1 != 0)
	m.StepsLeft = b
	return l0
c:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(l)
	m.StepsLeft = b
	return l0
d:
	if l3 != -1 {
		c = l3
		e = 8
		goto b
	}
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = f + 2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d+f))))
	if p != 0 {
		f = i
		goto g
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	c = (i - 2) >> 1
	e = q
	goto b
a:
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return l0
e:
	j = e&31 | c<<5
	goto f
}
func Fn15639(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, r, d, c, s, l, n, o, e, t, u, h, p, v int32
	var w, x, y, q, g, z, f int32
	i = 0
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if j&17 != 0 {
		f = i
		goto a
	}
	k = l0 + 6
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = base.I32_extend16_s(j)
	if d < 0 {
		goto d
	}
	c = d >> 5
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = d & 2
	if l != 0 {
		goto f
	}
	n = s
g:
	if c < n {
		goto h
	}
	if c == 2147483647 {
		f = i
		goto a
	}
b:
	h = 0
	p = 1
	m.StepsLeft = b - 1
	v = Fn15596(m, l0, c+p, -1, p, h, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto i
	}
	if v == 0 {
		f = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y&2 != 0 {
		goto j
	}
	q = x
k:
	g = q
c:
	z = 0
	*(*uint16)(unsafe.Add(a, uint32(g+c<<1))) = uint16(z)
	f = g
a:
	m.StepsLeft = b
	return f
d:
	c = r
	goto e
f:
	n = 29
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto l
	}
	e = o
m:
	if d&8 != 0 {
		goto n
	}
	if d&4 == 0 {
		g = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(o-4)))
	if u != 1 {
		goto b
	}
	g = e
	goto c
l:
	e = k
	goto m
n:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e+c<<1))))
	if t != 0 {
		goto b
	}
	f = e
	goto a
i:
	m.StepsLeft = b
	return 0
j:
	q = k
	goto k
}
func Fn15694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, e, r, n, K, s, i, j, L, N, O, P, Q, f, R int32
	var t, u, o, g, v, p, q, w, S, x, y, z, A, B, C, D int32
	var c, d, E, T, F, U, G, V, H, W, k, X, Y, Z, aa, I int32
	var l, ab int32
	h = 0
	J = m.G0
	e = J - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	l = h
a:
	if l1 != 0 {
		goto e
	}
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	l = h
	goto a
d:
	m.StepsLeft = b - 1
	n = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, e+12, l2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if n == 0 {
		l = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = s << 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	P = Fn15493(m, i+14)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	f = P
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 10
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = f
	u = R
j:
	o = t + 4
	g = u + 1
	if g <= 0 {
		goto c
	}
	v = g & 7
	if v == 0 {
		goto k
	}
	p = n
	q = o
	w = v
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(S)
	x = q + 2
	y = 1
	z = p + y
	A = w - y
	if A != 0 {
		p = z
		q = x
		w = A
		goto l
	}
	B = z
	C = x
	D = g & -8
m:
	if uint32(g) < 8 {
		goto c
	}
	c = B
	d = C
	E = D + 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(T)
	F = 2
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	*(*uint16)(unsafe.Add(a, uint32(d+F))) = uint16(U)
	G = 4
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c+F))))
	*(*uint16)(unsafe.Add(a, uint32(d+G))) = uint16(V)
	H = 6
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	*(*uint16)(unsafe.Add(a, uint32(d+H))) = uint16(W)
	k = 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+G))))
	*(*uint16)(unsafe.Add(a, uint32(d+k))) = uint16(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+H))))
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(aa)
	I = E - k
	if k < I {
		c = c + k
		d = d + 16
		E = I
		goto n
	}
c:
	l = o
	goto a
b:
	m.StepsLeft = b
	return 0
h:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if i+2 <= L {
		t = j
		u = s
		goto j
	}
	m.StepsLeft = b - 1
	N = Fn15494(m, j, i+14)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	f = N
	goto i
k:
	B = n
	C = o
	D = g
	goto m
e:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	goto f
}
func Fn15716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, e, d, f int32
	var k, g, l float32
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h <= 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	i = 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+48)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 1056964608
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 127
	m.StepsLeft = b - 1
	c = Fn15493(m, 1524)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 0 < e {
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	k = *(*float32)(unsafe.Add(a, uint32(l0)+44))
	g = base.F32_convert_i32_s(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = base.I32_trunc_sat_f32_s(base.F32_mul(k, g))
	l = *(*float32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(l, g))
	goto c
d:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b
	return
f:
	d = c
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	f = d + 12
	if uint32(f) < uint32(c+e*12) {
		d = f
		goto g
	}
	goto a
	goto a
}
func Fn15761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, q, c, e, r, k, f, g, s, l, t, u, v, n, w, o int32
	var x, h, i, y, p, d int32
	j = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if r != 0 {
		goto b
	}
	o = -1
	if e <= 0 {
		d = o
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	h = x
	i = j
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(h)))
	if y == l1 {
		goto d
	}
	p = i + 1
	if e != p {
		h = h + 4
		i = p
		goto c
	}
	d = o
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	k = -1
	if e <= 0 {
		d = k
		goto a
	}
	f = 0
	g = j
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(b, uint32(s+f)))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	if u != 0 {
		goto g
	}
	n = g + 1
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if n < w {
		f = f + 4
		g = n
		goto e
	}
	d = k
	goto a
f:
	m.StepsLeft = a
	return 0
g:
	d = g
	goto a
d:
	d = i
	goto a
}
func Fn15902(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, o, d, f, p, j, g, k, l, q, r, s, t, u, e int32
	var v, w, x, n, y, h int32
	_ = w
	i = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == o {
		goto e
	}
f:
	m.StepsLeft = b - 1
	e = Fn15493(m, 64)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(y+n<<2))) = e
	h = e
c:
	m.StepsLeft = b
	return h
e:
	if c == 8 {
		goto h
	}
	d = c << 1
i:
	if d <= 0 {
		h = i
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn15493(m, d<<2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		h = i
		goto c
	}
	if c <= 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < j {
		goto j
	}
	g = j
k:
	if g < d {
		goto l
	}
	k = d
m:
	l = k << 2
	if l == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, f, q, l)
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if r != 0 {
		goto n
	}
o:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto f
h:
	d = 32
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	g = c
	goto k
l:
	k = g
	goto m
n:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn15495(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto o
g:
	m.StepsLeft = b - 1
	w = Fn15601(m, e, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15928(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, o, d, f, p, j, g, k, l, q, r, s, t, u, e int32
	var v, n, w, h int32
	var x int64
	i = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == o {
		goto d
	}
e:
	m.StepsLeft = b - 1
	e = Fn15493(m, 8)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(w+n<<2))) = e
	h = e
b:
	m.StepsLeft = b
	return h
d:
	if c == 8 {
		goto h
	}
	d = c << 1
i:
	if d <= 0 {
		h = i
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn15493(m, d<<2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		h = i
		goto b
	}
	if c <= 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < j {
		goto j
	}
	g = j
k:
	if g < d {
		goto l
	}
	k = d
m:
	l = k << 2
	if l == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, f, q, l)
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if r != 0 {
		goto n
	}
o:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto e
h:
	d = 32
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	g = c
	goto k
l:
	k = g
	goto m
n:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn15495(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto o
f:
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	goto g
}
func Fn16042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, q, r, b, s, g, t, h, i, d, j, k, u, e, l int32
	var n, v, o, w, p int32
	f = l1 << 12
	c = f | (l2<<6 | l3)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q <= c {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		return r - 2
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if s != 0 {
		g = 128
	} else {
		g = 2040
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b+f>>14<<1+g))))
	h = int32(*(*int16)(unsafe.Add(a, uint32(b+int32(uint32(c)>>8)&62+t<<1))))
	i = h & 65535
	d = int32(uint32(c) >> 4)
	j = d & 31
	if 0 <= h {
		k = 1
		u = int32(*(*uint16)(unsafe.Add(a, uint32(b+j<<(uint(k)%32)+i<<(uint(k)%32)))))
		p = u
	} else {
		e = 1
		l = 2
		n = b + i&32767<<(uint(e)%32) + d&24<<(uint(e)%32) + int32(uint32(j)>>(uint(l)%32))&6
		v = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
		o = d & 7 << (uint(e) % 32)
		w = int32(*(*uint16)(unsafe.Add(a, uint32(n+o)+2)))
		p = v<<(uint(o+l)%32)&196608 | w
	}
	return p + l3&15
}
func Fn16045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var i, f, j, k, g, d, l, b, n, o, p, q, h, c int32
	i = m.G0
	f = i - 16
	m.G0 = f
	if l2 == 0 {
		goto d
	}
	if l5 != 0 {
		goto e
	}
	g = f + 12
f:
	m.StepsLeft = a - 1
	d = Fn16046(m, l0, l1, l4, g)
	e = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if l2 == 2 {
		goto g
	}
	b = 56319
h:
	if b < l1 {
		goto i
	}
	if d < 55295 {
		goto j
	}
	n = *(*int32)(unsafe.Add(e, uint32(g)))
	if l3 == n {
		goto k
	}
	if l1 < 55296 {
		c = 55295
		goto a
	}
	*(*int32)(unsafe.Add(e, uint32(g))) = l3
	if uint32(d) <= uint32(b) {
		goto c
	}
	c = b
a:
	m.G0 = f + 16
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a - 1
	j = Fn16046(m, l0, l1, l4, l5)
	e = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		c = j
		goto a
	}
b:
	m.StepsLeft = a
	return 0
e:
	g = l5
	goto f
g:
	b = 57343
	goto h
i:
	c = d
	goto a
j:
	c = d
	goto a
c:
	m.StepsLeft = a - 1
	o = Fn16046(m, l0, b+1, l4, f+8)
	e = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(e, uint32(f)+8))
	if q == l3 {
		goto l
	}
	h = b
m:
	c = h
	goto a
k:
	if uint32(b) <= uint32(d) {
		c = d
		goto a
	}
	goto c
l:
	h = o
	goto m
}
func Fn16057(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, h, i, j, d, g, k, l, n int32
	_ = l
	e = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	f = l0 + 4
	if base.B2i32(c == e)|base.B2i32(c == f) == e {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	g = 0
	if base.B2i32(d == g)|base.B2i32(d == l0+192) == g {
		goto e
	}
b:
	m.StepsLeft = a - 1
	l = Fn16079(m, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l0
c:
	m.StepsLeft = a - 1
	h = Fn16079(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15508(m, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn15495(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16079(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, j, c, k, l, n, g, o, d, p, q, r, h, s, t int32
	var u, i, v int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = l0 + 52
	if e != f {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != g {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if d != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if h != 0 {
		goto j
	}
k:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if i != 0 {
		goto l
	}
m:
	m.StepsLeft = a
	return l0
b:
	m.StepsLeft = a - 1
	Fn15495(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn15495(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto g
h:
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	s = Fn16057(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15508(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = a - 1
	Fn15495(m, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+36)) = 0
	goto m
}
func Fn16119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, c, d, h, e, f, i, j, o, p, q, r, k, s, l int32
	var t, u int32
	g = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	if g < l2 {
		goto d
	}
	d = g
e:
	h = 0
	if h < l1 {
		goto f
	}
	e = h
g:
	if 1114111 <= e {
		goto h
	}
	f = e
i:
	if uint32(f) <= uint32(d) {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if p|q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k != 0 {
		goto k
	}
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l != 0 {
		goto m
	}
c:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(u)
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return l0
d:
	d = l2
	goto e
f:
	e = l1
	goto g
h:
	f = 1114111
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	i = 1114111
	if uint32(i) <= uint32(d) {
		goto n
	}
	j = d
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j + 1
	m.StepsLeft = b - 1
	Fn16114(m, l0, c+4, 2, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
n:
	j = i
	goto o
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn15495(m, k)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto l
m:
	m.StepsLeft = b - 1
	Fn15748(m, l)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, t, u, v, w, x, d, y, h, z, i, j, f, k, l, A int32
	var g, n, o, B, p, C, q, D, e, r, c, E, F, G, H, s int32
	if l1&-1024 == 55296 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l1) <= 65535 {
		goto d
	}
	if uint32(l1) <= 1114111 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = D - 1
a:
	r = 1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(t+e<<(uint(r)%32)))))
	if c&r == 0 {
		goto f
	}
	if base.B2i32(l2 == 0)|base.B2i32(c == 1) != 0 {
		goto g
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(c) < uint32(E) {
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(F) <= uint32(c) {
		goto b
	}
	return base.B2i32(uint32(c&6) < 3)
c:
	return 1
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u+int32(uint32(l1)>>5)&134217726))))
	e = v + l1&63
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if w <= l1 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	if y != 0 {
		goto i
	}
	h = 2040
j:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d+l1>>14<<1+h))))
	i = int32(*(*int16)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>8)&62+z<<1))))
	j = i & 65535
	f = int32(uint32(l1) >> 4)
	k = f & 31
	if 0 <= i {
		goto k
	}
	g = 1
	n = 2
	o = d + j&32767<<(uint(g)%32) + f&24<<(uint(g)%32) + int32(uint32(k)>>(uint(n)%32))&6
	B = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	p = f & 7 << (uint(g) % 32)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(o+p)+2)))
	q = B<<(uint(p+n)%32)&196608 | C
l:
	e = q + l1&15
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = x - 2
	goto a
i:
	h = 128
	goto j
k:
	l = 1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d+k<<(uint(l)%32)+j<<(uint(l)%32)))))
	q = A
	goto l
f:
	return 0
g:
	s = 1
m:
	return s
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G+c&65534))))
	s = base.B2i32(uint32(H) < 512)
	goto m
}
func Fn16175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, d, k, l, n, e, o, p, c, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(l1) <= 55295 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		i = int32(*(*uint16)(unsafe.Add(a, uint32(h+int32(uint32(l1)>>4)&268435454))))
		c = l1&31 + i<<2
	} else {
		if uint32(l1) <= 65535 {
			j = *(*int32)(unsafe.Add(a, uint32(b)))
			if uint32(l1) < 56320 {
				d = 640
			} else {
				d = 0
			}
			k = int32(*(*uint16)(unsafe.Add(a, uint32(j+d+int32(uint32(l1)>>4)&268435454))))
			c = l1&31 + k<<2
		} else {
			if 1114111 < uint32(l1) {
				c = 128
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(b)+32))
				if l <= l1 {
					n = *(*int32)(unsafe.Add(a, uint32(b)+36))
					c = n
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(b)))
					o = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>10)&4194302)+uint32(_consts[128]))))
					p = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>4)&126+o<<1))))
					c = l1&31 + p<<2
				}
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(g+c<<2)))
	return q
}
func Fn16206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, d, s, t, u, v, e, w, i, x, j, y, k, g, z int32
	var h, l, n, A, o, B, C, p, D, E, F, G, H, I, f, J int32
	var K, q int32
	_ = J
	c = 0
	r = m.G0
	d = r + -64
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s <= c {
		goto c
	}
	q = c
d:
	m.G0 = d - -64
	m.StepsLeft = b
	return q
c:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(d))) = 11519572
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	m.StepsLeft = b - 1
	e = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if i&1 != 0 {
		goto e
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if j&1 != 0 {
		f = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = base.I32_extend16_s(i)
	if k < 0 {
		goto f
	}
	g = k >> 5
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = base.I32_extend16_s(j)
	if h < 0 {
		goto h
	}
	l = h >> 5
i:
	if g != l {
		f = c
		goto a
	}
	n = l0 + 8
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if h&2 != 0 {
		goto j
	}
	o = A
k:
	B = *(*int32)(unsafe.Add(a, uint32(n)+16))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if C&2 != 0 {
		goto l
	}
	p = B
m:
	m.StepsLeft = b - 1
	D = Fn23700(m, p, o, g<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(D == 0) == 0 {
		f = c
		goto a
	}
n:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+56))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l2, E)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	f = H
a:
	m.StepsLeft = b - 1
	J = Fn15607(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		q = f
		goto d
	}
b:
	m.StepsLeft = b
	return 0
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&1 != 0 {
		goto n
	}
	f = c
	goto a
f:
	g = y
	goto g
h:
	l = z
	goto i
j:
	o = e + 6
	goto k
l:
	p = l0 + 14
	goto m
}
func Fn16295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, f, b, x, y, z, A, B, c, C, j, D, k, l, g, n int32
	var o, E, h, p, q, F, r, G, s, H, d, I, e, t, u, J int32
	var v, K, L, i int32
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1&-1024 != 55296 {
		b = *(*int32)(unsafe.Add(a, uint32(f)+32))
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(l1) <= 65535 {
			y = *(*int32)(unsafe.Add(a, uint32(b)))
			z = int32(*(*uint16)(unsafe.Add(a, uint32(y+int32(uint32(l1)>>5)&134217726))))
			d = z + l1&63
		} else {
			if uint32(l1) <= 1114111 {
				A = *(*int32)(unsafe.Add(a, uint32(b)+16))
				if A <= l1 {
					B = *(*int32)(unsafe.Add(a, uint32(b)+12))
					d = B - 2
				} else {
					c = *(*int32)(unsafe.Add(a, uint32(b)))
					C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
					if C != 0 {
						j = 128
					} else {
						j = 2040
					}
					D = int32(*(*uint16)(unsafe.Add(a, uint32(c+l1>>14<<1+j))))
					k = int32(*(*int16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>8)&62+D<<1))))
					l = k & 65535
					g = int32(uint32(l1) >> 4)
					n = g & 31
					if 0 <= k {
						o = 1
						E = int32(*(*uint16)(unsafe.Add(a, uint32(c+n<<(uint(o)%32)+l<<(uint(o)%32)))))
						s = E
					} else {
						h = 1
						p = 2
						q = c + l&32767<<(uint(h)%32) + g&24<<(uint(h)%32) + int32(uint32(n)>>(uint(p)%32))&6
						F = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
						r = g & 7 << (uint(h) % 32)
						G = int32(*(*uint16)(unsafe.Add(a, uint32(q+r)+2)))
						s = F<<(uint(r+p)%32)&196608 | G
					}
					d = s + l1&15
				}
			} else {
				H = *(*int32)(unsafe.Add(a, uint32(b)+12))
				d = H - 1
			}
		}
		I = int32(*(*uint16)(unsafe.Add(a, uint32(x+d<<1))))
		e = I
	} else {
		e = 1
	}
	t = 0
	u = e & 65535
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f)+14)))
	if base.B2i32(e&1 == t)|base.B2i32(uint32(J) <= uint32(u)) != 0 {
		i = t
	} else {
		v = 1
		if base.B2i32(w == 0)|base.B2i32(u == v) != 0 {
			i = v
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(f)+36))
			L = int32(*(*uint16)(unsafe.Add(a, uint32(K+e&65534))))
			i = base.B2i32(uint32(L) < 512)
		}
	}
	return i
}
func Fn16475(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, i, n, d, o, p, q, r, s, t, e, b, u, v, j int32
	var f, w, x, y, g, h, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c <= l {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i < n {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if u <= b {
		k = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(v)+44))
	f = 0
	if b < f {
		g = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if w <= b {
		g = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x+b<<2)))
	g = y
a:
	h = g
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	k = 1
e:
	return k
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c + 1
	h = 0
	goto b
d:
	d = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p+d<<3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s+d<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t - 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e + 1
	h = 0
	goto b
}
func Fn16514(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, h, n, d, o, p, q, i, r, s, t, e, u, f, j, v int32
	var k, g, c int32
	_ = s
	l = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if l <= 2 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if f < 0 {
		goto c
	}
	j = f >> 5
d:
	if uint32(j) <= uint32(e) {
		c = 65535
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if f&2 != 0 {
		goto e
	}
	k = v
f:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1+k))))
	if g&64512 != 56320 {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = e + 1
	c = g
a:
	m.StepsLeft = b
	return c & 65535
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	n = *(*int32)(unsafe.Add(a, uint32(h)+44))
	m.StepsLeft = b - 1
	d = m.T0[n].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	if d&-1024 == 56320 {
		goto h
	}
	if d < 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	r = *(*int32)(unsafe.Add(a, uint32(i)+48))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		c = d
		goto a
	}
g:
	m.StepsLeft = b
	return 0
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if p != 2 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = q + 1
	c = d
	goto a
c:
	j = u
	goto d
e:
	k = l0 + 406
	goto f
}
func Fn16567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, p, d, e, q, k, f, g, r, h, l, n, s, i, t int32
	var u, j int32
	c = 0
	if l3 == c {
		j = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < o {
		j = c
		goto a
	}
	if l3 < 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if d < 0 {
		goto e
	}
	e = d >> 5
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	f = base.I32_extend16_s(k)
	if f < 0 {
		goto g
	}
	g = f >> 5
h:
	if k&17 != 0 {
		h = 0
		goto b
	}
	if f&2 != 0 {
		h = l1 + 6
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = r
b:
	if e < l3 {
		goto i
	}
	l = l3
j:
	if g < l3 {
		goto k
	}
	n = l3
l:
	if d&17 != 0 {
		i = c
		goto c
	}
	if d&2 != 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	i = s
c:
	m.StepsLeft = b - 1
	t = Fn16563(m, l0, h, n, i, l, l4)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto n
	}
	j = t
a:
	m.StepsLeft = b
	return j
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	m.StepsLeft = b
	return 0
e:
	e = p
	goto f
g:
	g = q
	goto h
i:
	l = e
	goto j
k:
	n = g
	goto l
m:
	i = l2 + 6
	goto c
n:
	m.StepsLeft = b
	return 0
}
func Fn16580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, r, a, j, f, s, d, k, g, t, h, l, n, o, u, v int32
	var p, w, q, i int32
	e = 0
	r = m.G0
	a = r - 32
	m.G0 = a
	j = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	f = base.I32_extend16_s(j)
	if j&17 != 0 {
		d = e
		goto a
	}
	if f&2 != 0 {
		d = l1 + 6
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	d = s
a:
	if l3 < 0 {
		i = e
		goto b
	}
	if l3 != 0 {
		goto c
	}
	k = 1
d:
	g = 0
	t = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if f < g {
		goto e
	}
	h = f >> 5
f:
	if base.B2i32(k == g)|base.B2i32(d == g)&base.B2i32(h != 0) != 0 {
		i = e
		goto b
	}
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+31)) = uint8(l)
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	if l2 != 0 {
		goto g
	}
	n = l
h:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = n
	if l2 != 0 {
		goto i
	}
	o = a + 31
j:
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = o
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 43495276
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 0
	m.StepsLeft = c - 1
	Fn16578(m, l0, d, h, a+8, a+4)
	b = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(b, uint32(a)+20))
	p = 0
	w = *(*int32)(unsafe.Add(b, uint32(a)+4))
	if w <= p {
		goto l
	}
	q = p
m:
	i = q
b:
	m.G0 = a + 32
	m.StepsLeft = c
	return i
c:
	k = l2
	goto d
e:
	h = t
	goto f
g:
	n = l3
	goto h
i:
	o = l2
	goto j
k:
	m.StepsLeft = c
	return 0
l:
	q = v
	goto m
}
func Fn16605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, i, j, g, e, o, k, h, l, p, q, r, s, f int32
	c = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	if l1 < c {
		goto c
	}
	i = 0
	m.StepsLeft = b - 1
	Fn15582(m, i, i, d+12, l0, l1, -1, l2)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(j != 15)&base.B2i32(j != -124) != 0 {
		f = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e = Fn5033(m, 2, g, 24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g << (uint(k) % 32)
	h = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	l = e + 16
	m.StepsLeft = b - 1
	Fn15582(m, l, g&2147483647+k, h, l0, l1, -1, l2)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(l+r<<1))) = uint16(s)
	f = e
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	f = c
	goto a
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn4982(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	f = c
	goto a
}
func Fn16761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, x, d, g, y, z, b, A, B, C, D, E, e, F, k, G int32
	var l, n, h, o, p, H, i, q, r, I, s, J, t, K, f, L int32
	var u, v, N, O, w int32
	j = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	m.StepsLeft = c - 1
	g = Fn16267(m, d+12)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		m.StepsLeft = c
		return 0
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z <= 0 {
		if l1&-1024 != 55296 {
			b = *(*int32)(unsafe.Add(a, uint32(g)+32))
			A = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if uint32(l1) <= 65535 {
				B = *(*int32)(unsafe.Add(a, uint32(b)))
				C = int32(*(*uint16)(unsafe.Add(a, uint32(B+int32(uint32(l1)>>5)&134217726))))
				f = C + l1&63
			} else {
				if uint32(l1) <= 1114111 {
					D = *(*int32)(unsafe.Add(a, uint32(b)+16))
					if D <= l1 {
						E = *(*int32)(unsafe.Add(a, uint32(b)+12))
						f = E - 2
					} else {
						e = *(*int32)(unsafe.Add(a, uint32(b)))
						F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
						if F != 0 {
							k = 128
						} else {
							k = 2040
						}
						G = int32(*(*uint16)(unsafe.Add(a, uint32(e+l1>>14<<1+k))))
						l = int32(*(*int16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>8)&62+G<<1))))
						n = l & 65535
						h = int32(uint32(l1) >> 4)
						o = h & 31
						if 0 <= l {
							p = 1
							H = int32(*(*uint16)(unsafe.Add(a, uint32(e+o<<(uint(p)%32)+n<<(uint(p)%32)))))
							t = H
						} else {
							i = 1
							q = 2
							r = e + n&32767<<(uint(i)%32) + h&24<<(uint(i)%32) + int32(uint32(o)>>(uint(q)%32))&6
							I = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
							s = h & 7 << (uint(i) % 32)
							J = int32(*(*uint16)(unsafe.Add(a, uint32(r+s)+2)))
							t = I<<(uint(s+q)%32)&196608 | J
						}
						f = t + l1&15
					}
				} else {
					K = *(*int32)(unsafe.Add(a, uint32(b)+12))
					f = K - 1
				}
			}
			L = int32(*(*uint16)(unsafe.Add(a, uint32(A+f<<1))))
			u = L
		} else {
			u = 1
		}
		v = u & 65535
		N = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
		O = int32(*(*uint16)(unsafe.Add(a, uint32(g)+26)))
		w = base.B2i32(uint32(N) <= uint32(v)) & base.B2i32(uint32(v) < uint32(O))
	} else {
		w = j
	}
	m.G0 = d + 16
	m.StepsLeft = c
	return w
}
func Fn16773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, v, d, w, x, y, k, b, z, A, B, C, D, f, E, l int32
	var F, n, o, i, p, q, G, j, r, s, H, t, I, u, J, g int32
	var K, h int32
	e = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	m.StepsLeft = c - 1
	w = Fn16721(m, d+12)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		m.StepsLeft = c
		return 0
	}
	if uint32(l2-72) < 4294967281 {
		h = e
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(d)+12))
		if 0 < y {
			h = e
		} else {
			k = int32(*(*int8)(unsafe.Add(a, uint32(l2)+uint32(_consts[129]))))
			if k < 0 {
				h = e
			} else {
				b = *(*int32)(unsafe.Add(a, uint32(w)+4))
				z = *(*int32)(unsafe.Add(a, uint32(b)+4))
				if uint32(l1) <= 65535 {
					A = *(*int32)(unsafe.Add(a, uint32(b)))
					B = int32(*(*uint16)(unsafe.Add(a, uint32(A+int32(uint32(l1)>>5)&134217726))))
					g = B + l1&63
				} else {
					if uint32(l1) <= 1114111 {
						C = *(*int32)(unsafe.Add(a, uint32(b)+16))
						if C <= l1 {
							D = *(*int32)(unsafe.Add(a, uint32(b)+12))
							g = D - 2
						} else {
							f = *(*int32)(unsafe.Add(a, uint32(b)))
							E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
							if E != 0 {
								l = 128
							} else {
								l = 2040
							}
							F = int32(*(*uint16)(unsafe.Add(a, uint32(f+l1>>14<<1+l))))
							n = int32(*(*int16)(unsafe.Add(a, uint32(f+int32(uint32(l1)>>8)&62+F<<1))))
							o = n & 65535
							i = int32(uint32(l1) >> 4)
							p = i & 31
							if 0 <= n {
								q = 1
								G = int32(*(*uint16)(unsafe.Add(a, uint32(f+p<<(uint(q)%32)+o<<(uint(q)%32)))))
								u = G
							} else {
								j = 1
								r = 2
								s = f + o&32767<<(uint(j)%32) + i&24<<(uint(j)%32) + int32(uint32(p)>>(uint(r)%32))&6
								H = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
								t = i & 7 << (uint(j) % 32)
								I = int32(*(*uint16)(unsafe.Add(a, uint32(s+t)+2)))
								u = H<<(uint(t+r)%32)&196608 | I
							}
							g = u + l1&15
						}
					} else {
						J = *(*int32)(unsafe.Add(a, uint32(b)+12))
						g = J - 1
					}
				}
				K = int32(*(*uint8)(unsafe.Add(a, uint32(g+z))))
				h = int32(uint32(K)>>(uint(k)%32)) & 1
			}
		}
	}
	m.G0 = d + 16
	m.StepsLeft = c
	return h
}
func Fn16790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d, g, h, i, b, c, e int32
	if uint32(l1) <= 55295 {
		f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[130]))))
		b = l1&31 + f<<2
	} else {
		if uint32(l1) <= 65535 {
			if uint32(l1) < 56320 {
				d = 640
			} else {
				d = 0
			}
			g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+d)+uint32(_consts[130]))))
			b = l1&31 + g<<2
		} else {
			if 1114111 < uint32(l1) {
				b = 4876
			} else {
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[131]))))
				i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+h<<1)+uint32(_consts[130]))))
				b = l1&31 + i<<2
			}
		}
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[130]))))
	if uint32(c) < 64 {
		return 0
	}
	if uint32(c) < 704 {
		return 1
	}
	if uint32(c) < 1344 {
		e = 2
	} else {
		e = 3
	}
	return e
}
func Fn16825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, n, b, o, p, q, h, f, r, d, i, s, j, t, u, v int32
	var k, l int32
	var g int64
	e = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43451620
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 43677768
	m.StepsLeft = c - 1
	Fn16826(m, l0, l1, b+4, e, l2)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = c
		return 0
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
		f = base.I32_extend16_s(h)
		if h&17 != 0 {
			d = 0
		} else {
			if f&2 != 0 {
				d = l1 + 6
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				d = r
			}
		}
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		if f < 0 {
			j = s
		} else {
			j = f >> 5
		}
		m.StepsLeft = c - 1
		t = Fn15660(m, d+i<<1, j-i)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b))) = (t - d) >> 1
		u = *(*int32)(unsafe.Add(a, uint32(b)))
		v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		k = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
		if k < 0 {
			l = v
		} else {
			l = k >> 5
		}
		if u == l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		}
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return l0
}
func Fn16832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, q, r, s, t, k, h, d, u, l, v, w, n, c, i, e int32
	var x, y, o, z, A, f, g, p, B, C, D, E int32
	_, _, _ = r, z, B
	j = 0
	q = *(*int32)(unsafe.Add(b, uint32(l4)))
	if j < q {
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn16108(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	k = base.I32_div_s(t, int32(2))
	if k <= 0 {
		goto c
	}
	h = -1
	d = j
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	l = *(*int32)(unsafe.Add(b, uint32(u+d<<3)))
	v = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	w = *(*int32)(unsafe.Add(b, uint32(v+d<<3+4)))
	n = w - 1
	if l <= n {
		goto f
	}
	g = h
g:
	p = d + 1
	if p != k {
		h = g
		d = p
		goto e
	}
	if g < 0 {
		goto c
	}
	m.StepsLeft = a - 1
	B = Fn16069(m, l0, g, 1114111)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if D&1 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < E {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 7
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	c = h
	i = l - 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = i + 1
	m.StepsLeft = a - 1
	x = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
	if c < 0 {
		f = c
		goto d
	}
	m.StepsLeft = a - 1
	z = Fn16069(m, l0, c, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = -1
d:
	if e != n {
		c = f
		i = e
		goto h
	}
	g = f
	goto g
i:
	if c < 0 {
		goto j
	}
	o = c
k:
	f = o
	goto d
j:
	o = e
	goto k
}
func Fn16898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, l, d, e, r, h, n, o, i, b, j, p, s, k, t, g int32
	var q int32
	f = int32(*(*int16)(unsafe.Add(c, uint32(l0)+2)))
	l = int32(*(*int16)(unsafe.Add(c, uint32(l0))))
	d = f + l
	e = int32(*(*int16)(unsafe.Add(c, uint32(l1)+2)))
	r = int32(*(*int16)(unsafe.Add(c, uint32(l1))))
	h = e + r
	if d < h {
		goto b
	}
	if d <= h {
		goto c
	}
d:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return -1
c:
	n = 2
	if e < f {
		goto e
	}
	o = f
f:
	i = l0 + l<<2
	b = d
	j = l1 + (d<<(uint(n)%32) - e<<(uint(n)%32))
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b <= o {
		goto h
	}
	p = 0
	if base.B2i32(b <= e)|base.B2i32(h < b) == p {
		goto i
	}
	k = p
j:
	if b <= f {
		g = 0
		goto a
	}
	if d < b {
		g = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(c, uint32(i)))
	g = t
a:
	if uint32(g) < uint32(k) {
		goto k
	}
	q = 4
	if uint32(g) <= uint32(k) {
		i = i - q
		b = b - 1
		j = j - q
		goto g
	}
	goto d
e:
	o = e
	goto f
h:
	m.StepsLeft = a
	return 0
i:
	s = *(*int32)(unsafe.Add(c, uint32(j)))
	k = s
	goto j
k:
	m.StepsLeft = a
	return -1
}
func Fn16901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, u, e, v, n, w, o, p, x, y, z, g, q, h, i int32
	var j, f, r, k, l, A, B, C, s, d, D int32
	t = m.G0
	c = t - 16
	m.G0 = c
	if uint32(l2) < 5 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	e = Fn15835(m, 0, u, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = 43711184
	w = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < w {
		d = n
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l2<<2)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	p = Fn16902(m, e, l1, o, l3, c+12)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < y {
		d = n
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if z <= 0 {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(g == 0)|base.B2i32(g != q) != 0 {
		k = g
		l = q
		goto c
	}
	h = 8568151
	i = l1 + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if f == 0 {
		k = f
		l = j
		goto c
	}
	r = 1
	if f == j {
		h = h + r
		i = i + r
		goto g
	}
	k = f
	l = j
c:
	if k-l == 0 {
		d = p
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	A = Fn16902(m, e, 8568150, o, l3, c+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < C {
		goto h
	}
	s = A
i:
	d = s
b:
	if e != 0 {
		goto j
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
f:
	d = p
	goto b
h:
	s = 43711184
	goto i
j:
	m.StepsLeft = a - 1
	Fn15818(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, i, d, j, q, g, k, r, s, t, u, v, e, w int32
	var x, y, z, A, h, l, B, C, D, E, F, f, G, H, I, J int32
	var K, L, N, O, P, n, Q int32
	_, _, _, _ = u, z, E, J
	o = 0
	p = m.G0
	c = p - 96
	m.G0 = c
	i = 40
	d = c + i
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = c + 49
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = j
	q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(j)
	g = c + 32
	k = 8959652
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	m.StepsLeft = b - 1
	r = Fn23713(m, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	u = Fn15562(m, d, s, t, l3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = c + 24
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn23713(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	z = Fn15562(m, d, x, y, l3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = c + 16
	l = 8959675
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	m.StepsLeft = b - 1
	B = Fn23713(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	E = Fn15562(m, d, C, D, l3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = c + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	if l2 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	G = Fn23713(m, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
e:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	J = Fn15562(m, d, H, I, l3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if L <= 0 {
		goto f
	}
	n = 43711184
g:
	m.StepsLeft = b - 1
	Fn15975(m, c+40)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		m.G0 = c + 96
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto e
f:
	N = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	O = Fn15836(m, l0, N, 0, l4)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = O
	goto g
}
func Fn16943(m *base.Module, l0 int32, l1 int32) int64 {
	d := m.StepsLeft
	a := m.M
	var j, k, l, n, o, p, f, q int64
	var r, s, w, x, g, h, t, c, u, y, b, i, v, z, e, A int32
	j = 0
	r = 17
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = w + x
	h = s + g - 1
	if r <= h {
		t = r
	} else {
		t = h
	}
	if l1 != 0 {
		c = t
	} else {
		c = h
	}
	if 0 <= c {
		u = 2
		k = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
		b = c - g
		i = c<<(uint(u)%32) - g<<(uint(u)%32)
		l = j
		n = base.I64_extend_i32_u(c) + 1
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			if y&1 != 0 {
				v = 0
				if base.B2i32(b < v)|base.B2i32(s <= b) != 0 {
					e = v
				} else {
					z = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(k)))))
					e = z
				}
			} else {
				if 15 < uint32(b) {
					e = 0
				} else {
					e = base.I32_wrap_i64(int64(uint64(k)>>(uint(base.I64_extend_i32_u(i))%64))) & 15
				}
			}
			o = base.I64_extend8_s(base.I64_extend_i32_u(e)) + l*10
			p = n - 1
			if 0 < p {
				b = b - 1
				i = i - 4
				l = o
				n = p
				continue
			}
			break
			break
		}
		f = o
	} else {
		f = j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if A&1 != 0 {
		q = 0 - f
	} else {
		q = f
	}
	m.StepsLeft = d
	return q
}
func Fn17056(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, c, f, p, q, g, h, i, j, r, s, t, e, u, k int32
	var l, v, w, n, x, y int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < o {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if c != 0 {
		goto b
	}
	if d <= 0 {
		goto b
	}
	f = d - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = f
	i = f
	j = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = j
	e = i
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k != 0 {
		goto e
	}
	l = l0 + 4
f:
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(e<<1+l))) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if k != 0 {
		goto g
	}
	n = l0 + 84
h:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(n+e))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = y - 1
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	r = Fn17051(m, l0, c, 1, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < t {
		goto a
	}
	e = r
	goto d
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if q != 0 {
		goto k
	}
	g = 40
l:
	h = d + c
	if g-h <= 0 {
		goto i
	}
	i = h
	j = c + 1
	goto c
k:
	g = p
	goto l
j:
	m.StepsLeft = b
	return
e:
	l = u
	goto f
g:
	n = w
	goto h
}
func Fn17092(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var f, G, p, q, r, i, e, H, k, l, I, n, s, b, t, u int32
	var v, d, c, w, x, J, y, z, A, j, g, B, C, K, D, E int32
	var F, o int32
	f = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if p < f {
		goto e
	}
	q = p >> 5
f:
	if q <= 0 {
		o = f
		goto b
	}
	r = f
	i = f
	e = f
g:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if k < 0 {
		goto h
	}
	l = k >> 5
i:
	if uint32(l) <= uint32(e) {
		d = 65535
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k&2 != 0 {
		goto j
	}
	n = I
k:
	s = n + e<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if b&63488 != 55296 {
		d = b
		goto a
	}
	if b&1024 == 0 {
		goto l
	}
	if e <= 0 {
		d = b
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(s-2))))
	if v&64512 != 55296 {
		d = b
		goto a
	}
	d = b + v<<10 - 56613888
a:
	c = d
m:
	switch r - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	w = 39
	j = base.B2i32(c == w)
	g = i + base.B2i32(c != w)
c:
	if uint32(c) < 65536 {
		goto q
	}
	B = 2
r:
	C = B + e
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if D < 0 {
		goto s
	}
	E = D >> 5
t:
	if C < E {
		r = j
		i = g
		e = C
		goto g
	}
	F = 1
	if uint32(F) < uint32(j-F) {
		o = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	o = g
b:
	m.StepsLeft = h
	return o
e:
	q = G
	goto f
h:
	l = H
	goto i
j:
	n = l0 + 6
	goto k
l:
	t = e + 1
	if t == l {
		d = b
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(n+t<<1))))
	if u&64512 != 56320 {
		d = b
		goto a
	}
	c = b<<10 + u - 56613888
	goto m
d:
	j = A
	g = i + 1
	goto c
p:
	if c == 39 {
		goto u
	}
	z = 3
v:
	A = z
	goto d
o:
	J = base.B2i32(c != 39)
	if c != 39 {
		goto w
	}
	y = 3
x:
	j = y
	g = i + J
	goto c
n:
	if c != 39 {
		goto y
	}
	x = 0
z:
	A = x
	goto d
y:
	x = 2
	goto z
w:
	y = 2
	goto x
u:
	z = 2
	goto v
q:
	B = 1
	goto r
s:
	E = K
	goto t
}
func Fn17286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var h, i, j, b, k, t, f, u, v, l, d, n, o, p, q, e int32
	var g, r, s, w, x int32
	h = 3
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(j+l1<<(uint(h)%32))))
	if 0 <= b {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f+(b^-1)))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f-b))))
	l = f
	d = u<<8 | v
b:
	n = l3 + 1
	if n < d {
		goto c
	}
	o = n
d:
	p = l + 2
	q = b >> 31
	e = l3
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = e + 1
	if d <= g {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(j+l2<<(uint(h)%32))))
	s = r >> 31
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e+(p+(b^q-q))))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p+(r^s-s+e)))))
	if w == x {
		e = g
		goto e
	}
	m.StepsLeft = c
	return g
a:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k+b))))
	l = k
	d = t
	goto b
c:
	o = d
	goto d
f:
	m.StepsLeft = c
	return o
}
func Fn17308(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, d, o, p, q, e, r, f, s, t, g, u, h, v int32
	var i, j, w, c, x int32
	var y int64
	_ = n
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k <= 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	i = l0 + 4
	j = 9059171
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	m.StepsLeft = b - 1
	w = Fn23713(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	c = 43718948
g:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	m.StepsLeft = b
	return
e:
	l = *(*int32)(unsafe.Add(a, _consts[134]))
	if l == 2 {
		goto a
	}
	n = 46124048
	d = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if o == d {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, _consts[134]))
	if q == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, _consts[134]))
	if r != 1 {
		f = d
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto f
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = y
	v = *(*int32)(unsafe.Add(a, _consts[136]))
	c = v
	goto g
a:
	g = *(*int32)(unsafe.Add(a, _consts[135]))
	if g <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	goto c
k:
	if f == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17302(m, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[135])) = t
	*(*int32)(unsafe.Add(a, _consts[134])) = 2
	goto d
h:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[137])) = uint8(p)
	goto i
b:
	goto k
j:
	e = 1
	*(*int32)(unsafe.Add(a, _consts[134])) = e
	f = e
	goto b
l:
	m.StepsLeft = b
	return
}
func Fn17356(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, d, s, c, t, k, l, e, n, o, u, p, v, w int32
	var f, q, x, y, z, A, B, C, D, E, F, g, r, G, H, I int32
	_ = A
	h = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h < i {
		goto c
	}
d:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if G != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
c:
	j = i
	d = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(s+d<<2)))
	if c != 0 {
		goto g
	}
	g = j
h:
	r = d + 1
	if r < g {
		j = g
		d = r
		goto f
	}
	goto d
g:
	m.StepsLeft = a - 1
	Fn15975(m, c+228)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+180))
	if 0 < k {
		goto i
	}
j:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+192)))
	if x != 0 {
		goto k
	}
l:
	m.StepsLeft = a - 1
	A = Fn15607(m, c+112)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17352(m, c+56)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17353(m, c+8)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15508(m, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(b, uint32(l0)))
		g = F
		goto h
	}
a:
	m.StepsLeft = a
	return
i:
	l = 0
	e = l
	n = k
	o = l
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+184))
	p = *(*int32)(unsafe.Add(b, uint32(u+e)))
	if p != 0 {
		goto n
	}
	f = n
o:
	q = o + 1
	if q < f {
		e = e + 4
		n = f
		o = q
		goto m
	}
	goto j
n:
	m.StepsLeft = a - 1
	Fn15508(m, p)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+180))
	f = w
	goto o
k:
	y = *(*int32)(unsafe.Add(b, uint32(c)+184))
	m.StepsLeft = a - 1
	Fn15495(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
e:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn15495(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, e, k, l, n, o, f, p, d, q, r, g, s, t int32
	var u, v, h, w, A, x, y, z int32
	c = l0 + l1<<10
	i = *(*int32)(unsafe.Add(b, uint32(c)+644))
	if base.B2i32(i < 0)&base.B2i32(i&15728640 != 7340032) != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+260))
	if base.B2i32(j < 0)&base.B2i32(j&15728640 != 7340032) != 0 {
		goto a
	}
	e = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = e + c
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if base.B2i32(l < 0)&base.B2i32(l&15728640 != 7340032) != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(k+4)))
	if base.B2i32(n < 0)&base.B2i32(n&15728640 != 7340032) != 0 {
		goto a
	}
	o = e + 8
	if o != 1024 {
		e = o
		goto d
	}
	f = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(f+c)))
	if 0 <= p {
		goto f
	}
g:
	z = f + 4
	if z != 1024 {
		f = z
		goto e
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 1
f:
	d = l0 + int32(uint32(p)>>24)<<10
	q = *(*int32)(unsafe.Add(b, uint32(d)+644))
	if base.B2i32(q < 0)&base.B2i32(q&15728640 != 7340032) != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+260))
	if base.B2i32(r < 0)&base.B2i32(r&15728640 != 7340032) != 0 {
		goto b
	}
	g = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = g + d
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if base.B2i32(t < 0)&base.B2i32(t&15728640 != 7340032) != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(s+4)))
	if base.B2i32(u < 0)&base.B2i32(u&15728640 != 7340032) != 0 {
		goto b
	}
	v = g + 8
	if v != 1024 {
		g = v
		goto h
	}
	h = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(h+d)))
	if 0 <= w {
		goto j
	}
c:
	x = h + 4
	if x != 1024 {
		h = x
		goto i
	}
	y = 0
k:
	if y != 0 {
		goto a
	}
	goto g
b:
	y = 1
	goto k
j:
	m.StepsLeft = a - 1
	A = Fn17519(m, l0, int32(uint32(w)>>24))
	b = m.M
	a = m.StepsLeft
	if A != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn17576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, k, l, n, o, f, g, p, q, r, s, d int32
	var h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) <= uint32(b) {
		d = 8
		goto a
	}
	c = e - b
	if c <= 3 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 4
	f = n<<16 | o<<24
	if uint32(f) <= 1114111 {
		goto d
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(p)+37)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 4
	*(*uint8)(unsafe.Add(a, uint32(r)+36)) = uint8(s)
	d = 12
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	h = 65535
e:
	return h
c:
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(c)
	d = 11
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, i+37, b, c)
	goto g
d:
	g = l<<8 | k | f
	if g&2095104 != 55296 {
		h = g
		goto e
	}
	goto b
	goto b
}
func Fn17586(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, o, e, p, f, q, g, r, h, s, i, t, j, u, k int32
	var v, l, w, n, x, y, z, A, B, C int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != 0 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if h != 0 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if i != 0 {
		goto n
	}
o:
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if j != 0 {
		goto p
	}
q:
	k = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if k != 0 {
		goto r
	}
s:
	l = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if l != 0 {
		goto t
	}
u:
	n = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if n != 0 {
		goto v
	}
c:
	y = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	Fn17539(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+34)))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn15495(m, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn17668(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn17668(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	Fn17668(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn17668(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = a - 1
	Fn17668(m, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = a - 1
	Fn17668(m, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = a - 1
	Fn17668(m, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = a - 1
	Fn17668(m, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = a - 1
	Fn17668(m, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = a - 1
	Fn17668(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, g, e, h int32
	var i, j, k, l, n, o, p, q, f int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= 1 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	if g == 1 {
		goto c
	}
	f = 73751958669950983
d:
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = f
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(e)
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
e:
	return
a:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+65)) = c
	i = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c)
	if l1 == d {
		goto e
	}
	goto b
c:
	f = 433760635709555203
	goto d
}
func Fn17644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, j, k, d, e, l, c, n, o, p, q, g, h, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	f = 0
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, i, f, 160)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = f
	e = 2304
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(d*12)+uint32(_consts[142])))
	c = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[143]))))
	if l&n|base.B2i32(d == 6)&base.B2i32(c == 49) != 0 {
		goto e
	}
b:
	g = c + 1
	if g != 128 {
		c = g
		goto d
	}
	h = d + 1
	if h != 9 {
		d = h
		e = e + 128
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	m.T0[s].(func(*base.Module, int32, int32))(m, r, 2404)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	v = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, u, 2405)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	y = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, x, 8204)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	B = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, A, 8205)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, o, c+e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17797(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, u, d, v, w, b, x, h, y, e, k, l, z, n, A, o int32
	var B, p, i, C, j, q, D, r, E, F, s, G, f, H, I, t int32
	_ = H
	g = 0
	u = m.G0
	d = u - 80
	m.G0 = d
	if l0 == g {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = w
	b = d + 12
	x = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b))) = 11519572
	h = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if h == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	e = Fn15534(m, h)
	a = m.M
	c = m.StepsLeft
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if e <= 1023 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	l = k | -32
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 1
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if n&1 != 0 {
		goto g
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if o&1 != 0 {
		f = g
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = base.I32_extend16_s(n)
	if p < 0 {
		goto h
	}
	i = p >> 5
i:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = base.I32_extend16_s(o)
	if j < 0 {
		goto j
	}
	q = j >> 5
k:
	if i != q {
		f = g
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j&2 != 0 {
		goto l
	}
	r = D
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if F&2 != 0 {
		goto n
	}
	s = E
o:
	m.StepsLeft = c - 1
	G = Fn23700(m, s, r, i<<1)
	a = m.M
	c = m.StepsLeft
	f = base.B2i32(base.B2i32(G == 0) != 0)
a:
	m.StepsLeft = c - 1
	H = Fn15607(m, b)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto p
	}
	t = f
q:
	m.G0 = d + 80
	m.StepsLeft = c
	return t
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	t = v & 1
	goto q
c:
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(y)
	goto f
d:
	l = k&31 | e<<5
	goto e
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	f = A & 1
	goto a
h:
	i = B
	goto i
j:
	q = C
	goto k
l:
	r = l1 + 6
	goto m
n:
	s = d + 18
	goto o
p:
	m.StepsLeft = c
	return 0
}
func Fn18032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, f, r, c, s, j, t, u, O, v, k, w, x, e, y, l int32
	var P, z, n, Q, A, g, B, C, o, D, R, p, E, F, G, q int32
	var h, H, S, I, J, i, d, K, T, U, V, W, X, L, Y, Z int32
	_, _, _ = U, W, Y
	N = m.G0
	f = N - 16
	m.G0 = f
	r = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = r
	s = -1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	t = j >> 5
	u = 39
	if c < 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if j < 0 {
		goto f
	}
	k = t
g:
	if c < k {
		goto h
	}
	w = k
i:
	x = v
	e = w
j:
	if j < 0 {
		goto k
	}
	y = t
l:
	l = y - e
	P = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if z&2 != 0 {
		goto m
	}
	n = P
n:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	A = base.I32_extend16_s(z)
	if A < 0 {
		goto o
	}
	g = A >> 5
p:
	if e < g {
		goto q
	}
	B = g
r:
	C = 0
	if C <= e {
		goto s
	}
	o = C
t:
	D = 0
	R = m.G0
	p = R - 16
	m.G0 = p
	*(*uint16)(unsafe.Add(b, uint32(p)+14)) = uint16(u)
	E = g - o
	if l < E {
		goto u
	}
	F = E
v:
	G = 0
	if G <= l {
		goto w
	}
	q = G
x:
	if q <= 0 {
		i = D
		goto a
	}
	h = n + o<<1
	H = q << 1
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint16)(unsafe.Add(b, uint32(h))))
	if u == S {
		goto z
	}
	I = 2
	J = H - I
	if J != 0 {
		h = h + I
		H = J
		goto y
	}
	i = D
a:
	m.G0 = p + 16
	if i != 0 {
		goto A
	}
	d = -1
B:
	K = 0
	if base.B2i32(d < K)|base.B2i32(l2 <= d) == K {
		goto C
	}
	m.StepsLeft = a - 1
	Y = Fn15645(m, l3, l0, c, l2-c)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	m.G0 = f + 16
	m.StepsLeft = a
	return
e:
	O = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	x = O
	e = 0
	goto j
f:
	k = v
	goto g
h:
	w = c
	goto i
k:
	y = x
	goto l
m:
	n = l0 + 6
	goto n
o:
	g = Q
	goto p
q:
	B = e
	goto r
s:
	o = B
	goto t
u:
	F = l
	goto v
w:
	q = F
	goto x
z:
	i = h
	goto a
A:
	d = (i - n) >> 1
	goto B
C:
	if d == s {
		goto D
	}
	m.StepsLeft = a - 1
	W = Fn15645(m, l3, l0, c, d-c)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	L = d + 1
	c = L
	s = L
	goto d
D:
	T = 39
	*(*uint16)(unsafe.Add(b, uint32(f)+14)) = uint16(T)
	m.StepsLeft = a - 1
	U = Fn15588(m, l3, f+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		r = c + 1
		goto c
	}
b:
	m.StepsLeft = a
	return
}
func Fn18099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, i, b, g, j, k, p, l, q, h, c, n, o, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 < d {
		goto b
	}
	i = d
c:
	if l1 < f {
		goto d
	}
	b = i
e:
	if b < d {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	e = 65535
a:
	return e
b:
	i = l1
	goto c
d:
	b = f
	goto e
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = g + b<<1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if base.B2i32(k&-1024 != 56320)|base.B2i32(b <= f) == 0 {
		goto g
	}
	h = b
	c = k
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	if c&64512 != 55296 {
		e = c
		goto a
	}
	n = h + 1
	if n == d {
		e = c
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g+n<<1))))
	if o&64512 != 56320 {
		e = c
		goto a
	}
	return c<<10 + o - 56613888
g:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(j-2))))
	l = b - base.B2i32(p&64512 == 55296)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(g+l<<1))))
	h = l
	c = q
	goto h
}
func Fn18101(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, i, c, g, n, o, j, d, e, k, l, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b <= f {
		goto b
	}
	i = 1
	c = f + i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(g+f<<(uint(i)%32)))))
	if base.B2i32(c == b)|base.B2i32(n&64512 != 55296) != 0 {
		d = c
		goto c
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g+c<<1))))
	if o&64512 != 56320 {
		d = c
		goto c
	}
	j = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	d = j
c:
	if b <= d {
		goto b
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(g+d<<1))))
	if e&64512 != 55296 {
		h = e
		goto a
	}
	k = d + 1
	if k == b {
		h = e
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(g+k<<1))))
	if l&64512 != 56320 {
		h = e
		goto a
	}
	return e<<10 + l - 56613888
a:
	return h
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	h = 65535
	goto a
}
func Fn18185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, g, n, o, p, c, h, q, r, f, s, t, i, u, v int32
	var d, w, j, k, x int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < l {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 0
	if e < g {
		c = g
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n <= e {
		c = g
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o+e<<2)))
	c = p
c:
	m.StepsLeft = b - 1
	h = Fn15493(m, 120)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	f = Fn18161(m, h, 3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = l2 & 65535
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	i = Fn15493(m, 120)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	d = Fn18161(m, i, 9)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
b:
	k = e + 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k < x {
		e = k
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(r))) = 7
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(v))) = 7
	goto b
}
func Fn18190(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, k, w, e, x, c, f, y, z, A, g, B int32
	var C, D, E, l, F, G, n, o, H, d, h, i, I, J, K, j int32
	var L, N, O, p, q, P int32
	if l1 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch r - 3 {
	case 0, 3:
		goto a
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn18190(m, l0, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn18190(m, l0, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 8 {
		goto e
	}
	n = k
f:
	if n&-2 != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	H = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if H == 0 {
		goto a
	}
	d = 0
	h = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 0
	if d < i {
		j = i
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if I <= d {
		j = i
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+d<<2)))
	j = K
c:
	L = *(*int32)(unsafe.Add(a, uint32(j)+116))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	m.StepsLeft = b - 1
	Fn18191(m, l0, L, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	p = d + 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(p) < uint32(P) {
		d = p
		h = q
		goto g
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(w)+112))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x == 0 {
		goto a
	}
	c = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = 0
	if c < f {
		g = f
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y <= c {
		g = f
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z+c<<2)))
	g = A
d:
	B = *(*int32)(unsafe.Add(a, uint32(g)+116))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+108))
	m.StepsLeft = b - 1
	Fn18191(m, l0, B, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	l = c + 1
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(l) < uint32(F) {
		c = l
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = G
	goto f
}
func Fn18263(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, q, y, z, A, B, C, d, r, D, E, F, G, H, I, J int32
	var e, f, s, g, h, i, K, j, k, l, t, u, v, n, w, o int32
	var p, c int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 4
	y = *(*int32)(unsafe.Add(a, uint32(x-q)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A-q)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if z != C {
		goto a
	}
	d = 1
	if l0 == l1 {
		c = d
		goto b
	}
	r = 480
	m.StepsLeft = b - 1
	D = Fn18118(m, l0+r, l1+r)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+600))
	if E != F {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+604))
	if G != H {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+656)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+656)))
	if I != J {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+592))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if e == f {
		c = d
		goto b
	}
	s = 0
	if base.B2i32(e == s)|base.B2i32(f == s) != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == h {
		p = 1
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i != K {
		p = 0
		goto c
	}
	j = 0
	if i == j {
		o = j
		goto d
	}
	k = g
	l = h
	t = i
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u == v {
		goto f
	}
	o = u - v
d:
	p = base.B2i32(o == 0)
c:
	if p != 0 {
		c = d
		goto b
	}
a:
	c = 0
b:
	m.StepsLeft = b
	return c
f:
	n = 1
	w = t - n
	if w != 0 {
		k = k + n
		l = l + n
		t = w
		goto e
	}
	o = j
	goto d
}
func Fn18465(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, f, r, s, t, u, v, g, w, d, k, l, x, h, y int32
	var n, i, e, j, z, o, p, A, B, C, D, E int32
	_, _ = A, D
	q = m.G0
	c = q - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+600))
	if f != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+352))
	if h != 0 {
		goto d
	}
e:
	C = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11519572
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	v = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11519572
	g = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if g == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	d = Fn15534(m, g)
	a = m.M
	b = m.StepsLeft
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if d <= 1023 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	l = k | -32
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	goto b
a:
	m.StepsLeft = b
	return
f:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(w)
	goto i
g:
	l = k&31 | d<<5
	goto h
j:
	m.StepsLeft = b - 1
	D = Fn15589(m, l0, i+4, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
d:
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11519572
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	A = Fn15607(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
k:
	i = n
	e = l2
	j = h + 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+121)))
	if z != 0 {
		goto n
	}
	o = e
o:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if p != 0 {
		i = p
		e = o
		j = j + 4
		goto m
	}
	goto l
n:
	if e == 0 {
		goto j
	}
	o = e - 1
	goto o
}
func Fn18674(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, f, b, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v int32
	var w, e int64
	m.StepsLeft = c - 1
	d = Fn15493(m, 136)
	a = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return d
a:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	b = Fn18663(m, d, l0)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 43763520
	if l0 != b {
		goto d
	}
e:
	goto c
d:
	m.StepsLeft = c - 1
	Fn17375(m, b, l0)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(i)
	w = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+69)))
	*(*uint16)(unsafe.Add(a, uint32(b)+69)) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	*(*uint8)(unsafe.Add(a, uint32(b)+86)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	goto e
}
func Fn18835(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, c, i, k, p, e, q, r, f, j, s, t, u, h, v int32
	var w, l, x, y, z, A, n, B, C, D, g int32
	d = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	if l0 == d {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	k = Fn15493(m, 24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if k == 0 {
		g = d
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn15744(m, k, 10034, 0, i, c+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 0 < r {
		goto c
	}
	if i <= 0 {
		goto f
	}
	f = d
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 0
	if f < j {
		h = j
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if s <= f {
		h = j
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(b, uint32(t+f<<2)))
	h = u
d:
	v = *(*int32)(unsafe.Add(b, uint32(h)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+12))
	m.StepsLeft = a - 1
	l = m.T0[w].(func(*base.Module, int32) int32)(m, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 0 < y {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 7
e:
	m.StepsLeft = a - 1
	Fn15753(m, e, l, c+12)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 0 < A {
		goto c
	}
	n = f + 1
	if i != n {
		f = n
		goto g
	}
	g = e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
c:
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	C = *(*int32)(unsafe.Add(b, uint32(B)+4))
	m.StepsLeft = a - 1
	m.T0[C].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = d
	goto b
f:
	g = e
	goto b
}
func Fn18880(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, c, u, k, v, l, d, f, w, x, y, z, n, A, g int32
	var h, i, j, o, p, q, r, B, s int32
	e = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= e {
		goto d
	}
	s = e
e:
	m.StepsLeft = b
	return s
d:
	m.StepsLeft = b - 1
	c = Fn15493(m, 16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = 43765900
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l < k {
		goto g
	}
	d = l >> 5
h:
	m.StepsLeft = b - 1
	f = Fn15493(m, d<<1+2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	if f == 0 {
		goto i
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if n&17 != 0 {
		g = e
		goto b
	}
	if n&2 != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = A
b:
	if d <= 0 {
		goto c
	}
	h = f
	i = g
	j = d
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(o)
	if o == 0 {
		goto c
	}
	p = 2
	q = 1
	if uint32(q) < uint32(j) {
		h = h + p
		i = i + p
		j = j - q
		goto k
	}
c:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*uint16)(unsafe.Add(a, uint32(B+d<<1))) = uint16(r)
	s = c
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b
	return 0
g:
	d = v
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
j:
	g = l0 + 6
	goto b
}
func Fn19196(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, g, e, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, f, F, G, H, I, J int32
	var b int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 4
	h = *(*int32)(unsafe.Add(a, uint32(g-e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j-e)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if i != l {
		b = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+240)))
	if n != o {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	if p != q {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if r != s {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	if t != u {
		b = c
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+260)))
	if v != w {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	if x != y {
		b = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if z != A {
		b = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if B != C {
		b = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	if D != E {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+244))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	m.StepsLeft = d - 1
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, f, F)
	a = m.M
	d = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	b = I
a:
	m.StepsLeft = d
	return b
b:
	m.StepsLeft = d
	return 0
}
func Fn19197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y int32
	var z, A, c float64
	if l0 == l1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < d {
		goto d
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if e == 0 {
		goto e
	}
f:
	z = *(*float64)(unsafe.Add(a, uint32(l0)+232))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if p == 0 {
		goto g
	}
h:
	A = *(*float64)(unsafe.Add(a, uint32(l1)+232))
	c = A
i:
	m.StepsLeft = b
	return base.F64_lt(z, c)
c:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+124))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < i {
		goto j
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if j == 0 {
		goto k
	}
l:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(l)
m:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(n)
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(o)
	goto f
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b
	return 0
k:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if k != 0 {
		goto m
	}
	goto l
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+124))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < t {
		c = float64(0)
		goto i
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+240)))
	if u == 0 {
		goto n
	}
b:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(w)
o:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(x)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(y)
	goto h
n:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if v != 0 {
		goto o
	}
	goto b
	goto b
}
func Fn19198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y int32
	var z, A, c float64
	if l0 == l1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < d {
		goto d
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if e == 0 {
		goto e
	}
f:
	z = *(*float64)(unsafe.Add(a, uint32(l0)+232))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if p == 0 {
		goto g
	}
h:
	A = *(*float64)(unsafe.Add(a, uint32(l1)+232))
	c = A
i:
	m.StepsLeft = b
	return base.F64_gt(z, c)
c:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+124))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < i {
		goto j
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if j == 0 {
		goto k
	}
l:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(l)
m:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(n)
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(o)
	goto f
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b
	return 0
k:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if k != 0 {
		goto m
	}
	goto l
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+124))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < t {
		c = float64(0)
		goto i
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+240)))
	if u == 0 {
		goto n
	}
b:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(w)
o:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(x)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(y)
	goto h
n:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if v != 0 {
		goto o
	}
	goto b
	goto b
}
func Fn19214(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, g, k, c, l, n, o, p, q, r, s, t, h, d, u int32
	var v, w, x, y, z, A, B, e int32
	var i int64
	var C float64
	_, _ = y, A
	f = 0
	j = m.G0
	g = j - 32
	m.G0 = g
	k = *(*int32)(unsafe.Add(b, uint32(l3)))
	if f < k {
		e = f
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+244))
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	l = Fn15498(m, c, 43766676, 43763772, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn15498(m, c, 43766676, 43763632, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	q = Fn15498(m, c, 43766676, 43765560, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn15498(m, c, 43766676, 43765604, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
c:
	h = 1
	d = g + 8
	i = 0
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(b, uint32(d))) = 43762796
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = i
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	v = *(*int32)(unsafe.Add(b, uint32(u)+60))
	m.StepsLeft = a - 1
	w = m.T0[v].(func(*base.Module, int32, float64, int32, int32) int32)(m, c, l1, h, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	C = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(l2))) = C
	m.StepsLeft = a - 1
	A = Fn18603(m, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = h
b:
	m.G0 = g + 32
	m.StepsLeft = a
	return e
d:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 16
	e = f
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 5
	m.StepsLeft = a - 1
	y = Fn18603(m, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn19388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, p, c, q, h, r, l, s, t, e, u, d, v, i, w, f int32
	var n, o, x, y, z, A, B, C, j, g, D, E, F, G, H, I int32
	var J, K int32
	_, _ = A, J
	k = 0
	p = m.G0
	c = p - 144
	m.G0 = c
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 11519572
	m.StepsLeft = b - 1
	h = Fn15498(m, l4, 43745848, 43745468, k)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = 0
	if l3|base.B2i32(h == l) == l {
		goto c
	}
	j = l4
	g = k
d:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+80))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32, int32, int32))(m, j, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	J = Fn15607(m, c+80)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		m.G0 = c + 144
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.StepsLeft = b - 1
	e = m.T0[t].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43787684
	d = c + 16
	v = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(d))) = 11519572
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn15534(m, i)
	a = m.M
	b = m.StepsLeft
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if f <= 1023 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	o = n | -32
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f + 1
h:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+184))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, e, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn15607(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	j = e
	g = e
	goto d
e:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(w)
	goto h
f:
	o = n&31 | f<<5
	goto g
}
func Fn19438(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, f, g, i, j float64
	var l, c, n, h, o, p, d, q, r, s, t, u, v, w, x, y int32
	var z, A int32
	e = float64(0)
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n <= 0 {
		goto c
	}
	j = e
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
c:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c))) = 43677768
	h = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if h == 0 {
		g = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	d = m.T0[p].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		g = e
		goto b
	}
	base.MemoryFill(m, d+4, int32(0), int32(220))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+44))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u != 0 {
		goto e
	}
f:
	f = float64(0)
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A != 0 {
		i = f
		goto h
	}
	g = f
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	i = g
h:
	j = i
	goto d
a:
	m.StepsLeft = b
	return float64(0)
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	k = Fn19195(m, d, c+12)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w <= 0 {
		f = k
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	goto f
}
func Fn19562(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, c, l, n, o, p, f, q, r, s, g, h, t, i, j int32
	var u, d, v, w int32
	var x int64
	e = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn16610(m, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if o == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	q = Fn729(m, n, f, 8849953, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	h = g - 16
	m.StepsLeft = b - 1
	Fn16610(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if i == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	d = Fn19568(m, i, h, c+16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d != 0 {
		goto f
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
	f = l0 + 16
	goto d
e:
	j = 0
	m.StepsLeft = b - 1
	Fn4521(m, j, 8689526, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	goto b
}
func Fn19590(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, j, k, l, e, n, d, o, p, q, f, r, g, h, s int32
	var t, u, v, w int32
	i = m.G0
	b = i - 48
	m.G0 = b
	m.StepsLeft = c - 1
	Fn16610(m, 0)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b+e))) = b + 36
	n = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if l == 8 {
		goto c
	}
	d = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	m.StepsLeft = c - 1
	o = Fn729(m, k, d, 8615513, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = c - 1
	Fn16610(m, f-16)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	Fn19202(m, g, t, u, v)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	d = l0 + e
	goto d
e:
	h = 0
	m.StepsLeft = c - 1
	Fn4521(m, h, 8553925, h)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19605(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, c, n, o, p, q, e, r, s, t, f, g, u, h, i int32
	var v, j, w, x, k, y, z, A int32
	d = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	Fn16610(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if p == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	r = Fn729(m, o, e, 8849953, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	g = f - 16
	m.StepsLeft = b - 1
	Fn16610(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if h == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+244))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+48))
	m.StepsLeft = b - 1
	k = m.T0[x].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn19567(m, k, l1, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	e = l0 + 16
	goto d
e:
	i = 0
	m.StepsLeft = b - 1
	Fn4521(m, i, 8553925, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn16617(m, g, 7, 8689632)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn19660(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, k, r, s, t, u, e, v, l, w, g, d, x, n, f int32
	var y, h, z, i, A, o, p, B, C, D, j int32
	_ = C
	q = m.G0
	b = q - 96
	m.G0 = b
	k = -1
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < r {
		j = k
		goto b
	}
	if l2 == 0 {
		goto e
	}
	if 0 <= l3 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	j = k
b:
	m.G0 = b + 96
	m.StepsLeft = c
	return j
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 43709456
	e = b + 32
	m.StepsLeft = c - 1
	Fn19436(m, l0, l1, e, b+16)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	l = b + 12
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if g < 0 {
		goto h
	}
	d = g >> 5
i:
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if x <= 0 {
		goto j
	}
	o = d
k:
	p = o
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	m.StepsLeft = c - 1
	C = Fn15607(m, e)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = p
	goto b
f:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 11519572
	m.StepsLeft = c - 1
	Fn15640(m, b+32, l2, l3)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
e:
	if l3 != 0 {
		goto g
	}
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 11519572
	goto c
a:
	m.StepsLeft = c
	return 0
h:
	d = w
	goto i
j:
	n = 0
	if g&1|base.B2i32(l3 < n) == n {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	p = d
	goto l
o:
	if base.B2i32(l3 < d)|base.B2i32(d <= 0) != 0 {
		i = f
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto p
	}
	h = y
q:
	if h == f {
		i = f
		goto d
	}
	m.StepsLeft = c - 1
	Fn15544(m, f, h, d)
	a = m.M
	c = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	i = z
d:
	m.StepsLeft = c - 1
	A = Fn15548(m, i, l3, d, l4)
	a = m.M
	c = m.StepsLeft
	o = A
	goto k
m:
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f|base.B2i32(l3 == 0) != 0 {
		goto o
	}
	goto n
p:
	h = b + 38
	goto q
}
func Fn19759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, r, f, j, s, t, u, g, k, v, l, n, w, x, y int32
	var h, z, A, B, C, c, D, E, F, o, i, G, H, I, e, J int32
	var K, L, N, p int32
	_, _, _ = B, E, L
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if j&1 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = base.I32_extend16_s(j)
	if g < 0 {
		goto f
	}
	k = g >> 5
g:
	if k == 0 {
		goto b
	}
	v = g & 30
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(v)
b:
	if f <= 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 0
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if w <= n {
		h = n
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x+0)))
	h = y
h:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, h, l1, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 1 {
		goto c
	}
	c = 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 10
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(D)
	m.StepsLeft = b - 1
	E = Fn15588(m, l1, d+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 0
	if c < i {
		e = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if G <= c {
		e = i
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H+c<<2)))
	e = I
d:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, e, l1, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = c + 1
	if f != p {
		c = p
		goto i
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return l1
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if s&1 != 0 {
		goto j
	}
k:
	goto b
j:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(t)
	goto k
f:
	k = u
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn19760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, p, g, q, i, F, G, H, d, r, I, J, s, K int32
	var L, N, O, t, u, j, f, P, k, l, Q, n, v, c, w, x int32
	var y, e, h, z, A, R, o, S, T, U, V, W, X, B int32
	_, _ = C, T
	m.StepsLeft = b - 1
	C = Fn16108(m, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if 0 < p {
		goto f
	}
g:
	m.StepsLeft = b
	return l1
a:
	m.StepsLeft = b
	return 0
f:
	g = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 0
	if g < i {
		d = i
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if F <= g {
		d = i
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G+g<<2)))
	d = H
c:
	if l2 != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if 0 < t {
		goto j
	}
d:
	B = g + 1
	if p != B {
		g = B
		goto h
	}
	goto g
i:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	m.StepsLeft = b - 1
	s = m.T0[J].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32))(m, s, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
j:
	u = *(*int32)(unsafe.Add(a, uint32(d)+92))
	j = d + 20
	f = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if k < 0 {
		goto l
	}
	l = k >> 5
m:
	if uint32(l) <= uint32(f) {
		e = 65535
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if k&2 != 0 {
		goto n
	}
	n = Q
o:
	v = n + f<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if c&63488 != 55296 {
		e = c
		goto b
	}
	if c&1024 == 0 {
		goto p
	}
	if f <= 0 {
		e = c
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(v-2))))
	if y&64512 != 55296 {
		e = c
		goto b
	}
	e = c + y<<10 - 56613888
b:
	h = e
q:
	if uint32(h) < 65536 {
		goto r
	}
	z = 2
s:
	A = z + f
	R = *(*int32)(unsafe.Add(a, uint32(d)+104))
	m.StepsLeft = b - 1
	o = Fn19763(m, R, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if o == 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32, int32))(m, o, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	if A < t+u {
		f = A
		goto k
	}
	goto d
l:
	l = P
	goto m
n:
	n = d + 26
	goto o
p:
	w = f + 1
	if w == l {
		e = c
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(n+w<<1))))
	if x&64512 != 56320 {
		e = c
		goto b
	}
	h = c<<10 + x - 56613888
	goto q
r:
	z = 1
	goto s
t:
	m.StepsLeft = b - 1
	T = Fn16072(m, l1, h)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn19835(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, l, d, e, n, o, p, q, r, s int32
	var t int32
	_, _, _ = g, k, q
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = b - 1
	g = Fn15743(m, l0+4, l1)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn15743(m, l0+28, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn15743(m, l0+140, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = l0 + 168
	m.StepsLeft = b - 1
	Fn15716(m, e, 10156, 10035, d, c+12)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o <= 0 {
		goto c
	}
b:
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+224)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 11519572
	m.StepsLeft = b - 1
	q = Fn15743(m, l0+284, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		s = 2
		*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(s)
		*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 11519572
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = 10034
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
		t = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		*(*int32)(unsafe.Add(a, uint32(t)+20)) = 10034
		m.G0 = c + 16
		m.StepsLeft = b
		return l0
	}
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 10034
	goto b
	goto b
}
func Fn19836(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, G, e, l, H, I, n, h, o, J, p, q, K, r, s, L int32
	var t, u, i, N, O, P, Q, v, R, S, T, j, U, V, W, d int32
	var X, f, w, Y, Z, x, k, y, aa, z, A, ab, B, C, ac, D int32
	var E, g, ad, ae, af, ag, ah, ai, aj, ak, al, am, F, an, ao, ap int32
	var aq, ar, as, at int32
	_, _, _, _, _, _ = ah, aj, al, ao, aq, as
	c = l0 + 4
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if G != 0 {
		goto b
	}
e:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if v != 0 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	if j != 0 {
		goto h
	}
i:
	d = l0 + 140
	X = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	if X != 0 {
		goto c
	}
j:
	m.StepsLeft = a - 1
	ah = Fn15607(m, l0+312)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aj = Fn15747(m, l0+284)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	al = Fn15607(m, l0+220)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if F != 0 {
		goto k
	}
d:
	m.StepsLeft = a - 1
	ao = Fn15747(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aq = Fn15747(m, l0+28)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	as = Fn15747(m, c)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = 0
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e < l {
		goto l
	}
	i = e
m:
	if i != 0 {
		goto n
	}
o:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if Q != 0 {
		goto b
	}
	goto e
l:
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	I = *(*int32)(unsafe.Add(b, uint32(H)))
	n = l - 1
	if n != 0 {
		goto p
	}
	u = n
q:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = u
	i = I
	goto m
p:
	h = e
	o = e
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	p = J + h
	q = 4
	K = *(*int32)(unsafe.Add(b, uint32(p+q)))
	*(*int32)(unsafe.Add(b, uint32(p))) = K
	r = 1
	s = o + r
	L = *(*int32)(unsafe.Add(b, uint32(c)+4))
	t = L - r
	if s < t {
		h = h + q
		o = s
		goto r
	}
	u = t
	goto q
n:
	m.StepsLeft = a - 1
	N = Fn19761(m, i)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15508(m, N)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto o
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	R = Fn16079(m, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15508(m, R)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
h:
	U = *(*int32)(unsafe.Add(b, uint32(j)))
	V = *(*int32)(unsafe.Add(b, uint32(U)+4))
	m.StepsLeft = a - 1
	m.T0[V].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto i
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	w = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f < w {
		goto s
	}
	g = f
t:
	if g != 0 {
		goto u
	}
v:
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	if ag != 0 {
		goto c
	}
	goto j
s:
	Y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(b, uint32(Y)))
	x = w - 1
	if x != 0 {
		goto w
	}
	E = x
x:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = E
	g = Z
	goto t
w:
	k = f
	y = f
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(d)+12))
	z = aa + k
	A = 4
	ab = *(*int32)(unsafe.Add(b, uint32(z+A)))
	*(*int32)(unsafe.Add(b, uint32(z))) = ab
	B = 1
	C = y + B
	ac = *(*int32)(unsafe.Add(b, uint32(d)+4))
	D = ac - B
	if C < D {
		k = k + A
		y = C
		goto y
	}
	E = D
	goto x
u:
	ad = *(*int32)(unsafe.Add(b, uint32(g)))
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+4))
	m.StepsLeft = a - 1
	m.T0[ae].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto v
k:
	m.StepsLeft = a - 1
	Fn15718(m, F)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn19972(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, f, o, g, p, q, d, r, s, h, i, j, t, k, l int32
	var u, e, v, w, x, y, z int32
	n = m.G0
	c = n - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn16610(m, f-16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f-8))) = l1
	g = c + 28
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+52))
	m.StepsLeft = b - 1
	d = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
c:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if j&17 != 0 {
		goto d
	}
	if j&2 != 0 {
		l = d + 6
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = t
f:
	l = k
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	e = Fn16606(m, l, u, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if h < 0 {
		goto i
	}
	i = h >> 5
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	goto c
i:
	i = s
	goto j
d:
	k = 0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	w = *(*int32)(unsafe.Add(a, _consts[146]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn808(m, w, x, 8745538, 2, c+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z - 1
	goto h
}
func Fn20007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, S, z, A, T, B, U, d, g, p, q, V, W, h, X int32
	var C, r, Y, D, E, Z, F, aa, e, i, s, t, ab, ac, u, ad int32
	var G, H, ae, j, I, J, v, af, K, L, ag, N, ah, f, k, w int32
	var x, ai, aj, y, ak, O, P, al, l, Q, am, n, R int32
	c = l3
	o = l1 + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	z = l0 + S<<4 + 502
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if uint32(A) <= uint32(o) {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(T)+72))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	d = U + o*24
	g = o
	p = A
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = d + 4
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 0 <= V {
		n = p
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l2 < W {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h <= l2 {
		n = p
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if X == c {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(B+h))) = uint8(c)
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*uint8)(unsafe.Add(a, uint32(B-C))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = g + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	D = l0 + Y<<4 + 502
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if uint32(E) <= uint32(r) {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	e = aa + r*24
	i = r
	s = E
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = e + 4
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 <= ab {
		j = s
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if h < ac {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u <= h {
		j = s
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if ad == c {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(F+u))) = uint8(c)
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*uint8)(unsafe.Add(a, uint32(F-G))) = uint8(c)
	H = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	m.StepsLeft = b - 1
	Fn20007(m, l0, i, u, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn20007(m, l0, i, H-G, c)
	a = m.M
	b = m.StepsLeft
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	j = ae
e:
	I = i + 1
	if uint32(I) < uint32(j) {
		e = e + 24
		i = I
		s = j
		goto h
	}
b:
	J = 0 - C
	v = g + 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	K = l0 + af<<4 + 502
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if uint32(L) <= uint32(v) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	f = ah + v*24
	k = v
	w = L
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = f + 4
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 <= ai {
		l = w
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if J < aj {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y <= J {
		l = w
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ak == c {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(N+y))) = uint8(c)
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*uint8)(unsafe.Add(a, uint32(N-O))) = uint8(c)
	P = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	m.StepsLeft = b - 1
	Fn20007(m, l0, k, y, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn20007(m, l0, k, P-O, c)
	a = m.M
	b = m.StepsLeft
	al = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	l = al
f:
	Q = k + 1
	if uint32(Q) < uint32(l) {
		f = f + 24
		k = Q
		w = l
		goto i
	}
c:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	n = am
d:
	R = g + 1
	if uint32(R) < uint32(n) {
		d = d + 24
		g = R
		p = n
		goto g
	}
a:
	m.StepsLeft = b
	return
}
func Fn20144(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, c, h, u, i, v, d, w, j, k, l, x, y, n, o int32
	var p, q, z, r, A, B, f, g, C, D, s int32
	e = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto c
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch w - 4 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	l = 1
	m.StepsLeft = b - 1
	x = Fn722(m, d, c+12, c+8, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	n = d
	o = 9
	p = l
	q = 28
g:
	m.StepsLeft = b - 1
	Fn691(m, o, p, 0, q, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	s = -1
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return s
b:
	m.StepsLeft = b - 1
	C = Fn20147(m, l1, f, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = C
	goto h
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = B
	g = A
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	f = r
	g = 0
	goto b
c:
	i = 1
	m.StepsLeft = b - 1
	Fn690(m, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		n = e
		o = h
		p = e
		q = 0
		goto g
	}
a:
	m.StepsLeft = b
	return 0
d:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	f = j
	g = k
	goto b
}
func Fn20152(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, t, c, u, v, g, h, w, i, j, x, y, f, k, l, n int32
	var o, p, q, r, z, A, d, s, B, C int32
	e = 0
	t = m.G0
	c = t - 80
	m.G0 = c
	m.StepsLeft = a - 1
	Fn16610(m, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	g = 1
	if v != g {
		goto b
	}
	j = l0 + 48
	m.StepsLeft = a - 1
	x = Fn726(m, j, c+32, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f != 0 {
		goto d
	}
	k = 9
e:
	if f != 0 {
		goto f
	}
	l = 12
g:
	n = j
	o = k
	p = f
	q = 1
	r = l
h:
	m.StepsLeft = a - 1
	Fn691(m, o, q, p, r, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
i:
	m.G0 = c + 80
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	A = m.G0
	d = A - 16
	m.G0 = d
	s = c + 12
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 13140
	m.StepsLeft = a - 1
	Fn16256(m, 43496092, 10511, 10512, d+8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = d + 16
	m.StepsLeft = a - 1
	Fn727(m, s)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
b:
	h = 1
	m.StepsLeft = a - 1
	Fn690(m, h, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	n = i
	o = g
	p = e
	q = e
	r = i
	goto h
d:
	k = 2
	goto e
f:
	l = 0
	goto g
}
func Fn20162(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, t, c, u, v, g, w, e, x, y, h, z, A, f, B, C int32
	var i, j, D, k, l, n, o, p, q, r, E, s, F, G, H int32
	d = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn16610(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != 2 {
		goto d
	}
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 4 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	z = Fn715(m, e, c+12, h)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	k = e
	l = h
	n = 0
f:
	o = n
	p = k
	q = l
	r = 9
g:
	m.StepsLeft = a - 1
	Fn691(m, r, q, 0, o, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	G = Fn15889(m, F, s+16)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = G
	goto h
d:
	g = 2
	m.StepsLeft = a - 1
	Fn690(m, g, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = 0
	p = d
	q = d
	r = 1
	goto g
b:
	f = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if B == 6 {
		goto i
	}
	i = 2
	m.StepsLeft = a - 1
	j = Fn708(m, f, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j != 0 {
		s = j
		goto c
	}
	k = f
	l = i
	n = 4
	goto f
e:
	y = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = y
	goto b
i:
	C = *(*int32)(unsafe.Add(b, uint32(f)))
	s = C
	goto c
}
func Fn20278(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p int32
	d = m.G0
	c = d - 80
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = 0
	m.StepsLeft = a - 1
	Fn1414(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = 8772995
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 8429575
	m.StepsLeft = a - 1
	Fn1417(m, 2, c - -64)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8953351
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8589533
	m.StepsLeft = a - 1
	Fn1417(m, 2, c+48)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8953351
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8589516
	m.StepsLeft = a - 1
	Fn1417(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn18942(m, c+76)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+76))
	if k == 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8958006
	*(*int32)(unsafe.Add(b, uint32(c))) = 8589347
	m.StepsLeft = a - 1
	Fn1417(m, 2, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1416(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1470(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.G0 = c + 80
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8589497
	m.StepsLeft = a - 1
	Fn1417(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var d, f, e, a, g, j, h, k, i int32
	d = l0
	f = int32(*(*uint16)(unsafe.Add(c, uint32(l2))))
	e = d & 64512
	a = l1
	g = base.B2i32(f == 0)
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	if e != 56320 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	m.StepsLeft = b
	return a + 4
b:
	if e == 56320 {
		h = 1023
		*(*int32)(unsafe.Add(c, uint32(l1))) = d&h | f&h<<10 + 65536
		k = 0
		*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(k)
		m.StepsLeft = b
		return l1 + 4
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	j = 0
	*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(j)
	a = a + 4
	g = 1
	goto a
d:
	i = a + 4
	if base.B2i32(d == 38)|base.B2i32(94 < uint32((d-32)&65535)) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = d
	m.StepsLeft = b
	return i
c:
	if e != 55296 {
		goto d
	}
	*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(d)
	m.StepsLeft = b
	return a
e:
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	m.StepsLeft = b
	return i
}
func Fn20614(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, x, e, y, z, i, j, A, k, f, l, n, o, B int32
	var p, q, r, s, t, u, v, C, D, d, w, E, F, G int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(g-3) <= 4294967293 {
		goto d
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn708(m, e, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j != 0 {
		k = j
		goto c
	}
	p = e
	q = i
	r = 4
f:
	s = 9
	t = p
	u = r
	v = q
g:
	m.StepsLeft = a - 1
	Fn691(m, s, v, 0, u, t)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	w = Fn20612(m, d, 2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
i:
	m.StepsLeft = a
	return
j:
	D = *(*int32)(unsafe.Add(b, uint32(f)))
	d = D
	goto b
d:
	h = 1
	m.StepsLeft = a - 1
	Fn690(m, h, 2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		s = h
		t = c
		u = c
		v = c
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	if g == 1 {
		d = c
		goto b
	}
	f = l0 - -64
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if l == 6 {
		goto j
	}
	if l == 1 {
		d = c
		goto b
	}
	n = 2
	m.StepsLeft = a - 1
	o = Fn708(m, f, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto b
	}
	p = f
	q = n
	r = 5
	goto f
e:
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	k = z
	goto c
h:
	m.StepsLeft = a - 1
	F = Fn20615(m, k, w)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	goto i
}
func Fn20636(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, x, e, y, z, i, j, A, k, f, l, n, o, B int32
	var p, q, r, s, t, u, v, C, D, d, w, E, F, G int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(g-3) <= 4294967293 {
		goto d
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn708(m, e, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j != 0 {
		k = j
		goto c
	}
	p = e
	q = i
	r = 4
f:
	s = 9
	t = p
	u = r
	v = q
g:
	m.StepsLeft = a - 1
	Fn691(m, s, v, 0, u, t)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	w = Fn20612(m, d, 2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
i:
	m.StepsLeft = a
	return
j:
	D = *(*int32)(unsafe.Add(b, uint32(f)))
	d = D
	goto b
d:
	h = 1
	m.StepsLeft = a - 1
	Fn690(m, h, 2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		s = h
		t = c
		u = c
		v = c
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	if g == 1 {
		d = c
		goto b
	}
	f = l0 - -64
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if l == 6 {
		goto j
	}
	if l == 1 {
		d = c
		goto b
	}
	n = 2
	m.StepsLeft = a - 1
	o = Fn708(m, f, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto b
	}
	p = f
	q = n
	r = 5
	goto f
e:
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	k = z
	goto c
h:
	m.StepsLeft = a - 1
	F = Fn20637(m, k, w)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	goto i
}
func Fn20926(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, c, q, g, r, s, h, t, e, u, i, v, w, x, y int32
	var f, j, k, d, l, z, n, A int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if q == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c-4144)))
	h = c - 4120
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(h))) = t + 1
	e = c - 4104
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn20923(m, c-4168)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if s&4096 == 0 {
		goto g
	}
	i = 0
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if v != 46 {
		f = i
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if w == 0 {
		goto h
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if x != 46 {
		f = i
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	f = base.B2i32(y == 0)
c:
	j = f
i:
	if j != 0 {
		goto f
	}
g:
	k = c - 4152
	d = *(*int32)(unsafe.Add(b, uint32(k)))
	if d != 0 {
		goto j
	}
k:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn689(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	g = 0
	m.StepsLeft = a - 1
	Fn4521(m, g, 8746109, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	j = 1
	goto i
j:
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if l&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	n = z - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	if n != 0 {
		goto b
	}
	if l&128 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4982(m, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(k))) = 0
	goto k
l:
	m.StepsLeft = a - 1
	Fn23726(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn20940(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, e, k, g, c, d, l, h, n, o, p, f, q, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(e-4144)))
	if k&3840 == 256 {
		goto c
	}
	m.StepsLeft = b - 1
	o = Fn20939(m, e-4168)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != -1 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	g = e - 4104
	m.StepsLeft = b - 1
	c = Fn23713(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(n)
	m.StepsLeft = b
	return
f:
	base.MemoryCopy(m, h, g, c)
	goto g
d:
	f = *(*int32)(unsafe.Add(a, uint32(e-4152)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if q&64 == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn20979(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, g, f, h, n, o, d, e, p, i, q int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = g - 4104
	h = *(*int32)(unsafe.Add(a, uint32(g-4124)))
	if h != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn23713(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5030(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(q)
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	n = Fn4498(m, 0, 8512270, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	goto b
e:
	base.MemoryCopy(m, i, f, d)
	goto f
}
func Fn21050(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aa, d, ab, j, ac, ad, ae, R, i, af, S, c, k, T, l, ag int32
	var A, n, ah, ai, B, o, aj, ak, p, C, e, D, al, U, q, E int32
	var am, an, r, F, ao, ap, s, V, t, aq, ar, as, at, au, f, g int32
	var G, av, W, u, H, aw, ax, v, I, ay, az, h, J, K, X, aA int32
	var aB, L, N, Y, aC, aD, O, Z, w, aE, P, x, aF, aG, Q, y int32
	var aH, aI, z, aJ int32
	aa = m.G0
	d = aa - 16
	m.G0 = d
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(b, _consts[147]))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = ac
	*(*int32)(unsafe.Add(b, uint32(d))) = d + 12
	m.StepsLeft = a - 1
	ad = Fn728(m, ab, 8849953, d)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto h
	}
	if ad == -1 {
		goto c
	}
	R = -64
	i = j + R
	af = *(*int32)(unsafe.Add(b, uint32(d)+12))
	S = *(*int32)(unsafe.Add(b, uint32(af)))
	c = S + R
	k = S - 32
	T = 0
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if ag&4 != 0 {
		goto o
	}
	B = 8
	o = T
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == l {
		p = l
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj+B))))
	if ak != 0 {
		goto q
	}
	B = B + 24
	o = o + 1
	goto p
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a
	return
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(e) < uint32(C) {
		goto r
	}
	D = e
s:
	al = *(*int32)(unsafe.Add(b, uint32(c)+8))
	U = al & 4
	if U != 0 {
		goto t
	}
	r = e
	F = e*24 + 8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == D {
		goto e
	}
	ao = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(ao+F))))
	if ap != 0 {
		s = r
		goto i
	}
	r = r + 1
	F = F + 24
	goto u
a:
	*(*int32)(unsafe.Add(b, uint32(k))) = p
	goto d
o:
	A = 8
	n = T
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == l {
		p = l
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(ah+A))))
	if ai == 0 {
		A = A + 16
		n = n + 1
		goto v
	}
	p = n
	goto a
q:
	p = o
	goto a
w:
	Z = 0
	w = *(*int32)(unsafe.Add(b, uint32(i)+20))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	if aE&4 != 0 {
		goto x
	}
	Q = 8
	y = Z
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == w {
		z = w
		goto b
	}
	aH = *(*int32)(unsafe.Add(b, uint32(i)+16))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(aH+Q))))
	if aI != 0 {
		goto j
	}
	Q = Q + 24
	y = y + 1
	goto y
f:
	if t != 0 {
		goto z
	}
	goto w
r:
	D = C
	goto s
e:
	t = 0
	goto f
i:
	if uint32(C) <= uint32(s) {
		goto e
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if U != 0 {
		goto A
	}
	t = V + s*24
	goto f
t:
	q = e
	E = e<<4 | 8
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == D {
		goto e
	}
	am = *(*int32)(unsafe.Add(b, uint32(c)+16))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(am+E))))
	if an != 0 {
		s = q
		goto i
	}
	q = q + 1
	E = E + 16
	goto B
A:
	t = V + s<<4
	goto f
z:
	aq = *(*int32)(unsafe.Add(b, uint32(t)))
	ar = *(*int32)(unsafe.Add(b, uint32(aq)))
	m.StepsLeft = a - 1
	as = Fn21045(m, i, ar)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto h
	}
	if as != -1 {
		goto d
	}
	au = *(*int32)(unsafe.Add(b, _consts[1]))
	if au != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	g = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(g) < uint32(f) {
		goto C
	}
	G = g
D:
	av = *(*int32)(unsafe.Add(b, uint32(c)+8))
	W = av & 4
	if W != 0 {
		goto E
	}
	v = g
	I = g*24 + 8
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == G {
		goto g
	}
	ay = *(*int32)(unsafe.Add(b, uint32(c)+16))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(ay+I))))
	if az != 0 {
		h = v
		goto k
	}
	v = v + 1
	I = I + 24
	goto F
l:
	goto d
C:
	G = f
	goto D
g:
	goto l
k:
	if uint32(f) <= uint32(h) {
		goto g
	}
	if W != 0 {
		goto G
	}
	L = h
	N = h*24 + 32
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if L == f-1 {
		goto m
	}
	Y = L + 1
	aC = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(aC+N))))
	if aD == 0 {
		L = Y
		N = N + 24
		goto H
	}
	O = Y
n:
	*(*int32)(unsafe.Add(b, uint32(k))) = O
	goto l
E:
	u = g
	H = g<<4 | 8
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == G {
		goto g
	}
	aw = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(aw+H))))
	if ax != 0 {
		h = u
		goto k
	}
	u = u + 1
	H = H + 16
	goto I
m:
	O = f
	goto n
G:
	J = h
	K = h<<4 + 24
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if J == f-1 {
		goto m
	}
	X = J + 1
	aA = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(aA+K))))
	if aB == 0 {
		J = X
		K = K + 16
		goto J
	}
	O = X
	goto n
K:
	*(*int32)(unsafe.Add(b, uint32(j-20))) = 0
	aJ = *(*int32)(unsafe.Add(b, uint32(j-40)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = aJ
	goto c
b:
	*(*int32)(unsafe.Add(b, uint32(j-16))) = z
	goto K
x:
	P = 8
	x = Z
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == w {
		z = w
		goto b
	}
	aF = *(*int32)(unsafe.Add(b, uint32(i)+16))
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(aF+P))))
	if aG == 0 {
		P = P + 16
		x = x + 1
		goto L
	}
	z = x
	goto b
j:
	z = y
	goto b
	goto j
}
func Fn21231(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, d, o, p, q, f, r, s, t, g, u int32
	var v, h, e, w, x, y, z int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	l = Fn728(m, k, 8796286, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch o - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	m.StepsLeft = b - 1
	Fn696(m, 1, 34, d)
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
a:
	m.StepsLeft = b
	return
c:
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
	h = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn21233(m, w, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = e
	goto f
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	g = t
	goto c
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	f = Fn21232(m, p, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn21285(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, g, b, h, i, j, d, k, l, n, o, p, f, q, r, s int32
	var t, u, v int32
	e = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 36
	m.StepsLeft = c - 1
	i = Fn728(m, h, 8966725, b+16)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(d-24)))
	if k == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d-74))))
	if p&2 != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	u = Fn21284(m, d-88, r, 1, s, t)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	m.StepsLeft = c - 1
	Fn4521(m, 0, 8745845, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
d:
	f = 0
	m.StepsLeft = c - 1
	Fn4521(m, f, 8648144, f)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn21325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, f, n, g, c, o, h, p, q, r, s, t, u, i, v int32
	var j, k, w, e, x int32
	var y int64
	_ = r
	l = m.G0
	d = l - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n&64 != 0 {
		goto d
	}
	g = 262
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	m.StepsLeft = b - 1
	c = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(h)
	y = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	p = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	r = Fn4459(m, q, c, d, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	if j != 0 {
		goto f
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	g = 6
	goto e
a:
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)+16))
	e = 0
	m.StepsLeft = b - 1
	Fn3256(m, j, k, w, e, e, e, l3, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn21427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, e, f, k, l, g, n, o, p, h, q, r, s, i int32
	var t, u int32
	_ = t
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	if base.B2i32(l1 == 3082)|base.B2i32(l1&251 != 10) == 0 {
		goto d
	}
e:
	if l2 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if p == 0 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	m.StepsLeft = b - 1
	r = Fn21429(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn21418(m, i, r, -1, 1, 14118)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if e != 0 {
		goto h
	}
	g = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = g
	goto e
h:
	f = 0
	m.StepsLeft = b - 1
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, f, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		g = k
		goto i
	}
a:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	if l1 == 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn21422(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = -1
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if n == 0 {
		goto l
	}
	goto k
g:
	m.StepsLeft = b - 1
	h = Fn21428(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = h
	if h == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn21483(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, n, o, p, f, c, q, r, s, t, g, u, h, v, i int32
	var j, d, w, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if l&144 != 0 {
		goto b
	}
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(p)
	f = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	c = *(*int32)(unsafe.Add(a, uint32(f)+20))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if r != 0 {
		goto a
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < t {
		goto d
	}
e:
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+316)) = uint16(g)
	u = *(*int32)(unsafe.Add(a, uint32(c)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = u + 1
	h = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if h == g {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21414(m, h, 8395478, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 7
	j = *(*int32)(unsafe.Add(a, uint32(i)+164))
	if j == 0 {
		goto a
	}
	d = j
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 7
	w = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = w + 1
	k = *(*int32)(unsafe.Add(a, uint32(d)+164))
	if k != 0 {
		d = k
		goto g
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn21419(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = o
		goto c
	}
f:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 1
	goto e
}
func Fn21590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, h, l, b, n, o, i, p, j, f, k int32
	var g, q int64
	e = l1
	d = l2
	g = l3
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+12))
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	q = Fn23521(m, h, g, 0)
	c = m.M
	a = m.StepsLeft
	if q < 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(c, _consts[150]))
	m.StepsLeft = a - 1
	b = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, h, e, d&131071)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	o = base.B2i32(b < 0)
	i = *(*int32)(unsafe.Add(c, _consts[151]))
	if o&base.B2i32(i == 27) != 0 {
		goto d
	}
	if b < 0 {
		j = b
		f = i
		goto a
	}
	if base.B2i32(b == 0)|base.B2i32(d <= b) != 0 {
		goto g
	}
	e = e + b
	d = d - b
	g = g + base.I64_extend_i32_u(b)
	goto c
h:
	m.StepsLeft = a
	return 778
b:
	*(*int32)(unsafe.Add(c, uint32(k))) = 0
	m.StepsLeft = a
	return 13
i:
	if f != 51 {
		goto h
	}
	k = l0 + 20
	goto b
g:
	if b < d {
		k = l0 + 20
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	*(*int32)(unsafe.Add(c, uint32(l0)+20)) = f
	if j < d {
		goto i
	}
	m.StepsLeft = a
	return 0
e:
	p = *(*int32)(unsafe.Add(c, _consts[151]))
	j = -1
	f = p
	goto a
f:
	m.StepsLeft = a
	return 0
}
func Fn21652(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, l, e, n, f, o, p, d, g, q, r, s, t, u int32
	var v, w, x, y, z int32
	var A, h, i int64
	_, _ = u, w
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	m.StepsLeft = b - 1
	Fn21494(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+44)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = h
	m.StepsLeft = b - 1
	c = Fn21363(m, h+17)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	f = Fn21538(m, l0, e, n, c, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[152]))
	if q != 0 {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
b:
	A = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = A
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 7
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = c + p
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(g)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	m.StepsLeft = b
	return g
e:
	r = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 46129364
	v = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = v - s
	w = 46129400
	x = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = x - 1
	goto f
}
func Fn21791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, d, i, j, k, e, f, l int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	d = Fn21648(m, h, l1, b+47, b+40)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	switch d {
	case 0:
		goto d
	case 1, 2, 3, 4, 5, 6:
		goto a
	case 7:
		goto e
	default:
	}
	if d != 3082 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	m.StepsLeft = c - 1
	Fn21697(m, l0, 8418747, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if base.B2i32(l2 == e)&base.B2i32(f == l3) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	m.StepsLeft = c - 1
	Fn21697(m, l0, 8968697, b+16)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	m.StepsLeft = c
	return
}
func Fn21815(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_, _ = q, s
	m.StepsLeft = b - 1
	Fn21816(m, l0)
	a = m.M
	b = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(e) <= uint32(l0) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(f) <= uint32(l0) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l0) < uint32(h) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l0
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	l = *(*int32)(unsafe.Add(a, _consts[152]))
	if l != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn21357(m, c, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l0
	m.StepsLeft = b
	return 0
e:
	n = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 46129364
	r = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = r - o
	s = 46129400
	t = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = t - 1
	goto f
}
func Fn21869(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var g, h, c, e, i, l, n, d, f, j, o, p, k, q int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g&67110912 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c+h))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))))
	if e == i {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[158]))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[158]))))
	if l == n {
		goto b
	}
	d = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d+h))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[159]))))
	if f == j {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[158]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[158]))))
	if o != p {
		goto a
	}
h:
	d = d + 1
	goto f
a:
	m.StepsLeft = b
	return
i:
	q = 171
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k | g
	goto a
c:
	goto i
b:
	c = c + 1
	goto d
e:
	if e != 0 {
		goto b
	}
	k = 268435456
	goto c
g:
	if f != 0 {
		goto h
	}
	k = 536870912
	goto c
}
func Fn21901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, l, n, g, o, p, h, q, c, r, s, t int32
	var u, v, f int32
	i = m.G0
	d = i - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn21898(m, e, 172, l2, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto c
	}
	f = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s - r
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t | 8
	m.StepsLeft = b - 1
	Fn21907(m, l0, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l3 != 1 {
		f = c
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v | 4
	f = c
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if j <= k {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8824040, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	g = Fn21898(m, e, 172, l2, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto c
	}
	m.StepsLeft = b - 1
	Fn21535(m, e, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		f = 0
		goto b
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn22021(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var r, f, s, i, c, j, g, t, u, k, d, v, l, n, o, h int32
	var p, q, w, x, e int32
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if r != 135 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if f == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if i == 0 {
		goto a
	}
	c = i
	j = 0
	g = 1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if t&8 != 0 {
		q = c
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch u - 173 {
	case 0:
		goto f
	case 1:
		o = c
		goto d
	default:
		e = j
	}
b:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if w*g != 1 {
		e = 0
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	e = base.B2i32(x&128 == 0)
	goto b
c:
	goto g
d:
	h = 0
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p != 0 {
		c = p
		j = h
		g = h - g
		goto e
	}
	e = h
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto a
	}
	d = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if v&8 != 0 {
		q = d
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l != 173 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		d = n
		goto h
	}
	goto a
i:
	if l == 174 {
		o = d
		goto d
	}
	goto a
	goto a
}
func Fn22023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, f, s, d, n, e, t, g, c, h, i, o, j, u, v, w int32
	var x, p, y, z, k, A, B, C, q, D, E, r int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if f != 0 {
		goto b
	}
	d = 0
c:
	n = 1
	m.StepsLeft = a - 1
	e = Fn22024(m, l, d+n, n)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	if base.B2i32(e == g)|base.B2i32(d <= g) == g {
		goto d
	}
e:
	m.StepsLeft = a
	return e
b:
	s = *(*int32)(unsafe.Add(b, uint32(f)))
	d = s
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	c = f + 16
	h = e + 20
	i = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = c - 8
	j = *(*int32)(unsafe.Add(b, uint32(o)))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(j)+5)))
	if u&2 != 0 {
		goto g
	}
	x = int32(*(*uint16)(unsafe.Add(b, uint32(c+4))))
	m.StepsLeft = a - 1
	p = Fn22025(m, l0, l1, x-1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if p == 0 {
		goto h
	}
	k = p
i:
	A = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	B = Fn22140(m, l0, j, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = B
	q = k
j:
	*(*int32)(unsafe.Add(b, uint32(h))) = q
	D = *(*int32)(unsafe.Add(b, uint32(e)+16))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	*(*uint8)(unsafe.Add(b, uint32(D+i))) = uint8(E)
	r = i + 1
	if d != r {
		c = c + 16
		h = h + 4
		i = r
		goto f
	}
	goto e
g:
	m.StepsLeft = a - 1
	v = Fn21550(m, l0, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	q = v
	goto j
h:
	z = *(*int32)(unsafe.Add(b, uint32(l)+8))
	k = z
	goto i
}
func Fn22068(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, l, d, e, u, n, v, w, h, i, j, o, x, y, p int32
	var q, f, r, s, z, A, B, c, t int32
	_ = z
	k = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if k < l {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	d = k
	e = l
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(g)+16))
	n = u + d<<4
	v = *(*int32)(unsafe.Add(b, uint32(n)+4))
	if v == 0 {
		c = e
		goto a
	}
	if l1 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(n)))
	h = l1
	i = w
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if j == o {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[158]))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[158]))))
	if x != y {
		c = e
		goto a
	}
h:
	p = 1
	h = h + p
	i = i + p
	goto f
a:
	t = d + 1
	if t < c {
		d = t
		e = c
		goto e
	}
	goto d
b:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if q != 0 {
		goto i
	}
	f = l0
j:
	r = *(*int32)(unsafe.Add(b, uint32(f)+92))
	s = int32(1) << (uint(d) % 32)
	if r&s != 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+92)) = int32(int64(r) | int64(s))
	if d != 1 {
		c = e
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn21431(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(b, uint32(g)+20))
	c = B
	goto a
g:
	if j != 0 {
		goto h
	}
	goto b
i:
	f = q
	goto j
k:
	m.StepsLeft = a
	return
}
func Fn22171(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, o, g, l, p, q, r, b, i, s, t, n, h, u, v, w int32
	var x, e, f, y int32
	var z, A, j int64
	var k float64
	_, _ = q, x
	d = 0
	o = m.G0
	g = o - 16
	m.G0 = g
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l)+80)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	if l1 == d {
		goto d
	}
	m.StepsLeft = c - 1
	q = Fn21551(m, l, l1, p, 67, g+12)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b == 0 {
		goto e
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if i&36 != 0 {
		goto f
	}
	if i&8 != 0 {
		goto g
	}
	if i&18 == 0 {
		e = d
		f = b
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		e = d
		f = b
		goto a
	}
	t = m.G0
	n = 16
	h = t - n
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	m.StepsLeft = c - 1
	x = Fn21510(m, u, h+8, v, w)
	a = m.M
	c = m.StepsLeft
	A = *(*int64)(unsafe.Add(a, uint32(h)+8))
	m.G0 = h + n
	j = A
c:
	if j <= 0 {
		e = d
		f = b
		goto a
	}
h:
	e = 1
	f = b
a:
	m.StepsLeft = c - 1
	Fn21470(m, f)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	m.G0 = g + 16
	m.StepsLeft = c
	return e
d:
	e = d
	f = 0
	goto a
b:
	m.StepsLeft = c
	return 0
e:
	e = d
	f = 0
	goto a
f:
	z = *(*int64)(unsafe.Add(a, uint32(b)))
	j = z
	goto c
g:
	k = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(k, float64(-9.223372036854775e+18)) != 0 {
		e = d
		f = b
		goto a
	}
	if base.F64_gt(k, float64(9.223372036854775e+18)) != 0 {
		goto h
	}
	j = base.I64_trunc_sat_f64_s(k)
	goto c
}
func Fn22182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, I, c, e, k, l, n, o, p, q, J, K, L, r, s, N int32
	var t, f, g, u, O, d, h, v, w, x, y, z, A, P, Q, R int32
	var B, C, S, D, i, T, E, F, U, G, H, V int32
	j = 0
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < I {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	c = l2 + 8
	e = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 == e {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	if l&128 != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o + 1
	p = 2
	q = 4
	*(*int32)(unsafe.Add(a, uint32(l1+k<<(uint(p)%32)+q))) = o
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l1+J<<(uint(p)%32)+q)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+13)))
	r = L
	s = K
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	if r&4 == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = *(*int32)(unsafe.Add(a, uint32(N)))
	if t == 0 {
		goto a
	}
	f = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+24))
	u = 0
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if u < O {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if G != 0 {
		f = G
		goto j
	}
a:
	H = e + 1
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H < V {
		c = c + 48
		e = H
		goto f
	}
	goto e
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1+k<<2+4)))
	if n != 0 {
		r = l
		s = n
		goto i
	}
	goto h
k:
	d = g + 8
	h = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if -1 == h {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	if w&128 != 0 {
		goto n
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y + 1
	z = 2
	A = 4
	*(*int32)(unsafe.Add(a, uint32(l1+v<<(uint(z)%32)+A))) = y
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l1+P<<(uint(z)%32)+A)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	B = R
	C = Q
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	if B&4 == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+44))
	D = *(*int32)(unsafe.Add(a, uint32(S)))
	if D == 0 {
		goto b
	}
	i = D
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+24))
	m.StepsLeft = b - 1
	Fn22182(m, l0, l1, T, -1)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if E != 0 {
		i = E
		goto p
	}
b:
	F = h + 1
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if F < U {
		d = d + 48
		h = F
		goto m
	}
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1+v<<2+4)))
	if x != 0 {
		B = w
		C = x
		goto o
	}
	goto c
	goto c
}
func Fn22252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, h, p, q, r, i, s, c, d, e, j, t, u, v int32
	var f, k, w, l, x int32
	var y, z int64
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = int64(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if int64(1)<<(uint(y)%64)&-6148914691236517206 != 0 {
		goto a
	}
	if 2 <= l1 {
		goto c
	}
	l = g
d:
	m.StepsLeft = b - 1
	Fn21487(m, l0, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o != 0 {
		goto e
	}
	h = 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+104))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = 4
	s = *(*int32)(unsafe.Add(a, uint32(q+r*20-i)))
	c = 0
	d = l2 + i
	e = 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int64(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if int64(1)<<(uint(z)%64)&-6148914691236517206 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2+c<<2)))
	m.StepsLeft = b - 1
	u = Fn21687(m, t, j, s)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u^h < 0 {
		goto h
	}
	f = e
i:
	k = e + 1
	if l1 != k {
		c = f
		d = d + 4
		e = k
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2+f<<2)))
	l = w
	goto d
e:
	h = -1
	goto f
b:
	m.StepsLeft = b
	return
h:
	f = c
	goto i
}
func Fn22367(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, d, k, f, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
	_, _, _ = n, t, v
	g = m.G0
	c = g - 16
	m.G0 = c
	if l1 <= 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e = int32(uint32(i)>>2) & 3
	if l1&1 == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[161]))))
	m.StepsLeft = b - 1
	Fn22368(m, l0, l1, l2, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	d = Fn21382(m, 8470277, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	n = Fn21418(m, l, d, -1, f, -1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[152]))
	if p != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 46129364
	u = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = u - r
	v = 46129400
	w = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = w - 1
	goto e
}
func Fn22560(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, e, o, p, f, d, q, g, r, s, h, t, u int32
	var i, v, w, x, y, z, A, j, B, C, D, E, F int32
	_, _, _, _ = r, v, z, C
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	f = e - p
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if h&128|base.B2i32(t != 1) == 0 {
		goto e
	}
	x = h & 65519
	*(*uint16)(unsafe.Add(a, uint32(d)+236)) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	z = Fn22645(m, y, c+12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	B = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	C = Fn545(m, B, 0, 8524179, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4982(m, E)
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
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, _consts[162]))
	g = 0
	m.StepsLeft = b - 1
	r = Fn545(m, q, g, 8459427, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, _consts[165]))
	i = 0
	m.StepsLeft = b - 1
	v = Fn545(m, u, i, 8399423, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22587(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, t, g, h, i, u, j, k, l, n, v, w, o, p int32
	var x, y, q, z, r, A, B, c, C, D, s, E int32
	_ = A
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(d) {
		goto d
	}
	h = 0
	if d == h {
		o = h
		goto b
	}
	i = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 7 {
		goto e
	}
	j = 9
	k = 1
	l = i
	n = 6
f:
	m.StepsLeft = a - 1
	Fn691(m, j, k, 0, n, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(b, uint32(p)+20))
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	q = *(*int32)(unsafe.Add(b, uint32(p-y)))
	if q == 0 {
		goto g
	}
	c = q + 208
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if C != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+16))
	s = base.B2i32(D != 0)
i:
	if s != 0 {
		goto j
	}
c:
	m.StepsLeft = a
	return
e:
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	o = w
	goto b
d:
	e = 1
	f = 0
	m.StepsLeft = a - 1
	Fn690(m, f, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		g = 0
		j = e
		k = f
		l = g
		n = g
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	z = *(*int32)(unsafe.Add(b, _consts[162]))
	r = 0
	m.StepsLeft = a - 1
	A = Fn545(m, z, r, 8459427, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	s = 1
	goto i
j:
	m.StepsLeft = a - 1
	Fn22648(m, c, l1, o, 8800734)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22713(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, e, f, o, p, g, q, r, h, i, c, d, s, j int32
	var t int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if e == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if h != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn4521(m, g, 8459948, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[166]))
	if o == p {
		goto f
	}
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.StepsLeft = b - 1
	c = Fn23713(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(t)
	m.StepsLeft = b
	return
i:
	base.MemoryCopy(m, j, i, c)
	goto j
}
func Fn22720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, f, o, g, d, p, q, h, i, r, e, s, t int32
	var j int32
	_ = l
	k = *(*int32)(unsafe.Add(a, _consts[167]))
	m.StepsLeft = b - 1
	l = Fn737(m, l3, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(c-16))) = l1
	*(*int32)(unsafe.Add(a, uint32(c-12))) = l0
	if l2 != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l2)))
		o = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(c-24))) = 776
		*(*int32)(unsafe.Add(a, uint32(c-32))) = f
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		h = 6
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
		h = 262
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 != 0 {
		j = 6
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
		j = 262
	}
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = j
	m.StepsLeft = b
	return
}
func Fn22869(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, c, g, l, n, h, o, p, q, r, e, f, s, t int32
	var u, d, v, w, x int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if p == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	q = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	e = 0
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if uint32(s) <= uint32(e) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+288))
	u = *(*int32)(unsafe.Add(a, uint32(t+f)))
	d = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn755(m, l1, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = e + 1
	f = f + 4
	goto f
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4521(m, h, 8459948, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	n = *(*int32)(unsafe.Add(a, _consts[166]))
	if l == n {
		goto b
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10696252
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	goto h
}
func Fn22871(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, c, g, l, n, h, o, p, q, r, e, f, s, t int32
	var d, u, v, w int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if p == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	q = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	e = 0
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if uint32(s) <= uint32(e) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+292))
	d = *(*int32)(unsafe.Add(a, uint32(t+f)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn755(m, l1, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = e + 1
	f = f + 8
	goto f
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4521(m, h, 8459948, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	n = *(*int32)(unsafe.Add(a, _consts[166]))
	if l == n {
		goto b
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10696252
	m.StepsLeft = b
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	goto h
}
func Fn22878(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, e, f, o, p, g, q, r, h, i, c, d, s, j int32
	var t int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if e == 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+324))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.StepsLeft = b - 1
	c = Fn23713(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(t)
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto h
	}
i:
	g = 0
	m.StepsLeft = b - 1
	Fn4521(m, g, 8459948, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = b
	return
h:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[166]))
	if o == p {
		goto c
	}
	goto i
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	base.MemoryCopy(m, j, i, c)
	goto g
}
func Fn22970(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, f, g, n, o, h, p, e, d, q int32
	var r int64
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if f == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+308))
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	switch e - 13 {
	case 0:
		goto g
	default:
	case 3:
		goto h
	case 5:
		d = 12
		goto b
	}
	d = int32(1) << (uint(e) % 32)
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn22738(m, c, l1, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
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
	k = m.ExcPending
	if k == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4521(m, h, 8459948, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[166]))
	if n == o {
		goto a
	}
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
h:
	d = 1022
	goto b
g:
	d = 2097152
	goto b
}
func Fn22973(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, f, o, p, g, q, r, s, t, u, v, e, d int32
	var w, h, i, j, x, y int32
	_ = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if c == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 11 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(e)+48))
	w = *(*int32)(unsafe.Add(a, uint32(e)+52))
	h = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if h&65280 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&15 != 8 {
		goto g
	}
	j = 0
h:
	if j == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4702(m, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto j
	}
k:
	g = 0
	m.StepsLeft = b - 1
	Fn4521(m, g, 8459948, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = b
	return
j:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[166]))
	if o == p {
		goto a
	}
	goto k
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	t = Fn3252(m, c, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if v != 0 {
		goto a
	}
	goto f
g:
	j = i & 128
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	m.StepsLeft = b
	return
}
func Fn22995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, U, y, z, V, W, g, h, X, A, i, B, e, f, Y int32
	var C, Z, aa, D, j, E, k, F, G, l, c, ab, H, n, o, p int32
	var I, J, K, q, L, r, s, ac, N, t, u, v, O, P, Q, w int32
	var R, x, ad, ae, af, ag, ah, ai, aj, S int32
	_, _ = V, ag
	T = m.G0
	d = T - 16
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = U + 88
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto i
	}
	g = z
j:
	h = *(*int32)(unsafe.Add(a, uint32(y)+16))
	X = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, uint32(h+(X|g)<<2)))
	if A == -1 {
		goto c
	}
	i = A + h
	B = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if B == l1 {
		k = i
		goto d
	}
	e = i
	f = B
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(Y != g) != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C != Z {
		goto e
	}
	m.StepsLeft = b - 1
	aa = Fn23700(m, f+16, l1+16, C)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		k = e
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D == -1 {
		goto c
	}
	j = D + h
	E = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if E != l1 {
		e = j
		f = E
		goto k
	}
	k = j
d:
	F = k
l:
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(G)+196))
	if l1 == l {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if c == ab {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if l1 == s {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if c != ac {
		goto a
	}
	N = 16
	t = 0
	if c == t {
		x = t
		goto f
	}
	u = l1 + N
	v = s + N
	O = c
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if P == Q {
		goto p
	}
	x = P - Q
f:
	if x != 0 {
		goto a
	}
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	af = *(*int32)(unsafe.Add(a, _consts[166]))
	m.StepsLeft = b - 1
	ag = Fn545(m, af, 0, 8825554, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	S = 46101488
q:
	m.G0 = d + 16
	m.StepsLeft = b
	return S
a:
	m.StepsLeft = b - 1
	ai = Fn4459(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto g
	}
	S = ai
	goto q
i:
	m.StepsLeft = b - 1
	V = Fn4536(m, l1)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = W
	goto j
c:
	F = 0
	goto l
m:
	H = 16
	n = 0
	if c == n {
		r = n
		goto h
	}
	o = l1 + H
	p = l + H
	I = c
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if J == K {
		goto s
	}
	r = J - K
h:
	if r == 0 {
		goto b
	}
	goto n
s:
	q = 1
	L = I - q
	if L != 0 {
		o = o + q
		p = p + q
		I = L
		goto r
	}
	r = n
	goto h
p:
	w = 1
	R = O - w
	if R != 0 {
		u = u + w
		v = v + w
		O = R
		goto o
	}
	x = t
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn23001(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, j, k, u, v, w, d, l, n, e, o, f, x, y, z int32
	var A, B, C, p, D, g, q, h, r, E, i, F, s int32
	var G int64
	_ = v
	t = m.G0
	c = t - 208
	m.G0 = c
	j = -1
	k = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 1 {
		goto c
	}
	e = k
d:
	o = 0
	f = c + 192
	m.StepsLeft = a - 1
	Fn22999(m, 46130792, o, o, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[168])) = e
	y = 0
	*(*uint8)(unsafe.Add(b, _consts[169])) = uint8(y)
	m.StepsLeft = a - 1
	z = Fn23000(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4698(m, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	s = z
e:
	m.G0 = c + 208
	m.StepsLeft = a
	return s
c:
	u = int32(*(*uint8)(unsafe.Add(b, _consts[169])))
	if u != 1 {
		goto f
	}
	v = 46101744
	w = *(*int32)(unsafe.Add(b, _consts[168]))
	d = c + 16
	*(*int32)(unsafe.Add(b, _consts[168])) = d
	l = c + 12
	n = 0
	if 0|base.B2i32(l == n) == n {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = 0
	goto e
h:
	e = w
	goto d
g:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(d))) = l
	goto h
a:
	C = int32(m.ExcTag)
	G = int64(m.ExcVals[0])
	m.ExcPending = 0
	if C == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	m.StepsLeft = a
	return 0
i:
	p = int32(G)
	m.G0 = c
	D = *(*int32)(unsafe.Add(b, uint32(p+4)))
	g = *(*int32)(unsafe.Add(b, uint32(p)))
	q = c + 12
	h = 0
	r = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if base.B2i32(r == h)|base.B2i32(q == h) == h {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if i == 0 {
		goto m
	}
	j = i
	k = e
	goto b
k:
	E = *(*int32)(unsafe.Add(b, uint32(g)))
	if E == q {
		goto n
	}
	i = 0
o:
	goto l
n:
	i = r
	goto o
m:
	m.StepsLeft = a - 1
	Fn23505(m, g, D)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23029(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, d, n, e, f, o, p, g, q, r, s int32
	var t, u, v int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	m.StepsLeft = b - 1
	j = Fn728(m, i, 8621711, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[170]))
	if l != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[171]))
	if e == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	if p == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, 46130708, r, c+8)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	d = 0
	m.StepsLeft = b - 1
	Fn4521(m, d, 8657429, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	f = 0
	m.StepsLeft = b - 1
	Fn4521(m, f, 8543522, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	g = 0
	m.StepsLeft = b - 1
	Fn23443(m, g, 2, 8600113, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn23061(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, v, c, j, k, l, w, x, e, n, o, p, d, y, z, A int32
	var B, C, D, q, E, F, G, r, s, f, t, g, u, H, h, I int32
	var J int64
	_ = w
	i = 0
	v = m.G0
	c = v - 192
	m.G0 = c
	j = i
	k = -1
	l = i
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != 1 {
		goto c
	}
	p = j
	d = l
d:
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[168])) = d
	m.StepsLeft = a - 1
	Fn23080(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4506(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = 46101744
	x = *(*int32)(unsafe.Add(b, _consts[168]))
	e = c + 16
	*(*int32)(unsafe.Add(b, _consts[168])) = e
	n = c + 12
	o = 0
	if 0|base.B2i32(n == o) == o {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	p = 0
	d = x
	goto d
f:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(e))) = n
	goto g
a:
	G = int32(m.ExcTag)
	J = int64(m.ExcVals[0])
	m.ExcPending = 0
	if G == 0 {
		goto h
	}
	m.ExcPending = 1
i:
	m.StepsLeft = a
	return 0
e:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(b, _consts[173]))
	A = *(*int32)(unsafe.Add(b, uint32(z)+8))
	m.StepsLeft = a - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0+16, y)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != -1 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn23080(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = -1
k:
	*(*int32)(unsafe.Add(b, _consts[168])) = d
	m.G0 = c + 192
	m.StepsLeft = a
	return q
j:
	q = 0
	goto k
h:
	r = int32(J)
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(r+4)))
	f = *(*int32)(unsafe.Add(b, uint32(r)))
	t = c + 12
	g = 0
	u = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if base.B2i32(u == g)|base.B2i32(t == g) == g {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if h == 0 {
		goto n
	}
	j = s
	k = h
	l = d
	goto b
l:
	H = *(*int32)(unsafe.Add(b, uint32(f)))
	if H == t {
		goto o
	}
	h = 0
p:
	goto m
o:
	h = u
	goto p
n:
	m.StepsLeft = a - 1
	Fn23505(m, f, s)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, e, i, d, j, f, k, l, n, o, p, q, r, s, g int32
	var t int32
	var u int64
	_ = l
	m.StepsLeft = b - 1
	c = Fn5030(m, l2&-8+24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if l2 != 0 {
		goto d
	}
e:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+e))) = uint8(i)
	m.StepsLeft = b - 1
	d = Fn4593(m, l0, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if f != 1 {
		goto f
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = u
b:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	base.MemoryCopy(m, e, l1, l2)
	goto e
f:
	if f == 7 {
		goto g
	}
	m.StepsLeft = b - 1
	o = Fn4561(m, d, l3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	l = Fn4603(m, k, l3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23158(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, f, q, g, r, s, h, i, t, u, e, j, k, l, c int32
	var d, v, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f-32))))
	if q == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f-40)))
	h = *(*int32)(unsafe.Add(a, uint32(s-72)))
	if h == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if e == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn23713(m, e)
	a = m.M
	b = m.StepsLeft
	k = 0
	if k < j {
		goto f
	}
	l = k
g:
	c = l
h:
	m.StepsLeft = b - 1
	d = Fn5044(m, c, 1, 24)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	n = d + 16
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(x)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	g = 0
	m.StepsLeft = b - 1
	Fn4521(m, g, 8766951, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	i = 0
	m.StepsLeft = b - 1
	Fn4521(m, i, 8766951, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	c = 0
	goto h
f:
	l = j
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
j:
	base.MemoryCopy(m, n, e, c)
	goto k
}
func Fn23256(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, h, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, i, y, j, z, A int32
	k = m.G0
	c = k - 32
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 280
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn23254(m, l1, l2, n, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if p&4 == 0 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn5015(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	base.MemoryCopy(m, d, r, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 != 0 {
		f = d
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	f = d
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	g = 0
	m.StepsLeft = b - 1
	Fn3256(m, f, u, v, g, 2, c, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if x == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4982(m, z)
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
}
func Fn23261(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, h, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, i, y, j, z, A int32
	k = m.G0
	c = k - 32
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 280
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn23254(m, l1, 0, n, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if p&4 == 0 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn5015(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	base.MemoryCopy(m, d, r, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 != 0 {
		f = d
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	f = d
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	g = 0
	m.StepsLeft = b - 1
	Fn3256(m, f, u, v, g, 2, c, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if x == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4982(m, z)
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
}
func Fn23494(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, p, h, q, e, r, s, i, j, t, k, l, n, o, u int32
	var c, v, w, d, x, y, z, A, B, C, D, E int32
	_ = C
	f = 0
	g = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != g {
		goto d
	}
	e = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn708(m, e, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j != 0 {
		c = j
		goto c
	}
	k = e
	l = 9
	n = i
	o = 4
f:
	m.StepsLeft = a - 1
	Fn691(m, l, n, 0, o, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	v = *(*int32)(unsafe.Add(b, _consts[175]))
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	d = Fn954(m, 0, w+1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	z = Fn3181(m, d, c+16, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if z != B {
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[175])) = d
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[176])) = E
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
d:
	h = 1
	m.StepsLeft = a - 1
	Fn690(m, h, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		k = f
		l = g
		n = f
		o = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	c = s
	goto c
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	C = Fn3171(m, d, 3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23619(m *base.Module, l0 float64) float64 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	l := m.M
	var B, j, k, C int32
	var n, b, o, p, q, h, a, r, c, s, t, u, e, v, w, d float64
	var x, y, z, f, A, g float64
	B = m.G0
	j = B - 16
	m.G0 = j
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if uint32(k) <= 1072243195 {
		if uint32(k) < 1044816030 {
			g = float64(1)
		} else {
			n = float64(1)
			b = base.F64_mul(l0, l0)
			o = base.F64_mul(b, float64(0.5))
			p = base.F64_sub(n, o)
			q = base.F64_mul(b, b)
			g = base.F64_add(p, base.F64_add(base.F64_sub(base.F64_sub(n, p), o), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(q, q), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, float64(0)))))
		}
	} else {
		if 2146435072 <= uint32(k) {
			g = base.F64_sub(l0, l0)
		} else {
			m.StepsLeft = i - 1
			C = Fn23617(m, l0, j)
			l = m.M
			i = m.StepsLeft
			h = *(*float64)(unsafe.Add(l, uint32(j)+8))
			a = *(*float64)(unsafe.Add(l, uint32(j)))
			switch C&3 - 1 {
			case 0:
				e = base.F64_mul(a, a)
				v = base.F64_mul(a, e)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(v, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(v, float64(0.16666666666666632)))))
			case 1:
				w = float64(1)
				d = base.F64_mul(a, a)
				x = base.F64_mul(d, float64(0.5))
				y = base.F64_sub(w, x)
				z = base.F64_mul(d, d)
				g = base.F64_neg(base.F64_add(y, base.F64_add(base.F64_sub(base.F64_sub(w, y), x), base.F64_sub(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(z, z), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			case 2:
				f = base.F64_mul(a, a)
				A = base.F64_mul(a, f)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(A, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(A, float64(0.16666666666666632))))
			default:
				r = float64(1)
				c = base.F64_mul(a, a)
				s = base.F64_mul(c, float64(0.5))
				t = base.F64_sub(r, s)
				u = base.F64_mul(c, c)
				g = base.F64_add(t, base.F64_add(base.F64_sub(base.F64_sub(r, t), s), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(u, u), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			}
		}
	}
	m.G0 = j + 16
	m.StepsLeft = i
	return g
}
func Fn23641(m *base.Module, l0 float64) float64 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	l := m.M
	var x, j, k, y int32
	var d, h, a, e, n, o, b, p, q, r, f, s, t, c, u, v float64
	var w, g float64
	x = m.G0
	j = x - 16
	m.G0 = j
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if uint32(k) <= 1072243195 {
		if uint32(k) < 1045430272 {
			g = l0
		} else {
			d = base.F64_mul(l0, l0)
			g = base.F64_add(base.F64_mul(base.F64_mul(l0, d), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(base.F64_mul(d, base.F64_mul(d, d)), base.F64_add(base.F64_mul(d, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), l0)
		}
	} else {
		if 2146435072 <= uint32(k) {
			g = base.F64_sub(l0, l0)
		} else {
			m.StepsLeft = i - 1
			y = Fn23617(m, l0, j)
			l = m.M
			i = m.StepsLeft
			h = *(*float64)(unsafe.Add(l, uint32(j)+8))
			a = *(*float64)(unsafe.Add(l, uint32(j)))
			switch y&3 - 1 {
			case 0:
				o = float64(1)
				b = base.F64_mul(a, a)
				p = base.F64_mul(b, float64(0.5))
				q = base.F64_sub(o, p)
				r = base.F64_mul(b, b)
				g = base.F64_add(q, base.F64_add(base.F64_sub(base.F64_sub(o, q), p), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(r, r), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			case 1:
				f = base.F64_mul(a, a)
				s = base.F64_mul(a, f)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(s, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(s, float64(0.16666666666666632)))))
			case 2:
				t = float64(1)
				c = base.F64_mul(a, a)
				u = base.F64_mul(c, float64(0.5))
				v = base.F64_sub(t, u)
				w = base.F64_mul(c, c)
				g = base.F64_neg(base.F64_add(v, base.F64_add(base.F64_sub(base.F64_sub(t, v), u), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(w, w), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			default:
				e = base.F64_mul(a, a)
				n = base.F64_mul(a, e)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(n, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(n, float64(0.16666666666666632))))
			}
		}
	}
	m.G0 = j + 16
	m.StepsLeft = i
	return g
}
func Fn23677(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, e, r, n, s, o, f, t, u, v, p, w, c, x int32
	var q, g, y, z, A, B, h, d, i, C int32
	_ = u
	j = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = k - 1 | k
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l&8 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = e
	r = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = e + r
	n = 0
e:
	if n != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	o = s
f:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(o-f) < uint32(l1) {
		goto g
	}
	p = 0
	w = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if base.B2i32(l1 == p)|base.B2i32(w < p) != 0 {
		h = l0
		d = l1
		i = f
		goto b
	}
	c = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+(l0+l1)-1))))
	if x == 10 {
		goto i
	}
	q = c - 1
	if l1+q != 0 {
		c = q
		goto h
	}
	h = l0
	d = l1
	i = f
b:
	if d != 0 {
		goto j
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = C + d
a:
	m.StepsLeft = b
	return
c:
	o = j
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l | 32
	n = -1
	goto e
g:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = b
		return
	}
l:
	m.StepsLeft = b
	return
i:
	g = l1 + c
	y = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto l
	}
	if uint32(z) < uint32(g) {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	h = l0 + g
	d = 0 - c
	i = B
	goto b
j:
	base.MemoryCopy(m, i, h, d)
	goto k
}
func Fn23720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var t, c, e, u, f, g, n, v, o, p, q, h, i, w, j, r int32
	var k, l, s, x int32
	var d int64
	t = m.G0
	c = t - 32
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if e == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if u != 0 {
		goto c
	}
	l = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = l + 1
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0+l))))
	if x == e {
		l = s
		goto d
	}
	m.StepsLeft = a
	return s - 1
b:
	m.StepsLeft = a
	return 0
c:
	f = l1 + 1
	g = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = c + int32(uint32(g)>>3)&28
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	o = 1
	*(*int32)(unsafe.Add(b, uint32(n))) = int32(int64(v) | int64(o<<(uint(g)%32)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if p != 0 {
		f = f + o
		g = p
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if q == 0 {
		k = l0
		goto a
	}
	h = l0
	i = q
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(c+int32(uint32(i)>>3)&28)))
	if int32(uint32(w)>>(uint(i)%32))&1 == 0 {
		k = h
		goto a
	}
	j = h + 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if r != 0 {
		h = j
		i = r
		goto f
	}
	k = j
a:
	m.StepsLeft = a
	return k - l0
}
func Fn23736(m *base.Module, l0 int32, l1 float64) {
	c := m.M
	var n, h, a, i, o, p, q, j, k, r, s, d, e, f int64
	var t, b, l, g int32
	n = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	h = base.I64_reinterpret_f64(l1)
	a = h & 4503599627370495
	i = int64(uint64(h)>>52) & 2047
	if base.B2i32(i == n) == 0 {
		if i != 2047 {
			d = i + 15360
			e = int64(uint64(a) >> 4)
			f = a << 60
		} else {
			d = 32767
			e = int64(uint64(a) >> 4)
			f = a << 60
		}
	} else {
		if a == 0 {
			o = 0
			d = o
			e = n
			f = o
		} else {
			p = 0
			l = base.I32_wrap_i64(base.I64_clz(a))
			g = l + 49
			if g&64 != 0 {
				j = 0
				k = a << (uint(base.I64_extend_i32_u(l+-15)) % 64)
			} else {
				if g == 0 {
					j = a
					k = p
				} else {
					q = base.I64_extend_i32_u(g)
					j = a << (uint(q) % 64)
					k = p<<(uint(q)%64) | int64(uint64(a)>>(uint(base.I64_extend_i32_u(64-g))%64))
				}
			}
			*(*int64)(unsafe.Add(c, uint32(b))) = j
			*(*int64)(unsafe.Add(c, uint32(b)+8)) = k
			r = *(*int64)(unsafe.Add(c, uint32(b)+8))
			s = *(*int64)(unsafe.Add(c, uint32(b)))
			d = base.I64_extend_i32_u(15372 - l)
			e = r ^ 281474976710656
			f = s
		}
	}
	*(*int64)(unsafe.Add(c, uint32(l0))) = f
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = h&int64(-9223372036854775807-1) | d<<48 | e
	m.G0 = b + 16
	return
}
func Fn23796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, d, l, n, o, c, p, q, r, s, e, t, u int32
	var v, w, x, y, z, A, f, B, g, C int32
	_, _ = q, v
	if l3 != 0 {
		goto c
	}
	if l4&132 != 0 {
		goto d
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
	Fn11751(m, 9059171, 0, l5)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 524550, f, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 524550, g, g)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, l5)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	if l2 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)+76))
	if n&4096 != 0 {
		goto f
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
	Fn11751(m, 9059171, 0, 8713795)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8713795)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 786690, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn8890(m, o, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = 0
	m.StepsLeft = a - 1
	t = Fn7174(m, 6007, l0, 8833451, c, l2, s, e, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn6327(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(0 < t)
g:
	m.StepsLeft = a - 1
	q = Fn6327(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn23917(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, e, j, s, c, t, h, u, k, l, v, w, x, y, f int32
	var i, n, g, z, d, A, o, p, B, C, D, E, F, G, H, I int32
	var J, K int32
	_, _, _, _ = B, D, G, I
	q = l2
	r = m.G0
	e = r - 144
	m.G0 = e
	m.StepsLeft = b - 1
	j = Fn15493(m, 220)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j != 0 {
		goto e
	}
f:
	m.G0 = e + 144
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = l4
	c = e + 80
	t = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	h = *(*int32)(unsafe.Add(a, uint32(e+76)))
	if h == 0 {
		goto g
	}
	k = -1
	l = base.B2i32(l3 == k)
	if l&0|base.B2i32(l3 < k) != 0 {
		goto b
	}
	if l|0 != 0 {
		goto h
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(h+l3<<1))))
	if v != 0 {
		goto b
	}
	f = l3
	i = 8
c:
	if f <= 1023 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	n = i | -32
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 1
d:
	g = e + 12
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(q)
	z = 34
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(g))) = 11519572
	m.StepsLeft = b - 1
	d = Fn19934(m, j, l0, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+144)) = uint16(o)
	p = 11519572
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = p
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = 43801340
	m.StepsLeft = b - 1
	B = Fn15613(m, d+76, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn15613(m, d+140, g)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = 0
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+212)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(d)+204)) = l1
	m.StepsLeft = b - 1
	G = Fn15607(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	goto f
g:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(u)
	goto d
h:
	if l3 != -1 {
		f = l3
		i = 8
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn15534(m, h)
	a = m.M
	b = m.StepsLeft
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = x
	i = y
	goto c
b:
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto d
i:
	n = i&31 | f<<5
	goto j
}
