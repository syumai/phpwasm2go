package p134

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p128"
	"math"
	"unsafe"
)

func Fn68(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, d, g, e, k, l, r, h, i, s, c, n, f, t, j, u int32
	var v, o, w, p int32
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l0
	g = l0
	e = 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if k != 44 {
		goto c
	}
	p = e + 1
d:
	g = g + 1
	e = p
	goto b
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return l
a:
	goto e
c:
	if k != 0 {
		p = e
		goto d
	}
	m.StepsLeft = a - 1
	l = Fn9603(m, e+1, 32)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	h = l0
	i = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if s == 0 {
		goto a
	}
	c = i + l
	n = d + 12
	f = *(*int32)(unsafe.Add(b, uint32(n)))
	if f != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	*(*int64)(unsafe.Add(b, uint32(c+24))) = 0
	*(*int64)(unsafe.Add(b, uint32(c+16))) = base.I64_extend_i32_u(l1)
	*(*int32)(unsafe.Add(b, uint32(c+12))) = 1
	*(*int32)(unsafe.Add(b, uint32(c+8))) = 9104672
	*(*int32)(unsafe.Add(b, uint32(c+4))) = 5
	w = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = w
	i = i + 32
	goto g
f:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	t = Fn26281(m, f, 9004823)
	b = m.M
	a = m.StepsLeft
	j = t + f
	u = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if u != 0 {
		goto j
	}
	o = 0
k:
	*(*int32)(unsafe.Add(b, uint32(n))) = o
	goto i
j:
	v = 0
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(v)
	o = j + 1
	goto k
}
func Fn259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, N, c, r, s, e, g, t, u, v, h, i, w, x, j, y int32
	var z, A, k, B, l, n, o, O, P, d, Q, p, C, D, E, F int32
	var G, q, R, S, T, H, I, J, U, V, W, X, Y, K, L int32
	f = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	r = c + 12
	s = c + 8
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == f {
		l = f
		n = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if e <= g {
		l = f
		n = 0
		goto b
	}
	t = e + g
	u = 0
	if u < t {
		goto d
	}
	v = u
e:
	if g < 0 {
		goto f
	}
	h = g
g:
	i = e - h
	w = 0
	if w < i {
		goto h
	}
	x = w
i:
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	y = i + j
	z = 0
	if z < y {
		goto j
	}
	A = z
k:
	if j < 0 {
		goto l
	}
	k = j
m:
	if e < k+h {
		goto n
	}
	B = k
o:
	l = h
	n = B
b:
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	d = Fn9582(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 8 <= uint32(o) {
		goto q
	}
	q = 8
r:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	m.StepsLeft = b - 1
	R = Fn159(m, q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = T
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H <= 0 {
		L = d
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I + J
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn249(m, d, U+(V-J)&(I+W)<<4)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = Y - 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	H = K
	goto s
d:
	v = t
	goto e
f:
	h = v
	goto g
h:
	x = i
	goto i
j:
	A = y
	goto k
l:
	k = A
	goto m
n:
	B = x
	goto o
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return L
p:
	m.StepsLeft = b - 1
	O = Fn232(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		L = O
		goto c
	}
a:
	m.StepsLeft = b
	return 0
q:
	p = 1
	C = o - p
	D = int32(uint32(C)>>(uint(p)%32)) | C
	E = int32(uint32(D)>>2) | D
	F = int32(uint32(E)>>4) | E
	G = int32(uint32(F)>>8) | F
	q = int32(uint32(G)>>16) | G + p
	goto r
}
func Fn312(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, B, n, d, C, e, f, o, p, q, j, D int32
	var r, s, g, h, E, t, k, i, F, u, G, v, H, I, J, l int32
	var w int32
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	z = Fn9651(m, y, 8638041, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(B-8)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = m.G0
	e = C - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(p) <= uint32(d) {
		k = o
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q != p {
		goto e
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	k = D + d<<5
b:
	i = k
g:
	if i == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	I = Fn459(m, i, i+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = I
i:
	m.G0 = e + 16
	if l != 0 {
		goto j
	}
	w = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto d
l:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = 5
	g = r + j<<(uint(s)%32)
	h = j
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r+q<<(uint(s)%32)) <= uint32(g) {
		k = o
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if E != 0 {
		goto n
	}
	t = h
o:
	g = g + 32
	h = t
	goto m
e:
	j = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(j) <= uint32(d) {
		goto l
	}
	goto f
n:
	if d != h {
		t = h + 1
		goto o
	}
	i = g
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	u = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u - 1
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if u != 0 {
		goto p
	}
	v = 8818422
q:
	m.StepsLeft = b - 1
	Fn169(m, G, v, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 0
	goto i
p:
	v = 8817821
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	w = 776
	goto k
}
func Fn320(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, B, C, D, E, F, k, G, p, H, I, J, K int32
	var d, l, L, e, n, N, O, P, q, Q, r, R, s, t, g, S int32
	var T, h, f, o, U, V, W, u, X, v, Y, w, x, i, Z, aa int32
	var j, ab int32
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	A = Fn9651(m, z, 8389961, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C-8)))
	m.StepsLeft = b - 1
	Fn231(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(k)+8))
	p = 8
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H-p)))
	J = *(*int32)(unsafe.Add(a, uint32(k)+16))
	K = *(*int32)(unsafe.Add(a, uint32(k)+20))
	d = J
	l = K
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto g
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if L == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	n = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if N&4 != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = r + (R|n)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == -1 {
		goto c
	}
	g = t + r
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if n == S {
		goto l
	}
m:
	s = g + 12
	goto k
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	d = d + (G<<1&p ^ 24)
	l = l - 1
	goto i
n:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	o = 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if U&4 != 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = v + (Y|o)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == -1 {
		goto d
	}
	i = x + v
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if o == Z {
		goto q
	}
h:
	w = i + 12
	goto p
e:
	goto n
c:
	h = 0
	goto e
j:
	O = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(O) <= uint32(n) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	q = P + 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if Q != 0 {
		h = q
		goto e
	}
	goto c
l:
	T = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if T == 0 {
		h = g
		goto e
	}
	goto m
r:
	if base.B2i32(h == 0)|base.B2i32(j == 0) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn217(m, I, h, j)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
f:
	goto r
d:
	j = 0
	goto f
o:
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(V) <= uint32(o) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = W + 16
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if X != 0 {
		j = u
		goto f
	}
	goto d
q:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aa == 0 {
		j = i
		goto f
	}
	goto h
	goto h
}
func Fn403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, f, g, n, o, p, h, c, q, r, d, s, t int32
	var e int32
	var u int64
	if l1 == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k == 10 {
		goto d
	}
	f = l1
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if l2 == 3 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	c = Fn218(m, g, f, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		e = h
		goto b
	}
	switch l2 {
	case 0, 3:
		e = c
		goto b
	default:
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r != 10 {
		goto h
	}
i:
	e = c
b:
	m.StepsLeft = b
	return e
c:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	Fn169(m, i, 8774369, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = l + 8
	goto e
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	o = Fn195(m, n, f, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		e = 75657976
		goto b
	}
	goto g
h:
	m.StepsLeft = b - 1
	d = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	u = *(*int64)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto i
}
func Fn464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, e, n, o, p, q, r, s, f, g, t, u, h, v, w int32
	var i, x, y, z, d, A, j, B, k, C, D, E int32
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	n = Fn8430(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	m.StepsLeft = b - 1
	p = Fn462(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn463(m, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = c + 8
	g = c + 4
	m.StepsLeft = b - 1
	Fn8422(m, f, p, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8422(m, f, r, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(h+v)+16)) = uint8(w)
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	y = Fn9584(m, i+16, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	k = B - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn8431(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn26300(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, h, i, j, e, k, f, g, l, n, o, p, d int32
	var q int64
	m.StepsLeft = a - 1
	b = Fn9582(m, 1, 48)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = l1
	switch l1 - 36 {
	case 0:
		goto d
	case 1, 2, 3, 4, 5, 8:
		goto c
	case 6:
		goto e
	case 7:
		goto f
	case 9:
		d = b
		goto b
	default:
	}
	if l1 != 58 {
		goto c
	}
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = l3
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	Fn484(m, b, 1)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	goto b
e:
	*(*int64)(unsafe.Add(c, uint32(b)+32)) = l3
	if l3 <= 0 {
		d = b
		goto b
	}
	f = base.I32_wrap_i64(l3)
	m.StepsLeft = a - 1
	g = Fn9582(m, f, 4)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+40)) = g
	m.StepsLeft = a - 1
	n = Fn487(m, l0, f, g, base.B2i32(l2 != 0), 1)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 <= n {
		d = b
		goto b
	}
	goto c
d:
	*(*int64)(unsafe.Add(c, uint32(b)+16)) = l3
	m.StepsLeft = a - 1
	e = Fn597(m, l0, base.I32_wrap_i64(l3))
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+24)) = e
	q = *(*int64)(unsafe.Add(c, uint32(b)+16))
	if base.B2i32(q == -1)|e != 0 {
		d = b
		goto b
	}
	goto c
f:
	if l2 == 0 {
		d = b
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn9584(m, l2, base.I32_wrap_i64(l3))
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(c, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(c, uint32(b)+24)) = i
	m.StepsLeft = a
	return b
}
func Fn514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, e, j, k, l, n, o, p, c, d, q, f, r, s int32
	var t, u int32
	g = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[2])))
	if g == 36 {
		goto b
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k)+128)))
	if l != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9678(m, l2+81952, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o)+128)))
	if p != 1 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	Fn9682(m, l2+81952, e, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn9526(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[3])))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	e = Fn597(m, h, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	goto c
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[4])))
	m.StepsLeft = b - 1
	d = Fn9574(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(r)
	goto g
h:
	base.MemoryCopy(m, f, e, c)
	goto i
}
func Fn533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, g, o, p, h, d, e, q, r, s, t int32
	var u int32
	var f int64
	_ = t
	i = m.G0
	c = i - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[2])))
	if j != 58 {
		goto c
	}
	f = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[4])))
	if uint64(f-2147483648) <= 18446744069414584319 {
		goto d
	}
	d = base.I32_wrap_i64(f)
	e = 4
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q)+128)))
	if r != 1 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	t = Fn11485(m, s, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k)+128)))
	if l != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9678(m, l2+81952, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
a:
	m.StepsLeft = b
	return
d:
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	g = Fn12088(m, 0, 8763119, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if p&64 != 0 {
		goto h
	}
	h = 262
i:
	d = g
	e = h
	goto e
h:
	h = 6
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
}
func Fn685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, e, k int64
	var l, b, n, o, p, f, q, g, r, s, h, t, i, u, v, j int32
	var w, x, y, z, A int32
	_ = z
	d = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	m.StepsLeft = c - 1
	n = Fn596(m, l1, b+28, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p != 42 {
		goto b
	}
	f = b + 8
	e = *(*int64)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn605(m, f, e)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	g = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l1, f, base.I32_wrap_i64(e))
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != -1 {
		j = g
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if s == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = t - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn12035(m, u)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	j = -1
c:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+128)))
	if w == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	z = Fn11486(m, y, b+8)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return j
a:
	m.StepsLeft = c
	return 0
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	k = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto e
}
func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, g, j, k, l, n, o, e, p, c, q, h, r, s, f int32
	_, _ = j, n
	i = m.G0
	d = i - 16
	m.G0 = d
	if uint32(l1-2147483646) <= 2147483648 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn597(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn9574(m, l1&-8+24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	h = c + 16
	if l1 != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+h))) = uint8(r)
	m.StepsLeft = a - 1
	Fn9526(m, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return f
c:
	g = 1
	m.StepsLeft = a - 1
	j = Fn587(m, l0, g, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	l = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	n = Fn10179(m, l, 0, 8766149, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 2
		f = -1
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 2
	f = -1
	goto b
e:
	base.MemoryCopy(m, h, e, l1)
	goto f
}
func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, h, l, n, o, p, q, d, e, r, i, j, s, f, g int32
	k = m.G0
	c = k - 4112
	m.G0 = c
	h = 2
	m.StepsLeft = a - 1
	l = Fn588(m, l0, c+16, 4096, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 0 {
		goto c
	}
	if l1 == 45 {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	e = Fn9574(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	i = 0
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l3))) = e
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(d+j))) = uint8(s)
	f = i
	g = 262
b:
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = g
	m.G0 = c + 4112
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	f = -1
	g = h
	goto b
d:
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn589(m, l0, c+16, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn618(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	g = h
	goto b
e:
	f = 0
	g = 3
	goto b
f:
	base.MemoryCopy(m, j, c+16, d)
	goto g
}
func Fn740(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, c, p, y, z, A, e, j, d, k, B, q, f, l, C int32
	var D, g, n, E, F, h, r, o, s, G, t, H, I, J, K, i int32
	var L, N, u, O, v, P int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = c - 12
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c-8))))
	if z != 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c-24))))
	if A != 7 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c-32)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if uint32(d) < uint32(j) {
		goto h
	}
	k = d
i:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = B & 4
	if q != 0 {
		goto j
	}
	g = d
	n = d*24 + 8
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == k {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+n))))
	if F != 0 {
		h = g
		goto f
	}
	g = g + 1
	n = n + 24
	goto k
g:
	m.StepsLeft = b - 1
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
a:
	s = c - 48
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	t = c - 40
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn12036(m, G+H<<4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	i = Fn9549(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	N = 48
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	u = J + K<<4
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	m.StepsLeft = b - 1
	Fn12036(m, c-32)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	*(*int32)(unsafe.Add(a, uint32(c-24))) = v
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(c-8))) = uint8(P)
	goto b
e:
	if o != 0 {
		goto b
	}
	goto a
h:
	k = j
	goto i
c:
	o = 0
	goto e
f:
	if uint32(j) <= uint32(h) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q != 0 {
		goto l
	}
	o = r + h*24
	goto e
j:
	f = d
	l = d<<4 | 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == k {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
	if D != 0 {
		h = f
		goto f
	}
	f = f + 1
	l = l + 16
	goto m
l:
	o = r + h<<4
	goto e
}
func Fn1438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, x, f, y, g, d, z, A, h, i, B, j, e, C, D int32
	var k, l, E, n, o, p, q, r, s, t, F, u, G, H, v int32
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != 2 {
		goto c
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn9631(m, d, h)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		n = d
		o = h
		goto e
	}
	j = i
f:
	e = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C == 6 {
		goto g
	}
	k = 2
	m.StepsLeft = a - 1
	l = Fn9631(m, e, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		u = l
		goto b
	}
	n = e
	o = k
e:
	p = n
	q = 9
	r = o
	s = 4
h:
	t = 0
	m.StepsLeft = a - 1
	Fn9614(m, q, r, t, s, p)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = t
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return v
b:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	m.StepsLeft = a - 1
	G = Fn1421(m, l2, l3, l4, 8867400, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = G
	goto i
c:
	f = 2
	m.StepsLeft = a - 1
	Fn9613(m, f, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = 0
		p = g
		q = 1
		r = 0
		s = g
		goto h
	}
a:
	m.StepsLeft = a
	return 0
d:
	A = *(*int32)(unsafe.Add(b, uint32(d)))
	j = A
	goto f
g:
	D = *(*int32)(unsafe.Add(b, uint32(e)))
	u = D
	goto b
}
func Fn1474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, t, n, c, u, v, o, p, w, q, x, e, f, g, h int32
	var r, y, i, z, A, B, j, k, C, s int32
	_ = A
	l = 1
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(d) <= uint32(l) {
		goto d
	}
	c = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto e
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn9631(m, c, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if p != 0 {
		q = p
		goto b
	}
	e = o
	f = c
	g = 9
	h = 4
c:
	r = 0
	m.StepsLeft = a - 1
	Fn9614(m, g, e, r, h, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	s = r
f:
	m.StepsLeft = a
	return s
g:
	m.StepsLeft = a - 1
	i = Fn1405(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn1413(m, i, q)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = d - 1
	k = l0 - -64
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		s = i
		goto f
	}
	m.StepsLeft = a - 1
	Fn1418(m, i, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = j - 1
	k = k + 16
	goto h
d:
	m.StepsLeft = a - 1
	Fn9613(m, 2, -1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		n = 0
		e = n
		f = 0
		g = l
		h = n
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if x&8 == 0 {
		goto g
	}
	e = d
	f = c
	g = 10
	h = 0
	goto c
e:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	q = v
	goto b
}
func Fn1519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, w, c, x, g, y, d, z, A, h, i, B, j, e, C, D int32
	var k, l, E, n, o, p, q, r, s, t, F, u, G, H, v int32
	f = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != 2 {
		goto c
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn9631(m, d, h)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		n = d
		o = h
		goto e
	}
	j = i
f:
	e = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C == 6 {
		goto g
	}
	k = 2
	m.StepsLeft = a - 1
	l = Fn9631(m, e, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		u = l
		goto b
	}
	n = e
	o = k
e:
	p = n
	q = 4
	r = o
	s = 9
h:
	t = 0
	m.StepsLeft = a - 1
	Fn9614(m, s, r, t, q, p)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = t
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return v
b:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	m.StepsLeft = a - 1
	G = Fn1419(m, l2, 8886151, 8867400, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = G
	goto i
c:
	g = 2
	m.StepsLeft = a - 1
	Fn9613(m, g, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		p = 0
		q = f
		r = f
		s = 1
		goto h
	}
a:
	m.StepsLeft = a
	return 0
d:
	A = *(*int32)(unsafe.Add(b, uint32(d)))
	j = A
	goto f
g:
	D = *(*int32)(unsafe.Add(b, uint32(e)))
	u = D
	goto b
}
func Fn1578(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, d, v, w, x, y, e, f, g, h, L, N, z, A, i, O int32
	var j, B, C, k, l, n, o, P, Q, D, E, p, R, F, G, H int32
	var q, r, s, t, S, T, I, J, u, U, c int32
	K = m.G0
	d = K - 16
	m.G0 = d
	if l1 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w == 7 {
		goto g
	}
	j = w
h:
	if j == 6 {
		goto i
	}
	F = j
j:
	if F != 5 {
		goto b
	}
	G = l1 + 16
	H = 8920333
	if G == H {
		goto k
	}
	q = G
	r = H
	s = 5
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto m
	}
	t = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[7]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[7]))))
	if I == J {
		q = q + t
		r = r + t
		s = s - t
		goto l
	}
	u = I - J
c:
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	c = 0
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
f:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	c = v
	goto a
g:
	x = l1 + 16
	y = 8904923
	if x == y {
		goto n
	}
	e = x
	f = y
	g = 7
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto p
	}
	h = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[7]))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[7]))))
	if z == A {
		e = e + h
		f = f + h
		g = g - h
		goto o
	}
	i = z - A
d:
	if i == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = O
	goto h
n:
	i = 0
	goto d
p:
	i = 0
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	c = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	c = 0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1 + 16
	m.StepsLeft = b - 1
	Fn9113(m, 0, 2, 9033183, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto s
	}
	c = -1
	goto a
i:
	B = l1 + 16
	C = 8904931
	if B == C {
		goto t
	}
	k = B
	l = C
	n = 6
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto v
	}
	o = 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[7]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[7]))))
	if D == E {
		k = k + o
		l = l + o
		n = n - o
		goto u
	}
	p = D - E
e:
	if p == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = R
	goto j
t:
	p = 0
	goto e
v:
	p = 0
	goto e
k:
	u = 0
	goto c
m:
	u = 0
	goto c
