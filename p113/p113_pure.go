package p113

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p107"
	"unsafe"
)

func Fn36(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, x, b, y, z, j, A, B, C, f, k, l, g, D, n, o int32
	var E, F, h, i, p, G, H, I, q, J, r, s, t, u, v, w int32
	var d int64
	_ = H
	e = 0
	x = m.G0
	b = x - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = l2
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l2
	m.StepsLeft = c - 1
	y = Fn37(m, e, l1, b+280, b+80, b+240)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j & -33
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if A == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C != 0 {
		o = e
		goto d
	}
	f = e
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k - 1 | k
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&8 != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g + D
	n = 0
g:
	if n != 0 {
		h = -1
		i = f
		goto h
	}
	o = f
d:
	m.StepsLeft = c - 1
	E = Fn37(m, l0, l1, b+280, b+80, b+240)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = E
	i = o
h:
	if i != 0 {
		goto i
	}
	s = h
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = t | j&u
	if t&u != 0 {
		goto k
	}
	v = s
l:
	w = v
m:
	m.G0 = b + 288
	m.StepsLeft = c
	return w
a:
	m.StepsLeft = c
	return 0
b:
	w = -1
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	f = B
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l | 32
	n = -1
	goto g
i:
	p = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = c - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, p)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	if J != 0 {
		goto n
	}
	r = -1
o:
	s = r
	goto j
n:
	r = h
	goto o
k:
	v = -1
	goto l
}
func Fn53(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, q, y, V, W, X, Y, z, A, B, C int64
	var g, e, D, E, F, h, Z, l, aa, ab, r, s, ac, ad, G, i int32
	var ae, c, af, ag, ah, ai, aj, ak, j, H, I, al, am, an, k, n int32
	var o, J, ao, ap, aq, t, u, ar, K, v, as, at, d, f, au, av int32
	var L, N, aw, O, P, ax, p, ay, Q, az, R, aA, aB, w, S, T int32
	var U, aC, aD int32
	_, _, _ = X, ae, ay
	x = 0
	g = m.G0
	e = g + -64
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l0
	D = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = D
	E = l0
	F = D
	q = x
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(F) <= uint32(E) {
		goto c
	}
	h = g + -16
	Z = m.G0
	l = Z - 16
	m.G0 = l
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(ab) <= uint32(aa) {
		s = 0
		goto d
	}
	m.StepsLeft = b - 1
	r = Fn61(m, h, l+8)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		s = r
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(l)+8))
	V = int64(uint64(y) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(V)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = base.I32_wrap_i64(y) & 7
	s = r
d:
	m.G0 = l + 16
	if s == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if ac == 1 {
		goto g
	}
	c = g + -16
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch af {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	case 5:
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = ak
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	H = j
l:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(I) < uint32(H) {
		goto m
	}
n:
	z = q
o:
	al = *(*int32)(unsafe.Add(a, uint32(e)+52))
	am = *(*int32)(unsafe.Add(a, uint32(e)+48))
	E = am
	F = al
	q = z
	goto f
p:
	an = m.G0
	k = an - 16
	m.G0 = k
	n = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	o = g + -28
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(n)
	*(*int32)(unsafe.Add(a, _consts[2])) = n
	A = *(*int64)(unsafe.Add(a, _consts[3]))
	if base.B2i32(A == 0)|base.B2i32(q != A) != 0 {
		t = 1
		goto e
	}
	J = 0
	*(*int64)(unsafe.Add(a, _consts[3])) = 0
	m.StepsLeft = b - 1
	Fn23493(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if ap == 0 {
		t = J
		goto e
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(aq)
	t = J
e:
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[5])) = u
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if ar != 0 {
		goto q
	}
	K = t
r:
	*(*int32)(unsafe.Add(a, _consts[6])) = K
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if v != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = v + u + 8
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	Fn48(m, o, 46132176, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	d = g + -40
	m.StepsLeft = b - 1
	f = Fn57(m, g+-52, o)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if L < 0 {
		goto u
	}
	N = L
v:
	if N != 0 {
		goto w
	}
x:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if aA < 0 {
		goto y
	}
z:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	B = base.I64_extend_i32_u(S) | base.I64_extend_i32_u(w)<<32
B:
	C = B
C:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U != 0 {
		goto D
	}
E:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(o)+11)))
	if aC < 0 {
		goto F
	}
G:
	m.G0 = e - -64
	m.StepsLeft = b
	return C
c:
	goto p
g:
	ad = m.G0
	G = 16
	i = ad - G
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = b - 1
	ae = Fn61(m, h, i+8)
	a = m.M
	b = m.StepsLeft
	W = *(*int64)(unsafe.Add(a, uint32(i)+8))
	m.G0 = i + G
	z = W
	goto o
k:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	j = aj + 4
	goto a
j:
	m.StepsLeft = b - 1
	Y = Fn55(m, c)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	j = ai + base.I32_wrap_i64(Y)
	goto a
i:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	j = ah + 8
	goto a
h:
	m.StepsLeft = b - 1
	X = Fn55(m, c)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	H = ag
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	goto n
b:
	m.StepsLeft = b
	return 0
q:
	K = 3
	goto r
s:
	base.MemoryCopy(m, u+46132184, int32(54520800), v)
	goto t
u:
	N = av
	goto v
w:
	m.StepsLeft = b - 1
	Fn62(m, d, 1, 2)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if O < 0 {
		goto H
	}
	P = O
I:
	m.StepsLeft = b - 1
	Fn63(m, d, base.I64_extend_i32_u(P))
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	ay = base.B2i32(p < 0)
	if p < 0 {
		goto J
	}
	Q = f
K:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if p < 0 {
		goto L
	}
	R = p
M:
	m.StepsLeft = b - 1
	Fn64(m, d, Q, R)
	a = m.M
	b = m.StepsLeft
	goto x
H:
	P = aw
	goto I
J:
	Q = ax
	goto K
L:
	R = az
	goto M
y:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn23726(m, aB)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	if w == 0 {
		B = 0
		goto B
	}
	m.StepsLeft = b - 1
	Fn23726(m, w)
	a = m.M
	b = m.StepsLeft
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	C = 0
	goto C
D:
	m.StepsLeft = b - 1
	Fn23726(m, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto E
F:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn23726(m, aD)
	a = m.M
	b = m.StepsLeft
	goto G
}
func Fn152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, f, A, p, q, h, i, r, B, C, s, D, E, F, e int32
	var t, j, u, v, k, c, G, d, w, H, l, g, x, y, I, J int32
	var K, L int32
	var n int64
	o = 0
	z = m.G0
	f = z - 16
	m.G0 = f
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if p == o {
		goto e
	}
	q = p + 1
	h = o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = q - 1
	r = 0
	if i == r {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	C = *(*int32)(unsafe.Add(a, uint32(B+h)))
	if C != A {
		q = i
		h = h + 4
		goto f
	}
g:
	s = base.B2i32(i != r)
h:
	if s == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	m.StepsLeft = b - 1
	Fn4517(m, 1, 8691607, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = 0
	goto h
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D == 1 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if 24 <= uint32(t-j) {
		goto k
	}
	u = 40
	v = t - e
	if uint32(v) <= uint32(u) {
		goto l
	}
	k = v
m:
	m.StepsLeft = b - 1
	c = Fn5030(m, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[8])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + k
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 40
	d = c + 16
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+244)) = d
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	m.StepsLeft = b - 1
	w = Fn4552(m, l1+44, 8528093, 11)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto n
	}
	l = 0
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	g = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	x = 0
	if base.B2i32(g == 26)|base.B2i32(g == x)|base.B2i32(g == 18) == x {
		goto p
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = 18
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	E = Fn4980(m, 24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		d = E
		goto c
	}
b:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = j + 24
	d = j
	goto c
l:
	k = u
	goto m
n:
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	l = H
	goto o
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)+256))
	if I != g {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if J != l1 {
		goto a
	}
	goto d
	goto d
}
func Fn291(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, h, d, l, n, o, p, q, r, s, t, u, i, v, w int32
	var x, j, y, g, z, A, B, e, C int32
	var f int64
	k = m.G0
	c = k - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h) <= 1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn690(m, 0, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn691(m, 1, e, e, e, e)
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
d:
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	if d == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if o&4 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	if r != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+184))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = i
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = i
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = x
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if h != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
c:
	m.StepsLeft = b - 1
	Fn288(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn4521(m, l, 8551414, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn4521(m, p, 8551375, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn4521(m, s, 8420152, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if j&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
	goto c
}
func Fn407(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, e, u, v, w, x, d, y, z, A, g, h, i, j, P, Q int32
	var B, C, k, R, S, c, D, E, T, F, G, H, l, n, o, p int32
	var U, V, I, J, q, W, K, f, X, L, Y, Z, aa, ab, ac, r int32
	var ad, s, ae, t, af, ag, N, ah, ai int32
	_, _ = aa, ah
	O = m.G0
	e = O - 16
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, _consts[14]))
	if base.B2i32(u == 0)|base.B2i32(l0 == u) != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+260))
	d = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if v == d {
		goto e
	}
	c = v
	D = w
f:
	E = *(*int32)(unsafe.Add(a, uint32(D)+264))
	T = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if T == c {
		goto g
	}
h:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if W == 1 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[14]))
	f = *(*int32)(unsafe.Add(a, uint32(K)+180))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = 136
	if X&L != L {
		goto i
	}
	if f == 0 {
		goto j
	}
	N = f
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	m.StepsLeft = b - 1
	ah = Fn4587(m, N, l1, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	y = 16
	z = l1 + y
	A = x + y
	if z == A {
		goto l
	}
	g = z
	h = A
	i = d
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto n
	}
	j = 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[16]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[16]))))
	if B == C {
		g = g + j
		h = h + j
		i = i - j
		goto m
	}
	k = B - C
c:
	if k == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[15]))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = S
	D = R
	goto f
l:
	k = 0
	goto c
n:
	k = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto c
g:
	F = 16
	G = l1 + F
	H = E + F
	if G == H {
		goto o
	}
	l = G
	n = H
	o = c
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto q
	}
	p = 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[16]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[16]))))
	if I == J {
		l = l + p
		n = n + p
		o = o - p
		goto p
	}
	q = I - J
d:
	if q == 0 {
		goto a
	}
	goto h
o:
	q = 0
	goto d
q:
	q = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto d
i:
	if f != 0 {
		goto r
	}
	r = K
s:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ad & -8388609
	*(*int32)(unsafe.Add(a, _consts[14])) = 0
	goto a
r:
	m.StepsLeft = b - 1
	Fn4614(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5027(m, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		aa = 46101392
		ab = *(*int32)(unsafe.Add(a, _consts[14]))
		*(*int32)(unsafe.Add(a, uint32(ab)+180)) = 0
		ac = *(*int32)(unsafe.Add(a, _consts[14]))
		r = ac
		goto s
	}
b:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	s = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	t = 0
	m.StepsLeft = b - 1
	Fn4555(m, s, t, t, t)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(ag)+180)) = s
	N = s
	goto k
}
func Fn714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, k, f, g, l, n, o, p, q, r, s, t, i, u, v, j int32
	var e int32
	var c, d float64
	h = 0
	k = m.G0
	f = k - 16
	m.G0 = f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch g - 5 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if uint32(g) <= 2 {
		goto h
	}
	if g == 3 {
		goto i
	}
b:
	e = 0
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
i:
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	e = j
	goto a
c:
	e = 1
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	p = Fn4772(m, o, l1, f+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	switch p {
	case 0:
		goto b
	default:
	case 4:
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(d, d)|base.F64_gt(d, float64(2.147483647e+09))|base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		goto b
	}
	if base.F64_ne(base.F64_trunc(d), d) != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_s(d)
	goto c
f:
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(c, c)|base.F64_gt(c, float64(2.147483647e+09))|base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		e = h
		goto a
	}
	if base.F64_ne(base.F64_trunc(c), c) != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_s(c)
	goto c
l:
	if l2 != -1 {
		goto n
	}
