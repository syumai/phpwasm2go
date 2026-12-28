package p33

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p27"
	"math"
	"unsafe"
)

func Fn52(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, l, t, J, K, L, N, u, v, w int64
	var O, c, x, y, z, A, f, P, i, Q, R, n, o, S, T, B int32
	var g, U, d, V, W, X, Y, Z, aa, h, C, D, ab, ac, j, E int32
	var p, k, F, q, e, r, G, H, I int32
	_, _ = L, U
	s = 0
	O = m.G0
	c = O - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	x = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	y = l0
	z = x
	l = s
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(z) <= uint32(y) {
		goto b
	}
	A = 16
	f = c + A
	P = m.G0
	i = P - A
	m.G0 = i
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(R) <= uint32(Q) {
		o = 0
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn46(m, f, i+8)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		o = n
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(i)+8))
	J = int64(uint64(t) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(J)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = base.I32_wrap_i64(t) & 7
	o = n
c:
	m.G0 = i + 16
	if o == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if S == 1 {
		goto e
	}
	d = c + 16
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch V {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	case 5:
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = aa
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	C = h
j:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(D) < uint32(C) {
		goto k
	}
l:
	u = l
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = ac
	z = ab
	l = u
	goto d
n:
	if l == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	k = c + 4
	F = 8483422
	m.StepsLeft = b - 1
	q = Fn6393(m, F)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto p
	}
q:
	e = k
r:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	v = base.I64_extend_i32_u(G) | base.I64_extend_i32_u(r)<<32
t:
	w = v
u:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I != 0 {
		goto v
	}
w:
	m.G0 = c + 32
	m.StepsLeft = b
	return w
b:
	goto n
e:
	T = m.G0
	B = 16
	g = T - B
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	m.StepsLeft = b - 1
	U = Fn46(m, f, g+8)
	a = m.M
	b = m.StepsLeft
	K = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + B
	u = K
	goto m
i:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	h = Z + 4
	goto a
h:
	m.StepsLeft = b - 1
	N = Fn40(m, d)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = Y + base.I32_wrap_i64(N)
	goto a
g:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	h = X + 8
	goto a
f:
	m.StepsLeft = b - 1
	L = Fn40(m, d)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	C = W
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	j = c + 4
	E = 8488678
	m.StepsLeft = b - 1
	p = Fn6393(m, E)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto x
	}
y:
	e = j
	goto r
x:
	m.StepsLeft = b - 1
	Fn47(m, j, 15, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn48(m, j, base.I64_extend_i32_u(p))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn49(m, j, E, p)
	a = m.M
	b = m.StepsLeft
	goto y
p:
	m.StepsLeft = b - 1
	Fn47(m, k, 15, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn48(m, k, base.I64_extend_i32_u(q))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn49(m, k, F, q)
	a = m.M
	b = m.StepsLeft
	goto q
s:
	if r == 0 {
		v = 0
		goto t
	}
	m.StepsLeft = b - 1
	Fn6405(m, r)
	a = m.M
	b = m.StepsLeft
	H = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	w = 0
	goto u
v:
	m.StepsLeft = b - 1
	Fn6405(m, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto w
}
func Fn84(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	an = Fn83(m, am, l1, l2)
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
	n = Fn3091(m, l)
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
	Fn4373(m, 8510350, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	f = g
	goto a
c:
	j = 8593637
	goto e
h:
	C = 8593637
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
	y = Fn3091(m, h)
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
	B = 8593637
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	goto s
w:
	B = 8558608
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
	F = 8455274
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
	v = Fn3091(m, u)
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
	Fn4373(m, 8493737, c+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	f = p
	goto a
d:
	s = 8593637
	goto i
l:
	O = 8593637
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
	J = Fn3091(m, q)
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
	N = 8593637
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	goto E
I:
	N = 8558608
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
	R = 8455274
L:
	T = R
	goto G
K:
	R = Q + 16
	goto L
}
func Fn85(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = Fn82(m, am, l1, l2, l3)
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
	n = Fn3091(m, l)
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
	Fn4373(m, 8510350, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	f = g
	goto a
c:
	j = 8593637
	goto e
h:
	C = 8593637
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
	y = Fn3091(m, h)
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
	B = 8593637
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	goto s
w:
	B = 8558608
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
	F = 8455274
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
	v = Fn3091(m, u)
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
	Fn4373(m, 8493737, c+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	f = p
	goto a
d:
	s = 8593637
	goto i
l:
	O = 8593637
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
	J = Fn3091(m, q)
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
	N = 8593637
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	goto E
I:
	N = 8558608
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
	R = 8455274
L:
	T = R
	goto G
K:
	R = Q + 16
	goto L
}
func Fn119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, k, l, f, n, o, p, c, q, r, s, g, t, u, v int32
	var d, w, x, h, y, i int32
	var z, A int64
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if j == 0 {
		goto a
	}
	e = 11296552
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[2])) = k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if l != 0 {
		goto b
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if s != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	i = (y - h) >> 4
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 48
	i = 1
	goto f
b:
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if f == n {
		goto g
	}
	c = f
h:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = r + 16
	goto c
g:
	m.StepsLeft = b - 1
	Fn4543(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		c = p
		goto h
	}
i:
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if g == t {
		goto j
	}
	d = g
k:
	A = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = x + 16
	goto e
j:
	m.StepsLeft = b - 1
	Fn4543(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	d = v
	goto k
}
func Fn120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3107(m, p, h, q, c+16, d, d, d, d)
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
	u = *(*int32)(unsafe.Add(a, _consts[4]))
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
	y = Fn519(m, l, l, 8435832, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = j
d:
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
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
func Fn135(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn4365(m, 8192, 8566971, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if B == 0 {
		e = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b - 1
	Fn520(m, 8488955, c)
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
func Fn153(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, h, o, p, i, j, c, f, g, q, r, k, d, s, t int32
	var l, u int32
	var v int64
	n = m.G0
	e = n - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto c
	}
d:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	if p&64 != 0 {
		goto e
	}
	i = 1
f:
	j = h - 20
	c = j
	f = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != o+i {
		goto h
	}
	m.StepsLeft = a - 1
	Fn6405(m, j)
	b = m.M
	a = m.StepsLeft
	goto d
e:
	i = 2
	goto f
h:
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	k = r - 1
	*(*int32)(unsafe.Add(b, uint32(g))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6405(m, g)
	b = m.M
	a = m.StepsLeft
b:
	d = *(*int32)(unsafe.Add(b, uint32(c+12)))
	if d == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if s&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	l = t - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6405(m, d)
	b = m.M
	a = m.StepsLeft
a:
	v = *(*int64)(unsafe.Add(b, uint32(c+4)))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = v
	m.StepsLeft = a - 1
	Fn154(m, e+8, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = c + 20
		f = f + 1
		goto g
	}
	m.StepsLeft = a
	return
}
func Fn154(m *base.Module, l0 int32, l1 int32) {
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
	Fn4827(m, c)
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
	Fn4827(m, e)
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
	Fn154(m, d+8, l1)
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
	Fn6405(m, e)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a - 1
	Fn6405(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn166(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 1 {
	case 0:
		a = 51
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto b
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12, 13, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto m
	case 14:
		goto n
	case 15:
		goto o
	case 16:
		goto p
	case 17, 47:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	case 20:
		goto t
	default:
	}
	if l0 == 53 {
		goto b
	}
	if l0 == 170 {
		goto u
	}
o:
	return 52
a:
	return a
c:
	a = 70
	goto a
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	return 69
k:
	return 68
j:
	return 67
i:
	return 66
u:
	return 65
t:
	return 64
s:
	return 63
r:
	return 62
q:
	return 61
p:
	return 60
b:
	return 59
h:
	return 58
g:
	return 57
f:
	return 56
e:
	return 55
l:
	return 54
d:
	return 53
}
func Fn167(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, i, j, k, c, l, q, r, s, d, t, f, u, v int32
	var g, w, x, e, y, z, n, A, B int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if o&8 != 0 {
		goto d
	}
	i = 0
e:
	if h != 0 {
		goto f
	}
	j = 0
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = c + 48
	q = *(*int32)(unsafe.Add(a, uint32(c)+204))
	r = *(*int32)(unsafe.Add(a, uint32(c)+208))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	if s&4 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	d = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.MemoryCopy(m, d, l, int32(156))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if u&64 != 0 {
		g = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	g = d
b:
	m.StepsLeft = b - 1
	Fn3107(m, g, q, r, l1, h, j, i, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3833(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = p
	goto e
f:
	j = l0 + 48
	goto g
h:
	g = l
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn186(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, e, w, x, f, y, z, A, B, d, C, D, E, F, G int32
	var H, I, J, K, L, g, h, i, N, p, j, k, l, q, r, s int32
	var n, t, o, c int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u != 8 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 8 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+96))
	if x == z {
		goto d
	}
b:
	m.StepsLeft = b - 1
	A = Fn4335(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	m.StepsLeft = b
	return A
d:
	d = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	if C&128 == 0 {
		c = d
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	if D&128 == 0 {
		c = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+204))
	F = *(*int32)(unsafe.Add(a, uint32(f)+204))
	if E != F {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+208))
	H = *(*int32)(unsafe.Add(a, uint32(f)+208))
	if G != H {
		c = d
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	if I != J {
		c = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+60))
	L = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if K != L {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+56))
	h = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if g != h {
		goto f
	}
g:
	c = 0
a:
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b
	return 0
f:
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != N {
		c = d
		goto a
	}
	p = 16
	j = 0
	if i == j {
		o = j
		goto c
	}
	k = g + p
	l = h + p
	q = i
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if r == s {
		goto i
	}
	o = r - s
c:
	if o != 0 {
		c = d
		goto a
	}
	goto g
i:
	n = 1
	t = q - n
	if t != 0 {
		k = k + n
		l = l + n
		q = t
		goto h
	}
	o = j
	goto c
}
func Fn211(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, c, u, v, j, w, d, k, l, n, g, x, y, z, e int32
	var A, B, h, o, p, q, C, i, r, D, f, E int32
	var F int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn209(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if v == 0 {
		e = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if j == 0 {
		goto f
	}
	g = j
g:
	x = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if x != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn203(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if A == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	if B == 0 {
		goto c
	}
	h = e + 56
	o = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if o&65280 == 0 {
		f = h
		goto d
	}
	if o&255 == 10 {
		goto h
	}
	i = h
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
	f = i
d:
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l1))) = F
c:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if k != 0 {
		d = k
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if l != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	g = d
	goto g
k:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = n
	goto l
h:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = p + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if C == 0 {
		f = q
		goto d
	}
	i = q
	goto i
}
func Fn212(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, c, u, v, j, w, d, k, l, n, g, x, y, z, e int32
	var A, B, h, o, p, q, C, i, r, D, f, E int32
	var F int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn209(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if v == 0 {
		e = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if j == 0 {
		goto f
	}
	g = j
g:
	x = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if x != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn203(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if A == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if B == 0 {
		goto c
	}
	h = e + 72
	o = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if o&65280 == 0 {
		f = h
		goto d
	}
	if o&255 == 10 {
		goto h
	}
	i = h
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
	f = i
d:
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l1))) = F
c:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if k != 0 {
		d = k
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if l != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	g = d
	goto g
k:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = n
	goto l
h:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = p + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if C == 0 {
		f = q
		goto d
	}
	i = q
	goto i
}
func Fn217(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn4406(m)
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
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	A = Fn4437(m, x, z, c)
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
	Fn659(m)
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
	t = Fn4400(m, g+h, r, 8558608, 2, i+h, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto e
}
func Fn240(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, h, i, u, j, e, f, k, l, v, n, o, p, q, w int32
	var r, g, x, s, d, y, z, A, B, C int32
	t = m.G0
	c = t - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto d
	}
	if h == 0 {
		d = 1
		goto a
	}
	e = l0 + 48
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f == 6 {
		goto e
	}
	k = 1
	if f == k {
		d = f
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn678(m, e, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l != 0 {
		g = l
		goto c
	}
	n = 9
	o = e
	p = k
	q = 5
f:
	m.StepsLeft = b - 1
	Fn661(m, n, p, 0, q, o)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+112))
	m.StepsLeft = b - 1
	Fn768(m, y, z, B, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if x&64 != 0 {
		goto h
	}
	s = 262
i:
	d = s
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == 0 {
		d = 1
		goto a
	}
	g = r
	goto c
d:
	i = 1
	m.StepsLeft = b - 1
	Fn660(m, 0, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		j = 0
		n = i
		o = j
		p = 0
		q = j
		goto f
	}
b:
	m.StepsLeft = b
	return
h:
	s = 6
	goto i
}
func Fn285(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, j, k, l, f, n, o, g, p, q, r int32
	var d int64
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if i != 2 {
		m.G0 = b + 32
		m.StepsLeft = c
		return
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	m.StepsLeft = c - 1
	e = Fn4263(m, 11201656)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	l = k | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(l)
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	if f != 0 {
		goto b
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = o
	*(*int32)(unsafe.Add(a, _consts[8])) = l0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(g)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	m.StepsLeft = c - 1
	Fn269(m, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return
b:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = n
	goto c
}
func Fn288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, i, j, s, t, k, u, v, l, n, o, p, w int32
	var e int32
	var q, x, r, f int64
	g = 1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c <= g {
		goto b
	}
	h = c
c:
	d = l0 + 20
	i = h
	q = base.I64_extend_i32_s(l2)
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int64(*(*uint32)(unsafe.Add(b, uint32(d))))
	r = x*base.I64_extend_i32_s(l1) + q
	*(*uint32)(unsafe.Add(b, uint32(d))) = uint32(r)
	f = int64(uint64(r) >> 32)
	j = i - 1
	if j != 0 {
		d = d + 4
		i = j
		q = f
		goto d
	}
	if f == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c < s {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	k = Fn287(m, t+1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = v<<2 + 8
	if l != 0 {
		goto h
	}
i:
	if l0 != 0 {
		goto j
	}
a:
	e = k
k:
	*(*uint32)(unsafe.Add(b, uint32(e+c<<2+20))) = uint32(f)
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = c + 1
	m.StepsLeft = a
	return e
b:
	h = g
	goto c
e:
	m.StepsLeft = a
	return l0
f:
	e = l0
	goto k
g:
	m.StepsLeft = a
	return 0
h:
	n = 12
	base.MemoryCopy(m, k+n, l0+n, l)
	goto i
j:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if !(8 <= o) {
		p = o << 2
		w = *(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[10])))
		*(*int32)(unsafe.Add(b, uint32(l0))) = w
		*(*int32)(unsafe.Add(b, uint32(p)+uint32(_consts[10]))) = l0
		goto a
	}
	m.StepsLeft = a - 1
	Fn6405(m, l0)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn301(m *base.Module, l0 int32) int32 {
	t := m.M
	var a, n, f, o, g, c, p, h, d, q, i, e, r, j, b, s int32
	var k, l int32
	a = *(*int32)(unsafe.Add(t, uint32(l0)))
	if a&7 != 0 {
		goto b
	}
	o = a & 65528
	if o != 0 {
		goto c
	}
	g = 16
d:
	if o != 0 {
		goto e
	}
	c = int32(uint32(a) >> 16)
f:
	p = c & 255
	if p != 0 {
		goto g
	}
	h = g | 8
h:
	if p != 0 {
		goto i
	}
	d = int32(uint32(c) >> 8)
j:
	q = d & 15
	if q != 0 {
		goto k
	}
	i = h | 4
l:
	if q != 0 {
		goto m
	}
	e = int32(uint32(d) >> 4)
n:
	r = e & 3
	if r != 0 {
		goto o
	}
	j = i | 2
p:
	if r != 0 {
		goto q
	}
	b = int32(uint32(e) >> 2)
r:
	if b&1 != 0 {
		k = b
		l = j
		goto a
	}
	if b == 0 {
		goto s
	}
	s = 1
	k = int32(uint32(b) >> (uint(s) % 32))
	l = j + s
a:
	*(*int32)(unsafe.Add(t, uint32(l0))) = k
	return l
s:
	return 32
b:
	if a&1 != 0 {
		goto t
	}
	n = 2
	if a&n != 0 {
		goto u
	}
	f = n
v:
	k = int32(uint32(a) >> (uint(f) % 32))
	l = f
	goto a
t:
	return 0
u:
	f = 1
	goto v
c:
	g = 0
	goto d
e:
	c = a
	goto f
g:
	h = g
	goto h
i:
	d = c
	goto j
k:
	i = h
	goto l
m:
	e = d
	goto n
o:
	j = i
	goto p
q:
	b = e
	goto r
}
func Fn329(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, f, B, C, o, d, c, D, E, F, G, H, h, I, i, J int32
	var j, K, k, e, p, q, r, s, l, t, u, v, n, w, x, L int32
	var g, y, N, O, P, z, Q, R, S, T, U int32
	_, _, _, _ = F, O, R, T
	A = m.G0
	f = A - 16
	m.G0 = f
	if l1 != 1 {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+38)))
	if B != 1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	d = C
f:
	c = d + 16
	D = int32(*(*uint8)(unsafe.Add(b, _consts[12])))
	if D == 1 {
		goto g
	}
	if c&3 == 0 {
		e = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if H == 0 {
		goto h
	}
	h = d + 17
	if h&3 == 0 {
		e = h
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if I == 0 {
		g = h
		goto b
	}
	i = d + 18
	if i&3 == 0 {
		e = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if J == 0 {
		g = i
		goto b
	}
	j = d + 19
	if j&3 == 0 {
		e = j
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if K == 0 {
		g = j
		goto b
	}
	k = d + 20
	if k&3 != 0 {
		g = k
		goto b
	}
	e = k
a:
	p = e - 5
	q = e - 4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto i
	}
	v = s
	n = l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	L = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if L != 0 {
		v = x
		n = n + w
		goto j
	}
	g = x
b:
	y = g - c
k:
	N = *(*int32)(unsafe.Add(b, _consts[11]))
	m.StepsLeft = a - 1
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, y)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return
l:
	z = *(*int32)(unsafe.Add(b, _consts[11]))
	Q = int32(*(*uint8)(unsafe.Add(b, _consts[12])))
	if Q == 1 {
		goto m
	}
	m.StepsLeft = a - 1
	T = m.T0[z].(func(*base.Module, int32, int32) int32)(m, 8477999, 8)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	goto c
e:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if o == 0 {
		goto l
	}
	d = o
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(f))) = c
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = c
	E = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a - 1
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, 8542868, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
h:
	y = 0
	goto k
m:
	m.StepsLeft = a - 1
	R = m.T0[z].(func(*base.Module, int32, int32) int32)(m, 8542934, 15)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn358(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, j, p, d, k, g, l, n, h, c, q, e, r, i, f, s int32
	var t int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[14]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 96 <= uint32(k-g) {
		goto c
	}
	l = 112
	n = k - d
	if uint32(n) <= uint32(l) {
		goto d
	}
	h = n
e:
	m.StepsLeft = b - 1
	c = Fn4873(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[14])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 112
	e = c + 16
g:
	base.MemoryCopy(m, e, l0, int32(92))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r | 33554432
	i = e
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if s&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
a:
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b - 1
	j = Fn4825(m, 92)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		base.MemoryCopy(m, j, l0, int32(92))
		i = j
		goto h
	}
f:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 96
	e = g
	goto g
d:
	h = l
	goto e
}
func Fn425(m *base.Module, l0 int32, l1 int32) {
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
	Fn4371(m, f, 8398331, f)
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
	Fn659(m)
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
	c = Fn3094(m)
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
	Fn4371(m, 0, 8392257, d)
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
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn435(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, c, d, h, e, i, r, f, j, s, k, t, l int32
	var u, v, w, g, x int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n | 32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = p
	d = q
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = base.B2i32(d == 0)
	if d == 0 {
		g = h
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if e == 0 {
		goto b
	}
	if e == 10 {
		goto d
	}
	f = c
	j = e
e:
	if j != 7 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if s == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if t&32 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	v = Fn435(m, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	if v == 0 {
		g = h
		goto a
	}
b:
	c = c + (o<<1&8 ^ 24)
	d = d - 1
	goto c
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x & -33
	m.StepsLeft = b
	return g
a:
	goto h
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	f = i + 8
	j = r
	goto e
f:
	l = 0
	m.StepsLeft = b - 1
	Fn668(m, 2, 8394489, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = l
		goto a
	}
g:
	m.StepsLeft = b
	return 0
}
func Fn465(m *base.Module, l0 int32, l1 int32) {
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
	l = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if l != 0 {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	if q == 0 {
		goto d
	}
	r = 11295872
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	if f <= 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[19]))
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	d = s + t*(f-1)
f:
	if d != 0 {
		goto g
	}
	g = -1
h:
	*(*int32)(unsafe.Add(a, _consts[21])) = g
	v = 11295872
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = w - 1
	x = 11295888
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	if h <= 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, _consts[22]))
	z = *(*int32)(unsafe.Add(a, _consts[23]))
	e = y + z*(h-1)
j:
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[15])) = A
	*(*int64)(unsafe.Add(a, _consts[16])) = E
	B = 11295888
	C = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = C - 1
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn659(m)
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
	n = 11295848
	o = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	D = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto m
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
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
func Fn475(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, j, k, l, c, n, o, p, e, q, f, r, g, s int32
	var t, u int32
	h = m.G0
	d = h - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+27)))
	if l&2 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn3122(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if g == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	t = Fn4433(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	c = Fn3094(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8392257, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto a
}
func Fn482(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, i, j, k, l, n, o, p, d, q, r, s, t, u int32
	var f, v, g, w, x int32
	_ = t
	e = 0
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	j = Fn698(m, i, 8462658, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto c
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn483(m, c+8, 1, l, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn513(m, p, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d+16, r)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	g = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4547(m, c+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn557(m *base.Module, l0 int32) int32 {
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
	p = Fn580(m, 128)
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
	k = Fn568(m, i)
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
	B = Fn585(m, g, l)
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
	F = Fn569(m, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn573(m, 546, F, n)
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
	x = Fn569(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn573(m, 549, x, k)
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
func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, c, f, g, h, i, j, b, k int32
	e = l0
	m.StepsLeft = d - 1
	c = Fn566(m, 20)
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
				b = 11294912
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
func Fn590(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, s, f, ag, K, L, g, t, u, N, d, v, h, ah, O, P int32
	var i, w, x, Q, ai, R, y, S, j, z, A, T, aj, U, k, V int32
	var B, W, l, C, D, X, e, E, n, ak, Y, Z, o, F, G, aa int32
	var al, ab, H, ac, p, I, J, ad, am, ae, q, af, r int32
	c = l0
	s = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
		if f != 3 {
			break
		}
		ag = *(*int32)(unsafe.Add(b, uint32(c)+16))
		c = ag
		s = s + 24
		continue
		break
	}
	switch f + -64 {
	case 0, 1:
		r = 24
	case 2:
		r = 12
	default:
		if f&128 != 0 {
			K = 12
			L = *(*int32)(unsafe.Add(b, uint32(c)+8))
			g = L<<2 + K
			t = L
			u = c + K
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if t == 0 {
					r = g
					break
				}
				N = *(*int32)(unsafe.Add(b, uint32(u)))
				if N != 0 {
					d = N
					v = 0
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						h = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
						if h != 3 {
							break
						}
						ah = *(*int32)(unsafe.Add(b, uint32(d)+16))
						d = ah
						v = v + 24
						continue
						break
					}
					switch h + -64 {
					case 0, 1:
						k = 24
					case 2:
						k = 12
					default:
						if h&128 != 0 {
							O = 12
							P = *(*int32)(unsafe.Add(b, uint32(d)+8))
							i = P<<2 + O
							w = P
							x = d + O
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if w == 0 {
									k = i
									break
								}
								Q = *(*int32)(unsafe.Add(b, uint32(x)))
								if Q != 0 {
									m.StepsLeft = a - 1
									ai = Fn590(m, Q)
									b = m.M
									a = m.StepsLeft
									R = ai + i
								} else {
									R = i
								}
								i = R
								w = w - 1
								x = x + 4
								continue
								break
							}
						} else {
							y = 8
							S = int32(uint32(h) >> (uint(y) % 32))
							j = S<<2 + y
							z = S
							A = d + y
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if z == 0 {
									k = j
									break
								}
								T = *(*int32)(unsafe.Add(b, uint32(A)))
								if T != 0 {
									m.StepsLeft = a - 1
									aj = Fn590(m, T)
									b = m.M
									a = m.StepsLeft
									U = aj + j
								} else {
									U = j
								}
								j = U
								z = z - 1
								A = A + 4
								continue
								break
							}
						}
					}
					V = k + v + g
				} else {
					V = g
				}
				g = V
				t = t - 1
				u = u + 4
				continue
				break
			}
		} else {
			B = 8
			W = int32(uint32(f) >> (uint(B) % 32))
			l = W<<2 + B
			C = W
			D = c + B
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if C == 0 {
					r = l
					break
				}
				X = *(*int32)(unsafe.Add(b, uint32(D)))
				if X != 0 {
					e = X
					E = 0
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						n = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
						if n != 3 {
							break
						}
						ak = *(*int32)(unsafe.Add(b, uint32(e)+16))
						e = ak
						E = E + 24
						continue
						break
					}
					switch n + -64 {
					case 0, 1:
						q = 24
					case 2:
						q = 12
					default:
						if n&128 != 0 {
							Y = 12
							Z = *(*int32)(unsafe.Add(b, uint32(e)+8))
							o = Z<<2 + Y
							F = Z
							G = e + Y
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if F == 0 {
									q = o
									break
								}
								aa = *(*int32)(unsafe.Add(b, uint32(G)))
								if aa != 0 {
									m.StepsLeft = a - 1
									al = Fn590(m, aa)
									b = m.M
									a = m.StepsLeft
									ab = al + o
								} else {
									ab = o
								}
								o = ab
								F = F - 1
								G = G + 4
								continue
								break
							}
						} else {
							H = 8
							ac = int32(uint32(n) >> (uint(H) % 32))
							p = ac<<2 + H
							I = ac
							J = e + H
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if I == 0 {
									q = p
									break
								}
								ad = *(*int32)(unsafe.Add(b, uint32(J)))
								if ad != 0 {
									m.StepsLeft = a - 1
									am = Fn590(m, ad)
									b = m.M
									a = m.StepsLeft
									ae = am + p
								} else {
									ae = p
								}
								p = ae
								I = I - 1
								J = J + 4
								continue
								break
							}
						}
					}
					af = q + E + l
				} else {
					af = l
				}
				l = af
				C = C - 1
				D = D + 4
				continue
				break
			}
		}
	}
	m.StepsLeft = a
	return r + s
}
func Fn595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, ad, j, ae, k, af, A, l, ag, q, d, B, C, D, E int32
	var r, F, G, H, s, I, J, ah, f, g, ai, aj, K, ak, al, L int32
	var am, an, n, ao, o, ap, N, p, aq, t, e, O, P, Q, R, u int32
	var S, T, U, v, V, W, ar, h, i, w, X, x, as, y, at, au int32
	var Y, av, z, Z, aa, ab, aw, ax int32
	_, _ = ai, at
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l0&3 == 0 {
		d = l0
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ad == 0 {
		goto f
	}
	j = l0 + 1
	if j&3 == 0 {
		d = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		f = j
		goto b
	}
	k = l0 + 2
	if k&3 == 0 {
		d = k
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if af == 0 {
		f = k
		goto b
	}
	A = 3
	l = l0 + A
	if l&A == 0 {
		d = l
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ag == 0 {
		f = l
		goto b
	}
	q = l0 + 4
	if q&3 != 0 {
		f = q
		goto b
	}
	d = q
a:
	B = d - 5
	C = d - 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 4
	E = B + D
	r = C + D
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = r
		goto g
	}
	H = E
	s = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ah != 0 {
		H = J
		s = s + I
		goto h
	}
	f = J
b:
	g = f - l0
i:
	m.StepsLeft = b - 1
	ai = Fn4905(m, c+8, g, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	if g != 0 {
		goto j
	}
k:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = g
	L = 0
	m.StepsLeft = b - 1
	Fn596(m, c+8, l1, L, L)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	if l2&3 == 0 {
		e = l2
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if an == 0 {
		goto l
	}
	n = l2 + 1
	if n&3 == 0 {
		e = n
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ao == 0 {
		h = n
		goto d
	}
	o = l2 + 2
	if o&3 == 0 {
		e = o
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ap == 0 {
		h = o
		goto d
	}
	N = 3
	p = l2 + N
	if p&N == 0 {
		e = p
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aq == 0 {
		h = p
		goto d
	}
	t = l2 + 4
	if t&3 != 0 {
		h = t
		goto d
	}
	e = t
c:
	O = e - 5
	P = e - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 4
	R = O + Q
	u = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = u
		goto m
	}
	U = R
	v = u
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 1
	W = U + V
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ar != 0 {
		U = W
		v = v + V
		goto n
	}
	h = W
d:
	i = h - l2
o:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != 0 {
		goto p
	}
	y = i
q:
	m.StepsLeft = b - 1
	at = Fn4905(m, c+8, y, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	z = y
	Z = Y
	aa = av
r:
	if i != 0 {
		goto s
	}
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+z)+16)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = z
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	m.StepsLeft = b
	return ax
f:
	g = 0
	goto i
e:
	m.StepsLeft = b
	return 0
j:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(K)+12))
	base.MemoryCopy(m, K+ak+16, l0, g)
	goto k
l:
	i = 0
	goto o
p:
	X = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = X + i
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(x) < uint32(as) {
		z = x
		Z = w
		aa = X
		goto r
	}
	y = x
	goto q
s:
	base.MemoryCopy(m, Z+aa+16, l2, i)
	goto t
}
func Fn611(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = Fn4905(m, l0, e, 0)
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
	Fn596(m, l0, l1, 0, l2)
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
	z = Fn4905(m, l0, i, 0)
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
	Fn609(m, l0, l1, l2)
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
func Fn614(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, T, U, k, V, W, h, e, y, z, A, l, B, X, Y int32
	var Z, f, n, C, aa, D, ab, ac, ad, i, E, F, ae, G, af, H int32
	var j, ag, ah, ai, aj, I, ak, J, K, o, p, q, r, al, am, L int32
	var N, s, O, an, P, Q, t, u, v, w, ao, ap, R, S, x, c int32
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if T != 515 {
		c = d
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if U&1 != 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if V != 64 {
		c = d
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if W != 6 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+260))
	l = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if y == l {
		goto e
	}
	f = y
	n = z
f:
	C = *(*int32)(unsafe.Add(a, uint32(n)+264))
	aa = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aa == f {
		goto g
	}
	i = f
	E = n
h:
	F = *(*int32)(unsafe.Add(a, uint32(E)+84))
	ae = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if ae != i {
		goto i
	}
	G = 16
	m.StepsLeft = b - 1
	af = Fn4594(m, e+G, i, F+G, i)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto j
	}
	H = 3
k:
	j = H
b:
	if j != 2 {
		c = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if ah != 64 {
		c = d
		goto a
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if ai != 64 {
		c = d
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aj != 6 {
		c = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ak != 3 {
		c = d
		goto a
	}
	J = I + 16
	K = 8409139
	if J == K {
		goto l
	}
	o = J
	p = K
	q = 3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto n
	}
	r = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[24]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[24]))))
	if L == N {
		o = o + r
		p = p + r
		q = q - r
		goto m
	}
	s = L - N
c:
	if s == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if an != 3 {
		c = d
		goto a
	}
	P = O + 16
	Q = 8408550
	if P == Q {
		goto p
	}
	t = P
	u = Q
	v = 3
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto r
	}
	w = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[24]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[24]))))
	if R == S {
		t = t + w
		u = u + w
		v = v - w
		goto q
	}
	x = R - S
d:
	c = base.B2i32(x == 0)
a:
	m.StepsLeft = b
	return c
e:
	B = 16
	m.StepsLeft = b - 1
	X = Fn4594(m, e+B, l, A+B, l)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		Y = *(*int32)(unsafe.Add(a, _consts[6]))
		Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
		f = Z
		n = Y
		goto f
	}
	j = 1
	goto b
g:
	D = 16
	m.StepsLeft = b - 1
	ab = Fn4594(m, e+D, f, C+D, f)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[6]))
		ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
		i = ad
		E = ac
		goto h
	}
	j = 2
	goto b
i:
	j = 0
	goto b
j:
	H = 0
	goto k
l:
	s = 0
	goto c
n:
	s = 0
	goto c
o:
	m.StepsLeft = b
	return 1
p:
	x = 0
	goto d
r:
	x = 0
	goto d
}
func Fn625(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(b, _consts[25]))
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
	u = *(*int32)(unsafe.Add(b, _consts[25]))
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
	Fn624(m, k)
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
	Fn624(m, 32)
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
	Fn4827(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, j, k, l, h, n, d, o, i int32
	_ = k
	c = 0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
	f = 255
	g = 0
	if base.B2i32(base.B2i32(uint32((e-97)&f) < 26)|base.B2i32(e == 95) == g)&base.B2i32(25 < uint32((e-65)&f)) == g {
		goto b
	}
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, _consts[27]))
	if h != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	d = Fn4873(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d+c+16))) = uint8(i)
	m.StepsLeft = a
	return i
b:
	c = c + 1
	goto a
c:
	j = *(*int32)(unsafe.Add(b, _consts[26]))
	m.StepsLeft = a - 1
	k = Fn498(m, j, 8440425, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return -1
	}
f:
	m.StepsLeft = a
	return 0
d:
	n = *(*int32)(unsafe.Add(b, _consts[28]))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 1, 262, 0, l1, c, n)
	b = m.M
	a = m.StepsLeft
	goto e
g:
	base.MemoryCopy(m, d+16, l1, c)
	goto h
}
func Fn638(m *base.Module, l0 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[29]))
	n = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	c = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn149(m, c, l0&255)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = c
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q | 67108864
	h = *(*int32)(unsafe.Add(a, _consts[31]))
	if h != 0 {
		goto b
	}
c:
	i = d + 60
	m.StepsLeft = b - 1
	Fn4640(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = d + 4
	f = 0
	u = 11294988
	base.MemoryCopy(m, e, u, int32(56))
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(f)
	*(*int64)(unsafe.Add(a, _consts[33])) = -1
	*(*int64)(unsafe.Add(a, _consts[34])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[35])) = 64
	*(*uint16)(unsafe.Add(a, _consts[36])) = uint16(f)
	k = 0
	*(*int64)(unsafe.Add(a, _consts[37])) = k
	*(*int64)(unsafe.Add(a, _consts[38])) = k
	*(*int32)(unsafe.Add(a, _consts[39])) = -1
	v = 11294992
	w = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = c
	if w != 0 {
		goto d
	}
	j = f