s:
	m.StepsLeft = b
	return 0
}
func Fn1638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, c, g, h, H, I, J, p, K, L, q, N, i, d, j, r int32
	var s, t, O, u, v, w, x, y, k, z, A, B, C, P, D, l int32
	var n, E, F, o, Q, R, S, T, e, f int32
	var U int64
	_, _ = Q, S
	G = m.G0
	c = G - 4112
	m.G0 = c
	g = -1
	h = 2
	m.StepsLeft = a - 1
	H = Fn588(m, l2, c+16, 4095, c+12)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 0 {
		e = g
		f = h
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	switch J - 42 {
	case 0:
		goto d
	default:
		e = g
		f = h
	case 3:
		goto e
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
	m.G0 = c + 4112
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	q = Fn11437(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = c + 16 | 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = i + 1
	j = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	r = j & 255
	if base.B2i32(r == 32)|base.B2i32(4294967290 < uint32(j-14)) != 0 {
		i = d
		goto f
	}
	s = 1
	switch r - 43 {
	case 0:
		t = s
		goto c
	default:
	case 2:
		goto g
	}
	u = d - 1
	v = j
	w = s
h:
	x = 0
	y = v - 48
	if uint32(y) <= 9 {
		goto i
	}
	l = x
j:
	if w != 0 {
		goto k
	}
	n = l
l:
	E = 0
	if E < n {
		goto m
	}
	F = E
n:
	o = F
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	e = 0
	f = 775
	goto b
e:
	p = 1
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn589(m, l2, c+16|p, K-p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = g
	f = h
	goto b
c:
	O = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	u = d
	v = O
	w = t
	goto h
g:
	t = 0
	goto c
i:
	k = u + 1
	z = y
	A = x
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 10
	C = A*B - z
	P = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	D = P - 48
	if uint32(D) < uint32(B) {
		k = k + 1
		z = D
		A = C
		goto q
	}
	l = C
	goto j
k:
	n = 0 - l
	goto l
m:
	F = n
	goto n
p:
	U = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(c))) = U
	m.StepsLeft = a - 1
	Q = Fn625(m, l0, l1, l2, l3, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	S = Fn11485(m, q, l1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = o - 1
	goto o
}
func Fn1819(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, d, q, e, r, f, s, g, t, h, u, i, v int32
	var w, j, x, y, k, z, A, l, B, C int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn1817(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11818(m, c, l0)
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
	v = Fn2076(m, i)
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
	x = Fn2076(m, j)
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
	z = Fn2076(m, k)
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
	B = Fn2078(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-16))) = B
	goto i
}
func Fn1908(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[8]))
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
	l = Fn9652(m, i, g, 8630291, b)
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
	Fn1909(m, o, p, q, r, s)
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
func Fn1977(m *base.Module, l0 int32) int32 {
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
	v = 8689694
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
	s = 8689726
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
	p = 8516726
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
	l = 8761730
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
	i = 8445026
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
	f = 8436570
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
func Fn2030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	G = 10352256
	i = 8818762
	m.StepsLeft = a - 1
	j = Fn26286(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn26286(m, l0)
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
	I = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[9]))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(W)+uint32(_consts[9]))))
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
	r = 8452177
	m.StepsLeft = a - 1
	s = Fn26286(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn26286(m, l0)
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
	L = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[9]))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[9]))))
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
	c = 10332176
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
	d = 10352272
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
	z = Fn26286(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn26286(m, h)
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
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[9]))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+uint32(_consts[9]))))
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
func Fn2043(m *base.Module, l0 int32) int64 {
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
	g = Fn9582(m, 1, d)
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
	r = Fn26069(m, g, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9526(m, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn26202(m, float64(10), base.F64_convert_i32_s(7-d))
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
func Fn2060(m *base.Module, l0 int32) {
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
	Fn9526(m, l0)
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
	Fn9526(m, c)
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
	Fn9526(m, d)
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
	Fn9526(m, e)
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
	Fn9526(m, f)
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
	Fn9526(m, g)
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
	Fn9526(m, h)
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
	Fn9526(m, i)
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
	Fn9526(m, j)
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
	Fn2064(m, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, U, c, d, V, y, h, i, j, z, A, B, k, C, l, D int32
	var W, X, n, o, E, F, G, p, H, I, Y, e, Z, J, q, r int32
	var s, K, L, N, t, O, u, v, w, P, Q, R, x, S, T, f int32
	g = 1
	U = *(*int32)(unsafe.Add(b, _consts[10]))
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
	X = Fn2670(m, D, W)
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
	w = 8726686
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
	o = 8726686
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
func Fn2793(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9631(m, d, h)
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
	Fn9614(m, j, l, 0, n, k)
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
	s = Fn12417(m, D, o+16)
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
	Fn3183(m, s, l1, q)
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
	Fn9613(m, g, g)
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
	Fn12111(m, 0, 8860104, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn2686(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, D, c, E, F, s, G, t, h, u, i, j, v, H, w int32
	var e, k, I, l, J, K, n, o, x, y, L, f, N, g, O, P int32
	var Q, z, p, R, q, A, S, B, T, U, V, W, C int32
	d = 0
	if l0 == d {
		c = d
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	if r == 0 {
		c = d
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(r)))
	c = D
c:
	if c == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(b, _consts[11]))
	s = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if s == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	G = Fn2698(m, s, F)
	b = m.M
	a = m.StepsLeft
	t = G
h:
	if t != 0 {
		goto i
	}
	k = d
j:
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	l = Fn2864(m, l0, c, I, k)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l != 0 {
		goto k
	}
	C = -1
l:
	m.StepsLeft = a
	return C
f:
	m.StepsLeft = a - 1
	Fn2686(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
g:
	t = 0
	goto h
i:
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	u = 8688165
	if h == u {
		goto m
	}
	if h == 0 {
		goto n
	}
	i = h
	j = u
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if v != H {
		goto p
	}
	w = 1
	if v != 0 {
		i = i + w
		j = j + w
		goto o
	}
	e = 1
b:
	k = base.B2i32(e != 0)
	goto j
m:
	e = 1
	goto b
n:
	e = 0
	goto b
p:
	e = 0
	goto b
k:
	if k == 0 {
		q = c
		goto d
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(b, uint32(K)+12))
	o = 0
	x = *(*int32)(unsafe.Add(b, uint32(n)+60))
	if x == o {
		f = o
		goto e
	}
	m.StepsLeft = a - 1
	y = Fn11509(m, x, base.I32_rotl(c, int32(29)))
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		f = o
		goto e
	}
	L = *(*int32)(unsafe.Add(b, uint32(y)))
	f = L
e:
	if f == 0 {
		goto q
	}
	z = f
r:
	p = z
s:
	if p != 0 {
		q = p
		goto d
	}
	m.StepsLeft = a - 1
	Fn12408(m, l)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
d:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(b, uint32(A)+8))
	B = S + 1
	if B != 0 {
		goto t
	}
u:
	m.StepsLeft = a - 1
	Fn3243(m, q)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	V = Fn2966(m, U, l, q, 0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = V - 1
	goto l
q:
	N = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	g = Fn12430(m, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		p = 0
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(g)+20)) = c
	m.StepsLeft = a - 1
	Fn3262(m, n, c)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3260(m, n, c, g)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = g
	goto r
t:
	*(*int32)(unsafe.Add(b, uint32(A)+8)) = B
	goto u
}
func Fn3098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	e = 8542802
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
	Fn2132(m, d, l2, l3, 9065583, b+16)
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
	j = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[12])))
	e = j
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c - 1
	Fn2132(m, d, l2, l3, 9065682, b)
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
func Fn3432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var g, c, a, e, j, k, l, f, n, o, h, p, q, r, i, s int32
	g = l1 + 512
	c = l2
	a = l1
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(uint32(g-1) <= uint32(a))|base.B2i32(uint32(l2+l3) <= uint32(c)) != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if e == 0 {
		goto a
	}
	if 95 <= uint32((e-32)&255) {
		goto d
	}
b:
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(e)
	i = a + 1
e:
	c = c + 1
	a = i
	goto c
f:
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(s)
	m.StepsLeft = d
	return l1
a:
	goto f
g:
	if uint32(g-4) <= uint32(a) {
		goto a
	}
	k = 92
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	f = 48
	n = int32(uint32(l)>>6) | f
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	h = 7
	p = int32(uint32(o)>>3)&h | f
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	r = q&h | f
	*(*uint8)(unsafe.Add(b, uint32(a)+3)) = uint8(r)
	i = a + 4
	goto e
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if j&256 == 0 {
		goto g
	}
	goto b
	goto b
}
func Fn3435(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	_ = q
	d = m.G0
	b = d - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+11)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+14)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+15)))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = p
	*(*int32)(unsafe.Add(a, uint32(b+36))) = o
	*(*int32)(unsafe.Add(a, uint32(b+32))) = n
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	*(*int32)(unsafe.Add(a, uint32(b+20))) = j
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c - 1
	q = Fn9304(m, l0, l1, 8843270, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = c
		return
	}
	m.G0 = b + 48
	m.StepsLeft = c
	return
}
func Fn3687(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	j = Fn9651(m, 1, 8882378, d)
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
	q = Fn3727(m, o, b, float32(1), float32(127))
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
func Fn3867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var g, y, i, j, k, a, d, h, e, f, z, A, l, B, n, C int32
	var o, D, p, q, r, s, t, u, v, w, x int32
	g = 0
	y = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[14])))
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
func Fn3920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3966(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn3953(m, d, c+28, j)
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
	L = Fn3953(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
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
		x = 8631108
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
	T = Fn9609(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn9620(m, 2, 8609137, c)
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
	Fn9614(m, 1, g, y, y, f)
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
	Fn3942(m, l1, c+20)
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
	Fn21601(m, X, Y, Z)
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
	Fn9613(m, p, p)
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
	E = *(*int32)(unsafe.Add(a, _consts[15]))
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
		t = 8631108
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
	J = Fn9609(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8609137, c+16)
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
	t = 8679740
	goto f
r:
	h = 8694138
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
	x = 8679740
	goto e
l:
	i = 8694138
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn3967(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn3953(m, d, c+28, j)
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
	L = Fn3953(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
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
		x = 8631108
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
	T = Fn9609(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn9620(m, 2, 8609137, c)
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
	Fn9614(m, 1, g, y, y, f)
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
	Fn3942(m, l1, c+20)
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
	Fn21656(m, X, Y, Z)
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
	Fn9613(m, p, p)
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
	E = *(*int32)(unsafe.Add(a, _consts[15]))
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
		t = 8631108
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
	J = Fn9609(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8609137, c+16)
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
	t = 8679740
	goto f
r:
	h = 8694138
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
	x = 8679740
	goto e
l:
	i = 8694138
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn3968(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn3953(m, d, c+28, j)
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
	L = Fn3953(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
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
		x = 8631108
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
	T = Fn9609(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn9620(m, 2, 8609137, c)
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
	Fn9614(m, 1, g, y, y, f)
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
	Fn3942(m, l1, c+20)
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
	Fn21633(m, X, Y, Z)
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
	Fn9613(m, p, p)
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
	E = *(*int32)(unsafe.Add(a, _consts[15]))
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
		t = 8631108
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
	J = Fn9609(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8609137, c+16)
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
	t = 8679740
	goto f
r:
	h = 8694138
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
	x = 8679740
	goto e
l:
	i = 8694138
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn3969(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn3953(m, d, c+28, j)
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
	L = Fn3953(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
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
		x = 8631108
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
	T = Fn9609(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn9620(m, 2, 8609137, c)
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
	Fn9614(m, 1, g, y, y, f)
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
	Fn3942(m, l1, c+20)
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
	Fn21625(m, X, Y, Z)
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
	Fn9613(m, p, p)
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
	E = *(*int32)(unsafe.Add(a, _consts[15]))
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
		t = 8631108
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
	J = Fn9609(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8609137, c+16)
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
	t = 8679740
	goto f
r:
	h = 8694138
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
	x = 8679740
	goto e
l:
	i = 8694138
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn3971(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn3953(m, d, c+28, j)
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
	L = Fn3953(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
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
		x = 8631108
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
	T = Fn9609(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn9620(m, 2, 8609137, c)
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
	Fn9614(m, 1, g, y, y, f)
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
	Fn3942(m, l1, c+20)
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
	Fn21607(m, X, Y, Z)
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
	Fn9613(m, p, p)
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
	E = *(*int32)(unsafe.Add(a, _consts[15]))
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
		t = 8631108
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
	J = Fn9609(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8609137, c+16)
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
	t = 8679740
	goto f
r:
	h = 8694138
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
	x = 8679740
	goto e
l:
	i = 8694138
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn3972(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn3953(m, d, c+28, j)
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
	L = Fn3953(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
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
		x = 8631108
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
	T = Fn9609(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn9620(m, 2, 8609137, c)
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
	Fn9614(m, 1, g, y, y, f)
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
	Fn3942(m, l1, c+20)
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
	Fn21665(m, X, Y, Z)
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
	Fn9613(m, p, p)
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
	E = *(*int32)(unsafe.Add(a, _consts[15]))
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
		t = 8631108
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
	J = Fn9609(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8609137, c+16)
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
	t = 8679740
	goto f
r:
	h = 8694138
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
	x = 8679740
	goto e
l:
	i = 8694138
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn3973(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn3953(m, d, c+28, j)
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
	L = Fn3953(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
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
		x = 8631108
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
	T = Fn9609(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn9620(m, 2, 8609137, c)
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
	Fn9614(m, 1, g, y, y, f)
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
	Fn3942(m, l1, c+20)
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
	Fn21631(m, X, Y, Z)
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
	Fn9613(m, p, p)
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
	E = *(*int32)(unsafe.Add(a, _consts[15]))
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
		t = 8631108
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
	J = Fn9609(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8609137, c+16)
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
	t = 8679740
	goto f
r:
	h = 8694138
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
	x = 8679740
	goto e
l:
	i = 8694138
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn4004(m *base.Module, l0 int32, l1 int32) {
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
	Fn9614(m, p, r, 0, q, o)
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
	Fn9613(m, k, k)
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
	U = Fn10158(m, x, 8561867, x)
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
	S = Fn3943(m, Q-w, R, w, 0)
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
	Fn9659(m, ag, ah)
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
	ae = Fn10158(m, C, 8514282, C)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn4028(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r&255)+uint32(_consts[16]))))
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
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z^G&255)+uint32(_consts[16]))))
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
	af = int32(*(*uint8)(unsafe.Add(b, uint32(x&255)+uint32(_consts[16]))))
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
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj^Q&255)+uint32(_consts[16]))))
	S = ai ^ ak
	*(*uint8)(unsafe.Add(b, uint32(R))) = uint8(S)
	h = h + 1
	Q = S
	goto y
}
func Fn4038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
						Fn4033(m, l0, T, h+c&-8, 0, c&7)
						b = m.M
						a = m.StepsLeft
						m.StepsLeft = a - 1
						Fn4037(m, l0)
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
				Fn4033(m, l0, ai, d+e&-8, 0, e&7)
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
					Fn4033(m, l0, R, Q, S, t)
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
			Fn4037(m, l0)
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
func Fn4149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
					Fn4156(m, l0, i, j)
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
				Fn4156(m, l0, n, o)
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
func Fn4223(m *base.Module, l0 int32) {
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
	n = *(*int32)(unsafe.Add(b, _consts[17]))
	j = *(*int32)(unsafe.Add(b, _consts[18]))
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
	Fn7956(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8798745
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8433692
	m.StepsLeft = a - 1
	Fn7959(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8511500
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 48
	m.StepsLeft = a - 1
	Fn7959(m, 2, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7958(m)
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
	q = Fn9302(m, d, c+i-d, 9055775, c+32)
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
func Fn4224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, l, d, n, o, p, q, e, r, s, t int32
	var u, v, w, f int32
	_, _, _, _, _ = k, n, p, r, t
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn11608(m, 21770128, l1, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn9334(m, 9005031, 21771316)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
		goto b
	}
	f = -1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	k = Fn10122(m, 8890192, 10, 8418962, 1, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[19]))
	*(*int32)(unsafe.Add(b, uint32(c))) = d >> 8
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d & 255
	m.StepsLeft = a - 1
	n = Fn9304(m, 75566000, 16, 8814521, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn10122(m, 8884675, 13, 75566000, 1, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 1
	m.StepsLeft = a - 1
	r = Fn10120(m, 8854069, 24, e, e, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn10120(m, 8873503, 35, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9191(m, 8554207, 16, 2704)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9190(m, 8554207, 16, 2705)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	goto c
}
func Fn4261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn23288(m, i, i, d+12, l0, l1, -1, l2)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(j != 15)&base.B2i32(j != -124) != 0 {
		f = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e = Fn9577(m, 2, g, 24)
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
	Fn23288(m, l, g&2147483647+k, h, l0, l1, -1, l2)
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
	Fn9526(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	f = c
	goto a
}
func Fn4283(m *base.Module, l0 int32) {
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
	Fn7956(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = 8798745
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 8433601
	m.StepsLeft = a - 1
	Fn7959(m, 2, c - -64)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8990327
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8603533
	m.StepsLeft = a - 1
	Fn7959(m, 2, c+48)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8990327
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8603516
	m.StepsLeft = a - 1
	Fn7959(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn25394(m, c+76)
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
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8995098
	*(*int32)(unsafe.Add(b, uint32(c))) = 8603347
	m.StepsLeft = a - 1
	Fn7959(m, 2, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7958(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9213(m, l0)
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
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8603497
	m.StepsLeft = a - 1
	Fn7959(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4332(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, o, p, q, r, g, h, s, i, j, f, t, u, k, v int32
	var w, x, y, c, d, z, l, A int32
	n = m.G0
	e = n - 16
	m.G0 = e
	m.StepsLeft = b - 1
	Fn4266(m, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h = g - 16
	m.StepsLeft = b - 1
	Fn4266(m, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = 12
	f = g - j
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	m.StepsLeft = b - 1
	k = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, i, e+j, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[20])) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < x {
		goto c
	}
	if k == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	d = Fn9574(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(A)
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4274(m, h, 8449896)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
d:
	base.MemoryCopy(m, l, k, c)
	goto e
}
func Fn4393(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, c, n, o, p, q, f, r, s, t, g, h, u, d, i int32
	var v, w, x, j, y, z, A, k, B, C, D int32
	e = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn4266(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if p == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	r = Fn9652(m, o, f, 8882378, c)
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
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	h = g - 32
	m.StepsLeft = b - 1
	Fn4266(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g-24)))
	if d == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	m.StepsLeft = b - 1
	j = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+48))
	m.StepsLeft = b - 1
	k = m.T0[A].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4459(m, k, l1, 1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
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
	f = l0 + 16
	goto d
e:
	i = 0
	m.StepsLeft = b - 1
	Fn12111(m, i, 8549356, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn4273(m, h, 7, 8709407)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4520(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, c, l, n, o, p, f, q, r, s, d, g, t, h, i int32
	var u, v, j, w, x, y int32
	e = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn4266(m, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if o == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	q = Fn9652(m, n, f, 8882378, c)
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
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	g = d - 16
	m.StepsLeft = b - 1
	Fn4266(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if h == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+256))
	j = d - 12
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, _consts[20])) = w
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < x {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = l0 + 16
	goto d
e:
	i = 0
	m.StepsLeft = b - 1
	Fn12111(m, i, 8565796, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn4274(m, g, 8793761)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4525(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, c, l, n, o, p, f, q, r, s, d, g, t, h, i int32
	var u, v, j, w, x, y int32
	e = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn4266(m, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if o == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	q = Fn9652(m, n, f, 8882378, c)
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
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	g = d - 16
	m.StepsLeft = b - 1
	Fn4266(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if h == 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+260)))
	j = d - 12
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, _consts[20])) = w
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < x {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = l0 + 16
	goto d
e:
	i = 0
	m.StepsLeft = b - 1
	Fn12111(m, i, 8565796, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn4274(m, g, 8793761)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4527(m *base.Module, l0 int32, l1 int32) {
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
	Fn4266(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if p == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	r = Fn9652(m, o, e, 8882378, c)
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
	Fn4266(m, g)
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
	Fn4459(m, k, l1, 1)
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
	Fn12111(m, i, 8565796, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn4273(m, g, 7, 8709863)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4533(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, c, o, p, q, r, g, s, t, u, v, h, w, x, i int32
	var y, d, j, z, k, A, B, e, l int32
	f = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	m.StepsLeft = b - 1
	Fn4266(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if q == 8 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = b - 1
	s = Fn9652(m, p, g, 8637933, c)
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
	if 24 <= uint32(u) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4266(m, i-16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if d == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 23 < uint32(k) {
		e = 0
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if A != 0 {
		e = 1
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+k<<2)+128))
	e = base.B2i32(B != 0)
c:
	if e != 0 {
		goto h
	}
	l = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	g = l0 + 16
	goto e
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == 8 {
		goto j
	}
	h = 2
k:
	m.StepsLeft = b - 1
	Fn9621(m, h, 8765795, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
j:
	h = 1
	goto k
g:
	j = 0
	m.StepsLeft = b - 1
	Fn12111(m, j, 8565796, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	l = 3
	goto i
}
func Fn4535(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, c, l, n, o, p, g, q, r, s, t, h, u, v, i int32
	var w, d, j, x, e, y, z int32
	f = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	m.StepsLeft = b - 1
	Fn4266(m, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if o == 8 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = b - 1
	q = Fn9652(m, n, g, 8637933, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(s-8) <= 4294967288 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4266(m, i-16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if d == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 6 < uint32(e-1) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if y == e {
		goto c
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	g = l0 + 16
	goto e
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t == 8 {
		goto h
	}
	h = 2
i:
	m.StepsLeft = b - 1
	Fn9621(m, h, 8640323, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	h = 1
	goto i
g:
	j = 0
	m.StepsLeft = b - 1
	Fn12111(m, j, 8565796, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4537(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, o, c, p, q, r, s, h, t, u, v, w, i, x, y, j int32
	var z, d, k, A, e, l, n, f, B, C int32
	g = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	m.StepsLeft = b - 1
	Fn4266(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if r == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	t = Fn9652(m, q, h, 8637933, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(v-8) <= 4294967288 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4266(m, j-16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if d == 0 {
		goto f
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	l = 7
	if uint32(l) <= uint32(e) {
		goto g
	}
	n = e
h:
	if e != 0 {
		goto i
	}
	f = 1
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+260)))
	if f != B {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = l0 + 16
	goto d
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if w == 8 {
		goto m
	}
	i = 2
n:
	m.StepsLeft = b - 1
	Fn9621(m, i, 8956590, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
m:
	i = 1
	goto n
f:
	k = 0
	m.StepsLeft = b - 1
	Fn12111(m, k, 8565796, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	n = l
	goto h
i:
	f = n
	goto j
k:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(d)+260)) = uint8(f)
	goto l
}
func Fn4542(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, c, k, l, n, o, e, p, q, r, s, f, t, u, g int32
	var v, h, i, w, x int32
	d = 0
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	m.StepsLeft = b - 1
	Fn4266(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if n == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	p = Fn9652(m, l, e, 8637933, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 3 <= uint32(r) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4266(m, g-16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if h == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+252)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	e = l0 + 16
	goto d
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if s == 8 {
		goto g
	}
	f = 2
h:
	m.StepsLeft = b - 1
	Fn9621(m, f, 8918272, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	f = 1
	goto h
f:
	i = 0
	m.StepsLeft = b - 1
	Fn12111(m, i, 8565796, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4680(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4266(m, f-16)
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
	e = Fn4262(m, l, u, l2)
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
	w = *(*int32)(unsafe.Add(a, _consts[23]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn9736(m, w, x, 8769354, 2, c+8)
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
func Fn4764(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, c, u, h, v, i, w, g, x, y, j, z, A, k, l int32
	var n, o, B, p, C, q, r, D, s, E, F, d, e, G int32
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn4266(m, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != h {
		goto d
	}
	g = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 4 {
		goto e
	}
	j = 1
	m.StepsLeft = a - 1
	z = Fn9638(m, g, c+12, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	k = g
	l = 9
	n = j
f:
	o = 0
	m.StepsLeft = a - 1
	Fn9614(m, l, n, o, o, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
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
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn4266(m, p-16)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(p-8)))
	if q == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 6 <= uint32(base.I32_rotl(s-268435456, int32(4))) {
		goto h
	}
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	m.StepsLeft = a - 1
	e = Fn25742(m, q, d+12)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		goto i
	}
j:
	m.G0 = d + 16
	goto b
d:
	i = 1
	m.StepsLeft = a - 1
	Fn9613(m, i, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = f
	l = h
	n = f
	goto f
e:
	y = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = y
	goto c
g:
	r = 0
	m.StepsLeft = a - 1
	Fn12111(m, r, 8555018, r)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn9621(m, 1, 8906153, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = s
	G = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = G | 16
	goto j
}
func Fn4772(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn9645(m, d, c+12, c+8, l)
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
	Fn9614(m, o, p, 0, q, n)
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
	C = Fn4775(m, l1, f, g)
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
	Fn9613(m, i, i)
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
func Fn4780(m *base.Module, l0 int32, l1 int32) {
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
	Fn4266(m, e)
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
	x = Fn9649(m, j, c+32, c+12, c+8)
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
	Fn9614(m, o, q, p, r, n)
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
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 3142
	m.StepsLeft = a - 1
	Fn23350(m, 25500624, 14604, 14605, d+8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = d + 16
	m.StepsLeft = a - 1
	Fn9650(m, s)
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
	Fn9613(m, h, h)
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
func Fn4790(m *base.Module, l0 int32, l1 int32) {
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
	Fn4266(m, d)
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
	z = Fn9638(m, e, c+12, h)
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
	Fn9614(m, r, q, 0, o, p)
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
	G = Fn22158(m, F, s+16)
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
	Fn9613(m, g, g)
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
	j = Fn9631(m, f, i)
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
func Fn4988(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, r, s, h, d, i, e, j, t, u, f, k, v, w, x int32
	var y, z, A, B, l, C, D, g, E, F, G, n, o, H, I, p int32
	var J, K int64
	m.StepsLeft = b - 1
	c = Fn4994(m, l0)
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
	Fn4995(m, l0)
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
	g = Fn4905(m, D, l)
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
	x = Fn5050(m, c, k, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4995(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return x
}
func Fn5027(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn5007(m, d+12, l1)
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[24]))))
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
	C = Fn5017(m, u)
	a = m.M
	b = m.StepsLeft
	v = C
	goto h
}
func Fn5567(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9631(m, e, i)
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
	Fn9614(m, s, v, 0, u, t)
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
	w = Fn5565(m, d, 2)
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
	Fn9613(m, h, 2)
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
	o = Fn9631(m, f, n)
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
	F = Fn5568(m, k, w)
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
func Fn5589(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9631(m, e, i)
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
	Fn9614(m, s, v, 0, u, t)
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
	w = Fn5565(m, d, 2)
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
	Fn9613(m, h, 2)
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
	o = Fn9631(m, f, n)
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
	F = Fn5590(m, k, w)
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
func Fn5909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5986(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, c, B, C, d, l, D, E, F, G, H, I, f, J, n, o int32
	var g, e, h, i, p, q, j, r, s, t, u, v, w, K, x, L int32
	var y, N, O, z, k, P int32
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = d - 24
	D = *(*int32)(unsafe.Add(b, uint32(l)))
	if D == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	H = Fn11437(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = H
	f = d - 80
	m.StepsLeft = a - 1
	Fn9681(m, l1, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 8994528
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if o == 0 {
		goto f
	}
	g = f + 1
	e = n
	h = 5
	i = o
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 0
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(h == p)|(base.B2i32(i != q)|base.B2i32(q == p)) != 0 {
		t = e
		u = i
		goto h
	}
	j = 1
	r = e + j
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if s != 0 {
		g = g + j
		e = r
		h = h - j
		i = s
		goto g
	}
	t = r
	u = 0
h:
	v = t
	w = u
i:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if w-K == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(l)))
	L = *(*int32)(unsafe.Add(b, uint32(x)))
	y = *(*int32)(unsafe.Add(b, uint32(L)+36))
	if y == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, x, d-88, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	O = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = *(*int32)(unsafe.Add(b, uint32(O)+24))
	if 2 < z {
		goto b
	}
	k = z - 3
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn9677(m, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = k + 1
	goto j
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn9612(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	E = *(*int32)(unsafe.Add(b, uint32(d)+16))
	F = *(*int32)(unsafe.Add(b, uint32(E)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = F
	m.StepsLeft = a - 1
	Fn12111(m, 0, 8769681, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
f:
	v = n
	w = 0
	goto i
}
func Fn5993(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, d, o, p, v, w, x, e, y, z, A, f, B int32
	var C, D, E, h, q, i, j, k, g, r, l, n, F, G int32
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = d - 24
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto f
	}
	e = d - 88
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if z == 0 {
		goto g
	}
	f = d - 80
	B = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(B)
	C = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	m.StepsLeft = b - 1
	D = Fn5994(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8769681, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn5929(m, p, e, 8990074, 8480549)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if base.B2i32(h == 0)|base.B2i32(h != q) != 0 {
		l = h
		n = q
		goto c
	}
	i = f + 1
	j = 8994529
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if g == 0 {
		l = g
		n = k
		goto c
	}
	r = 1
	if g == k {
		i = i + r
		j = j + r
		goto i
	}
	l = g
	n = k
c:
	if l-n != 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5930(m, F, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6136(m *base.Module, l0 int32, l1 int32) {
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if h&128|base.B2i32(t != 1) == 0 {
		goto e
	}
	x = h & 65519
	*(*uint16)(unsafe.Add(a, uint32(d)+236)) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	z = Fn6201(m, y, c+12)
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
	B = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	C = Fn10179(m, B, 0, 8534201, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn9526(m, E)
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
	Fn9612(m)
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
	q = *(*int32)(unsafe.Add(a, _consts[27]))
	g = 0
	m.StepsLeft = b - 1
	r = Fn10179(m, q, g, 8465438, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, _consts[30]))
	i = 0
	m.StepsLeft = b - 1
	v = Fn10179(m, u, i, 8400210, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6409(m *base.Module, l0 int32, l1 int32) {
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
	Fn9612(m)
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
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn12111(m, g, 8466016, g)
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
	p = *(*int32)(unsafe.Add(a, _consts[31]))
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
	c = Fn26286(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9574(m, c&-8+24)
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
func Fn6416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, f, o, g, d, p, q, h, i, r, e, s, t int32
	var j int32
	_ = l
	k = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	l = Fn9660(m, l3, k)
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
func Fn6565(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn11437(m)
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
	Fn9680(m, l1, d)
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
	Fn9612(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn12111(m, h, 8466016, h)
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
	n = *(*int32)(unsafe.Add(a, _consts[31]))
	if l == n {
		goto b
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 24013224
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	goto h
}
func Fn6567(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn11437(m)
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
	Fn9680(m, l1, d)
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
	Fn9612(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn12111(m, h, 8466016, h)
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
	n = *(*int32)(unsafe.Add(a, _consts[31]))
	if l == n {
		goto b
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 24013224
	m.StepsLeft = b
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	goto h
}
func Fn6574(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn26286(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9574(m, c&-8+24)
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
	Fn9612(m)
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
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	if f != 0 {
		goto h
	}
i:
	g = 0
	m.StepsLeft = b - 1
	Fn12111(m, g, 8466016, g)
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
	p = *(*int32)(unsafe.Add(a, _consts[31]))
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
func Fn6669(m *base.Module, l0 int32, l1 int32) {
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
	Fn12040(m, l1)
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
	Fn9612(m)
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
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	if f != 0 {
		goto j
	}
k:
	g = 0
	m.StepsLeft = b - 1
	Fn12111(m, g, 8466016, g)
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
	p = *(*int32)(unsafe.Add(a, _consts[31]))
	if o == p {
		goto a
	}
	goto k
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	t = Fn10205(m, c, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[15]))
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
func Fn6699(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9651(m, i, 8638041, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[33]))
	if l != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[34]))
	if e == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if p == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, 75572340, r, c+8)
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
	Fn12111(m, d, 8676256, d)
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
	Fn12111(m, f, 8554855, f)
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
	Fn9113(m, g, 2, 8615026, g)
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
func Fn6732(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(b, _consts[36])) = d
	m.StepsLeft = a - 1
	Fn6751(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12096(m)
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
	w = 75658232
	x = *(*int32)(unsafe.Add(b, _consts[36]))
	e = c + 16
	*(*int32)(unsafe.Add(b, _consts[36])) = e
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
	z = *(*int32)(unsafe.Add(b, _consts[37]))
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
	Fn6751(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = -1
k:
	*(*int32)(unsafe.Add(b, _consts[36])) = d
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
	Fn26062(m, f, s)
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
func Fn6814(m *base.Module, l0 int32) int32 {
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
	Fn6812(m, 75572424, o, o, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[36])) = e
	y = 0
	*(*uint8)(unsafe.Add(b, _consts[38])) = uint8(y)
	m.StepsLeft = a - 1
	z = Fn6813(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12036(m, f)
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
	u = int32(*(*uint8)(unsafe.Add(b, _consts[38])))
	if u != 1 {
		goto f
	}
	v = 75658232
	w = *(*int32)(unsafe.Add(b, _consts[36]))
	d = c + 16
	*(*int32)(unsafe.Add(b, _consts[36])) = d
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
	Fn26062(m, g, D)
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
func Fn6827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	c = Fn9574(m, l2&-8+24)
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
	d = Fn11474(m, l0, c)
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
	Fn9526(m, c)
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
	o = Fn11442(m, d, l3)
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
	l = Fn11486(m, k, l3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7021(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn7020(m, e-4168)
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
	Fn9612(m)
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
	c = Fn26286(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9574(m, c&-8+24)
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
func Fn7060(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn26286(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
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
	Fn9612(m)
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
	n = Fn12088(m, 0, 8521755, c)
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
func Fn7406(m *base.Module, l0 int32, l1 int32) {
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
	ac = *(*int32)(unsafe.Add(b, _consts[39]))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = ac
	*(*int32)(unsafe.Add(b, uint32(d))) = d + 12
	m.StepsLeft = a - 1
	ad = Fn9651(m, ab, 8882378, d)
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
	as = Fn7401(m, i, ar)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto h
	}
	if as != -1 {
		goto d
	}
	au = *(*int32)(unsafe.Add(b, _consts[15]))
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
func Fn7597(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn9638(m, d, c+28, p)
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
	Fn9614(m, g, e, 0, h, f)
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
	Fn7530(m, c+20)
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
	A = Fn7596(m, c+8, n, z, l1)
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
	Fn9613(m, k, 2)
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
func Fn7625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, e, i, j, k, l, n, o, p, q, f, r, s, c int32
	var t, u, v, w, x int32
	_ = r
	d = *(*int32)(unsafe.Add(b, _consts[40]))
	if d != 0 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(b, _consts[41]))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn11497(m, 75575052)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11497(m, 75575188)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9459(m, 8571065)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9459(m, 8568397)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9459(m, 8568417)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7686(m, 75579360, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[42]))
	if f != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	r = Fn82(m, l0, l1)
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
	Fn11497(m, 75584304)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11497(m, 75583768)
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
	Fn11497(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(b, _consts[40]))
		m.StepsLeft = a - 1
		Fn26300(m, h)
		b = m.M
		a = m.StepsLeft
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11497(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[41]))
	m.StepsLeft = a - 1
	Fn26300(m, j)
	b = m.M
	a = m.StepsLeft
	goto e
f:
	m.StepsLeft = a - 1
	Fn26300(m, f)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[42])) = 0
	goto g
i:
	t = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[43])))
	u = *(*int32)(unsafe.Add(b, uint32(t)+12))
	m.StepsLeft = a - 1
	Fn9335(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = c + 8
	goto h
}
func Fn7648(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[44]))
	if c == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[45])) = 0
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
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = g
	d = *(*int32)(unsafe.Add(a, _consts[46]))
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
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
d:
	m.StepsLeft = b - 1
	Fn12036(m, 75658248)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 0
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn9612(m)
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
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	m.StepsLeft = b - 1
	Fn26300(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn7656(m *base.Module, l0 int32) {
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
	Fn12036(m, i+g)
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
	Fn9526(m, i)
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
	Fn11380(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn9650(m, c)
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
	Fn11380(m, e)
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
	Fn9526(m, c)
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
	Fn11808(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = a - 1
	Fn11808(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7677(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn9649(m, j, b+16, b - -64, b+12)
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
	Fn9614(m, o, q, p, r, n)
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
	s = *(*int32)(unsafe.Add(c, _consts[48]))
	if s != 0 {
		goto k
	}
b:
	m.StepsLeft = a - 1
	Fn9650(m, b - -64)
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
	Fn9613(m, h, h)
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
	Fn11731(m, s, b - -64, 5361)
	c = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	G = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if G != 0 {
		goto f
	}
	t = l4
g:
	m.StepsLeft = b - 1
	Fn7683(m, l0, l1, l2, l3, t)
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
	v = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 775
	*(*int32)(unsafe.Add(a, _consts[50])) = v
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
	E = Fn11469(m, o, e, 75574584)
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
	C = Fn11487(m, o, B, 75574584)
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
	t = 75574584
	goto g
}
func Fn7854(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9631(m, c, o)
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
	Fn9614(m, i, j, 0, l, k)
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
	d = Fn7847(m, g+16, y, r, h, 1)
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
	Fn9613(m, n, -1)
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
	B = Fn9168(m, d+16, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9526(m, d)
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
func Fn7877(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn9286(m, r, c+4)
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
	Fn9614(m, t, v, 0, s, u)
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
	Fn9613(m, k, j)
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
	p = Fn9631(m, g, 1)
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
func Fn7936(m *base.Module, l0 int32) int32 {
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
	n = Fn9440(m, l0)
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
	c = Fn9582(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn7940(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn7940(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn7937(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	m.StepsLeft = a - 1
	x = Fn7937(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = x
	m.StepsLeft = a - 1
	z = Fn9447(m, l0, 24, 1)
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
	e = Fn7940(m, l0)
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
	Fn9113(m, i, 2, 9018982, i)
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
	Fn9526(m, c)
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
	C = Fn9436(m, l0)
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
	F = Fn9440(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn9440(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn9440(m, l0)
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
func Fn7993(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn9614(m, o, p, r, s, q)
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
	Fn9613(m, u, u)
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
	Q = *(*int32)(unsafe.Add(a, _consts[51]))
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
func Fn8010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, f, l, n, o, c, p, q, r, s, g, h, t, u int32
	var v, d, w, i, x int32
	e = 75659200
	j = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[53])) = j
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
	i = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	x = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (x - i) >> 4
	m.StepsLeft = b
	return 0
a:
	f = *(*int32)(unsafe.Add(a, _consts[53]))
	l = *(*int32)(unsafe.Add(a, _consts[54]))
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
	s = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = s + 16
	goto b
e:
	m.StepsLeft = b - 1
	Fn11393(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[53]))
		c = o
		goto f
	}
g:
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, _consts[53]))
	t = *(*int32)(unsafe.Add(a, _consts[54]))
	if h == t {
		goto h
	}
	d = h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 8
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = w + 16
	goto d
h:
	m.StepsLeft = b - 1
	Fn11393(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[53]))
	d = v
	goto i
}
func Fn8013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, n, o, c, e, g, p, q, h, r, s, t, f int32
	var u, v, i, w int32
	var x int64
	j = 75659200
	k = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[53])) = k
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
	h = *(*int32)(unsafe.Add(a, _consts[53]))
	r = *(*int32)(unsafe.Add(a, _consts[54]))
	if h == r {
		goto d
	}
	f = h
e:
	x = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(f))) = x
	v = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = v + 16
b:
	c = c + (l<<1&8 ^ 24)
	e = e - 1
	goto c
a:
	i = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (w - i) >> 4
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn11393(m, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[53]))
		f = t
		goto e
	}
	m.StepsLeft = b
	return 0
}
func Fn8083(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn9639(m, l1, d+12, 1)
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
	c = Fn9574(m, e&8+24)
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
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g&15)+uint32(_consts[55]))))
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
	Fn9619(m, 1, 0, l1)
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
func Fn8520(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b - 1
	i = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn11478(m, i, 8643635, 3, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn11485(m, x, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 24013224
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	B = Fn11485(m, A, c)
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
	Fn9612(m)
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
	Fn8516(m, g)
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
func Fn8728(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = 23215152
	p = *(*int32)(unsafe.Add(a, _consts[56]))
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
	u = 23215152
	v = *(*int32)(unsafe.Add(a, _consts[56]))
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
func Fn8754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ap = Fn8756(m, c, l1+2, l2)
	a = m.M
	b = m.StepsLeft
	d = ap
	goto f
y:
	m.StepsLeft = b - 1
	Fn8753(m, c, L&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ao = Fn8756(m, c, l1+1, l2)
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
	Fn8753(m, c, 2)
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
	Fn8753(m, c, N)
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
	Fn8753(m, c, O)
	a = m.M
	b = m.StepsLeft
	goto n
v:
	m.StepsLeft = b - 1
	Fn8753(m, c, 0)
	a = m.M
	b = m.StepsLeft
	d = l1 + 1
	goto f
ae:
	m.StepsLeft = b - 1
	Fn8753(m, c, s&255)
	a = m.M
	b = m.StepsLeft
	d = l1 + 2
	goto f
ad:
	m.StepsLeft = b - 1
	Fn8753(m, c, 5)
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
	Fn8753(m, c, P)
	a = m.M
	b = m.StepsLeft
	d = l1 + 3
	goto f
ac:
	m.StepsLeft = b - 1
	Fn8753(m, c, s&255)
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
	aE = Fn8756(m, c, d+3, l2)
	a = m.M
	b = m.StepsLeft
	e = aE
	goto g
G:
	m.StepsLeft = b - 1
	Fn8753(m, c, S&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aD = Fn8756(m, c, d+2, l2)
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
	Fn8753(m, c, U)
	a = m.M
	b = m.StepsLeft
	w = d + U
	if uint32(w) < uint32(l2) {
		goto af
	}
	goto q
E:
	m.StepsLeft = b - 1
	Fn8753(m, c, 1)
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
	Fn8753(m, c, T)
	a = m.M
	b = m.StepsLeft
	goto p
D:
	m.StepsLeft = b - 1
	Fn8753(m, c, 0)
	a = m.M
	b = m.StepsLeft
	e = d + 2
	goto g
ai:
	m.StepsLeft = b - 1
	Fn8753(m, c, x&255)
	a = m.M
	b = m.StepsLeft
	e = d + 3
	goto g
ah:
	m.StepsLeft = b - 1
	Fn8753(m, c, 5)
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
	Fn8753(m, c, V)
	a = m.M
	b = m.StepsLeft
	e = d + 4
	goto g
ag:
	m.StepsLeft = b - 1
	Fn8753(m, c, x&255)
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
	aT = Fn8756(m, c, e+3, l2)
	a = m.M
	b = m.StepsLeft
	f = aT
	goto h
O:
	m.StepsLeft = b - 1
	Fn8753(m, c, Z&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aS = Fn8756(m, c, e+2, l2)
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
	Fn8753(m, c, ab)
	a = m.M
	b = m.StepsLeft
	B = e + ab
	if uint32(B) < uint32(l2) {
		goto aj
	}
	goto s
M:
	m.StepsLeft = b - 1
	Fn8753(m, c, 1)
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
	Fn8753(m, c, aa)
	a = m.M
	b = m.StepsLeft
	goto r
L:
	m.StepsLeft = b - 1
	Fn8753(m, c, 0)
	a = m.M
	b = m.StepsLeft
	f = e + 2
	goto h
am:
	m.StepsLeft = b - 1
	Fn8753(m, c, C&255)
	a = m.M
	b = m.StepsLeft
	f = e + 3
	goto h
al:
	m.StepsLeft = b - 1
	Fn8753(m, c, 5)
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
	Fn8753(m, c, ac)
	a = m.M
	b = m.StepsLeft
	f = e + 4
	goto h
ak:
	m.StepsLeft = b - 1
	Fn8753(m, c, C&255)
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
	a8 = Fn8756(m, c, f+3, l2)
	a = m.M
	b = m.StepsLeft
	n = a8
	goto i
W:
	m.StepsLeft = b - 1
	Fn8753(m, c, af&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn8756(m, c, f+2, l2)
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
	Fn8753(m, c, ah)
	a = m.M
	b = m.StepsLeft
	G = f + ah
	if uint32(G) < uint32(l2) {
		goto an
	}
	goto u
U:
	m.StepsLeft = b - 1
	Fn8753(m, c, 1)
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
	Fn8753(m, c, ag)
	a = m.M
	b = m.StepsLeft
	goto t
T:
	m.StepsLeft = b - 1
	Fn8753(m, c, 0)
	a = m.M
	b = m.StepsLeft
	n = f + 2
	goto i
aq:
	m.StepsLeft = b - 1
	Fn8753(m, c, H&255)
	a = m.M
	b = m.StepsLeft
	n = f + 3
	goto i
ap:
	m.StepsLeft = b - 1
	Fn8753(m, c, 5)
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
	Fn8753(m, c, ai)
	a = m.M
	b = m.StepsLeft
	n = f + 4
	goto i
ao:
	m.StepsLeft = b - 1
	Fn8753(m, c, H&255)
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
func Fn8773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8767(m, l0, b)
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
	k = Fn8774(m, l0, e, l2)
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
	Fn8767(m, l0, l2)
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
	d = Fn8771(m, l0, b, l2)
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
func Fn8797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[56]))
	if q == e {
		f = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[57]))
	if r == 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[58]))
	if s == 0 {
		f = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[59]))
	if t == 0 {
		f = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[60]))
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
	z = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, 23215152, k)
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
	F = Fn8721(m, l0, d+8)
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
	B = Fn8729(m, l0)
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
	n = Fn8748(m, l0)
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
func Fn8827(m *base.Module, l0 int32, l1 int32) {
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
	Fn8820(m, l1, 0, n, c+16)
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
	d = Fn9559(m)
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
	Fn10209(m, f, u, v, g, 2, c, g, g)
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
	Fn9526(m, z)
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
func Fn8978(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, s, f, t, g, c, h, u, i, j, k, l, v, w, x, y int32
	var n, z, A, d, B, o, C, p, D, q, E, F, G, r, H, I int32
	_ = F
	e = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != e {
		goto b
	}
	c = l0 + 48
	h = 9
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == h {
		goto c
	}
	i = 14
	j = h
	k = c
	l = 1
d:
	m.StepsLeft = a - 1
	Fn9614(m, j, l, 0, i, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	x = *(*int32)(unsafe.Add(b, _consts[61]))
	y = *(*int32)(unsafe.Add(b, _consts[62]))
	m.StepsLeft = a - 1
	n = Fn11716(m, w, 8627466, x, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	f = 1
	m.StepsLeft = a - 1
	Fn9613(m, f, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		g = 0
		i = g
		j = e
		k = 0
		l = g
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	A = *(*int32)(unsafe.Add(b, uint32(n)+88))
	m.StepsLeft = a - 1
	d = Fn12601(m, 6352, 6353, A, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	*(*int32)(unsafe.Add(b, uint32(p))) = D + 1
	m.StepsLeft = a - 1
	q = Fn13122(m, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn8973(m, l0, l1, q, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
g:
	o = 0
	m.StepsLeft = a - 1
	Fn12111(m, o, 8558870, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	F = Fn12592(m, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn12111(m, r, 8550853, r)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn9411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, k, f, l, c, n, o, p, g, q, r, h, i, s int32
	j = l5
	d = *(*int32)(unsafe.Add(a, _consts[63]))
	if d == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn9550(m)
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
	Fn9526(m, l2)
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
	Fn26300(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	o = Fn9583(m, l1)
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
	q = Fn9583(m, l3)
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
func Fn9519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	B = 8571495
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
		h = 23988552
		goto a
	}
	O = 8571448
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
		h = 23988588
		goto a
	}
	aa = 8412078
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
		h = 23988624
		goto a
	}
	am = 0
	an = 8669539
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
	h = 23988660
a:
	if l4 != 0 {
		goto B
	}
	m.StepsLeft = a - 1
	aG = Fn9550(m)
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
	aL = int64(*(*int32)(unsafe.Add(b, _consts[64])))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = aL
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	m.StepsLeft = a - 1
	az = Fn9426(m, h, c, l4, 9004833)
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
	Fn9526(m, c)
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
	aE = Fn9524(m, 32)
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
	Fn26300(m, c)
	b = m.M
	a = m.StepsLeft
	goto E
}
func Fn9632(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11380(m, c)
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
	Fn11861(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
i:
	o = *(*int32)(unsafe.Add(a, _consts[15]))
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = p
	goto c
g:
	m.StepsLeft = b - 1
	j = Fn9634(m, 8663283, l1)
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
	Fn11808(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	f = Fn9574(m, l4&-8+24)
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
	C = Fn11476(m, n, l1, l2, c+8)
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
	A = Fn11487(m, n, z, c+8)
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
func Fn9734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, n, e, o, f, p, c, q, r, g, s, h int32
	var t int32
	_ = q
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn9574(m, l2&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	f = e + 16
	if l2 != 0 {
		goto d
	}
e:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+f))) = uint8(p)
	c = e
f:
	m.StepsLeft = b - 1
	q = Fn9733(m, l0, c, d, 1, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	if g&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = l
		goto f
	}
a:
	m.StepsLeft = b
	return
d:
	base.MemoryCopy(m, f, l1, l2)
	goto e
g:
	m.StepsLeft = b - 1
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn9762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, c, f, g, h, i, j, b, k int32
	e = l0
	m.StepsLeft = d - 1
	c = Fn9752(m, 20)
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
				b = 75657560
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
func Fn9797(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = Fn11965(m, l0, e, 0)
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
	Fn9782(m, l0, l1, 0, l2)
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
	z = Fn11965(m, l0, i, 0)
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
	Fn9795(m, l0, l1, l2)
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
func Fn9839(m *base.Module, l0 int32, l1 int32) {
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
	Fn12111(m, f, 8423543, f)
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
	Fn9612(m)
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
	o = *(*int32)(unsafe.Add(a, _consts[66]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+27)))
	if p&2 == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(e)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = v
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn10196(m)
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
	Fn12111(m, 0, 8401178, d)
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
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn9879(m *base.Module, l0 int32, l1 int32) {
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
	l = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if l != 0 {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[69]))
	if q == 0 {
		goto d
	}
	r = 75658520
	f = *(*int32)(unsafe.Add(a, _consts[70]))
	if f <= 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[71]))
	t = *(*int32)(unsafe.Add(a, _consts[72]))
	d = s + t*(f-1)
f:
	if d != 0 {
		goto g
	}
	g = -1
h:
	*(*int32)(unsafe.Add(a, _consts[73])) = g
	v = 75658520
	w = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = w - 1
	x = 75658536
	h = *(*int32)(unsafe.Add(a, _consts[69]))
	if h <= 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, _consts[74]))
	z = *(*int32)(unsafe.Add(a, _consts[75]))
	e = y + z*(h-1)
j:
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[67])) = A
	*(*int64)(unsafe.Add(a, _consts[68])) = E
	B = 75658536
	C = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = C - 1
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9612(m)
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
	n = 75658496
	o = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	D = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn12036(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto m
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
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
func Fn9920(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn11799(m, l0, l1)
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
func Fn10052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = 8460643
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[7]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[7]))))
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
	Fn10067(m, c+12, c+4)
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
func Fn10245(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn10197(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn10231(m, l0, k-20, l1, c+28, c+24)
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
	Fn12113(m, 8791338, c)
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
	Fn9526(m, e)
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
	Fn9526(m, d)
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
	Fn26300(m, e)
	b = m.M
	a = m.StepsLeft
	goto b
e:
	m.StepsLeft = a - 1
	Fn26300(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn10280(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn9575(m, c, e<<3+8)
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
	Fn9526(m, c)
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
func Fn10296(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, d, n, o, c, p, e, f, q, r, s, t int32
	var u, g int32
	h = 0
	*(*uint8)(unsafe.Add(a, _consts[76])) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if i != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn10208(m)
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
	t = *(*int32)(unsafe.Add(a, _consts[66]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	g = u | 1
	goto c
d:
	if e == 147 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[66]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(r+s)+8)) = 0
	goto a
f:
	if int32(1)<<(uint(f)%32)&262147 != 0 {
		goto a
	}
	goto d
e:
	j = *(*int32)(unsafe.Add(a, _consts[78]))
	if j != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, _consts[80]))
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
	o = *(*int32)(unsafe.Add(a, _consts[15]))
	if o == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[79]))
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
	Fn9602(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, _consts[79])) = 0
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b
		return l
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn10380(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn11906(m, d, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = o
a:
	q = *(*int32)(unsafe.Add(a, _consts[15]))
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	v = Fn10296(m, l0, l)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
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
func Fn10386(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn11906(m, d, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = o ^ 1
a:
	q = *(*int32)(unsafe.Add(a, _consts[15]))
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	v = Fn10296(m, l0, l)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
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
func Fn10428(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn10427(m, l0, l1, d, c)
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
func Fn10431(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn10427(m, l0, l1, d, c)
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
func Fn10439(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn10438(m, l0, l1, d, c)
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
func Fn10442(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn10438(m, l0, l1, d, c)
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
func Fn10464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = Fn10269(m, l0, c, d+8, l2)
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
	y = Fn11489(m, l0, e)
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
	s = Fn11474(m, l0, g)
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
func Fn11091(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if o != 1 {
		c = g
		goto a
	}
	j = g
f:
	m.StepsLeft = b - 1
	s = Fn10296(m, l0, j)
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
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
func Fn11184(m *base.Module, l0 int32, l1 int32) int32 {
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
		p = 8631108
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
	E = Fn9609(m, h)
	a = m.M
	b = m.StepsLeft
	f = E
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn12113(m, 8610040, d)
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
	Fn12035(m, K)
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
	p = 8679740
	goto b
i:
	f = 8694138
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
func Fn11191(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11193(m, d, e, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
d:
	r = *(*int32)(unsafe.Add(a, _consts[15]))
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if u != 1 {
		j = h
		goto b
	}
	k = h
h:
	m.StepsLeft = b - 1
	w = Fn10296(m, l0, k)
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
	o = Fn11192(m, n, e, l0)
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
	v = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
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
func Fn11199(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11193(m, d, e, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
d:
	s = *(*int32)(unsafe.Add(a, _consts[15]))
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
	v = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if v != 1 {
		j = h
		goto b
	}
	k = h
h:
	m.StepsLeft = b - 1
	x = Fn10296(m, l0, k)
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
	p = Fn11192(m, o, e, l0)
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
	w = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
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
func Fn11204(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn11906(m, d, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = p
a:
	r = *(*int32)(unsafe.Add(a, _consts[15]))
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if u != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	w = Fn10296(m, l0, l)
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
	v = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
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
func Fn11387(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, g, l, e, n, o, f, p, c, q, h, r, i, j, s int32
	var t int32
	_ = s
	d = *(*int32)(unsafe.Add(a, _consts[81]))
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[84]))
	n = *(*int32)(unsafe.Add(a, _consts[85]))
	if e != n {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11381(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[84]))
	p = *(*int32)(unsafe.Add(a, _consts[85]))
	if f == p {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = f + 1
	c = f
a:
	q = *(*int32)(unsafe.Add(a, _consts[82]))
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
	s = 75661904
	t = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = t + 1
e:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, _consts[82]))
	g = 2
	l = *(*int32)(unsafe.Add(a, uint32(k+d<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, _consts[81])) = int32(uint32(l) >> (uint(g) % 32))
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[84])) = e + 1
	c = e
	goto a
d:
	m.StepsLeft = b
	return
f:
	j = c&524287 | i
	goto g
}
func Fn11394(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, g, k, e, l, n, f, o, c, p, q, h, i, r, s int32
	_ = r
	d = *(*int32)(unsafe.Add(a, _consts[81]))
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[84]))
	l = *(*int32)(unsafe.Add(a, _consts[85]))
	if e != l {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11381(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[84]))
	o = *(*int32)(unsafe.Add(a, _consts[85]))
	if f == o {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = f + 1
	c = f
a:
	p = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(p+c<<2))) = l0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 524288
	if uint32(h) <= uint32(c) {
		goto f
	}
	i = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q&-1073740801 + i<<10
	r = 75661904
	s = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = s + 1
e:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, _consts[82]))
	g = 2
	k = *(*int32)(unsafe.Add(a, uint32(j+d<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, _consts[81])) = int32(uint32(k) >> (uint(g) % 32))
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[84])) = e + 1
	c = e
	goto a
d:
	m.StepsLeft = b
	return
f:
	i = c&524287 | h
	goto g
}
func Fn11435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, z, A, B, e, f, C, r, g, s, c, d, D, h, E, i int32
	var j, k, t, u, v, l, w, n, x, o, y, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto e
	}
	e = q
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(f+(C|e)<<2)))
	if r == -1 {
		goto a
	}
	g = r + f
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if s == l1 {
		p = g
		goto b
	}
	c = g
	d = s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(D != e) != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != E {
		goto c
	}
	i = 0
	if h == i {
		n = i
		goto d
	}
	j = d + 16
	k = l1 + 16
	t = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u == v {
		goto i
	}
	n = u - v
d:
	if n == 0 {
		p = c
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == -1 {
		goto a
	}
	o = x + f
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != l1 {
		c = o
		d = y
		goto g
	}
	p = o
b:
	m.StepsLeft = b
	return p
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	A = Fn11997(m, l1+16, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = B
	goto f
a:
	m.StepsLeft = b
	return 0
i:
	l = 1
	w = t - l
	if w != 0 {
		j = j + l
		k = k + l
		t = w
		goto h
	}
	n = i
	goto d
}
func Fn11449(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn9574(m, h)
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
	g = Fn9524(m, c<<5)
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
	r = Fn9562(m)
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
	p = Fn9586(m, 256)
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
	u = Fn9586(m, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
	goto g
}
func Fn11530(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(b, _consts[86]))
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
	u = *(*int32)(unsafe.Add(b, _consts[86]))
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
	Fn11529(m, k)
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
	Fn11529(m, 32)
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
	Fn9526(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn11641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = 75659200
	k = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[53])) = k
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
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	y = *(*int32)(unsafe.Add(a, _consts[53]))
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
	f = *(*int32)(unsafe.Add(a, _consts[53]))
	n = *(*int32)(unsafe.Add(a, _consts[54]))
	if f == n {
		goto g
	}
	c = f
h:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	r = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = r + 16
	goto c
g:
	m.StepsLeft = b - 1
	Fn11393(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[53]))
		c = p
		goto h
	}
i:
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, _consts[53]))
	t = *(*int32)(unsafe.Add(a, _consts[54]))
	if g == t {
		goto j
	}
	d = g
k:
	A = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	x = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = x + 16
	goto e
j:
	m.StepsLeft = b - 1
	Fn11393(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, _consts[53]))
	d = v
	goto k
}
func Fn11657(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[87]))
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
	Fn12105(m, 8192, 9005712, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[15]))
	if B == 0 {
		e = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b - 1
	Fn10181(m, 8722933, c)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+264)) = 7892
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = 7893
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
func Fn11719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = Fn11716(m, am, l1, l2, l3)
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
	h = *(*int32)(unsafe.Add(a, _consts[66]))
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
	l = *(*int32)(unsafe.Add(a, _consts[66]))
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
	n = Fn10193(m, l)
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
	Fn12113(m, 8799356, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	f = g
	goto a
c:
	j = 9104394
	goto e
h:
	C = 9104394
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
	y = Fn10193(m, h)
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
	B = 9104394
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	goto s
w:
	B = 8949236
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
	F = 8607209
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
	q = *(*int32)(unsafe.Add(a, _consts[66]))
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
	u = *(*int32)(unsafe.Add(a, _consts[66]))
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
	v = Fn10193(m, u)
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
	Fn12113(m, 8748624, c+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	f = p
	goto a
d:
	s = 9104394
	goto i
l:
	O = 9104394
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
	J = Fn10193(m, q)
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
	N = 9104394
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	goto E
I:
	N = 8949236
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
	R = 8607209
L:
	T = R
	goto G
K:
	R = Q + 16
	goto L
}
func Fn11754(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, _consts[88]))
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
	ad = Fn26273(m, h+16, l1+16, F)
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
	Y = Fn11996(m, l1)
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
	J = 75658296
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
	P = Fn11435(m, c+88, l1)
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
func Fn11883(m *base.Module, l0 int32) int32 {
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
	if s == 26 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn11884(m, c)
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
	Fn11859(m, 18)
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
func Fn11944(m *base.Module, l0 int32) int32 {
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
	p = Fn9766(m, 128)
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
	k = Fn9754(m, i)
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
	B = Fn9771(m, g, l)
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
	F = Fn9755(m, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn9759(m, 546, F, n)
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
	x = Fn9755(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn9759(m, 549, x, k)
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
func Fn12112(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ab = Fn9609(m, f)
	a = m.M
	b = m.StepsLeft
	q = ab
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn12113(m, 8859396, c)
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
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(O)+120))
	if h != l0 {
		goto n
	}
o:
	z = 0
	m.StepsLeft = b - 1
	Fn12111(m, z, 8480632, z)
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
	L = Fn9609(m, d)
	a = m.M
	b = m.StepsLeft
	g = L
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn12113(m, 8391013, c+16)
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
	g = 8631108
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
	V = Fn9609(m, e)
	a = m.M
	b = m.StepsLeft
	p = V
f:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	m.StepsLeft = b - 1
	Fn12113(m, 8859358, c+32)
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
	p = 8631108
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
	q = 8631108
	goto c
m:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	q = aa + 16
	goto c
}
func Fn12182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn12288(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = Fn12327(m, l0)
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
	w = Fn12248(m, l0)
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
func Fn12303(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, k, l, n, o, p, f, g, c, h, i, q, r, d, s, t int32
	var u, e, v, w, x, y, z, A, B int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if uint32(o) <= uint32(n) {
		goto b
	}
	p = o
c:
	f = l + p
	g = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(f) < uint32(g) {
		goto d
	}
	t = j
	u = f
e:
	e = u - l
	v = 0
	if v < e {
		goto f
	}
	w = v
g:
	x = 0
	if x <= e {
		goto h
	}
	y = x
i:
	z = y
	A = w
	B = int32(uint32(e) >> 31)
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = A
	m.StepsLeft = b
	return B
k:
	z = r
	A = 0
	B = 1
	goto j
b:
	p = n
	goto c
d:
	c = j
	h = f
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if c != 0 {
		goto m
	}
	r = 0
	switch i - 34 {
	case 0, 5:
		goto n
	default:
		d = r
	case 28:
		goto k
	}
a:
	s = h + 1
	if uint32(s) < uint32(g) {
		c = d
		h = s
		goto l
	}
	t = d
	u = g
	goto e
m:
	if i != c {
		goto o
	}
	q = 0
p:
	d = q
	goto a
o:
	q = c
	goto p
n:
	d = i
	goto a
f:
	w = e
	goto g
h:
	y = t
	goto i
}
func Fn12314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn12352(m)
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
	l = Fn12344(m, b, l0, l1, 2)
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
	Fn12351(m, b)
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
	Fn12155(m, h, 0)
	a = m.M
	c = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
h:
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = 8100
	goto j
f:
	m.StepsLeft = c - 1
	u = Fn12312(m, b, l)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = u
	goto g
}
func Fn12316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn12309(m, l0)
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
	j = Fn12344(m, l0, l1, l2, 2)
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
	s = Fn12312(m, l0, j)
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
	Fn12155(m, f, 0)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
h:
	goto e
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = 8100
	goto j
f:
	m.StepsLeft = b
	return 0
}
func Fn12369(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn12226(m, y, l1)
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
	C = Fn12226(m, B, l1)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		j = C
		goto j
	}
c:
	m.StepsLeft = b - 1
	af = Fn12167(m, l1)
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
	G = Fn12226(m, F, l1)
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
	J = Fn12226(m, I, l1)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		k = J
		goto l
	}
d:
	m.StepsLeft = b - 1
	ah = Fn12167(m, l1)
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
	Y = Fn12622(m, l1, 8438759)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		e = d
		goto a
	}
	e = 58503688
	goto a
v:
	m.StepsLeft = b - 1
	W = Fn12622(m, l1, 8569933)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	X = Fn12622(m, l1, 8493091)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		e = d
		goto a
	}
	f = 58503608
	goto e
w:
	m.StepsLeft = b - 1
	V = Fn12622(m, l1, 8457753)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		e = d
		goto a
	}
	f = 58503448
	goto e
x:
	m.StepsLeft = b - 1
	U = Fn12622(m, l1, 8453147)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		e = d
		goto a
	}
	f = 58503368
	goto e
z:
	f = 58503528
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
	N = Fn12226(m, L, l1)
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
	Q = Fn12226(m, P, l1)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		o = Q
		goto n
	}
f:
	m.StepsLeft = b - 1
	al = Fn12167(m, l1)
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
	t = Fn12226(m, s, l1)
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
	w = Fn12226(m, v, l1)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		n = w
		goto p
	}
g:
	m.StepsLeft = b - 1
	ac = Fn12167(m, l1)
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
	Fn12322(m, l0, 1, 103, 3, l1, l, l, l, 9067692, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		goto u
	}
	m.StepsLeft = b
	return 0
}
func Fn12498(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = Fn12500(m, l0, f)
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
	F = Fn12500(m, l0, d)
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
	G = *(*int32)(unsafe.Add(a, _consts[89]))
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
	N = Fn12502(m, g, B)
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
	K = Fn12618(m, g, B)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	l = K
	goto t
}
func Fn12595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var W, v, d, w, e, f, g, X, Y, x, Z, y, h, z, A, B int32
	var i, j, k, aa, ab, C, ac, D, l, E, F, G, n, o, p, ad int32
	var ae, H, af, I, q, J, K, r, L, ag, c, N, O, ah, s, P int32
	var Q, ai, aj, t, R, S, T, ak, U, u, al, am, V int32
	W = m.G0
	v = 16
	d = W - v
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(l2))) = -1
	w = 8997003
	if base.B2i32(l0 == w)|0 != 0 {
		goto a
	}
	if l0 == 0 {
		goto h
	}
	e = l0
	f = w
	g = 16
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[90]))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[90]))))
	y = Y - Z
	if y != 0 {
		z = y
		goto j
	}
	if g == 0 {
		goto a
	}
	h = 1
	if x != 0 {
		e = e + h
		f = f + h
		g = g - h
		goto i
	}
a:
	z = 0
j:
	A = z
k:
	if A == 0 {
		r = v
		goto b
	}
	B = 8999843
	if base.B2i32(l0 == B)|0 != 0 {
		goto c
	}
	if l0 == 0 {
		goto l
	}
	i = l0
	j = B
	k = 7
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+uint32(_consts[90]))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[90]))))
	D = ab - ac
	if D != 0 {
		E = D
		goto n
	}
	if k == 0 {
		goto c
	}
	l = 1
	if C != 0 {
		i = i + l
		j = j + l
		k = k - l
		goto m
	}
c:
	E = 0
n:
	F = E
o:
	if F == 0 {
		r = 7
		goto b
	}
	G = 8997370
	if base.B2i32(l0 == G)|0 != 0 {
		goto d
	}
	if l0 == 0 {
		goto p
	}
	n = l0
	o = G
	p = 5
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(ad)+uint32(_consts[90]))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(H)+uint32(_consts[90]))))
	I = ae - af
	if I != 0 {
		J = I
		goto r
	}
	if p == 0 {
		goto d
	}
	q = 1
	if H != 0 {
		n = n + q
		o = o + q
		p = p - q
		goto q
	}
d:
	J = 0
r:
	K = J
s:
	if K != 0 {
		c = 0
		goto e
	}
	r = 5
b:
	m.StepsLeft = a - 1
	L = Fn12502(m, r+l0, 0)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto f
	}
	if L != 0 {
		c = L
		goto e
	}
	V = 2
t:
	m.G0 = d + 16
	m.StepsLeft = a
	return V
e:
	*(*int32)(unsafe.Add(b, uint32(d))) = 438
	if c != 0 {
		goto u
	}
	N = l0
v:
	if l1 != 0 {
		goto w
	}
	O = 67108864
x:
	ah = m.G0
	s = ah - 16
	m.G0 = s
	m.StepsLeft = a - 1
	P = Fn26106(m, N, s+12, 75681456, 75681460, 1)
	b = m.M
	a = m.StepsLeft
	Q = -1
	if P == Q {
		goto y
	}
	ai = *(*int32)(unsafe.Add(b, _consts[91]))
	m.StepsLeft = a - 1
	aj = Fn26099(m, P, ai, O)
	b = m.M
	a = m.StepsLeft
	t = aj
z:
	m.G0 = s + 16
	if t < 0 {
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = t
	u = 0
g:
	al = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[al].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	V = u
	goto t
h:
	A = -1
	goto k
l:
	F = -1
	goto o
p:
	K = -1
	goto s
f:
	m.StepsLeft = a
	return 0
u:
	N = c
	goto v
w:
	O = 268472320
	goto x
y:
	*(*int32)(unsafe.Add(b, _consts[92])) = 44
	t = Q
	goto z
A:
	R = *(*int32)(unsafe.Add(b, _consts[92]))
	S = R - 28
	if base.B2i32(S == 0)|base.B2i32(S == 16) != 0 {
		u = 1524
		goto g
	}
	T = R - 2
	if uint32(T) <= 73 {
		goto B
	}
	U = 1500
C:
	u = U
	goto g
B:
	ak = *(*int32)(unsafe.Add(b, uint32(T<<2)+uint32(_consts[93])))
	U = ak
	goto C
}
func Fn12633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, n, e, o, p, h, k, i, l, q, f, r, s, j int32
	var t, u int32
	g = 0
	if l1 == g {
		goto d
	}
	if l0 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	d = Fn26286(m, l1)
	b = m.M
	a = m.StepsLeft
	if d < 0 {
		j = g
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	e = m.T0[n].(func(*base.Module, int32) int32)(m, d+1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if e == 0 {
		j = g
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(d+e))) = uint8(p)
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a
	return l0
c:
	t = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return j
h:
	if c < 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn26286(m, l0)
	b = m.M
	a = m.StepsLeft
	if c^2147483647 < h {
		goto c
	}
	k = 0
	if k < h {
		goto i
	}
	i = k
j:
	l = i + c
	q = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	f = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, l+1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	if c != 0 {
		goto k
	}
l:
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(f+l))) = uint8(s)
	j = f
	goto a
e:
	m.StepsLeft = a - 1
	c = Fn26286(m, l1)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto h
	}
	m.StepsLeft = a
	return l0
b:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, e, l1, d)
	goto g
i:
	i = h
	goto j
k:
	base.MemoryCopy(m, f+i, l1, c)
	goto l
}
func Fn12654(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[96]))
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
	Fn12655(m, 9064984, 0)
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
	v = *(*int32)(unsafe.Add(a, _consts[89]))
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
	Fn12655(m, 9071454, c+16)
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
	Fn12655(m, 9071454, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
g:
	p = *(*int32)(unsafe.Add(a, _consts[89]))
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
	r = *(*int32)(unsafe.Add(a, _consts[89]))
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
	t = *(*int32)(unsafe.Add(a, _consts[89]))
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
func Fn12684(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, c, g, w, h, x, i, j, y, k, l, z, n, A, o int32
	var p, B, q, r, C, d, s, t, u, D, e int32
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if v&8 != 0 {
		goto d
	}
	f = 50000
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch w - 34 {
	case 0:
		goto f
	default:
		e = 0
	case 5:
		goto g
	}
a:
	m.StepsLeft = b
	return e
d:
	f = 10000000
	goto e
b:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s + u
	D = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D + u
	e = t
	goto a
g:
	n = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g + n
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A + n
	o = 0
	m.StepsLeft = b - 1
	p = Fn12681(m, l0, 24136748, o, o, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if C != 39 {
		e = p
		goto a
	}
	d = q
	s = r
	t = p
	goto b
f:
	h = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g + h
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x + h
	i = 0
	m.StepsLeft = b - 1
	j = Fn12681(m, l0, 24136740, i, i, f)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z != 34 {
		e = j
		goto a
	}
	d = k
	s = l
	t = j
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn12700(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = 8630059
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
	Fn12701(m, l2, 2)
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
	A = Fn12585(m, l0, 5, 8496723)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	C = Fn12585(m, l0, 2, 9049787)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn12584(m, l0, E, -1, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn12585(m, l0, 1, 9051910)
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
	s = Fn12585(m, l0, 1, 9062011)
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
	v = Fn12585(m, l0, 6, 8948501)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	y = Fn12614(m, l0, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12766(m *base.Module, l0 int32) int32 {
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
	o = Fn12158(m, v, n, -1)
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
	Fn12199(m, f, f, f, 1, f)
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
	j = Fn12158(m, r, 8997074, -1)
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
	Fn12199(m, e, e, e, 1, e)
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
	Fn12320(m, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto c
h:
	m.StepsLeft = a - 1
	Fn12320(m, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[94]))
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
	i = Fn12619(m, l3)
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
	o = Fn12811(m, l0, l1, l2, c)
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
	Fn12199(m, f, f, f, 14, f)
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
	Fn12797(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = b - 1
	Fn12797(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn12850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, c, i, u, j, v, w, f, g, k, x, y, l, n, e int32
	var z, A, h, o, B, p, C, D, q, r, s, E int32
	d = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != 0 {
		goto b
	}
	f = d
	g = d
	k = 0
c:
	if f|g == 0 {
		goto d
	}
	l = f
	n = k
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	e = 0
	m.StepsLeft = b - 1
	z = Fn12209(m, g, l, n, e, l1, 18, l2, 2, e, l4, l5, e, e, l3, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		goto f
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto h
	}
	j = d
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = j
	g = i
	k = w
	goto c
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = u
	goto i
d:
	x = *(*int32)(unsafe.Add(a, _consts[97]))
	y = *(*int32)(unsafe.Add(a, _consts[98]))
	l = y
	n = x
	goto e
a:
	m.StepsLeft = b
	return
f:
	h = 0
	if l0 != 0 {
		goto j
	}
	q = h
	r = h
	s = d
k:
	m.StepsLeft = b - 1
	Fn12199(m, s, r, q, 18, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto l
	}
	p = h
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = D
	r = p
	s = o
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = B
	goto m
}
func Fn12874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, c, i, u, j, v, w, f, g, k, x, y, l, n, e int32
	var z, A, h, o, B, p, C, D, q, r, s, E int32
	d = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != 0 {
		goto b
	}
	f = d
	g = d
	k = 0
c:
	if f|g == 0 {
		goto d
	}
	l = f
	n = k
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	e = 0
	m.StepsLeft = b - 1
	z = Fn12209(m, g, l, n, e, l1, 19, l2, 2, e, l4, l5, e, e, l3, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		goto f
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto h
	}
	j = d
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = j
	g = i
	k = w
	goto c
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = u
	goto i
d:
	x = *(*int32)(unsafe.Add(a, _consts[97]))
	y = *(*int32)(unsafe.Add(a, _consts[98]))
	l = y
	n = x
	goto e
a:
	m.StepsLeft = b
	return
f:
	h = 0
	if l0 != 0 {
		goto j
	}
	q = h
	r = h
	s = d
k:
	m.StepsLeft = b - 1
	Fn12199(m, s, r, q, 19, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto l
	}
	p = h
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = D
	r = p
	s = o
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = B
	goto m
}
func Fn12878(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, q, i, r, s, t, u, c, j, k, v, e, f, w, l int32
	var n, x, o, y, z, A, B, p, g int32
	if l1 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	if l0 != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if i != 0 {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v <= k {
		goto i
	}
	p = j
	g = k
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(p+g<<2))) = l1
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if h != 0 {
		c = h
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn12885(m, l0, 40)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	if d != 0 {
		c = d
		goto b
	}
	goto f
a:
	m.StepsLeft = b
	return
g:
	r = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	e = 4
	m.StepsLeft = b - 1
	f = Fn12617(m, j, e, c+e, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		B = *(*int32)(unsafe.Add(a, uint32(c)))
		p = f
		g = B
		goto j
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == l {
		goto k
	}
	o = l
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12199(m, n, o, z, 19, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = x
	goto l
}
func Fn12906(m *base.Module, l0 int32, l1 int32) int32 {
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
	ak = Fn12622(m, Q, aj)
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
	as = Fn12622(m, Y, ar)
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
	an = Fn12622(m, z, am)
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
	ap = Fn12906(m, B, l1)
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
	aq = Fn12906(m, C, l1)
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
	av = Fn12622(m, E, au)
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
	ax = Fn12906(m, G, l1)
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
	ay = Fn12906(m, H, l1)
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
func Fn12959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn12951(m, l0, l1, 3069, 2, n, g, g, 9096817, d)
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
	x = Fn12954(m, l0, e, l3, l4)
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
func Fn12989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12960(m, l0, 3003, l1, d, 8564237, d, d, d)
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
	l = Fn12989(m, l0, l1, g)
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
func Fn13055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[94]))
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
	p = Fn12973(m, o+48, 10, c)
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
	Fn12199(m, s, t, u, 16, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[89]))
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
	Fn12199(m, i, j, k, 16, 0)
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
func Fn13222(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var h, i, l, n, f, o, p, j, q, k, v, b, c, r, s, w int32
	var d, t, x, u, g int32
	if l0 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = o - 2
	if p != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if k == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = k
	c = v
b:
	if c == 9 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r != 0 {
		g = r
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	d = s
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if d == w {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if t != 0 {
		goto h
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if u != 0 {
		d = u
		goto g
	}
a:
	g = 0
c:
	m.StepsLeft = e
	return g
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = i - 2
	if base.B2i32(l == 0)|base.B2i32(l == 16) != 0 {
		b = l1
		c = i
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n == 0 {
		b = l1
		c = i
		goto b
	}
	g = n
	goto c
f:
	if p != 16 {
		b = f
		c = o
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if q != 18 {
		b = j
		c = q
		goto b
	}
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 9 {
		g = t
		goto c
	}
	goto d
	goto d
}
func Fn13235(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, f, i, j, k, c, l, n, o, g, p, q, r int32
	var d int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+200))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 4
		i = *(*int32)(unsafe.Add(a, uint32(f)+24))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
		*(*int32)(unsafe.Add(a, uint32(f)+24)) = l1
		j = *(*int32)(unsafe.Add(a, uint32(e)+16))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = j - 1
		m.StepsLeft = b
		return f
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	c = m.T0[k].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto e
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	m.StepsLeft = b
	return c
e:
	p = *(*int32)(unsafe.Add(a, uint32(g)+132))
	q = *(*int32)(unsafe.Add(a, uint32(g)+128))
	m.StepsLeft = b - 1
	Fn12199(m, p, 0, q, 12, g+136)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13239(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, d, j, i, k, l, c, n, g, o, p, q int32
	var e int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+200))
	if f == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		j = *(*int32)(unsafe.Add(a, uint32(d)+24))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
		i = 0
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(l1 != i)
		k = *(*int32)(unsafe.Add(a, uint32(f)+16))
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = k - 1
		m.StepsLeft = b
		return d
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	c = m.T0[l].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto e
	}
c:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(l1 != 0)
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	m.StepsLeft = b
	return c
e:
	o = *(*int32)(unsafe.Add(a, uint32(g)+132))
	p = *(*int32)(unsafe.Add(a, uint32(g)+128))
	m.StepsLeft = b - 1
	Fn12199(m, o, 0, p, 12, g+136)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn13382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	Fn13303(m, l0, l2, l3, e&c, l, i&c, j&c, k&c)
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
func Fn13507(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, f, v, c, j, k, w, x, l, g, n, o, y, p, q int32
	var z int32
	var A, h, d, r, s, i, t int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 <= l2 {
		goto b
	}
c:
	f = e + 12
	if f != 0 {
		goto d
	}
e:
	h = -1
f:
	if h < 0 {
		goto g
	}
	if l2 != h {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	o = 0
	if base.B2i32(n == o)|base.B2i32(l2 == 0) == o {
		goto i
	}
j:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	A = Fn13524(m, e, l1, l2, 11)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto l
	}
	h = A
	goto f
b:
	u = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if u == 1 {
		goto k
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 18
	goto e
l:
	m.StepsLeft = b
	return 0
g:
	c = l0 + 8
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	k = Fn13542(m, j)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = x
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
a:
	m.StepsLeft = b
	return -1
m:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 18
	l = 0
	goto n
h:
	g = l0 + 8
	if g != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return -1
o:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 27
	*(*int32)(unsafe.Add(a, uint32(g))) = 6
	goto p
i:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	p = y
	d = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 4294967295
	s = l2 - d
	if uint64(r) <= uint64(s) {
		goto r
	}
	i = s
s:
	m.StepsLeft = b - 1
	q = Fn13881(m, p, l1+base.I32_wrap_i64(d), base.I32_wrap_i64(i))
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(z))) = q
	t = d + i
	if uint64(t) < uint64(l2) {
		p = q
		d = t
		goto q
	}
	goto j
r:
	i = r
	goto s
}
func Fn13549(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, g, n, o, h, i, p, j, k, q, d, r, e, f int32
	var s, t int64
	l = m.G0
	c = l - 144
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		m.StepsLeft = b - 1
		n = Fn26524(m, g, c, 0)
		a = m.M
		b = m.StepsLeft
		j = n
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		h = *(*int32)(unsafe.Add(a, uint32(o)+56))
		if h < 0 {
			*(*int32)(unsafe.Add(a, _consts[92])) = 8
			i = -1
		} else {
			i = h
		}
		m.StepsLeft = b - 1
		p = Fn26077(m, i, c)
		a = m.M
		b = m.StepsLeft
		j = p
	}
	if j < 0 {
		k = *(*int32)(unsafe.Add(a, _consts[92]))
		if k == 44 {
			q = 0
			*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(q)
			f = 1
		} else {
			if l0 != 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
				*(*int32)(unsafe.Add(a, uint32(l0))) = 5
			} else {
			}
			f = 0
		}
	} else {
		s = *(*int64)(unsafe.Add(a, uint32(c)+48))
		*(*int64)(unsafe.Add(a, uint32(l1))) = s
		t = *(*int64)(unsafe.Add(a, uint32(c)+88))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = t
		d = 1
		*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(d)
		r = 3
		*(*uint8)(unsafe.Add(a, uint32(l0)+113)) = uint8(r)
		*(*int64)(unsafe.Add(a, uint32(l0)+104)) = 9
		e = *(*int32)(unsafe.Add(a, uint32(c)+24))
		*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(base.B2i32(e&61440 == 32768))
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = int32(uint32(e)>>7)&d | e<<16 ^ d
		f = d
	}
	m.G0 = c + 144
	m.StepsLeft = b
	return f
}
func Fn13615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, c, h, r, i, e, f, s, l, t, n, o, u, v int32
	var g, w, x, y, z, p int32
	var q int64
	j = l2
	d = l0 + 8
	if l4 != 0 {
		goto c
	}
	k = 1
d:
	if k != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn26299(m, 52)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	r = Fn26286(m, l4)
	b = m.M
	a = m.StepsLeft
	i = r + 1
	m.StepsLeft = a - 1
	e = Fn26299(m, i)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(e == h)|base.B2i32(i == h) == h {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e == 0 {
		goto h
	}
	q = 0
	*(*int64)(unsafe.Add(b, uint32(c)+28)) = q
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(j)
	f = c + 40
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = q
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+36)) = uint8(s)
	m.StepsLeft = a - 1
	l = Fn13558(m, l0, l1, 8325, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if l != 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	o = Fn26286(m, n)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn26300(m, u)
	b = m.M
	a = m.StepsLeft
	v = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	Fn26300(m, v)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	g = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if g != 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn13610(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn26300(m, c)
	b = m.M
	a = m.StepsLeft
	p = 0
n:
	m.StepsLeft = a
	return p
c:
	k = base.B2i32(l1 == 0) | base.B2i32(uint32((j-260)&65535) < 65533)
	goto d
e:
	if d != 0 {
		goto o
	}
p:
	m.StepsLeft = a
	return 0
o:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = 18
	goto p
a:
	if d != 0 {
		goto q
	}
r:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, e, l4, i)
	goto g
h:
	m.StepsLeft = a - 1
	Fn26300(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
b:
	m.StepsLeft = a
	return 0
i:
	p = l
	goto n
j:
	base.MemoryFill(m, n, int32(0), o)
	goto k
l:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if w == 1 {
		goto s
	}
t:
	m.StepsLeft = a - 1
	Fn26300(m, g)
	b = m.M
	a = m.StepsLeft
	goto m
s:
	x = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	Fn26300(m, x)
	b = m.M
	a = m.StepsLeft
	goto t
q:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = 14
	goto r
}
func Fn13714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	g := m.M
	var e, b, c, f, a, d int32
	if uint32(l2) <= 127 {
		goto d
	}
	if l2&-32 == 160 {
		goto e
	}
	if uint32(l2-1024) < 152 {
		goto f
	}
	if uint32(l2-8208) < 48 {
		goto g
	}
	e = -1
	switch l2 - 8470 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		d = e
		goto c
	case 12:
		goto i
	default:
	}
	if l2 != 8364 {
		d = e
		goto c
	}
	a = 136
a:
	*(*uint8)(unsafe.Add(g, uint32(l1))) = uint8(a)
	d = 1
c:
	return d
d:
	a = l2
	goto a
b:
	f = int32(*(*uint8)(unsafe.Add(g, uint32(l2+c+b))))
	if f != 0 {
		a = f
		goto a
	}
	return -1
e:
	b = -160
	c = 24192880
	goto b
f:
	b = -1024
	c = 24175856
	goto b
g:
	b = -8208
	c = 24193152
	goto b
i:
	a = 153
	goto a
h:
	a = 185
	goto a
}
func Fn13720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var e, a, b, g, c, d int32
	if base.B2i32(127 < uint32(l2))&base.B2i32(47 < uint32(l2-160)) == 0 {
		goto c
	}
	if uint32(l2-208) < 48 {
		goto d
	}
	if uint32(l2-280) < 128 {
		goto e
	}
	if l2&-32 == 704 {
		goto f
	}
	if uint32(l2-8208) < 48 {
		goto g
	}
	if l2 == 8364 {
		d = 128
		goto b
	}
	if l2 == 8482 {
		goto h
	}
	e = 0
i:
	c = e
j:
	if c&255 != 0 {
		d = c
		goto b
	}
	return -1
b:
	*(*uint8)(unsafe.Add(f, uint32(l1))) = uint8(d)
	return 1
c:
	d = l2
	goto b
a:
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l2+b+a))))
	c = g
	goto j
d:
	a = -208
	b = 24176704
	goto a
e:
	a = -280
	b = 24176752
	goto a
f:
	a = -704
	b = 24191584
	goto a
g:
	a = -8208
	b = 24193152
	goto a
h:
	e = -103
	goto i
}
func Fn13725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var e, a, b, g, d, c int32
	if uint32(l2) <= 127 {
		c = l2
		goto b
	}
	if uint32(l2-160) < 96 {
		goto d
	}
	if uint32(l2-336) < 72 {
		goto e
	}
	if l2 == 710 {
		goto f
	}
	if uint32(l2-1544) < 208 {
		goto g
	}
	if uint32(l2-8200) < 56 {
		goto h
	}
	if l2 == 8482 {
		goto i
	}
	e = 0
j:
	if l2 != 8364 {
		d = e
		goto c
	}
	c = 128
b:
	*(*uint8)(unsafe.Add(f, uint32(l1))) = uint8(c)
	return 1
c:
	if d&255 != 0 {
		c = d
		goto b
	}
	return -1
a:
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l2+b+a))))
	d = g
	goto c
d:
	a = -160
	b = 24178112
	goto a
e:
	a = -336
	b = 24178208
	goto a
f:
	c = 136
	goto b
g:
	a = -1544
	b = 24178288
	goto a
h:
	a = -8200
	b = 24178496
	goto a
i:
	e = -103
	goto j
}
func Fn13741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if uint32(l2) <= 127 {
		a = l2
		goto a
	}
	if uint32(l2-160) < 224 {
		goto c
	}
	if l2 == 711 {
		goto d
	}
	if uint32(l2-8208) < 48 {
		goto e
	}
	if l2 == 8482 {
		goto f
	}
	if l2&-32 == 8704 {
		goto g
	}
	if l2&-8 == 8800 {
		goto h
	}
	if l2 != 9674 {
		goto i
	}
	a = 215
a:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(a)
	return 1
b:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l2+c+b))))
	if d != 0 {
		a = d
		goto a
	}
	return -1
c:
	b = -160
	c = 24184048
	goto b
d:
	a = 255
	goto a
e:
	b = -8208
	c = 24184272
	goto b
f:
	a = 170
	goto a
g:
	b = -8704
	c = 24184320
	goto b
h:
	b = -8800
	c = 24184352
	goto b
i:
	return -1
}
func Fn13769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if uint32(l2) <= 127 {
		a = l2
		goto a
	}
	if uint32(l2) < 160 {
		goto c
	}
	if base.B2i32(uint32(l2) < 192)|base.B2i32(uint32(l2-231) <= 24) != 0 {
		a = l2
		goto a
	}
	if uint32(l2-336) < 72 {
		goto d
	}
	if l2&-32 == 704 {
		goto e
	}
	if uint32(l2-4304) <= 38 {
		goto f
	}
	if uint32(l2-8208) < 48 {
		goto g
	}
	if l2 == 8482 {
		a = 153
		goto a
	}
h:
	return -1
a:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(a)
	return 1
b:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l2+c+b))))
	if d == 0 {
		goto h
	}
	a = d
	goto a
c:
	b = -128
	c = 24191472
	goto b
d:
	b = -336
	c = 24191504
	goto b
e:
	b = -704
	c = 24191584
	goto b
f:
	a = l2 - 16
	goto a
g:
	b = -8208
	c = 24193152
	goto b
}
func Fn13771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l2) <= 127 {
		c = l2
		goto b
	}
	if uint32(l2) < 160 {
		goto c
	}
	if base.B2i32(uint32(l2) < 192)|base.B2i32(uint32(l2-230) <= 25) != 0 {
		c = l2
		goto b
	}
	if uint32(l2-336) < 72 {
		goto d
	}
	if l2&-32 == 704 {
		goto e
	}
	if uint32(l2-4304) < 40 {
		goto f
	}
	if uint32(l2-8208) < 48 {
		goto g
	}
	if l2 == 8482 {
		c = 153
		goto b
	}
	return -1
b:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(c)
	return 1
a:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l2+b+a))))
	if d != 0 {
		c = d
		goto b
	}
	return -1
c:
	a = -128
	b = 24191472
	goto a
d:
	a = -336
	b = 24191504
	goto a
e:
	a = -704
	b = 24191584
	goto a
f:
	a = -4304
	b = 24191616
	goto a
g:
	a = -8208
	b = 24193152
	goto a
}
func Fn13805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, d, h, a, e, f, i, g int32
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l2))))
	d = 255
	if base.B2i32(uint32((b-74)&d) < 52)|base.B2i32(uint32((b-33)&d) < 12)|base.B2i32(uint32((b-48)&d) <= 24) == 0 {
		goto c
	}
	if uint32(l3) < 2 {
		g = -2
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l2)+1)))
	if 93 < uint32((h-33)&255) {
		goto d
	}
	a = b*94 + h
	if uint32(a) <= 4544 {
		goto e
	}
	if 6988 < uint32(a) {
		goto f
	}
	if 6894 < uint32(a) {
		goto g
	}
	e = 24307440
	f = -9090
b:
	i = int32(*(*uint16)(unsafe.Add(c, uint32(f+(e+a<<1)))))
	if i == 65533 {
		g = -1
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = i
	g = 2
a:
	return g
c:
	return -1
d:
	return -1
e:
	if !(4250 <= uint32(a)) {
		e = 24305200
		f = -6270
		goto b
	}
	return -1
f:
	e = 24312144
	f = -13978
	goto b
g:
	return -1
}
func Fn13997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	r = Fn14000(m, l0, l2, l3)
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
	t = Fn13988(m, i, r, -1, 1, 8583)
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
	Fn13992(m, l0, l1)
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
	h = Fn13999(m, l0)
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
func Fn14046(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, n, g, h, o, p, i, q, r, s, t, j, u, e, f int32
	var v, w, k, x, y, z, A, l int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if c&18 != 0 {
		goto e
	}
	k = 514
	if c&k != k {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if x != 1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b
	return y
b:
	m.StepsLeft = b
	return l
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c&1024 == 0 {
		e = c
		f = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = n + d
	if g <= 0 {
		goto f
	}
	h = g
g:
	m.StepsLeft = b - 1
	o = Fn13985(m, l0, h, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	if o != 0 {
		l = 0
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto h
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = s + t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	e = u & -1537
	f = j
c:
	v = e | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(v)
	if f == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b
	return w
f:
	if c&16 == 0 {
		e = c
		f = d
		goto c
	}
	h = 1
	goto g
d:
	m.StepsLeft = b
	return 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryFill(m, q+r, int32(0), i)
	goto i
j:
	m.StepsLeft = b
	return 0
a:
	if c&1 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	z = Fn13938(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	l = z
	goto b
k:
	m.StepsLeft = b
	return 0
}
func Fn14060(m *base.Module, l0 int32) {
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
	Fn13984(m, h, 8395940, 0)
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
	Fn13989(m, e)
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
func Fn14086(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, p, h, i, q, c, e, r, s, j, t, u, v, d, k int32
	var l, n, w, x, y, o int32
	f = 24999776
	if l0 == 0 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if g == 0 {
		goto c
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(p) <= uint32(l1) {
		goto c
	}
	c = g + l1*40
b:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if e&2 == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if r != 1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = s
a:
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return d
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 25
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = i
	m.StepsLeft = b - 1
	Fn13992(m, h, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = f
		goto b
	}
e:
	m.StepsLeft = b
	return 0
d:
	if e&16 != 0 {
		goto i
	}
	if e&1 != 0 {
		d = 0
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn14050(m, c, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	d = u
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e&1024 == 0 {
		d = j
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	d = t + j
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == 0 {
		goto j
	}
f:
	m.StepsLeft = b - 1
	x = Fn13983(m, k, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	o = x
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	goto h
j:
	n = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if w == n {
		o = n
		goto k
	}
	goto f
	goto f
}
func Fn14192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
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
	q = Fn26085(m, h, g, 0)
	c = m.M
	a = m.StepsLeft
	if q < 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(c, _consts[99]))
	m.StepsLeft = a - 1
	b = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, h, e, d&131071)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	o = base.B2i32(b < 0)
	i = *(*int32)(unsafe.Add(c, _consts[92]))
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
	p = *(*int32)(unsafe.Add(c, _consts[92]))
	j = -1
	f = p
	goto a
f:
	m.StepsLeft = a
	return 0
}
func Fn14256(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, g, k, h, l, o, c, p, e, q, r, s, t, i, n, u int32
	var d, v, f, w, x, y, z int32
	j = 0
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if j <= g {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	if g != 0 {
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	d = *(*int32)(unsafe.Add(a, uint32(u)+72))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if v&32 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn13977(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	z = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(z)
	goto c
d:
	k = g
	h = l0 + 120
	l = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(o)+72))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if p&32 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn13977(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	i = t
j:
	n = l + 1
	if n < base.I32_extend8_s(i) {
		k = i
		h = h + 4
		l = n
		goto h
	}
	goto e
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = r - 1
	i = k
	goto j
a:
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = x - 1
	goto g
}
func Fn14472(m *base.Module, l0 int32) {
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
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))))
	if e == i {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[101]))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[101]))))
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
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))))
	if f == j {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[101]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[101]))))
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
func Fn14504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn14501(m, e, 172, l2, 1)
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
	Fn14510(m, l0, c)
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
	Fn13984(m, l0, 8855070, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	g = Fn14501(m, e, 172, l2, 1)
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
	Fn14130(m, e, l1)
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
func Fn14507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, o, c, p, q, r, e, s, t, f int32
	var d int64
	_, _ = k, n
	if l1 != 0 {
		goto c
	}
	f = l2
d:
	m.StepsLeft = b
	return f
c:
	if l2 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if (g|h)&536870923 != 536870912 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if 1 < uint32(i) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn14572(m, l0, 8646, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn14572(m, l0, 8646, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn13945(m, j, 52)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	q = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(q)
	r = 156
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(r)
	e = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 545261568
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(e)
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b
	return l1
b:
	m.StepsLeft = b - 1
	s = Fn14470(m, l0, 44, l1, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		f = s
		goto d
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 0
}
func Fn14626(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn14627(m, l, d+n, n)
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
	p = Fn14628(m, l0, l1, x-1)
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
	B = Fn14743(m, l0, j, A)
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
	v = Fn14148(m, l0, j)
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
func Fn14644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, f, j, k, l, c, n, g, o, p, q, r, d, s, t int32
	var u, v, w, x int32
	var h int64
	_, _, _ = j, p, w
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if i <= e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = l + e*20
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1)) = h
	n = 84
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+9)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if o <= g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = g + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = r + g*20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = 85
f:
	m.StepsLeft = b - 1
	Fn14666(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+83)))
	if u == 0 {
		goto g
	}
b:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	j = Fn14124(m, l0, 84, f, f, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	p = Fn14124(m, l0, 85, l1, 1, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = b - 1
	w = Fn14059(m, v, l2, -1, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14671(m *base.Module, l0 int32, l1 int32) {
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
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[101]))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[101]))))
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
	z = Fn14002(m, f)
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
func Fn14736(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, h, p, u, c, v, e, w, i, g, j, q, k, r, x, d int32
	var y, f, z, l, n, A, B, s, C, t int32
	if l0 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o <= 0 {
		goto f
	}
	h = l0 + 8
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(h)))
	c = u
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = v | -2147483648
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if uint32(e) <= 138 {
		goto l
	}
	switch e - 158 {
	case 0:
		i = c
		g = l1
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto c
	case 15:
		goto d
	default:
	}
	if e != 139 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+20))
	i = w
	g = l1
g:
	j = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if j == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(j)))
	if q <= 0 {
		goto a
	}
	k = j + 8
	r = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(k)))
	d = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = y | -2147483648
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32(f) <= 138 {
		goto o
	}
	switch f - 158 {
	case 0:
		l = d
		n = g
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto e
	case 15:
		goto b
	default:
	}
	if f != 139 {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+20))
	l = z
	n = g
h:
	A = *(*int32)(unsafe.Add(b, uint32(l)+20))
	m.StepsLeft = a - 1
	Fn14736(m, A, n)
	b = m.M
	a = m.StepsLeft