o:
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	if n != 0 {
		e = h
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4708(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto o
	}
d:
	m.StepsLeft = b
	return 0
j:
	if l2 != -1 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, _consts[17]))
	if t != 0 {
		goto b
	}
	goto k
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4709(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	goto q
h:
	i = 1
	if g == i {
		goto r
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	e = i
	goto a
r:
	m.StepsLeft = b - 1
	u = Fn711(m, 8438330, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	if u == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn959(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, ax, c, ay, G, H, f, I, J, o, g, K, L, N, az, O int32
	var p, aA, P, h, Q, R, q, i, S, T, U, aB, V, r, aC, W int32
	var j, X, Y, s, k, Z, aa, ab, aD, ac, ad, aE, ae, af, l, ag int32
	var ah, t, n, ai, aj, ak, aF, al, u, aG, v, aH, am, an, w, aI int32
	var x, aJ, aK, y, ao, aL int32
	var z, A, B, C, D, ap, aq, ar, e, as, at, au, av, E, F, d int64
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	m.StepsLeft = b - 1
	c = Fn5038(m, 1, 20)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 7200
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	if ax == 77 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aE == 74 {
		goto h
	}
i:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = af + l
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ah != 48 {
		goto k
	}
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag + al
	l = l + al
	goto j
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	m.StepsLeft = b
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aG == 47 {
		goto l
	}
m:
	m.StepsLeft = b
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = G + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	f = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = H + f
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J != 48 {
		goto o
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + O
	f = f + O
	goto n
p:
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(z)
	if z == -9999999 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aA != 46 {
		goto a
	}
	P = p + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	h = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P + h
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if R != 48 {
		goto r
	}
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + V
	h = h + V
	goto q
o:
	o = 0
	g = f
	K = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = (K - 48) & 255
	if uint32(L) <= 9 {
		goto t
	}
	if g != 0 {
		goto u
	}
	z = -9999999
v:
	goto p
t:
	N = g + (G + 2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	az = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	o = o*10 + L
	g = g + 1
	K = az
	goto s
u:
	z = base.I64_extend_i32_s(o)
	goto v
w:
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(A)
	if A == -9999999 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aC != 46 {
		goto a
	}
	W = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	j = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = W + j
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Y != 48 {
		goto y
	}
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = X + ac
	j = j + ac
	goto x
r:
	q = 0
	i = h
	S = R
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = (S - 48) & 255
	if uint32(T) <= 9 {
		goto A
	}
	if i != 0 {
		goto B
	}
	A = -9999999
C:
	goto w
A:
	U = i + (p + 2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	q = q*10 + T
	i = i + 1
	S = aB
	goto z
B:
	A = base.I64_extend_i32_s(q)
	goto C
D:
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(B)
	if B != -9999999 {
		goto d
	}
	goto a
y:
	s = 0
	k = j
	Z = Y
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = (Z - 48) & 255
	if uint32(aa) <= 9 {
		goto F
	}
	if k != 0 {
		goto G
	}
	B = -9999999
H:
	goto D
F:
	ab = k + (r + 2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	s = s*10 + aa
	k = k + 1
	Z = aD
	goto E
G:
	B = base.I64_extend_i32_s(s)
	goto H
h:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + ae
	goto i
I:
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(C)
	if C == -9999999 {
		goto a
	}
	goto d
k:
	t = 0
	n = l
	ai = ah
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = (ai - 48) & 255
	if uint32(aj) <= 9 {
		goto K
	}
	if n != 0 {
		goto L
	}
	C = -9999999
M:
	goto I
K:
	ak = n + (af + 1)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	t = t*10 + aj
	n = n + 1
	ai = aF
	goto J
L:
	C = base.I64_extend_i32_s(t)
	goto M
l:
	v = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	D = 0
	ap = 4294967296
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch aH - 43 {
	case 0:
		aq = ap
		goto e
	default:
		an = v
		ar = ap
	case 2:
		goto N
	}
O:
	e = -9999999
	m.StepsLeft = b - 1
	as = Fn960(m, l0)
	a = m.M
	b = m.StepsLeft
	if as == e {
		d = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aI != 58 {
		y = w
		E = D
		F = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	m.StepsLeft = b - 1
	at = Fn960(m, l0)
	a = m.M
	b = m.StepsLeft
	if at == -9999999 {
		d = e
		goto b
	}
	au = at * 4294967236
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aJ != 58 {
		y = x
		E = au
		F = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	m.StepsLeft = b - 1
	av = Fn960(m, l0)
	a = m.M
	b = m.StepsLeft
	if av == -9999999 {
		d = e
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = aK
	E = au
	F = av
f:
	if y == an {
		d = e
		goto b
	}
	d = ar * (E + as*4294963696 - F) >> 32
b:
	ao = base.I32_wrap_i64(d)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao
	if d == -9999999 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0 - ao
	goto m
e:
	am = u + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	an = am
	ar = aq
	goto O
N:
	aq = -4294967296
	goto e
}
func Fn1043(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, af, G, ag, f, d, ah, t, g, ai, H, I, u, v, J, K int32
	var aj, ak, L, h, N, i, O, al, am, c, w, j, an, x, k, ao int32
	var y, P, ap, aq, Q, R, z, A, S, T, ar, as, U, l, V, n int32
	var W, at, au, B, X, av, Y, Z, aa, o, p, q, r, s, aw, C int32
	var ab, D, E, ac, ad, ax, ay, az, F, ae int32
	e = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if af != 2 {
		goto h
	}
	f = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[18]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 8 {
		goto i
	}
	y = d
j:
	P = 1
	if y == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Y = f
	Z = P
	aa = ap + 16
l:
	o = 0
	p = Y
	q = Z
	r = aa
	s = 3
a:
	m.StepsLeft = b - 1
	Fn691(m, s, q, r, o, p)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto m
	}
	m.StepsLeft = b
	return
b:
	ab = 16
	D = w - ab
	E = C - ab
	ac = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(D)+12)))
	if ax == ac {
		goto n
	}
	if ad&1 != 0 {
		F = ac
		goto e
	}
	m.StepsLeft = b - 1
	az = Fn1019(m, D, E)
	a = m.M
	b = m.StepsLeft
	F = az
e:
	ae = F
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	m.StepsLeft = b
	return
h:
	G = 2
	m.StepsLeft = b - 1
	Fn690(m, G, G)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		o = e
		p = e
		q = e
		r = e
		s = 1
		goto a
	}
m:
	m.StepsLeft = b
	return
f:
	X = 2
	if B == 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Y = j
	Z = X
	aa = av + 16
	goto l
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aq&1 != 0 {
		goto r
	}
	U = k
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = base.B2i32(l == c)
	if l == c {
		n = V
		goto c
	}
	if l != 0 {
		U = l
		goto s
	}
	n = V
c:
	W = n
t:
	if W != 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, _consts[18]))
	B = au
	goto f
i:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto v
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if g == d {
		c = d
		w = t
		goto g
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ai&1 != 0 {
		goto w
	}
	L = g
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(h == d)
	if h == d {
		i = N
		goto d
	}
	if h != 0 {
		L = h
		goto x
	}
	i = N
d:
	O = i
y:
	if O == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	c = al
	w = am
g:
	j = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an != 8 {
		B = c
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == 0 {
		C = x
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if k != c {
		goto q
	}
	C = x
	goto b
z:
	ao = *(*int32)(unsafe.Add(a, _consts[18]))
	y = ao
	goto j
v:
	c = 0
	w = t
	goto g
w:
	H = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if H == 0 {
		goto A
	}
	I = H + 1
	u = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = I - 1
	J = 0
	K = base.B2i32(v != J)
	if v == J {
		i = K
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+288))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+u)))
	if ak != d {
		I = v
		u = u + 4
		goto B
	}
	i = K
	goto d
A:
	O = 0
	goto y
k:
	o = 18
	p = f
	q = P
	r = e
	s = 9
	goto a
r:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if Q == 0 {
		goto C
	}
	R = Q + 1
	z = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = R - 1
	S = 0
	T = base.B2i32(A != S)
	if A == S {
		n = T
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)+288))
	as = *(*int32)(unsafe.Add(a, uint32(ar+z)))
	if as != c {
		R = A
		z = z + 4
		goto D
	}
	n = T
	goto c
C:
	W = 0
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	C = at
	goto b
p:
	o = 18
	p = j
	q = X
	r = 0
	s = 9
	goto a
n:
	if ad&1 == 0 {
		F = -1
		goto e
	}
	m.StepsLeft = b - 1
	ay = Fn1019(m, E, D)
	a = m.M
	b = m.StepsLeft
	ae = ay
	goto o
}
func Fn1047(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, e, y, z, n, o, c, f, i, p, g, d, q, r, s, t int32
	var u, v, w, A, B, C, D, E, h, j, x, k, F int32
	m.StepsLeft = a - 1
	l = Fn23713(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn5033(m, l, 2, 1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if l == 0 {
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(n)
	o = 1
	c = e + o
	f = l0 + o
	i = n
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = c - 1
	g = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch d - 43 {
	case 0, 2:
		goto a
	case 1:
		goto h
	default:
	}
	if d == 95 {
		goto a
	}
	if d == 0 {
		goto i
	}
h:
	q = 48
	r = 10
	s = base.B2i32(uint32((d-q)&255) < uint32(r))
	t = 46
	u = base.B2i32(i == t)
	v = i - q
	if s|base.B2i32(d == t)|(base.B2i32(9 < uint32(v))|u) != 0 {
		goto j
	}
	w = 1
k:
	if w == 0 {
		goto l
	}
	if g == 46 {
		h = c
		j = d
		goto b
	}
	A = 46
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	h = c + 1
	j = B
b:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(j)
	x = h
m:
	k = x + 1
c:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	c = k
	f = f + 1
	i = F
	goto g
e:
	m.StepsLeft = a
	return 0
f:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(z)
	m.StepsLeft = a
	return e
d:
	E = 46
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(E)
	x = c
	goto m
i:
	if g == 46 {
		goto n
	}
	D = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(D)
	m.StepsLeft = a
	return e
l:
	if base.B2i32(uint32(d-48) < 10)|base.B2i32(uint32(d|32-97) < 26) != 0 {
		h = c
		j = d
		goto b
	}
	if g != 46 {
		goto d
	}
	k = c
	goto c
a:
	if g == 46 {
		k = c
		goto c
	}
	goto d
j:
	w = s & base.B2i32(u|base.B2i32(uint32(v) < uint32(r)) == 0)
	goto k
n:
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(C)
	m.StepsLeft = a
	return e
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
	q = Fn4556(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	d = 9492128
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	s = Fn4556(m)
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
	Fn742(m, f, 8428966, 3, base.B2i32(u != 0))
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*float32)(unsafe.Add(b, uint32(d+8)))
	m.StepsLeft = a - 1
	Fn740(m, f, 8453609, 6, base.I32_trunc_sat_f32_s(L))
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
	Fn741(m, c+16, 8745159, 11)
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
	A = Fn23713(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4552(m, z, h, A)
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
	I = Fn4602(m, k, c+16)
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
	Fn745(m, f, 8745159, 11, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	B = Fn4556(m)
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
	D = Fn23713(m, i)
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
func Fn1276(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, A, c, g, q, B, h, C, D, r, s, E, i, F, j, G int32
	var t, u, v, H, d, k, I, J, w, K, L, x, y, z, l, n int32
	var o, p, N, f, O, P int32
	_ = O
	e = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-4) <= 4294967292 {
		goto f
	}
	h = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto g
	}
	r = 1
	m.StepsLeft = b - 1
	s = Fn708(m, h, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if s != 0 {
		i = s
		goto c
	}
	x = h
	y = r
	z = 4
h:
	l = 9
	n = z
	o = x
	p = y
d:
	m.StepsLeft = b - 1
	Fn691(m, l, p, 0, n, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 16
	m.StepsLeft = b - 1
	O = Fn1381(m, base.B2i32(f == 0), c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
f:
	q = 1
	m.StepsLeft = b - 1
	Fn690(m, q, 3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		l = q
		n = e
		o = e
		p = e
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = 1
	if g == j {
		f = j
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch G - 2 {
	case 0:
		goto j
	case 1:
		d = j
		goto e
	default:
	}
	t = 2
	u = l0 - -64
	m.StepsLeft = b - 1
	v = Fn712(m, u, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if v == 2 {
		goto k
	}
	d = base.B2i32(v != 0)
e:
	if g != 3 {
		f = d
		goto b
	}
	k = l0 + 80
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == 4 {
		goto l
	}
	w = 3
	m.StepsLeft = b - 1
	K = Fn715(m, k, c+8, w)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		f = d
		goto b
	}
	x = k
	y = w
	z = 0
	goto h
g:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	i = D
	goto c
j:
	d = 0
	goto e
k:
	l = 9
	n = 2
	o = u
	p = t
	goto d
l:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	f = d
	goto b
}
func Fn1489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, r, s, t, u, e, v, f, w, x, g, y int32
	var h, c, z, i, A, d, B int32
	var j, k float64
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l != 5 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(j, j) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn698(m, 2, 8854236, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if o != 5 {
		goto d
	}
	k = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(k, k) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn698(m, 3, 8854236, 0)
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
d:
	m.StepsLeft = b - 1
	q = Fn4754(m, l3, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4754(m, l3, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto g
	}
	m.StepsLeft = b - 1
	w = Fn4754(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if i&65280 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
b:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8967945, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	m.StepsLeft = b
	return
g:
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if f&65280 == 0 {
		goto b
	}
	d = e
	goto e
h:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if h&65280 == 0 {
		goto b
	}
	d = g
	goto e
}
func Fn1637(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, A, c, o, B, e, C, D, p, q, E, r, f, F, G, s int32
	var H, I, g, t, J, K, h, u, v, L, N, i, j, k, w, x int32
	var y, z, O, P, l, n, Q, R int32
	d = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o&-2 != 2 {
		goto g
	}
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto h
	}
	p = 1
	m.StepsLeft = b - 1
	q = Fn708(m, e, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if q != 0 {
		r = q
		goto c
	}
	i = e
	j = p
	k = 4
d:
	w = k
	x = i
	y = j
	z = 9
i:
	m.StepsLeft = b - 1
	Fn691(m, z, y, 0, w, x)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1638(m, l1, r, Q, n, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = P
	n = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn690(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		w = 0
		x = d
		y = d
		z = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	f = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 4 {
		goto l
	}
	s = 2
	m.StepsLeft = b - 1
	H = Fn715(m, f, c+8, s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto e
	}
	i = f
	j = s
	k = 0
	goto d
h:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	r = D
	goto c
e:
	if o == 2 {
		goto m
	}
	g = l0 + 80
	t = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch J - t {
	case 0:
		h = 0
		u = t
		goto f
	default:
	case 3:
		goto n
	}
	v = 3
	m.StepsLeft = b - 1
	L = Fn715(m, g, c+12, v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto k
	}
	i = g
	j = v
	k = 1
	goto d
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	goto e
m:
	l = 0
	n = 1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	l = h
	n = u
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	h = K
	u = 0
	goto f
}
func Fn1936(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	L = Fn5063(m, l0, n, 0)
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
func Fn2149(m *base.Module, l0 int32) int32 {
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
	h = Fn2129(m, n, a, -1, a+24, a+28)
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
	A = Fn2130(m, a, j-d-4)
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
func Fn2188(m *base.Module, l0 int32, l1 int32) {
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
	C = *(*int32)(unsafe.Add(a, _consts[19]))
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
	x = Fn2183(m, h)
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
	K = Fn3210(m, x, i)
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
	q = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn697(m, 1, 8726504, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
h:
	E = *(*int32)(unsafe.Add(a, _consts[20]))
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
	c = Fn23713(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5030(m, c&-8+24)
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
func Fn2349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn2300(m, h, l0, l0+l1)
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
	w = Fn2277(m, c+92)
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
	D = Fn2334(m, d, g-d)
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
	F = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	G = Fn524(m, F, 8708032, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn2301(m, c+92)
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
	J = *(*int32)(unsafe.Add(b, _consts[22]))
	m.StepsLeft = a - 1
	K = Fn524(m, J, 8862923, 0)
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
	o = Fn2332(m)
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
	q = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	r = Fn524(m, q, 8767294, 0)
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
	t = Fn2333(m, e, f, l2, l4)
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
	Fn2301(m, f)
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
	y = Fn2332(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y|l4 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[22]))
	m.StepsLeft = a - 1
	B = Fn524(m, A, 8862923, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = a - 1
	j = Fn2335(m)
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
func Fn2420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var w, g, b, h, x, y, e, f, z, c, i, n, A, j, o, B int32
	var C, D, E, k, p, F, q, r, s, G, t, H, u, l, I, J int32
	var K, v int32
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = w
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(l2) <= uint32(g) {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(b) <= 127 {
		goto g
	}
	if 194727 < uint32(b) {
		c = 65535
		goto a
	}
	if uint32(b) <= 65517 {
		goto h
	}
	if uint32(b) < 131210 {
		c = 65535
		goto a
	}
	if uint32(b) < 172369 {
		goto i
	}
	if uint32(b) < 194708 {
		c = 65535
		goto a
	}
	if b == 194727 {
		c = 65535
		goto a
	}
	e = 45369920
	f = -389416
b:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(f+(e+b<<1)))))
	c = z
a:
	i = c & 65535
	if i == 65535 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(E) < uint32(k+2) {
		goto c
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + p
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = 65535
	r = 157
	s = base.I32_div_u_s(i&q, r)
	G = s - 127
	*(*uint8)(unsafe.Add(a, uint32(F+k))) = uint8(G)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + p
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = t + H
	l = i - s*r
	if uint32(l&q) <= 62 {
		goto k
	}
	J = l + 98
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(J)
d:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = K + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	g = v
	goto e
l:
	m.StepsLeft = d
	return 15
f:
	m.StepsLeft = d
	return 0
c:
	goto l
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == x {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(y+h))) = uint8(b)
	goto d
h:
	if uint32(b-167) < 939 {
		goto m
	}
	if uint32(b) < 8211 {
		c = 65535
		goto a
	}
	if uint32(b) < 40882 {
		goto n
	}
	if uint32(b) <= 64011 {
		c = 65535
		goto a
	}
	e = 45284576
	f = -128024
	goto b
m:
	e = 45217344
	f = -334
	goto b
n:
	e = 45219232
	f = -16422
	goto b
i:
	e = 45287600
	f = -262420
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(A) < uint32(j+o) {
		goto c
	}
	if j != 0 {
		goto p
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + D
	goto d
o:
	m.StepsLeft = d
	return 1
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, B+o, n, j)
	goto q
k:
	I = l | 64
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(I)
	goto d
}
func Fn2885(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, B, c, e, C, d, D, i, j, k, E, F, l, n, o, G int32
	var f, H, I, p, J, q, K, L, r, s, t, u, N int32
	var v, w, x, y, O, P, Q, g, z, A, R int64
	var S float64
	h = 0
	v = 0
	B = m.G0
	c = B - 112
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
	e = c + 32
	C = m.G0
	d = C - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	i = Fn23525(m, D, 1, d+8)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	w = *(*int64)(unsafe.Add(a, uint32(d)+8))
	x = 1000000000
	y = base.I64_div_u_s(w, x)
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	O = w - y*x
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(O)
f:
	m.G0 = d + 16
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(j) {
		goto g
	}
	P = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	Q = *(*int64)(unsafe.Add(a, uint32(c)+32))
	g = P + Q*1000000000
	if j == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch F - 2 {
	case 0:
		goto b
	case 1:
		goto h
	default:
	}
	l = 1
	n = l0 + 48
	m.StepsLeft = b - 1
	o = Fn712(m, n, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	switch o {
	case 0:
		goto b
	default:
	case 2:
		r = o
		s = 9
		t = l
		u = n
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	f = c + 32
	m.StepsLeft = b - 1
	H = Fn903(m, f, 65, 8417943, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(H+f))) = uint8(p)
	m.StepsLeft = b - 1
	S = Fn305(m, f, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = S
d:
	m.G0 = c + 112
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, _consts[24])) = i
	goto f
c:
	m.StepsLeft = b - 1
	Fn691(m, s, t, 0, r, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
g:
	k = 1
	m.StepsLeft = b - 1
	Fn690(m, 0, k)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		r = 0
		s = k
		t = h
		u = h
		goto c
	}
a:
	m.StepsLeft = b
	return
b:
	q = 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	z = 1000000000
	A = base.I64_div_u_s(g, z)
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(A)
	R = g - A*z
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(R)
	m.StepsLeft = b - 1
	K = Fn4561(m, c+32, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto d
}
func Fn2899(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, i, y, p, z, A, j, B, C, D, E, q, r, s, t int32
	var d, F, G, H, u, v, I, k, l, J, w, e, f, g, h, K int32
	var L, x, c, N, O, P, Q, R, S int32
	_ = P
	n = 0
	o = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i) <= uint32(o) {
		goto f
	}
	p = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 9 {
		goto g
	}
h:
	q = 1
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	if r != 0 {
		goto i
	}
	s = 9
j:
	if r != 0 {
		goto k
	}
	t = 14
l:
	e = s
	f = q
	g = p
	h = t
b:
	m.StepsLeft = b - 1
	Fn691(m, e, f, 0, h, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != 0 {
		goto n
	}
	x = 0
o:
	m.StepsLeft = b - 1
	c = Fn2890(m, k+16, L, x, l, 2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c != 0 {
		goto p
	}
c:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn690(m, 2, -1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = o
		f = n
		g = n
		h = 0
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	d = l0 - -64
	F = *(*int32)(unsafe.Add(a, uint32(j)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 6 {
		goto q
	}
	u = 2
	m.StepsLeft = b - 1
	v = Fn708(m, d, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if v != 0 {
		k = v
		goto e
	}
	e = 9
	f = u
	g = d
	h = 4
	goto b
g:
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if A == B {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[20]))
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C == D {
		goto d
	}
	m.StepsLeft = b - 1
	Fn697(m, 1, 8726504, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	s = q
	goto j
k:
	t = 0
	goto l
e:
	l = i - 2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if J&8 == 0 {
		goto m
	}
	if l != 0 {
		goto r
	}
	w = 2
s:
	e = 10
	f = w
	g = d
	h = 0
	goto b
q:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	k = H
	goto e
r:
	w = i
	goto s
n:
	x = l0 + 80
	goto o
p:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	P = Fn3181(m, F, c+16, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2969(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, j, z, k, l, A, B, d, C, D, E, F, n, o int32
	var p, q, e, r, G, s, t, H, I, f, g, h, i, J, K, u int32
	var L, N, O, v, P, Q, w int32
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto f
	}
	l = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 9 {
		goto g
	}
h:
	n = 1
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	if o != 0 {
		goto i
	}
	p = 9
j:
	if o != 0 {
		goto k
	}
	q = 14
l:
	f = n
	g = p
	h = l
	i = q
b:
	m.StepsLeft = b - 1
	Fn691(m, g, f, 0, i, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	if u <= 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3101(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	v = Fn3180(m, r, 5, O, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3104(m, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if v <= 0 {
		goto n
	}
	w = v
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto c
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = K
	goto d
f:
	j = 2
	m.StepsLeft = b - 1
	Fn690(m, j, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		k = 0
		f = k
		g = 1
		h = 0
		i = k
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	e = l0 - -64
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto q
	}
	t = 2
	m.StepsLeft = b - 1
	H = Fn715(m, e, c+12, t)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto p
	}
	f = t
	g = 9
	h = e
	i = 0
	goto b
g:
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[20]))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == E {
		goto e
	}
	m.StepsLeft = b - 1
	Fn697(m, 1, 8726504, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
i:
	p = n
	goto j
k:
	q = 0
	goto l
q:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	u = s
	goto d
m:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8959317, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
n:
	w = -1
	goto o
}
func Fn3029(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, t, u, v, j, k, l, w, n, o, p, q, x, y int32
	var r, e, f, c, z, A, B, C, D, E, s, F, d int32
	var G, H int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto d
	}
	if g == 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch v - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		e = 8954789
		goto c
	default:
	}
	j = 1
	k = l0 + 48
	m.StepsLeft = b - 1
	l = Fn712(m, k, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l != 2 {
		goto h
	}
	n = k
	o = 9
	p = 3
	q = j
i:
	m.StepsLeft = b - 1
	Fn691(m, o, q, 0, p, n)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return
c:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	m.StepsLeft = b - 1
	c = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(A)
	G = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	H = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	B = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(B)
	m.StepsLeft = b - 1
	Fn337(m, c, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		d = f
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	s = E - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		d = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = f
	goto b
h:
	if l != 0 {
		goto j
	}
	r = 8959600
k:
	e = r
	goto c
g:
	e = 8959600
	goto c
f:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	d = y
	goto b
d:
	h = 1
	i = 0
	m.StepsLeft = b - 1
	Fn690(m, i, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		n = 0
		o = h
		p = i
		q = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
e:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	d = u
	goto b
j:
	r = 8954789
	goto k
}
func Fn3079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, i, o, v, d, k, p, w, j, x, y, z, e, l, q int32
	var A, r, f, g, B, C, D, s, E, F, t, G, H, I, J, K int32
	var L, N, O, P, Q, R, h, S, n, T int32
	u = m.G0
	c = u - 272
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 0 <= o {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	L = Fn23674(m, l1, l2, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	R = int32(uint32(P)>>4)&1<<3&8 | Q&65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(R)
	h = L
b:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if S == 1 {
		goto g
	}
c:
	m.G0 = c + 272
	m.StepsLeft = b
	return h
f:
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	m.StepsLeft = b - 1
	k = Fn23527(m, o, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = w
i:
	m.G0 = d + 16
	if j != -1 {
		f = j
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[24]))
	if x != 27 {
		f = j
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	z = m.G0
	e = z - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	m.StepsLeft = b - 1
	l = Fn23527(m, y, e+8, 1, e+4)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = A
k:
	m.G0 = e + 16
	f = r
d:
	if f < 0 {
		goto l
	}
	if f != 0 {
		h = f
		goto b
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	J = I | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(J)
	h = 0
	goto b
h:
	if k == 76 {
		goto m
	}
	p = k
n:
	*(*int32)(unsafe.Add(a, _consts[24])) = p
	j = -1
	goto i
m:
	p = 8
	goto n
j:
	if l == 76 {
		goto o
	}
	q = l
p:
	*(*int32)(unsafe.Add(a, _consts[24])) = q
	r = -1
	goto k
o:
	q = 8
	goto p
l:
	g = *(*int32)(unsafe.Add(a, _consts[24]))
	if g == 6 {
		h = 0
		goto b
	}
	if g == 27 {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if B&1 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	C = Fn847(m, g, c+16, 256)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	s = 0
	m.StepsLeft = b - 1
	Fn3109(m, l0, s, 8, s, 3, 8518737, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[24]))
	t = F
r:
	if t == 8 {
		goto e
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	H = G | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(H)
e:
	h = f
	goto b
q:
	t = g
	goto r
a:
	m.StepsLeft = b
	return 0
g:
	n = 0
	m.StepsLeft = b - 1
	Fn3045(m, n, n, n)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3100(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, d, p, q, r, g, s, e, t, h, f, u, v int32
	var w, x, i, y, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T int32
	_, _ = q, R
	l = m.G0
	c = l - 32
	m.G0 = c
	m.StepsLeft = b - 1
	n = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	d = l1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto c
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	q = Fn737(m, c, p)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(g-1) <= 77 {
		goto d
	}
	e = 0
e:
	t = *(*int32)(unsafe.Add(a, _consts[31]))
	if e != 0 {
		goto f
	}
	h = 8792333
g:
	m.StepsLeft = b - 1
	f = Fn286(m, t, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	w = *(*int32)(unsafe.Add(a, _consts[30]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	i = c + 16
	m.StepsLeft = b - 1
	Fn808(m, w, x, 8724996, 4, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[30]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn813(m, A, B, 8710211, 7, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[30]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto h
	}
	k = 9059171
i:
	m.StepsLeft = b - 1
	Fn814(m, E, F, 8696953, 11, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[30]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn812(m, H, I, 8392217, 8, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[30]))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	m.StepsLeft = b - 1
	Fn811(m, L, N, 8641471, 11, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	R = Fn4603(m, Q, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d = T
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[32])))
	e = s
	goto e
f:
	h = e
	goto g
h:
	k = j
	goto i
}
func Fn3139(m *base.Module, l0 int32, l1 int32) {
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
	Fn3101(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = 0
	A = u + 16
	m.StepsLeft = a - 1
	n = Fn3206(m, A, c, c)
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
	Fn3102(m, j)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	y = *(*int32)(unsafe.Add(b, _consts[33]))
	if y != 0 {
		j = y
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn3214(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[33])) = z
	j = z
	goto c
j:
	K = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	L = Fn101(m, v, 8421123, K)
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
	I = Fn23713(m, e+t)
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
func Fn3388(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, e, v, c, f, j, w, g, x, y, z, A, B, k, d int32
	var C, l, h, D, n, E, o, p, q, r, F, G, s, H, I, J int32
	var K, t int32
	_ = I
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 6 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if F == 0 {
		goto c
	}
	s = e
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	I = Fn4746(m, l0+H, i, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = K
e:
	m.StepsLeft = b
	return t + 28
b:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = B + j
	m.StepsLeft = b - 1
	d = Fn5030(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	l = d + 16
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = D + 1
	if n != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z&A&512 | 22
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + E
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	p = o
k:
	q = p
	r = 262
l:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	t = l1
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + w
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		q = g
		r = 6
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	p = g
	goto k
a:
	m.StepsLeft = b
	return 0
g:
	base.MemoryCopy(m, l, c+16, h)
	goto h
i:
	base.MemoryCopy(m, l+h, f+16, n)
	goto j
c:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 46101488
	goto d
}
func Fn3392(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, e, v, c, f, j, w, g, x, y, z, A, B, k, d int32
	var C, l, h, D, n, E, o, p, q, r, F, G, s, H, I, J int32
	var K, t int32
	_ = I
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 6 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if F == 0 {
		goto c
	}
	s = e
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	I = Fn4746(m, l0+H, s, i)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = K
e:
	m.StepsLeft = b
	return t + 28
b:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = B + j
	m.StepsLeft = b - 1
	d = Fn5030(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	l = d + 16
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = D + 1
	if n != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z&A&512 | 22
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + E
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	p = o
k:
	q = p
	r = 262
l:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	t = l1
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + w
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		q = g
		r = 6
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	p = g
	goto k
a:
	m.StepsLeft = b
	return 0
g:
	base.MemoryCopy(m, l, f+16, h)
	goto h
i:
	base.MemoryCopy(m, l+h, c+16, n)
	goto j
c:
	m.StepsLeft = b - 1
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 46101488
	goto d
}
func Fn3432(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3321(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 46101488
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
	y = Fn4760(m, d, l)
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
	Fn4697(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[17]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if I != 1 {
		t = r
		goto e
	}
	u = r
l:
	m.StepsLeft = b - 1
	K = Fn3344(m, l0, u)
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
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
func Fn3449(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, z, A, B, C, D, E, e, f, F, G, g int32
	var H, p, h, i, j, q, r, s, k, t, l, I, J, K, L, u int32
	var N, O, P, v int32
	var Q, R, S, T, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch x - 4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	I = Fn3441(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	v = I
j:
	m.StepsLeft = b
	return v
a:
	m.StepsLeft = b
	return l1 + 56
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn3344(m, l0, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	m.StepsLeft = b
	return O
k:
	m.StepsLeft = b - 1
	K = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if K != 0 {
		goto a
	}
	goto b
e:
	if base.F64_eq(n, o) != 0 {
		goto a
	}
	goto b
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if F <= 57 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != H {
		goto b
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto o
	}
	l = r - s
f:
	if l == 0 {
		goto a
	}
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto c
	}
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Q
	o = base.F64_convert_i32_s(B)
	goto e
r:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != A {
		goto b
	}
	goto a
p:
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(D)
	o = T
	goto e
q:
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(d)))
	n = R
	o = S
	goto e
l:
	G = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if G < 58 {
		goto k
	}
	goto m
o:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto n
	}
	l = h
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3450(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, z, A, B, C, D, E, e, f, F, G, g int32
	var H, p, h, i, j, q, r, s, k, t, l, I, J, K, L, u int32
	var N, O, P, v int32
	var Q, R, S, T, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch x - 4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	K = Fn3441(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	v = K
j:
	m.StepsLeft = b
	return v
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn3344(m, l0, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	m.StepsLeft = b
	return O
b:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_eq(n, o) != 0 {
		goto a
	}
	goto b
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if F <= 57 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != H {
		goto b
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto n
	}
	l = r - s
f:
	if l == 0 {
		goto a
	}
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 4 {
	case 0:
		goto q
	case 1:
	default:
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Q
	o = base.F64_convert_i32_s(B)
	goto e
q:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != A {
		goto b
	}
	goto a
o:
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(D)
	o = T
	goto e
p:
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(d)))
	n = R
	o = S
	goto e
r:
	m.StepsLeft = b - 1
	I = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if I != 0 {
		goto a
	}
	goto b
k:
	G = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if G < 58 {
		goto r
	}
	goto l
n:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto m
	}
	l = h
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3454(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, d, w, x, y, z, A, B, C, D, e, f, E, F int32
	var g, G, p, h, i, j, q, r, s, k, t, l, H, I, J, K int32
	var L, N int32
	var O, P, Q, R, n, o float64
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch w - 4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	J = Fn3441(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	m.StepsLeft = b
	return J
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
d:
	if base.F64_eq(n, o) != 0 {
		goto a
	}
	goto b
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto a
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if E <= 57 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != G {
		goto b
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto m
	}
	l = r - s
f:
	if l == 0 {
		goto a
	}
	goto b
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch B - 4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto c
	}
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch x - 4 {
	case 0:
		goto p
	case 1:
	default:
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	n = O
	o = base.F64_convert_i32_s(A)
	goto d
p:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if y != z {
		goto b
	}
	goto a
n:
	R = *(*float64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(C)
	o = R
	goto d
o:
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	n = P
	o = Q
	goto d
q:
	m.StepsLeft = b - 1
	H = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	if H != 0 {
		goto a
	}
	goto b
j:
	F = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if F < 58 {
		goto q
	}
	goto k
m:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto l
	}
	l = h
	goto f
e:
	m.StepsLeft = b
	return 0
}
func Fn3455(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, d, y, z, A, B, C, D, E, F, e, f, G, H int32
	var g, I, p, h, i, j, q, r, s, k, t, l, J, K, L, N int32
	var u, O, P, Q, v int32
	var R, S, T, U, n, o float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch y - 4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	J = Fn3441(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	v = J
j:
	m.StepsLeft = b
	return v
a:
	m.StepsLeft = b
	return l1 + 56
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3344(m, l0, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	m.StepsLeft = b
	return P
k:
	m.StepsLeft = b - 1
	L = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if L != 0 {
		goto a
	}
	goto b
e:
	if base.F64_eq(n, o) != 0 {
		goto a
	}
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G <= 57 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != I {
		goto b
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto o
	}
	l = r - s
f:
	if l == 0 {
		goto a
	}
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch D - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto c
	}
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch z - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	n = R
	o = base.F64_convert_i32_s(C)
	goto e
r:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if A != B {
		goto b
	}
	goto a
p:
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(E)
	o = U
	goto e
q:
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	n = S
	o = T
	goto e
l:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
		goto k
	}
	goto m
o:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto n
	}
	l = h
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3456(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, d, y, z, A, B, C, D, E, F, e, f, G, H int32
	var g, I, p, h, i, j, q, r, s, k, t, l, J, K, L, N int32
	var u, O, P, Q, v int32
	var R, S, T, U, n, o float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch y - 4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	L = Fn3441(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	v = L
j:
	m.StepsLeft = b
	return v
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3344(m, l0, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	m.StepsLeft = b
	return P
b:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_eq(n, o) != 0 {
		goto a
	}
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G <= 57 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != I {
		goto b
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto n
	}
	l = r - s
f:
	if l == 0 {
		goto a
	}
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch D - 4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch z - 4 {
	case 0:
		goto q
	case 1:
	default:
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	n = R
	o = base.F64_convert_i32_s(C)
	goto e
q:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if A != B {
		goto b
	}
	goto a
o:
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(E)
	o = U
	goto e
p:
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	n = S
	o = T
	goto e
r:
	m.StepsLeft = b - 1
	J = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if J != 0 {
		goto a
	}
	goto b
k:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
		goto r
	}
	goto l
n:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto m
	}
	l = h
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3466(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, z, A, B, C, D, E, e, f, F, G, g int32
	var H, p, h, i, j, q, r, s, k, t, l, I, J, K, L, u int32
	var N, O, P, v int32
	var Q, R, S, T, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch x - 4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	I = Fn3458(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	v = I
j:
	m.StepsLeft = b
	return v
a:
	m.StepsLeft = b
	return l1 + 56
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn3344(m, l0, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	m.StepsLeft = b
	return O
k:
	m.StepsLeft = b - 1
	K = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if K == 0 {
		goto a
	}
	goto b
e:
	if base.F64_ne(n, o) != 0 {
		goto a
	}
	goto b
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto b
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if F <= 57 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != H {
		goto a
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto o
	}
	l = r - s
f:
	if l != 0 {
		goto a
	}
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto c
	}
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Q
	o = base.F64_convert_i32_s(B)
	goto e
r:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == A {
		goto b
	}
	goto a
p:
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(D)
	o = T
	goto e
q:
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(d)))
	n = R
	o = S
	goto e
l:
	G = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if G < 58 {
		goto k
	}
	goto m
o:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto n
	}
	l = h
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3467(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, z, A, B, C, D, E, e, f, F, G, g int32
	var H, p, h, i, j, q, r, s, k, t, l, I, J, K, L, u int32
	var N, O, P, v int32
	var Q, R, S, T, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch x - 4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	K = Fn3458(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	v = K
j:
	m.StepsLeft = b
	return v
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn3344(m, l0, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	m.StepsLeft = b
	return O
b:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_ne(n, o) != 0 {
		goto a
	}
	goto b
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto b
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if F <= 57 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != H {
		goto a
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto n
	}
	l = r - s
f:
	if l != 0 {
		goto a
	}
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 4 {
	case 0:
		goto q
	case 1:
	default:
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Q
	o = base.F64_convert_i32_s(B)
	goto e
q:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == A {
		goto b
	}
	goto a
o:
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(D)
	o = T
	goto e
p:
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(d)))
	n = R
	o = S
	goto e
r:
	m.StepsLeft = b - 1
	I = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if I == 0 {
		goto a
	}
	goto b
k:
	G = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if G < 58 {
		goto r
	}
	goto l
n:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto m
	}
	l = h
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3471(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, d, w, x, y, z, A, B, C, D, e, f, E, F int32
	var g, G, p, h, i, j, q, r, s, k, t, l, H, I, J, K int32
	var L, N int32
	var O, P, Q, R, n, o float64
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch w - 4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	J = Fn3458(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	m.StepsLeft = b
	return J
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
d:
	if base.F64_ne(n, o) != 0 {
		goto a
	}
	goto b
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto b
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if E <= 57 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != G {
		goto a
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto m
	}
	l = r - s
f:
	if l != 0 {
		goto a
	}
	goto b
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch B - 4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto c
	}
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch x - 4 {
	case 0:
		goto p
	case 1:
	default:
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	n = O
	o = base.F64_convert_i32_s(A)
	goto d
p:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == z {
		goto b
	}
	goto a
n:
	R = *(*float64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(C)
	o = R
	goto d
o:
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	n = P
	o = Q
	goto d
q:
	m.StepsLeft = b - 1
	H = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	if H == 0 {
		goto a
	}
	goto b
j:
	F = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if F < 58 {
		goto q
	}
	goto k
m:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto l
	}
	l = h
	goto f
e:
	m.StepsLeft = b
	return 0
}
func Fn3472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, d, y, z, A, B, C, D, E, F, e, f, G, H int32
	var g, I, p, h, i, j, q, r, s, k, t, l, J, K, L, N int32
	var u, O, P, Q, v int32
	var R, S, T, U, n, o float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch y - 4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	J = Fn3458(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	v = J
j:
	m.StepsLeft = b
	return v
a:
	m.StepsLeft = b
	return l1 + 56
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3344(m, l0, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	m.StepsLeft = b
	return P
k:
	m.StepsLeft = b - 1
	L = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if L == 0 {
		goto a
	}
	goto b
e:
	if base.F64_ne(n, o) != 0 {
		goto a
	}
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto b
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G <= 57 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != I {
		goto a
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto o
	}
	l = r - s
f:
	if l != 0 {
		goto a
	}
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch D - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto c
	}
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch z - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	n = R
	o = base.F64_convert_i32_s(C)
	goto e
r:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == B {
		goto b
	}
	goto a
p:
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(E)
	o = U
	goto e
q:
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	n = S
	o = T
	goto e
l:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
		goto k
	}
	goto m
o:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto n
	}
	l = h
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3473(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, d, y, z, A, B, C, D, E, F, e, f, G, H int32
	var g, I, p, h, i, j, q, r, s, k, t, l, J, K, L, N int32
	var u, O, P, Q, v int32
	var R, S, T, U, n, o float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch y - 4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	L = Fn3458(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	v = L
j:
	m.StepsLeft = b
	return v
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3344(m, l0, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	m.StepsLeft = b
	return P
b:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_ne(n, o) != 0 {
		goto a
	}
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto b
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G <= 57 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != I {
		goto a
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto n
	}
	l = r - s
f:
	if l != 0 {
		goto a
	}
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch D - 4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch z - 4 {
	case 0:
		goto q
	case 1:
	default:
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	n = R
	o = base.F64_convert_i32_s(C)
	goto e
q:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == B {
		goto b
	}
	goto a
o:
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(E)
	o = U
	goto e
p:
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	n = S
	o = T
	goto e
r:
	m.StepsLeft = b - 1
	J = Fn4785(m, e, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if J == 0 {
		goto a
	}
	goto b
k:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
		goto r
	}
	goto l
n:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto m
	}
	l = h
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn4754(m, c, d)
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
	Fn4697(m, y)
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
	Fn4697(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[17]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn3344(m, l0, p)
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
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 46101488
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 46101488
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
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
func Fn3486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn4754(m, c, d)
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
	Fn4697(m, y)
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
	Fn4697(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[17]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn3344(m, l0, p)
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
	Fn3315(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 46101488
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 46101488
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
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
func Fn3555(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3321(m, j, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	f = 46101488
	n = A
g:
	if n&255 == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	g = Fn4720(m, f)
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
	Fn4982(m, c)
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
func Fn3572(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, l, x, e, n, o, y, f, p, g, q, z, A, c, B, C int32
	var D, E, d, F, h, G, H, i, r, I, J, j, K, s, L, t int32
	var N, O, P, k, Q, u, R, v, S, T, U int32
	_ = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = w + l0
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + x
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n == 12 {
		goto f
	}
	f = e
	p = n
g:
	if p != 10 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	q = g + 8
	z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if z == 0 {
		c = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn3571(m, g, l, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = q
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if F == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + H
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if r&65280 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if K == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	t = L - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4697(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Q == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	v = R - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4697(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return U + 28
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[37])))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, c, c, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = c
	goto h
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	f = o
	p = y
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, d, f, T, U, e, r, s, V, l, D, k, W, t, u, E int32
	var F, g, n, X, Y, G, h, Z, aa, ab, ac, ad, c, H, ae, af int32
	var v, w, ag, I, x, J, o, p, ah, K, ai, aj, L, y, N, z int32
	var A, ak, al, i, am, an, ao, O, ap, P, aq, Q, R, q, ar, as int32
	var B, at, C, au, av, j int32
	_ = ae
	S = m.G0
	d = S - 16
	m.G0 = d
	f = l1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch T - 4 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	case 6:
		goto o
	}
	m.StepsLeft = b - 1
	aa = Fn3317(m, l0, f, d, l2)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	switch aa - 4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	j = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if am&4 != 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = P + (aq|i)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == -1 {
		goto t
	}
	q = R + P
	ar = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i == ar {
		goto u
	}
g:
	Q = q + 12
	goto s
c:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H == 0 {
		goto v
	}
	v = H
w:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(w+(ag|v)<<2)))
	if I == -1 {
		goto h
	}
	x = I + w
	J = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if J == c {
		z = x
		goto i
	}
	o = x
	p = J
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if base.B2i32(p == 0)|base.B2i32(ah != v) != 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K != ai {
		goto j
	}
	m.StepsLeft = b - 1
	aj = Fn23700(m, p+16, c+16, K)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		z = o
		goto i
	}
j:
	L = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if L == -1 {
		goto h
	}
	y = L + w
	N = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if N != c {
		o = y
		p = N
		goto x
	}
	z = y
i:
	A = z
y:
	if A != 0 {
		j = A
		goto b
	}
	m.StepsLeft = b - 1
	ak = Fn3306(m, l0, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	j = ak
	goto b
o:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	f = Z + 8
	goto l
n:
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	r = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < r {
		c = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r <= 47 {
		goto z
	}
A:
	l = e + 16
	D = d + 12
	k = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	t = base.B2i32(W == 45)
	u = int32(*(*int8)(unsafe.Add(a, uint32(l+t))))
	if base.B2i32(u == 48)&base.B2i32(2 <= uint32(s)) != 0 {
		h = k
		goto a
	}
	E = s - t
	F = 10
	if base.B2i32(F < E)|base.B2i32(E == F)&base.B2i32(51 <= u) != 0 {
		h = k
		goto a
	}
	g = u - 48
	n = t + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	if s == n {
		goto C
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	G = (Y - 48) & 255
	if 9 < uint32(G) {
		h = k
		goto a
	}
	g = g*10 + G
	n = n + 1
	goto B
m:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	goto e
z:
	if r != 45 {
		c = e
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((V-58)&255) < 246 {
		c = e
		goto c
	}
	goto A
D:
	if h != 0 {
		goto e
	}
	c = e
	goto c
a:
	goto D
C:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if X == 45 {
		goto E
	}
	if g < 0 {
		h = k
		goto a
	}
F:
	h = 1
	goto a
E:
	if g-1 < 0 {
		h = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0 - g
	goto F
p:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	goto e
q:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	c = ac
	goto c
d:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	ae = Fn4536(m, c)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = af
	goto w
h:
	A = 0
	goto y
f:
	m.StepsLeft = b - 1
	au = Fn3304(m, l0, C)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	j = au
	goto b
r:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(an) <= uint32(i) {
		C = i
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = ao + i<<4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if ap == 0 {
		C = i
		goto f
	}
	j = O
	goto b
G:
	if B != 0 {
		j = B
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = at
	goto f
k:
	goto G
t:
	B = 0
	goto k
u:
	as = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if as == 0 {
		B = q
		goto k
	}
	goto g
	goto g
}
func Fn3653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	u = Fn4404(m, l1, l2)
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
	Fn4773(m, d)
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
	Fn4403(m, f, 0, l2, l3)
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
	Fn4405(m, l1, d, 0, l2, l3)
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
	Fn4771(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = d
	goto a
}
func Fn3657(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[17]))
	if E != 0 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if G != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	H = Fn3344(m, l0, l)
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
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
	v = Fn4738(m, c)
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
	Fn4714(m, 18)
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
func Fn3660(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[17]))
	if E != 0 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if G != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	H = Fn3344(m, l0, l)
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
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
	v = Fn4738(m, c)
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
	Fn4714(m, 18)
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
func Fn3734(m *base.Module, l0 int32, l1 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, _consts[38]))
	z = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(au-z) < uint32(y) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = z + y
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
	C = *(*int32)(unsafe.Add(a, _consts[40]))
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
	ae = Fn23700(m, i+16, e+16, H)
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
	K = *(*int32)(unsafe.Add(a, _consts[40]))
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
	ai = Fn23700(m, k+16, f+16, P)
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
	aj = Fn3704(m, l0, l1)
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
	Fn3333(m, g)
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
	am = *(*int32)(unsafe.Add(a, _consts[41]))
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
	av = Fn3276(m, y)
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
func Fn4044(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, d, t, c, j, k, f, l, u, n, v, w, x, y, o int32
	var z, e, A, B, g, C, p, D, E, h, F, q, G, r, H, I int32
	var J int32
	var K int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = i + s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + t
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = j - 1
	f = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(l) <= uint32(k) {
		goto e
	}
	n = k
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+n*20)+11)))
	if w&2 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3310(m, f, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if y != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	e = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	K = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if F == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	r = G - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4697(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J + 28
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if p&65280 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
	goto c
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if u&64 == 0 {
		goto b
	}
	n = l
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
	goto h
}
func Fn4045(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3321(m, i, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 46101488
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
	Fn3310(m, f, l)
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
	e = Fn5006(m)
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
func Fn4085(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4720(m, e)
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
	Fn3321(m, l, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		v = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
		e = 46101488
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
	Fn4080(m, f, h, c, l1, l0)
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
	Fn4982(m, d)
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
	Fn3653(m, i, r, l1, l0)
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
func Fn4102(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, F, n, G, H, I, o, p, J, K, h, L, N, O, c, P int32
	var e, Q, q, r, i, j, s, t, R, S, u, f, v, g, w, d int32
	var T, k, U, x, V, y, W, X, Y, Z, z, aa, A, B, ab, C int32
	var ac, D, E, ad, ae int32
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if G != 8 {
		d = l
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(H+I)))
	if o == 0 {
		goto f
	}
	c = o
g:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if c == e {
		goto h
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Q&1 != 0 {
		goto i
	}
	u = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(f == c)
	if f == c {
		g = v
		goto b
	}
	if f != 0 {
		u = f
		goto j
	}
	g = v
b:
	w = g
k:
	d = w
a:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if U == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4697(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
d:
	Y = *(*int32)(unsafe.Add(a, _consts[17]))
	if Y != 0 {
		goto l
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z != 18 {
		goto m
	}
	if d != 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if ab != 1 {
		D = B
		goto e
	}
	E = B
o:
	m.StepsLeft = b - 1
	ad = Fn3344(m, l0, E)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	m.StepsLeft = b
	return ad
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	h = Fn3260(m, J, K, 128)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if h == 0 {
		d = l
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(N+O))) = h
	c = h
	goto g
c:
	m.StepsLeft = b
	return 0
h:
	d = 1
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if q == 0 {
		goto p
	}
	r = q + 1
	i = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = r - 1
	s = 0
	t = base.B2i32(j != s)
	if j == s {
		g = t
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+288))
	S = *(*int32)(unsafe.Add(a, uint32(R+i)))
	if S != c {
		r = j
		i = i + 4
		goto q
	}
	g = t
	goto b
p:
	w = 0
	goto k
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Z
e:
	m.StepsLeft = b
	return D
r:
	if d == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if ac == 1 {
		E = C
		goto o
	}
	D = C
	goto e
m:
	if z == 34 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto t
	}
	A = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = A
	m.StepsLeft = b
	return l1 + 28
t:
	A = 3
	goto u
n:
	m.StepsLeft = b
	return l1 + 56
s:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4157(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, p, q, r, s, t, u, v, g, w, x, d, e, y int32
	var h, z, A, f, B, i, C, j, D, E, F, k, G, H, I, l int32
	var J int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if n&2 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4698(m, c+56)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, c+72)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if t&16 != 0 {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + v
	J = *(*int64)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = J
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + x
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	if h&65280 != 0 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if B == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4697(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if F != 4 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+72))
	G = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if k <= G {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = k
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b - 1
	o = Fn4152(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return o
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn4515(m, 8, 8728476, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	goto j
}
func Fn4245(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, g, t, d, u, v, w, x, y, c, z, e, A, h, B, i int32
	var C, D, E, f, F, j, G, k, H, I, J, K, l, L, n, o int32
	var N, p, O, q, r, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if u == 7 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4241(m, d, g, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if A == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	i = B - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4697(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if F == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	k = G - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4697(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	J = *(*int32)(unsafe.Add(a, _consts[17]))
	if J != 0 {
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if N != 1 {
		q = o
		goto d
	}
	r = o
j:
	m.StepsLeft = b - 1
	P = Fn3344(m, l0, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return P
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	w = Fn4240(m, v, g, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		c = w
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K
d:
	m.StepsLeft = b
	return q
k:
	if c == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if O == 1 {
		r = p
		goto j
	}
	q = p
	goto d
h:
	if l == 34 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	n = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = n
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
func Fn4399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, d, n, o, c, p, e, q, g, h, r, s, t, u, i int32
	var f, j, v, b int32
	if l0&65536 != 0 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
		l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[42])))
		d = l
	} else {
		d = 0
	}
	if l0&131072 != 0 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
		o = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[42])))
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
			q = *(*int32)(unsafe.Add(a, _consts[43]))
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
					t = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[42])))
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
								v = *(*int32)(unsafe.Add(a, _consts[43]))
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
func Fn4497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, d, t, u, i, v, k, l, n, j, b, e, w, x, y, h int32
	var z, A, f, B, o, p, q, r, C, D, g int32
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	t = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = c - 1
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, d+8, l1, l2)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		goto d
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if base.B2i32(l0 == k)|base.B2i32(uint32(l) <= uint32(l0)) == k {
		goto e
	}
	n = l
f:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(n+i)+16)) = uint8(j)
	b = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b == j {
		g = j
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(w) <= uint32(e) {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y != 1 {
		goto c
	}
	m.StepsLeft = c - 1
	h = Fn5035(m, b, 1, e, 24)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A & -513
	g = h
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return g
b:
	m.StepsLeft = c
	return 0
d:
	v = *(*int32)(unsafe.Add(a, _consts[45]))
	g = v
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	n = l0
	goto f
g:
	g = b
	goto a
c:
	m.StepsLeft = c - 1
	f = Fn5030(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e) < uint32(o) {
		goto h
	}
	p = o
i:
	q = p + 1
	if q != 0 {
		goto j
	}
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if C&64 != 0 {
		g = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D - 1
	g = f
	goto a
h:
	p = e
	goto i
j:
	r = 16
	base.MemoryCopy(m, f+r, b+r, q)
	goto k
}
func Fn4778(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	c := m.M
	var a, d, e int32
	a = l0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if uint32(a) < uint32(l0+l1) {
			d = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
			e = int32(*(*uint8)(unsafe.Add(c, uint32(d)+uint32(_consts[16]))))
			*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(e)
			a = a + 1
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn4804(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var g, e, f, h, b, i, j, k, l, a int32
	_ = k
	g = m.G0
	e = g - 16
	m.G0 = e
	switch l1 - 321 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		a = 32
		goto a
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	default:
	}
e:
	if 4 <= uint32(l0) {
		goto b
	}
	h = *(*int32)(unsafe.Add(d, uint32(l0<<2)+uint32(_consts[46])))
	b = h
c:
	i = *(*int32)(unsafe.Add(d, _consts[47]))
	*(*int32)(unsafe.Add(d, uint32(e)+4)) = b
	j = *(*int32)(unsafe.Add(d, uint32(l1<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(d, uint32(e))) = j
	m.StepsLeft = c - 1
	k = Fn545(m, i, 0, 8518848, e)
	d = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto o
	}
	a = 0
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return a
b:
	b = 8622590
	goto c
h:
	f = 4
	if l0 != f {
		a = f
		goto a
	}
	goto b
d:
	b = 8446252
	goto c
k:
	switch l0 {
	case 0, 3:
		a = 4096
		goto a
	case 1:
		b = 8735458
		goto c
	case 2:
		goto d
	default:
		goto b
	}
l:
	switch l0 {
	case 0, 3:
		a = 2048
		goto a
	case 1:
		b = 8735458
		goto c
	case 2:
		goto d
	default:
		goto b
	}
m:
	switch l0 {
	case 0, 3:
		a = 1024
		goto a
	case 1:
		b = 8735458
		goto c
	case 2:
		goto d
	default:
		goto b
	}
f:
	if 2 <= uint32(l0) {
		goto e
	}
	a = 16
	goto a
g:
	if 2 <= uint32(l0) {
		goto e
	}
	a = 64
	goto a
n:
	switch l0 {
	case 0, 3:
		a = 128
		goto a
	case 1:
		b = 8735458
		goto c
	case 2:
		goto d
	default:
		goto b
	}
i:
	if l0 == 4 {
		goto b
	}
	a = 2
	goto a
j:
	if l0 == 4 {
		goto b
	}
	a = 1
	goto a
o:
	m.StepsLeft = c
	return 0
}
func Fn4949(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, p, f, g, q, r, s, t, c, u, v, w, x, y int32
	var z, h, A, B, C, i, D, E, F, e, G, j, H, I, J, k int32
	var l int32
	n = m.G0
	d = n - 48
	m.G0 = d
	m.StepsLeft = b - 1
	Fn4837(m, l1+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4837(m, l1+12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if q != 64 {
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if r != 64 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if s != 6 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	c = Fn4846(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn4847(m, l0+8, c, t)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	i = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4944(m, d+24, g, 512)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4866(m, d, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn4828(m, l0, 181, 0, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	switch l2 {
	case 0, 3:
		goto f
	default:
	}
g:
	m.StepsLeft = b - 1
	Fn4953(m, e, d+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	if I != 1 {
		goto h
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[49]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = l + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	h = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4982(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
f:
	j = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	goto g
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if J != 1 {
		goto c
	}
	goto d
	goto d
}
func Fn4961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, _consts[50]))
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, _consts[51]))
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
	P = Fn4906(m, c+48)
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
	y = *(*int32)(unsafe.Add(a, _consts[49]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+64))
	o = 0
	m.StepsLeft = b - 1
	d = Fn4883(m, l0, (e-52)&255, o, o)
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
	B = Fn4830(m, c|8)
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
	Fn4866(m, f, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	L = Fn4830(m, c+32)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = L
	goto m
}
func Fn4982(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, q, r, g, s, f, t, h, d, u, i, j, k, e, l int32
	var v, n, w, o, x, y, z, A, B int32
	c = *(*int32)(unsafe.Add(b, _consts[52]))
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	if p != 0 {
		goto b
	}
	g = l0 & 2097151
	if g == 0 {
		goto c
	}
	f = l0 & -2097152
	t = *(*int32)(unsafe.Add(b, uint32(f)))
	if t != c {
		goto d
	}
	h = int32(uint32(g) >> 12)
	d = *(*int32)(unsafe.Add(b, uint32(f|h<<2)+432))
	if d < 0 {
		goto e
	}
	if uint32(d) <= 1073741823 {
		goto f
	}
	if l0&4095 != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = d & 1023
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = w - o<<12
	m.StepsLeft = a - 1
	Fn4996(m, c, f, h, o)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	m.StepsLeft = a
	return
b:
	q = *(*int32)(unsafe.Add(b, uint32(c)+212))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, l0)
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
g:
	m.StepsLeft = a - 1
	Fn4979(m, 8753069)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = a - 1
	Fn4979(m, 8753069)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = a - 1
	Fn4979(m, 8974448)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = a - 1
	Fn4979(m, 8753069)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l0 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4995(m, c, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	u = *(*int32)(unsafe.Add(b, uint32(c)+8))
	i = d << 2 & 124
	j = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = u - j
	k = i + c
	e = *(*int32)(unsafe.Add(b, uint32(k)+20))
	if l0 == e {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	l = l0 + j - 4
	v = *(*int32)(unsafe.Add(b, uint32(c)+16))
	n = 16711935
	*(*int32)(unsafe.Add(b, uint32(l))) = v ^ (l ^ (base.I32_rotr(e, int32(24))&n | base.I32_rotr(e&n, int32(8))))
	*(*int32)(unsafe.Add(b, uint32(k+20))) = l0
	m.StepsLeft = a
	return
}
func Fn5052(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[52]))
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
	N = Fn4988(m, c, f)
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
	u = Fn5037(m, l0, l1)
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
	T = Fn4601(m, S, int32(uint32(u)>>3), d+16)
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
	Fn4989(m, c, f)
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
	J = *(*int32)(unsafe.Add(a, _consts[54]))
	if J != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b - 1
	Fn4987(m, d)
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
	Fn4609(m, P, k)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, c, p, g, q, r, s, t, i, h, k, u, e, v, w int32
	var l, x, y, n, z, A, B, C, j int32
	var d int64
	f = 0
	if base.B2i32(l3 == f)|(base.B2i32(l0 == f)|base.B2i32(l1 == f)) != 0 {
		j = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	c = m.T0[o].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	if l4 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	s = Fn5074(m, l3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	n = s
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	m.StepsLeft = b - 1
	z = Fn5128(m, l0, l1, l2, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		goto g
	}
	if l2 != 0 {
		j = l2
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = C
b:
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	g = 0
	m.StepsLeft = b - 1
	Fn5532(m, g, g, g, 14, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	i = Fn23713(m, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn23713(m, l3)
	a = m.M
	b = m.StepsLeft
	k = i + h
	u = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	e = m.T0[u].(func(*base.Module, int32) int32)(m, k+2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
k:
	l = e + h
	x = 124
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(x)
	if i != 0 {
		goto l
	}
m:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k+1))) = uint8(y)
	n = e
	goto f
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if r != 0 {
		goto h
	}
	goto e
i:
	m.StepsLeft = b - 1
	Fn5114(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
j:
	base.MemoryCopy(m, e, l3, h)
	goto k
l:
	base.MemoryCopy(m, l+1, l4, i)
	goto m
g:
	m.StepsLeft = b - 1
	Fn5114(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn5271(m *base.Module, l0 int32) {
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
	S = Fn6068(m, l0)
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
	K = Fn6068(m, l0)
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
func Fn5316(m *base.Module, l0 int32) int32 {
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
	y = Fn5292(m, l0, 0)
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
func Fn5355(m *base.Module, l0 int32, l1 int32) {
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
	K = Fn5308(m, f, 1, 9018264)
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
	N = Fn5339(m, f, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn5308(m, f, 1, 8913361)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	S = Fn5339(m, f, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	U = Fn5308(m, f, 2, 9007116)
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
		d = 8559839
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
	ah = Fn5339(m, f, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
q:
	m.StepsLeft = b - 1
	ak = Fn5308(m, f, 1, 9009239)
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
	C = Fn5308(m, f, 1, 9059145)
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
	H = Fn5308(m, F, G*r, l0+24)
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
	Fn5356(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto q
a:
	m.StepsLeft = b - 1
	af = Fn5080(m, e+1, d)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(af == 0)
	goto c
e:
	d = l
	e = c
	goto a
p:
	l = 8756174
	goto e
o:
	l = 8399248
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
		d = 8654559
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
	l = 8698251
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
		d = 8772443
		e = c + 1
		goto a
	}
k:
	z = c + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch aa | 32 - 104 {
	case 0:
		d = 8773266
		e = z
		goto a
	default:
		h = g
		goto c
	case 7:
	}
	d = 8462210
	e = z
	goto a
x:
	A = c + 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch ac | 32 - 99 {
	case 0:
		d = 8680324
		e = A
		goto a
	default:
		h = g
		goto c
	case 3:
	}
	d = 8551470
	e = A
	goto a
w:
	d = 8559780
	e = i
	goto a
v:
	d = 8726162
	e = i
	goto a
u:
	d = 8655407
	e = i
	goto a
}
func Fn5374(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn5118(m)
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
	D = Fn5376(m, B, l0, C)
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
	i = Fn5137(m, G)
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
	J = Fn5113(m, i)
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
	Fn5377(m, j, 5000, L, 1)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	m.StepsLeft = b - 1
	N = Fn5378(m, l0, l1, 505, 2, s, j, e, e, 9030925, c)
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
	Fn5122(m, P)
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
	w = Fn5113(m, l)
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
	Fn5375(m, l0)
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
	Fn5375(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = p
	goto c
}
func Fn5484(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(b, _consts[55]))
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
	o = Fn5074(m, k)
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
	B = *(*int32)(unsafe.Add(b, _consts[56]))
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
	F = *(*int32)(unsafe.Add(b, _consts[56]))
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
	L = *(*int32)(unsafe.Add(b, _consts[56]))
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
	n = Fn5074(m, l)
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
	D = *(*int32)(unsafe.Add(b, _consts[56]))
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
	H = *(*int32)(unsafe.Add(b, _consts[56]))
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
	J = *(*int32)(unsafe.Add(b, _consts[56]))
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
func Fn5617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, k, y, l, z, A, n, B, g, o, C, D, f, E, F int32
	var G, p, h, q, r, s, H, i, t, u, I, j, v, w, J, K int32
	var L, N, x, d int32
	e = 0
	if l0 == e {
		d = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if y != 1 {
		d = e
		goto a
	}
	if l1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+120))
	v = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if 0 < v {
		goto d
	}
	if j != 0 {
		goto e
	}
	x = c
f:
	*(*int32)(unsafe.Add(a, uint32(x)+120)) = 0
	d = e
a:
	m.StepsLeft = b
	return d
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if l != 0 {
		goto g
	}
	g = c
	o = k
h:
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = 0
	m.StepsLeft = b - 1
	C = Fn5511(m, o, g+120)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C < 0 {
		goto i
	}
	p = 10764192
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if q == 0 {
		d = p
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+124))
	s = q + r<<2
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if H == 0 {
		d = p
		goto a
	}
	i = s + 4
	t = r
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = t + 1
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I != 0 {
		i = i + 4
		t = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = u
	m.StepsLeft = b
	return 10764192
g:
	z = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		B = *(*int32)(unsafe.Add(a, uint32(n)+4))
		g = n
		o = B
		goto h
	}
b:
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		d = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+132))
	F = *(*int32)(unsafe.Add(a, uint32(f)+128))
	m.StepsLeft = b - 1
	Fn5532(m, E, 0, F, 12, f+136)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
d:
	w = v - 1
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = w
	J = *(*int32)(unsafe.Add(a, uint32(j+w<<2)))
	m.StepsLeft = b
	return J
e:
	K = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = N
	goto f
}
func Fn5729(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, _consts[55]))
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
	Fn5532(m, v, u, w, 19, 0)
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
func Fn5740(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, p, g, q, r, s, h, t, i, j, u, k, v, w, x int32
	var y, c, z, A, l, B, n, C, o, D, E, F int32
	var d int64
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if f == e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if r < f {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	h = Fn5561(m, s, 4, l0+80, 16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = h
b:
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	c = m.T0[y].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c != 0 {
		d = 0
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
		*(*int64)(unsafe.Add(a, uint32(c))) = d
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
		A = 65535
		*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(A)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
		l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l + 1
		B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		*(*int32)(unsafe.Add(a, uint32(B+l<<2))) = c
		m.StepsLeft = b
		return c
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto f
	}
	o = e
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5532(m, n, o, E, 18, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 68719476736
	p = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	g = m.T0[p].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	if g != 0 {
		goto b
	}
	goto e
a:
	m.StepsLeft = b
	return 0
d:
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == i {
		goto h
	}
	k = i
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5532(m, j, k, w, 18, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = u
	goto i
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = C
	goto g
}
func Fn5814(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, r, s, t, c, k, u, v, l, i, w, x, y, z, A, B int32
	var C, D, d, e, E, n, F, g, G, H, o, j, I, p, q, J int32
	var K, L, N, O, P, Q, h int32
	_ = P
	f = 0
	if l0 == f {
		h = f
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if r == 0 {
		h = f
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if s != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if t == 0 {
		h = f
		goto b
	}
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(b, uint32(k)+212))
	if 1 < u {
		d = c
		goto c
	}
	if c == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if v != 0 {
		goto d
	}
	l = c
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(l)+20))
	if i == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if w == 0 {
		l = i
		goto h
	}
	d = c
c:
	if d != 0 {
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
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	o = *(*int32)(unsafe.Add(b, uint32(H)+12))
	if o != 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(b, uint32(e)+28))
	if q != 0 {
		goto m
	}
f:
	L = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.StepsLeft = a - 1
	N = Fn5173(m, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn5315(m, e)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = N
	goto b
n:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	d = D
	goto c
e:
	x = *(*int32)(unsafe.Add(b, uint32(k)+56))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if x < y {
		d = c
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	if z == 3 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	A = Fn5803(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	if C != 3 {
		goto g
	}
	goto n
a:
	m.StepsLeft = a
	return 0
j:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if n != 0 {
		goto o
	}
	g = 0
	m.StepsLeft = a - 1
	Fn5532(m, g, g, g, 1, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	m.StepsLeft = a
	return 0
o:
	m.StepsLeft = a - 1
	Fn6061(m, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto p
k:
	j = o
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5815(m, l0, e, j)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(j)+24))
	if p != 0 {
		j = p
		goto q
	}
	goto l
m:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn6062(m, J, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6057(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var i, g, l, b, c, j, h, w, n, o, x, p, y, q, r, k int32
	var s, t, z, d, u, v, e int32
	i = 0
	if l0 == i {
		goto c
	}
	g = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(f, uint32(g))))
	switch l {
	case 0:
		e = i
		goto a
	default:
	case 9, 10, 13, 32:
		goto e
	}
	b = g
	c = l
	j = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.I32_extend8_s(c) < 0 {
		goto g
	}
	q = c - 9
	r = 0
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == r) == r {
		goto h
	}
	d = b + 1
b:
	u = j + 1
	v = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	if v != 0 {
		b = d
		c = v
		j = u
		goto f
	}
	e = u
a:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return -1
e:
	g = g + 1
	goto d
i:
	m.StepsLeft = a
	return j
g:
	h = -1
	w = int32(*(*int8)(unsafe.Add(f, uint32(b)+1)))
	if -65 < w {
		e = h
		goto a
	}
	n = b + 2
	o = 224
	if c&o != o {
		goto j
	}
	x = int32(*(*int8)(unsafe.Add(f, uint32(n))))
	if -65 < x {
		e = h
		goto a
	}
	p = 240
	if c&p == p {
		goto k
	}
	d = b + 3
	goto b
j:
	d = n
	goto b
k:
	if c&248 != 240 {
		e = h
		goto a
	}
	y = int32(*(*int8)(unsafe.Add(f, uint32(b)+3)))
	if -65 < y {
		e = h
		goto a
	}
	d = b + 4
	goto b
h:
	k = b
	s = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch s {
	case 0:
		goto i
	default:
		d = k
		goto b
	case 9, 10, 13, 32:
	}
	t = k + 1
	z = int32(*(*uint8)(unsafe.Add(f, uint32(t))))
	k = t
	s = z
	goto l
}
func Fn6458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, ei, A, f, a4, ej, ek, el, j, t, em, B, en, eo, p, g int32
	var a5, a6, a7, C, D, a8, a9, E, F, G, ba, bb, H, I, bc, bd int32
	var J, be, h, b, bf, bg, bh, K, L, bi, bj, N, O, P, bk, bl int32
	var Q, R, S, T, bm, bn, U, V, W, X, Y, bo, bp, Z, aa, ab int32
	var ac, ad, ae, bq, br, af, ag, ah, ai, aj, ak, al, bs, bt, am, an int32
	var ao, ap, aq, ar, bu, bv, as, at, au, av, aw, bw, bx, ax, ay, az int32
	var aA, by, bz, aB, aC, aD, bA, bB, aE, aF, bC, bD, aG, bE, ep, eq int32
	var bF, bG, aH, bH, aI, aJ, bI, aK, aL, bJ, aM, aN, bK, bL, bM, er int32
	var es, q, n, k, aO, l, bN, u, bO, bP, bQ, bR, bS, aP, aQ, bT int32
	var bU, bV, bW, bX, bY, v, aR, et, eu, bZ, aS, aT, b0, w, b1, ev int32
	var aU, ew, b2, aV, ex, b3, b4, b5, b6, x, ey, b7, ez, eA, eB, eC int32
	var eD, eE, eF, s, b8, eG, b9, aW, eH, y, aX, z, aY, ca, aZ, cb int32
	var eI, eJ, a0, a1, cc, a2, eK, eL, a3, eM, eN, cd, ce, cf int32
	var cg, ch, eO, eP, ci, i, cj, o, ck, eQ, eR, cl, cm, cn, co, cp int64
	var eS, eT, cq, eU, eV, cr, cs, ct, cu, cv, eW, eX, cw, cx, cy, cz int64
	var cA, eY, eZ, cB, cC, cD, cE, cF, cG, cH, e0, e1, cI, c, cJ, e int64
	var cK, e2, e3, cL, cM, cN, cO, cP, e4, e5, cQ, e6, e7, cR, cS, cT int64
	var cU, cV, e8, e9, cW, fa, fb, cX, cY, cZ, c0, c1, c2, c3, fc, fd int64
	var c4, fe, ff, c5, fg, fh, c6, c7, c8, c9, da, db, dc, fi, fj, dd int64
	var fk, fl, de, fm, fn, df, dg, dh, di, dj, dk, dl, dm, dn, fo, fp int64
	var do, fq, fr, dp, fs, ft, dq, fu, fv, dr, ds, dt, du, dv, dw, dx int64
	var dy, dz, fw, fx, dA, fy, fz, dB, fA, fB, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, fC, fD, dL, fE, fF, dM, fG, fH, dN, dO, dP, dQ, dR int64
	var dS, dT, fI, fJ, dU, fK, fL, dV, dW, dX, dY, dZ, d0, d1, fM, fN int64
	var d2, fO, fP, d3, d4, d5, d6, d7, fQ, fR, d8, d9, ea, eb, ec, fS int64
	var fT, ed, ee, ef, eg, eh int64
	_, _ = et, eu
	r = 0
	ei = m.G0
	A = ei - 128
	m.G0 = A
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f <= r {
		goto i
	}
	m.StepsLeft = d - 1
	Fn6445(m, l2)
	a = m.M
	d = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if l1 == l0 {
		goto j
	}
	j = l0
k:
	m.StepsLeft = d - 1
	t = Fn6447(m, l2)
	a = m.M
	d = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if base.B2i32(j == 0)|base.B2i32(t == 0) != 0 {
		s = r
		goto b
	}
	B = f << 1
	m.StepsLeft = d - 1
	en = Fn6515(m, j, B)
	a = m.M
	d = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		s = r
		goto b
	}
	switch f - 4 {
	case 0:
		goto l
	default:
	case 4:
		goto m
	}
	if uint32(f) <= 15 {
		goto n
	}
	bF = 0
	bG = 16
	aH = int32(uint32(f) >> (uint(bG) % 32))
	if aH != 0 {
		goto o
	}
	bH = bF
p:
	if aH != 0 {
		goto q
	}
	aI = f
r:
	aJ = int32(uint32(aI) >> 8)
	if aJ != 0 {
		goto s
	}
	bI = 0
t:
	if aJ != 0 {
		goto u
	}
	aK = aI
v:
	aL = int32(uint32(aK) >> 4)
	if aL != 0 {
		goto w
	}
	bJ = 0
x:
	if aL != 0 {
		goto y
	}
	aM = aK
z:
	aN = int32(uint32(aM) >> 2)
	if aN != 0 {
		goto A
	}
	bK = 0
B:
	if aN != 0 {
		goto C
	}
	bL = aM
D:
	bM = base.B2i32(f != bF) | bH | bI | bJ | bK + base.B2i32(1 < uint32(bL)) - 1
	if int32(1)<<(uint(bM)%32) == f {
		goto E
	}
	m.StepsLeft = d - 1
	ez = Fn6515(m, t, B)
	a = m.M
	d = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez == 0 {
		s = r
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)))
	eD = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = d - 1
	Fn6459(m, eB, eC, f, eD)
	a = m.M
	d = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	if l0 != j {
		goto F
	}
G:
	s = 1
b:
	if l2 != 0 {
		goto H
	}
f:
	cf = s
I:
	m.G0 = A + 128
	m.StepsLeft = d
	return cf
i:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4
	cf = 1
	goto I
a:
	m.StepsLeft = d
	return 0
j:
	m.StepsLeft = d - 1
	ek = Fn6447(m, l2)
	a = m.M
	d = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	j = ek
	goto k
m:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	cH = cG * cG
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(cH)
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	cI = e0 * e1
	c = 32
	cJ = cI + int64(uint64(cH)>>(uint(c)%64))
	e = 4294967295
	cK = cJ&e + cI
	*(*uint32)(unsafe.Add(a, uint32(h)+4)) = uint32(cK)
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	cL = e2 * e3
	bf = base.I32_wrap_i64(int64(uint64(cK) >> (uint(c) % 64)))
	bg = bf + base.I32_wrap_i64(int64(uint64(cJ)>>(uint(c)%64)))
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	cN = base.I64_extend_i32_u(bg) + cM*cM
	cO = cL + cN&e
	cP = cO&e + cL
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(cP)
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	cQ = e4 * e5
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cR = e6 * e7
	bh = base.I32_wrap_i64(int64(uint64(cN) >> (uint(c) % 64)))
	K = bh + base.B2i32(uint32(bg) < uint32(bf))
	L = K + base.I32_wrap_i64(int64(uint64(cO)>>(uint(c)%64)))
	bi = L + base.I32_wrap_i64(int64(uint64(cP)>>(uint(c)%64)))
	cS = cR + base.I64_extend_i32_u(bi)
	cT = cS&e + cR
	cU = cQ + cT&e
	cV = cU&e + cQ
	*(*uint32)(unsafe.Add(a, uint32(h)+12)) = uint32(cV)
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	cW = e8 * e9
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cX = fa * fb
	bj = base.B2i32(uint32(K) < uint32(bh)) + base.B2i32(uint32(L) < uint32(K)) + base.B2i32(uint32(bi) < uint32(L))
	N = bj + base.I32_wrap_i64(int64(uint64(cS)>>(uint(c)%64)))
	O = N + base.I32_wrap_i64(int64(uint64(cT)>>(uint(c)%64)))
	P = O + base.I32_wrap_i64(int64(uint64(cU)>>(uint(c)%64)))
	bk = P + base.I32_wrap_i64(int64(uint64(cV)>>(uint(c)%64)))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	cZ = base.I64_extend_i32_u(bk) + cY*cY
	c0 = cX + cZ&e
	c1 = c0&e + cX
	c2 = cW + c1&e
	c3 = c2&e + cW
	*(*uint32)(unsafe.Add(a, uint32(h)+16)) = uint32(c3)
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	c4 = fc * fd
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	c5 = fe * ff
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	c6 = fg * fh
	bl = base.B2i32(uint32(N) < uint32(bj)) + base.B2i32(uint32(O) < uint32(N)) + base.B2i32(uint32(P) < uint32(O)) + base.B2i32(uint32(bk) < uint32(P))
	Q = bl + base.I32_wrap_i64(int64(uint64(cZ)>>(uint(c)%64)))
	R = Q + base.I32_wrap_i64(int64(uint64(c0)>>(uint(c)%64)))
	S = R + base.I32_wrap_i64(int64(uint64(c1)>>(uint(c)%64)))
	T = S + base.I32_wrap_i64(int64(uint64(c2)>>(uint(c)%64)))
	bm = T + base.I32_wrap_i64(int64(uint64(c3)>>(uint(c)%64)))
	c7 = c6 + base.I64_extend_i32_u(bm)
	c8 = c7&e + c6
	c9 = c5 + c8&e
	da = c9&e + c5
	db = c4 + da&e
	dc = db&e + c4
	*(*uint32)(unsafe.Add(a, uint32(h)+20)) = uint32(dc)
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dd = fi * fj
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	de = fk * fl
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	df = fm * fn
	bn = base.B2i32(uint32(Q) < uint32(bl)) + base.B2i32(uint32(R) < uint32(Q)) + base.B2i32(uint32(S) < uint32(R)) + base.B2i32(uint32(T) < uint32(S)) + base.B2i32(uint32(bm) < uint32(T))
	U = bn + base.I32_wrap_i64(int64(uint64(c7)>>(uint(c)%64)))
	V = U + base.I32_wrap_i64(int64(uint64(c8)>>(uint(c)%64)))
	W = V + base.I32_wrap_i64(int64(uint64(c9)>>(uint(c)%64)))
	X = W + base.I32_wrap_i64(int64(uint64(da)>>(uint(c)%64)))
	Y = X + base.I32_wrap_i64(int64(uint64(db)>>(uint(c)%64)))
	bo = Y + base.I32_wrap_i64(int64(uint64(dc)>>(uint(c)%64)))
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	dh = base.I64_extend_i32_u(bo) + dg*dg
	di = df + dh&e
	dj = di&e + df
	dk = de + dj&e
	dl = dk&e + de
	dm = dd + dl&e
	dn = dm&e + dd
	*(*uint32)(unsafe.Add(a, uint32(h)+24)) = uint32(dn)
	fo = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fp = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	do = fo * fp
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	dp = fq * fr
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dq = fs * ft
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	fv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dr = fu * fv
	bp = base.B2i32(uint32(U) < uint32(bn)) + base.B2i32(uint32(V) < uint32(U)) + base.B2i32(uint32(W) < uint32(V)) + base.B2i32(uint32(X) < uint32(W)) + base.B2i32(uint32(Y) < uint32(X)) + base.B2i32(uint32(bo) < uint32(Y))
	Z = bp + base.I32_wrap_i64(int64(uint64(dh)>>(uint(c)%64)))
	aa = Z + base.I32_wrap_i64(int64(uint64(di)>>(uint(c)%64)))
	ab = aa + base.I32_wrap_i64(int64(uint64(dj)>>(uint(c)%64)))
	ac = ab + base.I32_wrap_i64(int64(uint64(dk)>>(uint(c)%64)))
	ad = ac + base.I32_wrap_i64(int64(uint64(dl)>>(uint(c)%64)))
	ae = ad + base.I32_wrap_i64(int64(uint64(dm)>>(uint(c)%64)))
	bq = ae + base.I32_wrap_i64(int64(uint64(dn)>>(uint(c)%64)))
	ds = dr + base.I64_extend_i32_u(bq)
	dt = ds&e + dr
	du = dq + dt&e
	dv = du&e + dq
	dw = dp + dv&e
	dx = dw&e + dp
	dy = do + dx&e
	dz = dy&e + do
	*(*uint32)(unsafe.Add(a, uint32(h)+28)) = uint32(dz)
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dA = fw * fx
	fy = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dB = fy * fz
	fA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	dC = fA * fB
	br = base.B2i32(uint32(Z) < uint32(bp)) + base.B2i32(uint32(aa) < uint32(Z)) + base.B2i32(uint32(ab) < uint32(aa)) + base.B2i32(uint32(ac) < uint32(ab)) + base.B2i32(uint32(ad) < uint32(ac)) + base.B2i32(uint32(ae) < uint32(ad)) + base.B2i32(uint32(bq) < uint32(ae))
	af = br + base.I32_wrap_i64(int64(uint64(ds)>>(uint(c)%64)))
	ag = af + base.I32_wrap_i64(int64(uint64(dt)>>(uint(c)%64)))
	ah = ag + base.I32_wrap_i64(int64(uint64(du)>>(uint(c)%64)))
	ai = ah + base.I32_wrap_i64(int64(uint64(dv)>>(uint(c)%64)))
	aj = ai + base.I32_wrap_i64(int64(uint64(dw)>>(uint(c)%64)))
	ak = aj + base.I32_wrap_i64(int64(uint64(dx)>>(uint(c)%64)))
	al = ak + base.I32_wrap_i64(int64(uint64(dy)>>(uint(c)%64)))
	bs = al + base.I32_wrap_i64(int64(uint64(dz)>>(uint(c)%64)))
	dD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	dE = base.I64_extend_i32_u(bs) + dD*dD
	dF = dC + dE&e
	dG = dF&e + dC
	dH = dB + dG&e
	dI = dH&e + dB
	dJ = dA + dI&e
	dK = dJ&e + dA
	*(*uint32)(unsafe.Add(a, uint32(h)+32)) = uint32(dK)
	fC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	fD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	dL = fC * fD
	fE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dM = fE * fF
	fG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dN = fG * fH
	bt = base.B2i32(uint32(af) < uint32(br)) + base.B2i32(uint32(ag) < uint32(af)) + base.B2i32(uint32(ah) < uint32(ag)) + base.B2i32(uint32(ai) < uint32(ah)) + base.B2i32(uint32(aj) < uint32(ai)) + base.B2i32(uint32(ak) < uint32(aj)) + base.B2i32(uint32(al) < uint32(ak)) + base.B2i32(uint32(bs) < uint32(al))
	am = bt + base.I32_wrap_i64(int64(uint64(dE)>>(uint(c)%64)))
	an = am + base.I32_wrap_i64(int64(uint64(dF)>>(uint(c)%64)))
	ao = an + base.I32_wrap_i64(int64(uint64(dG)>>(uint(c)%64)))
	ap = ao + base.I32_wrap_i64(int64(uint64(dH)>>(uint(c)%64)))
	aq = ap + base.I32_wrap_i64(int64(uint64(dI)>>(uint(c)%64)))
	ar = aq + base.I32_wrap_i64(int64(uint64(dJ)>>(uint(c)%64)))
	bu = ar + base.I32_wrap_i64(int64(uint64(dK)>>(uint(c)%64)))
	dO = dN + base.I64_extend_i32_u(bu)
	dP = dO&e + dN
	dQ = dM + dP&e
	dR = dQ&e + dM
	dS = dL + dR&e
	dT = dS&e + dL
	*(*uint32)(unsafe.Add(a, uint32(h)+36)) = uint32(dT)
	fI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dU = fI * fJ
	fK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	fL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dV = fK * fL
	bv = base.B2i32(uint32(am) < uint32(bt)) + base.B2i32(uint32(an) < uint32(am)) + base.B2i32(uint32(ao) < uint32(an)) + base.B2i32(uint32(ap) < uint32(ao)) + base.B2i32(uint32(aq) < uint32(ap)) + base.B2i32(uint32(ar) < uint32(aq)) + base.B2i32(uint32(bu) < uint32(ar))
	as = bv + base.I32_wrap_i64(int64(uint64(dO)>>(uint(c)%64)))
	at = as + base.I32_wrap_i64(int64(uint64(dP)>>(uint(c)%64)))
	au = at + base.I32_wrap_i64(int64(uint64(dQ)>>(uint(c)%64)))
	av = au + base.I32_wrap_i64(int64(uint64(dR)>>(uint(c)%64)))
	aw = av + base.I32_wrap_i64(int64(uint64(dS)>>(uint(c)%64)))
	bw = aw + base.I32_wrap_i64(int64(uint64(dT)>>(uint(c)%64)))
	dW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	dX = base.I64_extend_i32_u(bw) + dW*dW
	dY = dV + dX&e
	dZ = dY&e + dV
	d0 = dU + dZ&e
	d1 = d0&e + dU
	*(*uint32)(unsafe.Add(a, uint32(h)+40)) = uint32(d1)
	fM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	fN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	d2 = fM * fN
	fO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	fP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	d3 = fO * fP
	bx = base.B2i32(uint32(as) < uint32(bv)) + base.B2i32(uint32(at) < uint32(as)) + base.B2i32(uint32(au) < uint32(at)) + base.B2i32(uint32(av) < uint32(au)) + base.B2i32(uint32(aw) < uint32(av)) + base.B2i32(uint32(bw) < uint32(aw))
	ax = bx + base.I32_wrap_i64(int64(uint64(dX)>>(uint(c)%64)))
	ay = ax + base.I32_wrap_i64(int64(uint64(dY)>>(uint(c)%64)))
	az = ay + base.I32_wrap_i64(int64(uint64(dZ)>>(uint(c)%64)))
	aA = az + base.I32_wrap_i64(int64(uint64(d0)>>(uint(c)%64)))
	by = aA + base.I32_wrap_i64(int64(uint64(d1)>>(uint(c)%64)))
	d4 = d3 + base.I64_extend_i32_u(by)
	d5 = d4&e + d3
	d6 = d2 + d5&e
	d7 = d6&e + d2
	*(*uint32)(unsafe.Add(a, uint32(h)+44)) = uint32(d7)
	fQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	fR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	d8 = fQ * fR
	bz = base.B2i32(uint32(ax) < uint32(bx)) + base.B2i32(uint32(ay) < uint32(ax)) + base.B2i32(uint32(az) < uint32(ay)) + base.B2i32(uint32(aA) < uint32(az)) + base.B2i32(uint32(by) < uint32(aA))
	aB = bz + base.I32_wrap_i64(int64(uint64(d4)>>(uint(c)%64)))
	aC = aB + base.I32_wrap_i64(int64(uint64(d5)>>(uint(c)%64)))
	aD = aC + base.I32_wrap_i64(int64(uint64(d6)>>(uint(c)%64)))
	bA = aD + base.I32_wrap_i64(int64(uint64(d7)>>(uint(c)%64)))
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	ea = base.I64_extend_i32_u(bA) + d9*d9
	eb = d8 + ea&e
	ec = eb&e + d8
	*(*uint32)(unsafe.Add(a, uint32(h)+48)) = uint32(ec)
	fS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	fT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	ed = fS * fT
	bB = base.B2i32(uint32(aB) < uint32(bz)) + base.B2i32(uint32(aC) < uint32(aB)) + base.B2i32(uint32(aD) < uint32(aC)) + base.B2i32(uint32(bA) < uint32(aD))
	aE = bB + base.I32_wrap_i64(int64(uint64(ea)>>(uint(c)%64)))
	aF = aE + base.I32_wrap_i64(int64(uint64(eb)>>(uint(c)%64)))
	bC = aF + base.I32_wrap_i64(int64(uint64(ec)>>(uint(c)%64)))
	ee = ed + base.I64_extend_i32_u(bC)
	ef = ee&e + ed
	*(*uint32)(unsafe.Add(a, uint32(h)+52)) = uint32(ef)
	bD = base.B2i32(uint32(aE) < uint32(bB)) + base.B2i32(uint32(aF) < uint32(aE)) + base.B2i32(uint32(bC) < uint32(aF))
	aG = bD + base.I32_wrap_i64(int64(uint64(ee)>>(uint(c)%64)))
	bE = aG + base.I32_wrap_i64(int64(uint64(ef)>>(uint(c)%64)))
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	eh = base.I64_extend_i32_u(bE) + eg*eg
	*(*uint32)(unsafe.Add(a, uint32(h)+56)) = uint32(eh)
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = base.I32_wrap_i64(int64(uint64(eh)>>(uint(c)%64))) + (base.B2i32(uint32(aG) < uint32(bD)) + base.B2i32(uint32(bE) < uint32(aG)))
	goto d
l:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	ch = cg * cg
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(ch)
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(g)+4)))
	ci = eO * eP
	i = 32
	cj = ci + int64(uint64(ch)>>(uint(i)%64))
	o = 4294967295
	ck = cj&o + ci
	*(*uint32)(unsafe.Add(a, uint32(p)+4)) = uint32(ck)
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	cl = eQ * eR
	a5 = base.I32_wrap_i64(int64(uint64(ck) >> (uint(i) % 64)))
	a6 = a5 + base.I32_wrap_i64(int64(uint64(cj)>>(uint(i)%64)))
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(g)+4)))
	cn = base.I64_extend_i32_u(a6) + cm*cm
	co = cl + cn&o
	cp = co&o + cl
	*(*uint32)(unsafe.Add(a, uint32(p)+8)) = uint32(cp)
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(g)+4)))
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	cq = eS * eT
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	cr = eU * eV
	a7 = base.I32_wrap_i64(int64(uint64(cn) >> (uint(i) % 64)))
	C = a7 + base.B2i32(uint32(a6) < uint32(a5))
	D = C + base.I32_wrap_i64(int64(uint64(co)>>(uint(i)%64)))
	a8 = D + base.I32_wrap_i64(int64(uint64(cp)>>(uint(i)%64)))
	cs = cr + base.I64_extend_i32_u(a8)
	ct = cs&o + cr
	cu = cq + ct&o
	cv = cu&o + cq
	*(*uint32)(unsafe.Add(a, uint32(p)+12)) = uint32(cv)
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(g)+4)))
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	cw = eW * eX
	a9 = base.B2i32(uint32(C) < uint32(a7)) + base.B2i32(uint32(D) < uint32(C)) + base.B2i32(uint32(a8) < uint32(D))
	E = a9 + base.I32_wrap_i64(int64(uint64(cs)>>(uint(i)%64)))
	F = E + base.I32_wrap_i64(int64(uint64(ct)>>(uint(i)%64)))
	G = F + base.I32_wrap_i64(int64(uint64(cu)>>(uint(i)%64)))
	ba = G + base.I32_wrap_i64(int64(uint64(cv)>>(uint(i)%64)))
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	cy = base.I64_extend_i32_u(ba) + cx*cx
	cz = cw + cy&o
	cA = cz&o + cw
	*(*uint32)(unsafe.Add(a, uint32(p)+16)) = uint32(cA)
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	cB = eY * eZ
	bb = base.B2i32(uint32(E) < uint32(a9)) + base.B2i32(uint32(F) < uint32(E)) + base.B2i32(uint32(G) < uint32(F)) + base.B2i32(uint32(ba) < uint32(G))
	H = bb + base.I32_wrap_i64(int64(uint64(cy)>>(uint(i)%64)))
	I = H + base.I32_wrap_i64(int64(uint64(cz)>>(uint(i)%64)))
	bc = I + base.I32_wrap_i64(int64(uint64(cA)>>(uint(i)%64)))
	cC = cB + base.I64_extend_i32_u(bc)
	cD = cC&o + cB
	*(*uint32)(unsafe.Add(a, uint32(p)+20)) = uint32(cD)
	bd = base.B2i32(uint32(H) < uint32(bb)) + base.B2i32(uint32(I) < uint32(H)) + base.B2i32(uint32(bc) < uint32(I))
	J = bd + base.I32_wrap_i64(int64(uint64(cC)>>(uint(i)%64)))
	be = J + base.I32_wrap_i64(int64(uint64(cD)>>(uint(i)%64)))
	cE = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	cF = base.I64_extend_i32_u(be) + cE*cE
	*(*uint32)(unsafe.Add(a, uint32(p)+24)) = uint32(cF)
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = base.I32_wrap_i64(int64(uint64(cF)>>(uint(i)%64))) + (base.B2i32(uint32(J) < uint32(bd)) + base.B2i32(uint32(be) < uint32(J)))
	goto d
n:
	ep = *(*int32)(unsafe.Add(a, uint32(j)))
	eq = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = d - 1
	Fn6459(m, ep, eq, f, A)
	a = m.M
	d = m.StepsLeft
	goto d
o:
	bH = bG
	goto p
q:
	aI = aH
	goto r
s:
	bI = 8
	goto t
u:
	aK = aJ
	goto v
w:
	bJ = 4
	goto x
y:
	aM = aL
	goto z
A:
	bK = 2
	goto B
C:
	bL = aN
	goto D
E:
	m.StepsLeft = d - 1
	er = Fn6515(m, t, int32(4)<<(uint(bM)%32))
	a = m.M
	d = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er == 0 {
		s = r
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	aO = 0
	l = base.I32_div_s(f, int32(2))
	switch f - 4 {
	case 0:
		goto J
	default:
	case 4:
		goto K
	}
	if f <= 15 {
		goto L
	}
	bN = l << 2
	u = n + bN
	if l == 0 {
		v = aO
		goto e
	}
	bO = bN - 4
	bP = *(*int32)(unsafe.Add(a, uint32(n+bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bO+u)))
	if bP != bQ {
		goto M
	}
	if l < 2 {
		v = aO
		goto e
	}
	bS = l<<2 - 8
	aP = n + bS
	aQ = bS + u
	bT = l - 1
N:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aP)))
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bU == bV {
		goto O
	}
	if uint32(bV) < uint32(bU) {
		goto P
	}
	bY = -1
Q:
	v = bY
e:
	aR = v
R:
	if 0 < aR {
		goto S
	}
	if 0 <= aR {
		goto T
	}
	m.StepsLeft = d - 1
	eu = Fn6453(m, k, u, n, l)
	a = m.M
	d = m.StepsLeft
U:
	bZ = k + f<<3
	m.StepsLeft = d - 1
	Fn6460(m, k+f<<2, k, l, bZ)
	a = m.M
	d = m.StepsLeft
	aT = bZ
V:
	m.StepsLeft = d - 1
	Fn6460(m, q, n, l, aT)
	a = m.M
	d = m.StepsLeft
	b0 = 2
	w = f << (uint(b0) % 32)
	b1 = q + w
	m.StepsLeft = d - 1
	Fn6460(m, b1, u, l, aT)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	ev = Fn6452(m, k, q, b1, f)
	a = m.M
	d = m.StepsLeft
	aU = w + k
	m.StepsLeft = d - 1
	ew = Fn6453(m, aU, k, aU, f)
	a = m.M
	d = m.StepsLeft
	b2 = l << (uint(b0) % 32)
	aV = q + b2
	m.StepsLeft = d - 1
	ex = Fn6452(m, aV, aV, aU, f)
	a = m.M
	d = m.StepsLeft
	b3 = ev - ew + ex
	if b3 == 0 {
		goto c
	}
	b4 = w + aV
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = b3 + b5
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6
	if uint32(b5) <= uint32(b6) {
		goto c
	}
	x = w + b2 + q + 4
W:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(x)))
	b7 = ey + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 == 0 {
		x = x + 4
		goto W
	}
c:
	goto d
K:
	m.StepsLeft = d - 1
	Fn6455(m, q, n)
	a = m.M
	d = m.StepsLeft
	goto c
J:
	m.StepsLeft = d - 1
	Fn6456(m, q, n)
	a = m.M
	d = m.StepsLeft
	goto c
L:
	m.StepsLeft = d - 1
	Fn6459(m, q, n, f, k)
	a = m.M
	d = m.StepsLeft
	goto c
T:
	aS = f << 2
	if aS != 0 {
		goto X
	}
Y:
	aT = k + f<<3
	goto V
M:
	if uint32(bQ) < uint32(bP) {
		goto Z
	}
	bR = -1
aa:
	aR = bR
	goto R
Z:
	bR = 1
	goto aa
O:
	bW = 4
	bX = bT - 1
	if 0 < bX {
		aP = aP - bW
		aQ = aQ - bW
		bT = bX
		goto N
	}
	v = aO
	goto e
P:
	bY = 1
	goto Q
S:
	m.StepsLeft = d - 1
	et = Fn6453(m, k, n, u, l)
	a = m.M
	d = m.StepsLeft
	goto U
X:
	base.MemoryFill(m, k+aS, int32(0), aS)
	goto Y
F:
	m.StepsLeft = d - 1
	eE = Fn6514(m, l0, j)
	a = m.M
	d = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE == 0 {
		s = r
		goto b
	}
	goto G
H:
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if b8 != 0 {
		goto ab
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	b9 = eG - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = b9
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eH = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	y = *(*int32)(unsafe.Add(a, uint32(eH+b9<<2)))
	if uint32(aW) <= uint32(y) {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	z = aW - y
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aX - z
	aY = 1
	ca = (aX - aY) & 15
	if z&aY == 0 {
		a0 = z
		a1 = ca
		goto h
	}
	aZ = 1
	cb = z - aZ
	if aX&15 != aZ {
		a0 = cb
		a1 = ca - aZ
		goto h
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eJ
	a0 = cb
	a1 = 15
h:
	if aW == y+aY {
		goto g
	}
	cc = a0
	a2 = a1
ac:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if a2 == 0 {
		goto ad
	}
	a3 = a2 - 1
ae:
	if a3 != 0 {
		goto af
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eN
	cd = 15
ag:
	ce = cc - 2
	if ce != 0 {
		cc = ce
		a2 = cd
		goto ac
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = y
	goto f
ab:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = b8 - 1
	goto f
ad:
	eK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eL
	a3 = 15
	goto ae
af:
	cd = a3 - 1
	goto ag
}
func Fn6508(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, e, f, Z, z, aa, g, c, A, B, C, h, D, E, i, j int32
	var F, G, k, l, H, n, o, I, p, q, J, K, L, N, O, P int32
	var Q, R, ab, r, S, T, s, U, t, u, V, v, w, W, x, y int32
	var X, Y int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = e - 1
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if Z&4 != 0 {
		z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if 0 < z {
			aa = *(*int32)(unsafe.Add(b, uint32(l0)))
			g = aa
			c = f
			A = d
			B = z
			C = d
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if c != 0 {
					h = C
				} else {
					h = -1
				}
				D = 0
				E = 16
				i = *(*int32)(unsafe.Add(b, uint32(g)))
				j = int32(uint32(i) >> (uint(E) % 32))
				if j != 0 {
					F = E
				} else {
					F = D
				}
				G = 0
				if j != 0 {
					k = j
				} else {
					k = i
				}
				l = int32(uint32(k) >> 8)
				if l != 0 {
					H = 8
				} else {
					H = G
				}
				if l != 0 {
					n = l
				} else {
					n = k
				}
				o = int32(uint32(n) >> 4)
				if o != 0 {
					I = 4
				} else {
					I = 0
				}
				if o != 0 {
					p = o
				} else {
					p = n
				}
				q = int32(uint32(p) >> 2)
				if q != 0 {
					J = 2
				} else {
					J = 0
				}
				if q != 0 {
					K = q
				} else {
					K = p
				}
				if c != 0 {
					L = D
				} else {
					L = F | base.B2i32(i != G) | H | I | J + base.B2i32(1 < uint32(K))
				}
				N = (h^-1)&32 + A + L
				O = 1
				P = B - O
				if P != 0 {
					g = g + 4
					c = c - O
					A = N
					B = P
					C = h
					continue
				}
				break
				break
			}
			Q = N
		} else {
			Q = d
		}
		if e != 0 {
			R = Q
		} else {
			R = 0
		}
		m.StepsLeft = a
		return R
	}
	if e == 0 {
		m.StepsLeft = a
		return 0
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = *(*int32)(unsafe.Add(b, uint32(ab+f<<2)))
	S = 0
	T = 16
	s = int32(uint32(r) >> (uint(T) % 32))
	if s != 0 {
		U = T
	} else {
		U = S
	}
	if s != 0 {
		t = s
	} else {
		t = r
	}
	u = int32(uint32(t) >> 8)
	if u != 0 {
		V = 8
	} else {
		V = 0
	}
	if u != 0 {
		v = u
	} else {
		v = t
	}
	w = int32(uint32(v) >> 4)
	if w != 0 {
		W = 4
	} else {
		W = 0
	}
	if w != 0 {
		x = w
	} else {
		x = v
	}
	y = int32(uint32(x) >> 2)
	if y != 0 {
		X = 2
	} else {
		X = 0
	}
	if y != 0 {
		Y = y
	} else {
		Y = x
	}
	m.StepsLeft = a
	return f<<5 | base.B2i32(r != S) | U | V | W | X + base.B2i32(1 < uint32(Y))
}
func Fn6563(m *base.Module, l0 int32) int32 {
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
	f = Fn11754(m, G<<3|2, 9059171, 0)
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
	E = Fn6307(m, 8959600)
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
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t&15)+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>4))+uint32(_consts[57]))))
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
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x&15)+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>4))+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Z)
	o = 2 + j
	y = 1
	goto o
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O+d)))
	i = 2 + c
	s = P
	goto m
n:
	v = int32(uint32(g)>>8) & 255
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v&15)+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>4))+uint32(_consts[57]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W+d)))
	j = 2 + e
	w = X
	goto a
}
func Fn6690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	y = Fn6644(m, c+16, c+12, c+28, l2)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8629095)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 223, v, v)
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
	i = Fn11755(m, 8, 9059171, 0)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, r, 8629095)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 226, s, s)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, t, 8629095)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11752(m, 13, 224, u, u)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = t
	goto b
}
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, r, e, c, h, i, f, j, s, k, l, t, u, v, n int32
	var w, x, y, o, z, A, B, C, p, g, D int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		goto d
	}
	p = 1
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l2
	m.StepsLeft = a
	return p
b:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = D
	m.StepsLeft = a
	return 1
c:
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, d, l1, g)
	goto b
d:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch q - 1 {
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
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8437585)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 124, o, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l2
	m.StepsLeft = a
	return 0
g:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	B = Fn6728(m, d, A, l1, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto b
	}
	p = 0
	goto e
f:
	r = int32(*(*int8)(unsafe.Add(b, uint32(l1+l2-1))))
	e = r >> 7
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(l2) < uint32(c) {
		goto h
	}
	i = l1 + c
	if l2 != c {
		goto i
	}
j:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i-1))))
	if 0 <= base.I32_extend8_s(t^e) {
		g = c
		goto c
	}
k:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8546499)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 126, n, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l2
	m.StepsLeft = a
	return 0
h:
	h = c - l2
	if h != 0 {
		goto l
	}
m:
	g = l2
	goto c
l:
	base.MemoryFill(m, l2+d, e, h)
	goto m
i:
	f = i
	j = l2 - c
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if s != e&255 {
		goto k
	}
	k = 1
	l = j - k
	if l != 0 {
		f = f + k
		j = l
		goto n
	}
	goto j
a:
	m.StepsLeft = a
	return 0
}
func Fn6726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, c, i, g, j, u, k, l, v, d, h, w, n, x, y int32
	var o, z, p, q, e, A, r, B, C, s, D int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f != 0 {
		goto e
	}
	r = 4
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = r
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8546499)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 126, s, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 4
	m.StepsLeft = a
	return 0
e:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch t - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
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
	Fn11751(m, 9059171, 0, 8436102)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 124, o, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 4
	m.StepsLeft = a
	return 0
b:
	if e != 0 {
		goto i
	}
j:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	r = A
	goto f
d:
	q = p - 4
	if q != 0 {
		goto k
	}
l:
	e = 4
	goto b
h:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 4 < uint32(d) {
		p = d
		goto d
	}
	if d == 4 {
		e = d
		goto b
	}
	h = d
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1+h))))
	if w == 0 {
		goto n
	}
	goto c
g:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 4 < uint32(c) {
		p = c
		goto d
	}
	i = l1 + c
	if c != 4 {
		goto o
	}
p:
	v = int32(*(*int8)(unsafe.Add(b, uint32(i-1))))
	if 0 <= v {
		e = c
		goto b
	}
q:
	goto c
o:
	g = i
	j = 4 - c
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if u != 0 {
		goto q
	}
	k = 1
	l = j - k
	if l != 0 {
		g = g + k
		j = l
		goto r
	}
	goto p
n:
	n = h + 1
	if n != 4 {
		h = n
		goto m
	}
	e = d
	goto b
a:
	m.StepsLeft = a
	return 0
k:
	base.MemoryFill(m, f+4, int32(0), q)
	goto l
i:
	base.MemoryCopy(m, f, l1, e)
	goto j
}
func Fn6733(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8854038)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 129, an, an)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8854038)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 127, ao, ao)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8854038)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786690, am, am)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8854038)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 116, al, al)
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
	aw = Fn6522(m, l1, C, c, 1, 0)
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
	av = Fn6522(m, l1, C, c, ai, ai)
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
func Fn6828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aj, ak, al, am, f, g, h, an, E, ao, i, d, F, G, H, j int32
	var I, J, k, l, K, L, n, o, N, p, q, O, r, s, P, Q int32
	var R, S, T, U, V, W, ap, t, X, Y, u, Z, v, w, aa, x int32
	var y, ab, z, A, ac, ad, e, aq, ar, ae, as, at, au, av, af, aw int32
	var ag, ah, ax, B, C, c, ay, D, az, aA, aB, aC, aD, aE, ai int32
	if l2 != 0 {
		goto d
	}
	B = l3
	C = 0
e:
	m.StepsLeft = a - 1
	c = Fn11755(m, 40, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	ai = 0
g:
	m.StepsLeft = a
	return ai
d:
	if l4 != 2 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if base.B2i32(aj != 0) == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8854089)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11752(m, 15, 524556, 8845098, 0)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	f = 0
	g = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	h = g - 1
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if an&4 != 0 {
		goto h
	}
	if g == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l2)))
	t = *(*int32)(unsafe.Add(b, uint32(ap+h<<2)))
	X = 0
	Y = 16
	u = int32(uint32(t) >> (uint(Y) % 32))
	if u != 0 {
		goto j
	}
	Z = X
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
	aa = 0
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
	ab = 0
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
	ac = 0
w:
	if A != 0 {
		goto x
	}
	ad = z
y:
	e = h<<5 | base.B2i32(t != X) | Z | aa | ab | ac + base.B2i32(1 < uint32(ad))
c:
	if e <= -15 {
		goto z
	}
	at = base.I32_div_s(e+7, int32(8))
	if uint32(l3) < uint32(at) {
		goto A
	}
	ag = 1
	if uint32(l3) <= uint32(ag) {
		goto B
	}
	ah = l3
C:
	ax = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	B = ah
	C = base.B2i32(ax&8 == 8)
	goto e
a:
	m.StepsLeft = a
	return 0
h:
	E = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if 0 < E {
		goto D
	}
	V = f
E:
	if g != 0 {
		goto F
	}
	W = 0
G:
	e = W
	goto c
D:
	ao = *(*int32)(unsafe.Add(b, uint32(l2)))
	i = ao
	d = h
	F = f
	G = E
	H = f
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
	I = 0
	J = 16
	k = *(*int32)(unsafe.Add(b, uint32(i)))
	l = int32(uint32(k) >> (uint(J) % 32))
	if l != 0 {
		goto K
	}
	K = I
L:
	L = 0
	if l != 0 {
		goto M
	}
	n = k
N:
	o = int32(uint32(n) >> 8)
	if o != 0 {
		goto O
	}
	N = L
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
	O = 0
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
	P = 0
X:
	if s != 0 {
		goto Y
	}
	Q = r
Z:
	if d != 0 {
		goto aa
	}
	R = K | base.B2i32(k != L) | N | O | P + base.B2i32(1 < uint32(Q))
ab:
	S = (j^-1)&32 + F + R
	T = 1
	U = G - T
	if U != 0 {
		i = i + 4
		d = d - T
		F = S
		G = U
		H = j
		goto H
	}
	V = S
	goto E
I:
	j = H
	goto J
K:
	K = J
	goto L
M:
	n = l
	goto N
O:
	N = 8
	goto P
Q:
	p = o
	goto R
S:
	O = 4
	goto T
U:
	r = q
	goto V
W:
	P = 2
	goto X
Y:
	Q = s
	goto Z
aa:
	R = I
	goto ab
F:
	W = V
	goto G
i:
	e = 0
	goto c
j:
	Z = Y
	goto k
l:
	v = u
	goto m
n:
	aa = 8
	goto o
p:
	x = w
	goto q
r:
	ab = 4
	goto s
t:
	z = y
	goto u
v:
	ac = 2
	goto w
x:
	ad = A
	goto y
z:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8854089)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ae = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 115, ae, ae)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
A:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8854089)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 116, af, af)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
B:
	ah = ag
	goto C
f:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	D = int32(uint32(B+7) >> 3)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = D
	if C != 0 {
		goto ac
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = aA + D
ad:
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	aC = Fn6273(m, aB, c)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC <= 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l2
	ai = 1
	goto g
ac:
	az = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = az + D
	goto ad
ae:
	m.StepsLeft = a - 1
	Fn11758(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7222(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, g, i, c, r, h, s, t, u, v, w, j, x, y, z int32
	var A, B, k, C, D, l, E, F, G, n, H, I, o, J, K, p int32
	var q, L, N, f int32
	e = m.G0
	d = e + -64
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if g != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	v = Fn7220(m, l0, 9018159, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j != 0 {
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	A = Fn7220(m, l0, 9018171, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l != 0 {
		goto l
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if n != -1 {
		goto n
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if o != -1 {
		goto p
	}
e:
	p = 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		f = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = b - 1
	L = Fn6354(m, l0, 9040763, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if 0 < L {
		f = p
		goto d
	}
c:
	f = 0
d:
	m.G0 = d - -64
	m.StepsLeft = b
	return f
g:
	switch g - 1126 {
	case 0:
		i = 45642720
		goto f
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto u
	case 86:
		goto v
	case 87:
		goto w
	case 88:
		goto x
	case 89:
		goto y
	case 90:
		goto z
	case 91:
		goto A
	default:
	}
	switch g - 1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
u:
	c = 0
a:
	if c == 0 {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	h = r
F:
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h
	m.StepsLeft = b - 1
	s = Fn6354(m, l0, 9030971, e+-16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s <= 0 {
		goto c
	}
	f = 1
	goto d
f:
	c = i
	goto a
D:
	i = 45643084
	goto f
C:
	c = 45643056
	goto a
B:
	c = 45643028
	goto a
A:
	c = 45643000
	goto a
z:
	c = 45642972
	goto a
y:
	c = 45642944
	goto a
x:
	c = 45642916
	goto a
w:
	c = 45642888
	goto a
v:
	c = 45642860
	goto a
t:
	c = 45642832
	goto a
s:
	c = 45642804
	goto a
r:
	c = 45642776
	goto a
q:
	c = 45642748
	goto a
E:
	h = 0
	goto F
b:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	x = Fn7220(m, l0, 9018153, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto c
	}
	goto i
j:
	m.StepsLeft = b - 1
	C = Fn7220(m, l0, 9018165, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		goto c
	}
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	F = Fn7221(m, l0, 8913218, l, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto c
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	m.StepsLeft = b - 1
	H = Fn6354(m, l0, 9040703, e+-32)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H <= 0 {
		goto c
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	m.StepsLeft = b - 1
	J = Fn6354(m, l0, 9040715, e+-48)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J <= 0 {
		goto c
	}
	goto e
	goto e
}
func Fn7455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, f, d, V, W, A, X, B, Y, C, Z, e, l, aa, ab, ac int32
	var g, D, E, h, c, n, F, o, G, H, p, q, r, i, I, s int32
	var t, u, J, K, v, w, x, j, L, y, z, ad, ae, af, ag, N int32
	var ah, O, ai, P, aj, Q, ak, R, al, S, am, an, ao, T, ap, k int32
	U = m.G0
	f = U - 16
	m.G0 = f
	m.StepsLeft = a - 1
	d = Fn6432(m, 3)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, B, 8867654)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, C, C)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = B
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return k
h:
	e = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(l2 == l)|base.B2i32(e < l) != 0 {
		g = l
		goto d
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l2)))
	if aa <= e {
		g = 0
		goto d
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	ac = *(*int32)(unsafe.Add(b, uint32(ab+e<<2)))
	g = ac
d:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	E = *(*int32)(unsafe.Add(b, uint32(D)+4))
	if E == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	c = D
	n = E
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(c+8)))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(o == 0)|base.B2i32(o != G) != 0 {
		s = o
		t = G
		goto e
	}
	H = 1
	p = F + H
	q = h + H
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if i == 0 {
		s = i
		t = r
		goto e
	}
	I = 1
	if i == r {
		p = p + I
		q = q + I
		goto k
	}
	s = i
	t = r
e:
	if s-t != 0 {
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	ae = Fn6590(m, d, ad)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, N, 8867654)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn11752(m, 34, 524301, O, O)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	T = N
o:
	m.StepsLeft = a - 1
	Fn6430(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		k = T
		goto b
	}
a:
	m.StepsLeft = a
	return 0
g:
	if l2 == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(b, uint32(l2)))
	A = W
q:
	if 0 < A {
		goto h
	}
	k = d
	goto b
p:
	A = -1
	goto q
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	S = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, S, 8867654)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, uint32(g)+4))
	*(*int32)(unsafe.Add(b, uint32(f))) = an
	m.StepsLeft = a - 1
	Fn11752(m, 34, 111, 8524179, f)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	T = S
	goto o
r:
	k = d
	goto b
n:
	aj = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if aj == 0 {
		goto c
	}
	Q = e + 1
	if l2 == 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l2)))
	R = ak
t:
	if Q < R {
		e = Q
		goto i
	}
	goto r
u:
	P = *(*int32)(unsafe.Add(b, uint32(c+16)))
	if P != 0 {
		c = c + 12
		n = P
		goto j
	}
	goto c
l:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(u == 0)|base.B2i32(u != J) != 0 {
		y = u
		z = J
		goto f
	}
	K = 1
	v = n + K
	w = h + K
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if j == 0 {
		y = j
		z = x
		goto f
	}
	L = 1
	if j == x {
		v = v + L
		w = w + L
		goto v
	}
	y = j
	z = x
f:
	if y-z != 0 {
		goto u
	}
	goto m
s:
	R = -1
	goto t
}
func Fn7477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn11758(m, w, 9059171, h)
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
	j = Fn6307(m, g)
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
	l = Fn7423(m, k)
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
	e = Fn8264(m, l)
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
	E = Fn7422(m, c+20, e)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8243(m, e)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8799248)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 786691, o, o)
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
	Fn6430(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+56))
	m.StepsLeft = a - 1
	Fn11758(m, t, 9059171, 0)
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
	Fn6430(m, p)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8799248)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11752(m, 11, 524294, n, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k = Fn6270(m, P, f+8)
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
	x = Fn6434(m, c, l2)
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
	Fn6280(m, N)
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
	Y = Fn8470(m, l3, X)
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
	ai = Fn8470(m, B, ah)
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
func Fn7974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, d, l, n, g, h, o, p, q, r, s, i, t, u, v int32
	var w, j, x, y, z, e, A, B, C, D, E, F, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if l0 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	d = k
e:
	switch l1 - 101 {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto g
	case 10:
		goto h
	case 11:
		goto i
	case 19:
		goto j
	case 47:
		goto k
	default:
	}
	switch l1 - 1 {
	case 0:
		goto l
	default:
	case 11:
		goto m
	}
g:
	m.StepsLeft = a - 1
	E = Fn6341(m, d, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = E
b:
	m.StepsLeft = a
	return f
d:
	d = 0
	goto e
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 1
	m.StepsLeft = a
	return 1
j:
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	goto c
m:
	B = *(*int32)(unsafe.Add(b, uint32(l3)+40))
	m.StepsLeft = a - 1
	C = Fn8461(m, B, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	e = Fn8453(m, c, l3, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e <= 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 1
	m.StepsLeft = a
	return e
f:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = u & -16
	m.StepsLeft = a - 1
	v = Fn6341(m, d, 101, l2, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	x = *(*int32)(unsafe.Add(b, uint32(j)+32))
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = x
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	z = *(*int32)(unsafe.Add(b, uint32(j)+28))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = y | z&15
	m.StepsLeft = a
	return v
k:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if t == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = l3
	m.StepsLeft = a
	return 1
i:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if r == 0 {
		goto o
	}
	if c == 0 {
		goto p
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	i = s
q:
	*(*int32)(unsafe.Add(b, uint32(l3))) = i
	m.StepsLeft = a
	return 1
l:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if l == 0 {
		goto r
	}
	if c == 0 {
		goto s
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	g = n
t:
	m.StepsLeft = a - 1
	h = Fn8453(m, c, g, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h <= 0 {
		f = h
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn6341(m, d, 1, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return p
r:
	m.StepsLeft = a
	return 0
s:
	g = 0
	goto t
a:
	m.StepsLeft = a
	return 0
o:
	m.StepsLeft = a
	return 0
p:
	i = 0
	goto q
n:
	m.StepsLeft = a
	return 0
}
func Fn8510(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, W, e, w, x, X, y, z, Y, Z, h, f, A, c, aa, k int32
	var B, C, ab, ac, n, D, s, E, ad, ae, F, j, G, af, ag, o int32
	var t, H, ah, ai, I, l, J, aj, ak, p, K, u, L, al, N, am int32
	var O, P, q, an, ao, r, Q, v, R, ap, d, S, T, U, V, g int32
	var aq, ar int64
	i = 0
	W = m.G0
	e = W - 32
	m.G0 = e
	w = 58
	m.StepsLeft = b - 1
	x = Fn23705(m, l1, w)
	a = m.M
	b = m.StepsLeft
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if X == w {
		goto f
	}
	y = i
g:
	if y != 0 {
		goto h
	}
	c = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = l1
	B = c
	C = aa
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ab = Fn6292(m, base.I32_extend8_s(C))
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		d = c
		goto a
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	n = ac + B*10 - 48
	if 255 < uint32(n) {
		d = c
		goto a
	}
	D = k + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	E = 0
	if base.B2i32(s == E)|base.B2i32(s == 46) == E {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if ad != 46 {
		d = c
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	F = 0
	j = k + 4
	G = ae
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	af = Fn6292(m, base.I32_extend8_s(G))
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		d = c
		goto a
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(j-2))))
	o = ag + F*10 - 48
	if 255 < uint32(o) {
		d = c
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	H = 0
	if base.B2i32(t == H)|base.B2i32(t == 46) == H {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(o)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if ah != 46 {
		d = c
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	I = 0
	l = j
	J = ai
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aj = Fn6292(m, base.I32_extend8_s(J))
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		d = c
		goto a
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	p = ak + I*10 - 48
	if 255 < uint32(p) {
		d = c
		goto a
	}
	K = l + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = 0
	if base.B2i32(u == L)|base.B2i32(u == 46) == L {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(p)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if al != 46 {
		d = c
		goto a
	}
	N = l + 2
	am = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	O = 0
	P = am
	q = N
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	an = Fn6292(m, base.I32_extend8_s(P))
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		d = c
		goto a
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	r = ao + O*10 - 48
	if 255 < uint32(r) {
		d = c
		goto a
	}
	Q = q + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	R = 0
	if base.B2i32(v == R)|base.B2i32(v == 46) == R {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(r)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	d = base.B2i32(ap == 0)
a:
	if d != 0 {
		goto q
	}
	S = c
r:
	g = S
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return g
d:
	aq = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	g = 16
	goto b
c:
	if f < 0 {
		goto d
	}
	if f != 0 {
		goto s
	}
t:
	T = l0 + f
	U = 16 - h
	if U != 0 {
		goto u
	}
v:
	if f == h {
		goto e
	}
	V = h - f
	if V == 0 {
		goto e
	}
	base.MemoryCopy(m, T-h+16, e+4+f, V)
e:
	g = 16
	goto b
f:
	y = x
	goto g
h:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = -4294967296
	m.StepsLeft = b - 1
	Y = Fn8528(m, l1, 58, z, 3999, e+4)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto w
	}
	if Y == 0 {
		g = i
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if f == -1 {
		goto x
	}
	if h == 16 {
		g = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if 3 < A {
		g = i
		goto b
	}
	switch A - 2 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	if base.B2i32(f == 0)|base.B2i32(f == h) != 0 {
		g = i
		goto b
	}
	goto c
w:
	m.StepsLeft = b
	return 0
x:
	if h != 16 {
		g = i
		goto b
	}
	goto d
z:
	if h <= 0 {
		goto c
	}
	g = i
	goto b
y:
	if base.B2i32(f == 0)|base.B2i32(f == h) != 0 {
		goto c
	}
	g = i
	goto b
j:
	if n != 0 {
		k = D
		B = n
		C = s
		goto i
	}
	d = c
	goto a
l:
	if o != 0 {
		F = o
		j = j + 1
		G = t
		goto k
	}
	d = c
	goto a
n:
	if p != 0 {
		I = p
		l = K
		J = u
		goto m
	}
	d = c
	goto a
p:
	if r != 0 {
		O = r
		P = v
		q = Q
		goto o
	}
	d = c
	goto a
q:
	S = 4
	goto r
s:
	base.MemoryCopy(m, l0, e+4, f)
	goto t
u:
	base.MemoryFill(m, T, int32(0), U)
	goto v
}
func Fn8596(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, c, g, n, o, p, q, F, G, j, H, r, I, s, J int32
	var K, L, N, O, h, d, t, k, u, P, v, w, x, e, Q, R int32
	var y, z, A, B, C, S, T, D, U, V, l int32
	var E int64
	f = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	if l0 == f {
		h = f
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(n != 256)&base.B2i32(n != 128) != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+132))
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if q == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = m.T0[p].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = F
h:
	if d == 0 {
		goto d
	}
	if base.B2i32(d == 0)|0 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t == 0 {
		goto e
	}
	k = d
	u = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	P = Fn23706(m, 8656227, u)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto j
	}
	v = k + 20
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		k = v
		u = w
		goto i
	}
e:
	x = 0
k:
	if x == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = i + -48
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i + -52
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = 8656227
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = E
	m.StepsLeft = b - 1
	Q = Fn8466(m, l0, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	y = -1
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(z+1) < 2 {
		goto l
	}
	A = z
m:
	if Q != 1 {
		goto n
	}
	B = A
o:
	l = B
f:
	m.G0 = c - -64
	m.StepsLeft = b
	return l
d:
	if l0 != 0 {
		goto p
	}
g:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8655469)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	D = 0
	m.StepsLeft = b - 1
	Fn11752(m, 6, 159, D, D)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	l = -1
	goto f
c:
	d = h
	goto h
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		h = f
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if H == 0 {
		h = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if r == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+108))
	s = I
r:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+128))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, J, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		h = N
		goto c
	}
b:
	m.StepsLeft = b
	return 0
q:
	s = 0
	goto r
j:
	x = k
	goto k
l:
	A = y
	goto m
n:
	B = y
	goto o
s:
	V = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = V
	goto f
p:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto s
	}
	goto g
	goto g
}
func Fn8761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, v, d, w, l, x, h, n, i, j, y, z, e, A, B, o int32
	var C, p, q, r, D, E, f, F, G, H, I, J, K, s, L, N int32
	var O, P, Q, R, c, S, t, T, u, U, k int32
	g = 0
	v = m.G0
	d = v - 32
	m.G0 = d
	if l3 == 2 {
		goto e
	}
	if l3 != 0 {
		l = g
		goto c
	}
	h = g
	n = g
	i = 0
f:
	j = 0
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	z = base.B2i32(l3 == 2)
	if base.B2i32(i == j)&n|(base.B2i32(y == j)|z&base.B2i32(h == j)) != 0 {
		c = 786690
		goto b
	}
	e = 524295
	m.StepsLeft = a - 1
	A = Fn6345(m, l0, l2, 128)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = e
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if o == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	C = Fn6508(m, o)
	b = m.M
	a = m.StepsLeft
	p = C
h:
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = p
	if l3 == 1 {
		goto i
	}
	q = 8481447
j:
	if l3 == 2 {
		goto k
	}
	r = q
l:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = r
	m.StepsLeft = a - 1
	D = Fn6354(m, l0, 9053817, d+16)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		c = e
		goto b
	}
	f = l2 + 4
	m.StepsLeft = a - 1
	F = Fn7195(m, l0, 8912290, h, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	H = Fn7195(m, l0, 8912303, i, f)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	J = Fn7210(m, l0, l1+8, f)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		c = e
		goto b
	}
	s = 1
	L = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	if L == 0 {
		k = s
		goto d
	}
	m.StepsLeft = a - 1
	N = Fn6345(m, l0, f, 128)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		c = e
		goto b
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	*(*int32)(unsafe.Add(b, uint32(d))) = P
	m.StepsLeft = a - 1
	Q = Fn6354(m, l0, 9025015, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 < Q {
		k = s
		goto d
	}
	c = e
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, t, 8436223)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11752(m, 5, c, u, u)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = t
d:
	m.G0 = d + 32
	m.StepsLeft = a
	return k
c:
	x = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	h = l
	n = 1
	i = x
	goto f
e:
	w = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	l = w
	goto c
a:
	m.StepsLeft = a
	return 0
g:
	p = -1
	goto h
i:
	q = 8406321
	goto j
k:
	r = 8406306
	goto l
}
func Fn8789(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, x, c, l, n, o, y, z, A, j, p, B, k, C, D, E int32
	var q, F, G, r, H, s, I, d, J, i, K, t, L, f, g, h int32
	var N, O, u, P, Q, R, v, S, T, U, V, w int32
	_ = U
	e = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	l = c + 28
	n = c + 8
	if l != 0 {
		goto e
	}
f:
	if n != 0 {
		goto g
	}
h:
	j = c + 16
	p = c + 12
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if k == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if p == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(p))) = D
c:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	switch E + 1 {
	case 0, 6:
		goto j
	default:
		f = 0
		g = 105
		h = e
	case 17:
		goto k
	}
b:
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8724299)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = b - 1
	Fn11752(m, 10, g, u, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6430(m, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7316(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = e
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return w
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = z
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	goto c
m:
	v = 1
	S = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = S + v
	m.StepsLeft = b - 1
	Fn6430(m, i)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn8245(m, l0, 116, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = v
	goto l
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	i = Fn6611(m, c+28, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	t = Fn6640(m, i, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = t
	if t != 0 {
		goto m
	}
	f = d
	g = 108
	h = i
	goto b
j:
	m.StepsLeft = b - 1
	s = Fn7315(m, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if s != 0 {
		d = s
		goto d
	}
	f = 0
	g = 524298
	h = e
	goto b
k:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	r = Fn7854(m, 0, c+24, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if r != 0 {
		d = r
		goto d
	}
	f = 0
	g = 104
	h = e
	goto b
a:
	m.StepsLeft = b
	return 0
n:
	f = d
	g = 104
	h = e
	goto b
}
func Fn8917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	H = Fn8911(m, l0, l5)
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
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8416903)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 109, e, e)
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
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8619767)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = b - 1
	Fn11752(m, 57, 105, h, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn9072(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = Fn23706(m, 8651732, o)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, r, 8490005)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 103, s, s)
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
	U = Fn23706(m, 8776003, u)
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
	ae = Fn23706(m, 8600532, A)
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
	V = Fn6722(m, i, d+12)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, x, 8490005)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 103, y, y)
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
	af = Fn6722(m, k, d+8)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, D, 8490005)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 103, E, E)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = D
	goto b
}
func Fn9314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
				Fn9289(m, b, l3, d)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn9289(m, b, l4, 0)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn9289(m, b, l5, d)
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
func Fn9666(m *base.Module, l0 int32) int32 {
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
	c = Fn11755(m, 52, 9059171, 0)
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
	s = Fn8901(m, q, r, c+28, c+32)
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
	w = Fn8901(m, u, v, c+36, c+40)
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
	A = Fn8901(m, y, z, c+20, c+24)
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
	Fn7028(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8894(m, c+8)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn11760(m, K, L, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn11760(m, O, P, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+36))
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn11760(m, R, S, 9059171, 0)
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
	Fn11758(m, c, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	h = Fn8666(m, g)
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
	C = Fn8451(m, j)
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
func Fn9823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, v, e, w, c, f, x, g, y, h, z, i, A, j, B, k int32
	var C, l, D, n, E, o, F, p, G, q, H, r, I, s, J, t int32
	var K, L, u, N, O int32
	if l1 == 0 {
		m.StepsLeft = d
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	e = v + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(e)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	c = 8
	f = w + int32(uint32(e)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(f)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	g = x + int32(uint32(f)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(g)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	h = y + int32(uint32(g)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(h)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	i = z + int32(uint32(h)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(i)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	j = A + int32(uint32(i)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(j)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	k = B + int32(uint32(j)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(k)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	l = C + int32(uint32(k)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(l)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	n = D + int32(uint32(l)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(n)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	o = E + int32(uint32(n)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(o)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	p = F + int32(uint32(o)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(p)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	q = G + int32(uint32(p)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(q)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	r = H + int32(uint32(q)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(r)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	s = I + int32(uint32(r)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(s)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	t = J + int32(uint32(s)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(t)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	L = K + int32(uint32(t)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(L)
	u = 0
	m.StepsLeft = d - 1
	N = Fn9833(m, l0, l1, l2, l3, l4, u, u)
	a = m.M
	d = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		m.StepsLeft = d
		return 0
	}
	m.StepsLeft = d
	return N
}
func Fn10168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = Fn6911(m, j, l1, l0)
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
	L = Fn6911(m, q, l1, l0)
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
func Fn10238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, n, A, B, f, g, o, h, p, C, q, r, i, D int32
	var E, s, j, F, G, H, I, t, k, u, J, v, w, l, K, L int32
	var N, O, P, x, Q, R, e, y int32
	d = 0
	if base.B2i32(l1&3 == d)|base.B2i32(l0 == d) != 0 {
		goto g
	}
	z = m.G0
	c = z - 16
	m.G0 = c
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	if l0 == n {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	f = B << 2
	g = int32(uint32(f) >> 1)
	if l1&1 == 0 {
		goto d
	}
	if base.B2i32(l2 == 0)|0 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto e
	}
	h = l2
	p = o
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	C = Fn23706(m, 8417031, p)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto i
	}
	q = h + 20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		h = q
		p = r
		goto h
	}
e:
	i = 0
j:
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	m.StepsLeft = b - 1
	D = Fn6737(m, i, c+8, f, c+12)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		e = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == s {
		goto k
	}
	if s != g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 1
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + I<<1
	if base.B2i32(l2 == 0)|0 != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t == 0 {
		goto f
	}
	k = l2
	u = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	J = Fn23706(m, 8797163, u)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto m
	}
	v = k + 20
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		k = v
		u = w
		goto l
	}
f:
	l = 0
n:
	if l == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	K = Fn6737(m, l, c+8, g, c+12)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != g {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = O
	e = 1
a:
	m.G0 = c + 16
	y = e
o:
	m.StepsLeft = b
	return y
g:
	y = 0
	goto o
c:
	m.StepsLeft = b - 1
	Fn6420(m, l0, 128)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = x
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if Q == x {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	m.StepsLeft = b - 1
	Fn6420(m, l0, 128)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	e = d
	goto a
i:
	i = h
	goto j
b:
	m.StepsLeft = b
	return 0
k:
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = j
	F = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l0 + G<<(uint(j)%32)
	e = j
	goto a
m:
	l = k
	goto n
}
func Fn10498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, j, f, k, v, l, w, x, n, y, z, A, B, o, C int32
	var p, D, q, E, r, F, G, s, H, t, I, g, h, d, i, J int32
	var K, L, N, O, e int32
	u = m.G0
	c = u - 80
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l2 != 64 {
		e = 0
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+272)))
	k = f & 2
	if f&8 != 0 {
		goto d
	}
	if k == 0 {
		g = l4
		h = l3
		d = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, s, 8401352)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 243, t, t)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = s
b:
	m.G0 = c + 80
	m.StepsLeft = a
	return e
c:
	i = 1
	J = *(*int32)(unsafe.Add(b, uint32(l0)+528))
	K = *(*int32)(unsafe.Add(b, uint32(l0)))
	L = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	N = Fn7335(m, h, g, l1, j+9, int32(uint32(d)>>2)&i, int32(uint32(d)>>3)&i, int32(uint32(d)>>4)&i, l0+273, J, K, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
	goto b
d:
	if k == 0 {
		goto e
	}
	p = 64
	if l4 == p {
		g = p
		h = l3
		d = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, q, 8401352)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 166, r, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = q
	goto b
e:
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = c + 16
	m.StepsLeft = a - 1
	w = Fn8463(m, v, l3, l4, l, c+12)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	n = 64
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if y == n {
		z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+272)))
		g = n
		h = l
		d = z
		goto c
	}
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8401352)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 241, o, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		e = 0
		goto b
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn10541(m *base.Module, l0 int32) int32 {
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
	c = Fn6310(m, l0, 364)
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
	n = Fn6310(m, l, C)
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
	Fn8447(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+332))
	m.StepsLeft = b - 1
	Fn8442(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn11758(m, I, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+344))
	m.StepsLeft = b - 1
	Fn11758(m, K, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn8129(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+352))
	m.StepsLeft = b - 1
	Fn6509(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+356))
	m.StepsLeft = b - 1
	Fn6509(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11758(m, c, 9059171, 0)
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
	f = Fn8446(m)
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
	z = Fn8461(m, f, y)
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
	k = Fn6307(m, j)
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
func Fn10870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, i, q, r, s, t, u, v, j, k, e, w, x, y, z int32
	var A, B, C, D, E, F, l, n, g, G, H, I, h, o, J, K int32
	var L, f, N, d int32
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	i = -1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	q = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	if q != 0 {
		goto d
	}
	if l4 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l6)+4))
	m.StepsLeft = a - 1
	C = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, B, c+4, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	F = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = E
	n = F
g:
	m.StepsLeft = a - 1
	g = Fn11106(m, l1, l2, n, l, l5, l6)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
	h = 0
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	J = *(*int32)(unsafe.Add(b, uint32(c)))
	switch J - 6 {
	case 0:
		goto i
	default:
		f = h
	case 10:
		goto j
	}
c:
	m.StepsLeft = a - 1
	Fn7901(m, g)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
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
	j = i
	k = 0
l:
	m.StepsLeft = a - 1
	e = Fn11105(m, l1, l2, k, j, l5, l6)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	y = Fn7931(m, l0, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7918(m, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = y
	goto b
k:
	r = *(*int32)(unsafe.Add(b, uint32(l6)+4))
	m.StepsLeft = a - 1
	s = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, r, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+8))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = u
	k = v
	goto l
a:
	m.StepsLeft = a
	return 0
n:
	d = 0
	goto b
m:
	m.StepsLeft = a - 1
	Fn7918(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	goto b
e:
	l = -1
	n = 0
	goto g
f:
	d = 0
	goto b
h:
	m.StepsLeft = a - 1
	H = Fn7831(m, 3733, l0, g)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
	goto c
j:
	m.StepsLeft = a - 1
	Fn6430(m, o)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = h
	goto c
i:
	m.StepsLeft = a - 1
	Fn6561(m, o)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = h
	goto c
}
func Fn11394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	a := m.M
	var ap, s, b, aq, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, u, S, j, v, T, U, V, W, X, d, h, w, k, e int32
	var Y, x, ar, as, l, n, Z, aa, f, at, au, ab, g, ac, i, ad int32
	var o, ae, af, y, ag, p, q, av, ah, aw, ai, ax, aj, ay, ak, al int32
	var am, an, z, A, B, az, aA, aB, r, C, ao, D int32
	ap = m.G0
	s = 16
	b = ap - s
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(l5)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(L)
	N = 8
	O = 24
	P = H | G<<(uint(N)%32) | F<<(uint(s)%32) | E<<(uint(O)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	Q = L | K<<(uint(N)%32) | J<<(uint(s)%32) | I<<(uint(O)%32)
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = aq & 7
	if l2 == 0 {
		D = R
	} else {
		t = l0
		u = l1
		S = l2
		j = R
		v = 0
		T = P
		U = Q
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			if j == 0 {
				V = *(*int32)(unsafe.Add(a, uint32(b)+4))
				W = 16
				X = *(*int32)(unsafe.Add(a, uint32(b)))
				d = int32(uint32(V) >> (uint(W) % 32))
				h = V
				w = X
				k = int32(uint32(X) >> (uint(W) % 32))
				e = l3
				Y = 3
				x = 5
				for {
					c--
					if c < 0 {
						c = base.StepsOut(m, c)
					}
					ar = *(*int32)(unsafe.Add(a, uint32(e+12)))
					as = *(*int32)(unsafe.Add(a, uint32(e)))
					l = -1
					n = 65535
					Z = (as + (k&(d^l) + w + d&h)) & n
					aa = 1
					f = Z<<(uint(aa)%32) | int32(uint32(Z)>>15)
					at = *(*int32)(unsafe.Add(a, uint32(e+8)))
					au = *(*int32)(unsafe.Add(a, uint32(e+4)))
					ab = (au + k + h&(f^l) + d&f) & n
					g = ab<<2 | int32(uint32(ab)>>14)
					ac = (at + h + d&(g^l) + f&g) & n
					i = ac<<3 | int32(uint32(ac)>>13)
					ad = (ar + d + f&(i^l) + i&g) & n
					o = ad<<5 | int32(uint32(ad)>>11)
					ae = e + 16
					af = x - aa
					if af != 0 {
						d = o
						h = i
						w = f
						k = g
						e = ae
						x = af
						continue
					}
					y = Y - 1
					if y != 0 {
						if y == 2 {
							ag = 6
						} else {
							ag = 5
						}
						p = 63
						q = 2
						av = *(*int32)(unsafe.Add(a, uint32(l3+o&p<<(uint(q)%32))))
						ah = av + f
						aw = *(*int32)(unsafe.Add(a, uint32(l3+ah&p<<(uint(q)%32))))
						ai = aw + g
						ax = *(*int32)(unsafe.Add(a, uint32(l3+ai&p<<(uint(q)%32))))
						aj = ax + i
						ay = *(*int32)(unsafe.Add(a, uint32(l3+aj&p<<(uint(q)%32))))
						d = ay + o
						h = aj
						w = ah
						k = ai
						e = ae
						Y = y
						x = ag
						continue
					}
					break
					break
				}
				ak = 65535
				al = 16
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = i&ak | o<<(uint(al)%32)
				*(*int32)(unsafe.Add(a, uint32(b))) = f&ak | g<<(uint(al)%32)
				am = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
				an = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
				z = v + 1
				A = an
				B = am
			} else {
				z = v
				A = T
				B = U
			}
			az = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+j))))
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
			aB = az ^ aA
			*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aB)
			r = 1
			C = (j + r) & 7
			ao = S - r
			if ao != 0 {
				t = t + r
				u = u + r
				S = ao
				j = C
				v = z
				T = A
				U = B
				continue
			}
			break
			break
		}
		if z == 0 {
			D = C
		} else {
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = A
			*(*int32)(unsafe.Add(a, uint32(l4))) = B
			D = C
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = D
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn11428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gJ = Fn7151(m, O, j)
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
	gN = Fn7151(m, O, j)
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
	Fn7149(m, j, ag, cA)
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
	Fn7149(m, j, az, 1)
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
	Fn7149(m, j, aj, cG)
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
	Fn7149(m, j, aA, 1)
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
	ik = Fn7151(m, u, f)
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
	io = Fn7151(m, u, f)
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
	Fn7149(m, f, ao, e9)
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
	Fn7149(m, f, bP, 1)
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
	Fn7149(m, f, ar, fe)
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
	Fn7149(m, f, bQ, 1)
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
	Fn7149(m, f, ax, fq)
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
	Fn7149(m, f, bR, 1)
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
func Fn11446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, f, b, K, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, g, h, C, d, i, D, E, F, G, H, j, k, l, L, N int32
	var O, e, n, I, o int32
	J = m.G0
	f = 16
	b = J - f
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l5)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(w)
	x = 8
	y = 24
	z = s | r<<(uint(x)%32) | q<<(uint(f)%32) | p<<(uint(y)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = w | v<<(uint(x)%32) | u<<(uint(f)%32) | t<<(uint(y)%32)
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	B = K & 7
	if l2 == 0 {
		o = B
	} else {
		g = l0
		h = l1
		C = l2
		d = B
		i = 0
		D = z
		E = A
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			if d == 0 {
				F = 1
				m.StepsLeft = c - 1
				Fn9288(m, b, l3, F)
				a = m.M
				c = m.StepsLeft
				G = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
				H = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
				j = i + F
				k = H
				l = G
			} else {
				j = i
				k = D
				l = E
			}
			L = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+d))))
			N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			O = L ^ N
			*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(O)
			e = 1
			n = (d + e) & 7
			I = C - e
			if I != 0 {
				g = g + e
				h = h + e
				C = I
				d = n
				i = j
				D = k
				E = l
				continue
			}
			break
			break
		}
		if j == 0 {
			o = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = k
			*(*int32)(unsafe.Add(a, uint32(l4))) = l
			o = n
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = o
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn11485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, r, s, g, t, u, v, w, h, x, f, y, z, i int32
	var A, j, B, C, D, k, E, F, G, l, H, c, I, e, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, d, W, n int32
	m.StepsLeft = a - 1
	o = Fn11486(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	n = 0
d:
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
c:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if q == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if u == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	if f == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	j = Fn8593(m, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j <= 0 {
		goto h
	}
	if uint32(l2) < uint32(j) {
		goto i
	}
	m.StepsLeft = a - 1
	c = Fn8446(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	e = 0
	m.StepsLeft = a - 1
	J = Fn8453(m, c, f, e)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = e
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	O = Fn8454(m, c, L, N)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		d = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	S = Fn8454(m, c, Q, R)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	U = Fn8456(m, c, l1, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = base.B2i32(U != 0)
b:
	m.StepsLeft = a - 1
	Fn8447(m, c)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = d
	goto d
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
	Fn11751(m, 9059171, 0, 8659359)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 130, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659359)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 131, h, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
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
	Fn11751(m, 9059171, 0, 8659359)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 122, i, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8659359)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 142, k, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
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
	Fn11751(m, 9059171, 0, 8659359)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 202, l, l)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
j:
	d = 0
	goto b
}
func Fn11659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, f, k, g, l, h, n, o, i, p, q, e, j, r, s, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	switch l1 {
	case 0:
		goto c
	default:
		d = -1
	case 8:
		goto d
	case 9:
		goto e
	case 16:
		goto f
	case 17:
		goto g
	case 37:
		goto h
	}
b:
	m.StepsLeft = c
	return d
a:
	m.StepsLeft = c
	return 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	j = 504
	m.StepsLeft = c - 1
	r = Fn9032(m, e+j, b+j, e, e+248)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	d = r
	goto b
f:
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+720))
	if l2 != p {
		d = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		d = i
		goto b
	}
	if l2 != 0 {
		goto j
	}
