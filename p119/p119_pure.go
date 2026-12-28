package p119

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p113"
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
	F = 8703944
	m.StepsLeft = b - 1
	q = Fn26286(m, F)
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
	E = 8722084
	m.StepsLeft = b - 1
	p = Fn26286(m, E)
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
	Fn26300(m, r)
	a = m.M
	b = m.StepsLeft
	H = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	w = 0
	goto u
v:
	m.StepsLeft = b - 1
	Fn26300(m, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto w
}
func Fn561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, f, p, q, r, s, t, u, v, w, d, e, x int32
	var i, y, z, A, B, g, C, h, D, j, E, F, G, H, I int32
	var k, J int64
	_ = H
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[0])))
	if n != 36 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[1])))
	if k <= 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[2])))
	m.StepsLeft = b - 1
	f = Fn597(m, o, base.I32_wrap_i64(k))
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q)+128)))
	if r != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9678(m, l2+81952, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t == 21 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto h
	}
i:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = e
j:
	m.StepsLeft = b - 1
	Fn9526(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A)+128)))
	if B != 1 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	H = Fn11485(m, G, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	v = Fn680(m, c, f, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	goto g
h:
	base.MemoryCopy(m, i, f, d)
	goto i
k:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C != 10 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if j&65280 != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn12036(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
l:
	J = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
m:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	goto n
}
func Fn568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, f, d, h, j, r, s, g, t, u, v, k, w, x, y int32
	var z, c, A, B, l, C, i, D, n, E, o, F, G, H, I int32
	var p, J int64
	_ = H
	q = m.G0
	e = q - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[2])))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(j)+96))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = r
	s = *(*int32)(unsafe.Add(a, uint32(j)+104))
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = s
	g = d + 8
	t = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[0])))
	if t != 42 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[1])))
	if p == -1 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = J
	m.StepsLeft = b - 1
	u = Fn527(m, h, g, p, e+8)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if u != -1 {
		goto d
	}
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k - 1
	if k == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9678(m, g, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	goto b
d:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y)+128)))
	if z != 1 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
	G = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	H = Fn11485(m, G, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if A != 10 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if n&65280 == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	goto a
f:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if l&65280 == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
	goto a
}
func Fn1398(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t, e, u, i, v, j, h, w, x, k, l, y, n, o, p int32
	var q, z, r, d, A, B, f, C, D, c, E, F, G, H, I, J int32
	var K, L, s, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z int64
	_ = Q
	g = 0
	t = m.G0
	e = t - 16
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 2 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 6 {
		goto f
	}
	k = 2
	m.StepsLeft = b - 1
	l = Fn9631(m, h, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		r = l
		goto c
	}
	n = h
	o = 4
	p = k
	q = 9
g:
	m.StepsLeft = b - 1
	Fn9614(m, q, p, 0, o, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	d = j - 83312
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A)+128)))
	*(*uint16)(unsafe.Add(a, uint32(j-83304))) = uint16(base.B2i32(B != 1))
	m.StepsLeft = b - 1
	f = Fn1327(m, d, l0+48)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f < 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	c = Fn1405(m, D, 8881698, 4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1408(m, c, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(f)
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G)+128)))
	m.StepsLeft = b - 1
	Fn1424(m, c)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn1424(m, c)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if H == 1 {
		goto i
	}
	s = 36
j:
	m.StepsLeft = b - 1
	N = Fn488(m, d, f, I, J+(K-L), s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T)+128)))
	if U != 1 {
		goto l
	}
	Z = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(e))) = Z
	m.StepsLeft = b - 1
	Fn1110(m, d, f, 843, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn595(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	i = 2
	m.StepsLeft = b - 1
	Fn9613(m, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		n = g
		o = g
		p = g
		q = 1
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	r = x
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	s = 43
	goto j
k:
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Q = Fn10158(m, P, 8733215, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn595(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	Y = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Y
	m.StepsLeft = b - 1
	Fn515(m, l0, l1, d, e+8)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, c, k, l, y, h, z, A, n, o, B, e, i, C, D int32
	var p, E, F, q, r, s, t, u, v, w, x, G, g, H, I, J int32
	var K, L, N, O, P, f int32
	j = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	k = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto e
	}
	h = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	n = 1
	m.StepsLeft = b - 1
	o = Fn9631(m, h, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto d
	}
	q = h
	r = n
	s = 4
g:
	t = s
	u = 9
	v = q
	w = r
h:
	x = 0
	m.StepsLeft = b - 1
	Fn9614(m, u, w, x, t, v)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = x
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return f
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l1 == 0 {
		goto i
	}
	if g == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	m.StepsLeft = b - 1
	O = Fn1419(m, l2, 8842750, 8637947, d+-16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = O
	goto b
e:
	m.StepsLeft = b - 1
	Fn9613(m, 1, 2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		t = 0
		u = k
		v = j
		w = j
		goto h
	}
a:
	m.StepsLeft = b
	return 0
d:
	if l == 1 {
		goto c
	}
	i = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 4 {
		goto k
	}
	p = 2
	m.StepsLeft = b - 1
	E = Fn9638(m, i, d+-4, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	q = i
	r = p
	s = 0
	goto g
f:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	e = A
	goto d
k:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
	goto c
i:
	if g == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	J = Fn1419(m, l2, 8842743, 8637947, d+-48)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = J
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	H = Fn1419(m, l2, 8878171, 8895555, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	m.StepsLeft = b - 1
	L = Fn1419(m, l2, 8878176, 8895555, d+-32)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
	goto b
}
func Fn1584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, I, c, n, J, e, K, L, o, p, N, q, f, O, P, r int32
	var s, Q, t, g, R, S, u, v, T, w, h, x, U, V, W, X int32
	var d, Y, Z, aa, ab, ac, y, ad, ae, z, af, i, j, A, B, C int32
	var D, E, F, G, H, ag, k int32
	_ = Z
	l = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = -1
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(n-5) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if K == 6 {
		goto f
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn9631(m, e, o)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p == 0 {
		i = e
		j = o
		goto b
	}
	q = p
g:
	f = l0 - -64
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if O == 6 {
		goto h
	}
	r = 2
	m.StepsLeft = a - 1
	s = Fn9631(m, f, r)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s == 0 {
		i = f
		j = r
		goto b
	}
	t = s
i:
	g = l0 + 80
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if R == 6 {
		goto j
	}
	u = 3
	m.StepsLeft = a - 1
	v = Fn9631(m, g, u)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if v == 0 {
		i = g
		j = u
		goto b
	}
	w = v
k:
	if n == 3 {
		goto c
	}
	h = l0 + 96
	x = 4
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if U == x {
		goto l
	}
	m.StepsLeft = a - 1
	W = Fn9638(m, h, c+12, 4)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto c
	}
	A = h
	B = x
	C = 0
m:
	D = C
	E = A
	F = B
	G = 9
n:
	H = 0
	m.StepsLeft = a - 1
	Fn9614(m, G, F, H, D, E)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = H
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return k
e:
	m.StepsLeft = a - 1
	Fn9613(m, 3, 4)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		D = 0
		E = l
		F = l
		G = 1
		goto n
	}
a:
	m.StepsLeft = a
	return 0
b:
	A = i
	B = j
	C = 4
	goto m
f:
	L = *(*int32)(unsafe.Add(b, uint32(e)))
	q = L
	goto g
h:
	P = *(*int32)(unsafe.Add(b, uint32(f)))
	t = P
	goto i
j:
	S = *(*int32)(unsafe.Add(b, uint32(g)))
	w = S
	goto k
c:
	m.StepsLeft = a - 1
	d = Fn1405(m, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Z = Fn1413(m, d, q)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1408(m, d, t)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1408(m, d, w)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if y < 0 {
		k = d
		goto d
	}
	if l4 != 0 {
		goto o
	}
	z = y
p:
	m.StepsLeft = a - 1
	Fn1409(m, d, z)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = d
	goto d
l:
	V = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = V
	goto c
o:
	m.StepsLeft = a - 1
	Fn1406(m, d, 8849384, 5)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+12))
	z = ae
	goto p
}
func Fn1598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, J, d, g, s, h, K, i, L, N, t, u, O, v, j, P int32
	var Q, w, x, R, y, k, S, T, z, U, V, A, B, C, l, D int32
	var E, F, W, X, e, c, Y, Z, aa, ab, ac, ad, ae, G, H, n int32
	var o, p, q, I, af, r int32
	_ = Z
	f = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	s = 3
	if l4 != 0 {
		goto g
	}
	h = s
h:
	if base.B2i32(uint32(s) <= uint32(g))&base.B2i32(uint32(g) <= uint32(h)) == 0 {
		goto i
	}
	i = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if L == 6 {
		goto j
	}
	t = 1
	m.StepsLeft = a - 1
	u = Fn9631(m, i, t)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u == 0 {
		G = i
		H = t
		goto c
	}
	v = u
k:
	j = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if P == 6 {
		goto l
	}
	w = 2
	m.StepsLeft = a - 1
	x = Fn9631(m, j, w)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x == 0 {
		G = j
		H = w
		goto c
	}
	y = x
m:
	k = l0 + 80
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if S == 4 {
		goto n
	}
	z = 3
	m.StepsLeft = a - 1
	U = Fn9638(m, k, d+12, z)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto d
	}
	A = k
	B = z
	C = 9
o:
	n = A
	o = C
	p = B
	q = 0
e:
	I = 0
	m.StepsLeft = a - 1
	Fn9614(m, o, p, I, q, n)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = I
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return r
c:
	n = G
	o = 9
	p = H
	q = 4
	goto e
d:
	if base.B2i32(l4 == 0)|base.B2i32(g == 3) != 0 {
		e = f
		goto b
	}
	l = l0 + 96
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if D != 6 {
		goto p
	}
	X = *(*int32)(unsafe.Add(b, uint32(l)))
	e = X
b:
	m.StepsLeft = a - 1
	c = Fn1405(m, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Z = Fn1413(m, c, v)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1408(m, c, y)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn1409(m, c, ac)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if e == 0 {
		r = c
		goto f
	}
	m.StepsLeft = a - 1
	Fn1408(m, c, e)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = c
	goto f
g:
	h = 4
	goto h
i:
	m.StepsLeft = a - 1
	Fn9613(m, 3, h)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		A = 0
		B = f
		C = 1
		goto o
	}
a:
	m.StepsLeft = a
	return 0
j:
	N = *(*int32)(unsafe.Add(b, uint32(i)))
	v = N
	goto k
l:
	Q = *(*int32)(unsafe.Add(b, uint32(j)))
	y = Q
	goto m
n:
	T = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = T
	goto d
p:
	if D == 1 {
		e = f
		goto b
	}
	E = 4
	m.StepsLeft = a - 1
	F = Fn9631(m, l, E)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if F != 0 {
		e = F
		goto b
	}
	n = l
	o = 9
	p = E
	q = 5
	goto e
}
func Fn1704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, G, r, H, e, k, f, s, t, l, u, v, I, w int32
	var J, x, K, n, g, y, z, o, A, B, C, p, D, h, i, q int32
	var E, L, F, N int32
	j = 0
	c = l0 + 6284
	base.MemoryFill(m, c, j, int32(1024))
	if 32768 <= uint32(l2) {
		d = j
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(d) {
				break
			}
			G = int32(*(*uint8)(unsafe.Add(b, uint32(l1+d))))
			r = c + G<<2
			H = *(*int32)(unsafe.Add(b, uint32(r)))
			*(*int32)(unsafe.Add(b, uint32(r))) = H + 1
			d = d + 29
			continue
			break
		}
		K = base.I32_div_u_s(l2+28, int32(29))
		n = K
		g = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if g == 1024 {
				p = n
				break
			}
			y = g + c
			z = 11
			o = *(*int32)(unsafe.Add(b, uint32(y)))
			if uint32(z) <= uint32(o) {
				A = z
			} else {
				A = o
			}
			B = 1
			C = A<<(uint(B)%32) | B
			*(*int32)(unsafe.Add(b, uint32(y))) = C + o
			n = n + C
			g = g + 4
			continue
			break
		}
	} else {
		e = j
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if l2 == e {
				break
			}
			I = int32(*(*uint8)(unsafe.Add(b, uint32(l1+e))))
			w = c + I<<2
			J = *(*int32)(unsafe.Add(b, uint32(w)))
			x = 1
			*(*int32)(unsafe.Add(b, uint32(w))) = J + x
			e = e + x
			continue
			break
		}
		k = l2
		f = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if f == 1024 {
				p = k
				break
			}
			s = f + c
			t = 11
			l = *(*int32)(unsafe.Add(b, uint32(s)))
			if uint32(t) <= uint32(l) {
				u = t
			} else {
				u = l
			}
			v = u << 1
			*(*int32)(unsafe.Add(b, uint32(s))) = v + l
			k = k + v
			f = f + 4
			continue
			break
		}
	}
	m.StepsLeft = a - 1
	Fn1675(m, l0+2180, c, p, 8, l3, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	D = 0
	h = D
	i = D
	q = c
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if i != 256 {
			E = *(*int32)(unsafe.Add(b, uint32(q)))
			if E != 0 {
				L = int32(*(*uint8)(unsafe.Add(b, uint32(l3+i))))
				F = E*L + h
			} else {
				F = h
			}
			h = F
			i = i + 1
			q = q + 4
			continue
		}
		break
		break
	}
	N = base.I32_div_u_s(h*125, p)
	m.StepsLeft = a
	return N
}
func Fn1873(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, f, g, z, j, A, h, B, C, n, o, D, p, E, e int32
	var F, G, H, k, i, I, q, J, r, K, L, s, t, u, N, O int32
	var P, Q, l, v, R, S, w, T, x, U, V, W, c int32
	_ = P
	d = 0
	y = m.G0
	f = y - 16
	m.G0 = f
	m.StepsLeft = b - 1
	g = Fn11433(m, l1, 8689899, 4)
	a = m.M
	b = m.StepsLeft
	if g == d {
		c = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if z != 6 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn11433(m, l1, 8701295, 13)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		c = d
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if A != 4 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn11433(m, l1, 8709179, 8)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		c = d
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if B != 6 {
		c = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	switch C - 1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		c = d
	}
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
d:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if s != 0 {
		goto e
	}
	t = 10714564
f:
	m.StepsLeft = b - 1
	u = Fn1835(m, L+16, t)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if u == 0 {
		c = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	P = Fn9660(m, f, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	v = 16
	*(*int32)(unsafe.Add(a, uint32(l-v))) = u
	*(*int32)(unsafe.Add(a, uint32(l-20))) = 3
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l-24))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = 0
	m.StepsLeft = b - 1
	U = Fn1857(m, S, w+v, T, x, f, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn12036(m, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	c = U
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 16
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	e = Fn12010(m, n+o, D, 9062011, 1, p+o, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = 0
	m.StepsLeft = b - 1
	i = Fn1857(m, G, e+16, H, k, k, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		c = i
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		c = i
		goto a
	}
	if q&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9526(m, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		c = i
		goto a
	}
b:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn26300(m, e)
	a = m.M
	b = m.StepsLeft
	c = i
	goto a
e:
	t = s
	goto f
}
func Fn1876(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn1837(m, 8421680, 13, s, 1)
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
	v = Fn11476(m, l1, 8689899, 4, c)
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
	z = Fn11476(m, l1, 8701295, 13, c)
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
	J = Fn11476(m, l1, 8709179, 8, c)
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
	f = Fn26286(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn9574(m, f&-8+24)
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
	F = Fn1878(m, L)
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
	d = Fn26286(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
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
func Fn1910(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn9638(m, h, c+12, l)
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
	D = Fn9638(m, i, c+8, n)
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
	H = Fn9638(m, j, c+4, o)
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
	L = Fn9638(m, k, c, p)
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
	Fn9614(m, s, r, t, t, q)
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
	u = Fn1799(m, P)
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
	Fn1909(m, c+16, R, S, T, U)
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
	Fn9613(m, 2, 4)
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
func Fn2070(m *base.Module, l0 int32, l1 int64) int64 {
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
	t = c*48 + 10714592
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
func Fn2360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[8]))))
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
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[8]))))
	m.StepsLeft = b - 1
	u = Fn2368(m, D+ca, 0)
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
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[8]))))
	m.StepsLeft = b - 1
	s = Fn2368(m, C+bR, 0)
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
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[8]))))
	m.StepsLeft = b - 1
	q = Fn2368(m, B+bv, 0)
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
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[8]))))
	m.StepsLeft = b - 1
	o = Fn2368(m, A+bc, 0)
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
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[8]))))
	m.StepsLeft = b - 1
	l = Fn2368(m, z+aR, 0)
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
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[8]))))
	c = c + aP
	goto m
s:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[8]))))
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
	a1 = Fn2360(m, l, l1, l2, l3+1, l4)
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
	a0 = Fn2360(m, l, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto l
	}
	d = k
	goto f
ak:
	m.StepsLeft = b - 1
	aW = Fn2360(m, l, l1, l2, l3, 1)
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
	aV = Fn2360(m, l, R|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto l
	}
	d = k
	goto f
am:
	m.StepsLeft = b - 1
	aS = Fn2360(m, l, l1, l2, l3, l4)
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
	bm = Fn2360(m, o, v, l2, l3+1, l4)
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
	bl = Fn2360(m, o, v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto k
	}
	e = n
	goto e
ac:
	m.StepsLeft = b - 1
	bh = Fn2360(m, o, v, l2, l3, 1)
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
	bg = Fn2360(m, o, ab|v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto k
	}
	e = n
	goto e
ae:
	m.StepsLeft = b - 1
	bd = Fn2360(m, o, v, l2, l3, l4)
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
	bF = Fn2360(m, q, l1, l2, l3+w, w)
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
	bE = Fn2360(m, q, l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		goto j
	}
	f = p
	goto d
S:
	m.StepsLeft = b - 1
	bA = Fn2360(m, q, l1, l2, l3, 1)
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
	bz = Fn2360(m, q, ai|l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto j
	}
	f = p
	goto d
U:
	m.StepsLeft = b - 1
	bw = Fn2360(m, q, l1, l2, l3, w)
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
	b1 = Fn2360(m, s, l1, l2, l3+1, l4)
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
	b0 = Fn2360(m, s, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		goto i
	}
	g = r
	goto c
K:
	m.StepsLeft = b - 1
	bW = Fn2360(m, s, l1, l2, l3, 1)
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
	bV = Fn2360(m, s, ap|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		goto i
	}
	g = r
	goto c
M:
	m.StepsLeft = b - 1
	bS = Fn2360(m, s, l1, l2, l3, l4)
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
	ck = Fn2360(m, u, l1, l2, l3+2, l4)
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
	cj = Fn2360(m, u, l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto h
	}
	h = t
	goto b
C:
	m.StepsLeft = b - 1
	cf = Fn2360(m, u, l1, l2, x, 1)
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
	ce = Fn2360(m, u, aw|l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		goto h
	}
	h = t
	goto b
E:
	m.StepsLeft = b - 1
	cb = Fn2360(m, u, l1, l2, x, l4)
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
func Fn2906(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9651(m, o, 8534214, d+-48)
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
	g = Fn2907(m, j, u, w, x, y, d+-17)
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
	e = Fn26286(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn9574(m, e&-8+24)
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
	F = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn12111(m, 0, 8860104, c)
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
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto b
e:
	base.MemoryCopy(m, n, g, e)
	goto f
}
func Fn2944(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, y, f, l, z, n, A, g, B, C, o, p, D, q, r, s int32
	var t, E, h, u, c, v, F, G, H, w, I, d, i, J, K, L int32
	var N, O, P, Q, R, j, S, T, e, U, V, x, W int32
	_ = P
	k = 0
	y = m.G0
	f = y - 16
	m.G0 = f
	l = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != l {
		goto e
	}
	g = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto f
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn9631(m, g, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p != 0 {
		h = p
		goto c
	}
	q = g
	r = 9
	s = o
	t = 4
g:
	m.StepsLeft = b - 1
	Fn9614(m, r, s, 0, t, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = u - 16
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if l2 != 0 {
		goto i
	}
	T = m.G0
	e = T - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b - 1
	U = Fn2872(m, w, c, h, 1799, e+12)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
k:
	m.G0 = e + 16
	goto b
e:
	n = 1
	m.StepsLeft = b - 1
	Fn9613(m, n, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		q = k
		r = l
		s = k
		t = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	h = C
	goto c
h:
	F = *(*int32)(unsafe.Add(a, uint32(u)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8860104, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
i:
	I = m.G0
	d = I - 16
	m.G0 = d
	m.StepsLeft = b - 1
	i = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	m.StepsLeft = b - 1
	K = Fn2872(m, w, c, h, 1800, d+8)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	P = Fn9660(m, l1, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(R-16)))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+42)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = 10866464
m:
	m.G0 = d + 16
	goto b
l:
	m.StepsLeft = b - 1
	Fn11499(m, i)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn3183(m, x, l1, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto k
j:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x != 0 {
		goto n
	}
	goto d
	goto d
}
func Fn2981(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12473(m, d, g+16, L)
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
	Fn2686(m, 11, 1)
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
	k = 75663124
	goto j
k:
	if f == 1 {
		goto c
	}
	if f != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2713(m, l0, d)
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
	Fn3243(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = *(*int32)(unsafe.Add(a, _consts[12]))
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
	I = Fn12445(m, d, r)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	Fn3243(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 24100944
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	o = g + 16
	if o == n {
		goto f
	}
	m.StepsLeft = b - 1
	p = Fn12618(m, o, z)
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
	Fn12408(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	goto o
f:
	E = *(*int32)(unsafe.Add(a, _consts[13]))
	if E == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	if F == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[14]))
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
func Fn3023(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, R, d, v, S, w, T, x, e, c, U, V, f, W, y, z int32
	var k, l, A, B, X, Y, C, g, D, h, E, Z, n, F, aa, o int32
	var p, q, r, s, ab, t, G, H, ac, ad, ae, I, J, af, ag, ah int32
	var K, L, ai, N, O, aj, P, i, ak, Q, al, u, am, an int32
	j = 0
	R = m.G0
	d = R - 32
	m.G0 = d
	v = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != v {
		goto g
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[15]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 8 {
		goto h
	}
	n = c
i:
	F = 1
	if n == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = F
	p = 3
	q = e
	r = aa + 16
	s = 0
e:
	m.StepsLeft = b - 1
	Fn9614(m, p, o, r, s, q)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = t - 16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(I-16)))
	if J == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(H)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = 1
	O = base.I32_rotl(ai-N, int32(31))
	if (base.B2i32(6 < uint32(O))|int32(base.Ui32(int32(14))>>(uint(O)%32)))&N != 0 {
		goto m
	}
	P = t - 12
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	if i == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = ak + 1
	if Q == 0 {
		u = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	u = al
f:
	m.StepsLeft = b - 1
	Fn2970(m, u, K, L)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3183(m, K, l1, G)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
g:
	w = 1
	m.StepsLeft = b - 1
	Fn9613(m, w, w)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		x = 0
		o = x
		p = v
		q = j
		r = j
		s = x
		goto e
	}
a:
	m.StepsLeft = b
	return
h:
	if c == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if f == c {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if W&1 != 0 {
		goto o
	}
	C = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(g == c)
	if g == c {
		h = D
		goto d
	}
	if g != 0 {
		C = g
		goto p
	}
	h = D
d:
	E = h
q:
	if E != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
	n = Z
	goto i
o:
	y = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if y == 0 {
		goto r
	}
	z = y + 1
	k = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = z - 1
	A = 0
	B = base.B2i32(l != A)
	if l == A {
		h = B
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+288))
	Y = *(*int32)(unsafe.Add(a, uint32(X+k)))
	if Y != c {
		z = l
		k = k + 4
		goto s
	}
	h = B
	goto d
r:
	E = 0
	goto q
j:
	o = F
	p = 9
	q = e
	r = j
	s = 18
	goto e
k:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8860104, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
l:
	af = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8860104, d+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn2686(m, 3, 1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
n:
	u = 0
	goto f
}
func Fn3190(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn11750(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn11465(m, r)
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
	*(*uint8)(unsafe.Add(a, _consts[16])) = uint8(u)
	m.StepsLeft = b - 1
	c = Fn9551(m)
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
	Q = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(c)+30)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	S = *(*int64)(unsafe.Add(a, _consts[19]))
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
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = 0
	*(*uint8)(unsafe.Add(a, _consts[16])) = uint8(P)
	i = g
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
f:
	m.StepsLeft = b - 1
	p = Fn11753(m, l0, l1)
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
	Fn12036(m, d)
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
	J = Fn11469(m, g, A, d)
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
func Fn3337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = 75659200
	v = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[21])) = v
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
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	B = *(*int32)(unsafe.Add(a, _consts[22]))
	if o == B {
		goto j
	}
	i = o
k:
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(i))) = V
	F = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = F + 16
e:
	d = d + (w<<1&8 ^ 24)
	h = h - 1
	goto i
b:
	m.StepsLeft = b
	return l
h:
	m.StepsLeft = b - 1
	T = Fn11752(m, l0, l1, l2)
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
	Fn11393(m, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, _consts[21]))
		i = D
		goto k
	}
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn3329(m, p, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	N = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn3329(m, K, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto p
g:
	m.StepsLeft = b - 1
	R = Fn11750(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = R
	goto b
}
func Fn3682(m *base.Module, l0 int32, l1 int32) {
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
	ag = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	ah = Fn9651(m, 1, 8882378, d)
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
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if al != 0 {
		goto e
	}
	B = 2385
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
	B = 2384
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
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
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
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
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
	Fn3877(m, c, g, f, ac)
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
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[25]))) = i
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
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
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
func Fn3864(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn3838(m, l0, l1)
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
	r = Fn3838(m, 4, l1)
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
	t = Fn3838(m, 4, l0)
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
	c = Fn9586(m, 7300)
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
	l = Fn9586(m, l1<<2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[26]))) = l
	if l == 0 {
		goto c
	}
	o = 0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[27]))) = o
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[28]))) = h
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[29]))) = o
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
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[24]))) = k
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[30]))) = -1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[31]))) = 1
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[32]))) = 412316860512
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[33]))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[34]))) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[35]))) = 4294967296
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[36]))) = 3
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[37]))) = l1 - k
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[38]))) = l0 - k
	f = c
b:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	Fn9526(m, c)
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
	x = Fn3482(m, l0, 4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(b, uint32(z+e))) = x
	A = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[26])))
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
	F = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[26])))
	m.StepsLeft = a - 1
	Fn9526(m, F)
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
	C = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[26])))
	D = *(*int32)(unsafe.Add(b, uint32(C+i)))
	m.StepsLeft = a - 1
	Fn9526(m, D)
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
func Fn3945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, k, g, z, A, l, B, C, D, E, F, G, n, H, o int32
	var d, I, J, K, p, q, r, L, N, O, P, Q, R, S, s, t int32
	var T, u, e, U, V, W, X, h, v, w, Y, x, f, Z, aa, ab int32
	var ac, i, ad, ae, j int32
	y = m.G0
	c = y - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch k - 4 {
	case 0:
		goto i
	default:
	case 4:
		goto j
	}
	switch k - 5 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if s == 10 {
		goto m
	}
	u = l2
	e = s
n:
	if e == 0 {
		goto o
	}
	if e == 8 {
		goto p
	}
	m.StepsLeft = b - 1
	X = Fn9609(m, e)
	a = m.M
	b = m.StepsLeft
	h = X
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if v == 10 {
		goto q
	}
	x = l3
	f = v
r:
	if f == 0 {
		goto s
	}
	if f == 8 {
		goto t
	}
	m.StepsLeft = b - 1
	ac = Fn9609(m, f)
	a = m.M
	b = m.StepsLeft
	i = ac
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	ad = *(*int32)(unsafe.Add(a, uint32(base.I32_extend8_s(l4)<<2)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	m.StepsLeft = b - 1
	Fn12113(m, 8525059, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	j = -1
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
u:
	m.StepsLeft = b - 1
	Fn12115(m, 8661354, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
h:
	r = 1
	m.StepsLeft = b - 1
	L = Fn3946(m, l2, c+20, r, r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3942(m, l1, c+16)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	m.T0[l0].(func(*base.Module, int32, int32, int32))(m, P, Q, q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = 0
	goto g
v:
	J = *(*int32)(unsafe.Add(a, uint32(g-8)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if n != 0 {
		goto w
	}
	p = 0
x:
	q = p
	goto h
c:
	if 0 <= d {
		q = d
		goto h
	}
	m.StepsLeft = b - 1
	Fn4005(m, l4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = -1
	goto g
i:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	d = o
	goto c
y:
	n = *(*int32)(unsafe.Add(a, uint32(g-12)))
	if uint32(n) < 2 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4005(m, l4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	A = *(*int32)(unsafe.Add(a, _consts[40]))
	if z == A {
		goto y
	}
	goto d
l:
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	E = Fn11918(m, D, c+28, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 4 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = G
	goto c
k:
	m.StepsLeft = b - 1
	l = Fn11850(m, l3, c+27)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if C != 1 {
		d = l
		goto c
	}
	goto b
a:
	m.StepsLeft = b
	return 0
w:
	p = K
	goto x
m:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	e = T
	goto n
o:
	h = 8631108
	goto e
p:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	h = W + 16
	goto e
q:
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	x = w + 8
	f = Y
	goto r
s:
	i = 8631108
	goto f
t:
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	i = ab + 16
	goto f
}
func Fn4067(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4068(m, l0)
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
	Fn4068(m, l0)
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
func Fn4475(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, D, c, E, n, F, o, G, i, H, I, p, q, J, r, s int32
	var t, u, K, j, L, v, N, O, P, Q, R, d, k, g, f, S int32
	var T, U, e, V, W, w, X, Y, x, y, Z, l, aa, z, A, B int32
	var ab, ac, ad, ae, C, af, ag int32
	_, _ = V, af
	h = 0
	D = m.G0
	c = D - 80
	m.G0 = c
	m.StepsLeft = b - 1
	Fn4266(m, h)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != n {
		goto d
	}
	i = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto e
	}
	p = 1
	m.StepsLeft = b - 1
	q = Fn9631(m, i, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q != 0 {
		j = q
		goto c
	}
	r = 9
	s = i
	t = p
	u = 4
f:
	m.StepsLeft = b - 1
	Fn9614(m, r, t, 0, u, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
g:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25677816
	m.StepsLeft = b - 1
	N = Fn4389(m, c+12, j+16, L, c+76)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		goto h
	}
	R = m.G0
	d = R - 240
	m.G0 = d
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = k
	g = d + 120
	base.MemoryFill(m, g, k, int32(112))
	f = d + 232
	m.StepsLeft = b - 1
	S = Fn25388(m, c+12, g, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+232))
	if U <= 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn23138(m, S)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+236))
	m.StepsLeft = b - 1
	Fn23138(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.G0 = d + 240
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	C = 4
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	m.StepsLeft = b - 1
	af = Fn23021(m, c+12)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto g
d:
	o = 1
	m.StepsLeft = b - 1
	Fn9613(m, o, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = n
	s = h
	t = h
	u = 0
	goto f
e:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	j = I
	goto c
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	Fn4272(m, P, 8962894)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	C = v
	goto k
i:
	e = d + 8
	base.MemoryFill(m, e, int32(0), int32(112))
	m.StepsLeft = b - 1
	V = Fn23163(m, g, 8501564, e, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = d + 236
	if f != 0 {
		goto l
	}
b:
	m.StepsLeft = b - 1
	Fn23138(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
l:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < X {
		goto b
	}
	if e != 0 {
		goto m
	}
	B = 1
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	goto b
m:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if x&-268435456 == -536870912 {
		goto o
	}
	z = 0
	A = 0
p:
	if w != 0 {
		goto q
	}
r:
	if A != 0 {
		goto b
	}
	B = 17
	goto n
o:
	y = x & 268435455
	if y != 0 {
		goto s
	}
	l = 25695672
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	z = aa
	A = l + 4
	goto p
s:
	Z = *(*int32)(unsafe.Add(a, uint32(Y+20)+4))
	l = Z + y<<2
	goto t
q:
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	goto r
}
func Fn4478(m *base.Module, l0 int32, l1 int32) {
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
	Fn4266(m, f)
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
	o = Fn9631(m, g, n)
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
	Fn9614(m, q, r, 0, s, p)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25677816
	m.StepsLeft = b - 1
	D = Fn4389(m, c+8, h+16, C, c+72)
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
	d = Fn25385(m, c+8, c+77, 3, c+72)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, _consts[41])) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if 0 < J {
		goto i
	}
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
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
	O = Fn23021(m, c+8)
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
	Fn9613(m, l, l)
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
	Fn4272(m, F, 8962894)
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
	Fn4268(m, 0, 8605504)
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
func Fn4523(m *base.Module, l0 int32, l1 int32) {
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
	Fn4266(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 216
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 220
	if v == 8 {
		goto c
	}
	i = 0
d:
	m.StepsLeft = b - 1
	x = Fn9652(m, u, i, 8637933, c)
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
	Fn4266(m, k)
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
	Fn23501(m, c+o, l, F, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[41])) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < I {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	d = Fn26286(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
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
	N = Fn21984(m, c+12)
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
	Fn9621(m, j, 8913174, 0)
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
	Fn12111(m, n, 8565796, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn4274(m, k, 8793761)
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
func Fn4643(m *base.Module, l0 int32, l1 int32) {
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
	Fn4266(m, f)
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
	E = Fn9638(m, g, c+204, n)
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
	Fn9614(m, p, q, r, r, o)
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
	Fn4266(m, t)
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
	Fn21851(m, c, u, L, i)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[41])) = O
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < P {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	d = Fn26286(m, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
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
	T = Fn21984(m, c)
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
	Fn9613(m, k, k)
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
	Fn9621(m, 1, 8913174, 0)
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
	Fn12111(m, v, 8539494, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn4274(m, t, 8793761)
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
func Fn4687(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, f, g, s, d, t, u, v, w, h, e, x int32
	var y, z, A, B, C, i, j, D, E, k, l, F, G, n, H, I int32
	var J, K, L, N, O, P int32
	var Q, R, S int64
	o = m.G0
	c = o - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn4266(m, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto e
	}
	f = 0
	g = c + 8
	if g == f {
		e = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s <= 0 {
		goto f
	}
	h = f
g:
	e = h
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[41])) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < y {
		goto h
	}
	m.StepsLeft = b - 1
	A = Fn22770(m, e, c+8)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < C {
		goto i
	}
	j = A
j:
	m.StepsLeft = b - 1
	D = Fn11440(m, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = c + 8
	m.StepsLeft = b - 1
	l = Fn22773(m, e, c+12, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	n = Fn4262(m, l, G, k)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9680(m, l1, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	d = Fn21882(m, 36)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	u = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	Q = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	S = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(d))) = S
	m.StepsLeft = b - 1
	v = Fn26020(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = v
	h = d
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	e = 0
	goto c
h:
	m.StepsLeft = b - 1
	Fn4268(m, 0, 8486381)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	j = i
	goto j
m:
	m.StepsLeft = b - 1
	Fn22769(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[41])) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L <= 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn11499(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b - 1
	Fn4268(m, 0, 8486425)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
d:
	goto m
}
func Fn4741(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, v, c, w, h, x, i, y, f, z, A, j, k, B, l, n int32
	var o, p, C, g, q, D, r, d, E, F, G, H, I, J, K, L int32
	var N, O, P, s, t, Q, R, u, S, T, U, V int32
	e = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn4266(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	h = 1
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != h {
		goto e
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	j = 1
	m.StepsLeft = a - 1
	k = Fn9631(m, f, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		g = k
		goto c
	}
	l = f
	n = 9
	o = j
	p = 4
g:
	m.StepsLeft = a - 1
	Fn9614(m, n, o, 0, p, l)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	q = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if 4096 <= uint32(q) {
		goto h
	}
	if q != 0 {
		goto i
	}
	r = 0
j:
	m.StepsLeft = a - 1
	d = Fn23178(m, r, c+8)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[41])) = F
	G = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < G {
		goto k
	}
	m.StepsLeft = a - 1
	Fn22775(m, d, c+8)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[41])) = J
	K = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < K {
		goto l
	}
	m.StepsLeft = a - 1
	N = Fn22770(m, d, c+8)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < P {
		goto m
	}
	t = N
n:
	m.StepsLeft = a - 1
	Q = Fn11440(m, t)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = Q
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	u = Fn22774(m, d, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if u != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn22769(m, d)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
e:
	i = 1
	m.StepsLeft = a - 1
	Fn9613(m, i, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = e
	n = h
	o = e
	p = 0
	goto g
f:
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	g = A
	goto c
h:
	m.StepsLeft = a - 1
	Fn9621(m, 1, 8656983, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	r = g + 16
	goto j
k:
	m.StepsLeft = a - 1
	Fn4268(m, 0, 8430416)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
l:
	m.StepsLeft = a - 1
	Fn4268(m, 0, 8430442)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
m:
	s = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = s
	t = s
	goto n
o:
	T = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn9682(m, l1, u, T)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, f, p, q, r, g, s, t, u, h, v, w int32
	var d, x, y, z, A, B, i, C, D, E, j, F, G, e, H, I int32
	var J, K, L int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 13 < uint32(c) {
		goto c
	}
	if int32(1)<<(uint(c)%32)&13824 != 0 {
		goto d
	}
	if c != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if k != 1 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5054(m, l, n, 14)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = p | 4
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if q&16 == 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if s&1 != 0 {
		goto h
	}
	h = g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto j
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z
b:
	m.StepsLeft = b
	return l2
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn5054(m, K, l1, 41)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3699
	m.StepsLeft = b
	return l1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3647
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if A&16 == 0 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if C&1 != 0 {
		goto n
	}
	j = i
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto p
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = J
	m.StepsLeft = b
	return l1 + 1
d:
	m.StepsLeft = b
	return l1 + 1
c:
	if c == 62 {
		goto k
	}
	if c != 32 {
		goto e
	}
	goto d
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn5340(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn5341(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = u
	goto i
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
l:
	m.StepsLeft = b - 1
	Fn5340(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn5341(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = E
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
}
func Fn5635(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, H, c, l, n, I, h, J, K, o, p, L, i, q, j, r int32
	var s, t, N, u, v, w, x, y, z, A, O, P, e, Q, B, f int32
	var R, C, D, E, F, G, S, T, U, V, W, k, g int32
	d = 0
	H = m.G0
	c = H - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto f
	}
	h = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 6 {
		goto g
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn9631(m, h, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if p != 0 {
		i = p
		goto e
	}
	u = h
	v = o
	w = 4
h:
	x = 9
	y = u
	z = w
	A = v
i:
	m.StepsLeft = b - 1
	Fn9614(m, x, A, 0, z, y)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	if q == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	B = -2
	m.StepsLeft = b - 1
	f = Fn5565(m, e, 2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f == 0 {
		g = B
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = 0
	E = 1
	F = C + E
	if base.B2i32(47 <= uint32(F))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(136339844497535))>>(uint(base.I64_extend_i32_u(F))%64)))&E == D) == D {
		goto k
	}
	G = base.B2i32(uint32(C-79) < 3)
l:
	if G != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+44, c+40, c+16, 5, c+12)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 <= k {
		goto o
	}
	g = k
d:
	if g == -2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	e = P
	goto c
f:
	n = 1
	m.StepsLeft = b - 1
	Fn9613(m, n, 2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		x = n
		y = d
		z = d
		A = d
		goto i
	}
a:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 1 {
		e = d
		goto c
	}
	j = l0 - -64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if r == 6 {
		goto p
	}
	if r == 1 {
		e = d
		goto c
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn9631(m, j, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto c
	}
	u = j
	v = s
	w = 5
	goto h
g:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	i = K
	goto e
j:
	m.StepsLeft = b - 1
	Fn9626(m, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto b
k:
	G = 1
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	m.StepsLeft = b - 1
	Fn12115(m, 8667631, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = B
	goto d
n:
	g = -1
	goto d
}
func Fn5679(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[49]))))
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
	k = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))))
	e = 127397
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + e
	l = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))))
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
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[50]))))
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
func Fn5733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	t = 22516448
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
	t = 22489840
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
func Fn5790(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0&255<<2)+uint32(_consts[51])))
	if g < 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	E = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[51])))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0&255<<(uint(e)%32))+uint32(_consts[51])))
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
func Fn5844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn5845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn5929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, i, r, s, g, h, t, u, v, w, e int32
	var x, y, j, k, z, A, B, C, D, E, F, G, H, I, f, J int32
	var K, L, N, O, P, Q, R, l, S int32
	_ = z
	n = m.G0
	c = n - 80
	m.G0 = c
	if l1 != 0 {
		goto d
	}
	d = l0 + 32
e:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if q == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	i = Fn11433(m, 75568384, d, 5)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g = s
g:
	if g != 0 {
		goto h
	}
	h = 8947089
i:
	if l3 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	v = Fn12088(m, 0, 8532275, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if x != 2 {
		goto l
	}
	j = c - -64
	k = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	z = Fn9660(m, j, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[53]))
	C = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn9741(m, B, C, 8731542, 7, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[53]))
	F = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn9742(m, E, F, 8747190, 4, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = H
	f = c + 48
	m.StepsLeft = b - 1
	Fn9681(m, f, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9676(m, f, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn9736(m, k, L, 8578635, 9, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12036(m, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10182(m, j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	l = R - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9526(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	d = l1 + 8
	goto e
f:
	g = 0
	goto g
h:
	h = g
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	t = Fn12088(m, 0, 8529501, c+32)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		e = t
		goto k
	}
a:
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn9113(m, 0, 2, 8862107, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6158(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn9651(m, t, 8881090, d+-16)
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
	C = Fn6120(m, e+16, B)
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
	J = Fn26090(m, 0, s, f+8)
	a = m.M
	b = m.StepsLeft
	ac = *(*int64)(unsafe.Add(a, uint32(f)+8))
	ad = base.I64_div_u_s(ac, s)
	m.G0 = f + 16
	m.StepsLeft = b - 1
	h = Fn6284(m, G, e+n, H, 8827968, 2, d+-4, base.I32_wrap_i64(ad))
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
	Fn6199(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	V = Fn6201(m, U, d+-4)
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
	X = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	Y = Fn10179(m, X, 0, 8534201, d+-32)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn9526(m, aa)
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
	y = *(*int32)(unsafe.Add(a, _consts[54]))
	k = 0
	m.StepsLeft = b - 1
	z = Fn10179(m, y, k, 8465438, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	D = *(*int32)(unsafe.Add(a, _consts[54]))
	l = 0
	m.StepsLeft = b - 1
	E = Fn10179(m, D, l, 8395280, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
e:
	o = *(*int32)(unsafe.Add(a, _consts[54]))
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if p != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Q = Fn10179(m, o, 0, 8781403, c)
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
	L = Fn10179(m, o, 0, 8531377, d+-48)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn9526(m, O)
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
func Fn6337(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, E, V, W, X, bT int64
	var bU, d, c, bV, e, bW, n, bX, bY, Y, Z, a0, bZ, aa, F, a1 int32
	var o, ab, a2, a3, i, ac, ad, a4, b0, ae, G, a5, p, af, a6, a7 int32
	var a8, ag, ah, a9, b1, ai, H, ba, q, aj, bb, bc, j, ak, al, bd int32
	var b2, am, I, be, r, an, bf, bg, ao, ap, bh, b3, aq, J, bi, s int32
	var ar, bj, bk, b4, t, b5, b6, as, at, bl, b7, au, K, bm, u, av int32
	var bn, bo, L, b8, N, b9, v, bp, bq, br, bs, aw, w, ax, bt, bu int32
	var ca, ay, O, bv, x, az, bw, bx, cb, cc, f, aA, aB, by, cd, aC int32
	var P, bz, y, aD, bA, bB, k, ce, z, cf, cg, g, aE, aF, bC, ch int32
	var aG, Q, bD, A, aH, bE, bF, ci, h, aI, aJ, aK, bG, cj, aL, R int32
	var bH, B, aM, bI, bJ, bK, l, ck, C, aN, S, bL, bM, bN, bO, bP int32
	var bQ, bR, D, T, U, cl, cm, cn, co, cp, cq, bS, cr, aO, aP int32
	_, _, _ = bX, b5, cf
	aQ = 0
	bU = m.G0
	d = bU - 192
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+188)) = l0
	c = d + 96
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 3285377520
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(b, uint32(c))) = -1167088121787636991
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	e = d + 80
	bW = m.G0
	n = bW - 16
	m.G0 = n
	if e != 0 {
		goto n
	}
o:
	m.G0 = n + 16
	Y = 16
	Z = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a0 = Z + 128
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = a0
	bZ = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = bZ + base.B2i32(uint32(a0) < uint32(Z)) + 0
	aa = int32(uint32(Z)>>3) & 63
	F = 64 - aa
	if uint32(Y) < uint32(F) {
		goto p
	}
	a1 = d + 124
	if F != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	Fn8153(m, c, a1)
	b = m.M
	a = m.StepsLeft
	o = F
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(Y) <= uint32(o+63) {
		goto t
	}
	m.StepsLeft = a - 1
	Fn8153(m, c, e+o)
	b = m.M
	a = m.StepsLeft
	o = o - -64
	goto s
n:
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = 0
	m.StepsLeft = a - 1
	bX = Fn26090(m, 0, 1000, n+8)
	b = m.M
	a = m.StepsLeft
	aR = *(*int64)(unsafe.Add(b, uint32(n)+8))
	aS = 1000000000
	aT = base.I64_div_u_s(aR, aS)
	*(*int64)(unsafe.Add(b, uint32(e))) = aT
	bY = base.I32_div_u_s(base.I32_wrap_i64(aR-aT*aS), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = base.I64_extend_i32_u(bY)
	goto o
u:
	if bV == 0 {
		goto v
	}
	h = d + 96
	aI = l0 + 1
	aJ = 20
	aK = *(*int32)(unsafe.Add(b, uint32(h)+20))
	bG = aK + 160
	*(*int32)(unsafe.Add(b, uint32(h)+20)) = bG
	cj = *(*int32)(unsafe.Add(b, uint32(h)+24))
	*(*int32)(unsafe.Add(b, uint32(h)+24)) = cj + base.B2i32(uint32(bG) < uint32(aK)) + 0
	aL = int32(uint32(aK)>>3) & 63
	R = 64 - aL
	if uint32(aJ) < uint32(R) {
		goto w
	}
	bH = d + 124
	if R != 0 {
		goto x
	}
y:
	m.StepsLeft = a - 1
	Fn8153(m, h, bH)
	b = m.M
	a = m.StepsLeft
	B = R
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aJ) <= uint32(B+63) {
		goto A
	}
	m.StepsLeft = a - 1
	Fn8153(m, h, aI+B)
	b = m.M
	a = m.StepsLeft
	B = B - -64
	goto z
a:
	a3 = Y - ab
	if a3 != 0 {
		goto B
	}
C:
	goto u
p:
	ab = 0
	a2 = aa
	goto a
q:
	base.MemoryCopy(m, aa+a1, e, F)
	goto r
t:
	ab = o
	a2 = 0
	goto a
B:
	base.MemoryCopy(m, c+a2+28, e+ab, a3)
	goto C
b:
	l = d + 96
	ck = m.G0
	C = ck - 16
	m.G0 = C
	aN = *(*int32)(unsafe.Add(b, uint32(l)+20))
	S = 16711935
	bL = 8
	bM = 24
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = base.I32_rotr(aN&S, bL) | base.I32_rotr(aN, bM)&S
	bN = *(*int32)(unsafe.Add(b, uint32(l)+24))
	*(*int32)(unsafe.Add(b, uint32(C)+8)) = base.I32_rotr(bN&S, bL) | base.I32_rotr(bN, bM)&S
	bO = 56
	bP = int32(uint32(aN)>>3) & 63
	if uint32(bP) < uint32(bO) {
		goto D
	}
	bQ = 120
E:
	m.StepsLeft = a - 1
	Fn8151(m, l, 23201040, bQ-bP)
	b = m.M
	a = m.StepsLeft
	bR = 8
	m.StepsLeft = a - 1
	Fn8151(m, l, C+bR, bR)
	b = m.M
	a = m.StepsLeft
	D = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D != 20 {
		goto G
	}
	m.StepsLeft = a - 1
	Fn26271(m, l, 92)
	b = m.M
	a = m.StepsLeft
	m.G0 = C + 16
	cq = *(*int32)(unsafe.Add(b, uint32(d)+188))
	bS = 1
	*(*uint8)(unsafe.Add(b, uint32(cq))) = uint8(bS)
	cr = *(*int32)(unsafe.Add(b, uint32(d)+188))
	aP = cr + bS
	V = aQ
	X = aQ
	aO = aP
	E = V
	W = X
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == 64 {
		goto I
	}
	bT = int64(*(*uint8)(unsafe.Add(b, uint32(aO))))
	aP = aO + 1
	V = E + 8
	X = bT<<(uint(E)%64) | W
	aO = aP
	E = V
	W = X
	goto H
v:
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = 1
	i = d + 72
	ac = 4
	ad = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a4 = ad + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = a4
	b0 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b0 + base.B2i32(uint32(a4) < uint32(ad)) + 0
	ae = int32(uint32(ad)>>3) & 63
	G = 64 - ae
	if uint32(ac) < uint32(G) {
		goto J
	}
	a5 = d + 124
	if G != 0 {
		goto K
	}
L:
	m.StepsLeft = a - 1
	Fn8153(m, c, a5)
	b = m.M
	a = m.StepsLeft
	p = G
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ac) <= uint32(p+63) {
		goto N
	}
	m.StepsLeft = a - 1
	Fn8153(m, c, i+p)
	b = m.M
	a = m.StepsLeft
	p = p - -64
	goto M
O:
	a8 = 0
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = a8
	ag = 4
	ah = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a9 = ah + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = a9
	b1 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b1 + base.B2i32(uint32(a9) < uint32(ah)) + a8
	ai = int32(uint32(ah)>>3) & 63
	H = 64 - ai
	if uint32(ag) < uint32(H) {
		goto P
	}
	ba = d + 124
	if H != 0 {
		goto Q
	}
R:
	m.StepsLeft = a - 1
	Fn8153(m, c, ba)
	b = m.M
	a = m.StepsLeft
	q = H
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ag) <= uint32(q+63) {
		goto T
	}
	m.StepsLeft = a - 1
	Fn8153(m, c, i+q)
	b = m.M
	a = m.StepsLeft
	q = q - -64
	goto S
c:
	a7 = ac - af
	if a7 != 0 {
		goto U
	}
V:
	goto O
J:
	af = 0
	a6 = ae
	goto c
K:
	base.MemoryCopy(m, ae+a5, i, G)
	goto L
N:
	af = p
	a6 = 0
	goto c
U:
	base.MemoryCopy(m, c+a6+28, i+af, a7)
	goto V
W:
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = d + 188
	j = d + 76
	ak = 4
	al = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bd = al + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bd
	b2 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b2 + base.B2i32(uint32(bd) < uint32(al)) + 0
	am = int32(uint32(al)>>3) & 63
	I = 64 - am
	if uint32(ak) < uint32(I) {
		goto X
	}
	be = d + 124
	if I != 0 {
		goto Y
	}
Z:
	m.StepsLeft = a - 1
	Fn8153(m, c, be)
	b = m.M
	a = m.StepsLeft
	r = I
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ak) <= uint32(r+63) {
		goto ab
	}
	m.StepsLeft = a - 1
	Fn8153(m, c, j+r)
	b = m.M
	a = m.StepsLeft
	r = r - -64
	goto aa
d:
	bc = ag - aj
	if bc != 0 {
		goto ac
	}
ad:
	goto W
P:
	aj = 0
	bb = ai
	goto d
Q:
	base.MemoryCopy(m, ai+ba, i, H)
	goto R
T:
	aj = q
	bb = 0
	goto d
ac:
	base.MemoryCopy(m, c+bb+28, i+aj, bc)
	goto ad
ae:
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = c
	ao = 4
	ap = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bh = ap + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bh
	b3 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b3 + base.B2i32(uint32(bh) < uint32(ap)) + 0
	aq = int32(uint32(ap)>>3) & 63
	J = 64 - aq
	if uint32(ao) < uint32(J) {
		goto af
	}
	bi = d + 124
	if J != 0 {
		goto ag
	}
ah:
	m.StepsLeft = a - 1
	Fn8153(m, c, bi)
	b = m.M
	a = m.StepsLeft
	s = J
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ao) <= uint32(s+63) {
		goto aj
	}
	m.StepsLeft = a - 1
	Fn8153(m, c, j+s)
	b = m.M
	a = m.StepsLeft
	s = s - -64
	goto ai
e:
	bg = ak - an
	if bg != 0 {
		goto ak
	}
al:
	goto ae
X:
	an = 0
	bf = am
	goto e
Y:
	base.MemoryCopy(m, am+be, j, I)
	goto Z
ab:
	an = r
	bf = 0
	goto e
ak:
	base.MemoryCopy(m, c+bf+28, j+an, bg)
	goto al
am:
	b4 = m.G0
	t = b4 - 16
	m.G0 = t
	if e != 0 {
		goto an
	}
ao:
	m.G0 = t + 16
	as = 16
	at = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bl = at + 128
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bl
	b7 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b7 + base.B2i32(uint32(bl) < uint32(at)) + 0
	au = int32(uint32(at)>>3) & 63
	K = 64 - au
	if uint32(as) < uint32(K) {
		goto ap
	}
	bm = d + 124
	if K != 0 {
		goto aq
	}
ar:
	m.StepsLeft = a - 1
	Fn8153(m, c, bm)
	b = m.M
	a = m.StepsLeft
	u = K
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(as) <= uint32(u+63) {
		goto at
	}
	m.StepsLeft = a - 1
	Fn8153(m, c, e+u)
	b = m.M
	a = m.StepsLeft
	u = u - -64
	goto as
f:
	bk = ao - ar
	if bk != 0 {
		goto au
	}
av:
	goto am
af:
	ar = 0
	bj = aq
	goto f
ag:
	base.MemoryCopy(m, aq+bi, j, J)
	goto ah
aj:
	ar = s
	bj = 0
	goto f
au:
	base.MemoryCopy(m, c+bj+28, j+ar, bk)
	goto av
an:
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = 0
	m.StepsLeft = a - 1
	b5 = Fn26090(m, 0, 1000, t+8)
	b = m.M
	a = m.StepsLeft
	aU = *(*int64)(unsafe.Add(b, uint32(t)+8))
	aV = 1000000000
	aW = base.I64_div_u_s(aU, aV)
	*(*int64)(unsafe.Add(b, uint32(e))) = aW
	b6 = base.I32_div_u_s(base.I32_wrap_i64(aU-aW*aV), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = base.I64_extend_i32_u(b6)
	goto ao
aw:
	base.MemoryFill(m, d, int32(0), int32(65))
	L = 64
	b8 = m.G0
	N = b8 - 400
	m.G0 = N
	m.StepsLeft = a - 1
	b9 = Fn26139(m, N+10)
	b = m.M
	a = m.StepsLeft
	if b9 != 0 {
		aw = -1
		goto g
	}
	v = 0
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(v+(N+75)))))
	*(*uint8)(unsafe.Add(b, uint32(d+v))) = uint8(bp)
	if bp == 0 {
		br = v
		goto ay
	}
	bq = v + 1
	if L != bq {
		v = bq
		goto ax
	}
	br = L
ay:
	if br != L {
		aw = 0
		goto g
	}
	bs = 0
	*(*uint8)(unsafe.Add(b, uint32(d+L-1))) = uint8(bs)
	aw = bs
g:
	m.G0 = N + 400
	if aw == 0 {
		goto az
	}
aA:
	m.StepsLeft = a - 1
	cb = Fn6336(m, d, 16)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto aB
	}
	if cb == 0 {
		goto aC
	}
aD:
	k = d + 80
	ce = m.G0
	z = ce - 16
	m.G0 = z
	if k != 0 {
		goto aE
	}
aF:
	m.G0 = z + 16
	g = d + 96
	aE = 16
	aF = *(*int32)(unsafe.Add(b, uint32(g)+20))
	bC = aF + 128
	*(*int32)(unsafe.Add(b, uint32(g)+20)) = bC
	ch = *(*int32)(unsafe.Add(b, uint32(g)+24))
	*(*int32)(unsafe.Add(b, uint32(g)+24)) = ch + base.B2i32(uint32(bC) < uint32(aF)) + 0
	aG = int32(uint32(aF)>>3) & 63
	Q = 64 - aG
	if uint32(aE) < uint32(Q) {
		goto aG
	}
	bD = d + 124
	if Q != 0 {
		goto aH
	}
aI:
	m.StepsLeft = a - 1
	Fn8153(m, g, bD)
	b = m.M
	a = m.StepsLeft
	A = Q
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aE) <= uint32(A+63) {
		goto aK
	}
	m.StepsLeft = a - 1
	Fn8153(m, g, k+A)
	b = m.M
	a = m.StepsLeft
	A = A - -64
	goto aJ
h:
	bo = as - av
	if bo != 0 {
		goto aL
	}
aM:
	goto aw
ap:
	av = 0
	bn = au
	goto h
aq:
	base.MemoryCopy(m, au+bm, e, K)
	goto ar
at:
	av = u
	bn = 0
	goto h
aL:
	base.MemoryCopy(m, c+bn+28, e+av, bo)
	goto aM
az:
	m.StepsLeft = a - 1
	w = Fn26286(m, d)
	b = m.M
	a = m.StepsLeft
	ax = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bt = 3
	bu = ax + w<<(uint(bt)%32)
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bu
	ca = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = ca + base.B2i32(uint32(bu) < uint32(ax)) + int32(uint32(w)>>29)
	ay = int32(uint32(ax)>>(uint(bt)%32)) & 63
	O = 64 - ay
	if uint32(w) < uint32(O) {
		goto aN
	}
	bv = d + 124
	if O != 0 {
		goto aO
	}
aP:
	m.StepsLeft = a - 1
	Fn8153(m, c, bv)
	b = m.M
	a = m.StepsLeft
	x = O
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(w) <= uint32(x+63) {
		goto aR
	}
	m.StepsLeft = a - 1
	Fn8153(m, c, d+x)
	b = m.M
	a = m.StepsLeft
	x = x - -64
	goto aQ
i:
	bx = w - az
	if bx != 0 {
		goto aS
	}
aT:
	goto aA
aN:
	az = 0
	bw = ay
	goto i
aO:
	base.MemoryCopy(m, ay+bv, d, O)
	goto aP
aR:
	az = x
	bw = 0
	goto i
aS:
	base.MemoryCopy(m, c+bw+28, d+az, bx)
	goto aT
aB:
	m.StepsLeft = a
	return 0
aC:
	f = d + 96
	aA = 16
	aB = *(*int32)(unsafe.Add(b, uint32(f)+20))
	by = aB + 128
	*(*int32)(unsafe.Add(b, uint32(f)+20)) = by
	cd = *(*int32)(unsafe.Add(b, uint32(f)+24))
	*(*int32)(unsafe.Add(b, uint32(f)+24)) = cd + base.B2i32(uint32(by) < uint32(aB)) + 0
	aC = int32(uint32(aB)>>3) & 63
	P = 64 - aC
	if uint32(aA) < uint32(P) {
		goto aU
	}
	bz = d + 124
	if P != 0 {
		goto aV
	}
aW:
	m.StepsLeft = a - 1
	Fn8153(m, f, bz)
	b = m.M
	a = m.StepsLeft
	y = P
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aA) <= uint32(y+63) {
		goto aY
	}
	m.StepsLeft = a - 1
	Fn8153(m, f, d+y)
	b = m.M
	a = m.StepsLeft
	y = y - -64
	goto aX
