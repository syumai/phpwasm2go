package p27

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p21"
	"unsafe"
)

func Fn140(m *base.Module, l0 int32, l1 int32) {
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
	y = 11200352
l:
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	g = 2
	h = x + T<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	o = h + l<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	p = 11200156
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
	y = 11200356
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
	ac = 11295660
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
func Fn170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4365(m, 2, 8558899, q)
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
	Fn4365(m, 2, 8559181, d)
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
	Fn4365(m, 2, 8559264, d+16)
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
	Fn4365(m, 2, 8558739, t)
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
	Fn4365(m, 2, 8559058, s)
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
	Fn4365(m, 2, 8558975, E)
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
	Fn4365(m, 2, 8558814, D)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	c = D
	goto a
}
func Fn177(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, k, f, y, z, l, A, n, B, o, C, D, E, F, p int32
	var G, H, I, J, K, q, L, N, d, g, O, P, Q, r, R, S int32
	var T, U, s, t, u, V, W, X, Y, Z, e, h, aa, ab, i, ac int32
	var ad, ae, j, v, af, ag, ah, ai, aj, ak int32
	var w int64
	_, _ = T, af
	x = m.G0
	c = x - 112
	m.G0 = c
	k = 48
	base.MemoryFill(m, c - -64, int32(0), k)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if z&16 != 0 {
		goto g
	}
	l = 216
h:
	A = *(*int32)(unsafe.Add(a, uint32(y+l)))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = c
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if B&64 != 0 {
		goto i
	}
	o = 262
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if C&8 != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10215564
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	e = Z
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if aa == 8 {
		goto n
	}
	if h != 0 {
		j = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i != 0 {
		goto o
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+32))
	e = ae
	goto m
g:
	l = 220
	goto h
i:
	o = 6
	goto j
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	p = Fn4409(m, E+F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	m.StepsLeft = b - 1
	Fn4417(m, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn193(m, I, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(q)+20))
	N = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d = N
	g = L * 24
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if O != 0 {
		goto q
	}
r:
	s = 24
	d = d + s
	g = g - s
	goto p
a:
	m.StepsLeft = b
	return
q:
	P = *(*int32)(unsafe.Add(a, uint32(d+20)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if Q != 0 {
		goto s
	}
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	T = Fn4439(m, S, P, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto r
s:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	goto t
l:
	m.StepsLeft = b - 1
	u = Fn4409(m, t)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn193(m, W, u)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	m.StepsLeft = b - 1
	af = Fn3105(m, c - -64, c+44)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	Fn3833(m, ah, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn4547(m, aj+16)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.G0 = c + 112
	m.StepsLeft = b
	return
d:
	v = 0
	goto f
u:
	v = j
	goto f
b:
	goto u
n:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = ab
	goto b
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ac != 1 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ad != 0 {
		j = 0
		goto b
	}
	goto e
	goto e
}
func Fn215(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, B, aa, C, ab, D, g, d, ac, ad, h, ae, E, F, o, p int32
	var G, H, af, ag, I, i, J, j, K, ah, q, L, ai, r, s, t int32
	var u, v, aj, ak, N, al, c, am, an, ao, O, ap, e, P, Q, R int32
	var w, aq, ar, as, x, at, au, av, aw, S, ax, f, T, U, V, y int32
	var ay, az, aA, k, aB, z, W, X, Y, aC, A, Z, aD, l, aE, aF int32
	var aG int64
	n = 0
	B = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != B {
		goto i
	}
	g = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac == 8 {
		goto j
	}
	q = d
k:
	L = 1
	if q == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = L
	s = 3
	t = g
	u = ai + 16
	v = 0
d:
	m.StepsLeft = b - 1
	Fn661(m, s, r, u, v, t)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if ak != 0 {
		goto m
	}
n:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn209(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if an != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn521(m, g)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
i:
	C = 1
	m.StepsLeft = b - 1
	Fn660(m, C, C)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		D = 0
		r = D
		s = B
		t = n
		u = n
		v = D
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	if d == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if h == d {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ae&1 != 0 {
		goto p
	}
	I = h
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(i == d)
	if i == d {
		j = J
		goto c
	}
	if i != 0 {
		I = i
		goto q
	}
	j = J
c:
	K = j
r:
	if K != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	q = ah
	goto k
p:
	E = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if E == 0 {
		goto s
	}
	F = E + 1
	o = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = F - 1
	G = 0
	H = base.B2i32(p != G)
	if p == G {
		j = H
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+288))
	ag = *(*int32)(unsafe.Add(a, uint32(af+o)))
	if ag != d {
		F = p
		o = o + 4
		goto t
	}
	j = H
	goto c
s:
	K = 0
	goto r
l:
	r = L
	s = 9
	t = g
	u = n
	v = 18
	goto d
m:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
	goto n
o:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if ao == 0 {
		x = c
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if O == 0 {
		goto u
	}
	w = O
v:
	aq = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if aq != 0 {
		x = w
		goto f
	}
	m.StepsLeft = b - 1
	ar = Fn203(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	x = ar
f:
	m.StepsLeft = b - 1
	at = Fn206(m, x, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == -1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn205(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if aw == 0 {
		k = c
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if S == 0 {
		goto w
	}
	y = S
x:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+48))
	if ay != 0 {
		k = y
		goto g
	}
	m.StepsLeft = b - 1
	az = Fn203(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	k = az
g:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aB == 0 {
		goto e
	}
	z = k + 56
	W = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if W&65280 == 0 {
		l = z
		goto h
	}
	if W&255 == 10 {
		goto y
	}
	A = z
z:
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
	l = A
h:
	aG = *(*int64)(unsafe.Add(a, uint32(l)))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l1))) = aG
	m.StepsLeft = b
	return
u:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+128))
	e = ap
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if P != 0 {
		e = P
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if Q != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e
	w = e
	goto v
B:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = R
	goto C
w:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+128))
	f = ax
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if T != 0 {
		f = T
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if U != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = f
	y = f
	goto x
E:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(U)+140)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = V
	goto F
y:
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = X + 8
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(X)+17)))
	if aC == 0 {
		l = Y
		goto h
	}
	A = Y
	goto z
}
func Fn220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, c, y, i, z, A, B, C, j, D, E, p, d int32
	var F, G, H, I, k, J, K, q, e, L, N, O, P, l, Q, R int32
	var r, n, S, T, U, V, o, W, s, X, Y, t, Z, aa, ab, ac int32
	var u, ad, f, g int32
	var ae, af, ag int64
	h = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v == h {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if Y&1 != 0 {
		goto d
	}
	Z = 11296552
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[6])) = aa
	m.StepsLeft = b - 1
	ab = Fn198(m, Z, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	f = (ad - u) >> 4
	g = ab
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	m.StepsLeft = b
	return g
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	if x&64 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 56
		f = 3
		g = h
		goto b
	}
	c = 11296552
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[6])) = y
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if z != 0 {
		goto e
	}
	d = i
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+81)))
	if F != 0 {
		goto g
	}
	e = d
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	if L != 0 {
		goto i
	}
	n = e
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	if T == n {
		goto k
	}
	o = n
l:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(o))) = S - 48
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = W + 16
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	f = (X - s) >> 4
	g = 0
	goto b
e:
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	if A == i {
		goto m
	}
	j = i
n:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(j))) = ae
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	p = E + 16
	*(*int32)(unsafe.Add(a, _consts[6])) = p
	d = p
	goto f
m:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[6]))
		j = C
		goto n
	}
a:
	m.StepsLeft = b
	return 0
g:
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	if G == d {
		goto o
	}
	k = d
p:
	af = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(k))) = af
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	q = K + 16
	*(*int32)(unsafe.Add(a, _consts[6])) = q
	e = q
	goto h
o:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	k = I
	goto p
i:
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	if N == e {
		goto q
	}
	l = e
r:
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l))) = ag
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	r = R + 16
	*(*int32)(unsafe.Add(a, _consts[6])) = r
	n = r
	goto j
q:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	l = P
	goto r
k:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	o = V
	goto l
d:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	f = t
	g = h
	goto b
}
func Fn274(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn661(m, p, q, s, t, r)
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
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	if U != 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if X == 2 {
		goto k
	}
l:
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn4371(m, Z, 8511078, 0)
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
	Fn660(m, w, w)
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
	R = *(*int32)(unsafe.Add(a, _consts[4]))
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
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn4371(m, V, 8398281, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
r:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+184))
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = F
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	if G != 0 {
		goto s
	}
t:
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = ac
	*(*int32)(unsafe.Add(a, _consts[10])) = e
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
	Fn269(m, c)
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
func Fn310(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, L, c, r, s, t, u, v, i, N, w, O, P, Q, j, x int32
	var y, k, z, f, g, R, S, T, U, V, W, X, A, B, l, C int32
	var D, E, d, Y, F, Z, G, aa, ab, H, I, n, J, o, K, ac int32
	var p, ad, ae, af, ag, ah, ai, h, q int32
	var aj int64
	_ = P
	e = 0
	L = m.G0
	c = L - 192
	m.G0 = c
	r = l0 + 38
	s = -1
	t = e
	u = e
	v = e
	i = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 1 {
		goto e
	}
	k = t
	z = u
	f = v
	g = i
f:
	if z == 0 {
		goto g
	}
	A = 1
h:
	*(*int32)(unsafe.Add(a, _consts[12])) = g
	B = A
	l = k
	C = f
	D = g
i:
	E = 0
	if base.B2i32(l1 != 16)|base.B2i32(B == E) == E {
		q = -1
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == Y {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F&64 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	G = Z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto a
	}
	if F&128 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = l
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
a:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ai)
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	q = h
b:
	m.G0 = c + 192
	m.StepsLeft = b
	return q
c:
	ab = int32(m.ExcTag)
	aj = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ab == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	m.StepsLeft = b
	return 0
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if N != 1 {
		q = 0
		goto b
	}
	w = l0 + 4
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O == 0 {
		goto m
	}
	P = 11295584
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	j = c + 16
	*(*int32)(unsafe.Add(a, _consts[12])) = j
	x = c + 12
	y = 0
	if 0|base.B2i32(x == y) == y {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	B = 1
	l = r
	C = w
	D = i
	goto i
o:
	k = r
	z = 0
	f = w
	g = Q
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	goto o
g:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = k
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	W = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, S, T, U, V, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	A = base.B2i32(W == -1)
	goto h
j:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	H = int32(aj)
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	J = c + 12
	o = 0
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if base.B2i32(K == o)|base.B2i32(J == o) == o {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if p != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn6208(m, n, I)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if ac == J {
		goto s
	}
	p = 0
t:
	goto q
s:
	p = K
	goto t
r:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+188))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+184))
	af = *(*int32)(unsafe.Add(a, uint32(c)+180))
	s = p
	t = ad
	u = I
	v = ae
	i = af
	goto d
}
func Fn338(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, k, S, l, i, B, p, C, D, q, d, T, E, U, V int32
	var e, r, F, G, W, X, Y, Z, H, aa, f, ab, g, ac, ad, I int32
	var ae, c, h, af, J, K, L, ag, ah, s, t, ai, N, u, O, n int32
	var o, aj, P, ak, al, Q, v, R, w, x, y, am, an, ao, j, ap int32
	_ = ag
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z == 0 {
		goto b
	}
	A = 2
	k = z << (uint(A) % 32)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S == A {
		goto j
	}
	m.StepsLeft = b - 1
	U = Fn4825(m, k)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	e = U
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = e
	if k != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if F == 0 {
		goto f
	}
	G = F << 2
	if G != 0 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if X == Z {
		goto b
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = H
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == H+aa*24 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ab == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ac != l0 {
		goto c
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if ad&528 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if ae&2 == 0 {
		j = I
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+20))
	J = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if J == 0 {
		j = h
		goto a
	}
	K = J + 88
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L == 0 {
		goto q
	}
	s = L
r:
	t = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = *(*int32)(unsafe.Add(a, uint32(t+(ai|s)<<2)))
	if N == -1 {
		goto g
	}
	u = N + t
	O = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if O == c {
		w = u
		goto h
	}
	n = u
	o = O
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aj != s) != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P != ak {
		goto i
	}
	m.StepsLeft = b - 1
	al = Fn6380(m, o+16, c+16, P)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		w = n
		goto h
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Q == -1 {
		goto g
	}
	v = Q + t
	R = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if R != c {
		n = v
		o = R
		goto s
	}
	w = v
h:
	x = w
t:
	if x == 0 {
		j = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	am = *(*int32)(unsafe.Add(a, uint32(y)+32))
	an = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if am != an {
		j = h
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	if ao&2 == 0 {
		h = y
		goto p
	}
	j = h
a:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ap-32)>>2)&1073741820))) = g
c:
	f = f + 24
	goto o
b:
	m.StepsLeft = b
	return
j:
	l = (k + 7) & -8
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(l) <= uint32(B-p) {
		goto u
	}
	C = l + 16
	D = B - i
	if uint32(D) < uint32(C) {
		goto v
	}
	q = D
w:
	m.StepsLeft = b - 1
	d = Fn4873(m, q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, _consts[13])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + q
	E = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = E + l
	e = E
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = p + l
	e = p
	goto e
v:
	q = C
	goto w
d:
	m.StepsLeft = b
	return
k:
	base.MemoryFill(m, e, int32(0), k)
	goto l
m:
	W = *(*int32)(unsafe.Add(a, uint32(r)+184))
	base.MemoryCopy(m, e, W, G)
	goto n
q:
	m.StepsLeft = b - 1
	ag = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = ah
	goto r
g:
	x = 0
	goto t
}
func Fn363(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, A, e, r, B, s, h, c, d, g, C, D, f, i, E, F int32
	var G, H, I, t, J, j, u, v, w, K, k, l, n, L, x, y int32
	var N, O, P, Q, R, o, S, z, p, T, U, V, W int32
	_ = H
	q = 0
	A = m.G0
	e = A - 16
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r != 0 {
		goto d
	}
	s = q
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	c = 0
	d = h
	g = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(c) {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	j = J + c<<2
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u == 0 {
		goto h
	}
	if l1 != u {
		k = c
		l = d
		n = g
		goto b
	}
	if uint32(s) <= uint32(c) {
		goto i
	}
	k = c
	l = d
	n = 1
b:
	c = k + 1
	d = l
	g = n
	goto f
d:
	B = *(*int32)(unsafe.Add(a, uint32(r)+272))
	s = B
	goto e
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8531446, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return
j:
	if uint32(d) < uint32(h) {
		goto k
	}
	x = h<<2 + 4
	y = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if N == 1 {
		goto l
	}
	m.StepsLeft = b - 1
	Q = Fn4874(m, y, x)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = Q
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = o
	S = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	z = o
	p = S
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = p + 1
	*(*int32)(unsafe.Add(a, uint32(z+p<<2))) = l1
	m.StepsLeft = b - 1
	Fn364(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
g:
	if g == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	f = D
	i = C * 24
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if E != 0 {
		goto p
	}
q:
	t = 24
	f = f + t
	i = i - t
	goto o
p:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(f+20)))
	m.StepsLeft = b - 1
	H = Fn353(m, l0, F, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto q
	}
a:
	m.StepsLeft = b
	return
h:
	v = d - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = v
	w = (v - c) << 2
	if w != 0 {
		goto r
	}
s:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	k = c - 1
	l = K
	n = g
	goto b
r:
	base.MemoryCopy(m, j, j+4, w)
	goto s
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	z = L
	p = d
	goto n
l:
	m.StepsLeft = b - 1
	O = Fn4879(m, y, x)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = O
	goto m
}
func Fn393(m *base.Module, l0 int32) {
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
	Fn6405(m, j)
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
	Fn6405(m, h)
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
	Fn6405(m, i)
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
	Fn4463(m, e)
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
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn6405(m, c)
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
	Fn4546(m, x)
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
	Fn4827(m, f)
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
	Fn4827(m, g)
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
	Fn4463(m, d)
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
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn4827(m, c)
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
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
k:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, D, E, F, p, G, H, q, I, e, l, J, K, d, r int32
	var s, h, f, t, L, u, N, O, g, P, n, v, Q, R, o, w int32
	var S, T, i, U, j, x, k, V, y, z, A, W, X, Y, Z, aa int32
	var ab, ac, ad, B int32
	_ = ac
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if F&2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if p == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(G+p)))
	q = H
g:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	e = E
	l = D * 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if J == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e+20)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r&2 != 0 {
		goto i
	}
	g = r
j:
	if g&4 != 0 {
		goto k
	}
	if g&512 != 0 {
		goto a
	}
l:
	n = 0
	v = g & 16
	if base.B2i32(l2 == n)|base.B2i32(v == n) == n {
		goto m
	}
	if l2|v != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	i = I + (T-32)&-16
n:
	if i == 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	j = i
	x = U
o:
	if x == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if y&65280 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if z&15 != 8 {
		goto q
	}
	A = 0
r:
	if A == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4551(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Y == 11 {
		goto t
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	ac = Fn4439(m, ab, K, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
a:
	B = 24
	e = e + B
	l = l - B
	goto h
d:
	q = l1 + 32
	goto g
u:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	goto u
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = s
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto w
	}
	if l0 != h {
		goto x
	}
	u = 1
y:
	if u == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = O
	goto j
x:
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	h = N
	goto v
w:
	f = l0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 0
	if base.B2i32(f == t)|base.B2i32(s == f) != 0 {
		u = base.B2i32(f != t)
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f = L
	goto z
k:
	if g&512 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if P == l0 {
		goto l
	}
	goto a
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Q + R<<4
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if w != 12 {
		j = o
		x = w
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	i = S
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
q:
	A = z & 128
	goto r
s:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	goto b
c:
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	Z = Fn3103(m, c, l1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if Z != 0 {
		goto e
	}
	goto f
	goto f
}
func Fn456(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, e, C, h, D, E, F, k, G, l, H, I, f, d, J int32
	var n, K, o, L, i, N, O, p, P, q, r, s, t, u, v, Q int32
	var R, S, T, U, V, W, X, g, w, x, y, z, j, A, Y int32
	B = m.G0
	c = B - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C == 6 {
		f = l1
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	if h&65280 != 0 {
		goto h
	}
	k = h
i:
	if k&255 == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	l = Fn691(m, c, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l != 0 {
		f = c
		d = l
		goto b
	}
	m.StepsLeft = b - 1
	Fn666(m, 1, 4, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	A = c
k:
	m.StepsLeft = b - 1
	Fn4547(m, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch J - 2 {
	case 0:
		goto m
	case 1:
		i = 1
		goto c
	default:
	}
	m.StepsLeft = b - 1
	n = Fn683(m, l2, 2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n != 2 {
		goto n
	}
	o = 2
	m.StepsLeft = b - 1
	Fn666(m, o, o, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	if f != c {
		goto l
	}
	A = f
	goto k
h:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	k = F
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	f = c
	d = G
	goto b
a:
	m.StepsLeft = b
	return
c:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&32 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(O) <= uint32(int32(uint32(p-1)>>2)) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(P+p)))
	if q == 0 {
		goto d
	}
	r = 3
	s = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if s&r != 0 {
		goto o
	}
	t = r
p:
	if s&8 != 0 {
		goto q
	}
	u = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	goto e
m:
	i = 0
	goto c
n:
	i = base.B2i32(n != 0)
	goto c
d:
	if i == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	W = Fn3112(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = W
f:
	w = 2
	if g == 0 {
		j = w
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if x&8 == 0 {
		j = w
		goto g
	}
	y = 3
	if x&y != 0 {
		goto t
	}
	z = y
u:
	j = z
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	goto e
o:
	t = 2
	goto p
q:
	u = t
	goto r
s:
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if Q == 92 {
		goto v
	}
	m.StepsLeft = b - 1
	U = Fn4403(m, v, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = U
	goto f
v:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	S = Fn4401(m, v, d+17, R-1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = S
	goto f
t:
	z = 2
	goto u
}
func Fn504(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, b, f, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, d, C, D, g, E, F, G, H, I, J, K, h int32
	var L, i, j, N, O, P, Q int32
	e = 0
	k = m.G0
	b = k - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(f)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 59
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	m.StepsLeft = c - 1
	o = Fn698(m, l, 8578519, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	t = Fn500(m, l0, q, r, s)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int32)(unsafe.Add(a, _consts[16]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, _consts[17]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+116))
	m.StepsLeft = c - 1
	Fn768(m, w, x, z, b+40)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	if B != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d != 0 {
		goto c
	}
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	if J == 0 {
		goto e
	}
	h = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == h {
		goto b
	}
	i = h
f:
	j = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, _consts[17]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = c - 1
	Fn501(m, 0, N, j, P, b+40)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if C&64 != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
	g = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = c - 1
	Fn501(m, 0, E, 3, G, b+40)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[18]))
	if I != 0 {
		goto b
	}
	goto d
g:
	g = 6
	goto h
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = K
	goto f
}
func Fn621(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j, k int32
	switch l0 - 21 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 185, 186, 188, 189, 190, 191, 192, 193, 194, 195, 196, 197, 199, 200, 201, 202, 203, 204, 205, 206, 209, 216, 218, 220, 222, 223, 224, 225, 226, 227, 228, 229, 230, 231, 232, 233, 234, 235, 236, 237, 238, 239, 240, 241, 242, 243, 244, 245, 246, 248, 249, 250, 251, 252, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270, 271, 272, 273, 274, 275, 276, 277, 278, 279, 280, 281, 282, 286, 288, 289, 290, 291, 292, 294, 296, 297, 298, 299, 300, 301, 302, 303, 304, 305, 306, 308, 309, 310, 311, 317, 318, 319, 320, 322, 323, 324, 325, 326, 327, 328, 329, 330, 331, 332, 333, 334, 335, 336, 337, 338, 339, 340, 341, 342, 343, 344, 345, 346, 347, 348, 349, 350:
		goto c
	default:
	case 314:
		goto d
	case 351:
		goto e
	}
a:
	m.StepsLeft = a
	return
c:
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn592(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn592(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
d:
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if e&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	d = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn626(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, j, s, t, u, k, l, e, h, v, n, w, o, d, i int32
	var x, y, z, A, B, C, D, E, f, F, G, H, I, J, p, K int32
	var q, L, N, O, P, Q, R, S, T, U, V, W, X, Y, g int32
	_, _, _, _, _ = t, z, D, Q, T
	r = m.G0
	c = r - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	s = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 8557999, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = l0 + 8
	l = l0 + 12
	e = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	h = Fn642(m, c+32, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = h - 392
	switch n {
	case 0, 1:
		goto f
	case 2, 3, 4:
		goto g
	case 5:
		goto h
	default:
	}
	if uint32(h-346) < 9 {
		d = k
		goto b
	}
	switch h - 267 {
	case 0:
		goto i
	case 1, 2:
		goto j
	default:
	}
	if h == 0 {
		goto k
	}
	if h == 34 {
		d = l
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if w != 0 {
		goto l
	}
	o = 16
m:
	d = l0 + o
b:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != e {
		goto n
	}
	f = e
o:
	F = *(*int32)(unsafe.Add(a, _consts[20]))
	G = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	Fn625(m, F, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if uint32(n) < 6 {
		g = f
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if I != 6 {
		g = f
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if J == 0 {
		g = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	q = K - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		g = f
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4827(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = f
c:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	e = g
	goto e
a:
	m.StepsLeft = b
	return
h:
	W = *(*int32)(unsafe.Add(a, _consts[20]))
	X = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	Fn625(m, W, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = e
	goto c
k:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != e {
		goto p
	}
d:
	S = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, 8543236, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn496(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	d = l0 + 4
	goto b
i:
	d = l0
	goto b
j:
	d = l
	goto b
g:
	d = k
	goto b
l:
	o = 8
	goto m
n:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != e {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, 8557974, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
s:
	f = i
	goto o
q:
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, 8542894, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == B {
		goto s
	}
	goto r
p:
	P = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, 8542894, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn734(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var a5, a6, c, a7, d, e, S, T, U, f, V, W, g, h, X, Y int32
	var Z, i, aa, ab, a8, j, k, ac, ad, ae, l, af, ag, n, o, ah int32
	var ai, aj, p, ak, al, q, r, am, an, ao, s, ap, aq, t, u, ar int32
	var as, at, v, au, av, w, x, aw, ax, ay, y, az, aA, z, A, aB int32
	var aC, aD, B, aE, aF, C, D, aG, aH, aI, E, aJ, aK, F, G, aL int32
	var aM, aN, H, aO, aP, I, J, aQ, aR, aS, K, aT, aU, L, N, aV int32
	var aW, aX, O, aY, aZ, P, Q, a0, a1, a2, R, a3, a4, a9 int32
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if a5 != 95 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+17)))
	if a6 != 95 {
		goto a
	}
	c = l2 + 16
	a7 = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	switch a7 - 5 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	}
a:
	m.StepsLeft = a
	return
b:
	a9 = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = a9 | 1073741824
	m.StepsLeft = a
	return
i:
	P = c
	Q = 8475985
	a0 = 13
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if a1 == a2 {
		goto k
	}
	a4 = a1 - a2
l:
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+236)) = l1
	goto a
m:
	I = c
	J = 8447050
	aQ = 11
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if aR == aS {
		goto o
	}
	aU = aR - aS
p:
	if aU == 0 {
		goto q
	}
	L = c
	N = 8476013
	aV = 11
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if aW == aX {
		goto s
	}
	aZ = aW - aX
t:
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+232)) = l1
	m.StepsLeft = a
	return
u:
	F = c
	G = 8470657
	aL = 10
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if aM == aN {
		goto w
	}
	aP = aM - aN
x:
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+224)) = l1
	m.StepsLeft = a
	return
h:
	C = c
	D = 8517853
	aG = 12
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aH == aI {
		goto z
	}
	aK = aH - aI
A:
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+220)) = l1
	m.StepsLeft = a
	return
B:
	w = c
	x = 8408146
	aw = 7
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if ax == ay {
		goto D
	}
	aA = ax - ay
E:
	if aA == 0 {
		goto F
	}
	z = c
	A = 8408025
	aB = 7
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if aC == aD {
		goto H
	}
	aF = aC - aD
I:
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+212)) = l1
	goto b
d:
	t = c
	u = 8463508
	ar = 6
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if as == at {
		goto K
	}
	av = as - at
L:
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+216)) = l1
	m.StepsLeft = a
	return
c:
	n = c
	o = 8409131
	ah = 5
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ai == aj {
		goto N
	}
	al = ai - aj
O:
	if al == 0 {
		goto P
	}
	q = c
	r = 8408511
	am = 5
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if an == ao {
		goto R
	}
	aq = an - ao
S:
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+204)) = l1
	goto b
f:
	j = c
	k = 8409336
	ac = 10
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ad == ae {
		goto U
	}
	ag = ad - ae
V:
	if ag != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+192)) = l1
	m.StepsLeft = a
	return
g:
	g = c
	h = 8409324
	X = 11
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if Y == Z {
		goto X
	}
	ab = Y - Z
Y:
	if ab != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+188)) = l1
	a8 = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = a8 | 2097152
	m.StepsLeft = a
	return
e:
	d = c
	e = 8484978
	S = 7
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if T == U {
		goto aa
	}
	W = T - U
ab:
	if W != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+196)) = l1
	m.StepsLeft = a
	return
aa:
	f = 1
	V = S - f
	if V != 0 {
		d = d + f
		e = e + f
		S = V
		goto Z
	}
	W = 0
	goto ab
X:
	i = 1
	aa = X - i
	if aa != 0 {
		g = g + i
		h = h + i
		X = aa
		goto W
	}
	ab = 0
	goto Y
U:
	l = 1
	af = ac - l
	if af != 0 {
		j = j + l
		k = k + l
		ac = af
		goto T
	}
	ag = 0
	goto V
N:
	p = 1
	ak = ah - p
	if ak != 0 {
		n = n + p
		o = o + p
		ah = ak
		goto M
	}
	al = 0
	goto O
P:
	*(*int32)(unsafe.Add(b, uint32(l0)+200)) = l1
	goto b
R:
	s = 1
	ap = am - s
	if ap != 0 {
		q = q + s
		r = r + s
		am = ap
		goto Q
	}
	aq = 0
	goto S
K:
	v = 1
	au = ar - v
	if au != 0 {
		t = t + v
		u = u + v
		ar = au
		goto J
	}
	av = 0
	goto L
D:
	y = 1
	az = aw - y
	if az != 0 {
		w = w + y
		x = x + y
		aw = az
		goto C
	}
	aA = 0
	goto E
F:
	*(*int32)(unsafe.Add(b, uint32(l0)+208)) = l1
	goto b
H:
	B = 1
	aE = aB - B
	if aE != 0 {
		z = z + B
		A = A + B
		aB = aE
		goto G
	}
	aF = 0
	goto I
z:
	E = 1
	aJ = aG - E
	if aJ != 0 {
		C = C + E
		D = D + E
		aG = aJ
		goto y
	}
	aK = 0
	goto A
w:
	H = 1
	aO = aL - H
	if aO != 0 {
		F = F + H
		G = G + H
		aL = aO
		goto v
	}
	aP = 0
	goto x
o:
	K = 1
	aT = aQ - K
	if aT != 0 {
		I = I + K
		J = J + K
		aQ = aT
		goto n
	}
	aU = 0
	goto p
q:
	*(*int32)(unsafe.Add(b, uint32(l0)+228)) = l1
	goto b
s:
	O = 1
	aY = aV - O
	if aY != 0 {
		L = L + O
		N = N + O
		aV = aY
		goto r
	}
	aZ = 0
	goto t
k:
	R = 1
	a3 = a0 - R
	if a3 != 0 {
		P = P + R
		Q = Q + R
		a0 = a3
		goto j
	}
	a4 = 0
	goto l
}
func Fn750(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, F, G, H, I, J, K, p, L, d, N, i, O, P, Q, t int32
	var R, u, S, v, w, j, T, U, e, V, W, f, h, q, X, Y int32
	var Z, x, aa, y, ab, z, A, k, ac, ad, g, ae, af, l, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, B, C int32
	var aw, n, ax, D, ay, az, aA, aB, r, aC, E, aD, aE, aF, aG, aH int32
	var aI, s, o, aJ int32
	c = l0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch F - 6 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	case 4:
		goto o
	}
	m.StepsLeft = b - 1
	aH = Fn4570(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	s = aH
h:
	m.StepsLeft = b
	return s
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
	m.StepsLeft = b
	return o
o:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	c = aG + 8
	goto k
n:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aw = *(*int32)(unsafe.Add(a, _consts[22]))
	if C == aw {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.StepsLeft = b - 1
	aE = Fn4399(m, E+16, aD, 8490561, 10)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b
	return aE
m:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if N != 2 {
		goto b
	}
	i = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if O&4 != 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = u + (S|i)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == -1 {
		goto c
	}
	j = w + u
	T = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if i == T {
		goto s
	}
t:
	v = j + 12
	goto r
l:
	if l1 != 0 {
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if L&64 != 0 {
		s = p
		goto h
	}
	o = p
	goto i
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	J = Fn4653(m, H, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		m.StepsLeft = b
		return J
	}
a:
	m.StepsLeft = b
	return 0
v:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch aj - 6 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	}
	au = *(*int32)(unsafe.Add(a, _consts[17]))
	av = *(*int32)(unsafe.Add(a, uint32(au)+208))
	m.StepsLeft = b
	return av
b:
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+208))
	m.StepsLeft = b
	return ai
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	q = 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if X&4 != 0 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	z = y + (ab|q)<<2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == -1 {
		goto e
	}
	k = A + y
	ac = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if q == ac {
		goto A
	}
B:
	z = k + 12
	goto z
C:
	if e == 0 {
		f = i
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if V != 10 {
		goto D
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	f = W + 8
	goto d
f:
	goto C
c:
	e = 0
	goto f
q:
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(P) <= uint32(i) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = Q + 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if R != 0 {
		e = t
		goto f
	}
	goto c
s:
	U = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if U == 0 {
		e = j
		goto f
	}
	goto t
D:
	f = e
	goto d
E:
	if g == 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ae == 10 {
		goto F
	}
	l = g
G:
	if f == 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ag == 6 {
		goto v
	}
	goto b
g:
	goto E
e:
	g = 0
	goto g
y:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(Y) <= uint32(q) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	x = Z + 16
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aa != 0 {
		g = x
		goto g
	}
	goto e
A:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ad == 0 {
		g = k
		goto g
	}
	goto B
F:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	l = af + 8
	goto G
x:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	as = Fn4653(m, aq, ar)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b
	return as
w:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	am = Fn4653(m, ak, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b
	return am
p:
	n = B + 48
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	if ax&128 == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if D == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D)+4))
	az = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	aA = Fn4653(m, ay, az)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b
	return aA
j:
	r = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aC&64 != 0 {
		s = r
		goto h
	}
	o = r
	goto i
}
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, d, F, ad, ae, G, af, H, I, ag, ah, J, ai, K, L, aj int32
	var ak, al, N, c, e, am, k, an, O, ao, p, ap, q, y, r, aq int32
	var s, z, t, ar, P, u, A, v, as, Q, f, g, l, R, at, w int32
	var B, au, S, T, U, V, C, W, D, h, i, x, X, av, Y, Z int32
	var E, j, n, aw, aa, ax, o, ab int32
	ac = m.G0
	d = ac - 288
	m.G0 = d
	if l3 != 0 {
		goto g
	}