k:
	goto a
g:
	if l3 == 0 {
		goto l
	}
	h = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+720))
	if l2 != n {
		d = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		d = h
		goto b
	}
	if l2 != 0 {
		goto m
	}
n:
	goto a
e:
	if uint32(l2-16) < 4294967281 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = l2
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+716))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = k
q:
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = 0
	goto a
p:
	g = 0
	goto q
o:
	m.StepsLeft = c
	return 0
l:
	if !(16 < uint32(l2)) {
		*(*int32)(unsafe.Add(a, uint32(b)+720)) = l2
		goto a
	}
	m.StepsLeft = c
	return 0
m:
	base.MemoryCopy(m, b+660, l3, l2)
	goto n
j:
	base.MemoryCopy(m, l3, b+660, l2)
	goto k
i:
	m.StepsLeft = c
	return 0
}
func Fn11952(m *base.Module, l0 int32) {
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
func Fn12026(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn4552(m, B, 8609603, 3)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	E = Fn524(m, D, 8801632, 0)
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
	Fn4521(m, q, 8586626, q)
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
	f = Fn7114(m, r+16, G)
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
	d = Fn11810(m, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn6327(m, f)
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
	T = *(*int32)(unsafe.Add(a, _consts[59]))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn815(m, T, U, 8745538, 2, d+588, V)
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
	I = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	J = Fn524(m, I, 8586255, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
k:
	P = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	Q = Fn524(m, P, 8586255, 0)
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
func Fn12046(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn728(m, z, 8524199, c)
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
	g = Fn5030(m, C+1)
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
	Fn8243(m, p)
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
	Fn12039(m)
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
	d = Fn12002(m, g, r-f)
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
	n = Fn7424(m, L)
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
	h = Fn8445(m, n, o, o, o)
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
	T = Fn7615(m, 45658440, d+4, Q, R, h)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(h)+20))
	m.StepsLeft = a - 1
	Fn8422(m, V)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8447(m, h)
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
	Fn7827(m, d)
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
	Fn23443(m, l, 2, 8888614, l)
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
	Fn12039(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn23443(m, u, 2, 8888628, u)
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
	Fn12039(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn23443(m, v, 2, 8405357, v)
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
	Fn4982(m, g)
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
func Fn12228(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, w, g, e, x, f, o, y, z, A, B, h, i, p, C, D int32
	var E, F, j, k, q, G, H, I, J, l, n, r, K, L, N, O int32
	var s, t, P, Q, u, v, c int32
	d = -2
	if l0 == 0 {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		c = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x != l0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch f - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		c = d
		goto a
	default:
	}
	if f == 666 {
		goto c
	}
	if f != 42 {
		c = d
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o != 0 {
		goto d
	}
	h = e
	i = g
e:
	p = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if p != 0 {
		goto f
	}
	j = h
	k = i
g:
	q = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if q != 0 {
		goto h
	}
	l = j
	n = k
i:
	r = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if r != 0 {
		goto j
	}
	s = l
	t = n
k:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, P, s)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	if f == 113 {
		goto l
	}
	v = u
m:
	c = v
a:
	m.StepsLeft = b
	return c
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, y, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		h = B
		i = A
		goto e
	}
b:
	m.StepsLeft = b
	return 0
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, C, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = F
	k = E
	goto g
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, G, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = J
	n = I
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, K, r)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = O
	t = N
	goto k
l:
	v = -3
	goto m
}
func Fn12245(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, f, s, t, u, v, w, x, y, g, z, A, B, C, h, i int32
	var j, c, k, D, l, E, F, G, d, H, I, J, n, K, L, N int32
	var O, P, Q, o, R, S, T, U, p, q, e int32
	var V int64
	_, _ = u, N
	if l0 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if r == 7247 {
		goto f
	}
	k = -2
	if l0 == 0 {
		e = k
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if D != 31153 {
		e = k
		goto b
	}
	l = 0
	V = *(*int64)(unsafe.Add(b, uint32(l0)+96))
	if V == 0 {
		d = l
		goto c
	}
	m.StepsLeft = a - 1
	E = Fn12240(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != -1 {
		d = l
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	d = G
c:
	m.StepsLeft = a - 1
	H = Fn12241(m, l0, 4)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto g
	}
	n = d
h:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if K != 0 {
		goto i
	}
j:
	o = 0
	m.StepsLeft = a - 1
	Fn12237(m, l0, o, o)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn23726(m, S)
	b = m.M
	a = m.StepsLeft
	T = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	U = Fn23524(m, T)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn23726(m, l0)
	b = m.M
	a = m.StepsLeft
	p = -1
	if U == p {
		goto k
	}
	q = n
l:
	e = q
b:
	m.StepsLeft = a
	return e
e:
	m.StepsLeft = a
	return -2
f:
	f = -2
	if l0 == 0 {
		c = f
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if s != 7247 {
		c = f
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 0 {
		goto m
	}
n:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	g = 0
	m.StepsLeft = a - 1
	Fn12237(m, l0, g, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn23726(m, A)
	b = m.M
	a = m.StepsLeft
	B = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	C = Fn23524(m, B)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn23726(m, l0)
	b = m.M
	a = m.StepsLeft
	h = -5
	if y == h {
		goto o
	}
	i = 0
p:
	if C != 0 {
		goto q
	}
	j = i
r:
	c = j
d:
	m.StepsLeft = a
	return c
m:
	m.StepsLeft = a - 1
	u = Fn2146(m, l0+112)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(b, uint32(l0)+40))
		m.StepsLeft = a - 1
		Fn23726(m, w)
		b = m.M
		a = m.StepsLeft
		x = *(*int32)(unsafe.Add(b, uint32(l0)+36))
		m.StepsLeft = a - 1
		Fn23726(m, x)
		b = m.M
		a = m.StepsLeft
		goto n
	}
a:
	m.StepsLeft = a
	return 0
o:
	i = h
	goto p
q:
	j = -1
	goto r
g:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	n = J
	goto h
i:
	L = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if L == 0 {
		goto s
	}
t:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn23726(m, Q)
	b = m.M
	a = m.StepsLeft
	goto j
s:
	m.StepsLeft = a - 1
	N = Fn12228(m, l0+112)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn23726(m, P)
	b = m.M
	a = m.StepsLeft
	goto t
k:
	q = p
	goto l
}
func Fn12353(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn12405(m, l0, a+44, a+40, a+36)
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
	p = Fn12405(m, l1, a+32, a+28, a+24)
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
	u = Fn12385(m, a+20, a+12, r, s, t)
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
	z = Fn12385(m, a+16, a+8, w, x, y)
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
	Fn4525(m, 8789791, a)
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
	E = Fn12321(m, g, h, k, 1)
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
	Fn12312(m, a+20)
	b = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = c - 1
	Fn12312(m, a+16)
	b = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12881(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, ar, K, as, L, e, k, N, l, n, o, f, O, p, q, r int32
	var P, s, t, u, g, Q, v, w, x, R, at, au, av, y, S, h int32
	var aw, z, A, T, U, V, W, X, Y, ax, Z, ay, B, aa, az, aA int32
	var aB, C, ab, i, aC, D, E, ac, ad, ae, af, ag, ah, aD, ai, aE int32
	var F, aj, aF, aG, aH, G, ak, j, aI, H, I, al, am, an, ao, ap int32
	var aq, aJ, J, aK, aL, aM, d int32
	c = 0
	ar = *(*int32)(unsafe.Add(b, _consts[60]))
	K = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if K == c {
		goto j
	}
	m.StepsLeft = a - 1
	as = Fn12436(m, K, ar)
	b = m.M
	a = m.StepsLeft
	L = as
k:
	if L == 0 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	N = int32(*(*uint8)(unsafe.Add(b, _consts[61])))
	if base.B2i32(k == 0)|base.B2i32(k != N) != 0 {
		p = k
		q = N
		goto c
	}
	l = e + 1
	n = 8422427
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if f == 0 {
		p = f
		q = o
		goto c
	}
	O = 1
	if f == o {
		l = l + O
		n = n + O
		goto l
	}
	p = f
	q = o
c:
	if p-q != 0 {
		goto m
	}
n:
	x = 0
	R = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if R == x {
		y = x
		goto d
	}
	at = *(*int32)(unsafe.Add(b, uint32(R)+4))
	if at != 13 {
		y = x
		goto d
	}
	au = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	av = Fn12437(m, l0, au)
	b = m.M
	a = m.StepsLeft
	y = av
d:
	if y != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Y = Fn5516(m, l0, 8399238)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if Y == 0 {
		goto e
	}
	Z = Y
p:
	ay = *(*int32)(unsafe.Add(b, uint32(Z)+36))
	if ay == 0 {
		d = c
		goto a
	}
e:
	B = 0
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if aa == B {
		C = B
		goto f
	}
	az = *(*int32)(unsafe.Add(b, uint32(aa)+4))
	if az != 13 {
		C = B
		goto f
	}
	aA = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	aB = Fn12437(m, l0, aA)
	b = m.M
	a = m.StepsLeft
	C = aB
f:
	if C != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	ah = Fn5516(m, l0, 8772414)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if ah == 0 {
		goto g
	}
	ai = ah
r:
	aE = *(*int32)(unsafe.Add(b, uint32(ai)+36))
	m.StepsLeft = a
	return base.B2i32(aE != 0)
g:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return d
j:
	L = 0
	goto k
s:
	F = 0
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if aj == F {
		G = F
		goto h
	}
	aF = *(*int32)(unsafe.Add(b, uint32(aj)+4))
	if aF != 13 {
		G = F
		goto h
	}
	aG = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	aH = Fn12437(m, l0, aG)
	b = m.M
	a = m.StepsLeft
	G = aH
h:
	if G != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	aq = Fn5516(m, l0, 8702217)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aq == 0 {
		d = c
		goto a
	}
	J = aq
u:
	aK = *(*int32)(unsafe.Add(b, uint32(J)+36))
	if aK != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	aL = Fn13246(m, J, 8674610)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	d = aL ^ 1
	goto a
m:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	P = int32(*(*uint8)(unsafe.Add(b, _consts[62])))
	if base.B2i32(r == 0)|base.B2i32(r != P) != 0 {
		v = r
		w = P
		goto i
	}
	s = e + 1
	t = 8807641
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if g == 0 {
		v = g
		w = u
		goto i
	}
	Q = 1
	if g == u {
		s = s + Q
		t = t + Q
		goto v
	}
	v = g
	w = u
i:
	if v-w != 0 {
		goto s
	}
	goto n
o:
	S = l0 + 44
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(S)))
	if h == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(b, uint32(h)+8))
	z = 8399238
	A = aw
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[16]))))
	V = 0
	W = int32(*(*int8)(unsafe.Add(b, uint32(A))))
	if base.B2i32(T == V)|base.B2i32(U != W) == V {
		goto y
	}
	if W == U {
		Z = h
		goto p
	}
	S = h + 24
	goto w
y:
	X = 1
	z = z + X
	A = A + X
	goto x
b:
	m.StepsLeft = a
	return 0
q:
	ab = l0 + 44
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(ab)))
	if i == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(b, uint32(i)+8))
	D = 8772414
	E = aC
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[16]))))
	ae = 0
	af = int32(*(*int8)(unsafe.Add(b, uint32(E))))
	if base.B2i32(ac == ae)|base.B2i32(ad != af) == ae {
		goto B
	}
	if af == ad {
		ai = i
		goto r
	}
	ab = i + 24
	goto z