i:
	s = r - 1
	if s != 0 {
		k = k + 16
		r = s
		goto m
	}
a:
	t = p - 1
	if t != 0 {
		h = h + 16
		p = t
		goto j
	}
f:
	m.StepsLeft = a
	return
d:
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	c = C
	goto k
c:
	if l1 == 0 {
		goto a
	}
	switch e - 169 {
	case 0, 3:
		i = c
		g = 1
		goto g
	default:
		goto a
	}
l:
	if e == 36 {
		goto d
	}
	if e != 114 {
		goto c
	}
	goto d
b:
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	d = B
	goto n
e:
	if g == 0 {
		goto i
	}
	switch f - 169 {
	case 0, 3:
		l = d
		n = 1
		goto h
	default:
		goto i
	}
o:
	if f == 36 {
		goto b
	}
	if f != 114 {
		goto e
	}
	goto b
	goto b
}
func Fn14774(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn14149(m, l, l1, p, 67, g+12)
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
	x = Fn14104(m, u, h+8, v, w)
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
	Fn14043(m, f)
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
func Fn14785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn14785(m, l0, l1, T, -1)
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
func Fn14815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, j, o, g, p, q, r, h, s, i, t, u, d, k, e int32
	var v, w, x, y, z, A, B, l, C, f int32
	c = 0
	if l1&64 != 0 {
		f = c
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)))
	j = *(*int32)(unsafe.Add(b, uint32(n)))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	if o == 44 {
		goto d
	}
	i = l3