h:
	if l2 == 0 {
		goto d
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch ae - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
d:
	m.G0 = d + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	F = Fn4873(m, l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	if l1 != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l1
	goto h
a:
	m.StepsLeft = b
	return
l:
	base.MemoryCopy(m, F, l0, l1)
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	goto d
k:
	if uint32(l1) <= 2 {
		goto n
	}
	N = l1 - 2
	if uint32(N) <= uint32(l1) {
		goto o
	}
	c = 0
p:
	e = l0 + 2
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if am == 0 {
		goto q
	}
	p = 0
	if base.B2i32(e&3 == p)|base.B2i32(c == p) == p {
		goto r
	}
	f = e
	g = c
	l = base.B2i32(c != p)
e:
	if l == 0 {
		goto f
	}
	R = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(R == at)|base.B2i32(uint32(g) < 4) == R {
		goto s
	}
	W = f
	D = g
t:
	if D == 0 {
		goto f
	}
	h = W
	i = D
c:
	x = h
	X = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 0 == av {
		goto v
	}
	Y = 1
	Z = X - Y
	if Z != 0 {
		x = x + Y
		X = Z
		goto u
	}
f:
	E = 0
w:
	if E != 0 {
		goto x
	}
	j = c
y:
	m.StepsLeft = b - 1
	n = Fn4873(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	aa = n + 16
	if j != 0 {
		goto z
	}
A:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(j+aa))) = uint8(ax)
	o = n
	goto b
j:
	m.StepsLeft = b - 1
	J = Fn6275(m, 2, l0+8, d+32, 256)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	L = 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = (K<<(uint(L)%32) | int32(uint32(K)>>(uint(L)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	m.StepsLeft = b - 1
	aj = Fn4348(m, 0, 8516204, d+16)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	o = aj
	goto b
i:
	m.StepsLeft = b - 1
	G = Fn6275(m, 1, l0+4, d+32, 256)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if G == 0 {
		goto d
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	I = 8
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = (H<<(uint(I)%32) | int32(uint32(H)>>(uint(I)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	m.StepsLeft = b - 1
	ag = Fn4348(m, 0, 8516198, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = ag
	goto b
n:
	al = *(*int32)(unsafe.Add(a, _consts[23]))
	o = al
	goto b
o:
	c = N
	goto p
q:
	m.StepsLeft = b - 1
	k = Fn4873(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	O = k + 16
	if c != 0 {
		goto B
	}
C:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(O+c))) = uint8(ao)
	o = k
	goto b
B:
	base.MemoryCopy(m, O, e, c)
	goto C
r:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ap == 0 {
		goto D
	}
	q = c - 1
	y = 0
	ab = 3
	r = l0 + ab
	if base.B2i32(r&ab == y)|base.B2i32(q == y) != 0 {
		f = r
		g = q
		l = base.B2i32(q != y)
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aq == 0 {
		h = r
		i = q
		goto c
	}
	s = c - 2
	z = 0
	t = l0 + 4
	if base.B2i32(t&3 == z)|base.B2i32(s == z) != 0 {
		f = t
		g = s
		l = base.B2i32(s != z)
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ar == 0 {
		h = t
		i = s
		goto c
	}
	P = 3
	u = c - P
	A = 0
	v = l0 + 5
	if base.B2i32(v&P == A)|base.B2i32(u == A) != 0 {
		f = v
		g = u
		l = base.B2i32(u != A)
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if as == 0 {
		h = v
		i = u
		goto c
	}
	Q = c - 4
	f = l0 + 6
	g = Q
	l = base.B2i32(Q != 0)
	goto e
D:
	h = e
	i = c
	goto c
s:
	w = f
	B = g
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	S = au ^ 0
	T = -2139062144
	if (16843008-S|S)&T != T {
		h = w
		i = B
		goto c
	}
	U = 4
	V = w + U
	C = B - U
	if 3 < uint32(C) {
		w = V
		B = C
		goto E
	}
	W = V
	D = C
	goto t
v:
	E = x
	goto w
x:
	j = E - e
	goto y
z:
	base.MemoryCopy(m, aa, e, j)
	goto A
}
func Fn839(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, e, aa, p, c, E, F, G, ab, d, q, x, g, ac, r, ad int32
	var s, ae, t, af, y, h, H, I, J, K, z, L, N, O, A, P int32
	var Q, ag, k, f, l, ah, R, ai, aj, ak, al, u, v, am, S, B int32
	var an, T, n, ao, C, D, U, V, i, w, ap, aq, W, j, ar, as int32
	var at, au, o, av, aw, ax, ay, X, az, Y int32
	_ = as
	Z = m.G0
	e = Z - 32
	m.G0 = e
	aa = *(*int32)(unsafe.Add(a, _consts[24]))
	p = aa
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = 61
	m.StepsLeft = b - 1
	G = Fn6385(m, c, F)
	a = m.M
	b = m.StepsLeft
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ab == F {
		goto j
	}
	d = 0
k:
	if base.B2i32(d == 0)|base.B2i32(c == d) != 0 {
		goto a
	}
	q = c
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) < uint32(d) {
		goto m
	}
	g = d + 1
	if g&3 == 0 {
		h = g
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ac == 0 {
		goto n
	}
	r = d + 2
	if r&3 == 0 {
		h = r
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ad == 0 {
		k = r
		goto e
	}
	Y = 3
	s = d + Y
	if s&Y == 0 {
		h = s
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ae == 0 {
		k = s
		goto e
	}
	t = d + 4
	if t&3 == 0 {
		h = t
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if af == 0 {
		k = t
		goto e
	}
	y = d + 5
	if y&3 != 0 {
		k = y
		goto e
	}
	h = y
d:
	H = h - 5
	I = h - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	K = H + J
	z = I + J
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = z
		goto o
	}
	O = K
	A = z
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	Q = O + P
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ag != 0 {
		O = Q
		A = A + P
		goto p
	}
	k = Q
e:
	f = k - g
q:
	if 2 <= uint32(f) {
		goto r
	}
	if f == 0 {
		goto s
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	al = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[25])))
	u = al
h:
	v = d - c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	am = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if am&64 != 0 {
		goto t
	}
	S = 262
u:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	B = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 57 < B {
		goto f
	}
	if B <= 47 {
		goto v
	}
w:
	T = e + 12
	n = 0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = base.B2i32(ao == 45)
	D = int32(*(*int8)(unsafe.Add(a, uint32(c+C))))
	if base.B2i32(D == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		j = n
		goto b
	}
	U = v - C
	V = 10
	if base.B2i32(V < U)|base.B2i32(U == V)&base.B2i32(51 <= D) != 0 {
		j = n
		goto b
	}
	i = D - 48
	w = C + 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = i
	if v == w {
		goto y
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+w))))
	W = (aq - 48) & 255
	if 9 < uint32(W) {
		j = n
		goto b
	}
	i = i*10 + W
	w = w + 1
	goto x
z:
	m.G0 = e + 32
	m.StepsLeft = b
	return
g:
	goto z
a:
	p = p + 4
	goto i
j:
	d = G
	goto k
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(x == 32)|base.B2i32(x == 46)|base.B2i32(x == 91) != 0 {
		goto a
	}
	q = q + 1
	goto l
n:
	f = 0
	goto q
r:
	m.StepsLeft = b - 1
	l = Fn4876(m, f, 1, 24)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	R = l + 16
	if f != 0 {
		goto A
	}
B:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(R+f))) = uint8(ai)
	u = l
	goto h
c:
	m.StepsLeft = b
	return
A:
	base.MemoryCopy(m, R, g, f)
	goto B
s:
	aj = *(*int32)(unsafe.Add(a, _consts[23]))
	u = aj
	goto h
t:
	S = 6
	goto u
f:
	au = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	o = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, c, v, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4438(m, E, o, e+16)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ax&64 != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	X = ay - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	goto a
v:
	if B != 45 {
		goto f
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((an-58)&255) < 246 {
		goto f
	}
	goto w
C:
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	as = Fn4453(m, E, ar, e+16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	goto a
b:
	goto C
y:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ap == 45 {
		goto D
	}
	if i < 0 {
		j = n
		goto b
	}
E:
	j = 1
	goto b
D:
	if i-1 < 0 {
		j = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0 - i
	goto E
}
func Fn892(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, w, e, f, h, b, l, i, x, j, n, y, o, z, A int32
	var p, q, r, s, B, t, u, C, D, E, F, v, g, G int32
	k = base.I32_div_u_s(l1+2, int32(3))
	m.StepsLeft = c - 1
	d = Fn4876(m, k, 4, 24)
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
			x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(i)%32)))+uint32(_consts[27]))))
			*(*uint8)(unsafe.Add(a, uint32(b+16))) = uint8(x)
			j = 4
			n = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l<<(uint(j)%32)&48|int32(uint32(n)>>(uint(j)%32)))+uint32(_consts[27]))))
			*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(y)
			o = int32(*(*uint8)(unsafe.Add(a, uint32(e+i))))
			z = int32(*(*uint8)(unsafe.Add(a, uint32(o&63)+uint32(_consts[27]))))
			*(*uint8)(unsafe.Add(a, uint32(b+19))) = uint8(z)
			A = int32(*(*uint8)(unsafe.Add(a, uint32(n<<(uint(i)%32)&60|int32(uint32(o)>>6))+uint32(_consts[27]))))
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
		B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(s)%32)))+uint32(_consts[27]))))
		*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(B)
		t = r << 4 & 48
		if f == s {
			u = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
			C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>4)|t)+uint32(_consts[27]))))
			*(*uint8)(unsafe.Add(a, uint32(b+17))) = uint8(C)
			D = int32(*(*uint8)(unsafe.Add(a, uint32(u<<2&60)+uint32(_consts[27]))))
			*(*uint8)(unsafe.Add(a, uint32(b+18))) = uint8(D)
			E = 61
			*(*uint8)(unsafe.Add(a, uint32(b+19))) = uint8(E)
			g = b + 20
		} else {
			F = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[27]))))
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
func Fn893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, e, G, f, n, o, c, p, h, q, r, g, i, j, s, t int32
	var d, u, v, H, w, x, I, y, J, K, z, L, A, N, O, B int32
	var P, Q, k, C, D, E, R, S, F int32
	l = 0
	m.StepsLeft = a - 1
	e = Fn4873(m, l1&-8+24)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	f = e + 16
	n = l0
	o = l1
	c = l
	p = l
	h = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = n
	r = o
	g = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = q
	j = 1 - r
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 1 {
		goto j
	}
	if h&3 == 1 {
		goto k
	}
	D = 0
l:
	if D != 0 {
		goto a
	}
	E = 0
	if base.B2i32(l2 == E)|base.B2i32(g == E) != 0 {
		goto c
	}
	if 2 < uint32(g) {
		goto a
	}
	if (g+h)&3 == 0 {
		goto c
	}
a:
	m.StepsLeft = a - 1
	Fn4827(m, e)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		m.StepsLeft = a
		return 0
	}
f:
	m.StepsLeft = a
	return 0
d:
	F = 1
	i = i + F
	j = j + F
	goto i
c:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	S = 0
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(S)
	m.StepsLeft = a
	return e
j:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if s == 61 {
		goto m
	}
	d = int32(*(*int16)(unsafe.Add(b, uint32(s<<1)+uint32(_consts[28]))))
	if l2 == 0 {
		goto n
	}
	if d == -1 {
		goto d
	}
	if d == -2 {
		goto a
	}
	u = 0
	if g == u {
		v = u
		goto e
	}
	goto a
m:
	t = 1
	q = i + t
	r = 0 - j
	g = g + t
	goto h
e:
	switch h&3 - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	H = d << 2
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(H)
	k = c
b:
	C = 1
	n = i + C
	o = 0 - j
	c = k
	p = v
	h = h + C
	goto g
r:
	v = g
	goto e
n:
	if 0 <= d {
		goto r
	}
	goto d
q:
	B = c + f
	P = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	Q = P | d
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(Q)
	k = c + 1
	goto b
p:
	z = c + 1
	L = d << 6
	*(*uint8)(unsafe.Add(b, uint32(f+z))) = uint8(L)
	A = c + f
	N = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	O = N | int32(uint32(d)>>2)
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(O)
	k = z
	goto b
o:
	w = c + 1
	x = 4
	I = d << (uint(x) % 32)
	*(*uint8)(unsafe.Add(b, uint32(f+w))) = uint8(I)
	y = c + f
	J = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	K = J | int32(uint32(d)>>(uint(x)%32))
	*(*uint8)(unsafe.Add(b, uint32(y))) = uint8(K)
	k = w
	goto b
k:
	D = l2
	goto l
}
func Fn1014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, f, g, y, l, n, e, o, z, A, B, p, C, D, E int32
	var F, G, q, h, H, r, s, I, t, J, K, u, i, L, N, j int32
	var v, O, P, Q, w, R, S, T, U, V, W, d, x, X, Y int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = k
	g = k - c
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if uint32((y-48)&255) <= 10 {
		goto e
	}
	e = 0
	switch g - 1 {
	case 0, 1:
		goto f
	case 2, 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
		d = e
	case 7:
		goto j
	}
b:
	m.StepsLeft = a
	return d
e:
	l = 1
	n = f + l
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	f = n
	g = g + l
	goto d
c:
	m.StepsLeft = a - 1
	X = Fn6377(m, c+3, 0, 10)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a
	return X*60 + x*3600
j:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if P != 58 {
		d = e
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+5)))
	if Q != 58 {
		d = e
		goto b
	}
	w = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = w
	m.StepsLeft = a - 1
	R = Fn6377(m, c, w, 10)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn6377(m, c+3, 0, 10)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn6377(m, c+6, 0, 10)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = T*60 + R*3600 + V
	goto b
i:
	u = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	m.StepsLeft = a - 1
	i = Fn6377(m, c, u, 10)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = base.I32_div_s(i, int32(10000))
	j = 100
	v = base.I32_div_s(i, j)
	O = base.I32_rem_s(v, j)
	m.StepsLeft = a
	return N*3600 + (i - v*j) + O*60
h:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if I != 58 {
		d = e
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	m.StepsLeft = a - 1
	J = Fn6377(m, c, t, 10)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	x = J
	goto c
g:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if B == 58 {
		goto k
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	q = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a - 1
	h = Fn6377(m, c, q, 10)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 58 {
		x = h
		goto c
	}
	r = 100
	s = base.I32_div_s(h, r)
	m.StepsLeft = a
	return s*3600 + (h-s*r)*60
f:
	o = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	m.StepsLeft = a - 1
	z = Fn6377(m, c, o, 10)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = a
		return z * 3600
	}
a:
	m.StepsLeft = a
	return 0
k:
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	m.StepsLeft = a - 1
	C = Fn6377(m, c, p, 10)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn6377(m, c+2, 0, 10)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return E*60 + C*3600
}
func Fn1025(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, f, H, I, J, K, L, N int32
	var g, O, P, Q, R, h, S, T, U, V, W, X, Y, Z, aa int32
	var d, ab, e int64
	m.StepsLeft = b - 1
	c = Fn1030(m, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch j - 1 {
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
	default:
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	R = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(R)+196)) = h
	S = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(S)+172)) = h
	if l4 == 0 {
		goto l
	}
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Y)+152)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(aa)+160)) = l1
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(G)+196)) = f
	H = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(H)+168)) = f
	if l4 == 0 {
		goto n
	}
o:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	ab = *(*int64)(unsafe.Add(a, uint32(g)+88))
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = ab + (l1-base.I64_extend_i32_u(base.B2i32(0 < l1)))*7
	O = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+128)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(Q)+132)) = l2
	m.StepsLeft = b
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1037(m, l3, D+72, l1, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1037(m, l3, A+80, l1, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1037(m, l3, x+88, l1, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1037(m, l3, u+96, l1, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1037(m, l3, r+104, l1, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1037(m, l3, o+112, l1, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1037(m, l3, k+120, l1, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	I = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(I)+184)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = d
	K = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = d
	L = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(L)+40)) = d
	N = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(N)+48)) = d
	goto o
l:
	T = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(T)+184)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = e
	V = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = e
	W = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(W)+40)) = e
	X = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(X)+48)) = e
	goto m
}
func Fn1106(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, i, j, k, x, f, y, z, l, A, B, g, n, o, C int32
	var D, e, E, p, q, F, c, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, r, Y, Z, s, aa, ab, ac, ad int32
	var ae, af, ag int32
	var ah, ai, t, aj, ak, al, am, an, h, ao, ap, aq, u, ar, as, at int64
	var au, av, v int64
	w = m.G0
	d = w - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(i) {
		goto f
	}
	if i == 0 {
		goto b
	}
	f = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch y - 1 {
	case 0:
		goto b
	default:
	case 3:
		goto g
	}
	l = 1
	m.StepsLeft = b - 1
	A = Fn685(m, f, d+12, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	g = l
	n = f
	o = 9
h:
	m.StepsLeft = b - 1
	Fn661(m, o, g, 0, g, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	q = Fn1084(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn955(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = q
	aj = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	Fn937(m, c, aj)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn4409(m, 11)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	K = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8427670, 7, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8424649, 7, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8418050, 5, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8394777, 4, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(c)))
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	am = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	an = Fn941(m, ak, al, am, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn710(m, l1, 8394669, 4, base.I32_wrap_i64(an))
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8448970, 3, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8443506, 4, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(c)))
	ao = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if h&3 == 0 {
		goto i
	}
j:
	r = 9024208
k:
	as = int64(*(*int32)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(ao)<<2))))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8394661, 4, base.I32_wrap_i64(ap+as-1))
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	au = *(*int64)(unsafe.Add(a, uint32(c)+8))
	av = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	v = Fn940(m, at, au, av)
	a = m.M
	b = m.StepsLeft
	if v < 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)<<2)+uint32(_consts[29])))
	s = Z
m:
	m.StepsLeft = b - 1
	Fn715(m, l1, 8394782, 7, s)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[30])))
	m.StepsLeft = b - 1
	Fn715(m, l1, 8468137, 5, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn718(m, l1, 0, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn956(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	goto c
b:
	D = m.G0
	e = D - 16
	m.G0 = e
	m.StepsLeft = b - 1
	E = Fn6225(m, e)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto n
	}
	ai = *(*int64)(unsafe.Add(a, uint32(e)))
	t = ai
o:
	m.G0 = e + 16
	p = base.I32_wrap_i64(t)
	goto e
f:
	j = 1
	k = 0
	m.StepsLeft = b - 1
	Fn660(m, k, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		g = 0
		n = k
		o = j
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	p = z
	goto e
n:
	m.StepsLeft = b - 1
	ah = Fn6229(m, 0)
	a = m.M
	b = m.StepsLeft
	t = ah
	goto o
i:
	aq = base.I64_rem_s(h, int64(400))
	u = 0
	ar = base.I64_rem_s(h, int64(100))
	if base.B2i32(aq == u)|base.B2i32(ar != u) != 0 {
		r = 9024144
		goto k
	}
	goto j
l:
	s = 8447702
	goto m
}
func Fn1190(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn678(m, h, q)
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
	Fn661(m, s, u, 0, v, t)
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
	Fn971(m, j, F, c+44, c+40, c+36, c+32, c+28)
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
	Fn953(m, k, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn953(m, Q, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	U = Fn1038(m, S, T)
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
	Fn965(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4827(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn4827(m, ad)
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
	Fn660(m, p, p)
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
	J = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	K = Fn519(m, J, 0, 8568785, c)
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
	Fn960(m, e)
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
	W = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	X = Fn519(m, W, 0, 8568870, c+16)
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
func Fn1254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, c, i, h, d, v, K, L, N, O, P, Q, R, S, e, w int32
	var f, T, x, j, U, y, k, V, z, l, W, A, n, X, B, o int32
	var Y, C, D, Z, E, aa, ab, ac, ad, g, F, ae, p, q, r, G int32
	var H, I, s, J, t, af, ag int32
	u = 0
	c = 5381
	i = u
	h = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + i
	v = l1 + h
	if 8 <= uint32(v) {
		goto j
	}
	f = l0 - h
	switch v - 1 {
	case 0:
		goto k
	case 1:
		B = c
		o = f
		goto a
	case 2:
		goto l
	case 3:
		z = c
		l = f
		goto b
	case 4:
		goto m
	case 5:
		x = c
		j = f
		goto c
	case 6:
		goto n
	default:
		E = c
	}
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = base.I32_rem_u_s(E|-2147483648, ab)
	ad = *(*int32)(unsafe.Add(a, uint32(aa+ac<<2)))
	g = ad
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == 0 {
		goto q
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if l1 != ae {
		goto d
	}
	p = 0
	if l1 == p {
		t = p
		goto e
	}
	q = l0
	r = F
	G = l1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if H == I {
		goto s
	}
	t = H - I
e:
	if t != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag
	m.StepsLeft = b
	return 0
j:
	K = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	L = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	w = 8
	c = K + (L+(N+(O+(P+(Q+(R+(S+c*e)*e)*e)*e)*e)*e)*e)*e
	i = i + w
	h = h - w
	goto i
f:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	E = Z + C*33
	goto o
a:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	C = Y + B*33
	D = o + 1
	goto f
g:
	X = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	B = X + A*33
	o = n + 1
	goto a
b:
	W = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	A = W + z*33
	n = l + 1
	goto g
h:
	V = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	z = V + y*33
	l = k + 1
	goto b
c:
	U = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	y = U + x*33
	k = j + 1
	goto h
n:
	T = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	x = T + c*33
	j = l0 - h + 1
	goto c
k:
	C = c
	D = f
	goto f
l:
	A = c
	n = f
	goto g
m:
	y = c
	k = f
	goto h
q:
	m.StepsLeft = b
	return -1
d:
	g = g + 16
	goto p
s:
	s = 1
	J = G - s
	if J != 0 {
		q = q + s
		r = r + s
		G = J
		goto r
	}
	t = p
	goto e
}
func Fn1259(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, K, d, i, r, L, n, N, O, s, t, P, o, h, p, Q int32
	var R, u, S, T, q, v, w, x, U, V, e, W, y, z, A, X int32
	var j, k, l, B, C, D, E, Y, f, c, F, Z, G, aa, H, I int32
	var ab, ac, J int32
	g = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 11
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-5) <= 4294967291 {
		goto h
	}
	n = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto i
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn678(m, n, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t != 0 {
		o = t
		goto d
	}
	j = n
	k = 4
	l = s
c:
	B = 9
	C = j
	D = k
	E = l
j:
	m.StepsLeft = b - 1
	Fn661(m, B, E, 0, D, C)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	F = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if F == 0 {
		goto k
	}
	G = 16
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c != 0 {
		goto l
	}
	H = 0
m:
	m.StepsLeft = b - 1
	I = Fn1257(m, o+G, F, l2, aa, H, f, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	ac = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ac&64 != 0 {
		goto n
	}
	J = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	goto e
p:
	f = base.B2i32(A != 0)
	c = e
	goto b
q:
	f = 0
	c = e
	goto b
h:
	r = 1
	m.StepsLeft = b - 1
	Fn660(m, r, 4)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		B = r
		C = g
		D = 0
		E = g
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	h = 1
	if i == h {
		f = h
		c = g
		goto b
	}
	p = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 4 {
		goto r
	}
	u = 2
	m.StepsLeft = b - 1
	S = Fn685(m, p, d+12, u)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto f
	}
	j = p
	k = 0
	l = u
	goto c
i:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	o = O
	goto d
f:
	if uint32(i) < 3 {
		f = h
		c = g
		goto b
	}
	q = l0 + 80
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if v != 6 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	e = V
g:
	if i != 4 {
		f = h
		c = e
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch W - 2 {
	case 0:
		goto q
	case 1:
		f = h
		c = e
		goto b
	default:
	}
	y = 4
	z = l0 + 96
	m.StepsLeft = b - 1
	A = Fn682(m, z, y)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if A != 2 {
		goto p
	}
	j = z
	k = 2
	l = y
	goto c
r:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	goto f
s:
	if v == 1 {
		e = g
		goto g
	}
	w = 3
	m.StepsLeft = b - 1
	x = Fn678(m, q, w)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x != 0 {
		e = x
		goto g
	}
	j = q
	k = 5
	l = w
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Z = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	goto e
l:
	H = c + G
	goto m
n:
	J = 6
	goto o
}
func Fn1390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, c, y, z, V, W, X, Y, A, B, q, r, Z, aa, C, g int32
	var ab, d, D, ac, j, E, ad, ae, k, af, l, ag, F, n, ah, s int32
	var e, G, H, I, J, t, K, L, N, u, O, P, ai, h, i, v int32
	var aj, w, ak, al, am, an, o, f, ao, Q, R, ap, p, aq, S, ar int32
	var as, at, T, au, av, aw, x int32
	U = m.G0
	c = U - 4128
	m.G0 = c
	if l2 != 0 {
		goto j
	}
k:
	if l0 != 0 {
		goto l
	}
m:
	x = 0
e:
	m.G0 = c + 4128
	m.StepsLeft = a
	return x
j:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	goto k
l:
	y = 0
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if base.B2i32(l1 == y)|base.B2i32(z == 46)|base.B2i32(z == 47) == y {
		goto n
	}
o:
	m.StepsLeft = a - 1
	W = Fn1391(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = W
	goto e
p:
	Y = *(*int32)(unsafe.Add(b, _consts[3]))
	if base.B2i32(Y != 0) == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[32]))
	if A != 0 {
		goto q
	}
	B = 11295648
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(B)))
	if q == 0 {
		goto s
	}
	r = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if r != 0 {
		goto t
	}
u:
	B = q + 32
	goto r
n:
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if V != 0 {
		goto p
	}
	goto o
a:
	m.StepsLeft = a
	return 0
f:
	f = o
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto g
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if ao == 0 {
		goto g
	}
	Q = 58
	m.StepsLeft = a - 1
	R = Fn6385(m, f, Q)
	b = m.M
	a = m.StepsLeft
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if ap == Q {
		goto w
	}
	p = 0
x:
	if p != 0 {
		goto y
	}
	S = 0
z:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = f
	m.StepsLeft = a - 1
	ar = Fn864(m, c+32, 4096, 8429261, c+16)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 4096 <= ar {
		goto A
	}
h:
	m.StepsLeft = a - 1
	T = Fn1391(m, c+32, l2)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if T == 0 {
		f = S
		goto v
	}
	m.StepsLeft = a - 1
	Fn4827(m, o)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	x = T
	goto e
b:
	m.StepsLeft = a - 1
	am = Fn4881(m, l1)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	o = am
	goto f
i:
	if g == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, uint32(g)+12))
	d = ab
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto C
	}
	D = d - 1
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(g+15+d))))
	if ac != 47 {
		d = D
		goto B
	}
	j = D