B:
	ag = 1
	D = D + ag
	E = E + ag
	goto A
t:
	ak = l0 + 44
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(ak)))
	if j == 0 {
		d = c
		goto a
	}
	aI = *(*int32)(unsafe.Add(b, uint32(j)+8))
	H = 8702217
	I = aI
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[16]))))
	an = 0
	ao = int32(*(*int8)(unsafe.Add(b, uint32(I))))
	if base.B2i32(al == an)|base.B2i32(am != ao) == an {
		goto E
	}
	if ao == am {
		J = j
		goto u
	}
	ak = j + 24
	goto C
E:
	ap = 1
	H = H + ap
	I = I + ap
	goto D
}
func Fn12922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, r, s, h, t, f, u, g, v, w, x, y, c, z, A int32
	var i, j, k, l, B, C, D, n, E, F, G, H, o, p, q, I int32
	var J int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+56))
	switch base.I32_rotl(r-10, int32(31)) {
	case 0:
		goto g
	case 1:
		goto h
	default:
	case 5, 9:
		goto i
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = 12
	k = i - j
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	C = *(*int32)(unsafe.Add(a, uint32(i-8)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = j
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+51)) = uint8(n)
	m.StepsLeft = b
	return n
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = o - 12
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(o-8)))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = J
	m.StepsLeft = b
	return 1
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+52))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = G
	m.StepsLeft = b
	return 1
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 8313
	m.StepsLeft = b
	return 1
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	m.StepsLeft = b - 1
	Fn12963(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch f - 124 {
	case 0:
		goto j
	case 1:
		goto d
	case 2:
		goto k
	default:
	}
	if f == 62 {
		c = 2
		goto c
	}
	if f != 43 {
		goto d
	}
	c = 3
	goto c
g:
	m.StepsLeft = b - 1
	Fn12963(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	h = Fn12962(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		e = h
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return 0
k:
	c = 4
	goto c
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn13016(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if w != 12 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x != 124 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn12963(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 5
	goto c
}
func Fn12933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, n, o, p, q, r, s, d, t, g, u, v, w, x, y int32
	var z, A, B, e, C, D, E, F, G, H, I, c, J, h, K, i int32
	var j, k, L, N, O, P, Q int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	switch f - 18 {
	case 0:
		goto g
	case 1, 2:
		goto d
	case 3:
		goto h
	default:
	}
	if f != 12 {
		goto i
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if o == 46 {
		goto j
	}
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = L
	N = *(*int32)(unsafe.Add(b, uint32(k)+4))
	*(*int32)(unsafe.Add(b, uint32(j)+16)) = N
	m.StepsLeft = a
	return 1
e:
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	P = *(*int32)(unsafe.Add(b, uint32(O)+52))
	Q = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+160)) = uint8(Q)
	*(*int32)(unsafe.Add(b, uint32(l0)+164)) = P
	m.StepsLeft = a
	return 1
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+164)) = 12
	K = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = 1
	*(*uint8)(unsafe.Add(b, uint32(K)+51)) = uint8(i)
	m.StepsLeft = a
	return i
b:
	switch c {
	case 0:
		h = 1
		goto f
	default:
		goto c
	case 2:
		goto k
	}
l:
	m.StepsLeft = a - 1
	Fn12963(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn12962(m, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(e)+56))
	switch D - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		goto c
	}