e:
	t = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if t <= 0 {
		f = c
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	d = u
	k = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if v&1 != 0 {
		goto g
	}
	if l1&32 != 0 {
		goto a
	}
h:
	m.StepsLeft = a - 1
	x = Fn14714(m, j, e, i, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn14714(m, j, e, i, -1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d+10))))
	if B&128 != 0 {
		goto a
	}
	f = 1
b:
	m.StepsLeft = a
	return f
d:
	g = l3
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(g)+12))
	m.StepsLeft = a - 1
	q = Fn14815(m, l0, l1, l2, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == 0 {
		f = c
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if s == 44 {
		g = h
		goto i
	}
	i = h
	goto e
c:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return 0
a:
	l = k + 1
	C = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if l < C {
		d = d + 48
		k = l
		goto f
	}
	goto j
g:
	w = *(*int32)(unsafe.Add(b, uint32(e)+36))
	if w == l0 {
		goto h
	}
	goto a
	goto a
}
func Fn14864(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, d, l, f, g, h, n, o, p, q, e, i, r, s, j int32
	var t, u int32
	k = m.G0
	b = k - 48
	m.G0 = b
	if l1 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l)+20))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	h = 514
	if g&h != h {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if n != 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = o
d:
	if e == 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	r = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	s = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	j = b + 12
	m.StepsLeft = c - 1
	Fn13940(m, j, e, b)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn14071(m, l0, j, 1)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	if g&1 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	p = Fn13938(m, d, 1)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		e = p
		goto d
	}