D:
	if j == 0 {
		goto b
	}
	E = g + 16
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if ad == 91 {
		goto b
	}
	if l1&3 == 0 {
		e = l1
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if ae == 0 {
		goto E
	}
	k = l1 + 1
	if k&3 == 0 {
		e = k
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if af == 0 {
		h = k
		goto d
	}
	l = l1 + 2
	if l&3 == 0 {
		e = l
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ag == 0 {
		h = l
		goto d
	}
	F = 3
	n = l1 + F
	if n&F == 0 {
		e = n
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ah == 0 {
		h = n
		goto d
	}
	s = l1 + 4
	if s&3 != 0 {
		h = s
		goto d
	}
	e = s
c:
	G = e - 5
	H = e - 4
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 4
	J = G + I
	t = H + I
	K = *(*int32)(unsafe.Add(b, uint32(t)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = t
		goto F
	}
	N = J
	u = t
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = 1
	P = N + O
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if ai != 0 {
		N = P
		u = u + O
		goto G
	}
	h = P
d:
	i = h - l1
H:
	m.StepsLeft = a - 1
	v = Fn4873(m, i+d+1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if i != 0 {
		goto I
	}
J:
	w = v + i
	ak = 58
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(ak)
	if j != 0 {
		goto K
	}
L:
	al = 0
	*(*uint8)(unsafe.Add(b, uint32(w+d))) = uint8(al)
	o = v
	goto f
q:
	C = A
M:
	g = C
	goto i
N:
	aa = *(*int32)(unsafe.Add(b, uint32(r)+104))
	C = aa
	goto M
s:
	g = 0
	goto i
t:
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if Z != 1 {
		goto N
	}
	goto u
C:
	j = -1
	goto D
E:
	i = 0
	goto H
I:
	base.MemoryCopy(m, v, l1, i)
	goto J
K:
	base.MemoryCopy(m, w+1, E, j)
	goto L
g:
	m.StepsLeft = a - 1
	Fn4827(m, o)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto m
w:
	p = R
	goto x
y:
	aq = 0
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(aq)
	S = p + 1
	goto z
A:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4096
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn6150(m, 0, 8, 8516732, c)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1490(m *base.Module, l0 int32, l1 int32) {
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
	F = Fn678(m, q, E)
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
	Fn661(m, s, v, 0, u, t)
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
	Fn1494(m, d, L)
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
	Fn1494(m, d, w+g)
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
	Fn660(m, D, 2)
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
	I = Fn682(m, H, G)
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
	Fn1491(m, d, 9216784, U-T)
	a = m.M
	b = m.StepsLeft
	V = 8
	m.StepsLeft = b - 1
	Fn1491(m, d, h+V, V)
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
	Fn6378(m, d, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + 16
	if k != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	j = Fn4855(m)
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
	Fn4388(m, j+16, c, 20)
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
	e = Fn4852(m)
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
func Fn1522(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn678(m, g, o)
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
	Fn661(m, r, q, 0, t, s)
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
	c = Fn4873(m, d&2147483640+24)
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
	Fn660(m, l, l)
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
	Fn6150(m, v, 2, 8468289, v)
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
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn6150(m, F, 2, 8471360, F)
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
func Fn1535(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, h, v, k, w, x, y, n, z, o, A, B, i, d, p int32
	var e, l, j, q, C, D, E, f, F, G, g, H, r, s, t, I int32
	u = m.G0
	c = u - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v == 6 {
		i = l1
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	if k&65280 != 0 {
		goto h
	}
	n = k
i:
	if n&255 == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	o = Fn691(m, c, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o != 0 {
		i = c
		d = o
		goto b
	}
	m.StepsLeft = b - 1
	Fn666(m, 1, 4, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	t = c
k:
	m.StepsLeft = b - 1
	Fn4547(m, t)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = p
	l = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto n
	}
	if p == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[23]))
	g = C
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if H&64 != 0 {
		goto o
	}
	r = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	if i != c {
		goto l
	}
	t = i
	goto k
h:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	n = y
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	i = c
	d = z
	goto b
a:
	m.StepsLeft = b
	return
d:
	s = 1
	e = e - s
	l = l + s
	goto m
q:
	m.StepsLeft = b - 1
	f = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	if e != 0 {
		goto r
	}
s:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(f+e+16))) = uint8(G)
	g = f
	goto c
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&64 != 0 {
		g = d
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
	g = d
	goto c
f:
	if l != 0 {
		goto q
	}
	goto e
g:
	if j == 0 {
		goto d
	}
	goto f
n:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e+(d+15)))))
	if 32 < uint32(j) {
		goto f
	}
	if j&59 == 9 {
		goto d
	}
	q = j - 10
	if 22 < uint32(q) {
		goto g
	}
	if int32(1)<<(uint(q)%32)&4194311 != 0 {
		goto d
	}
	goto g
r:
	base.MemoryCopy(m, f+16, d+16, e)
	goto s
o:
	r = 6
	goto p
}
func Fn1538(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn691(m, c, 1)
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
	Fn666(m, 1, 4, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	u = c
j:
	m.StepsLeft = b - 1
	Fn4547(m, u)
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
	D = *(*int32)(unsafe.Add(a, _consts[23]))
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
	f = Fn4873(m, e&-8+24)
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
func Fn1551(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, G, q, H, r, i, I, J, s, t, K, u, v, w, x, L int32
	var d, N, O, j, y, f, P, k, Q, g, c, R, l, S, T, n int32
	var z, A, h, B, C, U, D, e, V, o, W, E, F, X, Y int32
	p = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != p {
		goto d
	}
	i = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto e
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn678(m, i, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if t != 0 {
		d = t
		goto b
	}
	u = s
	v = 9
	w = i
	x = 4
f:
	m.StepsLeft = b - 1
	Fn661(m, v, u, 0, x, w)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N == 0 {
		goto g
	}
	j = d + 16
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = base.B2i32(uint32(j+y) <= uint32(f))
	if uint32(j+y) <= uint32(f) {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(uint32((k-123)&255) < 181)|base.B2i32(uint32(k-58) < 7) != 0 {
		goto c
	}
	if 5 < uint32(k-91) {
		f = f + 1
		goto h
	}
c:
	if P == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	c = Fn4873(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	l = c + 16
	if g != 0 {
		goto j
	}
k:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(g+l))) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = T
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = c + n
	A = z + 15
	h = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if h == 57 {
		goto m
	}
	if base.B2i32(h != 122)&base.B2i32(h != 90) != 0 {
		goto n
	}
	B = h - 25
o:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(B)
	C = n - 1
	if C != 0 {
		n = C
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = U + 1
	m.StepsLeft = b - 1
	e = Fn4873(m, D&-8+24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto p
	}
q:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o+17))) = uint8(W)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if E == 48 {
		goto r
	}
	F = E
s:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(F)
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b
	return
d:
	q = 1
	m.StepsLeft = b - 1
	Fn660(m, q, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		r = 0
		u = r
		v = p
		w = 0
		x = r
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	d = J
	goto b
g:
	m.StepsLeft = b - 1
	Fn673(m, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn668(m, 1, 8419107, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	base.MemoryCopy(m, l, d+16, g)
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	Y = h + 1
	*(*uint8)(unsafe.Add(a, uint32(z+15))) = uint8(Y)
	m.StepsLeft = b
	return
m:
	B = 48
	goto o
p:
	base.MemoryCopy(m, e+17, l, o)
	goto q
r:
	F = 49
	goto s
}
func Fn1557(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var T, d, k, U, t, V, W, X, A, Y, l, B, Z, aa, n, h int32
	var ab, C, ac, ad, ae, af, o, g, e, ag, c, ah, u, D, v, w int32
	var E, F, ai, p, G, aj, q, H, ak, al, am, I, J, an, ao, i int32
	var j, x, K, y, z, L, N, ap, r, O, aq, s, P, ar, as, at int32
	var Q, R, au, av, f, aw, ax, S, ay int32
	T = m.G0
	d = T - 32
	m.G0 = d
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if U == 6 {
		n = l1
		h = k
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = k
	t = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = t
	V = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = V
	if t&65280 != 0 {
		goto g
	}
	A = t
h:
	if A&255 == 6 {
		goto i
	}
	l = d + 16
	m.StepsLeft = a - 1
	B = Fn691(m, l, 1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if B != 0 {
		n = l
		h = B
		goto d
	}
	m.StepsLeft = a - 1
	Fn666(m, 1, 4, l)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	S = l
j:
	m.StepsLeft = a - 1
	Fn4547(m, S)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
k:
	m.G0 = d + 32
	m.StepsLeft = a
	return
d:
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+8)))
	if ab == 4 {
		goto l
	}
	m.StepsLeft = a - 1
	ac = Fn686(m, l2, d+12, 2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(b, uint32(d)+12))
	o = af
n:
	g = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	e = Fn4873(m, g&-8+24)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	c = e + 16
	if g != 0 {
		goto o
	}
p:
	ah = 0
	*(*uint8)(unsafe.Add(b, uint32(g+c))) = uint8(ah)
	if o == 1 {
		goto q
	}
	if o <= 0 {
		goto r
	}
	j = g
	x = o - 1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 0
	if j == K {
		goto t
	}
	y = c + j
	z = K
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = z + (y - 1)
	if uint32(L) < uint32(c) {
		goto v
	}
	N = z - 1
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if ap == 47 {
		z = N
		goto u
	}
	r = N
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = r + y
	if uint32(c) <= uint32(O) {
		goto x
	}
	as = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(as)
	f = 1
b:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	if uint32(j) <= uint32(f) {
		goto e
	}
	if x != 0 {
		j = f
		x = x - 1
		goto s
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
f:
	if n != d+16 {
		goto k
	}
	S = n
	goto j
g:
	W = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(k))) = W + 1
	X = int32(*(*uint8)(unsafe.Add(b, uint32(d)+24)))
	A = X
	goto h
i:
	Y = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = d + 16
	h = Y
	goto d
a:
	m.StepsLeft = a
	return
l:
	C = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = C
	o = C
	goto n
m:
	m.StepsLeft = a - 1
	Fn666(m, 2, 0, l2)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto f
o:
	base.MemoryCopy(m, c, h+16, g)
	goto p
r:
	m.StepsLeft = a - 1
	Fn668(m, 2, 8563182, 0)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, e)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto f
q:
	u = *(*int32)(unsafe.Add(b, uint32(h)+12))
	D = 0
	if u == D {
		goto y
	}
	v = c + u
	w = D
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = w + (v - 1)
	if uint32(E) < uint32(c) {
		goto A
	}
	F = w - 1
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if ai == 47 {
		w = F
		goto z
	}
	p = F
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = p + v
	if uint32(c) <= uint32(G) {
		goto C
	}
	al = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(al)
	i = 1
c:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = i
	goto e
y:
	i = 0
	goto c
A:
	ao = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(ao)
	i = 1
	goto c
D:
	I = u + q
	J = 1
	an = 0
	*(*uint8)(unsafe.Add(b, uint32(c+I+J))) = uint8(an)
	i = I + J
	goto c
E:
	am = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(am)
	i = 1
	goto c
C:
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if aj != 47 {
		p = p - 1
		goto B
	}
	q = p
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = q + v
	if uint32(H) < uint32(c) {
		goto E
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if ak != 47 {
		goto D
	}
	q = q - 1
	goto F
t:
	f = 0
	goto b
v:
	av = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(av)
	f = 1
	goto b
G:
	Q = j + s
	R = 1
	au = 0
	*(*uint8)(unsafe.Add(b, uint32(c+Q+R))) = uint8(au)
	f = Q + R
	goto b
H:
	at = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(at)
	f = 1
	goto b
x:
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if aq != 47 {
		r = r - 1
		goto w
	}
	s = r
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = s + y
	if uint32(P) < uint32(c) {
		goto H
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if ar != 47 {
		goto G
	}
	s = s - 1
	goto I
}
func Fn1588(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn678(m, i, q)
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
	t = Fn678(m, j, s)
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
	Fn1530(m, u, v, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	c = Fn4873(m, d&-8+24)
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
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[33]))))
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
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(X)
	e = h
	goto d
b:
	m.G0 = f + 256
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn661(m, z, B, 0, C, A)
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
	Fn660(m, p, 2)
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
	u = 8581104
	v = 6
	goto l
j:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	k = J
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	O = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	goto b
n:
	base.MemoryCopy(m, l, g+16, d)
	goto o
}
func Fn1590(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, U, q, d, V, W, r, s, X, t, Y, u, e, Z int32
	var aa, v, w, ab, f, g, ac, ad, x, y, ae, h, i, af, ag, z int32
	var A, ah, j, k, B, C, D, E, ai, l, aj, F, G, H, I, J int32
	var ak, al, K, n, L, am, N, O, P, Q, R, S, T, an, ao, ap int32
	var aq, ar int32
	o = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) <= 2 {
		goto h
	}
	if c != 3 {
		goto i
	}
	e = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto j
	}
	v = 1
	m.StepsLeft = b - 1
	w = Fn678(m, e, v)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if w == 0 {
		j = e
		k = v
		goto b
	}
	f = w
k:
	g = l0 - -64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac == 6 {
		goto l
	}
	x = 2
	m.StepsLeft = b - 1
	y = Fn678(m, g, x)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if y == 0 {
		j = g
		k = x
		goto b
	}
	h = y
m:
	i = l0 + 80
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if af == 6 {
		goto n
	}
	z = 3
	m.StepsLeft = b - 1
	A = Fn678(m, i, z)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if A != 0 {
		l = A
		goto c
	}
	j = i
	k = z
b:
	B = 4
	C = j
	D = k
	E = 9
o:
	m.StepsLeft = b - 1
	Fn661(m, E, D, 0, B, C)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn1592(m, l1, n, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ap = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	m.StepsLeft = b
	return
q:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ao != 0 {
		goto p
	}
	goto d
e:
	m.StepsLeft = b - 1
	Fn661(m, T, S, 0, Q, R)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	Q = P
	R = N
	S = O
	T = 9
	goto e
g:
	L = l0 - -64
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if am == 7 {
		goto q
	}
	N = L
	O = 2
	P = 6
	goto f
h:
	if c != 2 {
		goto r
	}
	d = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 6 {
		goto s
	}
	r = 1
	m.StepsLeft = b - 1
	s = Fn678(m, d, r)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if s != 0 {
		n = s
		goto g
	}
	N = d
	O = r
	P = 4
	goto f
r:
	p = 2
	m.StepsLeft = b - 1
	Fn660(m, p, p)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		q = 0
		Q = q
		R = q
		S = o
		T = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
s:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	n = W
	goto g
c:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aj == 0 {
		goto d
	}
	F = 16
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(G) < uint32(H) {
		goto t
	}
	I = H
u:
	m.StepsLeft = b - 1
	J = Fn1591(m, f, h+F, l+F, I)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	al = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if al&64 != 0 {
		goto v
	}
	K = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	m.StepsLeft = b
	return
i:
	t = 3
	m.StepsLeft = b - 1
	Fn660(m, t, t)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	u = 0
	B = u
	C = u
	D = o
	E = 1
	goto o
j:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	f = aa
	goto k
l:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ad
	goto m
n:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	l = ag
	goto c
t:
	I = G
	goto u
v:
	K = 6
	goto w
}
func Fn1610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, e, H, x, I, J, h, y, K, L, i, o, p, f int32
	var N, z, O, P, j, A, Q, R, k, q, r, g, S, B, T, U int32
	var C, V, W, s, t, u, X, l, n, D, E, F, Y, v, w, Z int32
	var aa int32
	d = 0
	G = m.G0
	c = G - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch H - 6 {
	case 0:
		i = l1
		o = e
		p = d
		goto b
	case 1:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	if x&65280 != 0 {
		goto h
	}
i:
	h = c + 32
	m.StepsLeft = b - 1
	y = Fn691(m, h, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y != 0 {
		i = h
		o = y
		p = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn666(m, 1, 26, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	D = h
	E = l2
	F = l3
j:
	m.StepsLeft = b - 1
	Fn4547(m, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = E
	w = F
k:
	if c+16 == v {
		goto l
	}
m:
	if w == c {
		goto n
	}
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch N - 6 {
	case 0:
		k = l2
		q = f
		r = d
		goto c
	case 1:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	if z&65280 != 0 {
		goto p
	}
q:
	j = c + 16
	m.StepsLeft = b - 1
	A = Fn691(m, j, 2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if A != 0 {
		k = j
		q = A
		r = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn666(m, 2, 26, j)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = j
	n = l3
f:
	if i != c+32 {
		v = l
		w = n
		goto k
	}
	D = i
	E = l
	F = n
	goto j
g:
	i = l1
	o = 0
	p = e
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
	goto i
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch S - 6 {
	case 0:
		s = l3
		t = g
		u = d
		goto d
	case 1:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	T = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	if B&65280 != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	C = Fn691(m, c, 3)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if C != 0 {
		s = c
		t = C
		u = 0
		goto d
	}
	m.StepsLeft = b - 1
	Fn666(m, 3, 26, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = k
	n = c
	goto f
o:
	k = l2
	q = 0
	r = f
	goto c
p:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
	goto q
d:
	m.StepsLeft = b - 1
	Fn1609(m, l0, p, o, r, q, u, t, 0, 1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = k
	n = s
	goto f
r:
	s = l3
	t = 0
	u = g
	goto d
s:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
	goto t
l:
	m.StepsLeft = b - 1
	Fn4547(m, v)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4547(m, w)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1619(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, t, N, e, O, P, u, v, Q, f, w, g, R, S, x int32
	var y, T, h, z, i, U, V, A, B, W, j, X, k, Y, Z, C int32
	var D, aa, l, ab, ac, ad, E, F, ae, G, H, I, J, af, ag, K int32
	var ah, ai, aj, L, n, o, p, q, r, s, ak int32
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(d-5) <= 4294967291 {
		goto f
	}
	e = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if O == 6 {
		goto g
	}
	u = 1
	m.StepsLeft = a - 1
	v = Fn678(m, e, u)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if v == 0 {
		n = e
		o = u
		goto b
	}
	f = v
h:
	w = 34
	if d == 1 {
		goto i
	}
	g = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if R == 6 {
		goto j
	}
	x = 2
	m.StepsLeft = a - 1
	y = Fn678(m, g, x)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if y == 0 {
		n = g
		o = x
		goto b
	}
	h = y
k:
	z = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if 3 <= uint32(d) {
		goto l
	}
	if z == 1 {
		E = w
		F = c
		goto e
	}
m:
	m.StepsLeft = a - 1
	Fn668(m, 2, 8439532, 0)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn661(m, p, r, 0, s, q)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	t = 1
	m.StepsLeft = a - 1
	Fn660(m, t, 4)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		p = t
		q = c
		r = c
		s = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	p = 9
	q = n
	r = o
	s = 4
	goto c
g:
	P = *(*int32)(unsafe.Add(b, uint32(e)))
	f = P
	goto h
i:
	G = w
	H = c
	I = 44
n:
	m.StepsLeft = a - 1
	J = Fn3005(m, H, 4)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if J != -500 {
		goto o
	}
p:
	m.StepsLeft = a
	return
j:
	S = *(*int32)(unsafe.Add(b, uint32(g)))
	h = S
	goto k
e:
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	G = E
	H = F
	I = ae
	goto n
q:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(j)+16)))
	E = ad
	F = l
	goto e
d:
	if z != 1 {
		goto m
	}
	if X == 1 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn668(m, 3, 8439532, 0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a
	return
l:
	i = l0 + 80
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if U == 6 {
		goto r
	}
	A = 3
	m.StepsLeft = a - 1
	B = Fn678(m, i, A)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if B == 0 {
		n = i
		o = A
		goto b
	}
	j = B
s:
	X = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if d != 4 {
		l = c
		goto d
	}
	k = l0 + 96
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if Y == 6 {
		goto t
	}
	C = 4
	m.StepsLeft = a - 1
	D = Fn678(m, k, C)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if D != 0 {
		l = D
		goto d
	}
	p = 9
	q = k
	r = C
	s = 4
	goto c
r:
	V = *(*int32)(unsafe.Add(b, uint32(i)))
	j = V
	goto s
t:
	Z = *(*int32)(unsafe.Add(b, uint32(k)))
	l = Z
	goto d
o:
	ag = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	K = Fn3009(m, 0, base.I32_extend8_s(I), base.I32_extend8_s(G), J, ag, f+16)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if K == 0 {
		goto u
	}
	L = K
v:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = L
	goto p
u:
	m.StepsLeft = a - 1
	ai = Fn3010(m)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	L = ai
	goto v
}
func Fn1708(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[34]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[34]))))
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
func Fn1787(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, L, e, v, w, N, k, x, O, l, P, y, z, Q, R, n int32
	var o, p, q, S, T, A, U, V, W, X, Y, r, Z, aa, B, d int32
	var s, C, i, ab, ac, ad, D, g, E, F, ae, af, ag, ah, ai, aj int32
	var ak, al, am, f, an, t, ao, ap, aq, G, ar, c, as, at, h, H int32
	var u, au, I, av, J, K int32
	j = 0
	L = m.G0
	e = L - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v-3) <= 4294967293 {
		goto h
	}
	k = l0 + 48
	x = 9
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O != 7 {
		goto i
	}
	if v == 1 {
		goto c
	}
	l = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto j
	}
	z = 2
	m.StepsLeft = b - 1
	Q = Fn685(m, l, e+12, z)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto k
	}
	n = l
	o = z
	p = x
	q = 0
d:
	m.StepsLeft = b - 1
	Fn661(m, p, o, 0, q, n)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	m.StepsLeft = b - 1
	X = Fn4409(m, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+16))
	B = 0
	d = aa
	s = Z
	C = B
	i = B
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if ab&4 != 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = ad
	g = ac
	E = i
	F = d + 24
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ae != 0 {
		goto o
	}
p:
	d = F
	s = s - 1
	C = g
	i = E
	goto l
f:
	if uint32(A) < 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn668(m, 2, 8534105, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
k:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = T
	goto f
h:
	w = 1
	m.StepsLeft = b - 1
	Fn660(m, w, 2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		n = j
		o = j
		p = w
		q = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
i:
	n = k
	o = 1
	p = x
	q = 6
	goto d
j:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	A = y
	goto f
m:
	D = i
	g = C
	E = i + 1
	F = d + 16
	goto n
o:
	if g == 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ai == 1 {
		goto r
	}
	m.StepsLeft = b - 1
	al = Fn4626(m, g, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = al
s:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	t = Fn4437(m, an, f, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ap&64 != 0 {
		c = t
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	G = aq - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		c = t
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = t
b:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if as == 0 {
		goto g
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.B2i32(at != 10)|base.B2i32(H != 1) == 0 {
		goto t
	}
	J = H
	K = h
u:
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
g:
	goto p
q:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ag = Fn4450(m, af, D, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = ag
	goto b
r:
	m.StepsLeft = b - 1
	aj = Fn4627(m, g)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = aj
	goto s
t:
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if I&65280 == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	J = av
	K = u
	goto u
}
func Fn1838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, z, b, A, B, C, d, h, j, o, D, E, F, p, g, q int32
	var r, G, H, s, t, I, J, K, L, N, O, P, Q, u, v, w int32
	var R, k, x, S, i, T, l, y, U, n, V, e int32
	var W int64
	_ = L
	f = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == f {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = C
	h = f
	j = B
	o = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j == 0 {
		e = f
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if D&4 != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = F
	g = E
	q = h
	r = d + 24
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G == 0 {
		goto b
	}
	if g == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if H&64 != 0 {
		goto i
	}
	s = 262
j:
	t = s
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	m.StepsLeft = c - 1
	L = Fn3105(m, l1, l2)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if O == 0 {
		goto l
	}
	m.StepsLeft = c - 1
	P = Fn1836(m, b+32)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == l5 {
		goto b
	}
	if l4 != 0 {
		goto m
	}
n:
	l = 1
	if l3 == 0 {
		e = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = y
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = U
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	if y&65280 == 0 {
		e = l
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
	e = l
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
f:
	p = h
	g = o
	q = h + 1
	r = d + 16
	goto g
b:
	d = r
	h = q
	j = j - 1
	o = g
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	t = 4
	goto k
i:
	s = 6
	goto j
c:
	m.StepsLeft = c
	return 0
l:
	e = -1
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u&65280 == 0 {
		goto o
	}
	if u&255 == 10 {
		goto p
	}
	k = b
q:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	i = k
d:
	W = *(*int64)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l4))) = W
	goto n
o:
	i = b
	goto d
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = v + 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if R == 0 {
		i = w
		goto d
	}
	k = w
	goto q
}
func Fn1861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, aA, w, aB, aC, aD, aE, S, aF, T, aG, aH, o, j, h int32
	var U, aI, aJ, x, y, aK, V, z, W, p, q, aL, X, aM, aN, Y int32
	var A, Z, B, C, aO, aP, aQ, aa, D, ab, E, k, l, F, aR, aS int32
	var ac, ad, ae, r, s, aT, aU, aV, t, G, af, d, H, n, e, ag int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, g, ah, i, a4, ai, I, a5, aj int32
	var J, a6, ak, K, a7, al, L, a8, am, N, a9, an, ao, ba, O, ap int32
	var bb, aq, ar, u, bc, P, bd, be, Q, as, R, bf, bg, at, bh, au int32
	var bi, bj, v, bk, av, bl, bm, bn, bo, bp, bq, aw, ax, br, ay, bs int32
	var bt, f int32
	_ = aI
	az = m.G0
	c = az - 32
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if aA == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	w = -1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aC = Fn4664(m, aB, c+28, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC == -1 {
		goto s
	}
	o = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j == 0 {
		goto t
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aO == 42 {
		goto u
	}
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = aQ + 16
	D = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ab == D {
		r = aa
		s = D
		goto d
	}
	E = j + 1
	k = aa
	l = ab
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if F == 0 {
		goto x
	}
	if l == F {
		goto f
	}
	m.StepsLeft = b - 1
	aR = Fn6299(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aS = Fn6299(m, F)
	a = m.M
	b = m.StepsLeft
	if aR == aS {
		goto f
	}
	r = k
	s = l
d:
	m.StepsLeft = b - 1
	aT = Fn6299(m, s)
	a = m.M
	b = m.StepsLeft
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	m.StepsLeft = b - 1
	aV = Fn6299(m, aU)
	a = m.M
	b = m.StepsLeft
	if aT-aV != 0 {
		goto c
	}
y:
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	af = 0
	d = 5381
	H = af
	n = af
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = t + H
	ag = G + n
	if 8 <= uint32(ag) {
		goto A
	}
	i = t - n
	switch ag - 1 {
	case 0:
		goto B
	case 1:
		am = d
		N = i
		goto g
	case 2:
		goto C
	case 3:
		ak = d
		K = i
		goto h
	case 4:
		goto D
	case 5:
		ai = d
		I = i
		goto i
	case 6:
		goto E
	default:
		O = d
	}
F:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aq = ap + (bb|O)<<2
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == -1 {
		goto H
	}
	u = ar + ap
	bc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bc != O|-2147483648 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if P == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bd != G {
		goto e
	}
	m.StepsLeft = b - 1
	be = Fn6380(m, P+16, t, G)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		Q = u
		goto j
	}
e:
	aq = u + 12
	goto G
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
c:
	f = 0
	goto a
b:
	m.StepsLeft = b
	return 0
s:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aE == 0 {
		f = w
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aF - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		f = w
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4827(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	f = w
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(as)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	if bf&2 == 0 {
		goto I
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8526899, c)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if bq == 0 {
		goto J
	}
	aw = -1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = br - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		f = aw
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4827(m, bs)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	f = aw
	goto a
t:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if U == 0 {
		goto K
	}
	x = U
L:
	y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	V = *(*int32)(unsafe.Add(a, uint32(y+(aK|x)<<2)))
	if V == -1 {
		goto l
	}
	z = V + y
	W = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if W == h {
		B = z
		goto m
	}
	p = z
	q = W
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(aL != x) != 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if X != aM {
		goto n
	}
	m.StepsLeft = b - 1
	aN = Fn6380(m, q+16, h+16, X)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		B = p
		goto m
	}
n:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if Y == -1 {
		goto l
	}
	A = Y + y
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z != h {
		p = A
		q = Z
		goto M
	}
	B = A
m:
	C = B
N:
	if C == 0 {
		goto c
	}
	as = C
	goto k
K:
	m.StepsLeft = b - 1
	aI = Fn4386(m, h)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	x = aJ
	goto L
l:
	C = 0
	goto N
u:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aP == 0 {
		goto y
	}
	goto v
O:
	r = ad
	s = D
	goto d
x:
	r = k
	s = l
	goto d
f:
	ac = 1
	ad = k + ac
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ae != 0 {
		E = E + ac
		k = ad
		l = ae
		goto w
	}
	goto O
P:
	if Q == 0 {
		goto c
	}
	as = Q
	goto k
A:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	g = 33
	ah = 8
	d = aW + (aX+(aY+(aZ+(a0+(a1+(a2+(a3+d*g)*g)*g)*g)*g)*g)*g)*g
	H = H + ah
	n = n - ah
	goto z
o:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	O = ba + an*33
	goto F
g:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	an = a9 + am*33
	ao = N + 1
	goto o
p:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	am = a8 + al*33
	N = L + 1
	goto g
h:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	al = a7 + ak*33
	L = K + 1
	goto p
q:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	ak = a6 + aj*33
	K = J + 1
	goto h
i:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	aj = a5 + ai*33
	J = I + 1
	goto q
E:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ai = a4 + d*33
	I = t - n + 1
	goto i
B:
	an = d
	ao = i
	goto o
C:
	al = d
	L = i
	goto p
D:
	aj = d
	J = i
	goto q
j:
	goto P
H:
	Q = 0
	goto j
I:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if bg == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bh - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au != 0 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4827(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
r:
	v = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if bk&64 == 0 {
		av = 1
		bl = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = bl + av
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		f = av
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	f = 1
	goto a
J:
	f = -1
	goto a
}
func Fn1879(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn1877(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	m.StepsLeft = b - 1
	Fn1869(m, d, l0+48, d+12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1878(m, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	if C != 0 {
		goto g
	}
	if e != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, _consts[23]))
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
	Fn660(m, n, n)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn661(m, 1, j, j, j, j)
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
	Fn4827(m, e)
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
	h = Fn4877(m, c, 1, f, 24)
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
	g = Fn4873(m, f&-8+24)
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
func Fn1934(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn678(m, g, n)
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
	Fn661(m, k, i, 0, j, h)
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
	r = *(*int32)(unsafe.Add(a, _consts[35]))
	if r == 0 {
		goto j
	}
	u = r
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = 9221060
	m.StepsLeft = b - 1
	V = Fn4436(m, u, f, e)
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
	v = *(*int32)(unsafe.Add(a, _consts[36]))
	if v == 0 {
		goto m
	}
	y = v
n:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	m.StepsLeft = b - 1
	ab = Fn4439(m, y, f, c+16)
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
	Fn660(m, l, l)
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
	F = Fn677(m, q, c+12, p)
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
	Fn668(m, 1, 8471104, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8417685, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	s = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = s
	Q = *(*int32)(unsafe.Add(a, _consts[37]))
	t = 0
	m.StepsLeft = b - 1
	Fn4405(m, s, Q+1, t, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	Fn4471(m, S, 11203712, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[35]))
	u = U
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	m.StepsLeft = b - 1
	w = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = w
	x = 0
	m.StepsLeft = b - 1
	Fn4405(m, w, 8, x, x)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[36]))
	y = Z
	goto n
}
func Fn2031(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, d, j, A, k, B, l, h, C, D, n, o, E, p, q, r int32
	var s, F, f, G, H, I, J, c, K, g, i, L, N, e, t, O int32
	var P, u, Q, v, R, S, T, U, V, W, X, w, Y, x, Z, aa int32
	var ab, y, ac, ad, ae int32
	_ = ac
	z = m.G0
	d = z - 16
	m.G0 = d
	j = 1
	A = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if A != j {
		goto i
	}
	h = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if C == 6 {
		goto j
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn678(m, h, n)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o != 0 {
		f = o
		goto e
	}
	p = n
	q = 9
	r = h
	s = 4
k:
	m.StepsLeft = a - 1
	Fn661(m, q, p, 0, s, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	G = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = G
	m.StepsLeft = a - 1
	I = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(d))) = I
	m.StepsLeft = a - 1
	c = Fn2029(m, f)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	if c == g {
		e = g
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn4404(m, 11289756, c)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		e = g
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	if L != 13 {
		e = g
		goto c
	}
	N = *(*int32)(unsafe.Add(b, uint32(i)))
	e = N
c:
	if e != 0 {
		goto l
	}
m:
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if u&64 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)))
	v = Q - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	if v != 0 {
		goto b
	}
	if u&128 != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn711(m, l1, 8446843, 4)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn715(m, l1, 8487663, 8, 8447694)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn717(m, l1, 8420908, 7, d)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto f
i:
	k = 1
	m.StepsLeft = a - 1
	Fn660(m, k, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		l = 0
		p = l
		q = j
		r = 0
		s = l
		goto k
	}
a:
	m.StepsLeft = a
	return
j:
	D = *(*int32)(unsafe.Add(b, uint32(h)))
	f = D
	goto e
g:
	m.StepsLeft = a - 1
	V = Fn2029(m, f)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn714(m, l1, 8446843, 4, V)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if w&64 != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)))
	x = Y - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = x
	if x != 0 {
		goto d
	}
	if w&128 != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	aa = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn715(m, l1, 8487663, 8, aa)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if y != 0 {
		goto p
	}
h:
	m.StepsLeft = a - 1
	Fn717(m, l1, 8420908, 7, d)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto f
l:
	t = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if t == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	O = m.T0[t].(func(*base.Module, int32) int32)(m, f)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto g
	}
	goto m
n:
	m.StepsLeft = a - 1
	Fn6405(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
o:
	m.StepsLeft = a - 1
	Fn6405(m, c)
	b = m.M
	a = m.StepsLeft
	goto d
p:
	m.StepsLeft = a - 1
	ac = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, f)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn2105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, h, f, o, j, p, k, d, q, r, s, t, u, v, w int32
	var x, l, y, z, A, B, C, D, E, F, G, g, H, I, J, n int32
	var K, i int32
	var L int64
	e = m.G0
	c = e + -64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	f = Fn4873(m, l2&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	j = f + 16
	if l2 != 0 {
		goto e
	}
f:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+j))) = uint8(p)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = k | 128
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	m.StepsLeft = b - 1
	d = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(r)
	L = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = L
	s = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	u = Fn3109(m, t, d, e+-16, 1, e+-32)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	l = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4547(m, e+-32)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if u == -1 {
		goto g
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = E&-129 | k&128
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	switch F {
	case 0, 2:
		i = -1
		goto d
	default:
	}
	m.StepsLeft = b - 1
	Fn4558(m, e+-16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if base.B2i32(g <= 0)|base.B2i32(uint32(g) <= uint32(l2)) != 0 {
		i = g
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g - l2
	n = 0
	m.StepsLeft = b - 1
	Fn2961(m, l0, n, 2, n, 77, 8567427, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = l2
d:
	m.G0 = c - -64
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
e:
	base.MemoryCopy(m, j, l1, l2)
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C + 16
	m.StepsLeft = b - 1
	Fn2961(m, l0, 0, 2, 1, 39, 8578298, e+-48)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, g, j, k, l, d, r, s, t, u, v, w, x, y, n int32
	var z, e, A, B, C, D, o, E, F, G, H, h, I, J, K, L int32
	var p, N, O, P, Q, R, S, T, f, U, i, V int32
	var W int64
	q = m.G0
	c = q - 80
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = j | 128
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	k = 3
	if (l1-k)&-3 != 0 {
		goto e
	}
	l = k
f:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	m.StepsLeft = b - 1
	d = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(s)
	W = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = W
	t = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = t
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	v = Fn3109(m, u, d, c - -64, 1, c+48)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	n = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	e = -1
	if v == e {
		goto g
	}
	o = c - -64
	m.StepsLeft = b - 1
	E = Fn4584(m, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		f = e
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[42]))
	H = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	h = Fn85(m, o, 8461762, G, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	if l0 == h {
		goto i
	}
	m.StepsLeft = b - 1
	S = Fn887(m, h, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
b:
	m.StepsLeft = b - 1
	Fn4547(m, c - -64)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = f
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = V&-129 | j&128
	m.G0 = c + 80
	m.StepsLeft = b
	return i
e:
	l = 0
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	if l2 == 0 {
		i = e
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 16
	m.StepsLeft = b - 1
	Fn2961(m, l0, 0, 2, 1, 39, 8577952, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = e
	goto d
h:
	if l2 == 0 {
		f = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	p = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L + p
	m.StepsLeft = b - 1
	Fn2961(m, l0, 0, 2, 1, 77, 8493879, c+p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = e
	goto b
i:
	if l2 == 0 {
		f = e
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q + 16
	m.StepsLeft = b - 1
	Fn2961(m, l0, 0, 2, 1, 77, 8475255, c+32)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = e
	goto b
}
func Fn2128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ah, d, B, C, D, ai, aj, E, ak, al, am, f, an, ao, ap int32
	var aq, g, l, F, n, G, u, ar, h, as, H, at, v, au, av, o int32
	var c, aw, I, ax, J, ay, az, p, aA, q, aB, K, r, aC, w, e int32
	var L, N, O, P, x, Q, R, S, y, T, U, aD, i, V, aE, aF int32
	var W, aG, aH, X, aI, Y, Z, aJ, aK, aa, aL, aM, ab, aN, ac, ad int32
	var aO, ae, s, z, aP, j, aQ, af, aR, A, aS, aT, t, ag int32
	_ = aE
	k = 0
	ah = m.G0
	d = ah - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = k
	B = 16
	if l4 == k {
		g = B
		l = k
		goto d
	}
	C = 8438748
	D = 8403671
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	aj = Fn6393(m, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	E = Fn4402(m, ai, C, aj)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	al = Fn6393(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	am = Fn4402(m, ak, D, al)
	a = m.M
	b = m.StepsLeft
	f = am
l:
	if f == 0 {
		g = B
		l = k
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if an == 4 {
		goto m
	}
	m.StepsLeft = b - 1
	ap = Fn4559(m, f, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	g = ap
	l = 1
d:
	F = 8388867
	n = d + 44
	if l1 != 0 {
		u = l1
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if G != 0 {
		u = G
		goto g
	}
	o = 0
e:
	c = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto o
	}
	if l2 != 0 {
		goto p
	}
	I = 0
q:
	if l3 != 0 {
		goto r
	}
	J = 0
s:
	if base.B2i32(I != g)&base.B2i32(J != g) == 0 {
		goto t
	}
u:
	if c&3 == 0 {
		e = c
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if az == 0 {
		goto v
	}
	p = c + 1
	if p&3 == 0 {
		e = p
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aA == 0 {
		i = p
		goto c
	}
	q = c + 2
	if q&3 == 0 {
		e = q
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aB == 0 {
		i = q
		goto c
	}
	K = 3
	r = c + K
	if r&K == 0 {
		e = r
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aC == 0 {
		i = r
		goto c
	}
	w = c + 4
	if w&3 != 0 {
		i = w
		goto c
	}
	e = w
b:
	L = e - 5
	N = e - 4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 4
	P = L + O
	x = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = x
		goto w
	}
	S = P
	y = x
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	U = S + T
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aD != 0 {
		S = U
		y = y + T
		goto x
	}
	i = U
c:
	V = i - c
y:
	m.StepsLeft = b - 1
	aE = Fn829(m, c, c, V)
	a = m.M
	b = m.StepsLeft
	if l2 == 0 {
		goto h
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	W = Fn1346(m, c, 0, aF&1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if W != 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if X != 0 {
		goto A
	}
	Y = 0
B:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	Z = 0
	m.StepsLeft = b - 1
	Fn2960(m, Z, Y, 8, 2, Z, 22, 8568841, d+16)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
h:
	if l3 == 0 {
		goto i
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	aa = Fn1346(m, c, 0, aK&1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aa != 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ab != 0 {
		goto D
	}
	ac = 0
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	ad = 0
	m.StepsLeft = b - 1
	Fn2960(m, ad, ac, 8, 2, ad, 22, 8568841, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
i:
	ae = 8388867
	s = d + 44
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if z != 0 {
		goto F
	}
	t = 0
f:
	c = t
	goto n
k:
	f = 0
	goto l
m:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	g = ao
	l = 1
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	ar = Fn6400(m, u, F)
	a = m.M
	b = m.StepsLeft
	h = ar + u
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if as == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	at = Fn6388(m, h, F)
	a = m.M
	b = m.StepsLeft
	v = at + h
	au = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if au != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	o = h
	goto e
G:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	o = H
	goto e
H:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
	o = h
	goto e
I:
	m.G0 = d + 48
	m.StepsLeft = b
	return ag
j:
	goto I
o:
	ag = 0
	goto j
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = aw
	goto q
r:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = ax
	goto s
t:
	if l != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 16
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8498862, d+32)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto u
J:
	ag = -1
	goto j
v:
	V = 0
	goto y
z:
	m.StepsLeft = b - 1
	Fn1351(m, l0+8, W)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto h
A:
	aI = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Y = aI
	goto B
C:
	m.StepsLeft = b - 1
	Fn1351(m, l0+24, aa)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto i
D:
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ac = aN
	goto E
F:
	m.StepsLeft = b - 1
	aP = Fn6400(m, z, ae)
	a = m.M
	b = m.StepsLeft
	j = aP + z
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aQ == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	aR = Fn6388(m, j, ae)
	a = m.M
	b = m.StepsLeft
	A = aR + j
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aS != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	t = j
	goto f
K:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	t = af
	goto f
L:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
	t = j
	goto f
}
func Fn2138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var av, v, I, J, w, n, x, y, K, L, z, N, O, P, Q, R int32
	var S, aw, e, ax, o, ay, p, az, q, aA, A, g, T, U, V, W int32
	var B, X, Y, Z, C, aa, ab, aB, j, h, k, aC, ac, aD, f, ad int32
	var c, aE, aF, aG, aH, aI, aJ, D, r, aK, aL, aM, aN, aO, ae, aP int32
	var af, aQ, ag, ah, aR, ai, d, aS, s, aT, t, aU, aj, u, aV, E int32
	var i, ak, al, am, an, F, ao, ap, aq, G, ar, as, aW, l, H, aX int32
	var aY, aZ, a0, a1, a2, at, a3, a4, a5, au int32
	av = m.G0
	v = av - 16
	m.G0 = v
	I = 8565112
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if J == 0 {
		goto h
	}
	w = l1 + 1
	n = I
	x = 6
	y = J
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 0
	L = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if base.B2i32(x == K)|(base.B2i32(y != L)|base.B2i32(L == K)) != 0 {
		P = n
		Q = y
		goto j
	}
	z = 1
	N = n + z
	O = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if O != 0 {
		w = w + z
		n = N
		x = x - z
		y = O
		goto i
	}
	P = N
	Q = 0
j:
	R = P
	S = Q
k:
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if S-aw != 0 {
		f = l1
		goto f
	}
	e = l1 + 7
	if l4 == 0 {
		f = e
		goto f
	}
	if e&3 == 0 {
		g = e
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if ax == 0 {
		goto l
	}
	o = l1 + 8
	if o&3 == 0 {
		g = o
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ay == 0 {
		j = o
		goto c
	}
	p = l1 + 9
	if p&3 == 0 {
		g = p
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if az == 0 {
		j = p
		goto c
	}
	q = l1 + 10
	if q&3 == 0 {
		g = q
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aA == 0 {
		j = q
		goto c
	}
	A = l1 + 11
	if A&3 != 0 {
		j = A
		goto c
	}
	g = A
b:
	T = g - 5
	U = g - 4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = 4
	W = T + V
	B = U + V
	X = *(*int32)(unsafe.Add(b, uint32(B)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = B
		goto m
	}
	Z = W
	C = B
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = 1
	ab = Z + aa
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aB != 0 {
		Z = ab
		C = C + aa
		goto n
	}
	j = ab
c:
	h = j - e
o:
	m.StepsLeft = a - 1
	k = Fn4873(m, h&-8+24)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(k))) = 94489280513
	ac = k + 16
	if h != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l4))) = k
	aD = 0
	*(*uint8)(unsafe.Add(b, uint32(h+ac))) = uint8(aD)
	f = e
f:
	ad = 0
	m.StepsLeft = a - 1
	c = Fn4880(m, 1, 84)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(c)+52))
	m.StepsLeft = a - 1
	aG = Fn2061(m, f, aF&-1073741825, c)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	switch aG + 3 {
	case 0, 3:
		goto r
	default:
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	au = ad
s:
	m.G0 = v + 16
	m.StepsLeft = a
	return au
h:
	R = I
	S = 0
	goto k
l:
	h = 0
	goto o
a:
	m.StepsLeft = a
	return 0
p:
	base.MemoryCopy(m, ac, e, h)
	goto q
r:
	if l3&1024 != 0 {
		goto g
	}
	aJ = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+80)) = uint8(aJ)
	D = 0
	r = ad
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = *(*int32)(unsafe.Add(b, uint32(c)))
	if uint32(aK) <= uint32(r) {
		goto g
	}
	aL = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(b, uint32(aL+D)))
	m.StepsLeft = a - 1
	aN = Fn1385(m, aM, 0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto u
	}
v:
	D = D + 4
	r = r + 1
	goto t
g:
	m.StepsLeft = a - 1
	aR = Fn6393(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ai = Fn6381(m, f, 47, aR+1)
	b = m.M
	a = m.StepsLeft
	if ai != 0 {
		goto w
	}
	d = f
x:
	if d&3 == 0 {
		i = d
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aS == 0 {
		goto y
	}
	s = d + 1
	if s&3 == 0 {
		i = s
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aT == 0 {
		l = s
		goto e
	}
	t = d + 2
	if t&3 == 0 {
		i = t
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aU == 0 {
		l = t
		goto e
	}
	aj = 3
	u = d + aj
	if u&aj == 0 {
		i = u
		goto d
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aV == 0 {
		l = u
		goto e
	}
	E = d + 4
	if E&3 != 0 {
		l = E
		goto e
	}
	i = E
d:
	ak = i - 5
	al = i - 4
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 4
	an = ak + am
	F = al + am
	ao = *(*int32)(unsafe.Add(b, uint32(F)))
	ap = -2139062144
	if (16843008-ao|ao)&ap == ap {
		ak = an
		al = F
		goto z
	}
	aq = an
	G = F
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = 1
	as = aq + ar
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if aW != 0 {
		aq = as
		G = G + ar
		goto A
	}
	l = as
e:
	H = l - d
B:
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = H
	m.StepsLeft = a - 1
	aX = Fn4882(m, d, H)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = aX
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+52))
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = aZ | 1
	a0 = *(*int32)(unsafe.Add(b, uint32(c)))
	if a0 != 0 {
		goto C
	}
	at = f
D:
	m.StepsLeft = a - 1
	Fn2135(m, c, at, 1, v+12)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a4 = Fn3021(m, 9230304, c, 0, l2)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	au = a4
	goto s
u:
	ae = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if ae == 0 {
		goto E
	}
	ag = ae
F:
	ah = *(*int32)(unsafe.Add(b, uint32(c)+76))
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = ah + 1
	*(*int32)(unsafe.Add(b, uint32(ag+ah<<2))) = r
	goto v
E:
	aP = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	af = Fn4876(m, aP, 4, 0)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = af
	ag = af
	goto F
w:
	d = ai + 1
	goto x
y:
	H = 0
	goto B
C:
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a2 = *(*int32)(unsafe.Add(b, uint32(a1)))
	at = a2
	goto D
}
func Fn2279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, f, h, E, F, n, o, G, H, p, e, q, i, k, I, r int32
	var J, K, L, N, O, s, t, P, l, Q, R, u, v, w, S, T int32
	var g, x, U, b, y, V, z, d, A, B, W, C, D int32
	j = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if E != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q == 0 {
		g = j
		goto a
	}
	i = (q + 3) & -4
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	r = i + I
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(J) < uint32(r) {
		goto f
	}
	u = k
	v = r
g:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = v
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = S + (T - i)
a:
	x = 0
	if g == x {
		b = x
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U + 1
	b = g
b:
	if b == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y == 0 {
		goto c
	}
	base.MemoryFill(m, b, int32(0), y)
c:
	if b != 0 {
		goto h
	}
i:
	m.StepsLeft = c
	return
e:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F + 1
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n != 0 {
		goto j
	}
	p = 0
k:
	b = p
	goto b
j:
	o = n - 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(G+o<<2)))
	p = H
	goto k
f:
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if K == -1 {
		g = j
		goto a
	}
	m.StepsLeft = c - 1
	L = Fn2272(m, e, i)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = L
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t == 0 {
		g = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = s
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q + 1
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	u = l
	v = R + i
	goto g
l:
	m.StepsLeft = c
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V + 1
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto m
	}
	d = z
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if A == l2 {
		goto n
	}
	if uint32(A) < uint32(l2) {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D != 0 {
		d = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	m.StepsLeft = c
	return
n:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	m.StepsLeft = c
	return
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	goto r
o:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C != 0 {
		d = C
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	goto p
}
func Fn2282(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, k, G, q, v, l, h, n, H, I, J, w, x, K, L int32
	var o, N, g, d, c, i, y, z, O, P, Q, R, S, A, T, r int32
	var B, C, U, V, W, X, s, Y, t, Z, D, u, E, F, aa, p int32
	var ab, j int32
	_, _ = J, Q
	e = 0
	f = (l1 + 3) & -4
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if G == e {
		goto d
	}
	q = k + 4
	v = q
	l = e
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	if h != 0 {
		goto f
	}
	if l != 0 {
		goto g
	}
	o = 0
c:
	if o != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N + 1
		m.StepsLeft = b
		return o
	}
d:
	g = f + 4
	if g == 0 {
		j = e
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = i + g
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(z) < uint32(y) {
		goto h
	}
	u = c
	E = i
	F = y
i:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	p = aa + E
j:
	if p == 0 {
		j = e
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	j = p + 4
b:
	m.StepsLeft = b
	return j
f:
	n = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if f == n {
		goto k
	}
	J = base.B2i32(uint32(n) < uint32(f))
	if uint32(n) < uint32(f) {
		goto l
	}
	w = h
m:
	if uint32(n) < uint32(f) {
		goto n
	}
	x = 8
o:
	v = h + x
	l = w
	goto e
k:
	m.StepsLeft = b - 1
	H = Fn2280(m, k, h, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		o = H
		goto c
	}
a:
	m.StepsLeft = b
	return 0
l:
	w = l
	goto m
n:
	x = 4
	goto o
g:
	m.StepsLeft = b - 1
	K = Fn2280(m, k, l, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = K
	goto c
h:
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O == -1 {
		j = e
		goto b
	}
	if i == 0 {
		goto p
	}
	A = (z - i) & -4
	if 5 <= uint32(A) {
		goto q
	}
r:
	m.StepsLeft = b - 1
	s = Fn2272(m, d, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	if s == 0 {
		j = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = c
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z + 1
	D = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = t
	E = D
	F = D + g
	goto i
p:
	m.StepsLeft = b - 1
	Fn2275(m, d, c, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn2273(m, d, c, g)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	p = S
	goto j
q:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	r = 4
	B = A - r
	*(*int32)(unsafe.Add(a, uint32(T+i))) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn2279(m, C, C+r, B, U+V+r)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	goto r
}
func Fn2423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[44])))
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
func Fn2424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, f, n, b, y, z, A, B, h, c, o, p, q, i, C, r int32
	var D, j, d, k, s, t, u, v, w, l, x, E, e int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	b = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if g != 0 {
		goto c
	}
	if 0 <= b {
		e = b
		goto a
	}
	if uint32((b+1)&255) <= 161 {
		goto d
	}
e:
	if uint32(l2) <= uint32(n) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	h = b
	c = B
g:
	o = 255
	p = h & o
	q = c + 95
	if base.B2i32(p != 142)|base.B2i32(62 < uint32(q&o)) == 0 {
		goto h
	}
	if base.B2i32(p != 143)|base.B2i32(93 < uint32(q&255)) == 0 {
		goto i
	}
	j = h
	d = c
	k = 0
b:
	s = 255
	t = j&s - 161
	if base.B2i32(uint32((d+1)&s) < 162)|base.B2i32(93 < uint32(t)) == 0 {
		goto j
	}
	x = 2097151
	if base.I32_extend8_s(d) < 0 {
		e = x
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E - 1
	e = x
a:
	return e
c:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if z != 1 {
		h = g
		c = b
		goto g
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(A)
	j = g
	d = b
	k = 1
	goto b
d:
	if uint32((b+112)&255) < 254 {
		e = 2097151
		goto a
	}
	goto e
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	return 3145727
h:
	return c&255 + 65216
i:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(uint32(l2) <= uint32(i)) {
		r = 1
		*(*int32)(unsafe.Add(a, uint32(l1))) = i + r
		D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		j = c
		d = D
		k = r
		goto b
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(c)
	return 3145727
j:
	u = t*94 + d&255
	v = u - 161
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
	if k != 0 {
		goto k
	}
	w = 10771984
l:
	l = *(*int32)(unsafe.Add(a, uint32(w+v<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if l != 2097151 {
		e = l
		goto a
	}
m:
	return 2097151
k:
	if 7371 < uint32(u) {
		goto m
	}
	w = 10743136
	goto l
}
func Fn2670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, d, W, X, Y, k, Z, l, aa, ab, h, x, y, g, z, ac int32
	var ad, c, i, e, ae, af, ag, ah, ai, aj, ak, al, f, A, am, n int32
	var B, an, C, o, ao, p, D, ap, E, q, aq, r, F, ar, G, H int32
	var as, I, J, K, at, j, s, au, av, t, u, L, N, O, v, P int32
	var Q, R, S, T, aw, ax, ay, U, az, aA, aB, w, aC int32
	var aD, aE int64
	_ = aA
	V = m.G0
	d = V - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b - 1
	W = Fn2671(m, l0, l1, l2, l3, l5, 20, 1, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, 11291056)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[45])) = k
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, _consts[46])) = Z
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[47])) = l
	if k&65280 != 0 {
		goto k
	}
l:
	if k&255 == 0 {
		goto b
	}
	ab = m.G0
	h = ab - 16
	m.G0 = h
	x = 11295648
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = -1
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	if g == 0 {
		w = y
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z != 0 {
		goto n
	}
o:
	x = g + 32
	goto m
a:
	m.StepsLeft = b
	return 0
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
	goto l
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return W
c:
	m.G0 = h + 16
	if w != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4547(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	if ad&16 == 0 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+36))
	m.StepsLeft = b - 1
	aA = Fn4445(m, az, 8441550, 20, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
r:
	w = 0
	goto c
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ac != 1 {
		goto p
	}
	goto o
q:
	c = 8441550
	i = 20
	e = 5381
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 8 <= uint32(i) {
		goto t
	}
	switch i - 1 {
	case 0:
		goto u
	case 1:
		r = c
		F = e
		goto e
	case 2:
		goto v
	case 3:
		p = c
		D = e
		goto f
	case 4:
		goto w
	case 5:
		n = c
		B = e
		goto g
	case 6:
		goto x
	default:
		I = e
	}
y:
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+60))
	if K != 0 {
		goto z
	}
A:
	w = y
	goto c
t:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c+7))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = 33
	A = 8
	c = c + A
	i = i - A
	e = ae + (af+(ag+(ah+(ai+(aj+(ak+(al+e*f)*f)*f)*f)*f)*f)*f)*f
	goto s
h:
	as = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	I = as + G*33
	goto y
e:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	G = ar + F*33
	H = r + 1
	goto h
i:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	r = q + 1
	F = aq + E*33
	goto e
f:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	E = ap + D*33
	q = p + 1
	goto i
j:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	D = ao + C*33
	goto f
g:
	an = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	C = an + B*33
	o = n + 1
	goto j
x:
	am = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	n = c + 1
	B = am + e*33
	goto g
u:
	G = e
	H = c
	goto h
v:
	E = e
	q = c
	goto i
w:
	C = e
	o = c
	goto j
z:
	at = *(*int32)(unsafe.Add(a, uint32(J)+80))
	j = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+at)))
	au = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if au != I|-2147483648 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if av != 20 {
		goto d
	}
	t = s + 16
	u = 8441550
	L = 20
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N == O {
		goto D
	}
	Q = N - O
E:
	if Q != 0 {
		goto d
	}
	R = g + j<<2
	S = R + 48
	aD = *(*int64)(unsafe.Add(a, uint32(S)))
	T = R + 56
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(h))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = ax
	*(*int64)(unsafe.Add(a, uint32(S))) = aE
	m.StepsLeft = b - 1
	Fn4547(m, h)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto r
d:
	U = j + 4
	if K<<2 != U {
		j = U
		goto B
	}
	goto A
D:
	v = 1
	P = L - v
	if P != 0 {
		t = t + v
		u = u + v
		L = P
		goto C
	}
	Q = 0
	goto E
}
func Fn2684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, F, c, G, H, j, I, J, K, L, N, O, s, t, u, v int32
	var w, f, k, e, l, n, o, x, y, P, g, p, z, Q, R, q int32
	var S, T, U, h, r, A, B, C, V, W, D, E, X, d int32
	_, _ = G, K
	i = 0
	F = m.G0
	c = F - 528
	m.G0 = c
	m.StepsLeft = a - 1
	G = Fn3033(m, l0, 8593355, 6)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = c + 16
	m.StepsLeft = a - 1
	I = Fn2683(m, l0, j)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 229 {
		goto e
	}
	h = c + 16 | 5
	r = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(h-1))))
	if A != 124 {
		goto g
	}
	B = r + 1
	if B == 3 {
		goto h
	}
	C = B
i:
	h = h + 1
	r = C
	goto f
a:
	m.StepsLeft = a
	return 0
b:
	m.G0 = c + 528
	m.StepsLeft = a
	return d & 65535
c:
	d = 0
	goto b
d:
	X = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if X == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = D
	d = E
	goto b
e:
	m.StepsLeft = a - 1
	K = Fn3033(m, l0, 8593362, 6)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn2683(m, l0, j)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 227 {
		d = i
		goto b
	}
	s = j | 3
	t = s
	u = s
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	w = u + v
	f = t + v
	k = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if k == 0 {
		goto k
	}
	if uint32((k-58)&255) < 246 {
		t = f
		u = w
		goto j
	}
k:
	if k == 0 {
		d = i
		goto b
	}
	e = f
	l = i
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l != 4 {
		goto m
	}
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(e-1))) = uint8(g)
	p = e - w
	if 16 < uint32(p) {
		d = g
		goto b
	}
	if p != 0 {
		goto n
	}
o:
	z = c + 12
	m.StepsLeft = a - 1
	Q = Fn6376(m, e, z, 10)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if q == 0 {
		d = g
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if S != 44 {
		d = g
		goto b
	}
	m.StepsLeft = a - 1
	T = Fn6376(m, q+1, z, 10)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = l1
	E = T + Q<<8
	goto d
m:
	n = e
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = n + 1
	x = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if uint32((x-48)&255) < 10 {
		n = o
		goto p
	}
	if x != 44 {
		goto c
	}
	y = 1
	P = 46
	*(*uint8)(unsafe.Add(b, uint32(o-y))) = uint8(P)
	e = o
	l = l + y
	goto l
n:
	base.MemoryCopy(m, l1, f, p)
	goto o
h:
	m.StepsLeft = a - 1
	V = Fn6376(m, h, c+12, 10)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	D = 0
	E = V
	goto d
g:
	if A != 0 {
		C = r
		goto i
	}
	goto c
	goto c
}
func Fn2786(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, G, e, u, H, v, I, r, J, K, w, x, L, y, z, A int32
	var B, N, s, O, C, c, l, n, f, D, d, o, P, t, g, Q int32
	var p, h, i, j, E, R, k, S, F, T int32
	q = 0
	G = m.G0
	e = G - 16
	m.G0 = e
	u = 1
	H = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if H != u {
		goto d
	}
	r = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if J == 6 {
		goto e
	}
	w = 1
	m.StepsLeft = a - 1
	x = Fn678(m, r, w)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if x != 0 {
		s = x
		goto c
	}
	y = 9
	z = w
	A = r
	B = 4
f:
	m.StepsLeft = a - 1
	Fn661(m, y, z, 0, B, A)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
g:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	O = *(*int32)(unsafe.Add(b, uint32(s)+12))
	C = 0
	c = C
	l = -1
	n = C
	f = q
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint32(n) < uint32(O))&base.B2i32(uint32(c) < 4) == 0 {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(n+(s+16)))))
	if uint32(t-97) < 26 {
		goto j
	}
	g = t
k:
	if 25 < uint32(g-65) {
		h = c
		i = l
		j = f
		goto a
	}
	if c == 0 {
		goto l
	}
	p = int32(*(*int8)(unsafe.Add(b, uint32(g)+uint32(_consts[48]))))
	if l == p {
		h = c
		i = l
		j = f
		goto a
	}
	if p == 0 {
		goto m
	}
	*(*uint8)(unsafe.Add(b, uint32(e+11+c))) = uint8(p)
	h = c + 1
	i = p
	j = f
a:
	c = h
	l = i
	n = n + 1
	f = j
	goto h
d:
	v = 1
	m.StepsLeft = a - 1
	Fn660(m, v, v)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		y = u
		z = q
		A = q
		B = 0
		goto f
	}
b:
	m.StepsLeft = a
	return
e:
	K = *(*int32)(unsafe.Add(b, uint32(r)))
	s = K
	goto c
n:
	E = e + 11
	R = 0
	*(*uint8)(unsafe.Add(b, uint32(E+d))) = uint8(R)
	m.StepsLeft = a - 1
	k = Fn4873(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(k))) = 94489280513
	F = k + 16
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	T = 0
	*(*uint8)(unsafe.Add(b, uint32(d+F))) = uint8(T)
	goto g
i:
	*(*uint8)(unsafe.Add(b, uint32(e)+11)) = uint8(f)
	D = 4
	if uint32(c) <= uint32(D) {
		goto q
	}
	d = c
r:
	o = c
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == d {
		goto n
	}
	P = 48
	*(*uint8)(unsafe.Add(b, uint32(e+11+o))) = uint8(P)
	o = o + 1
	goto s
q:
	d = D
	goto r
j:
	g = t & 95
	goto k
l:
	Q = int32(*(*int8)(unsafe.Add(b, uint32(g)+uint32(_consts[48]))))
	h = 1
	i = Q
	j = g
	goto a
m:
	h = c
	i = 0
	j = f
	goto a
o:
	base.MemoryCopy(m, F, E, d)
	goto p
}
func Fn2795(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, f, v, g, h, w, x, d, y, z, A, B, i, j, k int32
	var l, n, o, p, C, c, D, E, F, G, H, I, J, K, L, N int32
	var O, q, P, Q, r, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, s, ae, t, af, ag int32
	e = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != e {
		goto d
	}
	h = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 9 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, _consts[18]))
	if i != 0 {
		goto g
	}
	j = 9
h:
	if i != 0 {
		goto i
	}
	k = 14
j:
	l = k
	n = j
	o = h
	p = 1
k:
	m.StepsLeft = b - 1
	Fn661(m, n, p, 0, l, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	D = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn3032(m, c, 11, 0, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto l
	}
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if O != 0 {
		goto n
	}
o:
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if r != 0 {
		goto p
	}
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	m.StepsLeft = b - 1
	Fn715(m, l1, 8482890, 11, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn715(m, l1, 8492333, 4, c+66)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+116))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8423845, 12, Y-Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if ac != 0 {
		goto r
	}
	s = 1
s:
	m.StepsLeft = b - 1
	Fn712(m, l1, 8489929, 8, base.B2i32(s == 0))
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if t != 0 {
		goto t
	}
c:
	m.StepsLeft = b - 1
	Fn2956(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	f = 1
	m.StepsLeft = b - 1
	Fn660(m, f, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		g = 0
		l = g
		n = e
		o = 0
		p = g
		goto k
	}
a:
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[42]))
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == y {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[43]))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == A {
		goto b
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
g:
	j = 1
	goto h
i:
	k = 0
	goto j
l:
	m.StepsLeft = b - 1
	Fn712(m, l1, 8399123, 9, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn712(m, l1, 8510244, 7, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn3031(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn712(m, l1, 8474573, 3, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto m
n:
	q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
	m.StepsLeft = b - 1
	Fn717(m, l1, 8519983, 12, c+48)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
p:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	Fn715(m, l1, 8482836, 12, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto q
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	s = ad & 1
	goto s
t:
	m.StepsLeft = b - 1
	Fn715(m, l1, 8466992, 3, t)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2857(m *base.Module, l0 int32, l1 int32) {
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
	U = Fn4453(m, T, q, c)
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
	J = Fn4406(m)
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
	Fn2857(m, L, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	P = Fn4437(m, O, f, c)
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
	h = Fn4873(m, g&-8+24)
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
	F = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[25])))
	j = F
	k = n
	goto c
l:
	D = *(*int32)(unsafe.Add(a, _consts[23]))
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
	Fn717(m, l1, f+16, R, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2864(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, O, c, P, z, Q, j, A, R, S, k, B, C, T, U, V int32
	var l, n, o, p, q, W, X, e, r, Y, Z, s, aa, ab, ac, t int32
	var d, f, ad, D, E, u, v, F, G, ae, af, H, h, I, i, J int32
	var ag, ah, K, g, L, ai, aj, w, x, N, ak, al, am int32
	var an, ao int64
	y = 0
	O = m.G0
	c = O - 96
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	if P != 2 {
		goto j
	}
	A = l0 + 48
	m.StepsLeft = b - 1
	R = Fn696(m, A, c+32, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn697(m, c+12)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U == 7 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = 6
	n = 2
	o = l0 - -64
	p = V
	q = 9
g:
	m.StepsLeft = b - 1
	Fn661(m, q, n, p, l, o)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	m.G0 = c + 96
	m.StepsLeft = b
	return
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 80
	e = l0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if Y == 8 {
		goto n
	}
	if r != 0 {
		t = r
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if s != 0 {
		goto o
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+32))
	e = ac
	goto m
j:
	z = 2
	m.StepsLeft = b - 1
	Fn660(m, z, z)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		j = 0
		l = j
		n = j
		o = j
		p = y
		q = 1
		goto g
	}
a:
	m.StepsLeft = b
	return
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto q
	}
	B = 12
r:
	if k != 0 {
		goto s
	}
	C = 9
t:
	l = B
	n = 1
	o = A
	p = k
	q = C
	goto g
q:
	B = 0
	goto r
s:
	C = 2
	goto t
b:
	m.StepsLeft = b - 1
	ag = Fn3105(m, c+32, c+12)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if K == 0 {
		goto d
	}
	if K != 10 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+80))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == 1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L - 1
	w = *(*int32)(unsafe.Add(a, uint32(c)+80))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	N = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = N
	ak = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = x
	if N&65280 == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
c:
	am = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	ao = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ao
	goto d
i:
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		goto b
	}
	if d != f {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	goto b
h:
	d = 0
	goto i
x:
	d = t
	goto i
e:
	goto x
n:
	Z = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = Z
	goto e
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aa != 1 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ab != 0 {
		t = 0
		goto e
	}
	goto p
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ad&1 != 0 {
		goto y
	}
	H = d
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(h == f)
	if h == f {
		i = I
		goto f
	}
	if h != 0 {
		H = h
		goto z
	}
	i = I
f:
	J = i
A:
	if J == 0 {
		goto b
	}
	goto w
y:
	D = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if D == 0 {
		goto B
	}
	E = D + 1
	u = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = E - 1
	F = 0
	G = base.B2i32(v != F)
	if v == F {
		i = G
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+288))
	af = *(*int32)(unsafe.Add(a, uint32(ae+u)))
	if af != f {
		E = v
		u = u + 4
		goto C
	}
	i = G
	goto f
B:
	J = 0
	goto A
u:
	an = *(*int64)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = an
	m.StepsLeft = b - 1
	Fn4869(m, g)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2890(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aL, f, aM, S, aN, k, aO, T, U, aP, V, d, W, aQ, l int32
	var aR, n, aS, o, aT, p, aU, C, g, X, Y, Z, aa, D, ab, ac int32
	var ad, E, ae, af, aV, i, ag, c, q, aW, ah, ai, aX, aj, e, ak int32
	var aY, r, aZ, s, a0, t, a1, u, a2, F, h, al, am, an, ao, G int32
	var ap, aq, ar, H, as, at, a3, j, au, I, J, av, a4, a5, K, L int32
	var a6, aw, N, ax, v, w, a7, ay, a8, a9, az, O, aA, P, aB, Q int32
	var ba, bb, R, bc, aC, aD, aE, aF, aG, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, aH, bn, aI, aJ, aK, x, y, z, A, bo int32
	_, _, _ = a4, bj, bl
	B = 0
	aL = m.G0
	f = aL - 32
	m.G0 = f
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aM != 2 {
		goto n
	}
	k = l0 + 48
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aO != 6 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V != 0 {
		d = V
		goto h
	}
	c = 0
p:
	q = l0 - -64
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aW != 6 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if aj != 0 {
		e = aj
		goto i
	}
	I = 0
r:
	J = *(*int32)(unsafe.Add(a, _consts[49]))
	if J == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av == 0 {
		goto t
	}
	K = av
u:
	L = *(*int32)(unsafe.Add(a, uint32(J)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(L+(a6|K)<<2)))
	if aw == -1 {
		goto j
	}
	N = aw + L
	ax = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if ax == c {
		P = N
		goto k
	}
	v = N
	w = ax
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(a7 != K) != 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ay != a8 {
		goto l
	}
	m.StepsLeft = b - 1
	a9 = Fn6380(m, w+16, c+16, ay)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		P = v
		goto k
	}
l:
	az = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if az == -1 {
		goto j
	}
	O = az + L
	aA = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aA != c {
		v = O
		w = aA
		goto v
	}
	P = O
k:
	aB = P
w:
	if aB == 0 {
		goto x
	}
	Q = I + 16
	m.StepsLeft = b - 1
	ba = Fn1387(m, Q)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto y
	}
	R = c + 16
	m.StepsLeft = b - 1
	bc = Fn6259(m, R, Q)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	bh = Fn3003(m, R, Q, 1024, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	bj = Fn6256(m, R)
	a = m.M
	b = m.StepsLeft
B:
	bk = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	bl = Fn4459(m, bk, c)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aI = 3
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aI
b:
	m.G0 = f + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn661(m, A, y, 0, z, x)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
n:
	S = 2
	m.StepsLeft = b - 1
	Fn660(m, S, S)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		x = B
		y = B
		z = B
		A = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
m:
	x = aJ
	y = aK
	z = 16
	A = 9
	goto c
h:
	W = 16
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = d + W
	if l&3 == 0 {
		g = l
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aR == 0 {
		goto D
	}
	n = d + 17
	if n&3 == 0 {
		g = n
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aS == 0 {
		i = n
		goto e
	}
	o = d + 18
	if o&3 == 0 {
		g = o
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aT == 0 {
		i = o
		goto e
	}
	p = d + 19
	if p&3 == 0 {
		g = p
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aU == 0 {
		i = p
		goto e
	}
	C = d + 20
	if C&3 != 0 {
		i = C
		goto e
	}
	g = C
d:
	X = g - 5
	Y = g - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 4
	aa = X + Z
	D = Y + Z
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = D
		goto E
	}
	ad = aa
	E = D
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	af = ad + ae
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aV != 0 {
		ad = af
		E = E + ae
		goto F
	}
	i = af
e:
	ag = i - l
G:
	if aQ == ag {
		c = d
		goto p
	}
	x = k
	y = 1
	z = W
	A = 9
	goto c
o:
	T = 1
	m.StepsLeft = b - 1
	U = Fn678(m, k, T)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if U != 0 {
		d = U
		goto h
	}
	aJ = k
	aK = T
	goto m
D:
	ag = 0
	goto G
i:
	ak = 16
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = e + ak
	if r&3 == 0 {
		h = r
		goto f
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aZ == 0 {
		goto H
	}
	s = e + 17
	if s&3 == 0 {
		h = s
		goto f
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a0 == 0 {
		j = s
		goto g
	}
	t = e + 18
	if t&3 == 0 {
		h = t
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a1 == 0 {
		j = t
		goto g
	}
	u = e + 19
	if u&3 == 0 {
		h = u
		goto f
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a2 == 0 {
		j = u
		goto g
	}
	F = e + 20
	if F&3 != 0 {
		j = F
		goto g
	}
	h = F
f:
	al = h - 5
	am = h - 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 4
	ao = al + an
	G = am + an
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	aq = -2139062144
	if (16843008-ap|ap)&aq == aq {
		al = ao
		am = G
		goto I
	}
	ar = ao
	H = G
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	at = ar + as
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a3 != 0 {
		ar = at
		H = H + as
		goto J
	}
	j = at
g:
	au = j - r
K:
	if aY == au {
		I = e
		goto r
	}
	x = q
	y = 2
	z = ak
	A = 9
	goto c
q:
	ah = 2
	m.StepsLeft = b - 1
	ai = Fn678(m, q, ah)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if ai == 0 {
		aJ = q
		aK = ah
		goto m
	}
	e = ai
	goto i
H:
	au = 0
	goto K
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	m.StepsLeft = b - 1
	a4 = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = a5
	goto u
j:
	aB = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	aH = 2
	m.StepsLeft = b - 1
	Fn6150(m, 0, aH, 8575810, f+16)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aI = aH
	goto C
z:
	*(*int32)(unsafe.Add(a, _consts[50])) = 52
	aC = *(*int32)(unsafe.Add(a, _consts[50]))
	aD = *(*int32)(unsafe.Add(a, _consts[51]))
	if aD == 0 {
		goto L
	}
	aF = aD
M:
	if uint32(aC) <= 76 {
		goto N
	}
	aG = 0
O:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[52]))))
	be = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	m.StepsLeft = b - 1
	bf = Fn6301(m, bd+10453308, be)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8432873, f)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto B
L:
	aE = 28076628
	*(*int32)(unsafe.Add(a, _consts[51])) = aE
	aF = aE
	goto M
N:
	aG = aC
	goto O
}
func Fn2891(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Z, c, o, C, aa, i, ab, D, E, ac, F, d, G, ad, j int32
	var ae, k, af, l, ag, n, ah, p, f, H, I, J, K, q, L, N int32
	var O, r, P, Q, ai, g, R, e, S, aj, T, U, V, ak, s, t int32
	var al, am, W, an, ao, u, v, w, x, y, z, A, ap, aq, ar, as int32
	var X, B, Y, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	h = 0
	Z = m.G0
	c = Z - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-4) <= 4294967292 {
		goto m
	}
	i = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab != 6 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F != 0 {
		d = F
		goto e
	}
	e = 0
o:
	S = 1
	if o == S {
		goto p
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aj - 2 {
	case 0:
		goto q
	case 1:
		s = S
		goto f
	default:
	}
	T = 2
	U = l0 - -64
	m.StepsLeft = b - 1
	V = Fn682(m, U, T)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if V == 2 {
		goto r
	}
	s = base.B2i32(V != 0)
f:
	if o != 3 {
		goto d
	}
	t = l0 + 80
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if al == 4 {
		goto s
	}
	W = 3
	m.StepsLeft = b - 1
	an = Fn685(m, t, c+44, W)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto d
	}
	u = 0
	v = t
	w = W
g:
	x = 9
	y = u
	z = v
	A = w
h:
	m.StepsLeft = b - 1
	Fn661(m, x, A, 0, y, z)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
i:
	m.G0 = c + 48
	m.StepsLeft = b
	return
j:
	B = c + 4
	Y = 0
	base.MemoryFill(m, B, Y, int32(40))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if at&64 == Y {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = e
	m.StepsLeft = b - 1
	av = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	ax = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	ay = Fn1399(m, B, 0, ax, X, l1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == -1 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn545(m, c+4)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto i
k:
	X = 1148
	goto j
x:
	if s == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 0
	X = 1147
	goto j
l:
	m.StepsLeft = b - 1
	Fn673(m, 1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto i
d:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ar != 0 {
		goto x
	}
	goto l
p:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aq == 0 {
		goto l
	}
	goto k
m:
	C = 1
	m.StepsLeft = b - 1
	Fn660(m, C, 3)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		x = C
		y = h
		z = h
		A = h
		goto h
	}
a:
	m.StepsLeft = b
	return
e:
	G = 16
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = d + G
	if j&3 == 0 {
		f = j
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		goto y
	}
	k = d + 17
	if k&3 == 0 {
		f = k
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if af == 0 {
		g = k
		goto c
	}
	l = d + 18
	if l&3 == 0 {
		f = l
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ag == 0 {
		g = l
		goto c
	}
	n = d + 19
	if n&3 == 0 {
		f = n
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ah == 0 {
		g = n
		goto c
	}
	p = d + 20
	if p&3 != 0 {
		g = p
		goto c
	}
	f = p
b:
	H = f - 5
	I = f - 4
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	K = H + J
	q = I + J
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = q
		goto z
	}
	O = K
	r = q
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	Q = O + P
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ai != 0 {
		O = Q
		r = r + P
		goto A
	}
	g = Q
c:
	R = g - j
B:
	if ad == R {
		e = d
		goto o
	}
	u = G
	v = i
	w = 1
	goto g
n:
	D = 1
	m.StepsLeft = b - 1
	E = Fn678(m, i, D)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if E != 0 {
		d = E
		goto e
	}
	u = 16
	v = i
	w = D
	goto g
y:
	R = 0
	goto B
q:
	s = 0
	goto f
r:
	x = 9
	y = T
	z = U
	A = 2
	goto h
s:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = am
	goto d
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
	goto u
v:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4465(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto w
}
func Fn2900(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, an, d, ao, E, ap, j, aq, F, G, ar, H, c, I, as, k int32
	var at, l, au, n, av, o, aw, r, e, J, K, L, N, s, O, P int32
	var Q, t, R, S, ax, f, T, U, u, ay, az, V, aA, aB, v, w int32
	var x, W, X, Y, Z, aC, g, aa, p, aD, ab, y, h, z, i, A int32
	var ac, aE, aF, B, ad, ae, af, C, D, aG, aH, aI, aJ, aK, aL, ag int32
	var aM, aN, ah, aO, ai, aj, ak, al, am, aP, aQ, aR, aS int32
	q = 0
	an = m.G0
	d = an - 16
	m.G0 = d
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ao != 2 {
		goto j
	}
	j = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aq != 6 {
		goto k
	}
	H = *(*int32)(unsafe.Add(b, uint32(j)))
	if H != 0 {
		c = H
		goto e
	}
	U = 0
l:
	u = l0 - -64
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if ay == 4 {
		goto m
	}
	V = 2
	m.StepsLeft = a - 1
	aA = Fn685(m, u, d+12, V)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto f
	}
	v = u
	w = V
	x = 0
g:
	W = v
	X = w
	Y = x
	Z = 9
n:
	m.StepsLeft = a - 1
	Fn661(m, Z, X, 0, Y, W)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
f:
	g = U + 16
	aa = 0
	m.StepsLeft = a - 1
	p = Fn3058(m, g, aa, aa)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if p == 11198096 {
		goto o
	}
	if p == 0 {
		goto h
	}
p:
	aL = *(*int32)(unsafe.Add(b, uint32(p)))
	ag = *(*int32)(unsafe.Add(b, uint32(aL)+40))
	if ag == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	aM = m.T0[ag].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, g, 6, d+12, 0)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
j:
	E = 2
	m.StepsLeft = a - 1
	Fn660(m, E, E)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		W = q
		X = q
		Y = q
		Z = 1
		goto n
	}
a:
	m.StepsLeft = a
	return
e:
	I = 16
	as = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = c + I
	if k&3 == 0 {
		e = k
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if at == 0 {
		goto r
	}
	l = c + 17
	if l&3 == 0 {
		e = l
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if au == 0 {
		f = l
		goto d
	}
	n = c + 18
	if n&3 == 0 {
		e = n
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if av == 0 {
		f = n
		goto d
	}
	o = c + 19
	if o&3 == 0 {
		e = o
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aw == 0 {
		f = o
		goto d
	}
	r = c + 20
	if r&3 != 0 {
		f = r
		goto d
	}
	e = r
c:
	J = e - 5
	K = e - 4
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 4
	N = J + L
	s = K + L
	O = *(*int32)(unsafe.Add(b, uint32(s)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = s
		goto s
	}
	Q = N
	t = s
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 1
	S = Q + R
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if ax != 0 {
		Q = S
		t = t + R
		goto t
	}
	f = S
d:
	T = f - k
u:
	if as == T {
		U = c
		goto l
	}
	v = j
	w = 1
	x = I
	goto g
k:
	F = 1
	m.StepsLeft = a - 1
	G = Fn678(m, j, F)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if G != 0 {
		c = G
		goto e
	}
	v = j
	w = F
	x = 16
	goto g
r:
	T = 0
	goto u
m:
	az = *(*int32)(unsafe.Add(b, uint32(u)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = az
	goto f
v:
	*(*int32)(unsafe.Add(b, _consts[50])) = 52
	ai = *(*int32)(unsafe.Add(b, _consts[50]))
	aj = *(*int32)(unsafe.Add(b, _consts[51]))
	if aj == 0 {
		goto w
	}
	al = aj
x:
	if uint32(ai) <= 76 {
		goto y
	}
	am = 0
z:
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(am<<1)+uint32(_consts[52]))))
	aQ = *(*int32)(unsafe.Add(b, uint32(al)+20))
	m.StepsLeft = a - 1
	aR = Fn6301(m, aP+10453308, aQ)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = aR
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8432873, d)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
h:
	ah = 0
	m.StepsLeft = a - 1
	Fn6150(m, ah, 2, 8461649, ah)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
o:
	ab = int32(*(*uint8)(unsafe.Add(b, _consts[54])))
	if ab != 0 {
		goto A
	}
	af = g
B:
	C = af
	D = 0
i:
	m.StepsLeft = a - 1
	aG = Fn6299(m, D)
	b = m.M
	a = m.StepsLeft
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	m.StepsLeft = a - 1
	aI = Fn6299(m, aH)
	b = m.M
	a = m.StepsLeft
	if aG-aI == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	aJ = Fn1387(m, g)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
A:
	y = 8565105
	h = g
	z = 6
	i = ab
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	ac = 0
	if base.B2i32(A == ac)|base.B2i32(z == ac) != 0 {
		C = h
		D = i
		goto i
	}
	if i != A {
		goto D
	}
E:
	B = 1
	ad = h + B
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if ae != 0 {
		y = y + B
		h = ad
		z = z - B
		i = ae
		goto C
	}
	af = ad
	goto B
D:
	m.StepsLeft = a - 1
	aE = Fn6299(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aF = Fn6299(m, A)
	b = m.M
	a = m.StepsLeft
	if aE != aF {
		C = h
		D = i
		goto i
	}
	goto E
q:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
w:
	ak = 28076628
	*(*int32)(unsafe.Add(b, _consts[51])) = ak
	al = ak
	goto x
y:
	am = ai
	goto z
}
func Fn2955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, d, u, v, w, l, x, y, n, z, A, B, C, D, E int32
	var F, G, H, I, J, g, K, L, N, O, P, Q, o, p, R, S int32
	var q, T, U, V, h, W, e, X, Y, r, Z, aa, ab, s, ac, f int32
	var ad, ae, i, af, ag, j, ah, ai, k, aj, ak int32
	_ = A
	t = m.G0
	c = t - 80
	m.G0 = c
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	if l0 == 0 {
		goto d
	}
	o = 8461762
	p = 8440175
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	S = Fn6393(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	q = Fn4402(m, R, o, S)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	U = Fn6393(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	V = Fn4402(m, T, p, U)
	a = m.M
	b = m.StepsLeft
	h = V
i:
	if h == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2952(m, c+32, l1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	m.StepsLeft = b - 1
	X = Fn753(m, h, e, e, e, c+56, c+52)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if ac&4 == 0 {
		j = s
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+56))
	base.MemoryCopy(m, f, ae, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if af&64 != 0 {
		j = f
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
	j = f
e:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	k = 0
	m.StepsLeft = b - 1
	Fn3107(m, j, ah, ai, k, 1, c+32, k, k)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn4547(m, c+32)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	m.G0 = c + 80
	m.StepsLeft = b
	return
g:
	if l3 == 0 {
		goto b
	}
	n = c + 56
	z = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	A = Fn707(m, n, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[55]))
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn774(m, C, D, 8491580, 7, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[55]))
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn773(m, G, H, 8492997, 4, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = c + 32
	m.StepsLeft = b - 1
	Fn2952(m, g, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[55]))
	N = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn769(m, L, N, 8418480, 6, g)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn521(m, n)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
f:
	d = l1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	l = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w + l
	m.StepsLeft = b - 1
	Fn6150(m, v, u, 8432873, c+l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(d)+24))
		d = y
		goto k
	}
a:
	m.StepsLeft = b
	return
h:
	h = 0
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if r == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn4373(m, 8432474, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn4827(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2965(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, a5, c, a6, u, ah, v, w, x, n, ai, y, z, A, a7, o int32
	var a8, p, a9, aj, q, ba, B, i, ak, al, am, an, C, ao, ap, aq int32
	var D, ar, as, bb, k, r, at, d, E, l, e, au, bc, bd, be, bf int32
	var bg, bh, bi, bj, f, av, j, bk, aw, F, bl, ax, G, bm, ay, H int32
	var bn, az, I, bo, aA, J, bp, aB, aC, bq, K, aD, br, aE, aF, s int32
	var bs, L, bt, bu, N, aG, aH, g, bv, aI, aJ, aK, O, aL, P, Q int32
	var R, bw, bx, by, aM, aN, S, aO, T, aP, aQ, h, bz, bA, aR, aS int32
	var aT, U, aU, V, W, bB, bC, bD, bE, bF, bG, aV, X, aW, Y, aX int32
	var aY, aZ, bH, bI, bJ, bK, bL, a0, Z, a1, a2, aa, ab, ac, t, a3 int32
	var ad, ae, bM, bN, bO, af, a4, bP, bQ, bR int32
	_, _ = bE, bG
	ag = 0
	a5 = m.G0
	c = a5 - 288
	m.G0 = c
	a6 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a6 != 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if base.B2i32(u == 0)|base.B2i32(u != ah) != 0 {
		y = u
		z = ah
		goto g
	}
	v = l0 + 1
	w = 8520935
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if n == 0 {
		y = n
		z = x
		goto g
	}
	ai = 1
	if n == x {
		v = v + ai
		w = w + ai
		goto q
	}
	y = n
	z = x
g:
	if y-z == 0 {
		af = 8498491
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[57]))
	if A == 0 {
		goto h
	}
	if l0&3 == 0 {
		i = l0
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a7 == 0 {
		goto r
	}
	o = l0 + 1
	if o&3 == 0 {
		i = o
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a8 == 0 {
		k = o
		goto c
	}
	p = l0 + 2
	if p&3 == 0 {
		i = p
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a9 == 0 {
		k = p
		goto c
	}
	aj = 3
	q = l0 + aj
	if q&aj == 0 {
		i = q
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ba == 0 {
		k = q
		goto c
	}
	B = l0 + 4
	if B&3 != 0 {
		k = B
		goto c
	}
	i = B
b:
	ak = i - 5
	al = i - 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 4
	an = ak + am
	C = al + am
	ao = *(*int32)(unsafe.Add(a, uint32(C)))
	ap = -2139062144
	if (16843008-ao|ao)&ap == ap {
		ak = an
		al = C
		goto s
	}
	aq = an
	D = C
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1
	as = aq + ar
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bb != 0 {
		aq = as
		D = D + ar
		goto t
	}
	k = as
c:
	r = k - l0
u:
	at = 0
	d = 5381
	E = at
	l = at
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = l0 + E
	au = r + l
	if 8 <= uint32(au) {
		goto w
	}
	j = l0 - l
	switch au - 1 {
	case 0:
		goto x
	case 1:
		aA = d
		J = j
		goto i
	case 2:
		goto y
	case 3:
		ay = d
		H = j
		goto j
	case 4:
		goto z
	case 5:
		aw = d
		F = j
		goto k
	case 6:
		goto A
	default:
		K = d
	}
B:
	aD = *(*int32)(unsafe.Add(a, uint32(A)+16))
	br = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aE = aD + (br|K)<<2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == -1 {
		goto D
	}
	s = aF + aD
	bs = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bs != K|-2147483648 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if L == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bt != r {
		goto f
	}
	m.StepsLeft = b - 1
	bu = Fn6380(m, L+16, l0, r)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		N = s
		goto l
	}
f:
	aE = s + 12
	goto C
d:
	m.G0 = c + 288
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	a4 = 0
	m.StepsLeft = b - 1
	bP = Fn4348(m, a4, 8431525, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2958(m, l0, l1, a4, 2, 1, 21, bP)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto d
h:
	bL = *(*int32)(unsafe.Add(a, _consts[58]))
	a0 = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if base.B2i32(Z == 0)|base.B2i32(Z != a1) != 0 {
		ad = Z
		ae = a1
		goto m
	}
	a2 = 1
	aa = l0 + a2
	ab = a0 + a2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if t == 0 {
		ad = t
		ae = ac
		goto m
	}
	a3 = 1
	if t == ac {
		aa = aa + a3
		ab = ab + a3
		goto E
	}
	ad = t
	ae = ac
m:
	if ad-ae != 0 {
		af = 8509141
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	bN = Fn808(m, bM, c+32, 256)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	af = bN
	goto e
r:
	r = 0
	goto u
F:
	if N == 0 {
		goto h
	}
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if aG != 0 {
		goto G
	}
	aH = 1
H:
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aI = bv - 1
	aJ = c + 32
	if aJ != 0 {
		goto I
	}
	aK = g + 24
J:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = O
	if O != 0 {
		goto K
	}
	aL = 0
L:
	P = aL
	Q = ag
	R = ag
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	h = Fn4873(m, Q+1)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bA)
	if aG != 0 {
		goto O
	}
	aR = 8593619
P:
	aS = c + 32
	if aS != 0 {
		goto Q
	}
	aT = g + 24
R:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = U
	if U != 0 {
		goto S
	}
	aU = 0
T:
	V = aU
	W = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	aZ = 0
	m.StepsLeft = b - 1
	bH = Fn4348(m, aZ, 8431525, c+16)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2958(m, l0, l1, aZ, 2, 1, 21, bH)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto d
w:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
	bd = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
	be = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
	bf = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
	bg = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	bh = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	bi = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	bj = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	f = 33
	av = 8
	d = bc + (bd+(be+(bf+(bg+(bh+(bi+(bj+d*f)*f)*f)*f)*f)*f)*f)*f
	E = E + av
	l = l - av
	goto v
n:
	bq = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	K = bq + aB*33
	goto B
i:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	aB = bp + aA*33
	aC = J + 1
	goto n
o:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	aA = bo + az*33
	J = I + 1
	goto i
j:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	az = bn + ay*33
	I = H + 1
	goto o
p:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ay = bm + ax*33
	H = G + 1
	goto j
k:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	ax = bl + aw*33
	G = F + 1
	goto p
A:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	aw = bk + d*33
	F = l0 - l + 1
	goto k
x:
	aB = d
	aC = j
	goto n
y:
	az = d
	I = j
	goto o
z:
	ax = d
	G = j
	goto p
l:
	goto F
D:
	N = 0
	goto l
G:
	aH = 7
	goto H
I:
	aK = aJ
	goto J
K:
	aL = O + 8
	goto L
N:
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if uint32(R) < uint32(aI) {
		goto W
	}
	aM = 0
X:
	aN = c + 32
	if aN != 0 {
		goto Y
	}
	S = g + 24
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	if aO == 0 {
		goto aa
	}
	T = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto ab
	}
	aP = 0
ac:
	aQ = aP
ad:
	P = aQ
	Q = by + (aM + Q)
	R = R + 1
	goto M
W:
	aM = aH
	goto X
Y:
	S = aN
	goto Z
aa:
	aQ = 0
	goto ad
ab:
	aP = T + 8
	goto ac
a:
	m.StepsLeft = b
	return
O:
	aR = 8591608
	goto P
Q:
	aT = aS
	goto R
S:
	aU = U + 8
	goto T
V:
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	m.StepsLeft = b - 1
	bD = Fn6393(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bE = Fn6387(m, bD+h, bC+16)
	a = m.M
	b = m.StepsLeft
	if uint32(W) < uint32(aI) {
		goto ae
	}
af:
	aV = c + 32
	if aV != 0 {
		goto ag
	}
	X = g + 24
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if aW == 0 {
		goto ai
	}
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto aj
	}
	aX = 0
ak:
	aY = aX
al:
	V = aY
	W = W + 1
	goto U
ae:
	m.StepsLeft = b - 1
	bF = Fn6393(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bG = Fn6387(m, bF+h, aR)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	X = aV
	goto ah
ai:
	aY = 0
	goto al
aj:
	aX = Y + 8
	goto ak
}
func Fn2985(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, q, H, r, I, J, h, K, L, N, O, s, t, u int32
	var v, i, w, P, Q, x, y, R, j, e, k, S, z, T, U, A int32
	var B, C, l, n, o, p, V, D, W, f, E, g, X, F, Y, Z int32
	d = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q&-2 != 2 {
		goto i
	}
	r = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 9 {
		goto j
	}
k:
	s = 1
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	if t != 0 {
		goto l
	}
	u = 9
m:
	if t != 0 {
		goto n
	}
	v = 14
o:
	l = u
	n = v
	o = r
	p = s
d:
	m.StepsLeft = b - 1
	Fn661(m, l, p, 0, n, o)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn3033(m, w, j+16, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2956(m, w)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if F < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
c:
	if g != 0 {
		goto p
	}
	goto e
f:
	if f <= 0 {
		goto e
	}
	if uint32(f) < uint32(e) {
		goto r
	}
	E = e
s:
	g = E
	goto c
t:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = W
	goto f
u:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	f = D
	goto f
i:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		l = 1
		n = d
		o = d
		p = d
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	i = l0 - -64
	w = *(*int32)(unsafe.Add(a, uint32(h)+16))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 6 {
		goto v
	}
	x = 2
	m.StepsLeft = b - 1
	y = Fn678(m, i, x)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if y != 0 {
		j = y
		goto h
	}
	A = i
	B = x
	C = 4
w:
	l = 9
	n = C
	o = A
	p = B
	goto d
j:
	J = *(*int32)(unsafe.Add(a, _consts[42]))
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if J == K {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[43]))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L == N {
		goto g
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto k
l:
	u = s
	goto m
n:
	v = 0
	goto o
h:
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if q == 2 {
		g = e
		goto c
	}
	k = l0 + 80
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch S - 1 {
	case 0:
		goto x
	default:
	case 3:
		goto u
	}
	z = 3
	m.StepsLeft = b - 1
	T = Fn685(m, k, c+12, z)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto t
	}
	A = k
	B = z
	C = 1
	goto w
v:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	j = Q
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	g = e
	goto c
r:
	E = f
	goto s
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2996(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, ad, g, x, y, ae, h, af, z, A, ag, B, c, C, ah, i int32
	var ai, j, aj, k, ak, l, al, u, d, D, E, F, G, v, H, I int32
	var J, w, K, L, am, f, N, O, P, Q, R, S, n, o, p, q int32
	var an, r, T, ao, ap, aq, ar, U, V, as, e, W, s, at, X, au int32
	var Y, av, Z, aw, ax, aa, ab, ay, az, aA, ac, aB int32
	t = 0
	ad = m.G0
	g = ad - 16
	m.G0 = g
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(x-3) <= 4294967293 {
		goto i
	}
	h = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if af != 6 {
		goto j
	}
	B = *(*int32)(unsafe.Add(b, uint32(h)))
	if B != 0 {
		c = B
		goto g
	}
	O = 0
k:
	P = 0
	if x == 1 {
		r = P
		goto d
	}
	Q = l0 - -64
	R = 9
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if S == R {
		goto l
	}
	if S == 1 {
		r = P
		goto d
	}
	n = 15
	o = R
	p = Q
	q = 2
e:
	m.StepsLeft = a - 1
	Fn661(m, o, q, 0, n, p)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	m.G0 = g + 16
	m.StepsLeft = a
	return
d:
	T = O + 16
	m.StepsLeft = a - 1
	Fn2953(m)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if r != 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(b, _consts[60]))
	if U != 0 {
		e = U
		goto h
	}
	m.StepsLeft = a - 1
	V = Fn3065(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[60])) = V
	e = V
h:
	W = 0
	m.StepsLeft = a - 1
	s = Fn3058(m, T, W, W)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if s != 0 {
		goto n
	}
o:
	m.StepsLeft = a - 1
	Fn2954(m, e)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Y = 0
	m.StepsLeft = a - 1
	Fn6150(m, Y, 2, 8439772, Y)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto f
i:
	y = 1
	m.StepsLeft = a - 1
	Fn660(m, y, 2)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		n = t
		o = y
		p = t
		q = t
		goto e
	}
a:
	m.StepsLeft = a
	return
g:
	C = 16
	ah = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = c + C
	if i&3 == 0 {
		d = i
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ai == 0 {
		goto p
	}
	j = c + 17
	if j&3 == 0 {
		d = j
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if aj == 0 {
		f = j
		goto c
	}
	k = c + 18
	if k&3 == 0 {
		d = k
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ak == 0 {
		f = k
		goto c
	}
	l = c + 19
	if l&3 == 0 {
		d = l
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if al == 0 {
		f = l
		goto c
	}
	u = c + 20
	if u&3 != 0 {
		f = u
		goto c
	}
	d = u
b:
	D = d - 5
	E = d - 4
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 4
	G = D + F
	v = E + F
	H = *(*int32)(unsafe.Add(b, uint32(v)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = v
		goto q
	}
	J = G
	w = v
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 1
	L = J + K
	am = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if am != 0 {
		J = L
		w = w + K
		goto r
	}
	f = L
c:
	N = f - i
s:
	if ah == N {
		O = c
		goto k
	}
	n = C
	o = 9
	p = h
	q = 1
	goto e
j:
	z = 1
	m.StepsLeft = a - 1
	A = Fn678(m, h, z)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if A != 0 {
		c = A
		goto g
	}
	n = 16
	o = 9
	p = h
	q = z
	goto e
p:
	N = 0
	goto s
l:
	r = Q
	goto d
m:
	ap = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = a - 1
	aq = Fn84(m, r, 8398808, ap)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = aq
	goto h
t:
	Z = *(*int32)(unsafe.Add(b, uint32(X)+24))
	if Z == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	az = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, T, 8, e)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto v
	}
	ac = 2
w:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = ac
	m.StepsLeft = a - 1
	Fn2954(m, e)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto f
n:
	X = *(*int32)(unsafe.Add(b, uint32(s)))
	if X != 0 {
		goto t
	}
	goto o
u:
	m.StepsLeft = a - 1
	Fn2954(m, e)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(b, uint32(s)))
	aa = *(*int32)(unsafe.Add(b, uint32(ax)+20))
	if aa != 0 {
		goto x
	}
	ab = 8439845
y:
	*(*int32)(unsafe.Add(b, uint32(g))) = ab
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8472809, g)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto f
x:
	ab = aa
	goto y
v:
	ac = 3
	goto w
}
func Fn3002(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, H, av, o, aw, I, J, ax, K, c, L, ay, p, az, q, aA int32
	var r, aB, s, aC, A, e, N, O, P, Q, B, R, S, T, C, U int32
	var V, aD, k, W, X, t, Y, aE, Z, aa, aF, ab, d, aG, u, aH int32
	var v, aI, w, aJ, x, aK, D, f, ac, ad, ae, af, E, ag, ah, ai int32
	var F, aj, ak, aL, l, al, am, an, ao, ap, aq, g, h, i, j, aM int32
	var y, G, aN, aO, aP, aQ, ar, as, aR, n, at, aS, aT, aU, aV, aW int32
	var aX, aY, au, aZ int32
	z = 0
	H = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if H&-2 != 2 {
		goto l
	}
	o = l0 + 48
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aw != 6 {
		goto m
	}
	K = *(*int32)(unsafe.Add(b, uint32(o)))
	if K != 0 {
		c = K
		goto h
	}
	X = 0
n:
	t = l0 - -64
	Y = 16
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aE != 6 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(b, uint32(t)))
	if ab != 0 {
		d = ab
		goto i
	}
	am = 0
p:
	an = 0
	if H == 2 {
		y = an
		goto g
	}
	ao = l0 + 80
	ap = 9
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if aq == ap {
		goto q
	}
	if aq == 1 {
		y = an
		goto g
	}
	g = ao
	h = ap
	i = 15
	j = 3
b:
	m.StepsLeft = a - 1
	Fn661(m, h, j, 0, i, g)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	G = X + 16
	m.StepsLeft = a - 1
	Fn2953(m)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if y != 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(b, _consts[60]))
	if ar != 0 {
		n = ar
		goto j
	}
	m.StepsLeft = a - 1
	as = Fn3065(m)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[60])) = as
	n = as
j:
	at = 0
	m.StepsLeft = a - 1
	aS = Fn3058(m, G, at, at)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 11198096 {
		goto k
	}
	m.StepsLeft = a - 1
	aU = Fn1387(m, G)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn2954(m, n)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
l:
	m.StepsLeft = a - 1
	Fn660(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		g = z
		h = 1
		i = z
		j = z
		goto b
	}
a:
	m.StepsLeft = a
	return
h:
	L = 16
	ay = *(*int32)(unsafe.Add(b, uint32(c)+12))
	p = c + L
	if p&3 == 0 {
		e = p
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if az == 0 {
		goto s
	}
	q = c + 17
	if q&3 == 0 {
		e = q
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aA == 0 {
		k = q
		goto d
	}
	r = c + 18
	if r&3 == 0 {
		e = r
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aB == 0 {
		k = r
		goto d
	}
	s = c + 19
	if s&3 == 0 {
		e = s
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aC == 0 {
		k = s
		goto d
	}
	A = c + 20
	if A&3 != 0 {
		k = A
		goto d
	}
	e = A
c:
	N = e - 5
	O = e - 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 4
	Q = N + P
	B = O + P
	R = *(*int32)(unsafe.Add(b, uint32(B)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = B
		goto t
	}
	T = Q
	C = B
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 1
	V = T + U
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aD != 0 {
		T = V
		C = C + U
		goto u
	}
	k = V
d:
	W = k - p
v:
	if ay == W {
		X = c
		goto n
	}
	g = o
	h = 9
	i = L
	j = 1
	goto b
m:
	I = 1
	m.StepsLeft = a - 1
	J = Fn678(m, o, I)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if J != 0 {
		c = J
		goto h
	}
	g = o
	h = 9
	i = 16
	j = I
	goto b
s:
	W = 0
	goto v
i:
	aG = *(*int32)(unsafe.Add(b, uint32(d)+12))
	u = d + 16
	if u&3 == 0 {
		f = u
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aH == 0 {
		goto w
	}
	v = d + 17
	if v&3 == 0 {
		f = v
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if aI == 0 {
		l = v
		goto f
	}
	w = d + 18
	if w&3 == 0 {
		f = w
		goto e
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aJ == 0 {
		l = w
		goto f
	}
	x = d + 19
	if x&3 == 0 {
		f = x
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aK == 0 {
		l = x
		goto f
	}
	D = d + 20
	if D&3 != 0 {
		l = D
		goto f
	}
	f = D
e:
	ac = f - 5
	ad = f - 4
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 4
	af = ac + ae
	E = ad + ae
	ag = *(*int32)(unsafe.Add(b, uint32(E)))
	ah = -2139062144
	if (16843008-ag|ag)&ah == ah {
		ac = af
		ad = E
		goto x
	}
	ai = af
	F = E
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = 1
	ak = ai + aj
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if aL != 0 {
		ai = ak
		F = F + aj
		goto y
	}
	l = ak
f:
	al = l - u
z:
	if aG == al {
		am = d
		goto p
	}
	g = t
	h = 9
	i = Y
	j = 2
	goto b
o:
	Z = 2
	m.StepsLeft = a - 1
	aa = Fn678(m, t, Z)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aa != 0 {
		d = aa
		goto i
	}
	g = t
	h = 9
	i = Y
	j = Z
	goto b
w:
	al = 0
	goto z
q:
	y = ao
	goto g
r:
	aO = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = a - 1
	aP = Fn84(m, y, 8398808, aO)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	n = aP
	goto j
k:
	m.StepsLeft = a - 1
	aX = Fn3003(m, G, am+16, 0, n)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto A
	}
	au = 3
B:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = au
	m.StepsLeft = a - 1
	Fn2954(m, n)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = a
	return
A:
	au = 2
	goto B
}
func Fn3021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, aC, aD, aE, c, V, aF, aG, aH, s, aI, t, aJ, W, u, aK int32
	var I, h, X, Y, Z, aa, J, ab, ac, ad, K, ae, af, aL, n, i int32
	var aM, d, aN, ag, aO, aP, o, p, aQ, aR, aS, aT, aU, ah, ai, aV int32
	var aW, aX, q, L, aj, ak, al, N, v, am, an, O, w, ao, ap, aq int32
	var P, x, ar, e, f, r, g, aY, y, Q, z, R, as, S, at, au int32
	var T, A, B, C, j, k, l, D, av, E, aw, U, ax, ay, az, F int32
	var G, aZ, a0, H int32
	var aA int64
	_ = a0
	if l2 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aD = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	c = aD
k:
	V = 0
	base.MemoryFill(m, c+8, V, int32(136))
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(base.B2i32(l2 != V))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	aF = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if aG == 1 {
		goto l
	}
m:
	if l2 == 0 {
		goto g
	}
	if l2&3 == 0 {
		h = l2
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aH == 0 {
		goto n
	}
	s = l2 + 1
	if s&3 == 0 {
		h = s
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aI == 0 {
		n = s
		goto d
	}
	t = l2 + 2
	if t&3 == 0 {
		h = t
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aJ == 0 {
		n = t
		goto d
	}
	W = 3
	u = l2 + W
	if u&W == 0 {
		h = u
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aK == 0 {
		n = u
		goto d
	}
	I = l2 + 4
	if I&3 != 0 {
		n = I
		goto d
	}
	h = I
c:
	X = h - 5
	Y = h - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 4
	aa = X + Z
	J = Y + Z
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = J
		goto o
	}
	ad = aa
	K = J
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	af = ad + ae
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aL != 0 {
		ad = af
		K = K + ae
		goto p
	}
	n = af
d:
	i = n - l2
q:
	aM = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	d = Fn4825(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	ag = d + 16
	if i != 0 {
		goto r
	}
s:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(i+ag))) = uint8(aO)
	aP = m.G0
	o = aP - 16
	m.G0 = o
	m.StepsLeft = b - 1
	p = Fn6404(m, 20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(p))) = 657129996289
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	m.StepsLeft = b - 1
	aQ = Fn4437(m, 11295788, d, o)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.G0 = o + 16
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aT&64 != 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = aU - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
h:
	if aS != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	aB = Fn4825(m, 144)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		c = aB
		goto k
	}
b:
	m.StepsLeft = b
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 4
	goto m
g:
	if l2 != 0 {
		goto t
	}
	ai = 11198156
u:
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	aW = Fn81(m, c, aV)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aW
	q = c + 66
	L = 15
	if (q^l3)&3 != 0 {
		goto v
	}
	aj = 0
	if base.B2i32(l3&3 == aj)|0 == aj {
		goto w
	}
	e = l3
	f = L
	r = 1
	g = q
e:
	if r == 0 {
		F = e
		G = g
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(aY == 0)|base.B2i32(uint32(f) < 4) != 0 {
		A = e
		B = f
		C = g
		goto i
	}
	y = e
	Q = f
	z = g
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	as = -2139062144
	if (16843008-R|R)&as != as {
		j = y
		k = Q
		l = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R
	S = 4
	at = z + S
	au = y + S
	T = Q - S
	if 3 < uint32(T) {
		y = au
		Q = T
		z = at
		goto x
	}
	A = au
	B = T
	C = at
i:
	if B == 0 {
		F = A
		G = C
		goto f
	}
	j = A
	k = B
	l = C
a:
	D = j
	av = k
	E = l
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aw)
	if aw == 0 {
		F = D
		G = E
		goto f
	}
	U = 1
	ax = E + U
	ay = D + U
	az = av - U
	if az != 0 {
		D = ay
		av = az
		E = ax
		goto y
	}
	F = ay
	G = ax
f:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aZ)
	m.StepsLeft = b - 1
	a0 = Fn6393(m, F)
	a = m.M
	b = m.StepsLeft
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = H
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aA
	m.StepsLeft = b
	return c
n:
	i = 0
	goto q
r:
	base.MemoryCopy(m, ag, l2, i)
	goto s
t:
	ai = 11198160
	goto u
v:
	A = l3
	B = L
	C = q
	goto i
w:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ak)
	if ak == 0 {
		goto z
	}
	al = 14
	N = c + 67
	v = l3 + 1
	if base.B2i32(v&3 == 0)|0 != 0 {
		e = v
		f = al
		r = 1
		g = N
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(am)
	if am == 0 {
		j = v
		k = al
		l = N
		goto a
	}
	an = 13
	O = c + 68
	w = l3 + 2
	if base.B2i32(w&3 == 0)|0 != 0 {
		e = w
		f = an
		r = 1
		g = O
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ao)
	if ao == 0 {
		j = w
		k = an
		l = O
		goto a
	}
	ap = 12
	aq = 3
	P = c + 69
	x = l3 + aq
	if base.B2i32(x&aq == 0)|0 != 0 {
		e = x
		f = ap
		r = 1
		g = P
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ar)
	if ar == 0 {
		j = x
		k = ap
		l = P
		goto a
	}
	e = l3 + 4
	f = 11
	r = 1
	g = c + 70
	goto e
z:
	j = l3
	k = L
	l = q
	goto a
}
func Fn3113(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, g, h, e, i, j, k, f int32
	b = l0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if g == 8 {
		goto e
	}
	if d != 0 {
		f = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != 0 {
		goto f
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b = k
	goto d
b:
	m.StepsLeft = c
	return 0
g:
	m.StepsLeft = c
	return f
a:
	goto g
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = h
	goto a
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j != 0 {
		f = 0
		goto a
	}
	goto c
	goto c
}
func Fn3122(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, j, B, o, C, p, q, g, D, r, E, F, h, G, H int32
	var I, J, c, s, t, K, k, l, u, e, v, w, L, f, N, O int32
	var P, Q, R, S, T, x, U, y, V, W, X, Y, z, A, i int32
	n = 11295648
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto e
	}
f:
	n = d + 32
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o&1048576 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o | 1048576
	p = *(*int32)(unsafe.Add(a, _consts[64]))
	if 11295360 < uint32(p) {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+60))
	m.StepsLeft = b - 1
	h = Fn4409(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = h
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if I == 0 {
		i = h
		goto a
	}
	m.StepsLeft = b - 1
	Fn4417(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = h
j:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if t == 0 {
		i = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)+80))
	k = d + 48
	l = K
	u = t << 2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v + 1
	w = v * 24
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = w + L
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if N&64 != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O & -17
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if P&64 == 0 {
		goto m
	}
n:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(e)+12))
		m.StepsLeft = b - 1
		T = Fn4387(m, e+16, S)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	}
l:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = (x | U) << 2
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(y+V)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(X+y))) = w
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y + 1
	z = 4
	A = u - z
	if A != 0 {
		k = k + 16
		l = l + z
		u = A
		goto k
	}
	i = c
a:
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b
	return 0
e:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if B != 1 {
		goto g
	}
	goto f
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b
	return C
i:
	q = p - 4
	*(*int32)(unsafe.Add(a, _consts[64])) = q
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = g
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(D)+60))
	if r == 0 {
		i = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn4425(m, g, r, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		c = g
		goto j
	}
b:
	m.StepsLeft = b
	return 0
m:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
	goto n
}
func Fn3131(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn687(m, l1, 0)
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
	Fn4547(m, l1)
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
	q = Fn680(m, l1, 0)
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
	Fn4547(m, l1)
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
	v = Fn4619(m, u, c+12, c)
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
	C = Fn684(m, l1, c+12, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn4827(m, e)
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
	Fn4827(m, d)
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
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
r:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
q:
	m.StepsLeft = b - 1
	Fn4547(m, l1)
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
	J = Fn679(m, l1, 0)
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
func Fn3170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, l, n, h, i, o, c, e, p, q, r, s, t, u, v, w int32
	var j, x, k, y, z, A, d, B, C, D, E, F, G, H, f, I int32
	var J, K int32
	var L, N int64
	_, _ = t, E
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l3 == 2 {
		goto d
	}
	if base.B2i32(l2 == 0)|base.B2i32(g == 10) != 0 {
		goto b
	}
	if g == 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	f = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 778
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = N
	m.StepsLeft = b - 1
	Fn3172(m, f+24, l2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	if 3 <= uint32(g) {
		goto g
	}
	h = 1
h:
	if base.B2i32(l2 == 0)|base.B2i32(h == 0) != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if base.B2i32(i&33554431 == 0)|i&128 != 0 {
		goto b
	}
	o = m.G0
	c = o - 32
	m.G0 = c
	L = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	m.StepsLeft = b - 1
	e = Fn4662(m, c+16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	t = Fn4664(m, s, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	m.StepsLeft = b - 1
	Fn4373(m, 8530509, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j&64 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	m.StepsLeft = b
	return
g:
	if g != 10 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	h = base.B2i32(uint32(n) < 3)
	goto h
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if z&2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto f
	}
	A = m.G0
	d = A - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	E = Fn4664(m, D, d+12, d+8, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8494523, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.G0 = d + 16
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	m.StepsLeft = b
	return
}
func Fn3237(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = Fn4593(m, l0+N, j, g)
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
	Fn4546(m, T)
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
	e = Fn4873(m, p&-8+24)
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
	Fn4827(m, c)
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
func Fn3350(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4530(m, f)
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
	Fn4546(m, Z)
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
	Fn3171(m, p, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		c = 11295328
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
	Fn3175(m, d, c, 8, int32(uint32(G)>>31))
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
	Fn4546(m, f)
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
func Fn3351(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, e, r, s, B, C, g, D, j, E, F, c, t, G, H, k int32
	var I, J, K, L, N, u, O, l, P, d, Q, R, i, n, S, v int32
	var T, h, o, U, V, p, w, W, f, X, x, Y, Z, aa, ab, q int32
	var ac, y, ad, z, ae, af, ag int32
	A = m.G0
	e = A - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if B == 0 {
		goto f
	}
	g = s
g:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if E == 12 {
		goto h
	}
	c = j
i:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if G == t {
		d = c
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H == 10 {
		goto j
	}
	l = c
k:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	d = l
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Q == 10 {
		goto l
	}
	i = g
m:
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if v&65280 == 0 {
		h = d
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
	h = d
d:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + V
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if w&65280 != 0 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	x = X - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x == 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4530(m, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
a:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ac == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ad - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4546(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	m.StepsLeft = b
	return ag + 28
f:
	m.StepsLeft = b - 1
	Fn3171(m, r, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		g = 11295328
		goto g
	}
b:
	m.StepsLeft = b
	return 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	c = F
	goto i
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if I != 0 {
		goto q
	}
	u = k + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if O == 0 {
		d = u
		goto c
	}
	l = u
	goto k
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	L = Fn3174(m, c, g, 8, int32(uint32(K)>>31), e+12)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	h = L
	goto d
l:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	i = R + 8
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
	goto o
p:
	m.StepsLeft = b - 1
	Fn4546(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3403(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, n, C, f, D, E, g, F, G, h, H, o, I, p, J, K int32
	var L, N, q, c, O, P, d, Q, R, S, r, T, U, i, s, t int32
	var u, V, j, v, W, e, X, w, Y, Z, k, aa, x, ab, y, ac int32
	var ad, ae, l, af, z, ag, A, ah, ai, aj int32
	var ak int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if D == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	g = Fn4567(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g != 0 {
		q = g
		c = g
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if H == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	p = I - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4546(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L&6 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 0
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if af == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ag - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aj + 56
d:
	O = *(*int32)(unsafe.Add(a, uint32(n)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	m.StepsLeft = b - 1
	d = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, q, l0+B, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	r = S - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	i = 0
	if base.B2i32(U == i)|base.B2i32(d == i) == i {
		goto i
	}
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if aa == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	q = E
	c = 0
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s&65280 == 0 {
		e = d
		goto g
	}
	if s&255 == 10 {
		goto k
	}
	j = d
l:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
	e = j
g:
	ak = *(*int64)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(w))) = ak
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = t + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if V == 0 {
		e = u
		goto g
	}
	j = u
	goto l
}
func Fn3406(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3171(m, n, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	f = 11295328
	q = E
h:
	if q&255 == 6 {
		goto i
	}
	m.StepsLeft = b - 1
	g = Fn4567(m, f)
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
	Fn4546(m, K)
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
	Fn4827(m, c)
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
	Fn4546(m, ad)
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
func Fn3411(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, e, D, k, E, l, n, F, g, G, H, h, I, J, K int32
	var L, N, O, c, o, P, Q, p, R, S, T, q, U, V, r, d int32
	var s, t, u, W, i, v, X, f, Y, w, x, y, Z, j, aa, z int32
	var ab, A, ac, ad, ae int32
	var af int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch D - 8 {
	case 0:
		l = e
		goto d
	default:
	case 2:
		goto h
	}
i:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3389(m, e, l0+L, l1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O == 0 {
		goto b
	}
	d = 11295328
j:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s&65280 == 0 {
		f = d
		goto e
	}
	if s&255 == 10 {
		goto k
	}
	i = d
l:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = X + 1
	f = i
e:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+w))) = af
	x = w
	y = Y
m:
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = y
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if aa == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ab - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ae + 56
g:
	P = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	m.StepsLeft = b - 1
	p = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, o, B, 0)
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
	q = T - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	r = 0
	if base.B2i32(V == r)|base.B2i32(p == r) != 0 {
		goto b
	}
	d = p
	goto j
d:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if G == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	h = Fn4567(m, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if h != 0 {
		c = h
		o = h
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if J&6 == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = K
	y = 0
	goto m
h:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if E != 8 {
		goto i
	}
	l = k + 8
	goto d
n:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	o = H
	goto g
a:
	m.StepsLeft = b
	return 0
k:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = t + 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if W == 0 {
		f = u
		goto e
	}
	i = u
	goto l
}
func Fn3414(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, e, H, j, I, k, l, n, o, p, J, K, g, q, L int32
	var r, s, N, O, t, P, Q, h, R, S, T, c, u, U, V, v int32
	var W, X, Y, w, Z, aa, x, d, y, z, A, ab, i, B, ac, f int32
	var ad, C, D, E, ae int32
	var af int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch H - 8 {
	case 0:
		k = e
		goto d
	default:
	case 2:
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if N != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3171(m, r, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 11295328
j:
	m.StepsLeft = b - 1
	Fn3389(m, e, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	d = 11295328
k:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y&65280 == 0 {
		f = d
		goto e
	}
	if y&255 == 10 {
		goto l
	}
	i = d
m:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
	f = i
e:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+C))) = af
	D = C
	E = ad
n:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = E
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ae + 56
f:
	U = *(*int32)(unsafe.Add(a, uint32(l)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	m.StepsLeft = b - 1
	v = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, u, F, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	x = 0
	if base.B2i32(aa == x)|base.B2i32(v == x) != 0 {
		goto b
	}
	d = v
	goto k
o:
	m.StepsLeft = b - 1
	h = Fn4567(m, g)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if h != 0 {
		c = h
		u = h
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S&6 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = T
	E = 0
	goto n
d:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if p != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3171(m, n, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	g = 11295328
	q = K
q:
	if q&255 != 6 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	u = L
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if I != 8 {
		goto h
	}
	k = j + 8
	goto d
p:
	g = o
	q = p
	goto q
a:
	m.StepsLeft = b
	return 0
i:
	t = s
	goto j
l:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = z + 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if ab == 0 {
		f = A
		goto e
	}
	i = A
	goto m
}
func Fn3451(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, A, g, B, C, f, D, n, E, o, F, h, G, H, I int32
	var J, K, e, L, i, N, O, j, p, P, c, Q, q, R, r, S int32
	var s, T, t, u, U, V, k, W, v, X, w, Y, Z, aa, l, ab int32
	var x, ac, y, ad, ae, af int32
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if B == 12 {
		goto h
	}
	f = g
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if E != 12 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if G != 1 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if H == 10 {
		goto c
	}
	m.StepsLeft = b - 1
	I = Fn3452(m, h, f, d+12, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = I
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + O
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if p&65280 == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
e:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == 26 {
		goto l
	}
	t = c
	u = r
m:
	if u&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if W == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	w = X - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ab == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ac - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return af + 28
h:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	f = C
	goto i
j:
	o = 0
	m.StepsLeft = b - 1
	Fn4371(m, o, 8410396, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		e = 11295328
		goto d
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn3453(m, h, f, d+12)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = h
	goto d
k:
	m.StepsLeft = b - 1
	Fn4546(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if S&2 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = s
	u = T
	goto m
}
func Fn3514(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, j, k, v, w, l, x, c, y, z, A, n, o, e, B, C int32
	var D, E, F, G, H, I, J, K, L, d, N, f, O, p, P, q int32
	var Q, R, S, r, T, g, U, V, W, s, X, Y, h int32
	var i, Z, t float64
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + u
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == 3 {
		goto f
	}
	if uint32(k) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 3 {
	case 0:
		goto b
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
p:
	d = 0
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if O == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	q = P - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4546(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + S
	if d != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = T
r:
	U = *(*int32)(unsafe.Add(a, _consts[18]))
	if U != 0 {
		goto s
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if W != 1 {
		h = g
		goto e
	}
	s = g
t:
	m.StepsLeft = b - 1
	X = Fn3194(m, l0, s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	h = X
e:
	m.StepsLeft = b
	return h
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = 2
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if x == 1 {
		s = l
		goto t
	}
	h = l
	goto e
u:
	d = 1
	goto a
b:
	goto u
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	c = L + 8
	goto h
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d = base.B2i32(K != 0)
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if G == 17 {
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn4585(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	d = H
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	d = base.B2i32(D != 0)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 1 < uint32(o) {
		goto b
	}
	e = 0
	if o == e {
		d = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if B == 48 {
		d = e
		goto a
	}
	goto b
j:
	i = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(i, i) != 0 {
		goto v
	}
	t = i
w:
	if base.F64_ne(t, float64(0)) != 0 {
		goto b
	}
	goto p
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(z != 0)
	goto a
v:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		Z = *(*float64)(unsafe.Add(a, uint32(c)))
		t = Z
		goto w
	}
c:
	m.StepsLeft = b
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 3
	g = l1 + 28
	goto r
s:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return V
}
func Fn3517(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, j, k, v, l, w, x, c, y, z, A, n, o, e, B, C int32
	var D, E, F, G, H, I, J, K, L, d, N, f, O, p, P, q int32
	var Q, R, S, r, T, g, U, V, W, s, X, Y, h int32
	var i, Z, t float64
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + u
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == 3 {
		goto f
	}
	if uint32(k) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 3 {
	case 0:
		goto b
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
p:
	d = 0
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if O == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	q = P - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4546(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + S
	if d != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 2
	g = l1 + 28
r:
	U = *(*int32)(unsafe.Add(a, _consts[18]))
	if U != 0 {
		goto s
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if W != 1 {
		h = g
		goto e
	}
	s = g
t:
	m.StepsLeft = b - 1
	X = Fn3194(m, l0, s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	h = X
e:
	m.StepsLeft = b
	return h
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = 3
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if w == 1 {
		s = l
		goto t
	}
	h = l
	goto e
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
u:
	d = 1
	goto a
b:
	goto u
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	c = L + 8
	goto h
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d = base.B2i32(K != 0)
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if G == 17 {
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn4585(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	d = H
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	d = base.B2i32(D != 0)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 1 < uint32(o) {
		goto b
	}
	e = 0
	if o == e {
		d = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if B == 48 {
		d = e
		goto a
	}
	goto b
j:
	i = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(i, i) != 0 {
		goto v
	}
	t = i
w:
	if base.F64_ne(t, float64(0)) != 0 {
		goto b
	}
	goto p
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(z != 0)
	goto a
v:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		Z = *(*float64)(unsafe.Add(a, uint32(c)))
		t = Z
		goto w
	}
c:
	m.StepsLeft = b
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 3
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = T
	goto r
s:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return V
}
func Fn3519(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, A, d, B, C, D, E, F, G, H, I, e, f, J, K, g int32
	var L, q, h, i, j, r, s, t, k, u, l, N, O, P, Q, v int32
	var w, R, S, x, y, T, z, U, V, W, n int32
	var X, Y, Z, aa, o, p float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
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
c:
	m.StepsLeft = b - 1
	N = Fn3520(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	n = N
f:
	m.StepsLeft = b
	return n
l:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
g:
	m.StepsLeft = b - 1
	U = Fn3194(m, l0, z)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	m.StepsLeft = b
	return U
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x != 34 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if T != 1 {
		n = y
		goto f
	}
	z = y
	goto g
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v != 34 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
o:
	m.StepsLeft = b - 1
	P = Fn4630(m, e, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	if P != 0 {
		goto a
	}
	goto b
e:
	if base.F64_eq(o, p) != 0 {
		goto a
	}
	goto b
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J <= 57 {
		goto p
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != L {
		goto b
	}
	q = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = e + q
	j = f + q
	r = g
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if s == t {
		goto s
	}
	l = s - t
h:
	if l == 0 {
		goto a
	}
	goto b
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 4 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto c
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto v
	case 1:
	default:
		goto c
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	o = X
	p = base.F64_convert_i32_s(F)
	goto e
v:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != E {
		goto b
	}
	goto a
t:
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(H)
	p = aa
	goto e
u:
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	Z = *(*float64)(unsafe.Add(a, uint32(d)))
	o = Y
	p = Z
	goto e
p:
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto o
	}
	goto q
s:
	k = 1
	u = r - k
	if u != 0 {
		i = i + k
		j = j + k
		r = u
		goto r
	}
	l = h
	goto h
d:
	m.StepsLeft = b
	return 0
n:
	if v != 18 {
		S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 2
		m.StepsLeft = b
		return l1 + 28
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	R = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if R == 1 {
		z = w
		goto g
	}
	n = w
	goto f
m:
	if x != 18 {
		goto l
	}
	m.StepsLeft = b
	return l1 + 56
}
func Fn3522(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, d, C, D, E, F, G, H, I, J, e, f, K, L int32
	var g, N, q, h, i, j, r, s, t, k, u, l, O, P, Q, R int32
	var v, w, S, T, x, y, U, z, V, W, X, n int32
	var Y, Z, aa, ab, o, p float64
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch C - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
c:
	m.StepsLeft = b - 1
	O = Fn3520(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	n = O
f:
	m.StepsLeft = b
	return n
l:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+X)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
g:
	m.StepsLeft = b - 1
	V = Fn3194(m, l0, z)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	m.StepsLeft = b
	return V
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x != 34 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if U != 1 {
		n = y
		goto f
	}
	z = y
	goto g
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v != 34 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
o:
	m.StepsLeft = b - 1
	Q = Fn4630(m, e, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	if Q != 0 {
		goto a
	}
	goto b
e:
	if base.F64_eq(o, p) != 0 {
		goto a
	}
	goto b
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if J != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto a
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if K <= 57 {
		goto p
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != N {
		goto b
	}
	q = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = e + q
	j = f + q
	r = g
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if s == t {
		goto s
	}
	l = s - t
h:
	if l == 0 {
		goto a
	}
	goto b
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch H - 4 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto c
	}
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch D - 4 {
	case 0:
		goto v
	case 1:
	default:
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Y
	p = base.F64_convert_i32_s(G)
	goto e
v:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != F {
		goto b
	}
	goto a
t:
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(I)
	p = ab
	goto e
u:
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	o = Z
	p = aa
	goto e
p:
	L = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if L < 58 {
		goto o
	}
	goto q
s:
	k = 1
	u = r - k
	if u != 0 {
		i = i + k
		j = j + k
		r = u
		goto r
	}
	l = h
	goto h
d:
	m.StepsLeft = b
	return 0
n:
	if v != 18 {
		T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 2
		m.StepsLeft = b
		return l1 + 28
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if S == 1 {
		z = w
		goto g
	}
	n = w
	goto f
m:
	if x != 18 {
		goto l
	}
	m.StepsLeft = b
	return l1 + 56
}
func Fn3572(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4851(m)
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
	Fn4546(m, N)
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
	Fn4869(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3587(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, i, s, e, t, u, v, w, x, j, y, k, z, A, B int32
	var C, D, g, E, F, G, H, I, J, l, K, n, L, N, o, O int32
	var P, Q, R, S, f, T, U, V, W, X int32
	var c, p, h, q float64
	_, _ = R, V
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if r != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch t - 1 {
	case 0:
		goto i
	case 1:
		f = 0
		goto b
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		o = e
		goto d
	default:
	case 8:
		goto m
	}
	m.StepsLeft = b - 1
	Fn3619(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if J == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	n = K - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4546(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return X + 28
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	goto h
b:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	m.StepsLeft = b - 1
	V = Fn4453(m, U, f, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
d:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	R = Fn4437(m, P, Q, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
m:
	m.StepsLeft = b - 1
	Fn3162(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	f = H
	goto b
l:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto n
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto o
	}
	g = base.I32_trunc_sat_f64_s(c)
e:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(g)) != 0 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn4556(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = g
	goto b
i:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8513235, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	if w == 0 {
		o = 11293488
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if x == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4546(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
j:
	f = 1
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	f = u
	goto b
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	goto e
o:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), p)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	q = h
q:
	g = base.I32_trunc_sat_f64_u(q)
	goto e
p:
	q = base.F64_add(base.F64_ceil(h), p)
	goto q
}
func Fn3595(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3619(m, e)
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
	Fn4546(m, J)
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
	T = Fn4453(m, S, f, d)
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
	P = Fn4437(m, N, O, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = b - 1
	Fn3162(m, e)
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
	Fn4556(m, c)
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
	Fn4365(m, 8192, 8513235, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	if u == 0 {
		n = 11293488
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
	Fn4546(m, x)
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
	Fn4555(m, c)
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
	Fn4555(m, c)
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
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[18]))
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
	N = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn4270(m, c)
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
	Fn4530(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	j = B
	goto n
q:
	m.StepsLeft = b - 1
	Fn4270(m, c)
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
	D = Fn519(m, k, k, 8435786, d)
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
	Fn4530(m, c)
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
	Fn4530(m, c)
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
	H = *(*int32)(unsafe.Add(a, _consts[18]))
	if H != 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+64))
	o = I
	goto j
s:
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3664(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, h, o, S, i, T, w, x, U, y, V, z, W, A, c, f int32
	var X, Y, Z, aa, ab, ac, ad, ae, d, p, B, af, C, q, D, j int32
	var k, ag, E, ah, ai, F, r, G, s, t, aj, g, ak, al, am, H int32
	var an, I, ao, J, K, l, ap, aq, u, ar, e, L, N, O, as, v int32
	var P, at, n, au, Q, av, aw int32
	var ax int64
	R = m.G0
	h = R - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch T - 7 {
	case 0:
		A = i
		goto d
	default:
		y = i
	case 3:
		goto m
	}
n:
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if V == 1 {
		goto o
	}
	z = 0
p:
	m.StepsLeft = b - 1
	Fn3661(m, y, o+z, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return aw + 28
d:
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	f = o
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch X - 4 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	case 6:
		goto u
	}
	m.StepsLeft = b - 1
	ab = Fn3166(m, c, f, h+8, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	switch ab - 4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
e:
	e = 11295328
b:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if L&65280 == 0 {
		n = e
		goto f
	}
	if L&255 == 10 {
		goto x
	}
	v = e
y:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
	n = v
f:
	ax = *(*int64)(unsafe.Add(a, uint32(n)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + au
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(Q))) = ax
	goto q
m:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = w + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if U == 7 {
		A = x
		goto d
	}
	y = x
	goto n
o:
	z = 16
	goto p
a:
	m.StepsLeft = b
	return 0
g:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ak&4 != 0 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = I + (ao|g)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == -1 {
		goto B
	}
	l = K + I
	ap = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if g == ap {
		goto C
	}
D:
	J = l + 12
	goto A
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p+(B|af)<<2)))
	if C == -1 {
		goto i
	}
	q = C + p
	D = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if D == d {
		s = q
		goto j
	}
	j = q
	k = D
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(ag != B) != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E != ah {
		goto k
	}
	m.StepsLeft = b - 1
	ai = Fn6380(m, k+16, d+16, E)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		s = j
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if F == -1 {
		goto i
	}
	r = F + p
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if G != d {
		j = r
		k = G
		goto E
	}
	s = r
j:
	t = s
F:
	if t != 0 {
		e = t
		goto b
	}
	m.StepsLeft = b - 1
	Fn3157(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
u:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	f = aa + 8
	goto r
t:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	d = Z
	goto h
s:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Y
	goto g
v:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	g = ae
	goto g
w:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = ad
	goto h
i:
	t = 0
	goto F
c:
	m.StepsLeft = b - 1
	Fn3155(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
z:
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(al) <= uint32(g) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = am + g<<4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if an == 0 {
		goto c
	}
	e = H
	goto b
G:
	if u != 0 {
		e = u
		goto b
	}
	goto c
l:
	goto G
B:
	u = 0
	goto l
C:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aq == 0 {
		u = l
		goto l
	}
	goto D
x:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = N + 8
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N)+17)))
	if as == 0 {
		n = O
		goto f
	}
	v = O
	goto y
}
func Fn3695(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn4570(m, i)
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
	Fn4827(m, e)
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
	Fn4546(m, X)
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
	Fn3170(m, d, l, n, r)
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
	N = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn4869(m, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3696(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, o, p, q, x, y, r, i, z, A, s, g, B, t, C int32
	var e, j, d, D, E, k, F, G, H, f, I, J, h, K, L, N int32
	var O, P, l, u, n, Q, R, S, T, v, U, V int32
	var W int64
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + o
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if q == 0 {
		goto e
	}
	r = q
	i = p
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r&255 == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	t = Fn4570(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = t
	j = t
h:
	d = l0 + A
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+36))
	m.StepsLeft = b - 1
	k = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 1, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if P != 15 {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
a:
	if e == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	v = T - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return V + 28
e:
	m.StepsLeft = b - 1
	Fn3171(m, o, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
		r = y
		i = 11295328
		goto f
	}
b:
	m.StepsLeft = b
	return 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	e = s
	j = B
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	u = z & 3
	if u == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if Q&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3170(m, d, l, n, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
i:
	G = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	m.StepsLeft = b - 1
	f = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, 1, c, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if d == f {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, _consts[18]))
	if O == 0 {
		l = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
	goto a
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if J != 10 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K != 1 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(h)+8))
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(f))) = W
	m.StepsLeft = b - 1
	Fn4869(m, h)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3720(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, w, h, n, o, x, y, g, z, c, p, q, A, r, i int32
	var B, C, D, E, s, F, e, k, G, H, l, I, J, K, f, L int32
	var N, j, O, P, Q, R, S, t, T, U, u, V, W int32
	var X int64
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + w
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if x == 0 {
		goto h
	}
	g = o
i:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch p - 8 {
	case 0:
		r = h
		goto e
	case 1:
		goto d
	case 2:
		goto j
	default:
	}
	if p != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3389(m, h, g, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return W + 28
h:
	m.StepsLeft = b - 1
	Fn3171(m, n, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = 11295328
		goto i
	}
a:
	m.StepsLeft = b
	return 0
f:
	G = *(*int32)(unsafe.Add(a, uint32(i)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	m.StepsLeft = b - 1
	l = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, k, 2, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l == 0 {
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if S != 15 {
		t = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
b:
	if e == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	u = U - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = b - 1
	s = Fn4570(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = s
	k = s
	goto f
e:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if B != 6 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	e = 0
	k = C
	goto f
j:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if A != 8 {
		goto d
	}
	r = q + 8
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto b
k:
	J = *(*int32)(unsafe.Add(a, uint32(i)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	m.StepsLeft = b - 1
	f = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, k, 2, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == f {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, _consts[18]))
	if R == 0 {
		t = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if O != 1 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = X
	m.StepsLeft = b - 1
	Fn4869(m, j)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3799(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, j, n, o, y, z, g, A, c, p, q, B, r, h int32
	var C, D, E, s, F, e, k, G, H, l, I, J, K, f, L, N int32
	var i, O, P, Q, R, t, u, S, T, v, U, V int32
	var W int64
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + x
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if y == 0 {
		goto h
	}
	g = o
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + A
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch p - 8 {
	case 0:
		r = j
		goto e
	case 1:
		goto d
	case 2:
		goto j
	default:
	}
	if p != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return V + 28
h:
	m.StepsLeft = b - 1
	Fn3171(m, n, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		g = 11295328
		goto i
	}
b:
	m.StepsLeft = b
	return 0
f:
	G = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	m.StepsLeft = b - 1
	l = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, k, 5, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if l == 0 {
		goto k
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if t == 15 {
		goto l
	}
	if t != 0 {
		u = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
a:
	if e == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	v = T - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto c
m:
	m.StepsLeft = b - 1
	s = Fn4570(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	e = s
	k = s
	goto f
e:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if C != 6 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	e = 0
	k = D
	goto f
j:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if B != 8 {
		goto d
	}
	r = q + 8
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	goto a
k:
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	m.StepsLeft = b - 1
	f = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, k, 5, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if c == f {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, _consts[18]))
	if R == 0 {
		u = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O != 1 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = W
	m.StepsLeft = b - 1
	Fn4869(m, i)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3845(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, e, g, h, A, B, p, C, D, j, E, F, G, c, H, I int32
	var J, K, L, N, O, P, Q, R, q, S, k, T, U, r, V, d int32
	var W, X, s, l, i, Y, t, Z, aa, u, v, w, n, ab, o, ac int32
	var ad, f, x, ae, y int32
	z = m.G0
	e = z - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = A + B
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if h == C {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+60))
	m.StepsLeft = b - 1
	c = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, e+12, E, j+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if O&12 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P != g {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = Q + R
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q))) = h
c:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if S != 2 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if k&1 != 0 {
		goto f
	}
	r = k
g:
	if r != 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3183(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = c
b:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&16 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	s = h
	l = 0
i:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+44))
	t = i + Y + 3
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z != 1 {
		goto j
	}
	w = t
k:
	n = w << 4
	ab = *(*int32)(unsafe.Add(a, _consts[67]))
	o = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(ab-o) < uint32(n) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = o + n
	f = o
	x = l
m:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	y = l1 + 28
n:
	m.G0 = e + 16
	m.StepsLeft = b
	return y
d:
	D = *(*int32)(unsafe.Add(a, uint32(p+4)))
	d = D
	goto b
a:
	m.StepsLeft = b
	return 0
e:
	I = *(*int32)(unsafe.Add(a, _consts[18]))
	if I == 0 {
		goto o
	}
p:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = N
	goto n
o:
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn3158(m, J, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto p
f:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(T+k)))
	r = U
	goto g
h:
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = X
	l = 776
	goto i
j:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+60))
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(u) < uint32(i) {
		goto q
	}
	v = i
r:
	w = aa + t - v
	goto k
q:
	v = u
	goto r
l:
	m.StepsLeft = b - 1
	ac = Fn3126(m, n)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = ac
	x = l | 262144
	goto m
}
func Fn3857(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, K, f, L, d, c, u, N, O, P, Q, R, S, T, U, V int32
	var W, X, n, Y, Z, v, aa, ab, ac, w, x, g, ad, y, z, o int32
	var p, A, B, ae, af, C, h, D, i, E, ag, q, j, k, ah, F int32
	var ai, aj, G, H, I, r, ak, s, al, am, e, J, an, ao, ap, l int32
	t = 0
	K = m.G0
	f = K - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	c = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if c == t {
		goto h
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if P != 8 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R == S {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&4 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8571648, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = W
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return l
h:
	u = 0
	m.StepsLeft = b - 1
	Fn4371(m, u, 8434370, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = O
		goto c
	}
a:
	m.StepsLeft = b
	return 0
b:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if X != 2 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n&1 != 0 {
		goto i
	}
	v = n
j:
	if v != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3183(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&16 != 0 {
		q = d
		j = t
		goto f
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ac != 8 {
		goto g
	}
	w = 776
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if d == g {
		goto k
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ad&1 != 0 {
		goto l
	}
	C = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(h == d)
	if h == d {
		i = D
		goto d
	}
	if h != 0 {
		C = h
		goto m
	}
	i = D
d:
	E = i
n:
	if E == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = ag
	j = w
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+44))
	F = k + ah + 3
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ai != 1 {
		goto o
	}
	I = F
p:
	r = I << 4
	ak = *(*int32)(unsafe.Add(a, _consts[67]))
	s = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(ak-s) < uint32(r) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = s + r
	e = s
	J = j
r:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	l = l1 + 28
	goto c
i:
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+n)))
	v = Z
	goto j
g:
	m.StepsLeft = b - 1
	Fn3159(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = ap
	goto c
k:
	q = x
	j = w
	goto f
l:
	y = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if y == 0 {
		goto s
	}
	z = y + 1
	o = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = z - 1
	A = 0
	B = base.B2i32(p != A)
	if p == A {
		i = B
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+288))
	af = *(*int32)(unsafe.Add(a, uint32(ae+o)))
	if af != d {
		z = p
		o = o + 4
		goto t
	}
	i = B
	goto d
s:
	E = 0
	goto n
o:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(G) < uint32(k) {
		goto u
	}
	H = k
v:
	I = aj + F - H
	goto p
u:
	H = G
	goto v
q:
	m.StepsLeft = b - 1
	al = Fn3126(m, r)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = al
	J = j | 262144
	goto r
}
func Fn3867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = *(*int32)(unsafe.Add(a, _consts[17]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+184))
	m.StepsLeft = b - 1
	Fn4372(m, ag, l1, 3)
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
	Fn3162(m, l1)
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
	Fn4365(m, 8192, 8513235, 0)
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
	Fn4465(m, l0)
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
	Fn3164(m, l2)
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
	Fn4465(m, l0)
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
	Fn4555(m, c)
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
	Fn4555(m, c)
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
	Fn4556(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto B
j:
	P = *(*int32)(unsafe.Add(a, _consts[18]))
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
	X = *(*int32)(unsafe.Add(a, _consts[18]))
	if X != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[23]))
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
	ab = Fn6380(m, h+16, e+16, v)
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
func Fn3897(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, A, c, B, C, D, E, j, F, k, G, l, H, I, J int32
	var K, L, N, O, n, o, P, Q, p, R, f, S, q, r, T, U int32
	var V, s, W, X, Y, t, u, Z, v, g, aa, ab, ac, ad, w, e int32
	var ae, af, ag, h, ah, x, ai, y, aj, ak, al, i int32
	z = m.G0
	d = z - 32
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B == 6 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if 0 <= K {
		goto i
	}
j:
	Y = *(*int32)(unsafe.Add(a, _consts[18]))
	if Y == 0 {
		goto k
	}
l:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if ah == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ai - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4546(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = al + 28
e:
	m.G0 = d + 32
	m.StepsLeft = b
	return i
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if F == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	l = G - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4827(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	i = l1 + 28
	goto e
a:
	m.StepsLeft = b
	return 0
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if L == 1 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = R
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	if p&65280 != 0 {
		goto n
	}
o:
	q = d + 16
	m.StepsLeft = b - 1
	r = Fn679(m, q, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if r != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4547(m, d+16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto j
m:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8505786, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + O
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	o = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	P = *(*int32)(unsafe.Add(a, _consts[18]))
	if P == o {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Q
	goto e
n:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(r)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + V
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	m.StepsLeft = b - 1
	Fn4547(m, q)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 10 {
		goto q
	}
	v = c
	g = t
r:
	switch g {
	case 0:
		w = 8463158
		goto g
	default:
	case 2:
		goto s
	case 3:
		goto t
	case 8:
		goto u
	}
	m.StepsLeft = b - 1
	ad = Fn656(m, g)
	a = m.M
	b = m.StepsLeft
	e = ad
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	Fn4373(m, 8457106, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto l
q:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	v = u + 8
	g = Z
	goto r
g:
	e = w
	goto b
t:
	w = 8477279
	goto g
s:
	e = 8481381
	goto b
u:
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	e = ac + 16
	goto b
}
func Fn3898(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, e, B, C, D, E, k, l, n, F, G, H, I, o int32
	var h, J, K, d, L, N, O, P, Q, p, q, R, S, i, T, r int32
	var U, s, t, V, W, X, u, Y, Z, aa, v, w, ab, x, j, ac int32
	var ad, ae, af, y, f, ag, ah, ai, g int32
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch B - 6 {
	case 0:
		goto f
	default:
		h = e
	case 4:
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J == 0 {
		goto i
	}
	d = h
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if 0 <= N {
		goto k
	}
l:
	aa = *(*int32)(unsafe.Add(a, _consts[18]))
	if aa == 0 {
		goto m
	}
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ah)+8)) = 0
d:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ai + 28
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = l + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if F != 6 {
		h = n
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + I
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	g = l1 + 28
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + E
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	g = l1 + 28
	goto b
i:
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		d = 11295328
		goto j
	}
a:
	m.StepsLeft = b
	return 0
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if O == 1 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	if r&65280 != 0 {
		goto p
	}
q:
	s = c + 16
	m.StepsLeft = b - 1
	t = Fn679(m, s, 1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if t != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto l
o:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8505786, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	q = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	R = *(*int32)(unsafe.Add(a, _consts[18]))
	if R == q {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = S
	goto b
p:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	goto q
r:
	W = *(*int32)(unsafe.Add(a, uint32(t)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + X
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	m.StepsLeft = b - 1
	Fn4547(m, s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
m:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 10 {
		goto s
	}
	x = d
	j = v
t:
	switch j {
	case 0:
		y = 8463158
		goto e
	default:
	case 2:
		goto u
	case 3:
		goto v
	case 8:
		goto w
	}
	m.StepsLeft = b - 1
	af = Fn656(m, j)
	a = m.M
	b = m.StepsLeft
	f = af
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn4373(m, 8457106, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
s:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	x = w + 8
	j = ab
	goto t
e:
	f = y
	goto c
v:
	y = 8477279
	goto e
u:
	f = 8481381
	goto c
w:
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	f = ae + 16
	goto c
}
func Fn3930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, d, u, v, w, i, x, y, z, A, B, j int32
	var k, l, C, f, n, D, e, E, F, G, H, I, J, K, L, g int32
	var o, N, h, O, P, Q, R, S, T, p, U, V, W, X, Y int32
	_ = R
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	m.StepsLeft = b - 1
	d = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	if v != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j&65280 == 0 {
		e = d
		goto d
	}
	if j&255 == 10 {
		goto h
	}
	f = d
i:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	e = f
d:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if H&1 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4620(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if K == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	g = l4 + L
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if o&65280 == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, c, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = T - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	if p == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d != c+16 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4547(m, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if i == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4530(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+B)+8)) = 1
	goto c
m:
	m.StepsLeft = b - 1
	Fn4270(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = k + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if C == 0 {
		e = l
		goto d
	}
	f = l
	goto i
j:
	m.StepsLeft = b - 1
	Fn4618(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn4270(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3932(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, g, z, A, e, o, p, B, C, f, D, q, E, r int32
	var h, F, G, i, H, I, J, K, j, d, L, N, k, O, P, Q int32
	var R, l, S, s, t, T, U, V, W, u, X, Y, n, Z, v, aa int32
	var w, ab, ac, ad int32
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
		goto d
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3389(m, e, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if Z == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4546(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return ad + 28
g:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	e = A
	goto h
i:
	m.StepsLeft = b - 1
	Fn3171(m, o, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		f = 11295328
		goto j
	}
a:
	m.StepsLeft = b
	return 0
f:
	L = *(*int32)(unsafe.Add(a, uint32(h)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+36))
	m.StepsLeft = b - 1
	k = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if k != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3930(m, h, j, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if V&64 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	u = W - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	i = Fn4567(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i != 0 {
		j = i
		d = i
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I&6 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 0
	goto b
k:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if E != 8 {
		goto l
	}
	r = q + 8
	goto d
n:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	j = G
	d = 0
	goto f
m:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if P == 15 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto p
	}
	t = 0
q:
	m.StepsLeft = b - 1
	Fn3503(m, k, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 1
	goto c
p:
	S = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if S&33554431 != 0 {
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
func Fn3937(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3389(m, f, e, l1, l0)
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
	Fn4546(m, W)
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
	Fn3930(m, g, i, c, l1, l0)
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
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	h = Fn4567(m, e)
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
	Fn3503(m, j, r, l1, l0)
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
func Fn3942(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3389(m, e, f, l1, l0)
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
	Fn4546(m, Z)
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
	Fn3171(m, o, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		f = 11295328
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
	Fn3940(m, h, j, c, l1, l0)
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
	Fn4827(m, d)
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
	i = Fn4567(m, f)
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
	Fn3505(m, k, t, l1, l0)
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
func Fn3972(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4567(m, f)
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
	Fn4827(m, d)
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
	Fn4546(m, S)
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
	Fn4546(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	Z = *(*int32)(unsafe.Add(a, _consts[18]))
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
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if ac != 1 {
		x = v
		goto e
	}
	y = v
l:
	m.StepsLeft = b - 1
	ae = Fn3194(m, l0, y)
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
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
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
func Fn3978(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4546(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
d:
	V = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if Y != 1 {
		w = u
		goto e
	}
	x = u
k:
	m.StepsLeft = b - 1
	aa = Fn3194(m, l0, x)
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
	Fn4827(m, d)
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
	h = Fn4567(m, g)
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
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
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
func Fn3986(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, c, v, w, j, k, f, x, y, z, A, B, C, D, E int32
	var F, G, H, I, d, J, K, g, L, l, N, n, O, P, Q, R int32
	var S, o, T, p, U, V, W, X, h, Y, q, Z, r, aa, ab, s int32
	var i, ac, t float64
	var ad int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + u
	c = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch v - 3 {
	case 0:
		goto b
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
	}
n:
	d = 0
a:
	J = *(*int32)(unsafe.Add(a, _consts[18]))
	if J != 0 {
		goto o
	}
	if d != 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if Y == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Z - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4546(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
d:
	s = l1 + 28
q:
	m.StepsLeft = b
	return s
b:
	d = 1
	goto a
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(I != 0)
	goto a
m:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	c = H + 8
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	d = base.B2i32(G != 0)
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	if C == 17 {
		goto b
	}
	m.StepsLeft = b - 1
	D = Fn4585(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	d = D
	goto a
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	d = base.B2i32(z != 0)
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto b
	}
	f = 0
	if k == f {
		d = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if x == 48 {
		d = f
		goto a
	}
	goto b
h:
	i = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(i, i) != 0 {
		goto r
	}
	t = i
s:
	if base.F64_ne(t, float64(0)) != 0 {
		goto b
	}
	goto n
r:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		ac = *(*float64)(unsafe.Add(a, uint32(c)))
		t = ac
		goto s
	}
c:
	m.StepsLeft = b
	return 0
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if L == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	n = N - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4546(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R
p:
	ad = *(*int64)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + S
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(o))) = ad
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if U != 1 {
		s = p
		goto q
	}
	m.StepsLeft = b - 1
	V = Fn3194(m, l0, p)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	m.StepsLeft = b
	return V
}
func Fn3987(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, v, w, o, f, x, e, c, y, z, p, q, g, A int32
	var B, C, D, E, F, G, H, I, J, K, L, d, N, O, P, h int32
	var Q, R, i, r, S, s, T, U, V, t int32
	var j, W, u float64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if n == 0 {
		goto d
	}
	o = n
	f = l
e:
	if o&255 == 10 {
		goto f
	}
	e = f
g:
	c = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 3 {
	case 0:
		goto b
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
p:
	d = 0
a:
	N = *(*int32)(unsafe.Add(a, _consts[18]))
	if N != 0 {
		goto q
	}
	if d != 0 {
		goto r
	}
	t = l1 + 28
s:
	m.StepsLeft = b
	return t
d:
	m.StepsLeft = b - 1
	Fn3171(m, k, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
		o = w
		f = 11295328
		goto e
	}
c:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	e = x + 8
	goto g
b:
	d = 1
	goto a
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(L != 0)
	goto a
o:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	c = K + 8
	goto h
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d = base.B2i32(J != 0)
	goto a
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+72))
	if F == 17 {
		goto b
	}
	m.StepsLeft = b - 1
	G = Fn4585(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	d = G
	goto a
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	d = base.B2i32(C != 0)
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 1 < uint32(q) {
		goto b
	}
	g = 0
	if q == g {
		d = g
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if A == 48 {
		d = g
		goto a
	}
	goto b
j:
	j = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(j, j) != 0 {
		goto t
	}
	u = j
u:
	if base.F64_ne(u, float64(0)) != 0 {
		goto b
	}
	goto p
t:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	u = W
	goto u
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P
r:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + R
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if r&65280 != 0 {
		goto v
	}
w:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if T != 1 {
		t = s
		goto s
	}
	m.StepsLeft = b - 1
	U = Fn3194(m, l0, s)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	m.StepsLeft = b
	return U
v:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
	goto w
}
func Fn4003(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, t, u, v, w, x, y, z, A, d, j, B, k, e, l, C int32
	var n, f, D, E, g, h, F, o, G, H, i, I, p, J, q, K int32
	var L, N, r, O, P, Q, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if t&2 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4547(m, b+56)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4547(m, b+72)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	if z&16 != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	if n&65280 == 0 {
		goto b
	}
	f = l
g:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + E
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	if o&65280 != 0 {
		goto h
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if I == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	q = J - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	Fn4546(m, K)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if N != 4 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r <= O {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
e:
	m.StepsLeft = c - 1
	u = Fn4002(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = c
		return u
	}
a:
	m.StepsLeft = c
	return 0
f:
	m.StepsLeft = c - 1
	Fn4365(m, 8, 8494935, 0)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if k&65280 != 0 {
		f = j
		goto g
	}
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1
	goto k
}
func Fn4005(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4547(m, b+56)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4547(m, b+72)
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
	Fn3171(m, p, l0)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	h = 11295328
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
	x = Fn4002(m, l0, l1)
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
	Fn4365(m, 8, 8494935, 0)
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
func Fn4053(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn3169(m, c+20, n, 2, l1, l0)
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
	r = *(*int32)(unsafe.Add(a, _consts[69]))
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
	X = Fn4293(m, W, i)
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
	Fn3137(m, e, 8392687)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	k = 11295328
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
	K = Fn4664(m, J, c+28, c+24, 0)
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
	Fn4371(m, 0, 8451884, c)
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
	S = Fn3101(m)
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
func Fn4079(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, W, f, X, Y, Z, d, aa, w, ab, ac, ad, k, x, ae int32
	var y, z, l, n, A, af, ag, B, ah, C, ai, e, D, aj, ak, o int32
	var p, al, E, q, F, g, h, am, G, an, ao, H, r, I, s, t int32
	var ap, J, aq, ar, i, as, at, K, au, av, aw, ax, ay, az, aA, L int32
	var aB, aC, N, O, aD, P, u, aE, aF, aG, aH, Q, j, R, aI, aJ int32
	var S, aK, aL, v, aM, T, aN, U, aO, aP, aQ int32
	_ = aj
	V = m.G0
	c = V - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch X - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N == 10 {
		goto n
	}
	P = f
	u = N
o:
	switch u {
	case 0:
		Q = 8463158
		goto d
	default:
	case 2:
		goto p
	case 3:
		goto q
	case 8:
		goto r
	}
	m.StepsLeft = b - 1
	aH = Fn656(m, u)
	a = m.M
	b = m.StepsLeft
	j = aH
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	if aC != 0 {
		goto s
	}
	R = 8403711
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	m.StepsLeft = b - 1
	Fn4373(m, 8455767, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = l0 + aJ
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 4
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(S))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aM == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aN - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4546(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 32
	m.StepsLeft = b
	return aQ + 28
l:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = *(*int32)(unsafe.Add(a, uint32(aa)+76))
	if w == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ab = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, c+28)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	if ad == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto b
k:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	goto b
f:
	k = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, _consts[70]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if y == k {
		goto u
	}
	z = y + 1
	l = k
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = z - 1
	A = 0
	if n == A {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(x)+288))
	ag = *(*int32)(unsafe.Add(a, uint32(af+l)))
	if ag != ae {
		z = n
		l = l + 4
		goto v
	}
w:
	B = base.B2i32(n != A)
x:
	if B == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = ah + 44
	ai = *(*int32)(unsafe.Add(a, _consts[17]))
	e = *(*int32)(unsafe.Add(a, uint32(ai)+304))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D == 0 {
		goto y
	}
	o = D
z:
	p = *(*int32)(unsafe.Add(a, uint32(C)+16))
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(p+(al|o)<<2)))
	if E == -1 {
		goto g
	}
	q = E + p
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F == e {
		s = q
		goto h
	}
	g = q
	h = F
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(am != o) != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G != an {
		goto i
	}
	m.StepsLeft = b - 1
	ao = Fn6380(m, h+16, e+16, G)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		s = g
		goto h
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H == -1 {
		goto g
	}
	r = H + p
	I = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if I != e {
		g = r
		h = I
		goto A
	}
	s = r
h:
	t = s
B:
	if t != 0 {
		goto C
	}
	J = k
D:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = 0
	m.StepsLeft = b - 1
	Fn3107(m, J, d, ar, c+8, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	K = at - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K == 0 {
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if av&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4530(m, d)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
j:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ax == 4 {
		goto F
	}
	m.StepsLeft = b - 1
	az = Fn4559(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	L = az
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	m.StepsLeft = b - 1
	Fn4547(m, c+8)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
u:
	B = 0
	goto x
y:
	m.StepsLeft = b - 1
	aj = Fn4386(m, e)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = ak
	goto z
g:
	t = 0
	goto B
C:
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	J = ap
	goto D
E:
	m.StepsLeft = b - 1
	Fn4270(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto j
F:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = ay
	goto G
n:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	P = O + 8
	u = aD
	goto o
d:
	j = Q
	goto c
q:
	Q = 8477279
	goto d
p:
	j = 8481381
	goto c
r:
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	j = aG + 16
	goto c
s:
	R = 8474554
	goto t
}
func Fn4080(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, U, e, v, V, W, d, X, w, Y, Z, aa, k, x, ab int32
	var y, z, l, n, A, ac, ad, B, ae, C, af, f, D, ag, ah, o int32
	var p, ai, E, q, F, g, h, aj, G, ak, al, H, r, I, s, t int32
	var am, J, an, ao, i, ap, aq, K, ar, as, at, au, av, aw, ax, L int32
	var ay, az, aA, aB, N, O, aC, P, u, aD, aE, aF, aG, Q, j, R int32
	var aH, aI, S, aJ, aK int32
	_ = ag
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + U
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch v - 7 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto c
	case 3:
		goto n
	default:
	}
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if N == 10 {
		goto o
	}
	P = e
	u = N
p:
	switch u {
	case 0:
		Q = 8463158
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
	aG = Fn656(m, u)
	a = m.M
	b = m.StepsLeft
	j = aG
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	if aB != 0 {
		goto t
	}
	R = 8403711
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	m.StepsLeft = b - 1
	Fn4373(m, 8455767, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = l0 + aI
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 32
	m.StepsLeft = b
	return aK + 28
n:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	e = az + 8
	goto k
m:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = *(*int32)(unsafe.Add(a, uint32(X)+76))
	if w == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Y = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, c+28)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[18]))
	if aa == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto b
l:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	goto b
f:
	k = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, _consts[70]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if y == k {
		goto v
	}
	z = y + 1
	l = k
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = z - 1
	A = 0
	if n == A {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)+288))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+l)))
	if ad != ab {
		z = n
		l = l + 4
		goto w
	}
x:
	B = base.B2i32(n != A)
y:
	if B == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = ae + 44
	af = *(*int32)(unsafe.Add(a, _consts[17]))
	f = *(*int32)(unsafe.Add(a, uint32(af)+304))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if D == 0 {
		goto z
	}
	o = D
A:
	p = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(p+(ai|o)<<2)))
	if E == -1 {
		goto g
	}
	q = E + p
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F == f {
		s = q
		goto h
	}
	g = q
	h = F
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(aj != o) != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if G != ak {
		goto i
	}
	m.StepsLeft = b - 1
	al = Fn6380(m, h+16, f+16, G)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		s = g
		goto h
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H == -1 {
		goto g
	}
	r = H + p
	I = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if I != f {
		g = r
		h = I
		goto B
	}
	s = r
h:
	t = s
C:
	if t != 0 {
		goto D
	}
	J = k
E:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = 0
	m.StepsLeft = b - 1
	Fn3107(m, J, d, ao, c+8, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	K = aq - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K == 0 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if as&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4530(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
j:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if au == 4 {
		goto G
	}
	m.StepsLeft = b - 1
	aw = Fn4559(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	L = aw
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	m.StepsLeft = b - 1
	Fn4547(m, c+8)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
v:
	B = 0
	goto y
z:
	m.StepsLeft = b - 1
	ag = Fn4386(m, f)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = ah
	goto A
g:
	t = 0
	goto C
D:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	J = am
	goto E
F:
	m.StepsLeft = b - 1
	Fn4270(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto j
G:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = av
	goto H
o:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	P = O + 8
	u = aC
	goto p
e:
	j = Q
	goto d
r:
	Q = 8477279
	goto e
q:
	j = 8481381
	goto d
s:
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	j = aF + 16
	goto d
t:
	R = 8474554
	goto u
}
func Fn4118(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, k, d, e, f, w, x, g, l, y, z, c, A, B, C, h int32
	var D, n, E, o, F, G, H, I, p, q, i, J, K, r, L, s int32
	var N, O, P, Q, R, S, T, U, j, V, t, W, u, X, Y, Z int32
	var aa, ab int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if e&6 != 0 {
		goto f
	}
	if e != 8 {
		goto g
	}
	g = l0 + d
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3623(m, d, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = 11295328
a:
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	if A != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[71]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = *(*int32)(unsafe.Add(a, uint32(I+p<<2)))
	i = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if i&1 != 0 {
		goto j
	}
	r = i
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if L == 1 {
		goto l
	}
	s = 11200352
m:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(r+N<<2)))
	if O != 3 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, _consts[72]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+p<<2)))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32))(m, k, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if T&6 == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if V == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	u = W - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
c:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if Z == 1 {
		goto p
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ab + 28
f:
	if e == 2 {
		goto q
	}
	f = l0 + d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 10 {
		c = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	c = x + 8
	goto a
q:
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
	if l != 10 {
		c = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	c = y + 8
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if B&6 == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if D == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4546(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H
j:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(J+i)))
	r = K
	goto k
l:
	s = 11200356
	goto m
n:
	m.StepsLeft = b - 1
	Fn3144(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn3180(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn4326(m *base.Module, l0 int32, l1 int32) {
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
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn4323(m, Q)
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
	Fn659(m)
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
	Fn4869(m, d)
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
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn4437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	K = Fn4387(m, l1+16, J)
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
	W = Fn4440(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto b
r:
	m.StepsLeft = b - 1
	S = Fn4419(m, l0, 0)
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
	L = Fn4418(m, l0, 0)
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
func Fn4438(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, L, s, N, O, h, t, P, u, i, v, d, e, Q, j int32
	var R, k, l, n, w, x, y, o, z, p, A, q, B, c, S, T int32
	var r, C, U, V, W, X, Y, Z, aa, ab, ac, ad, D, E, ae, F int32
	var G, f, H, af, I, ag, g, ah, ai, aj int32
	_, _, _ = N, V, Z
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s&12 != 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(h+(t|P)<<2)))
	if u == -1 {
		goto a
	}
	i = u + h
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if v == l1 {
		c = i
		goto d
	}
	d = i
	e = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(Q != t) != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != R {
		goto e
	}
	k = 0
	if j == k {
		p = k
		goto f
	}
	l = e + 16
	n = l1 + 16
	w = j
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x == y {
		goto l
	}
	p = x - y
f:
	if p == 0 {
		c = d
		goto d
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == -1 {
		goto a
	}
	q = A + h
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if B != l1 {
		d = q
		e = B
		goto j
	}
	c = q
d:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S == 12 {
		goto m
	}
	r = c
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C != 0 {
		goto o
	}
p:
	g = r
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ah
	m.StepsLeft = b
	return
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	L = Fn4387(m, l1+16, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	goto h
b:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ab&64 == 0 {
		goto r
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D + E
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae + E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = D * 24
	f = F + G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = F + (H|af)<<2
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	g = f
	goto q
a:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(X) < uint32(Y) {
		goto b
	}
	m.StepsLeft = b - 1
	Z = Fn4440(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	goto b
t:
	m.StepsLeft = b - 1
	V = Fn4419(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto a
i:
	if s&8 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	N = Fn4418(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
l:
	o = 1
	z = w - o
	if z != 0 {
		l = l + o
		n = n + o
		w = z
		goto k
	}
	p = k
	goto f
m:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	r = T
	goto n
o:
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	goto p
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad & -17
	goto s
}
func Fn4580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = c - 1
	Fn4371(m, at, 8446412, 0)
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
	ag = Fn4573(m, b, d+16)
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
	ak = Fn4573(m, e, d)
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
	Fn4574(m, 8565129, b, e)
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
	Fn4547(m, l0)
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
func Fn4630(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn4553(m, t, J, b+20, b+8, u, b+28, u)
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
	j = Fn4553(m, l1+w, N, b+w, b, x, b+24, x)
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
func Fn4672(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, r, s, t, h, u, v, e, w, i, x, y, j, k int32
	var z, A, l, n, f, g, B, C, D, o, E, F, p, G, H int32
	_ = B
	q = m.G0
	c = q - 80
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&33554431 == 0 {
		goto b
	}
	if d&16384 != 0 {
		goto c
	}
	if d&131072 != 0 {
		goto d
	}
	if l0|l2 == 0 {
		goto e
	}
	if d&114687 == 1022 {
		goto f
	}
	i = 0
g:
	if i != 0 {
		goto b
	}
	if l0 != 0 {
		goto h
	}
	g = 0
	m.StepsLeft = b - 1
	B = Fn4673(m, g, 124, g, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8571263, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[74]))
	if F != 0 {
		goto j
	}
	p = 8451407
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8448196, c+32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	D = *(*int32)(unsafe.Add(a, _consts[74]))
	if D != 0 {
		goto m
	}
	o = 8451407
n:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8571357, c+48)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l0 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if r == 1 {
		goto o
	}
p:
	t = *(*int32)(unsafe.Add(a, _consts[74]))
	if t != 0 {
		goto q
	}
	h = 8451407
r:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8478743, c - -64)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if s == 1 {
		goto l
	}
	goto p
q:
	h = 8497057
	goto r
a:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, _consts[74]))
	if v != 0 {
		goto s
	}
	e = 8451407
t:
	if d&2 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8478701, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	e = 8497057
	goto t
f:
	i = l0
	goto g
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if x == 1 {
		goto u
	}
v:
	j = 0
	m.StepsLeft = b - 1
	k = Fn4673(m, j, 124, l0, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A != 1 {
		goto b
	}
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(k)+27)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	f = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	goto b
u:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if int32(uint32(d)>>(uint(y)%32))&1 != 0 {
		goto b
	}
	goto v
m:
	o = 8497057
	goto n
j:
	p = 8497057
	goto k
}
func Fn4760(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, d, T, U, V, E, W, az, aA, aB, l, F, X, aC, Y, aD int32
	var aE, aF, r, Z, aa, aG, ab, aH, ac, s, aI, aJ, aK, aL, aM, aN int32
	var n, c, aO, ad, aP, ae, af, ag, G, ah, aQ, aR, aS, o, H, ai int32
	var aT, aj, aU, aV, aW, t, ak, al, aX, am, aY, an, u, aZ, a0, a1 int32
	var I, g, e, v, a2, w, J, x, a3, y, K, z, a4, ao, A, L int32
	var B, a5, ap, h, i, p, a6, C, N, a7, aq, ar, as, at, O, au int32
	var P, j, k, D, av, a8, aw, ax, Q, R, S, a9, ba, bb, bc, bd int32
	var q, be, bf, bg, bh, bi, f int32
	ay = m.G0
	d = ay - 48
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+260))
	E = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if T == E {
		goto i
	}
	l = T
	F = U
j:
	X = *(*int32)(unsafe.Add(a, uint32(F)+264))
	aC = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if aC == l {
		goto k
	}
	r = l
	Z = F
l:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if aG != r {
		goto m
	}
	ab = 16
	m.StepsLeft = b - 1
	aH = Fn4594(m, l0+ab, r, aa+ab, r)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		goto n
	}
	ac = 3
o:
	s = ac
f:
	if s != 0 {
		goto p
	}
	switch l1 {
	case 0:
		goto q
	default:
	case 2:
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[76]))
	if I == 0 {
		goto d
	}
	g = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = 0
	if base.B2i32(g&3 == v)|base.B2i32(e == v) == v {
		goto r
	}
	h = g
	i = e
	p = base.B2i32(e != v)
e:
	if p == 0 {
		goto h
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(92 == a6)|base.B2i32(uint32(i) < 4) == 0 {
		goto s
	}
	au = h
	P = i
t:
	if P == 0 {
		goto h
	}
	j = au
	k = P
c:
	D = j
	av = k
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if 92 == a8 {
		goto v
	}
	aw = 1
	ax = av - aw
	if ax != 0 {
		D = D + aw
		av = ax
		goto u
	}
h:
	Q = 0
w:
	if Q != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	q = Fn4403(m, I, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bf&64 != 0 {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
y:
	f = q
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return f
i:
	W = 16
	m.StepsLeft = b - 1
	az = Fn4594(m, l0+W, E, V+W, E)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		aA = *(*int32)(unsafe.Add(a, _consts[17]))
		aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		l = aB
		F = aA
		goto j
	}
	s = 1
	goto f
k:
	Y = 16
	m.StepsLeft = b - 1
	aD = Fn4594(m, l0+Y, l, X+Y, l)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		aE = *(*int32)(unsafe.Add(a, _consts[17]))
		aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		r = aF
		Z = aE
		goto l
	}
	s = 2
	goto f
m:
	s = 0
	goto f
n:
	ac = 0
	goto o
p:
	switch l1 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aK&64 != 0 {
		f = l0
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL + 1
	f = l0
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8487177, d+32)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8487218, d+16)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	bh = Fn4702(m, l0)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = bh
	goto b
q:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aM == 92 {
		goto B
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if a0&64 != 0 {
		f = l0
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1 + 1
	f = l0
	goto b
B:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = aN - 1
	m.StepsLeft = b - 1
	c = Fn4873(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	ad = c + 16
	if n != 0 {
		goto C
	}
D:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(n+ad))) = uint8(aP)
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, _consts[17]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+260))
	G = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if ae == G {
		goto E
	}
	o = ae
	H = af
F:
	ai = *(*int32)(unsafe.Add(a, uint32(H)+264))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aT == o {
		goto G
	}
	t = o
	ak = H
H:
	al = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	aX = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if aX != t {
		goto I
	}
	am = 16
	m.StepsLeft = b - 1
	aY = Fn4594(m, c+am, t, al+am, t)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto J
	}
	an = 3
K:
	u = an
g:
	if u == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8487218, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.MemoryCopy(m, ad, l0+17, n)
	goto D
E:
	ah = 16
	m.StepsLeft = b - 1
	aQ = Fn4594(m, c+ah, G, ag+ah, G)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		aR = *(*int32)(unsafe.Add(a, _consts[17]))
		aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
		o = aS
		H = aR
		goto F
	}
	u = 1
	goto g
G:
	aj = 16
	m.StepsLeft = b - 1
	aU = Fn4594(m, c+aj, o, ai+aj, o)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		aV = *(*int32)(unsafe.Add(a, _consts[17]))
		aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
		t = aW
		ak = aV
		goto H
	}
	u = 2
	goto g
I:
	u = 0
	goto g
J:
	an = 0
	goto K
L:
	f = c
	goto b
r:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a2 == 92 {
		goto M
	}
	w = e - 1
	J = 0
	x = l0 + 17
	if base.B2i32(x&3 == J)|base.B2i32(w == J) != 0 {
		h = x
		i = w
		p = base.B2i32(w != J)
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a3 == 92 {
		j = x
		k = w
		goto c
	}
	y = e - 2
	K = 0
	z = l0 + 18
	if base.B2i32(z&3 == K)|base.B2i32(y == K) != 0 {
		h = z
		i = y
		p = base.B2i32(y != K)
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if a4 == 92 {
		j = z
		k = y
		goto c
	}
	ao = 3
	A = e - ao
	L = 0
	B = l0 + 19
	if base.B2i32(B&ao == L)|base.B2i32(A == L) != 0 {
		h = B
		i = A
		p = base.B2i32(A != L)
		goto e
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a5 == 92 {
		j = B
		k = A
		goto c
	}
	ap = e - 4
	h = l0 + 20
	i = ap
	p = base.B2i32(ap != 0)
	goto e
M:
	j = g
	k = e
	goto c
s:
	C = h
	N = i
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	aq = a7 ^ 1549556828
	ar = -2139062144
	if (16843008-aq|aq)&ar != ar {
		j = C
		k = N
		goto c
	}
	as = 4
	at = C + as
	O = N - as
	if 3 < uint32(O) {
		C = at
		N = O
		goto N
	}
	au = at
	P = O
	goto t
v:
	Q = D
	goto w
x:
	R = Q - g
	m.StepsLeft = b - 1
	S = Fn4401(m, I, g, R)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if S == 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bc = Fn4753(m, S+16, ba, g+R+1, bb+(R^-1))
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	f = bc
	goto b
}
func Fn4783(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4711(m, l0, l1)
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
	V = Fn4570(m, x)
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
	aa = Fn4570(m, z)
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
	Fn4827(m, c)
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
	Fn4827(m, d)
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
	am = *(*int32)(unsafe.Add(a, _consts[17]))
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
	ao = Fn6380(m, v+I, w+I, H)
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
	ap = Fn4713(m, h+8, l1, 0)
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
	at = Fn4728(m, l0, 31, h+8, 0)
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
	ar = Fn4720(m, l0, l1, K, K)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, r, e, s, t, g, u, v, f, h, w, i, x, j, y, c int32
	var k, z, l, n, A, o, p, d, q int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if base.B2i32(l4 == 0)|base.B2i32(uint32(b) < 192) != 0 {
		c = b
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	e = r & 63
	if b&32 == 0 {
		goto d
	}
	if b&16 == 0 {
		goto e
	}
	if b&8 == 0 {
		goto f
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	f = 63
	h = v & f
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	i = w & f
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	j = x & f
	if b&4 == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	c = y&63 | (b<<30&1073741824 | e<<24 | j<<18 | i<<12 | h<<6)
b:
	if l1 == 2 {
		goto h
	}
	n = 1
	switch c - 10 {
	case 0, 1, 2:
		d = n
		goto a
	case 3:
		goto i
	default:
	}
	if uint32(c-8232) < 2 {
		goto j
	}
	if c == 133 {
		goto k
	}
	return 0
d:
	c = b<<6&1984 | e
	goto b
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	c = s&63 | (b<<12&61440 | e<<6)
	goto b
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	g = 63
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	c = t&g | (b<<18&1835008 | e<<12 | u&g<<6)
	goto b
g:
	c = b<<24&50331648 | e<<18 | j<<12 | i<<6 | h
	goto b
c:
	return q
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	q = 1
	goto c
h:
	k = 1
	switch c - 10 {
	case 0:
		d = k
		goto a
	default:
		q = 0
		goto c
	case 3:
	}
	if uint32(l2-1) <= uint32(l0) {
		d = k
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if z == 10 {
		goto l
	}
	l = 1
m:
	d = l
	goto a
l:
	l = 2
	goto m
j:
	d = 3
	goto a
k:
	if l4 != 0 {
		goto n
	}
	p = 1
o:
	d = p
	goto a
i:
	if uint32(l2-1) <= uint32(l0) {
		d = n
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if A == 10 {
		goto p
	}
	o = 1
q:
	d = o
	goto a
p:
	o = 2
	goto q
n:
	p = 2
	goto o
}
func Fn4952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[77]))))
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
	ah = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[78])))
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
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[77]))))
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
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[77]))))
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
	h = Fn4959(m, R+q+3, S)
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
	ay = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[78])))
	R = ay
	goto D
E:
	m.StepsLeft = c - 1
	V = Fn4952(m, h, u+12, w+(base.B2i32(e == 127)|base.B2i32(e == 131)))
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
func Fn4985(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, H, c, g, I, i, J, K, n, o, L, p, j, N, O, q int32
	var r, P, s, h, k, Q, R, t, S, T, l, U, V, u, W, X int32
	var v, w, f, d, Y, x, Z, aa, ab, ac, ad, y, z, A, B, C int32
	var D, E, F, G, ae int32
	e = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-6) <= 4294967291 {
		goto e
	}
	i = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 6 {
		goto f
	}
	n = 1
	m.StepsLeft = b - 1
	o = Fn678(m, i, n)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if o == 0 {
		y = i
		z = n
		goto d
	}
	p = o
g:
	j = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 6 {
		goto h
	}
	q = 2
	m.StepsLeft = b - 1
	r = Fn678(m, j, q)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if r == 0 {
		y = j
		z = q
		goto d
	}
	s = r
i:
	if g == 2 {
		f = e
		goto b
	}
	h = l0 + 80
	if uint32(g) < 4 {
		f = h
		goto b
	}
	k = l0 + 96
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Q == 4 {
		goto j
	}
	t = 4
	m.StepsLeft = b - 1
	S = Fn685(m, k, c+12, t)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		v = k
		w = t
		goto k
	}
l:
	if g != 5 {
		f = h
		goto b
	}
	l = l0 + 112
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if U == 4 {
		goto m
	}
	u = 5
	m.StepsLeft = b - 1
	W = Fn685(m, l, c+8, u)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		f = h
		goto b
	}
	v = l
	w = u
k:
	A = v
	B = w
	C = 0
n:
	D = C
	E = A
	F = B
	G = 9
o:
	m.StepsLeft = b - 1
	Fn661(m, G, F, 0, D, E)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn660(m, 2, 5)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		D = 0
		E = e
		F = e
		G = 1
		goto o
	}
a:
	m.StepsLeft = b
	return
d:
	A = y
	B = z
	C = 4
	goto n
f:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	p = K
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	s = O
	goto i
b:
	m.StepsLeft = b - 1
	d = Fn4974(m, p)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == -2147483648 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4977(m, d, s, l1, f, l2, ab, x)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ad - 1
	goto c
j:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	f = h
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
	m.StepsLeft = b - 1
	Fn668(m, 5, 8516904, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4992(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = Fn678(m, e, q)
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
	w = Fn678(m, f, v)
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
	B = Fn678(m, g, A)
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
	ab = Fn685(m, i, c+12, 4)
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
	Fn4993(m, l1, u, t, z, y, E, D, J, K, l2)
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
	Fn661(m, p, o, 0, l, n)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto x
d:
	m.StepsLeft = b - 1
	Fn660(m, 3, 5)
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
func Fn4994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, H, c, e, I, x, J, K, h, y, L, N, i, o, p, f int32
	var O, z, P, Q, j, A, R, S, k, q, r, g, T, B, U, V int32
	var C, W, X, s, t, u, D, Y, l, n, E, F, G, Z, v, w int32
	var aa, ab int32
	d = 0
	H = m.G0
	c = H - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch I - 6 {
	case 0:
		i = l1
		o = e
		p = d
		goto b
	case 1:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	if x&65280 != 0 {
		goto h
	}
i:
	h = c + 32
	m.StepsLeft = b - 1
	y = Fn691(m, h, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if y != 0 {
		i = h
		o = y
		p = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn666(m, 1, 26, h)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	E = h
	F = l2
	G = l3
j:
	m.StepsLeft = b - 1
	Fn4547(m, E)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = F
	w = G
k:
	if c+16 == v {
		goto l
	}
m:
	if w == c {
		goto n
	}
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch O - 6 {
	case 0:
		k = l2
		q = f
		r = d
		goto c
	case 1:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	if z&65280 != 0 {
		goto p
	}
q:
	j = c + 16
	m.StepsLeft = b - 1
	A = Fn691(m, j, 2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if A != 0 {
		k = j
		q = A
		r = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn666(m, 2, 26, j)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = j
	n = l3
f:
	if i != c+32 {
		v = l
		w = n
		goto k
	}
	E = i
	F = l
	G = n
	goto j
g:
	i = l1
	o = 0
	p = e
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
	goto i
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch T - 6 {
	case 0:
		s = l3
		t = g
		u = d
		goto d
	case 1:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	U = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	if B&65280 != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	C = Fn691(m, c, 3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if C != 0 {
		s = c
		t = C
		u = 0
		goto d
	}
	m.StepsLeft = b - 1
	Fn666(m, 3, 26, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = k
	n = c
	goto f
o:
	k = l2
	q = 0
	r = f
	goto c
p:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
	goto q
d:
	D = 0
	m.StepsLeft = b - 1
	Fn4993(m, l0, p, o, r, q, u, t, -1, D, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = k
	n = s
	goto f
r:
	s = l3
	t = 0
	u = g
	goto d
s:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
	goto t
l:
	m.StepsLeft = b - 1
	Fn4547(m, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4547(m, w)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, j, c, O, P, Q, k, R, l, S, y, n, T, q, e, z int32
	var A, B, C, r, D, E, F, s, G, H, U, g, I, V, W, J int32
	var X, h, d, Y, Z, aa, ab, ac, ad, ae, t, af, ag, ah, ai, aj int32
	var ak, al, am, K, f, an, u, ao, ap, aq, v, ar, i, as, L, at int32
	var o, p, w, au, av, x, aw, ax, ay, az, aA int32
	_, _ = ad, ai
	N = m.G0
	j = N - 1024
	m.G0 = j
	m.StepsLeft = a - 1
	c = Fn5200(m, l1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	if l5 == 0 {
		h = 0
		goto e
	}
	if l2&3 == 0 {
		e = l2
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if Q == 0 {
		goto h
	}
	k = l2 + 1
	if k&3 == 0 {
		e = k
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if R == 0 {
		g = k
		goto d
	}
	l = l2 + 2
	if l&3 == 0 {
		e = l
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if S == 0 {
		g = l
		goto d
	}
	y = 3
	n = l2 + y
	if n&y == 0 {
		e = n
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if T == 0 {
		g = n
		goto d
	}
	q = l2 + 4
	if q&3 != 0 {
		g = q
		goto d
	}
	e = q
c:
	z = e - 5
	A = e - 4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	r = A + B
	D = *(*int32)(unsafe.Add(b, uint32(r)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = r
		goto i
	}
	F = C
	s = r
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	U = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if U != 0 {
		F = H
		s = s + G
		goto j
	}
	g = H
d:
	I = g - l2
k:
	if I != l3 {
		goto l
	}
	W = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	J = Fn3062(m, l2, 8519340, 8, 0, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if J != 0 {
		h = J
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
b:
	m.G0 = j + 1024
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn668(m, 1, 8460673, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	d = Fn5210(m, c)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	m.T0[Z].(func(*base.Module, int32, int32))(m, d, l6)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, _consts[18]))
	if ab != 0 {
		goto m
	}
	if l5 != 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[al].(func(*base.Module, int32, int32, int32))(m, d, l2, l3)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
n:
	K = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	f = Fn4873(m, K&-8+24)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	u = f + 16
	ao = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	m.T0[ao].(func(*base.Module, int32, int32))(m, u, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5211(m, c, d)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if l4 != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	i = Fn4876(m, v, 2, 24)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = v << 1
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(i))) = 94489280513
	L = i + 16
	at = *(*int32)(unsafe.Add(b, uint32(c)+32))
	o = L
	p = u
	w = at
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w != 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(b, uint32(c)+32))
	az = 0
	*(*uint8)(unsafe.Add(b, uint32(L+ay<<1))) = uint8(az)
	m.StepsLeft = a - 1
	Fn4827(m, f)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	goto b
h:
	I = 0
	goto k
l:
	m.StepsLeft = a - 1
	Fn668(m, 2, 8424068, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Fn5211(m, c, d)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	ad = Fn3023(m, h, 3)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn3029(m, h, j, 1024)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 0 < t {
		goto r
	}
	m.StepsLeft = a - 1
	ai = Fn3023(m, h, 3)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 <= t {
		goto n
	}
	m.StepsLeft = a - 1
	Fn5211(m, c, d)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	goto b
r:
	ag = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[ag].(func(*base.Module, int32, int32, int32))(m, d, j, t)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto f
o:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	ar = 0
	*(*uint8)(unsafe.Add(b, uint32(v+u))) = uint8(ar)
	goto b
q:
	au = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	av = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(au)>>4))+uint32(_consts[79]))))
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(av)
	x = 1
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(aw&15)+uint32(_consts[79]))))
	*(*uint8)(unsafe.Add(b, uint32(o+x))) = uint8(ax)
	o = o + 2
	p = p + x
	w = w - x
	goto p
}
func Fn5303(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, w, x, n, f, g, o, y, z, p, A, q, B, r, C int32
	var D, E, F, G, h, s, H, e, I, J, i, K, L, j, N, O int32
	var P, Q, d, t, R, S, k, l, u, T, U, V int32
	var W, X int64
	_ = E
	v = m.G0
	b = v - 48
	m.G0 = b
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if w&8 != 0 {
		goto e
	}
	n = 0
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if g == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f-24))))
	if B != 0 {
		goto h
	}
	h = g
i:
	if q != 0 {
		goto j
	}
	s = 0
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if H&4 == 0 {
		j = h
		goto c
	}
	m.StepsLeft = c - 1
	e = Fn4859(m)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, e, J, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if K&64 != 0 {
		j = e
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	j = e
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	Fn3107(m, j, N, O, b+8, q, s, n, 0)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Q != 10 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t - 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	T = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if u&65280 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = X
d:
	m.G0 = b + 48
	m.StepsLeft = c
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = x
	goto f
g:
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	if o != 0 {
		goto m
	}
n:
	p = 0
	m.StepsLeft = c - 1
	Fn4371(m, p, 8410174, p)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
m:
	y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	z = *(*int32)(unsafe.Add(a, _consts[80]))
	if y == z {
		goto d
	}
	goto n
a:
	m.StepsLeft = c
	return
h:
	r = *(*int32)(unsafe.Add(a, uint32(f-32)))
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+84))
	m.StepsLeft = c - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, b+36, b+28, b+40, 0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = G
	goto i
j:
	s = l0 + 48
	goto k
l:
	W = *(*int64)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	m.StepsLeft = c - 1
	Fn4869(m, d)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5304(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b, v, w, x, f, g, o, y, z, p, A, B, q, r, C int32
	var D, E, F, G, h, H, I, e, J, K, i, L, N, j, O, P int32
	var k, Q, R, d, s, S, T, l, n, t, U, V, W int32
	var X, Y int64
	_ = E
	u = m.G0
	b = u - 48
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	m.StepsLeft = c - 1
	w = Fn698(m, v, 8469514, b)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if g == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f-24))))
	if B != 0 {
		goto f
	}
	h = g
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if I&4 == 0 {
		j = h
		goto d
	}
	m.StepsLeft = c - 1
	e = Fn4859(m)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, e, K, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if L&64 != 0 {
		j = e
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	j = e
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	k = 0
	m.StepsLeft = c - 1
	Fn3107(m, j, O, P, b+8, k, k, H, k)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if R != 10 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s - 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if t&65280 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Y
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	if o != 0 {
		goto i
	}
j:
	p = 0
	m.StepsLeft = c - 1
	Fn4371(m, p, 8410174, p)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
i:
	y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	z = *(*int32)(unsafe.Add(a, _consts[80]))
	if y == z {
		goto c
	}
	goto j
f:
	q = 32
	r = *(*int32)(unsafe.Add(a, uint32(f-q)))
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+84))
	m.StepsLeft = c - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, b+q, b+24, b+36, 0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = G
	goto g
h:
	X = *(*int64)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	m.StepsLeft = c - 1
	Fn4869(m, d)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5308(m *base.Module, l0 int32, l1 int32) {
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
	B = Fn4406(m)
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
	p = Fn5309(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j-24))))
	F = *(*int32)(unsafe.Add(a, uint32(d)+24))
	G = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	H = Fn707(m, c, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	g = Fn4849(m)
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
	Q = Fn4452(m, P, c)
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
	Fn659(m)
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
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	if l != 0 {
		goto k
	}
l:
	n = 0
	m.StepsLeft = b - 1
	Fn4371(m, n, 8410174, n)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(l)+16))
	w = *(*int32)(unsafe.Add(a, _consts[80]))
	if v == w {
		goto b
	}
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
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
func Fn5350(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, x, i, j, y, z, k, A, B, C, D, l, E int32
	var F, G, H, n, I, o, J, K, e, g, f, L, N, d, O, P int32
	var Q, R, p, q, S, T, r, U, V, W, h, X, s, Y, t, Z int32
	var aa int32
	var ab int64
	_ = E
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(x-16)))
	if i == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	B = Fn5348(m, c, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto h
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 11 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if g != 2 {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ab = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ab
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(Q)
c:
	h = 262
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if X == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	t = Y - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4546(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	if j != 0 {
		goto k
	}
l:
	k = 0
	m.StepsLeft = b - 1
	Fn4371(m, k, 8410174, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
k:
	y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	z = *(*int32)(unsafe.Add(a, _consts[80]))
	if y == z {
		goto b
	}
	goto l
h:
	D = *(*int32)(unsafe.Add(a, _consts[80]))
	l = 0
	m.StepsLeft = b - 1
	E = Fn519(m, D, l, 8477704, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if H == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	o = I - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4546(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
m:
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = *(*int32)(unsafe.Add(a, uint32(R)+8))
	q = 16
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	V = Fn4400(m, p+q, S, 8558608, 2, r+q, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto c
j:
	if g == 517 {
		goto m
	}
	if g != 65 {
		h = 1
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if L&64 != 0 {
		h = 6
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	goto c
}
func Fn5358(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, d, r, s, t, e, i, u, v, j, w, x, y, k, l, n int32
	var z, f, A, B, C, c, D, E, F, G, H, I, J, g, o, p int32
	var h, K, L int32
	var N, O int64
	q = m.G0
	d = q - 32
	m.G0 = d
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(t-16)))
	if e == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	x = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	k = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if k&4194304 != 0 {
		goto h
	}
	if k&16777216 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = 16777216
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = B
	O = *(*int64)(unsafe.Add(b, uint32(d)+24))
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = O
	m.StepsLeft = a - 1
	Fn5359(m, l1, d+8)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if c&32768 != 0 {
		goto i
	}
j:
	if c&4096 != 0 {
		goto k
	}
l:
	if c&256 != 0 {
		goto m
	}
n:
	if c&128 != 0 {
		goto o
	}
p:
	if c&64 != 0 {
		goto q
	}
r:
	if c&16 != 0 {
		goto s
	}
t:
	if c&32 != 0 {
		goto u
	}
d:
	g = 12
	if c&g == g {
		h = g
		goto e
	}
	o = 8
	if c&o != 0 {
		h = o
		goto e
	}
	p = 4
	if c&p == 0 {
		goto v
	}
	h = p
e:
	m.StepsLeft = a - 1
	Fn5360(m, l1, h)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
v:
	if c&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5360(m, l1, 2)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
g:
	i = *(*int32)(unsafe.Add(b, _consts[18]))
	if i != 0 {
		goto w
	}
x:
	j = 0
	m.StepsLeft = a - 1
	Fn4371(m, j, 8410174, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
w:
	u = *(*int32)(unsafe.Add(b, uint32(i)+16))
	v = *(*int32)(unsafe.Add(b, _consts[80]))
	if u == v {
		goto b
	}
	goto x
h:
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	n = l + 4
	z = *(*int32)(unsafe.Add(b, uint32(l)))
	f = n
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(n+z<<3) <= uint32(f) {
		goto c
	}
	N = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = N
	m.StepsLeft = a - 1
	Fn5359(m, l1, d+16)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = f + 8
	goto y
i:
	m.StepsLeft = a - 1
	Fn5360(m, l1, 32768)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = a - 1
	Fn5360(m, l1, 4096)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = a - 1
	Fn5360(m, l1, 256)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = a - 1
	Fn5360(m, l1, 128)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = a - 1
	Fn5360(m, l1, 64)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = a - 1
	Fn5360(m, l1, 16)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto t
u:
	m.StepsLeft = a - 1
	Fn5360(m, l1, 32)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5394(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, z, A, i, l, n, B, C, o, D, p, q, E, r, F int32
	var G, j, H, I, c, e, J, K, L, g, N, O, f, P, s, t int32
	var u, v, Q, R, k, S, h, T, w, x, U int32
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if l == 0 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+40)))
	if p != 0 {
		goto h
	}
	x = 0
	m.StepsLeft = b - 1
	Fn4371(m, x, 8451958, x)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	if n != 0 {
		goto i
	}
j:
	o = 0
	m.StepsLeft = b - 1
	Fn4371(m, o, 8410174, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(n)+16))
	C = *(*int32)(unsafe.Add(a, _consts[80]))
	if B == C {
		goto b
	}
	goto j
h:
	q = i + 32
	if p == 10 {
		goto k
	}
	r = q
l:
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5395(m, d+8, F, l, 8593637)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, _consts[23]))
	h = S
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if T&64 != 0 {
		goto n
	}
	w = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto b
k:
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	r = E + 8
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(j+H)+16)) = uint8(I)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(J) <= uint32(e) {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn4877(m, c, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O & -513
	k = g
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	h = k
	goto c
p:
	h = c
	goto c
d:
	m.StepsLeft = b - 1
	f = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(s) {
		goto q
	}
	t = s
r:
	u = t + 1
	if u != 0 {
		goto s
	}
t:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		k = f
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = R - 1
	k = f
	goto e
q:
	t = e
	goto r
s:
	v = 16
	base.MemoryCopy(m, f+v, c+v, u)
	goto t
n:
	w = 6
	goto o
}
func Fn5413(m *base.Module, l0 int32, l1 int32) {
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
	B = Fn703(m, c)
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
	H = Fn4406(m)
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
	Z = Fn4437(m, Y, N, g)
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
	Fn659(m)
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
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	if n != 0 {
		goto x
	}
y:
	o = 0
	m.StepsLeft = b - 1
	Fn4371(m, o, 8410174, o)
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
	z = *(*int32)(unsafe.Add(a, _consts[80]))
	if y == z {
		goto c
	}
	goto y
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	m.StepsLeft = b
	return
g:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(E+h)))
	p = F
	goto h
i:
	m.StepsLeft = b - 1
	Fn4331(m, c)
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
func Fn5443(m *base.Module, l0 int32, l1 int32) {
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
	L = Fn698(m, K, 8532791, d)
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
	U = Fn700(m, f)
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
	aj = Fn6380(m, i+16, c+16, D)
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
	Fn4551(m, l1)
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
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	if u != 0 {
		goto v
	}
w:
	v = 0
	m.StepsLeft = b - 1
	Fn4371(m, v, 8410174, v)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
v:
	P = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Q = *(*int32)(unsafe.Add(a, _consts[80]))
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
	ac = Fn702(m, l, aa, ab)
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
	ae = Fn4386(m, c)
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
	Fn4365(m, 8192, 8413901, 0)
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
func Fn5474(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, af, d, z, ag, A, ah, B, e, C, f, D, h, ai, E, F int32
	var o, p, G, H, aj, ak, I, i, J, j, K, al, L, am, q, N int32
	var an, O, P, ao, r, s, t, u, v, ap, Q, R, S, T, aq, k int32
	var U, ar, as, at, au, c, av, aw, ax, ay, az, aA, g, V, aB, aC int32
	var W, aD, aE, X, Y, w, x, Z, aa, aF, aG, ab, l, ac, n, ad int32
	var ae int32
	_, _ = at, ay
	y = 0
	af = m.G0
	d = af - 32
	m.G0 = d
	z = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ag != z {
		goto j
	}
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto k
	}
	L = C
l:
	if L&255 == 6 {
		goto m
	}
	q = 1
	m.StepsLeft = b - 1
	N = Fn678(m, e, q)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if N != 0 {
		k = N
		goto c
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[84]))
	if P == O {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(P)+4))
	r = ao + 16
	s = 5
	t = e
	u = q
	v = 0
f:
	m.StepsLeft = b - 1
	Fn661(m, s, u, r, v, t)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
g:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if av&1 == 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(aA-16)))
	if g == 0 {
		goto p
	}
	if g != c {
		goto q
	}
r:
	ae = 3
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto b
c:
	m.StepsLeft = b - 1
	U = Fn3112(m, k)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if U != 0 {
		c = U
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	as = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	at = Fn519(m, as, 0, 8400452, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(R-16)))
	if S != 0 {
		c = S
		goto g
	}
	T = 0
	m.StepsLeft = b - 1
	Fn4371(m, T, 8410106, T)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q != 0 {
		R = Q
		goto h
	}
	k = 0
	goto c
j:
	A = 1
	m.StepsLeft = b - 1
	Fn660(m, A, A)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		B = 0
		r = B
		s = z
		t = y
		u = y
		v = B
		goto f
	}
a:
	m.StepsLeft = b
	return
k:
	f = *(*int32)(unsafe.Add(a, _consts[84]))
	if f == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if h == f {
		R = D
		goto h
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ai&1 != 0 {
		goto t
	}
	I = h
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(i == f)
	if i == f {
		j = J
		goto d
	}
	if i != 0 {
		I = i
		goto u
	}
	j = J
d:
	K = j
v:
	if K != 0 {
		goto i
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	L = al
	goto l
t:
	E = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if E == 0 {
		goto w
	}
	F = E + 1
	o = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = F - 1
	G = 0
	H = base.B2i32(p != G)
	if p == G {
		j = H
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+288))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+o)))
	if ak != f {
		F = p
		o = o + 4
		goto x
	}
	j = H
	goto d
w:
	K = 0
	goto v
m:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	k = am
	goto c
n:
	r = O
	s = 9
	t = e
	u = q
	v = 34
	goto f
o:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	ax = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	ay = Fn519(m, ax, 0, 8496152, d+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
p:
	V = *(*int32)(unsafe.Add(a, _consts[18]))
	if V != 0 {
		goto y
	}
z:
	W = 0
	m.StepsLeft = b - 1
	Fn4371(m, W, 8410174, W)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
y:
	aB = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aC = *(*int32)(unsafe.Add(a, _consts[80]))
	if aB == aC {
		goto b
	}
	goto z
q:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aE&1 != 0 {
		goto A
	}
	ab = g
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(l == c)
	if l == c {
		n = ac
		goto e
	}
	if l != 0 {
		ab = l
		goto B
	}
	n = ac
e:
	ad = n
C:
	if ad == 0 {
		ae = 2
		goto s
	}
	goto r
A:
	X = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if X == 0 {
		goto D
	}
	Y = X + 1
	w = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = Y - 1
	Z = 0
	aa = base.B2i32(x != Z)
	if x == Z {
		n = aa
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+288))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+w)))
	if aG != c {
		Y = x
		w = w + 4
		goto E
	}
	n = aa
	goto e
D:
	ad = 0
	goto C
}
func Fn5539(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, f, aI, aJ, aK, N, O, aL, aM, P, aN, Q, aO, aP, g, aQ int32
	var aR, R, S, aS, aT, z, T, U, c, aU, p, aV, q, aW, V, r int32
	var aX, A, h, W, X, Y, Z, B, aa, ab, ac, C, ad, ae, aY, k int32
	var af, D, ag, d, aZ, s, a0, t, a1, ah, u, a2, E, i, ai, aj int32
	var ak, al, F, am, an, ao, G, ap, aq, a3, l, ar, v, n, a4, H int32
	var I, as, at, au, av, a5, a6, e, a7, w, a8, x, a9, aw, y, ba int32
	var J, j, ax, ay, az, aA, K, aB, aC, aD, L, aE, aF, bb, o, aG int32
	var bc int32
	_ = a5
	aH = m.G0
	f = aH - 32
	m.G0 = f
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aI != 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(aK-16)))
	if N == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if Q == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aO = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aO
	g = Q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aQ == 0 {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	R = aR - 1
	if 2 < uint32(R&255) {
		goto m
	}
	S = R << 2 & 1020
	aS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[85])))
	aT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[86])))
	z = aS
	T = aT
n:
	U = g + 4
	c = *(*int32)(unsafe.Add(a, uint32(U)))
	if c != 0 {
		goto o
	}
	D = z
p:
	ag = g + 8
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	if d != 0 {
		goto q
	}
	v = D
r:
	m.StepsLeft = b - 1
	n = Fn4873(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	H = *(*int32)(unsafe.Add(a, uint32(U)))
	I = *(*int32)(unsafe.Add(a, uint32(ag)))
	if I != 0 {
		goto s
	}
	as = 8593637
t:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = as
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if I != 0 {
		goto u
	}
	at = 8593637
v:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	if H != 0 {
		goto w
	}
	au = 8593637
x:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = au
	if H != 0 {
		goto y
	}
	av = 8593637
z:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	m.StepsLeft = b - 1
	a5 = Fn864(m, n+16, v+1, 8428798, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e&3 == 0 {
		j = e
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a7 == 0 {
		goto A
	}
	w = e + 1
	if w&3 == 0 {
		j = w
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a8 == 0 {
		o = w
		goto d
	}
	x = e + 2
	if x&3 == 0 {
		j = x
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a9 == 0 {
		o = x
		goto d
	}
	aw = 3
	y = e + aw
	if y&aw == 0 {
		j = y
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ba == 0 {
		o = y
		goto d
	}
	J = e + 4
	if J&3 != 0 {
		o = J
		goto d
	}
	j = J
c:
	ax = j - 5
	ay = j - 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 4
	aA = ax + az
	K = ay + az
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	aC = -2139062144
	if (16843008-aB|aB)&aC == aC {
		ax = aA
		ay = K
		goto B
	}
	aD = aA
	L = K
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = 1
	aF = aD + aE
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bb != 0 {
		aD = aF
		L = L + aE
		goto C
	}
	o = aF
d:
	aG = o - e
D:
	m.StepsLeft = b - 1
	Fn714(m, l1, e, aG, n)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	g = g + 16
	goto l
b:
	m.G0 = f + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
j:
	O = *(*int32)(unsafe.Add(a, _consts[18]))
	if O != 0 {
		goto E
	}
F:
	P = 0
	m.StepsLeft = b - 1
	Fn4371(m, P, 8410174, P)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
E:
	aL = *(*int32)(unsafe.Add(a, uint32(O)+16))
	aM = *(*int32)(unsafe.Add(a, _consts[80]))
	if aL == aM {
		goto b
	}
	goto F
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto b
m:
	z = 5
	T = 8437275
	goto n
o:
	if c&3 == 0 {
		h = c
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aU == 0 {
		goto G
	}
	p = c + 1
	if p&3 == 0 {
		h = p
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aV == 0 {
		k = p
		goto f
	}
	q = c + 2
	if q&3 == 0 {
		h = q
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aW == 0 {
		k = q
		goto f
	}
	V = 3
	r = c + V
	if r&V == 0 {
		h = r
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aX == 0 {
		k = r
		goto f
	}
	A = c + 4
	if A&3 != 0 {
		k = A
		goto f
	}
	h = A
e:
	W = h - 5
	X = h - 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 4
	Z = W + Y
	B = X + Y
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	ab = -2139062144
	if (16843008-aa|aa)&ab == ab {
		W = Z
		X = B
		goto H
	}
	ac = Z
	C = B
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	ae = ac + ad
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aY != 0 {
		ac = ae
		C = C + ad
		goto I
	}
	k = ae
f:
	af = k - c
J:
	D = af + z + 1
	goto p
G:
	af = 0
	goto J
q:
	if d&3 == 0 {
		i = d
		goto g
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aZ == 0 {
		goto K
	}
	s = d + 1
	if s&3 == 0 {
		i = s
		goto g
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a0 == 0 {
		l = s
		goto h
	}
	t = d + 2
	if t&3 == 0 {
		i = t
		goto g
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a1 == 0 {
		l = t
		goto h
	}
	ah = 3
	u = d + ah
	if u&ah == 0 {
		i = u
		goto g
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a2 == 0 {
		l = u
		goto h
	}
	E = d + 4
	if E&3 != 0 {
		l = E
		goto h
	}
	i = E
g:
	ai = i - 5
	aj = i - 4
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 4
	al = ai + ak
	F = aj + ak
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	an = -2139062144
	if (16843008-am|am)&an == an {
		ai = al
		aj = F
		goto L
	}
	ao = al
	G = F
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 1
	aq = ao + ap
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a3 != 0 {
		ao = aq
		G = G + ap
		goto M
	}
	l = aq
h:
	ar = l - d
N:
	v = ar + D + 1
	goto r
K:
	ar = 0
	goto N
s:
	as = I
	goto t
u:
	at = 8581092
	goto v
w:
	au = H
	goto x
y:
	av = 8581092
	goto z
A:
	aG = 0
	goto D
}
func Fn5551(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, S, c, T, A, U, B, V, i, e, W, C, D, X, Y, o int32
	var p, q, r, Z, aa, d, ab, E, ac, ad, s, t, ae, F, u, G int32
	var j, k, af, H, ag, ah, I, v, J, w, K, L, g, ai, aj, ak int32
	var N, al, O, am, P, Q, l, an, ao, x, f, ap, aq, ar, as, y int32
	var at, au, av, aw, ax, ay, z, az, n, R, aA int32
	_, _, _ = ac, aq, ax
	h = 0
	S = m.G0
	c = S - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != 2 {
		goto n
	}
	B = 9
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V != 7 {
		goto o
	}
	i = l0 - -64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch W - 4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	D = 2
	m.StepsLeft = b - 1
	X = Fn692(m, i, c+12, c+8, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto r
	}
	o = i
	p = B
	q = D
	r = 28
e:
	m.StepsLeft = b - 1
	Fn661(m, p, q, 0, r, o)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	if f == 0 {
		goto s
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if as != 10 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at != 1 {
		goto h
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if au != 7 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if av == e {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
i:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ai&4 != 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = O + (am|g)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == -1 {
		goto c
	}
	l = Q + O
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if g == an {
		goto v
	}
w:
	P = l + 12
	goto u
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	g = L
	goto i
j:
	if d == 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E == 0 {
		goto y
	}
	s = E
z:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(t+(ae|s)<<2)))
	if F == -1 {
		goto k
	}
	u = F + t
	G = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if G == d {
		w = u
		goto l
	}
	j = u
	k = G
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(af != s) != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H != ag {
		goto m
	}
	m.StepsLeft = b - 1
	ah = Fn6380(m, k+16, d+16, H)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		w = j
		goto l
	}
m:
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I == -1 {
		goto k
	}
	v = I + t
	J = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if J != d {
		j = v
		k = J
		goto A
	}
	w = v
l:
	K = w
B:
	f = K
	goto f
r:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = aa
	goto j
n:
	A = 2
	m.StepsLeft = b - 1
	Fn660(m, A, A)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		o = h
		p = 1
		q = h
		r = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
o:
	o = l0 + 48
	p = B
	q = 1
	r = 6
	goto e
q:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	d = C
	goto j
x:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = ab
	goto i
y:
	m.StepsLeft = b - 1
	ac = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = ad
	goto z
k:
	K = 0
	goto B
C:
	f = x
	goto f
d:
	goto C
c:
	x = 0
	goto d
t:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aj) <= uint32(g) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = ak + g<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if al != 0 {
		x = N
		goto d
	}
	goto c
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ao == 0 {
		x = l
		goto d
	}
	goto w
s:
	ap = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	aq = Fn498(m, ap, 8497151, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
h:
	aw = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	ax = Fn707(m, l1, aw)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(n-24))) = R
	*(*int32)(unsafe.Add(a, uint32(n-28))) = az
	*(*int32)(unsafe.Add(a, uint32(n-32))) = z
	if R&65280 != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(n-8))) = 0
	goto b
D:
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
	goto E
}
func Fn5579(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn678(m, k, t)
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
	Fn661(m, v, x, 0, y, w)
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
	c = Fn4873(m, f&-8+24)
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
	H = Fn404(m, c)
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
	Fn4827(m, c)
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
	Fn4547(m, j+32)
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
	Fn660(m, r, r)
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
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(E+h))) = uint8(W)
	h = h + 1
	goto q
m:
	base.MemoryCopy(m, c+i+16, i+g, G)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	ac = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	ad = Fn519(m, ac, 0, 8400359, e)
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
func Fn5704(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, i, g, l, n, B, C, D, o, E, F, f, G, p, q int32
	var r, H, j, s, I, h, J, d, K, e, L, c, N, O, k, P int32
	var Q, R, S, T, t, U, u, V, v, W, w, X, x, Y, y, Z int32
	var aa int64
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = i - 88
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i-76))))
	if C&4 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	d = Fn5701(m, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	e = Fn5698(m, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+80))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 == 0 {
		goto j
	}
k:
	k = 16
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	S = Fn4400(m, e+k, P, d+k, Q, c+k, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&64 != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	u = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v&64 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	w = W - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto c
	}
	if v&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto d
	}
	if x&128 != 0 {
		goto n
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
g:
	n = 0
	m.StepsLeft = b - 1
	Fn4371(m, n, 8508962, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(i-84)))
	o = *(*int32)(unsafe.Add(a, uint32(l+D*40)))
	E = *(*int32)(unsafe.Add(a, uint32(o)+64))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = b - 1
	f = m.T0[F].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		m.StepsLeft = b
		return
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p&65280 == 0 {
		h = f
		goto e
	}
	if p&255 == 10 {
		goto o
	}
	j = f
p:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = j
e:
	aa = *(*int64)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l1))) = aa
	m.StepsLeft = b
	return
o:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = q + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if H == 0 {
		h = r
		goto e
	}
	j = r
	goto p
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	goto k
l:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn5705(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, h, i, k, l, y, z, n, A, o, B, C, D int32
	var E, g, F, G, H, I, e, f, J, d, K, L, j, N, O, P int32
	var Q, R, p, S, q, T, r, U, s, V, t, W, u, X, Y int32
	var Z int64
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = h - 88
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(h-84)))
	n = *(*int32)(unsafe.Add(a, uint32(k+z*40)))
	A = *(*int32)(unsafe.Add(a, uint32(n)+64))
	o = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if o != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h-76))))
	if C&8 != 0 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E == 6 {
		goto l
	}
	m.StepsLeft = b - 1
	H = Fn4570(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
f:
	m.StepsLeft = b - 1
	f = Fn5698(m, i)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+80))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 == 0 {
		goto m
	}
n:
	j = 16
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Q = Fn4400(m, f+j, N, e+j, O, d+j, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p&64 != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	q = S - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto b
	}
	if p&128 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	s = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto c
	}
	if r&128 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&64 != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	u = W - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto d
	}
	if t&128 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
h:
	l = 0
	m.StepsLeft = b - 1
	Fn4371(m, l, 8508962, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
i:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, n, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto j
k:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	Z = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Z
	goto e
l:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if F&64 != 0 {
		e = g
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
	e = g
	goto f
m:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
	goto n
o:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
p:
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
q:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn5744(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, e, A, B, C, k, D, E, F, G, f, d, H, q int32
	var r, l, n, s, t, I, J, u, g, v, h, w, K, L, N, o int32
	var O, P, Q, x, R, p, S, T, U, V, W, X, Y, Z, i, aa int32
	var ab, ac, ad, ae, af, j, ag, ah, ai, aj, ak, al, am int32
	_, _, _, _, _ = B, E, O, W, ak
	y = m.G0
	c = y - 48
	m.G0 = c
	m.StepsLeft = b - 1
	Fn5714(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l1 < e {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if base.B2i32(l1-e < k)|base.B2i32(k == -1) == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l1 == G {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, _consts[88]))
	if f != d {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	Fn5714(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = 0
	m.StepsLeft = b - 1
	O = Fn112(m, L, N, o, 8466350, 4, o, 1, c+32, o)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[18]))
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if x != -1 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+64))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	W = Fn5713(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	B = Fn519(m, A, 0, 8516520, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	D = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	E = Fn519(m, D, 0, 8516374, c+16)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aa < l1 {
		goto k
	}
	j = i
l:
	if j == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+64))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ak = Fn5713(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if Y <= l1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5712(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if H&1 != 0 {
		goto n
	}
	u = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == d)
	if g == d {
		h = v
		goto d
	}
	if g != 0 {
		u = g
		goto o
	}
	h = v
d:
	w = h
p:
	if w == 0 {
		goto m
	}
	goto h
n:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto q
	}
	r = q + 1
	l = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = r - 1
	s = 0
	t = base.B2i32(n != s)
	if n == s {
		h = t
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+288))
	J = *(*int32)(unsafe.Add(a, uint32(I+l)))
	if J != d {
		r = n
		l = l + 4
		goto r
	}
	h = t
	goto d
q:
	w = 0
	goto p
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if x <= l1-R {
		goto b
	}
	goto j
s:
	m.StepsLeft = b - 1
	Fn5719(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
k:
	if i == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+64))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = af
	goto l
}
func Fn5755(m *base.Module, l0 int32, l1 int32) {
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
	G = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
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
	Fn4371(m, k, 8508962, k)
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
	v = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	w = Fn519(m, v, 0, 8567993, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
c:
	m.StepsLeft = b - 1
	Fn4563(m, l1)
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
func Fn5861(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c, y, S, T, U, g, V, h, W, z, A, p, q, B, C int32
	var X, Y, D, j, E, k, F, Z, aa, ab, ac, ad, l, ae, f, d int32
	var af, e, r, s, t, u, G, H, ag, n, I, ah, o, J, ai, aj int32
	var ak, K, L, al, am, i, v, w, an, N, ao, ap, aq, O, x, ar int32
	var as, P, at, Q, au int32
	R = m.G0
	c = R - 48
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	T = Fn698(m, S, 8578530, c+16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[91]))
	if g == h {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if W&1 != 0 {
		goto g
	}
	D = g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(j == h)
	if j == h {
		k = E
		goto e
	}
	if j != 0 {
		D = j
		goto h
	}
	k = E
e:
	F = k
i:
	if F != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ab = *(*int32)(unsafe.Add(a, _consts[91]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	m.StepsLeft = b - 1
	Fn667(m, 1, 8458145, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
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
	m.StepsLeft = b - 1
	l = Fn5830(m, y-4168)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if f != 0 {
		goto j
	}
k:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(f+e))) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if s == r {
		goto l
	}
	t = e + s
	u = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = u + (t - 1)
	if uint32(G) < uint32(e) {
		goto n
	}
	H = u - 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ag == 47 {
		u = H
		goto m
	}
	n = H
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = n + t
	if uint32(e) <= uint32(I) {
		goto p
	}
	aj = 46
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aj)
	i = 1
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	w = Fn5835(m, v)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	N = *(*int32)(unsafe.Add(a, uint32(v)+188))
	ao = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ap = *(*int32)(unsafe.Add(a, _consts[91]))
	if ao != ap {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5839(m, w-4168, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P&64 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = at - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto b
	}
	if P&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
f:
	V = *(*int32)(unsafe.Add(a, uint32(y-4136)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	goto d
g:
	z = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if z == 0 {
		goto t
	}
	A = z + 1
	p = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = A - 1
	B = 0
	C = base.B2i32(q != B)
	if q == B {
		k = C
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+288))
	Y = *(*int32)(unsafe.Add(a, uint32(X+p)))
	if Y != h {
		A = q
		p = p + 4
		goto u
	}
	k = C
	goto e
t:
	F = 0
	goto i
j:
	base.MemoryCopy(m, e, l+16, f)
	goto k
l:
	i = 0
	goto c
n:
	am = 47
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(am)
	i = 1
	goto c
v:
	K = s + o
	L = 1
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(e+K+L))) = uint8(al)
	i = K + L
	goto c
w:
	ak = 47
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ak)
	i = 1
	goto c
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ah != 47 {
		n = n - 1
		goto o
	}
	o = n
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = o + t
	if uint32(J) < uint32(e) {
		goto w
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ai != 47 {
		goto v
	}
	o = o - 1
	goto x
q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aq&64 != 0 {
		goto y
	}
	O = 262
z:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = O
	x = 0
	m.StepsLeft = b - 1
	Fn3107(m, N, w, v, x, 1, c+32, x, x)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto r
y:
	O = 6
	goto z
s:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn5875(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, K, c, e, L, N, O, P, x, Q, y, R, n, S, T, U int32
	var V, W, g, X, Y, Z, aa, ab, ac, ad, ae, d, af, o, ag, p int32
	var ah, z, q, ai, s, f, A, B, C, D, t, E, F, G, u, H int32
	var I, aj, h, i, ak, v, j, al, w, k, l, am, J, an int32
	r = 0
	K = m.G0
	c = K - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	L = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*uint8)(unsafe.Add(a, uint32(c)+35)) = uint8(r)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 35
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	m.StepsLeft = b - 1
	O = Fn698(m, N, 8577821, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		goto d
	}
	x = e - 4128
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if S&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e-4116))) = n
	U = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(e-4152))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(e-4120))) = V
	W = *(*int32)(unsafe.Add(a, _consts[93]))
	g = c + 24
	if g != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[94])) = W
	*(*int32)(unsafe.Add(a, _consts[95])) = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	m.StepsLeft = b - 1
	aa = Fn5836(m, e-4168, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[95])) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, _consts[94])) = ad
	if aa == -1 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	d = *(*int32)(unsafe.Add(a, uint32(ae)+96))
	if d&3 == 0 {
		f = d
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if af == 0 {
		goto j
	}
	o = d + 1
	if o&3 == 0 {
		f = o
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ag == 0 {
		h = o
		goto c
	}
	p = d + 2
	if p&3 == 0 {
		f = p
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ah == 0 {
		h = p
		goto c
	}
	z = 3
	q = d + z
	if q&z == 0 {
		f = q
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ai == 0 {
		h = q
		goto c
	}
	s = d + 4
	if s&3 != 0 {
		h = s
		goto c
	}
	f = s
b:
	A = f - 5
	B = f - 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 4
	D = A + C
	t = B + C
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = t
		goto k
	}
	G = D
	u = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 1
	I = G + H
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aj != 0 {
		G = I
		u = u + H
		goto l
	}
	h = I
c:
	i = h - d
m:
	if 2 <= uint32(i) {
		goto n
	}
	v = i
o:
	j = v
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(j) {
		goto q
	}
	w = base.B2i32(v != 0)
r:
	k = w - base.B2i32(w != 0)
	m.StepsLeft = b - 1
	l = Fn4873(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	J = l + 16
	if k != 0 {
		goto s
	}
t:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(k+J))) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(e-4160))) = l
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	y = 0
	m.StepsLeft = b - 1
	Fn4371(m, y, 8495343, y)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
f:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
	goto g
h:
	X = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	Y = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y
	goto i
j:
	i = 0
	goto m
n:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i+d-1))))
	v = i - base.B2i32(ak == 47)
	goto o
u:
	j = j - 1
	goto p
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j+d-1))))
	if al != 47 {
		goto u
	}
	w = j
	goto r
s:
	base.MemoryCopy(m, J, d, k)
	goto t
}
func Fn5917(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, v, w, c, k, x, l, y, d, n, z, o, A, B int32
	var e, p, C, q, D, f, r, E, s, F, g, t, G, u, H, I int32
	h = l0 - 4168
	i = *(*int32)(unsafe.Add(a, uint32(l0-4164)))
	if i == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn4261(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0-4160)))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	l = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0-4152)))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	o = z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto c
	}
	if n&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0-4148)))
	switch B - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0-4116)))
	if f == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r&64 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	s = E - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto e
	}
	if r&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0-4156)))
	if g == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t&64 != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	u = G - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto f
	}
	if t&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn5879(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0-4124)))
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p&64 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	q = C - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto d
	}
	if p&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn6405(m, f)
	a = m.M
	b = m.StepsLeft
	goto e
m:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn5945(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, z, e, A, B, C, r, f, D, E, s, F, l, n, g int32
	var o, G, H, I, c, J, K, L, N, O, t, P, Q, R, S, T int32
	var U, u, V, W, X, Y, Z, v, aa, ab, ac, w, ad, ae, x, h int32
	var af, p, i, ag, ah, q, j, ai, aj, k, ak int32
	y = m.G0
	d = y - 16
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	B = Fn698(m, z, 8535708, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	r = -64
	f = e + r
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	s = e - 48
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	n = F
	o = 1
	l = n
	g = o
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(e-44)))
	if uint32(g-1) < uint32(G) {
		goto i
	}
	x = 0
	h = *(*int32)(unsafe.Add(a, uint32(f)+20))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if af&4 != 0 {
		goto j
	}
	q = 8
	j = x
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == h {
		k = h
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+q))))
	if aj != 0 {
		goto e
	}
	q = q + 24
	j = j + 1
	goto k
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if H == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	m.StepsLeft = b - 1
	K = Fn5946(m, E+r, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[18]))
	if N != 0 {
		goto l
	}
	if K != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	S = Fn5939(m, f, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != -1 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	u = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4530(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	Y = *(*int32)(unsafe.Add(a, _consts[18]))
	if Y != 0 {
		goto b
	}
d:
	w = 1
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	ae = *(*int32)(unsafe.Add(a, uint32(e-56)))
	n = ad + (ae<<(uint(w)%32)&8^24)*g
	o = g + w
	l = n
	g = o
	goto h
l:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	t = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
f:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	v = Z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto g
o:
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(e-20))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(e-40)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(e-16))) = k
	goto p
j:
	p = 8
	i = x
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == h {
		k = h
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+p))))
	if ah == 0 {
		p = p + 16
		i = i + 1
		goto q
	}
	k = i
	goto c
e:
	k = j
	goto c
	goto e
}
func Fn6025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ai, c, aj, q, ak, B, C, D, E, al, F, am, an, G, r int32
	var ao, e, f, H, ap, s, I, J, aq, K, ar, L, N, i, j, O int32
	var t, P, Q, R, as, at, au, k, av, aw, ax, ay, S, az, h, aA int32
	var aB, T, aC, l, aD, U, aE, aF, g, V, W, aG, X, Y, Z, aH int32
	var d, aa, aI, aJ, u, v, aK, ab, w, ac, n, o, aL, ad, aM, aN int32
	var ae, x, af, y, z, aO, p, aP, ag, aQ int32
	var A, aR, aS int64
	_ = aI
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4873(m, (ah-int32(uint32(ai^-1)>>30)&1)<<4+72)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	q = c + 24
	m.StepsLeft = b - 1
	Fn4257(m, q, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if C == B {
		goto b
	}
	D = c + 56
	E = C << 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if al&2 == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if F == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*int32)(unsafe.Add(a, uint32(am+F)))
	G = an
h:
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ao != 1 {
		goto i
	}
	i = r
	j = D
	O = E
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aS
	t = 16
	P = O - t
	if P != 0 {
		i = i + t
		j = j + t
		O = P
		goto j
	}
b:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l1 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	T = Fn6026(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	if l == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aD + 1
d:
	U = *(*int32)(unsafe.Add(a, _consts[97]))
	aE = *(*int32)(unsafe.Add(a, _consts[98]))
	aF = *(*int32)(unsafe.Add(a, _consts[99]))
	g = l0
	V = 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto m
	}
	X = 0
n:
	if V == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return q
a:
	m.StepsLeft = b
	return 0
c:
	G = l0 + 32
	goto h
i:
	e = r
	f = D
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 4
	ap = *(*int32)(unsafe.Add(a, uint32(e+H)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	I = 8
	J = *(*int32)(unsafe.Add(a, uint32(e+I)))
	*(*int32)(unsafe.Add(a, uint32(f+I))) = J
	*(*int32)(unsafe.Add(a, uint32(f+H))) = ap
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if J&65280 != 0 {
		goto r
	}
s:
	K = 12
	ar = *(*int32)(unsafe.Add(a, uint32(e+K)))
	*(*int32)(unsafe.Add(a, uint32(f+K))) = ar
	L = 16
	N = e + L
	if N != r+E {
		e = N
		f = f + L
		goto q
	}
	goto b
r:
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
	goto s
k:
	Q = l1 - 24
	if l2 != 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	h = az
u:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if h != 0 {
		goto v
	}
w:
	aB = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	goto d
t:
	m.StepsLeft = b - 1
	R = Fn6026(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	k = au
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(c)))
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		h = ay
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	Fn5989(m, R, k+8)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = av
	goto x
v:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aA + 1
	goto w
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = aQ
	V = 0
	goto l
m:
	if g == aF {
		goto z
	}
	if g != aE {
		goto A
	}
	W = 4
B:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W | aG
A:
	if g != U {
		goto y
	}
	X = U
	goto n
z:
	W = 6
	goto B
o:
	Y = 0
	Z = l0 + 44
	aH = *(*int32)(unsafe.Add(a, _consts[17]))
	d = *(*int32)(unsafe.Add(a, uint32(aH)+304))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa == Y {
		goto C
	}
	u = aa
D:
	v = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(v+(aK|u)<<2)))
	if ab == -1 {
		goto e
	}
	w = ab + v
	ac = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ac == d {
		y = w
		goto f
	}
	n = w
	o = ac
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aL != u) != 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ad != aM {
		goto g
	}
	m.StepsLeft = b - 1
	aN = Fn6380(m, o+16, d+16, ad)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		y = n
		goto f
	}
g:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ae == -1 {
		goto e
	}
	x = ae + v
	af = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if af != d {
		n = x
		o = af
		goto E
	}
	y = x
f:
	z = y
F:
	if z != 0 {
		goto G
	}
	p = Y
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aP != X {
		goto I
	}
	ag = 0
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	goto p
C:
	m.StepsLeft = b - 1
	aI = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = aJ
	goto D
e:
	z = 0
	goto F
G:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	p = aO
	goto H
I:
	ag = p
	goto J
}
func Fn6318(m *base.Module, l0 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, y, h int64
	var c, l, n int32
	var z, A, B, o, p, q, C, D, d, i, E, F, G, H, I, j float64
	var r, k, s, e, t, u, v, w, x float64
	f = base.I64_reinterpret_f64(l0)
	c = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if uint32(c-969) < 63 {
		goto b
	}
	if uint32(c) < 969 {
		goto c
	}
	if uint32(c) < 1033 {
		l = 0
		goto a
	}
	if f == -4503599627370496 {
		goto d
	}
	if c == 2047 {
		goto e
	}
	if f < 0 {
		goto f
	}
	m.StepsLeft = a - 1
	A = Fn6315(m, 0, float64(3.105036184601418e+231))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return A
a:
	B = *(*float64)(unsafe.Add(b, _consts[100]))
	o = *(*float64)(unsafe.Add(b, _consts[101]))
	p = base.F64_add(base.F64_mul(l0, B), o)
	q = base.F64_sub(p, o)
	C = *(*float64)(unsafe.Add(b, _consts[102]))
	D = *(*float64)(unsafe.Add(b, _consts[103]))
	d = base.F64_add(base.F64_mul(q, C), base.F64_add(base.F64_mul(q, D), l0))
	i = base.F64_mul(d, d)
	E = *(*float64)(unsafe.Add(b, _consts[104]))
	F = *(*float64)(unsafe.Add(b, _consts[105]))
	G = *(*float64)(unsafe.Add(b, _consts[106]))
	H = *(*float64)(unsafe.Add(b, _consts[107]))
	g = base.I64_reinterpret_f64(p)
	n = base.I32_wrap_i64(g) << 4 & 2032
	I = *(*float64)(unsafe.Add(b, uint32(n)+uint32(_consts[108])))
	j = base.F64_add(base.F64_mul(base.F64_mul(i, i), base.F64_add(base.F64_mul(d, E), F)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(d, G), H)), base.F64_add(I, d)))
	y = *(*int64)(unsafe.Add(b, uint32(n)+uint32(_consts[109])))
	h = y + g<<45
	if l == 0 {
		goto g
	}
	x = base.F64_reinterpret_i64(h)
	m.StepsLeft = a
	return base.F64_add(base.F64_mul(x, j), x)
b:
	l = c
	goto a
c:
	m.StepsLeft = a
	return float64(1)
d:
	m.StepsLeft = a
	return float64(0)
e:
	m.StepsLeft = a
	return base.F64_add(l0, float64(1))
f:
	m.StepsLeft = a - 1
	z = Fn6315(m, 0, float64(1.2882297539194267e-231))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return z
g:
	if g&2147483648 == 0 {
		goto h
	}
	k = base.F64_reinterpret_i64(h + 4602678819172646912)
	s = base.F64_mul(k, j)
	e = base.F64_add(s, k)
	if base.F64_lt(e, float64(1)) != 0 {
		goto i
	}
	v = e
j:
	w = base.F64_mul(v, float64(2.2250738585072014e-308))
k:
	m.StepsLeft = a
	return w
h:
	r = base.F64_reinterpret_i64(h - 4544132024016830464)
	w = base.F64_mul(base.F64_add(base.F64_mul(r, j), r), float64(5.486124068793689e+303))
	goto k
i:
	t = float64(1)
	u = base.F64_add(e, t)
	v = base.F64_add(base.F64_add(u, base.F64_add(base.F64_add(s, base.F64_sub(k, e)), base.F64_add(e, base.F64_sub(t, u)))), float64(-1))
	goto j
}
func Fn6333(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var i, j, x, k, l int32
	var e, n int64
	var o, b, f, d, p, a, g, c, q, r, s, t, u, h, v, w float64
	i = 0
	e = base.I64_reinterpret_f64(l0)
	j = base.B2i32(uint64(e&9223372002495037440) < 4604249089280835585)
	if j == i {
		x = base.B2i32(0 <= e)
		if 0 <= e {
			o = l1
		} else {
			o = base.F64_neg(l1)
		}
		b = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), o))
		f = float64(0)
		k = x
	} else {
		b = l0
		f = l1
		k = i
	}
	d = base.F64_mul(b, b)
	p = base.F64_mul(b, d)
	a = base.F64_mul(d, d)
	g = base.F64_add(base.F64_mul(p, float64(0.3333333333333341)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(d, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), f)), f))
	c = base.F64_add(b, g)
	if j == 0 {
		l = 1
		q = base.F64_convert_i32_s(l - l2<<(uint(l)%32))
		r = base.F64_add(b, base.F64_sub(g, base.F64_div(base.F64_mul(c, c), base.F64_add(c, q))))
		s = base.F64_sub(q, base.F64_add(r, r))
		if k != 0 {
			t = s
		} else {
			t = base.F64_neg(s)
		}
		return t
	}
	if l2 != 0 {
		u = base.F64_div(float64(-1), c)
		n = -4294967296
		h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(u) & n)
		v = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & n)
		w = base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(h, base.F64_sub(g, base.F64_sub(v, b))), base.F64_add(base.F64_mul(h, v), float64(1)))), h)
	} else {
		w = c
	}
	return w
}
func Fn6392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var j, n, V, o, D, W, E, p, X, Y, q, F, Z, G, r, aa int32
	var s, H, I, J, t, ab, ac, ad, c, e, k, f, ar, u, K, v int32
	var L, ae, N, af, ag, O, w, x, y, g, h, i, z, ah, A, ai int32
	var P, aj, ak, al, B, C, as, d, at, Q, au, R, av, am, S, aw int32
	var an, l, ao, T, ap, aq, U, ax int32
	if l2 == 0 {
		goto g
	}
	j = l2 - 1
	if (l0^l1)&3 != 0 {
		goto h
	}
	n = 0
	if base.B2i32(l1&3 == n)|base.B2i32(j == n) == n {
		goto i
	}
	c = l1
	e = j
	k = base.B2i32(j != n)
	f = l0