h:
	m.StepsLeft = a - 1
	Fn12963(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn12935(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	goto b
g:
	m.StepsLeft = a - 1
	Fn12963(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn12962(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+56))
	switch g - 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	if g == 18 {
		goto l
	}
	goto c
i:
	if f != 4 {
		goto d
	}
	m.StepsLeft = a - 1
	l = Fn12941(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = l
		goto b
	}
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn12963(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn12934(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
	goto b
p:
	m.StepsLeft = a - 1
	w = Fn12940(m, l0, d, 8317)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
	goto b
o:
	m.StepsLeft = a - 1
	u = Fn12936(m, l0, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
	goto b
n:
	m.StepsLeft = a - 1
	H = Fn12939(m, l0, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
	goto b
m:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(E)+4)) = 8318
	m.StepsLeft = a - 1
	F = Fn12938(m, l0, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto b
f:
	m.StepsLeft = a
	return h
k:
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+160)) = uint8(J)
	*(*int32)(unsafe.Add(b, uint32(l0)+164)) = 2
	h = 1
	goto f
}
func Fn13118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn5465(m, g)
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
	v = Fn5468(m, g, l+16, S)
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
	Fn13121(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn13122(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Fn13121(m)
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
	q = Fn5468(m, g, i+16, C)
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
	I = Fn13119(m, l0, c, d, 0, g)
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
	Fn5482(m, e)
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
	Fn12458(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
r:
	m.StepsLeft = b - 1
	Fn5482(m, d)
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
func Fn13274(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, F, c, h, i, G, d, H, I, j, k, J, l, e, K, L int32
	var n, o, N, p, q, f, r, s, O, P, Q, R, t, u, S, v int32
	var w, x, T, U, y, V, W, X, z, A, B, C, D, E, Y int32
	g = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto e
	}
	d = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 6 {
		goto f
	}
	j = 1
	m.StepsLeft = a - 1
	k = Fn708(m, d, j)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k == 0 {
		z = d
		A = j
		goto c
	}
	l = k
g:
	if h == 1 {
		goto h
	}
	e = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if K == 6 {
		goto i
	}
	n = 2
	m.StepsLeft = a - 1
	o = Fn708(m, e, n)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o == 0 {
		z = e
		A = n
		goto c
	}
	p = o
j:
	q = p + 16
k:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = f - 16
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(b, uint32(s)))
	t = l + 16
	u = 0
	m.StepsLeft = a - 1
	S = Fn24003(m, t, u, u)
	b = m.M
	a = m.StepsLeft
	if S != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	y = Fn5462(m, R, 0, t, q)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn13496(m, y, l1, r)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn691(m, B, D, 0, E, C)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
e:
	i = 1
	m.StepsLeft = a - 1
	Fn690(m, i, 2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		B = i
		C = g
		D = g
		E = 0
		goto d
	}
a:
	m.StepsLeft = a
	return
c:
	B = 9
	C = z
	D = A
	E = 4
	goto d
f:
	I = *(*int32)(unsafe.Add(b, uint32(d)))
	l = I
	goto g
h:
	q = 0
	goto k
i:
	L = *(*int32)(unsafe.Add(b, uint32(e)))
	p = L
	goto j
l:
	O = *(*int32)(unsafe.Add(b, uint32(f)+16))
	P = *(*int32)(unsafe.Add(b, uint32(O)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = P
	m.StepsLeft = a - 1
	Fn4521(m, 0, 8829032, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
m:
	v = *(*int32)(unsafe.Add(b, uint32(f-12)))
	if v != 0 {
		goto o
	}
p:
	x = 11277096
q:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(x)+9)))
	m.StepsLeft = a - 1
	Fn12458(m, 5, T)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
o:
	w = *(*int32)(unsafe.Add(b, uint32(v)+4))
	if w != 0 {
		x = w
		goto q
	}
	goto p
n:
	m.StepsLeft = a - 1
	Fn12458(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aC, d, k, e, aD, L, N, l, O, aE, n, P, c, aF, aG, f int32
	var aH, aI, o, p, Q, R, S, q, T, U, V, r, s, W, aJ, X int32
	var g, aK, t, u, Y, Z, aa, v, ab, ac, aL, w, ad, x, y, ae int32
	var aM, af, h, ag, ah, ai, z, A, aj, ak, al, B, am, an, C, D int32
	var ao, ap, aq, E, ar, as, aN, F, G, at, au, av, H, aw, ax, I int32
	var ay, J, K, az, aO, aA, i, aB, aP, aQ, aR, j int32
	aC = *(*int32)(unsafe.Add(b, _consts[45]))
	d = l1 + 16
	if d == 0 {
		goto k
	}
	k = 1
	m.StepsLeft = a - 1
	e = Fn6115(m, d, -1, k)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(e == 0)|base.B2i32(d == e) != 0 {
		n = k
		goto g
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if aD == 58 {
		goto l
	}
	O = e
m:
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	n = base.B2i32(aE&255 != 0)
g:
	P = n
n:
	if P != 0 {
		goto o
	}
	if l0 != 0 {
		goto p
	}
	c = aC
q:
	m.StepsLeft = a - 1
	aF = Fn5431(m, d, l3)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = aF
	f = *(*int32)(unsafe.Add(b, uint32(l3)))
	if f != 0 {
		goto r
	}
s:
	aI = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aI == 36 {
		goto t
	}
u:
	V = 8614254
	if f == V {
		goto v
	}
	if f == 0 {
		goto w
	}
	r = f
	s = V
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if W != aJ {
		goto y
	}
	X = 1
	if W != 0 {
		r = r + X
		s = s + X
		goto x
	}
	g = 1
b:
	if g != 0 {
		goto c
	}
z:
	aK = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if aK != 5 {
		goto i
	}
	t = d
	u = 8488963
	Y = 5
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if Z == aa {
		goto B
	}
	ac = Z - aa
C:
	if ac != 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ah = aL
D:
	ai = 14
	if ah != 29 {
		j = ai
		goto d
	}
	z = c + 16
	A = 8959686
	aj = 29
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if ak == al {
		goto F
	}
	an = ak - al
G:
	if an == 0 {
		goto j
	}
	j = ai
d:
	m.StepsLeft = a
	return j
k:
	P = -1
	goto n
l:
	L = 1
	N = e + L
	m.StepsLeft = a - 1
	l = Fn6115(m, N, -1, L)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(l == 0)|base.B2i32(N == l) != 0 {
		n = k
		goto g
	}
	O = l
	goto m
o:
	m.StepsLeft = a
	return 5
p:
	c = l0
	goto q
h:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 14
r:
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if aH == 0 {
		goto c
	}
	goto s
t:
	o = c + 16
	p = 8730950
	Q = 36
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if R == S {
		goto I
	}
	U = R - S
J:
	if U == 0 {
		goto z
	}
	goto u
I:
	q = 1
	T = Q - q
	if T != 0 {
		o = o + q
		p = p + q
		Q = T
		goto H
	}
	U = 0
	goto J
v:
	g = 1
	goto b
w:
	g = 0
	goto b
y:
	g = 0
	goto b
a:
	aB = 0
	aP = *(*int32)(unsafe.Add(b, uint32(l2)))
	if aP != 0 {
		j = aB
		goto d
	}
	m.StepsLeft = a - 1
	aQ = Fn5074(m, d)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = aQ
	j = aB
	goto d
j:
	C = c + 16
	D = 8959686
	ao = 29
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if ap == aq {
		goto L
	}
	as = ap - aq
M:
	if as != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if aN == 5 {
		goto N
	}
O:
	I = *(*int32)(unsafe.Add(b, uint32(l3)))
	ay = 8488963
	if I == ay {
		goto P
	}
	if I == 0 {
		goto Q
	}
	J = I
	K = ay
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if az != aO {
		goto S
	}
	aA = 1
	if az != 0 {
		J = J + aA
		K = K + aA
		goto R
	}
	i = 1
e:
	if i == 0 {
		goto c
	}
	goto a
T:
	if ag != 29 {
		goto a
	}
	goto j
i:
	w = *(*int32)(unsafe.Add(b, uint32(l3)))
	ad = 8488963
	if w == ad {
		goto U
	}
	if w == 0 {
		goto V
	}
	x = w
	y = ad
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if ae != aM {
		goto X
	}
	af = 1
	if ae != 0 {
		x = x + af
		y = y + af
		goto W
	}
	h = 1
f:
	ag = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h == 0 {
		goto T
	}
	ah = ag
	goto D
B:
	v = 1
	ab = Y - v
	if ab != 0 {
		t = t + v
		u = u + v
		Y = ab
		goto A
	}
	ac = 0
	goto C
U:
	h = 1
	goto f
V:
	h = 0
	goto f
X:
	h = 0
	goto f
F:
	B = 1
	am = aj - B
	if am != 0 {
		z = z + B
		A = A + B
		aj = am
		goto E
	}
	an = 0
	goto G
L:
	E = 1
	ar = ao - E
	if ar != 0 {
		C = C + E
		D = D + E
		ao = ar
		goto K
	}
	as = 0
	goto M
N:
	F = d
	G = 8488963
	at = 5
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	av = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if au == av {
		goto Z
	}
	ax = au - av
aa:
	if ax == 0 {
		goto a
	}
	goto O
Z:
	H = 1
	aw = at - H
	if aw != 0 {
		F = F + H
		G = G + H
		at = aw
		goto Y
	}
	ax = 0
	goto aa
P:
	i = 1
	goto e
Q:
	i = 0
	goto e
S:
	i = 0
	goto e
}
func Fn13568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, f, r, g, s, t, u, v, d, w, x, y, h, i, j, z int32
	var k, e, c, l, A, B, C, D, E, F, n, G, H, o, p int32
	q = m.G0
	f = q - 256
	m.G0 = f
	m.StepsLeft = b - 1
	Fn13566(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.MemoryFill(m, f, int32(1), int32(256))
	g = -65
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	d = Fn5044(m, v, 3, 24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 16
	j = h + i
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = d + i
	e = j
	c = k
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(j+z) {
		goto f
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c - k
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = d
	p = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = f + 256
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[63]))))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(f+s))) = uint8(t)
	g = g + 1
	goto b
d:
	m.StepsLeft = b - 1
	Fn4698(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[45]))
	o = y
	p = 6
	goto g
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+l))))
	if A != 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(l)
	n = c + 1
i:
	e = e + 1
	c = n
	goto e
h:
	B = 37
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>4))+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E&15)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(F)
	n = c + 3
	goto i
}
func Fn13745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var O, P, h, f, b, Q, p, R, i, q, r, j, s, S, t, u int32
	var g, v, w, x, k, d, l, T, y, U, z, A, n, o, B, C int32
	var V, D, E, F, e, G, H, I, J, W, X, K, L, N int32
	_, _, _, _ = Q, R, T, U
	O = *(*int32)(unsafe.Add(c, uint32(l1)+36))
	P = *(*int32)(unsafe.Add(c, uint32(O)))
	h = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = h + 1
	b = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if b == 32 {
		h = f
		goto a
	}
	if base.I32_extend8_s(b) < 0 {
		goto b
	}
	g = f
	v = b
c:
	w = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if w&223 != 0 {
		goto d
	}
	J = g
e:
	m.StepsLeft = a - 1
	W = Fn13659(m, P, v)
	c = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto f
	}
	K = J
	L = 1
	N = W
g:
	*(*int32)(unsafe.Add(c, uint32(l3))) = L
	*(*int32)(unsafe.Add(c, uint32(l2))) = N
	m.StepsLeft = a
	return K
b:
	Q = base.B2i32(uint32(b) < 240)
	if uint32(b) < 240 {
		goto h
	}
	p = 3
i:
	R = base.B2i32(uint32(b) < 224)
	if uint32(b) < 224 {
		goto j
	}
	i = p
k:
	if uint32(b) < 240 {
		goto l
	}
	q = 7
m:
	if uint32(b) < 224 {
		goto n
	}
	r = q
o:
	j = 0
	s = r & b
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(c, uint32(f+j))))
	t = S&63 | s<<6
	u = j + 1
	if i != u {
		j = u
		s = t
		goto p
	}
	g = f + i
	v = t
	goto c
h:
	p = 2
	goto i
j:
	i = 1
	goto k
l:
	q = 15
	goto m
n:
	r = 31
	goto o
d:
	x = g
	k = w
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = k & 255
	l = x + 1
	if base.I32_extend8_s(k) < 0 {
		goto r
	}
	e = l
	G = d
s:
	H = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if H&223 != 0 {
		x = e
		k = H
		goto q
	}
	I = 0
	if G != 0 {
		K = e
		L = I
		N = I
		goto g
	}
	J = e
	goto e
r:
	T = base.B2i32(uint32(d) < 240)
	if uint32(d) < 240 {
		goto t
	}
	y = 7
u:
	U = base.B2i32(uint32(d) < 224)
	if uint32(d) < 224 {
		goto v
	}
	z = y
w:
	if uint32(d) < 240 {
		goto x
	}
	A = 3
y:
	if uint32(d) < 224 {
		goto z
	}
	n = A
A:
	o = l
	B = z & d
	C = n
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	D = V&63 | B<<6
	E = 1
	F = C - E
	if F != 0 {
		o = o + E
		B = D
		C = F
		goto B
	}
	e = l + n
	G = D
	goto s
t:
	y = 15
	goto u
v:
	z = 31
	goto w
x:
	A = 2
	goto y
z:
	n = 1
	goto A