c:
	m.StepsLeft = c
	return
}
func Fn14970(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[104]))))
	m.StepsLeft = b - 1
	Fn14971(m, l0, l1, l2, z)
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
	j = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	d = Fn13950(m, 8476866, c)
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
	n = Fn13988(m, l, d, -1, f, -1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[105]))
	if p != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, _consts[106]))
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
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 75669840
	u = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = u - r
	v = 75669876
	w = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = w - 1
	goto e
}
func Fn15088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, n, o, p, f, q, c, g, r, h, i, s, t, u, j int32
	var v, w, k, x, y, z, l int32
	if l2 != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	e = Fn15079(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8641957)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16184(m, 13, 524301, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	g = 0
	m.StepsLeft = a - 1
	Fn15081(m, c, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = c + 8
	m.StepsLeft = a - 1
	i = Fn15117(m, l0, h, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i <= 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	if t == 0 {
		goto i
	}
	if l2 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
c:
	l = c
j:
	m.StepsLeft = a
	return l
f:
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if d != 0 {
		c = d
		goto b
	}
	goto g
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
	Fn16183(m, 9104394, 0, 8641957)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16184(m, 13, j, k, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l2 != 0 {
		goto k
	}
e:
	m.StepsLeft = a - 1
	Fn15080(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	j = 112
	goto d
i:
	j = 524301
	goto d
k:
	y = *(*int32)(unsafe.Add(b, uint32(l2)))
	if y != 0 {
		l = 0
		goto j
	}
	goto e
	goto e
}
func Fn15323(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn15470(m *base.Module, l0 int32) int32 {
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
	l = Fn26286(m, c)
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
	w = int32(*(*uint16)(unsafe.Add(b, uint32(j<<1)+uint32(_consts[110]))))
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
	x = int32(*(*uint16)(unsafe.Add(b, uint32(q<<1)+uint32(_consts[110]))))
	r = base.B2i32(8&x != 0)
	goto l
m:
	m.StepsLeft = a
	return c
}
func Fn15513(m *base.Module, l0 int32) int32 {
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
	d = Fn17280(m, i)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, f, 8443148)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16184(m, 46, 152, g, g)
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
func Fn15589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	y = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[111])))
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
	x = Fn26286(m, l0)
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
	h = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[112])))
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
	z = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[113])))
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
	B = Fn16832(m, A)
	b = m.M
	a = m.StepsLeft
	C = int32(*(*int8)(unsafe.Add(b, uint32(l0+g))))
	m.StepsLeft = a - 1
	D = Fn16832(m, C)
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
	F = *(*int32)(unsafe.Add(b, uint32(h<<2)+uint32(_consts[114])))
	l = F
	goto l
}
func Fn15729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = Fn17051(m)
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
	r = Fn17056(m, d, 8572650, j)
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
	t = Fn17056(m, d, 8567275, o)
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
	v = Fn17056(m, d, 8670632, n)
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
	h = Fn17061(m, d)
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
	Fn17107(m, h)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = C
b:
	m.StepsLeft = a - 1
	Fn17052(m, d)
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
	x = Fn17056(m, d, 8825591, k)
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
	z = Fn17056(m, d, 8419352, l)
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
func Fn15739(m *base.Module, l0 int32, l1 int32) int32 {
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
	if k != 58532336 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	c = Fn15741(m, l)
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
	u = Fn16838(m, 7, c+i, l0+i)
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
	Fn15742(m, c)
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
	o = Fn16758(m, c+d, l0+d)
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
	f = Fn15313(m, e)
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
	h = Fn15313(m, g)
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
func Fn15970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aZ = Fn15284(m, fA)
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
	Fn15289(m, c)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	fD = 58534944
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
	V = *(*int32)(unsafe.Add(a, _consts[115]))
	fF = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if fF&4 == 0 {
		goto y
	}
z:
	o = *(*int32)(unsafe.Add(a, _consts[117]))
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
		T = 9226
		goto b
	}
	fO = 58534964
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
	ag = *(*int32)(unsafe.Add(a, _consts[118]))
	fQ = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if fQ&4 == 0 {
		goto V
	}
W:
	q = *(*int32)(unsafe.Add(a, _consts[120]))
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
		T = 9227
		goto b
	}
	fZ = 58534984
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
	ar = *(*int32)(unsafe.Add(a, _consts[121]))
	f1 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if f1&4 == 0 {
		goto as
	}
at:
	s = *(*int32)(unsafe.Add(a, _consts[123]))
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
		T = 9228
		goto b
	}
	ga = 58535004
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
	aC = *(*int32)(unsafe.Add(a, _consts[124]))
	gc = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if gc&4 == 0 {
		goto aP
	}
aQ:
	u = *(*int32)(unsafe.Add(a, _consts[126]))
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
		T = 9229
		goto b
	}
	gl = 58535024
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
	aN = *(*int32)(unsafe.Add(a, _consts[127]))
	gn = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if gn&4 == 0 {
		goto bc
	}
bd:
	w = *(*int32)(unsafe.Add(a, _consts[129]))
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
		T = 9230
		goto b
	}
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	fq = 0
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, fq, 8675513)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	fr = 0
	m.StepsLeft = b - 1
	Fn16184(m, 16, 135, fr, fr)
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
	Fn15288(m, cb)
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
	gA = Fn15977(m, l0, l1, l2, l3, c)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[117]))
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
	bi = *(*int32)(unsafe.Add(a, _consts[120]))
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
	bv = *(*int32)(unsafe.Add(a, _consts[123]))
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
	bI = *(*int32)(unsafe.Add(a, _consts[126]))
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
	bV = *(*int32)(unsafe.Add(a, _consts[129]))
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
func Fn16164(m *base.Module, l0 int32) {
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
	Fn17010(m, o, 9104394, d)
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
	Fn17010(m, q, 9104394, h)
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
	Fn17010(m, l0, 9104394, 0)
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
	Fn17010(m, l, 9104394, 0)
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
func Fn16376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = Fn17416(m, r, h<<8+p, C, l1, e+12)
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
	j = Fn16819(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	k = 58
	m.StepsLeft = a - 1
	l = Fn26278(m, f, k)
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
	o = Fn16823(m, j, f, n)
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
	y = Fn26286(m, f)
	b = m.M
	a = m.StepsLeft
	n = y
	goto l
e:
	A = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	q = Fn16798(m, A, 0)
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
func Fn16391(m *base.Module, l0 int32) int32 {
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
	g = Fn17270(m, c)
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
	Fn15041(m, g)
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
func Fn16419(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8574767)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 59, 101, 8930837, 0)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8574767)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16184(m, 59, 786693, i, i)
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
	u = Fn16420(m, c+8)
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
func Fn16582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn16556(m, o)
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
	e = Fn15284(m, t)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8822276)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 6, 224, j, j)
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
	k = Fn15291(m, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn15291(m, e)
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
	B = Fn15924(m, w, v, k, g, e)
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
	H = Fn16558(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = H
b:
	m.StepsLeft = a - 1
	Fn15288(m, e)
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
func Fn16707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn16708(m, l0, 0, h)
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
	g = Fn17006(m, u, 9104394, 0)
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
	w = Fn16708(m, l0, g, h)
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
	Fn17012(m, g, i, 9104394, 0)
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
	n = Fn16708(m, l0, l1, l2)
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
	E = Fn16698(m, l1, y, g, i, z, A, B, C, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	j = base.B2i32(E != 0)
	goto f
}
func Fn16788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, ag, g, ah, i, j, k, ai, E, aj, l, h, F, G, H, n int32
	var I, J, o, p, K, L, q, r, N, s, t, O, u, v, P, Q int32
	var R, S, T, U, V, W, ak, w, X, Y, x, Z, y, z, aa, A int32
	var B, ab, C, D, ac, ad, f, al, am, an, ao, ap, e, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, ae, aC, af, d int32
	c = 0
	ag = m.G0
	g = ag - 16
	m.G0 = g
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if ah != c {
		d = c
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	k = j - 1
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if ai&4 != 0 {
		goto d
	}
	if j == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l1)))
	w = *(*int32)(unsafe.Add(b, uint32(ak+k<<2)))
	X = 0
	Y = 16
	x = int32(uint32(w) >> (uint(Y) % 32))
	if x != 0 {
		goto f
	}
	Z = X
g:
	if x != 0 {
		goto h
	}
	y = w
i:
	z = int32(uint32(y) >> 8)
	if z != 0 {
		goto j
	}
	aa = 0
k:
	if z != 0 {
		goto l
	}
	A = y
m:
	B = int32(uint32(A) >> 4)
	if B != 0 {
		goto n
	}
	ab = 0
o:
	if B != 0 {
		goto p
	}
	C = A
q:
	D = int32(uint32(C) >> 2)
	if D != 0 {
		goto r
	}
	ac = 0
s:
	if D != 0 {
		goto t
	}
	ad = C
u:
	f = k<<5 | base.B2i32(w != X) | Z | aa | ab | ac + base.B2i32(1 < uint32(ad))
c:
	al = base.I32_div_s(f, int32(8))
	m.StepsLeft = a - 1
	am = Fn17046(m, l0)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	ao = Fn17047(m, l0, 2, 1)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao == 0 {
		d = c
		goto a
	}
	e = al + 1
	if 65535 < uint32(e) {
		d = c
		goto a
	}
	if 2040 <= f {
		goto v
	}
	if 1016 <= f {
		goto w
	}
x:
	m.StepsLeft = a - 1
	aw = Fn17047(m, l0, base.I64_extend_i32_u(e), 1)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw == 0 {
		d = c
		goto a
	}
y:
	m.StepsLeft = a - 1
	ay = Fn17036(m, l0, e, g+12)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	aA = Fn17039(m, l0)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA == 0 {
		d = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if ae != 0 {
		goto z
	}
A:
	d = 1
a:
	m.G0 = g + 16
	m.StepsLeft = a
	return d
d:
	E = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 0 < E {
		goto B
	}
	V = i
C:
	if j != 0 {
		goto D
	}
	W = 0
E:
	f = W
	goto c
B:
	aj = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = aj
	h = k
	F = i
	G = E
	H = i
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 0 {
		goto G
	}
	n = -1
H:
	I = 0
	J = 16
	o = *(*int32)(unsafe.Add(b, uint32(l)))
	p = int32(uint32(o) >> (uint(J) % 32))
	if p != 0 {
		goto I
	}
	K = I
J:
	L = 0
	if p != 0 {
		goto K
	}
	q = o
L:
	r = int32(uint32(q) >> 8)
	if r != 0 {
		goto M
	}
	N = L
N:
	if r != 0 {
		goto O
	}
	s = q
P:
	t = int32(uint32(s) >> 4)
	if t != 0 {
		goto Q
	}
	O = 0
R:
	if t != 0 {
		goto S
	}
	u = s
T:
	v = int32(uint32(u) >> 2)
	if v != 0 {
		goto U
	}
	P = 0
V:
	if v != 0 {
		goto W
	}
	Q = u
X:
	if h != 0 {
		goto Y
	}
	R = K | base.B2i32(o != L) | N | O | P + base.B2i32(1 < uint32(Q))
Z:
	S = (n^-1)&32 + F + R
	T = 1
	U = G - T
	if U != 0 {
		l = l + 4
		h = h - T
		F = S
		G = U
		H = n
		goto F
	}
	V = S
	goto C
G:
	n = H
	goto H
I:
	K = J
	goto J
K:
	q = p
	goto L
M:
	N = 8
	goto N
O:
	s = r
	goto P
Q:
	O = 4
	goto R
S:
	u = t
	goto T
U:
	P = 2
	goto V
W:
	Q = v
	goto X
Y:
	R = I
	goto Z
D:
	W = V
	goto E
e:
	f = 0
	goto c
f:
	Z = Y
	goto g
h:
	y = x
	goto i
j:
	aa = 8
	goto k
l:
	A = z
	goto m
n:
	ab = 4
	goto o
p:
	C = B
	goto q
r:
	ac = 2
	goto s
t:
	ad = D
	goto u
b:
	m.StepsLeft = a
	return 0
v:
	m.StepsLeft = a - 1
	aq = Fn17047(m, l0, 130, 1)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	as = Fn17047(m, l0, base.I64_extend_i32_u(e), 2)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto y
	}
	d = c
	goto a
w:
	m.StepsLeft = a - 1
	au = Fn17047(m, l0, 129, 1)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au == 0 {
		d = c
		goto a
	}
	goto x
z:
	if e < 0 {
		goto aa
	}
	m.StepsLeft = a - 1
	aC = Fn15322(m, l1, ae, e, 0, 1)
	b = m.M
	a = m.StepsLeft
	af = aC
ab:
	if af != e {
		d = c
		goto a
	}
	goto A
aa:
	af = -1
	goto ab
}
func Fn17080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8557861)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 126, i, i)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8792262)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 125, d, d)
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
func Fn17084(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8886724)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 786690, f, f)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8886724)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 129, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
h:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8886724)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 524291, h, h)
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
	w = Fn15324(m, d, u, v)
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
	p = Fn15320(m, d, n, o, 1, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
	goto b
}
func Fn17128(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, n, o, p, q, r, s, t, c, e, u int32
	var d, v, w, x, y, z, A, f, B, C, D, E int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+36)))
	h = g | 2
	*(*uint8)(unsafe.Add(b, uint32(l0)+36)) = uint8(h)
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn17010(m, i, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17716(m, k, 9855)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn17716(m, n, 9856)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn17185(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn17185(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 0 {
		goto e
	}
b:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn17010(m, C, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17010(m, l0, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	c = 12
	e = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	d = u + c
	v = *(*int32)(unsafe.Add(b, uint32(d-12)))
	m.StepsLeft = a - 1
	Fn17010(m, v, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(d-8)))
	m.StepsLeft = a - 1
	Fn17010(m, x, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn17716(m, z, 9854)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = e + 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(f) < uint32(B) {
		c = c + 20
		e = f
		goto f
	}
	goto b
	goto b
}
func Fn17187(m *base.Module, l0 int32) int32 {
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
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))))
	if l == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))))
	if n == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))))
	if o == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))))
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
	e = a + 75673656
	goto a
e:
	f = c - 1
	e = h + 75671600
	goto a
d:
	f = c - 2
	e = h + 75671592
	goto a
c:
	f = c - 3
	e = h + 75671584
	goto a
}
func Fn17287(m *base.Module, l0 int32) int32 {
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
	c = Fn15042(m)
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
	k = Fn17020(m, j)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8568267)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16184(m, 8, 524301, e, e)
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
	Fn15041(m, c)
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
	f = Fn17023(m, s, d)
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
	i = Fn17020(m, h)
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
func Fn17341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	r = Fn17340(m, l0, l2, l3, p, q, c+12, c+4, 0, l5, l6)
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
	i = Fn15108(m, 0, c+8, h, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17013(m, e, h)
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
	Fn17010(m, e, 9104394, 0)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8414710)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16184(m, 35, 786690, g, g)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8414710)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 35, 101, j, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = Fn16715(m, i, l3, j)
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
	r = Fn16208(m, d)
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
	g = Fn16210(m, d, c+12, c+8, l4, u, v)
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
	Fn16714(m, d)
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
	Fn17010(m, E, 9104394, l)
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
	Fn16714(m, d)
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
	Fn17012(m, x, y, 9104394, 0)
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
	Fn16714(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 1
	goto b
}
func Fn17398(m *base.Module, l0 int32) {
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
	Fn17010(m, l0, 9104394, 0)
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
	Fn17010(m, f, 9104394, 0)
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
func Fn17513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn17543(m, e, c+8, c+4, c, c+12)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8628307)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 786691, i, i)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8626002)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, g, h, h)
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
func Fn17563(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K int32
	_ = g
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+88)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+32))
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn16840(m, 9, l0, l0+80)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	m.StepsLeft = a - 1
	Fn17185(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn15311(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn15311(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn15309(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn15309(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn15309(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	Fn15309(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn15309(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn15309(m, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn17527(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	Fn17716(m, E, 10062)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	m.StepsLeft = a - 1
	Fn17547(m, G)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	m.StepsLeft = a - 1
	Fn17547(m, I)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17010(m, l0, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn17589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, g, p, q, r, d, h, f, s, i, t, u int32
	var e int32
	var j, v, w int64
	k = m.G0
	c = k - 80
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8634592)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn16184(m, 6, 147, g, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = -2
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b - 1
	q = Fn16720(m, l0, 8927213)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	d = c + 32
	if l1|l2 != 0 {
		goto g
	}
	h = 9104394
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8634658
	f = c + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = s
	v = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = v
	w = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = w
	m.StepsLeft = b - 1
	i = Fn16724(m, l0, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i <= 0 {
		e = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn17010(m, l1, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 1
	goto b
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if l&6 != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = b
	return 0
f:
	e = -1
	goto b
g:
	h = l1
	goto h
}
func Fn17701(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, f, l, e, n, o, g, p, h, q, r int32
	var s, t int64
	m.StepsLeft = b - 1
	c = Fn17006(m, 20, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	if l0 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	s = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto e
	}
f:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	m.StepsLeft = b
	return c
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	e = Fn17006(m, l<<2, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e != 0 {
		goto g
	}
	h = 0
	m.StepsLeft = b - 1
	Fn17010(m, h, 9104394, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, c, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto f
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = o << 2
	if g != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		base.MemoryCopy(m, e, p, g)
		m.StepsLeft = b
		return c
	}
	m.StepsLeft = b
	return c
}
func Fn17755(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn15231(m, l0, c, t)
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
	A = Fn15231(m, l0, c, f)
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
func Fn17956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, j, f, k, g, h, d, i, l, e, n, o, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+132))
	if a&4 == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+140)))
	if j&17 == 0 {
		return 0
	}
d:
	if l2 != 0 {
		goto e
	}
	if a&8 == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+144)))
	if l&64 != 0 {
		goto b
	}
	return 0
a:
	return c
e:
	f = a & 2
	if f == 0 {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if k&4 == 0 {
		return 0
	}
f:
	g = 1
	if a&g != 0 {
		goto g
	}
	h = 8256
	if base.B2i32(a&h == h)|f != 0 {
		c = g
		goto a
	}
	d = 0
	if a&8 == d {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+144))
	if i&7 == 0 {
		c = d
		goto a
	}
	return int32(uint32(i)>>2) & 1
g:
	return int32(uint32(a)>>4) & 1
b:
	if a&2 != 0 {
		goto h
	}
c:
	c = 1
	goto a
h:
	e = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if n&168 == e {
		c = e
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if o&32 == 0 {
		c = e
		goto a
	}
	goto c
	goto c
}
func Fn17962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, n, f, o, h, p, d, q, i, r, s, j, t, k, u int32
	var l, c int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+132))
	g = e & 2
	if l2 != 0 {
		goto c
	}
	d = 0
	if g == d {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+136))
	if q&134 != 128 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn18062(m, l1, 83)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if i < 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	m.StepsLeft = a - 1
	j = Fn18090(m, s, i)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)+4))
	k = base.B2i32(0 < t)
f:
	if k == 0 {
		c = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+132)))
	if u&4 == 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+140))
	if l&8 == 0 {
		c = d
		goto a
	}
	c = base.B2i32(l&257 == 0)
a:
	m.StepsLeft = a
	return c
c:
	if g == 0 {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if n&4 == 0 {
		m.StepsLeft = a
		return 0
	}
g:
	if e&1 != 0 {
		goto h
	}
	f = 8256
	o = base.B2i32(e&f == f)
	if e&f == f {
		goto i
	}
	h = 4
j:
	if g|o != 0 {
		c = h
		goto a
	}
	if e&8 == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+144)))
	if p&7 == 0 {
		goto b
	}
	m.StepsLeft = a
	return 5
h:
	m.StepsLeft = a
	return int32(uint32(e)>>4) & 1