j:
	bB = aA - aD
	if bB != 0 {
		goto aZ
	}
a0:
	goto aD
aU:
	aD = 0
	bA = aC
	goto j
aV:
	base.MemoryCopy(m, aC+bz, d, P)
	goto aW
aY:
	aD = y
	bA = 0
	goto j
aZ:
	base.MemoryCopy(m, f+bA+28, d+aD, bB)
	goto a0
aE:
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = 0
	m.StepsLeft = a - 1
	cf = Fn26090(m, 0, 1000, z+8)
	b = m.M
	a = m.StepsLeft
	aX = *(*int64)(unsafe.Add(b, uint32(z)+8))
	aY = 1000000000
	aZ = base.I64_div_u_s(aX, aY)
	*(*int64)(unsafe.Add(b, uint32(k))) = aZ
	cg = base.I32_div_u_s(base.I32_wrap_i64(aX-aZ*aY), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = base.I64_extend_i32_u(cg)
	goto aF
a1:
	ci = *(*int32)(unsafe.Add(b, uint32(d)+188))
	bK = ci
	goto b
k:
	bF = aE - aH
	if bF != 0 {
		goto a2
	}
a3:
	goto a1
aG:
	aH = 0
	bE = aG
	goto k
aH:
	base.MemoryCopy(m, aG+bD, k, Q)
	goto aI
aK:
	aH = A
	bE = 0
	goto k
a2:
	base.MemoryCopy(m, g+bE+28, k+aH, bF)
	goto a3
a4:
	bK = l0
	goto b
l:
	bJ = aJ - aM
	if bJ != 0 {
		goto a5
	}
a6:
	goto a4
w:
	aM = 0
	bI = aL
	goto l
x:
	base.MemoryCopy(m, aL+bH, aI, R)
	goto y
A:
	aM = B
	bI = 0
	goto l
a5:
	base.MemoryCopy(m, h+bI+28, aI+aM, bJ)
	goto a6
D:
	bQ = bO
	goto E
G:
	T = bK + 1 + D
	U = l + D
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(U)+3)))
	*(*uint8)(unsafe.Add(b, uint32(T))) = uint8(cl)
	cm = int32(*(*uint16)(unsafe.Add(b, uint32(U)+2)))
	*(*uint8)(unsafe.Add(b, uint32(T+1))) = uint8(cm)
	cn = *(*int32)(unsafe.Add(b, uint32(U)))
	co = int32(uint32(cn) >> 8)
	*(*uint8)(unsafe.Add(b, uint32(T+2))) = uint8(co)
	cp = *(*int32)(unsafe.Add(b, uint32(U)))
	*(*uint8)(unsafe.Add(b, uint32(T+3))) = uint8(cp)
	D = D + 4
	goto F
m:
	m.StepsLeft = a
	return W
I:
	m.G0 = d + 192
	goto m
	goto m
}
func Fn6366(m *base.Module, l0 int32, l1 int32) {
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
	E = Fn9638(m, e, c+28, k)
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
	H = Fn9638(m, f, c+24, n)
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
	L = *(*int32)(unsafe.Add(a, _consts[56]))
	if p != L {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[57]))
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
	T = *(*int32)(unsafe.Add(a, _consts[58]))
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
	Fn9614(m, w, v, x, x, u)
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
	Fn9613(m, i, i)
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
	Fn9621(m, 2, 9011551, 0)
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
func Fn6604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if D == 4408 {
		h = j
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = *(*int32)(unsafe.Add(a, _consts[59]))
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
	I = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	J = Fn10179(m, I, 0, 8858534, e+-48)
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
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	q = Fn10179(m, p, 0, 8857300, c)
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
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	v = Fn10179(m, u, 0, 8857208, e+-16)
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
	z = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	A = Fn10179(m, z, 0, 8856902, e+-32)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6633(m *base.Module, l0 int32, l1 int32) {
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
	K = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	w = *(*int32)(unsafe.Add(a, _consts[61]))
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
	Fn9612(m)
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
	u = *(*int32)(unsafe.Add(a, _consts[58]))
	if u != 0 {
		goto n
	}
o:
	v = 0
	m.StepsLeft = b - 1
	Fn12111(m, v, 8466016, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto c
n:
	H = *(*int32)(unsafe.Add(a, uint32(u)+16))
	I = *(*int32)(unsafe.Add(a, _consts[60]))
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
	ab = Fn11469(m, x, g, c+8)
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
	Z = Fn11487(m, x, Y, c+8)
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
func Fn6685(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	y = *(*int32)(unsafe.Add(a, _consts[62]))
	z = *(*int32)(unsafe.Add(a, _consts[63]))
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
	G = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	H = Fn10179(m, G, 0, 8857731, c)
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
	Fn9612(m)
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
	k = *(*int32)(unsafe.Add(a, _consts[58]))
	if k != 0 {
		goto i
	}
j:
	l = 0
	m.StepsLeft = b - 1
	Fn12111(m, l, 8466016, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
i:
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	v = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn6408(m, l1, j)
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
	d = Fn26286(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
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
func Fn6744(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, s, t, d, j, e, u, f, v, k, w int32
	var x, y, z, h, A, g, B, C, l, D, i, E, F int32
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	p = Fn9651(m, o, 9054348, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	s = Fn6738(m, 8918788, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	d = *(*int32)(unsafe.Add(a, _consts[64]))
	if d != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	h = 6
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[64]))
	if g == 0 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if B&64 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9526(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if E&64 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[64])) = i
	goto b
f:
	j = d + 16
	m.StepsLeft = b - 1
	e = Fn26286(m, j)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != u {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 != 0 {
		h = 6
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	h = 262
	goto c
i:
	m.StepsLeft = b - 1
	f = Fn9574(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	k = f + 16
	if e != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(w)
	h = 262
	goto c
j:
	base.MemoryCopy(m, k, j, e)
	goto k
g:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	goto h
}
func Fn6799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn6800(m, e, l1)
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
	E = Fn26077(m, p, n)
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
	h = Fn9574(m, g&-8+24)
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
	Z = Fn26085(m, H, 0, j)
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
	k = Fn26092(m, I, d+8, 1, d+4)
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
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	f = 0
	goto b
e:
	if k == 76 {
		goto h
	}
	s = k
i:
	*(*int32)(unsafe.Add(a, _consts[65])) = s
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
	Fn9113(m, y, 2, 8773511, y)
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
	Fn9526(m, i)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	f = -1
	goto b
j:
	t = *(*int32)(unsafe.Add(a, _consts[65]))
	u = *(*int32)(unsafe.Add(a, _consts[66]))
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
	N = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[67]))))
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	P = Fn26170(m, N+57620024, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	m.StepsLeft = b - 1
	Fn9113(m, 0, 2, 9015638, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto k
l:
	v = 75681764
	*(*int32)(unsafe.Add(a, _consts[66])) = v
	w = v
	goto m
n:
	x = t
	goto o
}
func Fn6977(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn6925(m, z)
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
	Y = *(*int32)(unsafe.Add(a, _consts[68]))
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
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
i:
	m.StepsLeft = b - 1
	Fn6939(m, d, z)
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
	at = Fn9661(m, l1, as, 2, c, 0)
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
func Fn7044(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn7020(m, i-4168)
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
	Fn12115(m, 8391342, 0)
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
	Fn9612(m)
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
	G = Fn26114(m, l, c+4112, 4095)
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
	e = Fn9574(m, d&-8+24)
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
	C = Fn9104(m, l, c+16, h, h, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		m.StepsLeft = b - 1
		F = Fn26114(m, c+16, c+4112, 4095)
		a = m.M
		b = m.StepsLeft
		d = F
		goto f
	}
	n = 0
	m.StepsLeft = b - 1
	Fn9113(m, n, 2, 8394637, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	H = *(*int32)(unsafe.Add(a, _consts[69]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, _consts[65]))
	p = *(*int32)(unsafe.Add(a, _consts[66]))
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
	J = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[67]))))
	K = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.StepsLeft = b - 1
	L = Fn26170(m, J+57620024, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	N = Fn10179(m, H, 0, 8529601, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	q = 75681764
	*(*int32)(unsafe.Add(a, _consts[66])) = q
	r = q
	goto k
l:
	s = o
	goto m
h:
	base.MemoryCopy(m, u, t, d)
	goto i
}
func Fn7207(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = Fn9579(m, s, 2, e, 0)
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
	F = *(*int32)(unsafe.Add(a, _consts[58]))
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
func Fn7488(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = *(*int32)(unsafe.Add(b, _consts[66]))
	if U == 0 {
		*(*int32)(unsafe.Add(b, _consts[66])) = 75681764
	} else {
	}
	m.StepsLeft = a - 1
	G = Fn26279(m, l, r)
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
func Fn7895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		h = 23130880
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
	h = 23131904
	goto c
m:
	o = 128
	h = 23131392
	goto c
l:
	if l0 == 127 {
		c = d
		goto b
	}
	o = 128
	h = 23130368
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
	A = 23130256
	B = 23130364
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
	v = 23130144
	w = 23130252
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
func Fn8133(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, c, n, D, g, E, F, o, p, G, h, e, H, q, I int32
	var r, J, K, L, i, s, N, j, k, l, t, u, v, w, O, P int32
	var x, y, z, Q, R, d, A, S, T, U, V, B int32
	f = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 != 2 {
		goto i
	}
	g = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto j
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn9631(m, g, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p != 0 {
		h = p
		goto e
	}
	j = g
	k = o
	l = 4
f:
	t = l
	u = j
	v = k
	w = 9
k:
	m.StepsLeft = b - 1
	Fn9614(m, w, v, 0, t, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto l
	}
	if y != 0 {
		goto m
	}
	if 3 < uint32(z) {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[70])))
	d = R
c:
	if d == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	A = Fn8131(m, h, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d != A {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto q
	}
	B = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	goto b
s:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	x = P
	goto g
i:
	m.StepsLeft = b - 1
	Fn9613(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		t = 0
		u = f
		v = f
		w = 1
		goto k
	}
a:
	m.StepsLeft = b
	return
e:
	e = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch H - 1 {
	case 0:
		goto t
	default:
	case 3:
		goto u
	case 5:
		goto v
	}
	r = 2
	m.StepsLeft = b - 1
	J = Fn9645(m, e, c+12, c+8, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto h
	}
	j = e
	k = r
	l = 29
	goto f
j:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	h = F
	goto e
d:
	if n == 2 {
		x = 0
		goto g
	}
	s = l0 + 80
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if N == 7 {
		goto s
	}
	j = s
	k = 3
	l = 6
	goto f
h:
	i = 0
	goto d
v:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = 1
	goto d
u:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	i = q
	goto d
l:
	d = 23199788
	goto c
m:
	m.StepsLeft = b - 1
	Q = Fn8129(m, y)
	a = m.M
	b = m.StepsLeft
	d = Q
	goto c
n:
	d = 0
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
q:
	B = 3
	goto r
}
func Fn8210(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn9574(m, d&-8+24)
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
	D = *(*int32)(unsafe.Add(b, _consts[10]))
	k = D
	goto b
o:
	m.StepsLeft = a
	return 0
p:
	base.MemoryCopy(m, y, c, d)
	goto q
}
func Fn8249(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	w = Fn9644(m, e, 1)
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
	Fn9619(m, 1, 4, e)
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
	Fn12036(m, G)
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
	y = Fn9644(m, b, 2)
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
	Fn9619(m, 2, 4, b)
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
	Fn12036(m, u)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8251(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	w = Fn9644(m, e, 1)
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
	Fn9619(m, 1, 4, e)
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
	Fn12036(m, H)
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
	y = Fn9644(m, b, 2)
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
	Fn9619(m, 2, 4, b)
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
	Fn12036(m, u)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8287(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9631(m, i, o)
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
	Fn9614(m, r, q, 0, t, s)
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
	c = Fn9574(m, g&-8+24)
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
	Fn9613(m, l, l)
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
func Fn8396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	w = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if w != 0 {
		goto d
	}
	f = l1 + 8
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	h = Fn11433(m, y+44, 8640388, 4)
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
	A = Fn8394(m, l0, f, c+12, l)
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
	Fn10209(m, z, p, D, g, 3, c+16, q, q)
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
	Fn9737(m, J, s, d+16, K)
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
	Fn9526(m, d)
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
	G = Fn11883(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12036(m, g)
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
	Fn26300(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn8631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[72])))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73])))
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
	I = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73]))) = I + 1
	Y = 46
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73])))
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
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[74])))
	x = 2
	n = g + (w-l)<<(uint(x)%32) + x
	if l == l2 {
		goto s
	}
	m.StepsLeft = b - 1
	A = Fn5525(m, l, n)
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
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[72]))) = e + n
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[74]))) = e
	R = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73]))) = e + (R - Q)
	goto l