c:
	if k == 0 {
		B = c
		C = f
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(ar == 0)|base.B2i32(uint32(e) < 4) != 0 {
		w = c
		x = e
		y = f
		goto f
	}
	u = c
	K = e
	v = f
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	ae = -2139062144
	if (16843008-L|L)&ae != ae {
		g = u
		h = K
		i = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L
	N = 4
	af = v + N
	ag = u + N
	O = K - N
	if 3 < uint32(O) {
		u = ag
		K = O
		v = af
		goto j
	}
	w = ag
	x = O
	y = af
f:
	if x == 0 {
		B = w
		C = y
		goto e
	}
	g = w
	h = x
	i = y
b:
	z = g
	ah = h
	A = i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ai)
	if ai == 0 {
		B = z
		C = A
		goto e
	}
	P = 1
	aj = A + P
	ak = z + P
	al = ah - P
	if al != 0 {
		z = ak
		ah = al
		A = aj
		goto k
	}
	B = ak
	C = aj
e:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(as)
	d = B
l:
	if d&3 == 0 {
		l = d
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if at == 0 {
		goto a
	}
	Q = d + 1
	if Q&3 == 0 {
		l = Q
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if au == 0 {
		goto a
	}
	R = d + 2
	if R&3 == 0 {
		l = R
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if av == 0 {
		goto a
	}
	am = 3
	S = d + am
	if S&am == 0 {
		l = S
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aw == 0 {
		goto a
	}
	an = d + 4
	if an&3 != 0 {
		goto a
	}
	l = an
d:
	ao = l - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = ao + 4
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	aq = -2139062144
	if (16843008-ap|ap)&aq == aq {
		ao = T
		goto m
	}
	U = T
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if ax != 0 {
		U = U + 1
		goto n
	}
a:
	m.StepsLeft = b
	return
g:
	d = l1
	goto l
h:
	w = l1
	x = j
	y = l0
	goto f
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(V)
	if V == 0 {
		goto o
	}
	o = l2 - 2
	D = 0
	W = 1
	E = l0 + W
	p = l1 + W
	if base.B2i32(p&3 == D)|base.B2i32(o == D) != 0 {
		c = p
		e = o
		k = base.B2i32(o != D)
		f = E
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(X)
	if X == 0 {
		g = p
		h = o
		i = E
		goto b
	}
	Y = 3
	q = l2 - Y
	F = 0
	Z = 2
	G = l0 + Z
	r = l1 + Z
	if base.B2i32(r&Y == F)|base.B2i32(q == F) != 0 {
		c = r
		e = q
		k = base.B2i32(q != F)
		f = G
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aa)
	if aa == 0 {
		g = r
		h = q
		i = G
		goto b
	}
	s = l2 - 4
	H = 0
	I = 3
	J = l0 + I
	t = l1 + I
	if base.B2i32(t&I == H)|base.B2i32(s == H) != 0 {
		c = t
		e = s
		k = base.B2i32(s != H)
		f = J
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ab)
	if ab == 0 {
		g = t
		h = s
		i = J
		goto b
	}
	ac = 4
	ad = l2 - 5
	c = l1 + ac
	e = ad
	k = base.B2i32(ad != 0)
	f = l0 + ac
	goto c
o:
	g = l1
	h = j
	i = l0
	goto b
	goto a
}
func Fn6468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, A, B, g, q, C, h, D, E, r, d, F, G int32
	var H, c, I, J, K, s, L, N, t, u, v, O, i, w, P, f int32
	var Q, x, R, S, e, y, T, U, j, k, V, z, W, X int32
	var Y, Z int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if p != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3171(m, n, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	g = 11295328
	q = B
g:
	if q&255 == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	h = Fn4567(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if h != 0 {
		r = h
		d = h
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 0
a:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return X + 28
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	m.StepsLeft = b - 1
	c = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, r, l2, 0, l0+F)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	s = K - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+N != c {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y - 1
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if z&65280 == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	goto a
f:
	g = o
	q = p
	goto g
b:
	m.StepsLeft = b
	return 0
h:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	r = C
	d = 0
	goto d
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t&65280 == 0 {
		f = c
		goto e
	}
	if t&255 == 10 {
		goto k
	}
	i = c
l:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
	f = i
e:
	Y = *(*int64)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(x))) = Y
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if O == 0 {
		f = v
		goto e
	}
	i = v
	goto l
j:
	Z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(c))) = Z
	m.StepsLeft = b - 1
	Fn4869(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto a
	goto a
}