i:
	h = 3
	goto j
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
e:
	k = 0
	goto f
}
func Fn18018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn18038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	g = Fn17270(m, l1)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, v, 8918117)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn17272(m, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = L
	m.StepsLeft = a - 1
	Fn16184(m, 11, 140, 8522208, e)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8918117)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16184(m, 11, 786690, n, n)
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
	P = Fn18037(m, l0, l1, l2, l3, l4)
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
	I = Fn26273(m, G, H, k)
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
func Fn18069(m *base.Module, l0 int32) {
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
	Fn15247(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17716(m, C, 10341)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16840(m, 4, l0, l0 - -64)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn18138(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	Fn17185(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17010(m, l0, 9104394, 0)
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
	Fn17010(m, d, 9104394, 0)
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
func Fn18101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn17287(m, l1)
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
	c = Fn17007(m, 16, 9104394, 0)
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
	g = Fn17705(m, 0)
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
	Fn15041(m, d)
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
	Fn17010(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15041(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8418157)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16184(m, 34, 524303, h, h)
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
func Fn18225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, N, O, P, Q, R, S, T, U, V, W, b, j, k, l, n int32
	var o, p, q, r, s, d, X, t, u, v, w, x, y, z, A, B int32
	var C, e, f, g, D, Y, Z, aa, E, F, ab, G, ac, h, H, ad int32
	var I, ae, af, J, K, L int32
	i = 0
	N = *(*int32)(unsafe.Add(a, _consts[134]))
	O = *(*int32)(unsafe.Add(a, _consts[135]))
	P = *(*int32)(unsafe.Add(a, _consts[136]))
	Q = *(*int32)(unsafe.Add(a, _consts[137]))
	R = *(*int32)(unsafe.Add(a, _consts[138]))
	S = *(*int32)(unsafe.Add(a, _consts[139]))
	T = *(*int32)(unsafe.Add(a, _consts[140]))
	U = *(*int32)(unsafe.Add(a, _consts[141]))
	V = *(*int32)(unsafe.Add(a, _consts[142]))
	W = *(*int32)(unsafe.Add(a, _consts[143]))
	b = l1
	j = N
	k = O
	l = P
	n = Q
	o = R
	p = S
	q = T
	r = U
	s = V
	d = W
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	switch X {
	case 0:
		goto e
	default:
		e = d
	case 40:
		goto f
	case 41:
		goto g
	case 42:
		goto h
	case 43:
		goto i
	case 44:
		goto j
	case 45:
		goto k
	case 46:
		goto l
	case 48:
		goto m
	case 49:
		goto n
	case 50:
		goto o
	}
a:
	b = b + 8
	d = e
	goto b
e:
	f = l1
	g = i
	D = i
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	switch Y {
	case 0:
		goto p
	default:
		E = g
	case 2:
		goto q
	case 4:
		goto r
	}
s:
	f = f + 8
	g = E
	goto d
l:
	if d != 0 {
		e = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[143])) = C
	e = C
	goto a
k:
	if s != 0 {
		e = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[142])) = B
	b = b + 8
	s = B
	goto b
j:
	if r != 0 {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[141])) = A
	b = b + 8
	r = A
	goto b
o:
	if q != 0 {
		e = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[140])) = z
	b = b + 8
	q = z
	goto b
m:
	if p != 0 {
		e = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[139])) = y
	b = b + 8
	p = y
	goto b
n:
	if o != 0 {
		e = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[138])) = x
	b = b + 8
	o = x
	goto b
i:
	if n != 0 {
		e = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[137])) = w
	b = b + 8
	n = w
	goto b
h:
	if l != 0 {
		e = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[136])) = v
	b = b + 8
	l = v
	goto b
g:
	if k != 0 {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[135])) = u
	b = b + 8
	k = u
	goto b
f:
	if j != 0 {
		e = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[134])) = t
	b = b + 8
	j = t
	goto b
p:
	if g == 0 {
		goto t
	}
	m.StepsLeft = c - 1
	F = Fn15401(m)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	if F != 0 {
		goto u
	}
	H = 0
v:
	m.StepsLeft = c - 1
	Fn16326(m, H)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = I
	m.StepsLeft = c
	return I
r:
	aa = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = aa
	goto s
q:
	Z = *(*int32)(unsafe.Add(a, uint32(f+4)))
	f = f + 8
	D = Z
	goto d
t:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c
	return 0
w:
	m.StepsLeft = c - 1
	ae = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if h != 0 {
		goto x
	}
y:
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J != 0 {
		goto z
	}
A:
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K != 0 {
		goto B
	}
C:
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if L != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 58640928
	m.StepsLeft = c
	return 1
u:
	m.StepsLeft = c - 1
	G = Fn18244(m)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if G != 0 {
		goto w
	}
	H = h
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ae
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(J))) = l0
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = G
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = D
	goto E
}
func Fn18263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	w = Fn26279(m, 8823708, k)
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
	z = Fn26279(m, 8514638, p)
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
	I = Fn18262(m, v, l1, 0, l3, h)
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
	Fn16455(m, K)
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
	i = Fn16533(m, l4, d, h)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn16455(m, D)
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
	Fn16460(m, i)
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
	F = Fn16524(m, i)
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
func Fn18383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	x = Fn18394(m, l0, l5)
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
	n = Fn18670(m, l0, l3, l4)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8454650)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 109, e, e)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8454650)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 105, f, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn18615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	x = Fn18654(m, l0, l5)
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
	j = Fn18670(m, l0, l3, l4)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8454015)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 105, h, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn18638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			Fn16302(m, c+15, c+14, d, d, l0+128, l0+256, l0+384, l0+32, int32(uint32(s)>>(uint(d)%32))&d)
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
func Fn18859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn17036(m, l6, c, d+12)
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
	o = Fn17048(m, l6, l1, c)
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
func Fn18914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = Fn16241(m, l0, l1, f)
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
	q = Fn16247(m, l0, l3, 66)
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
	s = Fn16252(m, l0, c, 136)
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
	y = Fn16252(m, l0, c, 136)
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
	Fn17013(m, c, 136)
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
func Fn19310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn17006(m, k, 9104394, 0)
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
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, G, 8403356)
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
	Fn16184(m, 59, 786691, 8406024, d+16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn17010(m, Y, 9104394, 0)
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
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8403356)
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
	Fn16184(m, 57, 220, 8725103, d)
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
func Fn19559(m *base.Module, l0 int32) {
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
	Fn18257(m, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn17010(m, l, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn17012(m, o, p, 9104394, 0)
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
	h = 8988595
	m.StepsLeft = b - 1
	s = Fn26286(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8432509
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = i
	m.StepsLeft = b - 1
	t = Fn18260(m, f, c, g)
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
	w = *(*int32)(unsafe.Add(a, _consts[144]))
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
	Fn18257(m, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19653(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = Fn26279(m, 8711084, n)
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
	I = Fn26279(m, 8595730, r)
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
	K = Fn17031(m, u, 8888495)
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
	B = Fn17089(m, e, c+12, 0, c+8)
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
	Fn17012(m, D, E, 9104394, 0)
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
func Fn19754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, n, J, h, K, o, L, N, c, t, u, v, w, O, P, p int32
	var d, x, e, y, z, A, q, i, Q, j, B, k, C, D, R, E int32
	var S, F, G, l, r, f, g, H, T, I int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	h = Fn15284(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if h != 0 {
		goto g
	}
	I = 0
h:
	m.StepsLeft = b
	return I
b:
	m.StepsLeft = b
	return 0
g:
	if l2&4 == 0 {
		c = 1
		goto d
	}
	o = 0
	if base.B2i32(s == o)|base.B2i32(n == o) != 0 {
		c = o
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn15919(m, s, n, h)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	c = base.B2i32(L == 0)
d:
	if l2&3 != 0 {
		goto i
	}
	H = c
j:
	m.StepsLeft = b - 1
	Fn15288(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	I = H
	goto h
i:
	if l2&2 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(t == u)|base.B2i32(v == u) != 0 {
		goto e
	}
	w = 1
	if c == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	O = Fn15920(m, n, t, v, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	f = base.B2i32(O == 0)
	g = w
a:
	H = f & g
	goto j
e:
	p = 0
	if l2&1 == p {
		f = c
		g = p
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if base.B2i32(d == x)|base.B2i32(e == x) != 0 {
		f = c
		g = p
		goto a
	}
	y = 1
	if c == 0 {
		goto l
	}
	if e != 0 {
		goto m
	}
	z = 0
n:
	if z == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != 0 {
		goto p
	}
	i = 1
q:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q != Q {
		l = i
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B < j {
		l = i
		goto c
	}
	if B <= j {
		goto r
	}
s:
	if q != 0 {
		goto t
	}
	G = -1
u:
	l = G
c:
	r = l
f:
	f = base.B2i32(r == 0)
	g = y
	goto a
k:
	f = 0
	g = w
	goto a
l:
	f = 0
	g = y
	goto a
m:
	z = d
	goto n
o:
	if d != 0 {
		goto v
	}
	A = base.B2i32(e != 0)
w:
	r = A
	goto f
v:
	A = -1
	goto w
p:
	i = -1
	goto q
r:
	k = j<<2 - 4
	C = j + 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = C - 1
	if D <= 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(R+k)))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(S+k)))
	if uint32(F) < uint32(E) {
		l = i
		goto c
	}
	if uint32(F) <= uint32(E) {
		k = k - 4
		C = D
		goto x
	}
	goto s
y:
	r = 0
	goto f
t:
	G = 1
	goto u
}
func Fn19766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn15876(m, k, 0)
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
	v = Fn17031(m, f, 8786077)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	x = Fn17031(m, f, 8786354)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	z = Fn17031(m, f, 8766689)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8567559)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 177, j, j)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn15877(m, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	o = Fn19745(m, l0)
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
	q = Fn17031(m, g, 8455582)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	s = Fn17031(m, g, 8675790)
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
	r = *(*int32)(unsafe.Add(b, _consts[145]))
	e = r
	goto d
s:
	t = *(*int32)(unsafe.Add(b, _consts[146]))
	e = t
	goto d
l:
	d = 4
	goto c
m:
	w = *(*int32)(unsafe.Add(b, _consts[147]))
	d = w
	goto c
n:
	y = *(*int32)(unsafe.Add(b, _consts[148]))
	d = y
	goto c
o:
	A = *(*int32)(unsafe.Add(b, _consts[149]))
	d = A
	goto c
p:
	m.StepsLeft = a - 1
	i = Fn15891(m, c, h)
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
	E = Fn15880(m, c)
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
func Fn19917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[150]))
	G = *(*int64)(unsafe.Add(a, uint32(n)))
	H = *(*int64)(unsafe.Add(a, _consts[151]))
	I = *(*int64)(unsafe.Add(a, _consts[152]))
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
	Fn15347(m, i)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17563(m, k)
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
	c = Fn17562(m, s)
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
	d = Fn15346(m)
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
	y = Fn17560(m, c, v, w, x, d)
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 12778
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	goto e
	goto e
}
func Fn19943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn17051(m)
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
	s = Fn17064(m, d, j, 8419352, k, r<<2)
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
	e = Fn17061(m, d)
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
	Fn17107(m, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = A
b:
	m.StepsLeft = a - 1
	Fn17052(m, d)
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
	x = Fn17064(m, d, 0, 8825591, u, w<<1)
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
	Fn17013(m, D, E)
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
func Fn20753(m *base.Module, l0 int32, l1 int32) {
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
func Fn21058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn20723(m, l2, j)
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
	h = Fn20768(m, l2, d+1, c+12)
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
func Fn21121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	t = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = t
	u = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = u
	v = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = v
	w = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = w
	return
}
func Fn21223(m *base.Module, l0 int32) {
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
func Fn21237(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn20768(m, h, 40, e+12)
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
func Fn21262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, f, g, h, i, d, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, e int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[157])))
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
func Fn21350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn21492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn21807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, f, Q, R, bp, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, z, g, ae, bq, af, br, ag, bs, ah, A, B, C, k, l, bt int32
	var ai, bu, aj, ak, al, am, an, bv, h, e, n, d, bw, bx, c, ao int32
	var by, o, ap, p, q, r, aq, ar, as, bz, D, at, E, au, bA, F int32
	var av, aw, G, ax, ay, az, aA, aB, aC, aD, aE, bB, bC, aF, aG, aH int32
	var aI, aJ, aK, s, H, aL, aM, aN, aO, aP, aQ, aR, t, aS, aT, I int32
	var J, aU, aV, aW, aX, aY, aZ, bD, a0, u, v, K, i, a1, a2, bE int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, L, j, bf, bF int32
	var bg, bG, bh, bH, bi, N, O, P, w, x, bI, bj, bJ, bk, bl, bm int32
	var bn, bo, bK int32
	_, _ = bu, bJ
	if l3 < 180 {
		goto b
	}
	h = l0
	e = l1
	n = l3
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(uint32(n) >> 1)
	m.StepsLeft = a - 1
	bw = Fn21808(m, h, e, l2, d, l4, l5)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c = n - d
	ao = c << 2
	m.StepsLeft = a - 1
	Fn21737(m, l5, h, l2+ao, d)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	o = e + ao
	ap = 0
	if d != 1 {
		goto d
	}
	aB = o
	aC = o
	aD = l5
	aE = ap
e:
	bB = *(*int32)(unsafe.Add(b, uint32(aD)))
	bC = *(*int32)(unsafe.Add(b, uint32(aC)))
	*(*int32)(unsafe.Add(b, uint32(aB))) = bB + bC + aE
f:
	if d < c {
		goto g
	}
h:
	a0 = d << 2
	u = e + a0
	v = h + a0
	if 179 < c {
		h = v
		e = u
		n = c
		goto c
	}
	if c < c {
		goto i
	}
	N = v
	O = u
j:
	if 2 <= c {
		goto k
	}
	bn = N
	bo = O
l:
	bK = *(*int32)(unsafe.Add(b, uint32(bo)))
	*(*int32)(unsafe.Add(b, uint32(bn))) = bK * l4
	m.StepsLeft = a
	return
b:
	if l3 < l3 {
		goto m
	}
	A = l0
	B = l1
n:
	if 2 <= l3 {
		goto o
	}
	am = A
	an = B
p:
	bv = *(*int32)(unsafe.Add(b, uint32(an)))
	*(*int32)(unsafe.Add(b, uint32(am))) = bv * l4
	m.StepsLeft = a
	return
m:
	if l3+(l3^-1) <= 0 {
		goto q
	}
	y = l0
	f = l1
	Q = 0
	R = l3 - l3
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = *(*int32)(unsafe.Add(b, uint32(f)))
	S = bp * l4
	m.StepsLeft = a - 1
	T = Fn21671(m, f, l2, l3, S)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(y))) = S
	U = f + l3<<2
	V = *(*int32)(unsafe.Add(b, uint32(U)))
	W = Q + T
	X = V + W
	*(*int32)(unsafe.Add(b, uint32(U))) = X
	Y = base.B2i32(uint32(W) < uint32(T)) + base.B2i32(uint32(X) < uint32(V))
	Z = 4
	aa = f + Z
	ab = y + Z
	ac = 1
	ad = R - ac
	if uint32(ac) < uint32(ad) {
		y = ab
		f = aa
		Q = Y
		R = ad
		goto r
	}
	z = ab
	g = aa
	ae = Y
s:
	bq = *(*int32)(unsafe.Add(b, uint32(g)))
	af = bq * l4
	m.StepsLeft = a - 1
	br = Fn21671(m, g, l2, l3, af)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(z))) = af
	ag = g + l3<<2
	bs = *(*int32)(unsafe.Add(b, uint32(ag)))
	*(*int32)(unsafe.Add(b, uint32(ag))) = bs + (ae + br)
	ah = 4
	A = z + ah
	B = g + ah
	goto n
q:
	z = l0
	g = l1
	ae = 0
	goto s
o:
	C = A
	k = B
	l = l3
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = *(*int32)(unsafe.Add(b, uint32(k)))
	ai = bt * l4
	m.StepsLeft = a - 1
	bu = Fn21671(m, k, l2, l, ai)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(C))) = ai
	aj = 4
	ak = k + aj
	al = C + aj
	if 2 < uint32(l) {
		C = al
		k = ak
		l = l - 1
		goto t
	}
	am = al
	an = ak
	goto p
a:
	m.StepsLeft = a
	return
d:
	p = o
	q = o
	r = l5
	aq = d & -2
	ar = ap
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = *(*int32)(unsafe.Add(b, uint32(r)))
	bz = *(*int32)(unsafe.Add(b, uint32(q)))
	D = as + bz
	at = ar + D
	*(*int32)(unsafe.Add(b, uint32(p))) = at
	E = 4
	au = *(*int32)(unsafe.Add(b, uint32(r+E)))
	bA = *(*int32)(unsafe.Add(b, uint32(q+E)))
	F = au + bA
	av = F + (base.B2i32(uint32(D) < uint32(as)) | base.B2i32(uint32(at) < uint32(D)))
	*(*int32)(unsafe.Add(b, uint32(p+E))) = av
	aw = base.B2i32(uint32(F) < uint32(au)) | base.B2i32(uint32(av) < uint32(F))
	G = 8
	ax = p + G
	ay = r + G
	az = q + G
	aA = aq - 2
	if aA != 0 {
		p = ax
		q = az
		r = ay
		aq = aA
		ar = aw
		goto u
	}
	if d&1 == 0 {
		goto f
	}
	aB = ax
	aC = az
	aD = ay
	aE = aw
	goto e
g:
	aF = 2
	aG = e + n<<(uint(aF)%32) - 4
	aH = d << (uint(aF) % 32)
	aI = *(*int32)(unsafe.Add(b, uint32(l2+aH)))
	aJ = int32(uint32(aI) >> 16)
	aK = aI & 65535
	s = e + aH
	H = h
	aL = d
	aM = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = *(*int32)(unsafe.Add(b, uint32(s)))
	aO = *(*int32)(unsafe.Add(b, uint32(H)))
	aP = 65535
	aQ = aO & aP
	aR = aQ * aK
	t = 16
	aS = int32(uint32(aO) >> (uint(t) % 32))
	aT = aS * aK
	I = aT + aQ*aJ + int32(uint32(aR)>>(uint(t)%32))
	J = aN + aR&aP + I<<(uint(t)%32)
	aU = aM + J
	*(*int32)(unsafe.Add(b, uint32(s))) = aU
	aV = aJ * aS
	if uint32(I) < uint32(aT) {
		goto w
	}
	aW = aV
x:
	aX = int32(uint32(I)>>(uint(t)%32)) + aW + base.B2i32(uint32(J) < uint32(aN)) + base.B2i32(uint32(aU) < uint32(J))
	aY = 4
	aZ = aL - 1
	if aZ != 0 {
		s = s + aY
		H = H + aY
		aL = aZ
		aM = aX
		goto v
	}
	bD = *(*int32)(unsafe.Add(b, uint32(aG)))
	*(*int32)(unsafe.Add(b, uint32(aG))) = aX + bw + bD
	goto h
w:
	aW = aV + 65536
	goto x
i:
	if c+(c^-1) <= 0 {
		goto y
	}
	K = v
	i = u
	a1 = 0
	a2 = c - c
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = *(*int32)(unsafe.Add(b, uint32(i)))
	a3 = bE * l4
	m.StepsLeft = a - 1
	a4 = Fn21671(m, i, l2, c, a3)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(K))) = a3
	a5 = i + c<<2
	a6 = *(*int32)(unsafe.Add(b, uint32(a5)))
	a7 = a1 + a4
	a8 = a6 + a7
	*(*int32)(unsafe.Add(b, uint32(a5))) = a8
	a9 = base.B2i32(uint32(a7) < uint32(a4)) + base.B2i32(uint32(a8) < uint32(a6))
	ba = 4
	bb = i + ba
	bc = K + ba
	bd = 1
	be = a2 - bd
	if uint32(bd) < uint32(be) {
		K = bc
		i = bb
		a1 = a9
		a2 = be
		goto z
	}
	L = bc
	j = bb
	bf = a9
A:
	bF = *(*int32)(unsafe.Add(b, uint32(j)))
	bg = bF * l4
	m.StepsLeft = a - 1
	bG = Fn21671(m, j, l2, c, bg)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(L))) = bg
	bh = j + c<<2
	bH = *(*int32)(unsafe.Add(b, uint32(bh)))
	*(*int32)(unsafe.Add(b, uint32(bh))) = bH + (bf + bG)
	bi = 4
	N = L + bi
	O = j + bi
	goto j
y:
	L = v
	j = u
	bf = 0
	goto A
k:
	P = N
	w = O
	x = c
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bI = *(*int32)(unsafe.Add(b, uint32(w)))
	bj = bI * l4
	m.StepsLeft = a - 1
	bJ = Fn21671(m, w, l2, x, bj)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(P))) = bj
	bk = 4
	bl = w + bk
	bm = P + bk
	if 2 < uint32(x) {
		P = bm
		w = bl
		x = x - 1
		goto B
	}
	bn = bm
	bo = bl
	goto l
}
func Fn22035(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn21882(m, 64)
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
	f = Fn21882(m, d<<2)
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
	Fn21884(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto o
g:
	m.StepsLeft = b - 1
	w = Fn23015(m, e, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Y = Fn23059(m, l3, l0, c, l2-c)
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
	W = Fn23059(m, l3, l0, c, d-c)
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
	U = Fn23002(m, l3, f+14, 0, 1)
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
func Fn22099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn22100(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn22234(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, q, y, z, A, B, C, d, r, D, E, F, G, H, I, J int32
	var K, e, f, s, g, h, i, L, j, k, l, t, u, v, n, w int32
	var o, p, c int32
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
	D = Fn23302(m, l0+r, l1+r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	if D == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+600))
	if F != G {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+604))
	if H != I {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+656)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+656)))
	if J != K {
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
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i != L {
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
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u == v {
		goto g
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
e:
	m.StepsLeft = b
	return 0
g:
	n = 1
	w = t - n
	if w != 0 {
		k = k + n
		l = l + n
		t = w
		goto f
	}
	o = j
	goto d
}
func Fn22240(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, c, f, g, u, v, d, n, i, w, j, x, k, o, p int32
	var q, l, y, h, r, z, A, B, C, D, E, F int32
	var s int64
	_, _ = u, E
	e = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	*(*uint16)(unsafe.Add(a, uint32(f)+536)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	s = 0
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = s
	m.StepsLeft = b - 1
	Fn23400(m, g+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn23307(m, l0+480, l1, c+12)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = l0 + 632
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	i = base.I32_extend16_s(n)
	if n&17 != 0 {
		j = 0
		goto b
	}
	if i&2 != 0 {
		j = l1 + 6
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = w
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i < 0 {
		goto d
	}
	k = i >> 5
e:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	p = 0
	if p < k {
		goto f
	}
	q = p
g:
	if o != 0 {
		goto h
	}
	l = 0
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	h = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	r = 0
	if base.B2i32(h == d)|base.B2i32(h == r) == r {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+628)) = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+40))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	k = x
	goto e
f:
	q = k
	goto g
h:
	l = q
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22291(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	h = Fn21882(m, 120)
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
	f = Fn22272(m, h, 3)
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
	i = Fn21882(m, 120)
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
	d = Fn22272(m, i, 9)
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
func Fn22304(m *base.Module, l0 int32, l1 int32) {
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
	Fn22304(m, l0, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn22304(m, l0, u)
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
	Fn22305(m, l0, L, N)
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
	Fn22305(m, l0, B, D)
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
func Fn22327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677816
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
	D = Fn26273(m, p, o, g<<1)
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
	J = Fn23021(m, d)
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
func Fn22374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, c, l, n, f, o, p, q, r, d, s, t, u, v, w int32
	var x, h, y, z, A, B, C, D, i, E, F, G, g, H, I, j int32
	_, _, _ = A, C, H
	e = 0
	k = m.G0
	c = k - 128
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l4)))
	if l <= e {
		goto d
	}
	j = e
e:
	m.G0 = c + 128
	m.StepsLeft = a
	return j
d:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	f = Fn23013(m, c - -64, n, -1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if p&1 != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+92))
	m.StepsLeft = a - 1
	d = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, l2, l4)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		g = e
		goto b
	}
	if l3 == 0 {
		goto g
	}
	v = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(v)
	*(*int32)(unsafe.Add(b, uint32(c))) = 25677816
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = *(*int32)(unsafe.Add(b, uint32(w)+28))
	m.StepsLeft = a - 1
	h = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, c, l4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