s:
	m.StepsLeft = b - 1
	i = Fn5524(m, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	if i == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73])))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[74])))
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
	o = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[72])))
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
	r = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73])))
	if uint32(o) < uint32(r+4) {
		goto c
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73]))) = r + s
	V = int32(uint32(c)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(V)
	E = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73]))) = E + s
	t = 63
	F = 128
	W = int32(uint32(c)>>12)&t | F
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(W)
	G = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73]))) = G + s
	X = int32(uint32(c)>>6)&t | F
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(X)
	k = c&t | -128
d:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73]))) = H + 1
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
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73])))
	if uint32(o) < uint32(p+2) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73]))) = p + 1
	S = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(S)
	k = c&63 | -128
	goto d
v:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73])))
	if uint32(o) < uint32(q+3) {
		goto c
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73]))) = q + B
	T = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(T)
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[73]))) = C + B
	D = 63
	U = int32(uint32(c)>>6)&D | 128
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(U)
	k = c&D | -128
	goto d
	goto b
}
func Fn8937(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, u, v, w, j, x, y, z, A, e, k, B, C, l, D int32
	var E, F, n, G, H, g, I, o, J, p, K, q, L, N, h, O int32
	var i, P, r, Q, s, R, f, t int32
	d = m.G0
	c = d + -64
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	if v == 8 {
		goto d
	}
	j = 0
e:
	m.StepsLeft = b - 1
	x = Fn9652(m, u, j, 8486061, d+-48)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = *(*int32)(unsafe.Add(a, uint32(A-8)))
	if e == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	l = 0
	m.StepsLeft = b - 1
	D = Fn26352(m, C, l, l)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g = -1
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	o = Fn13141(m, e, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if o < 0 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn13142(m, e, H)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if base.B2i32(e == 0)|base.B2i32(p < 0) != 0 {
		f = g
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	h = N
i:
	if h == 0 {
		f = g
		goto b
	}
	if h == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = O
k:
	if i == 0 {
		f = g
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if P != 2 {
		f = g
		goto b
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	s = Fn12585(m, Q, r, e+28)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if s < 0 {
		f = g
		goto b
	}
	f = o + p + s
b:
	if f == -1 {
		goto l
	}
	t = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	j = l0 + 16
	goto e
a:
	m.StepsLeft = b
	return
f:
	k = 0
	m.StepsLeft = b - 1
	Fn12111(m, k, 8465396, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8716572
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	if E == 8 {
		goto n
	}
	n = 2
o:
	m.StepsLeft = b - 1
	Fn9621(m, n, 8613803, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
n:
	n = 1
	goto o
h:
	h = 0
	goto i
j:
	i = 0
	goto k
l:
	t = 2
	goto m
}
func Fn8943(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, c, v, w, x, k, y, z, A, B, e, l, C, D, n int32
	var E, F, G, o, H, p, g, I, J, K, L, h, i, N, q, O int32
	var r, s, P, f, t, u int32
	j = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	if w == 8 {
		goto d
	}
	k = j
e:
	m.StepsLeft = b - 1
	y = Fn9652(m, v, k, 9052002, d+-48)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if e == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	n = 0
	m.StepsLeft = b - 1
	E = Fn26352(m, D, n, n)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if g == 0 {
		goto h
	}
	h = -1
	m.StepsLeft = b - 1
	i = Fn13145(m, e, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if i == -1 {
		f = h
		goto c
	}
	if g != 0 {
		goto i
	}
	r = i
j:
	m.StepsLeft = b - 1
	s = Fn13131(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if s == -1 {
		f = h
		goto c
	}
	f = s + r
c:
	t = f
k:
	if t == -1 {
		goto l
	}
	u = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	k = l0 + 16
	goto e
a:
	m.StepsLeft = b
	return
f:
	l = 0
	m.StepsLeft = b - 1
	Fn12111(m, l, 8465396, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8715606
	G = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	if F == 8 {
		goto n
	}
	o = 2
o:
	m.StepsLeft = b - 1
	Fn9621(m, o, 8613803, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
n:
	o = 1
	goto o
h:
	m.StepsLeft = b - 1
	I = Fn13145(m, e, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto p
	}
	m.StepsLeft = b - 1
	K = Fn13131(m, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = K
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	m.StepsLeft = b - 1
	q = Fn13142(m, e, g)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q == -1 {
		f = h
		goto c
	}
	r = q + i
	goto j
l:
	u = 2
	goto m
}
func Fn9518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bq = Fn12088(m, 0, 9041618, g)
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
	v = Fn9554(m)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf == 0 {
		*(*int64)(unsafe.Add(b, uint32(v)+8)) = 171798691840
		*(*int64)(unsafe.Add(b, uint32(v))) = 94489280513
		base.MemoryCopy(m, v+16, int32(8506971), int32(40))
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
	bF = Fn9520(m, ac+1, l2)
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
	bJ = Fn9584(m, l0, ac-l0)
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
	bs = Fn9520(m, y+2, l2)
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
	bw = Fn9584(m, w, y+(l0^-1))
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
	bu = Fn12088(m, 0, 9041552, A+-48)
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
	bL = Fn12088(m, 0, 9041589, A+-32)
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
	bH = Fn12088(m, 0, 9041552, A+-16)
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
func Fn9909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	B = *(*int32)(unsafe.Add(a, _consts[76]))
	h = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if h != l4 {
		goto h
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e = D
c:
	m.StepsLeft = b - 1
	G = Fn9905(m, d, l2, e)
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
	Fn9906(m, l0, d+48, e, w, l2, int32(uint32(J&8388608)>>23), K&805306368)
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
	Fn9909(m, c+16, f, l2, l3, l4)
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
	Fn11380(m, g)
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
	v = Fn10214(m, l4)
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
	Fn12105(m, 2, 8758966, c)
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
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+p)))
	x = Q
	goto m
n:
	m.StepsLeft = b - 1
	Fn11808(m, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	W = Fn11434(m, l4, l0)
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
	k = Fn9574(m, j&-8+24)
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
	aQ = Fn9998(m, l0)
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
	ah = *(*int32)(unsafe.Add(a, _consts[78]))
	if ah == 0 {
		goto c
	}
	L = K - d
	m.StepsLeft = b - 1
	N = Fn11432(m, ah, d, L)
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
	aN = Fn10049(m, N+16, aL, d+L+1, aM+(L^-1))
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
	aw = Fn26273(m, o+16, l0+16, T)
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
	ar = Fn11996(m, l0)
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
func Fn10204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = Fn9773(m, d+16, c+8, l1, d+15, l2)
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
	Fn12035(m, c)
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
	Fn12035(m, O)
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
	g = Fn10133(m, v, l1, w)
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
	Fn12035(m, A)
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
	Fn12040(m, l0)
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
func Fn10395(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = Fn10393(m, l0, l1, c, d)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn10296(m, l0, x)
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
	Fn9526(m, Q)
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
	L = Fn11931(m, e, f)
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
func Fn10396(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = Fn10393(m, l0, l1, c, d)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn10296(m, l0, x)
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
	Fn9526(m, Q)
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
	L = Fn11931(m, e, f)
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
func Fn10403(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn10393(m, l0, l1, d, c)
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
	Fn9526(m, P)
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
	K = Fn11931(m, e, f)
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
func Fn10404(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn10393(m, l0, l1, d, c)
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn10296(m, l0, x)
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
	Fn9526(m, R)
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
	N = Fn11931(m, e, f)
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
func Fn10405(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn10393(m, l0, l1, d, c)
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn10296(m, l0, x)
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
	Fn9526(m, R)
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
	N = Fn11931(m, e, f)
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
func Fn10412(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = Fn10410(m, l0, l1, c, d)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn10296(m, l0, x)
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
	Fn9526(m, Q)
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
	L = Fn11931(m, e, f)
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
func Fn10413(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = Fn10410(m, l0, l1, c, d)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn10296(m, l0, x)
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
	Fn9526(m, Q)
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
	L = Fn11931(m, e, f)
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
func Fn10420(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn10410(m, l0, l1, d, c)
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
	Fn9526(m, P)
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
	K = Fn11931(m, e, f)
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
func Fn10421(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn10410(m, l0, l1, d, c)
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn10296(m, l0, x)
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
	Fn9526(m, R)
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
	N = Fn11931(m, e, f)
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
func Fn10422(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn10410(m, l0, l1, d, c)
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn10296(m, l0, x)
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
	Fn9526(m, R)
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
	N = Fn11931(m, e, f)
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
func Fn10509(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn11865(m, g)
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
	Fn10273(m, j, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		e = 75657976
		goto g
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn10273(m, n, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	g = 75657976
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
	Fn9526(m, c)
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
func Fn10610(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12035(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
d:
	L = *(*int32)(unsafe.Add(a, _consts[58]))
	if L != 0 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if O != 1 {
		f = e
		goto e
	}
	o = e
r:
	m.StepsLeft = b - 1
	P = Fn10296(m, l0, o)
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
	r = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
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
	if x == 26 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn11884(m, c)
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
	Fn11859(m, 18)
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
func Fn10613(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12035(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
d:
	L = *(*int32)(unsafe.Add(a, _consts[58]))
	if L != 0 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if O != 1 {
		f = e
		goto e
	}
	o = e
r:
	m.StepsLeft = b - 1
	P = Fn10296(m, l0, o)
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
	r = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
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
	if x == 26 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn11884(m, c)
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
	Fn11859(m, 18)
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
func Fn10615(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, _consts[58]))
	if I != 0 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if K != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	L = Fn10296(m, l0, l)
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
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
	if w == 26 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn11884(m, c)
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
	Fn11859(m, 18)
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
func Fn10618(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, _consts[58]))
	if I != 0 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if K != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	L = Fn10296(m, l0, l)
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
	p = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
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
	if w == 26 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn11884(m, c)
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
	Fn11859(m, 18)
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
func Fn10675(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn9550(m)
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
	Fn12035(m, G)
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
	Fn9570(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11103(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12036(m, b+56)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn12036(m, b+72)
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
	s = Fn11104(m, l0, l1)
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
	Fn12105(m, 8, 8750807, 0)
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
func Fn11461(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, p, q, A, c, h, i, B, j, C, e, r, D, E, s, t int32
	var f, F, k, u, v, G, H, g, l, n, d, I, o, w, x, y int32
	z = *(*int32)(unsafe.Add(a, _consts[81]))
	p = *(*int32)(unsafe.Add(a, _consts[68]))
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
	E = *(*int32)(unsafe.Add(a, _consts[81]))
	s = E*12 + 96
	t = *(*int32)(unsafe.Add(a, _consts[68]))
	if t == 75658772 {
		goto g
	}
	m.StepsLeft = b - 1
	v = Fn9575(m, t, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = v
	H = *(*int32)(unsafe.Add(a, _consts[81]))
	g = H
	l = v
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = g + 8
	n = 12
	d = l + g*n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	base.MemoryFill(m, d+n, int32(0), int32(84))
	I = *(*int32)(unsafe.Add(a, _consts[68]))
	o = base.I32_div_s(d-I, n)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	w = o
	x = o + 1
h:
	*(*int32)(unsafe.Add(a, _consts[82])) = x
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
	C = *(*int32)(unsafe.Add(a, _consts[68]))
	e = base.I32_div_s(0-(C+i), int32(12))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	r = e + 1
	D = *(*int32)(unsafe.Add(a, _consts[82]))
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
	f = Fn9574(m, s)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = f
	k = *(*int32)(unsafe.Add(a, _consts[81]))
	u = k * 12
	if u == 0 {
		g = k
		l = f
		goto b
	}
	base.MemoryCopy(m, f, int32(75658772), u)
	g = k
	l = f
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn11563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn11565(m, O, s, l0, 0, l3)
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
	Fn11497(m, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn9571(m, H)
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
	Fn11565(m, A, n, l0, E, l3)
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
func Fn11574(m *base.Module, l0 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[83]))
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
	Fn11562(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak&-524297 | 8
	m.StepsLeft = b - 1
	al = Fn11496(m, d, l0)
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
	aa = Fn11537(m, Y, Z)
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
	Fn11536(m, ac)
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
	ah = Fn11555(m, ae, af, ag, t, t)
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
	S = Fn11560(m, Q, R)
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
	Fn11561(m, U, V, W)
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
	s = Fn11576(m, q, J, r, K)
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
	Fn11577(m, q, N, r, O, s)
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
	G = 75657880
	H = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = p << 8 >> 31 & j
	m.StepsLeft = b - 1
	Fn11574(m, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		*(*int32)(unsafe.Add(a, _consts[84])) = H
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn11749(m *base.Module, l0 int32) int32 {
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
	c = Fn11440(m, v)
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
	Fn11448(m, c)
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
		O = Fn11997(m, d+16, N)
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
func Fn11820(m *base.Module, l0 int32) int32 {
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
	e = Fn11816(m, W)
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
	Fn11818(m, e, l0)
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
	s = Fn11509(m, 75658612, G)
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
	c = Fn11816(m, g)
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
	T = Fn9660(m, d, S)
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
	B = Fn11706(m, l0)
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
	E = Fn11820(m, l0)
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
	l = Fn9552(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.MemoryCopy(m, l, f, int32(48))
	K = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	L = Fn11820(m, K)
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
	Fn11705(m, c, l)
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
func Fn12138(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = *(*int32)(unsafe.Add(a, _consts[12]))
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
	J = *(*int32)(unsafe.Add(a, _consts[9]))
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
	D = *(*int32)(unsafe.Add(a, _consts[85]))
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
func Fn12190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn12226(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, z, A, B, C, D, E, F, g, G, h, H, I, i, J, K int32
	var L, N, j, k, l, n, O, P, o, Q, R, S, c, p, T, Z int32
	var q, aa, ab, r, U, V, s, t, u, f, W, v, w, ac, ad, X int32
	var x, y, Y, ae, e int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		e = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = base.I32_rotl(A, int32(15))
	C = A ^ 15104
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D != 0 {
		goto f
	}
	i = C
	J = B
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = i * 81
	N = 7
	j = 5
	k = base.I32_rotl(L+base.I32_rotl(J+i*9, N)*j, N) * j
	l = k ^ L + base.I32_rotl(k, int32(14))
	n = l ^ k + base.I32_rotl(l, int32(26))
	O = n ^ l + base.I32_rotl(n, j)
	P = O ^ n + base.I32_rotl(O, int32(24))
	o = z - 1
	Q = P & o
	R = K + Q*20
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		e = d
		goto a
	}
	c = R
	p = 0
	T = S
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T != P|-2147483648 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(Z == 0)|base.B2i32(q != l1) != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab == 0 {
		goto d
	}
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(r == 0)|base.B2i32(r != U) != 0 {
		v = r
		w = U
		goto e
	}
	V = 1
	s = q + V
	t = l1 + V
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if f == 0 {
		v = f
		w = u
		goto e
	}
	W = 1
	if f == u {
		s = s + W
		t = t + W
		goto i
	}
	v = f
	w = u
e:
	if v-w != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad == 0 {
		goto d
	}
b:
	X = p + (Q + 1)
	if X&o != 0 {
		goto j
	}
	x = K
k:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		e = d
		goto a
	}
	Y = p + 1
	if uint32(Y) <= uint32((X-y)&o) {
		c = x
		p = Y
		T = y
		goto h
	}
	e = d
a:
	m.StepsLeft = b
	return e
f:
	E = D
	F = C
	g = l1 + 1
	G = B
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = (F + E&255) * 9
	H = base.I32_rotl(h+G, int32(7)) * 5
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if I != 0 {
		E = I
		F = h
		g = g + 1
		G = H
		goto l
	}
	i = h
	J = H
	goto g
m:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = ae
	goto a
d:
	goto m
j:
	x = c + 20
	goto k
}
func Fn12278(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, y, d, z, A, B, C, n, D, E, F, G, H, I, J, K int32
	var o, f, c, e, i, p, j, q, r, s, k, L, t, N, O, P int32
	var g, u, Q, R, S, v, l, w, T, h, U, V int32
	x = *(*int32)(unsafe.Add(b, uint32(l0)+360))
	y = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	d = m.T0[y].(func(*base.Module, int32) int32)(m, 10)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	C = *(*int32)(unsafe.Add(b, uint32(B)+16))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if 10 <= uint32((n-48)&255) {
		h = d
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(n)
	m.StepsLeft = a - 1
	Fn12330(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	F = *(*int32)(unsafe.Add(b, uint32(E)+16))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if G != 46 {
		h = d
		goto b
	}
	H = 46
	*(*uint8)(unsafe.Add(b, uint32(d)+1)) = uint8(H)
	m.StepsLeft = a - 1
	Fn12330(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	K = *(*int32)(unsafe.Add(b, uint32(J)+16))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if 9 < uint32((o-48)&255) {
		goto f
	}
	if x&524288 != 0 {
		goto g
	}
	f = 50000
h:
	c = 10
	e = d
	i = 2
	p = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = i + 1
	if j < c {
		goto j
	}
	if 0 < c {
		goto k
	}
	k = 1
l:
	L = *(*int32)(unsafe.Add(b, _consts[85]))
	m.StepsLeft = a - 1
	t = m.T0[L].(func(*base.Module, int32, int32) int32)(m, e, k)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t != 0 {
		g = t
		u = k
		goto c
	}
	m.StepsLeft = a - 1
	Fn12320(m, l0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = e
b:
	U = *(*int32)(unsafe.Add(b, _consts[9]))
	m.StepsLeft = a - 1
	m.T0[U].(func(*base.Module, int32))(m, h)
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
	m.StepsLeft = a - 1
	Fn12320(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	T = 0
	*(*uint8)(unsafe.Add(b, uint32(l+w))) = uint8(T)
	m.StepsLeft = a
	return l
f:
	l = d
	w = 2
	goto d
g:
	f = 10000000
	goto h
m:
	l = g
	w = j
	goto d
c:
	*(*uint8)(unsafe.Add(b, uint32(g+i))) = uint8(p)
	m.StepsLeft = a - 1
	Fn12330(m, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	S = *(*int32)(unsafe.Add(b, uint32(R)+16))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if uint32((v-48)&255) < 10 {
		c = u
		e = g
		i = j
		p = v
		goto i
	}
	goto m
j:
	g = e
	u = c
	goto c
n:
	m.StepsLeft = a - 1
	Fn12325(m, l0, 110, 8620859)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = e
	goto b
k:
	if uint32(f) <= uint32(c) {
		goto n
	}
	q = 1
	r = int32(uint32(c+q) >> (uint(q) % 32))
	if f-r < c {
		goto o
	}
	s = r + c
p:
	k = s
	goto l
o:
	s = f
	goto p
}
func Fn12297(m *base.Module, l0 int32) {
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
	P = Fn12327(m, l0)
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
	x = Fn12327(m, l0)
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
	D = Fn12327(m, l0)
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
	Fn12269(m, l0)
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
	Fn12270(m, l0)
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
func Fn12444(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn12632(m, T, u, v)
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
	X = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn12408(m, l1)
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
	L = Fn12436(m, f, q)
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
func Fn12474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn12632(m, J, l1, l2)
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
	O = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn12408(m, c)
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
	A = *(*int32)(unsafe.Add(a, _consts[12]))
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 24100944
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	m.StepsLeft = b - 1
	p = Fn12618(m, l1, l2)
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
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	if D == q {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, _consts[14]))
	if E == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[14]))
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
	H = Fn12445(m, l0, c)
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
func Fn12503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, k, l, f, d, n, o, e, g, p, q, r, s, z, A int32
	var h, t, B, C, D, E, F, i, u, v, G, H, w, x, I, j int32
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	l = 0
	if l0 == l {
		e = l
		goto a
	}
	f = 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = 255
	if base.B2i32(uint32((d-48)&n) < 10)|base.B2i32(uint32((d&223-65)&n) < 26)|(base.B2i32(d == 95)|base.B2i32(uint32(d-45) < 2))|base.B2i32(d == 126) != 0 {
		e = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o&1 != 0 {
		goto j
	}
	if o&4 == 0 {
		goto e
	}
	if base.I32_extend8_s(d) < 33 {
		e = f
		goto a
	}
	switch d - 34 {
	case 0, 26, 28, 58, 60, 62, 89, 90, 91, 93:
		e = f
		goto a
	default:
	}
e:
	e = 0
a:
	if e != 0 {
		goto b
	}
	g = k - 33
	if 31 < uint32(g) {
		goto d
	}
	if int32(1)<<(uint(g)%32)&-704622615 != 0 {
		goto b
	}
	if g != 4 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((p-48)&255) < 10 {
		goto f
	}
	switch p - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto f
	default:
	}
d:
	if l0 != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	j = 0
g:
	m.StepsLeft = b
	return j
b:
	if k == 37 {
		goto m
	}
	r = 1
n:
	c = c + r
	goto i
j:
	switch d - 91 {
	case 0, 1, 2, 3, 5, 32, 33, 34:
		e = f
		goto a
	default:
		goto e
	}
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((q-48)&255) < 10 {
		goto b
	}
	switch q - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto b
	default:
		goto d
	}
m:
	r = 3
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto o
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = c - h
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if B&2 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	E = Fn12502(m, h, t)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	i = E
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	u = -1
	if i == 0 {
		j = u
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if v != 0 {
		goto s
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	x = Fn12618(m, w, c-w)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = x
	if x == 0 {
		j = u
		goto g
	}
	goto l
o:
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto p
	}
c:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	C = Fn12618(m, h, t)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	i = C
	goto r
s:
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto h
	goto h
}
func Fn12585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = Fn12145(m, K, l2, l1)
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
	x = Fn12132(m, 4000)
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
	y = Fn12180(m, l0, 0)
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
func Fn12890(m *base.Module, l0 int32, l1 int32) int32 {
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
	ai = 8710686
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
	al = 8995212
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
	e = Fn12483(m, c, 8717076)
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
	aC = 8732854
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
	aF = 8995212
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
	aK = 8564194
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
	bl = Fn12890(m, bk, l1)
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
	bo = Fn12890(m, bn, l1)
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
	ac = 8436570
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
	af = 8995212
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
	Fn12447(m, c)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn12408(m, c)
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
	bb = *(*int32)(unsafe.Add(b, _consts[9]))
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
	Fn12447(m, c)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn12408(m, c)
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
func Fn13070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	y = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn12199(m, o, l, n, 16, 0)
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
	G = *(*int32)(unsafe.Add(a, _consts[9]))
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
	J = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn12199(m, u, s, t, 16, 0)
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
func Fn13118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	y = Fn13341(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13322(m, l0, 8727792)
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
	g = Fn13330(m, l0, e)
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
	Fn13334(m, l0, d, l2)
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
	I = Fn13882(m, H, d, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+416)) = I
e:
	h = 0
	m.StepsLeft = a - 1
	J = Fn13341(m, l0, h, h)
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
	s = Fn26286(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = r
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = -1
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 0
	t = d + s + base.B2i32(l2 != s)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = t
	m.StepsLeft = a - 1
	L = Fn26286(m, t)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = L
	m.StepsLeft = a - 1
	N = Fn13385(m, l0, l1, c+4)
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
	Fn13322(m, l0, 8395940)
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
	w = Fn13341(m, l0, l2, 0)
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
	Q = Fn13341(m, l0, l2, u)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13322(m, l0, 8395940)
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
	Fn13327(m, l0, i)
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
func Fn13612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, E, e, s, t, k, u, l, F, G, g, v, H, I, w, J int32
	var x, n, f, c, y, o, K, p, i, z, q, j, A, L, B, C int32
	var N, O, P, Q, d int32
	var D, r, R, S int64
	h = l2
	E = m.G0
	e = E + -64
	m.G0 = e
	if l4 != 0 {
		goto e
	}
	s = 1
f:
	if s != 0 {
		goto g
	}
	if l3&1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	F = Fn13574(m, l1, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if J&8 != 0 {
		goto j
	}
k:
	x = 0
	n = l0 + 8
	if n != 0 {
		goto l
	}
m:
	d = x
a:
	m.G0 = e - -64
	m.StepsLeft = b
	return d
e:
	s = base.B2i32(l1 == 0) | base.B2i32(uint32((h-260)&65535) < 65533)
	goto f
g:
	t = 0
	k = l0 + 8
	if k != 0 {
		goto n
	}
o:
	d = t
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k))) = 18
	goto o
h:
	u = 0
	l = l0 + 8
	if l != 0 {
		goto p
	}
q:
	d = u
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l))) = 24
	goto q
c:
	d = 0
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	g = l0 + 8
	if l1 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	v = Fn13542(m, l1)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	I = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = I
s:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
d:
	goto c
r:
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 18
	w = 0
	goto s
t:
	f = l0 + 8
	m.StepsLeft = b - 1
	c = Fn26299(m, 48)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto u
	}
	o = 0
	m.StepsLeft = b - 1
	K = Fn26286(m, l4)
	a = m.M
	b = m.StepsLeft
	p = K + 1
	m.StepsLeft = b - 1
	i = Fn26299(m, p)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(i == o)|base.B2i32(p == o) == o {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		goto x
	}
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(h)
	j = c + 32
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	S = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S - r
	m.StepsLeft = b - 1
	A = Fn13558(m, l0, l1, 8324, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if A != 0 {
		d = A
		goto a
	}
	if c != 0 {
		goto y
	}
z:
	goto c
j:
	if h == 258 {
		goto A
	}
	D = 28
B:
	if h == 257 {
		goto C
	}
	r = D
D:
	R = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if uint64(r) <= uint64(R) {
		goto t
	}
	goto k
A:
	D = 24
	goto B
C:
	r = 20
	goto D
l:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(n))) = 28
	goto m
u:
	y = 0
	if f != 0 {
		goto E
	}
F:
	d = y
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f))) = 14
	goto F
v:
	base.MemoryCopy(m, i, l4, p)
	goto w
x:
	z = 0
	if f != 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	d = z
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f))) = 14
	goto H
y:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	C = Fn26286(m, B)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto I
	}
J:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn26300(m, N)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	Fn26300(m, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn13610(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	goto z
I:
	base.MemoryFill(m, B, int32(0), C)
	goto J
}
func Fn13824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = 24281088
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
	r = int32(*(*uint16)(unsafe.Add(b, uint32(t<<(uint(e)%32)+(p&15+int32(uint32(p)>>(uint(q)%32)))<<(uint(e)%32))+uint32(_consts[86]))))
	s = 128
	u = r ^ s
	*(*uint8)(unsafe.Add(b, uint32(l1)+1)) = uint8(u)
	v = int32(uint32(r)>>(uint(q)%32)) ^ s
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(v)
	return l
d:
	f = int32(uint32(a)>>2)&1073741820 + 24275072
	goto b
e:
	c = 24275360
	d = -2048
	goto a
f:
	c = 24275776
	d = -3072
	goto a
g:
	c = 24275920
	d = -4992
	goto a
h:
	c = 24280976
	d = -10112
	goto a
i:
	return -1
j:
	return -1
k:
	return -2
}
func Fn13855(m *base.Module, l0 int32, l1 int32) int32 {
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
		c = 24760732
		goto b
	}
	if 367 < uint32(l1-65024) {
		goto i
	}
	a = 24760736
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
	q = int32(*(*uint16)(unsafe.Add(e, uint32(r<<(uint(d)%32)+(p&15+int32(uint32(p)>>(uint(f)%32)))<<(uint(d)%32))+uint32(_consts[87]))))
	s = q<<(uint(f)%32) | int32(uint32(q)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(e, uint32(l0))) = uint16(s)
	return l
c:
	c = int32(uint32(l1)>>2)&1073741820 + 24754688
	goto b
d:
	a = 24754752
	b = -128
	goto a
e:
	a = 24754912
	b = -2048
	goto a
f:
	a = 24755088
	b = -2304
	goto a
g:
	a = 24755248
	b = -3072
	goto a
h:
	a = 24755504
	b = -4992
	goto a
i:
	return -1
j:
	return -1
}
func Fn13894(m *base.Module, l0 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = -4294967295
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
func Fn14245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, E, b, c, w, x, y, z, A, d, F, G, H, B, C, D int32
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	f = e & 255
	if 0 <= e {
		b = f
		c = l1
	} else {
		g = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
		h = f<<7&16256 | g&127
		if 0 <= g {
			b = h
			c = l1 + 1
		} else {
			i = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
			j = i&127 | h<<7
			if 0 <= i {
				b = j
				c = l1 + 2
			} else {
				k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
				l = k&127 | j<<7
				if 0 <= k {
					b = l
					c = l1 + 3
				} else {
					n = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
					o = n&127 | l<<7
					if 0 <= n {
						b = o
						c = l1 + 4
					} else {
						p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
						q = p&127 | o<<7
						if 0 <= p {
							b = q
							c = l1 + 5
						} else {
							r = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
							s = r&127 | q<<7
							if 0 <= r {
								b = s
								c = l1 + 6
							} else {
								t = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
								u = 7
								v = t&127 | s<<(uint(u)%32)
								if 0 <= t {
									b = v
									c = l1 + u
								} else {
									E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
									b = E&127 | v<<7
									c = l1 + 8
								}
							}
						}
					}
				}
			}
		}
	}
	w = c + 1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(b) <= uint32(x) {
		y = 4
		z = b - l1 + w
		if uint32(z) <= uint32(y) {
			A = y
		} else {
			A = z
		}
		D = A
	} else {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
		F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		G = *(*int32)(unsafe.Add(a, uint32(F)+40))
		H = base.I32_rem_u_s(b-d, G-4)
		B = d + H
		if uint32(x) < uint32(B) {
			C = d
		} else {
			C = B
		}
		D = w - l1 + C + 4
	}
	return D & 65535
}
func Fn14317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = *(*int32)(unsafe.Add(b, _consts[89]))
	if t != 0 {
		goto e
	}
f:
	j = d*60 + 16
	m.StepsLeft = a - 1
	c = Fn13931(m, base.I64_extend_i32_u(j))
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
	Fn14275(m, p)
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
	x = Fn14390(m, l0, e, l0+48, D)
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
	g = Fn14389(m, e)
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
	y = Fn14391(m, e, f+8)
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
func Fn14330(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, e, i, t, j, k, u, v, w, x, l, y, z, n, A int32
	var o, B, g, C, D, E, d, F, f, G, H, I, p, J, q, K int32
	var r, L, h int32
	s = m.G0
	c = s - 32
	m.G0 = c
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if 19 <= e {
		goto c
	}
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(j)
	k = 1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	*(*uint16)(unsafe.Add(a, uint32(l0+e<<(uint(k)%32)+72))) = uint16(u)
	v = e + k
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	x = w & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(x)
	l = l0 + 120
	y = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l+e<<2))) = y
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(j)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = l0 + 116
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	m.StepsLeft = b - 1
	o = Fn14337(m, z, l1, n, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	q = o
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	r = K - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(r)
	L = *(*int32)(unsafe.Add(a, uint32(l+base.I32_extend8_s(r)<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = L
	h = q
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8964847
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 79632
	*(*int32)(unsafe.Add(a, uint32(c))) = 8583499
	i = 11
	m.StepsLeft = b - 1
	Fn13920(m, i, 8838207, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = i
		goto b
	}
a:
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	if C != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(g)+72))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if F&32 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn13977(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8964847
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 79646
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8583499
	p = 11
	m.StepsLeft = b - 1
	Fn13920(m, p, 8838207, c+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = p
	goto e
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if D == E {
		h = 0
		goto b
	}
	goto g
h:
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = H - 1
	goto i
}
func Fn14424(m *base.Module, l0 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[90]))
	if j != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, _consts[94]))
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
	k = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = 75669840
		p = *(*int32)(unsafe.Add(a, _consts[92]))
		*(*int32)(unsafe.Add(a, _consts[92])) = p - l
		q = 75669876
		r = *(*int32)(unsafe.Add(a, _consts[93]))
		*(*int32)(unsafe.Add(a, _consts[93])) = r - 1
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
	C = *(*int32)(unsafe.Add(a, _consts[90]))
	if C != 0 {
		goto n
	}
o:
	K = *(*int32)(unsafe.Add(a, _consts[94]))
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
	Fn13925(m, d, c)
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
	D = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 75669840
	H = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = H - E
	I = 75669876
	J = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = J - 1
	goto o
}
func Fn14489(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[90]))
	if s != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[95]))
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
	q = Fn13945(m, h, 16)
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
	t = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	i = m.T0[t].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(v) <= 15 {
		goto h
	}
i:
	j = *(*int64)(unsafe.Add(a, _consts[98]))
	if j <= 0 {
		goto d
	}
	k = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	l = base.I64_extend_i32_s(i)
	if j-l <= k {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 0
d:
	w = *(*int32)(unsafe.Add(a, _consts[95]))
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
	y = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[92]))
	e = z + B
	*(*int32)(unsafe.Add(a, _consts[92])) = e
	C = *(*int32)(unsafe.Add(a, _consts[100]))
	if uint32(C) < uint32(e) {
		goto k
	}
l:
	D = 75669876
	E = *(*int32)(unsafe.Add(a, _consts[93]))
	f = E + 1
	*(*int32)(unsafe.Add(a, _consts[93])) = f
	F = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(f) <= uint32(F) {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = f
	c = d
	goto c
h:
	*(*int32)(unsafe.Add(a, _consts[97])) = 16
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[99])) = 1
	n = *(*int64)(unsafe.Add(a, _consts[102]))
	if base.B2i32(n == 0)|base.B2i32(k < n-l) != 0 {
		goto d
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, _consts[100])) = e
	goto l
}
func Fn14547(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, e, i, j, b, k, d, l, n, o, p, q, f, g, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N int32
	_, _, _ = s, F, H
	h = m.G0
	e = h - 112
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if j != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = l2
	m.StepsLeft = c - 1
	d = Fn14000(m, b, l1, l2)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	q = p + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(q)
	f = l0 + 204
	g = 100
	base.MemoryCopy(m, e, f, g)
	base.MemoryFill(m, f, int32(0), g)
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r | 2
	m.StepsLeft = c - 1
	s = Fn14144(m, l0, d)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	u = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(u) <= uint32(d) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(v) <= uint32(d) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(d) < uint32(x) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
c:
	base.MemoryCopy(m, f, e, int32(100))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	N = L - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(N)
b:
	m.G0 = e + 112
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if n == 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o + 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 18
	goto h
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if z != 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, _consts[90]))
	if B != 0 {
		goto j
	}
k:
	J = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = c - 1
	m.T0[J].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d
	goto c
i:
	m.StepsLeft = c - 1
	Fn13925(m, b, d)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
j:
	C = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = c - 1
	D = m.T0[C].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 75669840
	G = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = G - D
	H = 75669876
	I = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = I - 1
	goto k
}
func Fn14856(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	J = Fn14056(m, b)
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
	p = Fn14081(m, l0, 40)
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
	i = Fn14290(m, b, d, x)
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
	D = Fn14056(m, b)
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
	Fn13989(m, b)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn14890(m *base.Module, l0 int32, l1 int64) {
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
func Fn14921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	c = Fn13931(m, base.I64_extend_i32_s(g))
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
	x = int32(*(*int8)(unsafe.Add(b, uint32(h)+uint32(_consts[103]))))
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
	A = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[104]))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[104]))))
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
	Fn14060(m, l0)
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
	C = *(*int32)(unsafe.Add(b, _consts[90]))
	if C != 0 {
		goto u
	}
v:
	K = *(*int32)(unsafe.Add(b, _consts[94]))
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
	D = *(*int32)(unsafe.Add(b, _consts[91]))
	m.StepsLeft = a - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 75669840
	H = *(*int32)(unsafe.Add(b, _consts[92]))
	*(*int32)(unsafe.Add(b, _consts[92])) = H - E
	I = 75669876
	J = *(*int32)(unsafe.Add(b, _consts[93]))
	*(*int32)(unsafe.Add(b, _consts[93])) = J - 1
	goto v
}
func Fn14924(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, o, p, u, v, w, x, i, c, k, y, z, q, f, A int32
	var B, C, D, r, E, F, G, g, s, H, I, l, J, h, K int32
	var t, L, N, d int64
	var n float64
	_, _ = D, F
	j = 0
	t = 0
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == j {
		i = j
		goto c
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	p = 514
	if o&p != p {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if u != 1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = v
c:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if k&36 != 0 {
		goto f
	}
	if k&8 != 0 {
		goto g
	}
	if k&18 == 0 {
		d = t
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		d = t
		goto a
	}
	z = m.G0
	q = 16
	f = z - q
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	m.StepsLeft = b - 1
	D = Fn14104(m, A, f+8, B, C)
	a = m.M
	b = m.StepsLeft
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + q
	d = N
a:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	F = Fn13988(m, E, i, -1, r, -1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	g = base.I32_wrap_i64(d)
	if g != 0 {
		goto h
	}
	s = -1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if I&1 != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
d:
	if o&1 != 0 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn13938(m, e, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		i = w
		goto c
	}
e:
	m.StepsLeft = b
	return
f:
	L = *(*int64)(unsafe.Add(a, uint32(c)))
	d = L
	goto a
g:
	n = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(n, float64(-9.223372036854775e+18)) != 0 {
		goto l
	}
	if base.F64_gt(n, float64(9.223372036854775e+18)) != 0 {
		goto m
	}
	d = base.I64_trunc_sat_f64_s(n)
	goto a
l:
	d = int64(-9223372036854775807 - 1)
	goto a
m:
	d = 9223372036854775807
	goto a
h:
	s = g
	goto i
j:
	switch g - 100 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	if g == 516 {
		h = 8895306
		goto b
	}
	l = g & 255
	if base.B2i32(28 < uint32(l))|int32(1)<<(uint(l)%32)&21037060 != 0 {
		h = 8542802
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[105])))
	h = J
b:
	m.StepsLeft = b - 1
	Fn14058(m, l0, h, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	goto k
o:
	h = 8724712
	goto b
n:
	h = 8724456
	goto b
}
func Fn15026(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8969306)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16184(m, 13, 786690, f, f)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8969306)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16184(m, 13, 225, h, h)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8969306)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16184(m, 13, 226, i, i)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8969351)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 13, 223, j, j)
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
func Fn15057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[106]))))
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
	W = Fn15053(m, l3, c+47, w)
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
	z = Fn15256(m, g, 11, 8843230, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 10
	m.StepsLeft = a - 1
	B = Fn15053(m, l3, g, h)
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
	D = Fn15256(m, j, 11, 8843238, c+16)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 6
	m.StepsLeft = a - 1
	F = Fn15053(m, l3, j, k)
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
	L = Fn15053(m, l3, 8838876, 1)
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
	O = Fn15053(m, l3, c+47, 1)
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
	J = Fn15053(m, l3, c+47, n)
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
	Q = Fn15256(m, q, 11, 8844844, c+32)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 3
	m.StepsLeft = a - 1
	S = Fn15053(m, l3, q, r)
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
	U = Fn15053(m, l3, 8838832, u)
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
func Fn15208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, c, o, F, G, H, I, p, J, K, q, f, e, L, N int32
	var O, r, s, P, Q, R, S, t, T, U, V, g, j, W, u, v int32
	var w, k, x, l, y, X, z, Y, Z, h, aa, A, B, C, D, n int32
	var i int32
	_ = U
	E = m.G0
	d = E - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto e
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G != 0 {
		goto d
	}
	if l2 != 0 {
		goto g
	}
h:
	if l0 == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	p = I
j:
	m.StepsLeft = b - 1
	J = Fn15233(m, p, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = J
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
b:
	i = 0
	goto c
d:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if l2 == q {
		goto k
	}
	f = l1
	e = l2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != 0 {
		goto m
	}
n:
	g = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	W = base.B2i32(j == 10)
	if j == 10 {
		v = g
		goto p
	}
	u = g + 1
	if e != u {
		g = u
		goto o
	}
	v = e
p:
	w = v + W
	if w != 0 {
		goto q
	}
	D = f
	n = e
r:
	if j == 10 {
		goto s
	}
t:
	if n != 0 {
		f = D
		e = n
		goto l
	}
	i = 1
	goto c
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if F != 0 {
		goto d
	}
	goto f
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(H == 10)
	goto h
i:
	p = 0
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	i = 1
	goto c
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N != 0 {
		goto u
	}
v:
	if l0 == 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = S
x:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 9104394
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	m.StepsLeft = b - 1
	U = Fn15250(m, t, 8520986, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto n
u:
	if l0 == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = O
z:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	P = Fn26286(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn15233(m, r, s, P, d+12)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	goto v
y:
	r = 0
	goto z
w:
	t = 0
	goto x
q:
	k = f
	x = e
	l = w
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	if l0 == y {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	z = X
C:
	m.StepsLeft = b - 1
	Y = Fn15233(m, z, k, l, d+12)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = h + aa
	A = x - h
	B = k + h
	C = l - h
	if C != 0 {
		k = B
		x = A
		l = C
		goto A
	}
	D = B
	n = A
	goto r
B:
	z = 0
	goto C
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto t
}
func Fn15293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var t, h, u, Y, Z, v, aa, ab, i, w, ac, ad, x, ae, af, y int64
	var o, p, q, ag, ah, z, r, A, ai, aj, B, ak, C, al, D, E int64
	var s int64
	var c, d, F, j, G, H, I, J, K, L, N, O, k, e, l, f int32
	var P, Q, R, S, g, n, T, U, V, W, X int32
	t = 0
	if l2 <= 0 {
		goto b
	}
	if 4 <= uint32(l2) {
		goto c
	}
	e = l0
	l = l1
	f = l2
	p = t
d:
	q = base.I64_extend_i32_u(l3)
	if f&1 != 0 {
		goto e
	}
	Q = e
	R = l
	r = p
	S = f
f:
	if f == 1 {
		s = r
		goto a
	}
	g = Q
	n = R
	T = S
	A = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	B = A + ai + aj*q
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(B)
	U = 4
	V = g + U
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	C = 32
	al = int64(*(*uint32)(unsafe.Add(a, uint32(n+U))))
	D = ak + int64(uint64(B)>>(uint(C)%64)) + al*q
	*(*uint32)(unsafe.Add(a, uint32(V))) = uint32(D)
	E = int64(uint64(D) >> (uint(C) % 64))
	W = 8
	X = T - 2
	if X != 0 {
		g = g + W
		n = n + W
		T = X
		A = E
		goto g
	}
	s = E
a:
	m.StepsLeft = b
	return base.I32_wrap_i64(s)
b:
	m.StepsLeft = b
	return 0
c:
	h = base.I64_extend_i32_u(l3)
	c = l0
	d = l1
	F = l2
	u = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	v = u + Y + Z*h
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(v)
	j = 4
	G = c + j
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(d+j))))
	i = 32
	w = aa + ab*h + int64(uint64(v)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(w)
	H = 8
	I = c + H
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(d+H))))
	x = ac + ad*h + int64(uint64(w)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(I))) = uint32(x)
	J = 12
	K = c + J
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	af = int64(*(*uint32)(unsafe.Add(a, uint32(d+J))))
	y = ae + af*h + int64(uint64(x)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(K))) = uint32(y)
	o = int64(uint64(y) >> (uint(i) % 64))
	L = 16
	N = c + L
	O = d + L
	k = F - j
	if uint32(j) <= uint32(k) {
		c = N
		d = O
		F = k
		u = o
		goto h
	}
	if k == 0 {
		s = o
		goto a
	}
	e = N
	l = O
	f = k
	p = o
	goto d
