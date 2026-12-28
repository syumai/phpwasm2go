package p113

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p107"
	"unsafe"
)

func Fn193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	G = Fn189(m, d, l2, e)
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
	Fn190(m, l0, d+48, e, w, l2, int32(uint32(J&8388608)>>23), K&805306368)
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
	Fn193(m, c+16, f, l2, l3, l4)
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
	Fn4683(m, g)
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
	v = Fn3263(m, l4)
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
	Fn4517(m, 2, 8744602, c)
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
	Fn4422(m, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn267(m *base.Module, l0 int32) {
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
	Fn4984(m, g)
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
	Fn4984(m, h)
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
	Fn4984(m, d)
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
	Fn4984(m, f)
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
	Fn4700(m, e)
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
	Fn24566(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn24566(m, h)
	a = m.M
	b = m.StepsLeft
	goto e
j:
	m.StepsLeft = b - 1
	Fn24566(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
o:
	m.StepsLeft = b - 1
	Fn4984(m, c)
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
	Fn24566(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn24566(m, f)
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
	Fn24566(m, j)
	a = m.M
	b = m.StepsLeft
g:
	goto f
	goto f
}
func Fn401(m *base.Module, l0 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn389(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak&-524297 | 8
	m.StepsLeft = b - 1
	al = Fn4615(m, d, l0)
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
	aa = Fn364(m, Y, Z)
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
	Fn363(m, ac)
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
	ah = Fn382(m, ae, af, ag, t, t)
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
	S = Fn387(m, Q, R)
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
	Fn388(m, U, V, W)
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
	s = Fn403(m, q, J, r, K)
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
	Fn404(m, q, N, r, O, s)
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
	G = 57623408
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = p << 8 >> 31 & j
	m.StepsLeft = b - 1
	Fn401(m, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		*(*int32)(unsafe.Add(a, _consts[3])) = H
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn500(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn728(m, p, 8807533, c)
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
	u = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	m.StepsLeft = b - 1
	w = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	m.StepsLeft = b - 1
	y = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	h = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn4599(m, K, 8625879, 8, c+32)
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
	Q = Fn4592(m, N, P, c+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	Fn4517(m, 8192, 8971881, 0)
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
	Fn755(m, g, d)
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
func Fn1164(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, j, t, u, k, v, w, l, x, y, z, A, h, B int32
	var C, n, d, e, D, o, E, F, G, p, f, g, H, q, I, i int32
	var J, K int32
	var L int64
	_, _, _ = v, z, J
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	j = Fn1125(m, 8419596, 13, s, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if u&64 != 0 {
		goto c
	}
	k = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	m.StepsLeft = b - 1
	v = Fn4597(m, l1, 8677555, 4, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+212))
	if x != 0 {
		goto e
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	k = 6
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(l)+216))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	m.StepsLeft = b - 1
	z = Fn4597(m, l1, 8688526, 13, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+216))
	switch B - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
j:
	m.StepsLeft = b - 1
	J = Fn4597(m, l1, 8696321, 8, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto j
h:
	p = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	f = Fn24553(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn5032(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	q = g + 16
	if f != 0 {
		goto k
	}
l:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(I)
	i = g
	goto b
g:
	L = int64(*(*int32)(unsafe.Add(a, uint32(h)+56)))
	m.StepsLeft = b - 1
	F = Fn1166(m, L)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = F
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(h)+64))
	n = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	d = Fn24553(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5032(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if d != 0 {
		goto m
	}
n:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(E)
	i = e
	goto b
m:
	base.MemoryCopy(m, o, n, d)
	goto n
k:
	base.MemoryCopy(m, q, p, f)
	goto l
}
func Fn1294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		h = 9629312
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
	h = 9630336
	goto c
m:
	o = 128
	h = 9629824
	goto c
l:
	if l0 == 127 {
		c = d
		goto b
	}
	o = 128
	h = 9628800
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
	A = 9628688
	B = 9628796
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
	v = 9628576
	w = 9628684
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
func Fn1588(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn5032(m, d&-8+24)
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
	D = *(*int32)(unsafe.Add(b, _consts[5]))
	k = D
	goto b
o:
	m.StepsLeft = a
	return 0
p:
	base.MemoryCopy(m, y, c, d)
	goto q
}
func Fn1618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var a0, a1, a2, c, a3, d, J, b8, a4, K, ax, L, b9, a5, N, ay int32
	var O, ca, az, P, aA, Q, cb, a6, a7, l, n, F, a8, cc, R, aB int32
	var cd, a9, ba, bb, bc, aC, bd, aD, u, v, S, be, ce, bf, bg, h int32
	var bh, e, T, cf, bi, U, aE, V, cg, bj, W, aF, X, ch, aG, Y int32
	var aH, Z, ci, bk, bl, o, p, G, bm, cj, aa, aI, ck, bn, bo, bp int32
	var bq, aJ, br, aK, w, x, ab, bs, cl, bt, bu, bv, y, bw, bx, aL int32
	var aM, by, bz, bA, cm, cn, f, g, i, bB, bC, ac, bD, co, cp, cq int32
	var cr, ad, j, ae, cs, af, aN, ag, ct, ah, aO, ai, cu, bE, aj, aP int32
	var ak, cv, bF, q, r, H, bG, cw, al, aQ, cx, bH, bI, bJ, bK, aR int32
	var bL, aS, z, A, am, bM, cy, bN, bO, bP, B, an, k, ao, cz, ap int32
	var aT, aq, cA, ar, aU, as, cB, bQ, at, aV, au, cC, bR, s, t, I int32
	var bS, cD, av, aW, cE, bT, bU, bV, bW, aX, bX, aY, C, D, aw, bY int32
	var cF, bZ, b0, b1, E, b2, b3, b4, b5, aZ, b6, b7 int32
	a0 = 0
	if l3 == a0 {
		aZ = l0
		goto i
	}
	if uint32(l2) < uint32(l3) {
		goto o
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(a1)+uint32(_consts[6]))))
	c = base.I32_extend8_s(a2)
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(a1)+uint32(_consts[7]))))
	d = base.I32_extend8_s(a3)
	J = 0
	if base.B2i32(l0&3 == J)|base.B2i32(l2 == J) == J {
		goto p
	}
	l = l0
	n = l2
	F = base.B2i32(l2 != J)
e:
	if F == 0 {
		goto j
	}
	a8 = d & 255
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if base.B2i32(a8 == cc)|base.B2i32(uint32(n) < 4) == 0 {
		goto q
	}
	bd = l
	aD = n
r:
	if aD == 0 {
		goto j
	}
	u = bd
	v = aD
a:
	S = u
	be = v
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if d&255 == ce {
		goto t
	}
	bf = 1
	bg = be - bf
	if bg != 0 {
		S = S + bf
		be = bg
		goto s
	}
j:
	h = 0
u:
	if a2 != a3 {
		goto v
	}
	y = a0
w:
	if uint32(h) < uint32(y) {
		goto x
	}
	bw = y
y:
	if h != 0 {
		goto z
	}
	bx = y
A:
	if y != 0 {
		goto B
	}
	aL = h
C:
	if l3 == 1 {
		b5 = aL
		goto k
	}
	aM = l0 + l2 - l3
	by = l3 - 1
	bz = l1 + by
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(bz))))
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(bA)+uint32(_consts[7]))))
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(bA)+uint32(_consts[6]))))
	f = h
	g = y
	i = aL
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bB = 0
	if base.B2i32(i == bB)|base.B2i32(uint32(aM) < uint32(i)) != 0 {
		aZ = bB
		goto i
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(i+by))))
	if base.B2i32(bC != cm)&base.B2i32(bC != cn) == 0 {
		goto E
	}
F:
	if f == i {
		goto G
	}
	B = f
H:
	if g == i {
		goto I
	}
	E = g
J:
	if uint32(B) < uint32(E) {
		goto K
	}
	b2 = E
L:
	if B != 0 {
		goto M
	}
	b3 = E
N:
	if E != 0 {
		goto O
	}
	b4 = B
P:
	f = B
	g = E
	i = b4
	goto D
i:
	m.StepsLeft = a
	return aZ
o:
	aZ = 0
	goto i
p:
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if b8 == d&255 {
		goto Q
	}
	a4 = 1
	K = l2 - a4
	ax = 0
	L = l0 + a4
	if base.B2i32(L&3 == ax)|base.B2i32(K == ax) != 0 {
		l = L
		n = K
		F = base.B2i32(K != ax)
		goto e
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if b9 == d&255 {
		u = L
		v = K
		goto a
	}
	a5 = 2
	N = l2 - a5
	ay = 0
	O = l0 + a5
	if base.B2i32(O&3 == ay)|base.B2i32(N == ay) != 0 {
		l = O
		n = N
		F = base.B2i32(N != ay)
		goto e
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if ca == d&255 {
		u = O
		v = N
		goto a
	}
	az = 3
	P = l2 - az
	aA = 0
	Q = l0 + az
	if base.B2i32(Q&az == aA)|base.B2i32(P == aA) != 0 {
		l = Q
		n = P
		F = base.B2i32(P != aA)
		goto e
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if cb == d&255 {
		u = Q
		v = P
		goto a
	}
	a6 = 4
	a7 = l2 - a6
	l = l0 + a6
	n = a7
	F = base.B2i32(a7 != 0)
	goto e
Q:
	u = l0
	v = l2
	goto a
q:
	R = l
	aB = n
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cd = *(*int32)(unsafe.Add(b, uint32(R)))
	a9 = cd ^ a8*16843009
	ba = -2139062144
	if (16843008-a9|a9)&ba != ba {
		u = R
		v = aB
		goto a
	}
	bb = 4
	bc = R + bb
	aC = aB - bb
	if 3 < uint32(aC) {
		R = bc
		aB = aC
		goto R
	}
	bd = bc
	aD = aC
	goto r
t:
	h = S
	goto u
v:
	if h != 0 {
		goto S
	}
	bh = l2
T:
	if l3 == 1 {
		goto U
	}
	e = l2
V:
	T = 0
	if base.B2i32(l0&3 == T)|base.B2i32(e == T) == T {
		goto W
	}
	o = l0
	p = e
	G = base.B2i32(e != T)
f:
	if G == 0 {
		goto l
	}
	bm = c & 255
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(bm == cj)|base.B2i32(uint32(p) < 4) == 0 {
		goto X
	}
	br = o
	aK = p
Y:
	if aK == 0 {
		goto l
	}
	w = br
	x = aK
b:
	ab = w
	bs = x
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if c&255 == cl {
		goto aa
	}
	bt = 1
	bu = bs - bt
	if bu != 0 {
		ab = ab + bt
		bs = bu
		goto Z
	}
l:
	bv = 0
ab:
	y = bv
	goto w
S:
	bh = h - l0
	goto T
U:
	e = bh
	goto V
W:
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if cf == c&255 {
		goto ac
	}
	bi = 1
	U = e - bi
	aE = 0
	V = l0 + bi
	if base.B2i32(V&3 == aE)|base.B2i32(U == aE) != 0 {
		o = V
		p = U
		G = base.B2i32(U != aE)
		goto f
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if cg == c&255 {
		w = V
		x = U
		goto b
	}
	bj = 2
	W = e - bj
	aF = 0
	X = l0 + bj
	if base.B2i32(X&3 == aF)|base.B2i32(W == aF) != 0 {
		o = X
		p = W
		G = base.B2i32(W != aF)
		goto f
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if ch == c&255 {
		w = X
		x = W
		goto b
	}
	aG = 3
	Y = e - aG
	aH = 0
	Z = l0 + aG
	if base.B2i32(Z&aG == aH)|base.B2i32(Y == aH) != 0 {
		o = Z
		p = Y
		G = base.B2i32(Y != aH)
		goto f
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if ci == c&255 {
		w = Z
		x = Y
		goto b
	}
	bk = 4
	bl = e - bk
	o = l0 + bk
	p = bl
	G = base.B2i32(bl != 0)
	goto f
ac:
	w = l0
	x = e
	goto b
X:
	aa = o
	aI = p
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ck = *(*int32)(unsafe.Add(b, uint32(aa)))
	bn = ck ^ bm*16843009
	bo = -2139062144
	if (16843008-bn|bn)&bo != bo {
		w = aa
		x = aI
		goto b
	}
	bp = 4
	bq = aa + bp
	aJ = aI - bp
	if 3 < uint32(aJ) {
		aa = bq
		aI = aJ
		goto ad
	}
	br = bq
	aK = aJ
	goto Y
aa:
	bv = ab
	goto ab
x:
	bw = h
	goto y
z:
	bx = bw
	goto A
B:
	aL = bx
	goto C
k:
	m.StepsLeft = a
	return b5
E:
	ac = 1
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = l1 + ac
	if uint32(bz) <= uint32(bD) {
		b5 = i
		goto k
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(co)+uint32(_consts[7]))))
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(ac+i))))
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(cq)+uint32(_consts[7]))))
	if cp == cr {
		ac = ac + 1
		goto ae
	}
	goto F
G:
	ad = f + 1
	j = aM - f
	ae = 0
	if base.B2i32(ad&3 == ae)|base.B2i32(j == ae) == ae {
		goto af
	}
	q = ad
	r = j
	H = base.B2i32(j != ae)
g:
	if H == 0 {
		goto m
	}
	bG = d & 255
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if base.B2i32(bG == cw)|base.B2i32(uint32(r) < 4) == 0 {
		goto ag
	}
	bL = q
	aS = r
ah:
	if aS == 0 {
		goto m
	}
	z = bL
	A = aS
c:
	am = z
	bM = A
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if d&255 == cy {
		goto aj
	}
	bN = 1
	bO = bM - bN
	if bO != 0 {
		am = am + bN
		bM = bO
		goto ai
	}
m:
	bP = 0
ak:
	B = bP
	goto H
af:
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cs == d&255 {
		goto al
	}
	af = j - 1
	aN = 0
	ag = f + 2
	if base.B2i32(ag&3 == aN)|base.B2i32(af == aN) != 0 {
		q = ag
		r = af
		H = base.B2i32(af != aN)
		goto g
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if ct == d&255 {
		z = ag
		A = af
		goto c
	}
	ah = j - 2
	aO = 0
	b6 = 3
	ai = f + b6
	if base.B2i32(ai&b6 == aO)|base.B2i32(ah == aO) != 0 {
		q = ai
		r = ah
		H = base.B2i32(ah != aO)
		goto g
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if cu == d&255 {
		z = ai
		A = ah
		goto c
	}
	bE = 3
	aj = j - bE
	aP = 0
	ak = f + 4
	if base.B2i32(ak&bE == aP)|base.B2i32(aj == aP) != 0 {
		q = ak
		r = aj
		H = base.B2i32(aj != aP)
		goto g
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if cv == d&255 {
		z = ak
		A = aj
		goto c
	}
	bF = j - 4
	q = f + 5
	r = bF
	H = base.B2i32(bF != 0)
	goto g
al:
	z = ad
	A = j
	goto c
ag:
	al = q
	aQ = r
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cx = *(*int32)(unsafe.Add(b, uint32(al)))
	bH = cx ^ bG*16843009
	bI = -2139062144
	if (16843008-bH|bH)&bI != bI {
		z = al
		A = aQ
		goto c
	}
	bJ = 4
	bK = al + bJ
	aR = aQ - bJ
	if 3 < uint32(aR) {
		al = bK
		aQ = aR
		goto am
	}
	bL = bK
	aS = aR
	goto ah
aj:
	bP = am
	goto ak
I:
	an = g + 1
	k = aM - g
	ao = 0
	if base.B2i32(an&3 == ao)|base.B2i32(k == ao) == ao {
		goto an
	}
	s = an
	t = k
	I = base.B2i32(k != ao)
h:
	if I == 0 {
		goto n
	}
	bS = c & 255
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if base.B2i32(bS == cD)|base.B2i32(uint32(t) < 4) == 0 {
		goto ao
	}
	bX = s
	aY = t
ap:
	if aY == 0 {
		goto n
	}
	C = bX
	D = aY
d:
	aw = C
	bY = D
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if c&255 == cF {
		goto ar
	}
	bZ = 1
	b0 = bY - bZ
	if b0 != 0 {
		aw = aw + bZ
		bY = b0
		goto aq
	}
n:
	b1 = 0
as:
	E = b1
	goto J
an:
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if cz == c&255 {
		goto at
	}
	ap = k - 1
	aT = 0
	aq = g + 2
	if base.B2i32(aq&3 == aT)|base.B2i32(ap == aT) != 0 {
		s = aq
		t = ap
		I = base.B2i32(ap != aT)
		goto h
	}
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if cA == c&255 {
		C = aq
		D = ap
		goto d
	}
	ar = k - 2
	aU = 0
	b7 = 3
	as = g + b7
	if base.B2i32(as&b7 == aU)|base.B2i32(ar == aU) != 0 {
		s = as
		t = ar
		I = base.B2i32(ar != aU)
		goto h
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if cB == c&255 {
		C = as
		D = ar
		goto d
	}
	bQ = 3
	at = k - bQ
	aV = 0
	au = g + 4
	if base.B2i32(au&bQ == aV)|base.B2i32(at == aV) != 0 {
		s = au
		t = at
		I = base.B2i32(at != aV)
		goto h
	}
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if cC == c&255 {
		C = au
		D = at
		goto d
	}
	bR = k - 4
	s = g + 5
	t = bR
	I = base.B2i32(bR != 0)
	goto h
at:
	C = an
	D = k
	goto d
ao:
	av = s
	aW = t
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cE = *(*int32)(unsafe.Add(b, uint32(av)))
	bT = cE ^ bS*16843009
	bU = -2139062144
	if (16843008-bT|bT)&bU != bU {
		C = av
		D = aW
		goto d
	}
	bV = 4
	bW = av + bV
	aX = aW - bV
	if 3 < uint32(aX) {
		av = bW
		aW = aX
		goto au
	}
	bX = bW
	aY = aX
	goto ap
ar:
	b1 = aw
	goto as
K:
	b2 = B
	goto L
M:
	b3 = b2
	goto N
O:
	b4 = b3
	goto P
}
func Fn1665(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn708(m, i, o)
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
	Fn691(m, r, q, 0, t, s)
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
	c = Fn5032(m, g&-8+24)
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
	Fn690(m, l, l)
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
func Fn1706(m *base.Module, l0 int32, l1 int32) {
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
	E = Fn715(m, e, c+28, k)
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
	H = Fn715(m, f, c+24, n)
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
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	if p != L {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[9]))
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
	T = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn691(m, w, v, x, x, u)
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
	Fn690(m, i, i)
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
	Fn698(m, 2, 8987178, 0)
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
func Fn1782(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = *(*int32)(unsafe.Add(b, _consts[11]))
	if U == 0 {
		*(*int32)(unsafe.Add(b, _consts[11])) = 74433188
	} else {
	}
	m.StepsLeft = a - 1
	G = Fn24546(m, l, r)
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
func Fn2002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, f, x, y, h, z, i, j, k, l, A, B, n, C int32
	var o, p, D, g, q, E, F, G, H, I, r, d, s, J, K, L int32
	var t, N, u, O, P, e int32
	v = m.G0
	c = v - 80
	m.G0 = c
	w = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if w != 0 {
		goto d
	}
	f = l1 + 8
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	h = Fn4554(m, y+44, 8629733, 4)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	j = 128
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = i | j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	k = -1
	l = i & j
	m.StepsLeft = b - 1
	A = Fn2000(m, l0, f, c+12, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		e = k
		goto c
	}
	n = 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if C == l0+8 {
		goto f
	}
	o = 2
g:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(p)+16))
	g = c - -64
	q = 0
	m.StepsLeft = b - 1
	Fn3258(m, z, p, D, g, 3, c+16, q, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if F != 0 {
		goto h
	}
	r = k
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(s)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn809(m, J, s, d+16, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&64 != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	u = N - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = P&-129 | l
	e = r
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
d:
	e = -1
	goto c
e:
	e = 0
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	o = 1
	goto g
h:
	m.StepsLeft = b - 1
	G = Fn4739(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = G - 1
	goto i
j:
	m.StepsLeft = b - 1
	Fn24566(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn2072(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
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
	di = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[13])))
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
func Fn2143(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, o, i, b, p, q, j, r, k, s, t, u, v, w, x, y int32
	var c, z, A, g, l, h, d int32
	var n int64
	e = -2
	if l0 == 0 {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		d = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		d = e
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		d = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != l0 {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 31 < uint32(q-16180) {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if j != r {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if y == 0 {
		d = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		d = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != l0 {
		d = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 31 < uint32(A-16180) {
		d = e
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 32768
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = -4294967295
	h = c + 1340
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = h
	d = g
a:
	m.StepsLeft = f
	return d
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = f - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, t, k)
	a = m.M
	f = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto h
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = n
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if x == 0 {
		d = e
		goto a
	}
	goto d
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if k != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	goto c
h:
	m.StepsLeft = f
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l & 1
	goto f
}
func Fn2468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[15])))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16])))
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
	I = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16]))) = I + 1
	Y = 46
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16])))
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
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17])))
	x = 2
	n = g + (w-l)<<(uint(x)%32) + x
	if l == l2 {
		goto s
	}
	m.StepsLeft = b - 1
	A = Fn2375(m, l, n)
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
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[15]))) = e + n
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17]))) = e
	R = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16]))) = e + (R - Q)
	goto l
s:
	m.StepsLeft = b - 1
	i = Fn2374(m, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	if i == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16])))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17])))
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
	o = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[15])))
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
	r = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16])))
	if uint32(o) < uint32(r+4) {
		goto c
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16]))) = r + s
	V = int32(uint32(c)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(V)
	E = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16]))) = E + s
	t = 63
	F = 128
	W = int32(uint32(c)>>12)&t | F
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(W)
	G = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16]))) = G + s
	X = int32(uint32(c)>>6)&t | F
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(X)
	k = c&t | -128
d:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16]))) = H + 1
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
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16])))
	if uint32(o) < uint32(p+2) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16]))) = p + 1
	S = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(S)
	k = c&63 | -128
	goto d
v:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16])))
	if uint32(o) < uint32(q+3) {
		goto c
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16]))) = q + B
	T = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(T)
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16]))) = C + B
	D = 63
	U = int32(uint32(c)>>6)&D | 128
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(U)
	k = c&D | -128
	goto d
	goto b
}
func Fn2697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, c, E, h, p, d, i, q, r, F, j, G, H, e, s, k int32
	var t, u, I, l, J, K, L, N, O, P, v, w, x, Q, n, o int32
	var R, S, T, U, f, y, z, A, V, W, g, B, X, C int32
	D = m.G0
	c = D - 32
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if E == 4 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 9076928
f:
	m.StepsLeft = a - 1
	Fn2638(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	x = 0
	Q = m.G0
	n = Q - 32
	m.G0 = n
	o = 1
	R = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	switch R {
	case 0, 5:
		f = o
		goto b
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
d:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = base.B2i32(U == 7)
b:
	if f != 0 {
		g = x
		goto c
	}
	if w != 0 {
		goto i
	}
	y = 0
j:
	if y == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	A = Fn2646(m, l0, 0, v, w, 13, 1)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if n != 57618144 {
		g = A
		goto c
	}
	m.StepsLeft = a - 1
	Fn2639(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = A
c:
	m.G0 = n + 32
	B = 0
	if g == B {
		C = B
		goto l
	}
	m.StepsLeft = a - 1
	Fn2688(m, l2, 8431914)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
m:
	C = -1
l:
	m.G0 = c + 32
	m.StepsLeft = a
	return C
e:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h < 0 {
		goto n
	}
	H = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(H)
	e = h
	s = c + 31
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = s - 1
	t = 10
	u = base.I32_div_u_s(e, t)
	I = e - u*t | 48
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(I)
	if 9 < uint32(e) {
		e = u
		s = k
		goto o
	}
	l = k
p:
	J = *(*int32)(unsafe.Add(b, _consts[18]))
	m.StepsLeft = a - 1
	K = Fn24553(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	L = Fn2620(m, c+8, J, l, K)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5061(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto m
n:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(p)
	d = p - h
	i = c + 30
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 10
	r = base.I32_div_u_s(d, q)
	F = d - r*q | 48
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(F)
	j = i - 1
	if 9 < uint32(d) {
		d = r
		i = j
		goto q
	}
	G = 45
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(G)
	l = j
	goto p
a:
	m.StepsLeft = a
	return 0
g:
	T = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if T == 0 {
		f = o
		goto b
	}
	goto d
h:
	S = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if S != 0 {
		goto d
	}
	f = o
	goto b
i:
	y = v
	goto j
k:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+50)) = uint8(z)
	*(*uint16)(unsafe.Add(b, uint32(l0)+48)) = uint16(z)
	g = x
	goto c
}
func Fn2999(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn715(m, d, c+44, h)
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
	D = Fn715(m, e, c+40, i)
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
	Fn691(m, o, n, p, p, l)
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
	s = Fn24352(m, c+24)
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
	I = *(*int32)(unsafe.Add(a, _consts[19]))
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
	Fn690(m, g, g)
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
	Fn698(m, 1, 8972748, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	Fn698(m, 2, 8972748, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[19])) = s
	t = -1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
p:
	m.StepsLeft = b - 1
	Fn4527(m, 8665472, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	J = Fn4558(m)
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
	Fn740(m, l1, 8511740, 7, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn740(m, l1, 8511690, 11, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3017(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, B, l, o, p, C, e, D, q, r, E, s, f, t, F, G int32
	var u, v, H, w, x, y, I, g, h, i, j, J, d, z, K, L int32
	var N, O, A, P, c, n, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac int32
	_, _, _ = X, Z, ab
	k = 0
	B = m.G0
	l = B - 32
	m.G0 = l
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto h
	}
	e = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if D != 6 {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	if s != 0 {
		f = s
		goto e
	}
	u = 0
j:
	v = 1
	if o == v {
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch H - 2 {
	case 0:
		goto f
	case 1:
		d = v
		goto c
	default:
	}
	w = 2
	x = l0 - -64
	m.StepsLeft = a - 1
	y = Fn712(m, x, w)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if y != 2 {
		goto k
	}
	g = 9
	h = x
	i = 2
	j = w
d:
	m.StepsLeft = a - 1
	Fn691(m, g, i, 0, j, h)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = l + 32
	m.StepsLeft = a
	return
c:
	z = u + 16
	m.StepsLeft = a - 1
	K = Fn1446(m, z)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto l
	}
	if d == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	N = Fn1338(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto g
	}
	A = 0
	m.StepsLeft = a - 1
	Fn4523(m, A, 8547407, A)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
k:
	d = base.B2i32(y != 0)
	goto c
f:
	d = 0
	goto c
h:
	p = 1
	m.StepsLeft = a - 1
	Fn690(m, p, 2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		g = p
		h = k
		i = k
		j = k
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	t = 16
	F = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	G = Fn24553(m, f+t)
	b = m.M
	a = m.StepsLeft
	if F == G {
		u = f
		goto j
	}
	g = 9
	h = e
	i = 1
	j = t
	goto d
i:
	q = 1
	m.StepsLeft = a - 1
	r = Fn708(m, e, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r != 0 {
		f = r
		goto e
	}
	g = 9
	h = e
	i = q
	j = 16
	goto d
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
g:
	c = l + 12
	n = 17
	m.StepsLeft = a - 1
	Q = Fn341(m, 8444384, n)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = Q
	m.StepsLeft = a - 1
	R = Fn341(m, 8449272, n)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = R
	m.StepsLeft = a - 1
	S = Fn341(m, 8619958, 14)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = S
	m.StepsLeft = a - 1
	T = Fn341(m, 8741560, n)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = T
	m.StepsLeft = a - 1
	U = Fn341(m, 8649572, 16)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = U
	m.StepsLeft = a - 1
	V = Fn670(m, z, c)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto m
	}
	if d != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
m:
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
o:
	m.StepsLeft = a - 1
	X = Fn1333(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto p
n:
	m.StepsLeft = a - 1
	Z = Fn1337(m, l1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn1336(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, s, t, u, d, v, e, w, x, y, j, z, k, l int32
	var A, B, C, n, D, o, E, g, p, F, q, G, H, I, J, K int32
	var f, L, N, O, P, r, Q int32
	var R, S, T int64
	h = m.G0
	c = h + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	m.StepsLeft = b - 1
	i = Fn4499(m, 0, l4, l5)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
	d = 8817004
c:
	if l2&8 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn5040(m, 1, 28)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	if d != 0 {
		goto e
	}
	j = 0
f:
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	k = *(*int32)(unsafe.Add(a, _consts[20]))
	if k != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	l = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = l
	m.StepsLeft = b - 1
	Fn4557(m, l, 8, 1715, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[20]))
	n = C
h:
	m.StepsLeft = b - 1
	D = Fn24553(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn4554(m, n, d, D)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto i
	}
	g = h + -48
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1716
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = b - 1
	F = Fn24553(m, d)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if G&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	J = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = J
k:
	L = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	R = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	m.StepsLeft = b - 1
	N = Fn4597(m, q, d, F, h+-16)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	r = P
l:
	m.StepsLeft = b - 1
	Fn85(m, r, h+-20)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
m:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	d = u
	goto c
d:
	m.StepsLeft = b - 1
	Fn3107(m, d, l1, 0, 2, 1, l3, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto m
e:
	m.StepsLeft = b - 1
	x = Fn5041(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = x
	goto f
g:
	n = k
	goto h
i:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	r = E
	goto l
j:
	m.StepsLeft = b - 1
	H = Fn4982(m, 28)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
	goto k
}
func Fn3187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aj = Fn3176(m, l0, T)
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
	Fn4984(m, d)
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
	ab = Fn24539(m, o, 10, n)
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
	q = Fn24539(m, o, 13, n)
	b = m.M
	a = m.StepsLeft
	C = 0
	m.StepsLeft = a - 1
	j = Fn24539(m, o, 10, n)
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
	aa = Fn24539(m, o, 13, n)
	b = m.M
	a = m.StepsLeft
	e = aa
	goto b
u:
	f = e - E + 1
	goto v
w:
	ac = *(*int32)(unsafe.Add(b, _consts[21]))
	if ac != 0 {
		r = i
		s = d
		k = g
		goto a
	}
	H = f + v + 1
	m.StepsLeft = a - 1
	I = Fn5033(m, d, H)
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
func Fn3253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = Fn616(m, d+16, c+8, l1, d+15, l2)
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
	Fn4699(m, c)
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
	Fn4699(m, O)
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
	g = Fn430(m, v, l1, w)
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
	Fn4699(m, A)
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
	Fn4704(m, l0)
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
func Fn3444(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = Fn3443(m, l0, l1, c, d)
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
	Fn4984(m, O)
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
	J = Fn4787(m, e, f)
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
func Fn3445(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = Fn3443(m, l0, l1, c, d)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3346(m, l0, x)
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
	Fn4984(m, Q)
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
	L = Fn4787(m, e, f)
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
func Fn3446(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = Fn3443(m, l0, l1, c, d)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3346(m, l0, x)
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
	Fn4984(m, Q)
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
	L = Fn4787(m, e, f)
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
func Fn3453(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn3443(m, l0, l1, d, c)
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
	Fn4984(m, P)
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
	K = Fn4787(m, e, f)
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
func Fn3461(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = Fn3460(m, l0, l1, c, d)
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
	Fn4984(m, O)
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
	J = Fn4787(m, e, f)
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
func Fn3462(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = Fn3460(m, l0, l1, c, d)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3346(m, l0, x)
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
	Fn4984(m, Q)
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
	L = Fn4787(m, e, f)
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
func Fn3463(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = Fn3460(m, l0, l1, c, d)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3346(m, l0, x)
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
	Fn4984(m, Q)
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
	L = Fn4787(m, e, f)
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
func Fn3470(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn3460(m, l0, l1, d, c)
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
	Fn4984(m, P)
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
	K = Fn4787(m, e, f)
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
func Fn3657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	E = Fn4406(m, l1, l2)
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
	Fn4775(m, c)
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
	Fn4405(m, f, l3+v, l2, l3)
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
	Fn4407(m, l1, c, d, l2, l3)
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
	Fn4773(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn3869(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn4725(m, i)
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
	Fn4984(m, d)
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
	Fn3323(m, l, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
		p = w
		i = 57623504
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
	K = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn5028(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4153(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4700(m, b+56)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4700(m, b+72)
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
	s = Fn4154(m, l0, l1)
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
	Fn4517(m, 8, 8736709, 0)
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
func Fn4432(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4411(m, l0, e)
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
	Fn3324(m, x+24, d)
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
	Fn4618(m, c)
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
	Fn4984(m, l1)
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
	Fn4618(m, l2)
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
	Fn4618(m, c)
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
func Fn4437(m *base.Module, l0 int32) int32 {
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
	c = Fn4561(m, v)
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
	Fn4569(m, c)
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
		O = Fn4539(m, d+16, N)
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
func Fn4592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, d, o, p, q, r, s, t, u, v, w, x, y, e int32
	var f, z, g, h, c, i, A, j, B, C int32
	var D int64
	_, _, _ = o, q, u
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d&12 != 0 {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s) < uint32(t) {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn4593(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if w&64 == 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + f
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z + f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = e * 24
	c = g + h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = g + (i|A)<<2
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b
	return c
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n = Fn4539(m, l1+16, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto d
e:
	if d&8 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	q = Fn4571(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto f
i:
	m.StepsLeft = b - 1
	o = Fn4570(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y & -17
	goto h
}
func Fn4918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	W = Fn4555(m, l4, l0)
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
	k = Fn5032(m, j&-8+24)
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
	aQ = Fn4859(m, l0)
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
	ah = *(*int32)(unsafe.Add(a, _consts[24]))
	if ah == 0 {
		goto c
	}
	L = K - d
	m.StepsLeft = b - 1
	N = Fn4553(m, ah, d, L)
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
	aN = Fn4910(m, N+16, aL, d+L+1, aM+(L^-1))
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
	aw = Fn24540(m, o+16, l0+16, T)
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
	ar = Fn4538(m, l0)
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
func Fn4946(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aE = Fn4749(m, f+Q, k, P+Q, k)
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
	Fn4931(m, g)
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
	Fn4519(m, 64, 8702893, 0)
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
	Fn4868(m, d+8, l1)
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
	aq = Fn4830(m, l0, 109, 0, d+8)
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
	ah = Fn4749(m, c+y, j, x+y, j)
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
	Fn4931(m, e)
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
	Fn4984(m, c)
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
	Z = Fn4749(m, c+t, l, s+t, l)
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
	ad = Fn4749(m, c+v, h, u+v, h)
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
	A = Fn4917(m, c, 0)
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
	F = Fn4848(m, l1)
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
	aw = Fn4749(m, f+K, o, J+K, o)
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
	aA = Fn4749(m, f+N, i, L+N, i)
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
	S = Fn4848(m, l1)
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
func Fn5179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, n, d, e, o, B, C, f, p, q, r, i, s, t, j int32
	var u, D, v, E, w, F, k, G, x, y, H, z, I, J, K, l int32
	var g, A int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = h - c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) <= uint32(n+d-e) {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f-e) < uint32(l1) {
		goto f
	}
	if uint32(l1) < uint32(d) {
		goto g
	}
	i = l1 + e
	s = 100
	if uint32(f-s) < uint32(i) {
		goto h
	}
	t = i + s
i:
	j = t
j:
	u = j + 1
	if c == h {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	k = m.T0[F].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if k == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = H + 1
	if z == 0 {
		goto c
	}
	base.MemoryCopy(m, k, y, z)
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = k
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
n:
	g = 0
b:
	m.StepsLeft = b
	return g
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A | 1
	m.StepsLeft = b
	return -1
e:
	o = e + 1
	if o != 0 {
		goto o
	}
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + n
	goto n
o:
	base.MemoryCopy(m, c, h, o)
	goto p
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p&3 != 0 {
		g = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p | 2
	m.StepsLeft = b
	return -1
g:
	q = 1
	if uint32(int32(uint32(f)>>(uint(q)%32))) < uint32(d) {
		goto q
	}
	r = d << (uint(q) % 32)
r:
	j = r
	goto j
q:
	r = f
	goto r
h:
	t = i
	goto i
k:
	D = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	v = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if v != 0 {
		l = v
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w&3 != 0 {
		g = -1
		goto b
	}
	A = w
	goto d
a:
	m.StepsLeft = b
	return 0
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x&3 != 0 {
		g = -1
		goto b
	}
	A = x
	goto d
}
func Fn5304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	g := m.StepsLeft
	b := m.M
	var t, l, u, E, n, o, a, p, c, h, i, v, F, G, w, x int32
	var H, y, I, z, J, K, A, q, r, B, C, s, j, k, D, d int32
	var e, f int32
	t = 0
	if l3 == t {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l4)))
	if u <= 0 {
		j = l1
		k = l3
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l2)))
	n = l1 + E
	o = l3 + u
	a = l3
	p = l1
	c = t
e:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	h = l1 + c
	i = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	if 0 <= i {
		goto f
	}
	v = i & 255
	if uint32(i) <= 4294967263 {
		goto g
	}
	x = -2
	if 4294967279 < uint32(i) {
		d = a
		e = x
		f = c
		goto a
	}
	if o-a < 3 {
		goto h
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0+v&47))))
	y = 6
	I = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	z = 63
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0+H<<(uint(y)%32)+I&z)+48)))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0+J<<(uint(y)%32)+K&z)+48)))
	if A == 0 {
		d = a
		e = x
		f = c
		goto a
	}
	if uint32(n) <= uint32(h) {
		goto i
	}
	q = A
	r = 3
c:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(q)
	B = 1
	C = c + B
	s = a + r
	if uint32(s) < uint32(o) {
		a = s
		p = p + B
		c = C
		goto e
	}
	j = l1 + C
	k = s
b:
	D = j - l1
	d = k
	e = D
	f = D
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	*(*int32)(unsafe.Add(b, uint32(l4))) = d - l3
	m.StepsLeft = g
	return e
d:
	l = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = l
	*(*int32)(unsafe.Add(b, uint32(l4))) = l
	m.StepsLeft = g
	return l
f:
	if uint32(h) < uint32(n) {
		q = i
		r = 1
		goto c
	}
	d = a
	e = -3
	f = c
	goto a
g:
	if o-a < 2 {
		j = h
		k = a
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0+v&31))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0+F<<6+G&63)+48)))
	if w == 0 {
		goto j
	}
	if uint32(n) <= uint32(h) {
		goto k
	}
	q = w
	r = 2
	goto c
j:
	d = a
	e = -2
	f = c
	goto a
k:
	d = a
	e = -3
	f = c
	goto a
h:
	j = p
	k = a
	goto b
i:
	d = a
	e = -3
	f = c
	goto a
}
func Fn5310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, J, u, K, L, N, v, O, w, P, x, Q, f, l, R, S int32
	var n, y, T, z, U, V, A, c, g, W, X, h, i, B, C, Y int32
	var Z, o, aa, ab, p, d, ac, D, E, ad, F, ae, af, G, q, H int32
	var r, s, ag, ah, j, I, k, e int32
	t = 0
	if l0 == t {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		goto b
	}
	if l1 < 0 {
		goto j
	}
	u = 2
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	L = Fn5186(m, K, l2, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != 0 {
		e = u
		goto a
	}
	v = l0 + 16
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V == 0 {
		k = l1
		goto d
	}
	A = v
l:
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	if c == 0 {
		goto m
	}
	g = 0
	if c == g {
		h = g
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if W&3 != 0 {
		h = g
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = X
f:
	if uint32(h) < 4000 {
		k = g
		goto d
	}
	i = h
	B = t
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	if 2147483646 < uint32(i) {
		e = C
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 0
	if c == o {
		p = o
		goto g
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if aa&3 != 0 {
		p = o
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	p = ab
g:
	m.StepsLeft = b - 1
	d = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, Z, p, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if d < 0 {
		goto o
	}
	if uint32(i) <= uint32(d-1) {
		e = C
		goto a
	}
	E = 0
	if base.B2i32(c == E)|base.B2i32(d == E) != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ad&3 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(F) < uint32(d) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F - d
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + d
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af - d
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = d + G
	if base.B2i32(G < 0)^base.B2i32(q < d) != 0 {
		goto p
	}
	H = q
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H
	r = d + B
	s = 0
	if c == s {
		j = s
		goto h
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if ag&3 != 0 {
		j = s
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = ah
h:
	if 3999 < uint32(j) {
		i = j
		B = r
		goto n
	}
	if r < 0 {
		goto r
	}
	I = r
s:
	k = I
d:
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b
	return -1
j:
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	goto b
c:
	m.StepsLeft = b
	return 0
k:
	w = l0 + 20
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P == 0 {
		goto t
	}
u:
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	if l == f {
		n = f
		goto i
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if R&3 != 0 {
		n = f
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = S
i:
	if 256 <= uint32(n) {
		goto v
	}
	z = f
w:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U != 0 {
		A = w
		goto l
	}
	k = z
	goto d
t:
	m.StepsLeft = b - 1
	x = Fn5173(m, 4000)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x == 0 {
		e = u
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	y = Fn5294(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if y < 0 {
		goto b
	}
	z = y
	goto w
m:
	m.StepsLeft = b
	return 0
o:
	if d == -1 {
		goto x
	}
	D = 0 - d
y:
	e = D
	goto a
x:
	D = 1546
	goto y
p:
	H = q>>31 ^ -2147483648
	goto q
r:
	I = 2147483647
	goto s
}
func Fn5425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, V, c, C, k, W, D, d, l, g, X, Y, E, n, r, s int32
	var F, Z, G, h, H, I, aa, f, ab, ac, ad, t, u, v, J, ae int32
	var K, i, af, ag, ah, L, ai, w, N, x, y, O, aj, P, o, z int32
	var Q, A, B, R, ak, S, p, T, al, U, q, am, an, e int32
	_, _ = X, am
	j = 0
	V = m.G0
	c = V - 96
	m.G0 = c
	if l1 == j {
		e = j
		goto a
	}
	if l1 == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C == 0 {
		goto g
	}
	k = C
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if W == 1 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if D != 0 {
		k = D
		goto j
	}
g:
	d = 0
l:
	if d != 0 {
		goto m
	}
n:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	X = Fn5380(m, l0, g, 525, 2, g, g, g, g, 9040114, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	e = j
a:
	m.G0 = c + 96
	m.StepsLeft = b
	return e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if E == 0 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if n == 0 {
		goto q
	}
	if n == l {
		goto r
	}
	if n == 0 {
		goto s
	}
	if l == 0 {
		goto t
	}
	r = n
	s = l
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if F != Z {
		goto v
	}
	G = 1
	if F != 0 {
		r = r + G
		s = s + G
		goto u
	}
	h = 1
c:
	if h != 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if H == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	f = Fn5432(m, aa, I, c+32, 50)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if f == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	t = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if t == f {
		goto y
	}
	if t == 0 {
		goto z
	}
	if f == 0 {
		goto A
	}
	u = t
	v = f
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if J != ae {
		goto C
	}
	K = 1
	if J != 0 {
		u = u + K
		v = v + K
		goto B
	}
	i = 1
d:
	if f == c+32 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f == af {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
i:
	L = 1
	if i == L {
		e = L
		goto a
	}
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	w = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	N = 8870508
	if w == N {
		goto D
	}
	if w == 0 {
		goto E
	}
	x = w
	y = N
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if O != aj {
		goto G
	}
	P = 1
	if O != 0 {
		x = x + P
		y = y + P
		goto F
	}
	o = 1
e:
	if o != 0 {
		goto H
	}
I:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	U = *(*int32)(unsafe.Add(a, uint32(al)+8))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	m.StepsLeft = b - 1
	am = Fn5380(m, l0, d, 531, 2, T, U, q, q, 9072696, c+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	e = q
	goto a
k:
	d = k
	goto l
m:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != 0 {
		goto o
	}
	goto n
b:
	m.StepsLeft = b
	return 0
p:
	e = 1
	goto a
q:
	e = 1
	goto a
r:
	h = 1
	goto c
s:
	h = 0
	goto c
t:
	h = 0
	goto c
v:
	h = 0
	goto c
w:
	e = 1
	goto a
x:
	m.StepsLeft = b - 1
	Fn5377(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	e = j
	goto a
y:
	i = 1
	goto d
z:
	i = 0
	goto d
A:
	i = 0
	goto d
C:
	i = 0
	goto d
D:
	o = 1
	goto e
E:
	o = 0
	goto e
G:
	o = 0
	goto e
H:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = 8619968
	if z == Q {
		goto J
	}
	if z == 0 {
		goto K
	}
	A = z
	B = Q
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if R != ak {
		goto M
	}
	S = 1
	if R != 0 {
		A = A + S
		B = B + S
		goto L
	}
	p = 1
f:
	if p != 0 {
		e = 1
		goto a
	}
	goto I
J:
	p = 1
	goto f
K:
	p = 0
	goto f
M:
	p = 0
	goto f
}
func Fn5481(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, I, J, f, k, q, K, L, N, r, l, s, O, c, P, Q int32
	var R, S, t, u, v, T, w, U, d, x, y, z, g, A, h, V int32
	var B, C, n, D, W, o, X, Y, E, p, F, Z, i, G, e, H int32
	j = 0
	if base.B2i32(l0 == j)|base.B2i32(l1 == j) != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == 18 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if J == 18 {
		goto a
	}
	f = l1
	k = j
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if q != K {
		goto k
	}
	l = k
l:
	s = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if s != 0 {
		f = s
		k = l
		goto j
	}
	if l != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if P != 3 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q != 3 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != S {
		goto c
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if u == t {
		p = t
		goto d
	}
	v = -1
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	w = Fn5089(m, T, u, v)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if w == 0 {
		p = v
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(d == 0)|base.B2i32(d == c+44) != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if x == 0 {
		o = d
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if y == 0 {
		o = d
		goto f
	}
	z = -1
	if d == 0 {
		n = z
		goto g
	}
	g = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		n = z
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if A != 0 {
		goto o
	}
p:
	C = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if C != 0 {
		g = C
		goto n
	}
	n = 0
g:
	D = n
q:
	if D != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o = W
f:
	X = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
e:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	p = E
d:
	if p < 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn5445(m, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if F != 0 {
		i = F
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	e = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if H != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	G = i
	goto i
c:
	i = l1
	goto h
k:
	m.StepsLeft = b - 1
	L = Fn5473(m, f, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L < 0 {
		goto t
	}
	r = k
u:
	l = r
	goto l
b:
	m.StepsLeft = b
	return
t:
	r = 1
	goto u
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	G = l1
	goto i
o:
	h = A
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(h+20) {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(uint32(V) < uint32(d)) {
		D = 1
		goto q
	}
w:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B != 0 {
		h = B
		goto v
	}
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	e = H
	goto r
}
func Fn5511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, l, n, o, z, A, c, B, p, C, q, D, E, F, G, H int32
	var I, J, r, K, d, s, t, u, h, v, i, L, w, x, j, y int32
	var N, k, O, P, f, Q int32
	var e int64
	g = 0
	if l0 == g {
		goto i
	}
	l = 0
	if base.B2i32(l1 == l)|base.B2i32(l2 <= l) != 0 {
		f = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 11 < uint32(n) {
		f = g
		goto b
	}
	o = int32(1) << (uint(n) % 32)
	if o&408 == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	r = Fn5089(m, J, l1, l2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if r == 0 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if base.B2i32(d == 0)|base.B2i32(d == l0+44) != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s == 0 {
		k = d
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+80))
	if t == 0 {
		k = d
		goto d
	}
	u = -1
	if d == 0 {
		j = u
		goto e
	}
	h = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		j = u
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if v != 0 {
		goto m
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if x != 0 {
		h = x
		goto l
	}
	j = 0
e:
	y = j
n:
	if y != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = N
d:
	O = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
	f = g
b:
	m.StepsLeft = b
	return f
i:
	m.StepsLeft = b
	return 1
g:
	m.StepsLeft = b - 1
	Fn5445(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
j:
	if o&2054 == 0 {
		f = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	c = m.T0[A].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		f = -1
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10782344
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	m.StepsLeft = b - 1
	p = Fn5075(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	if p == 0 {
		goto g
	}
	q = 0
	D = *(*int32)(unsafe.Add(a, _consts[28]))
	if D == q {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, _consts[29]))
	if E == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	m.StepsLeft = b - 1
	H = Fn5482(m, l0, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto g
	}
	f = q
	goto b
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b
	return -1
m:
	i = v
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(i+20) {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(uint32(L) < uint32(d)) {
		y = 1
		goto n
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		i = w
		goto o
	}
	goto f
	goto f
}
func Fn5564(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var cP, aJ, br, bs, av, cQ, d, c, G, J, gr, gs, bt, bu, gt, gu int32
	var cR, aw, gv, cS, cT, bv, gw, bw, cU, gx, gy, cV, cW, aK, aL, aM int32
	var g, aN, X, aO, aP, gz, cX, ax, gA, cY, cZ, bx, gB, by, c0, gC int32
	var ay, Y, an, bz, c1, c2, aQ, gD, c3, c4, bA, c5, bB, x, gE, gF int32
	var bC, bD, gG, gH, k, l, gI, gJ, aR, c6, aS, c7, c8, c9, t, da int32
	var db, aT, dc, dd, de, df, Z, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var bE, dp, dq, gK, gL, gM, gN, gO, gP, gQ, dr, ds, bF, ao, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, bG, dC, dD, gR, gS, gT, gU, gV, gW int32
	var gX, dE, dF, bH, K, L, bI, bJ, dG, gY, gZ, g0, g1, bK, bL, g2 int32
	var g3, dH, bM, aa, y, dI, z, e, N, g4, g5, bN, bO, g6, g7, dJ int32
	var az, g8, dK, dL, bP, g9, bQ, dM, ha, hb, dN, dO, aU, aV, aW, h int32
	var aX, ab, aY, aZ, hc, dP, aA, hd, dQ, dR, bR, he, bS, dS, hf, aB int32
	var ac, ap, bT, dT, dU, a0, hg, dV, dW, bU, dX, bV, A, hh, hi, bW int32
	var bX, hj, hk, n, o, hl, hm, a1, dY, a2, dZ, d0, d1, u, d2, d3 int32
	var a3, d4, d5, d6, d7, ad, d8, d9, ea, eb, ec, ed, ee, ef, eg, bY int32
	var eh, ei, hn, ho, hp, hq, hr, hs, ht, ej, ek, bZ, aq, el, em, en int32
	var eo, ep, eq, er, es, et, b0, eu, ev, hu, hv, hw, hx, hy, hz, hA int32
	var ew, ex, b1, O, P, b2, b3, ey, hB, hC, hD, hE, b4, b5, hF, hG int32
	var ez, b6, ae, B, H, Q, hH, hI, b7, b8, hJ, hK, eA, aC, hL, eB int32
	var eC, b9, hM, ca, eD, hN, hO, eE, eF, a4, a5, a6, i, a7, af, a8 int32
	var a9, hP, eG, aD, hQ, eH, eI, cb, hR, cc, eJ, hS, aE, ag, ar, cd int32
	var eK, eL, ba, hT, eM, eN, ce, eO, cf, C, hU, hV, cg, ch, hW, hX int32
	var p, q, hY, hZ, bb, eP, bc, eQ, eR, eS, v, eT, eU, bd, eV, eW int32
	var eX, eY, ah, eZ, e0, e1, e2, e3, e4, e5, e6, e7, ci, e8, e9, h0 int32
	var h1, h2, h3, h4, h5, h6, fa, fb, cj, as, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, ck, fl, fm, h7, h8, h9, ia, ib, ic, id, fn, fo, cl int32
	var R, S, cm, cn, fp, ie, ig, ih, ii, co, cp, ij, ik, fq, cq, ai int32
	var D, fr, cr, T, cs, f, I, U, il, im, ct, cu, in, io, fs, aF int32
	var ip, ft, fu, cv, iq, cw, fv, ir, is, fw, fx, be, bf, bg, j, bh int32
	var aj, bi, bj, it, fy, aG, iu, fz, fA, cx, iv, cy, fB, iw, aH, ak int32
	var at, cz, fC, fD, bk, ix, fE, fF, cA, fG, cB, E, iy, iz, cC, cD int32
	var iA, iB, r, s, iC, iD, bl, fH, bm, fI, fJ, fK, w, fL, fM, bn int32
	var fN, fO, fP, fQ, al, fR, fS, fT, fU, fV, fW, fX, fY, fZ, cE, f0 int32
	var f1, iE, iF, iG, iH, iI, iJ, iK, f2, f3, cF, au, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, cG, gd, ge, iL, iM, iN, iO, iP, iQ, iR, gf int32
	var gg, cH, V, W, cI, cJ, gh, iS, iT, iU, iV, cK, cL, iW, iX, gi int32
	var cM, am, F, gj, gk, gl, gm, cN, gn, bo, aI, bp, bq, iY, cO, gp int32
	var gq int32
	if uint32(l1) < uint32(l2) {
		goto ap
	}
aq:
	m.StepsLeft = b
	return
ap:
	cP = 2
	aJ = l1
	br = l1 - cP
	bs = l1<<(uint(cP)%32) + l0 - 4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = aJ - 1
	cQ = 2
	d = *(*int32)(unsafe.Add(a, uint32(l0+av<<(uint(cQ)%32))))
	c = *(*int32)(unsafe.Add(a, uint32(l0+aJ<<(uint(cQ)%32))))
	G = 0
	if d == G {
		goto as
	}
	if c == 0 {
		goto at
	}
	if d == c {
		goto au
	}
	J = 1
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch gr - J {
	case 0:
		goto av
	case 1:
		goto aw
	case 2, 3, 6, 7:
		goto ax
	default:
		g = d
		aN = G
		X = G
		aO = J
	case 17:
		aa = J
		goto e
	}
G:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 18 < uint32(aP) {
		ay = G
		goto y
	}
	if int32(1)<<(uint(aP)%32)&408 == 0 {
		goto ay
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cX != 0 {
		goto az
	}
	cZ = c
aA:
	bx = *(*int32)(unsafe.Add(a, uint32(cZ)+20))
	if bx == 0 {
		ay = c
		goto y
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if gB != 1 {
		ay = c
		goto y
	}
	by = bx
	c0 = 2
aB:
	gC = *(*int32)(unsafe.Add(a, uint32(by)+40))
	if 0 <= gC {
		ay = c
		goto y
	}
	Y = by
	an = c0
	bz = c
U:
	if Y == g {
		goto aC
	}
	if base.B2i32(an != 3)|base.B2i32(uint32(X) < 2) != 0 {
		goto V
	}
	c4 = g
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	if bA == 0 {
		goto V
	}
	if bA != Y {
		c4 = bA
		goto aD
	}
q:
	y = 1
a:
	dI = 0
	if base.B2i32(y == -2)|base.B2i32(dI <= y) == dI {
		goto aE
	}
aF:
	gp = 1
	gq = aJ + gp
	if gq != l2 {
		aJ = gq
		br = br + gp
		bs = bs + 4
		goto ar
	}
	goto aq
as:
	y = -2
	goto a
at:
	y = -2
	goto a
au:
	y = 0
	goto a
f:
	y = -1
	goto a
e:
	y = aa
	goto a
g:
	gI = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if gI == l {
		goto q
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if gJ == l {
		goto f
	}
	aR = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if c6 != 0 {
		goto aG
	}
	t = aR
	da = k
aH:
	db = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if db != 0 {
		goto aI
	}
	df = l
	Z = aR
aJ:
	if df != da {
		goto aK
	}
	if Z <= t {
		bF = l
		ao = Z
		goto W
	}
	dg = (Z - t) & 7
	if dg == 0 {
		goto aL
	}
	dh = Z
	di = l
	dj = dg
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = 1
	dl = dh - dk
	dm = *(*int32)(unsafe.Add(a, uint32(di)+20))
	dn = dj - dk
	if dn != 0 {
		dh = dl
		di = dm
		dj = dn
		goto aM
	}
	do = dl
	bE = dm
aN:
	if 4294967288 < uint32(t-Z) {
		bF = bE
		ao = t
		goto W
	}
	dp = do
	dq = bE
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+20))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+20))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(gQ)+20))
	ds = dp - 8
	if t < ds {
		dp = ds
		dq = dr
		goto aO
	}
	bF = dr
	ao = t
W:
	if t <= ao {
		bH = k
		goto X
	}
	dt = (t - ao) & 7
	if dt == 0 {
		goto aP
	}
	du = t
	dv = k
	dw = dt
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = 1
	dy = du - dx
	dz = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	dA = dw - dx
	if dA != 0 {
		du = dy
		dv = dz
		dw = dA
		goto aQ
	}
	dB = dy
	bG = dz
aR:
	if 4294967288 < uint32(ao-t) {
		bH = bG
		goto X
	}
	dC = dB
	dD = bG
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = *(*int32)(unsafe.Add(a, uint32(dD)+20))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+20))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+20))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+20))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(gX)+20))
	dF = dC - 8
	if ao < dF {
		dC = dF
		dD = dE
		goto aS
	}
	bH = dE
X:
	K = bH
	L = bF
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if bI == bJ {
		goto aU
	}
	if bI == 0 {
		goto aV
	}
	if bJ != 0 {
		K = bJ
		L = bI
		goto aT
	}
	y = -2
	goto a
H:
	k = c
	l = d
	goto g
C:
	g = aK
	aN = d
	X = aL
	aO = aM
	goto G
Y:
	aK = cV
	aL = cW
	aM = 0
	goto C
aw:
	gy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cV = gy
	cW = 1
	goto Y
ax:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cR != 0 {
		goto aW
	}
	cT = d
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	if bv == 0 {
		goto aY
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if gw != 1 {
		goto aZ
	}
	bw = bv
	cU = 2
a0:
	gx = *(*int32)(unsafe.Add(a, uint32(bw)+40))
	if gx < 0 {
		cV = bw
		cW = cU
		goto Y
	}
	aK = d
	aL = 0
	aM = J
	goto C
av:
	gs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if gs != 1 {
		g = d
		aN = G
		X = G
		aO = J
		goto G
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if 0 <= bt {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= bu {
		goto H
	}
	gt = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if gt != gu {
		goto H
	}
	if bu < bt {
		goto q
	}
	if !(bu <= bt) {
		goto f
	}
	g = d
	aN = 0
	X = G
	aO = J
	goto G
aW:
	aw = cR
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if gv == 1 {
		bw = aw
		cU = 3
		goto a0
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	if cS != 0 {
		aw = cS
		goto a1
	}
	cT = aw
	goto aX
aY:
	aK = d
	aL = G
	aM = J
	goto C
aZ:
	aK = d
	aL = G
	aM = J
	goto C
I:
	gE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gE != 1 {
		k = x
		l = g
		goto g
	}
	gF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if gF != 1 {
		k = x
		l = g
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 0 <= bC {
		k = x
		l = g
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)+40))
	if 0 <= bD {
		k = x
		l = g
		goto g
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g)+32))
	gH = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if gG != gH {
		k = x
		l = g
		goto g
	}
	if bD < bC {
		goto q
	}
	if bD <= bC {
		k = x
		l = g
		goto g
	}
	goto f
y:
	if aO != 0 {
		x = c
		goto I
	}
	Y = c
	an = 0
	bz = ay
	goto U
ay:
	if aP == 2 {
		gz = *(*int32)(unsafe.Add(a, uint32(c)+20))
		Y = gz
		an = 1
		bz = c
		goto U
	}
	if aP != 18 {
		ay = G
		goto y
	}
	goto q
az:
	ax = cX
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if gA == 1 {
		by = ax
		c0 = 3
		goto aB
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	if cY != 0 {
		ax = cY
		goto a2
	}
	cZ = ax
	goto aA
aC:
	if an == X {
		goto a3
	}
	if X < an {
		goto a4
	}
	c3 = -1
a5:
	y = c3
	goto a
a3:
	c1 = bz
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(c1)+28))
	if aQ == 0 {
		aa = c2
		goto e
	}
	if aQ == aN {
		goto q
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if gD != 1 {
		c1 = aQ
		goto a6
	}
	aa = c2
	goto e
a4:
	c3 = 1
	goto a5
V:
	if base.B2i32(X != 3)|base.B2i32(an < 2) != 0 {
		x = Y
		goto I
	}
	c5 = Y
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if bB == 0 {
		x = Y
		goto I
	}
	if bB != g {
		c5 = bB
		goto a7
	}
	aa = -1
	goto e
aG:
	aS = c6
	c7 = aR
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS == l {
		aa = 1
		goto e
	}
	c8 = c7 + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if c9 != 0 {
		aS = c9
		c7 = c8
		goto a8
	}
	t = c8
	da = aS
	goto aH
aI:
	aT = db
	dc = aR
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == aT {
		goto f
	}
	dd = dc + 1
	de = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	if de != 0 {
		aT = de
		dc = dd
		goto a9
	}
	df = aT
	Z = dd
	goto aJ
aK:
	y = -2
	goto a
aL:
	do = Z
	bE = l
	goto aN
aP:
	dB = t
	bG = k
	goto aR
aU:
	dG = 1
	gY = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if L == gY {
		aa = dG
		goto e
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if gZ == L {
		goto f
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if g0 != 1 {
		goto r
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if g1 != 1 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L)+40))
	if 0 <= bK {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)+40))
	if 0 <= bL {
		goto r
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(L)+32))
	g3 = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if g2 != g3 {
		goto r
	}
	if bL < bK {
		goto q
	}
	if bL <= bK {
		goto r
	}
	goto f
aV:
	y = -2
	goto a
r:
	dH = L
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(dH)+24))
	if bM == 0 {
		goto f
	}
	if K != bM {
		dH = bM
		goto ba
	}
	aa = dG
	goto e
aE:
	z = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == z {
		goto bb
	}
	if e == 0 {
		goto bc
	}
	if c == e {
		goto bd
	}
	N = 1
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch g4 - N {
	case 0:
		goto be
	case 1:
		goto bf
	case 2, 3, 6, 7:
		goto bg
	default:
		h = c
		aX = z
		ab = z
		aY = N
	case 17:
		ae = N
		goto h
	}
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 18 < uint32(aZ) {
		aB = z
		goto z
	}
	if int32(1)<<(uint(aZ)%32)&408 == 0 {
		goto bh
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if dP != 0 {
		goto bi
	}
	dR = e
bj:
	bR = *(*int32)(unsafe.Add(a, uint32(dR)+20))
	if bR == 0 {
		aB = e
		goto z
	}
	he = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if he != 1 {
		aB = e
		goto z
	}
	bS = bR
	dS = 2
bk:
	hf = *(*int32)(unsafe.Add(a, uint32(bS)+40))
	if 0 <= hf {
		aB = e
		goto z
	}
	ac = bS
	ap = dS
	bT = e
Z:
	if ac == h {
		goto bl
	}
	if base.B2i32(ap != 3)|base.B2i32(uint32(ab) < 2) != 0 {
		goto aa
	}
	dW = h
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(dW)+20))
	if bU == 0 {
		goto aa
	}
	if bU != ac {
		dW = bU
		goto bm
	}
s:
	B = 1
b:
	if base.B2i32(B == -2)|base.B2i32(0 < B) != 0 {
		aI = z
		goto K
	}
	H = 0
	if c == H {
		goto bn
	}
	if d == 0 {
		goto bo
	}
	if c == d {
		goto bp
	}
	Q = 1
	hH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch hH - Q {
	case 0:
		goto bq
	case 1:
		goto br
	case 2, 3, 6, 7:
		goto bs
	default:
		i = c
		a7 = H
		af = H
		a8 = Q
	case 17:
		ai = Q
		goto i
	}
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 18 < uint32(a9) {
		aE = H
		goto A
	}
	if int32(1)<<(uint(a9)%32)&408 == 0 {
		goto bt
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if eG != 0 {
		goto bu
	}
	eI = d
bv:
	cb = *(*int32)(unsafe.Add(a, uint32(eI)+20))
	if cb == 0 {
		aE = d
		goto A
	}
	hR = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if hR != 1 {
		aE = d
		goto A
	}
	cc = cb
	eJ = 2
bw:
	hS = *(*int32)(unsafe.Add(a, uint32(cc)+40))
	if 0 <= hS {
		aE = d
		goto A
	}
	ag = cc
	ar = eJ
	cd = d
ab:
	if ag == i {
		goto bx
	}
	if base.B2i32(ar != 3)|base.B2i32(uint32(af) < 2) != 0 {
		goto ac
	}
	eN = i
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(eN)+20))
	if ce == 0 {
		goto ac
	}
	if ce != ag {
		eN = ce
		goto by
	}
t:
	D = 1
c:
	fr = 0
	if base.B2i32(D == -2)|base.B2i32(fr <= D) == fr {
		goto bz
	}
	cr = av
	T = int32(uint32(av) >> 1)
	cs = 0
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+T<<2)))
	I = 0
	if c == I {
		goto bB
	}
	if f == 0 {
		goto bC
	}
	if c == f {
		goto bD
	}
	U = 1
	il = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch il - U {
	case 0:
		goto bE
	case 1:
		goto bF
	case 2, 3, 6, 7:
		goto bG
	default:
		j = c
		bh = I
		aj = I
		bi = U
	case 17:
		am = U
		goto j
	}
M:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 18 < uint32(bj) {
		aH = I
		goto B
	}
	if int32(1)<<(uint(bj)%32)&408 == 0 {
		goto bH
	}
	fy = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if fy != 0 {
		goto bI
	}
	fA = f
bJ:
	cx = *(*int32)(unsafe.Add(a, uint32(fA)+20))
	if cx == 0 {
		aH = f
		goto B
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if iv != 1 {
		aH = f
		goto B
	}
	cy = cx
	fB = 2
bK:
	iw = *(*int32)(unsafe.Add(a, uint32(cy)+40))
	if 0 <= iw {
		aH = f
		goto B
	}
	ak = cy
	at = fB
	cz = f
ad:
	if ak == j {
		goto bL
	}
	if base.B2i32(at != 3)|base.B2i32(uint32(aj) < 2) != 0 {
		goto ae
	}
	fF = j
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(fF)+20))
	if cA == 0 {
		goto ae
	}
	if cA != ak {
		fF = cA
		goto bM
	}
u:
	F = 1
d:
	gj = 0
	if base.B2i32(F != -2)&base.B2i32(F <= gj) == gj {
		goto bN
	}
	gl = cr - T
	if uint32(gl) <= 1 {
		goto bO
	}
	gm = cr
	cN = T
	gn = gl
bP:
	cr = gm
	T = int32(uint32(gn)>>1) + cN
	cs = cN
	goto bA
N:
	*(*int32)(unsafe.Add(a, uint32(l0+cO<<2))) = c
	goto aF
K:
	bp = br
	bq = bs
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq+4))) = iY
	if bp == -1 {
		cO = aI
		goto N
	}
	if uint32(aI) <= uint32(bp) {
		bp = bp - 1
		bq = bq - 4
		goto bQ
	}
	cO = aI
	goto N
bb:
	B = -2
	goto b
bc:
	B = -2
	goto b
bd:
	B = 0
	goto b
k:
	B = -1
	goto b
h:
	B = ae
	goto b
l:
	hl = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if hl == o {
		goto s
	}
	hm = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if hm == o {
		goto k
	}
	a1 = 0
	dY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if dY != 0 {
		goto bR
	}
	u = a1
	d2 = n
bS:
	d3 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if d3 != 0 {
		goto bT
	}
	d7 = o
	ad = a1
bU:
	if d7 != d2 {
		goto bV
	}
	if ad <= u {
		bZ = o
		aq = ad
		goto af
	}
	d8 = (ad - u) & 7
	if d8 == 0 {
		goto bW
	}
	d9 = ad
	ea = o
	eb = d8
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = 1
	ed = d9 - ec
	ee = *(*int32)(unsafe.Add(a, uint32(ea)+20))
	ef = eb - ec
	if ef != 0 {
		d9 = ed
		ea = ee
		eb = ef
		goto bX
	}
	eg = ed
	bY = ee
bY:
	if 4294967288 < uint32(u-ad) {
		bZ = bY
		aq = u
		goto af
	}
	eh = eg
	ei = bY
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ei)+20))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+20))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+20))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+20))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+20))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(ht)+20))
	ek = eh - 8
	if u < ek {
		eh = ek
		ei = ej
		goto bZ
	}
	bZ = ej
	aq = u
af:
	if u <= aq {
		b1 = n
		goto ag
	}
	el = (u - aq) & 7
	if el == 0 {
		goto b0
	}
	em = u
	en = n
	eo = el
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = 1
	eq = em - ep
	er = *(*int32)(unsafe.Add(a, uint32(en)+20))
	es = eo - ep
	if es != 0 {
		em = eq
		en = er
		eo = es
		goto b1
	}
	et = eq
	b0 = er
b2:
	if 4294967288 < uint32(aq-u) {
		b1 = b0
		goto ag
	}
	eu = et
	ev = b0
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ev)+20))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+20))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+20))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+20))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+20))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(hA)+20))
	ex = eu - 8
	if aq < ex {
		eu = ex
		ev = ew
		goto b3
	}
	b1 = ew
ag:
	O = b1
	P = bZ
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if b2 == b3 {
		goto b5
	}
	if b2 == 0 {
		goto b6
	}
	if b3 != 0 {
		O = b3
		P = b2
		goto b4
	}
	B = -2
	goto b
O:
	n = e
	o = c
	goto l
D:
	h = aU
	aX = c
	ab = aV
	aY = aW
	goto J
ah:
	aU = dN
	aV = dO
	aW = 0
	goto D
bf:
	hb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dN = hb
	dO = 1
	goto ah
bg:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dJ != 0 {
		goto b7
	}
	dL = c
b8:
	bP = *(*int32)(unsafe.Add(a, uint32(dL)+20))
	if bP == 0 {
		goto b9
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if g9 != 1 {
		goto ca
	}
	bQ = bP
	dM = 2
cb:
	ha = *(*int32)(unsafe.Add(a, uint32(bQ)+40))
	if ha < 0 {
		dN = bQ
		dO = dM
		goto ah
	}
	aU = c
	aV = 0
	aW = N
	goto D
be:
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if g5 != 1 {
		h = c
		aX = z
		ab = z
		aY = N
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= bN {
		goto O
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if 0 <= bO {
		goto O
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if g6 != g7 {
		goto O
	}
	if bO < bN {
		goto s
	}
	if !(bO <= bN) {
		goto k
	}
	h = c
	aX = 0
	ab = z
	aY = N
	goto J
b7:
	az = dJ
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if g8 == 1 {
		bQ = az
		dM = 3
		goto cb
	}
	dK = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if dK != 0 {
		az = dK
		goto cc
	}
	dL = az
	goto b8
b9:
	aU = c
	aV = z
	aW = N
	goto D
ca:
	aU = c
	aV = z
	aW = N
	goto D
P:
	hh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if hh != 1 {
		n = A
		o = h
		goto l
	}
	hi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if hi != 1 {
		n = A
		o = h
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if 0 <= bW {
		n = A
		o = h
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if 0 <= bX {
		n = A
		o = h
		goto l
	}
	hj = *(*int32)(unsafe.Add(a, uint32(h)+32))
	hk = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if hj != hk {
		n = A
		o = h
		goto l
	}
	if bX < bW {
		goto s
	}
	if bX <= bW {
		n = A
		o = h
		goto l
	}
	goto k
z:
	if aY != 0 {
		A = e
		goto P
	}
	ac = e
	ap = 0
	bT = aB
	goto Z
bh:
	if aZ == 2 {
		hc = *(*int32)(unsafe.Add(a, uint32(e)+20))
		ac = hc
		ap = 1
		bT = e
		goto Z
	}
	if aZ != 18 {
		aB = z
		goto z
	}
	goto s
bi:
	aA = dP
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if hd == 1 {
		bS = aA
		dS = 3
		goto bk
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	if dQ != 0 {
		aA = dQ
		goto cd
	}
	dR = aA
	goto bj
bl:
	if ap == ab {
		goto ce
	}
	if ab < ap {
		goto cf
	}
	dV = -1
cg:
	B = dV
	goto b
ce:
	dT = bT
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = -1
	a0 = *(*int32)(unsafe.Add(a, uint32(dT)+28))
	if a0 == 0 {
		ae = dU
		goto h
	}
	if a0 == aX {
		goto s
	}
	hg = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if hg != 1 {
		dT = a0
		goto ch
	}
	ae = dU
	goto h
cf:
	dV = 1
	goto cg
aa:
	if base.B2i32(ab != 3)|base.B2i32(ap < 2) != 0 {
		A = ac
		goto P
	}
	dX = ac
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(dX)+20))
	if bV == 0 {
		A = ac
		goto P
	}
	if bV != h {
		dX = bV
		goto ci
	}
	ae = -1
	goto h
bR:
	a2 = dY
	dZ = a1
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 == o {
		ae = 1
		goto h
	}
	d0 = dZ + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if d1 != 0 {
		a2 = d1
		dZ = d0
		goto cj
	}
	u = d0
	d2 = a2
	goto bS
bT:
	a3 = d3
	d4 = a1
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == a3 {
		goto k
	}
	d5 = d4 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if d6 != 0 {
		a3 = d6
		d4 = d5
		goto ck
	}
	d7 = a3
	ad = d5
	goto bU
bV:
	B = -2
	goto b
bW:
	eg = ad
	bY = o
	goto bY
b0:
	et = u
	b0 = n
	goto b2
b5:
	ey = 1
	hB = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if P == hB {
		ae = ey
		goto h
	}
	hC = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if hC == P {
		goto k
	}
	hD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if hD != 1 {
		goto v
	}
	hE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if hE != 1 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(P)+40))
	if 0 <= b4 {
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O)+40))
	if 0 <= b5 {
		goto v
	}
	hF = *(*int32)(unsafe.Add(a, uint32(P)+32))
	hG = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if hF != hG {
		goto v
	}
	if b5 < b4 {
		goto s
	}
	if b5 <= b4 {
		goto v
	}
	goto k
b6:
	B = -2
	goto b
v:
	ez = P
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ez)+24))
	if b6 == 0 {
		goto k
	}
	if O != b6 {
		ez = b6
		goto cl
	}
	ae = ey
	goto h
bn:
	D = -2
	goto c
bo:
	D = -2
	goto c
bp:
	D = 0
	goto c
m:
	D = -1
	goto c
i:
	D = ai
	goto c
n:
	hY = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if hY == q {
		goto t
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if hZ == q {
		goto m
	}
	bb = 0
	eP = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if eP != 0 {
		goto cm
	}
	v = bb
	eT = p
cn:
	eU = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if eU != 0 {
		goto co
	}
	eY = q
	ah = bb
cp:
	if eY != eT {
		goto cq
	}
	if ah <= v {
		cj = q
		as = ah
		goto ai
	}
	eZ = (ah - v) & 7
	if eZ == 0 {
		goto cr
	}
	e0 = ah
	e1 = q
	e2 = eZ
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = 1
	e4 = e0 - e3
	e5 = *(*int32)(unsafe.Add(a, uint32(e1)+20))
	e6 = e2 - e3
	if e6 != 0 {
		e0 = e4
		e1 = e5
		e2 = e6
		goto cs
	}
	e7 = e4
	ci = e5
ct:
	if 4294967288 < uint32(v-ah) {
		cj = ci
		as = v
		goto ai
	}
	e8 = e7
	e9 = ci
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(e9)+20))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+20))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+20))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+20))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+20))
	fa = *(*int32)(unsafe.Add(a, uint32(h6)+20))
	fb = e8 - 8
	if v < fb {
		e8 = fb
		e9 = fa
		goto cu
	}
	cj = fa
	as = v
ai:
	if v <= as {
		cl = p
		goto aj
	}
	fc = (v - as) & 7
	if fc == 0 {
		goto cv
	}
	fd = v
	fe = p
	ff = fc
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = 1
	fh = fd - fg
	fi = *(*int32)(unsafe.Add(a, uint32(fe)+20))
	fj = ff - fg
	if fj != 0 {
		fd = fh
		fe = fi
		ff = fj
		goto cw
	}
	fk = fh
	ck = fi
cx:
	if 4294967288 < uint32(as-v) {
		cl = ck
		goto aj
	}
	fl = fk
	fm = ck
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(fm)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+20))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+20))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+20))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+20))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+20))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(id)+20))
	fo = fl - 8
	if as < fo {
		fl = fo
		fm = fn
		goto cy
	}
	cl = fn
aj:
	R = cl
	S = cj
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if cm == cn {
		goto cA
	}
	if cm == 0 {
		goto cB
	}
	if cn != 0 {
		R = cn
		S = cm
		goto cz
	}
	D = -2
	goto c
Q:
	p = d
	q = c
	goto n
E:
	i = a4
	a7 = c
	af = a5
	a8 = a6
	goto L
ak:
	a4 = eE
	a5 = eF
	a6 = 0
	goto E
br:
	hO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eE = hO
	eF = 1
	goto ak
bs:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eA != 0 {
		goto cC
	}
	eC = c
cD:
	b9 = *(*int32)(unsafe.Add(a, uint32(eC)+20))
	if b9 == 0 {
		goto cE
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if hM != 1 {
		goto cF
	}
	ca = b9
	eD = 2
cG:
	hN = *(*int32)(unsafe.Add(a, uint32(ca)+40))
	if hN < 0 {
		eE = ca
		eF = eD
		goto ak
	}
	a4 = c
	a5 = 0
	a6 = Q
	goto E
bq:
	hI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if hI != 1 {
		i = c
		a7 = H
		af = H
		a8 = Q
		goto L
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= b7 {
		goto Q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if 0 <= b8 {
		goto Q
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if hJ != hK {
		goto Q
	}
	if b8 < b7 {
		goto t
	}
	if !(b8 <= b7) {
		goto m
	}
	i = c
	a7 = 0
	af = H
	a8 = Q
	goto L
cC:
	aC = eA
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if hL == 1 {
		ca = aC
		eD = 3
		goto cG
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	if eB != 0 {
		aC = eB
		goto cH
	}
	eC = aC
	goto cD
cE:
	a4 = c
	a5 = H
	a6 = Q
	goto E
cF:
	a4 = c
	a5 = H
	a6 = Q
	goto E
R:
	hU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if hU != 1 {
		p = C
		q = i
		goto n
	}
	hV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if hV != 1 {
		p = C
		q = i
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if 0 <= cg {
		p = C
		q = i
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(C)+40))
	if 0 <= ch {
		p = C
		q = i
		goto n
	}
	hW = *(*int32)(unsafe.Add(a, uint32(i)+32))
	hX = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if hW != hX {
		p = C
		q = i
		goto n
	}
	if ch < cg {
		goto t
	}
	if ch <= cg {
		p = C
		q = i
		goto n
	}
	goto m
A:
	if a8 != 0 {
		C = d
		goto R
	}
	ag = d
	ar = 0
	cd = aE
	goto ab
bt:
	if a9 == 2 {
		hP = *(*int32)(unsafe.Add(a, uint32(d)+20))
		ag = hP
		ar = 1
		cd = d
		goto ab
	}
	if a9 != 18 {
		aE = H
		goto A
	}
	goto t
bu:
	aD = eG
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if hQ == 1 {
		cc = aD
		eJ = 3
		goto bw
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	if eH != 0 {
		aD = eH
		goto cI
	}
	eI = aD
	goto bv
bx:
	if ar == af {
		goto cJ
	}
	if af < ar {
		goto cK
	}
	eM = -1
cL:
	D = eM
	goto c
cJ:
	eK = cd
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = -1
	ba = *(*int32)(unsafe.Add(a, uint32(eK)+28))
	if ba == 0 {
		ai = eL
		goto i
	}
	if ba == a7 {
		goto t
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if hT != 1 {
		eK = ba
		goto cM
	}
	ai = eL
	goto i
cK:
	eM = 1
	goto cL
ac:
	if base.B2i32(af != 3)|base.B2i32(ar < 2) != 0 {
		C = ag
		goto R
	}
	eO = ag
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(eO)+20))
	if cf == 0 {
		C = ag
		goto R
	}
	if cf != i {
		eO = cf
		goto cN
	}
	ai = -1
	goto i
cm:
	bc = eP
	eQ = bb
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bc == q {
		ai = 1
		goto i
	}
	eR = eQ + 1
	eS = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	if eS != 0 {
		bc = eS
		eQ = eR
		goto cO
	}
	v = eR
	eT = bc
	goto cn
co:
	bd = eU
	eV = bb
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == bd {
		goto m
	}
	eW = eV + 1
	eX = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if eX != 0 {
		bd = eX
		eV = eW
		goto cP
	}
	eY = bd
	ah = eW
	goto cp
cq:
	D = -2
	goto c
cr:
	e7 = ah
	ci = q
	goto ct
cv:
	fk = v
	ck = p
	goto cx
cA:
	fp = 1
	ie = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if S == ie {
		ai = fp
		goto i
	}
	ig = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if ig == S {
		goto m
	}
	ih = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if ih != 1 {
		goto w
	}
	ii = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ii != 1 {
		goto w
	}
	co = *(*int32)(unsafe.Add(a, uint32(S)+40))
	if 0 <= co {
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)+40))
	if 0 <= cp {
		goto w
	}
	ij = *(*int32)(unsafe.Add(a, uint32(S)+32))
	ik = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if ij != ik {
		goto w
	}
	if cp < co {
		goto t
	}
	if cp <= co {
		goto w
	}
	goto m
cB:
	D = -2
	goto c
w:
	fq = S
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(fq)+24))
	if cq == 0 {
		goto m
	}
	if R != cq {
		fq = cq
		goto cQ
	}
	ai = fp
	goto i
bz:
	aI = av
	goto K
al:
	if uint32(av) < uint32(bo) {
		cO = bo
		goto N
	}
	aI = bo
	goto K
bO:
	bo = T + 1
	goto al
bB:
	F = -2
	goto d
bC:
	F = -2
	goto d
bD:
	F = 0
	goto d
o:
	F = -1
	goto d
j:
	F = am
	goto d
p:
	iC = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if iC == s {
		goto u
	}
	iD = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if iD == s {
		goto o
	}
	bl = 0
	fH = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if fH != 0 {
		goto cR
	}
	w = bl
	fL = r
cS:
	fM = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if fM != 0 {
		goto cT
	}
	fQ = s
	al = bl
cU:
	if fQ != fL {
		goto cV
	}
	if al <= w {
		cF = s
		au = al
		goto am
	}
	fR = (al - w) & 7
	if fR == 0 {
		goto cW
	}
	fS = al
	fT = s
	fU = fR
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = 1
	fW = fS - fV
	fX = *(*int32)(unsafe.Add(a, uint32(fT)+20))
	fY = fU - fV
	if fY != 0 {
		fS = fW
		fT = fX
		fU = fY
		goto cX
	}
	fZ = fW
	cE = fX
cY:
	if 4294967288 < uint32(w-al) {
		cF = cE
		au = w
		goto am
	}
	f0 = fZ
	f1 = cE
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = *(*int32)(unsafe.Add(a, uint32(f1)+20))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+20))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+20))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+20))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+20))
	f2 = *(*int32)(unsafe.Add(a, uint32(iK)+20))
	f3 = f0 - 8
	if w < f3 {
		f0 = f3
		f1 = f2
		goto cZ
	}
	cF = f2
	au = w
am:
	if w <= au {
		cH = r
		goto an
	}
	f4 = (w - au) & 7
	if f4 == 0 {
		goto c0
	}
	f5 = w
	f6 = r
	f7 = f4
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = 1
	f9 = f5 - f8
	ga = *(*int32)(unsafe.Add(a, uint32(f6)+20))
	gb = f7 - f8
	if gb != 0 {
		f5 = f9
		f6 = ga
		f7 = gb
		goto c1
	}
	gc = f9
	cG = ga
c2:
	if 4294967288 < uint32(au-w) {
		cH = cG
		goto an
	}
	gd = gc
	ge = cG
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ge)+20))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+20))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+20))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+20))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+20))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+20))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+20))
	gf = *(*int32)(unsafe.Add(a, uint32(iR)+20))
	gg = gd - 8
	if au < gg {
		gd = gg
		ge = gf
		goto c3
	}
	cH = gf
an:
	V = cH
	W = cF
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(W)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if cI == cJ {
		goto c5
	}
	if cI == 0 {
		goto c6
	}
	if cJ != 0 {
		V = cJ
		W = cI
		goto c4
	}
	F = -2
	goto d
S:
	r = f
	s = c
	goto p
F:
	j = be
	bh = c
	aj = bf
	bi = bg
	goto M
ao:
	be = fw
	bf = fx
	bg = 0
	goto F
bF:
	is = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fw = is
	fx = 1
	goto ao
bG:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fs != 0 {
		goto c7
	}
	fu = c
c8:
	cv = *(*int32)(unsafe.Add(a, uint32(fu)+20))
	if cv == 0 {
		goto c9
	}
	iq = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if iq != 1 {
		goto da
	}
	cw = cv
	fv = 2
db:
	ir = *(*int32)(unsafe.Add(a, uint32(cw)+40))
	if ir < 0 {
		fw = cw
		fx = fv
		goto ao
	}
	be = c
	bf = 0
	bg = U
	goto F
bE:
	im = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if im != 1 {
		j = c
		bh = I
		aj = I
		bi = U
		goto M
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= ct {
		goto S
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if 0 <= cu {
		goto S
	}
	in = *(*int32)(unsafe.Add(a, uint32(c)+32))
	io = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if in != io {
		goto S
	}
	if cu < ct {
		goto u
	}
	if !(cu <= ct) {
		goto o
	}
	j = c
	bh = 0
	aj = I
	bi = U
	goto M
c7:
	aF = fs
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if ip == 1 {
		cw = aF
		fv = 3
		goto db
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if ft != 0 {
		aF = ft
		goto dc
	}
	fu = aF
	goto c8
c9:
	be = c
	bf = I
	bg = U
	goto F
da:
	be = c
	bf = I
	bg = U
	goto F
T:
	iy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if iy != 1 {
		r = E
		s = j
		goto p
	}
	iz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if iz != 1 {
		r = E
		s = j
		goto p
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if 0 <= cC {
		r = E
		s = j
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(E)+40))
	if 0 <= cD {
		r = E
		s = j
		goto p
	}
	iA = *(*int32)(unsafe.Add(a, uint32(j)+32))
	iB = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if iA != iB {
		r = E
		s = j
		goto p
	}
	if cD < cC {
		goto u
	}
	if cD <= cC {
		r = E
		s = j
		goto p
	}
	goto o
B:
	if bi != 0 {
		E = f
		goto T
	}
	ak = f
	at = 0
	cz = aH
	goto ad
bH:
	if bj == 2 {
		it = *(*int32)(unsafe.Add(a, uint32(f)+20))
		ak = it
		at = 1
		cz = f
		goto ad
	}
	if bj != 18 {
		aH = I
		goto B
	}
	goto u
bI:
	aG = fy
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if iu == 1 {
		cy = aG
		fB = 3
		goto bK
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	if fz != 0 {
		aG = fz
		goto dd
	}
	fA = aG
	goto bJ
bL:
	if at == aj {
		goto de
	}
	if aj < at {
		goto df
	}
	fE = -1
dg:
	F = fE
	goto d
de:
	fC = cz
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = -1
	bk = *(*int32)(unsafe.Add(a, uint32(fC)+28))
	if bk == 0 {
		am = fD
		goto j
	}
	if bk == bh {
		goto u
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if ix != 1 {
		fC = bk
		goto dh
	}
	am = fD
	goto j
df:
	fE = 1
	goto dg
ae:
	if base.B2i32(aj != 3)|base.B2i32(at < 2) != 0 {
		E = ak
		goto T
	}
	fG = ak
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(fG)+20))
	if cB == 0 {
		E = ak
		goto T
	}
	if cB != j {
		fG = cB
		goto di
	}
	am = -1
	goto j
cR:
	bm = fH
	fI = bl
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm == s {
		am = 1
		goto j
	}
	fJ = fI + 1
	fK = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if fK != 0 {
		bm = fK
		fI = fJ
		goto dj
	}
	w = fJ
	fL = bm
	goto cS
cT:
	bn = fM
	fN = bl
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == bn {
		goto o
	}
	fO = fN + 1
	fP = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if fP != 0 {
		bn = fP
		fN = fO
		goto dk
	}
	fQ = bn
	al = fO
	goto cU
cV:
	F = -2
	goto d
cW:
	fZ = al
	cE = s
	goto cY
c0:
	gc = w
	cG = r
	goto c2
c5:
	gh = 1
	iS = *(*int32)(unsafe.Add(a, uint32(V)+28))
	if W == iS {
		am = gh
		goto j
	}
	iT = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if iT == W {
		goto o
	}
	iU = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if iU != 1 {
		goto x
	}
	iV = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if iV != 1 {
		goto x
	}
	cK = *(*int32)(unsafe.Add(a, uint32(W)+40))
	if 0 <= cK {
		goto x
	}
	cL = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if 0 <= cL {
		goto x
	}
	iW = *(*int32)(unsafe.Add(a, uint32(W)+32))
	iX = *(*int32)(unsafe.Add(a, uint32(V)+32))
	if iW != iX {
		goto x
	}
	if cL < cK {
		goto u
	}
	if cL <= cK {
		goto x
	}
	goto o
c6:
	F = -2
	goto d
x:
	gi = W
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(gi)+24))
	if cM == 0 {
		goto o
	}
	if V != cM {
		gi = cM
		goto dl
	}
	am = gh
	goto j
bN:
	gk = T - cs
	if 2 <= uint32(gk) {
		gm = T
		cN = cs
		gn = gk
		goto bP
	}
	bo = T
	goto al
}
func Fn5571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, z, g, A, l, e, c, B, C, h, n, o, D, E, p, F int32
	var i, j, q, G, r, s, H, t, u, v, w, x, I, d, y, J int32
	var K, L, f, N, O, P int32
	k = 0
	z = m.G0
	g = z - 16
	m.G0 = g
	if l0 == k {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A != 0 {
		goto a
	}
	l = 27
	if uint32(l) <= uint32(l1) {
		goto d
	}
	e = l1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if B == 2 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5536(m, c+136)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 2
	h = e + 1200
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 12
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto g
	}
	p = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = F - p
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = j
	q = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if q == 0 {
		r = j
		s = h
		goto c
	}
	t = q
	u = j
	v = h
	w = k
	x = i + 128
i:
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	d = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	K = Fn5537(m, t, w, I, d, u, 12, v, 2, d, d, y, d, d, J-y, d, l2, l3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if 0 <= K {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+132))
	O = *(*int32)(unsafe.Add(a, uint32(f)+128))
	m.StepsLeft = b - 1
	Fn5534(m, N, 0, O, 12, f+136)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	e = l
	goto e
c:
	H = *(*int32)(unsafe.Add(a, _consts[30]))
	t = 0
	u = r
	v = s
	w = H
	x = 57625532
	goto i
f:
	r = 0
	s = e + 1200
	goto c
b:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn5569(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	o = Fn5076(m, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = o
	if o == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = E
	goto h
}
func Fn5777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Z, c, d, aa, ab, aT, v, ac, w, x, ad, aU, ae, k, aV, y int32
	var af, z, A, ag, aW, ah, l, aX, aY, aZ, B, ai, C, D, aj, a0 int32
	var ak, n, a1, E, al, F, G, am, a2, an, o, e, a3, ao, p, ap int32
	var a4, aq, ar, g, as, at, H, au, a5, h, q, I, J, K, av, a6 int32
	var aw, ax, ay, L, a7, N, O, az, a8, aA, i, a9, ba, aB, bb, bc int32
	var bd, be, P, aC, Q, R, aD, bf, aE, r, bg, S, aF, T, U, aG int32
	var bh, aH, s, V, aI, aJ, W, aK, X, Y, aL, bi, aM, t, aN, aO int32
	var u, bj, aP, aQ, bk, bl, bm, aR, j, bn, bo, bp, aS, f int32
	Z = 0
	if l0 == Z {
		goto q
	}
	c = l0
	d = Z
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(c)+36))
	ab = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l1 == 0 {
		goto s
	}
	if aa == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if aZ != 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ai = 8697819
	if B == ai {
		goto t
	}
	if B == 0 {
		goto u
	}
	C = B
	D = ai
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aj != a0 {
		goto w
	}
	ak = 1
	if aj != 0 {
		C = C + ak
		D = D + ak
		goto v
	}
	n = 1
f:
	if n == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	E = *(*int32)(unsafe.Add(b, uint32(a1)+8))
	al = 8972078
	if E == al {
		goto x
	}
	if E == 0 {
		goto y
	}
	F = E
	G = al
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if am != a2 {
		goto A
	}
	an = 1
	if am != 0 {
		F = F + an
		G = G + an
		goto z
	}
	o = 1
g:
	if o == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn5520(m, c, 8704108)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	ao = 0
	if e == ao {
		goto h
	}
	p = ao
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = e + p
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	aq = a4 - 9
	ar = 0
	if base.B2i32(23 < uint32(aq))|base.B2i32(int32(1)<<(uint(aq)%32)&8388627 == ar) == ar {
		goto C
	}
	if p == 0 {
		goto D
	}
	h = e
	q = ap
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	switch I {
	case 0:
		L = h
		goto i
	default:
		aw = I
		ax = q
	case 9, 10, 13, 32:
		goto F
	}
G:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(aw)
	ay = 1
	h = h + ay
	q = ax + ay
	goto E
q:
	m.StepsLeft = a
	return 0
H:
	m.StepsLeft = a
	return f
c:
	if ab != 0 {
		c = ab
		d = f
		goto r
	}
	goto H
a:
	bd = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if bd == 0 {
		f = d
		goto c
	}
	be = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if be != 1 {
		f = d
		goto c
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aC = 8719588
	if P == aC {
		goto I
	}
	if P == 0 {
		goto J
	}
	Q = P
	R = aC
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if aD != bf {
		goto L
	}
	aE = 1
	if aD != 0 {
		Q = Q + aE
		R = R + aE
		goto K
	}
	r = 1
j:
	if r == 0 {
		f = d
		goto c
	}
	bg = *(*int32)(unsafe.Add(b, uint32(c)+36))
	S = *(*int32)(unsafe.Add(b, uint32(bg)+8))
	aF = 8972078
	if S == aF {
		goto M
	}
	if S == 0 {
		goto N
	}
	T = S
	U = aF
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if aG != bh {
		goto P
	}
	aH = 1
	if aG != 0 {
		T = T + aH
		U = U + aH
		goto O
	}
	s = 1
k:
	if s == 0 {
		f = d
		goto c
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if V == 0 {
		j = d
		goto d
	}
	aI = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if aI == 0 {
		j = d
		goto d
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(aI)+12))
	if aJ == 0 {
		j = d
		goto d
	}
	W = *(*int32)(unsafe.Add(b, uint32(aJ)+8))
	aK = 8556401
	if W == aK {
		goto Q
	}
	if W == 0 {
		goto R
	}
	X = W
	Y = aK
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if aL != bi {
		goto T
	}
	aM = 1
	if aL != 0 {
		X = X + aM
		Y = Y + aM
		goto S
	}
	t = 1
l:
	if t == 0 {
		j = d
		goto d
	}
	aN = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if aN == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(b, uint32(aN)+12))
	if aO == 0 {
		goto o
	}
	u = aO
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if bj == 1 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(b, uint32(u)+24))
	if aP != 0 {
		u = aP
		goto U
	}
o:
	aQ = 0
W:
	bk = *(*int32)(unsafe.Add(b, uint32(aQ)+12))
	m.StepsLeft = a - 1
	bl = Fn5777(m, bk, l1)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl != 0 {
		goto X
	}
	aR = d
Y:
	j = aR
d:
	bn = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	bo = Fn5777(m, bn, l1)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bo != 0 {
		goto Z
	}
	aS = j
aa:
	f = aS
	goto c
s:
	if aa == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if aT != 1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ac = 8433670
	if v == ac {
		goto ab
	}
	if v == 0 {
		goto ac
	}
	w = v
	x = ac
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if ad != aU {
		goto ae
	}
	ae = 1
	if ad != 0 {
		w = w + ae
		x = x + ae
		goto ad
	}
	k = 1
m:
	if k == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(b, uint32(c)+36))
	y = *(*int32)(unsafe.Add(b, uint32(aV)+8))
	af = 8972078
	if y == af {
		goto af
	}
	if y == 0 {
		goto ag
	}
	z = y
	A = af
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if ag != aW {
		goto ai
	}
	ah = 1
	if ag != 0 {
		z = z + ah
		A = A + ah
		goto ah
	}
	l = 1
n:
	if l == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5484(m, c)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5445(m, c)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	f = 1
	goto c
ab:
	k = 1
	goto m
ac:
	k = 0
	goto m
ae:
	k = 0
	goto m
af:
	l = 1
	goto n
ag:
	l = 0
	goto n
ai:
	l = 0
	goto n
b:
	m.StepsLeft = a
	return 0
t:
	n = 1
	goto f
u:
	n = 0
	goto f
w:
	n = 0
	goto f
x:
	o = 1
	goto g
y:
	o = 0
	goto g
A:
	o = 0
	goto g
aj:
	if e == 0 {
		f = d
		goto c
	}
	if l1 == e {
		goto ak
	}
	if l1 == 0 {
		goto al
	}
	if e == 0 {
		goto am
	}
	N = l1
	O = e
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if az != a8 {
		goto ao
	}
	aA = 1
	if az != 0 {
		N = N + aA
		O = O + aA
		goto an
	}
	i = 1
e:
	if i != 0 {
		goto ap
	}
	aB = d
aq:
	bb = *(*int32)(unsafe.Add(b, _consts[26]))
	m.StepsLeft = a - 1
	m.T0[bb].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	f = aB
	goto c
h:
	goto aj
C:
	p = p + 1
	goto B
i:
	a7 = 0
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(a7)
	goto h
D:
	g = e
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	switch as {
	case 0:
		goto h
	default:
	case 9, 10, 13, 32:
		goto ar
	}
	g = g + 1
	goto p
ar:
	at = as
	H = g
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch at & 255 {
	case 0:
		L = g
		goto i
	default:
	case 9, 10, 13, 32:
		goto at
	}
	g = H
	goto p
at:
	au = H + 1
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	at = a5
	H = au
	goto as
F:
	J = I
	K = q
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch J & 255 {
	case 0:
		L = h
		goto i
	default:
		aw = J
		ax = K
		goto G
	case 9, 10, 13, 32:
	}
	av = K + 1
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	J = a6
	K = av
	goto au
ak:
	i = 1
	goto e
al:
	i = 0
	goto e
am:
	i = 0
	goto e
ao:
	i = 0
	goto e
ap:
	m.StepsLeft = a - 1
	Fn5484(m, c)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5445(m, c)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	aB = 1
	goto aq
I:
	r = 1
	goto j
J:
	r = 0
	goto j
L:
	r = 0
	goto j
M:
	s = 1
	goto k
N:
	s = 0
	goto k
P:
	s = 0
	goto k
Q:
	t = 1
	goto l
R:
	t = 0
	goto l
T:
	t = 0
	goto l
V:
	aQ = u
	goto W
X:
	aR = 1
	goto Y
Z:
	aS = 1
	goto aa
}
func Fn6008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, x, k, f, g, y, c, z, h, A, B, C, D, l, n, o int32
	var E, F, p, q, i, r, G, H, I, J, d, K, j, L, N, O int32
	var P, s, t, u, Q, R, S, v, w int32
	e = 0
	if base.B2i32(l1 == e)|base.B2i32(l2 == e) != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = x
	k = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if k != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q != 0 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if I != 0 {
		goto g
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = v
	w = v
h:
	m.StepsLeft = b
	return w
b:
	w = -1
	goto h
c:
	f = e
	g = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	c = m.T0[y].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	if f == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
l:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p != 0 {
		f = c
		g = p
		goto i
	}
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	h = 0
	if l0 != 0 {
		goto m
	}
	l = h
	n = h
	o = h
n:
	m.StepsLeft = b - 1
	Fn5534(m, o, l, n, 16, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = D
	n = C
	o = B
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c
	goto l
e:
	i = q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if r != 0 {
		i = r
		goto o
	}
	goto f
g:
	J = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	d = m.T0[J].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = d
		*(*int64)(unsafe.Add(a, uint32(d))) = 0
		R = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		S = *(*int32)(unsafe.Add(a, uint32(R)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
		m.StepsLeft = b
		return 0
	}
	j = 0
	if l0 != 0 {
		goto p
	}
	s = j
	t = j
	u = j
q:
	m.StepsLeft = b - 1
	Fn5534(m, u, s, t, 16, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
	m.StepsLeft = b
	return -1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = P
	t = O
	u = N
	goto q
}
func Fn6056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, h, p, q, r, i, j, e, f, s, g, F, t, u, v, w int32
	var x, d, y, z, A, k, l, n, B, G, C, o, D, E int32
	c = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	p = h - 9
	if int32(1)<<(uint(p)%32)&8388627 != 0 {
		goto d
	}
	q = 0
e:
	if q != 0 {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if r != 0 {
		goto g
	}
	A = c
	k = h
h:
	l = 0
	if k == l {
		o = l
		goto a
	}
	n = A + 1
	B = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch B {
	case 0:
		o = l
		goto a
	default:
	case 9, 10, 13, 32:
		goto j
	}
	if l2 != 0 {
		goto k
	}
	C = -1
l:
	o = C
a:
	m.StepsLeft = a
	return o
m:
	if l2 != 0 {
		goto n
	}
	E = 1
o:
	m.StepsLeft = a
	return E
p:
	if l2 != 0 {
		goto q
	}
	D = 1
r:
	m.StepsLeft = a
	return D
d:
	q = base.B2i32(uint32(p) <= 23)
	goto e
f:
	c = c + 1
	goto c
g:
	i = l0
	j = c
	e = r
	f = h
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch f {
	case 0:
		goto p
	default:
	case 9, 10, 13, 32:
		goto t
	}
	w = e & 255
	if uint32(w) < uint32(f) {
		goto u
	}
	if w != f {
		goto m
	}
	d = j + 1
b:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	if z != 0 {
		i = i + 1
		j = d
		e = z
		f = y
		goto s
	}
	A = d
	k = y
	goto h
t:
	if e&255 == 32 {
		goto v
	}
	if uint32(e&255) <= 31 {
		goto w
	}
	if l2 != 0 {
		goto x
	}
	v = 1
y:
	m.StepsLeft = a
	return v
v:
	s = j
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = s + 1
	F = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	t = F - 9
	if 23 < uint32(t) {
		d = g
		goto b
	}
	if int32(1)<<(uint(t)%32)&8388627 != 0 {
		s = g
		goto z
	}
	d = g
	goto b
w:
	if l2 != 0 {
		goto A
	}
	u = -1
B:
	m.StepsLeft = a
	return u
A:
	u = 1
	goto B
x:
	v = -1
	goto y
u:
	if l2 != 0 {
		goto C
	}
	x = -1
D:
	m.StepsLeft = a
	return x
C:
	x = 1
	goto D
j:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	n = n + 1
	B = G
	goto i
k:
	C = 1
	goto l
q:
	D = -1
	goto r
n:
	E = -1
	goto o
}
func Fn6161(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, i, c, o, e, f, j, g, p, u, v, w, x, y, z, d int32
	var A, B, C, D, E, F, k, h, G, q, H, I, J, K, L, N int32
	var r, l, s, n, O, P, Q int32
	_, _, _ = x, D, P
	t = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < t {
		goto a
	}
	i = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = o
	f = i
	j = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g == 32 {
		goto c
	}
	if 2 <= uint32((g-9)&255) {
		goto h
	}
	if g != 10 {
		goto c
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u + p
i:
	r = f + 1
	if r < f {
		goto j
	}
	l = r
k:
	s = 1
	n = e + s
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O != 0 {
		e = n
		f = l
		j = j + s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	P = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	i = l
	goto e
a:
	m.StepsLeft = b
	return
c:
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N + 1
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	if f < 5 {
		d = c
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if v&64 != 0 {
		d = c
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < w-j {
		d = c
		goto d
	}
	m.StepsLeft = b - 1
	x = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = z
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if A&64 != 0 {
		k = d
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 249 < B-C {
		k = d
		goto f
	}
	m.StepsLeft = b - 1
	D = Fn6070(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = F
f:
	h = *(*int32)(unsafe.Add(a, uint32(k)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if G != 60 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if q != 33 {
		goto m
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if I != 45 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if J != 45 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6133(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if L < 2 {
		i = 0
		goto e
	}
	goto a
h:
	if g != 13 {
		goto l
	}
	goto c
b:
	m.StepsLeft = b
	return
m:
	if q != 63 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6134(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto n
j:
	l = 2147483647
	goto k
}
func Fn6206(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, r, s, t, u, v, f, w, x, g, y, z, h, A, B, C int32
	var D, i, E, F, j, G, k, H, I, l, n, o, J, K, c, p int32
	var d, q, L, N int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch r - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	case 11:
		goto j
	case 13:
		goto k
	case 14, 15:
		goto c
	case 16:
		goto l
	case 17:
		goto m
	}
b:
	m.StepsLeft = a - 1
	Fn5445(m, l0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	goto g
h:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+16))
	if n&1 == 0 {
		goto d
	}
	o = n & -2
	J = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, o, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if p == 0 {
		goto b
	}
	d = c
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	if q != 0 {
		d = q
		goto n
	}
	m.StepsLeft = a - 1
	Fn6202(m, p, c, d)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = 0
	goto b
k:
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	if F == 0 {
		goto o
	}
e:
	m.StepsLeft = a - 1
	Fn5444(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return
m:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if i != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 1
	goto b
j:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f != 0 {
		goto r
	}
s:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if g != 0 {
		goto t
	}
u:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if h != 0 {
		goto v
	}
w:
	C = *(*int32)(unsafe.Add(b, _consts[26]))
	m.StepsLeft = a - 1
	m.T0[C].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return
l:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if t == 6 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6204(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5224(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	Fn5449(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
r:
	w = *(*int32)(unsafe.Add(b, _consts[26]))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto s
t:
	y = *(*int32)(unsafe.Add(b, _consts[26]))
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto u
v:
	A = *(*int32)(unsafe.Add(b, _consts[26]))
	m.StepsLeft = a - 1
	m.T0[A].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto w
p:
	m.StepsLeft = a - 1
	Fn5440(m, i)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = 0
	goto q
o:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn5165(m, j, 3038, j)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn5165(m, k, 3038, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, G, c, q, r, H, s, e, f, h, t, u, k, v, d, g int32
	var i, l, I, w, J, K, x, y, z, A, L, B, N, C, O, P int32
	var Q, n, D, o, E, R, F, S, T, U, V, W, X, p int32
	j = 0
	G = m.G0
	c = G - 144
	m.G0 = c
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = int32(*(*int8)(unsafe.Add(b, uint32(q))))
	if uint32(r) <= 127 {
		goto d
	}
	s = 0
e:
	if s != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, C, 8701904)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c))) = P
	m.StepsLeft = a - 1
	Fn11755(m, 55, 103, 8515517, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = C
c:
	m.G0 = c + 144
	m.StepsLeft = a
	return p
h:
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c+32+d))) = uint8(n)
	if g == n {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8701904)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = W
	m.StepsLeft = a - 1
	Fn11755(m, 55, 100, 8515517, c+16)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	p = n
	goto c
d:
	H = int32(*(*uint16)(unsafe.Add(b, uint32(r<<1)+uint32(_consts[31]))))
	s = base.B2i32(3&H != 0)
	goto e
f:
	e = q
	f = j
	h = j
	t = j
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 98 < uint32(f) {
		goto j
	}
	u = 32
	k = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if uint32(k-65) < 26 {
		goto k
	}
	v = k
l:
	*(*uint8)(unsafe.Add(b, uint32(c+u+f))) = uint8(v)
	d = f + 1
	g = h
m:
	i = e + 1
	l = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	if l == 95 {
		e = i
		f = d
		h = g
		goto b
	}
	if uint32(l) <= 127 {
		goto n
	}
	w = 0
o:
	if w != 0 {
		e = i
		f = d
		h = g
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if J != 46 {
		goto h
	}
	if 98 < uint32(d) {
		goto p
	}
	K = 46
	*(*uint8)(unsafe.Add(b, uint32(c+32+d))) = uint8(K)
	x = d + 1
	y = g
q:
	z = e + 2
	A = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	if uint32(A) <= 127 {
		goto r
	}
	B = 0
s:
	if B != 0 {
		e = z
		f = x
		h = y
		t = 1
		goto b
	}
	goto g
j:
	d = f
	g = 1
	goto m
k:
	v = k ^ u
	goto l
n:
	I = int32(*(*uint16)(unsafe.Add(b, uint32(l<<1)+uint32(_consts[31]))))
	w = base.B2i32(7&I != 0)
	goto o
p:
	x = d
	y = 1
	goto q
r:
	L = int32(*(*uint16)(unsafe.Add(b, uint32(A<<1)+uint32(_consts[31]))))
	B = base.B2i32(3&L != 0)
	goto s
a:
	m.StepsLeft = a
	return 0
i:
	D = e
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = D + 1
	E = int32(*(*int8)(unsafe.Add(b, uint32(o))))
	if uint32(E) <= 127 {
		goto u
	}
	F = 0
v:
	if F != 0 {
		D = o
		goto t
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	m.StepsLeft = a - 1
	S = Fn6303(m, l0, c+32, t)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = S
	p = 1
	goto c
u:
	R = int32(*(*uint16)(unsafe.Add(b, uint32(E<<1)+uint32(_consts[31]))))
	F = base.B2i32(8&R != 0)
	goto v
}
func Fn6371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, g, q, r, h, k, l, d, c, e, i, s, y, t, u, z int32
	var A, v, B, C, D, E, F, G, j, w, x, n, o, p int32
	var H, I int64
	f = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g <= f {
		goto h
	}
	q = f
	r = f
	h = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = l1 + 8 + h*24
	l = q
	d = r
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = l0 + l*24
	e = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c+16)))
	if i == 2 {
		goto l
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if y <= h {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(c+8)))
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	if u < t {
		n = e
		o = d
		goto f
	}
	if t != u {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(c+12)))
	A = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if z == A {
		goto m
	}
	v = 1
n:
	if v == i {
		goto o
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c+20))))
	if B&1 != 0 {
		x = d
		goto g
	}
	m.StepsLeft = a
	return -1
h:
	m.StepsLeft = a
	return 0
p:
	m.StepsLeft = a
	return p
b:
	goto p
f:
	if n < g {
		q = n
		r = o
		h = h + 1
		goto i
	}
	p = o
	goto b
q:
	n = e + 1
	o = x
	goto f
l:
	s = e + 1
	if s < g {
		c = c + 24
		e = s
		goto k
	}
	p = d
	goto b
g:
	goto q
e:
	C = *(*int32)(unsafe.Add(b, uint32(c+12)))
	switch C {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
c:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c+20))))
	if G&1 != 0 {
		j = d
		goto d
	}
	m.StepsLeft = a
	return -1
m:
	H = *(*int64)(unsafe.Add(b, uint32(c+24)))
	I = *(*int64)(unsafe.Add(b, uint32(k)+16))
	v = base.B2i32(H != I)
	goto n
o:
	x = d + 1
	goto g
d:
	w = e + 1
	if w < g {
		l = w
		d = j
		goto j
	}
	p = j
	goto b
a:
	j = d + 1
	goto d
r:
	switch i {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto a
	}
s:
	if i == 1 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c+20))))
	if D&1 != 0 {
		j = d
		goto d
	}
	m.StepsLeft = a
	return -1
t:
	F = *(*int32)(unsafe.Add(b, uint32(c+24)))
	if F != 2 {
		goto c
	}
	goto a
u:
	E = *(*int32)(unsafe.Add(b, uint32(c+24)))
	if E != 2 {
		goto a
	}
	goto c
	goto c
}
func Fn6407(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, k, e, c, u, l, n, v, g, w, h, x, i, d, y int32
	var o, z, A, B, p, C, D, q, E, r, f, F, G, H, I, J int32
	var K, L, s, N, O, P, Q, R, S int32
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	t = m.G0
	k = 16
	e = t - k
	m.G0 = e
	m.StepsLeft = b - 1
	c = Fn11758(m, k, 9076928, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if c == 0 {
		f = 0
		goto b
	}
	l = c + 4
	m.StepsLeft = b - 1
	n = Fn11759(m, 1024, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n != 0 {
		i = n
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn11757(m, 1024, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	if g != 0 {
		i = g
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn11761(m, c, 9076928, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = h
b:
	m.G0 = e + 16
	F = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	if F != 0 {
		goto g
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn11771(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn6285(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6406(m, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn11761(m, l0, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	base.MemoryFill(m, i, int32(0), int32(1024))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 15
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	d = Fn11766(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		p = l0 + 32
		C = *(*int32)(unsafe.Add(a, uint32(p)))
		D = *(*int32)(unsafe.Add(a, uint32(e+12)))
		*(*int32)(unsafe.Add(a, uint32(p))) = D
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 16
		q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
		*(*int32)(unsafe.Add(a, uint32(d))) = 3100
		E = *(*int32)(unsafe.Add(a, uint32(q)))
		*(*int32)(unsafe.Add(a, uint32(q))) = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
		r = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = r
		f = r
		goto b
	}
	o = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn11761(m, z, 9076928, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11761(m, c, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = o
	goto b
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn11765(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	Fn11761(m, N, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn11761(m, P, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, a2, A, c, B, i, a3, a4, C, ad, D, E, ae, af, d int32
	var e, f, ag, j, F, G, H, ah, ai, aj, n, I, J, K, L, k int32
	var ak, o, N, al, am, l, p, q, r, s, O, P, an, t, u, ao int32
	var ap, Q, R, S, aq, ar, a5, as, at, au, av, aw, ax, ay, az, aA int32
	var T, U, aB, g, h, V, aC, a6, aD, aE, aF, aG, a7, aH, W, a8 int32
	var aI, X, a9, aJ, Y, aK, aL, aM, Z, v, ba int32
	var aN, aO, bb, bc, aP, bd, be, w, aQ, bf, bg, aR, bh, bi, aS, aa int64
	var aT, aU, bj, bk, aV, ab, aW, bl, bm, aX, bn, bo, x, aY, bp, bq int64
	var aZ, br, bs, a0, a1, ac int64
	_ = a2
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a2 = base.B2i32(y < z)
	if y < z {
		goto c
	}
	A = l2
d:
	c = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if y < z {
		goto e
	}
	B = l1
f:
	i = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	a3 = Fn6517(m, l0, i+1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto g
	}
	if a3 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	if i != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return 1
c:
	A = l1
	goto d
e:
	B = l2
	goto f
g:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b
	return 0
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = c << 2
	D = C + ad
	E = *(*int32)(unsafe.Add(a, uint32(B)))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = 0
	af = 0
	if c <= af {
		goto k
	}
	if 4 <= uint32(c) {
		goto l
	}
	I = C
	J = E
	K = ae
	L = c
	aT = aN
m:
	aU = aT
	k = af
	ak = L
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(K+k))))
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(J+k))))
	aV = bj + (aU + bk)
	*(*uint32)(unsafe.Add(a, uint32(I+k))) = uint32(aV)
	ab = int64(uint64(aV) >> 32)
	o = k + 4
	N = ak - 1
	if N != 0 {
		aU = ab
		k = o
		ak = N
		goto n
	}
	if uint32(L) < 4 {
		ac = ab
		goto a
	}
	al = 0
	am = al
	aW = ab
	l = al
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = l + (I + o)
	q = l + (K + o)
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	r = l + (J + o)
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	aX = bl + (aW + bm)
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(aX)
	s = 4
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(q+s))))
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(r+s))))
	x = 32
	aY = bn + (bo + int64(uint64(aX)>>(uint(x)%64)))
	*(*uint32)(unsafe.Add(a, uint32(p+s))) = uint32(aY)
	O = 8
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(q+O))))
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(r+O))))
	aZ = bp + (bq + int64(uint64(aY)>>(uint(x)%64)))
	*(*uint32)(unsafe.Add(a, uint32(p+O))) = uint32(aZ)
	P = 12
	br = int64(*(*uint32)(unsafe.Add(a, uint32(q+P))))
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(r+P))))
	a0 = br + (bs + int64(uint64(aZ)>>(uint(x)%64)))
	*(*uint32)(unsafe.Add(a, uint32(p+P))) = uint32(a0)
	a1 = int64(uint64(a0) >> (uint(x) % 64))
	an = am + s
	if N != an {
		am = an
		aW = a1
		l = l + 16
		goto o
	}
	ac = a1
a:
	t = base.I32_wrap_i64(ac)
p:
	u = i - c
	if u == 0 {
		Z = D
		v = t
		goto b
	}
	ao = E + ad
	ap = u & 3
	if ap != 0 {
		goto q
	}
	aA = ao
	T = D
	U = t
	aB = u
r:
	if 4294967292 < uint32(c-i) {
		Z = T
		v = U
		goto b
	}
	g = aA
	h = T
	V = U
	aC = aB
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = a6 + V
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	aE = 4
	aF = 0
	aG = base.B2i32(aD == aF) & V
	a7 = *(*int32)(unsafe.Add(a, uint32(g+aE)))
	aH = aG + a7
	*(*int32)(unsafe.Add(a, uint32(h+aE))) = aH
	if aH != 0 {
		goto t
	}
	W = aG
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aI = W + a8
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aI
	if aI != 0 {
		goto v
	}
	X = W
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aJ = X + a9
	*(*int32)(unsafe.Add(a, uint32(h+12))) = aJ
	if aJ != 0 {
		goto x
	}
	Y = X
y:
	aK = 16
	aL = h + aK
	aM = aC - 4
	if aM != 0 {
		g = g + aK
		h = aL
		V = Y
		aC = aM
		goto s
	}
	Z = aL
	v = Y
b:
	*(*int32)(unsafe.Add(a, uint32(Z))) = v
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba + v
	goto j
k:
	t = 0
	goto p
l:
	d = C
	e = E
	f = ae
	ag = c
	aO = aN
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	aP = bb + (aO + bc)
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(aP)
	j = 4
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(f+j))))
	be = int64(*(*uint32)(unsafe.Add(a, uint32(e+j))))
	w = 32
	aQ = bd + be + int64(uint64(aP)>>(uint(w)%64))
	*(*uint32)(unsafe.Add(a, uint32(d+j))) = uint32(aQ)
	F = 8
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(f+F))))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(e+F))))
	aR = bf + bg + int64(uint64(aQ)>>(uint(w)%64))
	*(*uint32)(unsafe.Add(a, uint32(d+F))) = uint32(aR)
	G = 12
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(f+G))))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(e+G))))
	aS = bh + bi + int64(uint64(aR)>>(uint(w)%64))
	*(*uint32)(unsafe.Add(a, uint32(d+G))) = uint32(aS)
	aa = int64(uint64(aS) >> (uint(w) % 64))
	H = 16
	ah = d + H
	ai = f + H
	aj = e + H
	n = ag - j
	if uint32(j) <= uint32(n) {
		d = ah
		e = aj
		f = ai
		ag = n
		aO = aa
		goto z
	}
	if n == 0 {
		ac = aa
		goto a
	}
	I = ah
	J = aj
	K = ai
	L = n
	aT = aa
	goto m
q:
	Q = ao
	R = D
	S = t
	aq = u
	ar = ap
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	as = a5 + S
	*(*int32)(unsafe.Add(a, uint32(R))) = as
	at = 4
	au = R + at
	av = Q + at
	aw = 1
	ax = aq - aw
	ay = base.B2i32(as == 0) & S
	az = ar - aw
	if az != 0 {
		Q = av
		R = au
		S = ay
		aq = ax
		ar = az
		goto A
	}
	aA = av
	T = au
	U = ay
	aB = ax
	goto r
t:
	W = aF
	goto u
v:
	X = 0
	goto w
x:
	Y = 0
	goto y
}
func Fn6638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, f, u, g, v, w, h, x, y, z, i, A, c, B, C int32
	var j, D, d int32
	var k, E, l, F, n, G, o, H, p, I, q, J, r, K, e int64
	if l1 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if g&-257 != 2 {
		goto d
	}
	if 256 <= uint32(g) {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 9 <= uint32(c) {
		goto f
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d == 0 {
		goto g
	}
	if c == 0 {
		e = 0
		goto b
	}
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d))))
	if c == 1 {
		e = k
		goto b
	}
	E = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	l = E | k<<8
	if c == 2 {
		e = l
		goto b
	}
	F = int64(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	n = F | l<<8
	if c == 3 {
		e = n
		goto b
	}
	G = int64(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	o = G | n<<8
	if c == 4 {
		e = o
		goto b
	}
	H = int64(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	p = H | o<<8
	if c == 5 {
		e = p
		goto b
	}
	I = int64(*(*uint8)(unsafe.Add(b, uint32(d)+5)))
	q = I | p<<8
	if c == 6 {
		e = q
		goto b
	}
	J = int64(*(*uint8)(unsafe.Add(b, uint32(d)+6)))
	r = J | q<<8
	if c == 7 {
		e = r
		goto b
	}
	K = int64(*(*uint8)(unsafe.Add(b, uint32(d)+7)))
	e = K | r<<8
b:
	*(*int64)(unsafe.Add(b, uint32(l0))) = e
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8946943)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 786690, f, f)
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
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8946943)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 225, h, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8946943)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 226, i, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8946988)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, 223, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
}
func Fn6827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, c, O, P, w, g, l, Q, R, S, k, n, d, T, e, x int32
	var o, U, y, p, z, V, A, h, q, B, C, W, D, E, f, r int32
	var F, X, G, i, Y, Z, s, t, u, aa, ab, ac, H, I, ad, J int32
	var j, ae, K, af, L, ag, v int32
	N = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	c = Fn6816(m, l1, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)))
	w = P
h:
	if w <= 0 {
		v = 1
		goto c
	}
	g = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(c == l)|base.B2i32(g < l) != 0 {
		k = l
		goto d
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)))
	if Q <= g {
		k = 0
		goto d
	}
	R = *(*int32)(unsafe.Add(b, uint32(c)+4))
	S = *(*int32)(unsafe.Add(b, uint32(R+g<<2)))
	k = S
d:
	n = *(*int32)(unsafe.Add(b, uint32(k)+4))
	d = *(*int32)(unsafe.Add(b, uint32(k)+8))
	m.StepsLeft = a - 1
	T = Fn24553(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn24541(m, d, 44, T+1)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto j
	}
	x = e + 1
	if d == e {
		goto k
	}
	o = 171
	U = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if U == 0 {
		j = o
		goto b
	}
	y = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = y + 1
	z = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	if uint32(z) <= 127 {
		goto m
	}
	A = 0
n:
	if A != 0 {
		y = p
		goto l
	}
	h = d
	q = e - d
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 1
	C = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	if uint32(C) <= 127 {
		goto p
	}
	D = 0
q:
	if D != 0 {
		h = h + B
		q = q - B
		goto o
	}
	E = e
	f = q
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = E - 1
	F = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	if uint32(F) <= 127 {
		goto s
	}
	G = 0
t:
	if G != 0 {
		goto u
	}
	m.StepsLeft = a - 1
	i = Fn11757(m, f+1, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i == 0 {
		j = o
		goto b
	}
	if f != 0 {
		goto v
	}
w:
	Z = 0
	*(*uint8)(unsafe.Add(b, uint32(i+f))) = uint8(Z)
	s = p
	t = i
	u = i
e:
	m.StepsLeft = a - 1
	aa = Fn6586(m, s, n, t)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, u, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if aa != 0 {
		goto x
	}
	j = 171
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, K, 8451157)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, j, L, L)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = K
c:
	m.StepsLeft = a
	return v
a:
	m.StepsLeft = a
	return 0
f:
	j = 172
	goto b
g:
	w = -1
	goto h
j:
	s = d
	t = n
	u = 0
	goto e
k:
	s = x
	t = n
	u = 0
	goto e
m:
	V = int32(*(*uint16)(unsafe.Add(b, uint32(z<<1)+uint32(_consts[31]))))
	A = base.B2i32(8&V != 0)
	goto n
p:
	W = int32(*(*uint16)(unsafe.Add(b, uint32(C<<1)+uint32(_consts[31]))))
	D = base.B2i32(8&W != 0)
	goto q
s:
	X = int32(*(*uint16)(unsafe.Add(b, uint32(F<<1)+uint32(_consts[31]))))
	G = base.B2i32(8&X != 0)
	goto t
u:
	if r != h {
		E = r
		f = f - 1
		goto r
	}
	j = o
	goto b
v:
	base.MemoryCopy(m, i, h, f)
	goto w
x:
	H = 1
	I = g + H
	if c == 0 {
		goto y
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)))
	J = ad
z:
	if J <= I {
		v = H
		goto c
	}
	g = I
	goto i
y:
	J = -1
	goto z
}
func Fn6867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, y, c, g, z, A, h, B, C, i, j, D, E, k, F, G int32
	var l, H, f, I, n, J, K, o, L, N, O, P, p, q, Q, R int32
	var r, S, T, s, t, u, U, V, v, w, W, X, x, e int32
	_, _, _ = z, D, Q
	d = l0
	y = m.G0
	c = y - 48
	m.G0 = c
	if 65536 <= uint32(d) {
		goto c
	}
	if 256 <= uint32(d) {
		goto d
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+47)) = uint8(d)
	if 128 <= uint32(d) {
		goto e
	}
	H = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[32]))))
	f = H & l1
f:
	if f&97 != 0 {
		goto g
	}
	if f&1030 != 0 {
		goto h
	}
	t = 0
	if base.B2i32(l1&1039 == t)|base.B2i32(d != 92) == t {
		goto i
	}
	w = 1
	m.StepsLeft = a - 1
	W = Fn6863(m, l3, c+47, w)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto j
	}
	x = -1
k:
	e = x
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return e
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	g = c + 36
	m.StepsLeft = a - 1
	z = Fn6362(m, g, 11, 8825098, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 10
	m.StepsLeft = a - 1
	B = Fn6863(m, l3, g, h)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto l
	}
	i = -1
m:
	e = i
	goto b
a:
	m.StepsLeft = a
	return 0
l:
	i = h
	goto m
d:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	j = c + 36
	m.StepsLeft = a - 1
	D = Fn6362(m, j, 11, 8825106, c+16)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 6
	m.StepsLeft = a - 1
	F = Fn6863(m, l3, j, k)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto n
	}
	l = -1
o:
	e = l
	goto b
n:
	l = k
	goto o
e:
	f = l1 & 4
	goto f
g:
	if f&8 != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	L = Fn6863(m, l3, 8820903, 1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		e = -1
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn6863(m, l3, c+47, 1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto q
	}
	p = -1
r:
	e = p
	goto b
p:
	if l2 != 0 {
		goto s
	}
t:
	n = 1
	m.StepsLeft = a - 1
	J = Fn6863(m, l3, c+47, n)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto u
	}
	o = -1
v:
	e = o
	goto b
s:
	I = 1
	*(*uint8)(unsafe.Add(b, uint32(l2))) = uint8(I)
	goto t
u:
	o = n
	goto v
q:
	p = 2
	goto r
h:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = d
	q = c + 36
	m.StepsLeft = a - 1
	Q = Fn6362(m, q, 11, 8826425, c+32)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 3
	m.StepsLeft = a - 1
	S = Fn6863(m, l3, q, r)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto w
	}
	s = -1
x:
	e = s
	goto b
w:
	s = r
	goto x
i:
	u = 2
	m.StepsLeft = a - 1
	U = Fn6863(m, l3, 8820859, u)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto y
	}
	v = -1
z:
	e = v
	goto b
y:
	v = u
	goto z
j:
	x = w
	goto k
}
func Fn6923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bn, bo, ah, bp, bq, br, bs, bt, ai, bu, v, w, x, bv, aj, bw int32
	var y, d, ak, al, am, z, an, ao, A, B, ap, aq, C, D, ar, E int32
	var F, as, G, H, at, au, av, aw, ax, ay, az, aA, bx, I, aB, aC int32
	var J, aD, K, L, aE, N, O, aF, P, Q, aG, aH, c, aI, R, S int32
	var aJ, by, bz, bA, T, U, V, aK, bB, bC, bD, W, aL, bE, bF, aM int32
	var aN, X, e, bG, f, aO, g, aP, aQ, bH, aR, bI, aS, aT, h, Y int32
	var bJ, bK, aU, aV, Z, i, bL, j, aW, k, aX, aY, bM, aZ, bN, a0 int32
	var a1, l, aa, bO, bP, a2, a3, a4, ab, n, bQ, o, a5, p, a6, a7 int32
	var bR, a8, bS, a9, ba, q, ac, bb, bc, bT, bU, bd, be, bf, ad, r int32
	var bV, s, bg, t, bh, bi, bW, bj, bX, bk, bl, u, ae, af, bY, bZ int32
	var bm, b0, ag int32
	if l0 == 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bq == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8715577)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ai = 0
	m.StepsLeft = b - 1
	Fn11755(m, 3, 115, ai, ai)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
b:
	ag = 0
i:
	m.StepsLeft = b
	return ag
s:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8715577)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = b - 1
	Fn11755(m, 3, 786690, ah, ah)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
v:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = w - 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bv&4 != 0 {
		goto w
	}
	if w == 0 {
		goto x
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(bx+x<<2)))
	aB = 0
	aC = 16
	J = int32(uint32(I) >> (uint(aC) % 32))
	if J != 0 {
		goto y
	}
	aD = aB
z:
	if J != 0 {
		goto A
	}
	K = I
B:
	L = int32(uint32(K) >> 8)
	if L != 0 {
		goto C
	}
	aE = 0
D:
	if L != 0 {
		goto E
	}
	N = K
F:
	O = int32(uint32(N) >> 4)
	if O != 0 {
		goto G
	}
	aF = 0
H:
	if O != 0 {
		goto I
	}
	P = N
J:
	Q = int32(uint32(P) >> 2)
	if Q != 0 {
		goto K
	}
	aG = 0
L:
	if Q != 0 {
		goto M
	}
	aH = P
N:
	c = x<<5 | base.B2i32(I != aB) | aD | aE | aF | aG + base.B2i32(1 < uint32(aH))
j:
	if c == 1 {
		goto O
	}
	R = c - 2
	S = 0
	if R < S {
		T = S
		goto k
	}
	aJ = int32(uint32(R) >> 5)
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if by <= aJ {
		T = S
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+aJ<<2)))
	T = int32(uint32(bA)>>(uint(R)%32)) & 1
k:
	if T != 0 {
		goto l
	}
	U = c - 3
	V = 0
	if U < V {
		W = V
		goto m
	}
	aK = int32(uint32(U) >> 5)
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bB <= aK {
		W = V
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+aK<<2)))
	W = int32(uint32(bD)>>(uint(U)%32)) & 1
m:
	if W != 0 {
		goto l
	}
	aL = -100
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bE = Fn6921(m, 2, l0, c+1, -1, 0, l2)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto b
	}
	if l1 != 0 {
		goto Q
	}
	aM = 0
R:
	if aM == 0 {
		goto S
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if X != 0 {
		goto T
	}
	e = 1
U:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if X != bG {
		h = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aO < f {
		h = e
		goto c
	}
	if aO <= f {
		goto V
	}
W:
	if X != 0 {
		goto X
	}
	aT = -1
Y:
	h = aT
c:
	Y = h
n:
	if Y < 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bJ = Fn6479(m, l0, l0, l1)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto b
	}
	if l1 != 0 {
		goto Z
	}
	aU = 0
aa:
	if aU == 0 {
		goto ab
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Z != 0 {
		goto ac
	}
	i = 1
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Z != bL {
		l = i
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aW < j {
		l = i
		goto e
	}
	if aW <= j {
		goto ae
	}
af:
	if Z != 0 {
		goto ag
	}
	a1 = -1
ah:
	l = a1
e:
	aa = l
o:
	if aa < 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bO = Fn6479(m, l0, l0, l1)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto d
	}
	goto b
t:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(br == 0) == 0 {
		goto v
	}
	goto u
w:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < aj {
		goto ai
	}
	az = v
aj:
	if w != 0 {
		goto ak
	}
	aA = 0
al:
	c = aA
	goto j
ai:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = bw
	d = x
	ak = v
	al = aj
	am = v
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto an
	}
	z = -1
ao:
	an = 0
	ao = 16
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	B = int32(uint32(A) >> (uint(ao) % 32))
	if B != 0 {
		goto ap
	}
	ap = an
aq:
	aq = 0
	if B != 0 {
		goto ar
	}
	C = A
as:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto at
	}
	ar = aq
au:
	if D != 0 {
		goto av
	}
	E = C
aw:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto ax
	}
	as = 0
ay:
	if F != 0 {
		goto az
	}
	G = E
aA:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto aB
	}
	at = 0
aC:
	if H != 0 {
		goto aD
	}
	au = G
aE:
	if d != 0 {
		goto aF
	}
	av = ap | base.B2i32(A != aq) | ar | as | at + base.B2i32(1 < uint32(au))
aG:
	aw = (z^-1)&32 + ak + av
	ax = 1
	ay = al - ax
	if ay != 0 {
		y = y + 4
		d = d - ax
		ak = aw
		al = ay
		am = z
		goto am
	}
	az = aw
	goto aj
an:
	z = am
	goto ao
ap:
	ap = ao
	goto aq
ar:
	C = B
	goto as
at:
	ar = 8
	goto au
av:
	E = D
	goto aw
ax:
	as = 4
	goto ay
az:
	G = F
	goto aA
aB:
	at = 2
	goto aC
aD:
	au = H
	goto aE
aF:
	av = an
	goto aG
ak:
	aA = az
	goto al
x:
	c = 0
	goto j
y:
	aD = aC
	goto z
A:
	K = J
	goto B
C:
	aE = 8
	goto D
E:
	N = L
	goto F
G:
	aF = 4
	goto H
I:
	P = O
	goto J
K:
	aG = 2
	goto L
M:
	aH = Q
	goto N
O:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI
	ag = 1
	goto i
p:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8715577)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	bm = 0
	m.StepsLeft = b - 1
	Fn11755(m, 3, 113, bm, bm)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
f:
	ag = af
	goto i
l:
	bb = -100
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = 0
	m.StepsLeft = b - 1
	bT = Fn6921(m, 2, l0, c, -1, bc, l2)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		af = bc
		goto f
	}
	bd = bb + 1
	if bd == 0 {
		goto p
	}
	if l1 != 0 {
		goto aI
	}
	be = 0
aJ:
	if be == 0 {
		goto aK
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ad != 0 {
		goto aL
	}
	r = 1
aM:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ad != bV {
		u = r
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bg < s {
		u = r
		goto g
	}
	if bg <= s {
		goto aN
	}
aO:
	if ad != 0 {
		goto aP
	}
	bl = -1
aQ:
	u = bl
g:
	ae = u
q:
	if 0 <= ae {
		bb = bd
		goto aH
	}
	af = 1
	goto f
aR:
	af = 1
	goto f
d:
	a2 = aL + 1
	if a2 == 0 {
		goto p
	}
	if l1 != 0 {
		goto aS
	}
	a3 = 0
aT:
	if a3 == 0 {
		goto aU
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ab != 0 {
		goto aV
	}
	n = 1
aW:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ab != bQ {
		q = n
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a5 < o {
		q = n
		goto h
	}
	if a5 <= o {
		goto aX
	}
aY:
	if ab != 0 {
		goto aZ
	}
	ba = -1
a0:
	q = ba
h:
	ac = q
r:
	if 0 <= ac {
		aL = a2
		goto P
	}
	goto aR
Q:
	aM = l0
	goto R
S:
	if l0 != 0 {
		goto a1
	}
	aN = base.B2i32(l1 != 0)
a2:
	Y = aN
	goto n
a1:
	aN = -1
	goto a2
T:
	e = -1
	goto U
V:
	g = f<<2 - 4
	aP = f + 1
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = aP - 1
	if aQ <= 0 {
		goto a4
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(bH+g)))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(bI+g)))
	if uint32(aS) < uint32(aR) {
		h = e
		goto c
	}
	if uint32(aS) <= uint32(aR) {
		g = g - 4
		aP = aQ
		goto a3
	}
	goto W
a4:
	Y = 0
	goto n
X:
	aT = 1
	goto Y
Z:
	aU = l0
	goto aa
ab:
	if l0 != 0 {
		goto a5
	}
	aV = base.B2i32(l1 != 0)
a6:
	aa = aV
	goto o
a5:
	aV = -1
	goto a6
ac:
	i = -1
	goto ad
ae:
	k = j<<2 - 4
	aX = j + 1
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = aX - 1
	if aY <= 0 {
		goto a8
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(bM+k)))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(bN+k)))
	if uint32(a0) < uint32(aZ) {
		l = i
		goto e
	}
	if uint32(a0) <= uint32(aZ) {
		k = k - 4
		aX = aY
		goto a7
	}
	goto af
a8:
	aa = 0
	goto o
ag:
	a1 = 1
	goto ah
aS:
	a3 = l0
	goto aT
aU:
	if l0 != 0 {
		goto a9
	}
	a4 = base.B2i32(l1 != 0)
ba:
	ac = a4
	goto r
a9:
	a4 = -1
	goto ba
aV:
	n = -1
	goto aW
aX:
	p = o<<2 - 4
	a6 = o + 1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = a6 - 1
	if a7 <= 0 {
		goto bc
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(bR+p)))
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(bS+p)))
	if uint32(a9) < uint32(a8) {
		q = n
		goto h
	}
	if uint32(a9) <= uint32(a8) {
		p = p - 4
		a6 = a7
		goto bb
	}
	goto aY
bc:
	ac = 0
	goto r
aZ:
	ba = 1
	goto a0
aI:
	be = l0
	goto aJ
aK:
	if l0 != 0 {
		goto bd
	}
	bf = base.B2i32(l1 != 0)
be:
	ae = bf
	goto q
bd:
	bf = -1
	goto be
aL:
	r = -1
	goto aM
aN:
	t = s<<2 - 4
	bh = s + 1
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = bh - 1
	if bi <= 0 {
		goto bg
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(bW+t)))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(bX+t)))
	if uint32(bk) < uint32(bj) {
		u = r
		goto g
	}
	if uint32(bk) <= uint32(bj) {
		t = t - 4
		bh = bi
		goto bf
	}
	goto aO
bg:
	ae = 0
	goto q
aP:
	bl = 1
	goto aQ
}
func Fn7257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, g, a3, W, q, h, a4, i, X, j, Y, Z, a5, aa, a6, ab int32
	var ac, k, r, a7, a8, a9, ad, ae, af, ba, bb, bc, ag, ah, ai, bd int32
	var be, bf, aj, s, t, u, bg, ak, bh, v, l, al, am, an, w, ao int32
	var ap, x, y, aq, ar, z, A, as, B, C, at, D, E, au, av, aw int32
	var ax, ay, az, aA, aB, bi, F, aC, aD, G, aE, H, I, aF, J, K int32
	var aG, L, N, aH, aI, e, aJ, n, O, aK, f, d, aL, aM, o, aN int32
	var aO, aP, aQ, aR, p, aS, bj, bk, bl, P, aT, aU, bm, aV, bn, bo int32
	var bp, bq, br, Q, bs, aW, R, bt, bu, bv, S, T, bw, c int32
	var aX, U, aY, bx, by, aZ, bz, V, a0, bA, bB, a1 int64
	_ = a3
	a2 = m.G0
	g = a2 - 16
	m.G0 = g
	a3 = 57121464
	if l0 == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto m
	}
	h = 1
n:
	a4 = *(*int32)(unsafe.Add(a, _consts[33]))
	if q != a4 {
		k = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, _consts[34]))
	if X < i {
		k = h
		goto d
	}
	if X <= i {
		goto o
	}
p:
	if q != 0 {
		goto q
	}
	ac = -1
r:
	k = ac
d:
	r = k
f:
	if r <= 0 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a7 <= 0 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ad = a9 & 1
u:
	if ad != 0 {
		goto v
	}
	ah = 2
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ai == 1 {
		goto w
	}
x:
	aj = base.B2i32(ah|ai == 0)
y:
	c = aj
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
l:
	if l0 != 0 {
		goto z
	}
	W = 1
A:
	r = W
	goto f
z:
	W = -1
	goto A
m:
	h = -1
	goto n
o:
	j = i<<2 - 4
	Y = i + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = Y - 1
	if Z <= 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(a5+j)))
	a6 = *(*int32)(unsafe.Add(a, _consts[35]))
	ab = *(*int32)(unsafe.Add(a, uint32(a6+j)))
	if uint32(ab) < uint32(aa) {
		k = h
		goto d
	}
	if uint32(ab) <= uint32(aa) {
		j = j - 4
		Y = Z
		goto B
	}
	goto p
C:
	r = 0
	goto f
q:
	ac = 1
	goto r
s:
	c = 0
	goto a
D:
	if l3 == 0 {
		goto b
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = t - 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bg&4 != 0 {
		goto E
	}
	if t == 0 {
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(bi+u<<2)))
	aC = 0
	aD = 16
	G = int32(uint32(F) >> (uint(aD) % 32))
	if G != 0 {
		goto G
	}
	aE = aC
H:
	if G != 0 {
		goto I
	}
	H = F
J:
	I = int32(uint32(H) >> 8)
	if I != 0 {
		goto K
	}
	aF = 0
L:
	if I != 0 {
		goto M
	}
	J = H
N:
	K = int32(uint32(J) >> 4)
	if K != 0 {
		goto O
	}
	aG = 0
P:
	if K != 0 {
		goto Q
	}
	L = J
R:
	N = int32(uint32(L) >> 2)
	if N != 0 {
		goto S
	}
	aH = 0
T:
	if N != 0 {
		goto U
	}
	aI = L
V:
	e = u<<5 | base.B2i32(F != aC) | aE | aF | aG | aH + base.B2i32(1 < uint32(aI))
g:
	if e < 513 {
		n = 64
		goto e
	}
	if uint32(e) < 1025 {
		n = 128
		goto e
	}
	if uint32(e) < 2049 {
		n = 384
		goto e
	}
	if uint32(e) < 4097 {
		goto W
	}
	aJ = 2048
X:
	n = aJ
e:
	O = 10844242
	aK = n - 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	aX = 0
	if f == 0 {
		goto Z
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d <= 0 {
		goto aa
	}
	U = base.I64_extend_i32_u(f)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 1 {
		goto ab
	}
	aR = d
	a0 = aX
ac:
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(aL+aR<<2-4))))
	bB = base.I64_rem_u_s(bA|a0<<32, U)
	a1 = bB
ad:
	p = base.I32_wrap_i64(a1)
h:
	switch p + 1 {
	case 0:
		c = p
		goto a
	case 1:
		goto ae
	default:
	}
	aT = aK - 1
	if aT != 0 {
		O = O + 2
		aK = aT
		goto Y
	}
	if l4 == 0 {
		goto b
	}
	aU = -1
	bm = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch bm - 1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		c = aU
		goto a
	}
t:
	ad = 0
	goto u
v:
	ae = 3
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if af == 1 {
		goto ah
	}
ai:
	ag = base.B2i32(ae|af == 0)
aj:
	if ag == 0 {
		goto D
	}
	c = 1
	goto a
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = base.B2i32(bc == 0)
	goto aj
ah:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb == ae {
		goto ak
	}
	goto ai
al:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = base.B2i32(bf == 0)
	goto y
w:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if be == ah {
		goto al
	}
	goto x
b:
	if l2 != 0 {
		aW = l2
		R = 0
		goto i
	}
	m.StepsLeft = b - 1
	Q = Fn6443(m)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	if Q != 0 {
		aW = Q
		R = Q
		goto i
	}
	S = 0
	T = -1
j:
	m.StepsLeft = b - 1
	Fn6446(m, S)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	c = T
	goto a
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < ak {
		goto am
	}
	aA = s
an:
	if t != 0 {
		goto ao
	}
	aB = 0
ap:
	e = aB
	goto g
am:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = bh
	l = u
	al = s
	am = ak
	an = s
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto ar
	}
	w = -1
as:
	ao = 0
	ap = 16
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	y = int32(uint32(x) >> (uint(ap) % 32))
	if y != 0 {
		goto at
	}
	aq = ao
au:
	ar = 0
	if y != 0 {
		goto av
	}
	z = x
aw:
	A = int32(uint32(z) >> 8)
	if A != 0 {
		goto ax
	}
	as = ar
ay:
	if A != 0 {
		goto az
	}
	B = z
aA:
	C = int32(uint32(B) >> 4)
	if C != 0 {
		goto aB
	}
	at = 0
aC:
	if C != 0 {
		goto aD
	}
	D = B
aE:
	E = int32(uint32(D) >> 2)
	if E != 0 {
		goto aF
	}
	au = 0
aG:
	if E != 0 {
		goto aH
	}
	av = D
aI:
	if l != 0 {
		goto aJ
	}
	aw = aq | base.B2i32(x != ar) | as | at | au + base.B2i32(1 < uint32(av))
aK:
	ax = (w^-1)&32 + al + aw
	ay = 1
	az = am - ay
	if az != 0 {
		v = v + 4
		l = l - ay
		al = ax
		am = az
		an = w
		goto aq
	}
	aA = ax
	goto an
ar:
	w = an
	goto as
at:
	aq = ap
	goto au
av:
	z = y
	goto aw
ax:
	as = 8
	goto ay
az:
	B = A
	goto aA
aB:
	at = 4
	goto aC
aD:
	D = C
	goto aE
aF:
	au = 2
	goto aG
aH:
	av = E
	goto aI
aJ:
	aw = ao
	goto aK
ao:
	aB = aA
	goto ap
F:
	e = 0
	goto g
G:
	aE = aD
	goto H
I:
	H = G
	goto J
K:
	aF = 8
	goto L
M:
	J = I
	goto N
O:
	aG = 4
	goto P
Q:
	L = K
	goto R
S:
	aH = 2
	goto T
U:
	aI = N
	goto V
W:
	aJ = 1024
	goto X
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aS == 1 {
		goto aL
	}
aM:
	P = base.B2i32(f|aS == 0)
k:
	c = P
	goto a
Z:
	p = -1
	goto h
aa:
	p = 0
	goto h
ab:
	aM = d & 2147483646
	o = d<<2 + aL - 8
	aN = d
	aY = aX
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	by = int64(*(*uint32)(unsafe.Add(a, uint32(o+4))))
	aZ = 32
	bz = base.I64_rem_u_s(by|aY<<(uint(aZ)%64), U)
	V = base.I64_rem_u_s(bx|bz<<(uint(aZ)%64), U)
	aO = 2
	aP = aN - aO
	aQ = aM - aO
	if aQ != 0 {
		aM = aQ
		o = o - 8
		aN = aP
		aY = V
		goto aN
	}
	if d&1 == 0 {
		a1 = V
		goto ad
	}
	aR = aP
	a0 = V
	goto ac
aO:
	if f == 0 {
		goto aP
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = base.B2i32(bl == 0)
	goto k
aL:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk == f {
		goto aO
	}
	goto aM
aP:
	P = 1
	goto k
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, 1, -1, l4)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	if bq == 0 {
		c = aU
		goto a
	}
	goto b
af:
	aV = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aV == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32, int32, int32))(m, 1, -1, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	bt = Fn7258(m, l0, l1, aW, l4, 0, g+12)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	if bt == 0 {
		S = R
		T = -1
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = R
	T = base.B2i32(bv == 3)
	goto j
}
func Fn7617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, e, c, r, s, g, t, h, u, i, v, j, w, x, y, f int32
	var z, k, A, B, C, D, l, E, F, G, H, I, J, n, K, L int32
	var N, o, p, O, P, Q, R, S, T, d int32
	_, _ = A, L
	q = m.G0
	e = q - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if h&2048 != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	if x != 256 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if y == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if f == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)+100))
	if z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = h | 2048
	k = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	A = Fn6324(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+24))
	D = *(*int32)(unsafe.Add(b, uint32(f)+100))
	m.StepsLeft = a - 1
	l = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, C, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < l {
		goto e
	}
	m.StepsLeft = a - 1
	F = Fn6326(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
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
	Fn11754(m, 9076928, 0, 8401846)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if k != 0 {
		goto h
	}
	n = 9076928
i:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(e))) = J
	m.StepsLeft = a - 1
	Fn11755(m, 6, 234, 8515863, e)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	L = Fn6327(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = l
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8401846)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 134, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		d = -1
		goto b
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, i, 8401846)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 188, j, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = i
	goto b
d:
	m.StepsLeft = a - 1
	Q = Fn7613(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= 0 {
		goto j
	}
	m.StepsLeft = a - 1
	S = Fn7616(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = S
	goto b
c:
	o = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(o)+112))
	if p == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	O = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
	goto b
h:
	n = k
	goto i
j:
	d = -1
	goto b
}
func Fn7644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, c, r, s, t, u, v, h, d, w, x, y, i, z, j int32
	var A, B, C, D, k, E, l, e, F, n, G, H, I, J, K, L int32
	var o, N, O, f, p, P int32
	g = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if g != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	c = Fn11758(m, 12, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	if l0 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	t = Fn6583(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 746 {
		goto j
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 0 {
		j = h
		goto e
	}
	m.StepsLeft = a - 1
	d = Fn6267(m, 3558)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	if d != 0 {
		j = d
		goto e
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8719767)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 34, 524299, i, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return 0
h:
	q = *(*int32)(unsafe.Add(b, uint32(l3)))
	if uint32(g) <= uint32(q) {
		goto d
	}
	goto i
a:
	m.StepsLeft = a
	return 0
c:
	if l4 != 0 {
		goto k
	}
l:
	I = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = I + 1
	if l2 == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = J + 1
	m.StepsLeft = a
	return c
j:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	goto c
e:
	m.StepsLeft = a - 1
	A = Fn6275(m, j, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8719767)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11755(m, 34, 524303, k, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8719767)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11755(m, 34, 524303, o, o)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == O {
		goto n
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = p - 1
g:
	goto b
k:
	l = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	if l == 0 {
		goto o
	}
	n = l
p:
	m.StepsLeft = a - 1
	G = Fn6275(m, n, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto f
	}
	goto l
o:
	m.StepsLeft = a - 1
	e = Fn6267(m, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+16)) = e
	if e == 0 {
		goto f
	}
	n = e
	goto p
m:
	m.StepsLeft = a
	return c
n:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	goto b
}
func Fn7764(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, E, ah, F, ai, e, aj, ak, f, G, al, H, am, g, an, ao int32
	var h, I, ap, J, aq, i, ar, as, j, K, at, L, au, k, av, aw int32
	var l, N, ax, O, ay, n, az, aA, o, P, aB, Q, aC, p, aD, aE int32
	var q, R, aF, S, aG, r, aH, aI, s, T, aJ, U, aK, t, aL, aM int32
	var u, V, aN, W, aO, v, aP, aQ, w, X, aR, Y, aS, x, aT, aU int32
	var y, Z, aV, aa, aW, z, aX, aY, A, ab, aZ, ac, a0, ad, B, a1 int32
	var a2, C, ae, a3, af, a4, ag, D, a5, a6, d int32
	c = 0
	if base.B2i32(l1 == c)|0 != 0 {
		e = c
		goto c
	}
	E = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah <= E {
		e = c
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F == 0 {
		e = c
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	e = int32(uint32(ai)>>7) & 1
c:
	if e != 0 {
		goto z
	}
	h = 0
	if base.B2i32(l1 == h)|0 != 0 {
		i = h
		goto d
	}
	I = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap <= I {
		i = h
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		i = h
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(J+I))))
	i = int32(uint32(aq)>>6) & 1
d:
	if i == 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	ar = Fn6344(m, l0, 8863025)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		d = c
		goto b
	}
C:
	j = 0
	if base.B2i32(l1 == j)|0 != 0 {
		k = j
		goto e
	}
	K = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at <= K {
		k = j
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		k = j
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L+K))))
	k = int32(uint32(au)>>5) & 1
e:
	if k == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	av = Fn6344(m, l0, 9034615)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto r
	}
	d = c
b:
	m.StepsLeft = b
	return d
f:
	d = 1
	goto b
s:
	m.StepsLeft = b - 1
	a5 = Fn6344(m, l0, 8835606)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		d = c
		goto b
	}
	goto f
D:
	C = 0
	if base.B2i32(l1 == C)|0 != 0 {
		D = C
		goto g
	}
	ae = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a3 <= ae {
		D = C
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if af == 0 {
		D = C
		goto g
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(af+ae))))
	ag = 1
	D = int32(uint32(a4)>>(uint(ag)%32)) & ag
g:
	if D == 0 {
		goto f
	}
	goto s
t:
	A = 0
	if base.B2i32(l1 == A)|0 != 0 {
		B = A
		goto h
	}
	ab = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aZ <= ab {
		B = A
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac == 0 {
		B = A
		goto h
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+ab))))
	ad = 1
	B = int32(uint32(a0)>>(uint(ad)%32)) & ad
h:
	if B == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	a1 = Fn6344(m, l0, 9034615)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto s
	}
	d = c
	goto b
u:
	m.StepsLeft = b - 1
	aX = Fn6344(m, l0, 8875644)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		d = c
		goto b
	}
	goto t
E:
	y = 0
	if base.B2i32(l1 == y)|0 != 0 {
		z = y
		goto i
	}
	Z = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aV <= Z {
		z = y
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		z = y
		goto i
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aa+Z))))
	z = int32(uint32(aW)>>2) & 1
i:
	if z == 0 {
		goto D
	}
	goto u
v:
	w = 0
	if base.B2i32(l1 == w)|0 != 0 {
		x = w
		goto j
	}
	X = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aR <= X {
		x = w
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		x = w
		goto j
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Y+X))))
	x = int32(uint32(aS)>>2) & 1
j:
	if x == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aT = Fn6344(m, l0, 9034615)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto u
	}
	d = c
	goto b
w:
	m.StepsLeft = b - 1
	aP = Fn6344(m, l0, 8828267)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		d = c
		goto b
	}
	goto v
F:
	u = 0
	if base.B2i32(l1 == u)|0 != 0 {
		v = u
		goto k
	}
	V = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aN <= V {
		v = u
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == 0 {
		v = u
		goto k
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(W+V))))
	v = int32(uint32(aO)>>3) & 1
k:
	if v == 0 {
		goto E
	}
	goto w
x:
	s = 0
	if base.B2i32(l1 == s)|0 != 0 {
		t = s
		goto l
	}
	T = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aJ <= T {
		t = s
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		t = s
		goto l
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(U+T))))
	t = int32(uint32(aK)>>3) & 1
l:
	if t == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aL = Fn6344(m, l0, 9034615)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto w
	}
	d = c
	goto b
y:
	m.StepsLeft = b - 1
	aH = Fn6344(m, l0, 8896934)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		d = c
		goto b
	}
	goto x
G:
	q = 0
	if base.B2i32(l1 == q)|0 != 0 {
		r = q
		goto m
	}
	R = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aF <= R {
		r = q
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if S == 0 {
		r = q
		goto m
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(S+R))))
	r = int32(uint32(aG)>>4) & 1
m:
	if r == 0 {
		goto F
	}
	goto y
q:
	o = 0
	if base.B2i32(l1 == o)|0 != 0 {
		p = o
		goto n
	}
	P = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB <= P {
		p = o
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == 0 {
		p = o
		goto n
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Q+P))))
	p = int32(uint32(aC)>>4) & 1
n:
	if p == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aD = Fn6344(m, l0, 9034615)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto y
	}
	d = c
	goto b
r:
	m.StepsLeft = b - 1
	az = Fn6344(m, l0, 8885448)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		d = c
		goto b
	}
	goto q
A:
	l = 0
	if base.B2i32(l1 == l)|0 != 0 {
		n = l
		goto o
	}
	N = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax <= N {
		n = l
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		n = l
		goto o
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O+N))))
	n = int32(uint32(ay)>>5) & 1
o:
	if n == 0 {
		goto G
	}
	goto r
z:
	m.StepsLeft = b - 1
	aj = Fn6344(m, l0, 8862523)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		d = c
		goto b
	}
	f = 0
	if base.B2i32(l1 == f)|0 != 0 {
		g = f
		goto p
	}
	G = 0
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if al <= G {
		g = f
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		g = f
		goto p
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(H+G))))
	g = int32(uint32(am)>>6) & 1
p:
	if g == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	an = Fn6344(m, l0, 9034615)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto B
	}
	d = c
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn7797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, H, j, I, J, p, k, q, r, K, L, s, N, O, P, Q int32
	var R, S, ac, T, U, ad, t, V, u, v, w, l, W, x, y, d int32
	var ae, af, z, ag, ah, ai, aj, X, ak, al, am, an, c, n, ao, ap int32
	var Y, aq, Z, A, B, ar, as, at, C, au, g, o, av, e, aw, aa int32
	var D, E, F, ax, ay, ab, az, h, i, aA, aB, G int32
	f = 0
	H = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if H == f {
		D = f
		E = f
		F = 124
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	I = 8700850
	J = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if J == 0 {
		goto g
	}
	p = j + 1
	k = I
	q = 7
	r = J
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 0
	L = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(q == K)|(base.B2i32(r != L)|base.B2i32(L == K)) != 0 {
		P = k
		Q = r
		goto i
	}
	s = 1
	N = k + s
	O = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if O != 0 {
		p = p + s
		k = N
		q = q - s
		r = O
		goto h
	}
	P = N
	Q = 0
i:
	R = P
	S = Q
j:
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if S-ac == 0 {
		goto k
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	V = int32(*(*uint8)(unsafe.Add(b, _consts[36])))
	if base.B2i32(t == 0)|base.B2i32(t != V) != 0 {
		x = t
		y = V
		goto e
	}
	u = j + 1
	v = 8700949
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if l == 0 {
		x = l
		y = w
		goto e
	}
	W = 1
	if l == w {
		u = u + W
		v = v + W
		goto l
	}
	x = l
	y = w
e:
	if x-y != 0 {
		G = f
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn6602(m, 57158600)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if d == 0 {
		G = -1
		goto d
	}
	af = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	z = Fn7791(m, l1, af)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if z == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	al = Fn8517(m, d, z)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7792(m, l1, z)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	n = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	m.StepsLeft = a - 1
	Fn6873(m, d)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if al == 0 {
		h = c
		i = n
		goto b
	}
	if c == 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(b, uint32(c)))
	Y = ap
o:
	if Y <= 0 {
		h = c
		i = n
		goto b
	}
	if c == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(b, uint32(c)))
	Z = aq
q:
	A = Z - 1
	B = 0
	if base.B2i32(c == B)|base.B2i32(A < B) != 0 {
		C = B
		goto f
	}
	ar = *(*int32)(unsafe.Add(b, uint32(c)))
	if ar <= A {
		C = 0
		goto f
	}
	as = *(*int32)(unsafe.Add(b, uint32(c)+4))
	at = *(*int32)(unsafe.Add(b, uint32(as+A<<2)))
	C = at
f:
	au = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if au != 0 {
		goto r
	}
	g = 0
	o = c
s:
	av = *(*int32)(unsafe.Add(b, uint32(l0)))
	if av != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	e = Fn6602(m, 57178612)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	if e == 0 {
		goto u
	}
	if g != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = o
	aa = 1
	*(*int32)(unsafe.Add(b, uint32(e))) = aa
	m.StepsLeft = a
	return aa
d:
	m.StepsLeft = a
	return G
b:
	m.StepsLeft = a - 1
	Fn6278(m, i, 3457)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6278(m, h, 3207)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = -1
	goto d
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8701516)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11755(m, 34, F, ab, ab)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	h = D
	i = E
	goto b
r:
	D = c
	E = n
	F = 161
	goto c
g:
	R = I
	S = 0
	goto j
k:
	T = 0
	m.StepsLeft = a - 1
	U = Fn7799(m, l1, H)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if U != 0 {
		g = U
		o = T
		goto s
	}
	h = T
	i = f
	goto b
a:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a - 1
	Fn6873(m, d)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8701516)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	X = 0
	m.StepsLeft = a - 1
	Fn11755(m, 34, 150, X, X)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
n:
	Y = -1
	goto o
p:
	Z = -1
	goto q
t:
	D = o
	E = g
	F = 160
	goto c
u:
	h = o
	i = g
	goto b
v:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	m.StepsLeft = a
	return 1
}
func Fn8195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, n, c, e, f, o, p, q, r, s, t, u, v, w, x, y int32
	var j, z, A, g, B, C, h, D, E, F, G, H, I, J, K, k int32
	var L, l, N, O, P, Q, R, S, T, U, V, W, d int32
	i = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	m.StepsLeft = b - 1
	f = Fn8255(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f <= 407 {
		goto e
	}
	if f == 408 {
		goto f
	}
	if f != 920 {
		goto d
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	switch s - 2 {
	case 0:
		goto h
	default:
		d = 0
	case 3:
		goto i
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b - 1
	T = Fn8172(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn11761(m, V, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = T
	goto b
i:
	m.StepsLeft = b - 1
	O = Fn8254(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn7285(m, O, c+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = Q
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = S
	goto c
d:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, k, 8403648)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 224, l, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = k
	goto b
f:
	j = 0
	z = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A != 5 {
		d = j
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn7250(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	h = Fn6442(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if h == 0 {
		d = j
		goto b
	}
	m.StepsLeft = b - 1
	G = Fn6944(m, E, F, 2, c+12, h)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = G
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = I
	m.StepsLeft = b - 1
	Fn6446(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	w = Fn8251(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(w)+64))
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = y
		goto c
	}
a:
	m.StepsLeft = b
	return 0
e:
	if f == 28 {
		goto g
	}
	if f != 116 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q == 2 {
		goto j
	}
	d = 0
	goto b
h:
	m.StepsLeft = b - 1
	t = Fn8254(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(t)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	goto c
}
func Fn8237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, e, A, B, o, C, D, E, F, G, H, I, i, J, j int32
	var p, q, k, g, l, K, L, N, h, O, r, P, Q, n, s, t int32
	var u, R, S, c, T, v, U, w, V, x, W, X, y, Y, f int32
	d = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	if base.B2i32(l1 == d)|base.B2i32(l4 == d) == d {
		goto f
	}
	if l0 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn8241(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != H {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != 0 {
		f = 1
		goto b
	}
c:
	i = e + 12
	if l2 != 0 {
		goto j
	}
	u = 0
	if l1 == u {
		c = u
		goto d
	}
	m.StepsLeft = b - 1
	R = Fn8849(m, i, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
d:
	if l4|c == 0 {
		goto k
	}
	x = 1
	if l0 == 0 {
		f = x
		goto b
	}
	if l4 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if c != 0 {
		goto n
	}
	y = -1
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
p:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Y
	f = x
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
f:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8688150)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 786691, o, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		f = d
		goto b
	}
a:
	m.StepsLeft = b
	return 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if E == 0 {
		goto i
	}
	goto h
j:
	if l3 == -1 {
		goto q
	}
	j = l3
r:
	if i != 0 {
		goto s
	}
t:
	p = *(*int32)(unsafe.Add(a, _consts[37]))
	if p != 0 {
		goto u
	}
	k = 15
v:
	g = k
	l = k<<2 + 57198044
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= 15 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	N = Fn6280(m, L, g-16)
	a = m.M
	b = m.StepsLeft
	h = N
y:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if O&1 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	P = Fn24553(m, r)
	a = m.M
	b = m.StepsLeft
	if P != j {
		goto e
	}
	m.StepsLeft = b - 1
	Q = Fn6321(m, r, l2, j)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		t = h
		goto z
	}
e:
	n = 1
	s = g - n
	if uint32(n) < uint32(s+n) {
		g = s
		l = l - 4
		goto w
	}
A:
	t = 0
z:
	c = t
	goto d
q:
	m.StepsLeft = b - 1
	J = Fn24553(m, l2)
	a = m.M
	b = m.StepsLeft
	j = J
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto t
u:
	m.StepsLeft = b - 1
	q = Fn6279(m, p)
	a = m.M
	b = m.StepsLeft
	if q < -14 {
		goto A
	}
	k = q + 15
	goto v
x:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	h = K
	goto y
k:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, v, 8688150)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = b - 1
	Fn11755(m, 6, 156, w, w)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = v
	goto b
l:
	W = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = W + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l4
	goto m
n:
	if l1 != 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	y = X
	goto o
}
func Fn8501(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, h, x, i, y, j, z, A, k, B, l, C, n, d int32
	var D, E, o, F, G, H, I, p, g, J, K, L, N, q, O, r int32
	var P, Q, R, s, t, S, f, T, U, V, W, X, u, Y, Z, e int32
	v = m.G0
	c = v - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	j = Fn6267(m, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	if j == 0 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = l0 + base.B2i32(n == 45)
	D = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if D != 48 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if E|32 != 120 {
		goto c
	}
	o = d + 2
	m.StepsLeft = a - 1
	F = Fn6567(m, c+12, o)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = o
	g = F
f:
	if g != 0 {
		goto g
	}
h:
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6513(m, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, q, 8857437)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11755(m, 34, 100, r, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = q
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, h, 8857437)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 34, 109, i, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = h
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, k, 8857437)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11755(m, 34, 524291, l, l)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = k
	goto b
i:
	if n == 45 {
		goto j
	}
	s = 1
k:
	t = 0
	S = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	f = Fn6641(m, S, t)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6513(m, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	if s == 0 {
		goto m
	}
n:
	e = f
	goto b
c:
	m.StepsLeft = a - 1
	H = Fn6568(m, c+12, d)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = d
	g = H
	goto f
g:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(p+g))))
	if J == 0 {
		goto i
	}
	goto h
j:
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	R = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	s = base.B2i32(base.B2i32(R == 0) != 0)
	goto k
l:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8857437)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11755(m, 34, 101, u, u)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = t
	goto b
m:
	Z = *(*int32)(unsafe.Add(b, uint32(f)+4))
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = Z | 256
	goto n
}
func Fn8755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, g, p, q, r, s, f, t, j, u, v, w, x, y, z int32
	var A, B, C, D, E, e, l, h, F, i, G, H, k, I, J, K int32
	var L, N, d int32
	var n, O, P int64
	o = m.G0
	c = o - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = l3
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	p = Fn8716(m, g, c+212)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if r != 6 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if s == 0 {
		goto h
	}
	e = c + 32
	l = c + 80
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 128
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8754141
	h = c + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(h))) = n
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = F
	O = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = P
	i = 0
	m.StepsLeft = b - 1
	G = Fn8433(m, g, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		d = i
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if k == 0 {
		d = i
		goto b
	}
	if l3 != 0 {
		goto i
	}
j:
	if l4 != 0 {
		goto k
	}
c:
	d = 3
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
f:
	d = 0
	goto b
g:
	d = 2
	goto b
d:
	m.StepsLeft = b - 1
	Fn6432(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = 0
	goto b
h:
	m.StepsLeft = b - 1
	f = Fn8735(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		d = 0
		goto b
	}
	if l4 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn6430(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	v = Fn6573(m, 912)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn8044(m, l4, v, 16, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6432(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6432(m, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	goto b
e:
	m.StepsLeft = b - 1
	B = Fn6573(m, 912)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn8044(m, l3, B, 16, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	d = 3
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	m.StepsLeft = b - 1
	I = Fn8041(m, c+220, h, k)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		d = i
		goto b
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 80
	m.StepsLeft = b - 1
	K = Fn8041(m, c+216, c+12, k)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		d = i
		goto b
	}
	goto c
	goto c
}
func Fn8793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, x, d, f, k, y, z, A, l, B, g, C, D, n, E, o int32
	var F, p, G, H, I, q, J, c, h, K, i, L, N, O, r, P int32
	var s, Q, R, S, T, t, U, u, V, W, X, Y, e, v, Z, aa int32
	var ab, w int32
	j = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = j
	f = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	k = -1
	y = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if y == j {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if A == 0 {
		goto c
	}
	l = 0
	B = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if B == l {
		c = l
		h = k
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn6431(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn7858(m, f, g+8)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = p
	if 0 < p {
		c = g
		h = 16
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
	Fn11754(m, 9076928, 0, 8731833)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11755(m, 10, 524301, q, q)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = g
b:
	v = 0
	Z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn11761(m, Z, 9076928, v)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6432(m, e)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = v
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return w
d:
	K = *(*int32)(unsafe.Add(b, uint32(f)+64))
	m.StepsLeft = a - 1
	i = Fn6641(m, K, 0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	s = Fn6614(m, i, d+12)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6432(m, i)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if s <= 0 {
		goto h
	}
	m.StepsLeft = a - 1
	u = Fn6573(m, 116)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if u == 0 {
		e = c
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	X = Fn7430(m, l0, u, h, c, W, s)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		w = 1
		goto f
	}
	e = c
	goto b
c:
	c = 0
	h = k
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, n, 8731833)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11755(m, 10, 524301, o, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = n
	goto b
g:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8731833)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11755(m, 10, 524301, r, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = c
	goto b
h:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8731833)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11755(m, 10, 524301, t, t)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = c
	goto b
}
func Fn8798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, s, d, i, t, u, v, j, w, c, x, y, k, z, l, A int32
	var B, n, C, D, E, o, F, G, H, f, I, J, K, p, L, g int32
	var N, O, P, Q, q, R, S, T, U, V, W, X, Y, e, Z, r int32
	h = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	i = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if i != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8722011)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11755(m, 10, 101, j, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = h
b:
	m.StepsLeft = a - 1
	Fn6432(m, e)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = 0
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return r
f:
	m.StepsLeft = a - 1
	c = Fn6431(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	n = Fn7858(m, B, c+8)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	if n <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 16
	G = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	H = *(*int32)(unsafe.Add(b, uint32(G)+68))
	m.StepsLeft = a - 1
	f = Fn6641(m, H, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	g = Fn6614(m, f, d+12)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6435(m, f)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g <= 0 {
		goto j
	}
	m.StepsLeft = a - 1
	S = Fn6573(m, 116)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	V = Fn7905(m, l0, S, 16, c, U, g)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		r = 1
		goto e
	}
	X = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn11763(m, X, g, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = c
	goto b
c:
	t = *(*int32)(unsafe.Add(b, uint32(i)+68))
	if t != 0 {
		goto f
	}
	goto d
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
	k = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, k, 8722011)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11755(m, 10, 524301, l, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = k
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
	Fn11754(m, 9076928, 0, 8722011)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11755(m, 10, 524301, o, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = c
	goto b
i:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8722011)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11755(m, 10, 109, p, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = c
	goto b
j:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8722011)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11755(m, 10, 109, q, q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = c
	goto b
}
func Fn8826(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, d, q, r, s, t, u, h, v, i, f, w, g, x, y int32
	var z, j, A, B, C, D, k, E, F, G, H, I, J, l, K, L int32
	var N, n, o, O, P, e int32
	var Q, R, S, T, U, V, W int64
	p = m.G0
	c = p - 80
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Q = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = W
	q = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	r = Fn8822(m, c+8, c+4, c+16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	i = 1
	f = c + 16
	w = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w | i
	m.StepsLeft = b - 1
	g = Fn7015(m, f, c+12)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g <= 0 {
		goto d
	}
	m.StepsLeft = b - 1
	C = Fn6573(m, 408)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	G = Fn7905(m, l0, C, k, E, F, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		e = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8721946)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11755(m, 16, 524301, l, l)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn11763(m, L, g, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = k
e:
	o = 0
	if n != 16 {
		e = o
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn6432(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = o
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8721946)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = b - 1
	Fn11755(m, 16, 142, h, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
	goto b
d:
	m.StepsLeft = b - 1
	Fn11753(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11754(m, 9076928, 0, 8721946)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11755(m, 16, 524304, j, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = B
	goto e
}
func Fn8902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, z, u, A, R, B, C, k, S, T, l, D, v, E, U int32
	var F, G, n, V, W, o, H, w, I, X, J, K, x, Y, d, e int32
	var h, p, Z, L, f, i, q, aa, N, ab, g, j, r, ac, O, ad int32
	var s, y, ae, af, ag, t int32
	var ah, ai, aj, ak, P, al, am int64
	Q = m.G0
	c = Q - 160
	m.G0 = c
	if l1 == 0 {
		d = l2
		e = l3
		goto a
	}
	if l3 != 0 {
		l = l3
		goto c
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto d
	}
	u = l1
	A = z
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	R = Fn24546(m, 8429822, A)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto i
	}
	B = u + 20
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C != 0 {
		u = B
		A = C
		goto h
	}
d:
	k = 0
j:
	if k == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if S != 4 {
		t = 0
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = T
c:
	if l2 != 0 {
		o = l2
		goto e
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 0 {
		goto f
	}
	v = l1
	E = D
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	U = Fn24546(m, 8550099, E)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto m
	}
	F = v + 20
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		v = F
		E = G
		goto l
	}
f:
	n = 0
n:
	if n == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if V != 4 {
		t = 0
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = W
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == 0 {
		goto g
	}
	w = l1
	I = H
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	X = Fn24546(m, 8697592, I)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto q
	}
	J = w + 20
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 0 {
		w = J
		I = K
		goto p
	}
g:
	x = 0
r:
	if x == 0 {
		d = o
		e = l
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if Y == 4 {
		d = o
		e = l
		goto a
	}
	t = 0
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return t
a:
	if e != 0 {
		goto s
	}
	f = c + 32
t:
	if d != 0 {
		goto u
	}
	g = f
v:
	if l4 != 0 {
		goto w
	}
	s = g
x:
	y = c + 12
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(y))) = P
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ae
	al = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(s))) = am
	m.StepsLeft = b - 1
	af = Fn8675(m, l0, c+32)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto y
	}
	t = af
	goto b
i:
	k = u
	goto j
k:
	l = 0
	goto c
m:
	n = v
	goto n
o:
	o = 0
	goto e
q:
	x = w
	goto r
s:
	h = c + 32
	p = 0
	if base.B2i32(e == p)|p == p {
		goto z
	}
	L = p
A:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8429822
	f = c + 52
	goto t
z:
	m.StepsLeft = b - 1
	Z = Fn24553(m, e)
	a = m.M
	b = m.StepsLeft
	L = Z
	goto A
u:
	i = c + 12
	q = 0
	if base.B2i32(d == q)|q == q {
		goto B
	}
	N = q
C:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = 8550099
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ab
	ah = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(f))) = ai
	g = f + 20
	goto v
B:
	m.StepsLeft = b - 1
	aa = Fn24553(m, d)
	a = m.M
	b = m.StepsLeft
	N = aa
	goto C
w:
	j = c + 12
	r = 0
	if base.B2i32(l4 == r)|r == r {
		goto D
	}
	O = r
E:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(j))) = 8508458
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ad
	aj = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(g))) = ak
	s = g + 20
	goto x
D:
	m.StepsLeft = b - 1
	ac = Fn24553(m, l4)
	a = m.M
	b = m.StepsLeft
	O = ac
	goto E
y:
	m.StepsLeft = b
	return 0
}
func Fn9493(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, o, p, q, r, F, d, s, i, t, u, e, v, f, g int32
	var G, j, H, w, I, x, J, k, y, z, l, n, A, K, B, C int32
	var D, L, N int32
	var h int64
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = -1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	o = l1 + 48
	p = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	r = 64 - q
	if r != 0 {
		goto c
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	Fn9492(m, l1, o, F)
	a = m.M
	b = m.StepsLeft
	if p&3 != 0 {
		goto e
	}
	d = l0
f:
	s = p + 3
	i = int32(uint32(s) >> 2)
	if i == 0 {
		goto a
	}
	t = i & 3
	u = 0
	if 16 <= uint32(s) {
		goto g
	}
	y = u
h:
	z = y << 2
	l = d + z
	n = l1 + z
	A = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	B = 4
	C = A - 1
	if C != 0 {
		l = l + B
		n = n + B
		A = C
		goto i
	}
a:
	if l0 != d {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn6422(m, l1, 120)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return 1
c:
	base.MemoryFill(m, o+q, int32(0), r)
	goto d
e:
	d = c
	goto f
g:
	e = 0
	v = u
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = e + d
	g = l1 + e
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	j = 4
	H = *(*int32)(unsafe.Add(a, uint32(g+j)))
	*(*int32)(unsafe.Add(a, uint32(f+j))) = H
	w = 8
	I = *(*int32)(unsafe.Add(a, uint32(g+w)))
	*(*int32)(unsafe.Add(a, uint32(f+w))) = I
	x = 12
	J = *(*int32)(unsafe.Add(a, uint32(g+x)))
	*(*int32)(unsafe.Add(a, uint32(f+x))) = J
	k = v + j
	if i&1073741820 != k {
		e = e + 16
		v = k
		goto l
	}
	if t == 0 {
		goto a
	}
	y = k
	goto h
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if D != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn6422(m, d, 32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto k
m:
	base.MemoryCopy(m, l0, d, D)
	goto n
b:
	m.StepsLeft = b
	return 0
}
func Fn9658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, w, d, e, x, q, i, c, y, z, A, B, C, D, E, F int32
	var r, G, H, j, s, k, o, I, l, J, K, p, L, N, O, P int32
	var Q, R, S, T, t, n, u, v, g, U, V, h int32
	f = 0
	w = m.G0
	d = w - 80
	m.G0 = d
	m.StepsLeft = a - 1
	e = Fn8596(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e <= 0 {
		h = f
		goto c
	}
	q = base.I32_div_u_s(l6, e)
	if l5 == 0 {
		h = f
		goto c
	}
	i = q + base.B2i32(l6 != q*e)
	if 255 < uint32(i) {
		h = f
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn8680(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		h = f
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn8677(m, c, l1, l2, l0, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		g = f
		goto d
	}
	if i == 0 {
		goto e
	}
	B = 1
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(B)
	m.StepsLeft = a - 1
	C = Fn8678(m, c, l3, l4)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn8678(m, c, d+15, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	r = d + 16
	m.StepsLeft = a - 1
	G = Fn8679(m, c, r, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	if uint32(e) < uint32(l6) {
		goto f
	}
	j = l6
g:
	if j != 0 {
		goto h
	}
i:
	s = 1
	if i == s {
		g = s
		goto d
	}
	k = j
	o = 1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = o + 1
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(I)
	l = 0
	m.StepsLeft = a - 1
	J = Fn8677(m, c, l, l, l, l)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	p = d + 16
	m.StepsLeft = a - 1
	L = Fn8678(m, c, p, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn8678(m, c, l3, l4)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Q = Fn8678(m, c, d+15, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	S = Fn8679(m, c, p, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	t = l6 - k
	if uint32(e) < uint32(t) {
		goto k
	}
	n = t
l:
	if n != 0 {
		goto m
	}
n:
	u = 1
	v = o + u
	if uint32(v) < uint32(i) {
		k = k + n
		o = v
		goto j
	}
	g = u
d:
	m.StepsLeft = a - 1
	Fn6422(m, d+16, 64)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8681(m, c)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = g
c:
	m.G0 = d + 80
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
e:
	g = 1
	goto d
b:
	g = 0
	goto d
f:
	j = e
	goto g
h:
	base.MemoryCopy(m, l5, r, j)
	goto i
k:
	n = e
	goto l
m:
	base.MemoryCopy(m, k+l5, p, n)
	goto n
}
func Fn9776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, A, as, B, C, d, at, au, av, D, e, E, aw, F, G int32
	var f, ax, ay, az, H, g, I, aA, J, K, h, aB, aC, aD, L, i int32
	var N, aE, O, P, j, aF, aG, aH, Q, k, R, aI, S, T, l, aJ int32
	var aK, aL, U, n, V, aM, W, X, o, aN, aO, aP, Y, p, Z, aQ int32
	var aa, ab, q, aR, aS, aT, ac, r, ad, aU, ae, af, s, aV, aW, aX int32
	var ag, t, ah, aY, ai, aj, u, aZ, a0, a1, ak, v, al, a2, am, an int32
	var w, a3, a4, ao, x, ap, a5, aq, ar, y, a6, a7 int32
	var a8, a9 int64
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto c
	}
	c = l1
	A = z
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	as = Fn24546(m, 8675364, A)
	b = m.M
	a = m.StepsLeft
	if as == 0 {
		goto z
	}
	B = c + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		c = B
		A = C
		goto y
	}
c:
	d = 0
A:
	if d == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	m.StepsLeft = a - 1
	au = Fn6721(m, d, at)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return 0
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	if D == 0 {
		goto e
	}
	e = l1
	E = D
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aw = Fn24546(m, 8636187, E)
	b = m.M
	a = m.StepsLeft
	if aw == 0 {
		goto C
	}
	F = e + 20
	G = *(*int32)(unsafe.Add(b, uint32(F)))
	if G != 0 {
		e = F
		E = G
		goto B
	}
e:
	f = 0
D:
	if f == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	ay = Fn6721(m, f, ax)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto f
	}
	goto b
z:
	d = c
	goto A
a:
	m.StepsLeft = a
	return 0
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	if H == 0 {
		goto g
	}
	g = l1
	I = H
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aA = Fn24546(m, 8605766, I)
	b = m.M
	a = m.StepsLeft
	if aA == 0 {
		goto F
	}
	J = g + 20
	K = *(*int32)(unsafe.Add(b, uint32(J)))
	if K != 0 {
		g = J
		I = K
		goto E
	}
g:
	h = 0
G:
	if h == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	aC = Fn6727(m, h, aB)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto h
	}
	goto b
C:
	f = e
	goto D
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)))
	if L == 0 {
		goto i
	}
	i = l1
	N = L
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aE = Fn24546(m, 8605751, N)
	b = m.M
	a = m.StepsLeft
	if aE == 0 {
		goto I
	}
	O = i + 20
	P = *(*int32)(unsafe.Add(b, uint32(O)))
	if P != 0 {
		i = O
		N = P
		goto H
	}
i:
	j = 0
J:
	if j == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	aG = Fn6727(m, j, aF)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto j
	}
	goto b
F:
	h = g
	goto G
j:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Q == 0 {
		goto k
	}
	k = l1
	R = Q
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aI = Fn24546(m, 8606130, R)
	b = m.M
	a = m.StepsLeft
	if aI == 0 {
		goto L
	}
	S = k + 20
	T = *(*int32)(unsafe.Add(b, uint32(S)))
	if T != 0 {
		k = S
		R = T
		goto K
	}
k:
	l = 0
M:
	if l == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	aK = Fn6727(m, l, aJ)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto l
	}
	goto b
I:
	j = i
	goto J
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(b, uint32(l1)))
	if U == 0 {
		goto m
	}
	n = l1
	V = U
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aM = Fn24546(m, 8606117, V)
	b = m.M
	a = m.StepsLeft
	if aM == 0 {
		goto O
	}
	W = n + 20
	X = *(*int32)(unsafe.Add(b, uint32(W)))
	if X != 0 {
		n = W
		V = X
		goto N
	}
m:
	o = 0
P:
	if o == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	aO = Fn6727(m, o, aN)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto n
	}
	goto b
L:
	l = k
	goto M
n:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Y == 0 {
		goto o
	}
	p = l1
	Z = Y
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aQ = Fn24546(m, 8605985, Z)
	b = m.M
	a = m.StepsLeft
	if aQ == 0 {
		goto R
	}
	aa = p + 20
	ab = *(*int32)(unsafe.Add(b, uint32(aa)))
	if ab != 0 {
		p = aa
		Z = ab
		goto Q
	}
o:
	q = 0
S:
	if q == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	aS = Fn6727(m, q, aR)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto p
	}
	goto b
O:
	o = n
	goto P
p:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ac == 0 {
		goto q
	}
	r = l1
	ad = ac
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aU = Fn24546(m, 8606036, ad)
	b = m.M
	a = m.StepsLeft
	if aU == 0 {
		goto U
	}
	ae = r + 20
	af = *(*int32)(unsafe.Add(b, uint32(ae)))
	if af != 0 {
		r = ae
		ad = af
		goto T
	}
q:
	s = 0
V:
	if s == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	m.StepsLeft = a - 1
	aW = Fn6727(m, s, aV)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto r
	}
	goto b
R:
	q = p
	goto S
r:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ag == 0 {
		goto s
	}
	t = l1
	ah = ag
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aY = Fn24546(m, 8470422, ah)
	b = m.M
	a = m.StepsLeft
	if aY == 0 {
		goto X
	}
	ai = t + 20
	aj = *(*int32)(unsafe.Add(b, uint32(ai)))
	if aj != 0 {
		t = ai
		ah = aj
		goto W
	}
s:
	u = 0
Y:
	if u == 0 {
		goto t
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	a0 = Fn6727(m, u, aZ)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto t
	}
	goto b
U:
	s = r
	goto V
t:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ak == 0 {
		goto u
	}
	v = l1
	al = ak
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a2 = Fn24546(m, 8698753, al)
	b = m.M
	a = m.StepsLeft
	if a2 == 0 {
		goto aa
	}
	am = v + 20
	an = *(*int32)(unsafe.Add(b, uint32(am)))
	if an != 0 {
		v = am
		al = an
		goto Z
	}
u:
	w = 0
ab:
	if w == 0 {
		goto v
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	a3 = Fn6733(m, w, a8)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto v
	}
	goto b
X:
	u = t
	goto Y
v:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ao == 0 {
		goto w
	}
	x = l1
	ap = ao
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a5 = Fn24546(m, 8624488, ap)
	b = m.M
	a = m.StepsLeft
	if a5 == 0 {
		goto ad
	}
	aq = x + 20
	ar = *(*int32)(unsafe.Add(b, uint32(aq)))
	if ar != 0 {
		x = aq
		ap = ar
		goto ac
	}
w:
	y = 0
ae:
	if y == 0 {
		goto x
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(l0)+112))
	m.StepsLeft = a - 1
	a6 = Fn6733(m, y, a9)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto x
	}
	goto b
aa:
	w = v
	goto ab
x:
	m.StepsLeft = a
	return 1
ad:
	y = x
	goto ae
}
func Fn9805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, c, o, N, f, g, p, O, q, h, r, P, s, t, i, u int32
	var Q, R, S, T, v, U, V, w, j, x, W, y, z, k, A, X int32
	var Y, Z, aa, ab, ac, B, l, C, ad, D, E, F, n, G, ae, af int32
	var e, ag, H, I, ah, ai, J, aj, K, ak, al, am, d int32
	L = m.G0
	c = L - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	if o == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(b, uint32(o)+4))
	f = N
g:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	p = 1
	if l1 == g {
		d = p
		goto b
	}
	O = *(*int32)(unsafe.Add(b, uint32(l1)))
	if O == 0 {
		d = p
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto c
	}
	h = l1
	r = q
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	P = Fn24546(m, 8398472, r)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto i
	}
	s = h + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		h = s
		r = t
		goto h
	}
c:
	i = 0
j:
	if i != 0 {
		goto k
	}
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		goto d
	}
	j = l1
	x = w
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	W = Fn24546(m, 8735177, x)
	b = m.M
	a = m.StepsLeft
	if W == 0 {
		goto n
	}
	y = j + 20
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 0 {
		j = y
		x = z
		goto m
	}
d:
	k = 0
o:
	if k != 0 {
		goto p
	}
q:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	if B == 0 {
		goto e
	}
	l = l1
	C = B
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ad = Fn24546(m, 8429822, C)
	b = m.M
	a = m.StepsLeft
	if ad == 0 {
		goto s
	}
	D = l + 20
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	if E != 0 {
		l = D
		C = E
		goto r
	}
e:
	F = 0
t:
	if F == 0 {
		d = 1
		goto b
	}
	n = 0
	G = l0 + 4
	m.StepsLeft = a - 1
	ae = Fn8900(m, G, l1, f)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		d = n
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(G)))
	if e != 0 {
		goto u
	}
v:
	m.StepsLeft = a - 1
	al = Fn8903(m, l0, l1, 8901924, 0, f)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = al
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
f:
	f = 0
	goto g
i:
	i = h
	goto j
k:
	u = 0
	m.StepsLeft = a - 1
	Q = Fn6739(m, i, c+12, u, c+8)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		d = u
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	m.StepsLeft = a - 1
	Fn11761(m, S, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		v = 0
		*(*int32)(unsafe.Add(b, uint32(l0)+168)) = v
		U = *(*int32)(unsafe.Add(b, uint32(c)+12))
		*(*int32)(unsafe.Add(b, uint32(l0)+152)) = U
		V = *(*int32)(unsafe.Add(b, uint32(c)+8))
		*(*int32)(unsafe.Add(b, uint32(l0)+160)) = V
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = v
		goto l
	}
a:
	m.StepsLeft = a
	return 0
n:
	k = j
	goto o
p:
	A = 0
	m.StepsLeft = a - 1
	X = Fn6739(m, k, c+12, A, c+8)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		d = A
		goto b
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	m.StepsLeft = a - 1
	Fn11761(m, Z, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+168)) = 0
	ab = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+156)) = ab
	ac = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+164)) = ac
	goto q
s:
	F = l
	goto t
u:
	if e == 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(b, uint32(e)+12))
	H = 1
	I = int32(uint32(ag)>>(uint(H)%32)) & H
x:
	if I != 0 {
		goto y
	}
	m.StepsLeft = a - 1
	K = Fn8596(m, e)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if K <= 0 {
		d = n
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = K
	goto v
w:
	I = 0
	goto x
y:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8493019)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 183, J, J)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = n
	goto b
}
func Fn9983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, Y, e, Z, aa, ab, ac, g, y, ad, ae, z, af, ag, f, A int32
	var B, c, C, ah, ai, D, aj, d, ak, al, am, an, E, r, h, ao int32
	var i, F, j, G, H, ap, I, aq, J, K, k, s, L, N, t, l int32
	var ar, n, O, o, P, Q, as, R, at, S, T, p, u, au, av, aw int32
	var U, ax, ay, v, w, V, W, az, aA, q, aB, X int32
	_ = an
	x = 0
	if l1&135 == x {
		goto l
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	e = Fn6442(m, Y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if e != 0 {
		goto m
	}
	X = x
n:
	m.StepsLeft = a
	return X
l:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
m:
	if l1&4 != 0 {
		goto o
	}
	g = 1
p:
	if l1&2 == 0 {
		f = g
		goto b
	}
	if l2 == 1 {
		goto q
	}
	z = 0
	if g == z {
		f = z
		goto b
	}
	m.StepsLeft = a - 1
	af = Fn8142(m, l0, e)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = base.B2i32(af != 0)
b:
	if l1&1 != 0 {
		goto r
	}
	w = f
s:
	V = 3
	if l1&V != V {
		q = w
		goto c
	}
	W = 0
	if w == W {
		q = W
		goto c
	}
	m.StepsLeft = a - 1
	az = Fn8144(m, l0, e)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	q = base.B2i32(az != 0)
c:
	m.StepsLeft = a - 1
	Fn6446(m, e)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	X = q
	goto n
o:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	ab = Fn8818(m, aa, e)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = base.B2i32(ab != 0)
	goto p
q:
	y = 0
	if g == y {
		f = y
		goto b
	}
	m.StepsLeft = a - 1
	ad = Fn8141(m, l0, e)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = base.B2i32(ad != 0)
	goto b
r:
	A = 0
	if f == A {
		q = A
		goto c
	}
	if l0 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if B == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if C != 0 {
		goto t
	}
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8630670)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11755(m, 53, 786690, D, D)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = 0
h:
	w = base.B2i32(v != 0)
	goto s
t:
	m.StepsLeft = a - 1
	d = Fn6515(m, C)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	al = Fn6493(m, d, 1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto e
	}
	an = 57121464
	if c == 0 {
		goto u
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if r != 0 {
		goto v
	}
	h = 1
w:
	ao = *(*int32)(unsafe.Add(b, _consts[33]))
	if r != ao {
		k = h
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	F = *(*int32)(unsafe.Add(b, _consts[34]))
	if F < i {
		k = h
		goto f
	}
	if F <= i {
		goto x
	}
y:
	if r != 0 {
		goto z
	}
	K = -1
A:
	k = K
f:
	s = k
i:
	if s < 0 {
		goto j
	}
	if d != 0 {
		goto B
	}
	L = 0
C:
	if L == 0 {
		goto D
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t != 0 {
		goto E
	}
	l = 1
F:
	ar = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if t != ar {
		p = l
		goto g
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	O = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if O < n {
		p = l
		goto g
	}
	if O <= n {
		goto G
	}
H:
	if t != 0 {
		goto I
	}
	T = -1
J:
	p = T
g:
	u = p
k:
	if 0 <= u {
		goto j
	}
	m.StepsLeft = a - 1
	Fn6513(m, d)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	v = 1
	goto h
e:
	m.StepsLeft = a - 1
	Fn6513(m, d)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	v = 0
	goto h
j:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8630670)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	U = 0
	m.StepsLeft = a - 1
	Fn11755(m, 53, 113, U, U)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
u:
	if c != 0 {
		goto K
	}
	E = 1
L:
	s = E
	goto i
K:
	E = -1
	goto L
v:
	h = -1
	goto w
x:
	j = i<<2 - 4
	G = i + 1
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G - 1
	if H <= 0 {
		goto N
	}
	ap = *(*int32)(unsafe.Add(b, uint32(c)))
	I = *(*int32)(unsafe.Add(b, uint32(ap+j)))
	aq = *(*int32)(unsafe.Add(b, _consts[35]))
	J = *(*int32)(unsafe.Add(b, uint32(aq+j)))
	if uint32(J) < uint32(I) {
		k = h
		goto f
	}
	if uint32(J) <= uint32(I) {
		j = j - 4
		G = H
		goto M
	}
	goto y
N:
	s = 0
	goto i
z:
	K = 1
	goto A
B:
	L = c
	goto C
D:
	if c != 0 {
		goto O
	}
	N = base.B2i32(d != 0)
P:
	u = N
	goto k
O:
	N = -1
	goto P
E:
	l = -1
	goto F
G:
	o = n<<2 - 4
	P = n + 1
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = P - 1
	if Q <= 0 {
		goto R
	}
	as = *(*int32)(unsafe.Add(b, uint32(c)))
	R = *(*int32)(unsafe.Add(b, uint32(as+o)))
	at = *(*int32)(unsafe.Add(b, uint32(d)))
	S = *(*int32)(unsafe.Add(b, uint32(at+o)))
	if uint32(S) < uint32(R) {
		p = l
		goto g
	}
	if uint32(S) <= uint32(R) {
		o = o - 4
		P = Q
		goto Q
	}
	goto H
R:
	u = 0
	goto k
I:
	T = 1
	goto J
}
func Fn10077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, v, h, T, U, i, w, V, e, W, X, Y, d, x, g, Z int32
	var u, aa, y, ab, ac, ad, z, j, ae, A, k, B, l, af, n, ag int32
	var C, ah, ai, D, aj, ak, E, al, am, F, G, H, an, ao, I, o int32
	var ap, J, p, K, q, aq, r, ar, L, as, at, N, au, av, O, aw int32
	var ax, P, Q, R, S, f, ay, az, s, t int32
	c = 0
	if l0 == c {
		t = c
		goto c
	}
	v = l1 & 3
	if v == 0 {
		goto f
	}
	h = 0
	if l1&3 == h {
		i = h
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if T == 0 {
		i = h
		goto d
	}
	if l1&1 != 0 {
		goto g
	}
h:
	i = 1
d:
	if i == 0 {
		t = c
		goto c
	}
	if v != 3 {
		t = 1
		goto c
	}
	w = 0
	V = m.G0
	e = V - 16
	m.G0 = e
	W = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if W == w {
		s = c
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if X == 0 {
		s = c
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	x = d << 11
	m.StepsLeft = b - 1
	g = Fn11757(m, x, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if g == 0 {
		s = c
		goto e
	}
	m.StepsLeft = b - 1
	u = Fn8449(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if u == 0 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	y = g + d<<10
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	m.StepsLeft = b - 1
	ab = Fn10062(m, l0, u, e+8, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		f = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if d != ad {
		f = c
		goto a
	}
	if d != 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	f = base.B2i32(ao == 0)
a:
	m.StepsLeft = b - 1
	Fn8450(m, u)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11763(m, g, x, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	s = f
e:
	m.G0 = e + 16
	t = s
c:
	m.StepsLeft = b
	return t
f:
	m.StepsLeft = b
	return 1
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if U == 0 {
		i = h
		goto d
	}
	goto h
b:
	m.StepsLeft = b
	return 0
j:
	I = d
	o = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	J = 0
	p = J
	K = J
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = o + y + p
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = ap + o + p
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	L = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q+L))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r+L))))
	N = 2
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q+N))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r+N))))
	O = 3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q+O))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r+O))))
	P = K | (aq ^ ar) | (as ^ at) | (au ^ av) | (aw ^ ax)
	Q = p + 4
	if 1024 != Q {
		p = Q
		K = P
		goto l
	}
	if P&255 == 0 {
		goto m
	}
	f = 0
	goto a
i:
	z = d
	j = w
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	A = 0
	k = A
	B = A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = j + g + k
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = ae + j + k
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	C = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l+C))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n+C))))
	D = 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n+D))))
	E = 3
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l+E))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
	F = B | (af ^ ag) | (ah ^ ai) | (aj ^ ak) | (al ^ am)
	G = k + 4
	if 1024 != G {
		k = G
		B = F
		goto o
	}
	if F&255 != 0 {
		f = c
		goto a
	}
	H = z - 1
	if H != 0 {
		z = H
		j = j + 1024
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if d != an {
		f = c
		goto a
	}
	goto j
m:
	R = 1
	S = I - R
	if S != 0 {
		I = S
		o = o + 1024
		goto k
	}
	f = R
	goto a
}
func Fn10184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, F, c, g, G, n, H, o, I, J, K, p, i, q, L, r int32
	var s, j, N, O, t, k, u, P, v, w, l, Q, R, S, f, h int32
	var T, x, U, y, V, z, W, A, X, B, Y, C, Z, D, aa, E int32
	var ab, ac, ad, ae, af, e int32
	d = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	if base.B2i32(l1&3 == d)|base.B2i32(l0 == d) != 0 {
		e = d
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	G = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if G != 0 {
		e = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(b, uint32(n)+4))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(b, uint32(o)+12))
	J = *(*int32)(unsafe.Add(b, uint32(n)+12))
	K = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if base.B2i32(l2 == 0)|0 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)))
	if p == 0 {
		goto c
	}
	i = l2
	q = p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	L = Fn24546(m, 8808375, q)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto g
	}
	r = i + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		i = r
		q = s
		goto f
	}
c:
	j = 0
h:
	if j != 0 {
		goto i
	}
j:
	if l1&1 == 0 {
		f = d
		goto d
	}
	if base.B2i32(l2 == 0)|0 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(l2)))
	if t == 0 {
		goto e
	}
	k = l2
	u = t
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	P = Fn24546(m, 8417768, u)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto l
	}
	v = k + 20
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w != 0 {
		k = v
		u = w
		goto k
	}
e:
	l = 0
m:
	if l == 0 {
		f = d
		goto d
	}
	m.StepsLeft = a - 1
	Q = Fn6755(m, l, c+8, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 1 {
		e = d
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)))
	f = S
d:
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h|f == 0 {
		goto n
	}
	z = 0
	if base.B2i32(h == z)|base.B2i32(h == J+K) == z {
		goto o
	}
	C = 0
	if base.B2i32(f == C)|base.B2i32(f == H+I) == C {
		goto p
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	ae = Fn10174(m, l0, ac, h, ad, f)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = ae
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
g:
	j = i
	goto h
i:
	m.StepsLeft = a - 1
	N = Fn6755(m, j, c+12, c+4)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 1 {
		e = d
		goto b
	}
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	l = k
	goto m
n:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, x, 8811405)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 128, y, y)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = x
	goto b
o:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, A, 8811405)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 105, B, B)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = A
	goto b
p:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, D, 8811405)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 105, E, E)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = D
	goto b
}
func Fn10219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, y, b, i, p, z, q, A, e, B, r, C, j, D, t, k int32
	var l, f, n, E, u, F, o, s, G, v, H, I, J, K, L, N int32
	var w, O, P, Q, R, g, S int32
	var d, T, U, x, V, W int64
	h = 0
	y = m.G0
	b = y - 160
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(p)+144))
	q = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto c
	}
	e = b + 32
	B = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.StepsLeft = c - 1
	r = Fn8594(m, B)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	if base.B2i32(r == j)|j == j {
		goto d
	}
	t = j
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8429822
	k = b + 52
	l = *(*int32)(unsafe.Add(a, uint32(p)+136))
	if l != 0 {
		goto f
	}
	o = k
g:
	s = b + 12
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(s))) = x
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = G
	V = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(o))) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	v = b + 32
h:
	m.StepsLeft = c - 1
	H = Fn8671(m, i, l1, q, v)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 1 {
		g = h
		goto b
	}
	m.StepsLeft = c - 1
	J = Fn8672(m, i, l2, q)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 1 {
		g = h
		goto b
	}
	m.StepsLeft = c - 1
	L = Fn8672(m, i, l3, l4)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 1 {
		g = h
		goto b
	}
	w = b + 96
	m.StepsLeft = c - 1
	O = Fn8673(m, i, w, 0, 64)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 1 {
		g = h
		goto b
	}
	m.StepsLeft = c - 1
	Q = Fn6714(m, l5, w, q)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = base.B2i32(Q != 0)
b:
	m.StepsLeft = c - 1
	Fn6422(m, b+96, 64)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.G0 = b + 160
	m.StepsLeft = c
	return g
c:
	v = 0
	goto h
a:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	D = Fn24553(m, r)
	a = m.M
	c = m.StepsLeft
	t = D
	goto e
f:
	f = b + 12
	n = 0
	if base.B2i32(l == n)|n == n {
		goto i
	}
	u = n
j:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8508458
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = F
	T = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(k))) = U
	o = b + 72
	goto g
i:
	m.StepsLeft = c - 1
	E = Fn24553(m, l)
	a = m.M
	c = m.StepsLeft
	u = E
	goto j
}
func Fn10678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, r, s, e, t, u, i, v, w, x, j, y, k, l, z, A int32
	var f, c, B, n, C, g, D, E, F, G, o, H, p, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, d, h int32
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(q)+20))
	m.StepsLeft = a - 1
	s = Fn6510(m, r)
	b = m.M
	a = m.StepsLeft
	e = base.I32_div_s(s+7, int32(8))
	if e == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	if uint32(l3) < uint32(e) {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l == 4 {
		goto g
	}
	m.StepsLeft = a - 1
	U = Fn7869(m, l5, l4, l1, k, l)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
h:
	if d < 0 {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
i:
	h = 1
b:
	m.StepsLeft = a
	return h
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8434480)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 158, i, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	goto i
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8434480)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 106, j, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	z = *(*int32)(unsafe.Add(b, uint32(k)+20))
	m.StepsLeft = a - 1
	A = Fn6510(m, z)
	b = m.M
	a = m.StepsLeft
	f = base.I32_div_s(A+7, int32(8))
	m.StepsLeft = a - 1
	c = Fn11757(m, f, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		h = 0
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if n != 0 {
		p = n
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn8467(m, C, 8968052, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = g
	if g != 0 {
		p = g
		goto c
	}
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8434480)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 786691, o, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	J = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	N = Fn8661(m, I, c, f, l4, l5, J, K, p, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	R = Fn7869(m, f, c, l1, Q, 3)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = R
	goto h
j:
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b, h, k, v, p, f, i, l, w, q, x, g, y, j, o int32
	var n, z, r, A, e, d, B, C, D, E, F, G, H, I, s int32
	var J, K, L, N, O, P, Q, R, t, S, T int64
	u = m.G0
	b = u - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l1
	if l4 == 0 {
		goto b
	}
	if l3 != 0 {
		goto c
	}
	f = b + 32
d:
	if l2 != 0 {
		goto e
	}
	g = f
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y != 0 {
		goto g
	}
	e = g
h:
	d = b + 12
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8694019
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	O = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e))) = P
	C = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8814311
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = E
	Q = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = t
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = F
	S = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = T
	m.StepsLeft = c - 1
	G = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, b+32, l6)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6660(m, l4)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = G
i:
	m.G0 = b + 160
	m.StepsLeft = c
	return s
b:
	s = 1
	goto i
c:
	h = b + 32
	k = 0
	if base.B2i32(l3 == k)|k == k {
		goto j
	}
	p = k
k:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8688858
	f = b + 52
	goto d
j:
	m.StepsLeft = c - 1
	v = Fn24553(m, l3)
	a = m.M
	c = m.StepsLeft
	p = v
	goto k
e:
	i = b + 12
	l = 0
	if base.B2i32(l2 == l)|l == l {
		goto l
	}
	q = l
m:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = 8688719
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	J = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(f))) = K
	g = f + 20
	goto f
l:
	m.StepsLeft = c - 1
	w = Fn24553(m, l2)
	a = m.M
	c = m.StepsLeft
	q = w
	goto m
g:
	j = b + 12
	o = l0 + 4
	n = 0
	if base.B2i32(o == n)|n == n {
		goto n
	}
	r = n
o:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(j))) = 8683793
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	L = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	e = g + 20
	goto h
n:
	m.StepsLeft = c - 1
	z = Fn24553(m, o)
	a = m.M
	c = m.StepsLeft
	r = z
	goto o
a:
	m.StepsLeft = c
	return 0
}
func Fn11512(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, f, k, l, n, c, o, p, q, g, r, s, d, t int32
	var u, v, h, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V int32
	_ = u
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = i - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if e == 0 {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if U&1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8883(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j&1 != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn11574(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn6824(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11761(m, G, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn11761(m, I, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn6278(m, K, 7343)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	Fn11771(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn11771(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn11771(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11761(m, l0, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f == 0 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if k&1 != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c != 0 {
		goto i
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn11761(m, z, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
		B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		C = B & 254
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(C)
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	o = Fn11772(m, 57628956, 7577)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[38]))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[39]))
	if g != 0 {
		goto k
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	Fn11761(m, x, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(r == 1) == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto l
	}
e:
	goto b
l:
	d = c
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	u = Fn6252(m, t, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = d + 8
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if w != 0 {
		d = h
		goto m
	}
	goto e
	goto e
}
func Fn11558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ai, c, d, aj, ak, B, i, r, al, am, an, s, C, ao, D, ap int32
	var aq, E, ar, as, at, l, F, G, H, n, I, J, au, av, t, K int32
	var f, L, aw, N, O, g, P, Q, u, v, w, ax, R, ay, az, x int32
	var aA, S, j, y, aB, aC, aD, k, aE, aF, T, U, o, V, h, W int32
	var aG, X, Y, p, Z, aa, ab, q, z, A, aH, ac, aI, aJ, ad, aK int32
	var ae, aL, af, ag, ah, aM, aN, aO, aP, e int32
	_, _, _ = av, ay, aI
	ai = m.G0
	c = ai - 512
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn6816(m, l4, l3)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
	if l0 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	aO = Fn11518(m, l1+12, l2, l3)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = aO
b:
	m.G0 = c + 512
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
l:
	if l5 == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l5)))
	B = ak
o:
	if B <= 0 {
		goto c
	}
	i = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 0
	if base.B2i32(l5 == r)|base.B2i32(i < r) != 0 {
		s = r
		goto d
	}
	al = *(*int32)(unsafe.Add(b, uint32(l5)))
	if al <= i {
		s = 0
		goto d
	}
	am = *(*int32)(unsafe.Add(b, uint32(l5)+4))
	an = *(*int32)(unsafe.Add(b, uint32(am+i<<2)))
	s = an
d:
	if s != l3 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8625517)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11755(m, 14, 126, E, E)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = -1
	goto b
c:
	m.StepsLeft = a - 1
	as = Fn6275(m, l5, l3)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
	x = 0
t:
	if d == 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(b, uint32(d)))
	S = aA
v:
	if S <= 0 {
		goto e
	}
	j = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 0
	if base.B2i32(d == y)|base.B2i32(j < y) != 0 {
		k = y
		goto f
	}
	aB = *(*int32)(unsafe.Add(b, uint32(d)))
	if aB <= j {
		k = 0
		goto f
	}
	aC = *(*int32)(unsafe.Add(b, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(b, uint32(aC+j<<2)))
	k = aD
f:
	aE = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a - 1
	aF = Fn24553(m, aE)
	b = m.M
	a = m.StepsLeft
	if 512 <= uint32(aF+x) {
		goto x
	}
	U = 0
	*(*uint8)(unsafe.Add(b, uint32(c+x))) = uint8(U)
	o = *(*int32)(unsafe.Add(b, uint32(k)+4))
	V = 512
	h = U
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = c + h
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if aG == 0 {
		goto z
	}
	X = h + 1
	if V != X {
		h = X
		goto y
	}
	ac = o
A:
	m.StepsLeft = a - 1
	aI = Fn24553(m, ac)
	b = m.M
	a = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(b, uint32(k)+8))
	m.StepsLeft = a - 1
	ad = Fn11558(m, l0, l1, c, aJ, l4, l5)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if 0 <= ad {
		goto B
	}
	if l5 == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l5)))
	if ag == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = ag - 1
g:
	e = ad
	goto b
n:
	B = -1
	goto o
q:
	C = i + 1
	if l5 == 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l5)))
	D = ao
D:
	if C < D {
		i = C
		goto p
	}
	goto c
C:
	D = -1
	goto D
r:
	e = -1
	goto b
s:
	l = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = c + l
	G = l2 + l
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if H == 0 {
		goto F
	}
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(H)
	n = l + 1
	if 511 != n {
		l = n
		goto E
	}
	I = c + n
	J = l2 + n
G:
	au = 0
	*(*uint8)(unsafe.Add(b, uint32(I))) = uint8(au)
	m.StepsLeft = a - 1
	av = Fn24553(m, J)
	b = m.M
	a = m.StepsLeft
	t = 8980610
	K = 512
	f = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = c + f
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if aw == 0 {
		goto I
	}
	N = f + 1
	if K != N {
		f = N
		goto H
	}
	R = t
J:
	m.StepsLeft = a - 1
	ay = Fn24553(m, R)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	az = Fn24553(m, c)
	b = m.M
	a = m.StepsLeft
	x = az
	goto t
F:
	I = F
	J = G
	goto G
I:
	if f == 511 {
		goto K
	}
	O = c + f
	g = 0
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = g + O
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[41]))))
	if Q == 0 {
		goto M
	}
	*(*uint8)(unsafe.Add(b, uint32(P))) = uint8(Q)
	u = g + 1
	if f^-1+K != u {
		g = u
		goto L
	}
	v = g + 8980611
	w = u + O
h:
	ax = 0
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(ax)
	R = v
	goto J
K:
	v = t
	w = L
	goto h
M:
	v = t + g
	w = P
	goto h
e:
	if l5 == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l5)))
	if ah == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = ah - 1
i:
	e = 1
	goto b
u:
	S = -1
	goto v
x:
	if l5 == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(b, uint32(l5)))
	if T == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = T - 1
j:
	e = -1
	goto b
z:
	if h == 511 {
		goto N
	}
	Y = c + h
	p = 0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = p + Y
	aa = o + p
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if ab == 0 {
		goto P
	}
	*(*uint8)(unsafe.Add(b, uint32(Z))) = uint8(ab)
	q = p + 1
	if h^-1+V != q {
		p = q
		goto O
	}
	z = o + q
	A = q + Y
k:
	aH = 0
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(aH)
	ac = z
	goto A
N:
	z = o
	A = W
	goto k
P:
	z = aa
	A = Z
	goto k
B:
	ae = j + 1
	if d == 0 {
		goto Q
	}
	aL = *(*int32)(unsafe.Add(b, uint32(d)))
	af = aL
R:
	if af <= ae {
		goto e
	}
	j = ae
	goto w
Q:
	af = -1
	goto R
m:
	m.StepsLeft = a - 1
	aM = Fn11518(m, l0+36, l2, l3)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = aM
	goto b
}
func Fn11688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, f, c, d, g, n, o, p, q, r, s, t, u, v, h int32
	var i, j, w, x, y, z, A, B, C, D int32
	var e, k int64
	if l1|l2 != 0 {
		goto a
	}
b:
	return 1
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
	if l2 != 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	goto b
c:
	l = m.G0
	f = 16
	c = l - f
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	d = *(*int32)(unsafe.Add(a, uint32(b)+196))
	g = 0
	if base.B2i32(f < d)|base.B2i32(d == g) == g {
		goto f
	}
g:
	if l1 != 0 {
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	return 1
f:
	base.MemoryCopy(m, c-d+16, l2, d)
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	goto e
}
func Fn11762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, o, p, q, g, r, h, s, t, i, j, u, v, w, k int32
	var e, x, l, y, c, z, A, n, B int32
	if l0 == 0 {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	if uint32(l2) < uint32(l1) {
		goto g
	}
	i = *(*int32)(unsafe.Add(b, _consts[42]))
	if i != 7380 {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(b, _consts[43])))
	if v == 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	k = Fn24565(m, l2)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		e = k
		goto d
	}
c:
	if l3|l4 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, l3, l4, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 786688, n, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return c
e:
	f = *(*int32)(unsafe.Add(b, _consts[42]))
	if f != 7380 {
		goto l
	}
	if l2 == 0 {
		goto m
	}
	p = int32(*(*uint8)(unsafe.Add(b, _consts[43])))
	if p == 0 {
		goto n
	}
o:
	m.StepsLeft = a - 1
	g = Fn24565(m, l2)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		c = g
		goto b
	}
	goto c
l:
	m.StepsLeft = a - 1
	d = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l2 == 0 {
		c = d
		goto b
	}
	if d == 0 {
		goto c
	}
	c = d
	goto b
a:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a
	return 0
n:
	q = 1
	*(*uint8)(unsafe.Add(b, _consts[43])) = uint8(q)
	goto o
f:
	if l1 != 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(b, _consts[44]))
	if h != 7382 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn24566(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
p:
	m.StepsLeft = a - 1
	Fn6422(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn6422(m, l0+l2, l1-l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return l0
d:
	if l1 != 0 {
		goto s
	}
t:
	if l1 != 0 {
		goto u
	}
v:
	l = *(*int32)(unsafe.Add(b, _consts[44]))
	if l != 7382 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn24566(m, l0)
	b = m.M
	a = m.StepsLeft
x:
	c = e
	goto b
h:
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	e = j
	goto d
i:
	w = 1
	*(*uint8)(unsafe.Add(b, _consts[43])) = uint8(w)
	goto j
s:
	base.MemoryCopy(m, e, l0, l1)
	goto t
u:
	m.StepsLeft = a - 1
	Fn6422(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto x
k:
	m.StepsLeft = a
	return 0
}
func Fn12109(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, f, r, d, s, t, u, v, w, x, i, y int32
	var z, A, B, e, C, j, k, g, D, E, F, l, h, G, H, I int32
	_ = A
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	p = Fn728(m, o, 8389544, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f <= 0 {
		goto e
	}
	m.StepsLeft = b - 1
	d = Fn5032(m, f&2147483640+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	m.StepsLeft = b - 1
	t = Fn8544(m, d+16, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 0 < t {
		e = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn12042(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	i = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4984(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	z = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	A = Fn524(m, z, 8738499, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
c:
	if e != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if G != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4701(m, h+8)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8973360, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	goto c
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(e+C+16))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == j {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if D != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4701(m, g+8)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 3
	goto b
h:
	m.StepsLeft = b - 1
	Fn796(m, g, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn796(m, h, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, A, c, B, C, D, e, j, k, l, n, E, F, G, o, p int32
	var H, I, J, K, L, N, g, q, r, s, t, O, P, Q, u, v int32
	var R, h, S, T, U, V, i, w, x, y, z, W, X, Y, Z, d int32
	f = 0
	A = m.G0
	c = A - 96
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto c
	}
	if l2&1 == 0 {
		d = f
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l1, c+92)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		d = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	N = Fn24355(m, L)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto d
	}
	h = f
e:
	S = *(*int32)(unsafe.Add(a, uint32(c)+92))
	T = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		d = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[19]))
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	if w == 0 {
		goto f
	}
	y = w
g:
	if uint32(i) <= 76 {
		goto h
	}
	z = 0
i:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[47]))))
	X = *(*int32)(unsafe.Add(a, uint32(y)+20))
	m.StepsLeft = b - 1
	Y = Fn24441(m, W+56375288, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 9076928
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8681146
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 48796
	m.StepsLeft = b - 1
	Fn12224(m, 4106, 8526681, c+32)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = h
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	e = *(*int32)(unsafe.Add(a, _consts[19]))
	if e == 44 {
		d = 5898
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	if j == 0 {
		goto j
	}
	l = j
k:
	if uint32(e) <= 76 {
		goto l
	}
	n = 0
m:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[47]))))
	F = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.StepsLeft = b - 1
	G = Fn24441(m, E+56375288, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+16))) = G
	if l1 != 0 {
		goto n
	}
	o = 9076928
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8628992
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 48784
	p = 2570
	m.StepsLeft = b - 1
	Fn12224(m, p, 8526681, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = p
	goto b
j:
	k = 74433188
	*(*int32)(unsafe.Add(a, _consts[11])) = k
	l = k
	goto k
l:
	n = e
	goto m
n:
	o = l1
	goto o
d:
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	if q == 0 {
		goto p
	}
	s = q
q:
	if uint32(g) <= 76 {
		goto r
	}
	t = 0
s:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[47]))))
	P = *(*int32)(unsafe.Add(a, uint32(s)+20))
	m.StepsLeft = b - 1
	Q = Fn24441(m, O+56375288, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+80))) = Q
	if l1 != 0 {
		goto t
	}
	u = 9076928
u:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8802645
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 48794
	v = 1290
	m.StepsLeft = b - 1
	Fn12224(m, v, 8526681, c - -64)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = v
	goto e
p:
	r = 74433188
	*(*int32)(unsafe.Add(a, _consts[11])) = r
	s = r
	goto q
r:
	t = g
	goto s
t:
	u = l1
	goto u
f:
	x = 74433188
	*(*int32)(unsafe.Add(a, _consts[11])) = x
	y = x
	goto g
h:
	z = i
	goto i
}
func Fn12621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, f, d, t, G, H, j, c, I, u, v, w, k, l, J, e int32
	var x, K, y, L, z, A, g, N, B, h, n, o, p, O, C int32
	var q, D, P, Q, R, r, i, s, E int64
	F = m.G0
	f = F - 16
	m.G0 = f
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	d = 2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d < l1 {
		d = d << 1
		goto d
	}
	t = *(*int32)(unsafe.Add(b, _consts[50]))
	if t != 0 {
		goto e
	}
f:
	j = d*60 + 16
	m.StepsLeft = a - 1
	c = Fn12235(m, base.I64_extend_i32_u(j))
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	u = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = u
	o = 7
	p = u
	s = q
c:
	m.StepsLeft = a - 1
	Fn12579(m, p)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	C = o
	E = s
i:
	*(*int64)(unsafe.Add(b, uint32(l2))) = E
	m.G0 = f + 16
	m.StepsLeft = a
	return C
g:
	if j != 0 {
		goto j
	}
k:
	v = c + 16
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = v
	w = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = v + d*56
	if l1 <= w {
		h = 0
		n = 1
		i = q
		goto b
	}
	k = 1
	l = 0
	D = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = J + l
	m.StepsLeft = a - 1
	x = Fn12694(m, l0, e, l0+48, D)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if x == 0 {
		goto m
	}
	A = x
n:
	R = *(*int64)(unsafe.Add(b, uint32(e+8)))
	o = A
	p = c
	s = R
	goto c
e:
	m.StepsLeft = a - 1
	G = m.T0[t].(func(*base.Module, int32) int32)(m, 100)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
	goto f
a:
	m.StepsLeft = a
	return 0
j:
	base.MemoryFill(m, c, int32(0), j)
	goto k
b:
	if n != 0 {
		C = h
		E = i
		goto i
	}
	o = h
	p = c
	s = i
	goto c
o:
	h = g
	n = B
	i = r
	goto b
p:
	m.StepsLeft = a - 1
	g = Fn12693(m, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(z)))
	B = base.B2i32(g == 0)
	if l1 <= k {
		h = g
		n = B
		i = r
		goto b
	}
	if g == 0 {
		k = k + 1
		l = l + 56
		D = r
		goto l
	}
	goto o
m:
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = 0
	m.StepsLeft = a - 1
	y = Fn12695(m, e, f+8)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = e + 8
	P = *(*int64)(unsafe.Add(b, uint32(f)+8))
	Q = *(*int64)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(z))) = P + Q
	if y == 0 {
		goto p
	}
	A = y
	goto n
}
func Fn12728(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, e, j, k, l, n, o, p, q, r, s, t, f, u, c int32
	var d, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L int32
	var g int64
	_, _, _, _ = o, q, G, I
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if h != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = i - 8
	g = *(*int64)(unsafe.Add(a, uint32(e)))
	if 2 <= uint64(g) {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[51]))
	if j != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
l:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	goto f
i:
	*(*int64)(unsafe.Add(a, uint32(e))) = g - 1
	goto l
j:
	k = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = 57636660
		p = *(*int32)(unsafe.Add(a, _consts[53]))
		*(*int32)(unsafe.Add(a, _consts[53])) = p - l
		q = 57636696
		r = *(*int32)(unsafe.Add(a, _consts[54]))
		*(*int32)(unsafe.Add(a, _consts[54])) = r - 1
		goto k
	}
a:
	m.StepsLeft = b
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(v) <= uint32(c) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(w) <= uint32(c) {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(y) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
c:
	C = *(*int32)(unsafe.Add(a, _consts[51]))
	if C != 0 {
		goto n
	}
o:
	K = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if A == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12229(m, d, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto b
n:
	D = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 57636660
	H = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = H - E
	I = 57636696
	J = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = J - 1
	goto o
}
func Fn12762(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, h, b, i, j, k, l, n, o, d, p, e, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L int32
	var f, N int64
	_, _, _ = n, B, D
	g = 0
	h = m.G0
	b = h + -64
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	N = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(N)
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	m.StepsLeft = c - 1
	n = Fn12726(m, b, g)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if p != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	Fn12362(m, J, d, K, 0, 7811)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	m.G0 = b - -64
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(q) <= uint32(d) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(r) <= uint32(d) {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(d) < uint32(t) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = d
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	Fn12364(m, H)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
c:
	x = *(*int32)(unsafe.Add(a, _consts[51]))
	if x != 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = c - 1
	m.T0[F].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	v = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if v == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn12229(m, e, d)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = d
	goto b
h:
	y = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = c - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 57636660
	C = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = C - z
	D = 57636696
	E = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = E - 1
	goto i
}
func Fn12793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, h, q, r, s, t, i, u, v, w, d, x, y, z, A, B int32
	var e, C, D, E, f, F, G, H, I, g, c, J int32
	var j, k, l, n, o, K int64
	_ = D
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if p == 3 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	if s != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	g = H
g:
	if g == 0 {
		goto a
	}
	c = g
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = K
	J = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = c
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	q = Fn12249(m, h, 16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		g = q
		goto g
	}
b:
	m.StepsLeft = b
	return
f:
	t = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	i = m.T0[t].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(v) <= 15 {
		goto h
	}
i:
	j = *(*int64)(unsafe.Add(a, _consts[59]))
	if j <= 0 {
		goto d
	}
	k = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	l = base.I64_extend_i32_s(i)
	if j-l <= k {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
d:
	w = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	d = m.T0[w].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[53]))
	e = z + B
	*(*int32)(unsafe.Add(a, _consts[53])) = e
	C = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(C) < uint32(e) {
		goto k
	}
l:
	D = 57636696
	E = *(*int32)(unsafe.Add(a, _consts[54]))
	f = E + 1
	*(*int32)(unsafe.Add(a, _consts[54])) = f
	F = *(*int32)(unsafe.Add(a, _consts[62]))
	if uint32(f) <= uint32(F) {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = f
	c = d
	goto c
h:
	*(*int32)(unsafe.Add(a, _consts[58])) = 16
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[60])) = 1
	n = *(*int64)(unsafe.Add(a, _consts[63]))
	if base.B2i32(n == 0)|base.B2i32(k < n-l) != 0 {
		goto d
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, _consts[61])) = e
	goto l
}
func Fn12871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, j, q, r, s, t, u, e, k, v, l, n, w, d, x int32
	var g, y, z, A, B, f, o, h, C, D, E, F, G, H, i, I int32
	_ = z
	p = m.G0
	c = p - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto c
	}
	e = j
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if k == 0 {
		goto e
	}
	n = k - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(n)
	w = *(*int32)(unsafe.Add(a, uint32(l0+n&255<<2)+132))
	d = w
f:
	if l1 <= 1 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(e)+108))
	y = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if y <= g {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = g + 1
	B = *(*int32)(unsafe.Add(a, uint32(e)+104))
	f = B + g*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = 146
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if o != 0 {
		goto k
	}
	h = l0
l:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(h)+27)))
	D = C | 2
	*(*uint16)(unsafe.Add(a, uint32(h)+27)) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F+l2<<4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn12851(m, l0, 8797721, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(i) {
		goto b
	}
	I = i + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0+i<<2)+132)) = d
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if q == 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	t = Fn12415(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
	goto d
m:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	s = r | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(s)
	goto n
a:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = v + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
	d = l
	goto f
g:
	m.StepsLeft = b - 1
	Fn12288(m, l0, 8817273, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	z = Fn12428(m, e, 146, l1, d, l2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
k:
	h = o
	goto l
}
func Fn12888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, l, c, d, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, i, E, j, F, f, G, e, H, k, I, J int32
	var K, L, g int32
	_, _ = y, A
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	if h&1 != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(n) <= uint32(c) {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(o) <= uint32(c) {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(q) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
c:
	if l3 != 0 {
		goto i
	}
	f = l2
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	e = Fn12249(m, G, 16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = e
	if e == 0 {
		goto k
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+13)))
	L = K | 4
	*(*uint16)(unsafe.Add(a, uint32(l1)+13)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	g = 1
f:
	m.StepsLeft = b
	return g
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	l = h & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(l)
	goto c
d:
	u = *(*int32)(unsafe.Add(a, _consts[51]))
	if u != 0 {
		goto l
	}
m:
	C = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if s == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn12229(m, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	v = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 57636660
	z = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = z - w
	A = 57636696
	B = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = B - 1
	goto m
i:
	i = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	j = Fn12872(m, E, l2, i)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		g = i
		goto f
	}
	f = j
	goto j
k:
	k = 0
	if f == k {
		g = k
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12666(m, I, f, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn12944(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, f, z, A, g, h, i, B, j, C, D, E, F, G, k int32
	var H, o, p, l, q, n, I, J, r, s, K, L, N, O, P, Q int32
	var t, R, u, S, v, w, e, T, x, d int32
	var U int64
	c = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	m.StepsLeft = b - 1
	f = Fn12235(m, U+1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f
	if f != 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if N != 0 {
		d = c
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if O != 0 {
		d = c
		goto a
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if 0 < Q {
		goto e
	}
f:
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(t)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = R + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if u == t {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn12288(m, u, 8395762, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 7
	w = *(*int32)(unsafe.Add(a, uint32(v)+164))
	if w == 0 {
		d = c
		goto a
	}
	e = w
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7
	T = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = T + 1
	x = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if x != 0 {
		e = x
		goto g
	}
	d = c
a:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
d:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if A != 0 {
		goto h
	}
	r = c
	s = f
i:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(s+r))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = L
	goto a
h:
	g = 8
	h = 0
	i = c
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*int16)(unsafe.Add(a, uint32(B+h))))
	if 0 <= j {
		goto k
	}
	if j == -1 {
		k = 68
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	F = *(*int32)(unsafe.Add(a, uint32(E+g)))
	m.StepsLeft = b - 1
	G = Fn12935(m, F)
	a = m.M
	b = m.StepsLeft
	k = G
c:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = 65
	p = base.I32_extend8_s(k)
	if p <= o {
		goto l
	}
	l = p
m:
	if 67 <= l {
		goto n
	}
	q = l
o:
	*(*uint8)(unsafe.Add(a, uint32(H+i))) = uint8(q)
	n = i + 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if uint32(n) < uint32(I) {
		g = g + 16
		h = h + 2
		i = n
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = n
	s = J
	goto i
k:
	C = *(*int32)(unsafe.Add(a, uint32(y)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+j*12)+5)))
	k = D
	goto c
l:
	l = o
	goto m
n:
	q = 67
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 1
	goto f
}
func Fn13160(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, o, p, q, r, b, h, s, t, u, v, w, x, i, y int32
	var j, k, z, A, e, l, B, C, D, E, F, G, f, n, H, I int32
	var J, K, L int32
	var N, O, P, Q, R int64
	_, _ = D, J
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(g)+16)))
	if 0 <= o {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = r
f:
	if b == 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	N = int64(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if base.B2i32(int64(1)<<(uint(N)%64)&-6148914691236517206 == 0) == 0 {
		goto g
	}
	if h != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	n = f & -4097
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(n)
	if f&18 == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if H&32 != 0 {
		goto a
	}
	I = n | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(I)
	m.StepsLeft = c - 1
	J = Fn12360(m, b)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
c:
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	p = Fn12385(m, l0, 40)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		b = p
		goto f
	}
b:
	m.StepsLeft = c
	return
g:
	if h == 0 {
		goto a
	}
	goto c
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)+104))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(v+w*20-4)))
	m.StepsLeft = c - 1
	i = Fn12594(m, b, d, x)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	j = 0
	if t != 0 {
		goto i
	}
	k = base.B2i32(i <= j)
j:
	if k == 0 {
		goto k
	}
	goto c
i:
	k = base.B2i32(j <= i)
	goto j
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if z&144 != 0 {
		goto l
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	l = e & -4097
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(l)
	if e&18 == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if B&32 != 0 {
		goto a
	}
	C = l | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(C)
	m.StepsLeft = c - 1
	D = Fn12360(m, b)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	m.StepsLeft = c
	return
l:
	m.StepsLeft = c - 1
	Fn12293(m, b)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn13194(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var x, b, c, d, k, l, n, o, p, q, r, s, t, u, v int32
	var w int64
	var e, f, y, z, A, B, C, g, h, D, E, F, G, H, i, j float64
	var I, J, K, L, N float64
	x = m.G0
	b = x - 32
	if uint64(l1-4503599627370496) <= 18437736874454810624 {
		w = base.I64_rem_s(l1, int64(16384))
		e = base.F64_convert_i64_s(l1 - w)
		*(*float64)(unsafe.Add(a, uint32(b)+24)) = e
		f = *(*float64)(unsafe.Add(a, uint32(l0)))
		*(*float64)(unsafe.Add(a, uint32(b)+16)) = f
		*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(f, e)
		c = b + 16
		d = b + 24
		k = base.F64_gt(base.F64_abs(f), base.F64_abs(e))
		if k != 0 {
			l = c
		} else {
			l = d
		}
		y = *(*float64)(unsafe.Add(a, uint32(l)))
		z = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		if k != 0 {
			n = d
		} else {
			n = c
		}
		A = *(*float64)(unsafe.Add(a, uint32(n)))
		B = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(z, base.F64_add(A, base.F64_sub(y, B)))
		C = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0))) = C
		g = base.F64_convert_i64_s(w)
		*(*float64)(unsafe.Add(a, uint32(b)+24)) = g
		h = *(*float64)(unsafe.Add(a, uint32(l0)))
		*(*float64)(unsafe.Add(a, uint32(b)+16)) = h
		*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(h, g)
		o = base.F64_gt(base.F64_abs(h), base.F64_abs(g))
		if o != 0 {
			p = c
		} else {
			p = d
		}
		D = *(*float64)(unsafe.Add(a, uint32(p)))
		E = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		if o != 0 {
			q = d
		} else {
			q = c
		}
		F = *(*float64)(unsafe.Add(a, uint32(q)))
		G = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(E, base.F64_add(F, base.F64_sub(D, G)))
		H = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0))) = H
		return
	}
	i = base.F64_convert_i64_s(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(j, i)
	r = b + 16
	s = b + 24
	t = base.F64_gt(base.F64_abs(j), base.F64_abs(i))
	if t != 0 {
		u = r
	} else {
		u = s
	}
	I = *(*float64)(unsafe.Add(a, uint32(u)))
	J = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		v = s
	} else {
		v = r
	}
	K = *(*float64)(unsafe.Add(a, uint32(v)))
	L = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(J, base.F64_add(K, base.F64_sub(I, L)))
	N = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	return
}
func Fn13225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, v, w, h, x, d, e, f, n, o, y, p, q, r, z int32
	var i, j, k, s, A, B, t, u, l, C, D, E, F, G, H, I int32
	var J, K, L int32
	_, _ = G, I
	if l1 == 186 {
		goto c
	}
	g = l3 + 1
	m.StepsLeft = a - 1
	c = Fn12235(m, base.I64_extend_i32_s(g))
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	if g != 0 {
		goto e
	}
f:
	if l3 != 0 {
		goto g
	}
h:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	x = int32(*(*int8)(unsafe.Add(b, uint32(h)+uint32(_consts[64]))))
	if x < 0 {
		goto i
	}
j:
	if l4 == 0 {
		goto k
	}
	i = c
	j = l4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if k == s {
		goto m
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[65]))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[65]))))
	t = A - B
	if t != 0 {
		l = t
		goto b
	}
n:
	u = 1
	i = i + u
	j = j + u
	goto l
c:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 1
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn12364(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 7
e:
	base.MemoryFill(m, c, int32(0), g)
	goto f
g:
	base.MemoryCopy(m, c, l2, l3)
	goto h
i:
	if h == 91 {
		goto o
	}
	d = h
p:
	e = 1
	f = c
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e+c))))
	if d == n {
		goto r
	}
	p = n
	q = e
s:
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(p)
	r = 1
	e = q + r
	f = f + r
	goto q
o:
	d = 93
	goto p
t:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(z)
	goto j
r:
	o = e + 1
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c+o))))
	if d != y {
		goto t
	}
	p = d
	q = o
	goto s
b:
	*(*int32)(unsafe.Add(b, uint32(l5))) = l
	C = *(*int32)(unsafe.Add(b, _consts[51]))
	if C != 0 {
		goto u
	}
v:
	K = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	m.T0[K].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
k:
	l = 1
	goto b
m:
	if k != 0 {
		goto n
	}
	l = 0
	goto b
u:
	D = *(*int32)(unsafe.Add(b, _consts[52]))
	m.StepsLeft = a - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 57636660
	H = *(*int32)(unsafe.Add(b, _consts[53]))
	*(*int32)(unsafe.Add(b, _consts[53])) = H - E
	I = 57636696
	J = *(*int32)(unsafe.Add(b, _consts[54]))
	*(*int32)(unsafe.Add(b, _consts[54])) = J - 1
	goto v
}
func Fn13712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, d, i, p, z, j, A, B, C, e, k, D, q, E, r int32
	var F, s, t, l, G, u, H, I, J, f, v, g, K, L, N, h int32
	var n, O, w, P, Q, R, o, x, S, T int32
	_, _ = Q, S
	y = m.G0
	c = y - 16
	m.G0 = c
	if l3 != 0 {
		goto c
	}
	d = 9076928
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(p) {
		goto e
	}
	s = i
f:
	m.StepsLeft = b - 1
	t = Fn4554(m, s, d, l4)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(v) < 2 {
		o = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v - 1
	m.StepsLeft = b - 1
	g = Fn4586(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+20))
	N = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = N + 8
	n = L << 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Q = Fn4597(m, P, d, l4, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = g
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l2 != 0 {
		goto j
	}
	x = 12
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	m.StepsLeft = b - 1
	S = Fn4605(m, o, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = l3
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = p - 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	j = Fn4586(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	B = *(*int32)(unsafe.Add(a, uint32(j)+20))
	C = *(*int32)(unsafe.Add(a, uint32(j)+16))
	e = C
	k = B * 24
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = F
	goto f
a:
	m.StepsLeft = b
	return
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if D != 0 {
		goto n
	}
o:
	r = 24
	e = e + r
	k = k - r
	goto l
n:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	goto o
g:
	m.StepsLeft = b - 1
	l = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = b - 1
	Fn4557(m, l, 8, u, u)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn4599(m, I, d, l4, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = l
	goto b
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if O != 0 {
		goto p
	}
q:
	w = 16
	h = h + w
	n = n - w
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(h))) = 12
	goto q
j:
	x = 13
	goto k
}
func Fn13854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, h, k, l, i, n, o, p, j, q, r, e, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, f int32
	c = l1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == l2 {
		f = l2
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g = d - 9
	h = 0
	if base.B2i32(23 < uint32(g))|base.B2i32(int32(1)<<(uint(g)%32)&8388635 == h) == h {
		goto e
	}
	switch d - 61 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if d == 0 {
		goto h
	}
	if d != 47 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8598
	m.StepsLeft = b
	return c + 1
b:
	m.StepsLeft = b
	return f
e:
	c = c + 1
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8599
	f = c + 1
	goto b
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if z&16 == 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	D = Fn13806(m, B, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = *(*int32)(unsafe.Add(a, uint32(G)+28))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8597
	m.StepsLeft = b
	return c
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if v != 1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn13804(m, w, x, 16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return l2
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8561
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if k&16 == 0 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if n&1 != 0 {
		goto n
	}
	j = i
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto p
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = u
	m.StepsLeft = b
	return c + 1
l:
	m.StepsLeft = b - 1
	Fn13919(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn13920(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = p
	goto o
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if t != 0 {
		f = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
i:
	m.StepsLeft = b - 1
	Fn13919(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
}
func Fn13906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, d, A, B, C, D, E, f, F, G, H, h, I, J, g, K int32
	var L, i, N, O, P, Q, R, c int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e != 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if p == 1 {
		goto f
	}
	m.StepsLeft = b - 1
	O = Fn13817(m, l0, 10640976, 3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		c = l2
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn13804(m, Q, l1, 45)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8639
c:
	m.StepsLeft = b
	return l1 + 1
b:
	m.StepsLeft = b
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8639
	c = l1
	goto b
e:
	if e != 60 {
		goto h
	}
	m.StepsLeft = b - 1
	l = Fn13817(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = l2
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8638
	goto c
h:
	if e != 45 {
		goto g
	}
	m.StepsLeft = b - 1
	j = Fn13817(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8637
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn13804(m, q, r, 15)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = 2
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = z
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if A == B {
		i = d
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if C&16 == 0 {
		goto i
	}
	f = d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if F&1 != 0 {
		goto k
	}
	h = f
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	g = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	if g != 0 {
		i = g
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if L != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
d:
	base.MemoryFill(m, i, int32(0), int32(48))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = N
	m.StepsLeft = b
	return l2
i:
	m.StepsLeft = b - 1
	Fn13919(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = E
	goto j
k:
	m.StepsLeft = b - 1
	Fn13920(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = H
	goto l
}
func Fn14210(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, f, j, v, w, x, k, e, y, z, l, A, n int32
	var g, h, d, B, C, D, E, F, G, H, o, I, J, p, i, q int32
	var K, L, r, N, O int32
	_, _ = I, N
	s = m.G0
	c = s - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	e = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b - 1
	Fn4567(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if l != 0 {
		goto f
	}
g:
	n = k + 48
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	F = Fn24553(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn14311(m, F, h, 5, 8491487)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = G
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	m.StepsLeft = b - 1
	I = Fn4604(m, e, c+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = g
	goto h
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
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
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
c:
	p = k + 44
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn14312(m, i, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if L&64 != 0 {
		goto l
	}
	r = 262
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	m.StepsLeft = b - 1
	N = Fn4604(m, e, c+16)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = i + 24
	goto k
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if A == 2 {
		goto c
	}
	goto g
i:
	m.StepsLeft = b - 1
	d = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	E = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(E)
	o = d
	goto j
l:
	r = 6
	goto m
}
func Fn14221(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, t, K, u, L, i, e, N, O, f, P, v, w, j, k int32
	var x, y, Q, R, z, g, A, h, B, l, C, D, S, T, U, E int32
	var F, V, W, X, d, n, Y, Z, G, H, aa, ab, ac, I, ad, ae int32
	var af, o, p, q, r, s, ag int32
	J = m.G0
	c = J - 32
	m.G0 = c
	t = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != t {
		goto i
	}
	e = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 8 {
		goto j
	}
	if l2 != 0 {
		goto e
	}
	o = 1
	p = 0
	q = 9
	r = e
	s = 18
f:
	m.StepsLeft = b - 1
	Fn691(m, q, o, p, s, r)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	u = 1
	m.StepsLeft = b - 1
	Fn690(m, u, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		i = 0
		o = i
		p = i
		q = t
		r = 0
		s = i
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = 1
	p = af + 16
	q = 3
	r = e
	s = 0
	goto f
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = l - 16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if F == 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(l-12)))
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if Y != Z {
		goto m
	}
	if d == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = ac + 1
	if I == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
g:
	m.StepsLeft = b - 1
	Fn5484(m, n)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14660(m, n, l1, C)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
j:
	if l2 == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if f == l2 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if P&1 != 0 {
		goto n
	}
	z = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(g == l2)
	if g == l2 {
		h = A
		goto d
	}
	if g != 0 {
		z = g
		goto o
	}
	h = A
d:
	B = h
p:
	if B != 0 {
		goto c
	}
	goto e
n:
	v = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if v == 0 {
		goto q
	}
	w = v + 1
	j = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		h = y
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+288))
	R = *(*int32)(unsafe.Add(a, uint32(Q+j)))
	if R != l2 {
		w = k
		j = j + 4
		goto r
	}
	h = y
	goto d
q:
	B = 0
	goto p
k:
	S = *(*int32)(unsafe.Add(a, uint32(l)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
l:
	V = *(*int32)(unsafe.Add(a, uint32(E)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, c+16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	if d != 0 {
		goto s
	}
h:
	H = 11323640
t:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	m.StepsLeft = b - 1
	Fn13622(m, 8, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G != 0 {
		H = G
		goto t
	}
	goto h
	goto h
}
func Fn14227(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, o, p, q, h, j, k, r, s, t, u, v, w, x int32
	var y, g, z, l, A, B, e, f, C, n, D, E, F, G int32
	i = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -12
	m.StepsLeft = b - 1
	p = Fn728(m, o, 8527715, d+-48)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = h - 16
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	x = *(*int32)(unsafe.Add(a, uint32(c)+60))
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	g = Fn14228(m, j, u, w, x, y, d+-17)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn24553(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5032(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	n = f + 16
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if E != 1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, g)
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
c:
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if l == 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if A == 2 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto b
e:
	base.MemoryCopy(m, n, g, e)
	goto f
}
func Fn14316(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, j, t, d, u, f, v, k, g, w, l, x, y, z, A, c int32
	var B, n, o, p, C, D, E, F, G, H, q, r, I, J, K, L int32
	var N, i, O, s int32
	var e int64
	_ = I
	h = 0
	if l0 == h {
		d = h
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		d = h
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	d = t
d:
	if d == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 8 < uint32(f) {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v == 1 {
		goto i
	}
	k = l1
j:
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if int32(1)<<(uint(f)%32)&408 == 0 {
		goto k
	}
l:
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn5510(m, d, g+16, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	s = O + 1
	if s == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
e:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn13622(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
i:
	k = 57621664
	goto j
k:
	if f == 1 {
		goto c
	}
	if f != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14405(m, l0, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if x != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn14720(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	c = m.T0[A].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
	q = 0
n:
	r = q
o:
	m.StepsLeft = b - 1
	I = Fn5482(m, d, r)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	Fn14720(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto l
m:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10782344
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	o = g + 16
	if o == n {
		goto f
	}
	m.StepsLeft = b - 1
	p = Fn5075(m, o, z)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	if p != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5445(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	goto o
f:
	E = *(*int32)(unsafe.Add(a, _consts[28]))
	if E == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[29]))
	if F == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	q = c
	goto n
}
func Fn14336(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ad, aO, c, aP, aQ, ae, af, ag, n, aR, ah, ai, g, aj, r int32
	var s, t, aS, d, u, v, ak, aT, al, h, aU, i, am, w, x, an int32
	var ao, ap, y, aq, ar, z, as, A, B, C, o, at, D, E, aV, F int32
	var G, au, av, aw, H, ax, ay, I, az, J, K, L, p, aA, N, O int32
	var aB, P, aC, Q, R, S, q, aD, T, U, aE, aF, aG, aW, aX, V int32
	var f, W, X, Y, aH, aY, aI, j, aZ, Z, aa, ab, ac, aJ, a0, aK int32
	var k, a1, a2, aL, a3, a4, l, aM, a5, aN int32
	e = 0
	if l0 == e {
		c = e
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		c = e
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	c = aO
i:
	if c == 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch aQ - 1 {
	case 0:
		g = c
		goto e
	case 1:
		goto u
	default:
		l = e
	}
a:
	m.StepsLeft = b
	return l
j:
	if c == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = 1
	if uint32(aN) < uint32(a5-aN) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aM
k:
	m.StepsLeft = b
	return 0
f:
	l = -1
	goto a
t:
	m.StepsLeft = b - 1
	Fn13622(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP == 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return 0
e:
	if g == 0 {
		l = e
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aj == 0 {
		l = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = s + 16
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if aS != 0 {
		goto v
	}
	d = 0
w:
	if r == d {
		goto x
	}
	if r == 0 {
		goto y
	}
	if d == 0 {
		goto z
	}
	u = r
	v = d
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ak != aT {
		goto B
	}
	al = 1
	if ak != 0 {
		u = u + al
		v = v + al
		goto A
	}
	h = 1
b:
	if h != 0 {
		l = e
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if i == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if am != 3 {
		goto l
	}
	w = t
	x = 8619845
	an = 3
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ao == ap {
		goto D
	}
	ar = ao - ap
E:
	if ar != 0 {
		goto l
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	as = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if base.B2i32(z == 0)|base.B2i32(z != as) != 0 {
		D = z
		E = as
		goto m
	}
	A = i + 1
	B = 8739209
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if o == 0 {
		D = o
		E = C
		goto m
	}
	at = 1
	if o == C {
		A = A + at
		B = B + at
		goto F
	}
	D = o
	E = C
m:
	if D-E != 0 {
		goto h
	}
l:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aV != 2 {
		goto n
	}
	if am != 5 {
		goto o
	}
	F = t
	G = 8491487
	au = 5
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if av == aw {
		goto H
	}
	ay = av - aw
I:
	if ay != 0 {
		goto o
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if base.B2i32(I == 0)|base.B2i32(I != az) != 0 {
		N = I
		O = az
		goto p
	}
	J = i + 1
	K = 8973757
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if p == 0 {
		N = p
		O = L
		goto p
	}
	aA = 1
	if p == L {
		J = J + aA
		K = K + aA
		goto J
	}
	N = p
	O = L
p:
	if N-O != 0 {
		goto h
	}
o:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if base.B2i32(P == 0)|base.B2i32(P != aC) != 0 {
		T = P
		U = aC
		goto q
	}
	Q = aB + 1
	R = 8491488
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if q == 0 {
		T = q
		U = S
		goto q
	}
	aD = 1
	if q == S {
		Q = Q + aD
		R = R + aD
		goto K
	}
	T = q
	U = S
q:
	if T-U != 0 {
		goto n
	}
h:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aE != 0 {
		goto L
	}
M:
	aG = 11323640
N:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+9)))
	m.StepsLeft = b - 1
	Fn13622(m, 14, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto g
	}
	goto f
u:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ae != 0 {
		g = ae
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if af == 0 {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if ag == 0 {
		goto r
	}
	n = ag
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aR == 1 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ah != 0 {
		n = ah
		goto O
	}
r:
	ai = 0
Q:
	g = ai
	goto e
P:
	ai = n
	goto Q
v:
	d = t
	goto w
x:
	h = 1
	goto b
y:
	h = 0
	goto b
z:
	h = 0
	goto b
B:
	h = 0
	goto b
n:
	V = g + 48
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(V)))
	if f != 0 {
		goto R
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	m.StepsLeft = b - 1
	aL = Fn5439(m, g, a2, d)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto g
	}
	if aL != 0 {
		aM = aL
		goto j
	}
	m.StepsLeft = b - 1
	Fn13622(m, 14, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto g
	}
	goto f
D:
	y = 1
	aq = an - y
	if aq != 0 {
		w = w + y
		x = x + y
		an = aq
		goto C
	}
	ar = 0
	goto E
H:
	H = 1
	ax = au - H
	if ax != 0 {
		F = F + H
		G = G + H
		au = ax
		goto G
	}
	ay = 0
	goto I
L:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF != 0 {
		aG = aF
		goto N
	}
	goto M
R:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d == W {
		goto S
	}
	if d == 0 {
		goto T
	}
	if W == 0 {
		goto U
	}
	X = d
	Y = W
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aH != aY {
		goto W
	}
	aI = 1
	if aH != 0 {
		X = X + aI
		Y = Y + aI
		goto V
	}
	j = 1
c:
	if j == 0 {
		V = f
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Z == aa {
		goto X
	}
	if Z == 0 {
		goto Y
	}
	if aa == 0 {
		goto Z
	}
	ab = Z
	ac = aa
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aJ != a0 {
		goto ab
	}
	aK = 1
	if aJ != 0 {
		ab = ab + aK
		ac = ac + aK
		goto aa
	}
	k = 1
d:
	if k == 0 {
		V = f
		goto s
	}
	aM = f
	goto j
S:
	j = 1
	goto c
T:
	j = 0
	goto c
U:
	j = 0
	goto c
W:
	j = 0
	goto c
X:
	k = 1
	goto d
Y:
	k = 0
	goto d
Z:
	k = 0
	goto d
ab:
	k = 0
	goto d
}
func Fn14528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, t, u, g, v, e, w, x, y, d, h, n, z, A, o int32
	var B, C, D, i, E, F, p, G, j, H, I, f, k, J, K, L int32
	var q, r, N, O, P, Q, R, S, T, U, l int32
	var V int64
	c = l0 - 40
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == 0 {
		goto h
	}
c:
	g = 57624728
	v = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[71])) = v
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = x
	h = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	n = d + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if A == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[71]))
	B = *(*int32)(unsafe.Add(a, _consts[72]))
	if o == B {
		goto j
	}
	i = o
k:
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(i))) = V
	F = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = F + 16
e:
	d = d + (w<<1&8 ^ 24)
	h = h - 1
	goto i
b:
	m.StepsLeft = b
	return l
h:
	m.StepsLeft = b - 1
	T = Fn4440(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = T
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+20))
	I = *(*int32)(unsafe.Add(a, uint32(j)+16))
	f = I
	k = H * 24
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if J != 0 {
		goto o
	}
p:
	q = 24
	f = f + q
	k = k - q
	goto n
j:
	m.StepsLeft = b - 1
	Fn4696(m, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, _consts[71]))
		i = D
		goto k
	}
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn14520(m, p, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	r = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	N = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (N - r) >> 4
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if Q != 0 {
		goto g
	}
	l = 0
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn14520(m, K, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto p
g:
	m.StepsLeft = b - 1
	R = Fn4438(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = R
	goto b
}
func Fn14578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, U, V, n, W, z, j, X, Y, Z, aa, ab, o, f, ac int32
	var A, B, ad, ae, C, af, ag, ah, ai, p, g, aj, D, E, ak, al int32
	var k, am, F, an, ao, ap, e, G, H, I, h, d, J, K, L, q int32
	var r, s, t, u, N, O, aq, P, v, w, l, x, ar, y, as, Q int32
	var R, S, T, at int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	i = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	U = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if U != 1 {
		j = 10
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	n = Fn14003(m, V, l4, l3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = n
	z = 0
	if n == z {
		j = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 4
	j = n
b:
	if j == 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return base.B2i32(j == 0)
a:
	m.StepsLeft = b
	return 0
g:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == 0 {
		goto i
	}
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l6)))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	f = aa
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(ac) <= uint32(f) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 0 {
		goto l
	}
m:
	f = f + 1
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at + l5
	goto h
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Y == 0 {
		goto d
	}
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(l6))) = f
	ah = *(*int32)(unsafe.Add(a, uint32(l7)))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	g = ah
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aj) <= uint32(g) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if D == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E != 0 {
		goto p
	}
q:
	g = g + 1
	goto o
c:
	goto n
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	C = A + ae*f
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32, int32))(m, ad, C, Z-l4+af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto m
r:
	*(*int32)(unsafe.Add(a, uint32(l7))) = g
	e = c + 20
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = G + l5 - G
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(H) < uint32(I) {
		goto s
	}
	h = I
t:
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != 0 {
		goto u
	}
	if uint32(h) < uint32(d) {
		goto v
	}
	v = h
w:
	w = J
	l = d
	x = K
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == v {
		R = w
		S = v
		T = x
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = int32(*(*int8)(unsafe.Add(a, uint32(ar+l))))
	as = base.B2i32(y&255 == 10)
	if y&255 == 10 {
		goto y
	}
	Q = x + base.B2i32(-65 < y)
z:
	w = w + as
	l = l + 1
	x = Q
	goto x
e:
	goto r
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(p)+12))
	k = D + al*g
	am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	F = 1
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32))(m, ak, k, am+F, an+F, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto q
s:
	h = H
	goto t
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	goto d
u:
	if uint32(h) < uint32(d) {
		goto A
	}
	q = h
B:
	r = L + d<<2
	s = J
	t = q - d
	u = K
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		R = s
		S = q
		T = u
		goto f
	}
	N = 1
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = base.B2i32(O == 10)
	if O == 10 {
		goto D
	}
	P = u + N
E:
	r = r + 4
	s = s + aq
	t = t - 1
	u = P
	goto C
A:
	q = d
	goto B
D:
	P = N
	goto E
v:
	v = d
	goto w
y:
	Q = 1
	goto z
}
func Fn14667(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, p, q, f, r, s, g, t, u, c, v, w, x int32
	var y, e, h, z, A, B, C, D, E, F, G, H, I, J, K, j int32
	var L, N, k, O, P, i int32
	var Q, R, S int64
	_ = J
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+228))
	if o != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b - 1
	r = Fn4438(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn4586(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		i = g
		goto b
	}
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(u)
	m.StepsLeft = b - 1
	c = Fn5009(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(w)
	Q = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(c)+30)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	S = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	x = *(*int32)(unsafe.Add(a, uint32(f)+20))
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e = y
	h = x * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if L&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	k = N - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = 0
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(P)
	i = g
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
f:
	m.StepsLeft = b - 1
	p = Fn4441(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		i = p
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if z == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+20)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0-16, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 8 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4700(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
e:
	m.StepsLeft = b - 1
	J = Fn4590(m, g, A, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	j = 24
	e = e + j
	h = h - j
	goto g
}
func Fn14778(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, g, h, e, c, i, j, f, k int64
	var l, n, o, p, q int32
	a = *(*int64)(unsafe.Add(b, uint32(l1)+24))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if l&8 != 0 {
		goto e
	}
	if base.B2i32(a == 0) == 0 {
		goto f
	}
g:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+9)))
	if q&64 == 0 {
		goto c
	}
h:
	k = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = k ^ -1
c:
	return 0
d:
	return -1
e:
	if base.B2i32(a == 0) == 0 {
		goto i
	}
j:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+9)))
	if o&64 != 0 {
		goto h
	}
	goto c
i:
	d = *(*int64)(unsafe.Add(b, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+9)))
	switch n&7 - 1 {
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
	default:
	}
	e = a & d
a:
	*(*int64)(unsafe.Add(b, uint32(l0))) = e
	goto j
q:
	h = base.I64_rem_u_s(d, a)
	e = h
	goto a
p:
	g = base.I64_div_u_s(d, a)
	e = g
	goto a
o:
	e = a * d
	goto a
n:
	e = d - a
	goto a
m:
	e = a + d
	goto a
l:
	e = a ^ d
	goto a
k:
	e = a | d
	goto a
f:
	c = *(*int64)(unsafe.Add(b, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+9)))
	switch p&7 - 1 {
	case 0:
		goto r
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
	case 6:
		goto x
	default:
	}
	f = a & c
b:
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	goto g
x:
	if base.B2i32(a == -1)&base.B2i32(c == int64(-9223372036854775807-1)) != 0 {
		goto d
	}
	j = base.I64_rem_s(c, a)
	f = j
	goto b
w:
	if base.B2i32(a == -1)&base.B2i32(c == int64(-9223372036854775807-1)) != 0 {
		goto d
	}
	i = base.I64_div_s(c, a)
	f = i
	goto b
v:
	f = a * c
	goto b
u:
	f = c - a
	goto b
t:
	f = a + c
	goto b
s:
	f = a ^ c
	goto b
r:
	f = a | c
	goto b
}
func Fn14951(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, c, q, g, x, h, y, d, z, e, A, B, f int32
	var C, r, s, D, k, t, u, E, F, v, w, G, H, I, J, i int32
	var j int64
	l = 0
	if l0 == l {
		goto f
	}
	n = 6
	if l1 == 0 {
		i = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if o == 0 {
		goto g
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if g <= p {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	h = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	if g == 0 {
		d = h
		goto c
	}
	base.MemoryFill(m, h, int32(0), g)
	d = h
c:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	e = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, 12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e != 0 {
		goto j
	}
	t = 64
	if d == 0 {
		i = t
		goto b
	}
	v = t
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if w != 0 {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = v
b:
	m.StepsLeft = b
	return i
f:
	m.StepsLeft = b
	return 35
g:
	m.StepsLeft = b
	return 34
h:
	if g == 0 {
		d = l
		goto c
	}
	i = n
	goto b
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b
	return 64
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = u
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	f = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, 36)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	r = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if r != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = e
	m.StepsLeft = b
	return 0
m:
	u = 64
	goto e
n:
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if s != 0 {
		u = s
		goto e
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	goto q
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, c, w)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn15115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, H, I, f, J, r, s, K, t, c, L, u, v, w, g int32
	var x, h, i, N, j, O, y, P, z, Q, k, A, B, l, n, C int32
	var R, D, E, F, d, o, G, e int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if p == 0 {
		goto d
	}
	f = p
e:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J == 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(l1) < uint32(t) {
		goto h
	}
	c = t
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+781)))
	if L != 0 {
		goto j
	}
	if c == 0 {
		goto k
	}
	F = c << 2
	if F == 0 {
		d = c
		goto a
	}
	base.MemoryFill(m, l2, int32(0), F)
	d = c
a:
	o = 0
	if uint32(l1) <= uint32(d) {
		e = o
		goto b
	}
	G = (l1 - d) << 2
	if G == 0 {
		e = o
		goto b
	}
	base.MemoryFill(m, l2+d<<2, int32(0), G)
	e = o
b:
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	q = Fn15116(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if q != 0 {
		e = q
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	f = I
	goto e
c:
	m.StepsLeft = b
	return 0
f:
	r = 0
	m.StepsLeft = b - 1
	s = Fn15114(m, l0, r, r, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if s != 0 {
		e = s
		goto b
	}
	goto g
h:
	c = l1
	goto i
j:
	if c == 0 {
		goto l
	}
	u = c & 3
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = 0
	if 4 <= uint32(c) {
		goto m
	}
	A = w
n:
	B = A << 2
	l = v + B
	n = l2 + B
	C = u
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	D = 4
	E = C - 1
	if E != 0 {
		l = l + D
		n = n + D
		C = E
		goto o
	}
	d = c
	goto a
l:
	d = 0
	goto a
m:
	g = 0
	x = w
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = g + l2
	i = g + v
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	j = 4
	O = *(*int32)(unsafe.Add(a, uint32(i+j)))
	*(*int32)(unsafe.Add(a, uint32(h+j))) = O
	y = 8
	P = *(*int32)(unsafe.Add(a, uint32(i+y)))
	*(*int32)(unsafe.Add(a, uint32(h+y))) = P
	z = 12
	Q = *(*int32)(unsafe.Add(a, uint32(i+z)))
	*(*int32)(unsafe.Add(a, uint32(h+z))) = Q
	k = x + j
	if c&-4 != k {
		g = g + 16
		x = k
		goto p
	}
	if u == 0 {
		d = c
		goto a
	}
	A = k
	goto n
k:
	d = 0
	goto a
}
func Fn15202(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z int32
	switch l2 - 1 {
	case 0:
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		return
	case 1:
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l1))) = c + d
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e + f
		return
	case 2:
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l1))) = g + (h + (i + j))
		k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k + (l + (n + o))
		p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + (q + (r + s))
		return
	default:
		t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		*(*int32)(unsafe.Add(a, uint32(l1))) = t + (u + (v + (w + (x + (y + (z + A))))))
		B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		I = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B + (C + (D + (E + (F + (G + (H + I))))))
		J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		O = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		P = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		R = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J + (K + (L + (N + (O + (P + (Q + R))))))
		S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		Z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = S + (T + (U + (V + (W + (X + (Y + Z))))))
		return
	}
}
func Fn15245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, e, h, n, s, t, u, v, w, x, i, f, g, j, o int32
	var p, q, y, z, A, B, C, D, E, F, k, l, G, H, I, J int32
	var d int32
	r = m.G0
	c = r - 16
	m.G0 = c
	e = 7
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h&8 == 0 {
		d = e
		goto a
	}
	n = l3 & 16
	if n == 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if v == 0 {
		d = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w&2147418112|h&32768 == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+788)))
	if x&16 == 0 {
		d = e
		goto a
	}
b:
	if l2 == 0 {
		goto f
	}
	i = int32(uint32(n) >> 4)
	f = 0
	if l2 == 1 {
		l = f
		goto c
	}
	g = l4
	j = f
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = l1 + j
	p = c + 12
	q = c + 14
	y = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	z = *(*int32)(unsafe.Add(a, uint32(y)+168))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, i, o, p, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	D = *(*int32)(unsafe.Add(a, uint32(C)+168))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, i, o+1, p, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*int32)(unsafe.Add(a, uint32(g+4))) = F
	k = j + 2
	if l2&-2 != k {
		g = g + 8
		j = k
		goto g
	}
	if l2&1 != 0 {
		l = k
		goto c
	}
	d = f
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
e:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+250)))
	if s == 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t&2147418112|h&32768 == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+788)))
	if u&2 != 0 {
		goto b
	}
	d = e
	goto a
f:
	d = 0
	goto a
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	H = *(*int32)(unsafe.Add(a, uint32(G)+168))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, i, l1+l, c+12, c+14)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
		*(*int32)(unsafe.Add(a, uint32(l4+l<<2))) = J
		d = f
		goto a
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn15246(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bD, s, t, bE, bF, bG, bH, bI, bJ, bK, bL, bM, d, am, c, bN int32
	var an, ao, bO, bP, bQ, bR, bS, bT, bU, u, v, bV, bW, ap, w, x int32
	var aq, ar, as, f, l, y, at, bX, j, z, au, bY, g, av, n, bZ int32
	var aw, ax, A, b0, ay, Q, az, aA, aB, k, o, R, aC, aD, b1, aE int32
	var B, C, aF, D, E, p, aG, aH, aI, aJ, aK, aL, F, aM, aN, aO int32
	var S, G, b2, aP, aQ, q, T, aR, aS, U, aT, b3, b4, b5, aU, r int32
	var aV, aW, V, b6, b7, W, h, b8, aX, b9, ca, cb, aY, cc, cd, X int32
	var aZ, Y, Z, a0, H, ce, e, I, cf, aa, ab, a1, ac, a2, a3, ad int32
	var J, cg, ae, af, a4, ag, a5, a6, ch, a7, a8, ah, ci, cj, ck, a9 int32
	var ba, i int32
	var ai, bb, bc, aj, cl, bd, be, bf, cm, cn, bg, bh, bi, co, ak, bj int64
	var bk, bl, bm, bn, bo, al, cp, bp, K, L, N, cq, bq, cr, br, cs int64
	var bs, bt, O, bu, bv, bw, bx, ct, by, P, bz, bA, bB, bC, cu int64
	_, _, _, _, _ = bK, bZ, b0, cf, cg
	bD = m.G0
	s = bD - 16
	m.G0 = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if bE&2 != 0 {
		goto l
	}
	d = t
m:
	am = 0
	c = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bN&1 != 0 {
		goto n
	}
	C = c + 12
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 0
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(C))) = ak
	aF = 65536
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF
	aN = 20
	aO = aF
o:
	*(*int32)(unsafe.Add(a, uint32(aN+c))) = aO
	S = 0
f:
	G = S
g:
	if G != 0 {
		i = G
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+760))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+3076))
	q = 0
	T = *(*int32)(unsafe.Add(a, uint32(aP)))
	if T == q {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if aR == 0 {
		goto q
	}
	aS = T + 20
	U = aS
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	m.StepsLeft = b - 1
	b5 = Fn24546(m, b4, 8543231)
	a = m.M
	b = m.StepsLeft
	if b5 == 0 {
		goto s
	}
	aU = U + 4
	if uint32(aU) < uint32(aS+aR<<2) {
		U = aU
		goto r
	}
	r = 0
d:
	aV = 0
	if base.B2i32(r == aV)|base.B2i32(aQ == aV) != 0 {
		i = q
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aW == 0 {
		i = q
		goto a
	}
	m.StepsLeft = b - 1
	V = m.T0[aW].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	if V == 0 {
		i = q
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(b7)+760))
	h = *(*int32)(unsafe.Add(a, uint32(W)+1436))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aY = 0
	cc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	m.StepsLeft = b - 1
	m.T0[cc].(func(*base.Module, int32, int32, int32, int32, int32))(m, b9, ca, cb, aY, aY)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+2020))
	if X == 0 {
		i = q
		goto a
	}
	aZ = X << 2
	Y = W + aZ + 2020
	Z = aX + aZ
	a0 = X
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = *(*int32)(unsafe.Add(a, uint32(ce)+64))
	if e != h {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a7 = H
	a8 = ch
v:
	ah = 0
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	cj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	m.StepsLeft = b - 1
	m.T0[cj].(func(*base.Module, int32, int32, int32, int32, int32))(m, ci, a7, a8, ah, ah)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	a9 = 4
	ba = a0 - 1
	if ba != 0 {
		Y = Y - a9
		Z = Z - a9
		a0 = ba
		goto t
	}
	i = ah
a:
	m.G0 = s + 16
	m.StepsLeft = b
	return i
l:
	bF = *(*int32)(unsafe.Add(a, uint32(t)+580))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+112))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, t, l1, s+12)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if bH == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = -1
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = bM
	goto m
b:
	m.StepsLeft = b
	return 0
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	bK = Fn15247(m, l0, bJ)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	i = 0
	goto a
h:
	aJ = 23
	aK = (aH + 32) >> 6
	if 65535 < aK {
		S = aJ
		goto f
	}
	aL = (aI + 32) >> 6
	if 65535 < aL {
		S = aJ
		goto f
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aL)
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aK)
	al = int64(*(*int32)(unsafe.Add(a, uint32(c)+20)))
	cp = int64(*(*int16)(unsafe.Add(a, uint32(d)+72)))
	bp = al * cp
	K = 63
	L = 32768
	N = 16
	F = -64
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = base.I32_wrap_i64(int64(uint64(bp+bp>>(uint(K)%64)+L)>>(uint(N)%64))) & F
	cq = int64(*(*int16)(unsafe.Add(a, uint32(d)+70)))
	bq = al * cq
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = (base.I32_wrap_i64(int64(uint64(bq+bq>>(uint(K)%64)+L)>>(uint(N)%64))) + 63) & F
	cr = int64(*(*int16)(unsafe.Add(a, uint32(d)+74)))
	br = al * cr
	aM = 32
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = (base.I32_wrap_i64(int64(uint64(br+br>>(uint(K)%64)+L)>>(uint(N)%64))) + aM) & F
	cs = int64(*(*int16)(unsafe.Add(a, uint32(d)+76)))
	bs = cs * base.I64_extend_i32_s(aG)
	aN = 36
	aO = (base.I32_wrap_i64(int64(uint64(bs+bs>>(uint(K)%64)+L)>>(uint(N)%64))) + aM) & F
	goto o
c:
	bj = int64(*(*uint16)(unsafe.Add(a, uint32(d)+68)))
	bk = bj * base.I64_extend_i32_s(E)
	bl = 63
	bm = 32768
	bn = 16
	bo = base.I64_extend_i32_s(p) * bj
	aG = p
	aH = base.I32_wrap_i64(int64(uint64(bo+bo>>(uint(bl)%64)+bm) >> (uint(bn) % 64)))
	aI = base.I32_wrap_i64(int64(uint64(bk+bk>>(uint(bl)%64)+bm) >> (uint(bn) % 64)))
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	E = D
	p = D
	goto c
n:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch an {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	default:
		f = am
		l = am
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if at != 0 {
		goto C
	}
	j = y
D:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if au != 0 {
		goto E
	}
	g = z
F:
	if y != 0 {
		goto G
	}
	av = 1
H:
	if av != 0 {
		goto I
	}
J:
	if f == 0 {
		goto K
	}
	A = 0
	bd = base.I64_extend_i32_s(j)
	b0 = base.B2i32(j < A)
	if j < A {
		goto L
	}
	be = bd
M:
	bf = base.I64_extend_i32_u(f)
	cm = base.I64_div_u_s(be<<16+int64(uint64(bf)>>1), bf)
	ay = base.I32_wrap_i64(cm)
	if j < A {
		goto N
	}
	Q = ay
O:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	k = Q
	o = j
P:
	if z == 0 {
		goto Q
	}
	aD = g
R:
	switch an {
	case 0:
		aG = k
		aH = o
		aI = aD
		goto h
	default:
	case 3:
		goto S
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = b1
	p = k
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	E = B
	p = B
	goto c
e:
	aq = 31
	ar = x >> (uint(aq) % 32)
	as = w >> (uint(aq) % 32)
	f = w ^ as - as
	l = ar ^ x - ar
	goto j
y:
	bV = int32(*(*int16)(unsafe.Add(a, uint32(d)+70)))
	bW = int32(*(*int16)(unsafe.Add(a, uint32(d)+72)))
	ap = bV - bW
	w = ap
	x = ap
	goto e
B:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	if u == 0 {
		B = v
		goto k
	}
	if v != 0 {
		E = v
		p = u
		goto c
	}
	D = u
	goto i
A:
	bS = int32(*(*int16)(unsafe.Add(a, uint32(d)+76)))
	bT = int32(*(*int16)(unsafe.Add(a, uint32(d)+70)))
	bU = int32(*(*int16)(unsafe.Add(a, uint32(d)+72)))
	w = bS
	x = bT - bU
	goto e
z:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+56))
	w = bO - bP
	x = bQ - bR
	goto e
x:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+68)))
	f = ao
	l = ao
	goto j
C:
	bX = base.I32_div_s(y*at+36, int32(72))
	j = bX
	goto D
E:
	bY = base.I32_div_s(au*z+36, int32(72))
	g = bY
	goto F
T:
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az
	cn = base.I64_div_u_s(aj*base.I64_extend_i32_u(f)+bb, ai)
	aA = base.I32_wrap_i64(cn)
	if g < n {
		goto U
	}
	aB = aA
V:
	k = az
	o = aB
	goto P
G:
	av = z
	goto H
I:
	if l == 0 {
		goto W
	}
	n = 0
	ai = base.I64_extend_i32_u(l)
	bb = int64(uint64(ai) >> 1)
	bc = base.I64_extend_i32_s(g)
	bZ = base.B2i32(g < n)
	if g < n {
		goto X
	}
	aj = bc
Y:
	cl = base.I64_div_u_s(bb+aj<<16, ai)
	aw = base.I32_wrap_i64(cl)
	if g < n {
		goto Z
	}
	ax = aw
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax
	if y == 0 {
		goto T
	}
	goto J
W:
	G = 133
	goto g
X:
	aj = 0 - bc
	goto Y
Z:
	ax = n - aw
	goto aa
K:
	G = 133
	goto g
L:
	be = 0 - bd
	goto M
N:
	Q = A - ay
	goto O
U:
	aB = 0 - aA
	goto V
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	if f != 0 {
		goto ab
	}
	R = 2147483647
ac:
	if o < 0 {
		goto ad
	}
	aC = R
ae:
	aD = aC
	goto R
ab:
	bg = base.I64_extend_i32_s(o)
	if o < 0 {
		goto af
	}
	bh = bg
ag:
	bi = base.I64_extend_i32_u(f)
	co = base.I64_div_u_s(base.I64_extend_i32_u(l)*bh+int64(uint64(bi)>>1), bi)
	R = base.I32_wrap_i64(co)
	goto ac
af:
	bh = 0 - bg
	goto ag
ad:
	aC = 0 - R
	goto ae
S:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if k < aE {
		D = k
		goto i
	}
	B = aE
	goto k
p:
	r = 0
	goto d
q:
	r = 0
	goto d
s:
	r = aT
	goto d
u:
	I = 0
	bt = base.I64_extend_i32_s(e)
	cf = base.B2i32(e < I)
	if e < I {
		goto ah
	}
	O = bt
ai:
	if O == 0 {
		goto aj
	}
	bu = base.I64_extend_i32_s(h)
	if h < 0 {
		goto ak
	}
	bv = bu
al:
	bw = base.I64_extend_i32_s(H)
	if H < 0 {
		goto am
	}
	bx = bw
an:
	ct = base.I64_div_u_s(bv*bx+int64(uint64(O)>>1), O)
	aa = base.I32_wrap_i64(ct)
ao:
	ab = 0
	a1 = H>>31 | 1
	if h < ab {
		goto ap
	}
	ac = a1
aq:
	if e < I {
		goto ar
	}
	a2 = ac
as:
	if a2 < 0 {
		goto at
	}
	a3 = aa
au:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = 0
	by = base.I64_extend_i32_s(e)
	cg = base.B2i32(e < J)
	if e < J {
		goto av
	}
	P = by
aw:
	if P == 0 {
		goto ax
	}
	bz = base.I64_extend_i32_s(h)
	if h < 0 {
		goto ay
	}
	bA = bz
az:
	bB = base.I64_extend_i32_s(ad)
	if ad < 0 {
		goto aA
	}
	bC = bB
aB:
	cu = base.I64_div_u_s(bA*bC+int64(uint64(P)>>1), P)
	ae = base.I32_wrap_i64(cu)
aC:
	af = 0
	a4 = ad>>31 | 1
	if h < af {
		goto aD
	}
	ag = a4
aE:
	if e < J {
		goto aF
	}
	a5 = ag
aG:
	if a5 < 0 {
		goto aH
	}
	a6 = ae
aI:
	a7 = a3
	a8 = a6
	goto v
ah:
	O = 0 - bt
	goto ai
aj:
	aa = 2147483647
	goto ao
ak:
	bv = 0 - bu
	goto al
am:
	bx = 0 - bw
	goto an
ap:
	ac = ab - a1
	goto aq
ar:
	a2 = ab - ac
	goto as
at:
	a3 = I - aa
	goto au
av:
	P = 0 - by
	goto aw
ax:
	ae = 2147483647
	goto aC
ay:
	bA = 0 - bz
	goto az
aA:
	bC = 0 - bB
	goto aB
aD:
	ag = af - a4
	goto aE
aF:
	a5 = af - ag
	goto aG
aH:
	a6 = J - ae
	goto aI
}
func Fn15273(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, z, e, c, n, A, d, B, o, C, g, p, D, E, F, q int32
	var G, H, I, i, r, j, k, h, s, t, u, J, K, v, w, L int32
	var N, x, y, O, l int32
	f = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if c == f {
		l = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+3128))
	if n == 0 {
		goto e
	}
	x = f
	y = n
f:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(O)
	l = x
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	d = Fn14955(m, A, 2, e+12)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != 0 {
		l = o
		goto b
	}
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(C)
	g = *(*int32)(unsafe.Add(a, uint32(c)+1496))
	if g == 65535 {
		goto a
	}
	if 391 <= uint32(g) {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+3080))
	if q == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	i = H
h:
	if i == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn24561(m, i, 8695065)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto a
	}
	j = r + 7
	m.StepsLeft = b - 1
	k = Fn24561(m, j, 8661337)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(k == 0)|base.B2i32(k == j) != 0 {
		goto a
	}
	h = j
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((s-48)&255) <= 9 {
		goto j
	}
	v = s - 10
	if base.B2i32(22 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&4194313 == 0) != 0 {
		goto d
	}
k:
	w = h + 1
	if w != k {
		h = w
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+3128)) = d
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = N
	y = d
	goto f
c:
	m.StepsLeft = b
	return 0
g:
	p = g - 391
	D = *(*int32)(unsafe.Add(a, uint32(c)+1356))
	if uint32(D) <= uint32(p) {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+1360))
	F = *(*int32)(unsafe.Add(a, uint32(E+p<<2)))
	i = F
	goto h
l:
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
	goto a
d:
	goto l
j:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if 6551 < uint32(t) {
		goto d
	}
	u = t * 10
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(u)
	J = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	K = u + J - 48
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(K)
	goto k
}
func Fn15304(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, d, i, j, p, e, k, q, r, l, s, t, f, n int32
	var u, o, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if g != 0 {
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	m.StepsLeft = b - 1
	Fn14910(m, c, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	m.StepsLeft = b - 1
	Fn14910(m, c, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	m.StepsLeft = b - 1
	Fn14910(m, c, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	m.StepsLeft = b - 1
	Fn14910(m, c, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	Fn14910(m, c, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	m.StepsLeft = b - 1
	Fn14910(m, c, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+300)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	m.StepsLeft = b - 1
	Fn14910(m, c, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	m.StepsLeft = b - 1
	Fn14910(m, c, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	Fn14910(m, c, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	m.StepsLeft = b - 1
	Fn14910(m, c, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	m.StepsLeft = b - 1
	Fn14910(m, c, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = 0
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if h != 0 {
		goto f
	}
	o = g
g:
	m.StepsLeft = b - 1
	Fn14910(m, c, o)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = 0
	goto e
f:
	d = 4
	i = h
	j = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	e = p + d
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto i
	}
	f = i
j:
	n = j + 1
	if uint32(n) < uint32(f) {
		d = d + 8
		i = f
		j = n
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	o = u
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn14910(m, c, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	m.StepsLeft = b - 1
	Fn14910(m, c, l)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(l0)+300))
		f = t
		goto j
	}
a:
	m.StepsLeft = b
	return
}
func Fn15341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, N, d, O, r, i, s, k, t, e, P, u, j, Q, v, w int32
	var l, n, o, x, y, z, A, B, C, D, E, F, G, f, g, H int32
	var c, p, I, J, K, L, R, h int32
	q = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	O = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if O != 0 {
		h = q
		goto a
	}
	r = 8
	i = l0 + 1
	if uint32(l1) < uint32(i) {
		h = r
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = s & 15
	t = int32(uint32(s) >> 4)
	e = k + t
	if uint32(l1) < uint32(i+e<<1) {
		h = r
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = 0
	m.StepsLeft = b - 1
	j = Fn14966(m, P, 4, u, e, u, d+12)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != 0 {
		h = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = j + k<<2
	w = 0
	if e == w {
		h = w
		goto a
	}
	l = e & 3
	if l != 0 {
		goto d
	}
	D = e
	E = j
	F = i
e:
	if 3 <= uint32(e-1) {
		goto f
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = R
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
c:
	m.StepsLeft = b
	return 0
d:
	n = j
	o = i
	x = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	z = 8
	*(*int32)(unsafe.Add(a, uint32(n))) = base.I32_extend16_s(y<<(uint(z)%32) | int32(uint32(y)>>(uint(z)%32)))
	A = o + 2
	B = n + 4
	C = x - 1
	if C != 0 {
		n = B
		o = A
		x = C
		goto g
	}
	D = k + t - l
	E = B
	F = A
	goto e
f:
	G = D
	f = E
	g = F
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	c = 8
	*(*int32)(unsafe.Add(a, uint32(f))) = base.I32_extend16_s(H<<(uint(c)%32) | int32(uint32(H)>>(uint(c)%32)))
	p = 4
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	*(*int32)(unsafe.Add(a, uint32(f+p))) = base.I32_extend16_s(I<<(uint(c)%32) | int32(uint32(I)>>(uint(c)%32)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(g+p))))
	*(*int32)(unsafe.Add(a, uint32(f+c))) = base.I32_extend16_s(J<<(uint(c)%32) | int32(uint32(J)>>(uint(c)%32)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = base.I32_extend16_s(K<<(uint(c)%32) | int32(uint32(K)>>(uint(c)%32)))
	L = G - p
	if L != 0 {
		G = L
		f = f + 16
		g = g + c
		goto h
	}
	goto b
	goto b
}
func Fn15584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var C, D, E, F, n, as, g, o, p, h, q, G, k, H, I, J int32
	var K, L, r, s, N, O, P, Q, R, f, at, S, T, au, av, U int32
	var V, aw, ax, ay, i, l, c, W, t, X, u, Y, v, j, Z, d int32
	var az, aA, aB, aa, ab, ac, w, ad, ae, af, ag, ah, ai, aj, e, x int32
	var ak, y, al, aC, am, an, ao, ap, z, A, aq, aD, aE, aF, B, aG int32
	var ar int32
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = 16711935
	n = base.I32_rotr(E&F, int32(8)) | base.I32_rotr(E, int32(24))&F
	if n == C {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = as + l2
	o = n
	p = C
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(uint32(o+p) >> 1)
	q = D + h*12
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	k = 16711935
	H = 8
	I = 24
	J = base.I32_rotr(G&k, H) | base.I32_rotr(G, I)&k
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	L = base.I32_rotr(K&k, H) | base.I32_rotr(K, I)&k
	if uint32(L) <= uint32(g) {
		goto h
	}
	r = p
	s = h
i:
	if uint32(r) < uint32(s) {
		o = s
		p = r
		goto g
	}
	f = 0
j:
	if l2 != 0 {
		goto k
	}
	ar = f
l:
	m.StepsLeft = b
	return ar
f:
	m.StepsLeft = b
	return 0
m:
	N = *(*int32)(unsafe.Add(a, uint32(q)+24))
	O = 16711935
	P = base.I32_rotr(N&O, int32(8)) | base.I32_rotr(N, int32(24))&O
	Q = g - L
	if uint32(P) <= uint32(Q^-1) {
		goto n
	}
	R = 0
o:
	f = R
	goto j
h:
	if uint32(g) <= uint32(J) {
		goto m
	}
	r = h + 1
	s = o
	goto i
n:
	R = P + Q
	goto o
k:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(g) <= uint32(J) {
		T = h
		goto a
	}
	S = h + 1
	if S != n {
		T = S
		goto a
	}
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(au)
	if f != 0 {
		goto p
	}
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(V) <= uint32(U) {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = aw + 1
	l = U
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = ax + l*12
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	t = W << 16
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	u = X << 24
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	v = Y << 8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	Z = t | u | v | j
	if uint32(Z) < uint32(i) {
		goto s
	}
	d = Z
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	aa = az<<16 | aA<<24 | aB<<8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	ac = aa | ab
	if uint32(ac) < uint32(d) {
		goto u
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	ae = ad << 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	ag = af << 16
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	ai = ah << 24
	aj = d ^ -1
	e = 0
	x = aj + (t + u + v + j)
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) < uint32(w|(ae|(ag|ai))) {
		goto c
	}
	ak = e + (ai + d + ag + ae + w - j - v - t - u)
	if ak != 0 {
		goto w
	}
	if e == aj {
		goto b
	}
	y = 1
	al = e + y
	if uint32(d+al-y) < uint32(ac) {
		e = al
		x = x - y
		goto v
	}
	A = aa + ab + 1
d:
	aq = l + 1
	if aq != V {
		i = A
		l = aq
		goto r
	}
b:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(aD)
x:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aE == 0 {
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = aF
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG
	ar = B
	goto l
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	B = f
	goto e
p:
	av = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if uint32(f) < uint32(av) {
		goto z
	}
	goto q
s:
	d = i
	goto t
u:
	A = d
	goto d
c:
	A = e + d
	goto d
w:
	aC = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if uint32(aC) <= uint32(ak) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l
	am = Y << 8
	an = X << 24
	ao = W << 16
	ap = am | (an | ao) | j
	if uint32(ap) < uint32(i) {
		goto A
	}
	z = ap
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z + e
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z + ah<<24 + af<<16 + ad<<8 + w - j - am - ao - an + e
	goto x
A:
	z = i
	goto B
y:
	B = 0
	goto e
}
func Fn15761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, p, q, r, s, t, u, c, v, l, w, h, n, g, e, x int32
	var y, z, A, B, i, j, C, D, E, F, G, k, f, H int32
	var o int64
	d = 0
	m.StepsLeft = a - 1
	p = Fn15752(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn15752(m, 4, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn15752(m, 4, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn5044(m, 7300)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		f = d
		goto b
	}
	base.MemoryFill(m, c, int32(0), int32(7300))
	m.StepsLeft = a - 1
	l = Fn5044(m, l1<<2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[77]))) = l
	if l == 0 {
		goto c
	}
	o = 0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[78]))) = o
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[79]))) = h
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[80]))) = o
	if h < l1 {
		goto d
	}
	n = h
e:
	g = d
	e = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != n {
		goto g
	}
	k = 1
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[81]))) = k
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[82]))) = -1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[83]))) = 1
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[84]))) = 412316860512
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[85]))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[86]))) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[87]))) = 4294967296
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[88]))) = 3
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[89]))) = l1 - k
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[90]))) = l0 - k
	f = c
b:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	n = l1
	goto e
g:
	m.StepsLeft = a - 1
	x = Fn5045(m, l0, 4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(b, uint32(z+e))) = x
	A = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[77])))
	B = *(*int32)(unsafe.Add(b, uint32(A+e)))
	if B != 0 {
		goto h
	}
	i = e - 4
	j = g
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < j {
		goto j
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[77])))
	m.StepsLeft = a - 1
	Fn4984(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
h:
	g = g + 1
	e = e + 4
	goto f
j:
	C = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[77])))
	D = *(*int32)(unsafe.Add(b, uint32(C+i)))
	m.StepsLeft = a - 1
	Fn4984(m, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = i - 4
	j = j - 1
	goto i
}
func Fn15987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, b, g, e, h, i, r, c, j, k, l, n, o, p, f, q int32
	var s int32
	if uint32(l3) < 2 {
		goto c
	}
	if uint32(l2) <= 255 {
		goto d
	}
	if uint32(l2-768) < 352 {
		goto e
	}
	if uint32(l2+-8192) < 800 {
		goto f
	}
	if uint32(l2-9472) < 368 {
		goto g
	}
	if l2&-256 == 12288 {
		goto h
	}
	if uint32(l2-19968) < 20912 {
		goto i
	}
	if 239 < uint32(l2-65280) {
		goto j
	}
	a = -16320
	b = 22315328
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
		goto k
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
	q = int32(*(*uint16)(unsafe.Add(d, uint32(r<<(uint(c)%32)+(p&15+int32(uint32(p)>>(uint(f)%32)))<<(uint(c)%32))+uint32(_consts[91]))))
	s = q<<(uint(f)%32) | int32(uint32(q)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(d, uint32(l1))) = uint16(s)
	return l
d:
	e = int32(uint32(l2)>>2)&1073741820 + 22309568
	goto b
e:
	a = -192
	b = 22309632
	goto a
f:
	a = -2048
	b = 22309728
	goto a
g:
	a = -2368
	b = 22309936
	goto a
h:
	a = -3072
	b = 22310032
	goto a
i:
	a = -4992
	b = 22310096
	goto a
j:
	return -1
k:
	return -1
}
func Fn15998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, b, g, e, h, i, r, c, j, k, l, n, o, p, f, q int32
	var s int32
	if uint32(l3) < 2 {
		goto c
	}
	if uint32(l2) <= 1119 {
		goto d
	}
	if uint32(l2+-8192) < 1648 {
		goto e
	}
	if uint32(l2-12288) < 992 {
		goto f
	}
	if uint32(l2-19968) < 20896 {
		goto g
	}
	if uint32(l2-44032) < 11168 {
		goto h
	}
	if uint32(l2-63744) < 272 {
		goto i
	}
	if 239 < uint32(l2-65280) {
		goto j
	}
	a = -16320
	b = 22430720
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
		goto k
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
	q = int32(*(*uint16)(unsafe.Add(d, uint32(r<<(uint(c)%32)+(p&15+int32(uint32(p)>>(uint(f)%32)))<<(uint(c)%32))+uint32(_consts[92]))))
	s = q<<(uint(f)%32) | int32(uint32(q)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(d, uint32(l1))) = uint16(s)
	return l
d:
	e = int32(uint32(l2)>>2)&1073741820 + 22421648
	goto b
e:
	a = -2048
	b = 22421936
	goto a
f:
	a = -3072
	b = 22422352
	goto a
g:
	a = -4992
	b = 22422608
	goto a
h:
	a = -11008
	b = 22427840
	goto a
i:
	a = -15936
	b = 22430640
	goto a
j:
	return -1
k:
	return -1
}
func Fn16006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, K, e, c, k, L, N, u, v, i, O, l, P, Q, w, R int32
	var f, g, x, n, y, z, S, j, A, B, C, D, E, F, o, G int32
	var T, h, H, I, J, p, U, q, V, W, r, s, t, d int32
	_ = O
	b = l2
	K = m.G0
	e = K - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(b) <= 127 {
		goto f
	}
	if b == 165 {
		goto g
	}
	if b != 8254 {
		goto h
	}
	v = 126
i:
	i = 1
	O = base.B2i32(c == i)
	if c == i {
		goto j
	}
	l = 4
k:
	if uint32(l3) < uint32(l) {
		goto l
	}
	if c == i {
		goto m
	}
	P = 74
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(P)
	Q = 10267
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(Q)
	w = l1 + 3
n:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(v)
	s = l
	t = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = t
	d = s
a:
	m.G0 = e + 16
	return d
f:
	if c != 0 {
		goto o
	}
	k = 1
p:
	if uint32(l3) < uint32(k) {
		goto q
	}
	if c != 0 {
		goto r
	}
	u = l1
s:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(b)
	s = k
	t = 0
	goto d
o:
	k = 4
	goto p
q:
	d = -2
	goto a
r:
	L = 66
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(L)
	N = 10267
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(N)
	u = l1 + 3
	goto s
h:
	if uint32(b-65377) < 63 {
		goto t
	}
u:
	if uint32(b) <= 255 {
		goto v
	}
	if uint32(b-768) < 352 {
		goto w
	}
	if uint32(b+-8192) < 800 {
		goto x
	}
	if uint32(b-9472) < 368 {
		goto y
	}
	if b&-256 == 12288 {
		goto z
	}
	if uint32(b-19968) < 20912 {
		goto A
	}
	if 239 < uint32(b-65280) {
		goto B
	}
	f = -16320
	g = 22315328
b:
	x = g + int32(uint32(b)>>2)&1073741820 + f
	if x != 0 {
		n = x
		goto e
	}
	h = -1
c:
	switch h + 1 {
	case 0:
		d = h
		goto a
	default:
	case 3:
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	v = 92
	goto i
j:
	l = i
	goto k
l:
	d = -2
	goto a
m:
	w = l1
	goto n
t:
	R = b - -64
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(R)
	goto u
C:
	H = -1
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+14)))
	if I < 0 {
		d = H
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+15)))
	if J < 0 {
		d = H
		goto a
	}
	p = 2
	U = base.B2i32(c == p)
	if c == p {
		goto D
	}
	q = 5
E:
	if uint32(l3) < uint32(q) {
		goto F
	}
	if U == 0 {
		goto G
	}
	r = l1
H:
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(I)
	s = q
	t = 2
	goto d
e:
	y = int32(1) << (uint(b&15) % 32)
	z = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if y&z == 0 {
		goto I
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	j = 1
	A = z & (y - j)
	B = int32(uint32(A)>>(uint(j)%32))&5461 + A&21845
	C = 2
	D = int32(uint32(B)>>(uint(C)%32))&4915 + B&13107
	E = 1799
	F = int32(uint32(D)>>4)&E + D&E
	o = 8
	G = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(j)%32)+(F&15+int32(uint32(F)>>(uint(o)%32)))<<(uint(j)%32))+uint32(_consts[91]))))
	T = G<<(uint(o)%32) | int32(uint32(G)>>(uint(o)%32))
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(T)
	h = C
	goto c
v:
	n = int32(uint32(b)>>2)&1073741820 + 22309568
	goto e
w:
	f = -192
	g = 22309632
	goto b
x:
	f = -2048
	g = 22309728
	goto b
y:
	f = -2368
	g = 22309936
	goto b
z:
	f = -3072
	g = 22310032
	goto b
A:
	f = -4992
	g = 22310096
	goto b
B:
	h = -1
	goto c
I:
	h = -1
	goto c
D:
	q = p
	goto E
F:
	d = -2
	goto a
G:
	V = 66
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(V)
	W = 9243
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(W)
	r = l1 + 3
	goto H
}
func Fn16016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, c, d, g, f, h, i, t, e, j, k, l, n, o, p, q int32
	var r, s, u, v int32
	a = l2
	if uint32(a) <= 127 {
		goto c
	}
	if uint32(a) <= 1119 {
		goto d
	}
	if uint32(a+-8192) < 1616 {
		goto e
	}
	if uint32(a-12288) < 560 {
		goto f
	}
	if uint32(a-19968) < 20208 {
		goto g
	}
	if uint32(a-40448) < 432 {
		goto h
	}
	if 239 < uint32(a-65280) {
		goto i
	}
	c = 22380816
	d = -16320
a:
	g = d + (c + int32(uint32(a)>>2)&1073741820)
	if g != 0 {
		f = g
		goto b
	}
	return -1
c:
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(a)
	return 1
b:
	h = int32(1) << (uint(a&15) % 32)
	i = int32(*(*uint16)(unsafe.Add(b, uint32(f)+2)))
	if h&i == 0 {
		goto j
	}
	if uint32(l3) < 2 {
		goto k
	}
	t = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	e = 1
	j = i & (h - e)
	k = int32(uint32(j)>>(uint(e)%32))&5461 + j&21845
	l = 2
	n = int32(uint32(k)>>(uint(l)%32))&4915 + k&13107
	o = 1799
	p = int32(uint32(n)>>4)&o + n&o
	q = 8
	r = int32(*(*uint16)(unsafe.Add(b, uint32(t<<(uint(e)%32)+(p&15+int32(uint32(p)>>(uint(q)%32)))<<(uint(e)%32))+uint32(_consts[93]))))
	s = 128
	u = r ^ s
	*(*uint8)(unsafe.Add(b, uint32(l1)+1)) = uint8(u)
	v = int32(uint32(r)>>(uint(q)%32)) ^ s
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(v)
	return l
d:
	f = int32(uint32(a)>>2)&1073741820 + 22374800
	goto b
e:
	c = 22375088
	d = -2048
	goto a
f:
	c = 22375504
	d = -3072
	goto a
g:
	c = 22375648
	d = -4992
	goto a
h:
	c = 22380704
	d = -10112
	goto a
i:
	return -1
j:
	return -1
k:
	return -2
}
func Fn16047(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, g, c, h, i, r, d, j, k, l, n, o, p, f, q int32
	var s int32
	if uint32(l1) <= 255 {
		goto c
	}
	if uint32(l1-512) < 608 {
		goto d
	}
	if uint32(l1+-8192) < 704 {
		goto e
	}
	if uint32(l1-9216) < 592 {
		goto f
	}
	if uint32(l1-12288) < 992 {
		goto g
	}
	if uint32(l1-19968) < 20912 {
		goto h
	}
	if l1&-16 == 64000 {
		c = 22860460
		goto b
	}
	if 367 < uint32(l1-65024) {
		goto i
	}
	a = 22860464
	b = -16256
a:
	g = b + (a + int32(uint32(l1)>>2)&1073741820)
	if g != 0 {
		c = g
		goto b
	}
	return -1
b:
	h = int32(1) << (uint(l1&15) % 32)
	i = int32(*(*uint16)(unsafe.Add(e, uint32(c)+2)))
	if h&i == 0 {
		goto j
	}
	r = int32(*(*uint16)(unsafe.Add(e, uint32(c))))
	d = 1
	j = i & (h - d)
	k = int32(uint32(j)>>(uint(d)%32))&5461 + j&21845
	l = 2
	n = int32(uint32(k)>>(uint(l)%32))&4915 + k&13107
	o = 1799
	p = int32(uint32(n)>>4)&o + n&o
	f = 8
	q = int32(*(*uint16)(unsafe.Add(e, uint32(r<<(uint(d)%32)+(p&15+int32(uint32(p)>>(uint(f)%32)))<<(uint(d)%32))+uint32(_consts[94]))))
	s = q<<(uint(f)%32) | int32(uint32(q)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(e, uint32(l0))) = uint16(s)
	return l
c:
	c = int32(uint32(l1)>>2)&1073741820 + 22854416
	goto b
d:
	a = 22854480
	b = -128
	goto a
e:
	a = 22854640
	b = -2048
	goto a
f:
	a = 22854816
	b = -2304
	goto a
g:
	a = 22854976
	b = -3072
	goto a
h:
	a = 22855232
	b = -4992
	goto a
i:
	return -1
j:
	return -1
}
func Fn16212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, v, c, k, w, x, l, n, y, z, A, e, B, i, C, D int32
	var g, E, d, F, o, p, G, q, H, I, h, J, K, r, s, t int32
	var L, N, O, P, u, Q, R, S, f int32
	_, _, _ = w, y, Q
	j = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+788))
	switch k {
	case 0:
		goto c
	case 1:
		goto f
	default:
	}
	l = 1
	n = k - l
	*(*int32)(unsafe.Add(b, uint32(l0)+788)) = n
	if n != l {
		goto c
	}
	m.StepsLeft = a - 1
	y = Fn16176(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16131(m, l0, 8714646)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = j
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return f
c:
	e = l2 + 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+792))
	if uint32(B) < uint32(e) {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+820))
	if i != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	g = Fn16118(m, l0, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+824)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+820)) = g
	d = g
k:
	m.StepsLeft = a - 1
	Fn16169(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	p = 768
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if G&32 != 0 {
		goto l
	}
	q = base.B2i32(o&2048 == 0)
m:
	if q == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	m.StepsLeft = a - 1
	I = Fn2140(m, H, d, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+416)) = I
e:
	h = 0
	m.StepsLeft = a - 1
	J = Fn16176(m, l0, h, h)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		f = h
		goto b
	}
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(l2+d))) = uint8(r)
	m.StepsLeft = a - 1
	s = Fn24553(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = r
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = -1
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 0
	t = d + s + base.B2i32(l2 != s)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = t
	m.StepsLeft = a - 1
	L = Fn24553(m, t)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = L
	m.StepsLeft = a - 1
	N = Fn16140(m, l0, l1, c+4)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn16131(m, l0, 8395762)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = h
	goto b
f:
	m.StepsLeft = a - 1
	w = Fn16176(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		f = j
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	u = 0
	m.StepsLeft = a - 1
	Q = Fn16176(m, l0, l2, u)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16131(m, l0, 8395762)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = u
	goto b
g:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+824))
	if uint32(e) <= uint32(C) {
		d = i
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+820)) = 0
	m.StepsLeft = a - 1
	Fn16115(m, l0, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	base.MemoryFill(m, g, int32(0), e)
	goto j
l:
	q = base.B2i32(o&p != p)
	goto m
n:
	f = 3
	goto b
}
func Fn16365(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, u, e, v, d, f, w, x, h, i, y, j, z, A, k int32
	var l, B, g, n, C, o, p, D, E, q, r, F, s, G int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[95])))
	if c == -1000 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96])))
	u = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[97])))
	if 0 < c {
		goto d
	}
	e = l0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96]))) = e
	v = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = v + c
	f = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[95]))) = d
	if d < 8 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn16366(m, f&255, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96])))
	h = 8
	i = int32(uint32(x) >> (uint(h) % 32))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96]))) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[95])))
	d = y - h
	f = i
	goto f
a:
	m.StepsLeft = b
	return
d:
	e = int32(int64(t&u) | int64(l0<<(uint(c)%32)))
	goto e
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[98])))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[99])))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if z <= A {
		goto h
	}
	if j == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[98]))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = k
	l = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = int32(int64(l<<(uint(k)%32)) ^ int64(l))
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[101])))
	if l0 != C {
		goto a
	}
	o = d
	p = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[95]))) = -1000
	m.StepsLeft = b - 1
	Fn16367(m, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	g = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = g
	if g == 12 {
		goto m
	}
	n = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = int32(int64(n<<(uint(g)%32)) ^ int64(n))
	goto b
h:
	if j != 0 {
		goto j
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 4096
	goto b
l:
	m.StepsLeft = b - 1
	Fn16366(m, p&255, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96])))
	q = 8
	r = int32(uint32(E) >> (uint(q) % 32))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[96]))) = r
	F = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[95])))
	s = F - q
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[95]))) = s
	o = s
	p = r
	goto k
}
func Fn16486(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, af, d, ag, ah, ai, aj, ak, c, al, B, f, am, g, an, h int32
	var ao, ap, u, k, aq, ar, as, at, C, D, i, E, l, F, n, o int32
	var G, au, j, H, I, J, p, v, av, w, K, q, L, x, y, aw int32
	var N, O, P, e, r, z, s, t, ax, ay, Q, az, R, aA, S, aB int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	A = 0
	af = m.G0
	d = af - 16
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	ah = Fn728(m, 1, 8862314, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != -1 {
		goto c
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	c = *(*int32)(unsafe.Add(a, uint32(ak-40)))
	if c == 0 {
		ad = A
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	if al != 0 {
		goto e
	}
	B = 10174
f:
	f = A
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am <= f {
		ad = 1
		goto b
	}
	g = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g < an {
		goto i
	}
	f = f + 1
	goto g
b:
	if ad != 0 {
		goto j
	}
	ae = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto d
e:
	B = 10173
	goto f
i:
	m.StepsLeft = b - 1
	h = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, c, g, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	if ap != 0 {
		goto l
	}
	k = h << 2
	aq = *(*int32)(unsafe.Add(a, uint32(c+6200+k)))
	ar = *(*int32)(unsafe.Add(a, uint32(k+(c+2064))))
	as = *(*int32)(unsafe.Add(a, uint32(k+(c+1040))))
	at = *(*int32)(unsafe.Add(a, uint32(k+(c+16))))
	C = ar
	D = as
	i = aq
	E = at
m:
	l = 255 - E
	F = 255
	n = F - D
	o = F - C
	G = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	if au == G {
		goto n
	}
	x = n<<8 + l<<16 + o + i<<24
o:
	if x == -1 {
		goto p
	}
	ac = x
q:
	m.StepsLeft = b - 1
	Fn15774(m, c, g, f, ac)
	a = m.M
	b = m.StepsLeft
	g = g + 1
	goto h
l:
	u = 255
	C = h & u
	D = int32(uint32(h)>>8) & u
	i = int32(uint32(h)>>24) & 127
	E = int32(uint32(h)>>16) & u
	goto m
n:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = 0
	if H < j {
		goto r
	}
	I = H
s:
	J = c + 3088
	p = G
	v = J
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != I {
		goto u
	}
	if j == 256 {
		L = -1
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 1
	w = j
w:
	K = w << 2
	*(*int32)(unsafe.Add(a, uint32(J+K))) = 0
	q = c + K
	*(*int32)(unsafe.Add(a, uint32(q+1040))) = n
	*(*int32)(unsafe.Add(a, uint32(q+16))) = l
	*(*int32)(unsafe.Add(a, uint32(q+2064))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[103]))) = i
	L = w
v:
	x = L
	goto o
r:
	I = j
	goto s
u:
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if av != 0 {
		w = p
		goto w
	}
	p = p + 1
	v = v + 4
	goto t
p:
	y = 0
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	if aw == y {
		goto x
	}
	ab = n<<8 + l<<16 + o + i<<24
y:
	ac = ab
	goto q
x:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = 0
	if O < N {
		goto z
	}
	P = O
A:
	e = c + 6200
	r = -1
	z = 1
	s = y
	t = y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == P {
		ab = r
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if ax == 0 {
		goto C
	}
	Y = r
	Z = z
	aa = t
D:
	e = e + 4
	r = Y
	z = Z
	s = s + 1
	t = aa
	goto B
z:
	P = N
	goto A
C:
	ay = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	Q = ay - n
	az = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	R = az - l
	aA = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	S = aA - o
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	T = aB - i
	U = Q*Q + R*R + S*S + T*T
	V = z | base.B2i32(U < t)
	if V != 0 {
		goto E
	}
	W = t
F:
	if V != 0 {
		goto G
	}
	X = r
H:
	Y = X
	Z = 0
	aa = W
	goto D
E:
	W = U
	goto F
G:
	X = s
	goto H
j:
	ae = 3
	goto k
}
func Fn16635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, j, c, s, t, d, e, k, l, u, v, w, n, o, x, y int32
	var z, A, g, i, B, J, C, K, D, L, E, p, F, N, G, h int32
	var f, q, H, O, P, I int32
	if 18 <= l3 {
		goto c
	}
	h = l0
	f = l1
	q = l3
	H = l4
d:
	if q == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(b, uint32(H)+16))
	m.StepsLeft = a - 1
	P = Fn16634(m, h, f, l2, q, O)
	b = m.M
	a = m.StepsLeft
	I = P
f:
	m.StepsLeft = a
	return I
c:
	r = l0
	j = l1
	c = l3
	s = l4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = c << 2
	d = s
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	k = *(*int32)(unsafe.Add(b, uint32(d)+4))
	l = e + k
	if l <= c {
		goto i
	}
j:
	d = d - 20
	goto h
k:
	h = F
	f = G
	q = g
	H = p
	goto d
l:
	B = l2 + e<<2
	m.StepsLeft = a - 1
	Fn16618(m, l5, B, B, i, u, k)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	C = i - k
	K = *(*int32)(unsafe.Add(b, uint32(l5+C<<2)))
	D = C + base.B2i32(K != 0)
	if j != 0 {
		goto m
	}
	E = 0
n:
	p = d - 20
	m.StepsLeft = a - 1
	F = Fn16635(m, r, E, l5, D, p, l5+D<<2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if 17 < g {
		r = F
		j = G
		c = g
		s = p
		goto g
	}
	goto k
a:
	goto l
i:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	if c != l {
		goto o
	}
	v = c - e
	w = c + 1 - e
	n = l2 - 4 + t
	o = u + t - e<<2 - 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = w - 1
	if x <= 0 {
		g = c
		i = v
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(o)))
	z = *(*int32)(unsafe.Add(b, uint32(n)))
	A = 4
	if y == z {
		w = x
		n = n - A
		o = o - A
		goto p
	}
	if uint32(y) < uint32(z) {
		g = c
		i = v
		goto a
	}
	goto j
o:
	g = l
	i = c - e
	goto a
b:
	m.StepsLeft = a
	return 0
m:
	L = *(*int32)(unsafe.Add(b, uint32(d)+12))
	E = j - L
	goto n
e:
	if f == 0 {
		I = h
		goto f
	}
	if f != 0 {
		goto q
	}
r:
	m.StepsLeft = a
	return h + f
q:
	base.MemoryFill(m, h, int32(0), f)
	goto r
}
func Fn16643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var al, c, x, i, y, am, an, z, ao, A, ap, B, C, j, k, l int32
	var D, E, aq, F, n, G, ar, H, o, I, p, q, r, J, as, at int32
	var d, au, av, K, s, L, t, N, O, P, Q, R, S, T, U, u int32
	var V, W, g, X, v, Y, h, Z, aa, e, ab, f, aw, w, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, ax int32
	var ay, az, aA int64
	al = m.G0
	c = al - 16
	m.G0 = c
	if l3 <= 59 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	r = l3 << 3
	if uint32(r) <= 32512 {
		goto e
	}
	m.StepsLeft = a - 1
	as = Fn16530(m, c+12, r)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = as
f:
	if uint32(l3) <= 5999 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn16590(m, d, l1, l3, l2, l3)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)))
	s = l3 - 1
	L = s & 7
	if L != 0 {
		goto h
	}
	g = l0
	X = s
	v = K
	Y = d
i:
	if 7 <= uint32(l3-2) {
		goto j
	}
	ai = v
	aj = g
k:
	*(*int32)(unsafe.Add(b, uint32(aj))) = ai
l:
	ak = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if ak == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16531(m, ak)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	x = 1
	i = l3 - x
	y = i << 2
	am = *(*int32)(unsafe.Add(b, uint32(l2+y)))
	an = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = am * an
	if l3 == x {
		p = l0
		q = z
		goto c
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l1+y)))
	A = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	ap = Fn16529(m, l0, l1, i, A)
	b = m.M
	a = m.StepsLeft
	B = ap + z + ao*A
	C = l0 + 4
	if l3 < 3 {
		p = C
		q = B
		goto c
	}
	j = C
	k = l2 + 4
	l = l3<<2 + l1 - 8
	D = B
	E = i
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = *(*int32)(unsafe.Add(b, uint32(l)))
	F = 1
	n = E - F
	G = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	ar = Fn16532(m, j, l1, n, G)
	b = m.M
	a = m.StepsLeft
	H = ar + D + aq*G
	o = 4
	I = j + o
	if uint32(F) < uint32(n) {
		j = I
		k = k + o
		l = l - o
		D = H
		E = n
		goto m
	}
	p = I
	q = H
c:
	*(*int32)(unsafe.Add(b, uint32(p))) = q
	goto b
e:
	J = c - (r+15)&-16
	m.G0 = J
	d = J
	goto f
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn16644(m, l0, l1, l2, l3, d)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto l
h:
	t = l0
	N = s
	O = L
	P = K
	Q = d
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(t))) = P
	R = 1
	S = N - R
	T = 4
	U = t + T
	u = Q + T
	V = *(*int32)(unsafe.Add(b, uint32(u)))
	W = O - R
	if W != 0 {
		t = U
		N = S
		O = W
		P = V
		Q = u
		goto n
	}
	g = U
	X = S
	v = V
	Y = u
	goto i
j:
	h = 0
	Z = X
	aa = v
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = g + h
	*(*int32)(unsafe.Add(b, uint32(e))) = aa
	ab = 4
	f = h + Y
	aw = *(*int32)(unsafe.Add(b, uint32(f+ab)))
	*(*int32)(unsafe.Add(b, uint32(e+ab))) = aw
	w = 8
	ay = *(*int64)(unsafe.Add(b, uint32(f+w)))
	*(*int64)(unsafe.Add(b, uint32(e+w))) = ay
	ac = 16
	az = *(*int64)(unsafe.Add(b, uint32(f+ac)))
	*(*int64)(unsafe.Add(b, uint32(e+ac))) = az
	ad = 24
	aA = *(*int64)(unsafe.Add(b, uint32(f+ad)))
	*(*int64)(unsafe.Add(b, uint32(e+ad))) = aA
	ae = 32
	af = h + ae
	ag = *(*int32)(unsafe.Add(b, uint32(f+ae)))
	ah = Z - w
	if ah != 0 {
		h = af
		Z = ah
		aa = ag
		goto o
	}
	ai = ag
	aj = g + af
	goto k
}
func Fn16885(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn16886(m, l0)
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
	Fn16886(m, l0)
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
func Fn17251(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, e, E, F, G, H, I, J int32
	var K, L, f, N, O, P int32
	_, _, _, _, _, _, _, _, _, _, _ = i, l, p, s, v, y, B, E, H, K, O
	g = m.G0
	c = g - 16
	m.G0 = c
	h = 92
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(h)
	d = c + 14
	m.StepsLeft = b - 1
	i = Fn17173(m, l0, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if 65536 <= uint32(l1) {
		goto c
	}
	A = 117
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(A)
	m.StepsLeft = b - 1
	B = Fn17173(m, l0, c+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>11)&30)+uint32(_consts[104]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(D)
	e = c + 14
	m.StepsLeft = b - 1
	E = Fn17173(m, l0, e, 0, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>7)&30)+uint32(_consts[104]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(G)
	m.StepsLeft = b - 1
	H = Fn17173(m, l0, e, 0, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>3)&30)+uint32(_consts[104]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(J)
	m.StepsLeft = b - 1
	K = Fn17173(m, l0, e, 0, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1&15<<(uint(f)%32))+uint32(_consts[104]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(N)
	m.StepsLeft = b - 1
	O = Fn17173(m, l0, e, 0, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	k = 85
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(k)
	m.StepsLeft = b - 1
	l = Fn17173(m, l0, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>27)&30)+uint32(_consts[104]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(o)
	m.StepsLeft = b - 1
	p = Fn17173(m, l0, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>23)&30)+uint32(_consts[104]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(r)
	m.StepsLeft = b - 1
	s = Fn17173(m, l0, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>19)&30)+uint32(_consts[104]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(u)
	m.StepsLeft = b - 1
	v = Fn17173(m, l0, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>15)&30)+uint32(_consts[104]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(x)
	m.StepsLeft = b - 1
	y = Fn17173(m, l0, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18070(m *base.Module, l0 int32, l1 int32, l2 int32) {
	h := m.StepsLeft
	a := m.M
	var t, f, c, d, n, u, e, g, o, p, v, i, w, x, j, y int32
	var k, z, l, q, b, r, s int32
	if l1 <= 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	d = t
	n = l1 + 1
d:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	if c <= d {
		goto e
	}
f:
	e = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = e
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d+f))))
	if base.B2i32(e == c)|base.B2i32(uint32((g+11)&255) < 205) != 0 {
		b = e
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	p = base.I32_extend8_s(o)
	if g&240 == 224 {
		goto g
	}
	if uint32(g) <= 223 {
		goto h
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>4))+uint32(_consts[105]))))
	if int32(uint32(x)>>(uint(g&7)%32))&1 == 0 {
		b = e
		goto a
	}
	j = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = j
	if c == j {
		b = c
		goto a
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(j+f))))
	if -65 < y {
		b = j
		goto a
	}
	k = d + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = k
	if c == k {
		b = c
		goto a
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(k+f))))
	if -65 < z {
		b = k
		goto a
	}
	l = 4
c:
	q = l + d
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = q
	b = q
a:
	r = 1
	s = n - r
	if r < s {
		d = b
		n = s
		goto d
	}
b:
	m.StepsLeft = h
	return
e:
	if 0 <= c {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+f))))
	if u == 0 {
		goto b
	}
	goto f
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[106]))))
	if int32(uint32(v)>>(uint(int32(uint32(p&224)>>5))%32))&1 == 0 {
		b = e
		goto a
	}
	i = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = i
	if c == i {
		b = c
		goto a
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(i+f))))
	if -64 <= w {
		b = i
		goto a
	}
	l = 3
	goto c
h:
	if -64 <= p {
		b = e
		goto a
	}
	l = 2
	goto c
}
func Fn18467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bT, d, bU, bV, u, bW, bX, bY, bZ, b0, G, b1, H, b2, e, n int32
	var c, j, I, ak, J, K, al, b3, L, am, an, ao, ap, aq, ar, f int32
	var g, as, b4, at, b5, au, b6, av, b7, aw, b8, ax, b9, ay, ca, az int32
	var cb, v, aA, cc, cd, ce, cf, aB, w, x, aC, aD, aE, N, aF, cg int32
	var O, aG, ch, ci, k, aH, aI, cj, aJ, aK, ck, aL, aM, cl, aN, aO int32
	var cm, aP, y, aQ, aR, aS, aT, aU, aV, P, aW, cn, aX, Q, aY, aZ int32
	var a0, a1, o, R, a2, p, q, S, a3, a4, a5, l, a6, a7, a8, T int32
	var a9, U, V, co, ba, bb, bc, bd, be, bf, z, h, i, bg, cp, bh int32
	var cq, bi, cr, bj, cs, bk, ct, bl, cu, bm, cv, A, cw, bn, bo, cx int32
	var W, cy, bp, X, cz, B, bq, br, bs, cA, bt, cB, cC, Y, bu, Z int32
	var aa, bv, ab, cD, ac, bw, bx, cE, cF, cG, cH, by, cI, r, bz, bA int32
	var C, cJ, cK, cL, cM, ad, s, ae, D, bB, bC, bD, E, cN, af, cO int32
	var bE, bF, cP, bG, bH, bI, cQ, cR, F, bJ, bK, bL, bM, cS, bN, ag int32
	var bO, bP, ah, t, bQ, ai, cT, bR, cU, cV, cW, cX, cY, aj int32
	var cZ, bS, c0 int64
	bT = m.G0
	d = bT - 32
	m.G0 = d
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = bU - bV + 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bW != 0 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bX != 1 {
		goto e
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bY&112 != 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u <= bZ {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = b0 | 1024
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return
e:
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = G | 4096
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = u - b1
	if H <= 0 {
		goto l
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cZ
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bS
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b2
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = e - H
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.I32_wrap_i64(bS) - H
	c = l0 + 9
	j = e - n
	if j <= 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ce + j
	cf = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cf | 2048
	aB = 1
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w <= aB {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	if n < 0 {
		goto c
	}
	x = aB
o:
	if j == 1 {
		o = c
		R = x
		a2 = 0
		goto p
	}
	aC = e + (n ^ -1)
	aD = 3
	aE = aC & aD
	if uint32(aD) <= uint32(j-2) {
		goto q
	}
	aT = c
	aU = x
r:
	aV = aE
	P = aT
	aW = aU
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cn != 0 {
		goto t
	}
	Q = aW
u:
	aY = 1
	aZ = aV - aY
	if aZ != 0 {
		aV = aZ
		P = P + aY
		aW = Q
		goto s
	}
	a0 = Q
v:
	a1 = j - 1
	o = c + a1
	R = a0
	a2 = a1
p:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	q = j - a2
	S = q - 1
	if S == 0 {
		goto w
	}
	bo = S << 2
	cx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[107])))
	W = int32(uint32(cx*int32(uint32(p)>>(uint(S)%32))) >> 17)
	cy = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[108])))
	if p != W*cy {
		goto x
	}
	bp = R
y:
	X = int32(uint32(W*6554) >> 16)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(W+X*-10)+uint32(_consts[109]))))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bp + cz
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B <= 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	bq = 1 - q
	if B-bq <= 0 {
		goto b
	}
	br = 1
	bs = 2
	cA = *(*int32)(unsafe.Add(a, uint32(bq<<(uint(bs)%32))+uint32(_consts[108])))
	bt = q << (uint(bs) % 32)
	cB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[108])))
	cC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[107])))
	Y = o + br
	bu = X
	Z = l0 + 9
	aa = B - br
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	ab = int32(uint32(int32(uint32(bv)>>(uint(q)%32))*cC) >> 17)
	cD = bu + (bv-ab*cB)*cA
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cD)
	if aa <= 0 {
		goto b
	}
	ac = 1
	bw = Z + ac
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(ab)
	bx = aa - ac
	if 0 < q+bx {
		Y = Y + ac
		bu = ab
		Z = bw
		aa = bx
		goto z
	}
b:
	cF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cF == 0 {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cG | 32
d:
	cH = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn18468(m, l0, d, cH, l3)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(l3)))
	if by&32 != 0 {
		goto A
	}
B:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u < cI {
		goto C
	}
D:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cW != 1 {
		goto a
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cX&112 != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = cY | 1024
	goto g
l:
	if G&32 == 0 {
		goto a
	}
	aj = G | 12288
	goto g
m:
	I = l0 + 9
	if c != I {
		goto E
	}
F:
	cc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cc == 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cd | 2080
	goto d
E:
	if e <= 0 {
		goto i
	}
	ak = e & 7
	if ak == 0 {
		goto G
	}
	J = c
	K = I
	al = ak
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(b3)
	L = 1
	am = J + L
	an = K + L
	ao = al - L
	if ao != 0 {
		J = am
		K = an
		al = ao
		goto H
	}
	ap = am
	aq = an
	ar = e & -8
I:
	if uint32(e) < 8 {
		goto i
	}
	f = ap
	g = aq
	as = ar + 8
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b4)
	at = 1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+at))))
	*(*uint8)(unsafe.Add(a, uint32(g+at))) = uint8(b5)
	au = 2
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+au))))
	*(*uint8)(unsafe.Add(a, uint32(g+au))) = uint8(b6)
	av = 3
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+av))))
	*(*uint8)(unsafe.Add(a, uint32(g+av))) = uint8(b7)
	aw = 4
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+aw))))
	*(*uint8)(unsafe.Add(a, uint32(g+aw))) = uint8(b8)
	ax = 5
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+ax))))
	*(*uint8)(unsafe.Add(a, uint32(g+ax))) = uint8(b9)
	ay = 6
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f+ay))))
	*(*uint8)(unsafe.Add(a, uint32(g+ay))) = uint8(ca)
	az = 7
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f+az))))
	*(*uint8)(unsafe.Add(a, uint32(g+az))) = uint8(cb)
	v = 8
	aA = as - v
	if v < aA {
		f = f + v
		g = g + v
		as = aA
		goto J
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto F
G:
	ap = c
	aq = I
	ar = e
	goto I
q:
	k = c
	aH = x
	aI = aC & -4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cj != 0 {
		goto L
	}
	aK = aH
M:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if ck != 0 {
		goto N
	}
	aM = aK
O:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if cl != 0 {
		goto P
	}
	aO = aM
Q:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	if cm != 0 {
		goto R
	}
	y = aO
S:
	aQ = 4
	aR = k + aQ
	aS = aI - aQ
	if aS != 0 {
		k = aR
		aH = y
		aI = aS
		goto K
	}
	if aE == 0 {
		a0 = y
		goto v
	}
	aT = aR
	aU = y
	goto r
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(ci)
	goto d
c:
	ch = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ch | 32
	goto j
T:
	if w == 1 {
		goto c
	}
	if 0 < e {
		goto U
	}
V:
	if w == 0 {
		goto j
	}
	goto c
n:
	if n < 0 {
		goto T
	}
	x = w
	goto o
U:
	N = c
	aF = e + 1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cg != 0 {
		goto X
	}
	O = 1
	aG = aF - O
	if O < aG {
		N = N + O
		aF = aG
		goto W
	}
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
L:
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
	aK = aJ
	goto M
N:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL
	aM = aL
	goto O
P:
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aN
	aO = aN
	goto Q
R:
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP
	y = aP
	goto S
t:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aX
	Q = aX
	goto u
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(cE)
	goto b
w:
	if 5 <= uint32(p) {
		goto Y
	}
	if p == 0 {
		goto Z
	}
	a5 = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5
Z:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	a6 = l0 + 9
	a7 = l & 7
	if a7 == 0 {
		goto ab
	}
	a8 = o
	T = a6
	a9 = a7
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	V = a8 + U
	co = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(co)
	ba = T + U
	bb = a9 - U
	if bb != 0 {
		a8 = V
		T = ba
		a9 = bb
		goto ac
	}
	bc = V
	bd = ba
	be = l & -8
ad:
	if uint32(l) < 8 {
		goto b
	}
	bf = be + 8
	z = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = bd + z
	i = bc + z
	bg = 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(i+bg))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cp)
	bh = 2
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(i+bh))))
	*(*uint8)(unsafe.Add(a, uint32(h+bg))) = uint8(cq)
	bi = 3
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(i+bi))))
	*(*uint8)(unsafe.Add(a, uint32(h+bh))) = uint8(cr)
	bj = 4
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(i+bj))))
	*(*uint8)(unsafe.Add(a, uint32(h+bi))) = uint8(cs)
	bk = 5
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(i+bk))))
	*(*uint8)(unsafe.Add(a, uint32(h+bj))) = uint8(ct)
	bl = 6
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(i+bl))))
	*(*uint8)(unsafe.Add(a, uint32(h+bk))) = uint8(cu)
	bm = 7
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(i+bm))))
	*(*uint8)(unsafe.Add(a, uint32(h+bl))) = uint8(cv)
	A = 8
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(i+A))))
	*(*uint8)(unsafe.Add(a, uint32(h+bm))) = uint8(cw)
	bn = bf - A
	if A < bn {
		bf = bn
		z = z + A
		goto ae
	}
	goto b
Y:
	a3 = 5
	if p != a3 {
		goto af
	}
	a4 = R + a3
ag:
	a5 = a4
	goto aa
af:
	a4 = 7
	goto ag
ab:
	bc = o
	bd = a6
	be = l
	goto ad
x:
	bp = 1
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = by | 8192
	goto B
C:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = 1
	bA = 0
	C = r + bz
	if C <= 1 {
		goto ah
	}
	if r <= 49 {
		goto ai
	}
	ad = r
aj:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	ae = 1
	D = c + ad - ae
	bB = s + D
	bC = bz - s
	bD = bC + ae
	if bD == ae {
		goto ak
	}
	if uint32(C) <= 49 {
		goto al
	}
	bE = C
am:
	if ad == 0 {
		goto an
	}
	bF = 2
	cP = *(*int32)(unsafe.Add(a, uint32(bD<<(uint(bF)%32))+uint32(_consts[108])))
	bG = 0
	bH = bG - bC
	bI = bH << (uint(bF) % 32)
	cQ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[108])))
	cR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[107])))
	F = D
	bJ = bG
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bL = int32(uint32(int32(uint32(bK)>>(uint(bH)%32))*cR) >> 17)
	bM = F + s
	if uint32(bM) <= uint32(c+bE-1) {
		goto ap
	}
aq:
	bN = cP * (bK - bL*cQ)
	ag = F - 1
	if uint32(c) <= uint32(ag) {
		F = ag
		bJ = bN
		goto ao
	}
	bO = ag
	bP = bN
ar:
	ah = bP
	t = bO + s
k:
	if uint32(t) < uint32(c) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ah)
	bQ = t - 1
	if uint32(bQ) < uint32(c) {
		goto f
	}
	ai = bQ
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cT)
	bR = ai - 1
	if uint32(c) <= uint32(bR) {
		ai = bR
		goto as
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cU - 1
	goto D
ah:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	cL = cJ * cK
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cL)
	goto f
ai:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[112]))))
	ad = cM
	goto aj
ak:
	if uint32(D) < uint32(c) {
		ah = bA
		t = bB
		goto k
	}
	E = D
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(E+s))) = uint8(cN)
	af = E - 1
	if uint32(c) <= uint32(af) {
		E = af
		goto at
	}
	bO = af
	bP = bA
	goto ar
al:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[110]))))
	bE = cO
	goto am
an:
	ah = 0
	t = bB
	goto k
ap:
	cS = bJ + bL
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(cS)
	goto aq
}
func Fn18652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, i, u, v, j, w, c, x, f, k, y, d, z, A, l, B int32
	var g, n, C, o, p, h, q, e, r, D, s, E int32
	var F int64
	_ = u
	t = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55393716
	i = 4
	m.StepsLeft = b - 1
	u = Fn17186(m, l0+i, l1+i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(t)
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = F
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = w
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if c&17 != 0 {
		f = j
		goto a
	}
	if c&2 != 0 {
		f = l0 + 10
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = x
a:
	k = 65279
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c < 0 {
		goto d
	}
	d = c >> 5
e:
	if d == 0 {
		g = k
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if z != 0 {
		goto f
	}
	if d == 1 {
		g = k
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c&2 != 0 {
		goto g
	}
	l = A
h:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	g = B - 256
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	m.StepsLeft = b
	return l0
c:
	m.StepsLeft = b
	return 0
f:
	if d != 1 {
		goto i
	}
	h = 65535
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h - 256
	q = h - 253
	e = q
	r = q
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = e
	if d <= r {
		goto l
	}
	if uint32(d) <= uint32(e) {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c&2 != 0 {
		goto n
	}
	s = D
o:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1+s))))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = E - 256
	m.StepsLeft = b
	return l0
d:
	d = y
	goto e
g:
	l = l0 + 10
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	e = n
	r = 3
	goto k
i:
	n = 2
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c&n != 0 {
		goto q
	}
	o = C
r:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if p == 0 {
		goto p
	}
	h = p
	goto j
q:
	o = l0 + 10
	goto r
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	m.StepsLeft = b
	return l0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 65279
	m.StepsLeft = b
	return l0
n:
	s = l0 + 10
	goto o
}
func Fn18683(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, B, b, C, n, o, d, i, p, j, q, D, k, l, E, r int32
	var F, G, s, t, H, u, v, g, I, J, K, w, h, x, y, z int32
	var A, e int32
	var L, N int64
	f = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if n < f {
		goto c
	}
	o = n >> 5
d:
	if o == 0 {
		e = f
		goto a
	}
	d = 0
	i = f
	p = f
	j = f
	q = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if u < 0 {
		goto g
	}
	v = u >> 5
h:
	if v <= 0 {
		e = i
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	m.StepsLeft = c - 1
	Fn18680(m, b+32, b, l0, l1)
	a = m.M
	c = m.StepsLeft
	g = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < I {
		e = g
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = 0
	y = 5
	if base.B2i32(x <= h)|base.B2i32(uint32(h+y) < uint32(y)) == x {
		goto i
	}
	if 0 <= w {
		d = w
		i = g
		p = h
		j = J
		q = K
		goto e
	}
	e = g
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
c:
	o = C
	goto d
f:
	switch j {
	case 0:
	default:
		goto b
	case 2:
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if s < 0 {
		goto k
	}
	t = s >> 5
l:
	if d < t {
		goto b
	}
	e = i
	goto a
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if k < 0 {
		goto m
	}
	l = k >> 5
n:
	if base.B2i32(uint32(l) <= uint32(d))|base.B2i32(d != l-1) != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k&2 != 0 {
		goto o
	}
	r = E
p:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+r))))
	if F != 39 {
		goto b
	}
	e = 0
	goto a
m:
	l = D
	goto n
o:
	r = l0 + 6
	goto p
k:
	t = G
	goto l
g:
	v = H
	goto h
i:
	z = h + 15
	A = 0
	if base.B2i32(9 < uint32(z))|base.B2i32(int32(1)<<(uint(z)%32)&993 == A) == A {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	e = 1
	goto a
}
func Fn19003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, f, k, h, d, i, g, o, p, q, r, s, t, u, j int32
	var v, w, e, x, y, z, A, B, C, D, E, F, G, H, I, l int32
	var J, K, L, N int32
	var O, P, Q, R int64
	_, _, _, _, _, _, _ = q, A, D, F, H, J, L
	n = m.G0
	c = n - 256
	m.G0 = c
	f = c + 96
	k = c + 32
	h = l1
	d = l0 + 76
	i = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	g = Fn17186(m, c+192, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if p&1 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn17198(m, g, l1+320)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if s&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
c:
	m.StepsLeft = b - 1
	L = Fn17192(m, g)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	m.G0 = c + 256
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	J = Fn18961(m, c+124)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < t {
		goto c
	}
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 23198628
	j = c + 124
	m.StepsLeft = b - 1
	Fn18962(m, j, g, 0, 1, l3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if !(w <= 0) {
		goto f
	}
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 4
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	O = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	m.StepsLeft = b - 1
	y = Fn18652(m, c+28, j, l2, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn17200(m, d+-64, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 55393716
	C = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	P = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = R
	m.StepsLeft = b - 1
	D = Fn17192(m, k)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn18961(m, j)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn17192(m, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = i + 1
	if l != 8 {
		h = h - -64
		d = d + 96
		i = l
		goto e
	}
	goto d
	goto d
}
func Fn19724(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, b, B, n, o, d, e, f, C, D, E, p, h, q, r, s int32
	var j, F, G, H, I, J, i, t, K, k, L, l, u, v, w int32
	var g, x, y, z int64
	_ = F
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	if A <= 0 {
		goto d
	}
e:
	m.StepsLeft = c
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if n < 0 {
		goto f
	}
	o = n >> 5
g:
	g = base.I64_extend_i32_s(o)
	if l2 < g {
		goto h
	}
	x = g
i:
	if 0 <= l2 {
		goto j
	}
	d = 0
k:
	if l1 < g {
		goto l
	}
	y = g
m:
	if 0 <= l1 {
		goto n
	}
	e = 0
o:
	if e <= d {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
	m.StepsLeft = c
	return
r:
	if l4 != 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	m.StepsLeft = c - 1
	m.T0[I].(func(*base.Module, int32, int32, int32, int32))(m, b, e, d, f)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = e
b:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if t&17 != 0 {
		k = 0
		goto c
	}
	if t&2 != 0 {
		k = b + 6
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = K
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k
	if l4 == 0 {
		goto t
	}
u:
	u = d + f - i
	if i < f {
		goto v
	}
	v = u
w:
	if l4 != 0 {
		goto x
	}
	w = u
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w
	goto e
f:
	o = B
	goto g
h:
	x = l2
	goto i
j:
	d = base.I32_wrap_i64(x)
	goto k
l:
	y = l1
	goto m
n:
	e = base.I32_wrap_i64(y)
	goto o
p:
	if l3 < g {
		goto z
	}
	z = g
A:
	if 0 <= l3 {
		goto B
	}
	f = 0
C:
	if base.B2i32(f <= e)|base.B2i32(d <= f) != 0 {
		goto r
	}
	goto q
z:
	z = l3
	goto A
B:
	f = base.I32_wrap_i64(z)
	goto C
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	m.StepsLeft = c - 1
	m.T0[D].(func(*base.Module, int32, int32, int32, int32))(m, b, e, d, f)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = d - e
	if f < e {
		goto D
	}
	h = e
E:
	q = 0
	if base.B2i32(p != 2147483647)|base.B2i32(q < h) == q {
		goto F
	}
	j = 0
	m.StepsLeft = c - 1
	F = Fn17189(m, b, h, p, j, j, j)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		i = h
		goto b
	}
a:
	m.StepsLeft = c
	return
D:
	h = d
	goto E
F:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if r&1 != 0 {
		goto G
	}
	s = r & 30
H:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(s)
	i = h
	goto b
G:
	s = 2
	goto H
t:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = L + (d - i)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(l)
	goto u
v:
	v = f
	goto w
x:
	w = v
	goto y
}
func Fn19779(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var E, n, F, G, H, s, t, u, e, v, o, I, J, K, c, L int32
	var f, g, w, p, N, O, P, d, Q, R, S, T, U, V, x, W int32
	var y, X, z, h, i, A, Y, Z, j, aa, ab, k, B, ac, ad, C int32
	var D, ae, q, af, l, r int32
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+112))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	s = H + 3
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = n - 1
	if t < u {
		goto g
	}
h:
	r = 0
b:
	m.StepsLeft = b
	return r
g:
	e = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = 0
	if e < o {
		c = o
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if I <= e {
		c = o
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+e<<2)))
	c = K
c:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = L + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	if f < n {
		goto j
	}
	l = f
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	if l < u {
		e = l
		goto i
	}
	goto h
j:
	g = f
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = 0
	if g < p {
		d = p
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if N <= g {
		d = p
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O+g<<2)))
	d = P
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q != R {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S != T {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if U != V {
		goto a
	}
	if s <= 0 {
		r = 1
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = 0
	h = z
	i = z
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 0
	if h < X {
		goto n
	}
	j = A
o:
	if h < W {
		goto p
	}
	k = A
q:
	if j == k {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B != j {
		goto r
	}
f:
	if k == B {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != ad {
		goto a
	}
e:
	C = 1
	D = h + C
	if s != D {
		h = D
		i = i + 4
		goto m
	}
	r = C
	goto b
s:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = af + 1
	goto k
a:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = ae + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	if q < n {
		g = q
		goto l
	}
	goto s
n:
	Y = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+i)))
	j = Z
	goto o
p:
	aa = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+i)))
	k = ab
	goto q
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j != ac {
		goto a
	}
	goto f
	goto f
}
func Fn19780(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var v, K, l, w, e, x, n, L, N, O, c, P, f, g, y, o int32
	var Q, R, S, d, T, p, q, z, U, A, B, C, V, D, h, r int32
	var s, W, E, X, i, t, F, G, H, u, I, J, j, k int32
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(K)+4))
	w = l - 1
	if w <= v {
		k = 0
		goto a
	}
	e = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 0
	if e < n {
		c = n
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if L <= e {
		c = n
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+e<<2)))
	c = O
c:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = P + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	if l <= f {
		j = f
		goto g
	}
	g = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = 0
	if g < o {
		d = o
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if Q <= g {
		d = o
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R+g<<2)))
	d = S
d:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if p < 0 {
		goto i
	}
	q = p >> 5
j:
	if q <= 0 {
		k = 1
		goto a
	}
	z = 0
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = base.I32_extend16_s(A)
	if B < z {
		goto k
	}
	C = B >> 5
l:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p&2 != 0 {
		goto m
	}
	D = V
n:
	h = z
	r = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(h+D))))
	if uint32(r) < uint32(C) {
		goto p
	}
	i = 65535
q:
	if i == s {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s != t {
		goto r
	}
e:
	if i == t {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if G == i {
		goto b
	}
	H = G
s:
	u = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	if u < l {
		g = u
		goto h
	}
	j = t + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if j < w {
		e = j
		goto f
	}
	k = 0
a:
	m.StepsLeft = b
	return k
t:
	k = I
	goto a
i:
	q = T
	goto j
k:
	C = U
	goto l
m:
	D = c + 6
	goto n
p:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if A&2 != 0 {
		goto u
	}
	E = W
v:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(E+h))))
	i = X
	goto q
u:
	E = d + 6
	goto v
b:
	I = 1
	J = r + I
	if q != J {
		h = h + 2
		r = J
		goto o
	}
	goto t
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s != F {
		H = F
		goto s
	}
	goto e
	goto e
}
func Fn20023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, t, e, f, g, h, n, i, o, j, p, u, q, v, w, x int32
	var d int32
	var c, r, s, k int64
	l = 0
	t = *(*int32)(unsafe.Add(b, uint32(l3)))
	if l < t {
		d = l
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+448))
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+448)) = 1
	r = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+200)) = r
	s = r
	j = 0
f:
	m.StepsLeft = a - 1
	p = Fn20024(m, l0, base.I32_wrap_i64(int64(uint64(s)>>32)), l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if l1 <= 0 {
		d = p
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn20027(m, l0, p, int32(uint32(j)>>16), 1, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l1 == 1 {
		d = q
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn20027(m, l0, q, j&16191, 2, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = a
	return w
a:
	m.StepsLeft = a
	return d
g:
	k = c - 4629700417037541376
	d = base.I32_wrap_i64(int64(uint64(k)>>43))&1040384 | base.I32_wrap_i64(int64(uint64(k)>>42))&8128 | int32(uint32(base.I32_wrap_i64(k))>>24)&63
	goto a
d:
	f = e - 1
	g = e<<3 + l0 + 192
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int64)(unsafe.Add(b, uint32(g)))
	h = base.I32_wrap_i64(c)
	if uint32(h-1174405120) <= 3221225471 {
		goto i
	}
	if int32(uint32(h)>>8)&3 <= l1 {
		goto g
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+448)) = f
	o = f - 1
	if o != -1 {
		f = o
		g = g - 8
		goto h
	}
	goto e
i:
	if 72057594037927935 < uint64(c) {
		i = 0
		goto c
	}
	if base.B2i32(c&4278190080 == 0) == 0 {
		i = 1
		goto c
	}
	if c == 0 {
		goto k
	}
	n = 2
l:
	i = n
c:
	if l1 < i {
		goto j
	}
	if c&-72057594037927936 != -144115188075855872 {
		s = c
		j = h
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 8758962
	*(*int32)(unsafe.Add(b, uint32(l3))) = 16
	m.StepsLeft = a
	return 0
k:
	n = 15
	goto l
b:
	m.StepsLeft = a
	return 0
}
func Fn20173(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, z, d, A, p, B, q, C, f, D, r, s, E, t, F, g int32
	var u, v, G, h, i, j, k, H, w, l, I, J, K, L, N, O int32
	var P, Q, c, R, S, n, o, x, T, y, U, V, W, X, Y, Z int32
	_ = I
	e = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	m.StepsLeft = a - 1
	Fn18195(m, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B != p {
		goto f
	}
	f = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if D != 6 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(f)))
	if t != 0 {
		g = t
		goto d
	}
	F = *(*int32)(unsafe.Add(b, 12))
	w = 0
	l = F
h:
	if 157 <= uint32(l) {
		goto i
	}
	if l != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	P = Fn21857(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
k:
	m.StepsLeft = a - 1
	R = Fn4558(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = R
	n = 55440000
	o = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(n)))
	if x == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	T = Fn24542(m, c, x)
	b = m.M
	a = m.StepsLeft
	if T == 0 {
		y = o
		goto e
	}
	n = n + 4
	o = o + 1
	goto l
a:
	m.StepsLeft = a
	return
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn691(m, h, j, 0, k, i)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	q = 1
	m.StepsLeft = a - 1
	Fn690(m, q, q)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = p
	i = e
	j = e
	k = e
	goto c
d:
	u = 16
	v = *(*int32)(unsafe.Add(b, uint32(g)+12))
	m.StepsLeft = a - 1
	G = Fn24553(m, g+u)
	b = m.M
	a = m.StepsLeft
	if v == G {
		w = g
		l = v
		goto h
	}
	h = 9
	i = f
	j = 1
	k = u
	goto c
g:
	r = 1
	m.StepsLeft = a - 1
	s = Fn708(m, f, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if s != 0 {
		g = s
		goto d
	}
	h = 9
	i = f
	j = r
	k = 16
	goto c
i:
	*(*int32)(unsafe.Add(b, uint32(d))) = 156
	m.StepsLeft = a - 1
	I = Fn4498(m, d+12, 0, 8484279, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn18201(m, 1, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn4984(m, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	goto b
j:
	c = w + 16
	goto k
n:
	if 0 <= base.I32_extend16_s(y) {
		goto o
	}
	m.StepsLeft = a - 1
	Fn20174(m, c, l1, 8717412)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20174(m, c, l1, 8435564)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20174(m, c, l1, 8596116)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20174(m, c, l1, 8448531)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20174(m, c, l1, 8674737)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
e:
	goto n
m:
	y = 65535
	goto e
o:
	m.StepsLeft = a - 1
	Fn745(m, l1, 8773897, 13, c)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20270(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, v, c, w, i, x, y, z, A, B, C, D, E, F, G, H int32
	var f, I, J, j, k, l, n, K, L, N, O, P, Q, o, p, R int32
	var S, T, U, q, V, r, s, W, X, Y, Z, d int32
	var t, g, h, aa, u float64
	_ = C
	e = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if w == e {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	i = 57648308
	x = *(*int32)(unsafe.Add(a, _consts[113]))
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[113]))
	if y != 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if z == 0 {
		goto g
	}
h:
	B = *(*int32)(unsafe.Add(a, _consts[113]))
	if B != 0 {
		goto c
	}
	C = 57644176
	D = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = i
	*(*int32)(unsafe.Add(a, _consts[116])) = D
	*(*int32)(unsafe.Add(a, _consts[113])) = i
c:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if E == 0 {
		goto i
	}
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	t = *(*float64)(unsafe.Add(a, uint32(H)+8))
	f = 0
	if base.B2i32(base.F64_lt(l1, t) == f)&(base.B2i32(l2 == f)|base.F64_ne(l1, t)) == f {
		goto k
	}
l:
	j = l0 + 132
	k = l0 + 128
	l = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	K = *(*int32)(unsafe.Add(a, uint32(n)+68))
	L = *(*int32)(unsafe.Add(a, uint32(n)+72))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+36))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, l, l1, K, L, l2, c+16)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	R = *(*int32)(unsafe.Add(a, uint32(p)+68))
	S = *(*int32)(unsafe.Add(a, uint32(p)+72))
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+36))
	m.StepsLeft = b - 1
	q = m.T0[U].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, o, l1, R, S, l2, c+8)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if P != 0 {
		goto m
	}
	if q != 0 {
		goto n
	}
	d = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
g:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	A = 1
	*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(A)
	goto h
i:
	m.StepsLeft = b - 1
	Fn20271(m, l0, c+28)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < G {
		d = e
		goto b
	}
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	m.StepsLeft = b - 1
	Fn20190(m, l3, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
d:
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn20191(m, l3, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn20192(m, l3, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = 1
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = u
	r = k
	s = j
	goto d
n:
	aa = *(*float64)(unsafe.Add(a, uint32(c)+8))
	u = aa
	goto e
o:
	if base.F64_gt(g, h) != 0 {
		u = h
		goto e
	}
	d = 0
	goto b
m:
	g = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if q != 0 {
		goto p
	}
f:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = g
	r = j
	s = k
	goto d
p:
	h = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(g, h) == 0 {
		goto o
	}
	goto f
	goto f
}
func Fn20681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, t, e, u, h, v, w, x, y, z, i int32
	var f, A, B, C, D, E, F, j, d, g, k, G, l, H, n, I int32
	var J, K, L int32
	var N float64
	o = m.G0
	c = o - 32
	m.G0 = c
	if base.B2i32(l1 != 23)&base.B2i32(l1 != 2) == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn20796(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	if l2 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+228))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, c+12, l0, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn20784(m, l0, 20, l3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn20784(m, l0, 2, l3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn20784(m, l0, 5, l3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn20784(m, l0, 22, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < y {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+610)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	f = s - h - 2440587
	if z != 0 {
		goto d
	}
	d = e
	g = 12
e:
	k = l2 + d
	*(*int32)(unsafe.Add(a, uint32(c+28))) = k
	if base.B2i32(d < 0)^base.B2i32(k < l2) != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = base.I32_rem_s(G, g)
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < H {
		goto b
	}
	n = l>>31&g + l
	if n == d {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+224))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, f, h, n-d, l3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	if w == 1 {
		goto g
	}
	N = *(*float64)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	A = Fn20672(m, i, base.F64_convert_i32_s(f-base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(e), float64(-0.5)), N))), 1, l3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < C {
		goto b
	}
	m.StepsLeft = b - 1
	D = Fn20679(m, i, A, f, l3)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < F {
		goto b
	}
	j = e + D
h:
	d = j
	g = 13
	goto e
g:
	j = e + 1
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
}
func Fn20817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, o, p, q, r, s, t, u, v, c int32
	var w, x, y, z, A, B, C, D, E, F, d, G, H, I, J, K int32
	var L, N, O, P, Q, e, R, S, T, U, V, W, X, Y, Z, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < g {
		goto a
	}
	if 23 < uint32(l1) {
		goto c
	}
	switch l1 - 5 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 3:
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+56))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+64))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Z {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+8))
	if f < T {
		goto c
	}
	if f <= X {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	m.StepsLeft = b
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if G == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+56))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, 8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+64))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l0, 8)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Q {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if base.B2i32(e < J)|base.B2i32(O < e) != 0 {
		goto c
	}
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+168))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < A {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+164))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, y)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < F {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if base.B2i32(d <= 0)|base.B2i32(D < d) != 0 {
		goto c
	}
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+168))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+136))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+160))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, j, p, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < v {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if base.B2i32(c <= 0)|base.B2i32(t < c) != 0 {
		goto c
	}
	goto a
b:
	m.StepsLeft = b
	return
}
func Fn20940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bn, e, aR, w, aS, x, y, z, h, aT, A, B, C, aU, D, E int32
	var F, i, aV, G, H, I, aW, J, K, L, j, aX, N, O, P, aY int32
	var Q, R, S, k, aZ, T, U, V, a0, W, X, Y, l, a1, Z, aa int32
	var ab, a2, ac, ad, ae, n, a3, af, ag, ah, a4, ai, aj, ak, o, a5 int32
	var al, am, an, a6, ao, ap, aq, p, a7, ar, as, at, a8, au, av, aw int32
	var q, a9, ax, ay, az, ba, aA, aB, aC, r, bb, aD, aE, aF, bc, aG int32
	var aH, aI, s, bd, aJ, aK, aL, be, aM, aN, aO, t, bf, aP, aQ, bg int32
	var c, bo, bp, bq, br, bh, d, f, u, bs, bi, bj, bt, bu, bv, bw int32
	var g, v, bk, bx, by, bl, bz, bA, bm, bB, bC, bD, bE, bF, bG int32
	_, _, _ = bB, bD, bF
	bn = m.G0
	e = bn - 80
	m.G0 = e
	aR = 0
	w = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(w == aR)|base.B2i32(w != aS) != 0 {
		A = w
		B = aS
		goto c
	}
	x = 8816695
	y = l1 + 1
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
		goto c
	}
	aT = 1
	if h == z {
		x = x + aT
		y = y + aT
		goto s
	}
	A = h
	B = z
c:
	if A-B == 0 {
		c = aR
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(C == 0)|base.B2i32(C != aU) != 0 {
		G = C
		H = aU
		goto d
	}
	D = 8557520
	E = l1 + 1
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
		goto d
	}
	aV = 1
	if i == F {
		D = D + aV
		E = E + aV
		goto t
	}
	G = i
	H = F
d:
	if G-H == 0 {
		c = 1
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(I == 0)|base.B2i32(I != aW) != 0 {
		N = I
		O = aW
		goto e
	}
	J = 8542695
	K = l1 + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if j == 0 {
		N = j
		O = L
		goto e
	}
	aX = 1
	if j == L {
		J = J + aX
		K = K + aX
		goto u
	}
	N = j
	O = L
e:
	if N-O == 0 {
		c = 2
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(P == 0)|base.B2i32(P != aY) != 0 {
		T = P
		U = aY
		goto f
	}
	Q = 8635854
	R = l1 + 1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if k == 0 {
		T = k
		U = S
		goto f
	}
	aZ = 1
	if k == S {
		Q = Q + aZ
		R = R + aZ
		goto v
	}
	T = k
	U = S
f:
	if T-U == 0 {
		c = 3
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(V == 0)|base.B2i32(V != a0) != 0 {
		Z = V
		aa = a0
		goto g
	}
	W = 8629930
	X = l1 + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if l == 0 {
		Z = l
		aa = Y
		goto g
	}
	a1 = 1
	if l == Y {
		W = W + a1
		X = X + a1
		goto w
	}
	Z = l
	aa = Y
g:
	if Z-aa == 0 {
		c = 4
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(ab == 0)|base.B2i32(ab != a2) != 0 {
		af = ab
		ag = a2
		goto h
	}
	ac = 8981277
	ad = l1 + 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if n == 0 {
		af = n
		ag = ae
		goto h
	}
	a3 = 1
	if n == ae {
		ac = ac + a3
		ad = ad + a3
		goto x
	}
	af = n
	ag = ae
h:
	if af-ag == 0 {
		c = 5
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(ah == 0)|base.B2i32(ah != a4) != 0 {
		al = ah
		am = a4
		goto i
	}
	ai = 8629923
	aj = l1 + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if o == 0 {
		al = o
		am = ak
		goto i
	}
	a5 = 1
	if o == ak {
		ai = ai + a5
		aj = aj + a5
		goto y
	}
	al = o
	am = ak
i:
	if al-am == 0 {
		c = 6
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(an == 0)|base.B2i32(an != a6) != 0 {
		ar = an
		as = a6
		goto j
	}
	ao = 8409691
	ap = l1 + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if p == 0 {
		ar = p
		as = aq
		goto j
	}
	a7 = 1
	if p == aq {
		ao = ao + a7
		ap = ap + a7
		goto z
	}
	ar = p
	as = aq
j:
	if ar-as == 0 {
		c = 9
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(at == 0)|base.B2i32(at != a8) != 0 {
		ax = at
		ay = a8
		goto k
	}
	au = 8527858
	av = l1 + 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if q == 0 {
		ax = q
		ay = aw
		goto k
	}
	a9 = 1
	if q == aw {
		au = au + a9
		av = av + a9
		goto A
	}
	ax = q
	ay = aw
k:
	if ax-ay == 0 {
		c = 11
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(az == 0)|base.B2i32(az != ba) != 0 {
		aD = az
		aE = ba
		goto l
	}
	aA = 8671708
	aB = l1 + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if r == 0 {
		aD = r
		aE = aC
		goto l
	}
	bb = 1
	if r == aC {
		aA = aA + bb
		aB = aB + bb
		goto B
	}
	aD = r
	aE = aC
l:
	if aD-aE == 0 {
		c = 12
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(aF == 0)|base.B2i32(aF != bc) != 0 {
		aJ = aF
		aK = bc
		goto m
	}
	aG = 8746845
	aH = l1 + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if s == 0 {
		aJ = s
		aK = aI
		goto m
	}
	bd = 1
	if s == aI {
		aG = aG + bd
		aH = aH + bd
		goto C
	}
	aJ = s
	aK = aI
m:
	if aJ-aK == 0 {
		c = 13
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(aL == 0)|base.B2i32(aL != be) != 0 {
		aP = aL
		aQ = be
		goto n
	}
	aM = 8696346
	aN = l1 + 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if t == 0 {
		aP = t
		aQ = aO
		goto n
	}
	bf = 1
	if t == aO {
		aM = aM + bf
		aN = aN + bf
		goto D
	}
	aP = t
	aQ = aO
n:
	if aP-aQ != 0 {
		goto E
	}
	bg = 15
F:
	c = bg
a:
	if c != 16 {
		goto G
	}
H:
	m.G0 = e + 80
	m.StepsLeft = b
	return
E:
	bg = 16
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, l2, e+76, l4)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = bq
	bh = 8
	d = e + bh
	f = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23198628
	u = *(*int32)(unsafe.Add(a, uint32(e+72)))
	if u == 0 {
		goto I
	}
	bi = -1
	bj = base.B2i32(f == bi)
	if bj&0|base.B2i32(f < bi) != 0 {
		goto o
	}
	if bj|0 != 0 {
		goto J
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(u+f<<1))))
	if bt != 0 {
		goto o
	}
	g = f
	v = 8
p:
	if g <= 1023 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	bk = v | -32
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g + 1
q:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = by + c<<6
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+228)))
	if 31 < uint32(bz) {
		goto r
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uint32(bA) < 32 {
		goto r
	}
	bm = bl + 224
	m.StepsLeft = b - 1
	bB = Fn17198(m, bm, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bD = Fn17224(m, bm)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
r:
	m.StepsLeft = b - 1
	bF = Fn17192(m, d)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG == 0 {
		goto H
	}
b:
	m.StepsLeft = b
	return
I:
	bs = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bs)
	goto q
J:
	if f != -1 {
		g = f
		v = 8
		goto p
	}
	m.StepsLeft = b - 1
	bv = Fn17119(m, u)
	a = m.M
	b = m.StepsLeft
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	g = bv
	v = bw
	goto p
o:
	bu = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bu)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto q
K:
	bk = v&31 | g<<5
	goto L
}
func Fn20969(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, d, v, w, l, x, y, z, e, A, B, C, D, E, F int32
	var G, H, I, J, f, K, L, N, g, h, n, o, O, p, P, i int32
	var q, r, j, Q, R, S, s, T, k, U, V, t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	if d != 0 {
		goto c
	}
d:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+764)) = l
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+104))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, l1, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn17083(m, l1, 55424904, 55424524, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+92))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32))(m, l1, 1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+120))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if f != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if g != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	r = l1
j:
	m.StepsLeft = b - 1
	j = Fn17083(m, r, 55424904, 55424524, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+156))
	m.StepsLeft = b - 1
	s = m.T0[S].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn17078(m, 16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn20901(m, k, l0+528, s, c+12)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+764)) = t
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn20900(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+264))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32, int32))(m, e, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
g:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
i:
	h = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = h + g
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		goto n
	}
o:
	p = h + 4
	if p != 152 {
		h = p
		goto m
	}
	m.StepsLeft = b - 1
	Fn17080(m, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+760)) = i
	q = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if q == i {
		goto b
	}
	r = q
	goto j
n:
	m.StepsLeft = b - 1
	Fn17591(m, o)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto o
k:
	t = 0
	goto l
}
func Fn20982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, Y, g, Z, y, z, aa, q, A, B, C, r, s, D, ab, E int32
	var c, F, G, H, h, ac, t, ad, I, i, ae, J, u, af, K, j int32
	var v, L, N, ag, k, O, P, Q, l, ah, n, R, ai, S, T, e int32
	var o, aj, w, U, ak, V, al, f, d, am, an, W, ao, x, X int32
	_ = am
	p = 0
	Y = m.G0
	g = Y - 16
	m.G0 = g
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p < Z {
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if y&1 != 0 {
		goto d
	}
	z = y & 30
e:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(z)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if q < 0 {
		goto f
	}
	A = q >> 5
g:
	if A <= 0 {
		goto b
	}
	B = 6
	C = q
	r = 1
	s = p
	D = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C&2 != 0 {
		goto i
	}
	E = ab
j:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(E+s))))
	if r != 0 {
		goto k
	}
	F = c
l:
	G = base.B2i32(c == 39)
	H = base.B2i32(r == 0)
	if H|G != 0 {
		f = F
		d = G & H
		goto a
	}
	h = 1
	if 127 < uint32(c) {
		goto m
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))))
	if ac == 0 {
		goto n
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if I < t {
		goto o
	}
	i = I >> 5
p:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if J&2 != 0 {
		goto q
	}
	u = ae
r:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = base.I32_extend16_s(J)
	if K < 0 {
		goto s
	}
	j = K >> 5
t:
	if t < j {
		goto u
	}
	v = j
v:
	L = u + v<<1
	N = 0
	ag = m.G0
	k = ag - 16
	m.G0 = k
	*(*uint16)(unsafe.Add(a, uint32(k)+14)) = uint16(c)
	O = j - v
	if i < O {
		goto w
	}
	P = O
x:
	Q = 0
	if Q <= i {
		goto y
	}
	l = Q
z:
	if l <= 0 {
		e = N
		goto c
	}
	if c&63488 == 55296 {
		goto A
	}
	n = L
	R = l << 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if c == ai {
		goto C
	}
	S = 2
	T = R - S
	if T != 0 {
		n = n + S
		R = T
		goto B
	}
	e = N
c:
	m.G0 = k + 16
	if e != 0 {
		goto D
	}
	o = -1
E:
	if o == -1 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if w < 0 {
		goto G
	}
	U = w >> 5
H:
	if uint32(U) <= uint32(o) {
		f = 65535
		d = h
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if w&2 != 0 {
		goto I
	}
	V = ak
J:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1+V))))
	f = al
	d = h
a:
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(f)
	m.StepsLeft = b - 1
	am = Fn17173(m, l1, g+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto K
	}
	W = D + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if x < 0 {
		goto L
	}
	X = x >> 5
M:
	if W < X {
		C = x
		r = d
		s = s + 2
		D = W
		goto h
	}
	if d != 0 {
		goto b
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	z = 2
	goto e
f:
	A = aa
	goto g
i:
	E = l0 + B
	goto j
k:
	F = 39
	goto l
m:
	f = c
	d = h
	goto a
n:
	f = c
	d = h
	goto a
o:
	i = ad
	goto p
q:
	u = l2 + 6
	goto r
s:
	j = af
	goto t
u:
	v = t
	goto v
w:
	P = i
	goto x
y:
	l = P
	goto z
A:
	m.StepsLeft = b - 1
	ah = Fn17117(m, L, l, k+14, 1)
	a = m.M
	b = m.StepsLeft
	e = ah
	goto c
C:
	e = n
	goto c
D:
	o = (e - u) >> 1
	goto E
G:
	U = aj
	goto H
I:
	V = l3 + B
	goto J
K:
	m.StepsLeft = b
	return
L:
	X = ao
	goto M
}
func Fn21078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aH, aI, s, V, t, W, aJ, p, aK, u, v, c, aL, aM, aN int32
	var w, X, x, aO, y, k, aP, z, A, Y, Z, aa, ab, ac, B, ad int32
	var C, D, ae, E, af, ag, ah, f, q, F, d, ai, aj, ak, G, al int32
	var g, am, h, an, aQ, aR, ao, aS, H, I, aT, J, K, aU, l, ap int32
	var L, aq, aV, N, r, ar, as, O, at, au, av, i, aW, aw, P, aX int32
	var n, aY, Q, R, ax, ay, S, az, T, aA, aB, aC, aD, aE, o, aF int32
	var aZ, aG, U, a0, a1, a2, j int32
	e = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < aH {
		j = e
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	if aI == 0 {
		j = e
		goto a
	}
	s = 0
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	t = base.I32_extend16_s(V)
	W = -2
	if V&17 != 0 {
		p = s
		goto f
	}
	if t&2 != 0 {
		p = l1 + 6
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = aJ
f:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t < 0 {
		goto m
	}
	u = t >> 5
n:
	if u <= 0 {
		x = s
		goto g
	}
	v = p
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if uint32(c) <= 255 {
		goto p
	}
	if uint32(c) < 8206 {
		goto h
	}
	if uint32(c) <= 12336 {
		goto q
	}
	if 264 < uint32((c+706)&65535) {
		goto h
	}
	w = base.B2i32(uint32((c+443)&65535) < 65275)
i:
	if w != 0 {
		x = s
		goto g
	}
h:
	X = v + 2
	if uint32(X) < uint32(p+u<<1) {
		v = X
		goto o
	}
	x = 1
g:
	if x == 0 {
		f = W
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if y < 0 {
		goto r
	}
	k = y >> 5
s:
	if k <= 0 {
		f = W
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y&2 != 0 {
		goto t
	}
	z = aP
u:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if A == 48 {
		goto v
	}
	if 8 < uint32((A-49)&65535) {
		f = -1
		goto b
	}
	aa = A - 48
	if k == 1 {
		f = aa
		goto b
	}
	ab = 0
	ac = aa
w:
	B = k - 1
	ad = ab
	C = z + 2
	D = ac
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto y
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if 9 < uint32((ae-48)&65535) {
		goto z
	}
	if 214748363 < D {
		goto A
	}
	E = ad
B:
	af = D*10 + ae - 48
	ag = B - 1
	if ag != 0 {
		B = ag
		ad = E
		C = C + 2
		D = af
		goto x
	}
	if E&255 != 0 {
		goto C
	}
	ah = af
D:
	f = ah
b:
	q = f
j:
	if q < -1 {
		goto E
	}
	F = l0 + 532
	d = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if d != 0 {
		goto F
	}
	G = 0
G:
	al = G
	g = ai + G<<4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	h = al + am
	an = g + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	switch aQ - am {
	case 0:
		goto e
	default:
		al = h
		g = an
		goto H
	case 4:
		goto I
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return j
m:
	u = aK
	goto n
p:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[131]))))
	w = aL & 1
	goto i
q:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+-8192)>>5))+uint32(_consts[132]))))
	aN = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[133])))
	w = int32(uint32(aN)>>(uint(c)%32)) & 1
	goto i
r:
	k = aO
	goto s
t:
	z = l1 + 6
	goto u
v:
	Y = 1
	Z = 0
	if k != Y {
		ab = Y
		ac = Z
		goto w
	}
	f = Z
	goto b
y:
	q = -1
	goto j
z:
	q = -1
	goto j
A:
	E = 1
	goto B
C:
	ah = -2
	goto D
e:
	j = 0
	goto a
J:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	if aG == 0 {
		j = e
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn17308(m, aG, h)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto k
	}
	if U == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	a1 = Fn17083(m, U, 55388564, 55467860, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto k
	}
	if a1 == 0 {
		j = U
		goto a
	}
	goto e
F:
	aj = *(*int32)(unsafe.Add(a, uint32(ai+d<<4)+12))
	if d < aj {
		goto K
	}
	ak = d
L:
	G = ak
	goto G
K:
	ak = aj
	goto L
I:
	if h-1 < -1 {
		j = e
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if aR == 8 {
		goto M
	}
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(g+42))))
	if q != aZ {
		d = h
		goto d
	}
l:
	goto J
M:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ao&1 != 0 {
		goto N
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+36)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+40))))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = base.I32_extend16_s(ao)
	if J&2 != 0 {
		goto O
	}
	K = aT
P:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J < 0 {
		goto Q
	}
	l = J >> 5
R:
	ap = 0
	if ap < l {
		goto S
	}
	L = ap
T:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if aq&1 != 0 {
		o = 255
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	N = base.I32_extend16_s(aq)
	if N < 0 {
		goto U
	}
	r = N >> 5
V:
	if H < r {
		goto W
	}
	ar = r
X:
	as = 0
	if as <= H {
		goto Y
	}
	O = as
Z:
	at = r - O
	if I < at {
		goto aa
	}
	au = at
ab:
	av = 0
	if av <= I {
		goto ac
	}
	i = av
ad:
	if K == 0 {
		goto ae
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aw = l >> 31 & l << 1
	P = K + aw
	if L < 0 {
		goto af
	}
	n = L
ag:
	aY = base.B2i32(i < n)
	Q = base.B2i32(n < i) - aY
	if i < n {
		goto ah
	}
	R = n
ai:
	if R <= 0 {
		o = Q
		goto c
	}
	if N&2 != 0 {
		goto aj
	}
	ax = aW
ak:
	ay = O<<1 + ax
	if ay == P {
		o = Q
		goto c
	}
	S = ay
	az = R + 1
	T = P
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if aA == aB {
		goto am
	}
	o = int32(uint32(aA-aB)>>15) | 1
c:
	aF = base.I32_extend8_s(o)
an:
	if aF != 0 {
		d = h
		goto d
	}
	goto l
N:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+536)))
	if (aS^-1)&1 != 0 {
		d = h
		goto d
	}
	goto l
O:
	K = l1 + 6
	goto P
Q:
	l = aU
	goto R
S:
	L = l
	goto T
U:
	r = aV
	goto V
W:
	ar = H
	goto X
Y:
	O = ar
	goto Z
aa:
	au = I
	goto ab
ac:
	i = au
	goto ad
ae:
	aF = base.I32_extend8_s(base.B2i32(i != 0))
	goto an
af:
	m.StepsLeft = b - 1
	aX = Fn17119(m, P+aw)
	a = m.M
	b = m.StepsLeft
	n = aX
	goto ag
ah:
	R = i
	goto ai
aj:
	ax = l0 + 538
	goto ak
am:
	aC = 2
	aD = 1
	aE = az - aD
	if aD < aE {
		S = S + aC
		az = aE
		T = T + aC
		goto al
	}
	o = Q
	goto c
k:
	m.StepsLeft = b
	return 0
}
func Fn21136(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, c, v, k, w, l, x, g, y, z, n, o, A, p, q int32
	var r, s, B, h, C, i, D, E, F, G, d, H, I, J, K, e int32
	var L, t, N, j, O, P int32
	_ = O
	f = 0
	u = m.G0
	c = u - 80
	m.G0 = c
	m.StepsLeft = b - 1
	Fn18195(m, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != k {
		goto d
	}
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	n = 1
	m.StepsLeft = b - 1
	o = Fn708(m, g, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o != 0 {
		h = o
		goto b
	}
	p = g
	q = 9
	r = n
	s = 4
f:
	m.StepsLeft = b - 1
	Fn691(m, q, r, 0, s, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23198628
	m.StepsLeft = b - 1
	D = Fn18261(m, c+8, h+16, C, c+72)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto h
	}
	m.StepsLeft = b - 1
	d = Fn20518(m, c+8, c+77, 3, c+72)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, _consts[134])) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if 0 < J {
		goto i
	}
	m.StepsLeft = b - 1
	e = Fn5032(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(N)
	j = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	m.StepsLeft = b - 1
	O = Fn17192(m, c+8)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
d:
	l = 1
	m.StepsLeft = b - 1
	Fn690(m, l, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = f
	q = k
	r = f
	s = 0
	goto f
e:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	h = z
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn18201(m, F, 8940560)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = i
	goto c
i:
	m.StepsLeft = b - 1
	Fn18197(m, 0, 8596100)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = i
	goto c
j:
	base.MemoryCopy(m, t, c+77, d)
	goto k
}
func Fn21177(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, s, c, t, u, v, w, i, x, y, z, d, j, A, k, B int32
	var l, C, D, E, n, F, e, o, p, G, q, H, I, J, f, r int32
	var K, g, L, N, O, P, Q, R int32
	h = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	m.StepsLeft = b - 1
	Fn18195(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 28
	if v == 8 {
		goto d
	}
	i = 0
e:
	m.StepsLeft = b - 1
	x = Fn729(m, u, i, 8389816, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	j = d - 16
	m.StepsLeft = b - 1
	Fn18195(m, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = d - 8
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 24 <= uint32(D) {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch o - 2 {
	case 0, 1:
		goto h
	case 2:
		goto i
	default:
	}
	m.StepsLeft = b - 1
	I = Fn4713(m, e, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = I
c:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = d - 12
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+36))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32, int32, int32))(m, r, K, f, g)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[134])) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < Q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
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
	Fn4523(m, l, 8558003, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if E == 8 {
		goto k
	}
	n = 2
l:
	m.StepsLeft = b - 1
	Fn698(m, n, 8751092, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	n = 1
	goto l
i:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	f = H
	goto c
h:
	p = 0
	m.StepsLeft = b - 1
	Fn24279(m, p, 8192, 8792562, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o == 3 {
		goto m
	}
	q = -1
n:
	f = q
	goto c
m:
	q = 1
	goto n
j:
	m.StepsLeft = b - 1
	Fn18203(m, j, 8620990)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn21186(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, s, c, t, u, v, w, i, x, y, z, A, j, B, C, f int32
	var k, D, l, n, E, o, F, g, G, H, I, J, p, d, e, K int32
	var q, L, r, N, O int32
	_ = N
	h = 0
	s = m.G0
	c = s - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = h
	m.StepsLeft = b - 1
	Fn18195(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 216
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 220
	if v == 8 {
		goto c
	}
	i = 0
d:
	m.StepsLeft = b - 1
	x = Fn729(m, u, i, 8627340, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 2 <= uint32(z) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+216))
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	k = f - 16
	m.StepsLeft = b - 1
	Fn18195(m, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if l == 0 {
		goto f
	}
	o = 12
	F = *(*int32)(unsafe.Add(a, uint32(c)+220))
	g = f - o
	m.StepsLeft = b - 1
	Fn20829(m, c+o, l, F, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[134])) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < I {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	d = Fn24553(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5032(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(L)
	r = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	m.StepsLeft = b - 1
	N = Fn17523(m, c+12)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	i = l0 + 16
	goto d
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if A == 8 {
		goto k
	}
	j = 2
l:
	m.StepsLeft = b - 1
	Fn698(m, j, 8891481, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
k:
	j = 1
	goto l
f:
	n = 0
	m.StepsLeft = b - 1
	Fn4523(m, n, 8558003, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn18203(m, k, 8778045)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 2
	goto j
h:
	base.MemoryCopy(m, q, p, d)
	goto i
}
func Fn21274(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, C, c, D, n, o, E, i, F, G, p, q, H, r, s, t int32
	var u, I, d, v, j, J, K, w, L, e, k, N, O, x, y, P int32
	var z, l, Q, R, S, T, A, h, U, B, V, f, W, X, Y, Z int32
	var aa, ab, ac int32
	g = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn18195(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto f
	}
	i = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto g
	}
	p = 1
	m.StepsLeft = b - 1
	q = Fn708(m, i, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto d
	}
	r = 9
	s = 4
	t = i
	u = p
h:
	m.StepsLeft = b - 1
	Fn691(m, r, u, 0, s, t)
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
a:
	m.StepsLeft = b
	return
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = v - 32
	m.StepsLeft = b - 1
	Fn18195(m, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(v-24)))
	if K == 0 {
		goto i
	}
	if n != 1 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn21273(m, j, d+16, ab, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	o = 1
	m.StepsLeft = b - 1
	Fn690(m, o, 2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = o
	s = g
	t = g
	u = g
	goto h
g:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	d = G
	goto d
i:
	w = 0
	m.StepsLeft = b - 1
	Fn4523(m, w, 8542274, w)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	e = l0 - -64
	m.StepsLeft = b - 1
	k = Fn4707(m, e, c+11)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if O == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.B2i32(k == -1)|base.B2i32(uint32(k) <= uint32(B)) == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn21273(m, j, d+16, B, c+12, 1, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if W != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4701(m, f+8)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 4
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
	goto b
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if x == 10 {
		goto n
	}
	z = e
	l = x
o:
	switch l {
	case 0:
		A = 8620802
		goto e
	default:
	case 2:
		goto p
	case 3:
		goto q
	case 8:
		goto r
	}
	m.StepsLeft = b - 1
	T = Fn686(m, l)
	a = m.M
	b = m.StepsLeft
	h = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn697(m, 2, 8600374, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
n:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	z = y + 8
	l = P
	goto o
e:
	h = A
	goto c
q:
	A = 8667596
	goto e
p:
	h = 8681743
	goto c
r:
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	h = S + 16
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn797(m, f, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, D, d, E, k, l, n, F, h, o, p, q, G, r, i, H int32
	var e, f, j, s, I, t, J, K, L, N, O, P, Q, R, S, T int32
	var u, v, U, w, V, W, x, X, y, Y, Z, z, A, B, C, aa int32
	var g int32
	_, _ = L, Y
	c = 0
	D = m.G0
	d = D - 208
	m.G0 = d
	m.StepsLeft = a - 1
	Fn18195(m, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(k) {
		goto f
	}
	if k == 0 {
		e = c
		f = c
		goto b
	}
	h = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o != 6 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(h)))
	if r != 0 {
		i = r
		goto d
	}
	e = c
	f = c
b:
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = j - 16
	m.StepsLeft = a - 1
	Fn18195(m, s)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = j - 8
	J = *(*int32)(unsafe.Add(b, uint32(t)))
	if J != 0 {
		goto h
	}
	if 157 <= uint32(e) {
		goto i
	}
	if e == 0 {
		goto j
	}
	u = f
k:
	v = d + 4
	m.StepsLeft = a - 1
	Fn17542(m, v, u)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = j - 12
	m.StepsLeft = a - 1
	V = Fn20913(m, v, w)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(t))) = V
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x <= 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn18201(m, x, 8534084)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = -1
m:
	m.StepsLeft = a - 1
	Y = Fn17523(m, d+4)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = y
c:
	m.G0 = d + 208
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn691(m, z, C, 0, B, A)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = -1
	goto c
f:
	l = 1
	n = 0
	m.StepsLeft = a - 1
	Fn690(m, n, l)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	z = l
	A = n
	B = c
	C = c
	goto e
d:
	H = *(*int32)(unsafe.Add(b, uint32(i)+12))
	e = H
	f = i + 16
	goto b
g:
	p = 1
	if o == p {
		e = c
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn708(m, h, 1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q != 0 {
		i = q
		goto d
	}
	z = 9
	A = h
	B = 5
	C = p
	goto e
h:
	m.StepsLeft = a - 1
	Fn18202(m, s, 1, 8737952)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = -1
	goto c
i:
	*(*int32)(unsafe.Add(b, uint32(d))) = 156
	m.StepsLeft = a - 1
	L = Fn4498(m, d+4, 0, 8484279, d)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	Fn18201(m, 1, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	Fn4984(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = -1
	goto c
j:
	m.StepsLeft = a - 1
	S = Fn21857(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = S
	goto k
l:
	y = 0
	goto m
}
func Fn21392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, f, n, o, p, e, g, q, h, r, s, i, t, u, v int32
	var w, x, y, j, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, k, S, T, U, V, d int32
	_, _, _, _ = w, K, Q, U
	l = m.G0
	c = l - 16
	m.G0 = c
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if f&1 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_extend16_s(f)
	if e < 0 {
		goto g
	}
	g = e >> 5
h:
	if g == 0 {
		goto c
	}
	q = e & 30
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(q)
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	m.StepsLeft = b - 1
	i = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, i, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch y {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
d:
	J = 123
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(J)
	m.StepsLeft = b - 1
	K = Fn17173(m, l1, c+10, 0, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn17248(m, l1, N, 10, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 44
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(P)
	m.StepsLeft = b - 1
	Q = Fn17173(m, l1, c+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 2147483647 {
		goto k
	}
e:
	T = 125
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(T)
	m.StepsLeft = b - 1
	U = Fn17173(m, l1, c+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = l1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if n&1 != 0 {
		goto l
	}
m:
	goto c
l:
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(o)
	goto m
g:
	g = p
	goto h
a:
	m.StepsLeft = b
	return 0
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F != 2147483647 {
		goto d
	}
	G = 43
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(G)
	m.StepsLeft = b - 1
	H = Fn17173(m, l1, c+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = H
	goto b
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 2147483647 {
		goto n
	}
	C = 42
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(C)
	m.StepsLeft = b - 1
	D = Fn17173(m, l1, c+6, 0, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
	goto b
n:
	if j != 1 {
		goto d
	}
	z = 63
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(z)
	m.StepsLeft = b - 1
	A = Fn17173(m, l1, c+4, 0, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto b
k:
	m.StepsLeft = b - 1
	Fn17248(m, l1, k, 10, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn21537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, d, r, K, L, N, k, s, O, P, Q, R, S, e, T, U int32
	var t, u, h, V, l, n, W, o, v, f, w, x, y, g, i, X int32
	var z, Y, Z, A, B, aa, C, D, ab, ac, ad, ae, af, ag, ah, ai int32
	var p, c, aj, q, ak, j, E, F, G, al, H, I, am, an, ao, ap int32
	var aq, ar, as, at int32
	_, _, _, _, _, _ = Y, ab, ah, am, ao, as
	J = m.G0
	d = J - 80
	m.G0 = d
	if l2 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ah = Fn17198(m, l1, af)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 55481668
	p = 0
	c = d + 16
	aj = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	q = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if q == p {
		goto f
	}
	m.StepsLeft = b - 1
	j = Fn17119(m, q)
	a = m.M
	b = m.StepsLeft
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if j <= 1023 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	F = E | -32
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 1
i:
	G = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if H < G {
		goto j
	}
	I = H >> 5
k:
	m.StepsLeft = b - 1
	am = Fn17228(m, l1, p, p, c, G, I)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn17192(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	ar = 59
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ar)
	m.StepsLeft = b - 1
	as = Fn17173(m, l1, c, 0, 1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.G0 = d + 80
	m.StepsLeft = b
	return l1
d:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if r&1 != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_extend16_s(r)
	if k < 0 {
		goto m
	}
	s = k >> 5
n:
	if s == 0 {
		goto c
	}
	O = k & 30
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(O)
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+52))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn17186(m, d+16, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if t < 0 {
		goto o
	}
	u = t >> 5
p:
	if 0 < u {
		goto q
	}
r:
	m.StepsLeft = b - 1
	ab = Fn17192(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if K&1 != 0 {
		goto s
	}
t:
	goto c
s:
	L = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(L)
	goto t
m:
	s = N
	goto n
a:
	m.StepsLeft = b
	return 0
o:
	u = U
	goto p
q:
	h = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if l < 0 {
		goto v
	}
	n = l >> 5
w:
	if uint32(n) <= uint32(h) {
		g = 65535
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l&2 != 0 {
		goto x
	}
	o = W
y:
	v = o + h<<1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if f&63488 != 55296 {
		g = f
		goto b
	}
	if f&1024 == 0 {
		goto z
	}
	if h <= 0 {
		g = f
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(v-2))))
	if y&64512 != 55296 {
		g = f
		goto b
	}
	g = f + y<<10 - 56613888
b:
	i = g
A:
	if 95 <= uint32(i-32) {
		goto B
	}
	z = 0
C:
	if z == 0 {
		goto D
	}
E:
	if uint32(i) < 65536 {
		goto F
	}
	A = 2
G:
	B = A + h
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if C < 0 {
		goto H
	}
	D = C >> 5
I:
	if B < D {
		h = B
		goto u
	}
	goto r
v:
	n = V
	goto w
x:
	o = e + 6
	goto y
z:
	w = h + 1
	if w == n {
		g = f
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(o+w<<1))))
	if x&64512 != 56320 {
		g = f
		goto b
	}
	i = f<<10 + x - 56613888
	goto A
B:
	m.StepsLeft = b - 1
	Fn17251(m, l1, i)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = 1
	goto C
D:
	m.StepsLeft = b - 1
	Y = Fn17203(m, l1, i)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto E
F:
	A = 1
	goto G
H:
	D = aa
	goto I
f:
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ak)
	goto i
g:
	F = E&31 | j<<5
	goto h
j:
	I = al
	goto k
}
func Fn21674(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, z, c, A, j, B, k, C, g, D, l, n, E, F, o, p int32
	var q, r, G, H, s, I, h, t, J, u, v, K, L, i, N, O int32
	var P, Q, w, d, e, R, x, S, y, T, U int32
	_ = T
	f = 0
	z = m.G0
	c = z - 208
	m.G0 = c
	m.StepsLeft = b - 1
	Fn18195(m, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != j {
		goto d
	}
	g = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 4 {
		goto e
	}
	n = 1
	m.StepsLeft = b - 1
	E = Fn715(m, g, c+204, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto f
	}
	o = g
	p = 9
	q = n
g:
	r = 0
	m.StepsLeft = b - 1
	Fn691(m, p, q, r, r, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 208
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	if 2 <= uint32(s) {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = h - 40
	m.StepsLeft = b - 1
	Fn18195(m, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h-32)))
	if u == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+204))
	i = h - 36
	m.StepsLeft = b - 1
	Fn19937(m, c, u, L, i)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[134])) = O
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < P {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	d = Fn24553(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5032(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	x = e + 16
	if d != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(d+x))) = uint8(S)
	y = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	m.StepsLeft = b - 1
	T = Fn17523(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	H = *(*int32)(unsafe.Add(a, uint32(c)+204))
	s = H
	goto c
d:
	k = 1
	m.StepsLeft = b - 1
	Fn690(m, k, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = f
	p = j
	q = f
	goto g
e:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = l
	s = l
	goto c
h:
	m.StepsLeft = b - 1
	Fn698(m, 1, 8891481, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	v = 0
	m.StepsLeft = b - 1
	Fn4523(m, v, 8532916, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn18203(m, t, 8778045)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = 2
	goto m
k:
	base.MemoryCopy(m, x, w, d)
	goto l
}
func Fn21921(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, k, f, l, n, o, p, q, r, s, t, g, h, u, v int32
	var w, x, y, z, A, B, C, D, E, i, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, c, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch j - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	if l0 == 61 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l0, O)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 0 {
		goto d
	}
j:
	d = 0
c:
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c
	goto j
k:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l0, J)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 0 {
		goto d
	}
	c = 0
	goto b
e:
	c = 0
	goto b
h:
	if l0 != 10 {
		goto k
	}
	goto e
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0&255<<2)+uint32(_consts[136])))
	if g < 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	E = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[136])))
	i = E<<4 | g
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, i, F)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 <= H {
		c = 0
		goto b
	}
	goto d
f:
	e = 2
	k = *(*int32)(unsafe.Add(a, uint32(l0&255<<(uint(e)%32))+uint32(_consts[136])))
	if 0 <= k {
		goto n
	}
	switch l0 - 10 {
	case 0:
		goto e
	default:
	case 3:
		c = 3
		goto b
	}
	f = -1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 61, l)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 0 {
		d = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if 0 <= s {
		c = 0
		goto b
	}
	d = f
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	c = e
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	h = -1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, 61, u)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 0 {
		d = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, y, z)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 <= B {
		i = l0
		goto m
	}
	d = h
	goto c
i:
	c = 1
	goto b
}
func Fn21943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var j, k, t, d, c, a, l, u, n, o, p, v, q, r, g, s int32
	var w, f, h, i, x int32
	j = l2 + l3<<2 - 4
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = k + t&-2
	c = k
	a = l2
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if base.B2i32(uint32(j) <= uint32(a))|base.B2i32(uint32(d) <= uint32(c)) == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != d {
		f = c
		h = g
		i = a
		goto c
	}
	s = 0
	if base.B2i32(g&1 == s)|base.B2i32(uint32(j) <= uint32(a)) == s {
		goto f
	}
	f = d
	h = g
	i = a
c:
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = x - f + h
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = e
	return (i - l2) >> 2
d:
	c = l
	a = a + 4
	goto a
e:
	l = c + 2
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = u | n<<8
	switch n&252 - 216 {
	case 0:
		goto g
	default:
	case 4:
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = o
	goto d
h:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = r
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	c = p
	a = a + 8
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(a))) = o<<10&1047552 | r&1023 + 65536
	c = p
	a = a + 4
	goto a
b:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	goto d
g:
	if uint32(d) <= uint32(l) {
		goto b
	}
	p = c + 4
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	r = v | q<<8
	switch q&252 - 216 {
	case 0:
		goto b
	default:
		goto h
	case 4:
		goto i
	}
f:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = d + 1
	h = w
	i = a + 4
	goto c
}
func Fn21944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var j, k, t, d, c, a, l, u, n, o, p, v, q, r, g, s int32
	var w, f, h, i, x int32
	j = l2 + l3<<2 - 4
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = k + t&-2
	c = k
	a = l2
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if base.B2i32(uint32(j) <= uint32(a))|base.B2i32(uint32(d) <= uint32(c)) == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != d {
		f = c
		h = g
		i = a
		goto c
	}
	s = 0
	if base.B2i32(g&1 == s)|base.B2i32(uint32(j) <= uint32(a)) == s {
		goto f
	}
	f = d
	h = g
	i = a
c:
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = x - f + h
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = e
	return (i - l2) >> 2
d:
	c = l
	a = a + 4
	goto a
e:
	l = c + 2
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	o = u | n<<8
	switch n&252 - 216 {
	case 0:
		goto g
	default:
	case 4:
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = o
	goto d
h:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = r
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	c = p
	a = a + 8
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(a))) = o<<10&1047552 | r&1023 + 65536
	c = p
	a = a + 4
	goto a
b:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	goto d
g:
	if uint32(d) <= uint32(l) {
		goto b
	}
	p = c + 4
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	r = v | q<<8
	switch q&252 - 216 {
	case 0:
		goto b
	default:
		goto h
	case 4:
		goto i
	}
f:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = d + 1
	h = w
	i = a + 4
	goto c
}
func Fn21945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, q, r, i, s, t, g, h, f, d, j, k, u, v, w int32
	var e, l, n, x, y, o, z, A, B, C, D, E, F, G, H int32
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	i = l1 << 1
	m.StepsLeft = c - 1
	s = Fn21896(m, l2, b+12, b+8, i)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	g = l0
	h = l1
	f = i + 2
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if h != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = A
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	g = g + 4
	h = h - 1
	f = f - 2
	goto d
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = C
	m.StepsLeft = c - 1
	Fn22143(m, d, 14021, l2)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	m.StepsLeft = c - 1
	G = Fn21896(m, l2, b+12, b+8, f-4)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	goto c
e:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(d) <= 65535 {
		goto g
	}
	if 1114111 < uint32(d) {
		goto f
	}
	m.StepsLeft = c - 1
	v = Fn21896(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(d)
	l = int32(uint32(d)>>10) + 16320
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(l)
	n = 8
	x = int32(uint32(d)>>(uint(n)%32))&3 | 220
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(x)
	y = int32(uint32(l)>>(uint(n)%32)) | 216
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(y)
	o = e + 4
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	goto c
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = 8
	u = d<<(uint(k)%32) | int32(uint32(d&65280)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(u)
	o = j + 2
	goto h
}
func Fn21951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, e, l, b, f, g, c, h, i, j int32
	if uint32(l0-9400) <= 270 {
		goto a
	}
	if uint32(l0-9964) <= 375 {
		goto b
	}
	j = 0
c:
	return j
a:
	switch l0 - 9408 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if uint32(l0-9541) <= 5 {
		goto f
	}
	if l0 == 9660 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[139]))))
	if 57344 < uint32(b) {
		goto h
	}
	f = b
i:
	if 61440 < uint32(b) {
		goto j
	}
	g = f
k:
	return g
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127479
	return 127482
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127466
	return 127480
f:
	d = l0 << 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[137]))))
	e = 127397
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + e
	l = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[138]))))
	return l + e
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 35
	return 8419
h:
	f = b | 983040
	goto i
j:
	g = b | 65536
	goto k
b:
	if l0 == 10064 {
		goto l
	}
	if uint32(l0-10150) <= 8 {
		goto m
	}
	if l0 != 10288 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 48
	return 8419
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127471
	return 127477
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 - 10101
	return 8419
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[140]))))
	if 57344 < uint32(c) {
		goto p
	}
	h = c
q:
	if 61440 < uint32(c) {
		goto r
	}
	i = h
s:
	j = i
	goto c
n:
	if l0 != 10231 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127482
	return 127480
p:
	h = c | 983040
	goto q
r:
	i = c | 65536
	goto s
}
func Fn22005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var o, p, E, q, e, b, c, r, f, g, s, h, i, t, u, v int32
	var F, w, j, x, y, z, A, B, C, k, D, l, n int32
	o = l2 + l3<<2
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = p + E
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
	C = c
	k = b
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - k + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = d
	return (C - l2) >> 2
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	b = l
	c = c + 4
	goto c
b:
	l = r
	n = D
	goto a
d:
	r = b + 1
	f = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	g = f & 255
	if 0 <= f {
		goto g
	}
	s = -1
	if base.B2i32(g == 128)|base.B2i32(uint32(g-254) < 2) != 0 {
		D = s
		goto b
	}
	h = b + 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 189 < uint32((i-65)&255) {
		goto h
	}
	if uint32(f) < 4294967239 {
		goto i
	}
	if uint32(i) < 161 {
		w = 0
		goto j
	}
	t = 55769312
	u = 188
	v = -37734
k:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(v+(t+u*g+i<<1)))))
	w = F
j:
	j = w & 65535
	if j != 0 {
		goto l
	}
	x = r
m:
	if f == -55 {
		goto n
	}
	y = h
o:
	if j != 0 {
		goto p
	}
	z = -1
q:
	l = y
	n = z
	goto a
g:
	D = g
	goto b
h:
	l = h
	n = s
	goto a
i:
	t = 55742704
	u = 380
	v = -49150
	goto k
l:
	x = h
	goto m
n:
	y = x
	goto o
p:
	z = j
	goto q
e:
	A = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if A < 0 {
		goto r
	}
	B = A & 255
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	C = c + 4
	k = q
	goto f
r:
	B = -1
	goto s
}
func Fn22305(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn3258(m, F, l1, Y, r, 1, l2, r, r)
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
	ac = Fn22293(m, d+20, i, l2)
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
	c = Fn22292(m, i)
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
	aQ = Fn4615(m, c, aP)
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
	Fn4523(m, G, 8762906, G)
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
	Fn4524(m, af, l2, 5)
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
	an = Fn24540(m, l+16, e+16, K)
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
	aM = Fn4612(m, c, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn22294(m, d+20)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	ai = Fn4538(m, e)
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
	aw = *(*int32)(unsafe.Add(a, _consts[141]))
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
	Fn22306(m, c, i)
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
	Fn4700(m, d)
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
	aI = Fn22307(m, i, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn22344(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn22292(m, z)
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
	Y = *(*int32)(unsafe.Add(a, _consts[141]))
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
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
i:
	m.StepsLeft = b - 1
	Fn22306(m, d, z)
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
	at = Fn738(m, l1, as, 2, c, 0)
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
func Fn22547(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn22523(m, i-4168)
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
	Fn4527(m, 8391222, 0)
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
	Fn689(m)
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
	G = Fn24385(m, l, c+4112, 4095)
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
	e = Fn5032(m, d&-8+24)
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
	C = Fn1451(m, l, c+16, h, h, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		m.StepsLeft = b - 1
		F = Fn24385(m, c+16, c+4112, 4095)
		a = m.M
		b = m.StepsLeft
		d = F
		goto f
	}
	n = 0
	m.StepsLeft = b - 1
	Fn24279(m, n, 2, 8394459, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	H = *(*int32)(unsafe.Add(a, _consts[142]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, _consts[19]))
	p = *(*int32)(unsafe.Add(a, _consts[11]))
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
	J = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[47]))))
	K = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.StepsLeft = b - 1
	L = Fn24441(m, J+56375288, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	N = Fn545(m, H, 0, 8523102, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	q = 74433188
	*(*int32)(unsafe.Add(a, _consts[11])) = q
	r = q
	goto k
l:
	s = o
	goto m
h:
	base.MemoryCopy(m, u, t, d)
	goto i
}
func Fn22705(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn728(m, q, 8527722, d+-48)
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
	x = Fn1909(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	n = d + -12
	m.StepsLeft = b - 1
	f = Fn1915(m, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	B = Fn1916(m, f, d+-32, e+A, n)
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
	h = Fn1915(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	J = Fn1916(m, h, d+-32, e+I, g)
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
	Fn1914(m, g, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn22679(m, N, h)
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
	Fn22682(m, k, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, l)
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
	Fn1910(m, P)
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
	U = *(*int32)(unsafe.Add(a, _consts[143]))
	m.StepsLeft = b - 1
	V = Fn545(m, U, 0, 8501245, c)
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
	Fn1910(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22732(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn728(m, x, 8627448, e)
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
	N = Fn22724(m, d, c)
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
	Fn698(m, 1, 8972748, 0)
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
	K = Fn5033(m, J, l)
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
	Fn22733(m, d)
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
	q = Fn5049(m, D, c, 16, 0)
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
	Fn4700(m, n)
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
func Fn22917(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, D, e, q, E, r, F, G, c, g, H, I, s, t, J, u int32
	var v, w, x, K, h, L, N, O, P, Q, y, d, R, z, S, T int32
	var U, V, W, X, Y, Z, aa, ab, A, ac, i, B, j, k, l, f int32
	var C, n, o, ad int32
	p = 0
	D = m.G0
	e = D - 16
	m.G0 = e
	q = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != q {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(G-8)))
	g = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto h
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn708(m, g, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if t != 0 {
		h = t
		goto c
	}
	u = 9
	v = g
	w = s
	x = 4
i:
	m.StepsLeft = b - 1
	Fn691(m, u, w, 0, x, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L == 0 {
		goto j
	}
	O = int32(*(*uint16)(unsafe.Add(a, _consts[144])))
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(O)
	P = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if Q != 0 {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if V == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	m.StepsLeft = b - 1
	A = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if A == -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
g:
	r = 1
	m.StepsLeft = b - 1
	Fn690(m, r, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		u = q
		v = p
		w = p
		x = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	h = I
	goto c
j:
	m.StepsLeft = b - 1
	Fn703(m, 1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = y
	d = *(*int32)(unsafe.Add(a, uint32(c)+92))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	z = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == y {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if T&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4683(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto l
o:
	m.StepsLeft = b - 1
	Fn4422(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
m:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8754682, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
n:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if base.B2i32(i == 0)|base.B2i32(i != B) != 0 {
		n = i
		o = B
		goto e
	}
	j = c + 33
	k = 8971403
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if f == 0 {
		n = f
		o = l
		goto e
	}
	C = 1
	if f == l {
		j = j + C
		k = k + C
		goto p
	}
	n = f
	o = l
e:
	if n-o != 0 {
		goto q
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	m.StepsLeft = b - 1
	Fn22900(m, c, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn23107(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c, X, Y, Z, x, aa, ab, f, k, ac, y, ad, ae, af, ag int32
	var ah, z, ai, aj, A, d, B, ak, al, l, n, am, C, o, D, g int32
	var h, an, E, ao, ap, F, p, G, q, r, H, I, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, J, e, K, aA, aB, s, t, aC, L, u int32
	var N, i, j, aD, O, aE, aF, P, v, Q, w, R, S, aG, T, U int32
	var aH, aI, aJ, aK, V, aL, aM, aN, aO, aP int32
	_, _, _, _, _, _, _ = ad, ai, ak, ax, aA, aJ, aM
	W = m.G0
	c = W - 48
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 40
	m.StepsLeft = b - 1
	Y = Fn728(m, X, 8861128, c+32)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	f = x - ab
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto j
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if af != 1 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+236)))
	if ag&128 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[147]))
	z = 0
	m.StepsLeft = b - 1
	ai = Fn545(m, ah, z, 8399285, z)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	ac = *(*int32)(unsafe.Add(a, _consts[147]))
	y = 0
	m.StepsLeft = b - 1
	ad = Fn545(m, ac, y, 8461540, y)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
c:
	A = k + 36
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B == 0 {
		goto k
	}
	l = B
l:
	n = *(*int32)(unsafe.Add(a, uint32(A)+16))
	am = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(n+(am|l)<<2)))
	if C == -1 {
		goto d
	}
	o = C + n
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if D == d {
		q = o
		goto e
	}
	g = o
	h = D
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(an != l) != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E != ao {
		goto f
	}
	m.StepsLeft = b - 1
	ap = Fn24540(m, h+16, d+16, E)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		q = g
		goto e
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == -1 {
		goto d
	}
	p = F + n
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if G != d {
		g = p
		h = G
		goto m
	}
	q = p
e:
	r = q
n:
	if r == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H)+106)))
	if I&4 != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+237)))
	if ar&1 != 0 {
		goto o
	}
	T = H
	U = I
p:
	aH = U&65529 | 4
	*(*uint16)(unsafe.Add(a, uint32(T)+106)) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	aJ = Fn23171(m, aI, c+44)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if V == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	aL = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	aM = Fn545(m, aL, 0, 8527702, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4984(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	ak = Fn4538(m, d)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = al
	goto l
d:
	r = 0
	goto n
o:
	m.StepsLeft = b - 1
	as = Fn23004(m, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == -1 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	J = az + 36
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if K == 0 {
		goto r
	}
	s = K
s:
	t = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = *(*int32)(unsafe.Add(a, uint32(t+(aC|s)<<2)))
	if L == -1 {
		goto g
	}
	u = L + t
	N = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if N == e {
		w = u
		goto h
	}
	i = u
	j = N
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(aD != s) != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if O != aE {
		goto i
	}
	m.StepsLeft = b - 1
	aF = Fn24540(m, j+16, e+16, O)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		w = i
		goto h
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if P == -1 {
		goto g
	}
	v = P + t
	Q = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if Q != e {
		i = v
		j = Q
		goto t
	}
	w = v
h:
	R = w
u:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(S)+106)))
	T = S
	U = aG
	goto p
q:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
	aw = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	ax = Fn545(m, aw, 0, 8673753, c+16)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	aA = Fn4538(m, e)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = aB
	goto s
g:
	R = 0
	goto u
}
func Fn23108(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, t, u, v, i, w, x, g, j, y, k, z, A, e, B int32
	var C, D, l, E, F, G, n, H, I, f, J, h, K, o, p, L int32
	var N, O, P, Q, R, q, S, T, U, V, W, r, X, Y, Z, aa int32
	var ab int32
	var s, ac, ad int64
	_, _, _, _, _, _, _ = z, E, J, L, Q, V, Y
	d = m.G0
	c = d + -64
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d + -8
	m.StepsLeft = b - 1
	u = Fn728(m, t, 8861128, d+-16)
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
	g = i - x
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+56))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	C = Fn22997(m, e+16, B)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	n = 16
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = m.G0
	f = I - n
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	s = 1000000000
	m.StepsLeft = b - 1
	J = Fn24361(m, 0, s, f+8)
	a = m.M
	b = m.StepsLeft
	ac = *(*int64)(unsafe.Add(a, uint32(f)+8))
	ad = base.I64_div_u_s(ac, s)
	m.G0 = f + 16
	m.StepsLeft = b - 1
	h = Fn23010(m, G, e+n, H, 8810693, 2, d+-4, base.I32_wrap_i64(ad))
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if q != S {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn23169(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	V = Fn23171(m, U, d+-4)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	X = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	Y = Fn545(m, X, 0, 8527702, d+-32)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn4984(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	y = *(*int32)(unsafe.Add(a, _consts[147]))
	k = 0
	m.StepsLeft = b - 1
	z = Fn545(m, y, k, 8461540, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	D = *(*int32)(unsafe.Add(a, _consts[147]))
	l = 0
	m.StepsLeft = b - 1
	E = Fn545(m, D, l, 8395102, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
e:
	o = *(*int32)(unsafe.Add(a, _consts[147]))
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if p != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Q = Fn545(m, o, 0, 8765927, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	L = Fn545(m, o, 0, 8524878, d+-48)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn4984(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	goto g
}
func Fn23382(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn737(m, l1, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	x = 57623828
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
	S = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	T = Fn545(m, S, 0, 8472306, c)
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
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	if f != 0 {
		goto e
	}
f:
	g = 0
	m.StepsLeft = b - 1
	Fn4523(m, g, 8462118, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = *(*int32)(unsafe.Add(a, _consts[149]))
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
	Fn3258(m, e, n, L, o, j, k, l, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[10]))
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
	E = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	F = Fn545(m, E, 0, 8839593, c+16)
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
	Fn4700(m, l1)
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
func Fn23434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if D == 2737 {
		h = j
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = *(*int32)(unsafe.Add(a, _consts[151]))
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
	I = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	J = Fn545(m, I, 0, 8839421, e+-48)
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
	p = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	q = Fn545(m, p, 0, 8838187, c)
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
	u = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	v = Fn545(m, u, 0, 8838095, e+-16)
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
	z = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	A = Fn545(m, z, 0, 8837789, e+-32)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn23515(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, g, k, u, v, l, w, x, h, y, z, f int32
	var i, A, j, B, n, d, e, C, o, D, E, p, F, G, H, I int32
	_ = H
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if g == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = int32(uint32(x) >> 8)
	if h == 8388607 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[152]))
	z = *(*int32)(unsafe.Add(a, _consts[153]))
	f = z
	i = y * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	G = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	H = Fn545(m, G, 0, 8838618, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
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
	s = m.ExcPending
	if s == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	if k != 0 {
		goto i
	}
j:
	l = 0
	m.StepsLeft = b - 1
	Fn4523(m, l, 8462118, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
i:
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	v = *(*int32)(unsafe.Add(a, _consts[149]))
	if u == v {
		goto a
	}
	goto j
f:
	if l2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if A == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if B != h {
		goto c
	}
	if l2 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn23238(m, l1, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
c:
	p = 24
	f = f + p
	i = i - p
	goto g
k:
	n = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	d = Fn24553(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5032(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(D)
	goto a
l:
	base.MemoryCopy(m, o, n, d)
	goto m
}
func Fn23538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, n, e, D, o, p, E, g, F, h, G, j, H, I, q int32
	var r, J, K, d, k, s, L, l, t, u, v, w, x, N, O, P int32
	var Q, R, y, S, i, T, U, z, V, W, A, X, Y, f int32
	var B, Z int64
	_ = Z
	C = m.G0
	c = C - 160
	m.G0 = c
	n = c + 16
	base.MemoryFill(m, n, int32(0), int32(144))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn23539(m, e, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = -1
	p = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if p < 0 {
		f = o
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn24349(m, p, n)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		f = o
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(c)+64))
	g = base.I32_wrap_i64(B)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	if B == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn5032(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	j = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	Z = Fn24357(m, H, 0, j)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = 16
	J = *(*int32)(unsafe.Add(a, uint32(q)+12))
	K = m.G0
	d = K - r
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q + r
	m.StepsLeft = b - 1
	k = Fn24363(m, I, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = L
f:
	m.G0 = d + 16
	if g != l {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(A+X)+16)) = uint8(Y)
	f = j
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
d:
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	f = 0
	goto b
e:
	if k == 76 {
		goto h
	}
	s = k
i:
	*(*int32)(unsafe.Add(a, _consts[19])) = s
	l = -1
	goto f
h:
	s = 8
	goto i
g:
	if l == -1 {
		goto j
	}
	y = 0
	m.StepsLeft = b - 1
	Fn24279(m, y, 2, 8758436, y)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	z = U - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4984(m, i)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	f = -1
	goto b
j:
	t = *(*int32)(unsafe.Add(a, _consts[19]))
	u = *(*int32)(unsafe.Add(a, _consts[11]))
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
	N = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[47]))))
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	P = Fn24441(m, N+56375288, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8991008, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto k
l:
	v = 74433188
	*(*int32)(unsafe.Add(a, _consts[11])) = v
	w = v
	goto m
n:
	x = t
	goto o
}
func Fn23603(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, n, f, o, p, q, r, s, t, c, u, v int32
	var w, x, e, y, z, A, B, C, g, D, E, F, h, G int32
	var H, I int64
	_ = z
	i = m.G0
	d = i - 16
	m.G0 = d
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 11
	m.StepsLeft = b - 1
	l = Fn728(m, k, 9026307, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if f != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[155]))
	if o != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23580(m, 2, 8664635)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	if f != 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	if r&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn23578(m, 8441772)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	t = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	if f != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(v)
	H = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	I = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I
	w = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e = Fn4719(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn335(m, c, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	g = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	h = F - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4984(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23697(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, B, j, C, D, E, d, F, G, H, k, I int32
	var l, n, e, J, o, f, K, h, p, i, q, L, N, O, P, r int32
	var Q, R, s, S, t, u, T, v, U, V, g, W, X, Y, Z, aa int32
	var w, ab int32
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	A = Fn728(m, z, 9027477, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto f
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn6232(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if H == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch l - 9 {
	case 0, 4:
		goto j
	default:
		h = d
		p = l
	}
k:
	if p != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto l
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if L == 2 {
		goto m
	}
d:
	s = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = s
	u = S
o:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(v)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	g = Fn23658(m, u, t)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(v-V)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	Fn6235(m, g, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6233(m, g, h, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 72
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	C = Fn733(m, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn697(m, 1, 8719859, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	k = 0
	m.StepsLeft = b - 1
	Fn24279(m, k, 2, 8444037, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
c:
	w = 0
	m.StepsLeft = b - 1
	Fn24279(m, w, 2, 8431699, w)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
j:
	if d == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == 0 {
		goto e
	}
	e = n
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if J == 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o != 0 {
		e = o
		goto p
	}
e:
	f = 0
r:
	if f == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = f
	p = K
	goto k
q:
	f = e
	goto r
l:
	q = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	t = 0
	u = q
	goto o
m:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+304))
	m.StepsLeft = b - 1
	P = Fn4556(m, i+44, O)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+12))
	R = *(*int32)(unsafe.Add(a, _consts[160]))
	if Q != R {
		s = r
		goto n
	}
	goto d
	goto d
}
func Fn24347(m *base.Module, l0 int32, l1 int64, l2 int32) {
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
func Fn24483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, f, g, h, n, o, p, C, q, r, s, i, j, t, u, v int32
	var w, d, x, y, k, e, z, A, l, B int32
	if l3 != 0 {
		goto d
	}
	c = 74433568
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == 0 {
		goto f
	}
	if l2 == 0 {
		l = -2
		goto b
	}
	if f != 0 {
		goto g
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = base.I32_extend8_s(g)
	if 0 <= h {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	if n != 0 {
		goto i
	}
	o = 74433188
	*(*int32)(unsafe.Add(a, _consts[11])) = o
	p = o
j:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C == 0 {
		goto k
	}
	q = g - 194
	if 50 < uint32(q) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[161])))
	s = l2 - 1
	if s == 0 {
		B = r
		goto c
	}
	i = l1 + 1
	j = r
	t = s
l:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(uint32(u) >> 3)
	if 7 < uint32(v-16|(j>>26+v)) {
		goto a
	}
	w = 1
	d = t - w
	x = j
	y = u
	k = i + w
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = y&255 - 128 | x<<6
	if 0 <= e {
		goto n
	}
	if d == 0 {
		B = e
		goto c
	}
	z = 1
	A = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if A < -64 {
		d = d - z
		x = e
		y = A
		k = k + z
		goto m
	}
a:
	*(*int32)(unsafe.Add(a, _consts[19])) = 25
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	l = -1
b:
	m.StepsLeft = b
	return l
d:
	c = l3
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b
	return -2
f:
	if f != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	i = l1
	j = f
	t = l2
	goto l
h:
	if l0 != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return base.B2i32(h != 0)
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto p
i:
	p = n
	goto j
k:
	if l0 == 0 {
		l = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h & 57343
	m.StepsLeft = b
	return 1
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if l0 != 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return l2 - d
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto r
}
func Fn24547(m *base.Module, l0 int32, l1 int32) int32 {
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