c:
	m.StepsLeft = a - 1
	C = Fn23021(m, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = h
i:
	E = *(*int32)(unsafe.Add(b, uint32(d)))
	F = *(*int32)(unsafe.Add(b, uint32(E)+4))
	m.StepsLeft = a - 1
	m.T0[F].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = i
b:
	m.StepsLeft = a - 1
	H = Fn23021(m, f)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		j = g
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 7
	g = e
	goto b
g:
	m.StepsLeft = a - 1
	t = Fn22333(m, l0, d, l4)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = t
	goto i
h:
	m.StepsLeft = a - 1
	Fn22323(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn22349(m, c, l3)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22540(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn22542(m *base.Module, l0 int32) int32 {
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
func Fn22562(m *base.Module, l0 int32) {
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
	Fn22552(m, y)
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
	Fn21884(m, B)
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
	Fn22580(m, d)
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
	Fn22580(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	Fn22580(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn22580(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = a - 1
	Fn22580(m, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = a - 1
	Fn22580(m, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = a - 1
	Fn22580(m, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = a - 1
	Fn22580(m, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = a - 1
	Fn22580(m, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = a - 1
	Fn22580(m, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22655(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn22697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	l = *(*int32)(unsafe.Add(b, uint32(d*12)+uint32(_consts[158])))
	c = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[159]))))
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
func Fn22709(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn22709(m, l0, int32(uint32(w)>>24))
	b = m.M
	a = m.StepsLeft
	if A != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn22728(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, g, e, h int32
	var i, j, k, l, n, o, p, q, f int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= 1 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, _consts[163]))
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
	i = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, _consts[163]))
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
func Fn22741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn22744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	d = Fn22745(m, l0, l1, l4, g)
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
	j = Fn22745(m, l0, l1, l4, l5)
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
	o = Fn22745(m, l0, b+1, l4, f+8)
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
func Fn22771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	P = Fn21882(m, i+14)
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
	N = Fn21883(m, j, i+14)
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
func Fn22779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	c = Fn21882(m, 1524)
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
func Fn22843(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn21882(m, 8)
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
	f = Fn21882(m, d<<2)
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
	Fn21884(m, s)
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
func Fn22946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn22941(m, l0, c+4, 2, 0)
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
	Fn21884(m, k)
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
	Fn23373(m, l)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25386908
	m.StepsLeft = c - 1
	Fn22981(m, l0, l1, b+4, e, l2)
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
		t = Fn22151(m, d+i<<1, j-i)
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
func Fn22987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	r = Fn22936(m, l0)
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
	B = Fn22897(m, l0, g, 1114111)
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
	z = Fn22897(m, l0, c, i)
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
func Fn23011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, d, l, g, h, n, o, f, i, p, q, c, e, j int32
	k = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677816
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
func Fn23094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn22071(m, d+12)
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
func Fn23178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, d, l, c, n, f, o, p, q, g, h, r, s, t, u int32
	var v, w, x, i, y, j int32
	var z, A, B int64
	_ = s
	e = 0
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k <= e {
		goto b
	}
	j = e
c:
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	d = Fn21882(m, 224)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn21882(m, 28)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	f = 0
e:
	if f == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, _consts[164]))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = q
	z = *(*int64)(unsafe.Add(b, _consts[165]))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = z
	A = *(*int64)(unsafe.Add(b, _consts[166]))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = A
	B = *(*int64)(unsafe.Add(b, _consts[167]))
	*(*int64)(unsafe.Add(b, uint32(c))) = B
	g = 0
	base.MemoryFill(m, d, g, int32(224))
	m.StepsLeft = a - 1
	h = Fn23154(m, g, l0, 8413089, 2, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn23163(m, h, 8514005, d, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u <= 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn23138(m, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn21884(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn21884(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = e
h:
	m.StepsLeft = a - 1
	Fn23138(m, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		j = i
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	f = d
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 7
	m.StepsLeft = a - 1
	Fn21884(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn21884(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	i = c
	goto h
}
func Fn23386(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn23554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, T, U, u, V, W, v, j, k, w, x, f, d, g, l, n int32
	var y, z, o, A, p, q, r, B, e, X, C, D, E, F, G, H int32
	var I, h, s, J, K, L, N, O, Y, Z, aa, c, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, P, Q, am, an, R, t, ao, ap, aq int32
	var S int32
	_ = X
	i = 0
	T = *(*int32)(unsafe.Add(b, uint32(l1)))
	if T <= i {
		goto d
	}
	S = i
e:
	m.StepsLeft = a
	return S
d:
	U = 57553728
	u = *(*int32)(unsafe.Add(b, _consts[168]))
	if u == -1 {
		goto f
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	W = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	v = u
	j = 57553732
	k = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = U + k*384
	x = 0
	f = 24
	d = x
	g = v
	l = j
	n = x
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = base.B2i32(31 < g) << 2
	z = *(*int32)(unsafe.Add(b, uint32(y+(w+n<<5))))
	if z == -1 {
		goto i
	}
	o = 0
	A = z
	p = y + l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0+128+A<<2)))
	if q == 0 {
		goto k
	}
	if o < q {
		goto l
	}
	r = o
m:
	B = *(*int32)(unsafe.Add(b, uint32(p)))
	if B != -1 {
		o = r
		A = B
		p = p + 4
		goto j
	}
	e = r
n:
	X = base.B2i32(d < e)
	if d < e {
		goto o
	}
	C = f
p:
	if d < e {
		goto q
	}
	D = d
r:
	if base.B2i32(g < 32)|base.B2i32(e <= d) != 0 {
		h = C
		s = D
		goto b
	}
	if f == 5 {
		goto s
	}
	E = d
t:
	F = g & 31
	G = base.B2i32(F != 5) | base.B2i32(V < W)
	if G != 0 {
		goto u
	}
	H = E
v:
	if G != 0 {
		goto w
	}
	I = f
x:
	h = I
	s = H
b:
	J = n + 1
	K = *(*int32)(unsafe.Add(b, uint32(w+J<<5)))
	if K != -1 {
		f = h
		d = s
		g = K
		l = l + 32
		n = J
		goto h
	}
	L = k + 1
	N = *(*int32)(unsafe.Add(b, uint32(L*384)+uint32(_consts[168])))
	if N != -1 {
		goto y
	}
z:
	O = h
A:
	if O == 2 {
		goto B
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)))
	aa = *(*int32)(unsafe.Add(b, uint32(Z)+12))
	m.StepsLeft = a - 1
	c = m.T0[aa].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23456(m, c, 2, 0)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23456(m, c, 22, 0)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23456(m, c, 5, 1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	ag = *(*int32)(unsafe.Add(b, uint32(c)))
	ah = *(*int32)(unsafe.Add(b, uint32(ag)+36))
	m.StepsLeft = a - 1
	m.T0[ah].(func(*base.Module, int32, int32, int32, int32))(m, c, 2, af, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 0 < aj {
		t = i
		goto c
	}
	m.StepsLeft = a - 1
	ak = Fn23454(m, c, 22, l1)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	P = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+216)) = P
	*(*int32)(unsafe.Add(b, uint32(l0)+96)) = ak
	*(*uint8)(unsafe.Add(b, uint32(l0)+126)) = uint8(P)
	m.StepsLeft = a - 1
	Q = Fn23454(m, c, 2, l1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 0 < an {
		t = i
		goto c
	}
	R = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+136)) = R
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = Q
	*(*uint8)(unsafe.Add(b, uint32(l0)+106)) = uint8(R)
	t = Q
c:
	ao = *(*int32)(unsafe.Add(b, uint32(c)))
	ap = *(*int32)(unsafe.Add(b, uint32(ao)+4))
	m.StepsLeft = a - 1
	m.T0[ap].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	S = t
	goto e
f:
	O = 24
	goto A
i:
	e = 0
	goto n
k:
	h = f
	s = d
	goto b
l:
	r = q
	goto m
o:
	C = g
	goto p
q:
	D = e
	goto r
s:
	E = e
	goto t
u:
	H = e
	goto v
w:
	I = F
	goto x
y:
	if h == 24 {
		v = N
		j = j + 384
		k = L
		goto g
	}
	goto z
B:
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a
	return Y
a:
	m.StepsLeft = a
	return 0
}
func Fn23878(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn23873(m, l0, c, 1, l1)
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
func Fn23928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, q, r, s, c, t, u, v, w, x, g, h, l, d, y, z int32
	var A, B, C, D, E, F, G, e, i, H, I, J, K, L, n int32
	var f, o, p, j float64
	if l1 == 1 {
		goto f
	}
	m.StepsLeft = a - 1
	K = Fn23499(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = K
g:
	m.StepsLeft = a
	return n
f:
	k = 0
	q = *(*int32)(unsafe.Add(b, uint32(l2)))
	if k < q {
		n = k
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+12))
	m.StepsLeft = a - 1
	c = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	u = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+240)) = uint8(u)
	m.StepsLeft = a - 1
	v = Fn23454(m, c, 0, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn23450(m, c, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 1
	h = 140743
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 1
	d = int32(uint32(g+h) >> (uint(l) % 32))
	m.StepsLeft = a - 1
	Fn23456(m, c, l, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn23454(m, c, 1, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != d {
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn23454(m, c, 0, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != v {
		goto d
	}
	e = d
	i = h
j:
	if uint32(e+1) < uint32(i) {
		g = e
		h = i
		goto i
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)))
	I = *(*int32)(unsafe.Add(b, uint32(H)+4))
	m.StepsLeft = a - 1
	m.T0[I].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
h:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	m.StepsLeft = a
	return 0
d:
	D = *(*int32)(unsafe.Add(b, uint32(l2)))
	if D <= 0 {
		goto k
	}
e:
	e = g
	i = d
	goto j
b:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	goto e
k:
	o = float64(1.838821689216e+17)
	if base.F64_gt(f, o) != 0 {
		goto l
	}
	p = float64(-1.84303902528e+17)
	if base.F64_lt(f, p) != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	G = Fn22162(m, f)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		j = f
		goto c
	}
	goto b
c:
	*(*float64)(unsafe.Add(b, uint32(c)+232)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto e
l:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c)+240)))
	if E != 0 {
		j = o
		goto c
	}
	goto b
m:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c)+240)))
	if F != 0 {
		j = p
		goto c
	}
	goto b
	goto b
}
func Fn24143(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn24173(m *base.Module, l0 int32) int32 {
	var b, a int32
	if 128 <= l0 {
		goto c
	}
	if 33 <= uint32(l0) {
		a = 0
		goto a
	}
	a = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(l0)) % 64)))
a:
	return a & 1
c:
	b = 1
	if l0 <= 8191 {
		goto d
	}
	switch l0 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		a = b
		goto a
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto b
	default:
	}
	if base.B2i32(l0 == 12288)|base.B2i32(l0 == 65279) != 0 {
		a = b
		goto a
	}
b:
	a = 0
	goto a
d:
	if base.B2i32(l0 == 160)|base.B2i32(l0 == 5760) != 0 {
		a = b
		goto a
	}
	if l0 != 6158 {
		goto b
	}
	a = b
	goto a
}
func Fn24205(m *base.Module, l0 int32, l1 int32) int64 {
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
func Fn24252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn24275(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, c, d, i, q, f, r, s, t, u, v, j, k, l, g int32
	var w, n, x, y, h, o, z, A, B int32
	_ = r
	e = 0
	p = m.G0
	c = p - 112
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	d = c + 56
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d))) = c + 65
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = i
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(i)
	f = c + 4
	m.StepsLeft = b - 1
	r = Fn24270(m, f, l1, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24267(m, f, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24084(m, l0, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21834(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < j {
		goto c
	}
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if z != 0 {
		goto e
	}
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	k = j
	l = 0
	g = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(w+g)))
	if n != 0 {
		goto g
	}
	h = k
h:
	o = l + 1
	if o < h {
		k = h
		l = o
		g = g + 4
		goto f
	}
	goto d
g:
	m.StepsLeft = b - 1
	Fn23074(m, n)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = y
	goto h
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn21884(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, g, l, n, o, p, q, f, h, r, i, s, t, u, v int32
	var w, x, d, e, j, y, z, A, B, C, D int32
	_, _, _, _ = o, t, w, C
	k = m.G0
	c = k - 272
	m.G0 = c
	m.StepsLeft = b - 1
	g = Fn21989(m, c+4, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn24314(m, c+208, g, l2, l5)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn21984(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+216))
	f = int32(*(*int16)(unsafe.Add(a, uint32(c)+212)))
	if f < 0 {
		goto c
	}
	h = f >> 5
d:
	if h != 1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if f&2 != 0 {
		goto f
	}
	i = r
g:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	switch s - 48 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
e:
	d = c + 208
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677816
	e = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(e)
	if e&2 != 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	if e < 0 {
		goto k
	}
l:
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(B)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
a:
	m.StepsLeft = b - 1
	C = Fn23021(m, c+208)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.G0 = c + 272
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
c:
	h = q
	goto d
i:
	if l4 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	w = Fn23015(m, l0, l4+640)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
h:
	m.StepsLeft = b - 1
	t = Fn23015(m, l0, l3+640)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
f:
	i = c + 214
	goto g
m:
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677816
	goto a
j:
	if l0 == d {
		goto a
	}
	j = e >> 5 << 1
	if j == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+6, c+214, j)
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	goto l
}
func Fn24525(m *base.Module, l0 int32) {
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
	Fn21834(m, c+228)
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
	A = Fn23021(m, c+112)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn24521(m, c+56)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn24522(m, c+8)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23074(m, c)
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
	Fn23074(m, p)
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
	Fn21884(m, y)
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
	Fn21884(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn23155(m, 0, u, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = 57584864
	w = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < w {
		d = n
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l2<<2)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	p = Fn24540(m, e, l1, o, l3, c+12)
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
	g = int32(*(*uint8)(unsafe.Add(b, _consts[170])))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(g == 0)|base.B2i32(g != q) != 0 {
		k = g
		l = q
		goto c
	}
	h = 8580513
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
	A = Fn24540(m, e, 8580512, o, l3, c+12)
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
	s = 57584864
	goto i
j:
	m.StepsLeft = a - 1
	Fn23138(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn24618(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 25677816
	h = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if h == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	e = Fn23270(m, h)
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
	G = Fn26273(m, s, r, i<<1)
	a = m.M
	c = m.StepsLeft
	f = base.B2i32(base.B2i32(G == 0) != 0)
a:
	m.StepsLeft = c - 1
	H = Fn23021(m, b)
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
func Fn24827(m *base.Module, l0 int32, l1 int32) int32 {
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
					o = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>10)&4194302)+uint32(_consts[171]))))
					p = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>4)&126+o<<1))))
					c = l1&31 + p<<2
				}
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(g+c<<2)))
	return q
}
func Fn25098(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677816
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677816
	g = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if g == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	d = Fn23270(m, g)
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
	D = Fn23003(m, l0, i+4, 0)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677816
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	A = Fn23021(m, l0)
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
func Fn25125(m *base.Module, l0 int32) int32 {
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
	k = Fn21882(m, 24)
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
	e = Fn23369(m, k, 14264, 0, i, c+12)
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
	Fn23378(m, e, l, c+12)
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
func Fn25206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	t = Fn25203(m, l0, h, n, i, l, l4)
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
func Fn25219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 57603888
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 0
	m.StepsLeft = c - 1
	Fn25217(m, l0, d, h, a+8, a+4)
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
func Fn25241(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, f, b, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v int32
	var w, e int64
	m.StepsLeft = c - 1
	d = Fn21882(m, 136)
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
	b = Fn24706(m, d, l0)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 57604120
	if l0 != b {
		goto d
	}
e:
	goto c
d:
	m.StepsLeft = c - 1
	Fn23773(m, b, l0)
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
func Fn25266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, e, f, g, n, o, h, p, q, i, r, c, s, j, t int32
	var u, v, w, k, x, y, z, A, B, C, D, E, F, G int32
	_, _, _, _ = y, A, D, F
	l = m.G0
	d = l - 144
	m.G0 = d
	e = l0 + l1<<6
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if f&1 != 0 {
		goto c
	}
	g = f & 30
d:
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(g)
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n <= 0 {
		goto e
	}
f:
	m.G0 = d + 144
	m.StepsLeft = b
	return
c:
	g = 2
	goto d
e:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	h = Fn23013(m, d+80, o, -1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	m.StepsLeft = b - 1
	i = Fn22786(m, q, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
b:
	m.StepsLeft = b - 1
	F = Fn23021(m, h)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 57605496
	c = d + 16
	s = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	j = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if j == 0 {
		goto h
	}
	u = 136
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
i:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	k = Fn22786(m, w, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn23004(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	goto i
j:
	m.StepsLeft = b - 1
	y = Fn23028(m, e, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25677816
	m.StepsLeft = b - 1
	h = Fn26044(m, l4, 57585224, 57562016, k)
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
	J = Fn23021(m, c+80)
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 57606676
	d = c + 16
	v = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677816
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn23270(m, i)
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
	A = Fn23021(m, d)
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
func Fn25386(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, j, k, d, l, n, o, e, p, f, q, r, g, s, t, u int32
	var b, v, w, h int32
	_ = k
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < i {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[172]))
	if j == 2 {
		goto b
	}
	k = 75680520
	d = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if l == d {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, _consts[172]))
	if o == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, _consts[172]))
	if p != 1 {
		f = d
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = c
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < s {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[175]))
	u = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = c - 1
	b = Fn21882(m, 124)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	if b != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto a
b:
	g = *(*int32)(unsafe.Add(a, _consts[173]))
	if g <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.StepsLeft = c
	return 0
j:
	if f == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn25387(m, 0, l0)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[173])) = r
	*(*int32)(unsafe.Add(a, _consts[172])) = 2
	goto d
f:
	m.StepsLeft = c - 1
	Fn22549(m, 28, 14844)
	a = m.M
	c = m.StepsLeft
	n = 1
	*(*uint8)(unsafe.Add(a, _consts[174])) = uint8(n)
	goto g
c:
	goto j
h:
	e = 1
	*(*int32)(unsafe.Add(a, _consts[172])) = e
	f = e
	goto c
e:
	m.StepsLeft = c
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25697720
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25677816
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 57607440
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	m.StepsLeft = c
	return b
}
func Fn25402(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn21882(m, 16)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 57607580
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l < k {
		goto g
	}
	d = l >> 5
h:
	m.StepsLeft = b - 1
	f = Fn21882(m, d<<1+2)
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
func Fn25468(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, k, l, e, n, o, p, q, r, s, t, u, v, w, c int32
	var h, x, i, f, g, y, z, A, B, C, D, E int32
	_, _, _, _ = v, z, B, D
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57608496
	d = *(*int32)(unsafe.Add(b, uint32(l0)+356))
	if d != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if e != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+212))
	m.StepsLeft = a - 1
	Fn22781(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+216))
	m.StepsLeft = a - 1
	Fn22781(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn21834(m, l0+404)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn25511(m, l0+368)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = l0 + 360
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if i != 0 {
		goto i
	}
b:
	m.StepsLeft = a - 1
	z = Fn23774(m, l0+288)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn23774(m, l0+220)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn21984(m, l0+4)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return l0
c:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn22781(m, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	goto h
i:
	f = i
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn23074(m, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g != 0 {
		f = g
		goto j
	}
	goto b
	goto b
}
func Fn25728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn25728(m, l0, i, u, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn25728(m, l0, i, H-G, c)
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
	Fn25728(m, l0, k, y, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn25728(m, l0, k, P-O, c)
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
func Fn25823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	E = Fn23002(m, l1, d+14, 0, 1)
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
func Fn25824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = Fn22936(m, l1)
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
	o = Fn25827(m, R, h)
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
	T = Fn22900(m, l1, h)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn26053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn26138(m *base.Module, l0 int32) int32 {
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
	d = Fn26226(m, l0)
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
func Fn26191(m *base.Module, l0 float32) float32 {
	a := m.M
	var c int32
	var d, e, f float32
	var k, l, g, h, i, b, n, o float64
	var j, p int64
	c = int32(uint32(base.I32_reinterpret_f32(l0))>>20) & 2047
	if uint32(c) < 1067 {
		goto a
	}
	if base.F32_eq(l0, math.Float32frombits(uint32(0xff800000))) != 0 {
		f = float32(0)
		goto b
	}
	if 2040 <= uint32(c) {
		goto c
	}
	if base.F32_gt(l0, float32(88.72283)) != 0 {
		goto d
	}
	if base.F32_lt(l0, float32(-103.97208)) == 0 {
		goto a
	}
	e = float32(2.524355e-29)
	return base.F32_mul(e, e)
b:
	return f
a:
	k = *(*float64)(unsafe.Add(a, _consts[177]))
	l = *(*float64)(unsafe.Add(a, _consts[178]))
	g = base.F64_mul(l, base.F64_promote_f32(l0))
	h = *(*float64)(unsafe.Add(a, _consts[179]))
	i = base.F64_add(g, h)
	b = base.F64_sub(g, base.F64_sub(i, h))
	n = *(*float64)(unsafe.Add(a, _consts[180]))
	o = *(*float64)(unsafe.Add(a, _consts[181]))
	j = base.I64_reinterpret_f64(i)
	p = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(j)&31<<3)+uint32(_consts[182])))
	f = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(k, b), n), base.F64_mul(b, b)), base.F64_add(base.F64_mul(o, b), float64(1))), base.F64_reinterpret_i64(j<<47+p)))
	goto b
c:
	return base.F32_add(l0, l0)
d:
	d = float32(1.5845633e+29)
	return base.F32_mul(d, d)
}
func Fn26195(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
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
	Fn26313(m, d, l1, l2, 0, 4645181540655955968)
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
	F = Fn26306(m, h, f, C, C)
	a = m.M
	c = m.StepsLeft
	if F != 0 {
		m.StepsLeft = c - 1
		Fn26313(m, e, h, f, 0, 4645181540655955968)
		a = m.M
		c = m.StepsLeft
		I = *(*int64)(unsafe.Add(a, uint32(e)))
		J = *(*int64)(unsafe.Add(a, uint32(e)+8))
		m.StepsLeft = c - 1
		Fn26195(m, e+16, I, J, l3)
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
func Fn26207(m *base.Module, l0 float64) float64 {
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
			y = Fn26182(m, l0, j)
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
func Fn26294(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn26430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, l5)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 524550, f, f)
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
	Fn16184(m, 57, 524550, g, g)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, l5)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8735989)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8735989)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 786690, d, d)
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
	c = Fn18252(m, o, l1)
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
	t = Fn17310(m, 11378, l0, 8864678, c, l2, s, e, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn15221(m, c)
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
	q = Fn15221(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn26520(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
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
	j = Fn21882(m, 220)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 25677816
	m.StepsLeft = b - 1
	d = Fn25996(m, j, l0, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+144)) = uint16(o)
	p = 25677816
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = p
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = 57616604
	m.StepsLeft = b - 1
	B = Fn23027(m, d+76, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn23027(m, d+140, g)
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
	G = Fn23021(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn23021(m, c)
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
	x = Fn23270(m, h)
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
func Fn26548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, k, l, n, o, f, p, q, r, d, g, s, t, h int32
	var u, i, v, w, x, y int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn4266(m, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if n == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	p = Fn9652(m, l, f, 8882378, c)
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
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	g = d - 32
	m.StepsLeft = b - 1
	Fn4266(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d-24)))
	if t == 0 {
		goto e
	}
	i = d - 28
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[20])) = v
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < w {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d-l2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = l0 + 16
	goto d
e:
	h = 0
	m.StepsLeft = b - 1
	Fn12111(m, h, 8549356, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn4274(m, g, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