e:
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	z = p + ag + ah*q
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(z)
	P = 4
	Q = e + P
	R = l + P
	r = int64(uint64(z) >> 32)
	S = f - 1
	goto f
}
func Fn15352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a3 = Fn15315(m, l0, i+1)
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
func Fn15708(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn15079(m)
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
	p = Fn15735(m, f, g+8)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8745891)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn16184(m, 10, 524301, q, q)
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
	Fn17010(m, Z, 9104394, v)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15080(m, e)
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
	i = Fn15029(m, K, 0)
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
	s = Fn15139(m, i, d+12)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15080(m, i)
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
	u = Fn17270(m, 116)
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
	X = Fn18198(m, l0, u, h, c, W, s)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, n, 8745891)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16184(m, 10, 524301, o, o)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8745891)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16184(m, 10, 524301, r, r)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8745891)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn16184(m, 10, 524301, t, t)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = c
	goto b
}
func Fn15713(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8736069)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 10, 101, j, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = h
b:
	m.StepsLeft = a - 1
	Fn15080(m, e)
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
	c = Fn15079(m)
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
	n = Fn15735(m, B, c+8)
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
	f = Fn15029(m, H, 0)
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
	g = Fn15139(m, f, d+12)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15083(m, f)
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
	S = Fn17270(m, 116)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	V = Fn15099(m, l0, S, 16, c, U, g)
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
	Fn17012(m, X, g, 9104394, 0)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, k, 8736069)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16184(m, 10, 524301, l, l)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8736069)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16184(m, 10, 524301, o, o)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8736069)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn16184(m, 10, 109, p, p)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8736069)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn16184(m, 10, 109, q, q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = c
	goto b
}
func Fn15840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, q, aw, P, ax, r, j, Q, R, S, s, T, U, t, u int32
	var V, W, v, w, X, x, y, Y, z, A, Z, aa, ab, ac, ad, ae int32
	var af, ag, ay, B, ah, ai, C, aj, D, E, ak, F, G, al, H, I int32
	var am, an, d, c, az, aA, aB, aC, ao, J, aD, K, L, k, ap, N int32
	var g, l, n, h, O, aq, ar, i, aE, e, as, o, aF, aG, at, aH int32
	var aI, aJ, au, aK, av int32
	f = 0
	p = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	q = p - 1
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+16)))
	if aw&4 != 0 {
		goto e
	}
	if p == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l3)))
	B = *(*int32)(unsafe.Add(b, uint32(ay+q<<2)))
	ah = 0
	ai = 16
	C = int32(uint32(B) >> (uint(ai) % 32))
	if C != 0 {
		goto g
	}
	aj = ah