f:
	m.StepsLeft = a
	return 0
}
func Fn13766(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, l, e, n, f, o, g, p, h, q, i, r, j, s, k int32
	var t int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if d != l0+80 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e != l0+872 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+1400)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	if f != l0+1428 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+1412)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1420))
	if g != l0+2220 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h != l0+2760 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i != l0+2792 {
		goto n
	}
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j != l0+2824 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != l0+2856 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto c
d:
	m.StepsLeft = b - 1
	Fn13624(m, c, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn13624(m, c, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto g
h:
	m.StepsLeft = b - 1
	Fn13624(m, c, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = 0
	goto i
j:
	m.StepsLeft = b - 1
	Fn13624(m, c, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1420)) = 0
	goto k
l:
	m.StepsLeft = b - 1
	Fn13624(m, c, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto m
n:
	m.StepsLeft = b - 1
	Fn13624(m, c, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto o
p:
	m.StepsLeft = b - 1
	Fn13624(m, c, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto q
r:
	m.StepsLeft = b - 1
	Fn13624(m, c, k)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto s
}
func Fn13820(m *base.Module, l0 int32) {
	e := m.StepsLeft
	a := m.M
	var h, n, i, o, v, d, w, x, f, j, y, k, z, p, g, A int32
	var B, l, q, r, s, t, u, b, c int32
	h = 128
	n = 16
	i = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if i == 0 {
		b = h
		c = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if o == 0 {
		b = h
		c = n
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	d = i
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if v != w {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if x == 0 {
		goto b
	}
	f = 16
	j = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if y <= j {
		goto d
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = j + k
	z = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	p = 4
	g = z + j<<(uint(p)%32)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	B = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B + k
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(l-p) < 4294967293 {
		goto e
	}
	q = l0 + 400 + l<<3
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+4)))
	t = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if t < s {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = s
	b = l
	c = 312
a:
	*(*int32)(unsafe.Add(a, uint32(l0+c))) = b
	m.StepsLeft = e
	return
h:
	b = h
	c = 16
	goto a
b:
	u = d + 20
	if uint32(u) < uint32(i+o*20) {
		d = u
		goto c
	}
	goto h
d:
	b = 130
	c = f
	goto a
e:
	b = 132
	c = f
	goto a
f:
	b = 138
	c = f
	goto a
g:
	b = 131
	c = f
	goto a
}
func Fn13853(m *base.Module, l0 int32) {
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
	p = Fn13807(m, l0, ac+z, ad, ae)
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
	Fn13728(m, l0+108, 8849, v)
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
func Fn13866(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	k = Fn13680(m, G, 4, H, I, j, d+12)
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
	T = Fn13719(m, c+8)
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
func Fn13919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var R, c, e, b, g, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, w, aP, n, h, x, o, f, y, aQ, p int32
	var i, z, A, aR, B, C, D, E, q, aS, r, j, k, aT, s, t int32
	var F, u, G, H, I, aU, aV, aW, aX, v, J, K int32
	var L, l, N, O, P, Q, aY int64
	_ = aT
	R = m.G0
	c = R - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if e != 0 {
		goto c
	}
	K = 6
d:
	m.G0 = c + 16
	m.StepsLeft = d
	return K
c:
	b = *(*int32)(unsafe.Add(a, uint32(e)+136))
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch g - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + (ak + (al + (am + (an + (ao + (ap + aq))))))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar + (as + (at + (au + (av + (aw + (ax + ay))))))
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az + (aA + (aB + (aC + (aD + (aE + (aF + aG))))))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH + (aI + (aJ + (aK + (aL + (aM + (aN + aO))))))
a:
	if uint32(g) < uint32(l1) {
		goto h
	}
	n = l1
i:
	if n != 0 {
		goto j
	}
k:
	K = 0
	goto d
g:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = X + (Y + (Z + aa))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab + (ac + (ad + ae))
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af + (ag + (ah + ai))
	goto a
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = T + U
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V + W
	goto a
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	goto a
h:
	w = (l1 - g) << 2
	if w != 0 {
		goto l
	}
m:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = aP
	goto i
l:
	base.MemoryFill(m, l2+g<<2, int32(0), w)
	goto m
j:
	h = 0
n:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	x = h << 2
	o = *(*int32)(unsafe.Add(a, uint32(c+x)))
	f = e + 88 + h*12
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if aQ < o {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	v = aX
b:
	*(*int32)(unsafe.Add(a, uint32(l2+x))) = v << 16
	J = h + 1
	if J != n {
		h = J
		goto n
	}
	goto k
o:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 2 <= uint32(p) {
		goto p
	}
q:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+p<<2-4)))
	v = aV
	goto b
p:
	i = 4
r:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	z = i + y
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if o <= A {
		goto s
	}
	I = i + 4
	if p<<2 != I {
		i = I
		goto r
	}
	goto q
s:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = aR + i
	C = 4
	D = *(*int32)(unsafe.Add(a, uint32(B-C)))
	E = *(*int32)(unsafe.Add(a, uint32(z-C)))
	q = o - E
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	r = aS - D
	j = A - E
	k = 0
	L = base.I64_extend_i32_s(j)
	aT = base.B2i32(j < k)
	if j < k {
		goto t
	}
	l = L
u:
	if l == 0 {
		goto v
	}
	N = base.I64_extend_i32_s(r)
	if r < 0 {
		goto w
	}
	O = N
x:
	P = base.I64_extend_i32_s(q)
	if q < 0 {
		goto y
	}
	Q = P
z:
	aY = base.I64_div_u_s(O*Q+int64(uint64(l)>>1), l)
	s = base.I32_wrap_i64(aY)
A:
	t = 0
	F = q>>31 | 1
	if r < t {
		goto B
	}
	u = F
C:
	if j < k {
		goto D
	}
	G = u
E:
	if G < 0 {
		goto F
	}
	H = s
G:
	v = H + D
	goto b
t:
	l = 0 - L
	goto u
v:
	s = 2147483647
	goto A
w:
	O = 0 - N
	goto x
y:
	Q = 0 - P
	goto z
B:
	u = t - F
	goto C
D:
	G = t - u
	goto E
F:
	H = k - s
	goto G
}
func Fn14060(m *base.Module, l0 int32) {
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
	Fn13624(m, c, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	m.StepsLeft = b - 1
	Fn13624(m, c, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	m.StepsLeft = b - 1
	Fn13624(m, c, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	m.StepsLeft = b - 1
	Fn13624(m, c, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	Fn13624(m, c, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	m.StepsLeft = b - 1
	Fn13624(m, c, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+432)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	m.StepsLeft = b - 1
	Fn13624(m, c, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+428)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	m.StepsLeft = b - 1
	Fn13624(m, c, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	m.StepsLeft = b - 1
	Fn13624(m, c, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	m.StepsLeft = b - 1
	Fn13624(m, c, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	m.StepsLeft = b - 1
	Fn13624(m, c, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	m.StepsLeft = b - 1
	Fn13624(m, c, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	m.StepsLeft = b - 1
	Fn13624(m, c, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	m.StepsLeft = b - 1
	Fn13624(m, c, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	m.StepsLeft = b - 1
	Fn13624(m, c, J)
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
	Fn13666(m, d)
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
func Fn14167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, f, j, k, g, l, n, b, d, o, h, p, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, C, D int64
	base.MemoryFill(m, l0, int32(0), int32(1516))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	m.StepsLeft = c - 1
	f = Fn13687(m, i, 8485394, 1)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = c
		return 0
	}
	if f == 0 {
		m.StepsLeft = c
		return 7
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(k)
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+1348)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if l3 == g {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l3)+156))
		b = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 56
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 20
		d = 0
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
		u = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
		o = *(*int32)(unsafe.Add(a, uint32(b)+52))
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
		v = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
		x = *(*int64)(unsafe.Add(a, uint32(b)+44))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h
		p = *(*int32)(unsafe.Add(a, uint32(l2)+40))
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = q
		if l6 == h {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(l3)+156))
			s = *(*int32)(unsafe.Add(a, uint32(r)+36))
			*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s
		}
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	y = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = y
	z = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = z
	A = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = A
	B = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+1472)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+1356)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+1476)) = l8
	*(*int32)(unsafe.Add(a, uint32(l0)+1468)) = l5
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+1352)) = t
	C = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(l0)+1480)) = C
	D = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(l0)+1488)) = D
	m.StepsLeft = c
	return 0
}
func Fn14408(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var c, h, w, g, b, x, y, e, n, o, i, z, p, A, q, r int32
	var j, B, C, f, s, k, t, D, E, u, l, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(l1) < uint32(c) {
		goto c
	}
d:
	m.StepsLeft = d
	return -1
c:
	h = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = l1
	b = w + l1<<(uint(h)%32)
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	e = 8
	n = x | y<<(uint(e)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n
	o = b + c<<(uint(h)%32)
	i = 16
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o+i))))
	p = 17
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	q = z<<(uint(e)%32) | A
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<2+i))))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = base.I32_extend16_s(r<<(uint(e)%32) | int32(uint32(r)>>(uint(e)%32)))
	j = b + c*6
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j+i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j+p))))
	f = B<<(uint(e)%32) | C
	s = 65535
	if base.B2i32(q != s)|base.B2i32(uint32(g) < uint32(c-h))|base.B2i32(n != s) != 0 {
		goto a
	}
	k = 0
	if f == k {
		l = k
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(t)+524))
	E = *(*int32)(unsafe.Add(a, uint32(t)+528))
	if uint32(f+j+18) <= uint32(D+E) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	l = k
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l
	m.StepsLeft = d
	return 0
f:
	v = g + 1
	if c != v {
		g = v
		b = b + 2
		goto e
	}
	goto d
a:
	if f == 65535 {
		goto f
	}
	if f != 0 {
		goto g
	}
	u = 0
h:
	l = u
	goto b
g:
	u = b + c*6 + f + 16
	goto h
}
func Fn14536(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn14590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, k, d, l, n, o, h, p, q, i, r, s, t, u, v int32
	var j, w, e, f, x, y, z, A, B int32
	c = l3
	g = 0
	k = m.G0
	d = k - 768
	m.G0 = d
	if base.B2i32(l0 == g)|base.B2i32(l1 == g) != 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if l == 3 {
		goto e
	}
	if 256 < uint32(c) {
		goto f
	}
g:
	if c != 0 {
		goto h
	}
	h = 1
i:
	if h != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn14572(m, l0, 8666405)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 768
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn14574(m, l0, 8631809)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	if 0 <= c {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn14572(m, l0, 8631809)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if c <= int32(1)<<(uint(n)%32) {
		goto g
	}
	goto m
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn14677(m, l0, l1, 4096, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn14566(m, l0, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = 0
	m.StepsLeft = b - 1
	u = Fn14567(m, l0, 768)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = u
	m.StepsLeft = b - 1
	j = Fn14567(m, l0, 768)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(l0)+424)) = uint16(c)
	if c == 0 {
		goto d
	}
	e = c * 3
	f = 0
	x = base.B2i32(e == f)
	if x == f {
		goto n
	}
o:
	if e == f {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	base.MemoryCopy(m, y, d, e)
d:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = z | 4096
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A | 8
	goto b
p:
	i = c * 3
	if i == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l2, i)
	goto c
h:
	h = l2
	goto i
j:
	if c != 0 {
		goto p
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+744)))
	if p&1 != 0 {
		goto c
	}
	goto k
n:
	base.MemoryCopy(m, j, d, e)
	goto o
}
func Fn14627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, e, g, d, h, w, i, j, x, k, y, z, l, n, o int32
	var A, p, q, B, r, C, s, D, t, u, E, F, G, H, f, I int32
	v = m.G0
	c = v - 1024
	m.G0 = c
	if l1 != 0 {
		goto h
	}
i:
	if l2 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	if l&2048 != 0 {
		goto c
	}
	p = l
	q = 0
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+832)) = 129
	m.StepsLeft = a - 1
	Fn14620(m, l0, c, 4)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = 768
	if p&r == r {
		goto d
	}
	s = q
k:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	u = 16711935
	if D == base.I32_rotr(t&u, int32(8))|base.I32_rotr(t, int32(24))&u {
		f = 0
		goto b
	}
	if s != 0 {
		goto l
	}
e:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+221)))
	if F&2 == 0 {
		goto f
	}
m:
	m.StepsLeft = a - 1
	Fn14578(m, l0, 8534718)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = l1
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = 1024
	if uint32(g) <= uint32(e) {
		goto o
	}
	d = e
p:
	h = e - d
	if l0 != 0 {
		goto q
	}
r:
	if h != 0 {
		e = h
		goto n
	}
	goto i
o:
	d = g
	goto p
q:
	m.StepsLeft = a - 1
	Fn14620(m, l0, c, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	j = 768
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if x&32 != 0 {
		goto s
	}
	k = base.B2i32(i&2048 == 0)
t:
	if k == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	m.StepsLeft = a - 1
	z = Fn2139(m, y, c, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+416)) = z
g:
	goto r
a:
	m.StepsLeft = a
	return 0
s:
	k = base.B2i32(i&j != j)
	goto t
b:
	m.G0 = c + 1024
	m.StepsLeft = a
	return f
d:
	f = 0
	goto b
u:
	*(*int32)(unsafe.Add(b, uint32(l0)+832)) = 129
	m.StepsLeft = a - 1
	Fn14620(m, l0, c, 4)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n&2048 == 0 {
		s = o
		goto k
	}
	goto d
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	o = 1
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if A&32 == 0 {
		goto u
	}
	p = n
	q = o
	goto j
f:
	m.StepsLeft = a - 1
	Fn14579(m, l0, 8534718)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 1
	goto b
v:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+221)))
	if G&4 == 0 {
		goto m
	}
	goto f
l:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if E&32 == 0 {
		goto v
	}
	goto e
	goto e
}
func Fn14805(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var j, t, d, k, u, g, l, n, v, w, o, e, h, x, p, y int32
	var z, A, B, C, f, D, E, q, c, F, r, i, G, s, H, I int32
	var J, K, L, N, O int32
	j = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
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
			n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[72])))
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
					z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[72])))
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
func Fn14951(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aq, g, ar, I, as, k, d, at, au, l, av, J, K, z, A int32
	var L, N, aw, ax, O, n, P, o, Q, ay, B, R, az, C, aA, S int32
	var T, aB, aC, p, q, r, s, t, aD, aE, U, aF, c, V, aG, u int32
	var aH, aI, W, X, Y, D, v, w, Z, aJ, aK, aa, aL, x, aM, ab int32
	var aN, ac, ad, y, E, ae, aO, af, aP, ag, aQ, aR, ah, aS, h, ai int32
	var aT, F, aj, ak, aU, aV, al, i, G, aW, am, aX, aY, aZ, a0, a1 int32
	var j, a2, a3, an, e, a4, ao, H, a5, ap, a6, a7, a8, a9, ba, bb int32
	var bc int32
	f = 0
	aq = m.G0
	g = aq - 16
	m.G0 = g
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar != 2 {
		goto j
	}
	k = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[73]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 8 {
		goto k
	}
	B = d
l:
	R = 1
	if B == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(B)+4))
	p = R
	q = k
	r = 0
	s = az + 16
	t = 3
a:
	m.StepsLeft = b - 1
	Fn691(m, t, p, s, r, q)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
f:
	m.G0 = g + 16
	m.StepsLeft = b
	return
g:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	c = *(*int32)(unsafe.Add(a, uint32(aF-40)))
	switch U - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	m.StepsLeft = b - 1
	Fn698(m, 2, 8863951, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto f
q:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = aE
	goto g
j:
	I = 2
	m.StepsLeft = b - 1
	Fn690(m, I, I)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		p = 0
		q = f
		r = f
		s = f
		t = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	C = l0 - -64
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aA == 4 {
		goto r
	}
	T = 2
	m.StepsLeft = b - 1
	aB = Fn715(m, C, g+12, T)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB != 0 {
		goto q
	}
	p = T
	q = C
	r = 0
	s = f
	t = 9
	goto a
k:
	if d == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if l == d {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if av&1 != 0 {
		goto s
	}
	O = l
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = base.B2i32(n == d)
	if n == d {
		o = P
		goto d
	}
	if n != 0 {
		O = n
		goto t
	}
	o = P
d:
	Q = o
u:
	if Q != 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, _consts[73]))
	B = ay
	goto l
s:
	J = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if J == 0 {
		goto v
	}
	K = J + 1
	z = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = K - 1
	L = 0
	N = base.B2i32(A != L)
	if A == L {
		o = N
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+288))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+z)))
	if ax != d {
		K = A
		z = z + 4
		goto w
	}
	o = N
	goto d
v:
	Q = 0
	goto u
m:
	p = R
	q = k
	r = 18
	s = f
	t = 9
	goto a
r:
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	U = S
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto f
o:
	ah = 0
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	if aS != 0 {
		goto x
	}
	j = ah
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = base.I32_div_s(a2, int32(2))
	if a3 <= j {
		goto h
	}
	an = (j ^ -1) << 2
	e = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e < a4 {
		goto A
	}
	j = j + 1
	goto y
p:
	m.StepsLeft = b - 1
	Fn14805(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn14806(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
n:
	V = 0
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	if aG != 0 {
		goto B
	}
	x = V
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aM <= x {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(aN+x<<2)))
	ad = ab
	y = 0
	E = ab - 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y < ad>>1 {
		goto E
	}
	x = x + 1
	goto C
i:
	goto e
B:
	u = V
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH <= u {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	W = 2
	X = *(*int32)(unsafe.Add(a, uint32(aI+u<<(uint(W)%32))))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = 0
	v = X
	w = X + Y<<(uint(W)%32) - 4
	Z = Y
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(D < Z>>1) {
		u = u + 1
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	aa = 4
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = D + 1
	v = v + aa
	w = w - aa
	Z = aL
	goto G
E:
	ae = y + ac
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = E + ac
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aO)
	ag = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = aQ
	y = y + ag
	E = E - ag
	goto D
h:
	goto e
x:
	h = ah
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = base.I32_div_s(ai, int32(2))
	if aT <= h {
		goto h
	}
	F = 2
	aj = (h ^ -1) << (uint(F) % 32)
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	aU = *(*int32)(unsafe.Add(a, uint32(aj+(ak+ai<<(uint(F)%32)))))
	aV = *(*int32)(unsafe.Add(a, uint32(ak+h<<(uint(F)%32))))
	al = 0
	i = al
	G = al
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(G < aW) {
		h = h + 1
		goto H
	}
	am = i + aV
	aX = *(*int32)(unsafe.Add(a, uint32(am)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+aZ<<2+aj)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+i)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a1
	*(*int32)(unsafe.Add(a, uint32(i+aU))) = aX
	i = i + 4
	G = G + 1
	goto I
A:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	H = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(ao+j<<(uint(H)%32))))
	ap = a5 + e
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(ao+a7<<(uint(H)%32)+an)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+e))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(ba+bb<<(uint(H)%32)+an)))
	*(*uint8)(unsafe.Add(a, uint32(bc+e))) = uint8(a6)
	e = e + 1
	goto z
}
func Fn14961(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, P, c, w, x, y, Q, z, f, d, R, S, g, T, A, B int32
	var q, r, C, D, U, V, E, h, F, i, G, W, s, H, t, X int32
	var I, J, Y, Z, aa, j, k, l, n, o, ab, ac, p, ad, u, K int32
	var v, L, ae, af, N, O int32
	e = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	w = 3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-w) <= 4294967293 {
		goto f
	}
	f = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[73]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 8 {
		goto g
	}
	s = d
h:
	H = 1
	if s != 0 {
		goto i
	}
	j = H
	k = 9
	l = f
	n = e
	o = 18
a:
	m.StepsLeft = b - 1
	Fn691(m, k, j, n, o, l)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(ad-40)))
	if p == -1 {
		goto k
	}
	v = p
l:
	if base.B2i32(u == 0)|base.B2i32(30 < uint32(v)) != 0 {
		goto m
	}
	L = v << 2
	ae = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[75]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[77]))) = af
	N = 1
n:
	if N != 0 {
		goto o
	}
	O = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto j
q:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = ac
	goto b
f:
	y = 1
	m.StepsLeft = b - 1
	Fn690(m, y, 2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		z = 0
		j = z
		k = y
		l = e
		n = e
		o = z
		goto a
	}
e:
	m.StepsLeft = b
	return
i:
	aa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = H
	k = 3
	l = f
	n = aa + 16
	o = 0
	goto a
c:
	if x == 1 {
		goto r
	}
	t = l0 - -64
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if X == 4 {
		goto s
	}
	J = 2
	m.StepsLeft = b - 1
	Y = Fn715(m, t, c+12, J)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	if Y != 0 {
		goto q
	}
	j = J
	k = 9
	l = t
	n = e
	o = 0
	goto a
g:
	if d == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if g == d {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if T&1 != 0 {
		goto t
	}
	E = g
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(h == d)
	if h == d {
		i = F
		goto d
	}
	if h != 0 {
		E = h
		goto u
	}
	i = F
d:
	G = i
v:
	if G != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[73]))
	s = W
	goto h
t:
	A = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if A == 0 {
		goto w
	}
	B = A + 1
	q = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = B - 1
	C = 0
	D = base.B2i32(r != C)
	if r == C {
		i = D
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+288))
	V = *(*int32)(unsafe.Add(a, uint32(U+q)))
	if V != d {
		B = r
		q = q + 4
		goto x
	}
	i = D
	goto d
w:
	G = 0
	goto v
r:
	p = 3
	goto b
s:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	p = I
	goto b
k:
	K = 3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	v = K
	goto l
m:
	N = 0
	goto n
o:
	O = 3
	goto p
}
func Fn15021(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	d := m.M
	var a, x, n, b, y, z, A, B, C, D, E, F, o, G, H, p int32
	var I, J, q, K, L, N, O, P, Q, r, R, S, e, f, s, t int32
	var u, v, T, w, U, V, W, g, h, i, j, k, X, l, Y, Z int32
	var aa int32
	a = 0
	x = 3
	n = l1 - x
	if l1 < x {
		r = l0
		R = l1
		S = n
		e = a
		f = a
		s = a
		t = a
		u = a
		v = a
	} else {
		b = l0
		y = a
		z = a
		A = a
		B = a
		C = l1
		D = a
		E = a
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			F = *(*int32)(unsafe.Add(d, uint32(b+8)))
			o = F + D
			G = E + base.B2i32(uint32(o) < uint32(F))
			H = *(*int32)(unsafe.Add(d, uint32(b+4)))
			p = H + y
			I = z + base.B2i32(uint32(p) < uint32(H))
			J = *(*int32)(unsafe.Add(d, uint32(b)))
			q = J + A
			K = B + base.B2i32(uint32(q) < uint32(J))
			L = C - 3
			if 2 < uint32(L) {
				b = b + 12
				y = p
				z = I
				A = q
				B = K
				C = L
				D = o
				E = G
				continue
			}
			break
			break
		}
		N = 3
		O = base.I32_div_u_s(n, N)
		P = O * N
		Q = 12
		r = l0 + O*Q + Q
		R = n - P
		S = l1 - P - 6
		e = p
		f = I
		s = q
		t = K
		u = o
		v = G
	}
	if R == 0 {
		g = e
		h = f
		i = s
		j = t
	} else {
		T = *(*int32)(unsafe.Add(d, uint32(r)))
		w = T + s
		U = t + base.B2i32(uint32(w) < uint32(T))
		if S == -2 {
			g = e
			h = f
			i = w
			j = U
		} else {
			V = *(*int32)(unsafe.Add(d, uint32(r)+4))
			W = V + e
			g = W
			h = f + base.B2i32(uint32(W) < uint32(V))
			i = w
			j = U
		}
	}
	k = 16
	X = 16711680
	l = 8
	Y = 24
	Z = 16777215
	aa = 16776960
	m.StepsLeft = c
	return u<<(uint(k)%32)&X + int32(uint32(u)>>(uint(l)%32)) + int32(uint32(v)>>(uint(Y)%32)) + v&Z + int32(uint32(g)>>(uint(k)%32)) + int32(uint32(i)>>(uint(Y)%32)) + i&Z + g<<(uint(l)%32)&aa + int32(uint32(h)>>(uint(l)%32)) + h<<(uint(k)%32)&X + int32(uint32(j)>>(uint(k)%32)) + j<<(uint(l)%32)&aa
}
func Fn15152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	y = Fn14981(m, t, e)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	m.StepsLeft = c - 1
	A = Fn14981(m, t, e)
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
	Fn15151(m, b+20, v, g, l1, l2)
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
	Fn14975(m, l0, b+8)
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
	Fn14978(m, l0, b+8, l2)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = c - 1
	Fn14979(m, l0, v, l2)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = c - 1
	Fn14982(m, w)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn15234(m *base.Module, l0 int32, l1 int32) {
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
	O = Fn15223(m, e, c+12, 1)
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
	Q = *(*int32)(unsafe.Add(b, _consts[17]))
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
		y = 8615200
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
	Fn697(m, 1, 8594966, c)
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
	Fn15212(m, l1, c+8)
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
	Fn15088(m, l, f, 1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ah = Fn15163(m, l, 9672, 9673)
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
	y = 8660671
	goto d
k:
	h = 8674610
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
	p = 11428144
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
	Fn15044(m, l, d)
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
func Fn15256(m *base.Module, l0 int32, l1 int32) {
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
	F = Fn15223(m, d, c+92, j)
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
	P = Fn15223(m, e, c+88, l)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[17]))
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
	W = Fn686(m, n)
	a = m.M
	b = m.StepsLeft
	i = W
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn697(m, 2, 8594966, c)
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
	Fn15212(m, z, c+76)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = c + 40
	m.StepsLeft = b - 1
	Fn15212(m, A, c+80)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	B = c + 24
	m.StepsLeft = b - 1
	Fn15212(m, B, c+84)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	m.StepsLeft = b - 1
	Fn747(m, l1, 8652248, 1, z)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn747(m, l1, 8524199, 1, A)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn747(m, l1, 8464148, 1, B)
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
	Fn15151(m, ah, ai, aj, ak, al)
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
	H = *(*int32)(unsafe.Add(a, _consts[17]))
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
	N = Fn686(m, k)
	a = m.M
	b = m.StepsLeft
	h = N
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn697(m, 1, 8594966, c+16)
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
	t = 8660671
	goto f
r:
	h = 8674610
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
	x = 8660671
	goto e
l:
	i = 8674610
	goto c
n:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	i = V + 16
	goto c
}
func Fn15436(m *base.Module, l0 int32, l1 int32) {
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
	Fn15430(m, l1, 11517376, s-r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15430(m, l1, c+6, 10)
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
func Fn15562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	x = Fn15562(m, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	B = Fn15562(m, l0, z, A, l3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15975(m, d)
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
	r = Fn23713(m, l1)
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
	E = Fn15557(m, l0, c+f+1, 0, l3)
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
func Fn15711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ag = Fn23713(m, c)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Q = Fn23713(m, e)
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
	X = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if base.B2i32(w == 0)|base.B2i32(w != X) != 0 {
		A = w
		B = X
		goto f
	}
	x = e + 1
	y = 11521163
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
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if base.B2i32(C == 0)|base.B2i32(C != Z) != 0 {
		G = C
		H = Z
		goto g
	}
	D = c + 1
	E = 11521163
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
func Fn15760(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn15802(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, C, l, b, D, E, n, o, p, q, F, G, r, s, t, u int32
	var v, H, I, w, x, y, j, k, z, c, d, e, f, g, h int32
	var A, B int64
	i = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < C {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l & 268435455
	switch int32(uint32(l)>>28) - 2 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return
b:
	c = 0
	d = c
	e = c
	f = c
	g = c
	h = i
	goto a
g:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	w = 2
	x = I + b<<(uint(w)%32)
	y = x + w
	j = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	k = 1
	z = 0
	d = z
	e = j
	f = y
	g = z
	h = y + j<<(uint(k)%32) + (j^-1)&k<<(uint(k)%32)
	goto a
e:
	if b == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	r = 2
	s = G + b<<(uint(r)%32)
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	v = 0
	d = t
	e = u
	f = v
	g = v
	h = t + u<<(uint(r)%32)
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	n = 1
	o = E + b<<(uint(n)%32)
	p = o + 2
	q = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	d = 0
	e = q
	f = p
	g = p + q<<(uint(n)%32)
	h = i
	goto a
d:
	if b != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn15934(m *base.Module, l0 int32, l1 int32) int32 {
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
	V = Fn15531(m, N)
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
	aN = Fn15531(m, X)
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
	Fn15495(m, L)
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
	Fn15495(m, r)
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
func Fn16107(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, z, A, B, C, n, D, i, E, o, p, j, c, k, l int32
	var q, d, g, e, f, h, r, s, F, G, H, I, t, J, u, v int32
	var w, K int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x|y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if z&1 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	B = Fn16110(m, l0, A+l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		goto a
	}
	n = 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = D
	j = n
	c = E
	k = 0
	l = n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = 2
	d = p
	g = j
	e = k
	f = o + k<<(uint(q)%32)
	h = l1 + j<<(uint(q)%32)
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c < d {
		goto f
	}
	if d < c {
		goto g
	}
	if c != 1114112 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = H
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if t == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15495(m, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	K = *(*int32)(unsafe.Add(a, uint32(i+l<<2)))
	p = u
	j = v
	c = K
	k = w
	l = l + 1
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	u = d
	v = g
	w = e + 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	r = 4
	s = 1
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	d = F
	g = g + s
	e = e + s
	f = f + r
	h = h + r
	goto e
h:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	u = G
	v = g + 1
	w = e
	goto c
}
func Fn16229(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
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
	aY = Fn15564(m, c+216, f, c+212)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a0 = Fn15607(m, f)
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
	Fn15941(m, l1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
N:
	m.StepsLeft = b - 1
	Fn15975(m, c+216)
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
	Fn15941(m, l1)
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
	Fn15957(m, F, a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a6 = Fn15945(m, l1, F)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn15938(m, F)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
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
	aO = Fn15564(m, ak, e, al)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aQ = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aS = Fn15561(m, ak, 64, al)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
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
func Fn16704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, l, v, b, n, o, h, p, f, q, c, r, s, i int32
	var t, g, u, d int32
	e = l1
	if e < 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0)+24)))
	if 0 <= v {
		c = l
		goto b
	}
	b = l
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b <= n {
		goto f
	}
	o = 1
	h = b - o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(p+h<<(uint(o)%32)))))
	if base.B2i32(f&64512 != 56320)|base.B2i32(h <= n) != 0 {
		d = f
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p+b<<1-4))))
	if q&64512 != 55296 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - 2
	return f + q<<10 - 56613888
a:
	return d
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r <= c {
		goto g
	}
	s = 1
	i = c + s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(t+c<<(uint(s)%32)))))
	if base.B2i32(i == r)|base.B2i32(g&64512 != 55296) != 0 {
		d = g
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t+i<<1))))
	if u&64512 != 56320 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 2
	d = g<<10 + u - 56613888
	goto a
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(e)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	b = j
	goto e
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(e)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	c = k
	goto b
f:
	return -1
g:
	return -1
}
func Fn17093(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(b, uint32(l0))) = 11519572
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
	J = Fn15618(m, l0, e)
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
	X = Fn15588(m, l0, c+14, 0, 1)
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
	T = Fn15588(m, l0, 43715170, 0, -1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 43715170
	i = g
	goto c
f:
	if g == 2 {
		goto v
	}
	m.StepsLeft = a - 1
	R = Fn15618(m, l0, e)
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
	F = Fn15588(m, l0, c+10, 0, 1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn15618(m, l0, e)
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
	N = Fn15588(m, l0, c+12, u, 1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn15618(m, l0, e)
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
func Fn17141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	F = Fn17140(m, l0, b, 0)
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
func Fn17174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43437708
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 11519572
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 43716248
	m.StepsLeft = b - 1
	l = Fn15743(m, l0+112, l2)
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
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 10034
	if l1 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	g = Fn15493(m, 64)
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
	Fn15753(m, l, g, l2)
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
	x = Fn15606(m, h)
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
	Fn15753(m, l, x, l2)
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
	D = 43716034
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 43716034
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 11519572
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 43716034
	af = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	m.StepsLeft = b - 1
	Fn15646(m, g, c+8)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn17222(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	A = Fn15601(m, l0, z+388)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11519572
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 43717004
	D = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	m.StepsLeft = b - 1
	Fn15646(m, l0, c+8)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11519572
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 43717004
	C = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b - 1
	Fn15646(m, l0, c)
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
	Fn17041(m, l0, l1+40, t, c+20)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = b - 1
	Fn17040(m, l0, l1+40)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	Fn17223(m, l0, l1, c+20)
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
	p = Fn15601(m, l0, o+772)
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
	l = Fn15601(m, l0, k+196)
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
	i = Fn15601(m, l0, h+1796)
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
	f = Fn15601(m, l0, e+452)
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
func Fn17539(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, l, b, g, e, n, o, p, h, d, q, r, s, t, u, i int32
	var v, j, w, k, x, y, z, A int32
	var B, C, D, E, F, G int64
	f = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if l0 == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 10961 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 10962 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	i = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if i != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != l0+108 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if x != 0 {
		goto l
	}
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if z != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn15495(m, l0)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
d:
	B = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	C = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = c - 1
	m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, o, b, e, e, 4, b+28)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto e
	}
a:
	m.StepsLeft = c
	return
f:
	E = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	F = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, r, b, d, d, d, 4, b+28)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = c - 1
	m.T0[i].(func(*base.Module, int32))(m, l0)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = c - 1
	Fn15495(m, j)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = c - 1
	Fn17668(m, k)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17816(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(b, uint32(l0)+300)) = 43743740
	m.StepsLeft = a - 1
	Fn15975(m, l0+1084)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn15607(m, l0+1020)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn15607(m, l0+956)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn15607(m, l0+892)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn15607(m, l0+828)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn15607(m, l0+764)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn15607(m, l0+700)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn15607(m, l0+636)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn15607(m, l0+572)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn15607(m, l0+508)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn15607(m, l0+444)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn15607(m, l0+376)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn15607(m, l0+312)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+228)) = 43742792
	m.StepsLeft = a - 1
	T = Fn15607(m, l0+232)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+156)) = 43742792
	m.StepsLeft = a - 1
	V = Fn15607(m, l0+160)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 43742792
	m.StepsLeft = a - 1
	X = Fn15607(m, l0+84)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 43742792
	m.StepsLeft = a - 1
	Z = Fn15607(m, l0+8)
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
	Fn15495(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17853(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[87]))))
	if y&1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17847(m, l0, base.I32_wrap_i64(l1), base.I32_wrap_i64(int64(uint64(l1)>>63)), l2)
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
	Fn15590(m, l2)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 43715468
	m.StepsLeft = b - 1
	A = Fn17043(m, c+12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = j
	*(*uint8)(unsafe.Add(a, uint32(d)+148)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c + 160
	*(*uint8)(unsafe.Add(a, uint32(d)+136)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d))) = 43715612
	e = c + 296
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(e))) = 43711492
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
	*(*int32)(unsafe.Add(a, uint32(k))) = 43712032
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 9059171
	m.StepsLeft = b - 1
	Fn16933(m, e, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	q = c + 380
	m.StepsLeft = b - 1
	Fn17470(m, D+752, d, q)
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
	H = Fn17141(m, d, l3, q)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 43741820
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
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 11519624
	m.StepsLeft = b - 1
	L = Fn17138(m, d, c+384, c+380)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn17150(m, d)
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
func Fn17854(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, t, l, u, v, w, x, y, j, d, k, i, z, n, A int32
	var B, C, D, o, E, F, G, e, p, f, q, g, H, r, I, J int32
	var K, L, N int32
	var h int64
	_, _, _ = y, J, L
	s = m.G0
	b = s - 384
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < t {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if l == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if base.B2i32(v != -1)|base.B2i32(4294967294 < uint64(l1+2147483647)) != 0 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[87]))))
	if w&1 == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn17847(m, l0, base.I32_wrap_i64(l1), base.I32_wrap_i64(int64(uint64(l1)>>63)), l2)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.G0 = b + 384
	m.StepsLeft = c
	return l2
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = c - 1
	Fn15590(m, l2)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 43715468
	m.StepsLeft = c - 1
	y = Fn17043(m, b+4)
	a = m.M
	c = m.StepsLeft
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 152
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = 43715612
	d = b + 288
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d))) = 43711492
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(k)
	i = b + 352
	z = 16
	*(*uint8)(unsafe.Add(a, uint32(i)+10)) = uint8(z)
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i))) = 43712032
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9059171
	m.StepsLeft = c - 1
	Fn16933(m, d, l1)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	m.StepsLeft = c - 1
	Fn17470(m, B+752, b, l4)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < D {
		goto b
	}
	o = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	m.StepsLeft = c - 1
	F = Fn17141(m, b, l3, l4)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o < 0 {
		goto f
	}
	e = o >> 5
g:
	p = 0
	if base.B2i32(e == p)|base.B2i32(F == p) != 0 {
		goto b
	}
	f = b + 368
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = 43741820
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if H == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if r == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e + r
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I + e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 11519624
	m.StepsLeft = c - 1
	J = Fn17138(m, b, b+368, l4)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	L = Fn17150(m, b)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