e:
	*(*int32)(unsafe.Add(a, _consts[41])) = j
	x = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn4698(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = g
	m.StepsLeft = b - 1
	Fn4671(m, base.B2i32(l0 == 2))
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 1
	m.StepsLeft = b - 1
	Fn162(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4639(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4641(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		*(*int32)(unsafe.Add(a, _consts[30])) = n
		m.G0 = d + 128
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
b:
	r = *(*int32)(unsafe.Add(a, _consts[42]))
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
func Fn660(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, e, d, o, p, g, h, f, i, q, j, r, k, s int32
	_ = p
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	d = Fn3094(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	p = base.B2i32(uint32(e) < uint32(l0))
	if uint32(e) < uint32(l0) {
		goto c
	}
	g = 8399299
d:
	if l0 == l1 {
		goto e
	}
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if uint32(e) < uint32(l0) {
		goto g
	}
	f = l1
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if f == 1 {
		goto i
	}
	i = 8432874
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	m.StepsLeft = b - 1
	Fn4374(m, 8457872, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	k = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	g = 8401762
	goto d
e:
	h = 8391812
	goto f
g:
	f = l0
	goto h
i:
	i = 8593637
	goto j
k:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, c, x, y, z, k, A, l, d, B, C, n, o, i, j int32
	var p, q, D, E, r, f, s, g, t, F, u, G, H, I, v, h int32
	w = m.G0
	e = w - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	switch x - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto g
	}
h:
	k = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	m.StepsLeft = a - 1
	Fn666(m, l2, 30, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = k
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return h
d:
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn3112(m, l)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	if c != 0 {
		goto i
	}
	u = d
j:
	if u != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn666(m, l2, 30, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	goto b
g:
	m.StepsLeft = a - 1
	y = Fn678(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	goto h
a:
	m.StepsLeft = a
	return 0
e:
	h = 1
	goto b
f:
	H = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(b, uint32(e))) = H
	m.StepsLeft = a - 1
	Fn667(m, l2, 8458599, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	h = v
	goto b
i:
	if d == 0 {
		goto f
	}
	if c == d {
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if C&1 != 0 {
		goto k
	}
	r = d
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(r)+8))
	s = base.B2i32(f == c)
	if f == c {
		g = s
		goto c
	}
	if f != 0 {
		r = f
		goto l
	}
	g = s
c:
	t = g
m:
	if t == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)))
	u = F
	goto j
k:
	n = *(*int32)(unsafe.Add(b, uint32(d)+272))
	if n == 0 {
		goto n
	}
	o = n + 1
	i = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = o - 1
	p = 0
	q = base.B2i32(j != p)
	if j == p {
		g = q
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)+288))
	E = *(*int32)(unsafe.Add(b, uint32(D+i)))
	if E != c {
		o = j
		i = i + 4
		goto o
	}
	g = q
	goto c
n:
	t = 0
	goto m
}
func Fn679(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4530(m, c)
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
	Fn4563(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
i:
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = p
	goto c
g:
	m.StepsLeft = b - 1
	j = Fn681(m, 8472184, l1)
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
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn687(m *base.Module, l0 int32, l1 int32) float64 {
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
	f = Fn4619(m, j, d+12, d)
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
	n = Fn681(m, 8411973, l1)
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
func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, N, k, O, l, P, v, n, Q, p, d, w, x, y, z int32
	var q, A, B, C, r, D, E, R, h, e, i, S, F, T, G, s int32
	var U, H, j, V, t, u, I, J, f, o, W, X, K, g, Y, Z int32
	var aa, ab, ac int32
	_, _ = Z, ab
	L = m.G0
	c = L - 32
	m.G0 = c
	if l3&3 == 0 {
		d = l3
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if N == 0 {
		goto g
	}
	k = l3 + 1
	if k&3 == 0 {
		d = k
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if O == 0 {
		h = k
		goto c
	}
	l = l3 + 2
	if l&3 == 0 {
		d = l
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if P == 0 {
		h = l
		goto c
	}
	v = 3
	n = l3 + v
	if n&v == 0 {
		d = n
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Q == 0 {
		h = n
		goto c
	}
	p = l3 + 4
	if p&3 != 0 {
		h = p
		goto c
	}
	d = p
b:
	w = d - 5
	x = d - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	q = x + y
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = q
		goto h
	}
	C = z
	r = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if R != 0 {
		C = E
		r = r + D
		goto i
	}
	h = E
c:
	e = h - l3
j:
	m.StepsLeft = b - 1
	i = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	F = i + 16
	if e != 0 {
		goto k
	}
l:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(e+F))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < s {
		goto d
	}
	if s <= 47 {
		goto m
	}
n:
	H = c + 28
	j = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	t = base.B2i32(V == 45)
	u = int32(*(*int8)(unsafe.Add(a, uint32(l1+t))))
	if base.B2i32(u == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		g = j
		goto a
	}
	I = l2 - t
	J = 10
	if base.B2i32(J < I)|base.B2i32(I == J)&base.B2i32(51 <= u) != 0 {
		g = j
		goto a
	}
	f = u - 48
	o = t + 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	if l2 == o {
		goto p
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	K = (X - 48) & 255
	if 9 < uint32(K) {
		g = j
		goto a
	}
	f = f*10 + K
	o = o + 1
	goto o
g:
	e = 0
	goto j
e:
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, F, l3, e)
	goto l
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	ab = Fn4444(m, G, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	goto f
m:
	if s != 45 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((U-58)&255) < 246 {
		goto d
	}
	goto n
q:
	if g == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Z = Fn4453(m, G, Y, c+8)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	goto f
a:
	goto q
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if W == 45 {
		goto r
	}
	if f < 0 {
		g = j
		goto a
	}
s:
	g = 1
	goto a
r:
	if f-1 < 0 {
		g = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0 - f
	goto s
}
func Fn716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	f = Fn4873(m, l4&-8+24)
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
	C = Fn4444(m, n, l1, l2, c+8)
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
	A = Fn4453(m, n, z, c+8)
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
func Fn748(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn746(m, l0, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	B = 8445550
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
		h = 8661312
		goto a
	}
	O = 8445546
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
		h = 8661348
		goto a
	}
	aa = 8395081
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
		h = 8661384
		goto a
	}
	am = 0
	an = 8473967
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
	h = 8661420
a:
	if l4 != 0 {
		goto B
	}
	m.StepsLeft = a - 1
	aG = Fn4851(m)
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
	aL = int64(*(*int32)(unsafe.Add(b, _consts[43])))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = aL
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	m.StepsLeft = a - 1
	az = Fn3021(m, h, c, l4, 8566917)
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
	Fn4827(m, c)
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
	aE = Fn4825(m, 32)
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
	Fn6405(m, c)
	b = m.M
	a = m.StepsLeft
	goto E
}
func Fn828(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, B, p, C, q, i, D, E, r, s, F, t, u, v, w, G int32
	var e, x, d, H, y, z, I, c, f, g, h, j, k, J, K, L int32
	var N, O, P, l, n, A, Q int32
	o = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != o {
		goto e
	}
	i = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto f
	}
	r = 1
	m.StepsLeft = b - 1
	s = Fn678(m, i, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if s != 0 {
		e = s
		goto c
	}
	t = r
	u = 9
	v = i
	w = 4
g:
	m.StepsLeft = b - 1
	Fn661(m, u, t, 0, w, v)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	d = Fn4873(m, x&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	z = 16
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = e + z
	f = I
	g = y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = d + z + g
	if f == 0 {
		goto i
	}
	j = f - 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k == 43 {
		goto j
	}
	if base.B2i32(k != 37)|base.B2i32(uint32(j) < 2) != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	m.StepsLeft = b - 1
	L = Fn6298(m, K)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	O = Fn6298(m, N)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn830(m, c+1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(P)
	l = c + 2
	n = f - 3
d:
	A = 1
	c = l + A
	f = n
	g = g + A
	goto h
e:
	p = 1
	m.StepsLeft = b - 1
	Fn660(m, p, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		q = 0
		t = q
		u = o
		v = 0
		w = q
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	e = E
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	m.StepsLeft = b
	return
i:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(Q)
	goto k
j:
	J = 32
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(J)
	l = c
	n = j
	goto d
b:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(k)
	l = c
	n = j
	goto d
}
func Fn836(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, B, k, C, l, h, D, E, n, o, F, p, q, r, s, G int32
	var e, t, d, H, u, v, I, c, f, g, i, w, x, J, K, L int32
	var N, O, y, z, A, P int32
	j = 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B != j {
		goto d
	}
	h = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if D == 6 {
		goto e
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn678(m, h, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto c
	}
	p = n
	q = 9
	r = h
	s = 4
f:
	m.StepsLeft = a - 1
	Fn661(m, q, p, 0, s, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	d = Fn4873(m, t&-8+24)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = t
	u = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	v = 16
	I = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = e + v
	f = I
	g = u
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = d + v + g
	if f == 0 {
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	x = f - 1
	if base.B2i32(w != 37)|base.B2i32(uint32(x) < 2) != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	m.StepsLeft = a - 1
	K = Fn6298(m, J)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	m.StepsLeft = a - 1
	N = Fn6298(m, L)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn830(m, c+1)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(O)
	y = c + 2
	z = f - 3
i:
	A = 1
	c = y + A
	f = z
	g = g + A
	goto g
d:
	k = 1
	m.StepsLeft = a - 1
	Fn660(m, k, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		l = 0
		p = l
		q = j
		r = 0
		s = l
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	E = *(*int32)(unsafe.Add(b, uint32(h)))
	e = E
	goto c
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	m.StepsLeft = a
	return
h:
	P = 0
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(P)
	goto j
b:
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(w)
	y = c
	z = x
	goto i
}
func Fn853(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, q, g, r, s, c, t, d, h, i, u, j, k, l, v int32
	var n, w, x, y, e, z, A, B, o, C int32
	_ = A
	p = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if p == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	Fn4546(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	c = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 775
	*(*int32)(unsafe.Add(a, _consts[46])) = c
	d = *(*int32)(unsafe.Add(a, _consts[47]))
	if d == 0 {
		e = c
		goto c
	}
	h = 69
	m.StepsLeft = b - 1
	i = Fn6385(m, d, h)
	a = m.M
	b = m.StepsLeft
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u == h {
		goto d
	}
	j = 0
e:
	if j == 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, 11299112)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[46]))
	e = y
c:
	m.StepsLeft = b - 1
	Fn856(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn4437(m, 11295496, l0, 11299112)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[46]))
		C = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
d:
	j = i
	goto e
f:
	k = 101
	m.StepsLeft = b - 1
	l = Fn6385(m, d, k)
	a = m.M
	b = m.StepsLeft
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v == k {
		goto h
	}
	n = 0
i:
	if n == 0 {
		e = c
		goto c
	}
	goto g
h:
	n = l
	goto i
}
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, d, s, t, g, j, u, K, v, L, N, c, O, k, P int32
	var l, Q, w, n, R, o, f, x, y, z, A, p, B, C, D, q int32
	var E, F, S, h, G, T, U, H, r, V, I, J int32
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = i
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	s = 0
	if base.B2i32(d == s)|base.B2i32(d == l2&255) == s {
		goto e
	}
	if d == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	T = Fn4882(m, i, e-i)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	H = e - 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = H + 1
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if V == l2&255 {
		H = r
		goto g
	}
	I = T
	J = r
h:
	*(*int32)(unsafe.Add(b, uint32(l1))) = J
	m.StepsLeft = a
	return I
e:
	t = e + 1
	if base.B2i32(d != 39)&base.B2i32(d != 34) != 0 {
		e = t
		goto c
	}
	g = t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	u = 0
	if base.B2i32(j == u)|base.B2i32(d == j) != u {
		e = g + base.B2i32(j != 0)
		goto c
	}
	if j == 92 {
		goto j
	}
k:
	v = 1
l:
	g = v + g
	goto i
j:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if K == d {
		v = 2
		goto l
	}
	goto k
f:
	m.StepsLeft = a - 1
	L = Fn4881(m, i)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c&3 == 0 {
		f = c
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if O == 0 {
		goto m
	}
	k = c + 1
	if k&3 == 0 {
		f = k
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if P == 0 {
		h = k
		goto b
	}
	l = c + 2
	if l&3 == 0 {
		f = l
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if Q == 0 {
		h = l
		goto b
	}
	w = 3
	n = c + w
	if n&w == 0 {
		f = n
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if R == 0 {
		h = n
		goto b
	}
	o = c + 4
	if o&3 != 0 {
		h = o
		goto b
	}
	f = o
a:
	x = f - 5
	y = f - 4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 4
	A = x + z
	p = y + z
	B = *(*int32)(unsafe.Add(b, uint32(p)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = p
		goto n
	}
	D = A
	q = p
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 1
	F = D + E
	S = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if S != 0 {
		D = F
		q = q + E
		goto o
	}
	h = F
b:
	G = h - c
p:
	I = L
	J = G + c
	goto h
d:
	m.StepsLeft = a
	return 0
m:
	G = 0
	goto p
}
func Fn899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, j, k, l, f, n, c, o, d, g, h, p, q, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l2 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	return -1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	i = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	return i
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	q = p & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(q)
	return 0
b:
	g = l1 + d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	h = g
	goto c
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 0 < l1 {
		d = c
		goto b
	}
	if uint32(c) < uint32(0-l1) {
		goto a
	}
	d = c
	goto b
d:
	if l1 < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	h = l1
	goto c
e:
	if !(l1 < 0) {
		j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		k = j & 65015
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(k)
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f = l + l1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(e) < uint32(0-l1) {
		goto a
	}
	d = e
	goto b
}
func Fn905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if l != 8662240 {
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
	d = Fn2925(m, p)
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
	u = Fn3033(m, d, i+16, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	x = Fn3022(m, w, 3)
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
	D = Fn3042(m, C, g, 0)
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
	G = Fn3033(m, f, l1, l2)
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
	Fn2960(m, 0, k, 8, 2, 1, 17, 8565131, 0)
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
func Fn910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, e, n, o, p, h, c, q, i, r, j, s, t, u, k int32
	var v, w, x, l, y, z, A, B, C, D, E, F, G, H, I, J int32
	var f int32
	_, _, _ = w, z, F
	g = -1
	if l1 == 4 {
		f = g
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		f = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 11198108 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn2925(m, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	w = Fn3033(m, c, k+16, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(l)+104))
	m.StepsLeft = b - 1
	z = Fn3022(m, l, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l0
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	C = B | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = D | 128
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	F = Fn3042(m, E, y, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	I = Fn887(m, H, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = I
b:
	m.StepsLeft = b
	return f
c:
	m.StepsLeft = b - 1
	o = Fn887(m, e, l1, l2, 0)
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
d:
	if l1|l2 != 0 {
		goto f
	}
	h = 0
g:
	m.StepsLeft = b
	return h
f:
	h = -1
	goto g
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if i != 0 {
		goto h
	}
	j = 0
i:
	m.StepsLeft = b - 1
	Fn2960(m, 0, j, 8, 2, 1, 17, 8566480, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
h:
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = r
	goto i
}
func Fn918(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	b := m.M
	var n, y, z, A, d, o, p, B, q, r, s, c int64
	var t, aa, C, D, E, e, F, G, u, f, H, I, J, ab, K, g int32
	var ac, L, h, N, O, v, i, P, Q, R, ad, S, j, ae, T, k int32
	var U, V, w, l, W, X, Y, af, Z, ag, x int32
	n = 0
	y = 4294967296
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	switch aa - 43 {
	case 0:
		z = y
		goto c
	default:
		D = t
		A = y
	case 2:
		goto d
	}
e:
	d = -9999999
	E = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = E + e
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if G != 48 {
		goto g
	}
	K = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = F + K
	e = e + K
	goto f
c:
	C = t + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = C
	D = C
	A = z
	goto e
d:
	z = -4294967296
	goto c
a:
	m.StepsLeft = a
	return c
h:
	if o == -9999999 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if ac != 58 {
		x = g
		r = n
		s = n
		goto b
	}
	L = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = L
	h = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = L + h
	O = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if O != 48 {
		goto j
	}
	S = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = N + S
	h = h + S
	goto i
g:
	u = 0
	f = e
	H = G
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = (H - 48) & 255
	if uint32(I) <= 9 {
		goto l
	}
	if f != 0 {
		goto m
	}
	o = -9999999
n:
	goto h
l:
	J = f + (E + 1)
	*(*int32)(unsafe.Add(b, uint32(l0))) = J
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	u = u*10 + I
	f = f + 1
	H = ab
	goto k
m:
	o = base.I64_extend_i32_s(u)
	goto n
b:
	if x == D {
		c = d
		goto a
	}
	c = A * (r + o*4294963696 - s) >> 32
	goto a
o:
	if p == -9999999 {
		c = d
		goto a
	}
	B = p * 4294967236
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ae != 58 {
		x = j
		r = B
		s = n
		goto b
	}
	T = j + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = T
	k = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = T + k
	V = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if V != 48 {
		goto q
	}
	Z = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = U + Z
	k = k + Z
	goto p
j:
	v = 0
	i = h
	P = O
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = (P - 48) & 255
	if uint32(Q) <= 9 {
		goto s
	}
	if i != 0 {
		goto t
	}
	p = -9999999
u:
	goto o
s:
	R = i + (g + 2)
	*(*int32)(unsafe.Add(b, uint32(l0))) = R
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	v = v*10 + Q
	i = i + 1
	P = ad
	goto r
t:
	p = base.I64_extend_i32_s(v)
	goto u
v:
	if q == -9999999 {
		c = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = ag
	r = B
	s = q
	goto b
q:
	w = 0
	l = k
	W = V
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = (W - 48) & 255
	if uint32(X) <= 9 {
		goto x
	}
	if l != 0 {
		goto y
	}
	q = -9999999
z:
	goto v
x:
	Y = l + (j + 2)
	*(*int32)(unsafe.Add(b, uint32(l0))) = Y
	af = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	w = w*10 + X
	l = l + 1
	W = af
	goto w
y:
	q = base.I64_extend_i32_s(w)
	goto z
}
func Fn928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Z, x, aa, ab, ac, ad, g, ae, h, af, y, i, ag, n, c int32
	var z, A, B, C, o, D, E, F, p, G, H, ah, e, I, q, J int32
	var K, L, ai, aj, j, ak, k, al, N, l, am, r, d, O, P, Q int32
	var R, s, S, T, U, t, V, W, an, f, u, ao, v, ap, aq, w int32
	var ar, as, at, au int32
	var X int64
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	x = 20
	*(*int32)(unsafe.Add(a, uint32(Y+Z*x))) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(aa+ab*x)+4)) = l2
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l3&3 == 0 {
		c = l3
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ad == 0 {
		goto e
	}
	g = l3 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ae == 0 {
		e = g
		goto b
	}
	h = l3 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if af == 0 {
		e = h
		goto b
	}
	y = 3
	i = l3 + y
	if i&y == 0 {
		c = i
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ag == 0 {
		e = i
		goto b
	}
	n = l3 + 4
	if n&3 != 0 {
		e = n
		goto b
	}
	c = n
a:
	z = c - 5
	A = c - 4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 4
	C = z + B
	o = A + B
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = o
		goto f
	}
	F = C
	p = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	H = F + G
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ah != 0 {
		F = H
		p = p + G
		goto g
	}
	e = H
b:
	I = e - l3
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	J = I + q
	K = J + 1
	m.StepsLeft = b - 1
	L = Fn4874(m, ac, K)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = L
	if l3&3 == 0 {
		d = l3
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aj == 0 {
		goto j
	}
	j = l3 + 1
	if j&3 == 0 {
		d = j
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ak == 0 {
		f = j
		goto d
	}
	k = l3 + 2
	if k&3 == 0 {
		d = k
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if al == 0 {
		f = k
		goto d
	}
	N = 3
	l = l3 + N
	if l&N == 0 {
		d = l
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if am == 0 {
		f = l
		goto d
	}
	r = l3 + 4
	if r&3 != 0 {
		f = r
		goto d
	}
	d = r
c:
	O = d - 5
	P = d - 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 4
	R = O + Q
	s = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = s
		goto k
	}
	U = R
	t = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 1
	W = U + V
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if an != 0 {
		U = W
		t = t + V
		goto l
	}
	f = W
d:
	u = f - l3
m:
	if u != 0 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = base.I64_extend_i32_u(K)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+J))) = uint8(v)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = 20
	*(*int32)(unsafe.Add(a, uint32(ap+aq*w)+8)) = q
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(ar+as*w)+12)) = v
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(at+au*w)+16)) = v
	X = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = X + 1
	m.StepsLeft = b
	return base.I32_wrap_i64(X)
e:
	I = 0
	goto h
i:
	m.StepsLeft = b
	return 0
j:
	u = 0
	goto m
n:
	base.MemoryCopy(m, q+L, l3, u)
	goto o
}
func Fn929(m *base.Module, l0 int32) {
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
	Fn4827(m, l0)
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
	Fn4827(m, c)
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
	Fn4827(m, d)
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
	Fn4827(m, e)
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
	Fn4827(m, f)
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
	Fn4827(m, g)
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
	Fn4827(m, h)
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
	Fn4827(m, i)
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
	Fn4827(m, j)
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
	Fn916(m, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn988(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, c, n, i, o, g, p, q, r, e, s, j, t, u int32
	var v, w int32
	var h, x, f int64
	d = *(*int32)(unsafe.Add(a, _consts[49]))
	if d == 0 {
		goto f
	}
	h = base.I64_extend_i32_u(l1)
	x = *(*int64)(unsafe.Add(a, uint32(d-16)))
	if h != x {
		f = h
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if k != l2 {
		f = h
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
d:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	c = Fn989(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 9223372035 < uint64(f) {
		goto g
	}
	if 999999999 < uint32(l2) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	i = 0
	o = (base.B2i32(l2 != i) | base.B2i32(f != 0)) & 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(o)
	g = i
e:
	if g != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	q = Fn990(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[49]))
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = c + 16
	goto d
f:
	f = base.I64_extend_i32_u(l1)
	goto c
a:
	m.StepsLeft = b
	return
g:
	g = 10
	goto e
h:
	g = 11
	goto e
i:
	m.StepsLeft = b - 1
	Fn985(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn4270(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn991(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, f, s, g, t, e, u, h, v, w, x, d, i, y, j int32
	var k, l, n, o, z, p, q, A int32
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != f {
		goto b
	}
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 4 {
		goto c
	}
	m.StepsLeft = a - 1
	v = Fn685(m, e, c+12, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		j = 9
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = x
e:
	if 0 <= d {
		goto f
	}
	i = 1
	m.StepsLeft = a - 1
	Fn668(m, i, 8564229, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = i
d:
	k = j
	l = e
	n = 1
g:
	o = 0
	m.StepsLeft = a - 1
	Fn661(m, k, n, o, o, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	p = 1000000000
	q = base.I32_div_u_s(d, p)
	m.StepsLeft = a - 1
	Fn988(m, l1, q, d-q*p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
b:
	g = 1
	m.StepsLeft = a - 1
	Fn660(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		k = f
		l = 0
		n = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	d = h
	goto e
}
func Fn1015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	G = 9046160
	i = 8517304
	m.StepsLeft = a - 1
	j = Fn6393(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn6393(m, l0)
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
	I = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[50]))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(W)+uint32(_consts[50]))))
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
	r = 8406568
	m.StepsLeft = a - 1
	s = Fn6393(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn6393(m, l0)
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
	L = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[50]))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[50]))))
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
	c = 9026080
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
	d = 9046176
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
	z = Fn6393(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn6393(m, h)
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
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[50]))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+uint32(_consts[50]))))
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
func Fn1027(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.StepsLeft
	b := m.M
	var J, c, n, g, o, p, K, d, h, L, q, r, s, t, i, u int32
	var j, v, w, e, x, N, y, z, A, B, k, O, f, l, C, P int32
	var D, E int32
	var F, G, H, I int64
	J = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = J + 1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 8445940
	g = int32(*(*int8)(unsafe.Add(b, uint32(c-1))))
	o = 5
	p = g & 255
	K = int32(*(*uint8)(unsafe.Add(b, _consts[51])))
	if base.B2i32(p == K)|0 == 0 {
		goto b
	}
	u = n
	j = o
c:
	if j == 0 {
		goto d
	}
	v = u
	w = j
e:
	e = v
	x = w
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if g&255 == N {
		goto g
	}
	y = 1
	z = x - y
	if z != 0 {
		e = e + y
		x = z
		goto f
	}
d:
	A = 0
h:
	if A == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if B == 46 {
		goto j
	}
	f = c
	l = B
k:
	if l|32 != 109 {
		goto l
	}
	C = f + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = C
	P = int32(*(*uint8)(unsafe.Add(b, uint32(f)+1)))
	D = P
	E = C
m:
	if D == 46 {
		goto n
	}
o:
	if l1 == 12 {
		goto p
	}
	F = 0
q:
	G = 12
	if l1 != G {
		goto r
	}
	H = 0
s:
	if g&255|32 == 97 {
		goto t
	}
	I = H
u:
	m.StepsLeft = a
	return I
b:
	d = n
	h = o
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)))
	q = L ^ p*16843009
	r = -2139062144
	if (16843008-q|q)&r != r {
		v = d
		w = h
		goto e
	}
	s = 4
	t = d + s
	i = h - s
	if 3 < uint32(i) {
		d = t
		h = i
		goto v
	}
	u = t
	j = i
	goto c
g:
	A = e
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	c = c + 1
	goto a
j:
	k = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	O = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	f = k
	l = O
	goto k
l:
	D = l
	E = f
	goto m
n:
	*(*int32)(unsafe.Add(b, uint32(l0))) = E + 1
	goto o
p:
	F = -12
	goto q
r:
	H = G
	goto s
t:
	I = F
	goto u
}
func Fn1069(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, d, q, e, r, f, s, g, t, h, u, i, v int32
	var w, j, x, y, k, z, A, l, B, C int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn1067(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4265(m, c, l0)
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
	v = Fn958(m, i)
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
	x = Fn958(m, j)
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
	z = Fn958(m, k)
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
	B = Fn961(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-16))) = B
	goto i
}
func Fn1080(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, i, e, o, p, q, r, s, t, j, u, f, v, g, d int32
	var w, k, x, y, z, A, h, l, B, C, D int32
	n = m.G0
	c = n - 80
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[52]))
	if i == 0 {
		goto d
	}
	e = i
e:
	m.StepsLeft = b - 1
	Fn1356(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8510228
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8401973
	m.StepsLeft = b - 1
	Fn1359(m, 2, c - -64)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8561875
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8454128
	m.StepsLeft = b - 1
	Fn1359(m, 2, c+48)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8454176
	m.StepsLeft = b - 1
	Fn1359(m, 2, c+32)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8481715
	t = *(*int32)(unsafe.Add(a, _consts[53]))
	if t != 0 {
		goto f
	}
	j = 8465124
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	m.StepsLeft = b - 1
	Fn1359(m, 2, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[54]))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, _consts[55]))
	if g == 0 {
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A != 0 {
		h = g
		goto c
	}
b:
	h = 8541746
c:
	l = h
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 8484902
	m.StepsLeft = b - 1
	Fn1359(m, 2, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1358(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1412(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	e = 9024116
	goto e
a:
	m.StepsLeft = b
	return
f:
	j = 8465053
	goto g
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if v != 0 {
		h = f
		goto c
	}
	goto i
j:
	m.StepsLeft = b - 1
	d = Fn4402(m, 11207956, 8484888, 14)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w != 6 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn924(m, k+16, e)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	l = z + 16
	goto k
}
func Fn1140(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, j, k, l, e, n, o, p, f, d, q, r, s, t, u int32
	var g, v, w, h int32
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	if k == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = c - 1
	n = Fn699(m, j, e, 8428691, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	d = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if d == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(d)+212))
	m.StepsLeft = c - 1
	g = Fn1087(m, s, t, d, base.B2i32(u != 0))
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w&64 != 0 {
		goto f
	}
	h = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
c:
	e = l0 + 16
	goto d
a:
	m.StepsLeft = c
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = c - 1
	Fn1116(m, q)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	h = 6
	goto g
}
func Fn1144(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, c, g, q, h, r, d, s, t, i, j, u, k, l, n int32
	var o, v, e, w, x, y, z, A, B, C, D int32
	f = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	g = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != g {
		goto d
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn678(m, d, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto c
	}
	k = 9
	l = d
	n = i
	o = 4
f:
	m.StepsLeft = a - 1
	Fn661(m, k, n, 0, o, l)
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
	w = *(*int32)(unsafe.Add(b, uint32(e)+12))
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	y = Fn1049(m, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(c))) = y
	m.StepsLeft = a - 1
	A = Fn1142(m, c, e+16, w, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	D = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	goto b
d:
	h = 1
	m.StepsLeft = a - 1
	Fn660(m, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		k = g
		l = f
		n = f
		o = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	e = t
	goto c
g:
	m.StepsLeft = a - 1
	Fn4547(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1158(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[57]))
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
	l = Fn699(m, i, g, 8462650, b)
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
	Fn1159(m, o, p, q, r, s)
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
func Fn1172(m *base.Module, l0 int32, l1 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if s == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	u = Fn699(m, r, h, 8535708, c)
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
	Fn953(m, d, 0)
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
	Fn1116(m, x)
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
	D = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	Fn4371(m, D, 8441095, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1177(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, L, d, u, N, v, O, g, P, w, x, Q, y, c, z, R int32
	var h, S, i, T, j, U, k, V, n, e, A, B, C, D, o, E int32
	var F, G, p, H, I, W, f, J, q, r, s, t, X, K, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag int32
	_ = ad
	l = 0
	L = m.G0
	d = L - 16
	m.G0 = d
	u = 1
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N != u {
		goto g
	}
	g = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if P != 6 {
		goto h
	}
	y = *(*int32)(unsafe.Add(b, uint32(g)))
	if y != 0 {
		c = y
		goto e
	}
	K = 0
i:
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Z = Fn1176(m, Y-24, K, d+12)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = ab
	ac = *(*int32)(unsafe.Add(b, _consts[59]))
	m.StepsLeft = a - 1
	ad = Fn519(m, ac, 0, 8432271, d)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn4827(m, af)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn661(m, q, s, 0, t, r)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
g:
	v = 1
	m.StepsLeft = a - 1
	Fn660(m, v, v)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		q = u
		r = l
		s = l
		t = l
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	z = 16
	R = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = c + z
	if h&3 == 0 {
		e = h
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if S == 0 {
		goto j
	}
	i = c + 17
	if i&3 == 0 {
		e = i
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if T == 0 {
		f = i
		goto c
	}
	j = c + 18
	if j&3 == 0 {
		e = j
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if U == 0 {
		f = j
		goto c
	}
	k = c + 19
	if k&3 == 0 {
		e = k
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if V == 0 {
		f = k
		goto c
	}
	n = c + 20
	if n&3 != 0 {
		f = n
		goto c
	}
	e = n
b:
	A = e - 5
	B = e - 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 4
	D = A + C
	o = B + C
	E = *(*int32)(unsafe.Add(b, uint32(o)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = o
		goto k
	}
	G = D
	p = o
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	W = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if W != 0 {
		G = I
		p = p + H
		goto l
	}
	f = I
c:
	J = f - h
m:
	if R == J {
		K = c
		goto i
	}
	q = 9
	r = g
	s = 1
	t = z
	goto d
h:
	w = 1
	m.StepsLeft = a - 1
	x = Fn678(m, g, w)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if x != 0 {
		c = x
		goto e
	}
	q = 9
	r = g
	s = w
	t = 16
	goto d
j:
	J = 0
	goto m
}
func Fn1227(m *base.Module, l0 int32) int32 {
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
	v = 8480755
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
	s = 8480774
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
	p = 8427098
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
	l = 8499161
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
	i = 8404445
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
	f = 8402511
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
func Fn1239(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn1332(m, r, c+4)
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
	Fn661(m, t, v, 0, s, u)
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
	Fn660(m, k, j)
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
	p = Fn678(m, g, 1)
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
func Fn1252(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn6377(m, n, c+12, l)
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
func Fn1256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, h, i, e, f, j, k, l, c, d, n, o, p, q, g int32
	a = l2
	switch l1 {
	case 0:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto a
	default:
		g = 0
	}
c:
	return g
a:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	g = 1
	goto c
b:
	if uint32(a) <= 127 {
		goto a
	}
	if uint32(a) <= 2047 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	c = 63
	d = 128
	n = a&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(n)
	o = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	p = int32(uint32(a)>>6)&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12)&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(q)
	return 4
d:
	h = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(h)
	i = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(i)
	return 2
e:
	e = 63
	f = 128
	j = a&e | f
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(j)
	k = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(k)
	l = int32(uint32(a)>>6)&e | f
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(l)
	return 3
}
func Fn1281(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, e, o, p, d, q, r, s, t, c, f int32
	var u, g, v int32
	_, _, _ = j, n, q
	h = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if h&16 != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, _consts[61]))
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn1282(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[62])) = 0
	j = 11203004
	k = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = k ^ 1048576
	l = *(*int32)(unsafe.Add(a, _consts[64]))
	if l == 0 {
		goto c
	}
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 11202972
	e = *(*int32)(unsafe.Add(a, _consts[65]))
	if e <= 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, _consts[64]))
	p = *(*int32)(unsafe.Add(a, _consts[66]))
	d = o + p*(e-1)
j:
	if d == 0 {
		goto c
	}
	q = 11202972
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = r - 1
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	m.StepsLeft = b - 1
	Fn1283(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn412(m, 11202972)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
i:
	d = 0
	goto j
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	g = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	goto g
k:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn1286(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4827(m, n)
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
	r = Fn1287(m, c, l1)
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
func Fn1335(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, z, c, d, A, p, g, B, q, r, h, e, i, f, j, s int32
	var C, D, k, t, u, v, l, n, E, F, G, w, x, y, H, I int32
	var J, K int32
	_ = J
	o = 0
	z = *(*int32)(unsafe.Add(b, _consts[67]))
	c = z
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		m.StepsLeft = a
		return
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(A) <= uint32(l1) {
		c = d
		goto a
	}
	p = c + 8
	g = *(*int32)(unsafe.Add(b, uint32(p)))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g+l1))))
	if base.B2i32(B != 58)&base.B2i32(base.B2i32(l2 != o)&base.B2i32(uint32(l2) < uint32(l1)) == o) != 0 {
		c = d
		goto a
	}
	if l1 == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if q != 0 {
		goto e
	}
	v = l0
f:
	l = v
	n = 0
b:
	m.StepsLeft = a - 1
	E = Fn6299(m, n)
	b = m.M
	a = m.StepsLeft
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	G = Fn6299(m, F)
	b = m.M
	a = m.StepsLeft
	w = E - G
g:
	if w != 0 {
		c = d
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if x != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, _consts[67])) = d
i:
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, _consts[68])) = y
k:
	m.StepsLeft = a - 1
	Fn389(m, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = 11203376
	K = *(*int32)(unsafe.Add(b, _consts[69]))
	*(*int32)(unsafe.Add(b, _consts[69])) = K - 1
	c = d
	goto a
d:
	w = 0
	goto g
e:
	r = 1
	h = g + r
	e = l0
	i = l1 - r
	f = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	s = 0
	if base.B2i32(j == s)|base.B2i32(i == s) != 0 {
		l = e
		n = f
		goto b
	}
	if f != j {
		goto m
	}
n:
	k = 1
	t = e + k
	u = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if u != 0 {
		h = h + k
		e = t
		i = i - k
		f = u
		goto l
	}
	v = t
	goto f
m:
	m.StepsLeft = a - 1
	C = Fn6299(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	D = Fn6299(m, j)
	b = m.M
	a = m.StepsLeft
	if C != D {
		l = e
		n = f
		goto b
	}
	goto n
h:
	*(*int32)(unsafe.Add(b, uint32(x))) = d
	goto i
j:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = y
	goto k
c:
	m.StepsLeft = a
	return
}
func Fn1393(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, h, l, n, d, i, e, g, o, f, j, k, p int32
	if l0 == 0 {
		goto c
	}
	c = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if h != 58 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if l != 47 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if n != 47 {
		goto a
	}
	d = c + 3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if i == 0 {
		goto b
	}
	if i == 64 {
		goto g
	}
	d = d + 1
	goto f
c:
	m.StepsLeft = a
	return 8593637
a:
	c = c + 1
	goto d
b:
	m.StepsLeft = a
	return l0
e:
	if h == 0 {
		goto b
	}
	goto a
g:
	e = 3
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = c + e
	if base.B2i32(uint32(g) < uint32(d))&base.B2i32(uint32(e-3) <= 2) != 0 {
		goto i
	}
	f = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = f + g
	k = int32(*(*uint8)(unsafe.Add(b, uint32(f+d))))
	if k != 0 {
		goto k
	}
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(p)
	goto b
i:
	o = 46
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(o)
	e = e + 1
	goto h
k:
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(k)
	f = f + 1
	goto j
}
func Fn1407(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, d, w, c, W, i, X, j, Y, x, k, Z, q, e, y, z int32
	var A, B, r, C, D, E, s, F, G, aa, g, H, ab, l, ac, n int32
	var ad, I, o, ae, t, f, J, K, L, N, u, O, P, Q, v, R int32
	var S, af, h, T, U, ag, ah, ai, aj, ak, al, p, am, an, ao, ap int32
	var aq int32
	_ = ai
	V = m.G0
	d = V - 48
	m.G0 = d
	w = *(*int32)(unsafe.Add(b, _consts[70]))
	if w != 0 {
		goto g
	}
	c = 8447702
h:
	if c != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	ak = Fn4881(m, 8583858)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	p = ak
j:
	am = int32(*(*uint8)(unsafe.Add(b, _consts[71])))
	if am == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = p
	m.StepsLeft = a - 1
	Fn4365(m, 2, 8432873, d+16)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
f:
	m.StepsLeft = a - 1
	Fn4827(m, p)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.G0 = d + 48
	m.StepsLeft = a
	return
g:
	c = w + 16
	goto h
i:
	if l0&3 == 0 {
		e = l0
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if W == 0 {
		goto l
	}
	i = l0 + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if X == 0 {
		g = i
		goto c
	}
	j = l0 + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if Y == 0 {
		g = j
		goto c
	}
	x = 3
	k = l0 + x
	if k&x == 0 {
		e = k
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if Z == 0 {
		g = k
		goto c
	}
	q = l0 + 4
	if q&3 != 0 {
		g = q
		goto c
	}
	e = q
b:
	y = e - 5
	z = e - 4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 4
	B = y + A
	r = z + A
	C = *(*int32)(unsafe.Add(b, uint32(r)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = r
		goto m
	}
	E = B
	s = r
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 1
	G = E + F
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aa != 0 {
		E = G
		s = s + F
		goto n
	}
	g = G
c:
	H = g - l0
o:
	if c&3 == 0 {
		f = c
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ab == 0 {
		goto p
	}
	l = c + 1
	if l&3 == 0 {
		f = l
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ac == 0 {
		h = l
		goto e
	}
	n = c + 2
	if n&3 == 0 {
		f = n
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ad == 0 {
		h = n
		goto e
	}
	I = 3
	o = c + I
	if o&I == 0 {
		f = o
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ae == 0 {
		h = o
		goto e
	}
	t = c + 4
	if t&3 != 0 {
		h = t
		goto e
	}
	f = t
d:
	J = f - 5
	K = f - 4
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 4
	N = J + L
	u = K + L
	O = *(*int32)(unsafe.Add(b, uint32(u)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = u
		goto q
	}
	Q = N
	v = u
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 1
	S = Q + R
	af = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if af != 0 {
		Q = S
		v = v + R
		goto r
	}
	h = S
e:
	T = h - c
s:
	m.StepsLeft = a - 1
	U = Fn4873(m, H+T+128)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, _consts[72]))
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = ah
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = l0
	m.StepsLeft = a - 1
	ai = Fn6363(m, U, 8583100, d+32)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	p = U
	goto j
l:
	H = 0
	goto o
p:
	T = 0
	goto s
a:
	m.StepsLeft = a
	return
k:
	*(*int32)(unsafe.Add(b, uint32(d))) = p
	an = *(*int32)(unsafe.Add(b, _consts[73]))
	m.StepsLeft = a - 1
	Fn6354(m, an, 8432700, d)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var E, e, c, f, F, p, G, h, q, r, H, i, I, j, J, s int32
	var k, K, l, d, t, u, v, w, n, x, y, z, o, A, B, L int32
	var g, C, D int32
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if E != 34 {
		goto c
	}
	e = l1
	c = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if f != 92 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	if F != 92 {
		goto c
	}
	p = e + 2
g:
	if l0 != 0 {
		goto h
	}
i:
	e = p
	c = c + 1
	goto e
d:
	m.StepsLeft = a
	return D
c:
	if l0 != 0 {
		goto j
	}
	if l1&3 == 0 {
		d = l1
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if H == 0 {
		goto k
	}
	i = l1 + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if I == 0 {
		g = i
		goto b
	}
	j = l1 + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if J == 0 {
		g = j
		goto b
	}
	s = 3
	k = l1 + s
	if k&s == 0 {
		d = k
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if K == 0 {
		g = k
		goto b
	}
	l = l1 + 4
	if l&3 != 0 {
		g = l
		goto b
	}
	d = l
a:
	t = d - 5
	u = d - 4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 4
	w = t + v
	n = u + v
	x = *(*int32)(unsafe.Add(b, uint32(n)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = n
		goto l
	}
	z = w
	o = n
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 1
	B = z + A
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if L != 0 {
		z = B
		o = o + A
		goto m
	}
	g = B
b:
	C = g - l1
n:
	D = C
	goto d
o:
	if l0 == 0 {
		D = c
		goto d
	}
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+c))) = uint8(G)
	m.StepsLeft = a
	return c
f:
	if f == 34 {
		goto o
	}
	if base.B2i32(f == 39)|base.B2i32(f == 44) != 0 {
		goto c
	}
	p = e + 1
	goto g
h:
	*(*uint8)(unsafe.Add(b, uint32(l0+c))) = uint8(f)
	goto i
j:
	h = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1+h))))
	*(*uint8)(unsafe.Add(b, uint32(l0+h))) = uint8(q)
	r = h + 1
	if q != 0 {
		h = r
		goto p
	}
	m.StepsLeft = a
	return r - 1
k:
	C = 0
	goto n
}
func Fn1427(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, f, p, g, q, h, d, r, i, s, t, j, k, l, n int32
	var u, v, e, w, x int32
	var y, z float64
	o = m.G0
	c = o - 16
	m.G0 = c
	f = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != f {
		goto d
	}
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r&254 == 4 {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	s = Fn689(m, d, c+12, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	j = i
	k = d
	l = 9
	n = 22
g:
	m.StepsLeft = b - 1
	Fn661(m, l, j, 0, n, k)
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
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w == 4 {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_ceil(z)
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = v
	goto c
d:
	g = 1
	m.StepsLeft = b - 1
	Fn660(m, g, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		h = 0
		j = h
		k = 0
		l = f
		n = h
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = d
	goto c
h:
	m.StepsLeft = b - 1
	y = Fn4569(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = y
	goto b
}
func Fn1428(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, f, p, g, q, h, d, r, i, s, t, j, k, l, n int32
	var u, v, e, w, x int32
	var y, z float64
	o = m.G0
	c = o - 16
	m.G0 = c
	f = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != f {
		goto d
	}
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r&254 == 4 {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	s = Fn689(m, d, c+12, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	j = i
	k = d
	l = 9
	n = 22
g:
	m.StepsLeft = b - 1
	Fn661(m, l, j, 0, n, k)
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
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w == 4 {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_floor(z)
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = v
	goto c
d:
	g = 1
	m.StepsLeft = b - 1
	Fn660(m, g, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		h = 0
		j = h
		k = 0
		l = f
		n = h
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = d
	goto c
h:
	m.StepsLeft = b - 1
	y = Fn4569(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = y
	goto b
}
func Fn1467(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn686(m, l1, d+12, 1)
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
	c = Fn4873(m, e&8+24)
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
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g&15)+uint32(_consts[74]))))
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
	Fn666(m, 1, 0, l1)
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
func Fn1486(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, g, o, p, q, r, s, h, d, t, i, j, f int32
	var u int32
	var v, e, w int64
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(g-4)))
	p = *(*int32)(unsafe.Add(a, uint32(g-8)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, c, o)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn4873(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	j = d + 16
	f = j
	e = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == base.I64_extend_i32_u(i)<<3 {
		goto e
	}
	w = int64(uint64(v) >> (uint(e&4294967288) % 64))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
	f = f + 1
	e = e + 8
	goto d
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(i+j))) = uint8(u)
	goto a
	goto a
}
func Fn1489(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, f, l, n, o, g, p, q, e, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, h, F, G int32
	_ = F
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
	p = Fn4284(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
c:
	m.StepsLeft = b - 1
	r = Fn4433(m, e)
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
	v = Fn4406(m)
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
	Fn4443(m, x, 8424709, 8, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d-4)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, z, A)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	h = 0
	m.StepsLeft = b - 1
	F = Fn498(m, h, 8509218, h)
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
d:
	m.StepsLeft = b - 1
	Fn659(m)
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
	n = Fn4282(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
	goto c
}
func Fn1521(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn678(m, f, o)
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
	Fn661(m, r, s, 0, t, q)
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
	c = Fn4876(m, h, 2, 24)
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
	Fn660(m, n, n)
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>4))+uint32(_consts[75]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
	j = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G&15)+uint32(_consts[75]))))
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(H)
	d = d + 2
	e = e + j
	i = i - j
	goto f
h:
	w = 6
	goto i
}
func Fn1548(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn691(m, b, 1)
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
	Fn666(m, 1, 4, b)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = b
f:
	m.StepsLeft = c - 1
	Fn4547(m, l)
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
	j = Fn4627(m, g)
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
func Fn1550(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn691(m, b, 1)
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
	Fn666(m, 1, 4, b)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = b
f:
	m.StepsLeft = c - 1
	Fn4547(m, l)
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
	j = Fn4626(m, g, 0)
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
func Fn1568(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, H, o, I, e, J, K, p, q, L, f, g, N, O, r, s int32
	var P, t, u, v, w, x, y, Q, h, z, c, A, i, j, k, B int32
	var C, D, l, E, n, F, G int32
	d = 0
	H = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if H != 2 {
		goto d
	}
	e = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if J == 6 {
		goto e
	}
	p = 1
	m.StepsLeft = a - 1
	q = Fn678(m, e, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q == 0 {
		t = e
		u = p
		goto f
	}
	f = q
g:
	g = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if N == 6 {
		goto h
	}
	r = 2
	m.StepsLeft = a - 1
	s = Fn678(m, g, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if s != 0 {
		h = s
		goto b
	}
	t = g
	u = r
f:
	v = t
	w = 4
	x = u
	y = 9
i:
	m.StepsLeft = a - 1
	Fn661(m, y, x, 0, w, v)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if uint32(c) <= uint32(z) {
		goto j
	}
	G = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = G
	m.StepsLeft = a
	return
d:
	o = 2
	m.StepsLeft = a - 1
	Fn660(m, o, o)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		v = d
		w = d
		x = d
		y = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	K = *(*int32)(unsafe.Add(b, uint32(e)))
	f = K
	goto g
h:
	O = *(*int32)(unsafe.Add(b, uint32(g)))
	h = O
	goto b
j:
	A = 16
	i = 0
	if c == i {
		n = i
		goto c
	}
	j = z + f - c + A
	k = h + A
	B = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if C == D {
		goto m
	}
	n = C - D
c:
	if n != 0 {
		goto n
	}
	F = 3
o:
	G = F
	goto k
m:
	l = 1
	E = B - l
	if E != 0 {
		j = j + l
		k = k + l
		B = E
		goto l
	}
	n = i
	goto c
n:
	F = 2
	goto o
}
func Fn1585(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, r, g, s, d, t, h, i, u, v, j, k, l, n int32
	var w, x, e, o, y, z, p, A int32
	q = m.G0
	c = q - 16
	m.G0 = c
	f = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != f {
		goto c
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 4 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	u = Fn685(m, d, c+12, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto e
	}
	j = i
	k = d
	l = 9
f:
	n = 0
	m.StepsLeft = a - 1
	Fn661(m, l, j, n, n, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	if 256 <= uint32(e) {
		goto h
	}
	p = e
i:
	A = *(*int32)(unsafe.Add(b, uint32(p&255<<2)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(b, uint32(l1))) = A
	goto g
e:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = x
	goto b
c:
	g = 1
	m.StepsLeft = a - 1
	Fn660(m, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		j = 0
		k = 0
		l = f
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	e = h
	goto b
h:
	o = 0
	m.StepsLeft = a - 1
	Fn6150(m, o, 8192, 8560162, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+12)))
	p = z
	goto i
}
func Fn1652(m *base.Module, l0 int32, l1 int32) {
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
	Fn661(m, n, p, 0, o, l)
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
	Fn660(m, i, i)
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
	R = Fn498(m, u, 8410050, u)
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
	Fn706(m, e, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	N = Fn778(m, L, e, 8485189, 6, 1, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn1641(m, e-16, P)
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
func Fn1660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var p, g, a, c, e, h, i, j, k, f, l, n, o, q int32
	p = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	g = int32(uint32(p) >> 1)
	a = 0
	c = l0 + 17
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if a == g {
			break
		}
		e = int32(*(*uint8)(unsafe.Add(d, uint32(c-1))))
		h = e & 223
		i = h - 65 ^ (h - 71)
		j = 31
		if int32(uint32(i)>>(uint(j)%32))|(e^48-10)>>(uint(j)%32) == 0 {
			break
		}
		k = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
		f = k & 223
		l = f - 65 ^ (f - 71)
		n = 31
		if int32(uint32(l)>>(uint(n)%32))|(k^48-10)>>(uint(n)%32) == 0 {
			break
		}
		o = 31
		q = f + l>>(uint(o)%32)&217 - 16 | (i>>(uint(o)%32)&9+e)<<4
		*(*uint8)(unsafe.Add(d, uint32(a+l1))) = uint8(q)
		a = a + 1
		c = c + 2
		continue
		break
	}
	m.StepsLeft = b
	return base.B2i32(uint32(g) <= uint32(a))
}
func Fn1685(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, s, l, t, n, o, p, q, u, v, c, w, d, x, r int32
	var y, z, A, B, C, e, D, E, F, g, h, i, j, G int32
	f = 0
	k = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != k {
		goto d
	}
	n = l0 + 48
	o = 1
	p = 6
	q = 9
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 10 {
		goto e
	}
	c = n
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 7 {
		g = c
		h = q
		i = o
		j = p
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(x) {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	e = C
i:
	D = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(D) <= 1 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4490(m, e, l2, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn661(m, h, i, 0, j, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	l = 1
	m.StepsLeft = b - 1
	Fn660(m, l, l)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		g = f
		h = k
		i = f
		j = f
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	c = v + 8
	goto f
g:
	m.StepsLeft = b - 1
	r = Fn4433(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		e = r
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A - 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B != 7 {
		g = c
		h = q
		i = o
		j = p
		goto b
	}
	goto h
j:
	m.StepsLeft = b - 1
	Fn4488(m, e, 152, l2, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1695(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, g, h, u, i, j, e, v, w, k, l, n, x, o, p int32
	var f, y, z, q, r, s, c int32
	m.StepsLeft = b - 1
	d = Fn4601(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 10 {
		goto d
	}
	i = l1
	j = g
e:
	if j == 8 {
		goto f
	}
	if d != 0 {
		c = d
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = base.B2i32(uint32(s) < uint32(r)) - base.B2i32(uint32(r) < uint32(s))
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	j = u
	goto e
f:
	switch d {
	case 0:
		goto b
	case 1:
	default:
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+19)))
	if w&16 == 0 {
		c = 1
		goto a
	}
	k = -1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l == 10 {
		goto g
	}
	o = l0
	p = l
h:
	if p&255 != 8 {
		c = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+19)))
	if z&16 == 0 {
		c = k
		goto a
	}
	if f == e {
		goto b
	}
	if uint32(f) < uint32(e) {
		goto i
	}
	q = 1
j:
	m.StepsLeft = b
	return q
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	p = x
	goto h
i:
	q = -1
	goto j
}
func Fn1713(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn4602(m, e, d)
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
	y = Fn4601(m, b+16, b)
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
func Fn1721(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, d, e, h, r, i, s, t, u, j, v, k, w, l, n int32
	var x, y, f, o, p, g int32
	q = m.G0
	b = q - 32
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
	s = Fn4602(m, e, d)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
f:
	if f != 0 {
		g = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = base.B2i32(uint32(p) < uint32(o)) - base.B2i32(uint32(o) < uint32(p))
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	x = Fn4601(m, b+16, b)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = w
	n = 4
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto j
	}
	j = 262
k:
	l = d
	n = j
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r < h {
		goto l
	}
	i = -1
m:
	g = i
	goto b
l:
	i = 1
	goto m
a:
	m.StepsLeft = c
	return 0
j:
	j = 6
	goto k
g:
	k = 6
	goto h
}
func Fn1831(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, i, j, k, r, l, n, o, s, d, t, u, p, v, w int32
	var e, f, g, h, x, y, z, A, B int32
	var C int64
	_ = A
	q = m.G0
	c = q - 32
	m.G0 = c
	i = 1
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = i
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto d
	}
	n = l0 + 48
	o = 9
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 7 {
		e = i
		f = n
		g = o
		h = 6
		goto c
	}
	if j == 1 {
		goto b
	}
	d = l0 - -64
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if t == 4 {
		goto e
	}
	p = 2
	m.StepsLeft = a - 1
	v = Fn685(m, d, c+28, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	e = p
	f = d
	g = o
	h = 0
c:
	m.StepsLeft = a - 1
	Fn661(m, g, e, 0, h, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn1762(m, c+20)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(c)+20))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = C
	z = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	A = Fn1830(m, c+8, n, z, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
d:
	k = 1
	m.StepsLeft = a - 1
	Fn660(m, k, 2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		l = 0
		e = l
		f = 0
		g = k
		h = l
		goto c
	}
a:
	m.StepsLeft = a
	return
e:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = u
	goto b
}
func Fn1853(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, g, n, c, s, h, t, u, v, w, d, e, i, j, o int32
	var p, q, r, k int32
	f = 0
	if l0 == f {
		k = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		k = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if g != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	c = Fn4865(m, 4088)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if t == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	d = c
	e = w
g:
	i = d + 8
	j = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j <= e {
		goto i
	}
	k = i + e<<4
a:
	m.StepsLeft = b
	return k
b:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n < 255 {
		d = g
		e = n
		goto g
	}
	goto c
d:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	goto f
i:
	o = 4
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i+j<<(uint(o)%32))+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(i+q<<(uint(o)%32))+12)) = p
	j = r
	goto h
}
func Fn1898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, s, d, k, f, c, l, n, g, o, e, p, q, t, u, v int32
	var w, x, y, z, h, A, B, C, D, r, E, i int32
	j = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c != 0 {
		goto g
	}
	if l5&2 != 0 {
		goto h
	}
b:
	if l4 == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = D
i:
	i = 2
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b - 1
	Fn1343(m, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	goto c
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		e = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	e = g
e:
	if e == 0 {
		goto k
	}
	q = e
l:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = t
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	x = Fn1899(m, k, l0, l3, u, v, d+12, w&1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1343(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = c
	goto f
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	e = n
	goto e
k:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto m
	}
	q = p
	goto l
a:
	m.StepsLeft = b
	return 0
n:
	r = c
	goto d
o:
	if f == 0 {
		i = h
		goto c
	}
	r = f
	goto d
h:
	h = 0
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	B = Fn1899(m, k, l0, l3, h, h, d+12, A&1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto o
	}
	goto b
	goto b
}
func Fn1933(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, i, c, o, j, p, q, r, k, e, f, g, s, d, t int32
	var u, v, h int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, _consts[77]))
	if i != 0 {
		goto f
	}
	c = 11203712
g:
	if c == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if o&4 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	m.StepsLeft = a - 1
	Fn4415(m, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+20))
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = r * 24
	f = k
	g = k + 20
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if s == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	if d == 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if t&64 == 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn722(m, l1, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	h = 24
	e = e - h
	f = f + h
	g = g + h
	goto h
e:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(b, uint32(l1))) = 10215564
	goto c
f:
	c = i
	goto g
i:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = u + 1
	goto j
}
func Fn1969(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, f, u, g, h, v, w, c, x, y, z, A, i, j, k int32
	var l, n, o, p, B, C, q, D, r, E, F, s, G, d, H int32
	e = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != e {
		goto c
	}
	h = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 9 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if i != 0 {
		goto f
	}
	j = 9
g:
	if i != 0 {
		goto h
	}
	k = 14
i:
	l = h
	n = j
	o = k
	p = 1
j:
	m.StepsLeft = b - 1
	Fn661(m, n, p, 0, o, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = C - 4
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if D != 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	s = Fn4848(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	m.StepsLeft = b
	return
c:
	f = 1
	m.StepsLeft = b - 1
	Fn660(m, f, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = 0
		l = g
		n = e
		o = 0
		p = g
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	w = *(*int32)(unsafe.Add(a, _consts[78]))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == x {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[79]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == z {
		goto b
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
f:
	j = 1
	goto g
h:
	k = 0
	goto i
k:
	r = 0
	m.StepsLeft = b - 1
	Fn4371(m, r, 8503260, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn1978(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[80]))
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
	Fn661(m, o, p, r, s, q)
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
	Fn660(m, u, u)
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
	Q = *(*int32)(unsafe.Add(a, _consts[80]))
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
func Fn1995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, f, l, n, o, c, p, q, r, s, g, h, t, u int32
	var v, d, w, i, x int32
	e = 11296552
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[2])) = j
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
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (x - i) >> 4
	m.StepsLeft = b
	return 0
a:
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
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
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = s + 16
	goto b
e:
	m.StepsLeft = b - 1
	Fn4543(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[2]))
		c = o
		goto f
	}
g:
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if h == t {
		goto h
	}
	d = h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 8
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = w + 16
	goto d
h:
	m.StepsLeft = b - 1
	Fn4543(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	d = v
	goto i
}
func Fn1998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, n, o, c, e, g, p, q, h, r, s, t, f int32
	var u, v, i, w int32
	var x int64
	j = 11296552
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[2])) = k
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
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if h == r {
		goto d
	}
	f = h
e:
	x = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(f))) = x
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = v + 16
b:
	c = c + (l<<1&8 ^ 24)
	e = e - 1
	goto c
a:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (w - i) >> 4
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn4543(m, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		f = t
		goto e
	}
	m.StepsLeft = b
	return 0
}
func Fn2034(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, x, h, y, c, z, A, i, j, B, k, d, C, D, l, n int32
	var E, o, p, q, r, s, t, F, e, u, G, v, H, I, w, f int32
	g = 0
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != 2 {
		goto d
	}
	c = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn678(m, c, i)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j == 0 {
		o = c
		p = i
		goto f
	}
	k = j
g:
	d = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C == 6 {
		goto h
	}
	l = 2
	m.StepsLeft = a - 1
	n = Fn678(m, d, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto b
	}
	o = d
	p = l
f:
	q = 4
	r = o
	s = p
	t = 9
i:
	m.StepsLeft = a - 1
	Fn661(m, t, s, 0, q, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	u = Fn2030(m, e, 9229536)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if u == 0 {
		f = 2
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if v == 0 {
		f = 3
		goto c
	}
	m.StepsLeft = a - 1
	H = m.T0[v].(func(*base.Module, int32, int32) int32)(m, k, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto j
	}
	w = 2
k:
	f = w
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.StepsLeft = a
	return
d:
	h = 2
	m.StepsLeft = a - 1
	Fn660(m, h, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		q = 0
		r = g
		s = g
		t = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	k = A
	goto g
h:
	D = *(*int32)(unsafe.Add(b, uint32(d)))
	e = D
	goto b
j:
	w = 3
	goto k
}
func Fn2055(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, n, o, i, p, c, q, r, s, t, u, v, w, x, y, z int32
	var A, e, B, C, D, E, f, j, d, g, F, G, H, I, J, K int32
	var k, l, L, N int32
	_, _, _, _ = r, t, H, J
	h = 0
	m.StepsLeft = a - 1
	n = Fn3035(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n&255 != 81 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn4880(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn2059(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn2059(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn2056(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	m.StepsLeft = a - 1
	x = Fn2056(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = x
	m.StepsLeft = a - 1
	z = Fn3042(m, l0, 24, 1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn2059(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	if e == 0 {
		goto d
	}
	f = e
e:
	if 256 < uint32(f) {
		goto b
	}
	j = f
	d = h
	g = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) < uint32(j) {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	i = 0
	m.StepsLeft = a - 1
	Fn6150(m, i, 2, 8571194, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	C = Fn3031(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+20))
	f = E
	goto e
g:
	m.StepsLeft = a - 1
	F = Fn3035(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn3035(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn3035(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = F + 1
	if k < d {
		goto h
	}
	l = k
i:
	L = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = L
	d = l
	g = g + 1
	goto f
h:
	l = d
	goto i
}
func Fn2079(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, v, i, c, j, k, w, d, x, y, z, A, B, l int32
	var n, o, p, q, r, s, C, e, t, D, u, E, F int32
	_ = E
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto f
	}
	c = 0
	if f == c {
		e = c
		goto b
	}
	j = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if k != 9 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, _consts[78]))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if w != x {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = A
b:
	m.StepsLeft = a - 1
	t = Fn2076(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	u = 0
	m.StepsLeft = a - 1
	E = Fn3042(m, t, u, u)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn661(m, p, s, 0, q, r)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
f:
	g = 1
	h = 0
	m.StepsLeft = a - 1
	Fn660(m, h, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		i = 0
		p = g
		q = h
		r = i
		s = i
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	l = *(*int32)(unsafe.Add(b, _consts[4]))
	if l != 0 {
		goto j
	}
	n = 9
k:
	if l != 0 {
		goto l
	}
	o = 15
m:
	p = n
	q = o
	r = j
	s = 1
	goto d
g:
	if k != 1 {
		goto e
	}
	e = c
	goto b
n:
	m.StepsLeft = a - 1
	Fn667(m, 1, 8493847, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
h:
	y = *(*int32)(unsafe.Add(b, _consts[79]))
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if y != z {
		goto n
	}
	goto i
j:
	n = 1
	goto k
l:
	o = 0
	goto m
}
func Fn2098(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, p, O, q, P, k, Q, r, s, R, S, c, t, u, f, T int32
	var g, U, h, V, i, W, l, d, v, w, x, y, n, z, A, B int32
	var o, C, D, X, e, E, F, G, H, I, J, K, Y, L, Z, aa int32
	var N, ab int32
	j = 0
	p = 1
	O = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if O != p {
		goto d
	}
	k = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if Q != 6 {
		goto e
	}
	S = *(*int32)(unsafe.Add(b, uint32(k)))
	c = S
f:
	t = 16
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = c + t
	if f&3 == 0 {
		d = f
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if T == 0 {
		goto g
	}
	g = c + 17
	if g&3 == 0 {
		d = g
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if U == 0 {
		e = g
		goto b
	}
	h = c + 18
	if h&3 == 0 {
		d = h
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if V == 0 {
		e = h
		goto b
	}
	i = c + 19
	if i&3 == 0 {
		d = i
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if W == 0 {
		e = i
		goto b
	}
	l = c + 20
	if l&3 != 0 {
		e = l
		goto b
	}
	d = l
a:
	v = d - 5
	w = d - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 4
	y = v + x
	n = w + x
	z = *(*int32)(unsafe.Add(b, uint32(n)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = n
		goto h
	}
	B = y
	o = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 1
	D = B + C
	X = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if X != 0 {
		B = D
		o = o + C
		goto i
	}
	e = D
b:
	E = e - f
j:
	if u == E {
		goto k
	}
	F = 1
	G = t
l:
	H = 9
	I = k
	J = F
	K = G
m:
	m.StepsLeft = a - 1
	Fn661(m, H, J, 0, K, I)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	m.StepsLeft = a
	return
k:
	if u != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	ab = *(*int32)(unsafe.Add(b, _consts[81]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = ab
	m.StepsLeft = a
	return
d:
	q = 1
	m.StepsLeft = a - 1
	Fn660(m, q, q)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		H = p
		I = j
		J = j
		K = j
		goto m
	}
c:
	m.StepsLeft = a
	return
e:
	r = 1
	m.StepsLeft = a - 1
	s = Fn678(m, k, r)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if s != 0 {
		c = s
		goto f
	}
	F = r
	G = 16
	goto l
g:
	E = 0
	goto j
n:
	m.StepsLeft = a - 1
	L = Fn2094(m, c)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = L
	aa = *(*int32)(unsafe.Add(b, uint32(L)+4))
	if aa&64 != 0 {
		goto o
	}
	N = 262
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = N
	m.StepsLeft = a
	return
o:
	N = 6
	goto p
}
func Fn2108(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, g, k, c, l, e, n, o, p, q, r, s, h, t, u int32
	var i, v, w, x, f, y int32
	var z int64
	j = m.G0
	d = j - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g | 128
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(e)
	z = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	n = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	p = Fn3109(m, o, c, d, e, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = u&-129 | g&128
	i = -1
	if p != 0 {
		f = i
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 0 {
		f = i
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn4584(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w - 1
c:
	m.StepsLeft = b - 1
	Fn4547(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.G0 = d + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn2118(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, k, l, n, c, o, p, q, r, s, t, f, g int32
	var u, d, v int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	i = Fn707(m, l2, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn727(m, l2, 8398704, 7)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if r != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(t)+188))
	if f != 0 {
		goto g
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn726(m, l2, 8398704, 7, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.G0 = c + 16
	goto e
f:
	m.StepsLeft = b - 1
	Fn4547(m, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	m.StepsLeft = b
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = 0
	m.StepsLeft = b - 1
	Fn3107(m, f, g, u, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2155(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l int64
	var n, o, p, d, q, r, s, t, u, v, c, w, e, f int32
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if n != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	if t != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	k = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
a:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = l
	f = 1
e:
	m.StepsLeft = b
	return f
c:
	o = 9230784
	p = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, o, 4)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	if d == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 0
d:
	u = 9230784
	v = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	c = m.T0[v].(func(*base.Module, int32, int32) int32)(m, u, 16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	if c == 0 {
		f = 0
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	i = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto a
}
func Fn2175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, g, h, u, v, w, x, y, i, l, z, A, B, k, n int32
	var d, c, C, D, E, o, f, F, p, G, H, I, J, q, K, r int32
	var L, N, s, e int32
	j = 0
	t = m.G0
	g = t - 16
	m.G0 = g
	if base.B2i32(l0 == j)|base.B2i32(base.B2i32(l1 == j) == base.B2i32(l2 != j)) != 0 {
		e = 2
		goto a
	}
	h = 0
	u = *(*int32)(unsafe.Add(a, _consts[84]))
	if u == h {
		i = h
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[85]))
	if v == 0 {
		i = h
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[86]))
	if w == 0 {
		i = h
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[87]))
	if x == 0 {
		i = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[88]))
	i = base.B2i32(y != 0)
c:
	if i != 1 {
		goto i
	}
	if l1 == 0 {
		goto e
	}
	if l0 == 0 {
		goto j
	}
	l = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z != 0 {
		k = l
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A != 0 {
		k = l
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = base.B2i32(B != 0)
f:
	n = k
k:
	if n == 0 {
		goto l
	}
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		f = d
		goto b
	}
	c = l1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto n
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch C - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		o = c
		goto g
	default:
		f = d
	case 4:
		goto o
	}
b:
	if f != 0 {
		goto e
	}
	e = 1
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
i:
	e = 10
	goto a
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if F != 1 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == G {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, 9230784, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	if l1 == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if J == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	r = 8
	m.StepsLeft = b - 1
	L = Fn2148(m, l0+r, g+r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if L != 0 {
		goto s
	}
	s = 3
t:
	e = s
	goto a
j:
	n = 0
	goto k
l:
	e = 12
	goto a
n:
	f = 1
	goto b
g:
	c = o + 1
	goto m
o:
	if l2-c < 3 {
		f = d
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch D - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		f = d
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch E - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		o = c + 2
		goto g
	default:
		f = d
		goto b
	}
d:
	m.StepsLeft = b
	return 0
p:
	e = 0
	goto a
q:
	m.StepsLeft = b - 1
	q = Fn2171(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if q != 0 {
		e = q
		goto a
	}
	goto r
s:
	s = 0
	goto t
}
func Fn2180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ap = Fn2182(m, c, l1+2, l2)
	a = m.M
	b = m.StepsLeft
	d = ap
	goto f
y:
	m.StepsLeft = b - 1
	Fn2179(m, c, L&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ao = Fn2182(m, c, l1+1, l2)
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
	Fn2179(m, c, 2)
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
	Fn2179(m, c, N)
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
	Fn2179(m, c, O)
	a = m.M
	b = m.StepsLeft
	goto n
v:
	m.StepsLeft = b - 1
	Fn2179(m, c, 0)
	a = m.M
	b = m.StepsLeft
	d = l1 + 1
	goto f
ae:
	m.StepsLeft = b - 1
	Fn2179(m, c, s&255)
	a = m.M
	b = m.StepsLeft
	d = l1 + 2
	goto f
ad:
	m.StepsLeft = b - 1
	Fn2179(m, c, 5)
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
	Fn2179(m, c, P)
	a = m.M
	b = m.StepsLeft
	d = l1 + 3
	goto f
ac:
	m.StepsLeft = b - 1
	Fn2179(m, c, s&255)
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
	aE = Fn2182(m, c, d+3, l2)
	a = m.M
	b = m.StepsLeft
	e = aE
	goto g
G:
	m.StepsLeft = b - 1
	Fn2179(m, c, S&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aD = Fn2182(m, c, d+2, l2)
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
	Fn2179(m, c, U)
	a = m.M
	b = m.StepsLeft
	w = d + U
	if uint32(w) < uint32(l2) {
		goto af
	}
	goto q
E:
	m.StepsLeft = b - 1
	Fn2179(m, c, 1)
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
	Fn2179(m, c, T)
	a = m.M
	b = m.StepsLeft
	goto p
D:
	m.StepsLeft = b - 1
	Fn2179(m, c, 0)
	a = m.M
	b = m.StepsLeft
	e = d + 2
	goto g
ai:
	m.StepsLeft = b - 1
	Fn2179(m, c, x&255)
	a = m.M
	b = m.StepsLeft
	e = d + 3
	goto g
ah:
	m.StepsLeft = b - 1
	Fn2179(m, c, 5)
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
	Fn2179(m, c, V)
	a = m.M
	b = m.StepsLeft
	e = d + 4
	goto g
ag:
	m.StepsLeft = b - 1
	Fn2179(m, c, x&255)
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
	aT = Fn2182(m, c, e+3, l2)
	a = m.M
	b = m.StepsLeft
	f = aT
	goto h
O:
	m.StepsLeft = b - 1
	Fn2179(m, c, Z&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aS = Fn2182(m, c, e+2, l2)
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
	Fn2179(m, c, ab)
	a = m.M
	b = m.StepsLeft
	B = e + ab
	if uint32(B) < uint32(l2) {
		goto aj
	}
	goto s
M:
	m.StepsLeft = b - 1
	Fn2179(m, c, 1)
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
	Fn2179(m, c, aa)
	a = m.M
	b = m.StepsLeft
	goto r
L:
	m.StepsLeft = b - 1
	Fn2179(m, c, 0)
	a = m.M
	b = m.StepsLeft
	f = e + 2
	goto h
am:
	m.StepsLeft = b - 1
	Fn2179(m, c, C&255)
	a = m.M
	b = m.StepsLeft
	f = e + 3
	goto h
al:
	m.StepsLeft = b - 1
	Fn2179(m, c, 5)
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
	Fn2179(m, c, ac)
	a = m.M
	b = m.StepsLeft
	f = e + 4
	goto h
ak:
	m.StepsLeft = b - 1
	Fn2179(m, c, C&255)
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
	a8 = Fn2182(m, c, f+3, l2)
	a = m.M
	b = m.StepsLeft
	n = a8
	goto i
W:
	m.StepsLeft = b - 1
	Fn2179(m, c, af&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn2182(m, c, f+2, l2)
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
	Fn2179(m, c, ah)
	a = m.M
	b = m.StepsLeft
	G = f + ah
	if uint32(G) < uint32(l2) {
		goto an
	}
	goto u
U:
	m.StepsLeft = b - 1
	Fn2179(m, c, 1)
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
	Fn2179(m, c, ag)
	a = m.M
	b = m.StepsLeft
	goto t
T:
	m.StepsLeft = b - 1
	Fn2179(m, c, 0)
	a = m.M
	b = m.StepsLeft
	n = f + 2
	goto i
aq:
	m.StepsLeft = b - 1
	Fn2179(m, c, H&255)
	a = m.M
	b = m.StepsLeft
	n = f + 3
	goto i
ap:
	m.StepsLeft = b - 1
	Fn2179(m, c, 5)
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
	Fn2179(m, c, ai)
	a = m.M
	b = m.StepsLeft
	n = f + 4
	goto i
ao:
	m.StepsLeft = b - 1
	Fn2179(m, c, H&255)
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
func Fn2184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	if uint32(l2) <= uint32(l1) {
		goto a
	}
	c = l2 - l1
	if c <= 1 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	switch d - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto d
	default:
	}
	m.StepsLeft = a - 1
	Fn2193(m, l0, l1+1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn2193(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto c
d:
	if c == 2 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+2)))
	switch e - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto e
	default:
	}
	m.StepsLeft = a - 1
	Fn2193(m, l0, l1+2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	goto c
e:
	m.StepsLeft = a
	return l1 + 3
b:
	m.StepsLeft = a
	return 0
}
func Fn2199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2193(m, l0, b)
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
	k = Fn2200(m, l0, e, l2)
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
	Fn2193(m, l0, l2)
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
	d = Fn2197(m, l0, b, l2)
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
func Fn2205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var b, f, c, g, d int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(uint32(l1) <= uint32(l0)) != 0 {
		d = b
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	switch f - 65 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto b
	default:
		d = b
	}
a:
	m.StepsLeft = a
	return d
b:
	c = l0 + 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(c) {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
	switch g - 43 {
	case 0, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
		goto e
	default:
		d = b
		goto a
	}
d:
	d = 1
	goto a
e:
	c = c + 1
	goto c
}
func Fn2206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[84]))
	if q == e {
		f = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[85]))
	if r == 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[86]))
	if s == 0 {
		f = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[87]))
	if t == 0 {
		f = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[88]))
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
	z = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, 9230784, k)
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
	F = Fn2148(m, l0, d+8)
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
	B = Fn2156(m, l0)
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
	n = Fn2171(m, l0)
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
func Fn2214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, d, e, s, t, u, v, w, f, k, x, y, z, i, l int32
	var j, g, A, n, B, o, C, D, E, F, p, G, H, I, q, c int32
	h = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	if base.B2i32(l0 == h)|base.B2i32(base.B2i32(l1 == h) == base.B2i32(l2 != h)) != 0 {
		c = 2
		goto a
	}
	e = 0
	s = *(*int32)(unsafe.Add(a, _consts[84]))
	if s == e {
		f = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[85]))
	if t == 0 {
		f = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[86]))
	if u == 0 {
		f = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[87]))
	if v == 0 {
		f = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[88]))
	f = base.B2i32(w != 0)
b:
	if f != 1 {
		goto g
	}
	if l1 == 0 {
		goto d
	}
	if l0 == 0 {
		goto h
	}
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x != 0 {
		i = k
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y != 0 {
		i = k
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = base.B2i32(z != 0)
e:
	l = i
i:
	if l == 0 {
		goto j
	}
	j = 0
	if base.B2i32(l1 == j)|base.B2i32(l2 == j) == j {
		goto k
	}
l:
	n = 0
m:
	if n != 0 {
		goto d
	}
	c = 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
g:
	c = 10
	goto a
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if B != 1 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if o == C {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, 9230784, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	if l1 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if F == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	m.StepsLeft = b - 1
	H = Fn2148(m, l0+40, d+8)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if H != 0 {
		goto q
	}
	q = 3
r:
	c = q
	goto a
h:
	l = 0
	goto i
j:
	c = 13
	goto a
k:
	g = l1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(g) {
		goto t
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((A-48)&255) < 10 {
		g = g + 1
		goto s
	}
	goto l
t:
	n = 1
	goto m
c:
	m.StepsLeft = b
	return 0
n:
	c = 0
	goto a
o:
	m.StepsLeft = b - 1
	p = Fn2171(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if p != 0 {
		c = p
		goto a
	}
	goto p
q:
	q = 0
	goto r
}
func Fn2218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, g, h, q, r, s, t, u, i, d, c, v, w, x, k int32
	var e, y, l, z, A, B, C, n, D, E, F, o, f int32
	j = 0
	p = m.G0
	g = p - 16
	m.G0 = g
	if base.B2i32(l0 == j)|base.B2i32(base.B2i32(l1 == j) == base.B2i32(l2 != j)) != 0 {
		f = 2
		goto a
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[84]))
	if q == h {
		i = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[85]))
	if r == 0 {
		i = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[86]))
	if s == 0 {
		i = h
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[87]))
	if t == 0 {
		i = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[88]))
	i = base.B2i32(u != 0)
c:
	if i != 1 {
		goto h
	}
	if l1 == 0 {
		goto e
	}
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		e = d
		goto b
	}
	c = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch v - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		k = c
		goto f
	default:
		e = d
	case 4:
		goto k
	}
b:
	if e != 0 {
		goto e
	}
	f = 1
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
h:
	f = 10
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if y != 1 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, 9230784, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	if l1 == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if C == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	m.StepsLeft = b - 1
	E = Fn2148(m, l0+56, g+8)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if E != 0 {
		goto o
	}
	o = 3
p:
	f = o
	goto a
j:
	e = 1
	goto b
f:
	c = k + 1
	goto i
k:
	if l2-c < 3 {
		e = d
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch w - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		e = d
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch x - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		k = c + 2
		goto f
	default:
		e = d
		goto b
	}
d:
	m.StepsLeft = b
	return 0
l:
	f = 0
	goto a
m:
	m.StepsLeft = b - 1
	n = Fn2171(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if n != 0 {
		f = n
		goto a
	}
	goto n
o:
	o = 0
	goto p
}
func Fn2219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, g, h, q, r, s, t, u, i, d, c, v, w, x, k int32
	var e, y, l, z, A, B, C, n, D, E, F, o, f int32
	j = 0
	p = m.G0
	g = p - 16
	m.G0 = g
	if base.B2i32(l0 == j)|base.B2i32(base.B2i32(l1 == j) == base.B2i32(l2 != j)) != 0 {
		f = 2
		goto a
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[84]))
	if q == h {
		i = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[85]))
	if r == 0 {
		i = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[86]))
	if s == 0 {
		i = h
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[87]))
	if t == 0 {
		i = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[88]))
	i = base.B2i32(u != 0)
c:
	if i != 1 {
		goto h
	}
	if l1 == 0 {
		goto e
	}
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		e = d
		goto b
	}
	c = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch v - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		k = c
		goto f
	default:
		e = d
	case 4:
		goto k
	}
b:
	if e != 0 {
		goto e
	}
	f = 1
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
h:
	f = 10
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if y != 1 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, 9230784, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	if l1 == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if C == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	m.StepsLeft = b - 1
	E = Fn2148(m, l0 - -64, g+8)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if E != 0 {
		goto o
	}
	o = 3
p:
	f = o
	goto a
j:
	e = 1
	goto b
f:
	c = k + 1
	goto i
k:
	if l2-c < 3 {
		e = d
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch w - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		e = d
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch x - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		k = c + 2
		goto f
	default:
		e = d
		goto b
	}
d:
	m.StepsLeft = b
	return 0
l:
	f = 0
	goto a
m:
	m.StepsLeft = b - 1
	n = Fn2171(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if n != 0 {
		f = n
		goto a
	}
	goto n
o:
	o = 0
	goto p
}
func Fn2232(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, r, j, l, f, g, s, n, t, u, v, w, x, y, k, z int32
	var o, A, p, d, c, B, C, D, q, h, E, F, G, i int32
	_ = F
	e = 0
	r = m.G0
	j = r - 16
	m.G0 = j
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l == e {
		i = e
		goto a
	}
	f = l0 + 16
	g = f + l
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if s == 91 {
		goto g
	}
	k = 0
	z = m.G0
	o = z - 16
	m.G0 = o
	if base.B2i32(f == k)|base.B2i32(g == k) == k {
		goto h
	}
	p = k
i:
	m.G0 = o + 16
	if p == 1 {
		i = e
		goto a
	}
	d = 0
	if base.B2i32(f == d)|base.B2i32(g == d) != 0 {
		h = d
		goto b
	}
	c = f
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) <= uint32(c) {
		goto k
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch B - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		q = c
		goto e
	default:
		h = d
	case 4:
		goto l
	}
b:
	if h == 1 {
		i = e
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(j))) = 8399633
	E = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	F = Fn519(m, E, 0, 8508799, j)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	i = -1
a:
	m.G0 = j + 16
	m.StepsLeft = a
	return i
g:
	n = g - 1
	t = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if t != 93 {
		goto c
	}
	if l == 1 {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+17)))
	if u|32 != 118 {
		goto f
	}
	m.StepsLeft = a - 1
	v = Fn2212(m, l0+17, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if v != 0 {
		goto c
	}
	i = e
	goto a
f:
	m.StepsLeft = a - 1
	x = Fn2210(m, l0+17, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x != 0 {
		goto c
	}
	i = e
	goto a
d:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	A = Fn2180(m, o+12, f, g)
	b = m.M
	a = m.StepsLeft
	p = base.B2i32(A == 0)
	goto i
k:
	h = 1
	goto b
e:
	c = q + 1
	goto j
l:
	if g-c < 3 {
		h = d
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	switch C - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		h = d
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	switch D - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		q = c + 2
		goto e
	default:
		h = d
		goto b
	}
}
func Fn2233(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, d, u, g, n, v, w, R, o, S, T, h, x, p, y, z int32
	var U, c, A, V, i, W, j, X, B, k, Y, q, e, C, D, E int32
	var F, r, G, H, I, s, J, K, Z, f, L, N, t, l, aa, O int32
	var ab, ac, ad, P int32
	_ = ac
	Q = m.G0
	d = Q - 16
	m.G0 = d
	if l0 < 0 {
		goto c
	}
	T = 0
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(T)
	h = l0
	x = d + 15
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = x - 1
	y = 10
	z = base.I32_div_u_s(h, y)
	U = h - z*y | 48
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(U)
	if 9 < uint32(h) {
		h = z
		x = p
		goto d
	}
	c = p
e:
	A = 0
	if c&3 == A {
		e = c
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if V == 0 {
		goto f
	}
	i = c + 1
	if i&3 == 0 {
		e = i
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if W == 0 {
		f = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		e = j
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if X == 0 {
		f = j
		goto b
	}
	B = 3
	k = c + B
	if k&B == 0 {
		e = k
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if Y == 0 {
		f = k
		goto b
	}
	q = c + 4
	if q&3 != 0 {
		f = q
		goto b
	}
	e = q
a:
	C = e - 5
	D = e - 4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 4
	F = C + E
	r = D + E
	G = *(*int32)(unsafe.Add(b, uint32(r)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = r
		goto g
	}
	I = F
	s = r
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = 1
	K = I + J
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if Z != 0 {
		I = K
		s = s + J
		goto h
	}
	f = K
b:
	L = f - c
i:
	N = L + c
	t = 0
	if base.B2i32(c == t)|base.B2i32(N == t) == t {
		goto j
	}
k:
	O = 0
l:
	if O == 0 {
		goto m
	}
	P = A
n:
	m.G0 = d + 16
	m.StepsLeft = a
	return P
c:
	u = 0
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(u)
	g = u - l0
	n = d + 14
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 10
	w = base.I32_div_u_s(g, v)
	R = g - w*v | 48
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(R)
	o = n - 1
	if 9 < uint32(g) {
		g = w
		n = o
		goto o
	}
	S = 45
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(S)
	c = o
	goto e
f:
	L = 0
	goto i
j:
	l = c
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(N) <= uint32(l) {
		goto q
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if uint32((aa-48)&255) < 10 {
		l = l + 1
		goto p
	}
	goto k
q:
	O = 1
	goto l
m:
	*(*int32)(unsafe.Add(b, uint32(d))) = 8402371
	ab = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	ac = Fn519(m, ab, 0, 8508799, d)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		P = -1
		goto n
	}
	m.StepsLeft = a
	return 0
}
func Fn2250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, X, G, c, x, d, l, Y, H, n, y, o, Z, I, p, z int32
	var q, aa, A, r, B, s, ab, J, K, e, f, j, ac, t, C, ad int32
	var L, N, O, P, D, Q, E, g, h, u, R, ae, S, T, v, i int32
	var k, af, U, ag, ah, V, W, F int32
	m.StepsLeft = a - 1
	w = Fn2223(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if w == 0 {
		goto g
	}
	G = 1
	c = *(*int32)(unsafe.Add(b, uint32(w)+8))
	if c == 0 {
		F = G
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if x == 0 {
		F = G
		goto d
	}
	d = x - c
	l = 0
	if base.B2i32(c&3 == l)|base.B2i32(d == l) == l {
		goto h
	}
	e = c
	f = d
	j = base.B2i32(d != l)
b:
	if j == 0 {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(58 == ac)|base.B2i32(uint32(f) < 4) == 0 {
		goto i
	}
	Q = e
	E = f
j:
	if E == 0 {
		goto e
	}
	g = Q
	h = E
a:
	u = g
	R = h
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if 58 == ae {
		goto l
	}
	S = 1
	T = R - S
	if T != 0 {
		u = u + S
		R = T
		goto k
	}
e:
	v = 0
m:
	if v == 0 {
		goto f
	}
	i = x + (v ^ -1)
	if i <= 0 {
		goto f
	}
	m.StepsLeft = a - 1
	k = Fn4873(m, i&2147483640+24)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(k))) = 94489280513
	U = k + 16
	if i != 0 {
		goto n
	}
o:
	ag = 0
	*(*uint8)(unsafe.Add(b, uint32(i+U))) = uint8(ag)
	V = k
	W = 262
p:
	*(*int32)(unsafe.Add(b, uint32(l2))) = V
	F = W
d:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = F
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return -1
f:
	ah = *(*int32)(unsafe.Add(b, _consts[81]))
	V = ah
	W = 6
	goto p
h:
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if Y == 58 {
		goto q
	}
	H = 1
	n = d - H
	y = 0
	o = c + H
	if base.B2i32(o&3 == y)|base.B2i32(n == y) != 0 {
		e = o
		f = n
		j = base.B2i32(n != y)
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if Z == 58 {
		g = o
		h = n
		goto a
	}
	I = 2
	p = d - I
	z = 0
	q = c + I
	if base.B2i32(q&3 == z)|base.B2i32(p == z) != 0 {
		e = q
		f = p
		j = base.B2i32(p != z)
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aa == 58 {
		g = q
		h = p
		goto a
	}
	A = 3
	r = d - A
	B = 0
	s = c + A
	if base.B2i32(s&A == B)|base.B2i32(r == B) != 0 {
		e = s
		f = r
		j = base.B2i32(r != B)
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if ab == 58 {
		g = s
		h = r
		goto a
	}
	J = 4
	K = d - J
	e = c + J
	f = K
	j = base.B2i32(K != 0)
	goto b
q:
	g = c
	h = d
	goto a
i:
	t = e
	C = f
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = *(*int32)(unsafe.Add(b, uint32(t)))
	L = ad ^ 976894522
	N = -2139062144
	if (16843008-L|L)&N != N {
		g = t
		h = C
		goto a
	}
	O = 4
	P = t + O
	D = C - O
	if 3 < uint32(D) {
		t = P
		C = D
		goto r
	}
	Q = P
	E = D
	goto j
l:
	v = u
	goto m
n:
	base.MemoryCopy(m, U, v+1, i)
	goto o
}
func Fn2251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, i, d, g, o, p, j, q, r, e, f, s, k, t, l int32
	var h int32
	m.StepsLeft = b - 1
	c = Fn2223(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d == 0 {
		h = i
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		h = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o == 0 {
		goto d
	}
e:
	j = 1
	m.StepsLeft = b - 1
	q = Fn4400(m, 8522906, j, d, g-d, 8522883, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = q
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	h = 262
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return -1
g:
	e = g - d
	m.StepsLeft = b - 1
	f = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	k = f + 16
	if e != 0 {
		goto h
	}
i:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(t)
	l = f
	goto f
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if p == 0 {
		goto g
	}
	goto e
h:
	base.MemoryCopy(m, k, d, e)
	goto i
}
func Fn2291(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if 194727 < uint32(l0) {
		a = 65535
		goto a
	}
	if uint32(l0) <= 65517 {
		goto c
	}
	if uint32(l0) < 131210 {
		a = 65535
		goto a
	}
	if uint32(l0) < 172369 {
		goto d
	}
	if uint32(l0) < 194708 {
		a = 65535
		goto a
	}
	if l0 == 194727 {
		a = 65535
		goto a
	}
	b = 10968976
	c = -389416
b:
	d = int32(*(*uint16)(unsafe.Add(e, uint32(c+(b+l0<<1)))))
	a = d
a:
	return a & 65535
c:
	if uint32(l0-167) < 939 {
		goto e
	}
	if uint32(l0) < 8211 {
		a = 65535
		goto a
	}
	if uint32(l0) < 40882 {
		goto f
	}
	if uint32(l0) <= 64011 {
		a = 65535
		goto a
	}
	b = 10883632
	c = -128024
	goto b
e:
	b = 10816400
	c = -334
	goto b
f:
	b = 10818288
	c = -16422
	goto b
d:
	b = 10886656
	c = -262420
	goto b
}
func Fn2322(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	f := m.M
	var l, c, b, d, s, a, g, h, t, n, o, p, i, q, j, k int32
	var u, r int32
	l = 0
	if l0 != 59335 {
		goto c
	}
	r = 7457
d:
	m.StepsLeft = e
	return r
c:
	c = 207
	b = l
	d = l
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(c) <= uint32(d) {
		goto e
	}
	a = int32(uint32(c-d)>>1) + d
	g = *(*int32)(unsafe.Add(f, uint32(a<<3)+uint32(_consts[90])))
	if uint32(g) < uint32(l0) {
		goto f
	}
	if uint32(l0) < uint32(g) {
		goto g
	}
	n = a
	o = g
h:
	j = o
	k = n
b:
	u = *(*int32)(unsafe.Add(f, uint32(k<<3)+uint32(_consts[91])))
	r = u + l0 - j
	goto d
g:
	p = 0
	i = a - 1
	if i == p {
		c = p
		b = a
		goto a
	}
	q = *(*int32)(unsafe.Add(f, uint32(i<<3)+uint32(_consts[90])))
	if uint32(l0) < uint32(q) {
		c = i
		b = a
		goto a
	}
	j = q
	k = i
	goto b
e:
	s = *(*int32)(unsafe.Add(f, uint32(b<<3)+uint32(_consts[90])))
	n = b
	o = s
	goto h
f:
	h = a + 1
	if uint32(c) <= uint32(h) {
		b = a
		d = h
		goto a
	}
	t = *(*int32)(unsafe.Add(f, uint32(h<<3)+uint32(_consts[90])))
	if uint32(t) <= uint32(l0) {
		b = a
		d = h
		goto a
	}
	j = g
	k = a
	goto b
}
func Fn2386(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	f := m.M
	var n, c, b, d, s, a, g, h, t, o, p, q, i, r, j, k int32
	var u, l int32
	n = 0
	if base.B2i32(uint32(l0-39419) < 149581)|base.B2i32(1237575 < uint32(l0)) != 0 {
		l = 2097151
		goto b
	}
	if l0 == 7457 {
		l = 59335
		goto b
	}
	c = 207
	b = n
	d = n
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(c) <= uint32(d) {
		goto d
	}
	a = int32(uint32(c-d)>>1) + d
	g = *(*int32)(unsafe.Add(f, uint32(a<<3)+uint32(_consts[91])))
	if uint32(g) < uint32(l0) {
		goto e
	}
	if uint32(l0) < uint32(g) {
		goto f
	}
	o = a
	p = g
g:
	j = p
	k = o
c:
	u = *(*int32)(unsafe.Add(f, uint32(k<<3)+uint32(_consts[90])))
	l = u + l0 - j
b:
	m.StepsLeft = e
	return l
f:
	q = 0
	i = a - 1
	if i == q {
		c = q
		b = a
		goto a
	}
	r = *(*int32)(unsafe.Add(f, uint32(i<<3)+uint32(_consts[91])))
	if uint32(l0) < uint32(r) {
		c = i
		b = a
		goto a
	}
	j = r
	k = i
	goto c
d:
	s = *(*int32)(unsafe.Add(f, uint32(b<<3)+uint32(_consts[91])))
	o = b
	p = s
	goto g
e:
	h = a + 1
	if uint32(c) <= uint32(h) {
		b = a
		d = h
		goto a
	}
	t = *(*int32)(unsafe.Add(f, uint32(h<<3)+uint32(_consts[91])))
	if uint32(t) <= uint32(l0) {
		b = a
		d = h
		goto a
	}
	j = g
	k = a
	goto c
}
func Fn2511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn2284(m, h, e, k)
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
	s = Fn2488(m, c, h, l2+1)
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
func Fn2514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, j, g, k, l, f, d, h, n, i, o, p int32
	var q, r int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		f = c
		goto a
	}
	if c == 0 {
		goto d
	}
	if 2 < uint32(e) {
		f = c
		goto a
	}
	if uint32(c) <= 2 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2490(m, l1+4, l2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 0
	if base.B2i32(d == h)|base.B2i32(d == 5) == h {
		goto f
	}
g:
	m.StepsLeft = b
	return 0
c:
	i = 4
	m.StepsLeft = b - 1
	o = Fn2518(m, l0+i, l1+i, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = b
	return o
d:
	if uint32(e) <= 2 {
		goto h
	}
i:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	m.StepsLeft = b
	return g
h:
	m.StepsLeft = b - 1
	Fn2490(m, l1+4, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto i
	}
b:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto c
f:
	if uint32(d) <= 2 {
		goto c
	}
	if d != 4 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
		goto g
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = r
	m.StepsLeft = b
	return 0
}
func Fn2532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = 10147264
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
	s = 10147008
	n = 10
	goto f
d:
	j = i
	l = 8
	p = 10151664
	goto e
h:
	b = 1
	a = 0
	goto a
}
func Fn2546(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, k, l, e, f, g, n, h, o, p, q, r, s int32
	var t int32
	var u int64
	i = m.G0
	c = i - 32
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn2534(m, c+16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[92]))
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	if d != 0 {
		goto d
	}
	e = 8593637
e:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if d != 0 {
		goto f
	}
	f = 8593637
g:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	if d != 0 {
		goto h
	}
	g = 8593637
i:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	n = *(*int32)(unsafe.Add(b, _consts[93]))
	m.StepsLeft = a - 1
	h = Fn519(m, n, 0, 8428809, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(h)+16))
	m.StepsLeft = a - 1
	Fn769(m, p, h, 8418480, 6, c+16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l0 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4547(m, c+16)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4901(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	e = 8573268
	goto e
f:
	f = d
	goto g
h:
	g = 8573162
	goto i
j:
	m.StepsLeft = a - 1
	Fn4547(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = s
	u = *(*int64)(unsafe.Add(b, uint32(c)+16))
	*(*int64)(unsafe.Add(b, uint32(l0))) = u
	goto b
}
func Fn2599(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, c, h, w, i, x, d, j, k, l, y, n, o, p, q int32
	var z, r, e, A, s, t, u, B, C, f, D, E, F, G int32
	_ = F
	g = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	h = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != h {
		goto f
	}
	d = l0 + 48
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j == 6 {
		goto g
	}
	k = 1
	if j == k {
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn678(m, d, 1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto c
	}
	n = 9
	o = d
	p = k
	q = 5
h:
	m.StepsLeft = b - 1
	Fn661(m, n, p, 0, q, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(u)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	f = m.T0[C].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	E = *(*int32)(unsafe.Add(a, uint32(f-4)))
	m.StepsLeft = b - 1
	F = Fn2225(m, E, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
b:
	t = 1
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&64 != 0 {
		goto i
	}
	s = 262
j:
	t = s
	goto e
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		goto b
	}
	e = r
	goto c
f:
	i = 1
	m.StepsLeft = b - 1
	Fn660(m, i, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		n = h
		o = g
		p = g
		q = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	s = 6
	goto j
}
func Fn2624(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b - 1
	i = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn4446(m, i, 8466992, 3, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn4451(m, x, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10215564
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	B = Fn4451(m, A, c)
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
	Fn659(m)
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
	Fn2620(m, g)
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
func Fn2645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	j = Fn678(m, c, i)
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
	Fn661(m, k, n, 0, o, l)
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
	Fn774(m, z, p, l2, l3, d)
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
	Fn660(m, h, h)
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
func Fn2678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var h, b, c, d, g, f, i int32
	h = *(*int32)(unsafe.Add(e, uint32(l1)))
	b = h + l0 - 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	if uint32(b) < uint32(l0) {
		goto e
	}
	switch c - 9 {
	case 0:
		goto a
	case 1, 4:
		goto f
	case 2, 3:
		goto g
	default:
	}
	if c == 32 {
		goto a
	}
g:
	f = b + 1
b:
	i = 0
	*(*uint8)(unsafe.Add(e, uint32(f))) = uint8(i)
	*(*int32)(unsafe.Add(e, uint32(l1))) = f - l0
	m.StepsLeft = a
	return base.B2i32(c == 32) | base.B2i32(c == 9)
a:
	d = b - 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l0) {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(d))))
	if base.B2i32(g != 32)&base.B2i32(g != 9) != 0 {
		goto c
	}
	d = d - 1
	goto h
e:
	if base.B2i32(c == 9)|base.B2i32(c == 32) != 0 {
		goto a
	}
	f = b + 1
	goto b
f:
	b = b - 1
	goto d
i:
	f = d + 1
	goto b
c:
	goto i
}
func Fn2734(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, s, j, t, d, u, v, k, l, w, n, o, p, q, x int32
	var e, y, c, f, g, z, A, r int32
	h = 0
	i = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != i {
		goto c
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto d
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn678(m, d, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto b
	}
	n = d
	o = 9
	p = k
	q = 4
e:
	m.StepsLeft = a - 1
	Fn661(m, o, p, 0, q, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	y = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = -1
	f = e + 16
	g = y
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = c ^ -1
	m.StepsLeft = a
	return
c:
	j = 1
	m.StepsLeft = a - 1
	Fn660(m, j, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		n = h
		o = i
		p = h
		q = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	e = v
	goto b
g:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	A = *(*int32)(unsafe.Add(b, uint32((z^c)&255<<2)+uint32(_consts[94])))
	r = 1
	c = A ^ int32(uint32(c)>>8)
	f = f + r
	g = g - r
	goto f
}
func Fn2736(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, O, P, Q, j, R, o, f, u, v, w, x, p, q, y int32
	var z, A, B, S, T, U, V, g, W, k, X, l, Y, n, Z, r int32
	var d, C, D, E, F, s, G, H, I, t, J, K, aa, h, e, i int32
	var ab, L, ac int32
	N = m.G0
	c = N - 272
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != 0 {
		goto f
	}
	Q = m.G0
	j = Q - 400
	m.G0 = j
	m.StepsLeft = b - 1
	R = Fn6272(m, j+10)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		p = -1
		goto c
	}
	o = 65
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f+(j+75)))))
	*(*uint8)(unsafe.Add(a, uint32(c+16+f))) = uint8(u)
	if u == 0 {
		w = f
		goto h
	}
	v = f + 1
	if o != v {
		f = v
		goto g
	}
	w = o
h:
	if w != o {
		p = 0
		goto c
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c+81-1))) = uint8(x)
	p = x
c:
	m.G0 = j + 400
	if p != 0 {
		goto i
	}
	g = c + 16
	if g&3 == 0 {
		d = g
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if W == 0 {
		goto j
	}
	k = c + 17
	if k&3 == 0 {
		d = k
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X == 0 {
		h = k
		goto b
	}
	l = c + 18
	if l&3 == 0 {
		d = l
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Y == 0 {
		h = l
		goto b
	}
	n = c + 19
	if n&3 == 0 {
		d = n
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Z == 0 {
		h = n
		goto b
	}
	r = c + 20
	if r&3 != 0 {
		h = r
		goto b
	}
	d = r
a:
	C = d - 5
	D = d - 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 4
	F = C + E
	s = D + E
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = s
		goto k
	}
	I = F
	t = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	K = I + J
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aa != 0 {
		I = K
		t = t + J
		goto l
	}
	h = K
b:
	e = h - g
m:
	m.StepsLeft = b - 1
	i = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	L = i + 16
	if e != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(e+L))) = uint8(ac)
e:
	m.G0 = c + 272
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto e
	}
d:
	m.StepsLeft = b
	return
i:
	q = *(*int32)(unsafe.Add(a, _consts[95]))
	y = *(*int32)(unsafe.Add(a, _consts[96]))
	if y == 0 {
		goto p
	}
	A = y
q:
	if uint32(q) <= 76 {
		goto r
	}
	B = 0
s:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[97]))))
	T = *(*int32)(unsafe.Add(a, uint32(A)+20))
	m.StepsLeft = b - 1
	U = Fn6301(m, S+10453308, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8431959, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
p:
	z = 28076628
	*(*int32)(unsafe.Add(a, _consts[96])) = z
	A = z
	goto q
r:
	B = q
	goto s
j:
	e = 0
	goto m
n:
	base.MemoryCopy(m, L, g, e)
	goto o
}
func Fn2744(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, n, t, c, u, v, o, p, w, f, g, x, q, h, i int32
	var j, k, y, z, r, l, A, B, s int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == d {
		goto d
	}
	c = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto e
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn678(m, c, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto b
	}
	h = 9
	i = o
	j = c
	k = 4
c:
	m.StepsLeft = a - 1
	Fn661(m, h, i, 0, k, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g != 0 {
		goto g
	}
	r = 0
h:
	m.StepsLeft = a - 1
	l = Fn2745(m, f+16, z, r, g, 1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l != 0 {
		goto i
	}
j:
	m.StepsLeft = a
	return
d:
	n = 1
	m.StepsLeft = a - 1
	Fn660(m, n, -1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = n
		i = d
		j = d
		k = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	g = e - 1
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if x&8 == 0 {
		goto f
	}
	if g != 0 {
		goto k
	}
	q = 1
l:
	h = 10
	i = q
	j = c
	k = 0
	goto c
e:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	f = v
	goto b
k:
	q = e
	goto l
g:
	r = l0 - -64
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	B = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if B&64 != 0 {
		goto m
	}
	s = 262
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = s
	goto j
m:
	s = 6
	goto n
}
func Fn2750(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, s, c, t, l, u, e, v, w, n, o, x, f, p, y, g int32
	var h, i, j, z, A, B, q, C, D, k, E, F, G, r int32
	d = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 2 {
		goto e
	}
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 6 {
		goto f
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn678(m, e, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if o != 0 {
		f = o
		goto b
	}
	g = 4
	h = e
	i = n
	j = 9
c:
	m.StepsLeft = a - 1
	Fn661(m, j, i, 0, g, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	A = *(*int32)(unsafe.Add(b, uint32(f)+12))
	B = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	q = Fn2751(m, B, c+12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn2745(m, f+16, A, q, D, -1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, q)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	G = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if G&64 != 0 {
		goto h
	}
	r = 262
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
	goto d
e:
	l = 2
	m.StepsLeft = a - 1
	Fn660(m, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = d
		h = d
		i = d
		j = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	p = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if y == 7 {
		goto g
	}
	g = 6
	h = p
	i = 2
	j = 9
	goto c
f:
	w = *(*int32)(unsafe.Add(b, uint32(e)))
	f = w
	goto b
h:
	r = 6
	goto i
}
func Fn2752(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn678(m, c, o)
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
	Fn661(m, i, j, 0, l, k)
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
	d = Fn2745(m, g+16, y, r, h, 1)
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
	Fn660(m, n, -1)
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
	B = Fn1284(m, d+16, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, d)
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
func Fn2813(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, t, h, i, j, k, l, n, o, p, u, v, c, q int32
	var r, w, d, x, y, z, s, A int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto d
	}
	if f == 0 {
		c = e
		goto a
	}
	i = l0 + 48
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k == j {
		goto e
	}
	if k == 1 {
		c = e
		goto a
	}
	l = 9
	n = i
	o = j
	p = 1
f:
	m.StepsLeft = b - 1
	Fn661(m, l, p, 0, o, n)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	q = *(*int32)(unsafe.Add(a, _consts[98]))
	if q == 0 {
		goto g
	}
	d = q
h:
	if c != 0 {
		goto i
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
j:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	c = v
	goto a
d:
	g = 1
	m.StepsLeft = b - 1
	Fn660(m, 0, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = 0
		l = g
		n = h
		o = e
		p = h
		goto f
	}
b:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	r = Fn3065(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = r
	d = r
	goto h
i:
	m.StepsLeft = b - 1
	x = Fn2806(m, d, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == -1 {
		goto j
	}
	goto c
	goto c
}
func Fn2828(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, u, N, v, O, f, P, w, x, Q, y, c, z, R, g, S int32
	var h, T, i, U, j, V, l, d, A, B, C, D, n, E, F, G int32
	var o, H, I, W, e, J, p, q, r, s, X, K, Y, t, Z, aa int32
	var L int32
	k = 0
	u = 1
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N != u {
		goto f
	}
	f = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if P != 6 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	if y != 0 {
		c = y
		goto e
	}
	K = 0
h:
	Y = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	t = m.T0[Y].(func(*base.Module, int32) int32)(m, K)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if t != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn661(m, p, r, 0, s, q)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	m.StepsLeft = a
	return
f:
	v = 1
	m.StepsLeft = a - 1
	Fn660(m, v, v)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		p = u
		q = k
		r = k
		s = k
		goto d
	}
c:
	m.StepsLeft = a
	return
e:
	z = 16
	R = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = c + z
	if g&3 == 0 {
		d = g
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if S == 0 {
		goto j
	}
	h = c + 17
	if h&3 == 0 {
		d = h
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if T == 0 {
		e = h
		goto b
	}
	i = c + 18
	if i&3 == 0 {
		d = i
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if U == 0 {
		e = i
		goto b
	}
	j = c + 19
	if j&3 == 0 {
		d = j
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if V == 0 {
		e = j
		goto b
	}
	l = c + 20
	if l&3 != 0 {
		e = l
		goto b
	}
	d = l
a:
	A = d - 5
	B = d - 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 4
	D = A + C
	n = B + C
	E = *(*int32)(unsafe.Add(b, uint32(n)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = n
		goto k
	}
	G = D
	o = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	W = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if W != 0 {
		G = I
		o = o + H
		goto l
	}
	e = I
b:
	J = e - g
m:
	if R == J {
		K = c
		goto h
	}
	p = 9
	q = f
	r = 1
	s = z
	goto d
g:
	w = 1
	m.StepsLeft = a - 1
	x = Fn678(m, f, w)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if x != 0 {
		c = x
		goto e
	}
	p = 9
	q = f
	r = w
	s = 16
	goto d
j:
	J = 0
	goto m
i:
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	aa = *(*int32)(unsafe.Add(b, uint32(t)+4))
	if aa&64 != 0 {
		goto n
	}
	L = 262
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = L
	m.StepsLeft = a
	return
n:
	L = 6
	goto o
}
func Fn2837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, B, C, o, D, E, F, G, H, I, J, K, p, L, f, N int32
	var c, O, g, P, h, Q, q, i, R, j, d, r, s, t, u, k int32
	var v, w, x, l, y, z, S, e, A, T, U, V int32
	n = *(*int32)(unsafe.Add(b, _consts[100]))
	if n != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(b, _consts[101]))
	if o != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn4463(m, 11291508)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4463(m, 11291644)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3054(m, 8445475)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3054(m, 8444833)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3054(m, 8444838)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1885(m, 11215324, 1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[102]))
	if p != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn314(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = -48
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4463(m, 11289756)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4463(m, 11289800)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn4463(m, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(b, _consts[100]))
		m.StepsLeft = a - 1
		Fn6405(m, C)
		b = m.M
		a = m.StepsLeft
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn4463(m, o)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	Fn6405(m, E)
	b = m.M
	a = m.StepsLeft
	goto g
h:
	m.StepsLeft = a - 1
	Fn6405(m, p)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[102])) = 0
	goto i
k:
	N = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[103])))
	c = *(*int32)(unsafe.Add(b, uint32(N)+12))
	if c&3 == 0 {
		d = c
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if O == 0 {
		goto l
	}
	g = c + 1
	if g&3 == 0 {
		d = g
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if P == 0 {
		e = g
		goto c
	}
	h = c + 2
	if h&3 == 0 {
		d = h
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if Q == 0 {
		e = h
		goto c
	}
	q = 3
	i = c + q
	if i&q == 0 {
		d = i
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if R == 0 {
		e = i
		goto c
	}
	j = c + 4
	if j&3 != 0 {
		e = j
		goto c
	}
	d = j
b:
	r = d - 5
	s = d - 4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 4
	u = r + t
	k = s + t
	v = *(*int32)(unsafe.Add(b, uint32(k)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = k
		goto m
	}
	x = u
	l = k
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	z = x + y
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if S != 0 {
		x = z
		l = l + y
		goto n
	}
	e = z
c:
	A = e - c
o:
	m.StepsLeft = a - 1
	Fn4461(m, 11203712, c, A)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = f + 8
	goto j
l:
	A = 0
	goto o
}
func Fn2851(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, e, l, J, n, K, h, L, o, p, N, O, q, r, s, t int32
	var P, Q, g, R, S, f, T, U, b, V, u, W, X, Y, v, w int32
	var x int32
	var d, y, i, z, j, A, B, C, D, E, F, G, H, k int64
	I = m.G0
	e = I - 16
	m.G0 = e
	l = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != l {
		goto e
	}
	h = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 4 {
		goto f
	}
	p = 1
	m.StepsLeft = c - 1
	N = Fn685(m, h, e+12, p)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto g
	}
	q = p
	r = h
	s = 9
h:
	t = 0
	m.StepsLeft = c - 1
	Fn661(m, s, q, t, t, r)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = c
	return
c:
	if g < 0 {
		goto i
	}
	S = m.G0
	f = S - 16
	m.G0 = f
	d = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(g)
	T = 0
	U = m.G0
	b = U - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(T)
	V = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 999999999 < uint32(u) {
		w = 28
		goto j
	}
	y = *(*int64)(unsafe.Add(a, uint32(f)))
	if y < 0 {
		k = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c - 1
	Fn6222(m, b, y, b+20)
	a = m.M
	c = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = 0
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = i - z&1
	if W|base.B2i32(j^z != i)|base.B2i32(j < i) != 0 {
		k = -1
		goto d
	}
	A = -1
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	C = B + base.I64_extend_i32_u(u)
	D = 0
	E = base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(B))) + j
	F = D - E&1
	if F < D {
		goto k
	}
	G = C
l:
	if F^E != 0 {
		goto m
	}
	H = G
n:
	k = H
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	m.StepsLeft = c - 1
	X = Fn6240(m, b - -64, b+24, 1, b+60)
	a = m.M
	c = m.StepsLeft
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (X|Y)&65535 != 0 {
		goto o
	}
	v = 0
p:
	w = v
j:
	m.G0 = b + 112
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if w != 0 {
		goto q
	}
	x = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto b
g:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = Q
	goto c
e:
	n = 1
	m.StepsLeft = c - 1
	Fn660(m, n, n)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		q = 0
		r = 0
		s = l
		goto h
	}
a:
	m.StepsLeft = c
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	g = o
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	m.StepsLeft = c - 1
	Fn668(m, 1, 8397968, e)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	G = A
	goto l
m:
	H = A
	goto n
o:
	v = 58
	goto p
q:
	x = g
	goto r
}
func Fn2860(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[105]))
	if c == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[106])) = 0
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
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = g
	d = *(*int32)(unsafe.Add(a, _consts[107]))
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
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[107])) = 0
d:
	m.StepsLeft = b - 1
	Fn4547(m, 11295600)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn659(m)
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
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn2867(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, f, g, i, n, o, d, p, j, q, r, s, t, e, u int32
	var k, v, w, x, y, z int32
	var l int64
	h = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = h
	g = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	n = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if uint32(n) <= uint32(f) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4547(m, i+g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = f + 1
	g = g + 16
	goto d
e:
	m.StepsLeft = a - 1
	Fn4827(m, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	j = p - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if r&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4530(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn697(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	k = u - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = k
	if k == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if w&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4530(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn4270(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = a - 1
	Fn4270(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2884(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, f, h, l, n, c, o, i, p, q, r, s, d, t, j int32
	var u, v, w, x int32
	var k int64
	g = 0
	e = g
	f = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if uint32(l) <= uint32(e) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4547(m, h+f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = e + 1
	f = f + 16
	goto d
e:
	m.StepsLeft = a - 1
	Fn4827(m, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	i = o - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4530(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn697(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	j = t - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if v&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4530(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn4270(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = a - 1
	Fn4270(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2887(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn696(m, j, b+16, b - -64, b+12)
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
	Fn661(m, o, q, p, r, n)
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
	s = *(*int32)(unsafe.Add(c, _consts[109]))
	if s != 0 {
		goto k
	}
b:
	m.StepsLeft = a - 1
	Fn697(m, b - -64)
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
	Fn660(m, h, h)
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
	Fn71(m, s, b - -64, 1146)
	c = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	G = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if G != 0 {
		goto f
	}
	t = l4
g:
	m.StepsLeft = b - 1
	Fn2893(m, l0, l1, l2, l3, t)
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
	v = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = 775
	*(*int32)(unsafe.Add(a, _consts[111])) = v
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
	E = Fn4437(m, o, e, 11291040)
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
	C = Fn4453(m, o, B, 11291040)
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
	t = 11291040
	goto g
}
func Fn2930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, k, l, r, d, h, n, s, e, g, t, u, v, o, w int32
	var x, y, z, f, A, i, B, j, p int32
	q = m.G0
	c = q - 272
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 0 <= l {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	y = Fn6359(m, l1, 1, l2, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
b:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if A != 1 {
		j = f
		goto c
	}
	i = 0
	m.StepsLeft = b - 1
	Fn2898(m, i, i, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = f
c:
	p = j
e:
	m.G0 = c + 272
	m.StepsLeft = b
	return p
d:
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	m.StepsLeft = b - 1
	h = Fn6238(m, l, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = s
g:
	m.G0 = d + 16
	if 0 <= e {
		f = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[95]))
	if g == 6 {
		p = 0
		goto e
	}
	if g == 27 {
		j = e
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if t&1 != 0 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn808(m, g, c+16, 256)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	o = 0
	m.StepsLeft = b - 1
	Fn2961(m, l0, o, 8, o, 4, 8431239, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = e
	goto b
f:
	if h == 76 {
		goto h
	}
	n = h
i:
	*(*int32)(unsafe.Add(a, _consts[95])) = n
	e = -1
	goto g
h:
	n = 8
	goto i
a:
	m.StepsLeft = b
	return 0
}
func Fn2959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, k, f, l, c, n, o, p, g, q, r, h, i, s int32
	j = l5
	d = *(*int32)(unsafe.Add(a, _consts[113]))
	if d == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn4851(m)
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
	Fn4827(m, l2)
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
	Fn6405(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	o = Fn4881(m, l1)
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
	q = Fn4881(m, l3)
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
func Fn2969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, j, k, l, n, d, o, p, q int32
	e = l1 & 3
	if e == 0 {
		goto d
	}
	if l3 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l3)))
	g = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if g != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4548(m, c+8)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
c:
	j = *(*int32)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[114])))
	m.StepsLeft = a - 1
	k = Fn3032(m, l0, 6, j|l1&4, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l4)+8)) = 3
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn668(m, l2, 8535752, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn758(m, c, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto c
f:
	if l3 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[95]))
	if n != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l3)))
	o = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if o != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4548(m, d+8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 4
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 1
b:
	*(*int32)(unsafe.Add(b, uint32(l4)+8)) = 2
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn758(m, d, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2983(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, e, s, f, g, t, u, c, v, w, x, y, h, i, j int32
	var k, l, n, o, z, p, A, q, B, C, D int32
	d = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != d {
		goto c
	}
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[4]))
	if h != 0 {
		goto f
	}
	i = 14
g:
	if h != 0 {
		goto h
	}
	j = 9
i:
	k = i
	l = j
	n = g
	o = 1
j:
	m.StepsLeft = a - 1
	Fn661(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn2953(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn3035(m, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2956(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q == -1 {
		goto k
	}
	D = *(*int32)(unsafe.Add(b, uint32(q&255<<2)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn660(m, e, e)
	b = m.M
	a = m.StepsLeft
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
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, _consts[78]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[79]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn667(m, 1, 8493847, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	i = 0
	goto g
h:
	j = 1
	goto i
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn2987(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, s, e, t, f, g, u, v, c, w, x, y, z, h, i, j int32
	var k, l, n, o, A, p, B, q, C, D, E, r int32
	d = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != d {
		goto c
	}
	g = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[4]))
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
	m.StepsLeft = a - 1
	Fn661(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn2953(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	C = Fn3042(m, p, q, q)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2956(m, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if C == -1 {
		goto k
	}
	r = 3
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn660(m, e, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	v = *(*int32)(unsafe.Add(b, _consts[78]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v == w {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, _consts[79]))
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if x == y {
		goto b
	}
	m.StepsLeft = a - 1
	Fn667(m, 1, 8493847, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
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
	r = 2
	goto l
}
func Fn2988(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn661(m, l, o, 0, k, n)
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
	Fn2953(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+104))
	m.StepsLeft = b - 1
	Fn2956(m, p)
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
	Fn660(m, e, e)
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
	u = *(*int32)(unsafe.Add(a, _consts[78]))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[79]))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = b - 1
	Fn667(m, 1, 8493847, 0)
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
func Fn2993(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn685(m, e, c+12, j)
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
	t = *(*int32)(unsafe.Add(a, _consts[115]))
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
	Fn661(m, k, f, 0, f, l)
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
	Fn660(m, 0, h)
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
	*(*int32)(unsafe.Add(a, _consts[115])) = 63
	goto h
}
func Fn3019(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, j, ai, k, aj, F, l, ak, s, f, G, H, I, J, t int32
	var K, L, N, u, O, P, al, h, n, Q, c, v, i, d, R, am int32
	var an, ao, ap, aq, ar, as, at, e, S, g, au, T, w, av, U, x int32
	var aw, V, y, ax, W, z, ay, X, A, az, Y, Z, aA, B, aa, aB int32
	var ab, ac, o, aC, C, aD, aE, D, p, ad, aF, ae, aG, aH, aI, q int32
	var E, aJ, r, aK, aL, aM, aN, aO, aP, af, aQ int32
	_ = ag
	ag = 11295788
	if l0&3 == 0 {
		f = l0
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ah == 0 {
		goto k
	}
	j = l0 + 1
	if j&3 == 0 {
		f = j
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ai == 0 {
		h = j
		goto b
	}
	k = l0 + 2
	if k&3 == 0 {
		f = k
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aj == 0 {
		h = k
		goto b
	}
	F = 3
	l = l0 + F
	if l&F == 0 {
		f = l
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ak == 0 {
		h = l
		goto b
	}
	s = l0 + 4
	if s&3 != 0 {
		h = s
		goto b
	}
	f = s
a:
	G = f - 5
	H = f - 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 4
	J = G + I
	t = H + I
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = t
		goto l
	}
	N = J
	u = t
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = N + O
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if al != 0 {
		N = P
		u = u + O
		goto m
	}
	h = P
b:
	n = h - l0
n:
	Q = 0
	c = 5381
	v = Q
	i = Q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + v
	R = n + i
	if 8 <= uint32(R) {
		goto p
	}
	g = l0 - i
	switch R - 1 {
	case 0:
		goto q
	case 1:
		X = c
		A = g
		goto d
	case 2:
		goto r
	case 3:
		V = c
		y = g
		goto e
	case 4:
		goto s
	case 5:
		T = c
		w = g
		goto f
	case 6:
		goto t
	default:
		B = c
	}
u:
	aa = *(*int32)(unsafe.Add(a, _consts[116]))
	aB = *(*int32)(unsafe.Add(a, _consts[117]))
	ab = aa + (aB|B)<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == -1 {
		goto w
	}
	o = ac + aa
	aC = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aC != B|-2147483648 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if C == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aD != n {
		goto c
	}
	m.StepsLeft = b - 1
	aE = Fn6380(m, C+16, l0, n)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		D = o
		goto g
	}
c:
	ab = o + 12
	goto v
k:
	n = 0
	goto n
x:
	if D == 0 {
		goto y
	}
	p = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aF = *(*int32)(unsafe.Add(a, _consts[79]))
	if ad != aF {
		goto z
	}
	if l1 != 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return 0
p:
	am = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	at = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	S = 8
	c = am + (an+(ao+(ap+(aq+(ar+(as+(at+c*e)*e)*e)*e)*e)*e)*e)*e
	v = v + S
	i = i - S
	goto o
h:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	B = aA + Y*33
	goto u
d:
	az = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	Y = az + X*33
	Z = A + 1
	goto h
i:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	X = ay + W*33
	A = z + 1
	goto d
e:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	W = ax + V*33
	z = y + 1
	goto i
j:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	V = aw + U*33
	y = x + 1
	goto e
f:
	av = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	U = av + T*33
	x = w + 1
	goto j
t:
	au = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	T = au + c*33
	w = l0 - i + 1
	goto f
q:
	Y = c
	Z = g
	goto h
r:
	W = c
	z = g
	goto i
s:
	U = c
	x = g
	goto j
g:
	goto x
w:
	D = 0
	goto g
y:
	m.StepsLeft = b
	return 2
z:
	m.StepsLeft = b
	return 1
A:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	aG = *(*int32)(unsafe.Add(a, _consts[118]))
	aH = *(*int32)(unsafe.Add(a, _consts[119]))
	aI = *(*int32)(unsafe.Add(a, _consts[120]))
	q = aH
	E = aI
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 0 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aM + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aO = Fn81(m, aN, ad)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto E
	}
	af = aO
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aQ)+88)) = af
	goto B
D:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if aJ == 0 {
		goto G
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aK == ae {
		aL = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = aL + 1
		af = r
		goto F
	}
G:
	q = q + (aG<<1&8 ^ 24)
	E = E - 1
	goto C
E:
	m.StepsLeft = b
	return 0
}
func Fn3060(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, d, l, c, n, o, p, h, i, q, r, j, e, s, t int32
	var u, v, w, x, y, z, f int32
	g = 0
	k = m.G0
	d = k - 16
	m.G0 = d
	if l0 == g {
		f = g
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	m.StepsLeft = b - 1
	c = Fn3058(m, l0, d+12, 8)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if h == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = 0
	m.StepsLeft = b - 1
	e = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, c, r, 8444133, j, j, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
	if c != 0 {
		goto h
	}
c:
	if c != 0 {
		goto i
	}
d:
	f = e
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn2957(m, 8520934, l1, 8, 21, 8390934, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = g
	goto b
f:
	i = 0
	m.StepsLeft = b - 1
	Fn2960(m, c, l1, 8, 2, 1, 40, 8503027, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = i
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	t = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = t | 66
	goto c
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	m.StepsLeft = b - 1
	Fn2965(m, v, l1, 8390934)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	m.StepsLeft = b - 1
	Fn2966(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3068(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, k, ak, al, am, B, C, D, E, o, F, G, H, p, I, J int32
	var an, K, l, L, d, c, i, N, ao, ap, aq, ar, as, at, au, av int32
	var e, O, f, aw, P, q, ax, Q, r, ay, R, s, az, S, t, aA int32
	var T, u, aB, U, V, aC, v, W, aD, X, Y, n, aE, w, aF, aG int32
	var g, j, aH, aI, aJ, aK, aL, h, aM, Z, aN, aO, aP, aQ, x, aa int32
	var ab, ac, ad, ae, y, af, ag, ah, z, ai, aj, aR, aS int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = 8462094
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if ak == 0 {
		goto l
	}
	al = 8462095
	am = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if am == 0 {
		K = al
		goto m
	}
	B = 8462091
	C = 8462092
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 4
	E = B + D
	o = C + D
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = o
		goto n
	}
	H = E
	p = o
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if an != 0 {
		H = J
		p = p + I
		goto o
	}
	K = J
m:
	l = K - k
p:
	L = 0
	d = 5381
	c = L
	i = L
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = l + i
	if 8 <= uint32(N) {
		goto r
	}
	f = k - i
	switch N - 1 {
	case 0:
		goto s
	case 1:
		T = d
		u = f
		goto b
	case 2:
		goto t
	case 3:
		R = d
		s = f
		goto c
	case 4:
		goto u
	case 5:
		P = d
		q = f
		goto d
	case 6:
		goto v
	default:
		v = d
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	X = W + (aD|v)<<2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == -1 {
		goto y
	}
	n = Y + W
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aE != v|-2147483648 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if w == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aF != l {
		goto a
	}
	m.StepsLeft = b - 1
	aG = Fn6380(m, w+16, k, l)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		g = n
		goto e
	}
a:
	X = n + 12
	goto x
l:
	l = 0
	goto p
z:
	if g != 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
r:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))))
	at = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))))
	au = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))))
	av = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))))
	e = 33
	O = 8
	d = ao + (ap+(aq+(ar+(as+(at+(au+(av+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + O
	i = i - O
	goto q
f:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	v = aC + U*33
	goto w
b:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	U = aB + T*33
	V = u + 1
	goto f
g:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	T = aA + S*33
	u = t + 1
	goto b
c:
	az = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	S = az + R*33
	t = s + 1
	goto g
h:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	R = ay + Q*33
	s = r + 1
	goto c
d:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	Q = ax + P*33
	r = q + 1
	goto h
v:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))))
	P = aw + d*33
	q = k - i + 1
	goto d
s:
	U = d
	V = f
	goto f
t:
	S = d
	t = f
	goto g
u:
	Q = d
	r = f
	goto h
e:
	goto z
y:
	g = 0
	goto e
A:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aH) < 2 {
		goto i
	}
	m.StepsLeft = b - 1
	aI = Fn4433(m, j)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aK&64 != 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aL - 1
i:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aM) < 2 {
		goto C
	}
	m.StepsLeft = b - 1
	Z = Fn4433(m, h)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aO&64 != 0 {
		x = Z
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aP - 1
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	x = aQ
k:
	aa = 8486760
	ab = 8486755
	ac = 8486756
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 4
	ae = ab + ad
	y = ac + ad
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	ag = -2139062144
	if (16843008-af|af)&ag == ag {
		ab = ae
		ac = y
		goto D
	}
	ah = ae
	z = y
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = ah + ai
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aR != 0 {
		ah = aj
		z = z + ai
		goto E
	}
	m.StepsLeft = b - 1
	Fn4461(m, x, aa, aj-aa)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS == 0 {
		goto B
	}
j:
	m.StepsLeft = b
	return
C:
	x = h
	goto k
}
func Fn3074(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn3109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, h, i, o, p, j, q, d, r, s, e, t, u, f int32
	var g, v, w, x, y, k int32
	l = m.G0
	c = l - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n&64 != 0 {
		goto c
	}
	h = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	i = 0
	m.StepsLeft = b - 1
	o = Fn753(m, c+32, l0, 2, i, c+12, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if q&4 == 0 {
		f = j
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, d, s, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if t&64 != 0 {
		f = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	f = d
b:
	g = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn3107(m, f, v, w, l2, l3, l4, g, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn697(m, c+12)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = g
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return k
c:
	h = 6
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	k = -1
	goto f
}
func Fn3123(m *base.Module, l0 int32) {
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
	F = Fn6380(m, h+16, e+16, w)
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
	J = Fn4439(m, j, I, c)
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
func Fn3137(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, i, r, d, f, s, t, g, u, v, w, h, j, e, k int32
	var l, n, x, y, z, o, A, p, B int32
	q = m.G0
	c = q - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[129]))
	if i == 0 {
		goto d
	}
	e = i
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&4096 == 0 {
		goto f
	}
	n = 8567953
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto h
	}
	o = 11293488
i:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = A
	if e != 0 {
		goto j
	}
	p = 8484651
k:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8525560, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto l
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	d = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if s == 8 {
		goto n
	}
	if f != 0 {
		h = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d = w
	goto m
c:
	e = j
	goto e
b:
	j = 0
	goto c
q:
	j = h
	goto c
a:
	goto q
n:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = t
	goto a
o:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u != 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if v != 0 {
		h = 0
		goto a
	}
	goto p
f:
	if k&128 != 0 {
		goto r
	}
	l = 8567966
s:
	n = l
	goto g
r:
	l = 8391997
	goto s
h:
	o = e + 4
	goto i
j:
	p = 8579441
	goto k
l:
	m.StepsLeft = b
	return
}
func Fn3143(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn3095(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3129(m, l0, k-20, l1, c+28, c+24)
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
	Fn4373(m, 8508505, c)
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
	Fn4827(m, e)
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
	Fn4827(m, d)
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
	Fn6405(m, e)
	b = m.M
	a = m.StepsLeft
	goto b
e:
	m.StepsLeft = a - 1
	Fn6405(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn3148(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, f, r, s, g, t, u, h, v int32
	var d, i, w, j, x int32
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	o = Fn3149(m, l, n, c+28)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if q == 1 {
		goto c
	}
	e = 16384
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	m.StepsLeft = b - 1
	Fn4365(m, e, 8525816, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = h
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	e = 8192
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	m.StepsLeft = b - 1
	Fn4365(m, e, 8525781, c+16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = g
	goto f
g:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3151(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, e, p, q, r, d, f, g, s, h, t int32
	var i, u int32
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	n = Fn3149(m, k, l, c+28)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if q&64 != 0 {
		goto c
	}
	f = 8406353
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if p == 1 {
		goto e
	}
	g = 16384
f:
	m.StepsLeft = b - 1
	Fn4365(m, g, 8525683, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	i = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	if h&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	f = 8481565
	goto d
e:
	g = 8192
	goto f
g:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn3156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, j, k, l, n, o, e, p, q, r, s, c, f, t int32
	var g, u int32
	d = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if h&64 == d {
		goto e
	}
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if j&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn3157(m, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = o - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	switch e {
	case 0:
		goto i
	case 1:
		goto c
	default:
		c = d
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f&64 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = t - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if g != 0 {
		goto d
	}
	if f&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return c
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	goto h
a:
	m.StepsLeft = b
	return 0
c:
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if q != 0 {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn4439(m, l0, l1, 11295328)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
	goto b
i:
	m.StepsLeft = b - 1
	Fn4465(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = d
	goto b
j:
	m.StepsLeft = b - 1
	Fn6405(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return c
}
func Fn3178(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn4874(m, c, e<<3+8)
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
	Fn4827(m, c)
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
func Fn3185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, g, h, d, e, i, q, j, k, r, s, t, l int32
	var f, u, v, w int32
	var x int64
	_ = r
	n = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	c = Fn3126(m, (n+(l2<<4-l0))&-16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.MemoryCopy(m, c, l0, int32(48))
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p | 262144
	if l1 != 0 {
		goto c
	}
d:
	r = 11295640
	s = *(*int32)(unsafe.Add(a, _consts[131]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = l0
	l = *(*int32)(unsafe.Add(a, _consts[131]))
	f = *(*int32)(unsafe.Add(a, uint32(l)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == f+16 {
		goto e
	}
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	g = 48
	h = l1
	d = c + g
	e = l0 + g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	i = 8
	q = *(*int32)(unsafe.Add(a, uint32(e+i)))
	*(*int32)(unsafe.Add(a, uint32(d+i))) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	j = 16
	k = h - 1
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto f
	}
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3194(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, d, n, o, c, p, e, f, q, r, s, t int32
	var u, g int32
	h = 0
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if i != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3106(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return g
a:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	g = u | 1
	goto c
d:
	if e == 147 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(r+s)+8)) = 0
	goto a
f:
	if int32(1)<<(uint(f)%32)&262147 != 0 {
		goto a
	}
	goto d
e:
	j = *(*int32)(unsafe.Add(a, _consts[92]))
	if j != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, _consts[135]))
	if d == 0 {
		g = l1
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[d].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	if o == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[134]))
	if c == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if p&6 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	f = e - 54
	if uint32(f) <= 18 {
		goto f
	}
	goto d
g:
	m.StepsLeft = b - 1
	Fn4901(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, _consts[134])) = 0
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b
		return l
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3278(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4607(m, d, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = o
a:
	q = *(*int32)(unsafe.Add(a, _consts[4]))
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	v = Fn3194(m, l0, l)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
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
func Fn3284(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4607(m, d, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = o ^ 1
a:
	q = *(*int32)(unsafe.Add(a, _consts[4]))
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	v = Fn3194(m, l0, l)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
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
func Fn3326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3325(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_gt(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3327(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3325(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3194(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3328(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3325(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3194(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3325(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_gt(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3330(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3325(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3194(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3331(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3325(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3194(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3332(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch i - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	q = Fn3325(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	m.StepsLeft = b
	return q
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_gt(e, f) != 0 {
		goto c
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch o - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch j - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = u
	f = base.F64_convert_i32_s(n)
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l <= k {
		goto d
	}
	goto c
h:
	x = *(*float64)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(p)
	f = x
	goto a
i:
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	e = v
	f = w
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3333(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3325(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3194(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o <= n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3325(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3194(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o <= n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3337(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3336(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_ge(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3338(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3336(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3194(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3339(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3336(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3194(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3340(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3336(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_ge(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3341(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3336(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3194(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3342(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3336(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3194(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3343(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch i - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	q = Fn3336(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	m.StepsLeft = b
	return q
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_ge(e, f) != 0 {
		goto c
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch o - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch j - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = u
	f = base.F64_convert_i32_s(n)
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l < k {
		goto d
	}
	goto c
h:
	x = *(*float64)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(p)
	f = x
	goto a
i:
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	e = v
	f = w
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3344(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3336(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3194(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o < n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3345(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3336(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3194(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o < n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, c, n, o, g, p, q, r, s, i, t, f, u, e int32
	var v, j, w, x, y, h, z, A int32
	var B, C int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n == 0 {
		h = c
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 10 {
		goto d
	}
	f = c
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = B
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4530(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
b:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(h))) = C
	goto a
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if p != 0 {
		goto g
	}
	i = g + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if t == 0 {
		h = i
		goto b
	}
	f = i
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	Fn3175(m, c, d, 2, int32(uint32(r)>>31))
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn4546(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, c, j, k, l, n, o, p, q, r, g, s, t, e, u int32
	var v, w, h, x, y, z, f int32
	i = m.G0
	d = i - 16
	m.G0 = d
	c = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch j - 4 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 6:
		goto i
	}
	m.StepsLeft = a - 1
	o = Fn3167(m, l0, c, d+8, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	switch o - 4 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	f = 0
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return f
c:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if u&4 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(v) <= uint32(e) {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = w + e<<4
	x = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if x != 0 {
		f = h
		goto b
	}
d:
	m.StepsLeft = a - 1
	y = Fn4455(m, l0, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
	goto b
e:
	m.StepsLeft = a - 1
	s = Fn4442(m, l0, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
	goto b
i:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	c = n + 8
	goto f
h:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	g = l
	goto e
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	e = k
	goto c
j:
	r = *(*int32)(unsafe.Add(b, uint32(d)+8))
	e = r
	goto c
k:
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	g = q
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn3424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, o, f, l, p, q, d, r, s, t, u, e, v int32
	var g, w, x, h, n, y, z int32
	_ = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	l = f + 8
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if p == 0 {
		d = l
		goto a
	}
	m.StepsLeft = b - 1
	Fn3421(m, f, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = l
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + x
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if n&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
a:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[136])))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, d, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = d
	goto e
d:
	if k != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3171(m, j, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3466(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, g, p, q, d, r, s, t, e, u, h, v, i int32
	var w, x, y, f, z, j, A, k, B, C, D int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n == 12 {
		goto d
	}
	g = c
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn3465(m, g, l0+p, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if u == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4546(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if z == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4546(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 56
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = o
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3467(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, g, h, i, t, u, j, v, d, w, x, k, y int32
	var z, e, A, l, B, n, C, D, E, f, F, o, G, p, H, I int32
	var J int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 12 {
		goto d
	}
	g = c
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + h
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if t != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3171(m, h, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 11295328
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w == 12 {
		goto h
	}
	k = d
i:
	m.StepsLeft = b - 1
	Fn3465(m, g, j, k, l1, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if A == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4546(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if F == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4546(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J + 56
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s
	goto e
f:
	j = i
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	k = x
	goto i
}
func Fn3490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, i, n, f, j, o, p, d, q, e, r, g, s, t, h int32
	var k, u, v int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + l
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	j = f + 8
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o == 0 {
		d = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn4253(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = j
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + t
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if k&65280 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v + 28
a:
	m.StepsLeft = b - 1
	Fn4618(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = d
	goto e
d:
	if i != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, i, n, f, j, o, p, d, q, e, r, g, s, t, h int32
	var k, u, v int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + l
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	j = f + 8
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o == 0 {
		d = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn4253(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = j
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + t
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if k&65280 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v + 28
a:
	m.StepsLeft = b - 1
	Fn4620(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = d
	goto e
d:
	if i != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3628(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4460(m, k, j)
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
	Fn4827(m, c)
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
	g = Fn4567(m, f)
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
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
		f = 11295328
		h = p
		goto l
	}
a:
	m.StepsLeft = b
	return 0
g:
	k = 11295496
	goto i
h:
	m.StepsLeft = b - 1
	v = Fn3122(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3636(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, h, i, r, e, j, k, s, l, n, t, u, v, w int32
	var x, y, z, f, g, A, o, B, p, C, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 12 {
		goto e
	}
	e = d
	j = h
f:
	switch j - 8 {
	case 0:
		l = e
		goto a
	default:
		f = c
	case 2:
		goto g
	}
b:
	g = l0 + f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if A == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4546(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto d
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return E + 28
a:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+44))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32, int32, int32))(m, n, t, u+v)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = z
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if s != 8 {
		f = c
		goto b
	}
	l = k + 8
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	e = i
	j = r
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3645(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, c, r, s, g, i, j, t, k, l, u, n, h, v, w int32
	var x, y, o, e, z, A, B, C, D, p, E, F, G, f int32
	var H int64
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 7 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 10 {
		goto f
	}
	n = c
	h = k
g:
	switch h {
	case 0:
		o = 8463158
		goto c
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 8:
		goto j
	}
	m.StepsLeft = b - 1
	y = Fn656(m, h)
	a = m.M
	b = m.StepsLeft
	e = y
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8456218, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+12)) = -1
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	if C != 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if E != 1 {
		f = p
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn3194(m, l0, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	f = F
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
e:
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + s
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	if i&65280 != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	f = l1 + 28
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	goto m
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	h = u
	goto g
c:
	e = o
	goto a
i:
	o = 8477279
	goto c
h:
	e = 8481381
	goto a
j:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = x + 16
	goto a
d:
	m.StepsLeft = b
	return 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = D
	goto b
}
func Fn3682(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3683(m, h, p, 1, l1, l0)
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
	Fn4546(m, e)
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
func Fn3685(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, p, h, i, q, r, j, s, e, t, k, u, c, v int32
	var f, g, w, l, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o == 12 {
		goto d
	}
	h = d
e:
	i = 0
	m.StepsLeft = b - 1
	Fn3683(m, h, i, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	k = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if l&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4546(m, e)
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
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	h = p
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3686(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3683(m, h, l0+p, 8, l1, l0)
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
	Fn4546(m, e)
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
func Fn3703(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3704(m, h, p, 1, l1, l0)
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
	Fn4546(m, e)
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
func Fn3706(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, p, h, i, q, r, j, s, e, t, k, u, c, v int32
	var f, g, w, l, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o == 12 {
		goto d
	}
	h = d
e:
	i = 0
	m.StepsLeft = b - 1
	Fn3704(m, h, i, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	k = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if l&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4546(m, e)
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
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	h = p
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3707(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3704(m, h, l0+p, 8, l1, l0)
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
	Fn4546(m, e)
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
func Fn3784(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3785(m, h, p, 1, l1, l0)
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
	Fn4546(m, e)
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
func Fn3787(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3785(m, h, l0+p, 8, l1, l0)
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
	Fn4546(m, e)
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
func Fn3833(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, g, n, h, o, i, c, j, p, q, e, f, r, k, s int32
	var t int64
	if l1 == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n == 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+27)))
	if o != 2 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if base.B2i32(3 <= uint32(i-129))&base.B2i32(i != 60) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j - 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if k&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b
	return
b:
	t = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b - 1
	Fn4869(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
}
func Fn3837(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, g, j, k, d, l, n, h, o, p, q int32
	var r int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	if e == 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	d = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = h
b:
	m.StepsLeft = b - 1
	Fn3833(m, l0, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn3560(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return p
c:
	if e == 0 {
		goto b
	}
	if f != 10 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	h = k
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3887(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, o, p, q, r, c, s, t, u, d, g, v, w, j, k int32
	var x, h, l, y, e, z, i int32
	var A int64
	n = m.G0
	f = n - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3190(m, l0+4, p, f+12, q+r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + u
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == 0 {
		goto e
	}
	if g&65280 == 0 {
		e = d
		goto b
	}
	if g&255 == 10 {
		goto f
	}
	h = d
g:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
	e = h
b:
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	i = l1 + 28
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = t
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = w + 28
	goto c
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = j + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if x == 0 {
		e = k
		goto b
	}
	h = k
	goto g
}
func Fn3900(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, h, q, r, s, i, t, u, j, c, e, k, v, l int32
	var w, n, x, o, p, y, z int32
	d = 1
	f = 2
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if int32(uint32(g)>>(uint(q)%32))&d == 0 {
		c = d
		e = f
		goto a
	}
	if g == 512 {
		goto c
	}
d:
	c = 0
	e = 3
a:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if k != 18 {
		goto e
	}
	if c == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if w != 1 {
		o = l
		goto b
	}
	p = l
g:
	m.StepsLeft = b - 1
	y = Fn3194(m, l0, p)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	m.StepsLeft = b
	return y
c:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	i = Fn4475(m, 11199636, s)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	j = u
j:
	if j == 0 {
		c = d
		e = f
		goto a
	}
	goto d
i:
	j = 0
	goto j
b:
	m.StepsLeft = b
	return o
k:
	if c != 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if x == 1 {
		p = n
		goto g
	}
	o = n
	goto b
e:
	if k == 34 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = e
	m.StepsLeft = b
	return l1 + 28
f:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
h:
	m.StepsLeft = b
	return 0
}
func Fn3923(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, F, n, e, G, i, h, f, H, I, o, J, K, p, j int32
	var q, L, r, g, s, t, u, v, w, x, y, z, A, N, O, B int32
	var k, C, D, l, P, Q, E, R int32
	var S int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(G) < uint32(e) {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if O&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + e*28
a:
	B = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(e) < uint32(B) {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l&1 != 0 {
		goto f
	}
	E = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c
	return R | 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if H&1 == 0 {
		goto h
	}
i:
	o = i << 4
	J = *(*int32)(unsafe.Add(a, uint32(h)+44))
	K = *(*int32)(unsafe.Add(a, uint32(h)+60))
	p = J + K
	if f == p {
		goto j
	}
	g = b + o
	s = 0
	t = f - i
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = g + (p-f)<<4
	v = 40
	w = g + v
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(u+v))) = x
	y = 32
	S = *(*int64)(unsafe.Add(a, uint32(g+y)))
	*(*int64)(unsafe.Add(a, uint32(u+y))) = S
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	z = s | x
	A = t + 1
	if A != 0 {
		g = g - 16
		s = z
		t = A
		goto k
	}
	if z&65280 == 0 {
		goto b
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N | 524288
b:
	goto a
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I + f*28
	goto i
j:
	j = b + o + 41
	q = f - i
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L != 0 {
		goto l
	}
	r = q + 1
	if r != 0 {
		j = j - 16
		q = r
		goto m
	}
	goto b
d:
	k = e<<4 + b + 56
	C = e - B
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	D = C + 1
	if D != 0 {
		k = k + 16
		C = D
		goto n
	}
	goto e
f:
	P = *(*int32)(unsafe.Add(a, _consts[138]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+l)))
	E = Q
	goto g
}
func Fn3950(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, f, g, o, p, q, c, r, h, s, t, u, v, w int32
	var i, x, y, e, z, j, A, k, B, C, D int32
	_, _ = p, t
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 6 {
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn4570(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto f
	}
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if z == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4546(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 28
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, f+16, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c+16, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3959(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4851(m)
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
func Fn3960(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4851(m)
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
	e = Fn4851(m)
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
func Fn3961(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, f, k, d, l, n, o, p, g, q, e, r, s int32
	var t, u, v, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)+128))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(i+j<<2)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	n = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	o = Fn4436(m, n, l, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4656(m, v, c, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 28
a:
	m.StepsLeft = b
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if g != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
b:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4655(m, c, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.G0 = d + 16
	goto d
e:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	goto f
}
func Fn3969(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, c, o, e, p, f, q, r, s, t, d, g, u, h, v int32
	var i, w, j, k, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if o == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4546(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
a:
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if s != 0 {
		goto d
	}
	d = l & 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if d != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if v != 1 {
		j = h
		goto b
	}
	k = h
g:
	m.StepsLeft = b - 1
	x = Fn3194(m, l0, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return x
	}
c:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t
b:
	m.StepsLeft = b
	return j
h:
	if d == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if w == 1 {
		k = i
		goto g
	}
	j = i
	goto b
e:
	if g == 34 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = d | 2
	m.StepsLeft = b
	return l1 + 28
f:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3970(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, c, e, p, f, q, g, r, h, i, s int32
	var t int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d)+8)))
	if j == 0 {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	if l != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = o & 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if e != 18 {
		goto e
	}
	if c != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if q != 1 {
		h = f
		goto a
	}
	i = f
g:
	m.StepsLeft = b - 1
	s = Fn3194(m, l0, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	m.StepsLeft = b
	return s
b:
	m.StepsLeft = b - 1
	Fn3171(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
h:
	m.StepsLeft = b
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return h
i:
	if c == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if r == 1 {
		i = g
		goto g
	}
	h = g
	goto a
e:
	if e == 34 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = c | 2
	m.StepsLeft = b
	return l1 + 28
f:
	m.StepsLeft = b
	return l1 + 56
j:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3974(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, o, f, c, p, q, r, d, s, t, u, g, v, h, i int32
	var w, j, x, k, l, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = f & 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+40))
	m.StepsLeft = b - 1
	d = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, o, c, p+f&-2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	if t != 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if d != c {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if w != 1 {
		k = i
		goto a
	}
	l = i
f:
	m.StepsLeft = b - 1
	y = Fn3194(m, l0, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = b
		return y
	}
b:
	m.StepsLeft = b
	return 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u
a:
	m.StepsLeft = b
	return k
g:
	if d == c {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if x == 1 {
		l = j
		goto f
	}
	k = j
	goto a
d:
	if g == 34 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == c {
		goto i
	}
	h = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = h
	m.StepsLeft = b
	return l1 + 28
i:
	h = 2
	goto j
e:
	m.StepsLeft = b
	return l1 + 56
h:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3989(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if o != 1 {
		c = g
		goto a
	}
	j = g
f:
	m.StepsLeft = b - 1
	s = Fn3194(m, l0, j)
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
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
func Fn4008(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, k, l, n, o, p, d, q, r, e, s, t int32
	var f int32
	var u int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if g&2 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+56)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+72)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if n&16 != 0 {
		goto c
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	r = *(*int32)(unsafe.Add(a, uint32(c)+108))
	e = r + 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if s != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b - 1
	h = Fn4002(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return h
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8494935, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + t
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	goto f
}
func Fn4014(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, k, l, n, o, d, e, p, f, q, r, g, h, s, t int32
	var u, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if j&2 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4547(m, b+56)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4547(m, b+72)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if f&65280 != 0 {
		goto d
	}
	g = f
e:
	if g&255 != 4 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if h <= s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
c:
	m.StepsLeft = c - 1
	k = Fn4002(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = c
		return k
	}
a:
	m.StepsLeft = c
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	g = r
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	goto g
}
func Fn4082(m *base.Module, l0 int32, l1 int32) int32 {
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
		p = 8463158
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
	E = Fn656(m, h)
	a = m.M
	b = m.StepsLeft
	f = E
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4373(m, 8456276, d)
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
	Fn4546(m, K)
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
	p = 8477279
	goto b
i:
	f = 8481381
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
func Fn4084(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, r, c, k, s, g, t, u, e, v, w, x, y, l, n int32
	var z, o, h, A, B, C, D, p, f, E, F, i, j, G int32
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch k - 8 {
	case 0:
		goto g
	case 1:
		goto b
	case 2:
		goto h
	default:
	}
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 10 {
		goto i
	}
	o = c
	h = l
j:
	switch h {
	case 0:
		p = 8463158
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
	D = Fn656(m, h)
	a = m.M
	b = m.StepsLeft
	f = D
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4373(m, 8456276, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + F
	j = 0
e:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return G + 28
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	c = x + 8
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + s
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	e = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if v&64 != 0 {
		i = g
		j = 6
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	i = g
	j = 262
	goto e
c:
	m.StepsLeft = b
	return 0
i:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	h = z
	goto j
d:
	f = p
	goto a
l:
	p = 8477279
	goto d
k:
	f = 8481381
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = C + 16
	goto a
}
func Fn4089(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4091(m, d, e, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
d:
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if u != 1 {
		j = h
		goto b
	}
	k = h
h:
	m.StepsLeft = b - 1
	w = Fn3194(m, l0, k)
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
	o = Fn4090(m, n, e, l0)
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
	v = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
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
func Fn4097(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, d, n, o, p, q, r, c, s, t, f, u, g, h, v int32
	var i, w, j, k, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + l
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 7 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4091(m, d, e, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
d:
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if s != 0 {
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
	v = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if v != 1 {
		j = h
		goto b
	}
	k = h
h:
	m.StepsLeft = b - 1
	x = Fn3194(m, l0, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return x
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	p = Fn4090(m, o, e, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = p
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t
b:
	m.StepsLeft = b
	return j
i:
	if c == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if w == 1 {
		k = i
		goto h
	}
	j = i
	goto b
f:
	if f == 34 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	g = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = g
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
func Fn4101(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, c, e, s, d, t, J, K, j, k, L, u, l, v, f int32
	var g, N, w, O, P, x, n, y, o, z, Q, R, S, T, h, U int32
	var V, W, A, X, B, Y, C, D, i, Z, aa, p, q, ab, E, ac int32
	var ad, F, ae, G, af, ag, r int32
	_ = J
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	e = l0 + H
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch (s<<7 | int32(uint32(s)>>1)) & 255 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 5:
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = l1 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if ae != 1 {
		r = F
		goto d
	}
	G = F
p:
	m.StepsLeft = b - 1
	af = Fn3194(m, l0, G)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	r = af
d:
	m.StepsLeft = b
	return r
f:
	if q == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	E = l1 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if ac == 1 {
		G = E
		goto p
	}
	r = E
	goto d
l:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if U&4 != 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = B + (Y|h)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == -1 {
		goto a
	}
	i = D + B
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if h == Z {
		goto s
	}
g:
	C = i + 12
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return T
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	if S == 0 {
		e = 11295328
		goto c
	}
	goto t
n:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	e = Q + 8
	goto c
m:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t == 0 {
		goto u
	}
	j = t
v:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k+(L|j)<<2)))
	if u == -1 {
		goto h
	}
	l = u + k
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == d {
		o = l
		goto i
	}
	f = l
	g = v
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(N != j) != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w != O {
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn6380(m, g+16, d+16, w)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		o = f
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x == -1 {
		goto h
	}
	n = x + k
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != d {
		f = n
		g = y
		goto w
	}
	o = n
i:
	z = o
x:
	q = z
	goto f
u:
	m.StepsLeft = b - 1
	J = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = K
	goto v
h:
	z = 0
	goto x
e:
	m.StepsLeft = b
	return 0
y:
	q = p
	goto f
b:
	goto y
a:
	p = 0
	goto b
q:
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(V) <= uint32(h) {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = W + h<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if X != 0 {
		p = A
		goto b
	}
	goto a
s:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aa == 0 {
		p = i
		goto b
	}
	goto g
	goto g
}
func Fn4102(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn4607(m, d, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = p
a:
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if u != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	w = Fn3194(m, l0, l)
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
	v = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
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
func Fn4109(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, c, e, f, n, g, o, h, p, q, r, s, t, u, i int32
	var j, v, w, x, k int32
	d = 2
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if uint32(d) <= uint32(e) {
		goto d
	}
	g = c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch p & 3 {
	case 0:
		goto f
	case 1:
		i = d
		goto g
	default:
	}
	i = 3
g:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if v == 1 {
		goto h
	}
	k = j
i:
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b
	return l1 + 28
d:
	if e != 10 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if 2 <= uint32(n) {
		goto b
	}
	g = f + 8
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if r&4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u
c:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	w = Fn3194(m, l0, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	k = w
	goto i
}
func Fn4114(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, d, n, o, e, p, q, f, r, g, s, t, u int32
	var v, h, w, x, y, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if c&1 != 0 {
		goto b
	}
	d = c
c:
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = n + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p == 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = l0 + q
	m.StepsLeft = b - 1
	Fn4547(m, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	if u != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if w == 1 {
		goto g
	}
	i = h
h:
	m.StepsLeft = b
	return i
b:
	k = *(*int32)(unsafe.Add(a, _consts[138]))
	l = *(*int32)(unsafe.Add(a, uint32(k+c)))
	d = l
	goto c
d:
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b
	return l1 + 28
a:
	m.StepsLeft = b
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v
g:
	m.StepsLeft = b - 1
	x = Fn3194(m, l0, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = x
	goto h
}
func Fn4180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, o, f, p, q, r, c, g, s, h, i, t, j, u int32
	var k, l, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = l0 + o
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e != p {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn4607(m, d, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = q
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if c != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[132])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	v = Fn3194(m, l0, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return v
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
g:
	if c == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[132])))
	if u == 1 {
		l = j
		goto f
	}
	k = j
	goto b
d:
	if g == 34 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 2
j:
	*(*int32)(unsafe.Add(b, uint32(l0+s)+8)) = h
	m.StepsLeft = a
	return l1 + 28
i:
	h = 3
	goto j
e:
	m.StepsLeft = a
	return l1 + 56
h:
	m.StepsLeft = a
	return l1 + 56
}
func Fn4182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, o, f, p, q, r, c, g, s, h, i, t, j, u int32
	var k, l, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = l0 + o
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e != p {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn4607(m, d, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = q
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if c == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[132])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	v = Fn3194(m, l0, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return v
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
g:
	if c != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[132])))
	if u == 1 {
		l = j
		goto f
	}
	k = j
	goto b
d:
	if g == 34 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 3
j:
	*(*int32)(unsafe.Add(b, uint32(l0+s)+8)) = h
	m.StepsLeft = a
	return l1 + 28
i:
	h = 2
	goto j
e:
	m.StepsLeft = a
	return l1 + 56
h:
	m.StepsLeft = a
	return l1 + 56
}
func Fn4290(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, W, A, X, B, C, Y, Z, n, o, aa, D, p, E, g, h int32
	var ab, F, ac, ad, G, q, H, r, s, ae, af, e, i, I, J, t int32
	var u, K, ag, L, c, ah, v, N, j, O, P, w, ai, aj, f, ak int32
	var al, x, Q, R, k, S, T, l, U, y, V, d int32
	_ = Y
	z = 0
	W = m.G0
	A = W - 16
	m.G0 = A
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if X != 0 {
		goto k
	}
l:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ae != 0 {
		d = z
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if af == 0 {
		d = z
		goto a
	}
	d = -1
a:
	m.G0 = A + 16
	m.StepsLeft = b
	return d
m:
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i&14 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[129]))
	if I == 0 {
		goto n
	}
	c = I
o:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ah == c {
		goto b
	}
	if i&8 != 0 {
		goto p
	}
q:
	if i&4 != 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+32))
	x = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if c == 0 {
		goto s
	}
	Q = 1
	if x == c {
		y = Q
		goto d
	}
	R = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if c != k {
		goto u
	}
	S = 0
v:
	if S != 0 {
		R = k
		goto t
	}
	if k != 0 {
		y = Q
		goto d
	}
	T = c
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if l != 0 {
		goto x
	}
	U = 0
y:
	if U != 0 {
		T = l
		goto w
	}
	y = base.B2i32(l != 0)
d:
	V = y
z:
	if V == 0 {
		goto e
	}
b:
	d = e
	goto a
k:
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto A
	}
	n = C
B:
	o = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = *(*int32)(unsafe.Add(a, uint32(o+(aa|n)<<2)))
	if D == -1 {
		goto f
	}
	p = D + o
	E = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if E == l1 {
		r = p
		goto g
	}
	g = p
	h = E
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ab != n) != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F != ac {
		goto h
	}
	m.StepsLeft = b - 1
	ad = Fn6380(m, h+16, l1+16, F)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		r = g
		goto g
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if G == -1 {
		goto f
	}
	q = G + o
	H = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if H != l1 {
		g = q
		h = H
		goto C
	}
	r = q
g:
	s = r
D:
	if s != 0 {
		goto m
	}
	goto l
A:
	m.StepsLeft = b - 1
	Y = Fn4386(m, l1)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = Z
	goto B
f:
	s = 0
	goto D
e:
	d = -1
	goto a
n:
	J = 11295648
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if t == 0 {
		goto F
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != 0 {
		goto G
	}
H:
	J = t + 32
	goto E
I:
	c = L
	goto o
i:
	goto I
F:
	L = 0
	goto i
G:
	K = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if K|base.B2i32(ag != 1) != 0 {
		L = K
		goto i
	}
	goto H
p:
	v = 0
	if base.B2i32(c == v)|base.B2i32(c == l0) != 0 {
		f = v
		goto c
	}
	N = l0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if c != j {
		goto K
	}
	O = 0
L:
	if O != 0 {
		N = j
		goto J
	}
	if j == 0 {
		f = v
		goto c
	}
	m.StepsLeft = b - 1
	P = Fn4404(m, c+88, l1)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(P)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if ai&4 == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aj == c {
		f = w
		goto c
	}
j:
	f = 0
c:
	if f != 0 {
		goto M
	}
	if i&1 != 0 {
		goto b
	}
	goto q
K:
	O = j
	goto L
M:
	d = f
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ak != l0 {
		d = 0
		goto a
	}
	goto e
s:
	V = 0
	goto z
u:
	S = k
	goto v
x:
	U = base.B2i32(x != l)
	goto y
}
func Fn4324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, j, b, k, e, l, n, d, f, o, g int32
	h = *(*int32)(unsafe.Add(a, _consts[140]))
	if h != 0 {
		goto a
	}
	b = 11296320
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = 1125899906842625
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l1 != 0 {
		goto c
	}
	e = 8409137
d:
	m.StepsLeft = c - 1
	l = Fn4400(m, 8574386, 1, l2+16, k, e, 5)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	d = 0
	f = base.B2i32(l1 != d)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	if l1 != 0 {
		goto f
	}
	g = 2725
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 11293312
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c - 1
	i = Fn4880(m, 1, 92)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		b = i
		goto b
	}
e:
	m.StepsLeft = c
	return 0
c:
	e = 8408517
	goto d
f:
	g = 2724
	goto g
}
func Fn4325(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, n, d, o, h, p, q, r, s, e, t, f, u, i, v int32
	var w, c, j, x, k, y, z, A int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+68))
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	m.StepsLeft = b - 1
	e = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, q, l0+48, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if i&65280 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(w)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto e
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn4323(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
d:
	g = 1
	m.StepsLeft = b - 1
	Fn660(m, g, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = b - 1
	Fn661(m, 1, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn4371(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, l, n, e, o, p, f, q, g, r, s int32
	_ = o
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[4]))
	if i == -1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[141]))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l2
	m.StepsLeft = a - 1
	d = Fn4347(m, 0, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if l == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(b, _consts[142])))
	if n&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	if l0 != 0 {
		goto d
	}
	e = j
e:
	m.StepsLeft = a - 1
	o = Fn519(m, e, 0, 8531687, c+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f&64 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	g = q - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto a
	}
	if f&128 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn6405(m, d)
	b = m.M
	a = m.StepsLeft
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn4827(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn4367(m, 1, 8531687, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = l0
	goto e
}
func Fn4372(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ab = Fn656(m, f)
	a = m.M
	b = m.StepsLeft
	q = ab
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn4373(m, 8529262, c)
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
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	h = *(*int32)(unsafe.Add(a, uint32(O)+120))
	if h != l0 {
		goto n
	}
o:
	z = 0
	m.StepsLeft = b - 1
	Fn4371(m, z, 8416386, z)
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
	L = Fn656(m, d)
	a = m.M
	b = m.StepsLeft
	g = L
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4373(m, 8389536, c+16)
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
	g = 8463158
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
	V = Fn656(m, e)
	a = m.M
	b = m.StepsLeft
	p = V
f:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	m.StepsLeft = b - 1
	Fn4373(m, 8529224, c+32)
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
	p = 8463158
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
	q = 8463158
	goto c
m:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	q = aa + 16
	goto c
}
func Fn4410(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, b, h, e, i, j, f int32
	g = m.G0
	d = g - 16
	m.G0 = d
	m.StepsLeft = c - 1
	b = Fn4884(m, 44)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	f = 0
d:
	m.G0 = d + 16
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 131
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10215564
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(b))) = 30064771073
	if 9 <= uint32(l0) {
		goto e
	}
	e = 8
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = b
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	m.StepsLeft = c - 1
	Fn4822(m, 1, 8567679, d)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	m.StepsLeft = c - 1
	Fn4827(m, b)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
e:
	if 33554432 < uint32(l0) {
		goto g
	}
	e = int32(2) << (uint(base.I32_clz(l0-1)^31) % 32)
	goto f
}
func Fn4418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, g, o, p, q, r, s, d, t, h, u, v, w, x, e int32
	var i, j, k, f, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if n&128 != 0 {
		goto d
	}
	if c == 8 {
		goto e
	}
	h = c << 5
	if l1 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	w = Fn4873(m, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
g:
	if e == 0 {
		goto b
	}
	i = e
h:
	j = 0
	k = j - c<<1
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 16
	f = c << 3
	l = i + f
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l
	if f == j {
		goto c
	}
	base.MemoryFill(m, l+k<<2, int32(255), f)
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	g = Fn4825(m, c<<5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		i = g
		goto h
	}
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	if l1 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	r = Fn4862(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
j:
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = -16
	t = 16
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(t)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d - -64
	base.MemoryFill(m, d, int32(255), int32(64))
	goto c
i:
	m.StepsLeft = a - 1
	p = Fn4884(m, 256)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
	goto j
f:
	m.StepsLeft = a - 1
	u = Fn4884(m, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
	goto g
}
func Fn4424(m *base.Module, l0 int32) {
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
	r = Fn4873(m, g)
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
	Fn4827(m, i)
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
	p = Fn4825(m, g)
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
	Fn6405(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn4481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, c, h, o, k, d, i, p, q, e, j, r, s, f, t, l int32
	var n, u int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(c) < uint32(g) {
		goto c
	}
	h = c
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = o & 4
	if k != 0 {
		goto e
	}
	e = c
	j = c*24 + 8
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == h {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+j))))
	if s != 0 {
		f = e
		goto b
	}
	e = e + 1
	j = j + 24
	goto f
c:
	h = g
	goto d
a:
	m.StepsLeft = b
	return 3
b:
	if uint32(g) <= uint32(f) {
		goto a
	}
	if k != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = t + f*24
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if n != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
i:
	m.StepsLeft = b
	return 2
e:
	d = c
	i = c<<4 | 8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == h {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+i))))
	if q != 0 {
		f = d
		goto b
	}
	d = d + 1
	i = i + 16
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return 1
}
func Fn4483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, c, h, p, k, e, i, q, r, f, j, s, t, g, u, l int32
	var v, w, n, o int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(c) < uint32(d) {
		goto c
	}
	h = c
d:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = p & 4
	if k == 0 {
		goto e
	}
	f = c
	j = c<<4 | 8
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == h {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s+j))))
	if t != 0 {
		g = f
		goto b
	}
	f = f + 1
	j = j + 16
	goto f
c:
	h = d
	goto d
a:
	m.StepsLeft = a
	return 3
b:
	u = base.B2i32(uint32(d) <= uint32(g))
	if uint32(d) <= uint32(g) {
		goto g
	}
	l = 2
h:
	if u|k != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(b, uint32(v+g*24)+20))
	if w != 0 {
		goto j
	}
	n = 2
k:
	o = n
l:
	m.StepsLeft = a
	return o
e:
	e = c
	i = c*24 + 8
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == h {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q+i))))
	if r != 0 {
		g = e
		goto b
	}
	e = e + 1
	i = i + 24
	goto m
g:
	l = 3
	goto h
i:
	o = l
	goto l
j:
	n = 1
	goto k
}
func Fn4495(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn4455(m, 11296504, int32(uint32(l0)>>3))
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
	f = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4405(m, f, g, g, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	q = Fn4450(m, f, e, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	s = Fn4450(m, f, l1, c)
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
	l = Fn4450(m, e&-4, l1, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4537(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, g, l, e, n, o, f, p, c, q, h, r, i, j, s int32
	var t int32
	_ = s
	d = *(*int32)(unsafe.Add(a, _consts[143]))
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[146]))
	n = *(*int32)(unsafe.Add(a, _consts[147]))
	if e != n {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4531(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[146]))
	p = *(*int32)(unsafe.Add(a, _consts[147]))
	if f == p {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = f + 1
	c = f
a:
	q = *(*int32)(unsafe.Add(a, _consts[144]))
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
	s = 11294816
	t = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = t + 1
e:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, _consts[144]))
	g = 2
	l = *(*int32)(unsafe.Add(a, uint32(k+d<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, _consts[143])) = int32(uint32(l) >> (uint(g) % 32))
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[146])) = e + 1
	c = e
	goto a
d:
	m.StepsLeft = b
	return
f:
	j = c&524287 | i
	goto g
}
func Fn4544(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, g, k, e, l, n, f, o, c, p, q, h, i, r, s int32
	_ = r
	d = *(*int32)(unsafe.Add(a, _consts[143]))
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[146]))
	l = *(*int32)(unsafe.Add(a, _consts[147]))
	if e != l {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4531(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[146]))
	o = *(*int32)(unsafe.Add(a, _consts[147]))
	if f == o {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = f + 1
	c = f
a:
	p = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(p+c<<2))) = l0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 524288
	if uint32(h) <= uint32(c) {
		goto f
	}
	i = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q&-1073740801 + i<<10
	r = 11294816
	s = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, _consts[145])) = s + 1
e:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, _consts[144]))
	g = 2
	k = *(*int32)(unsafe.Add(a, uint32(j+d<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, _consts[143])) = int32(uint32(k) >> (uint(g) % 32))
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[146])) = e + 1
	c = e
	goto a
d:
	m.StepsLeft = b
	return
f:
	i = c&524287 | h
	goto g
}
func Fn4584(m *base.Module, l0 int32) int32 {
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
	t = Fn4585(m, c)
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
	Fn4562(m, 18)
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
func Fn4603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, k, d, g, z, A, h, B, C, l, n, o, c, D, p, e int32
	var f, E, q, r, s, i, t, F, u, G, v, j int32
	var w, x float64
	y = m.G0
	k = 16
	d = y - k
	m.G0 = d
	g = l1 + k
	z = int32(*(*int8)(unsafe.Add(b, uint32(l1)+16)))
	if 57 < z {
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	h = 0
	m.StepsLeft = a - 1
	B = Fn4553(m, g, A, d+12, d, h, h, h)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	switch B - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
d:
	m.StepsLeft = a - 1
	c = Fn4564(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = c + 16
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if p == g {
		goto g
	}
	E = base.B2i32(uint32(e) < uint32(f))
	if uint32(e) < uint32(f) {
		goto h
	}
	q = f
i:
	m.StepsLeft = a - 1
	r = Fn6380(m, p, g, q)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		goto j
	}
	s = base.B2i32(uint32(f) < uint32(e)) - E
k:
	i = s
l:
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if t&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	u = F - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	v = 0
	j = base.B2i32(v < i) - base.B2i32(i < v)
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return j
f:
	w = *(*float64)(unsafe.Add(b, uint32(d)))
	x = base.F64_convert_i32_s(l0)
	if base.F64_gt(w, x) != 0 {
		goto n
	}
	n = 1
o:
	if base.F64_ne(w, x) != 0 {
		goto p
	}
	o = 0
q:
	j = o
	goto c
e:
	l = *(*int32)(unsafe.Add(b, uint32(d)+12))
	j = base.B2i32(l < l0) - base.B2i32(l0 < l)
	goto c
a:
	m.StepsLeft = a
	return 0
n:
	n = -1
	goto o
p:
	o = n
	goto q
g:
	i = 0
	goto l
h:
	q = e
	goto i
j:
	s = r
	goto k
m:
	m.StepsLeft = a - 1
	Fn6405(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn4606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, c, l, d, n, e, o, p, f, q, g, r, s int32
	if l0 == l1 {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if h&64 == 0 {
		goto e
	}
f:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if j&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	c = Fn4491(m, l0, l1, 2805, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = n - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	if e == 0 {
		goto i
	}
	if d&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4530(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if f&64 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = q - 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	if g == 0 {
		goto j
	}
	if f&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4530(m, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a
	return 0
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = i + 1
	goto f
g:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = k + 1
	goto h
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn4546(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	Fn4546(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
}
func Fn4627(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, d, j, k, q, c, r, l, n, o, f, p, s int32
	var t, u, v, w int32
	g = 16
	h = l0 + g
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = h + e
	d = g
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = l0 + d
	if uint32(j) < uint32(i) {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if v&64 == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return l0
b:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[148]))))
	if k == q {
		d = d + 1
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn4873(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 22
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	l = 16
	n = c + l
	o = d - l
	if o != 0 {
		goto f
	}
g:
	f = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = l0 + f
	if uint32(p) < uint32(i) {
		goto i
	}
	u = 0
	*(*uint8)(unsafe.Add(b, uint32(e+n))) = uint8(u)
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, n, h, o)
	goto g
i:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[148]))))
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(t)
	f = f + 1
	goto h
c:
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = w + 1
	goto d
}
func Fn4661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, f, g, h, i, j, d, t, k, u, l, e, v, n, w int32
	var o, p, x, c, q int32
	if l0 == 0 {
		goto d
	}
	f = 16
	g = l1 + f
	h = l0 + f
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l2 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	e = Fn4400(m, h, j, 8388867, 1, g, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if n&64 != 0 {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = w - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	if o != 0 {
		c = e
		goto a
	}
	if n&128 != 0 {
		q = e
		goto c
	}
	p = e
f:
	m.StepsLeft = a - 1
	Fn4827(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = p
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn6405(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return q
d:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if r&64 != 0 {
		c = l1
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = s + 1
	m.StepsLeft = a
	return l1
e:
	m.StepsLeft = a - 1
	d = Fn4400(m, h, j, 8574322, 1, g, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if k&64 != 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = u - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	if l != 0 {
		c = d
		goto a
	}
	if k&128 == 0 {
		p = d
		goto f
	}
	q = d
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn4669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, e, f, h, i, o, c, j, p, d, k, q, r, s, l, n int32
	var t, u int32
	g = 0
	if l1 == g {
		goto a
	}
	e = l0 + l1
	f = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = f + (e - 1)
	if uint32(h) < uint32(l0) {
		goto c
	}
	i = f - 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if o == 47 {
		f = i
		goto b
	}
	c = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = c + e
	if uint32(l0) <= uint32(j) {
		goto e
	}
	r = 46
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(r)
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
c:
	u = 47
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(u)
	m.StepsLeft = a
	return 1
f:
	l = l1 + d
	n = 1
	t = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+l+n))) = uint8(t)
	m.StepsLeft = a
	return l + n
g:
	s = 47
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(s)
	m.StepsLeft = a
	return 1
e:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if p != 47 {
		c = c - 1
		goto d
	}
	d = c
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = d + e
	if uint32(k) < uint32(l0) {
		goto g
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if q != 47 {
		goto f
	}
	d = d - 1
	goto h
}
func Fn4677(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var d, e, f, k, c, g, h, o, p, l, q, n, i, j, r int32
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == d {
	} else {
		f = 12
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if uint32(f) <= uint32(k) {
			c = f
		} else {
			c = k
		}
		g = e + 8
		h = d
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h != c<<1 {
				o = *(*int32)(unsafe.Add(a, uint32(l0)))
				p = *(*int32)(unsafe.Add(a, uint32(g)))
				l = h + 2
				*(*int32)(unsafe.Add(a, uint32(l0))) = int32(int64(o) | int64(int32(uint32(p)>>19)&192<<(uint(l)%32)))
				g = g + 20
				h = l
				continue
			}
			break
			break
		}
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		if q&64 == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(e+c*20)+8))
			if n&100663296 == 0 {
			} else {
				i = c<<1 + 2
				j = f - c
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if j == 0 {
						break
					}
					r = *(*int32)(unsafe.Add(a, uint32(l0)))
					*(*int32)(unsafe.Add(a, uint32(l0))) = int32(int64(r) | int64(int32(uint32(n)>>19)&192<<(uint(i)%32)))
					i = i + 2
					j = j - 1
					continue
					break
				}
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn4681(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, D, c, E, F, e, G, d, k, f, H, t, u, g, l, n int32
	var v, I, w, o, x, h, p, q, y, J, z, i, r, K, L, N int32
	var O, A, P, j, s, Q, B, R int32
	_ = L
	C = l2
	D = m.G0
	c = D - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(C)
	m.StepsLeft = a - 1
	Fn4682(m, l1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4683(m, l1, c+31)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	G = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if G != 64 {
		goto c
	}
	j = e
d:
	s = *(*int32)(unsafe.Add(b, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(b, uint32(j)+12))
	B = *(*int32)(unsafe.Add(b, uint32(j)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = Q
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	if B&65280 != 0 {
		goto e
	}
f:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	d = e
	k = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if f != 3 {
		goto h
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+16))
	d = H
	k = k + 24
	goto g
i:
	m.StepsLeft = a - 1
	r = Fn4873(m, i+k+8)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn591(m, e, r+8)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, uint32(r))) = 115964116993
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 267
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = r
	N = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn592(m, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn568(m, c+8)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = A
	j = A
	goto d
b:
	goto i
j:
	i = 12
	goto b
k:
	i = 24
	goto b
l:
	if f&128 != 0 {
		goto m
	}
	o = 8
	x = int32(uint32(f) >> (uint(o) % 32))
	h = x<<2 + o
	p = x
	q = d + o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		i = h
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(q)))
	if y != 0 {
		goto o
	}
	z = h
p:
	h = z
	p = p - 1
	q = q + 4
	goto n
h:
	switch f + -64 {
	case 0, 1:
		goto k
	case 2:
		goto j
	default:
	}
	goto l
m:
	t = 12
	u = *(*int32)(unsafe.Add(b, uint32(d)+8))
	g = u<<2 + t
	l = u
	n = d + t
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		i = g
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	if v != 0 {
		goto r
	}
	w = g
s:
	g = w
	l = l - 1
	n = n + 4
	goto q
r:
	m.StepsLeft = a - 1
	I = Fn590(m, v)
	b = m.M
	a = m.StepsLeft
	w = I + g
	goto s
o:
	m.StepsLeft = a - 1
	J = Fn590(m, y)
	b = m.M
	a = m.StepsLeft
	z = J + h
	goto p
e:
	R = *(*int32)(unsafe.Add(b, uint32(s)))
	*(*int32)(unsafe.Add(b, uint32(s))) = R + 1
	goto f
}
func Fn4715(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, c, v, o, w, x, p, y, z, A, d, e, B, q, f int32
	var g, h, r, s, t, i, u, j, C, k, D, E, F, G, H, I int32
	var J int32
	l = *(*int32)(unsafe.Add(a, _consts[30]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+76))
	if n == 0 {
		goto d
	}
	p = n
e:
	m.StepsLeft = b - 1
	y = Fn4437(m, p, l0, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	d = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if d != l0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8490225, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if c != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	o = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = o
	p = o
	goto e
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v | 16384
	goto i
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	k = Fn4674(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 2231
	*(*uint16)(unsafe.Add(a, uint32(k)+24)) = uint16(E)
	m.StepsLeft = b - 1
	F = Fn4716(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	H = *(*int32)(unsafe.Add(a, _consts[30]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+76))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y - J | l2
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != B {
		goto b
	}
	q = 16
	f = 0
	if e == f {
		j = f
		goto c
	}
	g = l0 + q
	h = d + q
	r = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s == t {
		goto k
	}
	j = s - t
c:
	if j != 0 {
		goto b
	}
	goto g
k:
	i = 1
	u = r - i
	if u != 0 {
		g = g + i
		h = h + i
		r = u
		goto j
	}
	j = f
	goto c
}
func Fn4720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, y, z, A, B, C, d, D, E, F, G int32
	var H, j, I, g, h, k, l, n, i, o, p, J, q, f, e, r int32
	var K, L, s, N, O, P, Q int32
	t = m.G0
	c = t - 32
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4711(m, c+8, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 1 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if x == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4563(m, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	if l3 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	B = Fn4673(m, l0, 80, c+8, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	F = Fn4666(m, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		q = 2
		goto g
	}
	if l2 != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I != 20 {
		goto b
	}
	g = j + 16
	h = 8441550
	k = 20
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if l == n {
		goto i
	}
	p = l - n
j:
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8514852, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	q = 4
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if f == 173 {
		goto k
	}
	e = 3
l:
	switch l2 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
	}
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	z = Fn4786(m, l0, 80, c+8, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto f
i:
	i = 1
	o = k - i
	if o != 0 {
		g = g + i
		h = h + i
		k = o
		goto h
	}
	p = 0
	goto j
k:
	e = 1
	goto l
q:
	Q = e*5 + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(Q)
	goto c
p:
	P = e<<2 + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(P)
	goto c
o:
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	O = N + e*3
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(O)
	goto c
n:
	L = e<<1 + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(L)
	goto c
m:
	K = e + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(K)
	goto c
}
func Fn4756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, e, x, f, d, g, y, q, h, r, z, s, t, i, j int32
	var k, l, A, B, u, v, n, C, D, E, o, p int32
	w = m.G0
	c = w - 16
	m.G0 = c
	e = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if x&e != 0 {
		p = e
		goto a
	}
	if l2 == 0 {
		goto e
	}
	f = 0
	d = e
	g = l2 + 12
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(y) <= uint32(f) {
		p = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if h == 0 {
		o = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if z != 3 {
		goto c
	}
	s = r + 16
	t = 8408550
	if s == t {
		goto g
	}
	i = s
	j = t
	k = 3
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto i
	}
	l = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[24]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[24]))))
	if u == v {
		i = i + l
		j = j + l
		k = k - l
		goto h
	}
	n = u - v
d:
	if n != 0 {
		goto c
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if C == 287 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	m.StepsLeft = b - 1
	Fn4771(m, c+12, c+4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 1 {
		o = d
		goto b
	}
j:
	o = 0
b:
	f = f + 1
	d = o
	g = g + 4
	goto f
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
e:
	p = 0
	goto a
g:
	n = 0
	goto d
i:
	n = 0
	goto d
k:
	m.StepsLeft = b
	return 0
}
func Fn4770(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, l, n, e, f, u, v, w, d, o, x, p, g, h, i int32
	var j, y, z, q, r, k, A, B, C int32
	var D, E, s int64
	t = m.G0
	c = t - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l + 16
	e = l0 + 4
	f = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(f) < uint32(u-1) {
		goto e
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	m.StepsLeft = b - 1
	A = Fn4658(m, c+16, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8406457, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	if v&8 != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if d != x {
		goto b
	}
	p = o + 16
	if p == n {
		goto h
	}
	g = p
	h = n
	i = d
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto j
	}
	j = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[24]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[24]))))
	if q == r {
		g = g + j
		h = h + j
		i = i - j
		goto i
	}
	k = q - r
c:
	if k == 0 {
		goto f
	}
b:
	e = e + 8
	f = f + 1
	goto d
g:
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	m.StepsLeft = b - 1
	Fn4768(m, c+32, c+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	k = 0
	goto c
j:
	k = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto c
}
func Fn4771(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, p, w, d, x, e, y, z, A, q, B, C, f, g, h int32
	var D, r, i, j, k, s, t, u, l, v, n, E, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((o-513)&65535) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if w != 256 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)+8))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if x != 64 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if y != 64 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if z != 6 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if A != 6 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if B != 4 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if C != 1936287860 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != g {
		goto d
	}
e:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(E)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
a:
	if o&64 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn594(m, c, 2810, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != D {
		goto a
	}
	r = 16
	i = 0
	if h == i {
		n = i
		goto c
	}
	j = f + r
	k = g + r
	s = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t == u {
		goto h
	}
	n = t - u
c:
	if n != 0 {
		goto a
	}
	goto e
h:
	l = 1
	v = s - l
	if v != 0 {
		j = j + l
		k = k + l
		s = v
		goto g
	}
	n = i
	goto c
f:
	m.StepsLeft = b
	return
}
func Fn4779(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, e, p, q, f, r, s, g, h, t, u, c, v, i, w int32
	var x, y, j, z, k, l, n, A, B int32
	_, _ = q, A
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if base.B2i32(base.B2i32(uint32(d-512) < 4)|base.B2i32(uint32(d-768) < 3) == 0)&base.B2i32(1 < uint32((d-263)&65535)) != 0 {
		goto a
	}
	o = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	if o < 0 {
		goto a
	}
	e = l1 + 8
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, _consts[149]))
	if l0 == p {
		goto a
	}
	q = 11295248
	f = *(*int32)(unsafe.Add(a, _consts[149]))
	if f <= 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[150]))
	s = *(*int32)(unsafe.Add(a, _consts[151]))
	g = r + s*(f-1)
d:
	h = *(*int32)(unsafe.Add(a, _consts[30]))
	t = *(*int32)(unsafe.Add(a, uint32(h)+68))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	c = t + u*28
	v = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(i)
	if i == 1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	j = y
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if k == 263 {
		goto g
	}
	l = 0
h:
	if k == 264 {
		goto i
	}
	n = l
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z | n
	A = 11295248
	B = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[149])) = B - 1
	goto b
a:
	m.StepsLeft = b
	return
c:
	g = 0
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn4675(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		j = w
		goto f
	}
	m.StepsLeft = b
	return
g:
	l = 2
	goto h
i:
	n = 1
	goto j
}
func Fn4786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[29]))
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
	x = Fn408(m, 11295180, b+4)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 11295180
	k = *(*int32)(unsafe.Add(a, _consts[152]))
	if k <= 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, _consts[153]))
	B = *(*int32)(unsafe.Add(a, _consts[154]))
	l = A + B*(k-1)
i:
	m.G0 = b + 32
	m.StepsLeft = c
	return l
b:
	m.StepsLeft = c - 1
	r = Fn4675(m, e)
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
	u = Fn4675(m, h)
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
	Fn6476(m, l0, b+j, j)
	a = m.M
	c = m.StepsLeft
	goto g
h:
	l = 0
	goto i
}
func Fn4818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, d, p, q, r, e, f, s, t, u, g, h int32
	var i, v, w, x, j int32
	m.StepsLeft = b - 1
	c = Fn4674(m)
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
	p = Fn4675(m, l0+8)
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
	s = Fn4675(m, f)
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
	v = Fn4675(m, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
	goto h
}
func Fn4821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, n, o, p, d, e, q, r, s, f, g, h, t int32
	var u, v, i int32
	if l2 == 0 {
		goto c
	}
	l = 55
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(l)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(c)
	if c == 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
a:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(d)
	e = l3 + 8
	if d == 1 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(g)
	h = l1 + 8
	if g == 1 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	m.StepsLeft = b
	return l0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	j = 2
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
	k = 54
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(k)
	goto a
d:
	m.StepsLeft = b - 1
	n = Fn4675(m, l1+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		goto a
	}
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	q = Fn4675(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = q
	goto f
g:
	m.StepsLeft = b - 1
	t = Fn4675(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	i = t
	goto h
}
func Fn4905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, d, i, f, j, l, n, o, p, c, q, k, r, s, t int32
	var u, g int32
	e = (l1 + 4112) & -4096
	h = e - 17
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	k = q + 16
	if l2 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	t = Fn4875(m, d, e, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
d:
	if g != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = g
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = h
		m.StepsLeft = a
		return 1
	}
e:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	goto e
b:
	i = 239
	if uint32(l1) <= uint32(i) {
		goto g
	}
	f = h
h:
	j = f&-24 + 24
	if l2 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	o = Fn4873(m, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
j:
	if c == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a
	return 1
g:
	f = i
	goto h
i:
	m.StepsLeft = a - 1
	l = Fn4884(m, j)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = l
		goto j
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	r = Fn4888(m, d, e, k)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto d
}
func Fn4937(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var t, e, n, u, d, o, v, w, x, c, y, z, p, i, q, j int32
	var f, k, A, l, g, h, B, C, D, r, s, E, F int32
	t = m.G0
	e = t - 16
	m.G0 = e
	n = l0 + 20
	u = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != l2 {
		goto c
	}
	if l2 == 32 {
		goto a
	}
	c = 128
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 256 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y+int32(uint32(c)>>3))+512)))
	if int32(uint32(z)>>(uint(c&7)%32))&1 != 0 {
		goto e
	}
f:
	c = c + 1
	goto d
c:
	o = d + n
	v = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d+(l1+u+512)))))
	x = v | w
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(x)
	d = d + 1
	goto b
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return
e:
	p = e + 10
	i = 0
	q = *(*int32)(unsafe.Add(b, _consts[155]))
	if i < q {
		goto g
	}
	j = i
h:
	f = i
	k = 10219280
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != j {
		goto j
	}
	l = j
k:
	g = c
	h = l
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < h {
		goto m
	}
	C = *(*int32)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[156])))
	D = C | g
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(D)
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+10)))
	s = n + int32(uint32(r)>>3)
	E = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	F = int32(int64(E) | int64(int32(1)<<(uint(r&7)%32)))
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(F)
	goto f
g:
	j = q
	goto h
n:
	f = f + 1
	k = k + 4
	goto i
j:
	A = *(*int32)(unsafe.Add(b, uint32(k)))
	if A < c {
		goto n
	}
	l = f
	goto k
m:
	B = g&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(p+h))) = uint8(B)
	g = int32(uint32(g) >> 6)
	h = h - 1
	goto l
}
func Fn4946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, j, k, f, g, h, i, b, c int32
	d = l0 - 6
	if 5 < uint32(d) {
		goto b
	}
	e = d << 2
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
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
func Fn5029(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r&255)+uint32(_consts[159]))))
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
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z^G&255)+uint32(_consts[159]))))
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
	af = int32(*(*uint8)(unsafe.Add(b, uint32(x&255)+uint32(_consts[159]))))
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
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj^Q&255)+uint32(_consts[159]))))
	S = ai ^ ak
	*(*uint8)(unsafe.Add(b, uint32(R))) = uint8(S)
	h = h + 1
	Q = S
	goto y
}
func Fn5040(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, l int64
	var f, d, i, c, g, j, k int32
	e = *(*int64)(unsafe.Add(b, uint32(l0)+64))
	h = e + base.I64_extend_i32_u(l2)<<3
	*(*int64)(unsafe.Add(b, uint32(l0)+64)) = h
	f = int32(uint32(base.I32_wrap_i64(e))>>3) & 127
	if uint64(h) < uint64(e) {
		l = *(*int64)(unsafe.Add(b, uint32(l0)+72))
		*(*int64)(unsafe.Add(b, uint32(l0)+72)) = l + 1
	} else {
	}
	d = 128 - f
	if uint32(l2) < uint32(d) {
		g = 0
		j = f
	} else {
		i = l0 + 80
		if d != 0 {
			base.MemoryCopy(m, f+i, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn5041(m, l0, i)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+127) {
				break
			}
			m.StepsLeft = a - 1
			Fn5041(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c + 128
			continue
			break
		}
		g = c
		j = 0
	}
	k = l2 - g
	if k != 0 {
		base.MemoryCopy(m, l0+j+80, l1+g, k)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
						Fn5050(m, l0, T, h+c&-8, 0, c&7)
						b = m.M
						a = m.StepsLeft
						m.StepsLeft = a - 1
						Fn5054(m, l0)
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
				Fn5050(m, l0, ai, d+e&-8, 0, e&7)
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
					Fn5050(m, l0, R, Q, S, t)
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
			Fn5054(m, l0)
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
func Fn5107(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, f, d, j, l, n, o, v, k, p, q, r, e int32
	var g, h, w, x, y, z, A int32
	var i, B, C, D, E, F int64
	s = m.G0
	c = s - 32
	m.G0 = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if t != 0 {
		u = m.G0
		f = u - 32
		m.G0 = f
		d = -32
		j = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if d != 0 {
				l = 32
				n = *(*int32)(unsafe.Add(a, uint32(l1+73+d+l)))
				*(*int32)(unsafe.Add(a, uint32(d+f+l))) = n
				o = l1 + d - -64
				v = *(*int32)(unsafe.Add(a, uint32(o)))
				k = v + j
				p = n + k
				*(*int32)(unsafe.Add(a, uint32(o))) = p
				if k != 0 {
					q = 0
				} else {
					q = j
				}
				if uint32(p) < uint32(k) {
					r = 1
				} else {
					r = q
				}
				d = d + 4
				j = r
				continue
			}
			break
			break
		}
		m.StepsLeft = b - 1
		Fn5106(m, l1, f)
		a = m.M
		b = m.StepsLeft
		m.G0 = f + 32
	} else {
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	Fn5106(m, l1, c)
	a = m.M
	b = m.StepsLeft
	C = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	m.StepsLeft = b - 1
	Fn5106(m, l1, c)
	a = m.M
	b = m.StepsLeft
	e = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 32 {
			g = l0 + e
			h = l1 + e
			w = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(w)
			x = *(*int32)(unsafe.Add(a, uint32(h)))
			y = int32(uint32(x) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(y)
			z = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
			*(*uint8)(unsafe.Add(a, uint32(g+2))) = uint8(z)
			A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
			*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(A)
			e = e + 4
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(112))
	m.G0 = c + 32
	m.StepsLeft = b
	return
}
func Fn5143(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, k, l, v, d, c, g, w, P, Q, R, S, T, U, V, W int32
	var e, x, f, X, y, n, Y, z, o, Z, A, p, aa, B, q, ab int32
	var C, r, ac, D, E, ad, s, F, ae, G, H, i, af, t, ag, ah int32
	var h, I, J, ai, K, L, N, aj, j, O int32
	u = 0
	base.MemoryFill(m, l0, u, int32(48))
	if l1 == u {
		goto a
	}
	k = 8510750
	l = 4
	v = 0
	d = 5381
	c = v
	g = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = l + g
	if 8 <= uint32(w) {
		goto l
	}
	f = k - g
	switch w - 1 {
	case 0:
		goto m
	case 1:
		C = d
		r = f
		goto c
	case 2:
		goto n
	case 3:
		A = d
		p = f
		goto d
	case 4:
		goto o
	case 5:
		y = d
		n = f
		goto e
	case 6:
		goto p
	default:
		s = d
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = F + (ae|s)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == -1 {
		goto s
	}
	i = H + F
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if af != s|-2147483648 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ag != l {
		goto b
	}
	m.StepsLeft = b - 1
	ah = Fn6380(m, t+16, k, l)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		h = i
		goto f
	}
b:
	G = i + 12
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O
	m.StepsLeft = b
	return
t:
	j = *(*int32)(unsafe.Add(a, uint32(K)))
	base.MemoryFill(m, l0, int32(0), int32(48))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j - 2048144777
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + 606290984
	O = j + 1640531535
	goto g
a:
	base.MemoryFill(m, l0, int32(0), int32(48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -8796714834081922008
	O = 1640531535
	goto g
u:
	if h == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if I == 10 {
		goto v
	}
	K = h
	L = I
w:
	if L == 4 {
		goto t
	}
	N = 0
	m.StepsLeft = b - 1
	Fn6150(m, N, 8192, 8564680, N)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto x
	}
	goto a
l:
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[161]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[162]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[163]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[164]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[165]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))))
	e = 33
	x = 8
	d = P + (Q+(R+(S+(T+(U+(V+(W+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + x
	g = g - x
	goto k
h:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	s = ad + D*33
	goto q
c:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	D = ac + C*33
	E = r + 1
	goto h
i:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	C = ab + B*33
	r = q + 1
	goto c
d:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	B = aa + A*33
	q = p + 1
	goto i
j:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	A = Z + z*33
	p = o + 1
	goto d
e:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	z = Y + y*33
	o = n + 1
	goto j
p:
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))))
	y = X + d*33
	n = k - g + 1
	goto e
m:
	D = d
	E = f
	goto h
n:
	B = d
	q = f
	goto i
o:
	z = d
	o = f
	goto j
f:
	goto u
s:
	h = 0
	goto f
v:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	K = J + 8
	L = ai
	goto w
x:
	m.StepsLeft = b
	return
}
func Fn5165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
					Fn5172(m, l0, i, j)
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
				Fn5172(m, l0, n, o)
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
func Fn5177(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, o, p, c, q, r, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 127
	d = 128 - f
	if uint32(l2) < uint32(d) {
		goto c
	}
	j = l0 + 40
	if d != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, l0, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(c+127) {
		goto g
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, l1+c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = c + 128
	goto f
b:
	l = l2 - g
	if l != 0 {
		goto h
	}
i:
	m.StepsLeft = a
	return
c:
	g = 0
	k = f
	goto b
d:
	base.MemoryCopy(m, f+j, l1, d)
	goto e
a:
	m.StepsLeft = a
	return
g:
	g = c
	k = 0
	goto b
h:
	base.MemoryCopy(m, l0+k+40, l1+g, l)
	goto i
}
func Fn5239(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, i, c, n, j, d, e, f, g, o, p, q, r, k, h, s int32
	var t, u, v, w int32
	l = m.G0
	i = 2096
	c = l - i
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, _consts[168]))
	j = *(*int32)(unsafe.Add(b, _consts[169]))
	d = c + 48
	e = n * 24
	f = j
	g = j + 20
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto c
	}
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(s)
	m.StepsLeft = a - 1
	Fn1356(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8510228
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8401960
	m.StepsLeft = a - 1
	Fn1359(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8425314
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 48
	m.StepsLeft = a - 1
	Fn1359(m, 2, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1358(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 2096
	m.StepsLeft = a
	return
c:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if o != 0 {
		goto d
	}
	k = d
e:
	h = 24
	d = k
	e = e - h
	f = f + h
	g = g + h
	goto b
d:
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = p + 16
	m.StepsLeft = a - 1
	q = Fn862(m, d, c+i-d, 8579144, c+32)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		k = q + d
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn5241(m *base.Module, l0 int32, l1 float64, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, L, N, O, P, h, Q, i, R, r, j, S, k, d, s int32
	var t, u, v, l, w, x, y, n, z, A, T, g, e, B, C, U int32
	var D, V, E, W, f, o, F, p, X, q, Y, Z, G, aa, H, I int32
	var J, ab int32
	_, _ = N, Y
	K = m.G0
	c = K - 1088
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, _consts[170]))
	m.StepsLeft = b - 1
	N = Fn308(m, l1, L, 46, 101, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if P == 0 {
		goto e
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Q == 0 {
		g = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if R == 0 {
		g = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if S == 0 {
		g = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		g = k
		goto b
	}
	d = k
a:
	s = d - 5
	t = d - 4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	l = t + u
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = l
		goto f
	}
	y = v
	n = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if T != 0 {
		y = A
		n = n + z
		goto g
	}
	g = A
b:
	e = g - c
h:
	if l2&1024 == 0 {
		f = e
		goto d
	}
	B = 46
	m.StepsLeft = b - 1
	C = Fn6385(m, c, B)
	a = m.M
	b = m.StepsLeft
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if U == B {
		goto i
	}
	D = 0
j:
	if D|base.B2i32(1074 < uint32(e)) != 0 {
		f = e
		goto d
	}
	V = 12334
	*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(V)
	E = e + 2
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(c+E))) = uint8(W)
	f = E
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto k
	}
	q = f
l:
	m.StepsLeft = b - 1
	Y = Fn4905(m, l0, q, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = q
	I = G
	J = aa
m:
	if f != 0 {
		goto n
	}
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = H
	m.G0 = c + 1088
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	e = 0
	goto h
i:
	D = C
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = F + f
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(X) {
		H = p
		I = o
		J = F
		goto m
	}
	q = p
	goto l
n:
	base.MemoryCopy(m, I+J+16, c, f)
	goto o
}
func Fn5288(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, d, q, e, r, s, f, t, u, g, v, h, w int32
	var x, i, j, k, l, y int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if q == 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if u == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d-32)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, c+12, c+8, c+4, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto e
	}
	l = j
f:
	m.StepsLeft = b - 1
	Fn5277(m, l, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4371(m, f, 8410174, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
g:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = *(*int32)(unsafe.Add(a, _consts[171]))
	if r == s {
		goto a
	}
	goto h
e:
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if k == 0 {
		goto a
	}
	l = k
	goto f
}
func Fn5312(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, k, p, G, H, q, I, J, r, c, K, h, L, i int32
	var N, s, j, O, l, d, t, u, v, w, n, x, y, z, o, A int32
	var B, P, f, e, g, Q, C, R int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(F-16)))
	if k == 0 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if J != 1 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if r != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
h:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p != 0 {
		goto i
	}
j:
	q = 0
	m.StepsLeft = b - 1
	Fn4371(m, q, 8410174, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	m.StepsLeft = b
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[171]))
	if G == H {
		goto h
	}
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if c&3 == 0 {
		d = c
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if K == 0 {
		goto k
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if L == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if N == 0 {
		f = i
		goto b
	}
	s = 3
	j = c + s
	if j&s == 0 {
		d = j
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if O == 0 {
		f = j
		goto b
	}
	l = c + 4
	if l&3 != 0 {
		f = l
		goto b
	}
	d = l
a:
	t = d - 5
	u = d - 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	w = t + v
	n = u + v
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = n
		goto l
	}
	z = w
	o = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if P != 0 {
		z = B
		o = o + A
		goto m
	}
	f = B
b:
	e = f - c
n:
	m.StepsLeft = b - 1
	g = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	C = g + 16
	if e != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(e+C))) = uint8(R)
	m.StepsLeft = b
	return
k:
	e = 0
	goto n
o:
	base.MemoryCopy(m, C, c, e)
	goto p
}
func Fn5319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, f, o, g, d, p, q, h, i, r, e, s, t int32
	var j int32
	_ = l
	k = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	l = Fn707(m, l3, k)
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
func Fn5463(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, H, c, k, I, J, l, K, n, L, o, N, p, g, O, q int32
	var r, d, P, s, t, h, i, u, v, Q, R, w, e, x, f, y int32
	var S, z, A, B, C, T, D, E, F, G, U int32
	j = 0
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(H-16)))
	if c == j {
		goto f
	}
	n = 1
	L = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if L != n {
		goto g
	}
	g = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if O != 8 {
		goto c
	}
	q = 2
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	d = *(*int32)(unsafe.Add(b, uint32(r)+16))
	if c != d {
		goto h
	}
	z = r
i:
	A = *(*int32)(unsafe.Add(b, uint32(z)+12))
	if 0 <= A {
		goto j
	}
	B = 3
k:
	if uint32(A) <= 1073741823 {
		goto l
	}
	C = B
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = C
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
f:
	k = *(*int32)(unsafe.Add(b, _consts[4]))
	if k != 0 {
		goto n
	}
o:
	l = 0
	m.StepsLeft = a - 1
	Fn4371(m, l, 8410174, l)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
n:
	I = *(*int32)(unsafe.Add(b, uint32(k)+16))
	J = *(*int32)(unsafe.Add(b, _consts[171]))
	if I == J {
		goto d
	}
	goto o
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn661(m, F, G, D, 0, E)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
g:
	o = 1
	m.StepsLeft = a - 1
	Fn660(m, o, o)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = 0
	D = p
	E = j
	F = n
	G = p
	goto e
c:
	T = *(*int32)(unsafe.Add(b, uint32(c)+4))
	D = T + 16
	E = g
	F = 3
	G = 1
	goto e
h:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if P&1 != 0 {
		goto p
	}
	w = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(w)+8))
	x = base.B2i32(e == c)
	if e == c {
		f = x
		goto b
	}
	if e != 0 {
		w = e
		goto q
	}
	f = x
b:
	y = f
r:
	if y == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(g)))
	z = S
	goto i
p:
	s = *(*int32)(unsafe.Add(b, uint32(d)+272))
	if s == 0 {
		goto s
	}
	t = s + 1
	h = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = t - 1
	u = 0
	v = base.B2i32(i != u)
	if i == u {
		f = v
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+288))
	R = *(*int32)(unsafe.Add(b, uint32(Q+h)))
	if R != c {
		t = i
		h = h + 4
		goto t
	}
	f = v
	goto b
s:
	y = 0
	goto r
j:
	B = q
	goto k
l:
	C = q
	goto m
}
func Fn5467(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, c, g, n, o, h, p, q, r, s, e, f int32
	var t, u, v, w, x, y, z, A, B, C int32
	_ = B
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if c == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4371(m, h, 8410174, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[171]))
	if n == o {
		goto a
	}
	goto g
e:
	m.StepsLeft = b - 1
	r = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	e = 0
	f = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if uint32(t) <= uint32(f) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+288))
	v = *(*int32)(unsafe.Add(a, uint32(u+e)))
	m.StepsLeft = b - 1
	Fn5277(m, v, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+288))
	z = *(*int32)(unsafe.Add(a, uint32(y+e)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	B = Fn4437(m, x, A, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = e + 4
	f = f + 1
	goto h
}
func Fn5468(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn4406(m)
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
	Fn722(m, l1, d)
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
	Fn659(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4371(m, h, 8410174, h)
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
	n = *(*int32)(unsafe.Add(a, _consts[171]))
	if l == n {
		goto b
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	goto h
}
func Fn5470(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn4406(m)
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
	Fn722(m, l1, d)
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
	Fn659(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4371(m, h, 8410174, h)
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
	n = *(*int32)(unsafe.Add(a, _consts[171]))
	if l == n {
		goto b
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	m.StepsLeft = b
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	goto h
}
func Fn5477(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, k, p, G, H, q, I, J, r, c, K, h, L, i int32
	var N, s, j, O, l, d, t, u, v, w, n, x, y, z, o, A int32
	var B, P, f, e, g, Q, C, R int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(F-16)))
	if k == 0 {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if J != 1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+324))
	if r == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if c&3 == 0 {
		d = c
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if K == 0 {
		goto h
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if L == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if N == 0 {
		f = i
		goto b
	}
	s = 3
	j = c + s
	if j&s == 0 {
		d = j
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if O == 0 {
		f = j
		goto b
	}
	l = c + 4
	if l&3 != 0 {
		f = l
		goto b
	}
	d = l
a:
	t = d - 5
	u = d - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	w = t + v
	n = u + v
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = n
		goto i
	}
	z = w
	o = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if P != 0 {
		z = B
		o = o + A
		goto j
	}
	f = B
b:
	e = f - c
k:
	m.StepsLeft = b - 1
	g = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	C = g + 16
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(e+C))) = uint8(R)
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b
	return
g:
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p != 0 {
		goto n
	}
o:
	q = 0
	m.StepsLeft = b - 1
	Fn4371(m, q, 8410174, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	m.StepsLeft = b
	return
n:
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[171]))
	if G == H {
		goto e
	}
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
h:
	e = 0
	goto k
l:
	base.MemoryCopy(m, C, c, e)
	goto m
}
func Fn5479(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, h, i, s, t, j, u, k, e, v, f, l, n, w int32
	var g, c, d, x, o, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = k + 16
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = v
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto e
	}
	l = f - 1
	n = l + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w != 92 {
		f = l
		goto d
	}
	g = n
f:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	z = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4371(m, j, 8410174, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[171]))
	if s == t {
		goto h
	}
	goto j
e:
	g = 0
	goto f
g:
	c = g - e
	m.StepsLeft = b - 1
	d = Fn4873(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(y)
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, o, e, c)
	goto l
}
func Fn5485(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, f, l, n, g, o, h, c, p, q, d, r, s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if e == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if r&64 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn4371(m, g, 8410174, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[171]))
	if l == n {
		goto e
	}
	goto h
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p&64 == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5546(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, o, p, F, G, q, H, c, I, h, J, i, K, r int32
	var j, L, k, d, s, t, u, v, l, w, x, y, n, z, A, N int32
	var f, e, g, O, B, P, Q int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if o == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Q = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
g:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p != 0 {
		goto h
	}
i:
	q = 0
	m.StepsLeft = b - 1
	Fn4371(m, q, 8410174, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = b
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = *(*int32)(unsafe.Add(a, _consts[171]))
	if F == G {
		goto g
	}
	goto i
f:
	if c&3 == 0 {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I == 0 {
		goto j
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if J == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		f = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
a:
	s = d - 5
	t = d - 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	l = t + u
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = l
		goto k
	}
	y = v
	n = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != 0 {
		y = A
		n = n + z
		goto l
	}
	f = A
b:
	e = f - c
m:
	m.StepsLeft = b - 1
	g = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if e != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(P)
	m.StepsLeft = b
	return
j:
	e = 0
	goto m
n:
	base.MemoryCopy(m, B, c, e)
	goto o
}
func Fn5547(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, o, p, F, G, q, H, c, I, h, J, i, K, r int32
	var j, L, k, d, s, t, u, v, l, w, x, y, n, z, A, N int32
	var f, e, g, O, B, P, Q int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if o == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Q = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
g:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p != 0 {
		goto h
	}
i:
	q = 0
	m.StepsLeft = b - 1
	Fn4371(m, q, 8410174, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = b
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = *(*int32)(unsafe.Add(a, _consts[171]))
	if F == G {
		goto g
	}
	goto i
f:
	if c&3 == 0 {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I == 0 {
		goto j
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if J == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		f = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
a:
	s = d - 5
	t = d - 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	l = t + u
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = l
		goto k
	}
	y = v
	n = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != 0 {
		y = A
		n = n + z
		goto l
	}
	f = A
b:
	e = f - c
m:
	m.StepsLeft = b - 1
	g = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if e != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(P)
	m.StepsLeft = b
	return
j:
	e = 0
	goto m
n:
	base.MemoryCopy(m, B, c, e)
	goto o
}
func Fn5548(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, o, p, F, G, q, H, c, I, h, J, i, K, r int32
	var j, L, k, d, s, t, u, v, l, w, x, y, n, z, A, N int32
	var f, e, g, O, B, P, Q int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if o == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Q = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
g:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p != 0 {
		goto h
	}
i:
	q = 0
	m.StepsLeft = b - 1
	Fn4371(m, q, 8410174, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = b
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = *(*int32)(unsafe.Add(a, _consts[171]))
	if F == G {
		goto g
	}
	goto i
f:
	if c&3 == 0 {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I == 0 {
		goto j
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if J == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		f = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
a:
	s = d - 5
	t = d - 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	l = t + u
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = l
		goto k
	}
	y = v
	n = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != 0 {
		y = A
		n = n + z
		goto l
	}
	f = A
b:
	e = f - c
m:
	m.StepsLeft = b - 1
	g = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if e != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(P)
	m.StepsLeft = b
	return
j:
	e = 0
	goto m
n:
	base.MemoryCopy(m, B, c, e)
	goto o
}
func Fn5549(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, o, p, F, G, q, H, c, I, h, J, i, K, r int32
	var j, L, k, d, s, t, u, v, l, w, x, y, n, z, A, N int32
	var f, e, g, O, B, P, Q int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if o == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Q = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
g:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p != 0 {
		goto h
	}
i:
	q = 0
	m.StepsLeft = b - 1
	Fn4371(m, q, 8410174, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = b
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = *(*int32)(unsafe.Add(a, _consts[171]))
	if F == G {
		goto g
	}
	goto i
f:
	if c&3 == 0 {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I == 0 {
		goto j
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if J == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		f = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
a:
	s = d - 5
	t = d - 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	l = t + u
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = l
		goto k
	}
	y = v
	n = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != 0 {
		y = A
		n = n + z
		goto l
	}
	f = A
b:
	e = f - c
m:
	m.StepsLeft = b - 1
	g = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if e != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(P)
	m.StepsLeft = b
	return
j:
	e = 0
	goto m
n:
	base.MemoryCopy(m, B, c, e)
	goto o
}
func Fn5557(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, h, i, s, t, j, u, v, k, e, w, f, l, n int32
	var x, g, c, d, y, o, z, A int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	e = k + 16
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = w
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto e
	}
	l = f - 1
	n = l + e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x != 92 {
		f = l
		goto d
	}
	g = n
f:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	A = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4371(m, j, 8410174, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[171]))
	if s == t {
		goto h
	}
	goto j
e:
	g = 0
	goto f
g:
	c = g - e
	m.StepsLeft = b - 1
	d = Fn4873(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(z)
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, o, e, c)
	goto l
}
func Fn5569(m *base.Module, l0 int32, l1 int32) {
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
	Fn5337(m, c, l1, 0)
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
	Fn659(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4371(m, h, 8410174, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[171]))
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
func Fn5572(m *base.Module, l0 int32, l1 int32) {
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
	Fn4551(m, l1)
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
	Fn659(m)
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
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if f != 0 {
		goto j
	}
k:
	g = 0
	m.StepsLeft = b - 1
	Fn4371(m, g, 8410174, g)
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
	p = *(*int32)(unsafe.Add(a, _consts[171]))
	if o == p {
		goto a
	}
	goto k
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	t = Fn3103(m, c, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[4]))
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
func Fn5582(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, h, i, s, t, j, u, k, e, v, f, l, n, w int32
	var g, c, d, x, o, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = k + 16
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = v
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto e
	}
	l = f - 1
	n = l + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w != 92 {
		f = l
		goto d
	}
	g = n
f:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	z = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4371(m, j, 8410174, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[171]))
	if s == t {
		goto h
	}
	goto j
e:
	g = 0
	goto f
g:
	c = g - e
	m.StepsLeft = b - 1
	d = Fn4873(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(y)
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, o, e, c)
	goto l
}
func Fn5594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aa = Fn6380(m, f+16, l1+16, C)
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
	G = *(*int32)(unsafe.Add(a, _consts[6]))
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
	af = *(*int32)(unsafe.Add(a, _consts[171]))
	m.StepsLeft = b - 1
	ag = Fn519(m, af, 0, 8526679, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	S = 11295328
q:
	m.G0 = d + 16
	m.StepsLeft = b
	return S
a:
	m.StepsLeft = b - 1
	ai = Fn4309(m, l0, l1, l2, l3)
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
	V = Fn4386(m, l1)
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
func Fn5652(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, c, B, C, D, r, s, E, F, t, G, j, d, k, H int32
	var u, f, l, I, J, g, n, K, L, h, v, e, w, x, N, y int32
	var o, O, P, z, Q, A, p int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = i - 56
	m.StepsLeft = b - 1
	c = Fn5601(m, q)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto f
	}
	r = i - 36
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto g
	}
	t = s
h:
	G = *(*int32)(unsafe.Add(a, _consts[173]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(G+t*12+4)))
	if uint32(d) < uint32(j) {
		goto i
	}
	k = d
j:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = H & 4
	if u != 0 {
		goto k
	}
	g = d
	n = d*24 + 8
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == k {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+n))))
	if L != 0 {
		h = g
		goto d
	}
	g = g + 1
	n = n + 24
	goto l
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn659(m)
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
	Fn5615(m, c, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	t = F
	goto h
c:
	if e == 0 {
		goto m
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w == 12 {
		goto n
	}
	y = e
	o = w
o:
	if o == 10 {
		goto p
	}
	z = o
q:
	switch z - 7 {
	case 0:
		p = 3
		goto e
	case 1:
		goto r
	default:
	}
	p = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	m.StepsLeft = b
	return
i:
	k = j
	goto j
b:
	e = 0
	goto c
d:
	if uint32(j) <= uint32(h) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != 0 {
		goto s
	}
	e = v + h*24
	goto c
k:
	f = d
	l = d<<4 | 8
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == k {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+l))))
	if J != 0 {
		h = f
		goto d
	}
	f = f + 1
	l = l + 16
	goto t
s:
	e = v + h<<4
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
n:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	y = x
	o = N
	goto o
p:
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	z = P
	goto q
r:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i-32))))
	if Q&4 != 0 {
		goto u
	}
	A = 3
v:
	p = A
	goto e
u:
	A = 2
	goto v
}
func Fn5696(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, f, p, g, d, h, q, i, r, e, s int32
	var t, u int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn698(m, l, 8531694, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 6 <= uint32(f) {
		goto d
	}
	g = k - 32
	d = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	i = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	if h&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 == 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g+u<<2))) = e
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn668(m, 1, 8406163, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	goto g
}
func Fn5714(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, i, j, k, l, n, o, c, f, p, g, q, r, s int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+64))
	e = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if e == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if j != 0 {
		goto e
	}
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if o&-2 != 2 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c != 0 {
		goto i
	}
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if r == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4547(m, l0+88)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn4547(m, l0+32)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn4547(m, l0+48)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto h
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto j
k:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn5760(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, j, c, k, f, l, n, o, p, q, r, s, e, t int32
	var g, u int32
	_ = r
	h = m.G0
	d = h - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if k == -1 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c-39))))
	if n&1 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c-16)))
	t = *(*int32)(unsafe.Add(a, uint32(c-12)))
	g = *(*int32)(unsafe.Add(a, uint32(c-8)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if g&65280 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	f = 0
	m.StepsLeft = b - 1
	Fn4371(m, f, 8508962, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	q = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	r = Fn519(m, q, 0, 8568060, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5778(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, d, g, q, h, r, s, t, u, i, v, w, c, x int32
	var e, y, j, z, A, f, k, B, C, D, E, l int32
	m.StepsLeft = b - 1
	Fn5714(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == d {
		goto b
	}
	m.StepsLeft = b - 1
	Fn97(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r = *(*int32)(unsafe.Add(a, uint32(h)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	l = -1
d:
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	v = *(*int32)(unsafe.Add(a, uint32(i)+64))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	c = m.T0[w].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if j&65280 != 0 {
		goto e
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	k = 0
	B = *(*int32)(unsafe.Add(a, uint32(f)+256))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, f, c, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C
	m.StepsLeft = b - 1
	Fn5712(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = k
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	goto f
}
func Fn5785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, c, i, j, k, e, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d)+256))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, l0, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	if j == 0 {
		goto d
	}
	if c != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	Fn97(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	if C != 0 {
		goto e
	}
	f = 0
f:
	m.StepsLeft = b
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)+64))
	e = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if e != 0 {
		goto g
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+64))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 2 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = w + 1
	x = *(*int32)(unsafe.Add(a, uint32(c)+64))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	if A == 0 {
		goto c
	}
	goto a
g:
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	if n != 0 {
		goto a
	}
	goto c
e:
	f = -1
	goto f
}
func Fn5791(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, d, h, i, j, k, l, n, o, p, q int32
	var e int64
	f = m.G0
	a = f - 112
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 24 | 4
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	d = a + 32
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 0
	h = *(*int32)(unsafe.Add(b, _consts[175]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 108
	m.StepsLeft = c - 1
	i = Fn698(m, g, 8577946, a)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	n = Fn5785(m, l, 3405, a+24)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn697(m, d)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	q = *(*int32)(unsafe.Add(b, uint32(a)+24))
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
b:
	m.G0 = a + 112
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn697(m, d)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5818(m *base.Module, l0 int32, l1 int32) {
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
	Fn5815(m, c-4168)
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
	Fn659(m)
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
	Fn4371(m, g, 8500381, g)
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
	Fn4827(m, d)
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
	Fn6405(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn5832(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, h, D, c, E, i, F, j, G, q, k, H, n, d, r int32
	var s, t, u, o, v, w, x, p, y, z, I, f, e, g, J, A int32
	var K, L, N, l, O, P int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(h-4144)))
	if D&3840 == 256 {
		goto e
	}
	m.StepsLeft = b - 1
	L = Fn5831(m, h-4168)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != -1 {
		goto f
	}
g:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
e:
	c = h - 4104
	if c&3 == 0 {
		d = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if E == 0 {
		goto h
	}
	i = c + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if F == 0 {
		f = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if G == 0 {
		f = j
		goto b
	}
	q = 3
	k = c + q
	if k&q == 0 {
		d = k
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H == 0 {
		f = k
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		f = n
		goto b
	}
	d = n
a:
	r = d - 5
	s = d - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	u = r + t
	o = s + t
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = o
		goto i
	}
	x = u
	p = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = x + y
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if I != 0 {
		x = z
		p = p + y
		goto j
	}
	f = z
b:
	e = f - c
k:
	m.StepsLeft = b - 1
	g = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	A = g + 16
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(e+A))) = uint8(K)
	m.StepsLeft = b
	return
h:
	e = 0
	goto k
l:
	base.MemoryCopy(m, A, c, e)
	goto m
f:
	l = *(*int32)(unsafe.Add(a, uint32(h-4152)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if O&64 == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5871(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, D, E, p, c, q, F, G, H, i, I, j, J, r, k int32
	var K, l, e, s, t, u, v, n, w, x, y, o, z, A, L, g int32
	var f, h, N, B, O int32
	C = m.G0
	d = C - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = p - 4104
	q = *(*int32)(unsafe.Add(a, uint32(p-4124)))
	if q != 0 {
		goto f
	}
	if c&3 == 0 {
		e = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if H == 0 {
		goto g
	}
	i = c + 1
	if i&3 == 0 {
		e = i
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if I == 0 {
		g = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		e = j
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if J == 0 {
		g = j
		goto b
	}
	r = 3
	k = c + r
	if k&r == 0 {
		e = k
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if K == 0 {
		g = k
		goto b
	}
	l = c + 4
	if l&3 != 0 {
		g = l
		goto b
	}
	e = l
a:
	s = e - 5
	t = e - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	n = t + u
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = n
		goto h
	}
	y = v
	o = n
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if L != 0 {
		y = A
		o = o + z
		goto i
	}
	g = A
b:
	f = g - c
j:
	m.StepsLeft = b - 1
	h = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	B = h + 16
	if f != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(f+B))) = uint8(O)
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto d
	}
c:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = b - 1
	F = Fn4348(m, 0, 8429090, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto d
g:
	f = 0
	goto j
k:
	base.MemoryCopy(m, B, c, f)
	goto l
}
func Fn5908(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, d, j, k, l, n, f, o, g, p, q, r, h, s int32
	var t, u, v, w, x int32
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	m.StepsLeft = b - 1
	k = Fn698(m, j, 8566927, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d-4128)))
	if n == 0 {
		goto c
	}
	g = 0
	m.StepsLeft = b - 1
	p = Fn5898(m, d-4168, g, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d-4096)))
	h = 16
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	v = Fn1519(m, r+h, s+h, t, u, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -3 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6507(m, 8572085)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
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
	Fn4371(m, f, 8500381, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5912(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, k, l, n, e, f, g, o, p, q, h, r, s, t int32
	var u, v, w, x, y, z, A, i int32
	_ = v
	j = m.G0
	c = j - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 28
	m.StepsLeft = a - 1
	l = Fn698(m, k, 8465502, c+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	e = d - 4128
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if p < 0 {
		goto d
	}
	h = 0
	m.StepsLeft = a - 1
	r = Fn3032(m, f, 10, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(e)))
	y = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	z = Fn3046(m, x, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto f
	}
	i = 3
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	g = 0
	m.StepsLeft = a - 1
	Fn4371(m, g, 8500381, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn668(m, 1, 8564229, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	t = *(*int32)(unsafe.Add(b, uint32(d-4152)))
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	u = *(*int32)(unsafe.Add(b, _consts[176]))
	m.StepsLeft = a - 1
	v = Fn519(m, u, 0, 8531043, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	i = 2
	goto g
}
func Fn5944(m *base.Module, l0 int32, l1 int32) {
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
	ac = *(*int32)(unsafe.Add(b, _consts[177]))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = ac
	*(*int32)(unsafe.Add(b, uint32(d))) = d + 12
	m.StepsLeft = a - 1
	ad = Fn698(m, ab, 8535708, d)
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
	as = Fn5939(m, i, ar)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto h
	}
	if as != -1 {
		goto d
	}
	au = *(*int32)(unsafe.Add(b, _consts[4]))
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
func Fn5969(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, V, K, c, j, L, k, W, v, l, X, Y, w, n, Z, aa int32
	var o, x, e, y, ab, N, p, z, ac, ad, q, A, ae, af, r, O int32
	var s, ag, B, ah, d, ai, P, aj, ak, i, al, am, Q, an, ao, ap int32
	var f, g, C, aq, R, t, D, ar, as, u, E, at, au, h, F, G int32
	var S, av, aw, H, I, T, ax, ay, J int32
	U = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if U != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = K + -64
	j = K - 16
	L = 0
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if W&4 != 0 {
		goto o
	}
	w = 8
	n = L
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == k {
		o = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z+w))))
	if aa != 0 {
		goto q
	}
	w = w + 24
	n = n + 1
	goto p
b:
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(e) < uint32(x) {
		goto r
	}
	y = e
s:
	ab = *(*int32)(unsafe.Add(b, uint32(c)+8))
	N = ab & 4
	if N != 0 {
		goto t
	}
	q = e
	A = e*24 + 8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == y {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(ae+A))))
	if af != 0 {
		r = q
		goto h
	}
	q = q + 1
	A = A + 24
	goto u
a:
	*(*int32)(unsafe.Add(b, uint32(j))) = o
	goto g
o:
	v = 8
	l = L
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == k {
		o = k
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X+v))))
	if Y == 0 {
		v = v + 16
		l = l + 1
		goto v
	}
	o = l
	goto a
q:
	o = n
	goto a
e:
	if s != 0 {
		goto w
	}
	B = 0
x:
	if B == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, _consts[4]))
	if ah != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(B)))
	ai = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = ai + 1
	P = *(*int32)(unsafe.Add(b, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(b, uint32(P)+244))
	ak = *(*int32)(unsafe.Add(b, uint32(aj)+20))
	i = 0
	m.StepsLeft = a - 1
	Fn3107(m, ak, d, P, i, i, i, i, i)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(d)))
	Q = am - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = Q
	if Q == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if ao&-1008 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4530(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
i:
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	g = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(g) < uint32(f) {
		goto z
	}
	C = g
A:
	aq = *(*int32)(unsafe.Add(b, uint32(c)+8))
	R = aq & 4
	if R != 0 {
		goto B
	}
	u = g
	E = g*24 + 8
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == C {
		goto f
	}
	at = *(*int32)(unsafe.Add(b, uint32(c)+16))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(at+E))))
	if au != 0 {
		h = u
		goto j
	}
	u = u + 1
	E = E + 24
	goto C
r:
	y = x
	goto s
d:
	s = 0
	goto e
h:
	if uint32(x) <= uint32(r) {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if N != 0 {
		goto D
	}
	s = O + r*24
	goto e
t:
	p = e
	z = e<<4 | 8
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == y {
		goto d
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac+z))))
	if ad != 0 {
		r = p
		goto h
	}
	p = p + 1
	z = z + 16
	goto E
D:
	s = O + r<<4
	goto e
w:
	ag = *(*int32)(unsafe.Add(b, uint32(s)))
	B = ag
	goto x
y:
	m.StepsLeft = a - 1
	Fn4270(m, d)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	goto i
k:
	goto g
z:
	C = f
	goto A
f:
	goto k
j:
	if uint32(f) <= uint32(h) {
		goto f
	}
	if R != 0 {
		goto F
	}
	H = h
	I = h*24 + 32
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H == f-1 {
		goto l
	}
	T = H + 1
	ax = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(ax+I))))
	if ay == 0 {
		H = T
		I = I + 24
		goto G
	}
	J = T
m:
	*(*int32)(unsafe.Add(b, uint32(j))) = J
	goto k
B:
	t = g
	D = g<<4 | 8
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == C {
		goto f
	}
	ar = *(*int32)(unsafe.Add(b, uint32(c)+16))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar+D))))
	if as != 0 {
		h = t
		goto j
	}
	t = t + 1
	D = D + 16
	goto H
l:
	J = f
	goto m
F:
	F = h
	G = h<<4 + 24
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == f-1 {
		goto l
	}
	S = F + 1
	av = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(av+G))))
	if aw == 0 {
		F = S
		G = G + 16
		goto I
	}
	J = S
	goto m
}
func Fn5970(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, V, K, c, j, L, k, W, v, l, X, Y, w, n, Z, aa int32
	var o, x, e, y, ab, N, p, z, ac, ad, q, A, ae, af, r, O int32
	var s, ag, B, ah, d, ai, P, aj, ak, i, al, am, Q, an, ao, ap int32
	var f, g, C, aq, R, t, D, ar, as, u, E, at, au, h, F, G int32
	var S, av, aw, H, I, T, ax, ay, J int32
	U = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if U != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = K + -64
	j = K - 16
	L = 0
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if W&4 != 0 {
		goto o
	}
	w = 8
	n = L
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == k {
		o = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z+w))))
	if aa != 0 {
		goto q
	}
	w = w + 24
	n = n + 1
	goto p
b:
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(e) < uint32(x) {
		goto r
	}
	y = e
s:
	ab = *(*int32)(unsafe.Add(b, uint32(c)+8))
	N = ab & 4
	if N != 0 {
		goto t
	}
	q = e
	A = e*24 + 8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == y {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(ae+A))))
	if af != 0 {
		r = q
		goto h
	}
	q = q + 1
	A = A + 24
	goto u
a:
	*(*int32)(unsafe.Add(b, uint32(j))) = o
	goto g
o:
	v = 8
	l = L
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == k {
		o = k
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X+v))))
	if Y == 0 {
		v = v + 16
		l = l + 1
		goto v
	}
	o = l
	goto a
q:
	o = n
	goto a
e:
	if s != 0 {
		goto w
	}
	B = 0
x:
	if B == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, _consts[4]))
	if ah != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(B)))
	ai = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = ai + 1
	P = *(*int32)(unsafe.Add(b, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(b, uint32(P)+244))
	ak = *(*int32)(unsafe.Add(b, uint32(aj)+16))
	i = 0
	m.StepsLeft = a - 1
	Fn3107(m, ak, d, P, i, i, i, i, i)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(d)))
	Q = am - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = Q
	if Q == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if ao&-1008 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4530(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
i:
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	g = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(g) < uint32(f) {
		goto z
	}
	C = g
A:
	aq = *(*int32)(unsafe.Add(b, uint32(c)+8))
	R = aq & 4
	if R != 0 {
		goto B
	}
	u = g
	E = g*24 + 8
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == C {
		goto f
	}
	at = *(*int32)(unsafe.Add(b, uint32(c)+16))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(at+E))))
	if au != 0 {
		h = u
		goto j
	}
	u = u + 1
	E = E + 24
	goto C
r:
	y = x
	goto s
d:
	s = 0
	goto e
h:
	if uint32(x) <= uint32(r) {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if N != 0 {
		goto D
	}
	s = O + r*24
	goto e
t:
	p = e
	z = e<<4 | 8
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == y {
		goto d
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac+z))))
	if ad != 0 {
		r = p
		goto h
	}
	p = p + 1
	z = z + 16
	goto E
D:
	s = O + r<<4
	goto e
w:
	ag = *(*int32)(unsafe.Add(b, uint32(s)))
	B = ag
	goto x
y:
	m.StepsLeft = a - 1
	Fn4270(m, d)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	goto i
k:
	goto g
z:
	C = f
	goto A
f:
	goto k
j:
	if uint32(f) <= uint32(h) {
		goto f
	}
	if R != 0 {
		goto F
	}
	H = h
	I = h*24 + 32
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H == f-1 {
		goto l
	}
	T = H + 1
	ax = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(ax+I))))
	if ay == 0 {
		H = T
		I = I + 24
		goto G
	}
	J = T
m:
	*(*int32)(unsafe.Add(b, uint32(j))) = J
	goto k
B:
	t = g
	D = g<<4 | 8
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == C {
		goto f
	}
	ar = *(*int32)(unsafe.Add(b, uint32(c)+16))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar+D))))
	if as != 0 {
		h = t
		goto j
	}
	t = t + 1
	D = D + 16
	goto H
l:
	J = f
	goto m
F:
	F = h
	G = h<<4 + 24
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == f-1 {
		goto l
	}
	S = F + 1
	av = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(av+G))))
	if aw == 0 {
		F = S
		G = G + 16
		goto I
	}
	J = S
	goto m
}
func Fn5982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, c, z, d, A, B, C, j, D, k, E, l, n int32
	var e, F, G, f, H, o, I, J, p, h, q, r, s, K, i, t int32
	var L, g, N, u int32
	var O int64
	_ = I
	if l1 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 8 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0-12))))
	if w&1 == 0 {
		goto g
	}
c:
	m.StepsLeft = b - 1
	x = Fn4313(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	m.StepsLeft = b
	return x
g:
	c = l0 + -64
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A&4 != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = k + (E|d)<<2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == -1 {
		goto a
	}
	e = n + k
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if d == F {
		goto j
	}
k:
	l = e + 12
	goto i
d:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return u
l:
	if f == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	h = p + 8
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if q&65280 == 0 {
		g = h
		goto f
	}
	if q&255 == 10 {
		goto n
	}
	i = h
o:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
	g = i
f:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l3))) = O
	u = l3
	goto e
b:
	goto l
a:
	f = 0
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(B) <= uint32(d) {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = C + d<<4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if D != 0 {
		f = j
		goto b
	}
	goto a
j:
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if G == 0 {
		f = e
		goto b
	}
	goto k
m:
	if l2 == 3 {
		u = 11295328
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[178]))
	o = 0
	m.StepsLeft = b - 1
	I = Fn519(m, H, o, 8497171, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = r + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if K == 0 {
		g = s
		goto f
	}
	i = s
	goto o
}
func Fn5990(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, l, n, o, p, e, f, b, q, i, g, r, j, s, t int32
	var h, u int32
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	n = Fn698(m, l, 8389056, d)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(p-24)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	b = Fn4850(m)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if j&65280 != 0 {
		goto d
	}
	h = i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u + 1
	goto c
d:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	h = t
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	goto g
}
func Fn6008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, e, j, k, g, l, n, f, o, p, q, r, s, h int32
	var t int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	if l3&2 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f != 0 {
		goto e
	}
f:
	if l3&1 != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
b:
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	if h != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e != 0 {
		goto h
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - g
	if l3&g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5992(m, l2, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
h:
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j + 1
	goto i
a:
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o + 1
	goto f
g:
	m.StepsLeft = b - 1
	Fn5994(m, l2, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6125(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn698(m, k, 8519168, c)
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
	Fn666(m, 1, 34, d)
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
	u = Fn4406(m)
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
	Fn6127(m, w, x)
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
	f = Fn6126(m, p, q)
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
func Fn6171(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, N, O, P, f, g, h, i, ax, ay, Q, R, j, az, k, S int32
	var T, l, n, o, p, aA, aB, U, V, q, aC, r, W, X, s, t int32
	var u, v, aD, aE, Y, Z, w, aF, aa, ab, ac, x, y, z, A, aG int32
	var aH, ad, ae, B, aI, af, ag, C, D, E, F, aJ, aK, ah, ai, G int32
	var H, e, I, aj, ak, al, aL, am, an, ao, ap, aq, J, ar, as, at int32
	var au, aM, av, K, L, aw, c int32
	d = 1
	if l0 == 0 {
		c = d
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if N == 2 {
		goto i
	}
	k = N
j:
	if k == 3 {
		goto k
	}
	r = k
l:
	if r == 4 {
		goto m
	}
	aa = r
n:
	if aa != 6 {
		goto b
	}
	ab = l0 + 16
	ac = 8433092
	if ab == ac {
		goto o
	}
	x = ab
	y = ac
	z = 6
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z == 0 {
		goto q
	}
	A = 1
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(aH)+uint32(_consts[24]))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(aG)+uint32(_consts[24]))))
	if ad == ae {
		x = x + A
		y = y + A
		z = z - A
		goto p
	}
	B = ad - ae
c:
	if B == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aI != 6 {
		goto b
	}
	af = l0 + 16
	ag = 8399116
	if af == ag {
		goto s
	}
	C = af
	D = ag
	E = 6
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == 0 {
		goto u
	}
	F = 1
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(aK)+uint32(_consts[24]))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(aJ)+uint32(_consts[24]))))
	if ah == ai {
		C = C + F
		D = D + F
		E = E - F
		goto t
	}
	G = ah - ai
d:
	if G == 0 {
		c = d
		goto a
	}
b:
	H = l0 + 16
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = H + 1
	I = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	aj = I & 255
	if base.B2i32(aj == 32)|base.B2i32(4294967290 < uint32(I-14)) != 0 {
		H = e
		goto v
	}
	ak = 1
	switch aj - 43 {
	case 0:
		al = ak
		goto e
	default:
	case 2:
		goto w
	}
	am = e - 1
	an = I
	ao = ak
x:
	ap = 0
	aq = an - 48
	if uint32(aq) <= 9 {
		goto y
	}
	K = ap
z:
	if ao != 0 {
		goto A
	}
	L = K
B:
	if 2 < uint32(L&255) {
		goto C
	}
	aw = L
D:
	c = aw
a:
	m.StepsLeft = a
	return c & 255
i:
	O = l0 + 16
	P = 8454707
	if O == P {
		goto E
	}
	f = O
	g = P
	h = 2
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto G
	}
	i = 1
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(ay)+uint32(_consts[24]))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(ax)+uint32(_consts[24]))))
	if Q == R {
		f = f + i
		g = g + i
		h = h - i
		goto F
	}
	j = Q - R
f:
	if j == 0 {
		c = d
		goto a
	}
	az = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = az
	goto j
E:
	j = 0
	goto f
G:
	j = 0
	goto f
k:
	S = l0 + 16
	T = 8423622
	if S == T {
		goto H
	}
	l = S
	n = T
	o = 3
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto J
	}
	p = 1
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(aB)+uint32(_consts[24]))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(aA)+uint32(_consts[24]))))
	if U == V {
		l = l + p
		n = n + p
		o = o - p
		goto I
	}
	q = U - V
g:
	if q == 0 {
		c = d
		goto a
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	r = aC
	goto l
H:
	q = 0
	goto g
J:
	q = 0
	goto g
m:
	W = l0 + 16
	X = 8477279
	if W == X {
		goto K
	}
	s = W
	t = X
	u = 4
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == 0 {
		goto M
	}
	v = 1
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(aE)+uint32(_consts[24]))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(aD)+uint32(_consts[24]))))
	if Y == Z {
		s = s + v
		t = t + v
		u = u - v
		goto L
	}
	w = Y - Z
h:
	if w == 0 {
		c = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aa = aF
	goto n
K:
	w = 0
	goto h
M:
	w = 0
	goto h
o:
	B = 0
	goto c
q:
	B = 0
	goto c
r:
	c = 2
	goto a
s:
	G = 0
	goto d
u:
	G = 0
	goto d
e:
	aL = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	am = e
	an = aL
	ao = al
	goto x
w:
	al = 0
	goto e
y:
	J = am + 1
	ar = aq
	as = ap
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = 10
	au = as*at - ar
	aM = int32(*(*int8)(unsafe.Add(b, uint32(J))))
	av = aM - 48
	if uint32(av) < uint32(at) {
		J = J + 1
		ar = av
		as = au
		goto N
	}
	K = au
	goto z
A:
	L = 0 - K
	goto B
C:
	aw = 1
	goto D
}
func Fn6189(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, e, i, y, z, S, T, U, V, W, X, j, k, A, p, Y int32
	var q, B, r, s, Z, C, aa, D, f, c, ab, ac, l, ad, n, ae int32
	var E, o, af, t, d, F, G, H, I, u, J, K, L, v, N, O int32
	var ag, g, w, P, ah, Q, ai, aj, ak, al, h, R int32
	x = *(*int32)(unsafe.Add(b, _consts[179]))
	if x == 0 {
		goto h
	}
	R = x
i:
	m.StepsLeft = a
	return R
h:
	e = *(*int32)(unsafe.Add(b, _consts[180]))
	if e == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if 2 <= uint32(i) {
		goto j
	}
	if i == 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(e+16))))
	if V == 47 {
		goto d
	}
k:
	m.StepsLeft = a - 1
	W = Fn4882(m, e+16, i)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	h = W
f:
	*(*int32)(unsafe.Add(b, _consts[179])) = h
	R = h
	goto i
d:
	j = 8533624
	k = 0
	m.StepsLeft = a - 1
	Fn6246(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn6385(m, j, 61)
	b = m.M
	a = m.StepsLeft
	if j == A {
		goto l
	}
	p = A - j
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[181]))))
	if Y != 0 {
		f = k
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[182]))
	if q == 0 {
		f = k
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(q)))
	if B == 0 {
		f = k
		goto a
	}
	r = B
	s = q + 4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Z = Fn6395(m, j, r, p)
	b = m.M
	a = m.StepsLeft
	if Z == 0 {
		goto n
	}
o:
	D = *(*int32)(unsafe.Add(b, uint32(s)))
	if D != 0 {
		r = D
		s = s + 4
		goto m
	}
	f = k
a:
	c = f
p:
	if c == 0 {
		goto g
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ab == 0 {
		goto g
	}
	if c&3 == 0 {
		d = c
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ac == 0 {
		goto q
	}
	l = c + 1
	if l&3 == 0 {
		d = l
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ad == 0 {
		g = l
		goto c
	}
	n = c + 2
	if n&3 == 0 {
		d = n
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ae == 0 {
		g = n
		goto c
	}
	E = 3
	o = c + E
	if o&E == 0 {
		d = o
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if af == 0 {
		g = o
		goto c
	}
	t = c + 4
	if t&3 != 0 {
		g = t
		goto c
	}
	d = t
b:
	F = d - 5
	G = d - 4
r:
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
		goto r
	}
	L = I
	v = u
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 1
	O = L + N
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if ag != 0 {
		L = O
		v = v + N
		goto s
	}
	g = O
c:
	w = g - c
t:
	P = w - 1
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(c+P))))
	if ah == 47 {
		goto u
	}
	Q = w
v:
	m.StepsLeft = a - 1
	ai = Fn4882(m, c, Q)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	h = ai
	goto f
j:
	y = e + 16
	z = i - 1
	S = int32(*(*uint8)(unsafe.Add(b, uint32(y+z))))
	if S != 47 {
		goto k
	}
	m.StepsLeft = a - 1
	T = Fn4882(m, y, z)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		h = T
		goto f
	}
e:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	ak = Fn4881(m, 8593637)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto e
	}
	h = ak
	goto f
l:
	c = 0
	goto p
w:
	f = C + 1
	goto a
n:
	C = r + p
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aa == 61 {
		goto w
	}
	goto o
q:
	w = 0
	goto t
u:
	Q = P
	goto v
}
func Fn6200(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn678(m, e, i)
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
	Fn661(m, l, n, 0, o, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	v = *(*int32)(unsafe.Add(b, _consts[183]))
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	d = Fn914(m, 0, w+1)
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
	z = Fn3033(m, d, c+16, y)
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
	*(*int32)(unsafe.Add(b, _consts[183])) = d
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[184])) = E
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
d:
	h = 1
	m.StepsLeft = a - 1
	Fn660(m, h, h)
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
	C = Fn3023(m, d, 3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6271(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, d, s, t, u, e, l, c, f, g, n int32
	var o, v, h, p, q, r int64
	i = 0
	o = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	v = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = v + base.I64_extend_i32_s(j-k)
	if base.B2i32(base.B2i32(o == 0) == i)&base.B2i32(o <= h) == i {
		goto b
	}
	e = j
	l = k
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = h + base.I64_extend_i32_s(l-e)
	m.StepsLeft = b
	return -1
d:
	p = h + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if q == 0 {
		g = f
		goto a
	}
	r = q - p
	if base.I64_extend_i32_s(f-c) <= r {
		g = f
		goto a
	}
	g = c + base.I32_wrap_i64(r)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = p + base.I64_extend_i32_s(n-c)
	if uint32(c) <= uint32(n) {
		goto e
	}
f:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b - 1
	d = Fn6344(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	if 0 <= d {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = t
	l = u
	goto c
g:
	m.StepsLeft = b
	return 0
e:
	*(*uint8)(unsafe.Add(a, uint32(c-1))) = uint8(d)
	goto f
}
func Fn6281(m *base.Module, l0 int32) int64 {
	j := m.StepsLeft
	a := m.M
	var z, e, b, aZ, k, l, A, Y, n, Z, B, f, C, D, aa, ab int32
	var ac, E, ad, c, a0, ae, h, i, F, G, af, ag, ah, H, ai, aj int32
	var I, J, K, L, a1, ak, al, a2, o, p, q, r, a3, am, an, a4 int32
	var d, ao, ap, aq, s, ar, a5, t, N, as, a6, u, O, at, a7, v int32
	var au, g, av, aw, P, ax, Q, ay, az, w, a8, R, aA, aB, aC, aD int32
	var aE, x, a9, aF, aG, ba, aH, S int32
	var aI, y, T, aJ, aK, U, aL, bb, bc, bd, aM, aN, aO, be, aP, aQ int64
	var aR, aS, V, aT, W, aU, aV, X, aW, aX, bf, bg, bh, bi, bj, bk int64
	var aY int64
	z = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	aZ = m.G0
	k = aZ - 16
	m.G0 = k
	aI = int64(*(*int32)(unsafe.Add(a, uint32(l0)+20)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 12 <= uint32(l) {
		goto f
	}
	B = l
	y = aI
g:
	f = k + 12
	if uint64(y-2) <= 136 {
		goto h
	}
	T = y - 100
	aJ = 400
	aK = base.I64_div_s(T, aJ)
	U = T - aK*aJ
	ad = base.I32_wrap_i64(U)
	if U < 0 {
		goto i
	}
	c = ad
j:
	if c != 0 {
		goto k
	}
	F = z
	G = 1
l:
	if f != 0 {
		H = G
		ai = F
		aj = z
		goto a
	}
	I = G
	J = F
	K = z
b:
	aL = T*31536000 + base.I64_extend_i32_s(K+(J*24+(base.I32_wrap_i64(U>>63)+base.I32_wrap_i64(aK))*97)-I)*86400 + 946771200
m:
	L = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[185])))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a1 != 0 {
		goto n
	}
	ak = L
o:
	if 1 < B {
		goto p
	}
	al = L
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	bc = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	bd = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	m.G0 = k + 16
	o = e + -16
	p = e + -12
	q = e + -52
	r = e + -8
	if o != 0 {
		goto r
	}
s:
	if p != 0 {
		goto t
	}
u:
	if q != 0 {
		goto v
	}
w:
	if r != 0 {
		goto x
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if an != a4 {
		goto z
	}
	aM = 0
A:
	if 0 <= an {
		goto B
	}
	aN = 0
C:
	aO = bd + (aL + base.I64_extend_i32_s(al) + base.I64_extend_i32_s(a2-1)*86400 + bb*3600 + bc*60) - (aN + base.I64_extend_i32_s(am))
	if o != 0 {
		goto D
	}
E:
	if p != 0 {
		goto F
	}
G:
	if q != 0 {
		goto H
	}
I:
	if r != 0 {
		goto J
	}
K:
	be = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	aP = aO + be
	d = e + -48
	ao = 0
	ap = -1
	if uint64(aP-67908586878892801) < 18310926899920143615 {
		S = ap
		goto c
	}
	aQ = aP - 951868800
	aR = 86400
	aS = base.I64_div_s(aQ, aR)
	V = aQ - aS*aR
	aT = 63
	W = V>>(uint(aT)%64) + aS
	aU = 146097
	aV = base.I64_div_s(W, aU)
	X = W - aV*aU
	aq = base.I32_wrap_i64(X)
	if X < 0 {
		goto L
	}
	s = aq
M:
	ar = 36524
	a5 = base.I32_div_u_s(s, ar)
	if uint32(s-146096) < uint32(ar) {
		goto N
	}
	t = a5
O:
	N = t*-36524 + s
	as = 1461
	a6 = base.I32_div_s(N, as)
	if uint32(N-36525) < uint32(as) {
		goto P
	}
	u = a6
Q:
	O = u*-1461 + N
	at = 365
	a7 = base.I32_div_s(O, at)
	if uint32(O-1460) < uint32(at) {
		goto R
	}
	v = a7
S:
	au = 31
	g = v*-365 + O
	if au <= g {
		goto T
	}
	az = g
	w = ao
U:
	a8 = base.B2i32(9 < uint32(w))
	aW = (X>>(uint(aT)%64)+aV)*400 + base.I64_extend_i32_s(u<<2+t*100+v) + base.I64_extend_i32_u(a8)
	if uint64(aW-2147483548) < 18446744069414584320 {
		S = ap
		goto c
	}
	R = 0
	aA = 306
	if g < aA {
		goto V
	}
	aB = g - aA
W:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aB
	aX = base.I64_rem_s(W+3, int64(7))
	aC = base.I32_wrap_i64(aX)
	if aX < 0 {
		goto X
	}
	aD = aC
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az + 1
	aE = base.I32_wrap_i64(V)
	if V < 0 {
		goto Z
	}
	x = aE
aa:
	a9 = base.I32_div_u_s(x, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_wrap_i64(aW) + 100
	aF = 60
	aG = base.I32_div_u_s(x, aF)
	ba = base.I32_rem_u_s(aG, aF)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ba
	if 9 < uint32(w) {
		goto ab
	}
	aH = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH + w
	*(*int32)(unsafe.Add(a, uint32(d))) = x - aG*60
	S = 0
c:
	if 0 <= S {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = 61
	aY = -1
ae:
	m.G0 = b - -64
	m.StepsLeft = j
	return aY
f:
	A = 12
	Y = base.I32_div_s(l, A)
	n = l - Y*A
	if n < 0 {
		goto af
	}
	Z = n
ag:
	B = Z
	y = base.I64_extend_i32_s(Y+n>>31) + aI
	goto g
af:
	Z = n + A
	goto ag
h:
	C = base.I32_wrap_i64(y)
	D = (C - 68) >> 2
	if C&3 == 0 {
		goto ah
	}
	if f == 0 {
		E = D
		goto d
	}
	ab = D
	ac = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	E = ab
d:
	aL = base.I64_extend_i32_s(C*31536000 + E*86400 + 2087447296)
	goto m
ah:
	aa = D - 1
	if f == 0 {
		E = aa
		goto d
	}
	ab = aa
	ac = 1
	goto ai
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	I = H
	J = ai
	K = aj
	goto b
aj:
	af = int32(uint32(i) >> 2)
	ag = 0
	ah = base.B2i32(i&3 == ag)
	if f == ag {
		I = ah
		J = h
		K = af
		goto b
	}
	H = ah
	ai = h
	aj = af
	goto a
i:
	c = ad + 400
	goto j
k:
	if 200 <= c {
		goto ak
	}
	a0 = base.B2i32(99 < c)
	if 99 < c {
		goto al
	}
	ae = c
am:
	h = a0
	i = ae
e:
	if i != 0 {
		goto aj
	}
	F = h
	G = 0
	goto l
ak:
	if !(300 <= uint32(c)) {
		h = 2
		i = c - 200
		goto e
	}
	h = 3
	i = c - 300
	goto e
al:
	ae = c - 100
	goto am
n:
	ak = L + 86400
	goto o
p:
	al = ak
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = 10455030
	goto y
z:
	aM = base.I64_extend_i32_s(a3 - am)
	goto A
B:
	aN = aM
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(r))) = 10455030
	goto K
L:
	s = aq + 146097
	goto M
N:
	t = 3
	goto O
P:
	u = 24
	goto Q
R:
	v = 3
	goto S
T:
	av = g
	aw = au
	P = ao
an:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	ax = P + 1
	Q = av - aw
	ay = int32(*(*int8)(unsafe.Add(a, uint32(P)+uint32(_consts[186]))))
	if ay <= Q {
		av = Q
		aw = ay
		P = ax
		goto an
	}
	az = Q
	w = ax
	goto U
V:
	aB = g + base.B2i32(v == R)&(base.B2i32(t == R)|base.B2i32(u != R)) + 59
	goto W
X:
	aD = aC + 7
	goto Y
Z:
	x = aE + 86400
	goto aa
ab:
	aH = -10
	goto ac
ad:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	aY = aO
	goto ae
}
func Fn6313(m *base.Module, l0 float64) float64 {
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
			C = Fn6311(m, l0, j)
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
func Fn6322(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, d, q, r, n, s, t, u, v, g, w, E, e, x, y, o int32
	var F, G, z, H, A int32
	var b, p, B, h, f, C, I, J, K, L, i, j, N, O, k, l int64
	D = m.G0
	d = D - 32
	m.G0 = d
	q = base.I32_wrap_i64(int64(uint64(l2) >> 48))
	r = 32767
	n = q & r
	if n == r {
		k = l1
		l = l2
		goto b
	}
	if n == 0 {
		goto d
	}
	A = 16382
	*(*int32)(unsafe.Add(a, uint32(l3))) = n - A
	k = l1
	l = l2&281474976710655 | base.I64_extend_i32_u(q&32768|A)<<48
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	m.G0 = d + 32
	m.StepsLeft = c
	return
d:
	b = 0
	p = l2 & 9223372036854775807
	B = 9223090561878065152
	if p == B {
		goto e
	}
	s = base.B2i32(uint64(B) < uint64(p))
f:
	if s != 0 {
		v = 1
		goto g
	}
	if l1|b|(p|0) == 0 {
		goto h
	}
	if 0 <= l2&b {
		goto i
	}
	if l2 == b {
		goto j
	}
	u = base.B2i32(b < l2)
k:
	if u != 0 {
		goto l
	}
	v = base.B2i32(l1^b|(l2^b) != 0)
g:
	g = v
a:
	if g == 0 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn6417(m, d, l1, l2, 0, 4645181540655955968)
	a = m.M
	c = m.StepsLeft
	w = d + 16
	h = *(*int64)(unsafe.Add(a, uint32(d)))
	f = *(*int64)(unsafe.Add(a, uint32(d)+8))
	E = m.G0
	e = E - 32
	m.G0 = e
	x = base.I32_wrap_i64(int64(uint64(f) >> 48))
	y = 32767
	o = x & y
	if o == y {
		i = h
		j = f
		goto c
	}
	if o == 0 {
		goto n
	}
	z = 16382
	*(*int32)(unsafe.Add(a, uint32(l3))) = o - z
	i = h
	j = f&281474976710655 | base.I64_extend_i32_u(x&32768|z)<<48
c:
	*(*int64)(unsafe.Add(a, uint32(w))) = i
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = j
	m.G0 = e + 32
	N = *(*int64)(unsafe.Add(a, uint32(d)+24))
	O = *(*int64)(unsafe.Add(a, uint32(d)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = H - 120
	k = O
	l = N
	goto b
e:
	s = base.B2i32(l1 != b)
	goto f
h:
	g = 0
	goto a
i:
	if l2 == b {
		goto o
	}
	t = base.B2i32(l2 < b)
p:
	if t != 0 {
		goto q
	}
	g = base.B2i32(l1^b|(l2^b) != 0)
	goto a
o:
	t = base.B2i32(uint64(l1) < uint64(b))
	goto p
q:
	g = -1
	goto a
j:
	u = base.B2i32(uint64(b) < uint64(l1))
	goto k
l:
	g = -1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	k = l1
	l = l2
	goto b
n:
	C = 0
	m.StepsLeft = c - 1
	F = Fn6410(m, h, f, C, C)
	a = m.M
	c = m.StepsLeft
	if F != 0 {
		m.StepsLeft = c - 1
		Fn6417(m, e, h, f, 0, 4645181540655955968)
		a = m.M
		c = m.StepsLeft
		I = *(*int64)(unsafe.Add(a, uint32(e)))
		J = *(*int64)(unsafe.Add(a, uint32(e)+8))
		m.StepsLeft = c - 1
		Fn6322(m, e+16, I, J, l3)
		a = m.M
		c = m.StepsLeft
		K = *(*int64)(unsafe.Add(a, uint32(e)+24))
		L = *(*int64)(unsafe.Add(a, uint32(e)+16))
		G = *(*int32)(unsafe.Add(a, uint32(l3)))
		*(*int32)(unsafe.Add(a, uint32(l3))) = G - 120
		i = L
		j = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	i = h
	j = f
	goto c
}
func Fn6332(m *base.Module, l0 float64) float64 {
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
			y = Fn6311(m, l0, j)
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
func Fn6352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, x, e, y, z, n, f, c, o, A, B, g int32
	var C, h, p, D, q, r, s, t, u, v, w, E int32
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != 0 {
		goto c
	}
	u = i
	v = 32
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E | v
	m.StepsLeft = b
	return u
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = l2 - base.B2i32(k != 0)
	if l != 0 {
		goto e
	}
	n = l2
	f = k
	c = 0
f:
	if base.B2i32(f == 0)|base.B2i32(1 < uint32(n)) != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	g = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, A, o, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g <= 0 {
		r = g
		s = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + g
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + p
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(l1+c))) = uint8(D)
	q = c + p
h:
	m.StepsLeft = b
	return q
b:
	if r != 0 {
		goto i
	}
	t = 16
j:
	u = s
	v = t
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	e = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, x, l1, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e <= 0 {
		r = e
		s = i
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = l2 - e
	f = z
	c = e
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	q = c
	goto h
i:
	t = 32
	goto j
}
func Fn6358(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn6388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var S, c, o, T, e, z, A, U, g, B, h, C, D, i, E, d int32
	var p, F, q, G, H, I, r, s, J, t, K, j, L, f, k, u int32
	var v, N, V, O, P, Q, w, x, W, y, R, l int32
	var n int64
	S = m.G0
	c = S - 32
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if o != 0 {
		goto f
	}
g:
	e = base.I32_extend8_s(o)
	z = e & 255
	if z != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	U = Fn6393(m, l0)
	b = m.M
	a = m.StepsLeft
	k = U + l0
c:
	l = k
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return l - l0
i:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(c))) = n
	u = l1 + 1
	v = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = c + int32(uint32(v)>>3)&28
	V = *(*int32)(unsafe.Add(b, uint32(N)))
	O = 1
	*(*int32)(unsafe.Add(b, uint32(N))) = int32(int64(V) | int64(O<<(uint(v)%32)))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if P != 0 {
		u = u + O
		v = P
		goto j
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if Q == 0 {
		l = l0
		goto d
	}
	w = l0
	x = Q
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = *(*int32)(unsafe.Add(b, uint32(c+int32(uint32(x)>>3)&28)))
	if int32(uint32(W)>>(uint(x)%32))&1 != 0 {
		l = w
		goto d
	}
	y = w + 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if R != 0 {
		w = y
		x = R
		goto k
	}
	l = y
	goto d
f:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if T != 0 {
		goto i
	}
	goto g
a:
	k = f
	goto c
b:
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	F = -2139062144
	if (16843008-p|p)&F != F {
		t = d
		goto e
	}
	q = d
	G = p
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G ^ z*16843009
	I = -2139062144
	if (16843008-H|H)&I != I {
		t = q
		goto e
	}
	r = q + 4
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	J = -2139062144
	if (16843008-s|s)&J == J {
		q = r
		G = s
		goto l
	}
	t = r
e:
	K = t - 1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = K + 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if L == 0 {
		f = j
		goto a
	}
	if L != e&255 {
		K = j
		goto m
	}
	f = j
	goto a
n:
	g = l0 + 1
	if g&3 == 0 {
		goto o
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(B == 0)|base.B2i32(B == e&255) != 0 {
		f = g
		goto a
	}
	h = l0 + 2
	if h&3 == 0 {
		goto p
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(C == 0)|base.B2i32(C == e&255) != 0 {
		f = h
		goto a
	}
	D = 3
	i = l0 + D
	if i&D == 0 {
		goto q
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(E == 0)|base.B2i32(E == e&255) != 0 {
		f = i
		goto a
	}
	d = l0 + 4
	goto b
h:
	if l0&3 == 0 {
		d = l0
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if A == 0 {
		goto r
	}
	if A != e&255 {
		goto n
	}
	k = l0
	goto c
r:
	k = l0
	goto c
o:
	d = g
	goto b
p:
	d = h
	goto b
q:
	d = i
	goto b
}
func Fn6393(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var v, e, w, f, x, k, g, y, h, b, l, n, o, p, i, q int32
	var r, s, j, t, u, z, d int32
	if l0&3 == 0 {
		b = l0
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if v == 0 {
		goto c
	}
	e = l0 + 1
	if e&3 == 0 {
		b = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if w == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		b = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	if x == 0 {
		d = f
		goto b
	}
	k = 3
	g = l0 + k
	if g&k == 0 {
		b = g
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if y == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	b = h
a:
	l = b - 5
	n = b - 4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(c, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto d
	}
	s = p
	j = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	z = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if z != 0 {
		s = u
		j = j + t
		goto e
	}
	d = u
b:
	m.StepsLeft = a
	return d - l0
c:
	m.StepsLeft = a
	return 0
}
func Fn6400(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6410(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var d, e, f, g, h, a int32
	var b, i, c, j int64
	d = 1
	b = l1 & 9223372036854775807
	i = 9223090561878065152
	if b == i {
		goto b
	}
	e = base.B2i32(uint64(i) < uint64(b))
c:
	if e != 0 {
		a = d
		goto a
	}
	c = l3 & 9223372036854775807
	j = 9223090561878065152
	if c == j {
		goto d
	}
	f = base.B2i32(uint64(j) < uint64(c))
e:
	if f != 0 {
		a = d
		goto a
	}
	if l0|l2|(b|c) == 0 {
		goto f
	}
	if 0 <= l1&l3 {
		goto g
	}
	if l1 == l3 {
		goto h
	}
	h = base.B2i32(l3 < l1)
i:
	if h != 0 {
		goto j
	}
	a = base.B2i32(l0^l2|(l1^l3) != 0)
a:
	return a
b:
	e = base.B2i32(l0 != 0)
	goto c
d:
	f = base.B2i32(l2 != 0)
	goto e
f:
	return 0
g:
	if l1 == l3 {
		goto k
	}
	g = base.B2i32(l1 < l3)
l:
	if g != 0 {
		goto m
	}
	return base.B2i32(l0^l2|(l1^l3) != 0)
k:
	g = base.B2i32(uint64(l0) < uint64(l2))
	goto l
m:
	return -1
h:
	h = base.B2i32(uint64(l2) < uint64(l0))
	goto i
j:
	return -1
}
func Fn6411(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	var b, e, f, a int32
	var c, g, d, h int64
	b = -1
	c = l1 & 9223372036854775807
	g = 9223090561878065152
	if c == g {
		goto b
	}
	e = base.B2i32(uint64(g) < uint64(c))
c:
	if e != 0 {
		a = b
		goto a
	}
	d = l2 & 9223372036854775807
	h = 9223090561878065152
	if base.B2i32(uint64(h) < uint64(d))&base.B2i32(d != h) != 0 {
		a = b
		goto a
	}
	if l0|(c|d) == 0 {
		goto d
	}
	if 0 <= l1&l2 {
		goto e
	}
	if l1 == l2 {
		goto f
	}
	f = base.B2i32(l2 < l1)
g:
	if f != 0 {
		a = b
		goto a
	}
	a = base.B2i32(l0|(l1^l2) != 0)
a:
	return a
b:
	e = base.B2i32(l0 != 0)
	goto c
d:
	return 0
e:
	if base.B2i32(l1 != l2)&base.B2i32(l1 < l2) != 0 {
		a = b
		goto a
	}
	return base.B2i32(l0|(l1^l2) != 0)
f:
	f = base.B2i32(l0 != 0)
	goto g
}
func Fn6414(m *base.Module, l0 int32, l1 float64) {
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