h:
	if C != 0 {
		goto i
	}
	D = B
j:
	E = int32(uint32(D) >> 8)
	if E != 0 {
		goto k
	}
	ak = 0
l:
	if E != 0 {
		goto m
	}
	F = D
n:
	G = int32(uint32(F) >> 4)
	if G != 0 {
		goto o
	}
	al = 0
p:
	if G != 0 {
		goto q
	}
	H = F
r:
	I = int32(uint32(H) >> 2)
	if I != 0 {
		goto s
	}
	am = 0
t:
	if I != 0 {
		goto u
	}
	an = H
v:
	d = q<<5 | base.B2i32(B != ah) | aj | ak | al | am + base.B2i32(1 < uint32(an))
c:
	m.StepsLeft = a - 1
	c = Fn17006(m, d<<2+4, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if c != 0 {
		goto w
	}
	av = f
x:
	m.StepsLeft = a
	return av
e:
	P = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if 0 < P {
		goto y
	}
	af = f
z:
	if p != 0 {
		goto A
	}
	ag = 0
B:
	d = ag
	goto c
y:
	ax = *(*int32)(unsafe.Add(b, uint32(l3)))
	r = ax
	j = q
	Q = f
	R = P
	S = f
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 0 {
		goto D
	}
	s = -1
E:
	T = 0
	U = 16
	t = *(*int32)(unsafe.Add(b, uint32(r)))
	u = int32(uint32(t) >> (uint(U) % 32))
	if u != 0 {
		goto F
	}
	V = T
G:
	W = 0
	if u != 0 {
		goto H
	}
	v = t
I:
	w = int32(uint32(v) >> 8)
	if w != 0 {
		goto J
	}
	X = W
K:
	if w != 0 {
		goto L
	}
	x = v
M:
	y = int32(uint32(x) >> 4)
	if y != 0 {
		goto N
	}
	Y = 0
O:
	if y != 0 {
		goto P
	}
	z = x
Q:
	A = int32(uint32(z) >> 2)
	if A != 0 {
		goto R
	}
	Z = 0
S:
	if A != 0 {
		goto T
	}
	aa = z
U:
	if j != 0 {
		goto V
	}
	ab = V | base.B2i32(t != W) | X | Y | Z + base.B2i32(1 < uint32(aa))
W:
	ac = (s^-1)&32 + Q + ab
	ad = 1
	ae = R - ad
	if ae != 0 {
		r = r + 4
		j = j - ad
		Q = ac
		R = ae
		S = s
		goto C
	}
	af = ac
	goto z
D:
	s = S
	goto E
F:
	V = U
	goto G
H:
	v = u
	goto I
J:
	X = 8
	goto K
L:
	x = w
	goto M
N:
	Y = 4
	goto O
P:
	z = y
	goto Q
R:
	Z = 2
	goto S
T:
	aa = A
	goto U
V:
	ab = T
	goto W
A:
	ag = af
	goto B
f:
	d = 0
	goto c
g:
	aj = ai
	goto h
i:
	D = C
	goto j
k:
	ak = 8
	goto l
m:
	F = E
	goto n
o:
	al = 4
	goto p
q:
	H = G
	goto r
s:
	am = 2
	goto t
u:
	an = I
	goto v
a:
	m.StepsLeft = a
	return 0
w:
	aA = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if aA <= 0 {
		goto X
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l3)))
	aC = *(*int32)(unsafe.Add(b, uint32(aB)))
	ao = aC & 1
Y:
	if ao == 0 {
		o = f
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if J <= 0 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l3)))
	K = 0
	L = J
	k = J << 5
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = L - 1
	N = *(*int32)(unsafe.Add(b, uint32(aD+ap<<2)))
	if N != 0 {
		goto ab
	}
	i = K
ac:
	if 1 < L {
		K = i
		L = ap
		k = k - 32
		goto aa
	}
	if i <= 0 {
		e = i
		goto d
	}
	aE = *(*int32)(unsafe.Add(b, uint32(c)))
	if 661 < aE {
		o = 0
		goto b
	}
	e = i
d:
	if d < e {
		goto ad
	}
	*(*int32)(unsafe.Add(b, uint32(c+e<<2))) = -1
	as = e + 1
	if as != 0 {
		goto ae
	}
	o = as
b:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8627824)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = a - 1
	Fn16184(m, 3, 106, at, at)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	au = o
af:
	m.StepsLeft = a - 1
	Fn17010(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	av = au
	goto x
ae:
	m.StepsLeft = a - 1
	aI = Fn15837(m, l0, l1, l2, c, l4)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	au = aI
	goto af
X:
	ao = 0
	goto Y
Z:
	e = 0
	goto d
ab:
	g = K
	l = -2147483648
	n = 32
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l&N != 0 {
		goto ah
	}
	h = g
ai:
	if N&int32(uint32(l)>>1) != 0 {
		goto aj
	}
	O = h
ak:
	aq = 2
	ar = n - aq
	if ar != 0 {
		g = O
		l = int32(uint32(l) >> (uint(aq) % 32))
		n = ar
		goto ag
	}
	i = O
	goto ac
ah:
	if g <= d {
		goto al
	}
am:
	h = g + 1
	goto ai
al:
	*(*int32)(unsafe.Add(b, uint32(c+g<<2))) = k + n - 33
	goto am
aj:
	if h <= d {
		goto an
	}
ao:
	O = h + 1
	goto ak
an:
	*(*int32)(unsafe.Add(b, uint32(c+h<<2))) = k + n - 34
	goto ao
ad:
	o = e + 1
	goto b
}
func Fn16348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, t, e, u, v, h, w, i, x, y, z, j, A, f, B, C int32
	var k, D, E, l, g, F, G, n, H, I, o, p, J, q, K, L int32
	var r, N, O, P, Q, R, s, S, c int32
	d = 0
	t = m.G0
	e = t - 16
	m.G0 = e
	if l4 < d {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8689346)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn16184(m, 6, 786690, s, s)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = d
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8689346)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16184(m, 6, 221, h, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		c = d
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	i = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	x = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if x == i {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(b, uint32(f)+68))
	if E != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	O = Fn16350(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
	goto b
e:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8689346)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 6, 148, j, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = d
	goto b
f:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8689346)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16184(m, 6, 131, k, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = d
	goto b
g:
	l = *(*int32)(unsafe.Add(b, uint32(f)+88))
	if l != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8689346)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16184(m, 6, 189, n, n)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = d
	goto b
j:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	if g != 1 {
		goto k
	}
	o = 0
l:
	m.StepsLeft = a - 1
	p = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, I, l1, e+12, o+l4, l3, l4)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p == 0 {
		c = d
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if q < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = q
	c = p
	goto b
h:
	g = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if 0 < g {
		goto j
	}
	goto i
k:
	o = g
	goto l
m:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8689346)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16184(m, 6, 189, r, r)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn16523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	A = Fn16186(m)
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
	F = Fn16188(m)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8402342)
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
	n = 9104394
i:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(e))) = J
	m.StepsLeft = a - 1
	Fn16184(m, 6, 234, 8522234, e)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	L = Fn16189(m)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8402342)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16184(m, 6, 134, g, g)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, i, 8402342)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 6, 188, j, j)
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
	Q = Fn16519(m, l0, l3, l4)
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
	S = Fn16522(m, l0, l1, l2)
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
func Fn16581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn16641(m, e)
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
	T = Fn16558(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn17010(m, V, 9104394, 0)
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
	O = Fn16640(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn15687(m, O, c+12, 0, 1)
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
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, k, 8404197)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn16184(m, 6, 224, l, l)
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
	g = Fn16556(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	h = Fn15284(m, C)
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
	G = Fn15943(m, E, F, 2, c+12, h)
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
	Fn15288(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	w = Fn16637(m, e)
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
	t = Fn16640(m, e)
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
func Fn16623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn16627(m, l0)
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
	R = Fn15068(m, i, l1)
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
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8700919)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = b - 1
	Fn16184(m, 6, 786691, o, o)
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
	p = *(*int32)(unsafe.Add(a, _consts[107]))
	if p != 0 {
		goto u
	}
	k = 15
v:
	g = k
	l = k<<2 + 58523020
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= 15 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	N = Fn17718(m, L, g-16)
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
	P = Fn26286(m, r)
	a = m.M
	b = m.StepsLeft
	if P != j {
		goto e
	}
	m.StepsLeft = b - 1
	Q = Fn17032(m, r, l2, j)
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
	J = Fn26286(m, l2)
	a = m.M
	b = m.StepsLeft
	j = J
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto t
u:
	m.StepsLeft = b - 1
	q = Fn17717(m, p)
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
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, v, 8700919)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = b - 1
	Fn16184(m, 6, 156, w, w)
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
func Fn16951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn17011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = *(*int32)(unsafe.Add(b, _consts[108]))
	if i != 9844 {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(b, _consts[109])))
	if v == 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	k = Fn26299(m, l2)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, l3, l4, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 786688, n, n)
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
	f = *(*int32)(unsafe.Add(b, _consts[108]))
	if f != 9844 {
		goto l
	}
	if l2 == 0 {
		goto m
	}
	p = int32(*(*uint8)(unsafe.Add(b, _consts[109])))
	if p == 0 {
		goto n
	}
o:
	m.StepsLeft = a - 1
	g = Fn26299(m, l2)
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
	*(*uint8)(unsafe.Add(b, _consts[109])) = uint8(q)
	goto o
f:
	if l1 != 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(b, _consts[110]))
	if h != 9846 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn26300(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
p:
	m.StepsLeft = a - 1
	Fn17013(m, l0, l1)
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
	Fn17013(m, l0+l2, l1-l2)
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
	l = *(*int32)(unsafe.Add(b, _consts[110]))
	if l != 9846 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn26300(m, l0)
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
	*(*uint8)(unsafe.Add(b, _consts[109])) = uint8(w)
	goto j
s:
	base.MemoryCopy(m, e, l0, l1)
	goto t
u:
	m.StepsLeft = a - 1
	Fn17013(m, l0, l1)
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
func Fn17384(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, F, s, t, G, H, I, J, K, L, u, N, O, P, j, Q int32
	var R, S, T, U, V, W, X, Y, l, Z, aa, ab, ac, ad, ae, af int32
	var ag, c, d, e, ah, v, g, n, ai, aj, ak, o, al, am, w, an int32
	var x, ao, y, h, p, ap, aq, ar, q, as, at, au, z, av, A, aw int32
	var B, C, i, r, ax, ay, az, k, D, aA, E int32
	_, _ = al, at
	f = 0
	if l0 == f {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	H = Fn17280(m, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 24 {
		goto g
	}
	u = 24
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N+u)))
	j = O
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	R = Fn17280(m, Q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 22 {
		goto j
	}
k:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	l = X
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	aa = Fn17280(m, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 22 {
		goto m
	}
n:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	c = j
	d = l
	e = ag
c:
	if e == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	v = ah
p:
	if 0 < v {
		goto q
	}
r:
	if c == 0 {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	y = ao
t:
	if 0 < y {
		goto u
	}
v:
	if d == 0 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aw
x:
	if B <= 0 {
		goto b
	}
	if l0 != 0 {
		goto y
	}
	C = 0
z:
	i = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	if base.B2i32(d == r)|base.B2i32(i < r) != 0 {
		k = r
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= i {
		k = 0
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay+i<<2)))
	k = az
d:
	if k != 0 {
		goto B
	}
C:
	D = i + 1
	if d == 0 {
		goto D
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	E = aA
E:
	if D < E {
		i = D
		goto A
	}
b:
	m.StepsLeft = b
	return
F:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P == 0 {
		c = f
		d = f
		e = f
		goto c
	}
	j = f
	goto i
a:
	m.StepsLeft = b
	return
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	K = Fn17280(m, J)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 23 {
		goto F
	}
	u = 4
	goto h
G:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Y != 0 {
		l = f
		goto l
	}
	c = j
	d = f
	e = f
	goto c
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	U = Fn17280(m, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 24 {
		goto G
	}
	goto k
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	ad = Fn17280(m, ac)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 24 {
		c = j
		d = l
		e = f
		goto c
	}
	goto n
o:
	v = -1
	goto p
q:
	g = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 0
	if base.B2i32(e == n)|base.B2i32(g < n) != 0 {
		o = n
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai <= g {
		o = 0
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+g<<2)))
	o = ak
e:
	m.StepsLeft = b - 1
	al = Fn18217(m, o, t, s)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = g + 1
	if e == 0 {
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	x = an
J:
	if w < x {
		g = w
		goto H
	}
	goto r
I:
	x = -1
	goto J
s:
	y = -1
	goto t
u:
	h = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 0
	if base.B2i32(c == p)|base.B2i32(h < p) != 0 {
		q = p
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap <= h {
		q = 0
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+h<<2)))
	q = ar
f:
	as = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	at = Fn18217(m, as, t, s)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	z = h + 1
	if c == 0 {
		goto L
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	A = av
M:
	if z < A {
		h = z
		goto K
	}
	goto v
L:
	A = -1
	goto M
w:
	B = -1
	goto x
y:
	C = l0 + 24
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = C
	goto C
D:
	E = -1
	goto E
}
func Fn17391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, w, i, x, y, z, A, B, C, j, D, E, F, c, G, H int32
	var k, I, J, l, K, d, L, N, n, O, P, o, Q, e, g, R int32
	var S, T, h, f, U, V, p, W, X, Y, q, Z, aa, ab, r, ac int32
	var ad, s, ae, af, t, ag, u, ah int32
	if l0 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	z = Fn17280(m, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 22 {
		goto e
	}
	m.StepsLeft = a - 1
	E = Fn17383(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn17385(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)))
	k = H
g:
	if k <= 0 {
		goto h
	}
	m.StepsLeft = a - 1
	d = Fn17705(m, 0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8489836)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16184(m, 33, 524303, o, o)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8489836)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16184(m, 33, 143, i, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8489836)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 33, 113, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	k = -1
	goto g
h:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8489836)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16184(m, 33, 142, l, l)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
j:
	e = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = 0
	if base.B2i32(c == g)|base.B2i32(e < g) != 0 {
		h = g
		goto b
	}
	R = *(*int32)(unsafe.Add(b, uint32(c)))
	if R <= e {
		h = 0
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+4))
	T = *(*int32)(unsafe.Add(b, uint32(S+e<<2)))
	h = T
b:
	f = *(*int32)(unsafe.Add(b, uint32(h)+4))
	U = *(*int32)(unsafe.Add(b, uint32(f)))
	V = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	p = Fn18052(m, l1, U, V)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if p != 0 {
		s = p
		goto c
	}
	if l2&16 == 0 {
		goto l
	}
m:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8489836)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16184(m, 33, 128, r, r)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15247(m, d)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
i:
	if c == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)))
	n = N
o:
	if 0 < n {
		goto j
	}
	m.StepsLeft = a
	return d
n:
	n = -1
	goto o
p:
	m.StepsLeft = a - 1
	Fn15247(m, d)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
q:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	ae = Fn17713(m, d, s)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto p
	}
	t = e + 1
	if c == 0 {
		goto r
	}
	ag = *(*int32)(unsafe.Add(b, uint32(c)))
	u = ag
s:
	if t < u {
		e = t
		goto k
	}
	goto q
l:
	X = *(*int32)(unsafe.Add(b, uint32(f)))
	Y = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	q = Fn18052(m, E, X, Y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if q != 0 {
		s = q
		goto c
	}
	goto m
r:
	u = -1
	goto s
}
func Fn17424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, C, 8714839)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c))) = P
	m.StepsLeft = a - 1
	Fn16184(m, 55, 103, 8521888, c)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8714839)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = W
	m.StepsLeft = a - 1
	Fn16184(m, 55, 100, 8521888, c+16)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	p = n
	goto c
d:
	H = int32(*(*uint16)(unsafe.Add(b, uint32(r<<1)+uint32(_consts[111]))))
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
	I = int32(*(*uint16)(unsafe.Add(b, uint32(l<<1)+uint32(_consts[111]))))
	w = base.B2i32(7&I != 0)
	goto o
p:
	x = d
	y = 1
	goto q
r:
	L = int32(*(*uint16)(unsafe.Add(b, uint32(A<<1)+uint32(_consts[111]))))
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
	S = Fn17436(m, l0, c+32, t)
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
	R = int32(*(*uint16)(unsafe.Add(b, uint32(E<<1)+uint32(_consts[111]))))
	F = base.B2i32(8&R != 0)
	goto v
}
func Fn17517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	p = Fn17585(m, g, c+212)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 8769140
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
	G = Fn16722(m, g, e)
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
	Fn15080(m, f)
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
	f = Fn17497(m, g)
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
	j = Fn15078(m, f)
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
	v = Fn17270(m, 912)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn15169(m, l4, v, 16, j)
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
	Fn15080(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15080(m, j)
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
	B = Fn17270(m, 912)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn15169(m, l3, B, 16, f)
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
	I = Fn15166(m, c+220, h, k)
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
	K = Fn15166(m, c+216, c+12, k)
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
func Fn17758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, v, k, w, x, y, z, A, B, e, C, f, D int32
	var E, l, n, g, F, G, o, H, h, I, J, K, L, p, i, N int32
	var q, O, P, Q, R, d int32
	var r, j int64
	_, _, _ = w, A, C
	s = m.G0
	c = s - 96
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn16186(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn15024(m, c+88, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn16187(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	l = 9104394
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	if e == 258 {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	g = -1
	m.StepsLeft = b - 1
	F = Fn15250(m, l0, 8521036, c+32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		d = g
		goto b
	}
	o = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= H {
		goto g
	}
	q = o
h:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+q))))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b - 1
	Q = Fn15250(m, l0, 8415707, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= 0 {
		d = g
		goto b
	}
i:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b - 1
	u = Fn15235(m, l0, 9005178)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= 0 {
		goto j
	}
	k = 0
k:
	d = k
	goto b
a:
	m.StepsLeft = b
	return 0
j:
	k = -1
	goto k
d:
	C = base.B2i32(e == 258)
	if e == 258 {
		goto l
	}
	f = 9104394
m:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = f
	r = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if e == 258 {
		goto n
	}
	j = r
o:
	*(*int64)(unsafe.Add(a, uint32(c+72))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = j
	m.StepsLeft = b - 1
	D = Fn15250(m, l0, 9006192, c+48)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < D {
		goto i
	}
	d = -1
	goto b
l:
	f = 9004768
	goto m
n:
	j = 0 - r
	goto o
e:
	n = 9012975
	goto f
g:
	h = o
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+h))))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 58
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	m.StepsLeft = b - 1
	K = Fn15250(m, l0, 8824567, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		d = g
		goto b
	}
	p = 1
	i = h + p
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < N-p {
		h = i
		goto p
	}
	q = i
	goto h
}
func Fn17997(m *base.Module, l0 int32, l1 int32) int32 {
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
	ar = Fn15235(m, l0, 8883124)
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
	av = Fn15235(m, l0, 9061605)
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
	a5 = Fn15235(m, l0, 8854640)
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
	a1 = Fn15235(m, l0, 9061605)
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
	aX = Fn15235(m, l0, 8896368)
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
	aT = Fn15235(m, l0, 9061605)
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
	aP = Fn15235(m, l0, 8846690)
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
	aL = Fn15235(m, l0, 9061605)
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
	aH = Fn15235(m, l0, 8918921)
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
	aD = Fn15235(m, l0, 9061605)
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
	az = Fn15235(m, l0, 8906703)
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
	aj = Fn15235(m, l0, 8882599)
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
	an = Fn15235(m, l0, 9061605)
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
func Fn18011(m *base.Module, l0 int32) int32 {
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
	j = Fn17705(m, 1)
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
	F = Fn15281(m, c+12, o)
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
	Fn15311(m, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, q, 8877116)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16184(m, 34, 100, r, r)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, h, 8877116)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16184(m, 34, 109, i, i)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, k, 8877116)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16184(m, 34, 524291, l, l)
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
	f = Fn15029(m, S, t)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn15311(m, U)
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
	H = Fn15282(m, c+12, d)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8877116)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn16184(m, 34, 101, u, u)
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
func Fn18262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	R = Fn26279(m, 8432509, A)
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
	U = Fn26279(m, 8557545, E)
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
	X = Fn26279(m, 8710459, I)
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
	af = Fn16531(m, l0, c+32)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 8432509
	f = c + 52
	goto t