f:
	e = E
	goto g
}
func Fn18026(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, A, B, k, C, l, D, n, h, E, i, o, p, F, q, G int32
	var H, r, I, j, J, K, s, L, t, g, u, e, N, f, O, v int32
	var P, Q, w, R, S, x, T, U, y, V, W, z, b int32
	c = 0
	if l0 == l1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if A != B {
		b = c
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if k&1 != 0 {
		goto d
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if l&1 != 0 {
		b = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = base.I32_extend16_s(k)
	if n < 0 {
		goto e
	}
	h = n >> 5
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = base.I32_extend16_s(l)
	if i < 0 {
		goto g
	}
	o = i >> 5
h:
	if h != o {
		b = c
		goto a
	}
	p = l0 + 8
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if i&2 != 0 {
		goto i
	}
	q = F
j:
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if H&2 != 0 {
		goto k
	}
	r = G
l:
	m.StepsLeft = d - 1
	I = Fn23700(m, r, q, h<<1)
	a = m.M
	d = m.StepsLeft
	if base.B2i32(I == 0) == 0 {
		b = c
		goto a
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if j != J {
		b = c
		goto a
	}
	if j <= 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	s = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	g = 0
	u = j
n:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if s != t {
		goto o
	}
c:
	z = u - 1
	if z != 0 {
		g = g + 16
		u = z
		goto n
	}
b:
	b = 1
a:
	m.StepsLeft = d
	return b
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if C&1 != 0 {
		goto m
	}
	b = c
	goto a
e:
	h = D
	goto f
g:
	o = E
	goto h
i:
	q = l1 + 14
	goto j
k:
	r = l0 + 14
	goto l
o:
	e = g + t
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	f = g + s
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if N != O {
		b = c
		goto a
	}
	v = 4
	P = *(*int32)(unsafe.Add(a, uint32(e+v)))
	Q = *(*int32)(unsafe.Add(a, uint32(f+v)))
	if P != Q {
		b = c
		goto a
	}
	w = 8
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e+w))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(f+w))))
	if R != S {
		b = c
		goto a
	}
	x = 10
	T = int32(*(*uint16)(unsafe.Add(a, uint32(e+x))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f+x))))
	if T != U {
		b = c
		goto a
	}
	y = 12
	V = *(*int32)(unsafe.Add(a, uint32(e+y)))
	W = *(*int32)(unsafe.Add(a, uint32(f+y)))
	if V != W {
		b = c
		goto a
	}
	goto c
	goto c
}
func Fn18141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, i, j, p, k, q, r, s int64
	var c, A, B, C, D, t, u, d, E, e, f, g, F, v, G, w int32
	var H, x, I, y, l, n, J, z, K, L int32
	o = 0
	m.StepsLeft = b - 1
	c = Fn18127(m, l0, l1, l3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < B {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+52))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	m.StepsLeft = b - 1
	h = m.T0[D].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	u = base.I32_wrap_i64(h)
	m.StepsLeft = b - 1
	d = Fn15493(m, u<<1+2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	i = base.I64_extend32_s(h)
	if i <= 0 {
		goto c
	}
	j = h & 3
	if 4 <= uint64(i) {
		goto e
	}
	q = o
f:
	y = base.I32_wrap_i64(q) << 1
	l = y + d
	n = t + y
	r = j
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(J)
	z = 2
	s = r - 1
	if s != 0 {
		l = l + z
		n = n + z
		r = s
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	K = 0
	*(*uint16)(unsafe.Add(a, uint32(d+u<<1))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L | 32
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return c
e:
	e = 0
	p = o
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = d + e
	g = e + t
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(F)
	v = 2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(g+v))))
	*(*uint16)(unsafe.Add(a, uint32(f+v))) = uint16(G)
	w = 4
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g+w))))
	*(*uint16)(unsafe.Add(a, uint32(f+w))) = uint16(H)
	x = 6
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+x))))
	*(*uint16)(unsafe.Add(a, uint32(f+x))) = uint16(I)
	k = p + 4
	if i-j != k {
		e = e + 8
		p = k
		goto h
	}
	if j == 0 {
		goto c
	}
	q = k
	goto f
}
func Fn18283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, A, B, d, C, e, f, p, q, r, c, g, D, h, j, E int32
	var F, s, G, H, t, I, J, u, K, k, v, w, l, n, x, L int32
	var N, y, z, i int32
	o = 0
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o < A {
		i = o
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	d = *(*int32)(unsafe.Add(a, uint32(B)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	e = *(*int32)(unsafe.Add(a, uint32(d+C<<2)))
	if l2 < e {
		goto b
	}
	f = e
c:
	if f <= 0 {
		i = e
		goto a
	}
	p = f & 3
	q = 0
	if 4 <= uint32(f) {
		goto d
	}
	v = q
e:
	w = v << 2
	l = w + d + 4
	n = l1 + w
	x = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	N = *(*int32)(unsafe.Add(a, uint32(l+L<<2)))
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	y = 4
	z = x - 1
	if z != 0 {
		l = l + y
		n = n + y
		x = z
		goto f
	}
	i = e
a:
	m.StepsLeft = b
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	f = l2
	goto c
d:
	r = q
	c = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = l1 + c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	h = 2
	j = 4
	E = *(*int32)(unsafe.Add(a, uint32(d+(c+D<<(uint(h)%32))+j)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	s = 8
	G = *(*int32)(unsafe.Add(a, uint32(d+(c+F<<(uint(h)%32))+s)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	t = 12
	I = *(*int32)(unsafe.Add(a, uint32(d+(c+H<<(uint(h)%32))+t)))
	*(*int32)(unsafe.Add(a, uint32(g+s))) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	u = 16
	K = *(*int32)(unsafe.Add(a, uint32(d+(c+J<<(uint(h)%32))+u)))
	*(*int32)(unsafe.Add(a, uint32(g+t))) = K
	k = r + j
	if f&2147483644 != k {
		r = k
		c = c + u
		goto g
	}
	if p == 0 {
		i = e
		goto a
	}
	v = k
	goto e
}
func Fn18419(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	b := m.M
	var H, t, u, d, k, v, c, e, w, g, l, x, y, n, o, z int32
	var A, B, p, q, C, D, h, f, I, i, r, j, E, J, s, F int32
	var G int32
	_ = I
	if l1 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	t = 1
	u = H - t
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if u <= k+t {
		j = k
		goto a
	}
	v = 4
	c = k
	e = u
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 2
	g = base.I32_div_s(c+e, w)
	l = g << (uint(w) % 32)
	x = *(*int32)(unsafe.Add(b, uint32(d+l)))
	if x&128 == 0 {
		h = g
		f = x
		goto b
	}
	y = g + 1
	if y == e {
		goto c
	}
	n = l + (d + v)
	o = y
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(n)))
	if z&128 != 0 {
		goto g
	}
	h = o
	f = z
b:
	I = base.B2i32(uint32(l1) < uint32(f&-256))
	if uint32(l1) < uint32(f&-256) {
		goto h
	}
	i = h
i:
	if uint32(l1) < uint32(f&-256) {
		goto j
	}
	r = e
k:
	if i+1 < r {
		c = i
		e = r
		goto e
	}
	j = i
a:
	E = d + j<<2
	J = *(*int32)(unsafe.Add(b, uint32(E)))
	if J&-256 != l1 {
		goto l
	}
	G = l1
m:
	m.StepsLeft = a
	return base.I64_extend_i32_u(G)<<32 | 83887360
d:
	m.StepsLeft = a
	return 0
c:
	B = g - 1
	if B == c {
		j = c
		goto a
	}
	p = l + (d - v)
	q = B
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(p)))
	if C&128 == 0 {
		h = q
		f = C
		goto b
	}
	D = q - 1
	if D != c {
		p = p - 4
		q = D
		goto n
	}
	j = c
	goto a
g:
	A = o + 1
	if A != e {
		n = n + 4
		o = A
		goto f
	}
	goto c
h:
	i = c
	goto i
j:
	r = h
	goto k
l:
	s = E + 4
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(s)))
	if F&128 != 0 {
		s = s + 4
		goto o
	}
	G = F
	goto m
}
func Fn18710(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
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
	Fn18707(m, l0, l1)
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
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	F = 1
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(F)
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
func Fn18711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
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
	Fn18707(m, l0, l4)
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
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	E = 1
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(E)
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
func Fn18751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn18717(m, l1)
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
	k = Fn15493(m, 24)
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
	e = Fn15746(m, k, 0, 10032, l2)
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
	c = Fn15493(m, 124)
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
	Fn18738(m, c)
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
	d = Fn15493(m, 124)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 43437708
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 68
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 11519572
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = 43764072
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
	B = Fn15761(m, e, l)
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
	Fn15752(m, e, l, l2)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 43437708
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 11519572
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = e
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 43764072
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
func Fn18851(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, B, v, C, D, E, F, G, w, H, I, J, K, L, e, f int32
	var x, n, N, c, o, O, P, Q, j, p, R, S, T, q, U, V int32
	var y, W, g, h, z, r, X, d, s, Y, Z, aa, k, t, ab, ac int32
	var ad, u, ae, af, A, ag, i int32
	l = 1
	if l0 == l1 {
		i = l
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 4
	C = *(*int32)(unsafe.Add(a, uint32(B-v)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(E-v)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if D != G {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, w, H)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if K != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if e|f == 0 {
		goto d
	}
	x = 0
	if base.B2i32(e == x)|base.B2i32(f == x) != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n != N {
		goto a
	}
	if n <= 0 {
		goto d
	}
	c = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 0
	if c < o {
		j = o
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if O <= c {
		j = o
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P+c<<2)))
	j = Q
e:
	p = 0
	if c < p {
		q = p
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if R <= c {
		q = p
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(S+c<<2)))
	q = T
f:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	m.StepsLeft = b - 1
	y = m.T0[V].(func(*base.Module, int32, int32) int32)(m, j, q)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if y == 0 {
		goto k
	}
l:
	if y != 0 {
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if g|h == 0 {
		i = l
		goto b
	}
	z = 0
	if base.B2i32(g == z)|base.B2i32(h == z) != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if r != X {
		goto a
	}
	if r <= 0 {
		i = l
		goto b
	}
	d = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 0
	if d < s {
		k = s
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Y <= d {
		k = s
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+d<<2)))
	k = aa
g:
	t = 0
	if d < t {
		u = t
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ab <= d {
		u = t
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+d<<2)))
	u = ad
h:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	m.StepsLeft = b - 1
	A = m.T0[af].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if A == 0 {
		goto n
	}
i:
	if A == 0 {
		i = 1
		goto b
	}
a:
	i = 0
b:
	m.StepsLeft = b
	return i
c:
	m.StepsLeft = b
	return 0
k:
	if c != n-1 {
		c = c + 1
		goto j
	}
	goto l
n:
	if d != r-1 {
		d = d + 1
		goto m
	}
	goto i
	goto i
}
func Fn18859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, l, v, n, o, c, h, w, i, x, y, z, j, f, A int32
	var B, C, p, D, q, E, k, F, G, d, H, r, I, J, K, L int32
	var s, t, e, N, O, P int32
	g = 0
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g < u {
		e = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l == 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if v == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n <= 0 {
		e = 1
		goto b
	}
	o = n
g:
	c = g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if w != 0 {
		goto i
	}
	f = h
j:
	if f == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if A&B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C == 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	d = Fn15493(m, 12)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn15753(m, I, d, l3)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < K {
		e = r
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 <= L {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
c:
	s = 1
	t = c + s
	if o != t {
		c = t
		goto h
	}
	e = s
b:
	m.StepsLeft = b
	return e
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return 1
f:
	o = 1
	goto g
i:
	i = 0
	if c < i {
		j = i
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if x <= c {
		j = i
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y+c<<2)))
	j = z
d:
	f = j
	goto j
k:
	m.StepsLeft = b
	return 1
l:
	m.StepsLeft = b - 1
	p = Fn15493(m, 24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	k = Fn15746(m, p, 10551, 0, l3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < G {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	goto m
a:
	m.StepsLeft = b
	return 0
p:
	q = 0
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q < E {
		e = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return 0
}
func Fn18937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, Y, c, Z, aa, n, D, ab, E, o, p, d, ac, ad, ae, af int32
	var ag, ah, q, F, r, ai, j, aj, s, t, ak, f, G, u, H, al int32
	var v, k, w, I, J, K, e, am, L, x, an, g, ao, y, z, N int32
	var O, A, P, B, Q, R, S, T, U, h, V, i, ap, W, X, l int32
	var aq, ar int32
	_, _ = ap, aq
	C = 0
	Y = m.G0
	c = Y - 80
	m.G0 = c
	Z = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 11519572
	if l0 == C {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	n = aa
e:
	D = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(n <= D)|base.B2i32(D < ab) != 0 {
		l = -1
		goto b
	}
	E = 2147483647
	o = n
	p = C
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(uint32(o+p) >> 1)
	if E == d {
		goto g
	}
	m.StepsLeft = b - 1
	ac = Fn15833(m, l0, d, c+12, l2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ae {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn15600(m, c+16, 1, c+8, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	q = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if F&1 != 0 {
		goto i
	}
	r = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q < r {
		goto j
	}
	j = q >> 5
k:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	s = base.I32_extend16_s(F)
	if s&2 != 0 {
		goto l
	}
	t = aj
m:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if s < 0 {
		goto n
	}
	f = s >> 5
o:
	G = 0
	if G < f {
		goto p
	}
	u = G
q:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if H&1 != 0 {
		h = 255
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = base.I32_extend16_s(H)
	if v < 0 {
		goto r
	}
	k = v >> 5
s:
	if r < k {
		goto t
	}
	w = k
u:
	I = k - w
	if j < I {
		goto v
	}
	J = I
w:
	K = 0
	if K <= j {
		goto x
	}
	e = K
y:
	if t == 0 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = f >> 31 & f << 1
	x = t + L
	if u < 0 {
		goto A
	}
	g = u
B:
	ao = base.B2i32(e < g)
	y = base.B2i32(g < e) - ao
	if e < g {
		goto C
	}
	z = g
D:
	if z <= 0 {
		h = y
		goto a
	}
	if v&2 != 0 {
		goto E
	}
	N = am
F:
	O = w<<1 + N
	if O == x {
		h = y
		goto a
	}
	A = O
	P = z + 1
	B = x
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if Q == R {
		goto H
	}
	h = int32(uint32(Q-R)>>15) | 1
a:
	V = base.I32_extend8_s(h)
I:
	i = V
J:
	ap = base.B2i32(i < 0)
	if i < 0 {
		goto K
	}
	W = d
L:
	if i < 0 {
		goto M
	}
	X = o
N:
	if i != 0 {
		E = d
		o = X
		p = W
		goto f
	}
	l = d
b:
	m.StepsLeft = b - 1
	aq = Fn15607(m, c+16)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return l
d:
	n = 0
	goto e
g:
	l = -1
	goto b
c:
	m.StepsLeft = b
	return 0
h:
	l = -1
	goto b
i:
	i = (q ^ -1) & 1
	goto J
j:
	j = ai
	goto k
l:
	t = c + 22
	goto m
n:
	f = ak
	goto o
p:
	u = f
	goto q
r:
	k = al
	goto s
t:
	w = r
	goto u
v:
	J = j
	goto w
x:
	e = J
	goto y
z:
	V = base.I32_extend8_s(base.B2i32(e != 0))
	goto I
A:
	m.StepsLeft = b - 1
	an = Fn15534(m, x+L)
	a = m.M
	b = m.StepsLeft
	g = an
	goto B
C:
	z = e
	goto D
E:
	N = l1 + 6
	goto F
H:
	S = 2
	T = 1
	U = P - T
	if T < U {
		A = A + S
		P = U
		B = B + S
		goto G
	}
	h = y
	goto a
K:
	W = p
	goto L
M:
	X = d
	goto N
}
func Fn19078(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bi, bj, r, aS, s, t, u, d, aT, v, w, x, aU, y, z, A int32
	var e, aV, B, C, D, aW, E, F, G, f, aX, H, I, J, aY, K int32
	var L, N, g, aZ, O, P, Q, a0, R, S, T, h, a1, U, V, W int32
	var a2, X, Y, Z, i, a3, aa, ab, ac, a4, ad, ae, af, j, a5, ag int32
	var ah, ai, a6, aj, ak, al, k, a7, am, an, ao, a8, ap, aq, ar, l int32
	var a9, as, at, au, ba, av, aw, ax, n, bb, ay, az, aA, bc, aB, aC int32
	var aD, o, bd, aE, aF, aG, be, aH, aI, aJ, p, bf, aK, aL, aM, bg int32
	var aN, aO, aP, q, bh, aQ, aR, c, bk int32
	bi = *(*int32)(unsafe.Add(b, uint32(l2)))
	if bi <= 0 {
		goto o
	}
p:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn19201(m, l0, 2, c)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto q
	}
	m.StepsLeft = a
	return
o:
	m.StepsLeft = a - 1
	bj = Fn23713(m, l1)
	b = m.M
	a = m.StepsLeft
	if 1 < uint32(bj-3) {
		goto r
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	aS = int32(*(*uint8)(unsafe.Add(b, _consts[89])))
	if base.B2i32(r == 0)|base.B2i32(r != aS) != 0 {
		v = r
		w = aS
		goto b
	}
	s = l1 + 1
	t = 8952932
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if d == 0 {
		v = d
		w = u
		goto b
	}
	aT = 1
	if d == u {
		s = s + aT
		t = t + aT
		goto s
	}
	v = d
	w = u
b:
	if v-w == 0 {
		goto t
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	aU = int32(*(*uint8)(unsafe.Add(b, _consts[90])))
	if base.B2i32(x == 0)|base.B2i32(x != aU) != 0 {
		B = x
		C = aU
		goto c
	}
	y = l1 + 1
	z = 8944688
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if e == 0 {
		B = e
		C = A
		goto c
	}
	aV = 1
	if e == A {
		y = y + aV
		z = z + aV
		goto u
	}
	B = e
	C = A
c:
	if B-C == 0 {
		goto v
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	aW = int32(*(*uint8)(unsafe.Add(b, _consts[91])))
	if base.B2i32(D == 0)|base.B2i32(D != aW) != 0 {
		H = D
		I = aW
		goto d
	}
	E = l1 + 1
	F = 8939070
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if f == 0 {
		H = f
		I = G
		goto d
	}
	aX = 1
	if f == G {
		E = E + aX
		F = F + aX
		goto w
	}
	H = f
	I = G
d:
	if H-I == 0 {
		goto x
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	aY = int32(*(*uint8)(unsafe.Add(b, _consts[92])))
	if base.B2i32(J == 0)|base.B2i32(J != aY) != 0 {
		O = J
		P = aY
		goto e
	}
	K = l1 + 1
	L = 8934742
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if g == 0 {
		O = g
		P = N
		goto e
	}
	aZ = 1
	if g == N {
		K = K + aZ
		L = L + aZ
		goto y
	}
	O = g
	P = N
e:
	if O-P == 0 {
		goto z
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	a0 = int32(*(*uint8)(unsafe.Add(b, _consts[93])))
	if base.B2i32(Q == 0)|base.B2i32(Q != a0) != 0 {
		U = Q
		V = a0
		goto f
	}
	R = l1 + 1
	S = 8929705
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if h == 0 {
		U = h
		V = T
		goto f
	}
	a1 = 1
	if h == T {
		R = R + a1
		S = S + a1
		goto A
	}
	U = h
	V = T
f:
	if U-V == 0 {
		goto B
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	a2 = int32(*(*uint8)(unsafe.Add(b, _consts[94])))
	if base.B2i32(W == 0)|base.B2i32(W != a2) != 0 {
		aa = W
		ab = a2
		goto g
	}
	X = l1 + 1
	Y = 8860848
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if i == 0 {
		aa = i
		ab = Z
		goto g
	}
	a3 = 1
	if i == Z {
		X = X + a3
		Y = Y + a3
		goto C
	}
	aa = i
	ab = Z
g:
	if aa-ab == 0 {
		goto D
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	a4 = int32(*(*uint8)(unsafe.Add(b, _consts[95])))
	if base.B2i32(ac == 0)|base.B2i32(ac != a4) != 0 {
		ag = ac
		ah = a4
		goto h
	}
	ad = l1 + 1
	ae = 8927168
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if j == 0 {
		ag = j
		ah = af
		goto h
	}
	a5 = 1
	if j == af {
		ad = ad + a5
		ae = ae + a5
		goto E
	}
	ag = j
	ah = af
h:
	if ag-ah == 0 {
		goto F
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	a6 = int32(*(*uint8)(unsafe.Add(b, _consts[96])))
	if base.B2i32(ai == 0)|base.B2i32(ai != a6) != 0 {
		am = ai
		an = a6
		goto i
	}
	aj = l1 + 1
	ak = 8920080
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if k == 0 {
		am = k
		an = al
		goto i
	}
	a7 = 1
	if k == al {
		aj = aj + a7
		ak = ak + a7
		goto G
	}
	am = k
	an = al
i:
	if am-an == 0 {
		goto H
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	a8 = int32(*(*uint8)(unsafe.Add(b, _consts[97])))
	if base.B2i32(ao == 0)|base.B2i32(ao != a8) != 0 {
		as = ao
		at = a8
		goto j
	}
	ap = l1 + 1
	aq = 8917874
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if l == 0 {
		as = l
		at = ar
		goto j
	}
	a9 = 1
	if l == ar {
		ap = ap + a9
		aq = aq + a9
		goto I
	}
	as = l
	at = ar
j:
	if as-at == 0 {
		goto J
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ba = int32(*(*uint8)(unsafe.Add(b, _consts[98])))
	if base.B2i32(au == 0)|base.B2i32(au != ba) != 0 {
		ay = au
		az = ba
		goto k
	}
	av = l1 + 1
	aw = 8914163
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if n == 0 {
		ay = n
		az = ax
		goto k
	}
	bb = 1
	if n == ax {
		av = av + bb
		aw = aw + bb
		goto K
	}
	ay = n
	az = ax
k:
	if ay-az == 0 {
		goto L
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	bc = int32(*(*uint8)(unsafe.Add(b, _consts[99])))
	if base.B2i32(aA == 0)|base.B2i32(aA != bc) != 0 {
		aE = aA
		aF = bc
		goto l
	}
	aB = l1 + 1
	aC = 8956472
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if o == 0 {
		aE = o
		aF = aD
		goto l
	}
	bd = 1
	if o == aD {
		aB = aB + bd
		aC = aC + bd
		goto M
	}
	aE = o
	aF = aD
l:
	if aE-aF == 0 {
		goto N
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	be = int32(*(*uint8)(unsafe.Add(b, _consts[100])))
	if base.B2i32(aG == 0)|base.B2i32(aG != be) != 0 {
		aK = aG
		aL = be
		goto m
	}
	aH = l1 + 1
	aI = 8952483
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if p == 0 {
		aK = p
		aL = aJ
		goto m
	}
	bf = 1
	if p == aJ {
		aH = aH + bf
		aI = aI + bf
		goto O
	}
	aK = p
	aL = aJ
m:
	if aK-aL == 0 {
		goto P
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	bg = int32(*(*uint8)(unsafe.Add(b, _consts[101])))
	if base.B2i32(aM == 0)|base.B2i32(aM != bg) != 0 {
		aQ = aM
		aR = bg
		goto n
	}
	aN = l1 + 1
	aO = 8943095
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if q == 0 {
		aQ = q
		aR = aP
		goto n
	}
	bh = 1
	if q == aP {
		aN = aN + bh
		aO = aO + bh
		goto Q
	}
	aQ = q
	aR = aP
n:
	if aQ-aR == 0 {
		c = 12
		goto a
	}
r:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	goto p
t:
	c = 0
	goto a
v:
	c = 1
	goto a
x:
	c = 2
	goto a
z:
	c = 3
	goto a
B:
	c = 4
	goto a
D:
	c = 5
	goto a
F:
	c = 6
	goto a
H:
	c = 7
	goto a
J:
	c = 8
	goto a
L:
	c = 9
	goto a
N:
	c = 10
	goto a
P:
	c = 11
	goto a
q:
	m.StepsLeft = a
	return
}
func Fn19389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, x, y, g, h, z, i, j, k, f, A, B, C, D, E int32
	var l, F, G, H, n, o, e, p, q, I, r, s, t, J, u, v int32
	var d, K, L int32
	_, _ = F, K
	w = m.G0
	c = w + -64
	m.G0 = c
	x = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(x)
	*(*int32)(unsafe.Add(b, uint32(c))) = 11519572
	if l2|l3 < 0 {
		d = l2
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = int32(*(*int16)(unsafe.Add(b, uint32(l1)+4)))
	if g < 0 {
		goto d
	}
	h = g >> 5
e:
	if h < l2 {
		d = l2
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+344))
	i = int32(*(*int16)(unsafe.Add(b, uint32(l0)+340)))
	if i < 0 {
		goto f
	}
	j = i >> 5
g:
	if j < l3 {
		d = l2
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+324))
	if k == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn15498(m, k, 43745848, 43745468, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	if l4 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	D = Fn17869(m, f, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	l = D
i:
	m.StepsLeft = a - 1
	F = Fn15613(m, c, l)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
c:
	H = *(*int32)(unsafe.Add(b, uint32(c)+8))
	n = int32(*(*int16)(unsafe.Add(b, uint32(c)+4)))
	if n < 0 {
		goto j
	}
	o = n >> 5
k:
	if o <= 0 {
		d = l2
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn19396(m, c, l0+336, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	p = Fn19396(m, c, l1, l2)
	b = m.M
	a = m.StepsLeft
	q = 0
	I = *(*int32)(unsafe.Add(b, uint32(c)+8))
	r = int32(*(*int16)(unsafe.Add(b, uint32(c)+4)))
	if r < q {
		goto l
	}
	s = r >> 5
m:
	m.StepsLeft = a - 1
	t = Fn19396(m, c, l1, l2-s)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(e == p)&base.B2i32(q <= e|p)|(base.B2i32(t != e)|base.B2i32(e|t < 0)) != 0 {
		d = l2
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	u = int32(*(*int16)(unsafe.Add(b, uint32(c)+4)))
	if u < 0 {
		goto n
	}
	v = u >> 5
o:
	d = l2 - v
a:
	m.StepsLeft = a - 1
	K = Fn15607(m, c)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	m.G0 = c - -64
	m.StepsLeft = a
	return d
d:
	h = y
	goto e
f:
	j = z
	goto g
b:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	B = Fn17871(m, f, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	l = B
	goto i
j:
	o = H
	goto k
l:
	s = I
	goto m
n:
	v = J
	goto o
}
func Fn19408(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn15943(m, c+16, l0+528)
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
	i = 8553708
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	m.StepsLeft = b - 1
	v = Fn23713(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	d = c + 224
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn23713(m, f)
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
	Fn15966(m, e, c+8, c, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn19290(m, e, j)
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
	Fn19444(m, l0, l1)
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
	T = Fn15938(m, e)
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
	F = Fn19298(m, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, F)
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
func Fn19413(m *base.Module, l0 int32) int32 {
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
	d = Fn15493(m, 696)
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
	c = Fn19432(m, d, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 43787836
	h = 340
	m.StepsLeft = b - 1
	s = Fn15601(m, c+h, l0+h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 404
	m.StepsLeft = b - 1
	u = Fn15601(m, c+i, l0+i)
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
	x = Fn15943(m, c+j, l0+j)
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
	o = Fn15493(m, n*12)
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
	f = Fn15493(m, 68)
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
	I = Fn15601(m, f+l, H+l)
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
func Fn19492(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = Fn15713(m, 10442, 10033, 12582, c+12)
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
	*(*int32)(unsafe.Add(b, uint32(r)+20)) = 10034
	G = *(*int32)(unsafe.Add(b, uint32(l0)+656))
	s = G
k:
	m.StepsLeft = a - 1
	Fn15727(m, s, e, f, c+12)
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
	Fn15729(m, v, e, 1, c+12)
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
	u = Fn15713(m, 10442, 10033, 0, c+12)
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
func Fn19499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	m.StepsLeft = b - 1
	F = Fn16874(m, l1, l2, c, l4)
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
	R = Fn15607(m, c)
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
func Fn19555(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, c, r, s, t, u, i, v, w, x, d, j, y, k, l int32
	var z, A, B, C, n, e, D, f, E, o, g, F, G, H, I, J int32
	var p, K, L int32
	_, _ = B, K
	h = 0
	q = m.G0
	c = q - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = h
	m.StepsLeft = b - 1
	Fn16610(m, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 76
	if t == 8 {
		goto d
	}
	i = 0
e:
	m.StepsLeft = b - 1
	v = Fn729(m, s, i, 8849953, c)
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
	j = d - 16
	m.StepsLeft = b - 1
	Fn16610(m, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if k == 0 {
		goto f
	}
	A = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11519572
	m.StepsLeft = b - 1
	B = Fn15613(m, c+12, k+4)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	e = base.I32_extend16_s(n)
	if n&17 != 0 {
		f = 0
		goto c
	}
	if e&2 != 0 {
		f = c + 18
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = D
c:
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e < 0 {
		goto g
	}
	o = e >> 5
h:
	g = d - 12
	m.StepsLeft = b - 1
	F = Fn16606(m, f, o, g)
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
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	p = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	m.StepsLeft = b - 1
	K = Fn15607(m, c+12)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	i = l0 + 16
	goto e
f:
	l = 0
	m.StepsLeft = b - 1
	Fn4521(m, l, 8689526, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	o = E
	goto h
i:
	m.StepsLeft = b - 1
	Fn16618(m, j, 8918515)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 2
	goto j
}
func Fn20125(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, z, d, f, A, B, q, r, C, g, D, E, s, t int32
	var u, F, h, i, j, k, G, c, H, e, I, l, v, w, J, x int32
	var K, y, L, N int32
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto f
	}
	q = 1
	m.StepsLeft = b - 1
	r = Fn708(m, f, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if r != 0 {
		g = r
		goto c
	}
	h = 9
	i = f
	j = 4
	k = q
d:
	m.StepsLeft = b - 1
	Fn691(m, h, k, 0, j, i)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn16620(m, d-16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = d - 8
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
	l = d + -64
	v = d - 60
	if c != 0 {
		goto g
	}
	w = v
h:
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if c != 0 {
		goto i
	}
	x = l
j:
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	y = Fn20126(m, J, K, g+16, D, l)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N - 1
	if y != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
l:
	c = base.B2i32(u != 0)
	goto b
m:
	c = 0
	goto b
e:
	p = 1
	m.StepsLeft = b - 1
	Fn690(m, p, 2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		h = p
		i = n
		j = 0
		k = n
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o == 1 {
		c = 0
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch E - 2 {
	case 0:
		goto m
	case 1:
		c = 1
		goto b
	default:
	}
	s = 2
	t = l0 - -64
	m.StepsLeft = b - 1
	u = Fn712(m, t, s)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if u != 2 {
		goto l
	}
	h = 9
	i = t
	j = s
	k = 2
	goto d
f:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	g = B
	goto c
g:
	w = l
	goto h
i:
	x = v
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	m.StepsLeft = b
	return
}
func Fn20143(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, q, r, d, s, t, h, i, j, u, g, v, e, k int32
	var w, f, x, l, y, n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	m.StepsLeft = c - 1
	Fn16610(m, 0)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	q = Fn20144(m, l0, b+12)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != -1 {
		goto b
	}
	n = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) <= 127 {
		goto d
	}
	if uint32(d) <= 2047 {
		goto e
	}
	if uint32(d) <= 65535 {
		goto f
	}
	t = int32(uint32(d)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	h = b + 9
	i = int32(uint32(d)>>18) | -16
	j = 3
g:
	u = int32(uint32(d)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(i)
	g = j
h:
	v = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b+7+g))) = uint8(v)
	e = g + 1
i:
	k = b + 7
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(w)
	m.StepsLeft = c - 1
	f = Fn5005(m)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	l = f + 16
	if e != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(y)
	n = 262
	goto c
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(d)
	e = 1
	goto i
e:
	s = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(s)
	g = 1
	goto h
f:
	h = b + 8
	i = int32(uint32(d)>>12) | -32
	j = 2
	goto g
j:
	base.MemoryCopy(m, l, k, e)
	goto k
}
func Fn20224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, g, v, w, c, h, d, i, e, f, j, k, l, n, o, p int32
	var x, q, r, y, z, A, B, C, s, t, D int32
	*(*int32)(unsafe.Add(a, uint32(l0)+1556)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+1048))
	g = u + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+1540)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+1536)) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v)+10)))
	if w == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h <= 0 {
		goto b
	}
	d = c
	i = g
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = 8
	f = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32((f-12593)&65535) < 30 {
		goto e
	}
	j = 3
f:
	if uint32((f-4352)&65535) < 95 {
		goto g
	}
	k = j
h:
	if uint32((f-12645)&65535) < 34 {
		goto i
	}
	l = k
j:
	n = i + l
	o = d + 2
	if uint32(o) < uint32(c+h<<1) {
		d = o
		i = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1540)) = n
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+1544)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+3120))
	*(*int32)(unsafe.Add(a, uint32(l0)+1552)) = p
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < x {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+3124))
	if q == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn20207(m, q, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	if s < 97 {
		goto c
	}
	m.StepsLeft = b - 1
	t = Fn15493(m, s<<4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1536)) = t
	if t != 0 {
		goto c
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
c:
	m.StepsLeft = b
	return l0
e:
	j = e
	goto f
g:
	k = e
	goto h
i:
	l = e
	goto j
k:
	m.StepsLeft = b - 1
	r = Fn15493(m, 288)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if r != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+3124)) = 0
	goto m
a:
	m.StepsLeft = b
	return 0
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+3120))
	m.StepsLeft = b - 1
	A = Fn20206(m, r, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+3124)) = A
	goto l
}
func Fn20239(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, A, c, i, B, j, C, g, D, E, k, l, F, n, o, p int32
	var q, G, h, r, f, d, s, t, u, H, v, I, w, J, x, K int32
	var L, N, y, O, z, P int32
	e = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	i = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != i {
		goto e
	}
	g = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto f
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn708(m, g, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l != 0 {
		h = l
		goto c
	}
	n = g
	o = 9
	p = k
	q = 4
g:
	m.StepsLeft = b - 1
	Fn691(m, o, p, 0, q, n)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	r = h + 16
	f = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == d {
		goto h
	}
	s = r + d
	t = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if 0 <= t {
		goto i
	}
j:
	v = -1
k:
	if 0 <= v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	m.StepsLeft = b - 1
	Fn16604(m, c+12, c+8, r, f, c+4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < w {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	y = Fn20233(m, L, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto n
	}
o:
	if 0 <= y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	j = 1
	m.StepsLeft = b - 1
	Fn690(m, j, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		n = e
		o = i
		p = e
		q = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	h = E
	goto c
h:
	v = f
	goto k
i:
	u = d + 1
	if t != 13 {
		d = u
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	if H != 10 {
		d = u
		goto d
	}
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[103])) = w
	m.StepsLeft = b - 1
	Fn16612(m, 0, 8926553)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
q:
	m.StepsLeft = b - 1
	Fn4982(m, x)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto r
n:
	m.StepsLeft = b - 1
	Fn4982(m, z)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto b
}
func Fn20254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var o, p, g, q, r, y, b, h, e, f, s, t, z, i, A, u int32
	var v, B, j, C, k, D, w, c, x, l, n int32
	o = 0
	p = l1
	g = o
	q = o
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	r = Fn20018(m, l0)
	d = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if r == -1 {
		goto d
	}
	b = g
	h = q
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r <= b {
		l = p
		n = h
		goto f
	}
	e = b + 1
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l2+b))))
	if base.B2i32(e == l3)|base.B2i32(uint32((f+11)&255) < 205) != 0 {
		c = e
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(d, uint32(l2+e))))
	t = base.I32_extend8_s(s)
	if f&240 == 224 {
		goto g
	}
	if uint32(f) <= 223 {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(d, uint32(int32(uint32(s)>>4))+uint32(_consts[104]))))
	if int32(uint32(B)>>(uint(f&7)%32))&1 == 0 {
		c = e
		goto a
	}
	j = b + 2
	if j == l3 {
		c = l3
		goto a
	}
	C = int32(*(*int8)(unsafe.Add(d, uint32(j+l2))))
	if -65 < C {
		c = j
		goto a
	}
	k = b + 3
	if k == l3 {
		c = l3
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(d, uint32(l2+k))))
	if D < -64 {
		goto i
	}
	w = k
j:
	c = w
a:
	x = h + 1
	if c != b {
		b = c
		h = x
		goto e
	}
	l = 0
	n = x
f:
	if n <= l {
		p = l
		g = b
		q = n
		goto b
	}
d:
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a
	return 0
g:
	z = int32(*(*uint8)(unsafe.Add(d, uint32(f&15)+uint32(_consts[105]))))
	if int32(uint32(z)>>(uint(int32(uint32(t&224)>>5))%32))&1 == 0 {
		c = e
		goto a
	}
	i = b + 2
	if i == l3 {
		c = l3
		goto a
	}
	A = int32(*(*int8)(unsafe.Add(d, uint32(l2+i))))
	if A < -64 {
		goto k
	}
	u = i
l:
	c = u
	goto a
k:
	u = b + 3
	goto l
h:
	if t < -64 {
		goto m
	}
	v = e
n:
	c = v
	goto a
m:
	v = b + 2
	goto n
i:
	w = b + 4
	goto j
}
func Fn20583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, r, f, h, s, H, t, u, I, J, v, w, x, k int32
	var l, i, n, K, y, L, N, z, O, P, Q, d, R, A, S, T int32
	var B, C, D, o, p, j, q, U, E, F, G int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = g
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	r = 0
	if base.B2i32(e == r)|base.B2i32(e == l2&255) == r {
		goto h
	}
	if e == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	P = Fn5040(m, g, c-g)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto j
	}
	d = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if R != l2&255 {
		F = d
		G = P
		goto c
	}
	if l0 == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if A != 0 {
		goto k
	}
	B = 2
	C = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if C&B != 0 {
		o = B
		goto e
	}
	D = 4
	if C&D != 0 {
		o = D
		goto e
	}
d:
	o = 1
e:
	p = o
l:
	j = d
	q = p
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == 0 {
		goto n
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if U == 0 {
		d = j
		goto b
	}
	E = 1
	j = j + E
	q = q - E
	goto m
h:
	if base.B2i32(e != 39)&base.B2i32(e != 34) == 0 {
		goto o
	}
	if l0 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if u != 0 {
		goto p
	}
	v = 2
	w = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if w&v != 0 {
		k = v
		goto g
	}
	x = 4
	if w&x != 0 {
		k = x
		goto g
	}
f:
	k = 1
g:
	l = k
q:
	i = c
	n = l
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto s
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if K == 0 {
		c = i
		goto a
	}
	y = 1
	i = i + y
	n = n - y
	goto r
o:
	f = c + 1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	s = 0
	if base.B2i32(h == s)|base.B2i32(e == h) != s {
		c = f + base.B2i32(h != 0)
		goto a
	}
	if h == 92 {
		goto u
	}
v:
	t = 1
w:
	f = t + f
	goto t
u:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(f)+1)))
	if H == e {
		t = 2
		goto w
	}
	goto v
p:
	if c == 0 {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(u+I))))
	l = J
	goto q
s:
	c = c + l
	goto a
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	m.StepsLeft = a
	return G
i:
	m.StepsLeft = a - 1
	L = Fn5039(m, g)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		z = *(*int32)(unsafe.Add(b, uint32(l1)))
		m.StepsLeft = a - 1
		O = Fn23713(m, z)
		b = m.M
		a = m.StepsLeft
		F = O + z
		G = L
		goto c
	}
j:
	m.StepsLeft = a
	return 0
k:
	if d == 0 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(A+S))))
	p = T
	goto l
n:
	d = d + p
	goto b
}
func Fn20600(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, e, h, i, j, y, f, k, l, n, z, o, p, q, r, A int32
	var s, t, g, B, u, C, D, E, v, c, d, F, w, G int32
	x = m.G0
	e = x - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto e
	}
	if h == 0 {
		goto b
	}
	f = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k == 6 {
		goto f
	}
	l = 1
	if k == l {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn708(m, f, 1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 0 {
		t = n
		goto d
	}
	o = 9
	p = 5
	q = f
	r = l
g:
	m.StepsLeft = b - 1
	Fn691(m, o, r, 0, p, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	E = *(*int32)(unsafe.Add(a, _consts[106]))
	v = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	c = Fn23713(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5030(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	w = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c+w))) = uint8(G)
	goto c
d:
	g = t + 16
	m.StepsLeft = b - 1
	B = Fn23713(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn20546(m, g, B)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto j
	}
	D = 1
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(D)
	*(*int32)(unsafe.Add(a, _consts[106])) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
f:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == 0 {
		goto b
	}
	t = s
	goto d
e:
	i = 1
	j = 0
	m.StepsLeft = b - 1
	Fn690(m, j, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		o = i
		p = j
		q = 0
		r = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	m.StepsLeft = b - 1
	Fn698(m, 1, 8598993, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	base.MemoryCopy(m, w, v, c)
	goto i
}
func Fn20885(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, d, u, i, v, j, e, k, w, x, y int32
	var z, f, A, B, C, D, E, F, l, G, H, I, J, K, g, L int32
	var N, O, P, n, Q, R, S, T, o, U, V, W, h, X, Y, Z int32
	var aa, ab, ac int32
	_ = X
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	s = Fn728(m, q, 8849953, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if u == -1 {
		goto e
	}
	j = d - 40
	e = d - 24
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(k)+64))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d-96)))
	if f != 0 {
		goto f
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn20716(m, j, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(l)+64))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(d-96)))
	if g != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+64))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto k
	}
d:
	h = d - 120
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	X = Fn20886(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if Z != ab {
		goto l
	}
	m.StepsLeft = b - 1
	Fn20887(m, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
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
	i = 0
	m.StepsLeft = b - 1
	Fn4521(m, i, 8767551, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
c:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn20716(m, j, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
f:
	A = *(*int32)(unsafe.Add(a, uint32(f)+64))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	goto g
i:
	L = *(*int32)(unsafe.Add(a, uint32(g)+64))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto j
k:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(o)+64))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20894(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, o, x, p, c, y, z, A, B, C, q, r, f, D, g int32
	var s, t, E, d, F, h, G, u, H, I, v, J, K, w, L, N int32
	var O, P, Q, i, j, k, l, R int32
	_ = L
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto g
	}
	p = 9
	c = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 7 {
	case 0:
		q = 1
		goto h
	case 1:
		goto i
	default:
	}
	q = 0
h:
	r = q
j:
	if r == 0 {
		goto k
	}
	f = 1
	if n == f {
		d = f
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch D - 2 {
	case 0:
		goto l
	case 1:
		d = f
		goto c
	default:
	}
	g = 2
	s = l0 - -64
	m.StepsLeft = b - 1
	t = Fn712(m, s, g)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if t == 2 {
		i = s
		j = p
		k = g
		l = g
		goto b
	}
	d = base.B2i32(t != 0)
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F != 7 {
		v = d
		goto d
	}
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if u&65280 == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn691(m, j, k, 0, l, i)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	o = 1
	m.StepsLeft = b - 1
	Fn690(m, o, 2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		i = e
		j = o
		k = e
		l = e
		goto b
	}
a:
	m.StepsLeft = b
	return
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	B = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	C = Fn4768(m, A, B)
	a = m.M
	b = m.StepsLeft
	r = C
	goto j
k:
	i = c
	j = p
	k = 1
	l = 10
	goto b
e:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	P = Fn4623(m, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	J = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	if v&1 != 0 {
		goto m
	}
	w = 13633
n:
	m.StepsLeft = b - 1
	L = Fn20893(m, c, w, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 7 {
		goto e
	}
	v = 0
	goto d
m:
	w = 13632
	goto n
}
func Fn21242(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, U, d, V, w, x, W, h, y, X, Y, i, z, A, B, C int32
	var D, E, F, Z, aa, G, ab, j, k, H, I, J, l, K, L, ac int32
	var N, ad, ae, O, af, c, n, o, ag, ah, f, p, ai, e, P, aj int32
	var ak, al, am, an, ao, ap, aq, ar, q, r, as, at, au, av, aw, ax int32
	var s, t, Q, ay, R, az, aA, aB, aC, aD, S, g, aE, aF, u, T int32
	var aG int32
	v = 0
	U = m.G0
	d = U - 80
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	w = 1
	if V != w {
		goto h
	}
	y = l0 + 48
	m.StepsLeft = b - 1
	X = Fn726(m, y, d+32, d+12, d+8)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		goto j
	}
	z = 9
k:
	if i != 0 {
		goto l
	}
	A = 12
m:
	B = y
	C = A
	D = z
	E = i
	F = 1
n:
	m.StepsLeft = b - 1
	Fn691(m, D, F, E, C, B)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
d:
	m.G0 = d + 80
	m.StepsLeft = b
	return
i:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ab != 17 {
		goto f
	}
	j = G + 16
	k = 8616347
	H = 17
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I == J {
		goto p
	}
	L = I - J
q:
	if L != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn727(m, d+12)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	N = 0
	m.StepsLeft = b - 1
	Fn23443(m, N, 8192, 8984197, N)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[17]))
	if ae != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[109]))
	if O != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
h:
	x = 1
	m.StepsLeft = b - 1
	Fn690(m, x, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		h = 0
		B = h
		C = h
		D = w
		E = v
		F = h
		goto n
	}
b:
	m.StepsLeft = b
	return
j:
	z = 2
	goto k
l:
	A = 0
	goto m
f:
	c = d + 12
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[109]))
	if o == n {
		u = n
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+16))
	f = ah
	p = ag * 24
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto u
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ai == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if P == 0 {
		goto v
	}
w:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ak != al {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am != an {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao != ap {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if P == aq {
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	ar = Fn788(m, e, c)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		g = f
		goto c
	}
a:
	S = 24
	f = f + S
	p = p - S
	goto t
p:
	l = 1
	K = H - l
	if K != 0 {
		j = j + l
		k = k + l
		H = K
		goto o
	}
	L = 0
	goto q
r:
	m.StepsLeft = b - 1
	Fn4617(m, O)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto s
e:
	if u != 0 {
		goto x
	}
	T = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	m.StepsLeft = b - 1
	Fn727(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto d
z:
	if g == 0 {
		u = n
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	Fn4609(m, aE, g)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	u = 1
	goto e
c:
	goto z
u:
	g = 0
	goto c
A:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if as&4 == 0 {
		goto g
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if at&4 == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au != av {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aw != ax {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if s == t {
		g = f
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if Q != ay {
		goto a
	}
	R = 16
	m.StepsLeft = b - 1
	az = Fn23700(m, s+R, t+R, Q)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		g = f
		goto c
	}
	goto a
v:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aj == 0 {
		goto A
	}
	goto w
g:
	if q != r {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aA != aB {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aC == aD {
		g = f
		goto c
	}
	goto a
x:
	T = 3
	goto y
}
func Fn21724(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, e, n, o, i, p, q, r, s, g, t, f, u, v, w int32
	var x, y, z, A, h, B, d, C, j, k, D int32
	_, _, _ = o, r, z
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, _consts[110]))
	if l < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[112]))
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[112])) = n
	o = 46129732
	i = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = i - 1
	p = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[115])) = base.B2i32(i <= p)
	q = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(q) < uint32(c) {
		goto d
	}
e:
	r = 46129368
	s = *(*int32)(unsafe.Add(a, _consts[117]))
	g = s + 1
	*(*int32)(unsafe.Add(a, _consts[117])) = g
	t = *(*int32)(unsafe.Add(a, _consts[118]))
	if uint32(g) <= uint32(t) {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = g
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
	f = Fn21363(m, base.I64_extend_i32_s(c))
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if f == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(y) < uint32(c) {
		goto g
	}
h:
	z = 46129372
	A = *(*int32)(unsafe.Add(a, _consts[119]))
	h = A + w
	*(*int32)(unsafe.Add(a, _consts[119])) = h
	B = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(h) <= uint32(B) {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = h
	d = f
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[116])) = c
	goto e
c:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, _consts[116])) = c
	goto h
}
func Fn21812(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var h, C, i, o, D, b, j, c, d, p, q, r, E, F, e, f int32
	var s, t, G, u, H, I, k, v, w, x, l, y, z, A, J, n int32
	var B int32
	h = 0
	C = m.G0
	i = C - 16
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < o {
		D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		b = D
		j = h
		c = h
		d = h
		for {
			g--
			if g < 0 {
				g = base.StepsOut(m, g)
			}
			p = *(*int32)(unsafe.Add(a, uint32(b)))
			if p < 8 {
				e = c
				f = d
			} else {
				q = p - 8
				r = int32(1) << (uint(q) % 32)
				E = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
				if E == 0 {
					e = int32(int64(r) | int64(c))
					f = d
				} else {
					F = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
					if F != 2 {
						e = c
						f = d
					} else {
						*(*int32)(unsafe.Add(a, uint32(i+8+q<<2))) = j
						e = c
						f = int32(int64(r) | int64(d))
					}
				}
			}
			s = j + 1
			if o != s {
				b = b + 12
				j = s
				c = e
				d = f
				continue
			}
			break
			break
		}
		t = base.B2i32(e&(f^-1) == 0)
	} else {
		t = 1
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G <= 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		H = *(*int32)(unsafe.Add(a, uint32(u)))
		if 0 <= H {
		} else {
			I = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
			if I != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 1
			}
		}
	}
	if t != 0 {
		k = 0
		v = *(*int32)(unsafe.Add(a, uint32(i)+8))
		if v < k {
			n = k
		} else {
			*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4607182418800017408
			w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			x = w + v<<3
			l = 1
			*(*uint8)(unsafe.Add(a, uint32(x)+4)) = uint8(l)
			*(*int32)(unsafe.Add(a, uint32(x))) = l
			y = *(*int32)(unsafe.Add(a, uint32(i)+12))
			if y < 0 {
				n = l
			} else {
				z = 3
				A = w + y<<(uint(z)%32)
				J = 1
				*(*uint8)(unsafe.Add(a, uint32(A)+4)) = uint8(J)
				*(*int32)(unsafe.Add(a, uint32(A))) = 2
				n = z
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = n
		B = k
	} else {
		B = 19
	}
	m.StepsLeft = g
	return B
}
func Fn21868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, v, f, b, w, e, d, k, l, x, g, y, n, h, i, j int32
	var o, p, z, q, r, s, A, B, C int32
	var t int64
	u = l1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = c - 1
	b = Fn21377(m, v, base.I64_extend_i32_u(f+53))
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8388608
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(e)
	d = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f != 0 {
		goto c
	}
d:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d))) = uint8(l)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k - x
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[121]))))
	if y < l {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if uint32(B) < 2 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn21886(m, l0, b, l2)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
c:
	base.MemoryCopy(m, d, k, f)
	goto d
e:
	if g == 34 {
		goto g
	}
	n = 75497472
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if g == 91 {
		goto i
	}
	h = g
j:
	i = d
	j = 1
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+j))))
	if h == o {
		goto l
	}
	q = j
	r = o
m:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(r)
	s = 1
	i = i + s
	j = q + s
	goto k
g:
	n = 75497600
	goto h
i:
	h = 93
	goto j
n:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(A)
	goto f
l:
	p = j + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+p))))
	if z != h {
		goto n
	}
	q = p
	r = h
	goto m
}
func Fn22186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, c, q, r, s, h, t, u, v, w, x, y, d, z, A int32
	var e, i, j, B, C, D, k, E, l, F, G, H, f, I, J, n int32
	var o int64
	_ = w
	p = m.G0
	g = 32
	c = p - g
	m.G0 = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if q&g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn22028(m, l2)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	h = Fn21549(m, s, l3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if h != 0 {
		goto c
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 14195
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	if l2 != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < d {
		goto g
	}
h:
	m.StepsLeft = b - 1
	E = Fn22028(m, l1)
	a = m.M
	b = m.StepsLeft
	if E <= 65 {
		goto i
	}
j:
	l = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	f = Fn21677(m, G, H, base.I64_extend_i32_u(l<<3))
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	if f == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = f + J<<3
	*(*int32)(unsafe.Add(a, uint32(n-4))) = l2
	*(*int32)(unsafe.Add(a, uint32(n-8))) = l1
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if u != 14135 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn21515(m, c+4, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if y != 0 {
		goto a
	}
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = A
	i = d
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if z == B {
		goto m
	}
n:
	k = i - 1
	if k != 0 {
		e = e + 8
		i = k
		goto l
	}
	goto h
m:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(j)+32)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if C == D {
		goto a
	}
	goto n
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto a
}
func Fn22284(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, d, k, g, s int64
	var e, h, t, u, l, f, v, w, x, y, c, z, n, A, B, C int32
	var D, E, o, p, F, G, H, I, J, K int32
	var i float64
	_, _ = y, G
	j = 0
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if h&36 != 0 {
		goto d
	}
	if h&8 != 0 {
		goto e
	}
	if h&18 == 0 {
		d = j
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if t == 0 {
		d = j
		goto a
	}
	u = m.G0
	l = 16
	f = u - l
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	m.StepsLeft = b - 1
	y = Fn21510(m, v, f+8, w, x)
	a = m.M
	b = m.StepsLeft
	r = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + l
	d = r
a:
	k = 0
	if k < d {
		goto f
	}
	g = k
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = int64(*(*int32)(unsafe.Add(a, uint32(z)+128)))
	if uint64(g) <= uint64(s) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	m.StepsLeft = b - 1
	G = Fn21418(m, c, 8651065, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if J&1 != 0 {
		goto i
	}
c:
	m.StepsLeft = b
	return
d:
	q = *(*int64)(unsafe.Add(a, uint32(e)))
	d = q
	goto a
e:
	i = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(i, float64(-9.223372036854775e+18)) != 0 {
		goto j
	}
	if base.F64_gt(i, float64(9.223372036854775e+18)) != 0 {
		goto k
	}
	d = base.I64_trunc_sat_f64_s(i)
	goto a
j:
	d = int64(-9223372036854775807 - 1)
	goto a
k:
	d = 9223372036854775807
	goto a
f:
	g = d
	goto g
h:
	n = base.I32_wrap_i64(g)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if A&144 == 0 {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn21472(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
n:
	D = 1040
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(D)
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	o = 0
	if o < n {
		goto o
	}
	p = o
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(F)
	m.StepsLeft = b
	return
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B == 0 {
		goto n
	}
	goto m
b:
	m.StepsLeft = b
	return
o:
	p = n
	goto p
i:
	m.StepsLeft = b - 1
	Fn21481(m, l0, 8651065, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn22588(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn728(m, p, 8389946, c+32)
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
	x = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if h&128|base.B2i32(x != 1) == 0 {
		goto e
	}
	if h&256 == 0 {
		k = e
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn22478(m, d)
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
	E = *(*int32)(unsafe.Add(a, _consts[124]))
	m.StepsLeft = b - 1
	F = Fn545(m, E, 0, 8666816, c+16)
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
	u = *(*int32)(unsafe.Add(a, _consts[122]))
	g = 0
	m.StepsLeft = b - 1
	v = Fn545(m, u, g, 8459427, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, _consts[122]))
	i = 0
	m.StepsLeft = b - 1
	z = Fn545(m, y, i, 8398984, i)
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
	I = Fn22589(m, k+208, H)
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
	O = Fn22645(m, N, c+44)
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
	Q = *(*int32)(unsafe.Add(a, _consts[124]))
	m.StepsLeft = b - 1
	R = Fn545(m, Q, 0, 8524179, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4982(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, u, e, v, w, x, f, i, y, j, z int32
	var A, B, k, C, D, g, l, E, n, F, h, G, o, H, I, d int32
	_ = C
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	q = Fn1938(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	m.StepsLeft = b - 1
	Fn1930(m, c, l1, c+12)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1939(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = -1
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	if v != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn22637(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[17]))
	if x != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if o&65280 != 0 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i&64 != 0 {
		d = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j != 0 {
		d = e
		goto a
	}
	if i&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = e
	goto a
g:
	m.StepsLeft = b - 1
	Fn23726(m, f)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
d:
	B = *(*int32)(unsafe.Add(a, _consts[124]))
	k = 0
	m.StepsLeft = b - 1
	C = Fn545(m, B, k, 8987314, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if l&64 != 0 {
		d = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	n = E - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if n != 0 {
		d = e
		goto a
	}
	if l&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4982(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	d = e
	goto a
h:
	m.StepsLeft = b - 1
	Fn23726(m, g)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
e:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	goto f
}
func Fn22657(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, f, o, p, q, r, g, s, h, t, u, v, i, w, x int32
	var y, d, e, z, j, A, B, C, D, k, l int32
	n = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if n == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	*(*int64)(unsafe.Add(a, _consts[126])) = 0
	c = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = c
	f = 46008280
	m.StepsLeft = b - 1
	o = Fn4552(m, f, 8940049, 3)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(base.B2i32(o != c))
	m.StepsLeft = b - 1
	p = Fn4552(m, f, 8798105, 4)
	a = m.M
	b = m.StepsLeft
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(q)
	*(*uint8)(unsafe.Add(a, _consts[129])) = uint8(base.B2i32(p != c))
	*(*uint16)(unsafe.Add(a, _consts[130])) = uint16(c)
	m.StepsLeft = b - 1
	Fn4555(m, 46130044, 5, 14639, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4555(m, 46130000, 5, g, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = b - 1
	Fn4555(m, 46130092, 5, h, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if u == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, _consts[132])) = 0
	l = 0
	*(*int32)(unsafe.Add(a, _consts[133])) = l
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(l)
	goto c
a:
	m.StepsLeft = b
	return
d:
	v = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	i = Fn5038(m, v, 12)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[136]))
	y = *(*int32)(unsafe.Add(a, _consts[137]))
	d = y
	e = x * 24
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		*(*int32)(unsafe.Add(a, _consts[138])) = i
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if z != 0 {
		goto g
	}
h:
	k = 24
	d = d + k
	e = e - k
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+60))
	m.StepsLeft = b - 1
	B = Fn5038(m, A, 8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+232))
	*(*int32)(unsafe.Add(a, uint32(i+D*12)+8)) = B
	goto h
}
func Fn22663(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, A, d, q, r, k, l, B, C, s, e, D, E, h, F, n int32
	var G, H, I, J, K, L, N, O, t, u, P, Q, R, i, f, S int32
	var T, v, w, o, U, j, V, g, W, X, x, y, z, Y, c int32
	_ = Q
	p = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	q = *(*int32)(unsafe.Add(a, _consts[139]))
	if q != 0 {
		goto d
	}
	r = 46101808
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	if k == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != 0 {
		goto g
	}
h:
	r = k + 32
	goto e
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
c:
	if e == 0 {
		goto i
	}
	h = e + 16
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = 0
	m.StepsLeft = b - 1
	G = Fn22655(m, h, F, l0, n, 8, n, n)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		c = p
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn425(m, 8808704, 24)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	N = Fn1445(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		c = -1
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	m.StepsLeft = b - 1
	u = Fn3211(m, h, 8797458, 26, d+12, t)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if u == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w != 0 {
		goto l
	}
	o = e
m:
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	j = Fn22659(m, u, o+16, U, l0, 0, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		c = j
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if W&64 != 0 {
		c = j
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	x = X - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		c = j
		goto a
	}
	y = g
	z = j
n:
	m.StepsLeft = b - 1
	Fn4982(m, y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	c = z
	goto a
d:
	s = q
o:
	e = s
	goto c
p:
	C = *(*int32)(unsafe.Add(a, uint32(l)+104))
	s = C
	goto o
f:
	e = 0
	goto c
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if B != 1 {
		goto p
	}
	goto h
i:
	m.StepsLeft = b - 1
	D = Fn5039(m, 8570487)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = D
		c = -1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	K = Fn5039(m, 8552995)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	c = -1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.StepsLeft = b - 1
	Q = Fn4496(m, l1, 0, 9003682, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	i = -1
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		c = i
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if S&64 != 0 {
		c = i
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	v = T - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v == 0 {
		y = f
		z = i
		goto n
	}
	c = i
	goto a
l:
	o = w
	goto m
}
func Fn22665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, g, h, e, i, j, f, k, l, n, r, s, o, t, u int32
	var p, v, w, d int32
	_, _ = t, v
	q = m.G0
	b = q - 80
	m.G0 = b
	if l2 != 0 {
		goto d
	}
e:
	g = 9
	h = 8558938
	if l0 != 0 {
		goto f
	}
	i = h
	j = g
g:
	if l1 != 0 {
		goto h
	}
	k = g
	l = h
i:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 44678432
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 44676464
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 44676448
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	n = k + j + 6643
	*(*int32)(unsafe.Add(a, uint32(b+24))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 44675696
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 44673712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 44673696
	m.StepsLeft = c - 1
	r = Fn4498(m, n, 8511570, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto e
c:
	d = 0
	goto b
j:
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	p = 0
	m.StepsLeft = c - 1
	v = Fn4496(m, l2, p, 8747834, b+48)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = p
	goto b
k:
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	o = 0
	m.StepsLeft = c - 1
	t = Fn4496(m, l2, o, 8747731, b - -64)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = o
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 401 <= uint32(e) {
		goto k
	}
	i = l0 + 16
	j = e
	goto g
h:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 401 <= uint32(f) {
		goto j
	}
	k = f
	l = l1 + 16
	goto i
a:
	m.StepsLeft = c
	return 0
}
func Fn22715(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, c, y, z, A, B, C, D, E, F, G, i, H, j int32
	var I, e, k, l, n, g, J, K, L, f, o, p, q, r, s, N int32
	var O, P, h, t, u, Q, v, R, S, T, U int32
	_ = E
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(x-32)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	A = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	B = Fn728(m, z, 8611964, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	if y == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if G == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if j == 0 {
		goto e
	}
	g = j
f:
	J = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if J == 0 {
		goto g
	}
	f = g
h:
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	p = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if f != c {
		goto i
	}
	q = f
	r = o + 32
	s = p
j:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	h = q
	t = s
	u = 0
k:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, _consts[13])) = Q
	v = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn509(m, l1, v, R, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = A
	T = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = u
	U = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = t
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	D = *(*int32)(unsafe.Add(a, _consts[140]))
	m.StepsLeft = b - 1
	E = Fn524(m, D, 8530527, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	N = *(*int32)(unsafe.Add(a, uint32(f)+48))
	O = *(*int32)(unsafe.Add(a, uint32(N)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = c + 144
	h = f
	t = p
	u = O
	goto k
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+48))
	H = *(*int32)(unsafe.Add(a, uint32(i)+32))
	q = c
	r = i + 32
	s = H
	goto j
e:
	I = *(*int32)(unsafe.Add(a, uint32(c)+128))
	e = I
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if k != 0 {
		e = k
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if l != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e
	g = e
	goto f
m:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = n
	goto n
g:
	m.StepsLeft = b - 1
	K = Fn222(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
	goto h
}
func Fn22738(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = 46130588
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
	n = Fn5004(m)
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
	q = 46130592
k:
	i = base.B2i32(d != 1022)
	j = 1
	k = p
	l = q
	goto c
j:
	q = 46130596
	goto k
f:
	i = u
	j = v
	k = p
	l = 46130592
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
func Fn22833(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, z, f, d, h, A, B, i, C, j, D, E, k int32
	var g, F, l, G, e, n, o, p, H, q, I, J, r, s, t, K int32
	var L, N, u, O, P, Q, R, v, S, T, U, V, W, X, Y, Z int32
	_ = X
	w = m.G0
	c = w - 48
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	m.StepsLeft = b - 1
	y = Fn728(m, x, 8838992, c+16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	D = *(*int32)(unsafe.Add(a, _consts[141]))
	if d != D {
		e = 0
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	k = *(*int32)(unsafe.Add(a, uint32(E)+100))
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if g != F {
		e = 0
		goto d
	}
	l = 16
	m.StepsLeft = b - 1
	G = Fn4747(m, j+l, g, k+l, g)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(G == 0)
d:
	n = f - 24
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = 0
	if base.B2i32(o == p)|base.B2i32(e == p) != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(f-32)))
	m.StepsLeft = b - 1
	q = Fn199(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q != 0 {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	r = J
h:
	s = 0
	if e&base.B2i32(r == s) == s {
		goto c
	}
	t = c + 24
	m.StepsLeft = b - 1
	K = Fn737(m, t, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	u = Fn199(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn22720(m, d, u, 0, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, t)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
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
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	if h != 0 {
		goto i
	}
j:
	i = 0
	m.StepsLeft = b - 1
	Fn4521(m, i, 8459948, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	B = *(*int32)(unsafe.Add(a, _consts[140]))
	if A == B {
		goto b
	}
	goto j
g:
	m.StepsLeft = b - 1
	Fn22720(m, d, q, 0, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
c:
	R = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	v = Fn4553(m, d+44, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if v != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	W = *(*int32)(unsafe.Add(a, _consts[140]))
	m.StepsLeft = b - 1
	X = Fn545(m, W, 0, 8424744, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
f:
	r = o
	goto h
k:
	m.StepsLeft = b - 1
	Fn22720(m, d, v, 0, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22936(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, h, i, u, v, j, w, x, y, k, z, A int32
	var e, g, B, C, d, D, f, E, l, n, o, F, G, H, I, J int32
	var K, p int32
	_ = J
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if h == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	x = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	k = *(*int32)(unsafe.Add(a, _consts[142]))
	z = *(*int32)(unsafe.Add(a, uint32(k)+20))
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	e = A
	g = z * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+84))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C != int32(uint32(D)>>8) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if l&65280 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n&15 != 8 {
		goto h
	}
	o = 0
i:
	if o == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4702(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	J = Fn4588(m, H, I, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	p = 24
	e = e + p
	g = g - p
	goto g
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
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
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	if i != 0 {
		goto k
	}
l:
	j = 0
	m.StepsLeft = b - 1
	Fn4521(m, j, 8459948, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = *(*int32)(unsafe.Add(a, _consts[140]))
	if u == v {
		goto b
	}
	goto l
h:
	o = n & 128
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
	goto d
}
func Fn23042(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, l, n, g, o, h, i, p, q, r, s, t, u, v int32
	var w, x, e, y, z, A, B, C, D, j, E, f int32
	var F int64
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	m.StepsLeft = b - 1
	d = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 5642809480346686303
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	g = c + 4
	m.StepsLeft = b - 1
	Fn23043(m, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = c + 8
	m.StepsLeft = b - 1
	i = Fn1915(m, h, c+28, l0+l1, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn1909(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
d:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if t != 0 {
		goto e
	}
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if v == 1 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	e = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = 778
	z = 46130928
	*(*int32)(unsafe.Add(a, _consts[144])) = e
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = F
	m.StepsLeft = b - 1
	Fn4589(m, 46101656, d, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if C&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	j = D - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	f = 0
	m.StepsLeft = b
	return f - base.B2i32(i == f)&base.B2i32(l1 != f)
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn4698(m, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto d
e:
	m.StepsLeft = b - 1
	Fn4698(m, 46130928)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	w = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	goto h
}
func Fn23072(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn728(m, l, 9010763, d)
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
	q = Fn23067(m, 8632761, 0)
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
	g = *(*int32)(unsafe.Add(a, _consts[145]))
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	f = Fn5030(m, e&-8+24)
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
	c = Fn5007(m)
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
	D = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	w = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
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
	Fn4982(m, c)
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
func Fn23184(m *base.Module, l0 int32) int32 {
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
	c = Fn23132(m, x, y)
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
	P = Fn5496(m, O, f, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = P
d:
	m.StepsLeft = b - 1
	Fn6231(m, c, k, 0)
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
	q = Fn5492(m, A, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6233(m, c, q)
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
func Fn23288(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, q, r, d, s, t, g, u, v, h, w, i int32
	var j, e, f, x, k, y, z int32
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	m.StepsLeft = b - 1
	p = Fn728(m, n, 8621603, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch s - 1 {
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
	default:
	}
	m.StepsLeft = b - 1
	Fn698(m, 2, 8446432, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(d-276)))
	m.StepsLeft = b - 1
	e = Fn23713(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5030(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	k = f + 16
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(y)
	goto a
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d-9))))
	if w != 0 {
		goto j
	}
	i = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto a
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d-11))))
	if v != 0 {
		goto l
	}
	h = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
e:
	u = *(*int32)(unsafe.Add(a, uint32(d-28)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto a
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d-8))))
	if t != 0 {
		goto n
	}
	g = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto a
n:
	g = 3
	goto o
l:
	h = 3
	goto m
j:
	i = 3
	goto k
h:
	base.MemoryCopy(m, k, j, e)
	goto i
}
func Fn23322(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, v, c, w, x, y, z, h, o, d, A, B, C, g, D, E int32
	var F, p, G, H, I, J, q, e, K, L, i, N, j, k, l, r int32
	var O, s, f, P, t, u, Q int32
	n = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = n
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 12
	m.StepsLeft = a - 1
	x = Fn728(m, w, 9009303, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = z - 16
	o = *(*int32)(unsafe.Add(b, uint32(h)))
	if o != 0 {
		goto f
	}
	u = 0
	m.StepsLeft = a - 1
	Fn4521(m, u, 8650268, u)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	d = o
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		e = -1
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if A != 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+64))
	if g == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if D != 1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)+16))
	switch E - 2 {
	case 0, 2:
		goto c
	default:
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(g)+58)))
	if F&1 != 0 {
		goto c
	}
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	p = Fn5802(m, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p != 1 {
		q = p
		goto j
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+64))
	if H != g {
		goto i
	}
c:
	m.StepsLeft = a - 1
	I = Fn5802(m, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = I
j:
	e = q
e:
	K = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if base.B2i32(K == 0)|base.B2i32(e != 1) != 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	i = Fn5836(m, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if i == j {
		goto l
	}
	if i == 0 {
		goto m
	}
	if j == 0 {
		goto n
	}
	k = i
	l = j
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if r != O {
		goto p
	}
	s = 1
	if r != 0 {
		k = k + s
		l = l + s
		goto o
	}
	f = 1
d:
	if f != 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(b, uint32(h)))
	d = P
	goto g
k:
	if e == -1 {
		goto r
	}
	if e != 0 {
		goto s
	}
	t = 2
t:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = t
	goto b
h:
	m.StepsLeft = a - 1
	B = Fn5813(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
	goto e
l:
	f = 1
	goto d
m:
	f = 0
	goto d
n:
	f = 0
	goto d
p:
	f = 0
	goto d
q:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
r:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
s:
	t = 3
	goto t
}
func Fn23369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, r, g, f, s, t, u, v, w, x, i, j, y, k, z, A int32
	var B, C, d, D, E, c, F, G, l, H, I, J, K, L, n, o int32
	var N, O, P, Q, R, S, T, p, U, V, q, W, X, Y, e int32
	_, _ = F, X
	h = 0
	r = m.G0
	g = r - 16
	m.G0 = g
	f = -1
	if base.B2i32(l0 == h)|base.B2i32(l2 == h) != 0 {
		e = f
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if s == 0 {
		e = f
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if t == 0 {
		e = f
		goto b
	}
	if l1 != 0 {
		goto c
	}
	i = 0
d:
	m.StepsLeft = a - 1
	j = Fn5088(m, i, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn23367(m, l0, j)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	m.T0[A].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k < 0 {
		e = f
		goto b
	}
	if l3 != 0 {
		goto e
	}
f:
	e = k
b:
	m.G0 = g + 16
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	u = Fn5074(m, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn5088(m, u, 8913361)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		i = w
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	C = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	d = m.T0[C].(func(*base.Module, int32) int32)(m, 12)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	l = Fn5074(m, 8488963)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l1 != 0 {
		goto h
	}
	n = l
i:
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	m.StepsLeft = a - 1
	o = Fn5074(m, l3)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = o
	if o == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if p == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(b, uint32(p)))
	V = *(*int32)(unsafe.Add(b, uint32(U)))
	q = V
l:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = q
	W = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	X = Fn5371(m, W, d)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto f
g:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(g))) = 9057288
	c = 0
	m.StepsLeft = a - 1
	F = Fn5542(m, c, c, c, E, c, 25, 2, 3, c, c, c, c, c, 8524179, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = f
	goto b
h:
	m.StepsLeft = a - 1
	I = Fn5088(m, l, 8913361)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn5088(m, I, l1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = K
	goto i
j:
	m.StepsLeft = a - 1
	Fn23349(m, l0, 2, 9057288)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(d)))
	Q = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	m.T0[Q].(func(*base.Module, int32))(m, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	m.T0[S].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = f
	goto b
k:
	q = 0
	goto l
}
func Fn23648(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, l, n, o, i, j, p, q, r, d, e, s, t int32
	var u, v, c, k int32
	a = l1
	if l0 == 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
	k = 1
d:
	return k
b:
	return 0
c:
	if uint32(a) <= 127 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, _consts[150]))
	if f != 0 {
		goto f
	}
	g = 62910020
	*(*int32)(unsafe.Add(b, _consts[150])) = g
	h = g
g:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l == 0 {
		goto h
	}
	if uint32(a) <= 2047 {
		goto i
	}
	if base.B2i32(a&-8192 != 57344)&base.B2i32(55296 <= uint32(a)) == 0 {
		goto j
	}
	if uint32(a-65536) <= 1048575 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, _consts[24])) = 25
	c = -1
a:
	k = c
	goto d
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
f:
	h = f
	goto g
h:
	if a&-128 != 57216 {
		goto l
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
i:
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(n)
	o = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	c = 2
	goto a
j:
	i = 63
	j = 128
	p = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(q)
	r = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(r)
	c = 3
	goto a
k:
	d = 63
	e = 128
	s = a&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(s)
	t = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
	u = int32(uint32(a)>>6)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(u)
	v = int32(uint32(a)>>12)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
	c = 4
	goto a
}
func Fn23650(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, e, X, d, Y, Z, aa, ab, ac, t, u, v, ad, i, k, ae int32
	var w, x, y, z, l, A, n, f, g, j, B, af, C, D, E, F int32
	var c, G, H, I, ag, J, o, p, K, L, ah, N, ai, aj, O, P int32
	var Q, ak, R, S, al, h, T, U, am, an, q, V, r, s int32
	_, _ = ai, ak
	W = m.G0
	e = W - 32
	m.G0 = e
	X = 8799637
	d = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	if Y == d&255 {
		goto e
	}
	Z = 8799638
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if aa == d&255 {
		f = Z
		g = 3
		goto a
	}
	ab = 8799639
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if ac == d&255 {
		f = ab
		g = 2
		goto a
	}
	t = 1
	u = 8799640
	v = d & 255
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if base.B2i32(v == ad)|1 == 0 {
		goto f
	}
	A = u
	n = t
g:
	if n == 0 {
		goto h
	}
	f = A
	g = n
a:
	j = f
	B = g
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if d&255 == af {
		goto j
	}
	C = 1
	D = B - C
	if D != 0 {
		j = j + C
		B = D
		goto i
	}
h:
	E = 0
k:
	if E == 0 {
		goto l
	}
	F = 0
	m.StepsLeft = b - 1
	c = Fn23725(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == F {
		s = F
		goto c
	}
	G = 0
	base.MemoryFill(m, c, G, int32(112))
	H = 43
	m.StepsLeft = b - 1
	I = Fn23705(m, l1, H)
	a = m.M
	b = m.StepsLeft
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ag == H {
		goto m
	}
	J = G
n:
	if J == 0 {
		goto o
	}
	p = 0
p:
	K = 101
	m.StepsLeft = b - 1
	L = Fn23705(m, l1, K)
	a = m.M
	b = m.StepsLeft
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ah == K {
		goto q
	}
	N = 0
r:
	if N != 0 {
		goto s
	}
	O = d
t:
	if O&255 == 97 {
		goto u
	}
	S = p
v:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if S&8 != 0 {
		goto d
	}
	al = m.G0
	h = al - 32
	m.G0 = h
	m.StepsLeft = b - 1
	T = Fn23526(m, l0, h+8)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		q = T
		goto b
	}
	U = 59
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if am != 2 {
		q = U
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if an&36 != 0 {
		q = U
		goto b
	}
	V = 1
w:
	m.G0 = h + 32
	if V == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 15355
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 15356
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 15357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15358
	r = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = r
	if r != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[155])) = c
	s = c
c:
	m.G0 = e + 32
	m.StepsLeft = b
	return s
e:
	f = X
	g = 4
	goto a
f:
	i = u
	k = t
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	w = ae ^ v*16843009
	x = -2139062144
	if (16843008-w|w)&x != x {
		f = i
		g = k
		goto a
	}
	y = 4
	z = i + y
	l = k - y
	if 3 < uint32(l) {
		i = z
		k = l
		goto z
	}
	A = z
	n = l
	goto g
j:
	E = j
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[24])) = 28
	s = 0
	goto c
m:
	J = I
	goto n
o:
	if d == 114 {
		goto A
	}
	o = 4
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = o
	goto p
A:
	o = 8
	goto B
q:
	N = L
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	m.StepsLeft = b - 1
	ai = Fn23508(m, l0, 2, e+16)
	a = m.M
	b = m.StepsLeft
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	O = aj
	goto t
u:
	P = 0
	m.StepsLeft = b - 1
	Q = Fn23508(m, l0, 3, P)
	a = m.M
	b = m.StepsLeft
	if Q&1 == P {
		goto C
	}
D:
	R = p | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	S = R
	goto v
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = Q | 1
	m.StepsLeft = b - 1
	ak = Fn23508(m, l0, 4, e)
	a = m.M
	b = m.StepsLeft
	goto D
b:
	*(*int32)(unsafe.Add(a, _consts[24])) = q
	V = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = c
	goto y
}
func Fn23793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, n, l7)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 524550, o, o)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, f, l7)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 524550, g, g)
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
	t = Fn10835(m, l0, l1, l2, 408, l8, 0, 5997, l5, l6, 6005, 6006)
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
	e = Fn8890(m, y, l1)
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
	k = Fn7014(m, l2, d+12)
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
	J = Fn6338(m, e, I, k)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn11758(m, L, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn6327(m, e)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, h, 8713795)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 786690, i, i)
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
	A = Fn6327(m, e)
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
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8562516)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11752(m, 57, 524345, l, l)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn6327(m, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn23978(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, l, A, n, o, B, C, d, D, E, F, G, p, q int32
	var r, s, e, f, H, t, u, I, J, g, h, i, j, K, L, k int32
	var N, v, O, P, Q, R, w, S, x int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 2 {
		goto e
	}
	o = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 9 {
		goto f
	}
g:
	p = 1
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	if q != 0 {
		goto h
	}
	r = 9
i:
	if q != 0 {
		goto j
	}
	s = 14
k:
	g = p
	h = r
	i = o
	j = s
b:
	m.StepsLeft = b - 1
	Fn691(m, h, g, 0, j, i)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	m.StepsLeft = b - 1
	Fn3101(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if k == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Q = Fn3180(m, f, l2, 2, c+8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = Q
n:
	m.StepsLeft = b - 1
	Fn3104(m, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if w != 0 {
		goto o
	}
	x = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto l
q:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = L
	goto c
e:
	l = 2
	m.StepsLeft = b - 1
	Fn690(m, l, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		n = 0
		g = n
		h = 1
		i = 0
		j = n
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	e = l0 - -64
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto r
	}
	u = 2
	m.StepsLeft = b - 1
	I = Fn715(m, e, c+12, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto q
	}
	g = u
	h = 9
	i = e
	j = 0
	goto b
f:
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[20]))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == F {
		goto d
	}
	m.StepsLeft = b - 1
	Fn697(m, 1, 8726504, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	r = p
	goto i
j:
	s = 0
	goto k
r:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	k = t
	goto c
m:
	v = 0
	m.StepsLeft = b - 1
	O = Fn3180(m, f, l2, v, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = O
	goto n
o:
	x = -1
	goto p
}