z:
	m.StepsLeft = b - 1
	Z = Fn26286(m, e)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 8557545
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
	aa = Fn26286(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 8514638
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
	ac = Fn26286(m, l4)
	a = m.M
	b = m.StepsLeft
	O = ac
	goto E
y:
	m.StepsLeft = b
	return 0
}
func Fn18269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	s = Fn15308(m, r)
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
	U = Fn17554(m, l5, l4, l1, k, l)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8437380)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 158, i, i)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8437380)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 106, j, j)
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
	A = Fn15308(m, z)
	b = m.M
	a = m.StepsLeft
	f = base.I32_div_s(A+7, int32(8))
	m.StepsLeft = a - 1
	c = Fn17006(m, f, 9104394, 0)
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
	g = Fn16257(m, C, 8991152, 0)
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
	Fn17010(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8437380)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 786691, o, o)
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
	N = Fn17596(m, I, c, f, l4, l5, J, K, p, L)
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
	R = Fn17554(m, f, c, l1, Q, 3)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17010(m, c, 9104394, 0)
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
	Fn17010(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn18724(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn18723(m, l1, o, F)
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
	Fn17013(m, l1, 120)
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
	Fn17013(m, d, 32)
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
func Fn18853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	r = Fn16401(m, B)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 8432509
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
	H = Fn16527(m, i, l1, q, v)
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
	J = Fn16528(m, i, l2, q)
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
	L = Fn16528(m, i, l3, l4)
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
	O = Fn16529(m, i, w, 0, 64)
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
	Q = Fn17048(m, l5, w, q)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = base.B2i32(Q != 0)
b:
	m.StepsLeft = c - 1
	Fn17013(m, b+96, 64)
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
	D = Fn26286(m, r)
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 8514638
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
	E = Fn26286(m, l)
	a = m.M
	c = m.StepsLeft
	u = E
	goto j
}
func Fn18880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, E, c, F, g, G, j, s, k, h, l, i, H, I, J, K int32
	var L, t, N, O, e, n, o, P, Q, u, v, d, w, x, p, y int32
	var z, q, A, B, C, D, f int32
	var R, S, T, U int64
	r = 0
	E = m.G0
	c = E - 224
	m.G0 = c
	F = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	R = *(*int64)(unsafe.Add(b, uint32(g)))
	*(*int64)(unsafe.Add(b, uint32(c))) = R
	S = *(*int64)(unsafe.Add(b, uint32(g)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = S
	T = *(*int64)(unsafe.Add(b, uint32(g)+16))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = T
	U = *(*int64)(unsafe.Add(b, uint32(g)+24))
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = U
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(G)+40))
	if j <= r {
		f = 1
		goto a
	}
	s = F
	k = r
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = s
	l = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+33)) = uint8(l)
	*(*uint8)(unsafe.Add(b, uint32(c)+32)) = uint8(k)
	i = 0
	H = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	I = Fn16246(m, l0, H, i)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		f = i
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn16247(m, l0, c, 34)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		f = i
		goto a
	}
	t = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	N = Fn16252(m, l0, c+48, 168)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		goto f
	}
	e = t
	n = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 511 < e {
		goto h
	}
	o = c + 48 + n
	P = int32(*(*uint8)(unsafe.Add(b, uint32(o+2))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(o+1))))
	v = Q | u<<8&3840
	if uint32(v) <= 3328 {
		goto i
	}
	d = e
j:
	if uint32(d) <= 511 {
		goto k
	}
	q = d
l:
	if uint32(q) < 512 {
		t = q
		goto e
	}
h:
	A = h + 512
	B = l + 1
	if B != j {
		h = A
		l = B
		goto d
	}
	C = 1
	D = k + C
	if D != j {
		s = A
		k = D
		goto c
	}
	f = C
a:
	m.G0 = c + 224
	m.StepsLeft = a
	return f
f:
	f = 0
	goto a
b:
	m.StepsLeft = a
	return 0
i:
	*(*uint16)(unsafe.Add(b, uint32(e+h))) = uint16(v)
	d = e + 2
	goto j
k:
	w = 4
	x = P<<(uint(w)%32) | int32(uint32(u)>>(uint(w)%32))
	if uint32(x) <= 3328 {
		goto m
	}
	p = d
n:
	y = 3
	z = n + y
	if uint32(z-y) < 165 {
		e = p
		n = z
		goto g
	}
	q = p
	goto l
m:
	*(*uint16)(unsafe.Add(b, uint32(d+h))) = uint16(x)
	p = d + 2
	goto n
}
func Fn19569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, L, q, N, O, P, r, f, s, Q, t, u, d, g, R int32
	var S, T, v, U, w, V, W, X, Y, x, h, y, Z, z, A, e int32
	var i, aa, ab, ac, B, ad, C, ae, af, ag, ah, D, j, E, ai, F int32
	var G, k, aj, ak, H, l, I, al, J, K, n, am, an, c int32
	o = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	if p == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(b, uint32(p)+4))
	q = L
l:
	if l1 == 0 {
		c = o
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(l1)))
	if N == 0 {
		c = o
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn18260(m, l0+4, l1, q)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto m
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto e
	}
	f = l1
	s = r
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Q = Fn26279(m, 8484089, s)
	b = m.M
	a = m.StepsLeft
	if Q == 0 {
		goto o
	}
	t = f + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		f = t
		s = u
		goto n
	}
e:
	d = 0
p:
	if d == 0 {
		goto c
	}
	g = 0
	R = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn17012(m, R, S, 9104394, g)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = 0
	v = l0 + 16
	U = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if U == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if W == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	X = Fn17089(m, d, v, 0, l0+20)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		c = g
		goto b
	}
c:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if x == 0 {
		goto f
	}
	h = l1
	y = x
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Z = Fn26279(m, 8453104, y)
	b = m.M
	a = m.StepsLeft
	if Z == 0 {
		goto s
	}
	z = h + 20
	A = *(*int32)(unsafe.Add(b, uint32(z)))
	if A != 0 {
		h = z
		y = A
		goto r
	}
f:
	e = 0
t:
	if e == 0 {
		goto d
	}
	i = 0
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn17012(m, aa, ab, 9104394, i)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = 0
	B = l0 + 24
	ad = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if ad == 0 {
		goto u
	}
	af = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if af == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	ag = Fn17089(m, e, B, 0, l0+28)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		c = i
		goto b
	}
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	if D == 0 {
		goto g
	}
	j = l1
	E = D
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ai = Fn26279(m, 8769354, E)
	b = m.M
	a = m.StepsLeft
	if ai == 0 {
		goto w
	}
	F = j + 20
	G = *(*int32)(unsafe.Add(b, uint32(F)))
	if G != 0 {
		j = F
		E = G
		goto v
	}
g:
	k = 0
x:
	if k == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	aj = Fn17069(m, k, l0+40)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
	m.StepsLeft = a
	return 0
k:
	q = 0
	goto l
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a
	return 0
o:
	d = f
	goto p
q:
	m.StepsLeft = a - 1
	w = Fn17006(m, 1, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(v))) = w
	if w != 0 {
		goto c
	}
	c = g
	goto b
s:
	e = h
	goto t
u:
	m.StepsLeft = a - 1
	C = Fn17006(m, 1, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(B))) = C
	if C != 0 {
		goto d
	}
	c = i
	goto b
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	if H == 0 {
		goto i
	}
	l = l1
	I = H
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	al = Fn26279(m, 8551095, I)
	b = m.M
	a = m.StepsLeft
	if al == 0 {
		goto z
	}
	J = l + 20
	K = *(*int32)(unsafe.Add(b, uint32(J)))
	if K != 0 {
		l = J
		I = K
		goto y
	}
i:
	n = 0
A:
	if n != 0 {
		goto B
	}
j:
	c = 1
	goto b
w:
	k = j
	goto x
z:
	n = l
	goto A
B:
	m.StepsLeft = a - 1
	am = Fn17081(m, n, l0+32)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		c = 0
		goto b
	}
	goto j
	goto j
}
func Fn19846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn17006(m, x, 9104394, 0)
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
	u = Fn16239(m)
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
	ab = Fn18925(m, l0, u, e+8, e)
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
	Fn16240(m, u)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn17012(m, g, x, 9104394, 0)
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
func Fn19901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = Fn26279(m, 8825591, q)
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
	P = Fn26279(m, 8419352, u)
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
	Q = Fn17105(m, l, c+8, c)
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
	ae = Fn19891(m, l0, ac, h, ad, f)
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
	N = Fn17105(m, j, c+12, c+4)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, x, 8828706)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 128, y, y)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, A, 8828706)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 105, B, B)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, D, 8828706)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 105, E, E)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = D
	goto b
}
func Fn20112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, t, c, f, e, u, g, v, l, w, x, y, n, z, A, B int32
	var j, h, i, C, D, E, F, G, H, I, J, K, o, L, N, O int32
	var P, p, Q, R, q, r, S, T, s, U, V, W, d int32
	k = l2
	t = m.G0
	c = t - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	e = *(*int32)(unsafe.Add(b, uint32(f)+12))
	u = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+10)) = uint8(u)
	g = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	v = g << 3
	*(*uint8)(unsafe.Add(b, uint32(c)+14)) = uint8(v)
	l = 5
	w = int32(uint32(g) >> (uint(l) % 32))
	*(*uint8)(unsafe.Add(b, uint32(c)+13)) = uint8(w)
	x = int32(uint32(g) >> 13)
	*(*uint8)(unsafe.Add(b, uint32(c)+12)) = uint8(x)
	y = int32(uint32(g) >> 21)
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(y)
	if k != 255 {
		goto d
	}
	n = l
e:
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	A = Fn16246(m, e, z, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto f
	}
	j = f + 242
	h = g
	i = l1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = Fn16247(m, e, c+10, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	E = Fn16247(m, e, l3, l4)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto i
	}
	if l5 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	G = Fn16247(m, e, l5, l6)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(k)
	n = 6
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	d = 0
	goto b
j:
	d = s
	goto b
h:
	d = 0
	goto b
i:
	d = 0
	goto b
c:
	if l7 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	I = Fn16247(m, e, l7, l8)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		d = 0
		goto b
	}
k:
	K = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if uint32(h) < uint32(K) {
		goto l
	}
	p = 0
	m.StepsLeft = a - 1
	Q = Fn16248(m, e, i, p)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		d = p
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(f)+16))
	r = h - q
	if r == 0 {
		goto m
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(c)+10)))
	T = S + 1
	*(*uint8)(unsafe.Add(b, uint32(c)+10)) = uint8(T)
	s = 0
	U = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	V = Fn16246(m, e, U, s)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		h = r
		i = i + q
		goto g
	}
	goto j
l:
	o = 0
	m.StepsLeft = a - 1
	L = Fn16248(m, e, j, o)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		d = o
		goto b
	}
	if h != 0 {
		goto n
	}
o:
	O = *(*int32)(unsafe.Add(b, uint32(f)+16))
	m.StepsLeft = a - 1
	Fn17013(m, j, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = 1
	goto b
n:
	base.MemoryCopy(m, i, j, h)
	goto o
m:
	d = 1
	goto b
}
func Fn20470(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, f, i, j, w, x, e, c, y, z, A, k, l, B, g int32
	var C, n, D, E, o, p, F, q, r, G, s, H, I, J, K, h int32
	var t, u, L, N, O, P, Q int32
	m.StepsLeft = b - 1
	d = Fn17023(m, l0, 584)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	t = 0
g:
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	Fn18858(m, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+316))
	m.StepsLeft = b - 1
	Fn17010(m, N, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17013(m, d+268, 32)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, d, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
f:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if i == f {
		goto h
	}
	m.StepsLeft = b - 1
	j = Fn17020(m, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = j
	if j == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(d)+4))
		u = x
		goto c
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn17007(m, 148, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	q = 0
j:
	h = q
k:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	if h == 0 {
		u = 0
		goto c
	}
	t = d
	goto g
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn16240(m, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != s {
		goto l
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn16455(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17012(m, c, 148, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	goto k
i:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k != 0 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if C != g {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
e:
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != 0 {
		goto p
	}
q:
	q = c
	goto j
m:
	m.StepsLeft = b - 1
	l = Fn16253(m, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	if l == 0 {
		goto b
	}
	goto n
o:
	m.StepsLeft = b - 1
	n = Fn16253(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	if n != 0 {
		goto e
	}
	goto b
p:
	m.StepsLeft = b - 1
	p = Fn16525(m, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	if p == 0 {
		goto b
	}
	goto q
l:
	m.StepsLeft = b - 1
	Fn16240(m, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8706877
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8832194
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
	Fn15402(m, l4)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 8701627
	f = b + 52
	goto d
j:
	m.StepsLeft = c - 1
	v = Fn26286(m, l3)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 8701488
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
	w = Fn26286(m, l2)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 8696266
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
	z = Fn26286(m, o)
	a = m.M
	c = m.StepsLeft
	r = z
	goto o
a:
	m.StepsLeft = c
	return 0
}
func Fn20764(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn20884(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var s, t, i, Q, n, R, S, u, o, v, w, x, g, c, y, d int32
	var j, z, T, U, A, p, B, k, C, e, D, l, f, V, E, F int32
	var G, H, q, I, J, r, h, K, L int32
	var N, O, P int64
	_ = V
	s = l0 + l2*1348
	t = s + 52
	i = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if i != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(t)+12))
		n = i + Q*44
	} else {
		n = 0
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	S = base.I32_div_u_s(R, int32(40))
	if uint32(i) < uint32(n) {
		u = 32
		o = l1 + l2*452
		N = int64(*(*int32)(unsafe.Add(a, uint32(o)+48)))
		O = N * base.I64_extend_i32_u(S)
		v = base.I32_wrap_i64(int64(uint64(O+O>>63+32768) >> 16))
		if u <= v {
			w = u
		} else {
			w = v
		}
		x = *(*int32)(unsafe.Add(a, uint32(o+48)+216))
		g = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if x == 0 {
			} else {
				c = w
				y = x
				d = o + 268
				j = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					z = *(*int32)(unsafe.Add(a, uint32(d+24)))
					if z&1 == 0 {
						r = c
						h = j
					} else {
						T = *(*int32)(unsafe.Add(a, uint32(t)+24))
						U = int32(*(*int8)(unsafe.Add(a, uint32(g)+13)))
						if base.B2i32(z&2 == 0)^base.B2i32(T == U) != 0 {
							r = c
							h = j
						} else {
							A = d + 12
							p = int32(*(*int16)(unsafe.Add(a, uint32(g))))
							B = *(*int32)(unsafe.Add(a, uint32(d)))
							k = p - B
							C = 31
							e = k >> (uint(C) % 32)
							D = *(*int32)(unsafe.Add(a, uint32(A)))
							l = p - D
							f = l >> (uint(C) % 32)
							V = base.B2i32(uint32(l^f-f) < uint32(k^e-e))
							if uint32(l^f-f) < uint32(k^e-e) {
								E = A
							} else {
								E = d
							}
							if uint32(l^f-f) < uint32(k^e-e) {
								F = D
							} else {
								F = B
							}
							G = p - F
							H = G >> 31
							P = base.I64_extend_i32_u(G^H-H) * N
							q = base.I32_wrap_i64(int64(uint64(P+P>>63+32768) >> 16))
							if q < c {
								I = E
							} else {
								I = j
							}
							if c < q {
								J = c
							} else {
								J = q
							}
							r = J
							h = I
						}
					}
					K = y - 1
					if K != 0 {
						c = r
						y = K
						d = d + 28
						j = h
						continue
					}
					break
					break
				}
				if h == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(g)+20)) = h
				}
			}
			L = g + 44
			if uint32(L) < uint32(n) {
				g = L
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
func Fn20966(m *base.Module, l0 int32, l1 int32) int32 {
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
	b5 = Fn26279(m, b4, 8550608)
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
	bK = Fn20967(m, l0, bJ)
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
func Fn20993(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn20768(m, A, 2, e+12)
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
	r = Fn26295(m, i, 8707923)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto a
	}
	j = r + 7
	m.StepsLeft = b - 1
	k = Fn26295(m, j, 8673072)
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
func Fn21070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn20779(m, P, 4, u, e, u, d+12)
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
func Fn21442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = Fn21443(m, l0, 0)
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
	s = Fn21441(m, l0, r, r, 1)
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
func Fn21737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	as = Fn21605(m, c+12, r)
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
	Fn21684(m, d, l1, l3, l2, l3)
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
	Fn21606(m, ak)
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
	ap = Fn21670(m, l0, l1, i, A)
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
	ar = Fn21671(m, j, l1, n, G)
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
	Fn21738(m, l0, l1, l2, l3, d)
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
func Fn22308(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn22309(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn22358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, r, R, j, S, T, U, V, c, y, W, z, X, Y, Z, s int32
	var A, aa, ab, ac, ad, ae, B, C, af, D, ag, d, k, ah, E, e int32
	var ai, f, l, aj, t, u, F, n, G, ak, al, H, am, I, an, ao int32
	var ap, v, J, aq, ar, as, at, au, K, av, aw, L, ax, g, o, ay int32
	var N, h, az, i, p, aA, w, x, O, q, P, aB, aC, aD, aE int32
	_, _ = T, aC
	Q = m.G0
	r = Q - 208
	m.G0 = r
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if R&1 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn23004(m, l3)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
g:
	m.G0 = r + 208
	m.StepsLeft = b
	return l3
f:
	m.StepsLeft = b - 1
	j = Fn21986(m, r+4)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	T = Fn22349(m, l1, j)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = m.G0
	c = V - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	y = Fn23025(m, l3, 157)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if y == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if ae&2 != 0 {
		goto i
	}
	B = ad
j:
	m.StepsLeft = b - 1
	C = Fn21967(m, ab, ac, y, B, c+12)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	D = 0
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ag <= D {
		goto k
	}
	d = D
l:
	if d < -1 {
		goto c
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if k&16 == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	E = k & 2
	if E != 0 {
		goto m
	}
	e = ah
n:
	if d == -1 {
		goto o
	}
	if d < e {
		goto p
	}
	F = e
q:
	n = F
r:
	if n <= 1023 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = n
	G = k | -32
t:
	ak = G & 65519
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(ak)
c:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al != 15 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn23025(m, l3, C)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if H == 0 {
		goto u
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	as = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(j)+32))
	au = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if ar&2 != 0 {
		goto v
	}
	K = as
w:
	m.StepsLeft = b - 1
	av = Fn21967(m, at, au, H, K, c+12)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	L = 0
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax <= L {
		goto x
	}
	g = L
y:
	if g < -1 {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if o&16 == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	N = o & 2
	if N != 0 {
		goto z
	}
	h = ay
A:
	if g == -1 {
		goto B
	}
	if g < h {
		goto C
	}
	O = h
D:
	q = O
E:
	if q <= 1023 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = q
	P = o | -32
G:
	aB = P & 65519
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(aB)
a:
	m.G0 = c + 16
	m.StepsLeft = b - 1
	aC = Fn21984(m, j)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		goto g
	}
b:
	m.StepsLeft = b
	return 0
h:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if z&1 != 0 {
		goto H
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	s = base.I32_extend16_s(z)
	if s < 0 {
		goto I
	}
	A = s >> 5
J:
	if A == 0 {
		goto a
	}
	aa = s & 30
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(aa)
	goto a
H:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if X&1 != 0 {
		goto K
	}
L:
	goto a
K:
	Y = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(Y)
	goto L
I:
	A = Z
	goto J
i:
	B = 29
	goto j
k:
	d = C
	goto l
m:
	e = 29
	goto n
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if E != 0 {
		goto M
	}
	f = ai
N:
	if e <= 0 {
		u = f
		goto d
	}
	l = f
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aj == 0 {
		u = l
		goto d
	}
	t = l + 2
	if uint32(t) < uint32(f+e<<1) {
		l = t
		goto O
	}
	u = t
d:
	n = (u - f) >> 1
	goto r
M:
	f = l3 + 6
	goto N
p:
	F = d
	goto q
s:
	G = k&31 | n<<5
	goto t
u:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if I&1 != 0 {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = base.I32_extend16_s(I)
	if v < 0 {
		goto Q
	}
	J = v >> 5
R:
	if J == 0 {
		goto a
	}
	aq = v & 30
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(aq)
	goto a
P:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if an&1 != 0 {
		goto S
	}
T:
	goto a
S:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(ao)
	goto T
Q:
	J = ap
	goto R
v:
	K = 29
	goto w
x:
	g = av
	goto y
z:
	h = 29
	goto A
B:
	az = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if N != 0 {
		goto U
	}
	i = az
V:
	if h <= 0 {
		x = i
		goto e
	}
	p = i
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if aA == 0 {
		x = p
		goto e
	}
	w = p + 2
	if uint32(w) < uint32(i+h<<1) {
		p = w
		goto W
	}
	x = w
e:
	q = (x - i) >> 1
	goto E
U:
	i = l3 + 6
	goto V
C:
	O = g
	goto D
F:
	P = o&31 | q<<5
	goto G
}
func Fn22585(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, n, b, o, p, q, d, r, s, t, h, u, v, w, x, i int32
	var e, y, z, f, A, j, k, B, C, D, E, F, G, l int32
	var H, I, J int64
	g = 0
	n = m.G0
	b = n - 512
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	H = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p <= g {
		goto c
	}
	l = g
d:
	m.G0 = b + 512
	m.StepsLeft = c
	return l
c:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(q)
	m.StepsLeft = c - 1
	d = Fn22582(m, l0, b+28, b, l1)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < s {
		goto e
	}
	h = 0
	base.MemoryFill(m, b+252, h, int32(260))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+285)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if w == h {
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if j == 0 {
		goto b
	}
	k = b + 252
	m.StepsLeft = c - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, k, b, l1)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C <= 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if D != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn22552(m, k)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.StepsLeft = c - 1
	Fn22580(m, d)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(l1)))
		l = base.B2i32(G <= 0)
		goto d
	}
a:
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c - 1
	Fn22580(m, d)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 14687
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 14688
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = x
	i = b + 360
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = i
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+71)))
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(z)
	f = int32(*(*int8)(unsafe.Add(a, uint32(e)+76)))
	*(*uint8)(unsafe.Add(a, uint32(b)+313)) = uint8(f)
	if f != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 1
	goto g
h:
	base.MemoryCopy(m, i, e+72, f)
	goto i
}
func Fn23211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var K, L, N, c, O, g, h, P, i, ad, ae, j, k, l, Q, R int32
	var n, o, p, d, S, q, r, T, s, t, U, af, u, v, w, e int32
	var x, ag, ah, y, z, V, W, A, B, C, f, X, D, E, Y, F int32
	var G, H, I, Z, J, aa, ai, ab, aj, ak, ac int32
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U <= 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = U
	w = K
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(uint32(v+w) >> 1)
	x = *(*int32)(unsafe.Add(a, uint32(af+e<<2)))
	if 0 <= x {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)+12))
	y = ah + x&2147483647
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(z == 0)|base.B2i32(z != V) != 0 {
		D = z
		E = V
		goto a
	}
	W = 1
	A = l1 + W
	B = y + W
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if f == 0 {
		D = f
		E = C
		goto a
	}
	X = 1
	if f == C {
		A = A + X
		B = B + X
		goto i
	}
	D = f
	E = C
a:
	Y = D - E
	if Y < 0 {
		goto j
	}
	if Y == 0 {
		H = e
		I = u
		goto b
	}
	F = v
	G = e + 1
k:
	if G < F {
		v = F
		w = G
		goto f
	}
	m.StepsLeft = b
	return 0
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+H<<2)))
	ac = ak
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ac
	m.StepsLeft = b
	return 1
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N <= 0 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = N
	h = K
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = g + h
	i = int32(*(*uint16)(unsafe.Add(a, uint32(L+P&-2))))
	if i < O {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = ae + i + (0 - O)
q:
	k = int32(uint32(P) >> 1)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(l == 0)|base.B2i32(l != Q) != 0 {
		q = l
		r = Q
		goto c
	}
	R = 1
	n = l1 + R
	o = j + R
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if d == 0 {
		q = d
		r = p
		goto c
	}
	S = 1
	if d == p {
		n = n + S
		o = o + S
		goto r
	}
	q = d
	r = p
c:
	T = q - r
	if T < 0 {
		goto s
	}
	if T == 0 {
		H = k
		I = c
		goto b
	}
	s = g
	t = k + 1
t:
	if t < s {
		g = s
		h = t
		goto o
	}
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b
	return 0
p:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = ad + i
	goto q
s:
	s = k
	t = h
	goto t
e:
	m.StepsLeft = b
	return 0
g:
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	y = ag + x
	goto h
j:
	F = e
	G = w
	goto k
l:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(Z+H<<1))))
	aa = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if aa <= J {
		goto u
	}
	ab = J
v:
	ac = ab | 1610612736
	goto m
u:
	ai = *(*int32)(unsafe.Add(a, uint32(I)+28))
	ab = ai + (J - aa)
	goto v
}
func Fn23323(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) {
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
	F = Fn23018(m, b, h, p, j, j, j)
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
func Fn23340(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn23002(m, l0, d, 0, 1)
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
	B = Fn23002(m, l0, c+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>11)&30)+uint32(_consts[116]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(D)
	e = c + 14
	m.StepsLeft = b - 1
	E = Fn23002(m, l0, e, 0, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>7)&30)+uint32(_consts[116]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(G)
	m.StepsLeft = b - 1
	H = Fn23002(m, l0, e, 0, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>3)&30)+uint32(_consts[116]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(J)
	m.StepsLeft = b - 1
	K = Fn23002(m, l0, e, 0, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1&15<<(uint(f)%32))+uint32(_consts[116]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(N)
	m.StepsLeft = b - 1
	O = Fn23002(m, l0, e, 0, f)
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
	l = Fn23002(m, l0, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>27)&30)+uint32(_consts[116]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(o)
	m.StepsLeft = b - 1
	p = Fn23002(m, l0, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>23)&30)+uint32(_consts[116]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(r)
	m.StepsLeft = b - 1
	s = Fn23002(m, l0, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>19)&30)+uint32(_consts[116]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(u)
	m.StepsLeft = b - 1
	v = Fn23002(m, l0, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>15)&30)+uint32(_consts[116]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(x)
	m.StepsLeft = b - 1
	y = Fn23002(m, l0, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23489(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn23810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	w = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(w == aR)|base.B2i32(w != aS) != 0 {
		A = w
		B = aS
		goto c
	}
	x = 8834583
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(C == 0)|base.B2i32(C != aU) != 0 {
		G = C
		H = aU
		goto d
	}
	D = 8565313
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(I == 0)|base.B2i32(I != aW) != 0 {
		N = I
		O = aW
		goto e
	}
	J = 8550058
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
	P = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(P == 0)|base.B2i32(P != aY) != 0 {
		T = P
		U = aY
		goto f
	}
	Q = 8646656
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(V == 0)|base.B2i32(V != a0) != 0 {
		Z = V
		aa = a0
		goto g
	}
	W = 8640590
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
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(ab == 0)|base.B2i32(ab != a2) != 0 {
		af = ab
		ag = a2
		goto h
	}
	ac = 9005167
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
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(ah == 0)|base.B2i32(ah != a4) != 0 {
		al = ah
		am = a4
		goto i
	}
	ai = 8640583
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
	an = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(an == 0)|base.B2i32(an != a6) != 0 {
		ar = an
		as = a6
		goto j
	}
	ao = 8410921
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
	at = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(at == 0)|base.B2i32(at != a8) != 0 {
		ax = at
		ay = a8
		goto k
	}
	au = 8534357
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
	az = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(az == 0)|base.B2i32(az != ba) != 0 {
		aD = az
		aE = ba
		goto l
	}
	aA = 8683944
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
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(aF == 0)|base.B2i32(aF != bc) != 0 {
		aJ = aF
		aK = bc
		goto m
	}
	aG = 8761209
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
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(aL == 0)|base.B2i32(aL != be) != 0 {
		aP = aL
		aQ = be
		goto n
	}
	aM = 8709204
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677816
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
	bB = Fn23027(m, bm, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bD = Fn23053(m, bm)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
r:
	m.StepsLeft = b - 1
	bF = Fn23021(m, d)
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
	bv = Fn23270(m, u)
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
func Fn24120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))))
	w = aL & 1
	goto i
q:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+-8192)>>5))+uint32(_consts[130]))))
	aN = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[131])))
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
	U = Fn22786(m, aG, h)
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
	a1 = Fn26044(m, U, 57565152, 57575040, 0)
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
	aX = Fn23270(m, P+aw)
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
func Fn24149(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn24146(m, b+32, b, l0, l1)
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
func Fn24311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	g = Fn23015(m, c+192, h)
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
	q = Fn23027(m, g, l1+320)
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
	L = Fn23021(m, g)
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
	J = Fn23774(m, c+124)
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
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25677816
	j = c + 124
	m.StepsLeft = b - 1
	Fn23775(m, j, g, 0, 1, l3)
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
	y = Fn24374(m, c+28, j, l2, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn23029(m, d+-64, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 57580232
	C = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	P = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = R
	m.StepsLeft = b - 1
	D = Fn23021(m, k)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn23774(m, j)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn23021(m, g)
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
func Fn24472(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, f, e, s, k, l, t, g, h, u, i, n, c, o, p, q int32
	var d, j, v, w, x, y, z, A, B, C, D, E, F, G int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if k < 0 {
		goto e
	}
	l = k >> 5
f:
	if f == l {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if g < 0 {
		goto g
	}
	h = g >> 5
h:
	if uint32(h) <= uint32(f) {
		d = 65535
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto i
	}
	i = u
j:
	n = i + f<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if c&63488 != 55296 {
		d = c
		goto a
	}
	if c&1024 == 0 {
		goto k
	}
	if f <= 0 {
		d = c
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(n-2))))
	if q&64512 != 55296 {
		d = c
		goto a
	}
	d = c + q<<10 - 56613888
a:
	j = d
l:
	switch j + 1 {
	case 0, 36, 43, 45, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 60, 65:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 37, 39, 40, 41, 42, 48, 59, 61, 62, 63, 64, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164:
		goto b
	case 38:
		goto m
	case 44:
		goto n
	case 46:
		goto o
	case 165:
		goto p
	default:
	}
	if j != 8240 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+129)) = uint8(y)
b:
	m.StepsLeft = b - 1
	Fn24473(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F <= 0 {
		goto d
	}
q:
	m.StepsLeft = b
	return
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	goto q
c:
	goto r
e:
	l = s
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+133)) = uint8(E)
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+132)) = uint8(C)
	goto b
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+130)) = uint8(A)
	goto b
m:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+128)) = uint8(w)
	goto b
g:
	h = t
	goto h
i:
	i = e + 6
	goto j
k:
	o = f + 1
	if o == h {
		d = c
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(i+o<<1))))
	if p&64512 != 56320 {
		d = c
		goto a
	}
	j = c<<10 + p - 56613888
	goto l
}
func Fn24533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[132])))
	W = int32(uint32(cx*int32(uint32(p)>>(uint(S)%32))) >> 17)
	cy = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[133])))
	if p != W*cy {
		goto x
	}
	bp = R
y:
	X = int32(uint32(W*6554) >> 16)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(W+X*-10)+uint32(_consts[134]))))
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
	cA = *(*int32)(unsafe.Add(a, uint32(bq<<(uint(bs)%32))+uint32(_consts[133])))
	bt = q << (uint(bs) % 32)
	cB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[133])))
	cC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[132])))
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
	Fn24534(m, l0, d, cH, l3)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(bD<<(uint(bF)%32))+uint32(_consts[133])))
	bG = 0
	bH = bG - bC
	bI = bH << (uint(bF) % 32)
	cQ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[133])))
	cR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[132])))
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
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	cL = cJ * cK
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cL)
	goto f
ai:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[137]))))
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
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[135]))))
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
func Fn24850(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, v, b, w, n, i, x, y, o, z, d, e, A, j, B, p int32
	var f, C, D, E, F, G, q, r, H, I, s, J, K, L, t, N int32
	var O, P, Q, R, S, T, U, u, k int32
	var h, l int64
	_, _, _ = N, P, R
	g = 0
	v = m.G0
	b = v - 672
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < w {
		k = g
		goto b
	}
	n = 14311
	m.StepsLeft = c - 1
	i = Fn22776(m, 15184, n, n, l1)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < y {
		k = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = 57596436
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 660
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(z)
	d = b + 28
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 80
	e = b + 180
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 232
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = j
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+336)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 25677816
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p <= j {
		goto c
	}
d:
	m.StepsLeft = c - 1
	N = Fn23021(m, b+332)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	P = Fn22907(m, e)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	R = Fn22907(m, d)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if T <= 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn22781(m, i)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = g
f:
	k = u
b:
	m.G0 = b + 672
	m.StepsLeft = c
	return k
a:
	m.StepsLeft = c
	return 0
c:
	f = b + 8
	*(*int32)(unsafe.Add(a, uint32(f)+640)) = p
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	Fn23350(m, E, 0, 16183, f)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)+640))
	if base.B2i32(G == q)|base.B2i32(q < r) != 0 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn22956(m, b+28)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(I)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = c - 1
	Fn23350(m, J, 0, 16183, f)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+640))
	t = L
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto d
g:
	D = 255
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(D)
	goto h
i:
	t = r
	goto j
e:
	u = i
	goto f
}
func Fn25072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = Fn25073(m, l0, base.I32_wrap_i64(int64(uint64(s)>>32)), l3)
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
	q = Fn25076(m, l0, p, int32(uint32(j)>>16), 1, l3)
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
	w = Fn25076(m, l0, q, j&16191, 2, l3)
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
	*(*int32)(unsafe.Add(b, uint32(l2))) = 8774131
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
func Fn25117(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, z, A, B, C, c, n, g, o, D, E, F, G, H, p, I int32
	var J, q, d, r, K, s, L, e, N, t, O, i, P, Q, u, v int32
	var R, j, S, w, k, x, f, y, T, U, V, W, X, Y, Z, aa int32
	var ab, h, ac, ad, ae, af, ag int32
	_ = I
	l = 0
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z <= l {
		goto i
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < A {
		goto b
	}
	if 1 < uint32(l1-259) {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+668)))
	if B != 0 {
		goto f
	}
	C = m.G0
	c = C - 208
	m.G0 = c
	n = l0 + 368
	g = 0
	m.StepsLeft = b - 1
	o = Fn21988(m, c+4, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+32))
	F = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	G = Fn26279(m, E, F)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(G == 0) == 0 {
		goto j
	}
	p = l
k:
	m.StepsLeft = b - 1
	I = Fn21984(m, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	d = c + 4
	m.StepsLeft = b - 1
	r = Fn23155(m, q, p, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn23157(m, r, 8497217, r, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn23157(m, s, 8425879, s, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(e == t)|base.B2i32(t < O) != 0 {
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if d != 0 {
		goto l
	}
m:
	f = 0
g:
	y = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(f == y)|base.B2i32(y < T) != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U < 2 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+669)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+670)) = uint8(W)
c:
	m.StepsLeft = b - 1
	Fn23138(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.G0 = c + 208
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+668)) = uint8(Y)
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	if Z != 0 {
		goto b
	}
	switch l1 - 258 {
	case 0:
		goto d
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
b:
	m.StepsLeft = b
	return
i:
	if l1&-256 != 256 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = l1
	goto e
a:
	m.StepsLeft = b
	return
j:
	H = *(*int32)(unsafe.Add(a, uint32(n)+196))
	p = H
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < P {
		f = i
		goto g
	}
	if e != 0 {
		goto p
	}
	x = 1
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	goto m
p:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if u&-268435456 == -536870912 {
		goto r
	}
	w = 0
	k = i
s:
	if c != 0 {
		goto t
	}
u:
	if k != 0 {
		f = k
		goto g
	}
	x = 17
	goto q
r:
	v = u & 268435455
	if v != 0 {
		goto v
	}
	j = 25695672
w:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	w = S
	k = j + 4
	goto s
v:
	R = *(*int32)(unsafe.Add(a, uint32(Q+20)+4))
	j = R + v<<2
	goto w
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	goto u
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b - 1
	h = Fn21842(m, l0+368, l2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+672)) = h
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad <= 0 {
		goto b
	}
	if h != 0 {
		goto x
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+672)) = 0
	goto b
o:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+670)))
	if ab == 0 {
		goto b
	}
	goto d
n:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+669)))
	if aa != 0 {
		goto d
	}
	goto b
x:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn25170(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, x, y, z, c, n, g, o, A, B, C, D, E, p, F int32
	var G, q, e, d, H, I, J, K, i, L, N, r, s, O, j, P int32
	var t, k, u, f, v, Q, R, S, T, U, V, W, X, Y, h, Z int32
	var aa, ab, ac, ad int32
	_, _ = F, I
	l = 0
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w <= l {
		goto j
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < x {
		goto b
	}
	if 1 < uint32(l1-259) {
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+689)))
	if y != 0 {
		goto f
	}
	z = m.G0
	c = z - 208
	m.G0 = c
	n = l0 + 476
	g = 0
	m.StepsLeft = b - 1
	o = Fn21988(m, c+4, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)+32))
	C = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	D = Fn26279(m, B, C)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(D == 0) == 0 {
		goto k
	}
	p = l
l:
	m.StepsLeft = b - 1
	F = Fn21984(m, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	e = c + 4
	m.StepsLeft = b - 1
	d = Fn23155(m, q, p, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn23157(m, d, 8677444, d, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K <= 0 {
		goto m
	}
	if d == 0 {
		goto g
	}
c:
	m.StepsLeft = b - 1
	Fn23138(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	m.G0 = c + 208
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+689)) = uint8(V)
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+692))
	if W != 0 {
		goto b
	}
	switch l1 - 258 {
	case 0:
		goto d
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
b:
	m.StepsLeft = b
	return
j:
	if l1&-256 != 256 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = l1
	goto e
a:
	m.StepsLeft = b
	return
k:
	E = *(*int32)(unsafe.Add(a, uint32(n)+196))
	p = E
	goto l
m:
	if d == 0 {
		goto g
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if e != 0 {
		goto p
	}
q:
	f = 0
h:
	v = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(f == v)|base.B2i32(v < Q) != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R < 2 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+690)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+691)) = uint8(T)
	goto c
p:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < L {
		f = i
		goto h
	}
	if d != 0 {
		goto r
	}
	u = 1
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	goto q
r:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if r&-268435456 == -536870912 {
		goto t
	}
	t = 0
	k = i
u:
	if c != 0 {
		goto v
	}
w:
	if k != 0 {
		f = k
		goto h
	}
	u = 17
	goto s
t:
	s = r & 268435455
	if s != 0 {
		goto x
	}
	j = 25695672
y:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	t = P
	k = j + 4
	goto u
x:
	O = *(*int32)(unsafe.Add(a, uint32(N+20)+4))
	j = O + s<<2
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto w
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b - 1
	h = Fn21842(m, l0+476, l2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+692)) = h
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aa <= 0 {
		goto b
	}
	if h != 0 {
		goto z
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+692)) = 0
	goto b
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+691)))
	if Y == 0 {
		goto b
	}
	goto d
n:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+690)))
	if X != 0 {
		goto d
	}
	goto b
z:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn25314(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn26044(m, l1, 57585224, 57562016, 0)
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
	j = Fn26044(m, r, 57585224, 57562016, 0)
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
	k = Fn21882(m, 16)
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
	Fn25290(m, k, l0+528, s, c+12)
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
	Fn25289(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23074(m, d)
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
	Fn21884(m, g)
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
	Fn23403(m, o)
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
func Fn25776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, n, y, d, e, i, c, o, z, p, q, A, r, j int32
	var B, s, t, u, v, k, l, w, C, x, b int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if f == g {
		b = -1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	n = h + f
	if 0 <= g {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = f
	return -1
a:
	return b
b:
	d = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = d
	e = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	i = e & 255
	if 0 <= e {
		goto c
	}
	c = 65533
	if d == g {
		b = c
		goto a
	}
	if 4294967264 <= uint32(e) {
		goto d
	}
	if uint32(e) < 4294967234 {
		b = c
		goto a
	}
	l = d
	w = i & 31
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l+h))))
	x = (C ^ -128) & 255
	if 63 < uint32(x) {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = l + 1
	b = w<<6 | x
	goto a
c:
	return i
d:
	if uint32(e) <= 4294967279 {
		goto f
	}
	if 4294967284 < uint32(e) {
		b = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+h))))
	A = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(q)>>4))+uint32(_consts[139]))))
	r = i - 240
	if int32(uint32(A)>>(uint(r)%32))&1 == 0 {
		b = c
		goto a
	}
	j = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = j
	if j == g {
		b = c
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j+h))))
	s = B ^ -128
	if 63 < uint32(s&255) {
		b = c
		goto a
	}
	t = j
	u = q&63 | r<<6
	v = s
g:
	k = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = k
	if k == g {
		b = c
		goto a
	}
	l = k
	w = v&255 | u<<6
	goto e
f:
	o = i & 15
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[138]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d+h))))
	if int32(uint32(z)>>(uint(int32(uint32(p)>>5))%32))&1 == 0 {
		b = c
		goto a
	}
	t = d
	u = o
	v = p & 63
	goto g
}
func Fn25778(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>4))+uint32(_consts[139]))))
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[138]))))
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
func Fn25872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	K = Fn23002(m, l1, c+10, 0, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn23337(m, l1, N, 10, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 44
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(P)
	m.StepsLeft = b - 1
	Q = Fn23002(m, l1, c+12, 0, 1)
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
	U = Fn23002(m, l1, c+14, 0, 1)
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
	H = Fn23002(m, l1, c+8, 0, 1)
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
	D = Fn23002(m, l1, c+6, 0, 1)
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
	A = Fn23002(m, l1, c+4, 0, 1)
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
	Fn23337(m, l1, k, 10, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn26075(m *base.Module, l0 int32, l1 int64, l2 int32) {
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
func Fn26550(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, v, d, w, c, h, i, x, y, z, j, k, A, B, C, f int32
	var l, D, n, o, E, F, G, p, H, q, I, r, s, J, K, t int32
	var g, L, N, O, P, Q, u int32
	var R int64
	e = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	R = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = R
	w = m.G0
	c = w - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	m.StepsLeft = b - 1
	Fn4266(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if z == 8 {
		goto c
	}
	k = 0
d:
	m.StepsLeft = b - 1
	A = Fn9652(m, y, k, 8881384, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	l = f - 16
	m.StepsLeft = b - 1
	Fn4266(m, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if n == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	p = *(*int32)(unsafe.Add(a, uint32(G-8)))
	if p == 0 {
		goto f
	}
	r = 1
	s = n + h>>(uint(r)%32)
	if h&r != 0 {
		goto g
	}
	t = i
h:
	g = f - 12
	m.StepsLeft = b - 1
	L = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, s, p, g)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[41])) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < P {
		goto i
	}
	if L != 0 {
		goto j
	}
	u = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
b:
	m.G0 = c + 32
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	k = l0 + 16
	goto d
e:
	o = 0
	m.StepsLeft = b - 1
	Fn12111(m, o, 8565796, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H == 8 {
		goto l
	}
	q = 2
m:
	m.StepsLeft = b - 1
	Fn9624(m, 0, q, 8769692, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
l:
	q = 1
	goto m
g:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	K = *(*int32)(unsafe.Add(a, uint32(J+i)))
	t = K
	goto h
i:
	m.StepsLeft = b - 1
	Fn4274(m, l, 8757928)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	u = 3
	goto k
}
func Fn26573(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, G, d, f, H, g, I, J, p, q, K, r, h, L, N, s int32
	var t, O, u, i, P, Q, v, R, S, j, w, x, y, T, U, e int32
	var z, V, W, k, X, Y, A, B, l, n, o, C, D, E, F, Z int32
	c = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto g
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	p = 1
	m.StepsLeft = b - 1
	q = Fn9631(m, g, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		A = g
		B = p
		goto d
	}
	r = q
i:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn9631(m, h, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t == 0 {
		A = h
		B = s
		goto d
	}
	u = t
k:
	if f == 2 {
		e = c
		goto b
	}
	i = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto l
	}
	v = 3
	m.StepsLeft = b - 1
	R = Fn9638(m, i, d+12, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto e
	}
	l = i
	n = v
	o = 0
f:
	C = o
	D = l
	E = n
	F = 9
m:
	m.StepsLeft = b - 1
	Fn9614(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn9613(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = c
		E = c
		F = 1
		goto m
	}
a:
	m.StepsLeft = b
	return
d:
	l = A
	n = B
	o = 4
	goto f
h:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	r = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	u = N
	goto k
b:
	m.StepsLeft = b - 1
	z = Fn5565(m, e, 4)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	k = Fn5571(m, r, u, z, W, l2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(k) <= 4294967279 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5572(m, k)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	if f != 4 {
		e = c
		goto b
	}
	j = l0 + 96
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if w != 6 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	e = U
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	goto e
o:
	if w == 1 {
		e = c
		goto b
	}
	x = 4
	m.StepsLeft = b - 1
	y = Fn9631(m, j, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if y != 0 {
		e = y
		goto b
	}
	l = j
	n = x
	o = 5
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto c
}
func Fn26574(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, G, d, f, H, g, I, J, p, q, K, r, h, L, N, s int32
	var t, O, u, i, P, Q, v, R, S, j, w, x, y, T, U, e int32
	var z, V, W, k, X, Y, A, B, l, n, o, C, D, E, F, Z int32
	c = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto g
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	p = 1
	m.StepsLeft = b - 1
	q = Fn9631(m, g, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		A = g
		B = p
		goto d
	}
	r = q
i:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn9631(m, h, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t == 0 {
		A = h
		B = s
		goto d
	}
	u = t
k:
	if f == 2 {
		e = c
		goto b
	}
	i = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto l
	}
	v = 3
	m.StepsLeft = b - 1
	R = Fn9638(m, i, d+12, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto e
	}
	l = i
	n = v
	o = 0
f:
	C = o
	D = l
	E = n
	F = 9
m:
	m.StepsLeft = b - 1
	Fn9614(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn9613(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = c
		E = c
		F = 1
		goto m
	}
a:
	m.StepsLeft = b
	return
d:
	l = A
	n = B
	o = 4
	goto f
h:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	r = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	u = N
	goto k
b:
	m.StepsLeft = b - 1
	z = Fn5565(m, e, 4)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	k = Fn5577(m, l2, r, u, W, z)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(k) <= 4294967279 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5572(m, k)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	if f != 4 {
		e = c
		goto b
	}
	j = l0 + 96
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if w != 6 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	e = U
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	goto e
o:
	if w == 1 {
		e = c
		goto b
	}
	x = 4
	m.StepsLeft = b - 1
	y = Fn9631(m, j, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if y != 0 {
		e = y
		goto b
	}
	l = j
	n = x
	o = 5
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto c
}
func Fn26606(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	w = Fn11748(m, d)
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
	f = Fn11440(m, y+3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11505(m, f, h, 2449)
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
	Fn7202(m, g, 8504706, 5, f, o)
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
	Fn7202(m, g, 8777459, 11, f, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn11437(m)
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
	Fn7202(m, g, 8572114, 4, f, c+16)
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
	Fn9612(m)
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
	u = Fn11709(m, d)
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
	K = *(*int32)(unsafe.Add(a, _consts[140]))
	if K == g {
		goto h
	}
	m.StepsLeft = b - 1
	P = Fn11487(m, j, e, i)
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
	Fn7216(m, c, i, 3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn11487(m, j, e, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
