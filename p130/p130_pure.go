package p130

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p124"
	"math"
	"unsafe"
)

func Fn106(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, i, j, k, l, n, d, o, f, p, q, r, s, g int32
	var t, u, v, w, x, y int32
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	j = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	m.StepsLeft = b - 1
	l = Fn9648(m, i, 8389552, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e-8)))
	f = 0
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(base.B2i32(o != f))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q == f {
		goto d
	}
	g = c + 8
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn97(m, g, d+16, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	w = Fn118(m, l1, v, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn12033(m, c+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(k)
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(j)
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn97(m, l1, d+16, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto f
}
func Fn210(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, n, o, p, b, g, q, e, r, h, s, t, i, u, v, f int32
	var j, w, k, l, x, y, z int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = o + p<<5
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if g&65280 != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if h&65280 != 0 {
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = 1
	j = u + i&(v-f)<<2
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	l = k + f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == l {
		goto e
	}
f:
	m.StepsLeft = c
	return
a:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	goto b
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
	goto d
e:
	m.StepsLeft = c - 1
	Fn205(m, l0)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto f
	}
	m.StepsLeft = c
	return
}
func Fn235(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, r, i, j, k, e, l, f, n, o, p, g, s, h, t int32
	var q, u, v, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c < d {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = k - c
	if e < c-d {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn156(m, k)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = e << 4
	if h != 0 {
		goto g
	}
h:
	q = d << 4
	if q != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn9523(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = r << 4
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, j, j+c<<4, i)
	goto a
f:
	l = 4
	f = e << (uint(l) % 32)
	n = d << (uint(l) % 32)
	if n != 0 {
		goto k
	}
l:
	if f == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, p, p+c<<4, f)
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, o+f, o, n)
	goto l
b:
	m.StepsLeft = b
	return
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, g, t+c<<4, h)
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, g+h, u, q)
	goto j
}
func Fn316(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, o, e, p, q, r, s, f, g, t, c, u, v int32
	var w, x, h, y, i, z, j, A, B, C, D, E, F, G, H, I int32
	var J int32
	_, _, _ = C, F, I
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(o-8)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	r = Fn11437(m, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = g
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g+t<<5) <= uint32(c) {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if u != 0 {
		goto e
	}
f:
	c = c + 32
	goto d
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	v = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	if x != 0 {
		goto g
	}
h:
	i = c + 16
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+25))))
	if z != 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	C = Fn11482(m, B, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	F = Fn11482(m, E, i)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	I = Fn11482(m, H, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y + 1
	goto h
i:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A + 1
	goto j
}
func Fn353(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, c, u, j, v, e, k, l, w, x, d, f, g, y int32
	var n, h, i, z, o, A, p, B, C, q, D, E, F int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(t-8)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	j = Fn156(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = 0
	if k < e {
		goto c
	}
	l = k
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = j + e<<4 - 16
	f = l
	g = x
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	q = Fn231(m, j, B, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	l = e
	goto d
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	n = 4
	h = y + g&(w-1)<<(uint(n)%32)
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = o
	*(*int32)(unsafe.Add(a, uint32(d+n))) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if o&65280 != 0 {
		goto h
	}
i:
	p = 1
	d = d - 16
	f = f - p
	g = g + p
	goto e
h:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
	goto i
g:
	m.StepsLeft = b - 1
	E = Fn463(m, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	m.StepsLeft = b
	return
}
func Fn615(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, c, f, g, v, w, x, h, y, z, i, j, A, B, C int32
	var k, D, E, l, n, F, G, H, o, I, J, p, q, K, L, N int32
	var r, O, P, s, t, Q, R, S, u, T, U, V, W, X int32
	var Y, Z, aa int64
	_ = W
	if l0 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if e == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(d) < 3 {
		goto b
	}
	c = e + 16
	f = c
	g = 8871761
	v = 3
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if w == x {
		goto e
	}
	z = w - x
f:
	if z == 0 {
		goto g
	}
	if uint32(d) < 8 {
		goto h
	}
i:
	Z = *(*int64)(unsafe.Add(b, uint32(c)))
	if Z == 6075436514988478286 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(c)))
	if aa == 5572450614628142926 {
		goto a
	}
	if 11 <= uint32(d) {
		goto j
	}
	if uint32(d) < 9 {
		goto c
	}
k:
	l = c
	n = 8909761
	F = 9
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if G == H {
		goto m
	}
	J = G - H
n:
	if J == 0 {
		goto a
	}
	p = c
	q = 8879111
	K = 9
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if L == N {
		goto p
	}
	P = L - N
q:
	if P != 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	V = *(*int32)(unsafe.Add(b, _consts[2]))
	m.StepsLeft = a - 1
	W = Fn10155(m, V, e+16, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto r
	}
	goto a
c:
	s = c
	t = 8879128
	Q = 7
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if R == S {
		goto t
	}
	U = R - S
u:
	if U == 0 {
		goto a
	}
	goto b
h:
	if d != 7 {
		goto b
	}
	goto c
e:
	h = 1
	y = v - h
	if y != 0 {
		f = f + h
		g = g + h
		v = y
		goto d
	}
	z = 0
	goto f
g:
	if uint32(d) < 8 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(c)))
	if Y == 5211884406978007621 {
		goto i
	}
	goto a
j:
	i = c
	j = 8906555
	A = 11
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if B == C {
		goto w
	}
	E = B - C
x:
	if E != 0 {
		goto k
	}
	goto a
w:
	k = 1
	D = A - k
	if D != 0 {
		i = i + k
		j = j + k
		A = D
		goto v
	}
	E = 0
	goto x
m:
	o = 1
	I = F - o
	if I != 0 {
		l = l + o
		n = n + o
		F = I
		goto l
	}
	J = 0
	goto n
p:
	r = 1
	O = K - r
	if O != 0 {
		p = p + r
		q = q + r
		K = O
		goto o
	}
	P = 0
	goto q
t:
	u = 1
	T = Q - u
	if T != 0 {
		s = s + u
		t = t + u
		Q = T
		goto s
	}
	U = 0
	goto u
r:
	m.StepsLeft = a
	return
}
func Fn631(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, E, c, u, l, v, w, x, j, y, n, F, f, G, z, H int32
	var o, I, J, g, K, L, d, A, B, N, e, p, O, P, q, Q int32
	var R, S, T, U, V, W, C, k, r, X, h, Y, D, Z, s, aa int32
	var ab, i int32
	var ac float64
	t = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = t
	u = l0
	l = t
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	v = Fn26274(m, u, 32)
	b = m.M
	a = m.StepsLeft
	if v != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	x = 9061882
	j = c + 12
	if l0 != 0 {
		n = l0
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(j)))
	if y != 0 {
		n = y
		goto e
	}
	g = 0
b:
	if g != 0 {
		goto h
	}
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	w = 1
	u = v + w
	l = l + w
	goto f
e:
	m.StepsLeft = a - 1
	F = Fn26290(m, n, x)
	b = m.M
	a = m.StepsLeft
	f = F + n
	G = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if G == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	H = Fn26278(m, f, x)
	b = m.M
	a = m.StepsLeft
	o = H + f
	I = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if I != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
	g = f
	goto b
j:
	z = 0
	*(*int32)(unsafe.Add(b, uint32(j))) = z
	g = z
	goto b
k:
	J = 0
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(J)
	*(*int32)(unsafe.Add(b, uint32(j))) = o + 1
	g = f
	goto b
h:
	m.StepsLeft = a - 1
	K = Fn11437(m, l+1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = K
	d = g
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 61
	m.StepsLeft = a - 1
	B = Fn26275(m, d, A)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if N == A {
		goto m
	}
	e = 0
n:
	if e != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn9678(m, l1, d)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	C = 9061882
	k = c + 12
	r = *(*int32)(unsafe.Add(b, uint32(k)))
	if r != 0 {
		goto p
	}
	i = 0
d:
	if i != 0 {
		d = i
		goto l
	}
	goto i
a:
	m.StepsLeft = a
	return
m:
	e = B
	goto n
o:
	p = e + 1
	O = int32(*(*int8)(unsafe.Add(b, uint32(e)+1)))
	if 57 < O {
		goto q
	}
	m.StepsLeft = a - 1
	P = Fn26283(m, p)
	b = m.M
	a = m.StepsLeft
	q = 0
	m.StepsLeft = a - 1
	Q = Fn11846(m, p, P, c+8, c, q, q, q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	switch Q - 4 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
q:
	m.StepsLeft = a - 1
	Fn9665(m, l1, d, e-d, p)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
s:
	ac = *(*float64)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn9663(m, l1, d, e-d, ac)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
r:
	S = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn9660(m, l1, d, e-d, S)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
p:
	m.StepsLeft = a - 1
	X = Fn26290(m, r, C)
	b = m.M
	a = m.StepsLeft
	h = X + r
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if Y == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Z = Fn26278(m, h, C)
	b = m.M
	a = m.StepsLeft
	s = Z + h
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aa != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(k))) = 0
	i = h
	goto d
t:
	D = 0
	*(*int32)(unsafe.Add(b, uint32(k))) = D
	i = D
	goto d
u:
	ab = 0
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(ab)
	*(*int32)(unsafe.Add(b, uint32(k))) = s + 1
	i = h
	goto d
}
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, j, d, k, l, n, o, p, q, c, r, s, t, u, f, v int32
	var w, x, y, z, A, B, C, D, E, e, g int32
	var i, F int64
	_, _, _ = w, y, D
	h = 0
	j = m.G0
	d = j - 32
	m.G0 = d
	k = *(*int32)(unsafe.Add(b, uint32(l4)))
	switch k - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	m.StepsLeft = a - 1
	r = Fn601(m, l2, c+28)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 0 {
		goto f
	}
	f = c + 8
	i = int64(*(*int32)(unsafe.Add(b, uint32(c)+28)))
	m.StepsLeft = a - 1
	Fn602(m, f, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn650(m, l2, i, 0, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn657(m, f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(b, uint32(l2)+128)))
	if A == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	D = Fn11483(m, C, c+8)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = h
b:
	m.G0 = c + 32
	g = e
c:
	m.G0 = d + 32
	m.StepsLeft = a
	return g
e:
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = 0
	m.StepsLeft = a - 1
	o = Fn626(m, d, l1, l2, l3, d+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = o
	goto c
d:
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = 0
	m.StepsLeft = a - 1
	l = Fn623(m, l1, l2, l3, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		g = l
		goto c
	}
a:
	m.StepsLeft = a
	return 0
f:
	t = int32(*(*uint16)(unsafe.Add(b, uint32(l2)+128)))
	if t == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn9675(m, l3, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = -1
	goto b
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	e = -1
	goto b
g:
	B = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = B
	F = *(*int64)(unsafe.Add(b, uint32(c)+8))
	*(*int64)(unsafe.Add(b, uint32(l1))) = F
	e = h
	goto b
}
func Fn665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, d, n, f, o, p, q, r, s, t, u, v, w int32
	var g, x, h, y, z, A, B, e int32
	var i, C int64
	_ = u
	j = m.G0
	c = j - 32
	m.G0 = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	k = Fn601(m, l2, c+12)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != -1 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+166)))
	if n != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
e:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if r == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	u = Fn11483(m, t, c+16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
b:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if A == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9675(m, l3, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	e = -1
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if w == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn12032(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	f = c + 16
	m.StepsLeft = b - 1
	Fn602(m, f, base.I64_extend_i32_s(d))
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn664(m, l2, d, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 0 {
		goto i
	}
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	C = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
	e = 0
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
}
func Fn672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, e, l, n, f, o, p, q, r, g, s, h, t int32
	var u, v, w, x, y, z, A, B, d int32
	var C int64
	_ = A
	i = m.G0
	c = i - 32
	m.G0 = c
	m.StepsLeft = b - 1
	j = Fn601(m, l2, c+12)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if 0 <= j {
		goto d
	}
e:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if l == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn9675(m, l3, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
g:
	f = c + 16
	m.StepsLeft = b - 1
	Fn602(m, f, base.I64_extend_i32_u(int32(uint32(e)>>1)))
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn671(m, l2, f, base.I64_extend_i32_u(e))
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto h
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if x == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	A = Fn11483(m, z, c+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
j:
	d = 0
	goto b
a:
	m.StepsLeft = b
	return 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e&-2147483647 == 0 {
		goto g
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	d = -1
	goto b
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if r == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn12032(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if v == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn9675(m, l3, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = -1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	d = -1
	goto b
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	C = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
	goto j
}
func Fn1432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, v, j, w, k, d, x, y, l, n, z, o, e, A, p int32
	var q, B, C, D, r, E, F, f, g, h, i, s, G, t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != 3 {
		goto d
	}
	d = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	l = 1
	m.StepsLeft = a - 1
	n = Fn9628(m, d, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 0 {
		o = n
		goto b
	}
	f = d
	g = 4
	h = 9
	i = l
c:
	s = 0
	m.StepsLeft = a - 1
	Fn9611(m, h, i, s, g, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = s
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return t
d:
	j = 3
	m.StepsLeft = a - 1
	Fn9610(m, j, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		k = 0
		f = k
		g = k
		h = 1
		i = 0
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if A == 4 {
		goto g
	}
	q = 2
	m.StepsLeft = a - 1
	B = Fn9635(m, e, c+12, q)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	r = D
i:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0 + 80
	m.StepsLeft = a - 1
	E = Fn1418(m, l2, l3, l4, 8419159, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = E
	goto f
e:
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	o = y
	goto b
g:
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	r = p
	goto i
h:
	f = e
	g = 0
	h = 9
	i = q
	goto c
}
func Fn1482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, y, c, i, j, z, f, A, B, k, l, C, n, g, D, E int32
	var o, F, G, p, q, r, s, t, u, v, w, H, d, I, J, K int32
	var x, L, h int32
	_ = J
	e = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto e
	}
	f = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if A == 6 {
		goto f
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn9628(m, f, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto c
	}
	p = f
	q = k
	r = 4
g:
	s = p
	t = 9
	u = r
	v = q
h:
	w = 0
	m.StepsLeft = a - 1
	Fn9611(m, t, v, w, u, s)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = w
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a - 1
	d = Fn1402(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn1410(m, d, n)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if x <= 0 {
		h = d
		goto d
	}
	m.StepsLeft = a - 1
	Fn1406(m, d, x)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(d)+20)) = 16
	h = d
	goto d
e:
	j = 1
	m.StepsLeft = a - 1
	Fn9610(m, j, 2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		s = 0
		t = j
		u = e
		v = e
		goto h
	}
a:
	m.StepsLeft = a
	return 0
c:
	if i == 1 {
		goto b
	}
	g = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if D == 4 {
		goto i
	}
	o = 2
	m.StepsLeft = a - 1
	F = Fn9635(m, g, c+12, o)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	p = g
	q = o
	r = 0
	goto g
f:
	B = *(*int32)(unsafe.Add(b, uint32(f)))
	n = B
	goto c
i:
	E = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = E
	goto b
}
func Fn1545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, x, c, f, j, y, g, z, A, k, l, B, n, h, C, D int32
	var o, E, F, p, q, r, s, t, u, v, w, G, d, H, I, J int32
	var K, L, i int32
	_ = I
	e = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	if uint32(f-3) <= 4294967293 {
		goto e
	}
	g = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn9628(m, g, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto c
	}
	p = g
	q = k
	r = 4
g:
	s = p
	t = 9
	u = r
	v = q
h:
	w = 0
	m.StepsLeft = a - 1
	Fn9611(m, t, v, w, u, s)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = w
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
b:
	m.StepsLeft = a - 1
	d = Fn1402(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn1410(m, d, n)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f != 2 {
		i = d
		goto d
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1406(m, d, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(d)+20)) = 16
	i = d
	goto d
e:
	j = 1
	m.StepsLeft = a - 1
	Fn9610(m, j, 2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		s = 0
		t = j
		u = e
		v = e
		goto h
	}
a:
	m.StepsLeft = a
	return 0
c:
	if f == 1 {
		goto b
	}
	h = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C == 4 {
		goto i
	}
	o = 2
	m.StepsLeft = a - 1
	E = Fn9635(m, h, c+12, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	p = h
	q = o
	r = 0
	goto g
f:
	A = *(*int32)(unsafe.Add(b, uint32(g)))
	n = A
	goto c
i:
	D = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = D
	goto b
}
func Fn1607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, s, k, e, t, u, l, n, v, o, w, p, q, r, x, f int32
	var g, h, i, y, d, c, z, A, B, C, D int32
	_ = A
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j&-2 != 2 {
		goto e
	}
	e = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto f
	}
	l = 1
	m.StepsLeft = a - 1
	n = Fn9628(m, e, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n != 0 {
		o = n
		goto c
	}
	f = l
	g = 4
	h = e
	i = 9
d:
	m.StepsLeft = a - 1
	Fn9611(m, i, f, 0, g, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn1402(m, l2, 8867249, 6)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn1410(m, c, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1415(m, c, l0 - -64)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
h:
	m.StepsLeft = a
	return c
i:
	d = base.B2i32(r != 0)
	goto b
j:
	d = 0
	goto b
e:
	m.StepsLeft = a - 1
	Fn9610(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = 0
		f = k
		g = k
		h = 0
		i = 1
		goto d
	}
a:
	m.StepsLeft = a
	return 0
c:
	if j == 2 {
		d = 0
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch w - 2 {
	case 0:
		goto j
	case 1:
		d = 1
		goto b
	default:
	}
	p = 3
	q = l0 + 80
	m.StepsLeft = a - 1
	r = Fn9632(m, q, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if r != 2 {
		goto i
	}
	f = p
	g = 2
	h = q
	i = 9
	goto d
f:
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	o = u
	goto c
g:
	m.StepsLeft = a - 1
	Fn1403(m, c, 8868385, 10)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 17
	goto h
}
func Fn1752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, g, e, r, j, s, k, f, t, d, h, l, n, u, v int32
	var w, o, p, i int32
	q = m.G0
	c = q - 160
	m.G0 = c
	m.StepsLeft = a - 1
	g = Fn1753(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	e = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if e == 0 {
		i = g
	} else {
		r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
		if uint32(r) < 2 {
			i = g
		} else {
			j = *(*int32)(unsafe.Add(b, uint32(e)+72))
			if l0 == j {
				s = *(*int32)(unsafe.Add(b, uint32(e)+76))
				k = s
			} else {
				k = j
			}
			f = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if f != 152 {
					*(*int32)(unsafe.Add(b, uint32(f+c))) = 268435455
					f = f + 4
					continue
				}
				break
				break
			}
			m.StepsLeft = a - 1
			t = Fn1753(m, k, l1, l2, l3, c)
			b = m.M
			a = m.StepsLeft
			d = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if d != 152 {
					h = *(*int32)(unsafe.Add(b, uint32(d+c)))
					if h != 268435455 {
						l = l4 + d
						n = *(*int32)(unsafe.Add(b, uint32(l)))
						u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
						v = *(*int32)(unsafe.Add(b, uint32(l0)))
						w = int32(*(*uint8)(unsafe.Add(b, uint32(v+h&31))))
						o = u*(int32(1)<<(uint(w)%32)&134217726)<<5 + h
						if uint32(n) < uint32(o) {
							p = n
						} else {
							p = o
						}
						*(*int32)(unsafe.Add(b, uint32(l))) = p
					} else {
					}
					d = d + 4
					continue
				}
				break
				break
			}
			i = t | g
		}
	}
	m.G0 = c + 160
	m.StepsLeft = a
	return i
}
func Fn1776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, s, c, d, i, e, t, j, u, v, k, w, x, y, l, z int32
	var n, A, B, o, C, f, D, p, E, F, q, g, G, H, r int32
	h = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d == h {
		goto d
	}
	i = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = i
	m.StepsLeft = a - 1
	e = Fn9563(m, 524288)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	u = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[3])))
	if u == 2 {
		goto e
	}
	k = 1
f:
	if k == 0 {
		f = h
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(c))) = 524288
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	x = Fn1711(m, w, 2, c+8, c+12, c, c+4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto h
	}
	o = 0
	m.StepsLeft = a - 1
	Fn9110(m, o, 2, 8601300, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	f = -1
g:
	m.StepsLeft = a - 1
	Fn9523(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l1 == 0 {
		g = f
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+116))
	if p == 0 {
		g = f
		goto c
	}
	m.StepsLeft = a - 1
	E = Fn9425(m, p, 3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+116)) = 0
	if E != 0 {
		goto j
	}
	q = f
k:
	g = q
c:
	m.StepsLeft = a - 1
	Fn1766(m, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9523(m, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	r = g
l:
	m.G0 = c + 16
	m.StepsLeft = a
	return r
d:
	r = -1
	goto l
a:
	m.StepsLeft = a
	return 0
e:
	v = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[4])))
	k = v
	goto f
h:
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l == e {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+116))
	n = l - e
	m.StepsLeft = a - 1
	A = Fn9435(m, z, e, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == n {
		goto b
	}
	goto i
j:
	q = -1
	goto k
}
func Fn1803(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, c, K, L, d, N, O, P, Q, R, S, T, U, t, u int32
	var V, W, X, v, w, x, y, g, z, A, h, i, j, e, B, k int32
	var l, C, Y, D, Z, E, n, F, G, o, p, q, f, H, r, s int32
	var aa, ab int64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if I != 8 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J != 8 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+96))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+96))
	if L == O {
		goto e
	}
a:
	m.StepsLeft = b - 1
	P = Fn11796(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b
	return P
e:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c-24))))
	if R == 1 {
		goto f
	}
g:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn12108(m, T, 8481138, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.StepsLeft = b
		return 1
	}
b:
	m.StepsLeft = b
	return 0
h:
	t = 20
	u = *(*int32)(unsafe.Add(a, uint32(c-t)))
	V = *(*int32)(unsafe.Add(a, uint32(d-t)))
	if u != V {
		goto i
	}
	switch u - 2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	v = 16
	aa = *(*int64)(unsafe.Add(a, uint32(c-v)))
	ab = *(*int64)(unsafe.Add(a, uint32(d-v)))
	m.StepsLeft = b
	return base.B2i32(aa != ab)
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if S != 0 {
		goto h
	}
	goto g
i:
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn12108(m, W, 8481079, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = b
	return 1
k:
	C = 16
	Y = *(*int32)(unsafe.Add(a, uint32(c-C)))
	D = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d-C)))
	E = *(*int32)(unsafe.Add(a, uint32(Z)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(n == 0)|base.B2i32(n != F) != 0 {
		r = n
		s = F
		goto c
	}
	G = 1
	o = D + G
	p = E + G
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if f == 0 {
		r = f
		s = q
		goto c
	}
	H = 1
	if f == q {
		o = o + H
		p = p + H
		goto l
	}
	r = f
	s = q
c:
	m.StepsLeft = b
	return base.B2i32(r-s != 0)
j:
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(c-w)))
	y = *(*int32)(unsafe.Add(a, uint32(d-w)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(g == 0)|base.B2i32(g != z) != 0 {
		k = g
		l = z
		goto d
	}
	A = 1
	h = x + A
	i = y + A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if e == 0 {
		k = e
		l = j
		goto d
	}
	B = 1
	if e == j {
		h = h + B
		i = i + B
		goto m
	}
	k = e
	l = j
d:
	m.StepsLeft = b
	return base.B2i32(k-l != 0)
}
func Fn1886(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, w, c, x, l, y, j, z, A, n, o, B, p, d, C, q int32
	var r, D, E, k, s, F, t, G, e, f, g, h, H, u, v, I int32
	var J, K, L int32
	i = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != 2 {
		goto d
	}
	j = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn9628(m, j, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		p = o
		goto c
	}
	e = j
	f = n
	g = 4
	h = 9
b:
	m.StepsLeft = a - 1
	Fn9611(m, h, f, 0, g, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	u = *(*int32)(unsafe.Add(b, _consts[7]))
	if u != 0 {
		goto h
	}
	v = 10714388
i:
	m.StepsLeft = a - 1
	I = Fn2045(m, p+16, t, c+12, v)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1885(m, l1, I, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
d:
	l = 2
	m.StepsLeft = a - 1
	Fn9610(m, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = i
		f = i
		g = i
		h = 1
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	d = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C != 6 {
		goto j
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)))
	k = E
k:
	s = 16
	F = *(*int32)(unsafe.Add(b, uint32(k)+12))
	t = k + s
	m.StepsLeft = a - 1
	G = Fn26283(m, t)
	b = m.M
	a = m.StepsLeft
	if F == G {
		goto g
	}
	e = d
	f = 2
	g = s
	h = 9
	goto b
e:
	A = *(*int32)(unsafe.Add(b, uint32(j)))
	p = A
	goto c
j:
	q = 2
	m.StepsLeft = a - 1
	r = Fn9628(m, d, q)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if r != 0 {
		k = r
		goto k
	}
	e = d
	f = q
	g = 16
	h = 9
	goto b
h:
	v = u
	goto i
}
func Fn1936(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, c, i, j, k, g, l, n, o, d, p, q, r, s, t int32
	var u, e, v, w, x, y, z, A, B, C, D int32
	var E, F float64
	h = m.G0
	f = 16
	c = h - f
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if j == 8 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = b - 1
	l = Fn9649(m, i, g, 8882249, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if p == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d-20)))
	if s != 3 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	e = d - 16
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn9665(m, l1, 8746576, 12, v+104)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*float64)(unsafe.Add(a, uint32(x)+112))
	m.StepsLeft = b - 1
	Fn9663(m, l1, 8732664, 8, E)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*float64)(unsafe.Add(a, uint32(z)+120))
	m.StepsLeft = b - 1
	Fn9663(m, l1, 8732686, 9, F)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+128))
	m.StepsLeft = b - 1
	Fn9665(m, l1, 8477437, 8, C)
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
c:
	g = l0 + f
	goto d
a:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn1863(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1960(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, v, c, i, w, j, x, d, y, z, k, l, A, n, o, p int32
	var q, B, e, C, f, r, s, D, t, g, E, F, u, G, H, I int32
	h = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	i = 1
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if w != i {
		goto d
	}
	d = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn9628(m, d, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto b
	}
	n = 9
	o = d
	p = k
	q = 4
f:
	m.StepsLeft = a - 1
	Fn9611(m, n, p, 0, q, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	C = *(*int32)(unsafe.Add(b, uint32(e)+12))
	f = e + 16
	r = *(*int32)(unsafe.Add(b, _consts[7]))
	if r != 0 {
		goto g
	}
	s = 10714388
h:
	D = m.G0
	t = 16
	g = D - t
	m.G0 = g
	m.StepsLeft = a - 1
	E = Fn2053(m, g+12, f, s)
	b = m.M
	a = m.StepsLeft
	m.G0 = g + t
	if E == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(b, _consts[9]))
	if u != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	H = Fn9581(m, f, C)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	*(*int32)(unsafe.Add(b, _consts[9])) = H
	goto c
d:
	j = 1
	m.StepsLeft = a - 1
	Fn9610(m, j, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		n = i
		o = h
		p = h
		q = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	e = z
	goto b
g:
	s = r
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn9110(m, 0, 8, 8767353, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
j:
	m.StepsLeft = a - 1
	Fn9523(m, u)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[9])) = 0
	goto k
}
func Fn2444(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, f, d, g, n, o, p, c, h, i, j, q, r, s, t int32
	var e int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(f-68)))
	if d == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f-72))))
	if o == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9609(m)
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
e:
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8787467, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	p = m.G0
	c = p - 32
	m.G0 = c
	h = 7
	if d == 0 {
		e = h
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+93)))
	switch i - 109 {
	case 0, 9:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto g
	default:
	}
	if i == 186 {
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8767766
	j = 21
	m.StepsLeft = b - 1
	Fn13917(m, j, 8550154, c+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8964718
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 195486
	*(*int32)(unsafe.Add(a, uint32(c))) = 8691955
	m.StepsLeft = b - 1
	Fn13917(m, 21, 8838113, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = j
b:
	m.G0 = c + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b
	return
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if s != 0 {
		e = h
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+64))
	e = t
	goto b
}
func Fn2474(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, g, u, h, v, d, e, w, i, j, x, y, k, l, n int32
	var o, z, A, f, B, C, D, p, E, q, r, F, G, H, s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	g = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != g {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	j = 1
	m.StepsLeft = a - 1
	x = Fn9635(m, e, c+12, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	k = j
	l = 9
	n = e
g:
	o = 0
	m.StepsLeft = a - 1
	Fn9611(m, l, k, o, o, n)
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
	if 3 <= uint32(f) {
		goto h
	}
	C = *(*int32)(unsafe.Add(b, uint32(d-12)))
	if C != 0 {
		goto i
	}
j:
	p = 0
	m.StepsLeft = a - 1
	Fn12108(m, p, 8787467, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = A
	goto c
d:
	h = 1
	m.StepsLeft = a - 1
	Fn9610(m, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		k = 0
		l = g
		n = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
e:
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	f = i
	goto c
h:
	m.StepsLeft = a - 1
	Fn9618(m, 1, 8479116, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
k:
	q = *(*int32)(unsafe.Add(b, uint32(d-16)))
	if q == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	G = Fn14095(m, q, f)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto m
	}
	s = 3
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = s
	goto b
i:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(d-8))))
	if D != 0 {
		goto k
	}
	goto j
l:
	r = 0
	m.StepsLeft = a - 1
	Fn12108(m, r, 8787307, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
m:
	s = 2
	goto n
}
func Fn2551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, x, y, h, i, j, k, U, V, z, A, l, W, B, C, D int32
	var n, o, p, q, X, Y, E, F, r, Z, aa, ab, c, ac, G, d int32
	var ad, H, ae, af, I, s, ag, J, ah, ai, aj, ak, K, al, L, am int32
	var e, an, N, O, t, P, Q, ao, f, u, R, S, ap, T, aq, ar int32
	var v, as, g int32
	if l1 == 0 {
		g = -1
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if w == 3 {
		goto k
	}
	B = w
l:
	if B != 2 {
		goto d
	}
	C = l1 + 16
	D = 8605744
	if C == D {
		goto m
	}
	n = C
	o = D
	p = 2
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		goto o
	}
	q = 1
	X = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[10]))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[10]))))
	if E == F {
		n = n + q
		o = o + q
		p = p - q
		goto n
	}
	r = E - F
e:
	if r != 0 {
		goto d
	}
	c = 1
f:
	ac = m.G0
	G = 16
	d = ac - G
	m.G0 = d
	ad = 1
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(ad)
	m.StepsLeft = a - 1
	H = Fn11613(m, 8554202, 14, d+15)
	b = m.M
	a = m.StepsLeft
	ae = *(*int32)(unsafe.Add(b, _consts[11]))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(d)+15)))
	m.G0 = d + G
	if H != 0 {
		goto p
	}
	I = ae
q:
	if af != 0 {
		goto r
	}
	s = 0
s:
	if s == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(b, uint32(s)+12))
	J = 0
	if base.B2i32(ag == J)|base.B2i32(c == J) != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn9110(m, 8629044, 16, 9054570, 0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return g
d:
	Z = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	aa = Fn11620(m, l1, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	c = aa
	goto f
k:
	x = l1 + 16
	y = 8672745
	if x == y {
		goto t
	}
	h = x
	i = y
	j = 3
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		goto v
	}
	k = 1
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(V)+uint32(_consts[10]))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(U)+uint32(_consts[10]))))
	if z == A {
		h = h + k
		i = i + k
		j = j - k
		goto u
	}
	l = z - A
h:
	if l == 0 {
		c = 0
		goto f
	}
	W = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	B = W
	goto l
t:
	l = 0
	goto h
v:
	l = 0
	goto h
m:
	r = 0
	goto e
o:
	r = 0
	goto e
b:
	m.StepsLeft = a
	return 0
g:
	ai = base.B2i32(l5 != 16)
	if l5 != 16 {
		goto i
	}
	aj = int32(*(*uint8)(unsafe.Add(b, _consts[12])))
	ak = *(*int32)(unsafe.Add(b, _consts[13]))
	if ak != 0 {
		goto w
	}
	K = 0
x:
	al = *(*int32)(unsafe.Add(b, _consts[14]))
	if al != 0 {
		goto y
	}
	L = 0
z:
	if (aj|K|L)&8 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn9110(m, 8629044, 2, 8444174, 0)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
p:
	I = H
	goto q
r:
	s = I
	goto s
i:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = c
	e = 0
	an = *(*int32)(unsafe.Add(b, _consts[15]))
	*(*int32)(unsafe.Add(b, _consts[16])) = an
	if ai|base.B2i32(c == e) != 0 {
		g = e
		goto a
	}
	N = 23
	O = 0
	m.StepsLeft = a - 1
	t = Fn9170(m)
	b = m.M
	a = m.StepsLeft
	if t == O {
		v = O
		goto c
	}
	P = 0
	if P < t {
		goto A
	}
	Q = P
B:
	ao = *(*int32)(unsafe.Add(b, _consts[17]))
	f = Q
	u = ao
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 0
	S = base.B2i32(f != R)
	if f == R {
		v = S
		goto c
	}
	ap = *(*int32)(unsafe.Add(b, uint32(u)))
	T = *(*int32)(unsafe.Add(b, uint32(ap)))
	aq = *(*int32)(unsafe.Add(b, uint32(T)+12))
	if N == aq {
		goto D
	}
j:
	f = f - 1
	u = u + 4
	goto C
w:
	K = 16
	goto x
y:
	L = 32
	goto z
E:
	if v != 0 {
		g = e
		goto a
	}
	m.StepsLeft = a - 1
	Fn2546(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	g = e
	goto a
c:
	goto E
A:
	Q = t
	goto B
D:
	m.StepsLeft = a - 1
	ar = Fn26270(m, T+16, 8601175, N)
	b = m.M
	a = m.StepsLeft
	if ar == 0 {
		v = S
		goto c
	}
	goto j
	goto j
}
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, c, f, r, g, s, e, t, u, h, i, v, j, k, l int32
	var n, w, o, x, y, z, A, p, B, C, D, E, F int32
	d = 0
	q = m.G0
	c = q - 272
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+268)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+264)) = d
	f = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != f {
		goto d
	}
	e = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn9628(m, e, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		o = i
		goto b
	}
	j = e
	k = 9
	l = h
	n = 4
f:
	m.StepsLeft = a - 1
	Fn9611(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = c + 272
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, _consts[18])) = c
	m.StepsLeft = a - 1
	x = Fn2588(m, c+268, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto h
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+268))
	m.StepsLeft = a - 1
	p = Fn2639(m, A, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+264)) = p
	m.StepsLeft = a - 1
	C = Fn2647(m, p, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = C
c:
	m.StepsLeft = a - 1
	Fn2643(m, c+268)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2643(m, c+264)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, _consts[18])) = 0
	goto g
d:
	g = 1
	m.StepsLeft = a - 1
	Fn9610(m, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		j = d
		k = f
		l = d
		n = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	o = u
	goto b
h:
	m.StepsLeft = a - 1
	Fn9618(m, 1, 8792805, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2726(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, u, v, j, f, k, w, e, l, n, g, o, x, p, q, r int32
	var y, d, z, s, t, A, B, C, D, E, h, F, G, H, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+20)))
	if v != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	f = 0
	if j == f {
		e = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		e = f
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	e = w
c:
	if e == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, 4))
	if q == 0 {
		goto a
	}
	r = q
i:
	y = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = c - 1
	h = m.T0[E].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+20)))
	if H != 1 {
		i = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = h
e:
	m.StepsLeft = c
	return i
g:
	m.StepsLeft = c
	return 0
h:
	g = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if g == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(o != x)|base.B2i32(o == -1) != 0 {
		r = g
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p < 0 {
		goto b
	}
	i = p
	goto e
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = z - 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	t = d + 16
	if s == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if B&-1008 != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn11377(m, t)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	goto k
l:
	m.StepsLeft = c - 1
	Fn11805(m, t)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto f
	}
d:
	m.StepsLeft = c
	return 0
}
func Fn2949(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, d, r, s, k, e, l, t, u, v, f, w, x, n, g, y int32
	var z, A, c, B, C, D, o, h, p, i, j, E int32
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = k - 16
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	if l == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, uint32(l)))
	w = *(*int32)(unsafe.Add(b, uint32(e)+4))
	x = *(*int32)(unsafe.Add(b, uint32(w)+12))
	n = x + 8
	m.StepsLeft = a - 1
	g = Fn11434(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	m.StepsLeft = a - 1
	Fn2948(m, n, g, f, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(f)+12))
	c = A
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B != 1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn2948(m, n, g, c, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if D != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if o != 0 {
		c = o
		goto b
	}
d:
	h = c
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if p != 0 {
		c = p
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if f == i {
		goto h
	}
	if i != 0 {
		h = i
		goto g
	}
	j = 0
	m.StepsLeft = a - 1
	Fn12108(m, j, 9003651, j)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = j
	goto b
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
f:
	t = *(*int32)(unsafe.Add(b, uint32(k)+16))
	u = *(*int32)(unsafe.Add(b, uint32(t)+4))
	*(*int32)(unsafe.Add(b, uint32(d))) = u
	m.StepsLeft = a - 1
	Fn12108(m, 0, 8860010, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
h:
	c = 0
	goto b
}
func Fn2977(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, l, c, n, f, j, o, p, q, g, r, d, e, s, k int32
	var t, u, v int32
	h = 0
	if l0 == h {
		c = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		c = h
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	c = l
d:
	if c == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(f) <= 18 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn2683(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	g = Fn12451(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
c:
	m.StepsLeft = b - 1
	Fn3242(m, c, l1, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if o != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
f:
	if int32(1)<<(uint(f)%32)&412 != 0 {
		goto c
	}
	if f == 1 {
		goto j
	}
	if f == 18 {
		goto h
	}
	goto g
i:
	m.StepsLeft = b - 1
	d = Fn26283(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
k:
	base.MemoryCopy(m, k, g, d)
	goto l
}
func Fn3010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, i, j, u, k, g, v, l, n, w, o, x, c, y, z, A int32
	var d, B, e, C, p, D, E, F, G, q, H, h, r, I, s, J int32
	var K, f int32
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = t - 5
	if uint32(i) <= 13 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	k = base.B2i32(u == 0)
k:
	if k == 0 {
		goto l
	}
m:
	m.StepsLeft = a - 1
	Fn2683(m, 7, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	f = 0
d:
	m.StepsLeft = a
	return f
f:
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		e = c
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	z = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if y != z {
		e = c
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if A == 9 {
		goto g
	}
	d = l0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		e = c
		goto c
	}
	if d == l1 {
		goto g
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)+20))
	d = B
	goto n
i:
	j = 1
	if int32(base.Ui32(int32(16035))>>(uint(i)%32))&j != 0 {
		k = j
		goto k
	}
	goto j
l:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if g == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(g)+4))
	l = v - 5
	if uint32(l) <= 13 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(b, uint32(g)+32))
	o = base.B2i32(w == 0)
q:
	if o == 0 {
		goto f
	}
	goto m
o:
	n = 1
	if int32(base.Ui32(int32(16035))>>(uint(l)%32))&n != 0 {
		o = n
		goto q
	}
	goto p
a:
	m.StepsLeft = a
	return 0
r:
	if e == -1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	if p == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if p == D {
		goto h
	}
	m.StepsLeft = a - 1
	Fn2683(m, 4, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
c:
	goto r
g:
	e = -1
	goto c
s:
	m.StepsLeft = a - 1
	Fn2683(m, 3, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	if l3 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if F != 11 {
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if G != 0 {
		goto e
	}
	q = 0
	m.StepsLeft = a - 1
	Fn9110(m, q, 2, 8390776, q)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if r == 2 {
		goto t
	}
	s = 1
	switch h - 9 {
	case 0, 4:
		goto u
	case 1, 2, 3:
		f = s
		goto d
	default:
	}
	if base.B2i32(r == 1)|base.B2i32(h != 2) != 0 {
		f = s
		goto d
	}
	m.StepsLeft = a - 1
	Fn2683(m, 3, l2)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
t:
	switch h - 3 {
	case 0, 2:
		f = 1
		goto d
	default:
	}
	m.StepsLeft = a - 1
	Fn2683(m, 3, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = a - 1
	Fn2683(m, 3, l2)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3024(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ac, c, ad, ae, af, d, e, ag, z, f, g, A, B, C, h, D int32
	var E, i, j, F, G, H, k, I, J, K, L, N, l, n, o, p int32
	var ah, ai, O, P, q, aj, Q, R, S, r, s, t, u, ak, al, T int32
	var U, v, am, w, x, V, W, X, y, Y, Z, aa, ab int32
	ac = m.G0
	c = ac - 16
	m.G0 = c
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	ae = Fn9648(m, ad, 8864099, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	if ae != -1 {
		goto g
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a
	return
g:
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(b, uint32(e)+12))
	switch ag {
	case 0:
		goto b
	default:
	case 3:
		goto i
	}
a:
	aa = 0
j:
	if aa != 0 {
		goto k
	}
	ab = 2
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = ab
	goto h
c:
	aa = 1
	goto j
b:
	K = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if K == 3 {
		goto m
	}
	Q = K
n:
	if Q != 4 {
		goto a
	}
	R = d + 16
	S = 8699736
	if R == S {
		goto o
	}
	r = R
	s = S
	t = 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == 0 {
		goto q
	}
	u = 1
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[10]))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(ak)+uint32(_consts[10]))))
	if T == U {
		r = r + u
		s = s + u
		t = t - u
		goto p
	}
	v = T - U
d:
	if v != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if am != 3 {
		goto a
	}
	w = e + 16
	x = 8995219
	V = 3
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if W == X {
		goto s
	}
	Z = W - X
t:
	if Z == 0 {
		goto c
	}
	goto a
i:
	z = e + 16
	f = z
	g = 8995219
	A = 3
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == C {
		goto v
	}
	E = B - C
w:
	if E == 0 {
		goto b
	}
	i = z
	j = 8995047
	F = 3
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if G == H {
		goto y
	}
	J = G - H
z:
	if J != 0 {
		goto a
	}
	goto b
v:
	h = 1
	D = A - h
	if D != 0 {
		f = f + h
		g = g + h
		A = D
		goto u
	}
	E = 0
	goto w
y:
	k = 1
	I = F - k
	if I != 0 {
		i = i + k
		j = j + k
		F = I
		goto x
	}
	J = 0
	goto z
m:
	L = d + 16
	N = 8890775
	if L == N {
		goto A
	}
	l = L
	n = N
	o = 3
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto C
	}
	p = 1
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(ai)+uint32(_consts[10]))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+uint32(_consts[10]))))
	if O == P {
		l = l + p
		n = n + p
		o = o - p
		goto B
	}
	q = O - P
e:
	if q == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(b, uint32(d)+12))
	Q = aj
	goto n
A:
	q = 0
	goto e
C:
	q = 0
	goto e
o:
	v = 0
	goto d
q:
	v = 0
	goto d
s:
	y = 1
	Y = V - y
	if Y != 0 {
		w = w + y
		x = x + y
		V = Y
		goto r
	}
	Z = 0
	goto t
k:
	ab = 3
	goto l
}
func Fn3110(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, k, l, n, o, p, q, r, s, e, t, f, g, h, u int32
	var v, w, i, x, y, z, A, B, C, D, j int32
	_, _ = z, C
	d = m.G0
	c = d + -64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
	m.StepsLeft = b - 1
	l = Fn9648(m, k, 8572605, d+-48)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if o == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	r = Fn2125(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn9465(m, q, 8824682, 8, 0, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = f - 16
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1803
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	m.StepsLeft = b - 1
	x = Fn3112(m, d+-40, g, i, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+104))
	m.StepsLeft = b - 1
	C = Fn9425(m, e, 3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	j = 4
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9623(m, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8860010, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	z = Fn9425(m, e, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 2
	goto g
}
func Fn3179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, i, e, u, v, d, w, f, g, x, j, k int32
	var h, l, n, y, z, o, p, A, B, C, D int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	s = Fn9648(m, r, 8579585, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	d = Fn2148(m, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if base.B2i32(e == 0)|base.B2i32(d == 0) != 0 {
		goto c
	}
	f = e - v
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = 1
	if uint32(j) < uint32(x-j) {
		goto c
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	h = k & 255
	l = 0
	if base.B2i32(h == l)|base.B2i32(l2 == h) == l {
		goto e
	}
	z = k&65280 | l2
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(z)
	o = 2
	if base.B2i32(h == o)|base.B2i32(l2 != o) != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if p == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn3299(m, A, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3180(m, d, l1, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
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
	Fn9617(m, 1, 8706284, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	if l2 == 2 {
		goto f
	}
	n = 8747407
g:
	m.StepsLeft = b - 1
	Fn9617(m, 1, n, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	n = 8747450
	goto g
}
func Fn3208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	m.StepsLeft = a - 1
	Fn11494(m, 75561180)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561132)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561232)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561036)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561084)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75560888)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75560936)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75562084)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75562132)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75560984)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561280)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561332)
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561392)
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561440)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561488)
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561536)
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561584)
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561632)
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561684)
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561732)
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561796)
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561844)
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561892)
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561940)
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75561988)
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75562036)
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75562180)
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75562228)
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75562432)
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75562380)
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, 75560808)
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn3481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, n, c, t, h, d, u, v, e, o, p, q, w, f, g, j int32
	var r, x, y, s, z, k, A, B, C, D, l int32
	i = 0
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = i
	c = int32(1) << (uint(n) % 32)
	if l3 == -2 {
		e = i
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = l3
	d = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= h {
		goto g
	}
	if d != 0 {
		e = d
		goto d
	}
h:
	*(*int32)(unsafe.Add(a, _consts[20])) = 28
	e = -1
d:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = e
	o = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = c
	if uint32(l4) < uint32(o) {
		goto i
	}
	p = l4
j:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = p
	if base.B2i32(l4 == 0)|base.B2i32(l3 == -2) != 0 {
		goto b
	}
	if e == -1 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn3479(m, e, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = q
	if q == 0 {
		goto b
	}
	f = l3
	g = 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
	if f < j {
		l = j
		goto c
	}
	if g == 10001 {
		goto a
	}
	r = g - 1
	x = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if uint32(x) <= uint32(r) {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l5)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	if uint32(f) <= uint32(int32(base.Ui32(int32(-1))>>(uint(s)%32))) {
		goto l
	}
	k = -1
m:
	if c != k {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(B+f<<2)))
	f = C
	g = g + 1
	goto k
g:
	if base.B2i32(9999 < uint32(d))|base.B2i32(uint32(int32(uint32(t*c)>>2)) <= uint32(h)) != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(u+h<<2)))
	h = v
	d = d + 1
	goto f
i:
	p = o
	goto j
c:
	m.StepsLeft = b
	return l
b:
	m.StepsLeft = b - 1
	Fn3476(m, l5)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	l = -1
	goto c
a:
	*(*int32)(unsafe.Add(a, _consts[20])) = 28
	goto b
e:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	z = Fn3477(m, l0, (f+1)<<(uint(s)%32), int32(int64(y)+int64(r<<(uint(n)%32))), c)
	a = m.M
	b = m.StepsLeft
	k = z
	goto m
n:
	if k <= 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if A == g {
		l = j
		goto c
	}
	goto a
	goto a
}
func Fn3556(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var g, r, h, i, s, t, x, u, j, k, l, c, n, o, d, f int32
	var p, v, w, y, q, a int32
	g = 0
	r = l0 + 16
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = r + h
	if h != 0 {
		goto e
	}
	j = i
f:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if k == 46 {
		a = g
		goto a
	}
	l = l1 & 1048576
	if l != 0 {
		goto g
	}
h:
	c = l0 + 17
	n = 1
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	o = c - 1
	d = base.B2i32(uint32(j) <= uint32(o))
	if uint32(j) <= uint32(o) {
		a = d
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if f == 46 {
		goto j
	}
	if 63 < uint32(n&255) {
		a = d
		goto a
	}
	if l == 0 {
		goto b
	}
	if f == 45 {
		goto k
	}
c:
	if base.B2i32(uint32(f-48) < 10)|base.B2i32(uint32(f|32-97) < 26) == 0 {
		a = d
		goto a
	}
b:
	q = n + 1
d:
	c = c + 1
	n = q
	goto i
a:
	m.StepsLeft = e
	return a
e:
	s = i - 1
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	x = base.B2i32(t == 46)
	if 253 < uint32(h-x) {
		a = g
		goto a
	}
	if t == 46 {
		goto l
	}
	u = i
m:
	j = u
	goto f
l:
	u = s
	goto m
g:
	if base.B2i32(uint32(k-48) < 10)|base.B2i32(uint32(k|32-97) < 26) == 0 {
		a = g
		goto a
	}
	goto h
j:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if p == 46 {
		a = d
		goto a
	}
	v = 1
	if l == 0 {
		q = v
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c-2))))
	if base.B2i32(uint32(w-48) < 10)|base.B2i32(uint32(w|32-97) < 26) == 0 {
		a = d
		goto a
	}
	if base.B2i32(uint32(p-48) < 10)|base.B2i32(uint32(p|32-97) < 26) != 0 {
		q = v
		goto d
	}
	a = d
	goto a
k:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if y != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn3577(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn11434(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a - 1
	Fn9665(m, l1, 8604149, 10, 9013314)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9662(m, l1, 8434128, 16, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9665(m, l1, 8732107, 16, 8700598)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9662(m, l1, 8434200, 16, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9662(m, l1, 8434109, 18, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9662(m, l1, 8434382, 12, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9662(m, l1, 8434370, 11, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9662(m, l1, 8434292, 12, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9662(m, l1, 8434305, 11, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9662(m, l1, 8434317, 11, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9662(m, l1, 8434279, 12, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9662(m, l1, 8434293, 11, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9662(m, l1, 8434395, 12, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9662(m, l1, 8434217, 16, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9662(m, l1, 8433938, 32, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn3588(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, E, s, F, e, c, G, H, f, I, t, u, o, p, v, w int32
	var J, K, x, g, y, h, z, L, q, A, N, B, C, D, O, P int32
	var i, j, k, l, n, Q, r, R, S int32
	d = 0
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if E != 2 {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[21]))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if G == 8 {
		goto g
	}
	q = c
h:
	A = 1
	if q != 0 {
		goto i
	}
	i = A
	j = 18
	k = e
	l = d
	n = 9
a:
	m.StepsLeft = a - 1
	Fn9611(m, n, i, l, j, k)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	m.StepsLeft = a
	return
b:
	R = *(*int32)(unsafe.Add(b, uint32(e)))
	S = *(*int32)(unsafe.Add(b, uint32(R-40)))
	*(*int32)(unsafe.Add(b, uint32(S)+uint32(_consts[22]))) = r
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
j:
	r = 0
	goto b
f:
	s = 2
	m.StepsLeft = a - 1
	Fn9610(m, s, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		i = 0
		j = d
		k = d
		l = d
		n = 1
		goto a
	}
e:
	m.StepsLeft = a
	return
i:
	P = *(*int32)(unsafe.Add(b, uint32(q)+4))
	i = A
	j = 0
	k = e
	l = P + 16
	n = 3
	goto a
c:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch N - 2 {
	case 0:
		goto j
	case 1:
		r = 1
		goto b
	default:
	}
	B = 2
	C = l0 - -64
	m.StepsLeft = a - 1
	D = Fn9632(m, C, B)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if D == 2 {
		goto k
	}
	r = base.B2i32(D != 0)
	goto b
g:
	if c == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(H)+16))
	if f == c {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if I&1 != 0 {
		goto l
	}
	x = f
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(x)+8))
	y = base.B2i32(g == c)
	if g == c {
		h = y
		goto d
	}
	if g != 0 {
		x = g
		goto m
	}
	h = y
d:
	z = h
n:
	if z != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(b, _consts[21]))
	q = L
	goto h
l:
	t = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if t == 0 {
		goto o
	}
	u = t + 1
	o = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = u - 1
	v = 0
	w = base.B2i32(p != v)
	if p == v {
		h = w
		goto d
	}
	J = *(*int32)(unsafe.Add(b, uint32(f)+288))
	K = *(*int32)(unsafe.Add(b, uint32(J+o)))
	if K != c {
		u = p
		o = o + 4
		goto p
	}
	h = w
	goto d
o:
	z = 0
	goto n
k:
	i = 2
	j = B
	k = C
	l = d
	n = 9
	goto a
}
func Fn3589(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, E, s, F, e, c, G, H, f, I, t, u, o, p, v, w int32
	var J, K, x, g, y, h, z, L, q, A, N, B, C, D, O, P int32
	var i, j, k, l, n, Q, r, R, S int32
	d = 0
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if E != 2 {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[21]))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if G == 8 {
		goto g
	}
	q = c
h:
	A = 1
	if q != 0 {
		goto i
	}
	i = A
	j = 18
	k = e
	l = d
	n = 9
a:
	m.StepsLeft = a - 1
	Fn9611(m, n, i, l, j, k)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	m.StepsLeft = a
	return
b:
	R = *(*int32)(unsafe.Add(b, uint32(e)))
	S = *(*int32)(unsafe.Add(b, uint32(R-40)))
	*(*int32)(unsafe.Add(b, uint32(S)+uint32(_consts[23]))) = r
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
j:
	r = 0
	goto b
f:
	s = 2
	m.StepsLeft = a - 1
	Fn9610(m, s, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		i = 0
		j = d
		k = d
		l = d
		n = 1
		goto a
	}
e:
	m.StepsLeft = a
	return
i:
	P = *(*int32)(unsafe.Add(b, uint32(q)+4))
	i = A
	j = 0
	k = e
	l = P + 16
	n = 3
	goto a
c:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch N - 2 {
	case 0:
		goto j
	case 1:
		r = 1
		goto b
	default:
	}
	B = 2
	C = l0 - -64
	m.StepsLeft = a - 1
	D = Fn9632(m, C, B)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if D == 2 {
		goto k
	}
	r = base.B2i32(D != 0)
	goto b
g:
	if c == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(H)+16))
	if f == c {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if I&1 != 0 {
		goto l
	}
	x = f
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(x)+8))
	y = base.B2i32(g == c)
	if g == c {
		h = y
		goto d
	}
	if g != 0 {
		x = g
		goto m
	}
	h = y
d:
	z = h
n:
	if z != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(b, _consts[21]))
	q = L
	goto h
l:
	t = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if t == 0 {
		goto o
	}
	u = t + 1
	o = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = u - 1
	v = 0
	w = base.B2i32(p != v)
	if p == v {
		h = w
		goto d
	}
	J = *(*int32)(unsafe.Add(b, uint32(f)+288))
	K = *(*int32)(unsafe.Add(b, uint32(J+o)))
	if K != c {
		u = p
		o = o + 4
		goto p
	}
	h = w
	goto d
o:
	z = 0
	goto n
k:
	i = 2
	j = B
	k = C
	l = d
	n = 9
	goto a
}
func Fn3745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, e, f, q, r, s, t, u, v, h, w, x, y, z, A int32
	var b, i, B, j, C, k, D, E, F, G, l, H, I, n, J, o int32
	var K, p, L, N, c int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g - 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	if e < q {
		b = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	if r < e {
		b = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if d < s {
		b = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	if t < d {
		b = f
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
	if u != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y+e<<2)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+d))))
	b = A
c:
	i = b
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = B + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != C {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if D == k {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	switch F {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
a:
	return i
d:
	return -1
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	h = 2
	w = *(*int32)(unsafe.Add(a, uint32(v+e<<(uint(h)%32))))
	x = *(*int32)(unsafe.Add(a, uint32(w+d<<(uint(h)%32))))
	i = x
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = E + 1
	goto b
k:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = N + 2
	goto b
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = K + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p < L {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 3
	c = 1
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = I + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = n
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n < J {
		goto a
	}
	o = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = o
	c = o
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = G + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l < H {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 1
	c = 4
	goto b
}
func Fn3777(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, c, I, p, q, J, K, L, N, d, D, e, O, r, s, P float64
	var Q, R, S, f, E, g, T, t, u, U, V, W, X, h, F, G float64
	var i, Y, v, w, Z, aa, ab, ac, j, H, x float64
	var ad, k, y, ae, af, l, z, ag, ah, n, A, ai, aj, o, B, ak int32
	C = float64(0)
	if base.F64_lt(l0, float64(-3)) != 0 {
		x = C
		goto e
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		goto f
	}
	if base.F64_lt(l0, float64(3)) == 0 {
		x = C
		goto e
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto g
	}
	F = float64(1)
h:
	G = base.F64_div(l0, float64(3))
	if base.F64_ne(G, float64(0)) != 0 {
		goto i
	}
	H = float64(1)
j:
	x = base.F64_mul(F, H)
e:
	m.StepsLeft = a
	return x
f:
	c = base.F64_mul(l0, float64(-3.141592653589793))
	ad = m.G0
	k = ad - 16
	m.G0 = k
	y = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(y) <= 1072243195 {
		goto k
	}
	if 2146435072 <= uint32(y) {
		goto l
	}
	m.StepsLeft = a - 1
	ae = Fn26179(m, c, k)
	b = m.M
	a = m.StepsLeft
	p = *(*float64)(unsafe.Add(b, uint32(k)+8))
	q = *(*float64)(unsafe.Add(b, uint32(k)))
	switch ae&3 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	m.StepsLeft = a - 1
	J = Fn26180(m, q, p, 1)
	b = m.M
	a = m.StepsLeft
	d = J
a:
	m.G0 = k + 16
	D = base.F64_div(l0, float64(-3))
	if base.F64_ne(D, float64(0)) != 0 {
		goto p
	}
	E = float64(1)
q:
	m.StepsLeft = a
	return base.F64_mul(base.F64_div(d, c), E)
k:
	if uint32(y) < 1045430272 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn26180(m, c, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	d = I
	goto a
l:
	d = base.F64_sub(c, c)
	goto a
o:
	m.StepsLeft = a - 1
	N = Fn26178(m, q, p)
	b = m.M
	a = m.StepsLeft
	d = base.F64_neg(N)
	goto a
n:
	m.StepsLeft = a - 1
	L = Fn26180(m, q, p, 1)
	b = m.M
	a = m.StepsLeft
	d = base.F64_neg(L)
	goto a
m:
	m.StepsLeft = a - 1
	K = Fn26178(m, q, p)
	b = m.M
	a = m.StepsLeft
	d = K
	goto a
p:
	e = base.F64_mul(D, float64(3.141592653589793))
	af = m.G0
	l = af - 16
	m.G0 = l
	z = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(z) <= 1072243195 {
		goto r
	}
	if 2146435072 <= uint32(z) {
		goto s
	}
	m.StepsLeft = a - 1
	ag = Fn26179(m, e, l)
	b = m.M
	a = m.StepsLeft
	r = *(*float64)(unsafe.Add(b, uint32(l)+8))
	s = *(*float64)(unsafe.Add(b, uint32(l)))
	switch ag&3 - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	m.StepsLeft = a - 1
	P = Fn26180(m, s, r, 1)
	b = m.M
	a = m.StepsLeft
	f = P
b:
	m.G0 = l + 16
	E = base.F64_div(f, e)
	goto q
r:
	if uint32(z) < 1045430272 {
		f = e
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn26180(m, e, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	f = O
	goto b
s:
	f = base.F64_sub(e, e)
	goto b
v:
	m.StepsLeft = a - 1
	S = Fn26178(m, s, r)
	b = m.M
	a = m.StepsLeft
	f = base.F64_neg(S)
	goto b
u:
	m.StepsLeft = a - 1
	R = Fn26180(m, s, r, 1)
	b = m.M
	a = m.StepsLeft
	f = base.F64_neg(R)
	goto b
t:
	m.StepsLeft = a - 1
	Q = Fn26178(m, s, r)
	b = m.M
	a = m.StepsLeft
	f = Q
	goto b
g:
	g = base.F64_mul(l0, float64(3.141592653589793))
	ah = m.G0
	n = ah - 16
	m.G0 = n
	A = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if uint32(A) <= 1072243195 {
		goto w
	}
	if 2146435072 <= uint32(A) {
		goto x
	}
	m.StepsLeft = a - 1
	ai = Fn26179(m, g, n)
	b = m.M
	a = m.StepsLeft
	t = *(*float64)(unsafe.Add(b, uint32(n)+8))
	u = *(*float64)(unsafe.Add(b, uint32(n)))
	switch ai&3 - 1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	m.StepsLeft = a - 1
	U = Fn26180(m, u, t, 1)
	b = m.M
	a = m.StepsLeft
	h = U
c:
	m.G0 = n + 16
	F = base.F64_div(h, g)
	goto h
w:
	if uint32(A) < 1045430272 {
		h = g
		goto c
	}
	m.StepsLeft = a - 1
	T = Fn26180(m, g, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	h = T
	goto c
x:
	h = base.F64_sub(g, g)
	goto c
A:
	m.StepsLeft = a - 1
	X = Fn26178(m, u, t)
	b = m.M
	a = m.StepsLeft
	h = base.F64_neg(X)
	goto c
z:
	m.StepsLeft = a - 1
	W = Fn26180(m, u, t, 1)
	b = m.M
	a = m.StepsLeft
	h = base.F64_neg(W)
	goto c
y:
	m.StepsLeft = a - 1
	V = Fn26178(m, u, t)
	b = m.M
	a = m.StepsLeft
	h = V
	goto c
i:
	i = base.F64_mul(G, float64(3.141592653589793))
	aj = m.G0
	o = aj - 16
	m.G0 = o
	B = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if uint32(B) <= 1072243195 {
		goto B
	}
	if 2146435072 <= uint32(B) {
		goto C
	}
	m.StepsLeft = a - 1
	ak = Fn26179(m, i, o)
	b = m.M
	a = m.StepsLeft
	v = *(*float64)(unsafe.Add(b, uint32(o)+8))
	w = *(*float64)(unsafe.Add(b, uint32(o)))
	switch ak&3 - 1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	m.StepsLeft = a - 1
	Z = Fn26180(m, w, v, 1)
	b = m.M
	a = m.StepsLeft
	j = Z
d:
	m.G0 = o + 16
	H = base.F64_div(j, i)
	goto j
B:
	if uint32(B) < 1045430272 {
		j = i
		goto d
	}
	m.StepsLeft = a - 1
	Y = Fn26180(m, i, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	j = Y
	goto d
C:
	j = base.F64_sub(i, i)
	goto d
F:
	m.StepsLeft = a - 1
	ac = Fn26178(m, w, v)
	b = m.M
	a = m.StepsLeft
	j = base.F64_neg(ac)
	goto d
E:
	m.StepsLeft = a - 1
	ab = Fn26180(m, w, v, 1)
	b = m.M
	a = m.StepsLeft
	j = base.F64_neg(ab)
	goto d
D:
	m.StepsLeft = a - 1
	aa = Fn26178(m, w, v)
	b = m.M
	a = m.StepsLeft
	j = aa
	goto d
}
func Fn3887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, s, f, g, h, i, o, j, k, p, l, c, d, n, t, u int32
	var v, q, r int32
	e = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if l4 < e {
	} else {
		s = *(*int32)(unsafe.Add(b, uint32(l1)))
		if s+e <= l4 {
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
			g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
			h = l2 + g
			if base.B2i32(l2 < 0)^base.B2i32(h < g) != 0 {
				i = h>>31 ^ -2147483648
			} else {
				i = h
			}
			if l2 < i {
				o = i
			} else {
				o = l2
			}
			j = l3 + f
			if base.B2i32(l3 < 0)^base.B2i32(j < f) != 0 {
				k = j>>31 ^ -2147483648
			} else {
				k = j
			}
			if l3 < k {
				p = k
			} else {
				p = l3
			}
			l = l3
			c = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if c == p-l3 {
					break
				}
				d = l2
				n = (l4 - e) * (f * g)
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if d != o {
						t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
						u = *(*int32)(unsafe.Add(b, uint32(l1)+8))
						v = int32(*(*uint8)(unsafe.Add(b, uint32(t+c*u+n))))
						if v != 0 {
							m.StepsLeft = a - 1
							Fn3874(m, l0, d, l, l5)
							b = m.M
							a = m.StepsLeft
						} else {
						}
						q = 1
						d = d + q
						n = n + q
						continue
					}
					break
					break
				}
				r = 1
				l = l + r
				c = c + r
				continue
				break
			}
		}
	}
	m.StepsLeft = a
	return
}
func Fn3913(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, d, h, e, f, n, o, u, v, g, i, p, q, j, w int32
	var k, x, y, r, z, A, B, s, C, D, E, F, l int32
	m.StepsLeft = b - 1
	c = Fn9583(m, 20)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		m.StepsLeft = b
		return 0
	}
	if c != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
		e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
		f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
		if 3 < d {
			n = 0 - e
		} else {
			n = h
		}
		if e < 0 {
			l = n
		} else {
			o = 24
			u = base.I32_div_s(int32(uint32(e)>>(uint(o)%32))*d, int32(-8))
			v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
			if v != 0 {
				l = e&16777215 | u<<(uint(o)%32) + 2130706432
			} else {
				g = 8
				i = g - d
				p = f + 16
				q = 2
				j = h << (uint(q) % 32)
				w = *(*int32)(unsafe.Add(a, uint32(p+j)))
				k = e << (uint(q) % 32)
				x = *(*int32)(unsafe.Add(a, uint32(p+k)))
				y = base.I32_div_s(i*w+x*d, g)
				r = f + 1040
				z = *(*int32)(unsafe.Add(a, uint32(r+j)))
				A = *(*int32)(unsafe.Add(a, uint32(k+r)))
				B = base.I32_div_s(z*i+A*d, g)
				s = f + 2064
				C = *(*int32)(unsafe.Add(a, uint32(s+j)))
				D = *(*int32)(unsafe.Add(a, uint32(s+k)))
				E = base.I32_div_s(C*i+D*d, g)
				m.StepsLeft = b - 1
				F = Fn3871(m, f, y, B, E, 0)
				a = m.M
				b = m.StepsLeft
				l = F
			}
		}
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	} else {
	}
	m.StepsLeft = b
	return c
}
func Fn3925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, p, q, r, h, f, s, i, t, u, v, w, x, y int32
	var z, j, A, B, k, d, C, D, E, F, l, G, H, g, I, J int32
	var K, L, N, O, e, P, Q int32
	_, _ = A, G
	n = m.G0
	c = n - 16
	m.G0 = c
	m.StepsLeft = a - 1
	o = Fn8397(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = o
	m.StepsLeft = a - 1
	Fn3939(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = c + 4
	m.StepsLeft = a - 1
	f = Fn8404(m, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = l2 + l3
	m.StepsLeft = a - 1
	t = Fn8405(m, f, c+8, i, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if v != 6 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	x = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	y = Fn3940(m, w, x, 10, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != -1 {
		goto e
	}
c:
	j = 0
	m.StepsLeft = a - 1
	A = Fn10155(m, j, 8561822, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = -1
b:
	P = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn8398(m, P)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
e:
	k = c + 4
	m.StepsLeft = a - 1
	d = Fn8404(m, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn8405(m, d, c+8, i, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto f
	}
d:
	l = 0
	m.StepsLeft = a - 1
	G = Fn10155(m, l, 8514237, l)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = -1
	goto b
g:
	g = 0
	I = *(*int32)(unsafe.Add(b, uint32(d)))
	J = *(*int32)(unsafe.Add(b, uint32(I)+24))
	if J == g {
		e = g
		goto b
	}
	m.StepsLeft = a - 1
	K = Fn11747(m, r)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn11502(m, K, N, 2447)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = g
	goto b
f:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if F == 7 {
		goto g
	}
	goto d
	goto d
}
func Fn3926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, e, o, p, q, f, r, g, s, t, u, v int32
	var w, x, y, z, h, A, B, C, d, D, E, F, i, G int32
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	m.StepsLeft = b - 1
	l = Fn8427(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	e = c + 8
	m.StepsLeft = b - 1
	Fn3938(m, e, k-16, 10)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8419(m, c+24, e, c+4)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if q == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	g = r - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn9523(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	v = Fn11747(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	m.StepsLeft = b - 1
	Fn8419(m, c+24, c+8, c+4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn8428(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	B = Fn9581(m, h+16, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	i = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
}
func Fn3943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, g, r, s, f, h, t, i, j, u, v, w, x, y int32
	var k, l, n, z, e, o, A, B, C, D, E, c int32
	p = m.G0
	d = p - 16
	m.G0 = d
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if q == 8 {
		goto e
	}
	f = l2*12 + 75565484
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch h - 4 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	y = *(*int32)(unsafe.Add(a, _consts[31]))
	k = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto c
	}
	n = 0
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if z < n {
		c = n
		goto a
	}
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	if h == 1 {
		goto h
	}
	o = e
i:
	if o != 0 {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn9634(m, l0, d+12, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		c = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn21647(m, C, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	c = 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	s = *(*int32)(unsafe.Add(a, _consts[30]))
	if r != s {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g - 16
	goto d
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn21647(m, f, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 0
	if l3 != 0 {
		goto j
	}
	j = l2
k:
	m.StepsLeft = b - 1
	u = Fn3940(m, f, t, i, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = base.B2i32(u != -1)
	goto a
j:
	j = i
	goto k
b:
	m.StepsLeft = b
	return 0
h:
	o = l3
	goto i
}
func Fn3956(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, A, c, B, p, C, j, d, D, E, F, q, r, G, s, k int32
	var H, I, J, K, t, h, L, l, e, N, O, P, u, v, Q, w int32
	var n, R, S, T, U, x, i, V, f, g, y, W, z, X, Y, Z int32
	var aa, ab, ac, ad int32
	o = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 2 {
		goto h
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	D = Fn3950(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto i
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	N = Fn3950(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, _consts[32]))
	if P != 0 {
		f = e
		g = l
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u == 10 {
		goto k
	}
	w = e
	n = u
l:
	switch n {
	case 0:
		x = 8631063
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
	U = Fn9606(m, n)
	a = m.M
	b = m.StepsLeft
	i = U
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn9617(m, 2, 8609092, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = e
	g = l
b:
	y = 0
	m.StepsLeft = b - 1
	Fn9611(m, 1, g, y, y, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if X == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3939(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn21629(m, ab, ac, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
h:
	p = 2
	m.StepsLeft = b - 1
	Fn9610(m, p, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
i:
	F = *(*int32)(unsafe.Add(a, _consts[32]))
	if F != 0 {
		f = d
		g = j
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto q
	}
	s = d
	k = q
r:
	switch k {
	case 0:
		t = 8631063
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
	K = Fn9606(m, k)
	a = m.M
	b = m.StepsLeft
	h = K
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn9617(m, 1, 8609092, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = d
	g = j
	goto b
q:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = G
	goto r
g:
	h = t
	goto e
t:
	t = 8679681
	goto g
s:
	h = 8694079
	goto e
u:
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h = J + 16
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = Q
	goto l
f:
	i = x
	goto c
n:
	x = 8679681
	goto f
m:
	i = 8694079
	goto c
o:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	i = T + 16
	goto c
p:
	Y = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	Fn9621(m, Y, 2, 8573684, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3957(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, A, c, B, p, C, j, d, D, E, F, q, r, G, s, k int32
	var H, I, J, K, t, h, L, l, e, N, O, P, u, v, Q, w int32
	var n, R, S, T, U, x, i, V, f, g, y, W, z, X, Y, Z int32
	var aa, ab, ac, ad int32
	o = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 2 {
		goto h
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	D = Fn3950(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto i
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	N = Fn3950(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, _consts[32]))
	if P != 0 {
		f = e
		g = l
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u == 10 {
		goto k
	}
	w = e
	n = u
l:
	switch n {
	case 0:
		x = 8631063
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
	U = Fn9606(m, n)
	a = m.M
	b = m.StepsLeft
	i = U
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn9617(m, 2, 8609092, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = e
	g = l
b:
	y = 0
	m.StepsLeft = b - 1
	Fn9611(m, 1, g, y, y, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if X == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3939(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn21616(m, ab, ac, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
h:
	p = 2
	m.StepsLeft = b - 1
	Fn9610(m, p, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
i:
	F = *(*int32)(unsafe.Add(a, _consts[32]))
	if F != 0 {
		f = d
		g = j
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto q
	}
	s = d
	k = q
r:
	switch k {
	case 0:
		t = 8631063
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
	K = Fn9606(m, k)
	a = m.M
	b = m.StepsLeft
	h = K
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn9617(m, 1, 8609092, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = d
	g = j
	goto b
q:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = G
	goto r
g:
	h = t
	goto e
t:
	t = 8679681
	goto g
s:
	h = 8694079
	goto e
u:
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h = J + 16
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = Q
	goto l
f:
	i = x
	goto c
n:
	x = 8679681
	goto f
m:
	i = 8694079
	goto c
o:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	i = T + 16
	goto c
p:
	Y = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	Fn9621(m, Y, 2, 8573699, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3997(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ah, c, ai, D, aj, E, f, ak, al, am, F, G, an, H, n int32
	var ao, ap, aq, ar, I, h, as, o, at, J, K, au, av, aw, e, ax int32
	var L, N, i, O, p, P, Q, R, q, j, g, r, k, ay, s, S int32
	var T, t, U, u, V, W, X, Y, Z, aa, ab, v, ac, w, d, ad int32
	var az, x, l, aA, ae, af, y, z, A, B, ag, aB int32
	C = 0
	ah = m.G0
	c = ah - 32
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != 2 {
		goto k
	}
	E = 1
	f = l0 + 48
	m.StepsLeft = b - 1
	ak = Fn3950(m, f, c+28, E)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto l
	}
	o = l0 - -64
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if at == 4 {
		goto m
	}
	K = 2
	m.StepsLeft = b - 1
	au = Fn9635(m, o, c+24, K)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		z = o
		A = K
		B = 9
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = aw
n:
	if e < 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = int32(uint32(e) >> 5)
	i = *(*int32)(unsafe.Add(a, uint32(L)+4))
	O = i >> 31
	p = i ^ O - O
	if uint32(p) <= uint32(N) {
		goto p
	}
	Q = 2
	R = p << (uint(Q) % 32)
	q = *(*int32)(unsafe.Add(a, uint32(L)+8))
	j = N << (uint(Q) % 32)
	g = q + j
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if i < 0 {
		goto q
	}
	s = -1
	S = r | int32(int64(s<<(uint(e)%32))^int64(s))
	if S == s {
		goto r
	}
	W = g
	X = S
s:
	w = W
	d = X ^ -1
e:
	ad = 0
	if d&255 == ad {
		goto t
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d&(0-d))+uint32(_consts[34]))))
	ae = az - 2
u:
	af = ae + (w-q)<<3
v:
	y = af
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	ag = 0
	m.StepsLeft = b - 1
	Fn9611(m, B, A, ag, ag, z)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto g
k:
	D = 2
	m.StepsLeft = b - 1
	Fn9610(m, D, D)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		z = C
		A = C
		B = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	z = f
	A = E
	B = 1
	goto b
l:
	am = *(*int32)(unsafe.Add(a, _consts[32]))
	if am != 0 {
		goto h
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F == 10 {
		goto w
	}
	H = f
	n = F
x:
	switch n {
	case 0:
		I = 8631063
		goto i
	default:
	case 2:
		goto y
	case 3:
		goto z
	case 8:
		goto A
	}
	m.StepsLeft = b - 1
	ar = Fn9606(m, n)
	a = m.M
	b = m.StepsLeft
	h = ar
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn9617(m, 1, 8609092, c+16)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto h
w:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	H = G + 8
	n = an
	goto x
i:
	h = I
	goto c
z:
	I = 8679681
	goto i
y:
	h = 8694079
	goto c
A:
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	h = aq + 16
	goto c
m:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	e = J
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(c))) = 139586437119
	m.StepsLeft = b - 1
	Fn9618(m, 2, 8818498, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto g
p:
	if i < 0 {
		goto B
	}
	P = e
C:
	y = P
	goto f
B:
	P = -1
	goto C
j:
	Z = -1
	aa = Y & (Z << (uint(e) % 32))
	if aa != 0 {
		w = g
		d = aa
		goto e
	}
	if j+4 == R {
		af = Z
		goto v
	}
	ab = g
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = ab + 4
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		ab = v
		goto D
	}
	w = v
	d = ac
	goto e
E:
	Y = r - 1
	goto j
q:
	k = j
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k+(q-4))))
	if ay == 0 {
		k = k - 4
		goto F
	}
	Y = r
	goto j
r:
	T = g
	t = R - j - 4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto H
	}
	U = 4
	u = T + U
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if V == -1 {
		T = u
		t = t - U
		goto G
	}
	W = u
	X = V
	goto s
H:
	y = p << 5
	goto f
d:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32((ad-l)&l)+uint32(_consts[34]))))
	ae = aA + x
	goto u
I:
	if d&16711680 != 0 {
		goto J
	}
	x = 22
	l = int32(uint32(d) >> 24)
	goto d
t:
	if d&65280 == 0 {
		goto I
	}
	x = 6
	l = int32(uint32(d) >> 8)
	goto d
J:
	x = 14
	l = int32(uint32(d) >> 16)
	goto d
}
func Fn4040(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, X, aM, aN, Y, aO, x, aP, y, z, aQ, A, aR, aS, Z, aT int32
	var aU, aa, aV, B, aW, C, c, e, f, D, E, i, l, ab, n, o int32
	var F, p, G, ac, ad, q, g, ae, af, ag, ah, ai, aj, H, ak, al int32
	var am, I, J, an, ao, ap, aq, ar, K, L, as, j, at, d, au, r int32
	var s, N, t, O, av, aw, u, h, ax, ay, az, aA, aB, aC, P, aD int32
	var aE, aF, Q, R, aG, aH, aI, aJ, aK, S, T, U, V, k, W, aL int32
	var v, aX int32
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+216)))
	X = 1
	if w == 0 {
		z = X
	} else {
		aM = *(*int32)(unsafe.Add(b, uint32(l1)+208))
		if aM != 0 {
			z = X
		} else {
			aN = *(*int32)(unsafe.Add(b, uint32(l1)+200))
			Y = int32(uint32(aN) >> 3)
			aO = *(*int32)(unsafe.Add(b, uint32(l1)+204))
			m.StepsLeft = a - 1
			Fn4029(m, l1, w, aO)
			b = m.M
			a = m.StepsLeft
			if 0 <= base.I32_extend8_s(w) {
				y = Y - 1
			} else {
				x = Y - 1
				aP = *(*int32)(unsafe.Add(b, uint32(l1)+204))
				if x != aP {
					y = x
				} else {
					m.StepsLeft = a - 1
					Fn4034(m, l1)
					b = m.M
					a = m.StepsLeft
					y = x
				}
			}
			m.StepsLeft = a - 1
			Fn4029(m, l1, 128, y)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn4034(m, l1)
			b = m.M
			a = m.StepsLeft
			*(*int64)(unsafe.Add(b, uint32(l1)+204)) = 4294967296
			z = 0
		}
	}
	if z != 0 {
	} else {
		aQ = *(*int32)(unsafe.Add(b, uint32(l1)+212))
		A = int32(uint32(aQ) >> 3)
		aR = *(*int32)(unsafe.Add(b, uint32(l1)+200))
		aS = *(*int32)(unsafe.Add(b, uint32(l1)+208))
		if aS == 0 {
			Z = 1
			aT = *(*int32)(unsafe.Add(b, uint32(l1)+208))
			if aT != 0 {
			} else {
				aU = *(*int32)(unsafe.Add(b, uint32(l1)+200))
				aa = int32(uint32(aU) >> 3)
				aV = *(*int32)(unsafe.Add(b, uint32(l1)+204))
				m.StepsLeft = a - 1
				Fn4029(m, l1, Z, aV)
				b = m.M
				a = m.StepsLeft
				if 0 <= base.I32_extend8_s(Z) {
					C = aa - 1
				} else {
					B = aa - 1
					aW = *(*int32)(unsafe.Add(b, uint32(l1)+204))
					if B != aW {
						C = B
					} else {
						m.StepsLeft = a - 1
						Fn4034(m, l1)
						b = m.M
						a = m.StepsLeft
						C = B
					}
				}
				m.StepsLeft = a - 1
				Fn4029(m, l1, 128, C)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn4034(m, l1)
				b = m.M
				a = m.StepsLeft
				*(*int64)(unsafe.Add(b, uint32(l1)+204)) = 4294967296
			}
		} else {
		}
		c = int32(uint32(aR) >> 3)
		e = l0
		f = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) < uint32(A) {
				D = *(*int32)(unsafe.Add(b, uint32(l1)+204))
				E = A - f
				if base.B2i32(c != D)|base.B2i32(uint32(E) < uint32(c)) == 0 {
					i = e
					l = 0 - f
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if uint32(c) <= uint32(l+A) {
							m.StepsLeft = a - 1
							Fn4034(m, l1)
							b = m.M
							a = m.StepsLeft
							ab = int32(uint32(c) >> 3)
							n = l1
							o = i
							F = ab - 1
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if 0 <= F {
									p = 4
									G = *(*int32)(unsafe.Add(b, uint32(n)))
									ac = 16
									ad = int32(uint32(G) >> (uint(ac) % 32))
									q = *(*int32)(unsafe.Add(b, uint32(n+p)))
									g = 8
									ae = 65280
									af = (ad ^ int32(uint32(q)>>(uint(g)%32))) & ae
									ag = af<<(uint(g)%32) ^ (q&-65536 | ad)
									ah = ag ^ af
									ai = 15728880
									aj = 17
									H = (int32(uint32(ah)>>(uint(p)%32))^ag)&ai*aj ^ ah
									ak = 2
									al = 202116108
									am = 5
									I = (int32(uint32(H)>>(uint(ak)%32))^H)&al*am ^ H
									J = 1
									an = 572662306
									ao = 3
									*(*int32)(unsafe.Add(b, uint32(o+p))) = (int32(uint32(I)>>(uint(J)%32))^I)&an*ao ^ I
									ap = (G ^ q<<(uint(g)%32)) & ae
									aq = G&65535 | q<<(uint(ac)%32) ^ ap<<(uint(g)%32)
									ar = aq ^ ap
									K = (int32(uint32(ar)>>(uint(p)%32))^aq)&ai*aj ^ ar
									L = (int32(uint32(K)>>(uint(ak)%32))^K)&al*am ^ K
									*(*int32)(unsafe.Add(b, uint32(o))) = (int32(uint32(L)>>(uint(J)%32))^L)&an*ao ^ L
									n = n + g
									o = o + g
									F = F - J
									continue
								}
								break
								break
							}
							m.StepsLeft = a - 1
							Fn4032(m, l1, ab, i+c&-8, 0, c&7)
							b = m.M
							a = m.StepsLeft
							i = i + c
							l = l - c
							continue
						}
						break
						break
					}
					e = i
					f = 0 - l
					continue
				}
				if D == c {
					m.StepsLeft = a - 1
					Fn4034(m, l1)
					b = m.M
					a = m.StepsLeft
					as = 0
					*(*int32)(unsafe.Add(b, uint32(l1)+204)) = as
					j = as
				} else {
					j = D
				}
				at = c - j
				if uint32(E) < uint32(at) {
					d = E
				} else {
					d = at
				}
				if j == 0 {
					au = int32(uint32(d) >> 3)
					r = l1
					s = e
					N = au - 1
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if 0 <= N {
							t = 4
							O = *(*int32)(unsafe.Add(b, uint32(r)))
							av = 16
							aw = int32(uint32(O) >> (uint(av) % 32))
							u = *(*int32)(unsafe.Add(b, uint32(r+t)))
							h = 8
							ax = 65280
							ay = (aw ^ int32(uint32(u)>>(uint(h)%32))) & ax
							az = ay<<(uint(h)%32) ^ (u&-65536 | aw)
							aA = az ^ ay
							aB = 15728880
							aC = 17
							P = (int32(uint32(aA)>>(uint(t)%32))^az)&aB*aC ^ aA
							aD = 2
							aE = 202116108
							aF = 5
							Q = (int32(uint32(P)>>(uint(aD)%32))^P)&aE*aF ^ P
							R = 1
							aG = 572662306
							aH = 3
							*(*int32)(unsafe.Add(b, uint32(s+t))) = (int32(uint32(Q)>>(uint(R)%32))^Q)&aG*aH ^ Q
							aI = (O ^ u<<(uint(h)%32)) & ax
							aJ = O&65535 | u<<(uint(av)%32) ^ aI<<(uint(h)%32)
							aK = aJ ^ aI
							S = (int32(uint32(aK)>>(uint(t)%32))^aJ)&aB*aC ^ aK
							T = (int32(uint32(S)>>(uint(aD)%32))^S)&aE*aF ^ S
							*(*int32)(unsafe.Add(b, uint32(s))) = (int32(uint32(T)>>(uint(R)%32))^T)&aG*aH ^ T
							r = r + h
							s = s + h
							N = N - R
							continue
						}
						break
						break
					}
					m.StepsLeft = a - 1
					Fn4032(m, l1, au, e+d&-8, 0, d&7)
					b = m.M
					a = m.StepsLeft
				} else {
					U = e
					V = int32(uint32(j) >> 3)
					k = d
					W = j & 7
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if k == 0 {
							break
						}
						aL = 8 - W
						if uint32(aL) < uint32(k) {
							v = aL
						} else {
							v = k
						}
						m.StepsLeft = a - 1
						Fn4032(m, l1, V, U, W, v)
						b = m.M
						a = m.StepsLeft
						U = U + v
						V = V + 1
						k = k - v
						W = 0
						continue
						break
					}
				}
				aX = *(*int32)(unsafe.Add(b, uint32(l1)+204))
				*(*int32)(unsafe.Add(b, uint32(l1)+204)) = aX + d
				e = e + d
				f = f + d
				continue
				continue
			}
			break
			break
		}
	}
	m.StepsLeft = a
	return
}
func Fn4140(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, l, e, n, g, J, d, o, f, K, L, p, N, O, P, k int32
	var q, Q, R, i, h, r, s, t, u, v, S int32
	var w, T, j, U, V, x, y, W, X, z, Y, A, Z, aa, ab, c int64
	var B, C, D, E, F, G, H int64
	_ = O
	I = m.G0
	l = -64
	e = I + l
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l1)+560))
	if n != 0 {
		g = n
	} else {
		g = l1 - l
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+528))
	if 241 <= uint64(w) {
		J = m.G0
		d = J + -64
		m.G0 = d
		o = 64
		base.MemoryCopy(m, e, l1, o)
		f = *(*int32)(unsafe.Add(a, uint32(l1)+512))
		if uint32(o) <= uint32(f) {
			K = *(*int32)(unsafe.Add(a, uint32(l1)+520))
			*(*int32)(unsafe.Add(a, uint32(d))) = K
			L = *(*int32)(unsafe.Add(a, uint32(l1)+536))
			p = l1 + 256
			N = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			O = Fn4146(m, e, d, L, p, int32(uint32(f-1)>>6), g, N)
			a = m.M
			b = m.StepsLeft
			P = *(*int32)(unsafe.Add(a, uint32(l1)+512))
			q = p + P + -64
		} else {
			k = 64 - f
			if k != 0 {
				base.MemoryCopy(m, d, l1+f+448, k)
			} else {
			}
			if f != 0 {
				base.MemoryCopy(m, k+d, l1+256, f)
			} else {
			}
			q = d
		}
		Q = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		m.StepsLeft = b - 1
		Fn4153(m, e, q, g+Q-7)
		a = m.M
		b = m.StepsLeft
		m.G0 = d - -64
		T = *(*int64)(unsafe.Add(a, uint32(l1)+528))
		R = m.G0
		i = R - 16
		m.G0 = i
		j = T * -7046029288634856825
		h = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h != 64 {
				r = g + 11 + h
				s = 8
				U = *(*int64)(unsafe.Add(a, uint32(r+s)))
				t = e + h
				V = *(*int64)(unsafe.Add(a, uint32(t+s)))
				x = U ^ V
				y = 0
				W = *(*int64)(unsafe.Add(a, uint32(r)))
				X = *(*int64)(unsafe.Add(a, uint32(t)))
				z = W ^ X
				m.StepsLeft = b - 1
				Fn26314(m, i, x, y, z, y)
				a = m.M
				b = m.StepsLeft
				Y = *(*int64)(unsafe.Add(a, uint32(i)+8))
				j = Y ^ x*z + j
				h = h + 16
				continue
			}
			break
			break
		}
		m.G0 = i + 16
		A = (int64(uint64(j)>>37) ^ j) * 1609587791953885689
		c = int64(uint64(A)>>32) ^ A
	} else {
		u = l1 + 256
		v = base.I32_wrap_i64(w)
		S = *(*int32)(unsafe.Add(a, uint32(l1)+516))
		if S != 0 {
			Z = *(*int64)(unsafe.Add(a, uint32(l1)+544))
			m.StepsLeft = b - 1
			aa = Fn4143(m, u, v, Z, 21764864)
			a = m.M
			b = m.StepsLeft
			c = aa
		} else {
			m.StepsLeft = b - 1
			ab = Fn4143(m, u, v, 0, g)
			a = m.M
			b = m.StepsLeft
			c = ab
		}
	}
	B = 56
	C = 65280
	D = 40
	E = 16711680
	F = 24
	G = 4278190080
	H = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = c<<(uint(B)%64) | c&C<<(uint(D)%64) | (c&E<<(uint(F)%64) | c&G<<(uint(H)%64)) | (int64(uint64(c)>>(uint(H)%64))&G | int64(uint64(c)>>(uint(F)%64))&E | (int64(uint64(c)>>(uint(D)%64))&C | int64(uint64(c)>>(uint(B)%64))))
	m.G0 = e - -64
	m.StepsLeft = b
	return
}
func Fn4257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, c, l, n, f, o, p, q, r, s, d, t, g, u, v int32
	var w, h, x, i, y, z, j int32
	e = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if l3 < e {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn23285(m, l, n, c+12, l2, l3, -1, l4)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(f == -124)|base.B2i32(f == 15) == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn9574(m, s+1, 2, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn23285(m, d, u+1, g, l2, l3, -1, l4)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < v {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = 0
	*(*uint16)(unsafe.Add(a, uint32(d+h<<1))) = uint16(x)
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto f
	}
	j = h
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 15
	goto a
d:
	if f != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(o+p<<1))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	goto a
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = b - 1
	Fn9523(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = z
	goto g
}
func Fn4283(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, c, l, n, o, p, h, q, r, s, d, e, t, i, u int32
	var v, j, w, x, f, y, z, A, B, C int32
	g = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	m.StepsLeft = b - 1
	Fn4263(m, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if o == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	q = Fn9649(m, n, h, 8637888, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	e = d - 16
	m.StepsLeft = b - 1
	Fn4263(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if i == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = d - 12
	m.StepsLeft = b - 1
	y = Fn25621(m, i, x, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[36])) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < B {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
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
	u = *(*int32)(unsafe.Add(a, uint32(d-12)))
	*(*int32)(unsafe.Add(a, _consts[36])) = u
	m.StepsLeft = b - 1
	Fn4271(m, e, 8769851)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn12108(m, j, 8769851, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn4271(m, e, 8682362)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4286(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, c, l, n, o, p, h, q, r, s, f, i, t, d, u int32
	var v, j, w, x, y, e, z, A, B int32
	g = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	m.StepsLeft = b - 1
	Fn4263(m, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if o == 8 {
		goto d
	}
	h = 0
e:
	m.StepsLeft = b - 1
	q = Fn9649(m, n, h, 8637888, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	i = f - 16
	m.StepsLeft = b - 1
	Fn4263(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if d == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = m.G0
	e = y - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	if d != 0 {
		goto g
	}
c:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	h = l0 + 16
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(f-12)))
	*(*int32)(unsafe.Add(a, _consts[36])) = u
	m.StepsLeft = b - 1
	Fn4271(m, i, 8769851)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn12108(m, j, 8769851, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+92))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32, int32, int32))(m, d, 5, x, e+12)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4364(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, e, p, q, r, g, h, s, t, i, u, j, v, w, c, x int32
	var d, k, l, y, z, A, B, C, f, D, n, E int32
	o = m.G0
	e = o - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 0
	m.StepsLeft = a - 1
	p = Fn22583(m, e+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(b, _consts[37])))
	if p != 0 {
		goto d
	}
	g = 0
e:
	h = g & 65535
	m.G0 = e + 16
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != 0 {
		goto f
	}
	i = 0
	m.StepsLeft = a - 1
	Fn4263(m, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn11437(m, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	m.StepsLeft = a - 1
	Fn11443(m, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == h {
		goto b
	}
	x = m.G0
	d = x - 16
	m.G0 = d
	if uint32(c) <= 65535 {
		goto h
	}
i:
	n = 0
j:
	m.G0 = d + 16
	m.StepsLeft = a - 1
	Fn9678(m, l1, n)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		c = c + 1
		goto g
	}
a:
	m.StepsLeft = a
	return
d:
	g = r
	goto e
b:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
h:
	k = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = k
	l = d + 12
	m.StepsLeft = a - 1
	y = Fn22583(m, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		f = k
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(b, _consts[37])))
	if uint32(c) < uint32(A) {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = 8
	f = 0
c:
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if D <= 0 {
		n = f
		goto j
	}
	goto i
k:
	B = *(*int32)(unsafe.Add(b, _consts[38]))
	C = *(*int32)(unsafe.Add(b, uint32(B+c<<2)))
	f = C
	goto c
}
func Fn4374(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, g, p, q, r, c, s, t, h, u, e int32
	var v, w, x, d, f, y, z, A int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch i - 1 {
	case 0:
		goto a
	default:
	case 3:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	}
	m.StepsLeft = b - 1
	Fn4341(m, l2, 1, 8552520, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = w
	f = x
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if y != 0 {
		goto h
	}
c:
	d = d + (v<<1&8 ^ 24)
	f = f - 1
	goto g
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	s = Fn4375(m, l2, p-q, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c + h
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	l = Fn4375(m, l2, j-k, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g + 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(o)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, h, u+16, c)
	goto j
h:
	m.StepsLeft = b - 1
	Fn4374(m, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4392(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, y, h, z, i, A, c, e, j, B, k, l, C, n, o, p int32
	var q, D, E, r, f, g, s, t, F, u, G, v, H, w, I, x int32
	var J, K, L int32
	d = 0
	m.StepsLeft = a - 1
	Fn4263(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 1
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z != h {
		goto e
	}
	c = l0 + 48
	e = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch j - 6 {
	case 0:
		goto f
	case 1:
		goto b
	case 2:
		goto g
	default:
	}
	if j != 1 {
		goto b
	}
	r = e
h:
	f = r
	g = 0
c:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = s - 32
	m.StepsLeft = a - 1
	Fn4263(m, t)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = s - 24
	G = *(*int32)(unsafe.Add(b, uint32(u)))
	if G == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	w = Fn4458(m, f, g, t, 1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if w == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(b, uint32(u)))
	J = *(*int32)(unsafe.Add(b, uint32(x)))
	K = *(*int32)(unsafe.Add(b, uint32(J)+92))
	m.StepsLeft = a - 1
	m.T0[K].(func(*base.Module, int32, int32))(m, x, w)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
f:
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	f = e
	g = E
	goto c
d:
	m.StepsLeft = a - 1
	Fn9611(m, n, p, 0, q, o)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	i = 1
	m.StepsLeft = a - 1
	Fn9610(m, i, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = h
	o = d
	p = d
	q = 0
	goto d
b:
	k = 1
	m.StepsLeft = a - 1
	l = Fn9628(m, c, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l != 0 {
		f = e
		g = l
		goto c
	}
	n = 9
	o = c
	p = k
	q = 35
	goto d
g:
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	r = B
	goto h
i:
	v = 0
	m.StepsLeft = a - 1
	Fn12108(m, v, 8549311, v)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn4467(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, H, s, I, t, J, u, d, c, K, j, e, L, v, w, k int32
	var l, x, y, N, O, z, f, A, g, B, P, h, C, Q, D, R int32
	var E, S, T, U, n, o, p, q, r, V, W, F, G, X, Y int32
	i = 0
	m.StepsLeft = a - 1
	Fn4263(m, i)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = 1
	I = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if I != s {
		goto f
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[8]))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if K != 8 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == 0 {
		h = j
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(j)+16))
	if e == c {
		h = j
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if L&1 != 0 {
		goto g
	}
	z = e
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(z)+8))
	A = base.B2i32(f == c)
	if f == c {
		g = A
		goto b
	}
	if f != 0 {
		z = f
		goto h
	}
	g = A
b:
	B = g
i:
	if B == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(b, uint32(d)))
	h = P
e:
	C = h - 24
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if Q != 0 {
		goto j
	}
	D = 0
	m.StepsLeft = a - 1
	Fn12108(m, D, 8778577, D)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
j:
	W = *(*int32)(unsafe.Add(b, uint32(h-20)))
	F = 0
	m.StepsLeft = a - 1
	G = Fn4400(m, W, C, F, F)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if G == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4456(m, G, l1, 1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9611(m, o, q, n, r, p)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	t = 1
	m.StepsLeft = a - 1
	Fn9610(m, t, t)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = 0
	n = u
	o = s
	p = i
	q = i
	r = u
	goto c
d:
	E = 1
	S = *(*int32)(unsafe.Add(b, _consts[8]))
	if S == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(b, _consts[8]))
	U = *(*int32)(unsafe.Add(b, uint32(T)+4))
	n = U + 16
	o = 3
	p = d
	q = E
	r = 0
	goto c
g:
	v = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if v == 0 {
		goto m
	}
	w = v + 1
	k = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = w - 1
	x = 0
	y = base.B2i32(l != x)
	if l == x {
		g = y
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)+288))
	O = *(*int32)(unsafe.Add(b, uint32(N+k)))
	if O != c {
		w = l
		k = k + 4
		goto n
	}
	g = y
	goto b
m:
	B = 0
	goto i
l:
	n = 0
	o = 9
	p = d
	q = E
	r = 18
	goto c
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
}
func Fn4505(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, x, h, y, i, z, c, g, j, A, k, l, B, n, o, p int32
	var q, C, D, r, d, e, s, t, E, u, F, v, G, w, H, I int32
	var J int32
	f = 0
	m.StepsLeft = a - 1
	Fn4263(m, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if y != h {
		goto e
	}
	c = l0 + 48
	g = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch j - 6 {
	case 0:
		goto f
	case 1:
		goto b
	case 2:
		goto g
	default:
	}
	if j != 1 {
		goto b
	}
	r = g
h:
	d = r
	e = 0
c:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = s - 16
	m.StepsLeft = a - 1
	Fn4263(m, t)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = s - 8
	F = *(*int32)(unsafe.Add(b, uint32(u)))
	if F == 0 {
		goto i
	}
	if d|e == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	w = Fn4458(m, d, e, t, 1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if w == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(b, uint32(u)))
	m.StepsLeft = a - 1
	Fn23442(m, I, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
f:
	D = *(*int32)(unsafe.Add(b, uint32(c)))
	d = g
	e = D
	goto c
d:
	m.StepsLeft = a - 1
	Fn9611(m, n, p, 0, q, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	i = 1
	m.StepsLeft = a - 1
	Fn9610(m, i, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = h
	o = f
	p = f
	q = 0
	goto d
b:
	k = 1
	m.StepsLeft = a - 1
	l = Fn9628(m, c, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		d = g
		e = l
		goto c
	}
	n = 9
	o = c
	p = k
	q = 35
	goto d
g:
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	r = A
	goto h
i:
	v = 0
	m.StepsLeft = a - 1
	Fn12108(m, v, 8565751, v)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn4525(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, c, o, p, q, r, h, s, t, u, i, v, f, j, w int32
	var x, y, k, z, d, e, A, l, B int32
	g = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	m.StepsLeft = b - 1
	Fn4263(m, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if q == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	s = Fn9649(m, p, h, 8882249, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4263(m, i-16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if f == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+92))
	m.StepsLeft = b - 1
	k = m.T0[y].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn26283(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(B)
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = l0 + 16
	goto d
e:
	j = 0
	m.StepsLeft = b - 1
	Fn12108(m, j, 8565751, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	base.MemoryCopy(m, l, k, d)
	goto g
}
func Fn4622(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, t, c, u, f, g, v, h, e, i, j, k, w, l, n, o int32
	var p, x, q, y, z, r, s, A, B, C, D, E, F, G, H, I int32
	_ = D
	d = 0
	t = m.G0
	c = t - 208
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+204)) = d
	m.StepsLeft = a - 1
	Fn4263(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	if 2 <= uint32(f) {
		goto f
	}
	if f == 0 {
		goto b
	}
	e = l1 + 48
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+56)))
	if i == 6 {
		goto g
	}
	j = 1
	if i == j {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn9628(m, e, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		r = k
		goto c
	}
	l = 9
	n = j
	o = e
	p = 5
h:
	m.StepsLeft = a - 1
	Fn9611(m, l, n, 0, p, o)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	m.G0 = c + 208
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn21999(m, c, s)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, c, c+204)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn21981(m, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+204))
	*(*int32)(unsafe.Add(b, _consts[36])) = F
	G = *(*int32)(unsafe.Add(b, uint32(c)+204))
	if 0 < G {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4605(m, l2, B, 1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
c:
	s = r + 16
	goto e
b:
	m.StepsLeft = a - 1
	y = Fn4275(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	s = y
	goto e
g:
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	if q != 0 {
		r = q
		goto c
	}
	goto b
f:
	g = 1
	m.StepsLeft = a - 1
	Fn9610(m, 0, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	l = g
	n = h
	o = d
	p = h
	goto h
i:
	m.StepsLeft = a - 1
	Fn4265(m, 0, 8539349)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 1
	goto d
}
func Fn4680(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, w, c, x, i, j, y, e, z, A, k, l, B, f, C, g int32
	var D, n, o, E, F, p, q, r, s, t, u, v, G, H, h, I int32
	var J int32
	d = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	Fn4263(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn9628(m, e, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		f = l
		goto c
	}
	p = e
	q = k
	r = 4
g:
	s = 9
	t = p
	u = r
	v = q
h:
	m.StepsLeft = a - 1
	Fn9611(m, s, v, 0, u, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	I = Fn4681(m, f+16, C, h, l1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	goto d
i:
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = H
	goto b
e:
	j = 1
	m.StepsLeft = a - 1
	Fn9610(m, j, 2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	s = j
	t = d
	u = d
	v = d
	goto h
c:
	C = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if i == 1 {
		goto j
	}
	g = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if D == 4 {
		goto k
	}
	o = 2
	m.StepsLeft = a - 1
	E = Fn9635(m, g, c+12, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto i
	}
	p = g
	q = o
	r = 0
	goto g
f:
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	f = A
	goto c
j:
	h = 0
	goto b
k:
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	h = n
	goto b
}
func Fn5011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, c, f, g, l, h, n, i, j, o, p, d int32
	k = m.G0
	e = k - 16
	m.G0 = e
	c = l2 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if uint32(l3) <= uint32(c) {
		goto c
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if f < 0 {
		goto d
	}
	if f == 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[40]))))
	if n != 0 {
		goto a
	}
	if f != 92 {
		goto e
	}
	i = l2 + 2
	if uint32(l3) <= uint32(i) {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(13 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&13312 == 0) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	d = c
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	d = c
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 4
	m.StepsLeft = b - 1
	o = Fn5013(m, l0, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	d = o
	goto b
d:
	m.StepsLeft = b - 1
	g = Fn5004(m, e+12, l3)
	a = m.M
	b = m.StepsLeft
	if g != 2097151 {
		goto g
	}
	h = 1
h:
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	d = c
	goto b
g:
	m.StepsLeft = b - 1
	l = Fn5014(m, g)
	a = m.M
	b = m.StepsLeft
	h = l
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	d = c
	goto b
f:
	m.StepsLeft = b
	return 0
}
func Fn5154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, o, j, c, d, e, f, k, l, n, g, h, p, b int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	d = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	e = base.I32_extend8_s(d)
	if 0 <= e {
		goto e
	}
	if uint32((e+1)&255) < 130 {
		b = 2097151
		goto a
	}
	if l2 != c {
		f = c
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	b = 3145727
a:
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = l - 65
	if 189 < uint32(n) {
		goto c
	}
	g = k&255*190 + n - 24510
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	if 23749 < uint32(g) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	if h != 2097151 {
		b = h
		goto a
	}
c:
	if base.I32_extend8_s(l) < 0 {
		b = 2097151
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p - 1
	return 2097151
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = o
	k = i
	goto b
e:
	return d
}
func Fn5262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, e, l, f, n, o, p, q, v, r, s, t, c int32
	var d, u, g int32
	if uint32(l3) <= 128 {
		t = l3
		goto b
	}
	if uint32(l3-65377) <= 62 {
		goto d
	}
	h = 1
	if l3 == 165 {
		goto e
	}
	if l3 != 8722 {
		goto f
	}
	i = 65293
g:
	m.StepsLeft = b - 1
	j = Fn5196(m, i)
	a = m.M
	b = m.StepsLeft
	if 8835 < uint32(j) {
		goto h
	}
	k = j
i:
	e = k & 65535
	if e == 65535 {
		goto j
	}
	l = 2
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+l) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	n = e & 65535
	if uint32(n) < 5828 {
		goto l
	}
	o = 193
m:
	p = 188
	q = base.I32_div_u_s(n, p)
	v = o + q
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	r = e - q*p
	if uint32(r&65535) < 63 {
		goto n
	}
	s = 65
o:
	c = l
	d = s + r
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(d)
	g = c
c:
	m.StepsLeft = b
	return base.I32_extend8_s(g)
b:
	c = 1
	d = t
	goto a
d:
	t = l3 - -64
	goto b
e:
	c = h
	d = 92
	goto a
f:
	if l3 != 8254 {
		i = l3
		goto g
	}
	c = h
	d = 126
	goto a
h:
	k = -1
	goto i
j:
	g = 255
	goto c
k:
	g = 254
	goto c
l:
	o = 129
	goto m
n:
	s = 64
	goto o
}
func Fn5433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, l, n, i, o, p, q, r, c, s, t, u, v, w, d int32
	var x, y, z, j, A, B, e, C, D, k, E, F, G, f int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if g != 62 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3645
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = r
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s == t {
		k = c
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if u&16 == 0 {
		goto e
	}
	d = c
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if x&1 != 0 {
		goto g
	}
	j = d
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e != 0 {
		k = e
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if D != 0 {
		f = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
b:
	m.StepsLeft = b
	return f
i:
	m.StepsLeft = b - 1
	F = Fn5343(m, l0, 8838633, 2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3720
	f = l1
	goto b
d:
	if g != 93 {
		goto i
	}
	h = 1
	m.StepsLeft = b - 1
	l = Fn5343(m, l0, l1, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto j
	}
	i = l1 + h
k:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
j:
	i = l2
	goto k
c:
	base.MemoryFill(m, k, int32(0), int32(48))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = E
	m.StepsLeft = b
	return l1 + 1
e:
	m.StepsLeft = b - 1
	Fn5337(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = w
	goto f
g:
	m.StepsLeft = b - 1
	Fn5338(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = z
	goto h
}
func Fn5473(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, E, c, h, i, q, r, s, t, u, F, j, k, G, v, l int32
	var f, w, x, y, z, H, n, o, I, A, g, p, J, B, K, C int32
	var D, L, d int32
	e = 0
	E = m.G0
	c = E - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if i == e {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	r = i - 1
	s = *(*int32)(unsafe.Add(b, uint32(q+r<<2)))
	if s == 75567552 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(b, uint32(t)+8))
	F = *(*int32)(unsafe.Add(b, uint32(t)))
	j = u<<2 + F - 4
	k = u
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(b, uint32(j)))
	if s != G {
		j = j - 4
		k = k - 1
		goto c
	}
	v = 1
e:
	if v != 0 {
		d = e
		goto a
	}
	l = i<<2 + q - 4
	f = r
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto b
	}
	w = l - 4
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x == 75567552 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(b, uint32(y)+8))
	H = *(*int32)(unsafe.Add(b, uint32(y)))
	n = z<<2 + H - 4
	o = z
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(n)))
	if x != I {
		n = n - 4
		o = o - 1
		goto g
	}
	A = 1
i:
	if A == 0 {
		l = w
		f = f - 1
		goto f
	}
b:
	base.MemoryFill(m, c, int32(0), int32(48))
	g = l
	p = f
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if uint32(J) <= uint32(p) {
		goto k
	}
	B = *(*int32)(unsafe.Add(b, uint32(g)))
	K = *(*int32)(unsafe.Add(b, uint32(B)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = B
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = K
	C = 2
	m.StepsLeft = a - 1
	D = Fn5448(m, l0, c, C)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto l
	}
	if D == 0 {
		d = C
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = D
	g = g + 4
	p = p + 1
	goto j
a:
	m.G0 = c + 48
	m.StepsLeft = a
	return d
d:
	v = 0
	goto e
h:
	A = 0
	goto i
k:
	d = 0
	goto a
l:
	m.StepsLeft = a
	return 0
}
func Fn5539(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, c, g, l, h, n, e, d, o, p, i, q int32
	var j int64
	f = *(*int32)(unsafe.Add(a, _consts[42]))
	if f != 0 {
		goto d
	}
e:
	j = 0
	*(*int64)(unsafe.Add(a, _consts[43])) = j
	*(*int64)(unsafe.Add(a, _consts[44])) = j
	*(*int32)(unsafe.Add(a, _consts[45])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[46]))
	if c != 0 {
		goto f
	}
g:
	e = 0
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(e)
	*(*uint16)(unsafe.Add(a, _consts[48])) = uint16(e)
	*(*int32)(unsafe.Add(a, _consts[49])) = e
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(e)
	d = *(*int32)(unsafe.Add(a, _consts[51]))
	if d != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn9523(m, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int64)(unsafe.Add(a, _consts[42])) = 0
		goto e
	}
b:
	m.StepsLeft = b
	return 0
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	h = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	if g&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
	goto g
j:
	m.StepsLeft = b - 1
	Fn26296(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if o&64 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	i = p - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11496(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	goto i
}
func Fn5612(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, i, f, q, r, g, j, k, d, e, s, l, t int32
	var u, v, h, w, x int32
	_ = u
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[51]))
	if i != 0 {
		h = i
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn9549(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11433(m, f, 80, 3776, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 58500080
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	d = Fn26283(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto g
	}
h:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	u = Fn11482(m, f, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = g + 4
	goto e
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	x = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto c
f:
	*(*int32)(unsafe.Add(a, _consts[51])) = f
	h = f
	goto b
g:
	base.MemoryCopy(m, l, k, d)
	goto h
}
func Fn5885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, i, o, p, e, f, g, h, d, j, q, r, s int32
	var t, u, v, w, x, y int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	i = l1 << 1
	m.StepsLeft = c - 1
	o = Fn5590(m, l2, b+12, b+8, i)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	e = l0
	f = l1
	g = i - 2
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(d) <= 65535 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r
	m.StepsLeft = c - 1
	Fn5877(m, d, 4056, l2)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	m.StepsLeft = c - 1
	v = Fn5590(m, l2, b+12, b+8, g)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
f:
	e = e + 4
	f = f - 1
	g = g - 2
	goto c
e:
	j = 8
	q = d<<(uint(j)%32) | int32(uint32(d&65280)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 2
	goto f
}
func Fn5888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var j, k, v, l, n, d, c, b, o, w, x, p, y, z, q, r int32
	var s, g, t, u, A, f, h, i, B int32
	j = l2 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = v & -4
	n = k + l
	d = 0
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		c = k + d
		b = l2 + d
		if base.B2i32(uint32(n) <= uint32(c))|base.B2i32(uint32(j) <= uint32(b)) == 0 {
			o = -1
			w = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
			x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			p = w<<16 | x<<24
			y = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
			z = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
			q = p | (y | z<<8)
			if 4294965248 <= uint32(q-57344) {
				r = o
			} else {
				r = q
			}
			if 1114112 <= uint32(p) {
				s = o
			} else {
				s = r
			}
			*(*int32)(unsafe.Add(a, uint32(b))) = s
			d = d + 4
			continue
		}
		break
		break
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != l {
		f = c
		h = b
		i = g
	} else {
		t = 0
		if base.B2i32(g&3 == t)|base.B2i32(uint32(j) <= uint32(b)) == t {
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			u = *(*int32)(unsafe.Add(a, uint32(l1)))
			A = *(*int32)(unsafe.Add(a, uint32(l0)))
			f = u + A
			h = b + 4
			i = u
		} else {
			f = n
			h = b
			i = g
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B - f + i
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = e
	return (h - l2) >> 2
}
func Fn5889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var j, k, v, l, n, d, c, b, o, w, x, p, y, z, q, r int32
	var s, g, t, u, A, f, h, i, B int32
	j = l2 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = v & -4
	n = k + l
	d = 0
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		c = k + d
		b = l2 + d
		if base.B2i32(uint32(n) <= uint32(c))|base.B2i32(uint32(j) <= uint32(b)) == 0 {
			o = -1
			w = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
			x = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
			p = w<<24 | x<<16
			y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			z = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
			q = p | (y | z<<8)
			if 4294965248 <= uint32(q-57344) {
				r = o
			} else {
				r = q
			}
			if 1114112 <= uint32(p) {
				s = o
			} else {
				s = r
			}
			*(*int32)(unsafe.Add(a, uint32(b))) = s
			d = d + 4
			continue
		}
		break
		break
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != l {
		f = c
		h = b
		i = g
	} else {
		t = 0
		if base.B2i32(g&3 == t)|base.B2i32(uint32(j) <= uint32(b)) == t {
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			u = *(*int32)(unsafe.Add(a, uint32(l1)))
			A = *(*int32)(unsafe.Add(a, uint32(l0)))
			f = u + A
			h = b + 4
			i = u
		} else {
			f = n
			h = b
			i = g
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B - f + i
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = e
	return (h - l2) >> 2
}
func Fn6192(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, k, g, l, n, o, d, p, q, r, h, s, c, t, u int32
	var v, i, w, e, x, y int32
	_, _ = j, l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if f != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn6190(m, l0+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	if q&256 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if c != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	j = Fn9425(m, f, 3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	l = Fn9425(m, g, 3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto g
h:
	m.StepsLeft = b - 1
	Fn26296(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto c
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	i = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	if u&256 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	goto j
m:
	m.StepsLeft = b - 1
	Fn26296(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	if x&1 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn9523(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn26296(m, e)
	a = m.M
	b = m.StepsLeft
	goto o
}
func Fn6243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, h, i, e, j, f, g, c, b, k int32
	var l, n, o, p, q, r, s int64
	d = 0
	base.MemoryFill(m, l2, d, int32(144))
	if l3 == d {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+106)))
		if h&8 == 0 {
			l = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
			*(*int64)(unsafe.Add(a, uint32(l2)+48)) = l
			i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			e = i&511 | 32768
			*(*int32)(unsafe.Add(a, uint32(l2)+24)) = e
			n = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
			*(*int64)(unsafe.Add(a, uint32(l2)+88)) = n
			c = e
			b = l1 + 4
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			f = j&511 | 16384
			*(*int32)(unsafe.Add(a, uint32(l2)+24)) = f
			o = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
			*(*int64)(unsafe.Add(a, uint32(l2)+88)) = o
			c = f
			b = l1 + 4
		}
	} else {
		g = 16895
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = g
		p = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+172)))
		*(*int64)(unsafe.Add(a, uint32(l2)+88)) = p
		c = g
		b = l0 + 172
	}
	q = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = q
	r = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = r
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if k&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = c & 65389
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = -1
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l2))) = 12
	if l3 == 0 {
		s = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+104)))
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = s
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = -1
	return
}
func Fn6558(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, E, c, n, F, G, o, H, p, I, q, J, r, i, K, s int32
	var e, L, t, u, j, k, v, w, N, O, x, f, y, g, z, P int32
	var d, Q, R, S, T, U, V, W, h, X, Y, A, B, C, D, Z int32
	_ = R
	l = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if c == l {
		goto f
	}
	p = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != p {
		goto g
	}
	i = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K != 8 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if c != e {
		goto h
	}
	d = s
i:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q < 0 {
		goto j
	}
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if U&64 != 0 {
		goto l
	}
	h = d
m:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	if n != 0 {
		goto n
	}
o:
	o = 0
	m.StepsLeft = b - 1
	Fn12108(m, o, 8466016, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	F = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = *(*int32)(unsafe.Add(a, _consts[52]))
	if F == G {
		goto b
	}
	goto o
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn9611(m, B, D, A, 0, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
g:
	q = 1
	m.StepsLeft = b - 1
	Fn9610(m, q, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	A = r
	B = p
	C = l
	D = r
	goto e
d:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = Y + 16
	B = 3
	C = i
	D = 1
	goto e
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if L&1 != 0 {
		goto p
	}
	x = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(f == c)
	if f == c {
		g = y
		goto c
	}
	if f != 0 {
		x = f
		goto q
	}
	g = y
c:
	z = g
r:
	if z == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	d = P
	goto i
p:
	t = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if t == 0 {
		goto s
	}
	u = t + 1
	j = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = u - 1
	v = 0
	w = base.B2i32(k != v)
	if k == v {
		g = w
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+288))
	O = *(*int32)(unsafe.Add(a, uint32(N+j)))
	if O != c {
		u = k
		j = j + 4
		goto t
	}
	g = w
	goto c
s:
	z = 0
	goto r
j:
	m.StepsLeft = b - 1
	R = Fn11703(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T < 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = b - 1
	V = Fn11697(m, d)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	h = W
	goto m
}
func Fn6623(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, h, p, f, q, r, s, t, u, g, v, i int32
	var d, e, w, j, x int32
	_ = t
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	n = Fn9648(m, l, 8870420, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	f = Fn11431(m, 75656980, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn12033(m, g+32)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	d = Fn26283(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto d
	}
e:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(h-16))) = f
	*(*int64)(unsafe.Add(a, uint32(h-12))) = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	t = Fn10176(m, s, 0, 8428704, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
d:
	base.MemoryCopy(m, j, i, d)
	goto e
}
func Fn6667(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, F, u, G, e, c, H, f, I, g, J, v, w, j, k int32
	var x, y, K, L, z, h, A, i, B, N, l, C, O, n, o, p int32
	var q, r, P, D, E, Q, R, s, S, T int32
	d = 0
	t = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != t {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[53]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto g
	}
	l = c
h:
	C = 1
	if l == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = 3
	o = e
	p = C
	q = O + 16
	r = 0
c:
	m.StepsLeft = b - 1
	Fn9611(m, n, p, q, r, o)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	D = f - 32
	E = f - 12
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if Q != 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(f-8))) = 3
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(f-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	T = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(E))) = T
	m.StepsLeft = b
	return
f:
	u = 1
	m.StepsLeft = b - 1
	Fn9610(m, u, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		n = t
		o = d
		p = d
		q = d
		r = 0
		goto c
	}
d:
	m.StepsLeft = b
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if g == c {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if J&1 != 0 {
		goto k
	}
	z = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(h == c)
	if h == c {
		i = A
		goto b
	}
	if h != 0 {
		z = h
		goto l
	}
	i = A
b:
	B = i
m:
	if B != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[53]))
	l = N
	goto h
k:
	v = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if v == 0 {
		goto n
	}
	w = v + 1
	j = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		i = y
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+288))
	L = *(*int32)(unsafe.Add(a, uint32(K+j)))
	if L != c {
		w = k
		j = j + 4
		goto o
	}
	i = y
	goto b
n:
	B = 0
	goto m
i:
	n = 9
	o = e
	p = C
	q = d
	r = 18
	goto c
j:
	m.StepsLeft = b - 1
	Fn12033(m, D)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn6801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var f, v, w, k, g, h, l, i, n, o, p, x, q, j, y, z int32
	var A, r, B, s, c, d, C, D, E, t, F, G, u, H, I, e int32
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(v) <= uint32(w) {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(k-257) < 4294967040 {
		goto b
	}
	g = k
	h = l2 + 16
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 0
	if g == l {
		p = l
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	n = 255
	if base.B2i32(base.B2i32(uint32((i&223-65)&n) < 26)|base.B2i32(uint32((i-48)&n) < 10) == 0)&base.B2i32(i&254 != 44) != 0 {
		goto b
	}
	o = 1
	g = g - o
	h = h + o
	goto d
a:
	m.StepsLeft = b
	return e
e:
	if p == -1 {
		e = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(q)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(x+(j+y<<1)-4086) < 4294963199 {
		e = f
		goto a
	}
	if j != 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	r = l0 + A
	B = 47
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(B)
	s = l2 + 16
	c = r + 6
	d = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d < C {
		goto i
	}
	t = c - 5
	F = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(t))) = G
	u = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if u != 0 {
		goto j
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c+H))) = uint8(I)
	e = l0
	goto a
c:
	goto e
b:
	p = -1
	goto c
f:
	base.MemoryCopy(m, l0, q+16, j)
	goto g
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d+s))))
	E = 47
	*(*uint8)(unsafe.Add(a, uint32(c-4))) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c-5))) = uint8(D)
	c = c + 2
	d = d + 1
	goto h
j:
	base.MemoryCopy(m, c, s, u)
	goto k
}
func Fn6837(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, t, u, v, e, w, g, h, x, i, j, k, y int32
	var l, n, d, z, o, f, p, A, B, C, D, E, F int32
	q = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(q)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 14
	m.StepsLeft = b - 1
	u = Fn9648(m, t, 8827771, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if w == 1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e-72)))
	if i != 0 {
		goto f
	}
g:
	k = 0
	m.StepsLeft = b - 1
	Fn12108(m, k, 8769615, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(e-68)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+24)))
	m.StepsLeft = b - 1
	C = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	m.StepsLeft = b - 1
	Fn6838(m, p, E, base.B2i32(B == 2), l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n == 0 {
		goto d
	}
	d = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z == 1 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o != 0 {
		d = o
		goto j
	}
d:
	f = 0
l:
	if f != 0 {
		p = f
		goto c
	}
	goto h
e:
	g = *(*int32)(unsafe.Add(a, uint32(e-68)))
	if g != 0 {
		goto i
	}
	h = 0
	m.StepsLeft = b - 1
	Fn12108(m, h, 8769615, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		p = j
		goto c
	}
	goto g
k:
	f = d
	goto l
}
func Fn6901(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, d, s, t, u, h, v, w, x, e, i int32
	var y, j, k, f, g, l, z, A, B, C, D, E int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	q = Fn9648(m, p, 8824609, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch s - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	m.StepsLeft = b - 1
	Fn9616(m, 1, 34, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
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
	i = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	j = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if j == 0 {
		goto b
	}
	k = 0
	f = k
	g = k
	l = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(g) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+288))
	A = *(*int32)(unsafe.Add(a, uint32(z+f)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	Fn6900(m, i, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+272))
	f = f + 4
	g = g + 1
	l = D
	goto f
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e = x
	goto c
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	h = Fn6899(m, t, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h != 0 {
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn7069(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, d, g, q, h, r, e, i, c, s, t, j, u, k, v int32
	var l, w, x, y, z, A, B, C, f, D, E, n, F int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = d - 4128
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == 0 {
		goto c
	}
	e = d - 4168
	i = d - 4096
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != 0 {
		goto d
	}
	l = 1
	m.StepsLeft = b - 1
	w = Fn7070(m, e, l, l, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if D&64 != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
	n = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	m.StepsLeft = b - 1
	Fn7065(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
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
	h = 0
	m.StepsLeft = b - 1
	Fn12108(m, h, 8769851, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	j = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	m.StepsLeft = b - 1
	Fn7065(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = d - 4088
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	m.StepsLeft = b
	return
h:
	j = 6
	goto i
e:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	z = Fn9433(m, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7071(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b
	return
f:
	n = 6
	goto g
}
func Fn7146(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, f, n, o, g, p, q, r, s, t, u, v int32
	var w, d, x, h, y, z, A, i, B, C, D, E, F, G, H, I int32
	var J, K, L, N int32
	_, _, _, _ = r, y, E, L
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e - 24
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	g = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	q = *(*int32)(unsafe.Add(a, uint32(e-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	r = Fn11482(m, g, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	v = Fn11437(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	d = o
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	E = Fn11482(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn11747(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn11525(m, G, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	L = Fn11482(m, K, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	h = d + 8
	m.StepsLeft = b - 1
	y = Fn11482(m, x, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if A != 0 {
		goto f
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d = C
	goto c
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	goto g
}
func Fn7180(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, j, k, l, n, o, e, p, q, r, s, t, c, u, g int32
	var v, w, x, d, y, h, z, A, B, C int32
	var D, E int64
	_ = r
	if l1 == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j == 4 {
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn7176(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[32]))
	if o != 0 {
		goto b
	}
	e = l
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(p) <= uint32(e) {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = t + e<<4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if u != 0 {
		goto g
	}
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if w != 0 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = E
b:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8410438, f)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = k
	goto e
f:
	q = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	r = Fn10155(m, q, 8729337, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = D
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11377(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn12032(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn7339(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, j, w, p, x, y, z, A, B, C, D, E, F, G, H int32
	var q, f, k, l, I, h, r, g, J, n, o, s, t, d, i, K int32
	var L, u, e, N, O, P, Q, R int32
	_, _, _ = G, O, Q
	v = m.G0
	c = v - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(j-48)))
	if w == -1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	z = Fn9648(m, y, 8870420, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == -1 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j-39))))
	if B&1 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(j-16)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < k {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k <= 47 {
		goto g
	}
h:
	h = f + 16
	r = c + 28
	g = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	n = base.B2i32(J == 45)
	o = int32(*(*int8)(unsafe.Add(a, uint32(h+n))))
	if base.B2i32(o == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		e = g
		goto a
	}
	s = l - n
	t = 10
	if base.B2i32(t < s)|base.B2i32(s == t)&base.B2i32(51 <= o) != 0 {
		e = g
		goto a
	}
	d = o - 48
	i = n + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	if l == i {
		goto j
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	u = (L - 48) & 255
	if 9 < uint32(u) {
		e = g
		goto a
	}
	d = d*10 + u
	i = i + 1
	goto i
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	p = 0
	m.StepsLeft = b - 1
	Fn12108(m, p, 8792987, p)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	F = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	G = Fn10176(m, F, 0, 9007946, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto b
d:
	m.StepsLeft = b - 1
	Q = Fn11490(m, q, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto b
g:
	if k != 45 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((I-58)&255) < 246 {
		goto d
	}
	goto h
k:
	if e == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	O = Fn11493(m, q, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	goto b
a:
	goto k
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if K == 45 {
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
	*(*int32)(unsafe.Add(a, uint32(r))) = 0 - d
	goto m
}
func Fn7506(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, j, p, q, d, r, e, s, f, t, u, c, g, v, k, w int32
	var h, x int32
	var y, z, A, i int64
	var l, n, B float64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch o - 4 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	m.StepsLeft = b - 1
	t = Fn11897(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	if t < 0 {
		goto g
	}
	c = l2
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if k&65280 != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return
k:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(l, base.F64_convert_i32_s(s)) != 0 {
		goto l
	}
	f = l2
m:
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	h = f
	i = A
	goto a
c:
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(n, B) != 0 {
		goto n
	}
	e = l2
o:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	h = e
	i = z
	goto a
p:
	n = base.F64_convert_i32_s(j)
	goto c
e:
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch r - 4 {
	case 0:
		goto k
	case 1:
		n = l
		goto c
	default:
		goto b
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch p - 4 {
	case 0:
	case 1:
		goto p
	default:
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < q {
		goto q
	}
	d = l2
r:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	h = d
	i = y
	goto a
q:
	d = l1
	goto r
n:
	e = l1
	goto o
l:
	f = l1
	goto m
f:
	m.StepsLeft = b
	return
g:
	c = l1
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	goto j
}
func Fn7508(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, j, p, q, d, r, e, s, f, t, u, c, g, v, k, w int32
	var h, x int32
	var y, z, A, i int64
	var l, n, B float64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch o - 4 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	m.StepsLeft = b - 1
	t = Fn11897(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	if t < 0 {
		goto g
	}
	c = l1
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if k&65280 != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return
k:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(l, base.F64_convert_i32_s(s)) != 0 {
		goto l
	}
	f = l2
m:
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	h = f
	i = A
	goto a
c:
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(n, B) != 0 {
		goto n
	}
	e = l2
o:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	h = e
	i = z
	goto a
p:
	n = base.F64_convert_i32_s(j)
	goto c
e:
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch r - 4 {
	case 0:
		goto k
	case 1:
		n = l
		goto c
	default:
		goto b
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch p - 4 {
	case 0:
	case 1:
		goto p
	default:
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < q {
		goto q
	}
	d = l1
r:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	h = d
	i = y
	goto a
q:
	d = l2
	goto r
n:
	e = l1
	goto o
l:
	f = l1
	goto m
f:
	m.StepsLeft = b
	return
g:
	c = l2
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	goto j
}
func Fn7613(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, v, c, w, x, o, p, y, d, q, z, A, r, s int32
	var t, B, e, f, g, h, C, i, j, D, E, u int32
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto f
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto g
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn9628(m, c, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto c
	}
	e = 9
	f = c
	g = 4
	h = o
d:
	m.StepsLeft = a - 1
	Fn9611(m, e, h, 0, g, f)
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
	j = Fn7611(m, d+16, z, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
i:
	i = base.B2i32(t != 0)
	goto b
e:
	i = 0
	goto b
f:
	n = 1
	m.StepsLeft = a - 1
	Fn9610(m, n, 2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		e = n
		f = k
		g = 0
		h = k
		goto d
	}
a:
	m.StepsLeft = a
	return
c:
	q = 1
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if l == q {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch A - 2 {
	case 0:
		goto e
	case 1:
		i = q
		goto b
	default:
	}
	r = 2
	s = l0 - -64
	m.StepsLeft = a - 1
	t = Fn9632(m, s, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if t != 2 {
		goto i
	}
	e = 9
	f = s
	g = r
	h = 2
	goto d
g:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	d = x
	goto c
h:
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	E = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if E&64 != 0 {
		goto j
	}
	u = 262
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = u
	m.StepsLeft = a
	return
j:
	u = 6
	goto k
}
func Fn7631(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, h, u, i, v, f, w, j, k, x, y, l, n, o, p int32
	var z, A, g, q, r, B, C, d, e, D, s, E int32
	_ = B
	t = m.G0
	c = t - 48
	m.G0 = c
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto c
	}
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto d
	}
	k = 1
	m.StepsLeft = b - 1
	x = Fn9635(m, f, c+44, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	l = k
	n = f
	o = 9
f:
	p = 0
	m.StepsLeft = b - 1
	Fn9611(m, o, l, p, p, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	q = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = base.I32_rotr(g, int32(24))&q | base.I32_rotr(g&q, int32(8))
	r = 40
	m.StepsLeft = b - 1
	B = Fn26137(m, 1, c+r, c, r)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn26283(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	s = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+s))) = uint8(E)
	goto g
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g = A
	goto b
c:
	i = 1
	m.StepsLeft = b - 1
	Fn9610(m, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		l = 0
		n = 0
		o = h
		goto f
	}
a:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	g = j
	goto b
h:
	base.MemoryCopy(m, s, c, d)
	goto i
}
func Fn7954(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, f, h, e, i, g, o, d, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	_, _, _, _, _, _, _, _ = l, q, t, v, y, A, C, F
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	k = *(*int32)(unsafe.Add(b, _consts[58]))
	if k == 0 {
		goto d
	}
e:
	f = 0
	if f < l0 {
		goto f
	}
	h = f
g:
	e = f
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != h {
		goto i
	}
	E = *(*int32)(unsafe.Add(b, _consts[58]))
	if E == 0 {
		goto j
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	l = Fn9165(m, 8947300, 14)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	h = l0
	goto g
i:
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i + 4
	g = *(*int32)(unsafe.Add(b, uint32(i)))
	if g != 0 {
		goto k
	}
l:
	d = 9061882
m:
	p = *(*int32)(unsafe.Add(b, _consts[58]))
	if p == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	x = Fn26283(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	y = Fn9165(m, d, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e < l0-1 {
		goto o
	}
	m.StepsLeft = a - 1
	C = Fn9165(m, 9104214, 1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	e = e + 1
	goto h
k:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if o != 0 {
		d = g
		goto m
	}
	goto l
n:
	m.StepsLeft = a - 1
	q = Fn9165(m, 8931856, 4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn26283(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn9165(m, d, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn9165(m, 8931861, 5)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
o:
	m.StepsLeft = a - 1
	A = Fn9165(m, 9059166, 4)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = a - 1
	F = Fn9165(m, 9087259, 6)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8039(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, g, r, h, s, i, d, t, j, u, v, k, l, n, o int32
	var w, x, e, y, f, p int32
	var z float64
	q = m.G0
	c = q - 16
	m.G0 = c
	g = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != g {
		goto d
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t&254 == 4 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	u = Fn9639(m, d, c+12, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto f
	}
	k = j
	l = d
	n = 9
	o = 22
g:
	m.StepsLeft = b - 1
	Fn9611(m, n, k, 0, o, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if y == 4 {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_abs(z)
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = x
	goto c
d:
	h = 1
	m.StepsLeft = b - 1
	Fn9610(m, h, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		i = 0
		k = i
		l = 0
		n = g
		o = i
		goto g
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = d
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != -2147483648 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		p = f >> 31
		*(*int32)(unsafe.Add(a, uint32(l1))) = f ^ p - p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4746794007248502784
	goto a
}
func Fn8057(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var r, L, s, N, t, l, O, u, P, v, w, x, y, Q, z, i int32
	var R, n, d, g, b, A, B, j, C, D, E, e, F, G, o, H float64
	var p, f, I, k, J, S, T, q float64
	var h, K int64
	r = 1
	L = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if L != r {
		goto h
	}
	l = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if O == 5 {
		goto i
	}
	u = 1
	m.StepsLeft = a - 1
	n = Fn9638(m, l, u)
	c = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if base.F64_eq(n, n) != 0 {
		d = n
		goto c
	}
	v = u
	w = l
	x = 9
	y = 20
j:
	m.StepsLeft = a - 1
	Fn9611(m, x, v, 0, y, w)
	c = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	z = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>52)) & 2047
	if uint32(z) <= 1023 {
		goto k
	}
	if uint32(z) <= 1048 {
		goto l
	}
	m.StepsLeft = a - 1
	T = Fn26194(m, d)
	c = m.M
	a = m.StepsLeft
	q = base.F64_add(T, float64(0.6931471805599453))
d:
	*(*float64)(unsafe.Add(c, uint32(l1))) = q
	m.StepsLeft = a
	return
h:
	s = 1
	m.StepsLeft = a - 1
	Fn9610(m, s, s)
	c = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		t = 0
		v = t
		w = 0
		x = r
		y = t
		goto j
	}
b:
	m.StepsLeft = a
	return
i:
	R = *(*float64)(unsafe.Add(c, uint32(l)))
	d = R
	goto c
k:
	g = base.F64_add(d, float64(-1))
	b = base.F64_add(g, base.F64_sqrt(base.F64_add(base.F64_mul(g, g), base.F64_add(g, g))))
	A = float64(0)
	h = base.I64_reinterpret_f64(b)
	if h <= 4601133429810003967 {
		goto m
	}
	if uint64(h) <= 9218868437227405311 {
		goto e
	}
	k = b
a:
	q = k
	goto d
f:
	k = I
	goto a
g:
	o = base.F64_div(e, base.F64_add(e, float64(2)))
	H = base.F64_mul(e, base.F64_mul(e, float64(0.5)))
	p = base.F64_mul(o, o)
	f = base.F64_mul(p, p)
	I = base.F64_add(base.F64_mul(F, float64(0.6931471803691238)), base.F64_add(e, base.F64_sub(base.F64_add(base.F64_mul(o, base.F64_add(H, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(p, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), G), H)))
	goto f
e:
	B = float64(1)
	j = base.F64_add(b, B)
	K = base.I64_reinterpret_f64(j)
	i = base.I32_wrap_i64(int64(uint64(K)>>32)) + 614242
	if 1074790399 < uint32(i) {
		goto n
	}
	C = base.F64_sub(b, base.F64_add(j, float64(-1)))
o:
	if uint32(i) <= 1129316351 {
		goto p
	}
	D = float64(0)
q:
	E = base.F64_convert_i32_s(int32(uint32(i)>>20) - 1023)
	e = base.F64_add(base.F64_reinterpret_i64(K&4294967295|base.I64_extend_i32_u(i&1048575+1072079006)<<32), float64(-1))
	F = E
	G = base.F64_add(base.F64_mul(E, float64(1.9082149292705877e-10)), D)
	goto g
m:
	if 13830554455654793216 <= uint64(h) {
		goto r
	}
	if uint32(base.I32_wrap_i64(int64(uint64(h)>>31))) < 2034237440 {
		goto s
	}
	if 13822319959671308288 <= uint64(h) {
		goto e
	}
	e = b
	F = A
	G = A
	goto g
r:
	if base.F64_eq(b, float64(-1)) != 0 {
		I = math.Float64frombits(uint64(0xfff0000000000000))
		goto f
	}
	k = base.F64_div(base.F64_sub(b, b), float64(0))
	goto a
s:
	k = b
	goto a
n:
	C = base.F64_add(base.F64_sub(b, j), B)
	goto o
p:
	D = base.F64_div(C, j)
	goto q
l:
	J = float64(-1)
	m.StepsLeft = a - 1
	S = Fn26194(m, base.F64_add(base.F64_add(d, d), base.F64_div(J, base.F64_add(d, base.F64_sqrt(base.F64_add(base.F64_mul(d, d), J))))))
	c = m.M
	a = m.StepsLeft
	q = S
	goto d
}
func Fn8172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, r, s, c, f, k, t, u, e, l, n, v, g, w, h, x int32
	var y, z, d, i, A, o, B, p, C, q int32
	j = 0
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = s
	f = r
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		q = j
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if t&4 != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = u
	l = c + 24
h:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if n == 0 {
		goto a
	}
	if n == 10 {
		goto i
	}
	g = c
j:
	if e == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g)+8)))
	if w != 7 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if x&4 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(h)+20))
	z = *(*int32)(unsafe.Add(b, uint32(h)+16))
	d = z
	i = y * 24
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if A == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(d+20)))
	if o == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn9470(m, l0, e+16, o+16, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
d:
	p = 24
	d = d + p
	i = i - p
	goto k
b:
	m.StepsLeft = a
	return q
l:
	m.StepsLeft = a - 1
	Fn12112(m, 8680179, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	q = -1
	goto b
g:
	e = k
	l = c + 16
	goto h
c:
	goto l
a:
	c = l
	f = f - 1
	k = e
	goto f
i:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	g = v + 8
	goto j
e:
	m.StepsLeft = a
	return 0
}
func Fn8178(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, f, s, g, t, h, i, j, u, k, l, n, o, v, d int32
	var w, x, y, z, e, A, B, C, D, p, E, q, F, G int32
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != f {
		goto d
	}
	i = l0 + 48
	j = 9
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == j {
		goto e
	}
	k = 14
	l = j
	n = i
	o = 1
f:
	m.StepsLeft = a - 1
	Fn9611(m, l, o, 0, k, n)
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
e:
	m.StepsLeft = a - 1
	d = Fn8170(m, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	y = Fn11434(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	if A != 6011 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	Fn9715(m, B, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9667(m, l1, 8598613, 12, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	p = d + 8
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d)+17)))
	if E != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn9667(m, l1, 8494001, 7, p)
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
	Fn9610(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = 0
		k = h
		l = f
		n = 0
		o = h
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn9617(m, 1, 8422906, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
h:
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	F = *(*int32)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(q))) = F + 1
	goto i
}
func Fn8411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var f, n, h, g, o, e, p, b, i, c, j, k, l, q, u, v int32
	var r, w, s, t int32
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if f == 45 {
		goto d
	}
	n = 2147483647
	if f != 43 {
		h = l0
		g = n
		goto a
	}
	h = l0 + 1
	g = n
a:
	o = h - 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = o + 1
	p = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if p == 48 {
		o = e
		goto e
	}
	i = 0
	j = 0
	l = p
	b = i
	c = j
	k = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32((k-48)&255) <= 9 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
i:
	if 10 < b {
		goto b
	}
	if b == 10 {
		goto j
	}
	if uint32(c) <= uint32(g) {
		goto c
	}
b:
	r = 0
	m.StepsLeft = a - 1
	Fn9110(m, r, 2, 8729186, r)
	d = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto k
	}
	if f == 45 {
		goto l
	}
	s = 2147483647
m:
	m.StepsLeft = a
	return s
d:
	h = l0 + 1
	g = -2147483648
	goto a
g:
	q = 1
	u = int32(*(*uint8)(unsafe.Add(d, uint32(b+e+q))))
	i = b + q
	j = c*10 + k - 48
	l = u
	b = i
	c = j
	k = l
	goto f
h:
	*(*int32)(unsafe.Add(d, uint32(l1))) = b + e
	goto i
c:
	if f == 45 {
		goto n
	}
	t = c
o:
	m.StepsLeft = a
	return t
j:
	v = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if base.B2i32(uint32(g) < uint32(c))|base.B2i32(50 < uint32(v)) != 0 {
		goto b
	}
	goto c
k:
	m.StepsLeft = a
	return 0
l:
	s = -2147483648
	goto m
n:
	t = 0 - c
	goto o
}
func Fn8686(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, i, A, j, e, c, B, p, q, k, l, r, s, C, D, t int32
	var f, u, g, v, E, F, w, x, h, G, n, H, I, J, d, o int32
	var K, L, y, N, O, P, Q, R int32
	_ = O
	z = m.G0
	i = z - 16
	m.G0 = i
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[32]))
	if j == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c = *(*int32)(unsafe.Add(a, _consts[59]))
	if e != c {
		goto d
	}
	w = j
	x = c
e:
	m.StepsLeft = b - 1
	h = Fn9742(m, x, w, 8487091, 6, 1, i)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	I = *(*int32)(unsafe.Add(a, uint32(n)+16))
	J = *(*int32)(unsafe.Add(a, uint32(n)+20))
	d = I
	o = J
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn12033(m, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if B&1 != 0 {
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
		goto c
	}
	if f != 0 {
		t = f
		goto i
	}
	g = u
c:
	v = g
j:
	if v == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[59]))
	F = *(*int32)(unsafe.Add(a, _consts[32]))
	w = F
	x = E
	goto e
h:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto k
	}
	q = p + 1
	k = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = q - 1
	r = 0
	s = base.B2i32(l != r)
	if l == r {
		g = s
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	D = *(*int32)(unsafe.Add(a, uint32(C+k)))
	if D != c {
		q = l
		k = k + 4
		goto l
	}
	g = s
	goto c
k:
	v = 0
	goto j
b:
	m.StepsLeft = b
	return
g:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if K != 0 {
		goto m
	}
n:
	d = d + (H<<1&8 ^ 24)
	o = o - 1
	goto f
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if L != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	O = Fn11482(m, l0, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto n
o:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
	goto p
}
func Fn8747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.StepsLeft
	c := m.M
	var i, f, d, g, r, s, j, h, k, C, l, t, u, D, E, v int32
	var F, n, w, G, o, x, y, H, z, I, A, a, B, b, p, q int32
	i = l1 - l0
	f = 0
	d = l2
d:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	g = f + 2
	if uint32(i) <= uint32(g) {
		goto e
	}
	t = l0 + f
	u = int32(*(*uint8)(unsafe.Add(c, uint32(t))))
	if u != 37 {
		goto f
	}
	D = int32(*(*int8)(unsafe.Add(c, uint32(l0+g))))
	E = int32(*(*int8)(unsafe.Add(c, uint32(t+1))))
	v = (E - 48) & 255
	if uint32(v) <= 54 {
		goto g
	}
	n = 0
h:
	w = (D - 48) & 255
	if uint32(w) <= 54 {
		goto i
	}
	o = 0
j:
	x = n<<4 + o
	y = x - 45
	if uint32(y) <= 81 {
		goto k
	}
	z = 0
l:
	if z != 0 {
		goto m
	}
	I = 37
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(I)
	switch n {
	case 0:
		A = 48
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	default:
	}
	A = 70
n:
	a = A
a:
	*(*uint8)(unsafe.Add(c, uint32(d)+1)) = uint8(a)
	switch o {
	case 0:
		B = 48
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	case 11:
		goto N
	case 12:
		goto O
	case 13:
		goto P
	case 14:
		goto Q
	default:
	}
	B = 70
C:
	b = B
b:
	*(*uint8)(unsafe.Add(c, uint32(d)+2)) = uint8(b)
	p = g
	q = d + 3
c:
	f = p + 1
	d = q
	goto d
R:
	*(*int32)(unsafe.Add(c, uint32(l3))) = h
	m.StepsLeft = e
	return
e:
	r = i - f
	if uint32(r) <= uint32(i) {
		goto S
	}
	s = 0
T:
	j = l0 + f
	h = d
	k = s
U:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if k == 0 {
		goto R
	}
	C = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	*(*uint8)(unsafe.Add(c, uint32(h))) = uint8(C)
	l = 1
	j = j + l
	h = h + l
	k = k - l
	goto U
S:
	s = r
	goto T
f:
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(u)
	p = f
	q = d + 1
	goto c
g:
	F = int32(*(*uint8)(unsafe.Add(c, uint32(v)+uint32(_consts[60]))))
	n = F
	goto h
i:
	G = int32(*(*uint8)(unsafe.Add(c, uint32(w)+uint32(_consts[60]))))
	o = G
	goto j
k:
	H = *(*int32)(unsafe.Add(c, uint32(y<<2)+uint32(_consts[61])))
	z = H
	goto l
m:
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(x)
	p = g
	q = d + 1
	goto c
B:
	a = 69
	goto a
A:
	a = 68
	goto a
z:
	a = 67
	goto a
y:
	a = 66
	goto a
x:
	a = 65
	goto a
w:
	a = 57
	goto a
v:
	a = 56
	goto a
u:
	a = 55
	goto a
t:
	a = 54
	goto a
s:
	a = 53
	goto a
r:
	a = 52
	goto a
q:
	a = 51
	goto a
p:
	a = 50
	goto a
o:
	a = 49
	goto a
Q:
	b = 69
	goto b
P:
	b = 68
	goto b
O:
	b = 67
	goto b
N:
	b = 66
	goto b
M:
	b = 65
	goto b
L:
	b = 57
	goto b
K:
	b = 56
	goto b
J:
	b = 55
	goto b
I:
	b = 54
	goto b
H:
	b = 53
	goto b
G:
	b = 52
	goto b
F:
	b = 51
	goto b
E:
	b = 50
	goto b
D:
	b = 49
	goto b
}
func Fn8964(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, k, l, n, e, o, p, q, r, f, g, s, t, h, u int32
	var v, w, i, x, y, z, A, B, j int32
	d = m.G0
	c = d + -64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -9
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -8
	if l == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	o = Fn9649(m, k, e, 8825766, d+-48)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	f = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if f == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+60))
	h = 0
	m.StepsLeft = b - 1
	u = Fn26348(m, t, h, h)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	A = Fn13154(m, f, y, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto g
	}
	j = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	e = l0 + 16
	goto d
a:
	m.StepsLeft = b
	return
e:
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8465396, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8716513
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	if v == 8 {
		goto i
	}
	i = 2
j:
	m.StepsLeft = b - 1
	Fn9618(m, i, 8613758, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	i = 1
	goto j
g:
	j = 2
	goto h
}
func Fn8968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ab, d, f, ac, E, ad, ae, af, ag, ah, F, G, p, g, q, h int32
	var r, H, ai, aj, s, I, J, K, t, u, ak, al, am, an, L, N int32
	var v, i, w, j, x, O, ao, ap, y, P, Q, R, z, A, aq, ar int32
	var as, at, e, au, av, aw, ax, k, c, S, B, C, T, U, ay, n int32
	var V, az, o, W, aA, aB, aC, X, Y, aD, aE, l, Z, aF, D, aG int32
	var aH, aa int32
	ab = m.G0
	d = ab - 4240
	m.G0 = d
	m.StepsLeft = a - 1
	f = Fn12492(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
i:
	aa = 0
j:
	m.G0 = d + 4240
	m.StepsLeft = a
	return aa
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	E = Fn12507(m, l0, 8949227)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12503(m, f, E)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	m.T0[af].(func(*base.Module, int32))(m, E)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(f)))
	if ah == 0 {
		e = l0
		goto d
	}
	F = 8999714
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if G != 0 {
		goto k
	}
	K = F
l:
	t = K
	u = 0
e:
	m.StepsLeft = a - 1
	ak = Fn26165(m, u)
	b = m.M
	a = m.StepsLeft
	al = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	m.StepsLeft = a - 1
	am = Fn26165(m, al)
	b = m.M
	a = m.StepsLeft
	if ak-am == 0 {
		goto m
	}
	L = 8996874
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if N != 0 {
		goto n
	}
	R = L
o:
	z = R
	A = 0
f:
	m.StepsLeft = a - 1
	aq = Fn26165(m, A)
	b = m.M
	a = m.StepsLeft
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	m.StepsLeft = a - 1
	as = Fn26165(m, ar)
	b = m.M
	a = m.StepsLeft
	if aq-as != 0 {
		goto p
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+17)))
	if at == 0 {
		goto b
	}
	e = l0 + 16
d:
	m.StepsLeft = a - 1
	au = Fn12044(m, e, l1)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	k = Fn26283(m, e)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		goto s
	}
t:
	c = d + 144
	S = 0
	if k == S {
		goto u
	}
	B = c + k
	C = S
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = C + (B - 1)
	if uint32(T) < uint32(c) {
		goto w
	}
	U = C - 1
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if ay == 47 {
		C = U
		goto v
	}
	n = U
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = n + B
	if uint32(c) <= uint32(V) {
		goto y
	}
	aB = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aB)
	l = 1
c:
	if l == 0 {
		D = l1
		goto g
	}
	Z = 0
	base.MemoryFill(m, d, Z, int32(144))
	m.StepsLeft = a - 1
	aF = Fn26521(m, c, d, Z)
	b = m.M
	a = m.StepsLeft
	if aF != 0 {
		goto b
	}
	D = l1
g:
	m.StepsLeft = a - 1
	Fn12491(m, f)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aa = D
	goto j
b:
	m.StepsLeft = a - 1
	Fn12491(m, f)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto i
k:
	p = l0 + 1
	g = F
	q = 7
	h = G
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	H = 0
	if base.B2i32(r == H)|base.B2i32(q == H) != 0 {
		t = g
		u = h
		goto e
	}
	if h != r {
		goto A
	}
B:
	s = 1
	I = g + s
	J = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if J != 0 {
		p = p + s
		g = I
		q = q - s
		h = J
		goto z
	}
	K = I
	goto l
A:
	m.StepsLeft = a - 1
	ai = Fn26165(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aj = Fn26165(m, r)
	b = m.M
	a = m.StepsLeft
	if ai != aj {
		t = g
		u = h
		goto e
	}
	goto B
m:
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if an == 0 {
		goto b
	}
	e = l0 + 7
	goto d
n:
	v = l0 + 1
	i = L
	w = 16
	j = N
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	O = 0
	if base.B2i32(x == O)|base.B2i32(w == O) != 0 {
		z = i
		A = j
		goto f
	}
	if j != x {
		goto D
	}
E:
	y = 1
	P = i + y
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if Q != 0 {
		v = v + y
		i = P
		w = w - y
		j = Q
		goto C
	}
	R = P
	goto o
D:
	m.StepsLeft = a - 1
	ao = Fn26165(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ap = Fn26165(m, x)
	b = m.M
	a = m.StepsLeft
	if ao != ap {
		z = i
		A = j
		goto f
	}
	goto E
p:
	D = l0
	goto g
q:
	m.StepsLeft = a - 1
	aw = Fn9093(m, e, l1)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto r
s:
	base.MemoryCopy(m, d+144, e, k)
	goto t
u:
	l = 0
	goto c
w:
	aE = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aE)
	l = 1
	goto c
F:
	X = k + o
	Y = 1
	aD = 0
	*(*uint8)(unsafe.Add(b, uint32(c+X+Y))) = uint8(aD)
	l = X + Y
	goto c
G:
	aC = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aC)
	l = 1
	goto c
y:
	az = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if az != 47 {
		n = n - 1
		goto x
	}
	o = n
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = o + B
	if uint32(W) < uint32(c) {
		goto G
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if aA != 47 {
		goto F
	}
	o = o - 1
	goto H
}
func Fn8969(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, x, f, k, y, l, z, c, A, n, o, B, p, C, d, q int32
	var r, D, g, h, i, j, E, s, t, F, u, G, H, v, I, w int32
	var J, K int32
	e = 0
	x = m.G0
	f = x - 4112
	m.G0 = f
	k = 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if y != k {
		goto e
	}
	c = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if A != 6 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	if p != 0 {
		d = p
		goto d
	}
	C = *(*int32)(unsafe.Add(b, 12))
	s = 0
	t = C
g:
	if t == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	u = Fn8968(m, s+16, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if u == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	v = Fn13125(m, u)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn8970(m, l0, l1, v, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = f + 4112
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9611(m, g, h, 0, j, i)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
e:
	l = 1
	m.StepsLeft = a - 1
	Fn9610(m, l, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		g = k
		h = e
		i = e
		j = e
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	q = 16
	r = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	D = Fn26283(m, d+q)
	b = m.M
	a = m.StepsLeft
	if r == D {
		s = d
		t = r
		goto g
	}
	g = 9
	h = 1
	i = c
	j = q
	goto c
f:
	n = 1
	m.StepsLeft = a - 1
	o = Fn9628(m, c, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto d
	}
	g = 9
	h = n
	i = c
	j = 16
	goto c
h:
	m.StepsLeft = a - 1
	Fn9623(m, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = a - 1
	Fn9618(m, 1, 8649845, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	w = 0
	m.StepsLeft = a - 1
	Fn12108(m, w, 8550808, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9003(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, f, o, p, q, r, s, g, t, u, h, v int32
	var d, w, e, x, y, z, A, B, C int32
	var D, i int64
	j = m.G0
	c = j - 4128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	l = Fn9648(m, k, 8880961, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn9096(m, f+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = 16
	m.StepsLeft = b - 1
	t = Fn9093(m, s+g, c+g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	d = Fn9546(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn13509(m, c+16, 0, c+12)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	if e == 0 {
		goto g
	}
	D = *(*int64)(unsafe.Add(a, uint32(e)+48))
	i = D
h:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	A = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	B = Fn11712(m, d, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
b:
	m.G0 = c + 4128
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9623(m, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	h = 0
	m.StepsLeft = b - 1
	Fn9110(m, h, 2, 8394637, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto b
g:
	i = -1
	goto h
}
func Fn9083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, o, c, k, p, q, h, l, r, s, i, f, t, d, e, u int32
	var n, v, w, g int32
	j = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != 0 {
		goto d
	}
	h = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == h {
		goto e
	}
	m.StepsLeft = b - 1
	r = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	i = r
	f = h
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch t - 4 {
	case 0:
		goto f
	default:
		g = 1
	case 2:
		goto g
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g
	m.G0 = c + 16
	m.StepsLeft = b
	return l2
d:
	m.StepsLeft = b - 1
	p = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		i = j
		f = p
		goto c
	}
b:
	m.StepsLeft = b
	return 0
e:
	i = 0
	f = h
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	g = 4
	goto a
g:
	if f == 0 {
		w = *(*int32)(unsafe.Add(a, _consts[11]))
		*(*int32)(unsafe.Add(a, uint32(l2))) = w
		g = 6
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(v)
	g = 262
	goto a
h:
	base.MemoryCopy(m, n, f, d)
	goto i
}
func Fn9179(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, A, e, g, U, V, W, X, c, B, Y, Z, n, o, aa, C int32
	var p, D, h, i, ab, E, ac, ad, F, q, G, r, s, H, ae, af int32
	var ag, ah, ai, d, I, aj, ak, t, u, al, J, v, K, j, k, am int32
	var L, an, ao, N, w, O, x, y, P, ap, aq, l, z, ar, Q, as int32
	var at, au, av, R, aw, ax, S, f int32
	_, _, _, _ = X, Y, ai, aj
	T = m.G0
	A = 16
	e = T - A
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	g = -1
	U = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if U&A == 0 {
		f = g
		goto a
	}
	m.StepsLeft = b - 1
	V = Fn9166(m, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V|base.B2i32(l0 == 0) != 0 {
		f = g
		goto a
	}
	X = 75655856
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B == 0 {
		goto k
	}
	n = B
l:
	o = *(*int32)(unsafe.Add(a, _consts[65]))
	aa = *(*int32)(unsafe.Add(a, _consts[66]))
	C = *(*int32)(unsafe.Add(a, uint32(o+(aa|n)<<2)))
	if C == -1 {
		goto c
	}
	p = C + o
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == c {
		r = p
		goto d
	}
	h = p
	i = D
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(ab != n) != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E != ac {
		goto e
	}
	m.StepsLeft = b - 1
	ad = Fn26270(m, i+16, c+16, E)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		r = h
		goto d
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F == -1 {
		goto c
	}
	q = F + o
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G != c {
		h = q
		i = G
		goto m
	}
	r = q
d:
	s = r
n:
	if s != 0 {
		goto o
	}
p:
	ai = 75655900
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I == 0 {
		goto q
	}
	t = I
r:
	u = *(*int32)(unsafe.Add(a, _consts[67]))
	al = *(*int32)(unsafe.Add(a, _consts[68]))
	J = *(*int32)(unsafe.Add(a, uint32(u+(al|t)<<2)))
	if J == -1 {
		goto f
	}
	v = J + u
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if K == d {
		x = v
		goto g
	}
	j = v
	k = K
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(am != t) != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L != an {
		goto h
	}
	m.StepsLeft = b - 1
	ao = Fn26270(m, k+16, d+16, L)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		x = j
		goto g
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N == -1 {
		goto f
	}
	w = N + u
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if O != d {
		j = w
		k = O
		goto s
	}
	x = w
g:
	y = x
t:
	if y == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = *(*int32)(unsafe.Add(a, uint32(P)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(P)+16))
	l = aq
	z = ap << 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto i
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if ar != 0 {
		goto v
	}
j:
	R = 16
	l = l + R
	z = z - R
	goto u
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Y = Fn11993(m, c)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = Z
	goto l
c:
	s = 0
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, H+16, ae)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag != 0 {
		f = g
		goto a
	}
	goto p
i:
	m.StepsLeft = b - 1
	aw = Fn11973(m, 75655776, e+12)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aw
	*(*int32)(unsafe.Add(a, _consts[13])) = S
	f = 0
	goto a
q:
	m.StepsLeft = b - 1
	aj = Fn11993(m, d)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = ak
	goto r
f:
	y = 0
	goto t
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, Q+16, as)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au != 0 {
		f = g
		goto a
	}
	goto j
	goto j
}
func Fn9193(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, o, p, q, c, h, f, r, i, s, t, u, g int32
	var j, v, w, x int32
	var e int64
	_ = s
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	if o == 0 {
		goto e
	}
	q = m.G0
	c = q - 48
	m.G0 = c
	h = -1
	f = *(*int32)(unsafe.Add(a, _consts[13]))
	if f == 0 {
		g = h
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if r&16 == 0 {
		g = h
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	i = c + 12
	m.StepsLeft = b - 1
	s = Fn9168(m, f, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9169(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
c:
	m.G0 = c + 48
	if g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn9110(m, 8629044, 8, 8686247, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 16
	m.StepsLeft = b - 1
	Fn9110(m, 8629044, 8, 9015452, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn9348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, e, f, b, h, i, j, k, v, l, n, w, o, x, y, z int32
	var A, p, q, r, g, s, t, B, d int32
	u = m.G0
	e = u - 16
	m.G0 = e
	f = -1
	if l2 != 4097 {
		d = f
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		d = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if i != 0 {
		goto c
	}
	j = 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(b+j)))
	if uint32(h) < uint32(k) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		d = f
		goto a
	}
	m.StepsLeft = c - 1
	Fn9523(m, t)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	d = f
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return d
c:
	j = 76
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i != 0 {
		goto f
	}
	o = h
g:
	x = *(*int32)(unsafe.Add(a, uint32(v+o<<2)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.StepsLeft = c - 1
	Fn9349(m, b, x, y&1, e+12)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 1
	p = 4095
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = c - 1
	r = Fn26283(m, q)
	a = m.M
	c = m.StepsLeft
	if uint32(p) <= uint32(r) {
		goto h
	}
	g = r
i:
	if g != 0 {
		goto j
	}
k:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[69]))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(g+l1))) = uint8(s)
	d = 4097
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l != 0 {
		goto l
	}
	n = b + 48
m:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	o = w
	goto g
l:
	n = l + h<<2
	goto m
b:
	m.StepsLeft = c
	return 0
h:
	g = p
	goto i
j:
	base.MemoryCopy(m, l1, q, g)
	goto k
}
func Fn9490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, h, c, n, f, o, p, q, r, s, t, i, u, e, v int32
	var w, x, y, j, z, A, k, B, g int32
	var C int64
	l = m.G0
	d = l - 32
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(f)
	C = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	o = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = o
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	q = Fn10208(m, p, c, d+16, f, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	i = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	e = -1
	if q == e {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if j != 7 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn9491(m, z, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
f:
	m.StepsLeft = b - 1
	Fn12033(m, d+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = k
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 16
	m.StepsLeft = b - 1
	Fn9410(m, l0, 0, 2, 1, 39, 9053531, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = e
	goto c
e:
	if j != 0 {
		k = e
		goto f
	}
	g = e
	goto c
}
func Fn9627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, e, k, c, l, B, C, n, o, D, p, d, E, F, q, r int32
	var i, j, s, t, G, H, u, g, v, h, w, I, x, y, J, K int32
	var L, z, f int32
	A = m.G0
	e = A - 16
	m.G0 = e
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l3 == 0 {
		goto d
	}
	l = 1
	if k != l {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	f = l
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return f
d:
	switch k - 6 {
	case 0:
		goto e
	default:
	case 2:
		goto h
	}
i:
	n = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	if l3 != 0 {
		goto j
	}
	o = 30
k:
	m.StepsLeft = a - 1
	Fn9616(m, l2, o, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = n
	goto b
e:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn10211(m, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	if c != 0 {
		goto l
	}
	x = d
m:
	if x != 0 {
		goto f
	}
	if l3 != 0 {
		goto n
	}
	y = 30
o:
	m.StepsLeft = a - 1
	Fn9616(m, l2, y, l0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = 0
	goto b
h:
	m.StepsLeft = a - 1
	B = Fn9628(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	goto i
a:
	m.StepsLeft = a
	return 0
j:
	o = 31
	goto k
f:
	f = 1
	goto b
g:
	K = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(e))) = K
	m.StepsLeft = a - 1
	Fn9617(m, l2, 8614181, e)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = z
	f = z
	goto b
l:
	if d == 0 {
		goto g
	}
	if d == c {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if F&1 != 0 {
		goto p
	}
	u = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(u)+8))
	v = base.B2i32(g == c)
	if g == c {
		h = v
		goto c
	}
	if g != 0 {
		u = g
		goto q
	}
	h = v
c:
	w = h
r:
	if w == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	x = I
	goto m
p:
	q = *(*int32)(unsafe.Add(b, uint32(d)+272))
	if q == 0 {
		goto s
	}
	r = q + 1
	i = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = r - 1
	s = 0
	t = base.B2i32(j != s)
	if j == s {
		h = t
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(d)+288))
	H = *(*int32)(unsafe.Add(b, uint32(G+i)))
	if H != c {
		r = j
		i = i + 4
		goto t
	}
	h = t
	goto c
s:
	w = 0
	goto r
n:
	y = 31
	goto o
}
func Fn9694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, i, e, h, j, k, l, n, f, g, o, p, q int32
	d = m.G0
	c = d + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if l0 == i {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch l0 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn12102(m, l3, 8476330, d+-48)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = e + 2
	if l0<<1+2 == h {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if int32(uint32(j)>>(uint(e)%32))&768 == 0 {
		e = h
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	Fn12102(m, l3, 8750248, c)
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
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	m.StepsLeft = b - 1
	Fn12102(m, l3, 8446546, d+-16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	m.StepsLeft = b - 1
	Fn12102(m, l3, 8476909, d+-32)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, e, f, k, d, g, h, i, l, n, o, p, q, r, s int32
	var t int32
	var u int64
	j = m.G0
	b = j - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e&536870912 != 0 {
		goto c
	}
	f = 0
d:
	if f == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	m.StepsLeft = c - 1
	Fn12104(m, l2, 8838548, b+32)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = base.B2i32(l3 == 16384)
	goto d
e:
	if e&8192 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = *(*int32)(unsafe.Add(a, uint32(k-12)))
	if d&131072 != 0 {
		goto b
	}
	g = 0
	if base.B2i32(l3 != 256)&base.B2i32(d&29392896 != g) == g {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	m.StepsLeft = c - 1
	o = Fn9954(m, b+24)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	Fn12102(m, l2, 8789670, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
f:
	h = (l3 ^ 131071) & d
	if d&32768 != 0 {
		goto h
	}
	i = h
i:
	if i == 0 {
		goto b
	}
	goto g
h:
	i = h & 98303
	goto i
a:
	m.StepsLeft = c
	return
}
func Fn9787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, q, e, r, s, t, f, u, g, v, h, w, x, y, o int32
	var i, z, A, B, j, C, k, D, l, E, F, G, n, p, H, I int32
	_, _ = w, E
	c = l2 + 12
	d = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if !(uint32(d) < uint32(q)) {
		m.StepsLeft = b
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if r == 64 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(v) {
		o = f
		i = g
		goto e
	}
	h = g
f:
	m.StepsLeft = b - 1
	w = Fn11962(m, l0, h, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = y
	i = h
e:
	z = 123
	*(*uint8)(unsafe.Add(a, uint32(o+i+15))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	m.StepsLeft = b - 1
	Fn9779(m, l0, e, 0, l3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(D) {
		n = k
		p = j
		goto h
	}
	l = k
i:
	m.StepsLeft = b - 1
	E = Fn11962(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = l
	p = G
h:
	H = 125
	*(*uint8)(unsafe.Add(a, uint32(n+p+15))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
j:
	c = c + 4
	d = d + 1
	goto b
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn9793(m, l0, l1, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	h = 1
	goto f
g:
	l = 1
	goto i
}
func Fn9801(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, c, g, r, h, s, i, t, u, v, p, j, w, x, k int32
	var y, l, z, A, n, B, e, C, D, E, o, f, F int32
	_, _ = t, C
	d = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(d) < uint32(q) {
		goto f
	}
	m.StepsLeft = b
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(o+f+15))) = uint8(g)
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
	d = d + 1
	goto e
b:
	m.StepsLeft = b - 1
	C = Fn11962(m, l0, e, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = E
	f = e
	goto a
d:
	e = 1
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d+(l1+16)))))
	if base.B2i32(g != 92)&base.B2i32(g != 39) == 0 {
		goto g
	}
	if c == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(B) {
		o = c
		f = n
		goto a
	}
	e = n
	goto b
g:
	if c == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(s) {
		p = c
		j = h
		goto i
	}
	i = h
j:
	m.StepsLeft = b - 1
	t = Fn11962(m, l0, i, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = v
	j = i
i:
	w = 92
	*(*uint8)(unsafe.Add(a, uint32(p+j+15))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) <= uint32(l) {
		e = l
		goto b
	}
	o = k
	f = l
	goto a
h:
	i = 1
	goto j
c:
	m.StepsLeft = b
	return
}
func Fn9847(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, u, v, w, g, x, y, c, h, j, e, z, A, B, k int32
	var f, l, n, o, C, d, p, D, E, F, G, q, r, H, I, s int32
	var J int32
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	m.StepsLeft = b - 1
	v = Fn11437(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = y
	h = x
	j = i
	e = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if z&4 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = B
	f = A
	l = e
	n = c + 24
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 0 {
		goto a
	}
	if o == 10 {
		goto g
	}
	d = c
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	F = Fn11481(m, p, k, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	q = F
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H == 7 {
		goto k
	}
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
a:
	c = n
	h = h - 1
	j = f
	e = l
	goto c
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
e:
	k = e
	f = j
	l = e + 1
	n = c + 16
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	d = C + 8
	goto h
i:
	m.StepsLeft = b - 1
	D = Fn11468(m, p, f, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	q = D
	goto j
k:
	if r == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9847(m, q, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9986(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, N, O, e, u, v, w, l, x, P, Q, R, f, n, y, S int32
	var z, T, U, V, i, A, B, W, C, X, D, g, Y, E, o, p int32
	var Z, F, aa, ab, q, G, j, ac, ad, H, h, r, s, ae, I, af int32
	var ag, t, J, ah, ai, K, aj, ak, L, al, k, c int32
	d = 0
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if N != 64 {
		c = d
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if O == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn12104(m, 64, 8715802, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	c = 1
	goto a
e:
	k = 6
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = *(*int32)(unsafe.Add(a, _consts[72]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+260))
	l = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if u == l {
		goto i
	}
	f = u
	n = v
j:
	y = *(*int32)(unsafe.Add(a, uint32(n)+264))
	S = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if S == f {
		goto k
	}
	i = f
	A = n
l:
	B = *(*int32)(unsafe.Add(a, uint32(A)+84))
	W = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if W != i {
		goto m
	}
	C = 16
	m.StepsLeft = b - 1
	X = Fn11890(m, e+C, i, B+C, i)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto n
	}
	D = 3
o:
	g = D
d:
	m.StepsLeft = b - 1
	Fn10067(m, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	switch g - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		c = d
		goto a
	default:
	}
	m.StepsLeft = b - 1
	K = Fn9984(m, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if ak&64 != 0 {
		goto r
	}
	L = 262
s:
	k = L
	goto b
i:
	x = 16
	m.StepsLeft = b - 1
	P = Fn11890(m, e+x, l, w+x, l)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[72]))
		R = *(*int32)(unsafe.Add(a, uint32(e)+12))
		f = R
		n = Q
		goto j
	}
	g = 1
	goto d
k:
	z = 16
	m.StepsLeft = b - 1
	T = Fn11890(m, e+z, f, y+z, f)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		U = *(*int32)(unsafe.Add(a, _consts[72]))
		V = *(*int32)(unsafe.Add(a, uint32(e)+12))
		i = V
		A = U
		goto l
	}
	g = 2
	goto d
m:
	g = 0
	goto d
n:
	D = 0
	goto o
c:
	m.StepsLeft = b
	return 0
q:
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	if H == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if h == 0 {
		c = d
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[74]))
	if s == r {
		t = r
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if ae&64 != 0 {
		t = r
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[73]))
	if I == 0 {
		goto t
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	t = base.B2i32(ag&2 == 0)
f:
	J = t
u:
	if J == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah&64 != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ai + 1
	k = 262
	goto b
p:
	E = *(*int32)(unsafe.Add(a, _consts[73]))
	if E == 0 {
		c = d
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[74]))
	if p == o {
		q = o
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if Z&64 != 0 {
		q = o
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[73]))
	if F == 0 {
		goto v
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	q = base.B2i32(ab&2 == 0)
g:
	G = q
w:
	if G == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ac&64 != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
	k = 262
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	G = base.B2i32(aa != 0)
	goto w
t:
	af = *(*int32)(unsafe.Add(a, uint32(s)+8))
	J = base.B2i32(af != 0)
	goto u
r:
	L = 6
	goto s
}
func Fn10133(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, d, q, r, s, h, t, i, j, u, v, e, w, x int32
	var f, g, y, c, z, A, B, C, D, k, E, F, G, H, l int32
	_ = G
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	q = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if s&1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if h == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[75]))
	i = *(*int32)(unsafe.Add(a, uint32(t+h)))
	if i != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	u = Fn9650(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
d:
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = x
	g = w * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if y == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if z&64 == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A == 11 {
		goto k
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	G = Fn11483(m, F, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	l = 24
	f = f + l
	g = g - l
	goto j
b:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	e = d + 132
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j != 0 {
		e = j
		goto d
	}
	goto i
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	C = Fn10202(m, c, B)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	goto f
	goto f
}
func Fn10160(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, G, j, d, H, k, I, l, J, K, L, n, N int32
	var o, O, P, e, Q, p, f, R, q, S, r, T, U, s, V, W int32
	var X, t, g, Y, u, Z, v, aa, ab, ac, w, ad, x, ae, af, h int32
	var y, ag, z, i, ah, A, ai, B, aj, ak, C, al, am int32
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(G)+16))
	d = *(*int32)(unsafe.Add(a, _consts[76]))
	if j != d {
		goto d
	}
	l = d
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, _consts[72]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+112))
	m.StepsLeft = b - 1
	n = Fn9741(m, l, J, L, 1, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == 10 {
		goto f
	}
	e = o
g:
	if base.B2i32(e == 1)|base.B2i32(e == 6) == 0 {
		goto h
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(X)+16))
	g = *(*int32)(unsafe.Add(a, _consts[76]))
	if t != g {
		goto j
	}
	v = g
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, _consts[72]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+108))
	m.StepsLeft = b - 1
	w = Fn9741(m, v, aa, ac, 1, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x == 10 {
		goto l
	}
	h = x
m:
	y = 1
	if y<<(uint(h)%32)&80|base.B2i32(h == y) != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	i = *(*int32)(unsafe.Add(a, _consts[76]))
	if z != i {
		goto n
	}
	B = i
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, _consts[72]))
	C = *(*int32)(unsafe.Add(a, uint32(ak)+108))
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	Fn9735(m, B, aj, C+16, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	H = Fn11912(m, j, d)
	a = m.M
	b = m.StepsLeft
	if H&1 != 0 {
		goto p
	}
	k = 75659728
q:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	l = I
	goto e
p:
	k = 75659604
	goto q
f:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	e = P
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	f = *(*int32)(unsafe.Add(a, _consts[76]))
	if p != f {
		goto r
	}
	r = f
s:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, _consts[72]))
	s = *(*int32)(unsafe.Add(a, uint32(U)+112))
	V = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	Fn9735(m, r, T, s+16, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto i
r:
	m.StepsLeft = b - 1
	R = Fn11912(m, p, f)
	a = m.M
	b = m.StepsLeft
	if R&1 != 0 {
		goto t
	}
	q = 75659728
u:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	r = S
	goto s
t:
	q = 75659604
	goto u
j:
	m.StepsLeft = b - 1
	Y = Fn11912(m, t, g)
	a = m.M
	b = m.StepsLeft
	if Y&1 != 0 {
		goto v
	}
	u = 75659728
w:
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Z
	goto k
v:
	u = 75659604
	goto w
l:
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	h = af
	goto m
n:
	m.StepsLeft = b - 1
	ah = Fn11912(m, z, i)
	a = m.M
	b = m.StepsLeft
	if ah&1 != 0 {
		goto x
	}
	A = 75659728
y:
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ai
	goto o
x:
	A = 75659604
	goto y
}
func Fn10227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, e, n, f, o, p, q, r, g, s, t, h, u, v int32
	var d, i, w, j, x int32
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[31]))
	e = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = c - 1
	Fn10228(m, l0, l1, l3, b+44, b+40)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	r = *(*int32)(unsafe.Add(a, uint32(f)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	m.StepsLeft = c - 1
	Fn9617(m, l2, 8816881, b+16)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = g
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto c
	}
	if i&128 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn9523(m, d)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	m.StepsLeft = c - 1
	Fn9617(m, l2, 8612071, b)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = h
	goto d
e:
	m.StepsLeft = c - 1
	Fn26296(m, d)
	a = m.M
	c = m.StepsLeft
	goto c
}
func Fn10298(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn10297(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g + f
	if base.B2i32(f < 0) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn10300(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn10297(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g + f
	if base.B2i32(f < 0) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn10304(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn10303(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_sub(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g - f
	if base.B2i32(0 < f) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_sub(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn10305(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn10303(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_sub(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g - f
	if base.B2i32(0 < f) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_sub(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn10783(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 12 {
		goto e
	}
	i = d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn10782(m, i, l0+s, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn12032(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn12032(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn10804(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 12 {
		goto e
	}
	i = d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn10803(m, i, l0+s, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn12032(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn12032(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn10885(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 12 {
		goto e
	}
	i = d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn10884(m, i, l0+s, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn12032(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn12032(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn11035(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, c, i, j, q, k, d, l, r, s, e, t, u, f, v int32
	var w, x, y, z, A, g, B, n, o, C, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch i - 8 {
	case 0:
		k = c
		goto d
	case 1:
		goto c
	case 2:
		goto e
	default:
	}
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10264(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn10488(m, c, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return E + 28
f:
	m.StepsLeft = b - 1
	Fn11029(m, d, l, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g != 0 {
		goto h
	}
	o = 0
i:
	m.StepsLeft = b - 1
	Fn10602(m, f, o, l1, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = r + s
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	m.StepsLeft = b - 1
	f = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l, 2, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 15 {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 1
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if q != 8 {
		goto c
	}
	k = j + 8
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	B = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if B&33554431 != 0 {
		goto j
	}
	n = 0
k:
	o = n
	goto i
j:
	n = g
	goto k
}
func Fn11062(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, f, l, g, n, o, p, q, r, s, t, h, u, i int32
	var v, w, x, d, y, z, A, B, C, j int32
	_ = A
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g&65280 != 0 {
		goto d
	}
e:
	if g&255 != 11 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = c - 1
	r = Fn10202(m, b, q)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if t == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn12032(m, v)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = x
f:
	m.G0 = b + 32
	m.StepsLeft = c
	return j
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2147483392
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	m.StepsLeft = c - 1
	A = Fn10120(m, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = C + 28
		goto f
	}
b:
	m.StepsLeft = c
	return 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	goto h
}
func Fn11192(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, c, r, f, g, s, h, t, i, u, v, w, d, x, y int32
	var j, z, k, l, A, n, B, o, p, C, D int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r - 7 {
	case 0:
		i = c
		goto b
	default:
		h = c
	case 3:
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn11190(m, h, e, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
f:
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	if x != 0 {
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto h
	}
	if d != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if A != 1 {
		o = l
		goto c
	}
	p = l
j:
	m.StepsLeft = b - 1
	C = Fn10293(m, l0, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return C
b:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	v = Fn11189(m, u, e, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto f
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if s == 7 {
		i = g
		goto b
	}
	h = g
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return o
k:
	if d == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if B == 1 {
		p = n
		goto j
	}
	o = n
	goto c
h:
	if j == 34 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto m
	}
	k = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = k
	m.StepsLeft = b
	return l1 + 28
m:
	k = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn11198(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, r, c, s, f, g, t, h, u, i, v, w, x, d, y int32
	var z, j, A, k, l, B, n, C, o, p, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s - 7 {
	case 0:
		i = c
		goto b
	default:
		h = c
	case 3:
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn11190(m, h, e, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
f:
	y = *(*int32)(unsafe.Add(a, _consts[32]))
	if y != 0 {
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto h
	}
	if d != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if B != 1 {
		o = l
		goto c
	}
	p = l
j:
	m.StepsLeft = b - 1
	D = Fn10293(m, l0, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return D
b:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	w = Fn11189(m, v, e, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto f
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if t == 7 {
		i = g
		goto b
	}
	h = g
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
c:
	m.StepsLeft = b
	return o
k:
	if d == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if C == 1 {
		p = n
		goto j
	}
	o = n
	goto c
h:
	if j == 34 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto m
	}
	k = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = k
	m.StepsLeft = b
	return l1 + 28
m:
	k = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn11273(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn10722(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 75657784
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 0
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn12032(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v == 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn10293(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn11274(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn10722(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 75657784
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 0
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn12032(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v == 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn10293(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn11276(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn10722(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 75657784
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 1
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn12032(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v != 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn10293(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn11277(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn10722(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 75657784
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 1
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn12032(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v != 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn10293(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn11368(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, d, r, i, g, j, k, l, s, h, n, t, e int32
	var u, f, v, w int32
	var x int64
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+72))
	switch r {
	case 0:
		f = 8777218
		goto a
	default:
	case 3:
		goto e
	}
	f = 8790243
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	v = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	Fn12108(m, v, 8530367, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto b
	}
f:
	m.StepsLeft = b
	return
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if i&1 != 0 {
		goto g
	}
	if i&2 != 0 {
		goto h
	}
	g = d + 192
	j = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if j&65280 == 0 {
		e = g
		goto c
	}
	if j&255 == 10 {
		goto i
	}
	h = g
j:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
	e = h
c:
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	goto b
g:
	f = 8584519
	goto a
h:
	f = 8543593
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = k + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if s == 0 {
		e = l
		goto c
	}
	h = l
	goto j
}
func Fn11399(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, g, l, n, o, p, e, q, f, r, h, s, t, i int32
	var u, v, w, j, x, y int32
	_, _ = s, u
	k = m.G0
	c = k - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if d == 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	switch o {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	i = p
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	u = Fn11481(m, i, l0, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	j = w + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = j
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	y = x | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(y)
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	e = Fn9549(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn11433(m, e, f, f, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	s = Fn11481(m, e, h, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = e
	i = e
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = l0
	j = 1
	goto f
a:
	m.StepsLeft = b
	return
}
func Fn11781(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, g, h, i, j, k, q, e, l, r, d, s, t, u, v int32
	var n, w, x, f, y, z, o, A, B, C, D, E int32
	p = m.G0
	c = p - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+248))
	if h != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11775(m, g)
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
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i&65280 == 0 {
		d = l1
		goto c
	}
	if i&255 == 10 {
		goto f
	}
	e = l1
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	d = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = 0
	m.StepsLeft = b - 1
	Fn10206(m, w, l0, x, f, n, c, f, f)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = z - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	if o == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11377(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn12033(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = j + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if q == 0 {
		d = k
		goto c
	}
	e = k
	goto g
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn11805(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11869(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, k, l, f, n, o, g, p, q, r, s, h, t, u int32
	var v, w, x, i, c int32
	j = m.G0
	d = j - 16
	m.G0 = d
	e = -1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch k - 3 {
	case 0:
		goto d
	case 1, 2:
		goto e
	case 3:
		goto f
	case 4, 6:
		c = e
		goto a
	case 5:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	c = i
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, h, l1, 19)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	c = 0 - (base.B2i32(v == -1) | base.B2i32(x != 0))
	goto a
c:
	c = 0
	goto a
f:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(l)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 58 <= n {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	g = Fn11846(m, f+16, o, l1, l1, 1, 0, d+15)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	if g == 0 {
		c = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if q != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12102(m, 2, 8789264, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[32]))
	if s != 0 {
		c = e
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	c = e
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn11902(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn11522(m, l0, l1, 7962, 0)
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
	Fn11377(m, l0)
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
	Fn11377(m, l1)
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
	Fn12032(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	Fn12032(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
}
func Fn11924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, d, j, k, s, l, t, u, v, w, n, c, o int32
	var p, q, f, r, x, y, z, A, B int32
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
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if A&64 == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return l0
b:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[10]))))
	if k == s {
		d = d + 1
		goto a
	}
	l = e&-8 + 24
	if l1 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	v = Fn9571(m, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	n = 22
	c = v
g:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	o = 16
	p = c + o
	q = d - o
	if q != 0 {
		goto h
	}
i:
	f = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = l0 + f
	if uint32(r) < uint32(i) {
		goto k
	}
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(p+e))) = uint8(z)
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a - 1
	t = Fn9521(m, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		n = 150
		c = t
		goto g
	}
f:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, p, h, q)
	goto i
k:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(y)
	f = f + 1
	goto j
c:
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = B + 1
	goto d
}
func Fn11931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, q, d, f, g, n, o, p, c, i, j, k, l, r, s, t int32
	var u, v, h int32
	e = 0
	q = m.G0
	d = q - 1024
	m.G0 = d
	if uint32(l3-l0) <= uint32(l2-1) {
		h = e
		goto a
	}
	f = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 1024 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f+d))) = l2 + 1
	f = f + 4
	goto b
a:
	m.G0 = d + 1024
	m.StepsLeft = a
	return h
c:
	g = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = g - 1
	if !(n < 0) {
		v = int32(*(*uint8)(unsafe.Add(b, uint32(g+(l1-1)))))
		*(*int32)(unsafe.Add(b, uint32(d+v<<2))) = g
		g = n
		goto d
	}
	o = l3
	p = l2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = o - p
	if uint32(c) < uint32(l0) {
		h = e
		goto a
	}
	i = l2
	j = c
	k = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto g
	}
	l = 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if r == s {
		i = i - l
		j = j + l
		k = k + l
		goto f
	}
	if l0 == c {
		h = e
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c-1))))
	u = *(*int32)(unsafe.Add(b, uint32(d+t<<2)))
	o = c
	p = u
	goto e
g:
	h = c
	goto a
}
func Fn12007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, f, d, o, g, h, i, p, j, q, k, r int32
	var e, l int64
	n = m.G0
	c = n - 32
	m.G0 = c
	e = base.I64_extend_i32_u(l3) + base.I64_extend_i32_u(l1)
	if uint64(e) < 4294967296 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	j = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn12104(m, j, 9006916, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l5
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(e)
	k = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	m.StepsLeft = b - 1
	Fn12104(m, k, 9006916, c+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = e + base.I64_extend_i32_u(l5)
	if 4294967296 <= uint64(l) {
		goto c
	}
	f = base.I32_wrap_i64(l)
	m.StepsLeft = b - 1
	d = Fn9571(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if l1 != 0 {
		goto d
	}
e:
	h = l1 + g
	if l3 != 0 {
		goto f
	}
g:
	i = h + l3
	if l5 != 0 {
		goto h
	}
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(i+l5))) = uint8(p)
	m.G0 = c + 32
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, g, l0, l1)
	goto e
f:
	base.MemoryCopy(m, h, l2, l3)
	goto g
h:
	base.MemoryCopy(m, i, l4, l5)
	goto i
}
func Fn12234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, p, t, d, e, f, q, u, v, g, h, i, r, w, j, k int32
	var l, s, x, y, n, o int32
	if l1 == 0 {
		goto a
	}
	if uint32(l0) <= 65535 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	r = 0
	if base.B2i32(i == r)|base.B2i32(i <= r) != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	j = i - 1
	k = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(uint32(j+k) >> 1)
	s = w + l<<3
	x = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(l0) < uint32(x) {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(s)+4))
	if uint32(l0) <= uint32(y) {
		goto e
	}
	n = j
	o = l + 1
f:
	if o <= n {
		j = n
		k = o
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	p = 0
	if base.B2i32(c == p)|base.B2i32(c <= p) != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	d = c - 1
	e = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(uint32(d+e) >> 1)
	q = t + f<<2
	u = int32(*(*uint16)(unsafe.Add(b, uint32(q))))
	if l0 < u {
		goto h
	}
	v = int32(*(*uint16)(unsafe.Add(b, uint32(q)+2)))
	if uint32(l0&65535) <= uint32(v) {
		goto i
	}
	g = d
	h = f + 1
j:
	if h <= g {
		d = g
		e = h
		goto g
	}
	goto a
h:
	g = f - 1
	h = e
	goto j
i:
	m.StepsLeft = a
	return 1
d:
	n = l - 1
	o = k
	goto f
e:
	m.StepsLeft = a
	return 1
}
func Fn12240(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, r, d, e, c, s, t, f, n, o, p, i, u, v, j, w int32
	var x, y, g, q, k, z, h int32
	l = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	if l0 == l {
		h = l
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e < c {
		goto c
	}
	if c <= 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if t&8 != 0 {
		goto e
	}
	f = 256
f:
	if uint32(f) <= uint32(c) {
		goto g
	}
	n = 1
	o = int32(uint32(c+n) >> (uint(n) % 32))
	if f-o < c {
		goto h
	}
	p = o + c
i:
	i = p
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	v = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	j = m.T0[v].(func(*base.Module, int32, int32) int32)(m, u, i<<2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if j == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = y
	q = j
l:
	*(*int32)(unsafe.Add(a, uint32(q+g<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l1
	h = g
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	k = 0
	m.StepsLeft = b - 1
	Fn12319(m, l0, 1, 114, 3, k, k, k, e, 9076435, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = -1
	goto a
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = e
	q = s
	goto l
d:
	i = 10
	goto j
e:
	f = 2048
	goto f
h:
	p = f
	goto i
b:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn12317(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	h = -1
	goto a
}
func Fn12530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, u, f, v, d, w, c, x, o, h, p, e, i, y, q, z int32
	var g, A, B, r, C, D, E, F, G, H, I, J, j, K, L, N int32
	var k, s, O, l int32
	var t int64
	n = 0
	u = m.G0
	f = u - 16
	m.G0 = f
	if l0 != 0 {
		goto h
	}
	d = n
i:
	w = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	c = m.T0[w].(func(*base.Module, int32) int32)(m, 28)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		l = n
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	if l1 != 0 {
		goto j
	}
k:
	l = c
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return l
h:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	d = v
	goto i
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn12531(m, l0, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	goto c
j:
	o = f + 12
	h = 0
	if base.B2i32(l1 == h)|base.B2i32(o == h) != 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if p == 58 {
		goto b
	}
	e = h
	i = p
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto e
	}
	if i != 58 {
		goto m
	}
	q = l1 + e + 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if z == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = e
	g = q
n:
	if g == 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if d == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	G = Fn12155(m, d, l1, r)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = G
	m.StepsLeft = a - 1
	I = Fn12155(m, d, g, -1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = I
q:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	K = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if K != 0 {
		s = j
		goto f
	}
	goto d
f:
	if s == 0 {
		goto d
	}
	goto k
g:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	s = k
	goto f
r:
	m.StepsLeft = a - 1
	L = Fn12155(m, d, l1, -1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = L
	goto g
b:
	g = 0
	goto n
e:
	goto b
m:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e+(l1+1)))))
	e = e + 1
	i = y
	goto l
o:
	if d != 0 {
		goto r
	}
	m.StepsLeft = a - 1
	A = Fn12616(m, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = A
	goto g
p:
	m.StepsLeft = a - 1
	C = Fn12615(m, l1, r)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = C
	m.StepsLeft = a - 1
	E = Fn12616(m, g)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = E
	goto q
}
func Fn12677(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, f, g, p, y, q, d, z, r, s, h, i, t, A, u int32
	var e, v, c, B, w, j, C, D, k, E, F, G, x, l, H int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n <= 2 {
		goto e
	}
	r = n
f:
	if 9 < r {
		goto d
	}
g:
	s = 8407709
	if l1 == s {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	h = l1
	i = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t != A {
		goto k
	}
	u = 1
	if t != 0 {
		h = h + u
		i = i + u
		goto j
	}
	e = 1
a:
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 10
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if v < c {
		goto l
	}
	if c <= 0 {
		goto m
	}
	if 536870911 < uint32(c) {
		goto n
	}
	w = 1
	j = int32(uint32(c+w)>>(uint(w)%32)) + c
o:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	D = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	k = m.T0[D].(func(*base.Module, int32, int32) int32)(m, C, j<<2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if k == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = k
	G = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	x = k
	l = G
q:
	*(*int32)(unsafe.Add(a, uint32(x+l<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = l1
	m.StepsLeft = b
	return
e:
	o = 8812951
	if l1 == o {
		goto r
	}
	if l1 == 0 {
		goto s
	}
	f = l1
	g = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p != y {
		goto u
	}
	q = 1
	if p != 0 {
		f = f + q
		g = g + q
		goto t
	}
	d = 1
c:
	if d != 0 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = z
	goto f
r:
	d = 1
	goto c
s:
	d = 0
	goto c
u:
	d = 0
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 3
	goto g
h:
	e = 1
	goto a
i:
	e = 0
	goto a
k:
	e = 0
	goto a
n:
	m.StepsLeft = b - 1
	Fn12317(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	m.StepsLeft = b
	return
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	x = B
	l = v
	goto q
m:
	j = 10
	goto o
b:
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn12317(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn12689(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var K, o, p, L, at, N, c, au, O, q, r, P, av, Q, d, aw int32
	var R, s, t, S, ax, T, e, ay, U, u, v, V, az, W, f, aA int32
	var X, w, x, Y, aB, Z, g, aC, aa, y, z, ab, aD, ac, h, aE int32
	var ad, A, B, ae, aF, af, i, aG, ag, C, D, ah, aH, ai, j, aI int32
	var aj, E, F, ak, aJ, al, k, aK, am, G, H, an, aL, ao, l, aM int32
	var ap, I, J, aq, aN, ar, n, as, aO int32
	K = 8419408
	if K == l0 {
		goto l
	}
	if l0 == 0 {
		goto m
	}
	o = K
	p = l0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if L != at {
		goto o
	}
	N = 1
	if L != 0 {
		o = o + N
		p = p + N
		goto n
	}
	c = 1
a:
	if c != 0 {
		goto p
	}
	O = 8755516
	if O == l0 {
		goto q
	}
	if l0 == 0 {
		goto r
	}
	q = O
	r = l0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	av = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if P != av {
		goto t
	}
	Q = 1
	if P != 0 {
		q = q + Q
		r = r + Q
		goto s
	}
	d = 1
b:
	if d != 0 {
		goto u
	}
	R = 8650262
	if R == l0 {
		goto v
	}
	if l0 == 0 {
		goto w
	}
	s = R
	t = l0
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if S != ax {
		goto y
	}
	T = 1
	if S != 0 {
		s = s + T
		t = t + T
		goto x
	}
	e = 1
c:
	if e != 0 {
		goto z
	}
	U = 8535279
	if U == l0 {
		goto A
	}
	if l0 == 0 {
		goto B
	}
	u = U
	v = l0
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if V != az {
		goto D
	}
	W = 1
	if V != 0 {
		u = u + W
		v = v + W
		goto C
	}
	f = 1
d:
	if f != 0 {
		goto E
	}
	X = 8812950
	if X == l0 {
		goto F
	}
	if l0 == 0 {
		goto G
	}
	w = X
	x = l0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if Y != aB {
		goto I
	}
	Z = 1
	if Y != 0 {
		w = w + Z
		x = x + Z
		goto H
	}
	g = 1
e:
	if g != 0 {
		goto J
	}
	aa = 8407357
	if aa == l0 {
		goto K
	}
	if l0 == 0 {
		goto L
	}
	y = aa
	z = l0
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if ab != aD {
		goto N
	}
	ac = 1
	if ab != 0 {
		y = y + ac
		z = z + ac
		goto M
	}
	h = 1
f:
	if h != 0 {
		goto O
	}
	ad = 8438891
	if ad == l0 {
		goto P
	}
	if l0 == 0 {
		goto Q
	}
	A = ad
	B = l0
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ae != aF {
		goto S
	}
	af = 1
	if ae != 0 {
		A = A + af
		B = B + af
		goto R
	}
	i = 1
g:
	if i != 0 {
		goto T
	}
	ag = 8723612
	if ag == l0 {
		goto U
	}
	if l0 == 0 {
		goto V
	}
	C = ag
	D = l0
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if ah != aH {
		goto X
	}
	ai = 1
	if ah != 0 {
		C = C + ai
		D = D + ai
		goto W
	}
	j = 1
h:
	if j != 0 {
		goto Y
	}
	aj = 8812951
	if aj == l0 {
		goto Z
	}
	if l0 == 0 {
		goto aa
	}
	E = aj
	F = l0
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ak != aJ {
		goto ac
	}
	al = 1
	if ak != 0 {
		E = E + al
		F = F + al
		goto ab
	}
	k = 1
i:
	if k != 0 {
		goto ad
	}
	am = 8407709
	if am == l0 {
		goto ae
	}
	if l0 == 0 {
		goto af
	}
	G = am
	H = l0
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if an != aL {
		goto ah
	}
	ao = 1
	if an != 0 {
		G = G + ao
		H = H + ao
		goto ag
	}
	l = 1
j:
	if l != 0 {
		goto ai
	}
	ap = 8630137
	if ap == l0 {
		goto aj
	}
	if l0 == 0 {
		goto ak
	}
	I = ap
	J = l0
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if aq != aN {
		goto am
	}
	ar = 1
	if aq != 0 {
		I = I + ar
		J = J + ar
		goto al
	}
	n = 1
k:
	if n != 0 {
		goto an
	}
	as = 24136280
ao:
	aO = *(*int32)(unsafe.Add(b, uint32(as)+4))
	m.StepsLeft = a
	return aO
l:
	c = 1
	goto a
m:
	c = 0
	goto a
o:
	c = 0
	goto a
p:
	au = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a
	return au
q:
	d = 1
	goto b
r:
	d = 0
	goto b
t:
	d = 0
	goto b
u:
	aw = *(*int32)(unsafe.Add(b, _consts[82]))
	m.StepsLeft = a
	return aw
v:
	e = 1
	goto c
w:
	e = 0
	goto c
y:
	e = 0
	goto c
z:
	ay = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a
	return ay
A:
	f = 1
	goto d
B:
	f = 0
	goto d
D:
	f = 0
	goto d
E:
	aA = *(*int32)(unsafe.Add(b, _consts[84]))
	m.StepsLeft = a
	return aA
F:
	g = 1
	goto e
G:
	g = 0
	goto e
I:
	g = 0
	goto e
J:
	aC = *(*int32)(unsafe.Add(b, _consts[85]))
	m.StepsLeft = a
	return aC
K:
	h = 1
	goto f
L:
	h = 0
	goto f
N:
	h = 0
	goto f
O:
	aE = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = a
	return aE
P:
	i = 1
	goto g
Q:
	i = 0
	goto g
S:
	i = 0
	goto g
T:
	aG = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a
	return aG
U:
	j = 1
	goto h
V:
	j = 0
	goto h
X:
	j = 0
	goto h
Y:
	aI = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a
	return aI
Z:
	k = 1
	goto i
aa:
	k = 0
	goto i
ac:
	k = 0
	goto i
ad:
	aK = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a
	return aK
ae:
	l = 1
	goto j
af:
	l = 0
	goto j
ah:
	l = 0
	goto j
ai:
	aM = *(*int32)(unsafe.Add(b, _consts[90]))
	m.StepsLeft = a
	return aM
aj:
	n = 1
	goto k
ak:
	n = 0
	goto k
am:
	n = 0
	goto k
an:
	as = 24136272
	goto ao
}
func Fn12732(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, o, j, g, p, q, h, r, k, s, l, t, d, u, e int32
	var v, w, n, f int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if i < c {
		goto e
	}
	if c <= 0 {
		goto f
	}
	if 536870911 < uint32(c) {
		goto g
	}
	j = 1
	g = int32(uint32(c+j)>>(uint(j)%32)) + c
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	q = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	h = m.T0[q].(func(*base.Module, int32, int32) int32)(m, p, g<<2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn12317(m, k)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	m.StepsLeft = b
	return -1
c:
	*(*int32)(unsafe.Add(a, uint32(n+f<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = l1
	m.StepsLeft = b
	return f
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	n = o
	f = i
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = h
	w = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	n = h
	f = w
	goto c
j:
	e = 0
	m.StepsLeft = b - 1
	Fn12196(m, e, e, e, 1, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto k
	}
	d = 0
	m.StepsLeft = b - 1
	Fn12196(m, d, d, d, 1, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	goto b
f:
	g = 10
	goto h
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn12317(m, l)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12771(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, p, i, j, k, q, r, l, s, n, t, o, u, v, c int32
	var w, x, y, f, g, d int32
	e = -1
	if l0 == 0 {
		d = e
		goto b
	}
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if n != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if o != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	m.StepsLeft = b - 1
	c = Fn12884(m, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = c
	if c == 0 {
		d = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if x == 0 {
		goto j
	}
k:
	if c != 0 {
		goto l
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 0
	f = 8
	g = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l0+f))) = g
	d = 0
b:
	m.StepsLeft = b
	return d
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if h != 0 {
		goto m
	}
n:
	i = 124
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if k == j {
		f = i
		g = j
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if q == 0 {
		goto o
	}
p:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = l
	f = i
	g = l
	goto d
m:
	m.StepsLeft = b - 1
	Fn12828(m, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
		goto n
	}
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn12885(m, k)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto p
f:
	m.StepsLeft = b - 1
	Fn12828(m, n)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if u == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto i
q:
	m.StepsLeft = b - 1
	Fn12885(m, o)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto r
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if y == 0 {
		goto c
	}
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 8140
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	goto c
}
func Fn12784(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, j, h, n, o, k, p, q, c, r, i, s, e, t, f int32
	var u int32
	var g int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d <= l {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	c = m.T0[q].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
		g = 0
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(c))) = 3
		i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i + 1
		s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(s+i<<2))) = c
		m.StepsLeft = b
		return c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	f = 0
	m.StepsLeft = b - 1
	Fn12196(m, f, f, f, 14, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	e = 0
	m.StepsLeft = b - 1
	Fn12196(m, e, e, e, 14, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	if d <= 0 {
		goto f
	}
	if 536870911 < uint32(d) {
		goto e
	}
	j = 1
	h = int32(uint32(d+j)>>(uint(j)%32)) + d
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	k = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, h<<2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k
	goto c
f:
	h = 4
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn12794(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, j, t, d, k, u, v, w, x, y, e, l, n int32
	var z, A, o, p, B, C, q, r, D, E, F, f, s, G, H, I int32
	var J int32
	g = 0
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < h {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 5 {
		f = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != 0 {
		goto k
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = F
c:
	if f != 136 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto f
g:
	c = g
	i = h
	j = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(t+c)))
	if d != 0 {
		goto m
	}
	e = i
n:
	l = j + 1
	if l < e {
		c = c + 4
		i = e
		j = l
		goto l
	}
	goto h
m:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k != 0 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = y
	goto n
o:
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto p
	}
a:
	m.StepsLeft = b
	return
i:
	z = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
k:
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q != 5 {
		f = q
		goto c
	}
	goto d
	goto d
}
func Fn12977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, d, q, r, h, c, i, s, j, t, u, v, w, k, x, y int32
	var z, l, A, B, f, n, g, e, C, o, D, E, F, G int32
	_ = q
	p = m.G0
	d = p - 32
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = 0
	m.StepsLeft = a - 1
	q = Fn12940(m, d+28, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l7 == 0 {
		goto e
	}
	i = l7
f:
	s = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if l5 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	t = Fn12616(m, 8389528)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn12630(m, t, l5)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn12630(m, v, 8389356)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if l4 == 0 {
		l = k
		goto c
	}
	m.StepsLeft = a - 1
	y = Fn12630(m, k, l4)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	f = y
h:
	n = f
	g = f
i:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(d+16))) = e
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(b, uint32(d))) = s
	m.StepsLeft = a - 1
	Fn12948(m, l0, l2, 3004, 2, e, e, e, 9096088, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if o != 0 {
		goto j
	}
k:
	if g != 0 {
		goto l
	}
d:
	m.G0 = d + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
e:
	switch l6 - 1 {
	case 0, 3:
		h = 8587479
		goto m
	case 1:
		goto n
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	default:
	}
	switch l6 - 2000 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
o:
	h = 8445616
m:
	c = h
a:
	i = c
	goto f
E:
	c = 8588465
	goto a
D:
	c = 8750926
	goto a
n:
	c = 9005762
	goto a
A:
	c = 8441513
	goto a
z:
	c = 8441489
	goto a
y:
	c = 8441540
	goto a
B:
	c = 8722435
	goto a
s:
	c = 9011866
	goto a
r:
	c = 9013464
	goto a
q:
	c = 9013441
	goto a
x:
	c = 8596401
	goto a
v:
	c = 8587084
	goto a
w:
	c = 8587061
	goto a
u:
	c = 8596422
	goto a
C:
	c = 8692828
	goto a
t:
	c = 8596381
	goto a
p:
	c = 8587193
	goto a
c:
	m.StepsLeft = a - 1
	A = Fn12630(m, l, 9018702)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	f = A
	goto h
g:
	j = 0
	if l4 != 0 {
		n = l4
		g = j
		goto i
	}
	l = j
	goto c
j:
	D = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = 0
	goto k
l:
	F = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	m.T0[F].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn13023(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, q, r, c, i, j, k, l, n, s, t, u, v, w, x int32
	var f, y, z, o, e, A, B, C, d, D, p int32
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if h == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, q, l1, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if i < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if base.B2i32(j != -1)&base.B2i32(j <= i) != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+108))
	l = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if l&32 != 0 {
		goto f
	}
g:
	n = 3
	m.StepsLeft = b - 1
	s = Fn12997(m, c, n, l1, l2, n)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != -1 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn12616(m, 9061253)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn12630(m, u, 9023075)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn12630(m, w, 9097999)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	switch z - 1 {
	case 0:
		goto h
	case 1:
		o = 1818
		goto d
	default:
	}
i:
	if f != 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = -1
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 2
	D = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if D != 0 {
		goto a
	}
	p = 111
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = l & -33
	goto g
d:
	e = 0
	m.StepsLeft = b - 1
	Fn12932(m, c, 2, o, e, e, f, 8590981, e, e, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto i
h:
	o = 3069
	goto d
j:
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn13024(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, q, r, c, i, j, k, l, n, s, t, u, v, w, x int32
	var f, y, z, o, e, A, B, C, d, D, p int32
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if h == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, q, l1, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if i < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if base.B2i32(j != -1)&base.B2i32(j <= i) != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+108))
	l = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if l&32 != 0 {
		goto f
	}
g:
	n = 3
	m.StepsLeft = b - 1
	s = Fn12997(m, c, n, l1, l2, n)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != -1 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn12616(m, 9061253)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn12630(m, u, 9023075)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn12630(m, w, 9097999)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	switch z - 1 {
	case 0:
		goto h
	case 1:
		o = 1818
		goto d
	default:
	}
i:
	if f != 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = -1
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 2
	D = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if D != 0 {
		goto a
	}
	p = 111
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = l & -33
	goto g
d:
	e = 0
	m.StepsLeft = b - 1
	Fn12932(m, c, 2, o, e, e, f, 8590981, e, e, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto i
h:
	o = 3069
	goto d
j:
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn13025(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, p, q, c, i, j, k, l, r, s, t, u, v, w, f int32
	var x, y, n, e, z, A, B, d, C, o int32
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, p, l1, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if i < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if base.B2i32(j != -1)&base.B2i32(j <= i) != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+108))
	l = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if l&32 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	r = Fn12997(m, c, 4, l1, l2, 3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != -1 {
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn12616(m, 9061253)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn12630(m, t, 9023075)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn12630(m, v, 9097999)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	switch y - 1 {
	case 0:
		goto h
	case 1:
		n = 1818
		goto d
	default:
	}
i:
	if f != 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = -1
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 2
	C = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if C != 0 {
		goto a
	}
	o = 111
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = l & -33
	goto g
d:
	e = 0
	m.StepsLeft = b - 1
	Fn12932(m, c, 2, n, e, e, f, 8590981, e, e, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto i
h:
	n = 3069
	goto d
j:
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn13131(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, c, p, q, k, r, s, g, t, d, u, v, h, w, i int32
	var x, y, j, z, A, B, l, C, n, D, E, e int32
	_, _ = p, u
	o = m.G0
	f = o - 32
	m.G0 = f
	if l0 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	g = s
e:
	if g == 0 {
		goto f
	}
	h = -1
	if g == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	i = w
h:
	if i == 0 {
		e = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if x != 16 {
		e = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	j = Fn12611(m, y, 8947130)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if j < 0 {
		e = h
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto i
	}
	n = j
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn12521(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = n
a:
	m.G0 = f + 32
	m.StepsLeft = b
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 9102687
	c = 0
	m.StepsLeft = b - 1
	p = Fn12206(m, c, c, c, c, c, 25, 1, 3, c, c, c, c, c, 8534156, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		e = -1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	g = 0
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 9102359
	d = 0
	m.StepsLeft = b - 1
	u = Fn12206(m, d, d, d, t, d, 25, 1, 3, d, d, d, d, d, 8534156, f+16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	e = -1
	goto a
g:
	i = 0
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	l = Fn12611(m, B, 9104214)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l < 0 {
		e = h
		goto a
	}
	n = j + l
	goto j
}
func Fn13160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, e, p, q, f, r, s, t, u, v, g int32
	var w, x, h, y, z, A, B, i, C, D, E, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = b - 1
	k = Fn12464(m, l1, l2, 8732768, c+12)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		d = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if r != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	y = Fn12464(m, l1, l2, 0, c+12)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		goto h
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = E
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn12196(m, o, e, p, 11, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	s = Fn12464(m, l1, l2, 8732800, c+12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		d = h
		goto b
	}
	goto g
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn12196(m, v, g, w, 11, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto j
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn12196(m, B, i, C, 11, i)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, V, j, W, D, X, E, p, F, Y, k, d, Z, G, H, e int32
	var t, I, u, J, v, K, L, g, h, i, N, w, q, O, f, l int32
	var x, aa, y, P, z, c, Q, R, ab, A, ac, ad, n, ae, r, af int32
	var ag, ah, B, C, S, ai, T, o, aj, ak, U, al int32
	s = 0
	if l2 == s {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch V - 1 {
	case 0, 8:
		goto l
	default:
	}
b:
	m.StepsLeft = b
	return 0
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if W <= 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if D != 0 {
		goto m
	}
	E = s
n:
	p = 0
	F = s
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = *(*int32)(unsafe.Add(a, uint32(Y+p)))
	d = 0
	if k == d {
		c = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Z != 9 {
		goto p
	}
	m.StepsLeft = b - 1
	G = Fn12461(m, k)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		e = G
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if H == 0 {
		c = d
		goto a
	}
	e = H
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 18 < uint32(t) {
		c = d
		goto a
	}
	I = int32(1) << (uint(t) % 32)
	if I&408 == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if v == 0 {
		c = d
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if K == 0 {
		c = d
		goto a
	}
	Q = v
	R = K
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	A = ab<<8 | R
h:
	if A == E {
		goto s
	}
	if l3 == 0 {
		goto d
	}
	m.StepsLeft = b
	return 1
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	E = X<<8 | D
	goto n
i:
	goto b
d:
	U = F + 1
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if U < al {
		p = p + 4
		F = U
		goto o
	}
	goto i
a:
	A = c
	goto h
p:
	e = k
	goto g
t:
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L == 0 {
		c = d
		goto a
	}
	g = L
	h = d
	i = 2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 1 < uint32(N-3) {
		f = h
		l = i
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if w == 0 {
		f = h
		l = i
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if q == 0 {
		f = h
		l = i
		goto e
	}
	if i == 1 {
		goto u
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if O != 0 {
		goto v
	}
	f = q
	l = 1
e:
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == 0 {
		goto k
	}
	switch N - 5 {
	case 0, 9:
		goto k
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aa != 17 {
		g = x
		h = f
		i = l
		goto j
	}
k:
	if g == e {
		c = f
		goto a
	}
	y = g
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if P != 0 {
		g = P
		h = f
		i = l
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if z == 0 {
		c = f
		goto a
	}
	if z != e {
		y = z
		goto w
	}
	c = f
	goto a
q:
	if I&6 != 0 {
		goto t
	}
	if t != 18 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u == 0 {
		c = d
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if J == 0 {
		c = d
		goto a
	}
	Q = u
	R = J
	goto r
v:
	c = O<<8 | q
	goto a
u:
	A = q<<8 + h
	goto h
s:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+p)))
	m.StepsLeft = b - 1
	n = Fn12451(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto f
	}
	if n == 0 {
		goto x
	}
	if l2 == n {
		goto y
	}
	if l2 == 0 {
		goto z
	}
	if n == 0 {
		goto A
	}
	B = l2
	C = n
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if S != ai {
		goto C
	}
	T = 1
	if S != 0 {
		B = B + T
		C = C + T
		goto B
	}
	o = 1
c:
	aj = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto f
	}
	if o != 0 {
		goto D
	}
	if l3 == 0 {
		goto d
	}
	m.StepsLeft = b
	return 1
f:
	m.StepsLeft = b
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)+132))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+128))
	m.StepsLeft = b - 1
	Fn12196(m, af, 0, ag, 12, r+136)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto f
	}
	m.StepsLeft = b
	return 0
y:
	o = 1
	goto c
z:
	o = 0
	goto c
A:
	o = 0
	goto c
C:
	o = 0
	goto c
D:
	if l3 != 0 {
		goto d
	}
	m.StepsLeft = b
	return 1
}
func Fn13281(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var b, j, f, w, o, k, x, y, h, z, g, A, l, B, i, p int32
	var q, C, e, D, E, F, r, s, t, u, G, n, v, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		c = b
		goto a
	}
	if l1 == 0 {
		goto c
	}
	g = l1
d:
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch A - 9 {
	case 0, 9:
		c = b
		goto a
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if l != 0 {
		goto e
	}
	q = g
f:
	C = *(*int32)(unsafe.Add(a, uint32(q)+20))
	e = C
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if e == 0 {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if e == E {
		c = b
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if F != e {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
	s = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if s == 0 {
		e = r
		goto g
	}
	t = e
	u = s
i:
	G = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if G == 9 {
		c = b
		goto a
	}
	n = u
j:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if v != 0 {
		n = v
		goto j
	}
	c = n
a:
	m.StepsLeft = d
	return c
c:
	f = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if f == 0 {
		c = b
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = w - 2
	if o != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = y
b:
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	g = h
	goto d
k:
	if o != 16 {
		h = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		c = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if x != 18 {
		h = k
		goto b
	}
	c = b
	goto a
e:
	B = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if B == 14 {
		goto l
	}
	i = g
m:
	p = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if p != 0 {
		t = i
		u = p
		goto i
	}
	q = i
	goto f
l:
	i = l
	goto m
h:
	m.StepsLeft = d
	return e
}
func Fn13588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, D, E, F, G, H, c, n, I, s, J, t, ai, u, l, d int32
	var o, e, K, i, aj, L, v, p, w, N, O, P, Q, x, R, S int32
	var y, T, U, z, A, B, ak, V, q, C, r, W, X, Y, f, g int32
	var h, Z, aa, ab, ac, ad, ae, af, j, ag, ah, al, am int32
	_ = aj
	k = l1
	if k == 0 {
		goto g
	}
	D = 1
	E = int32(uint32(l2)>>11) & 3
	switch E - D {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		G = D
		H = E
	}
k:
	m.StepsLeft = b - 1
	c = Fn26295(m, 20)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	n = Fn26295(m, k+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n == 0 {
		goto m
	}
	if k != 0 {
		goto n
	}
o:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(k)
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(I)
	if G != 0 {
		goto p
	}
	s = 0
	if c == s {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		goto r
	}
	ag = J
s:
	ah = ag
t:
	if ah != 5 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn26296(m, al)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn26296(m, am)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26296(m, c)
	a = m.M
	b = m.StepsLeft
	if l3 != 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return 0
c:
	G = 0
	H = F
	goto k
h:
	F = 2
	goto c
j:
	if l3 != 0 {
		goto x
	}
y:
	m.StepsLeft = b
	return 0
i:
	F = 4
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	goto y
l:
	if l3 != 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 14
	goto A
m:
	if l3 != 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	Fn26296(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
B:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 14
	goto C
n:
	base.MemoryCopy(m, n, l0, k)
	goto o
p:
	m.StepsLeft = b
	return c
q:
	ah = 1
	goto t
r:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if t == 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 1
	l = 0
	d = s
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = l + ai
	e = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 0 <= base.I32_extend8_s(e) {
		goto F
	}
	i = 1
	aj = base.B2i32(e&224 == 192)
	if e&224 == 192 {
		goto G
	}
	if e&240 == 224 {
		goto H
	}
	L = 0
	if e&248 != 240 {
		f = L
		g = d
		h = i
		goto a
	}
	v = L
	p = 3
	w = 7
d:
	N = l + p
	if uint32(t) <= uint32(N) {
		goto I
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if O&192 != 128 {
		goto J
	}
	P = e & w
	Q = P << 6
	x = Q | O&63
	if e&224 == 192 {
		goto K
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if R&192 != 128 {
		goto L
	}
	S = x << 6
	y = S | R&63
	if v != 0 {
		goto M
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if T&192 != 128 {
		goto N
	}
	U = y << 6
	z = U | T&63
	A = U
	B = y
e:
	ak = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[91])))
	if uint32(z) < uint32(ak) {
		goto O
	}
	V = 0
	if base.B2i32(B&131040 == 864)|base.B2i32(1114111 < uint32(A)) != 0 {
		f = V
		g = d
		h = i
		goto a
	}
	q = V
	C = N
	r = d
f:
	W = C + 1
	if uint32(W) < uint32(t) {
		u = q
		l = W
		d = r
		goto E
	}
	X = q
	Y = r
P:
	f = X
	g = Y
	h = 0
a:
	switch H {
	case 0:
		goto Q
	case 1:
		goto R
	case 2, 3:
		goto S
	default:
		j = 4
	case 5:
		goto T
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	ag = j
	goto s
D:
	X = 1
	Y = s
	goto P
F:
	if int32(1)<<(uint(e)%32)&9728 != 0 {
		goto U
	}
	K = 0
V:
	if base.B2i32(31 < uint32(e))|K != 0 {
		q = u
		C = l
		r = d
		goto f
	}
	q = u
	C = l
	r = 1
	goto f
U:
	K = base.B2i32(uint32(e) <= 13)
	goto V
G:
	v = 0
	p = 1
	w = 31
	goto d
H:
	v = 1
	p = 2
	w = 15
	goto d
I:
	f = 0
	g = d
	h = i
	goto a
J:
	f = 0
	g = d
	h = i
	goto a
K:
	z = x
	A = Q
	B = P
	goto e
L:
	f = 0
	g = d
	h = i
	goto a
M:
	z = y
	A = S
	B = x
	goto e
N:
	f = 0
	g = d
	h = i
	goto a
O:
	f = 0
	g = d
	h = i
	goto a
T:
	j = 5
	goto b
Q:
	ac = 1
	if (f^-1|g)&ac == 0 {
		j = ac
		goto b
	}
	ad = 4
	if f&g != 0 {
		goto W
	}
	ae = 3
X:
	if h != 0 {
		goto Y
	}
	af = ae
Z:
	j = af
	goto b
R:
	if g != 0 {
		goto aa
	}
	aa = 1
ab:
	if f != 0 {
		goto ac
	}
	ab = 5
ad:
	j = ab
	goto b
S:
	if h != 0 {
		goto ae
	}
	Z = 2
af:
	j = Z
	goto b
ae:
	Z = 5
	goto af
aa:
	aa = 5
	goto ab
ac:
	ab = aa
	goto ad
W:
	ae = ad
	goto X
Y:
	af = ad
	goto Z
u:
	m.StepsLeft = b
	return c
v:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	goto w
}
func Fn13651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var l, n, e, b, f, g, o, p, s, h, t, u, v, w, c, i int32
	var q, r, j, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(l3) < 4 {
		j = l
		k = -2
		goto a
	}
	n = 4
	e = n
	b = l
	f = -1
	g = l3 - n
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	o = e - 4
	p = o + l2
	if b != 0 {
		goto d
	}
	h = l2 + e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h-3))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h-2))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h-1))))
	c = t<<16 | u<<24 | v<<8 | w
e:
	if c != 65279 {
		goto f
	}
	i = b
g:
	q = f - 8
	if 4 <= uint32(g) {
		goto h
	}
b:
	j = i
	k = q - 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	m.StepsLeft = d
	return k
i:
	if base.B2i32(c&2095104 == 55296)|base.B2i32(1114111 < uint32(c)) != 0 {
		j = b
		k = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	m.StepsLeft = d
	return e
d:
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	c = s
	goto e
f:
	if c != -131072 {
		goto i
	}
	i = b ^ 1
	goto g
h:
	r = 4
	if uint32(o) < 1073741819 {
		e = e + r
		b = i
		f = q
		g = g - r
		goto c
	}
	goto b
	goto b
}
func Fn13730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if uint32(l2) <= 127 {
		a = l2
		goto a
	}
	if uint32(l2-160) < 96 {
		b = -160
		c = 24181904
		goto b
	}
	if l2 == 402 {
		goto c
	}
	if uint32(l2-912) < 56 {
		b = -912
		c = 24182000
		goto b
	}
	if uint32(l2-1488) <= 26 {
		goto d
	}
	if l2 == 8319 {
		goto e
	}
	if l2 == 8359 {
		goto f
	}
	if uint32(l2-8728) < 80 {
		b = -8728
		c = 24182064
		goto b
	}
	if l2 == 8976 {
		goto g
	}
	if l2&-2 == 8992 {
		goto h
	}
	if 167 < uint32(l2-9472) {
		goto i
	}
	b = -9472
	c = 24182448
b:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l2+c+b))))
	if d != 0 {
		a = d
		goto a
	}
i:
	return -1
a:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(a)
	return 1
c:
	a = 159
	goto a
d:
	a = l2 - 80
	goto a
e:
	a = 252
	goto a
f:
	a = 158
	goto a
g:
	a = 169
	goto a
h:
	a = l2 | -44
	goto a
}
func Fn13736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var d, a, b, e, c int32
	if uint32(l2) <= 127 {
		c = l2
		goto b
	}
	if uint32(l2-160) < 96 {
		a = -160
		b = 24183488
		goto a
	}
	if uint32(l2-304) < 104 {
		a = -304
		b = 24184528
		goto a
	}
	if l2&-32 == 704 {
		goto c
	}
	if l2 == 960 {
		goto d
	}
	if uint32(l2-8208) < 56 {
		a = -8208
		b = 24185936
		goto a
	}
	d = l2 & -8
	if d == 8480 {
		goto e
	}
	if uint32(l2-8704) < 104 {
		a = -8704
		b = 24188192
		goto a
	}
	if l2 == 9674 {
		goto f
	}
	if d != 64256 {
		goto g
	}
	a = -64256
	b = 24183584
a:
	e = int32(*(*uint8)(unsafe.Add(f, uint32(l2+b+a))))
	if e != 0 {
		c = e
		goto b
	}
g:
	return -1
b:
	*(*uint8)(unsafe.Add(f, uint32(l1))) = uint8(c)
	return 1
c:
	a = -704
	b = 24188112
	goto a
d:
	c = 185
	goto b
e:
	a = -8480
	b = 24188184
	goto a
f:
	c = 215
	goto b
}
func Fn13800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, e, c, f, g, h, a int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch d - 43 {
	case 0, 1, 2, 3, 4, 79, 80, 81, 82, 83:
		goto b
	default:
		a = -1
	}
a:
	return a
b:
	if uint32(l2) < 2 {
		a = -2
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if 93 < uint32((e-33)&255) {
		goto c
	}
	c = d*94 + e
	if 11500 < uint32(c) {
		goto d
	}
	if 4544 < uint32(c) {
		goto e
	}
	f = 24295856
	g = -8150
f:
	h = int32(*(*uint16)(unsafe.Add(b, uint32(f+c<<1+g))))
	if h == 65533 {
		a = -1
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	a = 2
	goto a
c:
	return -1
d:
	f = 24296800
	g = -23002
	goto f
e:
	return -1
}
func Fn13834(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var d, c, i, a, g, h, j, e, b int32
	d = int32(*(*uint8)(unsafe.Add(f, uint32(l1))))
	if base.B2i32(uint32(d-33) < 7)|base.B2i32(d == 66) == 0 {
		goto d
	}
e:
	c = -1
	i = int32(*(*uint8)(unsafe.Add(f, uint32(l1)+1)))
	if 93 < uint32((i-33)&255) {
		b = c
		goto a
	}
	a = d*94 + i
	if uint32(a) <= 6236 {
		goto f
	}
	if uint32(a) <= 6424 {
		goto g
	}
	if 11825 < uint32(a) {
		b = c
		goto a
	}
	g = 24440224
	h = -12850
c:
	j = int32(*(*uint16)(unsafe.Add(f, uint32(h+(g+a<<1)))))
	if j == 65533 {
		b = c
		goto a
	}
	e = j
b:
	*(*int32)(unsafe.Add(f, uint32(l0))) = e
	b = 2
a:
	return b
d:
	if 57 < uint32((d-68)&255) {
		b = -1
		goto a
	}
	goto e
f:
	if uint32(a) < 3635 {
		goto h
	}
	switch a - 3706 {
	case 0:
		e = 20128
		goto b
	default:
		b = c
		goto a
	case 7:
		goto i
	case 12:
		goto j
	}
h:
	g = 24439136
	h = -6270
	goto c
j:
	e = 21241
	goto b
i:
	e = 20907
	goto b
g:
	if 6271 <= uint32(a) {
		b = c
		goto a
	}
	g = 24440144
	h = -12474
	goto c
}
func Fn13983(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, e, c, d, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
	_, _ = s, u
	f = m.G0
	e = f - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(g) <= uint32(c) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(h) <= uint32(c) {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(j) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
a:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	z = Fn13997(m, y, l1, l2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = z
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, _consts[92]))
	if o != 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if l == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn13922(m, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto a
b:
	m.StepsLeft = b
	return
f:
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 75669648
	t = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = t - q
	u = 75669684
	v = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = v - 1
	goto g
}
func Fn13998(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, d, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	_, _ = s, u
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return
e:
	c = e
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(g) <= uint32(c) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(h) <= uint32(c) {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(j) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
a:
	if f != 0 {
		c = f
		goto g
	}
	goto f
c:
	o = *(*int32)(unsafe.Add(a, _consts[92]))
	if o != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if l == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn13922(m, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto a
b:
	m.StepsLeft = b
	return
i:
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = 75669648
	t = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = t - q
	u = 75669684
	v = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = v - 1
	goto j
}
func Fn14017(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, c, d, h, i, j, k, l, f, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F int32
	_, _, _ = j, A, C
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = g - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	if e == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto f
	}
	f = c
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn14039(m, f, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(p) <= uint32(l0) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(q) <= uint32(l0) {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l0) < uint32(s) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l0
	m.StepsLeft = b
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = l
		goto g
	}
a:
	m.StepsLeft = b
	return
b:
	w = *(*int32)(unsafe.Add(a, _consts[92]))
	if w != 0 {
		goto i
	}
j:
	E = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
c:
	u = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if u == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn13922(m, c, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	r = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l0
	m.StepsLeft = b
	return
i:
	x = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 75669648
	B = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = B - y
	C = 75669684
	D = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = D - 1
	goto j
}
func Fn14042(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y int32
	_, _ = t, v
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if e&144 != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn13986(m, l0)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto f
	}
b:
	m.StepsLeft = b
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(h) <= uint32(c) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(i) <= uint32(c) {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(k) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto h
c:
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[92]))
	if p != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if n == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn13922(m, d, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto a
j:
	q = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 75669648
	u = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = u - r
	v = 75669684
	w = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = w - 1
	goto k
}
func Fn14066(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, l, g, e, n, o, p, q, r, d, h, s, t, u, v int32
	var f, i, w, j, x, y, z, A, B int32
	var C, D int64
	_, _, _ = p, t, A
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if k&144 != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	e = g & -4097
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(e)
	if g&18 == 0 {
		d = e
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if n&32 != 0 {
		d = e
		goto b
	}
	o = e | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(o)
	m.StepsLeft = c - 1
	p = Fn14053(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	d = r
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if d&2 == 0 {
		goto g
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if s == h {
		f = d
		goto c
	}
	m.StepsLeft = c - 1
	t = Fn14058(m, b, h)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	f = v
c:
	if f&18 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f&1024 != 0 {
		goto h
	}
	j = i
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if j <= y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	A = Fn13985(m, z, 8669297, -1, 1, 0)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	Fn13986(m, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto f
	}
a:
	m.StepsLeft = c
	return
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(h)
	f = d
	goto c
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	j = w + i
	goto i
}
func Fn14095(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, l, n, o, p, i, q, r, s, t, u, v, w, x int32
	var j, f, e, d, k, y, z int32
	g = 0
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	h = c & 3
	if l1 == h {
		e = c
		d = g
		goto a
	}
	if 2 < uint32(l1) {
		goto c
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+150)))
	if 0 <= l {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+151)))
	if n != 1 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if base.B2i32(c&64 == 0)&base.B2i32(l1 == 2)|base.B2i32(o < 10) != 0 {
		goto f
	}
	f = c&252 | l1
g:
	*(*uint8)(unsafe.Add(a, uint32(l0)+153)) = uint8(f)
	e = f
	d = g
a:
	k = e & 3
	if k != 0 {
		goto h
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+146)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(z)
	m.StepsLeft = b
	return d
c:
	e = c
	d = 1
	goto a
d:
	e = c
	d = 1
	goto a
e:
	e = c
	d = 5
	goto a
f:
	p = c&252 | l1
	*(*uint8)(unsafe.Add(a, uint32(l0)+153)) = uint8(p)
	m.StepsLeft = b - 1
	i = Fn13988(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if i != 0 {
		goto i
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	if l1 == 2 {
		goto j
	}
	j = 0
k:
	f = x&-65 | j
	goto g
b:
	m.StepsLeft = b
	return 0
i:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	s = r&252 | h
	*(*uint8)(unsafe.Add(a, uint32(l0)+153)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	u = Fn13980(m, t, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	e = w
	d = u
	goto a
j:
	j = 64
	goto k
h:
	y = k<<2 ^ 12
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(y)
	m.StepsLeft = b
	return d
}
func Fn14275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, k, h, l, q, d, r, c, n, s, e, t, u, v, w int32
	var x, f, y, z, A, i, B, g int32
	var o, C int64
	j = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if p == j {
		goto e
	}
	k = -1
	h = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = k + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if q <= l {
		goto g
	}
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	c = *(*int32)(unsafe.Add(a, uint32(r+h)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == d {
		g = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t < 2 {
		g = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 1
	switch l1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+84))
	f = x
b:
	if f == 0 {
		i = d
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if y <= l2 {
		i = d
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o & -268435457
	m.StepsLeft = b - 1
	z = m.T0[f].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C | o&268435456
	i = z
c:
	m.StepsLeft = b - 1
	Fn14017(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	g = i
a:
	if g == 0 {
		k = l
		h = h + 4
		goto f
	}
	m.StepsLeft = b
	return g
e:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return 0
i:
	w = *(*int32)(unsafe.Add(a, uint32(e)+88))
	f = w
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2 + 1
	v = *(*int32)(unsafe.Add(a, uint32(e)+80))
	f = v
	goto b
d:
	m.StepsLeft = b
	return 0
}
func Fn14325(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var av, n, T, aw, ax, o, u, U, v, V, w, x, W, p, X, Y int32
	var y, z, A, Z, aa, c, B, q, e, g, ab, ay, C, D, h, f int32
	var r, az, E, d, s, aA, F, G, H, ac, ad, ae, af, k, I, ag int32
	var aB, aC, ah, i, ai, t, J, K, L, aD, aE, N, aj, ak, O, al int32
	var am, aF, an, aG int32
	var ao, P, ap, Q, aq, R, ar, as, at, au, aH, j, S int64
	var l float64
	av = m.G0
	n = av - 16
	m.G0 = n
	T = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if T&45 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	aw = Fn14100(m, l0, l0)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto l
	}
	if aw&2 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	u = n + 8
	U = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
	V = 0
	ao = 0
	w = 1
	if v == w {
		goto m
	}
	x = 3 - v
	W = U & -2
	if W <= x {
		z = x
		A = V
		goto c
	}
	p = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(o+p))))
	Y = base.B2i32(X != 0)
	if X != 0 {
		z = p
		A = Y
		goto c
	}
	y = p + 2
	if y < W {
		p = y
		goto n
	}
	z = y
	A = Y
c:
	Z = 1
	aa = z ^ Z
	c = 2
	B = A
	q = o + v&Z
o:
	e = o + aa
	if uint32(e) <= uint32(q) {
		h = q
		f = w
		goto d
	}
	g = q
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[97]))))
	if ay&1 != 0 {
		goto q
	}
	switch ab - 43 {
	case 0:
		goto r
	default:
		D = g
	case 2:
		goto s
	}
e:
	h = D
	f = w
d:
	if uint32(e) <= uint32(h) {
		d = h
		goto f
	}
	r = h
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if az != 48 {
		d = r
		goto f
	}
	E = r + c
	if uint32(E) < uint32(e) {
		r = E
		goto t
	}
	d = E
f:
	if uint32(e) <= uint32(d) {
		goto u
	}
	s = 0
	P = ao
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = int32(*(*int8)(unsafe.Add(b, uint32(s+d))))
	F = aA - 48
	if uint32(F) <= 9 {
		goto w
	}
	H = s
	Q = P
x:
	ac = base.B2i32(uint32(F) < 10)
	if 0 <= Q {
		ad = ac
		ae = H
		R = Q
		goto g
	}
	if f != 0 {
		goto y
	}
	aq = int64(-9223372036854775807 - 1)
z:
	af = ac
	k = H
	as = aq
A:
	*(*int64)(unsafe.Add(b, uint32(u))) = as
	if k|base.B2i32(h != d) == 0 {
		goto B
	}
	if af|B != 0 {
		i = B
		goto a
	}
	I = k + d
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = 1
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(aB)+uint32(_consts[97]))))
	if aC&ag == 0 {
		i = ag
		goto a
	}
	ah = I + c
	if uint32(ah) < uint32(e) {
		I = ah
		goto C
	}
	i = 0
a:
	ai = c * 19
	if uint32(k) < uint32(ai) {
		O = i
		goto h
	}
	if uint32(ai) < uint32(k) {
		goto D
	}
	t = 0
	J = d
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(t)+uint32(_consts[98]))))
	aD = base.B2i32(K != L)
	if aD == 0 {
		goto F
	}
G:
	if K != L {
		goto H
	}
	aE = int32(*(*int8)(unsafe.Add(b, uint32(d+c*18))))
	N = aE - 56
I:
	if N < 0 {
		O = i
		goto h
	}
	if f != 0 {
		goto J
	}
	at = int64(-9223372036854775807 - 1)
K:
	*(*int64)(unsafe.Add(b, uint32(u))) = at
	if f != 0 {
		goto L
	}
	aj = i
M:
	if N != 0 {
		goto N
	}
	ak = aj
O:
	O = ak
h:
	al = O
P:
	if 1 < al {
		goto b
	}
	aH = *(*int64)(unsafe.Add(b, uint32(n)+8))
	S = aH
i:
	*(*int64)(unsafe.Add(b, uint32(l0))) = S
	am = 4
Q:
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	an = am | aF&-3520
R:
	aG = an & 64493
	*(*uint16)(unsafe.Add(b, uint32(l0)+16)) = uint16(aG)
	m.G0 = n + 16
	m.StepsLeft = a
	return
k:
	an = T
	goto R
b:
	l = *(*float64)(unsafe.Add(b, uint32(l0)))
	if base.F64_lt(l, float64(-9.223372036854775e+18)) != 0 {
		j = int64(-9223372036854775807 - 1)
		goto j
	}
	if base.F64_gt(l, float64(9.223372036854775e+18)) != 0 {
		j = 9223372036854775807
		goto j
	}
	j = base.I64_trunc_sat_f64_s(l)
j:
	if base.F64_eq(l, float64(0)) != 0 {
		S = j
		goto i
	}
	if base.B2i32(base.I64_reinterpret_f64(l) != base.I64_reinterpret_f64(base.F64_convert_i64_s(j)))|base.B2i32(uint64(j-2251799813685248) < 18442240474082181120) != 0 {
		am = 8
		goto Q
	}
	S = j
	goto i
l:
	m.StepsLeft = a
	return
m:
	aa = U
	c = 1
	B = V
	q = o
	goto o
q:
	C = g + c
	if uint32(C) < uint32(e) {
		g = C
		goto p
	}
	D = C
	goto e
r:
	D = g + c
	goto e
s:
	h = g + c
	f = 0
	goto d
g:
	if f != 0 {
		goto S
	}
	ar = 0 - R
T:
	af = ad
	k = ae
	as = ar
	goto A
u:
	ad = 1
	ae = 0
	R = ao
	goto g
w:
	ap = base.I64_extend_i32_u(F) + P*10
	G = s + c
	if uint32(d+G) < uint32(e) {
		s = G
		P = ap
		goto v
	}
	H = G
	Q = ap
	goto x
y:
	aq = 9223372036854775807
	goto z
S:
	ar = R
	goto T
B:
	i = -1
	goto a
D:
	if f != 0 {
		goto U
	}
	au = int64(-9223372036854775807 - 1)
V:
	*(*int64)(unsafe.Add(b, uint32(u))) = au
	al = 2
	goto P
F:
	if uint32(t) < 17 {
		t = t + 1
		J = J + c
		goto E
	}
	goto G
H:
	N = (base.I32_extend8_s(K) - base.I32_extend8_s(L)) * 10
	goto I
J:
	at = 9223372036854775807
	goto K
L:
	aj = 3
	goto M
N:
	ak = 2
	goto O
U:
	au = 9223372036854775807
	goto V
}
func Fn14354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, f, c, h, e, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, d int32
	_, _ = v, x
	g = m.G0
	f = g - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	m.StepsLeft = b - 1
	c = Fn13997(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn14355(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(j) <= uint32(c) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(k) <= uint32(c) {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(n) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	d = e
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	d = 7
	goto b
c:
	r = *(*int32)(unsafe.Add(a, _consts[92]))
	if r != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = e
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if p == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn13922(m, l0, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = e
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	d = e
	goto b
g:
	s = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 75669648
	w = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = w - t
	x = 75669684
	y = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = y - 1
	goto h
}
func Fn14444(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, f, o, k, g, l, d, c, p, q, r, s, t, u, v, h int32
	var w, i, x, n, y, z int32
	var e, A int64
	j = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(o) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
		z = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*uint8)(unsafe.Add(a, uint32(z+f))) = uint8(j)
		m.StepsLeft = b
		return
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		goto d
	}
	g = 100
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(g) {
		goto f
	}
	e = base.I64_extend_i32_u(l) + 101
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(r) <= uint32(c) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(s) <= uint32(c) {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(t) {
		goto a
	}
	A = int64(*(*uint16)(unsafe.Add(a, uint32(d)+318)))
	if uint64(e) <= uint64(A) {
		i = c
		goto b
	}
a:
	m.StepsLeft = b - 1
	u = Fn13943(m, d, c, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto j
	}
	h = u
k:
	if h != 0 {
		i = h
		goto b
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(w)
c:
	m.StepsLeft = b
	return
d:
	g = k << 1
	goto e
f:
	e = base.I64_extend_i32_u(g)
	goto g
b:
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if x != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(n+y))) = uint8(j)
	goto c
h:
	m.StepsLeft = b - 1
	p = Fn13942(m, d, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		h = p
		goto k
	}
j:
	m.StepsLeft = b
	return
i:
	if 129 <= uint64(e) {
		goto a
	}
	i = c
	goto b
}
func Fn14482(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, k, t, d, e, u, v, c, l, j, w, f, g, h, n int32
	var o, x, p, q, r, y, z, A, B int32
	i = 0
	if l1 == i {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k == 0 {
		c = i
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	e = Fn13942(m, t, base.I64_extend_i32_u(d)+1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	if e == 0 {
		c = i
		goto c
	}
	if d != 0 {
		goto e
	}
f:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(e+d))) = uint8(v)
	c = e
c:
	l = l1 + s<<4 - 4
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	if c == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	w = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[97]))))
	if 0 <= w {
		goto b
	}
	if j == 91 {
		goto g
	}
	f = j
h:
	g = 1
	h = c
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g+c))))
	if f == n {
		goto j
	}
	p = g
	q = n
k:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(q)
	r = 1
	g = p + r
	h = h + r
	goto i
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
e:
	base.MemoryCopy(m, e, k, d)
	goto f
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if uint32(z) < 2 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn14486(m, l0, A, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	goto a
g:
	f = 93
	goto h
l:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
	goto b
j:
	o = g + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+o))))
	if x != f {
		goto l
	}
	p = o
	q = f
	goto k
}
func Fn14527(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, p, d, i, q, r, k, l, n, s, f, e, t, j, u int32
	var v, w, c, g int32
	_ = u
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn14658(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if h == l2 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	d = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&532480 == 0 {
		goto d
	}
	if i&524288 != 0 {
		goto g
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if r != 114 {
		goto d
	}
	k = d + 12
h:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		d = l
		goto f
	}
c:
	f = 82
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(e)+112))
	j = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if t <= j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = j + 1
	w = *(*int32)(unsafe.Add(a, uint32(e)+104))
	c = w + j*20
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(g)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(g)
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
j:
	n = 81
	if i&4194304 != 0 {
		f = n
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s == 176 {
		f = n
		goto e
	}
	goto c
d:
	goto j
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = q + 8
	goto h
i:
	m.StepsLeft = b - 1
	u = Fn14121(m, e, f, h, l2, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn14584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, q, c, d, k, r, l, n, o, s, p, t, h, u, v, w int32
	var i, x, g, j, y, z, A, e int32
	_ = y
	f = 0
	q = m.G0
	c = q - 32
	m.G0 = c
	if l0 == f {
		e = f
		goto a
	}
	d = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if k&532480 != 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	p = s
f:
	switch p - 44 {
	case 0:
		goto g
	default:
		g = d
	case 8:
		goto h
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l1
	j = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+24)) = uint16(j)
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 8654
	*(*uint16)(unsafe.Add(b, uint32(c)+26)) = uint16(base.B2i32(l2 != j))
	if g == j {
		e = f
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn14107(m, c+4, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(b, uint32(c)+24)))
	e = A
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
e:
	if k&524288 != 0 {
		goto i
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if l != 114 {
		p = l
		goto f
	}
	n = d + 12
j:
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		d = o
		goto d
	}
	e = f
	goto a
i:
	r = *(*int32)(unsafe.Add(b, uint32(d)+20))
	n = r + 8
	goto j
g:
	h = d
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	v = Fn14584(m, u, l1, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if v != 0 {
		goto l
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)+16))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if x == 44 {
		h = i
		goto k
	}
	g = i
	goto b
h:
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	g = t
	goto b
c:
	m.StepsLeft = a
	return 0
l:
	e = 1
	goto a
}
func Fn14767(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, e int32
	_, _ = r, t
	c = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = l1 + 60
	if c != d {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn14815(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = e
	*(*uint16)(unsafe.Add(a, uint32(l1)+44)) = uint16(e)
	m.StepsLeft = b
	return
e:
	if l0 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(f) <= uint32(c) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(g) <= uint32(c) {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(i) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
b:
	x = 3
	*(*uint16)(unsafe.Add(a, uint32(l1)+48)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d
	goto f
c:
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[92]))
	if n != 0 {
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn13922(m, l0, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto b
a:
	m.StepsLeft = b
	return
h:
	o = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 75669648
	s = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = s - p
	t = 75669684
	u = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = u - 1
	goto i
}
func Fn14837(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, f, n, o, p, q, r, s, t, u, v, w, g, h, i int32
	var x, y, z, A, B, d, j, e, C, D, E, F, k, G, H int32
	_ = E
	l = m.G0
	c = l - 32
	m.G0 = c
	f = int32(*(*int16)(unsafe.Add(a, uint32(l2)+32)))
	if 0 <= f {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	m.StepsLeft = b - 1
	v = Fn14105(m, t, 8766265, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 2579
	h = v
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		goto d
	}
	d = i
e:
	if l1 == 2 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	E = Fn14525(m, d, 71, g, l1, 0, h, -7)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if 0 < k {
		goto h
	}
i:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p+f*12)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	r = Fn14105(m, n, 8523819, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		g = 1555
		h = r
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if x == 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	A = Fn14108(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto e
j:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	z = y | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(z)
	goto k
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j != 0 {
		goto l
	}
	e = l0
m:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e)+27)))
	D = C | 2
	*(*uint16)(unsafe.Add(a, uint32(e)+27)) = uint16(D)
	goto g
l:
	e = j
	goto m
h:
	G = *(*int32)(unsafe.Add(a, uint32(d)+104))
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(G+k*20-18))) = uint16(H)
	goto i
}
func Fn14877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, q, r, c int64
	var s, g, d, i, t, u, n, e, v, w, x, y, j, f, o, p int32
	var z, A, B, C, h, D int32
	var k float64
	_ = y
	l = 0
	s = m.G0
	g = s - 16
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if i&36 != 0 {
		goto d
	}
	if i&8 != 0 {
		goto e
	}
	if i&18 == 0 {
		c = l
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t == 0 {
		c = l
		goto a
	}
	u = m.G0
	n = 16
	e = u - n
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	m.StepsLeft = b - 1
	y = Fn14101(m, v, e+8, w, x)
	a = m.M
	b = m.StepsLeft
	r = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + n
	c = r
a:
	j = 0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f == j {
		h = j
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	p = 514
	if o&p != p {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if z != 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = A
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	m.StepsLeft = b - 1
	Fn13917(m, base.I32_wrap_i64(c), 8534156, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	q = *(*int64)(unsafe.Add(a, uint32(d)))
	c = q
	goto a
e:
	k = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(k, float64(-9.223372036854775e+18)) != 0 {
		goto g
	}
	if base.F64_gt(k, float64(9.223372036854775e+18)) != 0 {
		goto h
	}
	c = base.I64_trunc_sat_f64_s(k)
	goto a
g:
	c = int64(-9223372036854775807 - 1)
	goto a
h:
	c = 9223372036854775807
	goto a
c:
	if o&1 != 0 {
		h = j
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn13935(m, f, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		h = B
		goto b
	}
f:
	m.StepsLeft = b
	return
}
func Fn14935(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, y, z, A, B, c, e, C, f, D, d, E, F, g, G, h int32
	var H int32
	var i, o, j, I, p, k, q, r, s, t, u, J, v, K, w, l int64
	var x int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(n)+16)))
	if 0 <= y {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = B
e:
	if c == 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if i <= 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	j = base.I64_div_s(o, i)
	if base.I32_wrap_i64(j) == 0 {
		goto f
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)+16))
	q = base.I64_extend32_s(j)
	r = o - i*q
	s = 32
	t = (j<<(uint(s)%64) + 4294967296) >> (uint(s) % 64)
	u = r * t
	if k < u {
		goto g
	}
	K = base.I64_div_s(k-u, q)
	w = r + K + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if E&144 != 0 {
		g = d
		l = w
		goto a
	}
	F = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(d))) = w
b:
	m.StepsLeft = b
	return
c:
	H = 4
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(H)
	*(*int64)(unsafe.Add(a, uint32(h))) = x
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn13984(m, g, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto h
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	z = Fn14078(m, l0, 24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		c = z
		goto e
	}
h:
	m.StepsLeft = b
	return
f:
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	p = I + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if C&144 != 0 {
		g = e
		l = p
		goto a
	}
	h = e
	x = p
	goto c
g:
	J = base.I64_div_s(k, t)
	v = J + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if D&144 != 0 {
		g = f
		l = v
		goto a
	}
	h = f
	x = v
	goto c
}
func Fn14969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, W, c, X, C, i, D, E, Y, Z, aa, ab, j, ac, F, n int32
	var ad, G, ae, o, d, af, ag, k, ah, f, g, H, I, t, J, ai int32
	var u, p, K, aj, ak, al, q, v, w, L, N, h, r, O, x, P int32
	var am, y, z, an, Q, ao, ap, R, A, S, T, e, s, aq, ar, as int32
	var at int32
	var U, V, B int64
	l = 0
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	c = Fn14963(m, l0, W, l)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if c != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
g:
	C = 1
	if l1 != 2 {
		o = C
		d = l
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i == 0 {
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	E = 514
	if D&E != E {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if Y != 1 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = Z
i:
	if j == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ac != 36 {
		goto j
	}
	F = j + 1
k:
	m.StepsLeft = b - 1
	n = Fn14422(m, c, 0, F, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if uint32(n) < 4294967291 {
		goto l
	}
	G = 0
	if n == -2 {
		o = G
		d = l
		goto d
	}
	m.StepsLeft = b - 1
	Fn14433(m, l0, j, n)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	o = G
	d = l
d:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+d))))
	if ag&15 == 11 {
		goto m
	}
	B = 0
n:
	if o == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aq&144 != 0 {
		goto o
	}
	as = 4
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(s))) = B
c:
	m.StepsLeft = b - 1
	Fn14458(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto h
f:
	if D&1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aa = Fn13935(m, i, 1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	j = aa
	goto i
j:
	F = 8930459
	goto k
l:
	o = C
	d = n
	goto d
m:
	k = 0
	ah = m.G0
	f = ah - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(g) <= uint32(d) {
		e = k
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+d))))
	t = int32(uint32(I) >> 4)
	if 192 <= uint32(I) {
		goto p
	}
	u = t
	p = 1
q:
	K = u & 255
	U = base.I64_extend_i32_u(p) + (base.I64_extend_i32_u(d) + base.I64_extend_i32_u(u)&255)
	if uint64(U) <= uint64(base.I64_extend_i32_u(g)) {
		q = p
		v = K
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint64(U) <= uint64(base.I64_extend_i32_u(g-aj)) {
		q = p
		v = K
		goto e
	}
	e = k
a:
	m.G0 = f + 16
	B = base.I64_extend_i32_u(e)
	goto n
e:
	if q == 0 {
		e = k
		goto a
	}
	w = d + q
	L = w + v
	if uint32(L) <= uint32(w) {
		e = k
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	h = w
	r = 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h+N))))
	x = int32(uint32(O) >> 4)
	if uint32(O) < 192 {
		goto s
	}
	if x != 12 {
		goto t
	}
	P = h + 1
	if uint32(g) <= uint32(P) {
		e = r
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(P+N))))
	y = am
	z = 2
u:
	V = base.I64_extend_i32_u(z) + (base.I64_extend_i32_u(h) + base.I64_extend_i32_u(y)&255)
	if uint64(base.I64_extend_i32_u(g)) < uint64(V) {
		goto v
	}
w:
	Q = y & 255
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	R = Q
	A = z
x:
	S = r + 1
	if A != 0 {
		goto y
	}
z:
	e = S - 1
	goto a
A:
	m.StepsLeft = b - 1
	ak = Fn14424(m, c, d, f+12, t)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = ak
	v = al
	goto e
p:
	if t != 12 {
		goto A
	}
	J = d + 1
	if uint32(g) <= uint32(J) {
		e = k
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J+H))))
	u = ai
	p = 2
	goto q
t:
	m.StepsLeft = b - 1
	ao = Fn14424(m, c, h, f+12, x)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = ap
	A = ao
	goto x
s:
	y = x
	z = 1
	goto u
v:
	an = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint64(base.I64_extend_i32_u(g-an)) < uint64(V) {
		e = r
		goto a
	}
	goto w
y:
	T = h + A + R
	if uint32(T) < uint32(L) {
		h = T
		r = S
		goto r
	}
	goto z
o:
	m.StepsLeft = b - 1
	Fn13984(m, s, B)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn15191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, e, i, f, v, j, w, x, y, k, g, l, z, n, A int32
	var o, B, p, C, q, D, r, E, d int32
	var h, s, t int64
	u = m.G0
	c = u - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l1
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == e {
		goto c
	}
	j = i
d:
	if l2 != 0 {
		goto e
	}
	t = 0
f:
	*(*int64)(unsafe.Add(b, uint32(j))) = t
	d = 1
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	f = Fn17004(m, 8, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	if f == 0 {
		d = e
		goto b
	}
	j = f
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	w = Fn15031(m, c+16, c+12, c+28, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = e
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(l5)+20))
	k = y & 2
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = 0
	if k|base.B2i32(g == l) == l {
		goto g
	}
	p = 0
	h = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if base.B2i32(k == p)|g|base.B2i32(0 <= h) == p {
		goto h
	}
	if g != 0 {
		goto i
	}
	s = h
j:
	t = s
	goto f
g:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, n, 8645777)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16181(m, 13, 226, o, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = n
	goto b
h:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, q, 8645777)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16181(m, 13, 223, r, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = q
	goto b
i:
	s = 0 - h
	goto j
}
func Fn15286(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, c, p, q, e, d, r, h, i, j, s, t, f, k int32
	var u, v, l, w, x int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g + 1
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != p {
		goto f
	}
	if c != 0 {
		goto g
	}
	e = 32
h:
	m.StepsLeft = b - 1
	d = Fn17003(m, e<<2, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == 0 {
		goto b
	}
	j = i << 2
	if j == 0 {
		goto b
	}
	base.MemoryCopy(m, d, h, j)
b:
	m.StepsLeft = b - 1
	Fn17007(m, h, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = t
	k = d
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(k+f<<2))) = o
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n == 0 {
		goto e
	}
	goto d
i:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8436483)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn16181(m, 3, 109, l, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x + 1
	m.StepsLeft = b
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = c
	k = q
	goto j
g:
	e = int32(uint32(c*3) >> 1)
	goto h
a:
	m.StepsLeft = b
	return
}
func Fn15468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, C, q, i, r, j, s, t, u, f, g, D, v, k, w int32
	var l, x, y, z, h, c, E, A, F, n, o, B, G, H, I, p int32
	d = 0
	if l0 == d {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn17017(m, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		p = d
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if q == 0 {
		f = e
		goto b
	}
	i = e
	r = q
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = base.I32_extend8_s(r)
	if uint32(j-65) < 26 {
		goto f
	}
	s = j
g:
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(s)
	t = i + 1
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if u != 0 {
		i = t
		r = u
		goto e
	}
	f = e
b:
	if l1 != 0 {
		goto h
	}
	h = d
i:
	m.StepsLeft = a - 1
	c = Fn17003(m, 12, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	A = Fn17702(m, 9073)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = A
	if A != 0 {
		p = c
		goto c
	}
	n = c
	o = h
d:
	B = 0
	m.StepsLeft = a - 1
	Fn17007(m, f, 9104265, B)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, o, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, n, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = B
c:
	m.StepsLeft = a
	return p
a:
	m.StepsLeft = a
	return 0
f:
	s = j ^ 32
	goto g
h:
	m.StepsLeft = a - 1
	g = Fn17017(m, l1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g == 0 {
		n = 0
		o = d
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if v != 0 {
		goto k
	}
l:
	h = g
	goto i
k:
	k = g
	w = v
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = base.I32_extend8_s(w)
	if uint32(l-65) < 26 {
		goto n
	}
	x = l
o:
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(x)
	y = k + 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if z != 0 {
		k = y
		w = z
		goto m
	}
	goto l
n:
	x = l ^ 32
	goto o
j:
	n = 0
	o = h
	goto d
}
func Fn15631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, k, l, n, o, p, q, d, s, t, u, v, w, x, y int32
	var z, A, g, B, C, h, D, E, r, i, F, G, H, I, e, J int32
	var j int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(b, uint32(f)+8))
	l = *(*int32)(unsafe.Add(b, uint32(f)+12))
	n = *(*int32)(unsafe.Add(b, uint32(f)+64))
	o = *(*int32)(unsafe.Add(b, uint32(f)+68))
	p = *(*int32)(unsafe.Add(b, uint32(f)+72))
	q = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if base.B2i32(k == c)|base.B2i32(q == c) != 0 {
		j = c
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn17048(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		j = c
		goto c
	}
	m.StepsLeft = a - 1
	t = Fn17053(m, d, 8572605, k)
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
	v = Fn17053(m, d, 8670587, q)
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
	if l != 0 {
		goto d
	}
e:
	if n <= 0 {
		goto f
	}
	m.StepsLeft = a - 1
	z = Fn17052(m, d, n)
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
	g = 132
g:
	if o != 0 {
		goto h
	}
	h = g
i:
	if p != 0 {
		goto j
	}
	r = h
k:
	m.StepsLeft = a - 1
	i = Fn17058(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	G = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l1, r, i)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17104(m, i)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = G
b:
	m.StepsLeft = a - 1
	Fn17049(m, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = e
c:
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	x = Fn17053(m, d, 8567230, l)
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
	goto e
f:
	g = 4
	goto g
h:
	m.StepsLeft = a - 1
	B = Fn17053(m, d, 8825497, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		e = c
		goto b
	}
	h = g | 2
	goto i
j:
	m.StepsLeft = a - 1
	D = Fn17053(m, d, 8419352, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		e = c
		goto b
	}
	r = h | 1
	goto k
}
func Fn15762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, l, n, f, o, c, p, q, r, s, g, t, h, u, v int32
	var w, x, i, y, z, d, A, B, j, C, D int32
	if l0 == 0 {
		goto d
	}
	c = l0
e:
	p = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if p != 0 {
		d = 110
		goto b
	}
	if l1 == 0 {
		d = 111
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if q != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	h = Fn17017(m, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		d = 112
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn17007(m, v, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = h
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	i = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if i == 0 {
		d = 108
		goto b
	}
	m.StepsLeft = a - 1
	y = m.T0[i].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
	d = 103
b:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8804874)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16181(m, 37, d, j, j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l0 == 0 {
		goto h
	}
c:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	e = Fn15760(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 0
	c = e
	goto e
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8804874)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16181(m, 37, 524325, f, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8713951)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 37, 110, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 112
	goto b
g:
	m.StepsLeft = a
	return c
h:
	m.StepsLeft = a - 1
	Fn15761(m, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, g, n, f, d, o, p, q, h, r, s, t, u, v int32
	var c, w, x, y, z, A, e, B, i, C, D int32
	if l1 != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8488687)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 786690, g, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	d = Fn15872(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	s = Fn15799(m, d+12, l1, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = d
		goto b
	}
	if l0 == 0 {
		i = d
		goto i
	}
	e = d
j:
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	if B == e {
		goto k
	}
	i = e
i:
	m.StepsLeft = a - 1
	Fn15874(m, i)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
k:
	D = *(*int32)(unsafe.Add(b, uint32(e)+56))
	*(*int32)(unsafe.Add(b, uint32(e)+56)) = D + 1
	m.StepsLeft = a
	return 0
b:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	x = *(*int32)(unsafe.Add(b, uint32(w)+16))
	if x == 1172 {
		goto l
	}
m:
	A = *(*int32)(unsafe.Add(b, uint32(c)+56))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = A + 1
	if l0 != 0 {
		goto n
	}
o:
	m.StepsLeft = a
	return c
p:
	m.StepsLeft = a - 1
	u = Fn15799(m, f+12, l1, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		e = f
		goto j
	}
	c = f
	goto b
f:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f != 0 {
		goto p
	}
	goto g
h:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8488687)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 524304, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
l:
	y = *(*int32)(unsafe.Add(b, uint32(c)+36))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = y | 4
	z = *(*int32)(unsafe.Add(b, uint32(c)+56))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = z + 1
	goto m
n:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	goto o
}
func Fn15804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, p, q, i, r, d, s, t, c, u, e, j, f, v, k, l int32
	var w, x, y, z, A, B, C, n, D, E, F, o, G, g int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8407224)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 786690, i, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	d = 0
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	c = Fn15938(m, s, h, t, d, d, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if base.B2i32(l1 == d)|base.B2i32(c == 0) != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == 0 {
		goto g
	}
	k = e
h:
	l = 0
	w = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	z = Fn15938(m, w, x, y, k, c, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto i
	}
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = G + c
b:
	g = c
c:
	m.StepsLeft = a
	return g
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if h != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = a
	return 0
g:
	j = 0
	m.StepsLeft = a - 1
	f = Fn17003(m, c, 9104265, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	if f == 0 {
		g = j
		goto c
	}
	k = f
	goto h
i:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8407224)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 524304, n, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e != 0 {
		g = l
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn17007(m, E, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	m.StepsLeft = a
	return o
}
func Fn16259(m *base.Module, l0 int32) int32 {
	e := m.M
	var c, a, d, b int32
	c = 0
	if l0 <= 987 {
		goto c
	}
	switch l0 - 1102 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
	switch l0 - 988 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	switch l0 - 1193 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		b = c
	}
b:
	return b
a:
	d = *(*int32)(unsafe.Add(e, uint32(a)))
	b = d
	goto b
k:
	a = 25110400
	goto a
j:
	a = 25110392
	goto a
g:
	a = 25110384
	goto a
f:
	a = 25110376
	goto a
e:
	a = 25110368
	goto a
d:
	a = 25110360
	goto a
i:
	a = 25110352
	goto a
h:
	a = 25110344
	goto a
l:
	a = 25110336
	goto a
m:
	a = 25110328
	goto a
n:
	a = 25110320
	goto a
o:
	a = 25110312
	goto a
p:
	a = 25110304
	goto a
q:
	a = 25110296
	goto a
c:
	switch l0 - 797 {
	case 0:
		goto q
	case 1:
		goto p
	case 2:
		goto o
	case 3:
		goto n
	case 4:
		goto m
	case 5, 6, 7, 8, 9, 10, 11, 12:
		b = c
		goto b
	case 13:
		goto l
	default:
	}
	if l0 != 163 {
		b = c
		goto b
	}
	a = 25110288
	goto a
}
func Fn16274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, O, aE, e, P, Q, f, n, o, p, R, u, S, v, T, w int32
	var x, y, U, g, aF, l, z, aG, aH, V, aI, aJ, A, aK, W, aL int32
	var X, Y, Z, q, aa, ab, ac, ad, r, i, ae, af, ag, ah, B, h int32
	var aM, C, aN, aO, aP, aQ, D, E, F, G, aR, ai, aj, ak, s, al int32
	var am, an, ao, t, j, ap, aq, ar, as, H, d, aS, I, aT, aU, aV int32
	var aW, J, K, L, k, aX, aY, N, aZ, a0, a1, at, a2, au, a3, av int32
	var aw, ax, a4, ay, a5, az, aA, a6, a7, aB, a8, a9, aC, ba, bb, bc int32
	var bd, aD, be int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1|l2 != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return 1
h:
	if l1 != 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if bb != 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+692))
	if aD == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+688))
	base.MemoryCopy(m, be, l2, aD)
c:
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 1
	goto i
j:
	m.StepsLeft = b - 1
	O = Fn16395(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if 0 < O {
		goto l
	}
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8403569)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aC = 0
	m.StepsLeft = b - 1
	Fn16181(m, 6, 130, aC, aC)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
l:
	e = O << 3
	P = 0
	if base.B2i32(l1 == P)|base.B2i32(c == P) != 0 {
		goto b
	}
	if base.B2i32(e == 128)|base.B2i32(e == 256)|base.B2i32(e == 192) == 0 {
		goto d
	}
	if e == 128 {
		goto m
	}
	if e == 192 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 14
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 16711935
	n = 8
	o = 24
	p = base.I32_rotr(Q&f, n) | base.I32_rotr(Q, o)&f
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = base.I32_rotr(R&f, n) | base.I32_rotr(R, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = base.I32_rotr(S&f, n) | base.I32_rotr(S, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = base.I32_rotr(T&f, n) | base.I32_rotr(T, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	if e == 128 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = 16711935
	aa = 8
	ab = 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_rotr(Z&q, aa) | base.I32_rotr(Z, ab)&q
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ad = base.I32_rotr(ac&q, aa) | base.I32_rotr(ac, ab)&q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
	if e == 192 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = 16711935
	al = 8
	am = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.I32_rotr(ak&s, al) | base.I32_rotr(ak, am)&s
	an = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ao = base.I32_rotr(an&s, al) | base.I32_rotr(an, am)&s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ao
	if e != 256 {
		goto b
	}
	t = -192
	j = ao
	ap = u
	aq = v
	ar = p
	as = w
	H = 25114512
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = t + c
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 1020
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&I)+uint32(_consts[102]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&I)+uint32(_consts[99]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&I)+uint32(_consts[100]))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[101]))))
	J = aS ^ (aT ^ (aU<<24 ^ ar ^ aV<<16 ^ aW<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = J
	K = ap ^ J
	*(*int32)(unsafe.Add(a, uint32(d+228))) = K
	L = K ^ aq
	*(*int32)(unsafe.Add(a, uint32(d+232))) = L
	k = L ^ as
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if t == 0 {
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[102]))))
	aY = *(*int32)(unsafe.Add(a, uint32(d+208)))
	N = 1020
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&N)+uint32(_consts[99]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&N)+uint32(_consts[100]))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&N)+uint32(_consts[101]))))
	at = aX ^ (aY ^ aZ<<24 ^ a0<<16 ^ a1<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = at
	a2 = *(*int32)(unsafe.Add(a, uint32(d+212)))
	au = a2 ^ at
	*(*int32)(unsafe.Add(a, uint32(d+244))) = au
	a3 = *(*int32)(unsafe.Add(a, uint32(d+216)))
	av = a3 ^ au
	*(*int32)(unsafe.Add(a, uint32(d+248))) = av
	aw = j ^ av
	*(*int32)(unsafe.Add(a, uint32(d+252))) = aw
	t = t + 32
	j = aw
	ap = K
	aq = L
	ar = J
	as = k
	H = H + 4
	goto q
d:
	ax = c + 256
	m.StepsLeft = b - 1
	Fn17227(m, ax, c, 9441)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = ay
	if l2 == ay {
		goto r
	}
	aA = l2
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+692))
	m.StepsLeft = b - 1
	Fn17228(m, ax, aA, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 1
f:
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = aB
	m.StepsLeft = b
	return aB
b:
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 10
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 12
	goto e
g:
	goto b
o:
	x = 25114512
	y = -160
	U = p
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + y
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	l = *(*int32)(unsafe.Add(a, uint32(g+172)))
	z = 1020
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&z)+uint32(_consts[99]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&z)+uint32(_consts[100]))))
	V = 16
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[101]))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&z)+uint32(_consts[102]))))
	A = aF ^ (aG<<24 ^ U ^ aH<<(uint(V)%32) ^ aI<<8 ^ aJ)
	*(*int32)(unsafe.Add(a, uint32(g+176))) = A
	aK = *(*int32)(unsafe.Add(a, uint32(g+164)))
	W = aK ^ A
	*(*int32)(unsafe.Add(a, uint32(g+180))) = W
	aL = *(*int32)(unsafe.Add(a, uint32(g+168)))
	X = aL ^ W
	*(*int32)(unsafe.Add(a, uint32(g+184))) = X
	*(*int32)(unsafe.Add(a, uint32(g+188))) = l ^ X
	Y = y + V
	if Y != 0 {
		x = x + 4
		y = Y
		U = A
		goto t
	}
	goto g
p:
	r = -168
	i = ad
	ae = u
	af = v
	ag = p
	ah = w
	B = 25114512
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = r + c
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 1020
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&C)+uint32(_consts[102]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&C)+uint32(_consts[99]))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&C)+uint32(_consts[100]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[101]))))
	D = aM ^ (aN ^ (aO<<24 ^ ag ^ aP<<16 ^ aQ<<8))
	*(*int32)(unsafe.Add(a, uint32(h+192))) = D
	E = ae ^ D
	*(*int32)(unsafe.Add(a, uint32(h+196))) = E
	F = E ^ af
	*(*int32)(unsafe.Add(a, uint32(h+200))) = F
	G = F ^ ah
	*(*int32)(unsafe.Add(a, uint32(h+204))) = G
	if r == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+184)))
	ai = aR ^ G
	*(*int32)(unsafe.Add(a, uint32(h+208))) = ai
	aj = i ^ ai
	*(*int32)(unsafe.Add(a, uint32(h+212))) = aj
	r = r + 24
	i = aj
	ae = E
	af = F
	ag = D
	ah = G
	B = B + 4
	goto u
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if a5 == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if az == 0 {
		goto f
	}
	aA = az
	goto s
k:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+692))
	m.StepsLeft = b - 1
	Fn17228(m, c+256, l2, bc)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, g, q, r, h, s, d, f, t, i, u, v int32
	var w, j, x, y, e int32
	var k, z, A int64
	l = m.G0
	c = l - 80
	m.G0 = c
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8501621)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn16181(m, 6, 147, g, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = -2
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s != 408 {
		e = -1
		goto b
	}
c:
	d = c + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8622114
	f = c + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	z = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = z
	A = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = A
	m.StepsLeft = b - 1
	i = Fn16721(m, l0, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	switch i + 2 {
	case 0:
		goto g
	default:
		e = i
		goto b
	case 3:
		goto h
	}
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if n&8 != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn17007(m, l1, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 1
	goto b
g:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8622054)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn16181(m, 6, 147, j, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = -2
	goto b
}
func Fn16386(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, o, b, f, h, i, p, q, r, j, s, t, k, u, v, w int32
	var x, y, l, n, d int32
	var e int64
	g = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == g {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= h {
		d = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	p = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if p != 0 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if w&8 == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	x = Fn16342(m, l0, 37, 0, b+44)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if 0 < x {
		goto b
	}
	d = -1
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return d
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = n
	d = n
	goto a
e:
	l = -1
	if j != l {
		d = l
		goto a
	}
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 8615441
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = c - 1
	j = Fn16445(m, q, r, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if j <= 0 {
		goto e
	}
	if b == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = base.B2i32(t != -1)
g:
	if k == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	u = Fn17066(m, b, b+44)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if u != 0 {
		goto b
	}
	d = -1
	goto a
c:
	m.StepsLeft = c
	return 0
f:
	k = 0
	goto g
}
func Fn16707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, ac, l, n, o, d, ad, p, q, ae, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, c, aX, r, af, aY, ag, aZ int32
	var a0, a1, ah, a2, s, a3, a4, t, ai, u, v, w, e, aj, x, y int32
	var z, ak, A, B, C, f, al, D, E, a5, a6, F, am, G, H, I int32
	var g, an, J, K, a7, a8, L, ao, N, O, P, h, ap, Q, R, aq int32
	var a9, ba, bb, ar, bc, bd, be, S, as, T, U, V, i, at, W, X int32
	var Y, j, Z, au, av, aw, bf, ax, ay, az, aA, aB, aa, aC, aD, aE int32
	var aF, bg, aG, ab, aH, bh, bi int32
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ac = int32(*(*uint8)(unsafe.Add(b, _consts[103])))
	if base.B2i32(k == 0)|base.B2i32(k != ac) != 0 {
		p = k
		q = ac
		goto d
	}
	l = l1 + 1
	n = 8675665
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if d == 0 {
		p = d
		q = o
		goto d
	}
	ad = 1
	if d == o {
		l = l + ad
		n = n + ad
		goto k
	}
	p = d
	q = o
d:
	if p-q == 0 {
		goto l
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ai = int32(*(*uint8)(unsafe.Add(b, _consts[104])))
	if base.B2i32(t == 0)|base.B2i32(t != ai) != 0 {
		x = t
		y = ai
		goto e
	}
	u = l1 + 1
	v = 8819904
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if e == 0 {
		x = e
		y = w
		goto e
	}
	aj = 1
	if e == w {
		u = u + aj
		v = v + aj
		goto m
	}
	x = e
	y = w
e:
	if x-y == 0 {
		goto n
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ao = int32(*(*uint8)(unsafe.Add(b, _consts[105])))
	if base.B2i32(L == 0)|base.B2i32(L != ao) != 0 {
		Q = L
		R = ao
		goto f
	}
	N = l1 + 1
	O = 8762592
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if h == 0 {
		Q = h
		R = P
		goto f
	}
	ap = 1
	if h == P {
		N = N + ap
		O = O + ap
		goto o
	}
	Q = h
	R = P
f:
	if Q-R == 0 {
		goto p
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	as = int32(*(*uint8)(unsafe.Add(b, _consts[106])))
	if base.B2i32(S == 0)|base.B2i32(S != as) != 0 {
		W = S
		X = as
		goto g
	}
	T = l1 + 1
	U = 8733659
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if i == 0 {
		W = i
		X = V
		goto g
	}
	at = 1
	if i == V {
		T = T + at
		U = U + at
		goto q
	}
	W = i
	X = V
g:
	if W-X != 0 {
		goto r
	}
	Y = l2
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = Y + 1
	Z = int32(*(*int8)(unsafe.Add(b, uint32(Y))))
	au = Z & 255
	if base.B2i32(au == 32)|base.B2i32(4294967290 < uint32(Z-14)) != 0 {
		Y = j
		goto s
	}
	av = 1
	switch au - 43 {
	case 0:
		aw = av
		goto h
	default:
	case 2:
		goto t
	}
	ax = j - 1
	ay = Z
	az = av
u:
	aA = 0
	aB = ay - 48
	if uint32(aB) <= 9 {
		goto v
	}
	ab = aA
w:
	if az != 0 {
		goto x
	}
	aH = ab
y:
	m.StepsLeft = a - 1
	bh = Fn16312(m, l0, aH)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	m.StepsLeft = a
	return bh
l:
	ae = 0
	m.StepsLeft = a - 1
	aI = Fn26276(m, 8974430, l2)
	b = m.M
	a = m.StepsLeft
	if aI == ae {
		c = 58546528
		goto a
	}
	m.StepsLeft = a - 1
	aJ = Fn26276(m, 8974589, l2)
	b = m.M
	a = m.StepsLeft
	if aJ == 0 {
		c = 58546536
		goto a
	}
	m.StepsLeft = a - 1
	aK = Fn26276(m, 8974415, l2)
	b = m.M
	a = m.StepsLeft
	if aK == 0 {
		c = 58546544
		goto a
	}
	m.StepsLeft = a - 1
	aL = Fn26276(m, 8950066, l2)
	b = m.M
	a = m.StepsLeft
	if aL == 0 {
		c = 58546552
		goto a
	}
	m.StepsLeft = a - 1
	aM = Fn26276(m, 8988772, l2)
	b = m.M
	a = m.StepsLeft
	if aM == 0 {
		c = 58546560
		goto a
	}
	m.StepsLeft = a - 1
	aN = Fn26276(m, 8974424, l2)
	b = m.M
	a = m.StepsLeft
	if aN == 0 {
		c = 58546568
		goto a
	}
	m.StepsLeft = a - 1
	aO = Fn26276(m, 8974583, l2)
	b = m.M
	a = m.StepsLeft
	if aO == 0 {
		c = 58546576
		goto a
	}
	m.StepsLeft = a - 1
	aP = Fn26276(m, 8974409, l2)
	b = m.M
	a = m.StepsLeft
	if aP == 0 {
		c = 58546584
		goto a
	}
	m.StepsLeft = a - 1
	aQ = Fn26276(m, 8950060, l2)
	b = m.M
	a = m.StepsLeft
	if aQ == 0 {
		c = 58546592
		goto a
	}
	m.StepsLeft = a - 1
	aR = Fn26276(m, 8988766, l2)
	b = m.M
	a = m.StepsLeft
	if aR == 0 {
		c = 58546600
		goto a
	}
	m.StepsLeft = a - 1
	aS = Fn26276(m, 8978676, l2)
	b = m.M
	a = m.StepsLeft
	if aS == 0 {
		c = 58546608
		goto a
	}
	m.StepsLeft = a - 1
	aT = Fn26276(m, 8970024, l2)
	b = m.M
	a = m.StepsLeft
	if aT == 0 {
		c = 58546616
		goto a
	}
	m.StepsLeft = a - 1
	aU = Fn26276(m, 8961014, l2)
	b = m.M
	a = m.StepsLeft
	if aU == 0 {
		c = 58546624
		goto a
	}
	m.StepsLeft = a - 1
	aV = Fn26276(m, 8968985, l2)
	b = m.M
	a = m.StepsLeft
	if aV == 0 {
		c = 58546632
		goto a
	}
	m.StepsLeft = a - 1
	aW = Fn26276(m, 8989062, l2)
	b = m.M
	a = m.StepsLeft
	if aW != 0 {
		r = ae
		goto z
	}
	c = 58546640
a:
	aX = *(*int32)(unsafe.Add(b, uint32(c)+4))
	r = aX
z:
	if r != 0 {
		s = r
		goto c
	}
	m.StepsLeft = a - 1
	af = Fn17272(m, l2)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if af != 0 {
		s = af
		goto c
	}
	m.StepsLeft = a - 1
	ag = Fn17273(m, l2)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if ag != 0 {
		s = ag
		goto c
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8534857)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 141, ah, ah)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	a3 = Fn16317(m, l0, s)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 == 0 {
		m.StepsLeft = a
		return a3
	}
b:
	m.StepsLeft = a
	return 0
n:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	ak = int32(*(*uint8)(unsafe.Add(b, _consts[107])))
	if base.B2i32(z == 0)|base.B2i32(z != ak) != 0 {
		D = z
		E = ak
		goto i
	}
	A = l2 + 1
	B = 8455583
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if f == 0 {
		D = f
		E = C
		goto i
	}
	al = 1
	if f == C {
		A = A + al
		B = B + al
		goto A
	}
	D = f
	E = C
i:
	if D-E == 0 {
		goto B
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	am = int32(*(*uint8)(unsafe.Add(b, _consts[108])))
	if base.B2i32(F == 0)|base.B2i32(F != am) != 0 {
		J = F
		K = am
		goto j
	}
	G = l2 + 1
	H = 8675746
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if g == 0 {
		J = g
		K = I
		goto j
	}
	an = 1
	if g == I {
		G = G + an
		H = H + an
		goto C
	}
	J = g
	K = I
j:
	if J-K != 0 {
		goto D
	}
	m.StepsLeft = a - 1
	a7 = Fn16318(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	m.StepsLeft = a
	return a7
B:
	m.StepsLeft = a - 1
	a5 = Fn16318(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	m.StepsLeft = a
	return a5
D:
	m.StepsLeft = a
	return -2
p:
	m.StepsLeft = a - 1
	aq = Fn16538(m, l2)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if aq == 0 {
		goto E
	}
	m.StepsLeft = a - 1
	bd = Fn16314(m, l0, aq)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	m.StepsLeft = a
	return bd
E:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8534857)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	ar = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 151, ar, ar)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a
	return -2
h:
	bf = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	ax = j
	ay = bf
	az = aw
	goto u
t:
	aw = 0
	goto h
v:
	aa = ax + 1
	aC = aB
	aD = aA
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = 10
	aF = aD*aE - aC
	bg = int32(*(*int8)(unsafe.Add(b, uint32(aa))))
	aG = bg - 48
	if uint32(aG) < uint32(aE) {
		aa = aa + 1
		aC = aG
		aD = aF
		goto F
	}
	ab = aF
	goto w
x:
	aH = 0 - ab
	goto y
}
func Fn17098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, r, f, i, j, s, k, l, n, g, t, o, p, u, v int32
	var d, A, B, q, w, x, C, h, D, E, F, G, H, y, I, J int32
	var K, L, e int32
	z = m.G0
	c = z - 16
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	if r == 0 {
		goto c
	}
	f = l0
	i = r
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, _consts[109])))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(j == 0)|base.B2i32(j != s) != 0 {
		o = j
		p = s
		goto d
	}
	k = 8575929
	l = i + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if g == 0 {
		o = g
		p = n
		goto d
	}
	t = 1
	if g == n {
		k = k + t
		l = l + t
		goto g
	}
	o = g
	p = n
d:
	if o-p == 0 {
		goto h
	}
	u = f + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		f = u
		i = v
		goto f
	}
c:
	e = -1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
h:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	A = Fn17099(m, f, d, c+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		e = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(l3) < uint32(q) {
		goto i
	}
	w = 0
j:
	if w != 0 {
		e = d
		goto a
	}
	if q == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	h = Fn17003(m, q, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if h == 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn17099(m, f, h, c+12)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		y = h
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn17009(m, h, G, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		e = d
		goto a
	}
b:
	m.StepsLeft = a
	return 0
i:
	w = l3
	goto j
e:
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	J = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	Fn17009(m, I, J, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = L
	e = 1
	goto a
k:
	m.StepsLeft = a - 1
	x = Fn17004(m, 1, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if x == 0 {
		e = d
		goto a
	}
	y = x
	goto e
}
func Fn17263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, u, f, b, g, h, i, n, v, j, k, o, p, q, l, r int32
	var e, s, t, w, x, d int32
	c = 0
	if base.B2i32(l2 <= c)|base.B2i32(l3 <= c) != 0 {
		d = c
		goto a
	}
	u = base.I32_div_u_s(int32(2147483647), l3)
	if uint32(u) < uint32(l2) {
		d = c
		goto a
	}
	f = l2
	b = c
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = f - b
	h = b + int32(uint32(g)>>1)
	i = l1 + h*l3
	m.StepsLeft = a - 1
	n = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto e
	}
	j = f
	k = h + 1
f:
	if k < j {
		f = j
		b = k
		goto c
	}
	o = 1
	p = 0
	if l5&o == p {
		d = p
		goto a
	}
	q = o
g:
	if l5&2 == 0 {
		goto h
	}
	if q != 0 {
		d = i
		goto a
	}
	l = 1
	r = b + int32(uint32(g)>>(uint(l)%32))
	e = l1
	s = r + l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = s - 1
	if t <= 0 {
		goto j
	}
	m.StepsLeft = a - 1
	w = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, e+l3*(r-l))
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		e = e + (0 - l3)
		s = t
		goto i
	}
j:
	d = e + l3*(b+int32(uint32(g)>>1))
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	j = h
	k = b
	goto f
e:
	q = 0
	goto g
h:
	m.StepsLeft = a
	return i
}
func Fn17282(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, d, U, e, i, E, j, k, F, l, G, V, H, W, X, Y int32
	var n, I, o, J, p, Z, aa, q, r, K, s, f, t, u, L, N int32
	var v, O, w, x, y, P, z, g, A, B, Q, R, C, S, D, ab int32
	var c, ac, T int32
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch U {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
		T = h
	}
h:
	m.StepsLeft = b
	return T
a:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = c&1073741823 | ac<<30
	goto h
g:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = ab
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = 0
	if x == y {
		D = y
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if P == 0 {
		D = y
		goto b
	}
	z = 0
	g = P
	A = x + 1
	B = 256
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = B | base.I32_extend8_s(g)
	R = (int32(uint32(g)>>2) ^ g) & 15
	C = Q*Q ^ int32(int64(z<<(uint(R)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(z))>>(uint(base.I64_extend_i32_u(32-R))%64)))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if S != 0 {
		z = C
		g = S
		A = A + 1
		B = B + 256
		goto i
	}
	D = int32(uint32(C)>>16) ^ C
b:
	c = D
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = 0
	if q == r {
		w = r
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if K == 0 {
		w = r
		goto c
	}
	s = 0
	f = K
	t = q + 1
	u = 256
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = u | base.I32_extend8_s(f)
	N = (int32(uint32(f)>>2) ^ f) & 15
	v = L*L ^ int32(int64(s<<(uint(N)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(s))>>(uint(base.I64_extend_i32_u(32-N))%64)))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if O != 0 {
		s = v
		f = O
		t = t + 1
		u = u + 256
		goto j
	}
	w = int32(uint32(v)>>16) ^ v
c:
	c = w
	goto a
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = e << 20
	if e <= 0 {
		c = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e != 1 {
		goto k
	}
	J = i
	p = h
l:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p+E))))
	aa = base.I32_rem_u_s(p*3, int32(24))
	c = int32(int64(Z<<(uint(aa)%32)) ^ int64(J))
	goto a
k:
	j = 3
	k = 0
	F = i
	l = h
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = l + E
	V = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	H = 24
	W = base.I32_rem_u_s(j, H)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	Y = base.I32_rem_u_s(k, H)
	n = int32(int64(V<<(uint(W)%32)) ^ int64(int32(int64(X<<(uint(Y)%32))^int64(F))))
	I = 6
	o = l + 2
	if e&2147483646 != o {
		j = j + I
		k = k + I
		F = n
		l = o
		goto m
	}
	if e&1 == 0 {
		c = n
		goto a
	}
	J = n
	p = o
	goto l
}
func Fn17339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, d, l, n, o, e, p, f, q, g, r, s, h, t, u int32
	var v, w, x, i, y, z, A, B, C, D, E, F, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	d = Fn15079(m, 4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn15114(m, l4, c+12, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn17337(m, l0, l2, l3, g, f, d+8, d, 1, l5, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8413903)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 35, 103, i, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn17007(m, z, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn15077(m, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 0
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
e:
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn17010(m, C, f)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn17007(m, E, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		j = d
		goto f
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8413903)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 35, 524301, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8413903)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 35, 102, h, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, r, s, c, t, u, j, v, w, g, d, x, y, z int32
	var k, A, e, h, B, C, D, i, l, E, F, G, n, H, f, I int32
	var J, K int32
	_ = F
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if o == 64 {
		goto d
	}
	m.StepsLeft = a - 1
	r = Fn18012(m, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
e:
	if c == 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	g = w
h:
	m.StepsLeft = a - 1
	d = Fn17700(m, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8868540)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16181(m, 34, 524303, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
b:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if I == 64 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn17713(m, c, 9106)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a - 1
	p = Fn17763(m, l0, l1+1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = p
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8713482)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16181(m, 34, 150, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
k:
	e = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = 0
	if base.B2i32(c == h)|base.B2i32(e < h) != 0 {
		i = h
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	if B <= e {
		i = 0
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+4))
	D = *(*int32)(unsafe.Add(b, uint32(C+e<<2)))
	i = D
c:
	m.StepsLeft = a - 1
	l = Fn17967(m, h, l0, i, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	F = Fn17710(m, d, l)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = e + 1
	if g != n {
		e = n
		goto l
	}
	f = d
	goto b
g:
	g = -1
	goto h
i:
	if 0 < g {
		goto k
	}
	f = d
	goto b
m:
	m.StepsLeft = a - 1
	Fn17713(m, d, 1509)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	goto b
j:
	m.StepsLeft = a - 1
	Fn17764(m, l0, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return f
}
func Fn17965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, U, f, d, V, e, i, W, X, Y, c, z, A, B, C, D int32
	var E, j, k, F, l, n, o, g, G, p, q, Z, aa, H, I, J int32
	var K, L, N, r, s, O, t, u, v, h, P, w, x, ab, ac, Q int32
	var R, ad, ae, af, S, ag, ah, T, ai, aj int32
	_ = ae
	y = 0
	if l2 == y {
		goto i
	}
	U = *(*int32)(unsafe.Add(b, uint32(l2)))
	f = U
j:
	m.StepsLeft = a - 1
	d = Fn17700(m, f)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8453114)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	T = 0
	m.StepsLeft = a - 1
	Fn16181(m, 34, 524303, T, T)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn17713(m, d, 1509)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
i:
	f = -1
	goto j
a:
	m.StepsLeft = a
	return 0
k:
	if 0 < f {
		goto l
	}
m:
	m.StepsLeft = a
	return d
l:
	e = y
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = 0
	if base.B2i32(l2 == i)|base.B2i32(e < i) != 0 {
		c = i
		goto e
	}
	W = *(*int32)(unsafe.Add(b, uint32(l2)))
	if W <= e {
		c = 0
		goto e
	}
	X = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	Y = *(*int32)(unsafe.Add(b, uint32(X+e<<2)))
	c = Y
e:
	z = *(*int32)(unsafe.Add(b, uint32(c)+4))
	A = 8633300
	m.StepsLeft = a - 1
	B = Fn26283(m, A)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	C = Fn26285(m, z, A, B)
	b = m.M
	a = m.StepsLeft
	if C != 0 {
		goto o
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(z+B))))
	E = base.B2i32(D != 46) & base.B2i32(D != 0)
p:
	if E != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if j == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	F = int32(*(*uint8)(unsafe.Add(b, _consts[110])))
	if base.B2i32(k == 0)|base.B2i32(k != F) != 0 {
		p = k
		q = F
		goto f
	}
	l = j + 1
	n = 8399034
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if g == 0 {
		p = g
		q = o
		goto f
	}
	G = 1
	if g == o {
		l = l + G
		n = n + G
		goto q
	}
	p = g
	q = o
f:
	if p-q != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Z = Fn17966(m, l1, d, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
g:
	S = e + 1
	if f != S {
		e = S
		goto n
	}
	goto m
c:
	H = *(*int32)(unsafe.Add(b, uint32(c)+4))
	I = 8633300
	m.StepsLeft = a - 1
	J = Fn26283(m, I)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	K = Fn26285(m, H, I, J)
	b = m.M
	a = m.StepsLeft
	if K != 0 {
		goto r
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(H+J))))
	N = base.B2i32(L != 46) & base.B2i32(L != 0)
s:
	if N != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if r == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	O = int32(*(*uint8)(unsafe.Add(b, _consts[111])))
	if base.B2i32(s == 0)|base.B2i32(s != O) != 0 {
		w = s
		x = O
		goto h
	}
	t = r + 1
	u = 8675976
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if h == 0 {
		w = h
		x = v
		goto h
	}
	P = 1
	if h == v {
		t = t + P
		u = u + P
		goto t
	}
	w = h
	x = v
h:
	if w-x != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	ab = Fn17966(m, l1, d, 1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	goto g
o:
	E = C
	goto p
d:
	Q = 0
	m.StepsLeft = a - 1
	R = Fn17967(m, Q, l1, c, Q)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	ae = Fn17710(m, d, R)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
r:
	N = K
	goto s
}
func Fn18016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	l := m.M
	var c, g, n, o, p, q, d, B, r, s, t, u, v, h, i, w int32
	var j, b, e, x, y, z, f, A, k int32
	_ = B
	if l4&32768 != 0 {
		goto d
	}
	t = l0
	u = l1
e:
	if u == l3 {
		v = t
		goto a
	}
	m.StepsLeft = a
	return 0
a:
	if l3 == 0 {
		goto f
	}
	h = v
	i = l2
	w = l3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 0
	b = int32(*(*uint8)(unsafe.Add(l, uint32(h))))
	if b == j {
		k = j
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(l, uint32(i))))
	if uint32((e-65)&255) < 26 {
		goto h
	}
	x = e
i:
	y = 255
	if uint32((b-65)&y) < 26 {
		goto j
	}
	z = b
k:
	if base.B2i32(e != b)&base.B2i32(x&y != z) != 0 {
		k = j
		goto b
	}
	f = 1
	A = w - f
	if A != 0 {
		h = h + f
		i = i + f
		w = A
		goto g
	}
	k = f
b:
	m.StepsLeft = a
	return k
d:
	if uint32(l1) <= uint32(l3) {
		q = l0
		d = l1
		goto c
	}
	c = l0
	g = l1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(l, uint32(c))))
	if base.B2i32(n == 0)|base.B2i32(l4&16 != 0)&base.B2i32(n == 46) != 0 {
		q = c
		d = g
		goto c
	}
	o = 1
	p = g - o
	if uint32(l3) < uint32(p) {
		c = c + o
		g = p
		goto l
	}
	v = l0 + (l1 - l3)
	goto a
c:
	B = base.B2i32(l3 == d)
	if l3 == d {
		goto m
	}
	r = l1
n:
	if l3 == d {
		goto o
	}
	s = l0
p:
	t = s
	u = r
	goto e
m:
	r = l3
	goto n
o:
	s = q
	goto p
f:
	m.StepsLeft = a
	return 1
h:
	x = e | 32
	goto i
j:
	z = b | 32
	goto k
}
func Fn18146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, z, A, B, C, D, f, E, F, G, n, o, H, g, p int32
	var q, h, r, s, t, i, u, I, v, j, k, w, x, y, l, J int32
	var K, d int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l2 == c) != 0 {
		d = c
		goto a
	}
	e = 0
	if base.B2i32(l1&4096 == e)|base.B2i32(l1 <= e) == e {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn26283(m, l2)
	b = m.M
	a = m.StepsLeft
	E = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	F = Fn15074(m, E, l2, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		d = c
		goto a
	}
	n = 1
	switch l1 + 2 {
	case 0:
		goto e
	case 1:
		d = n
		goto a
	default:
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(K)+4)) = l1
	d = n
a:
	m.StepsLeft = a
	return d
d:
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	A = Fn17277(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn15055(m, l0+4, l2, -1, l1, A)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = a
		return base.B2i32(C != 0)
	}
b:
	m.StepsLeft = a
	return 0
e:
	o = 19
	if l2 == 0 {
		l = o
		goto c
	}
	if f < 0 {
		goto f
	}
	g = f
g:
	if g <= 0 {
		l = o
		goto c
	}
	p = 0
	q = p
	h = l2
	r = p
	s = g + 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	if t < 0 {
		goto i
	}
	i = r
j:
	u = t & 255
	if uint32(u) <= 127 {
		goto k
	}
	v = 0
l:
	if v != 0 {
		goto m
	}
	j = 1
n:
	k = 1
	w = s - k
	if uint32(k) < uint32(w) {
		q = j
		h = h + k
		r = i
		s = w
		goto h
	}
	if j != 0 {
		goto o
	}
	x = 19
p:
	if i != 0 {
		goto q
	}
	y = x
r:
	l = y
c:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(J)+4)) = l
	m.StepsLeft = a
	return 1
f:
	m.StepsLeft = a - 1
	H = Fn26283(m, l2)
	b = m.M
	a = m.StepsLeft
	g = H
	goto g
i:
	i = 1
	goto j
k:
	I = int32(*(*uint16)(unsafe.Add(b, uint32(u<<1)+uint32(_consts[112]))))
	v = base.B2i32(2048&I != 0)
	goto l
m:
	j = q
	goto n
o:
	x = 22
	goto p
q:
	y = 20
	goto r
}
func Fn18848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, e, h, i, c, q, r, j, s, k, l, d, g, t, u, v int32
	var w, x, y, z, A, B, C, n, D, E, F, G, H, I, f, J int32
	var o int32
	p = m.G0
	e = p - 128
	m.G0 = e
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+144))
	c = *(*int32)(unsafe.Add(b, uint32(i)+12))
	q = *(*int32)(unsafe.Add(b, uint32(i)+36))
	r = *(*int32)(unsafe.Add(b, uint32(h)+160))
	m.StepsLeft = a - 1
	j = Fn16400(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j <= 0 {
		goto c
	}
	k = 0
	l = base.B2i32(c == k)
	if l == k {
		goto d
	}
e:
	if l == 0 {
		goto f
	}
g:
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	t = Fn16238(m, g, d, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn16244(m, g, l1, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	x = Fn16244(m, g, l2, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	z = Fn16244(m, g, l3, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 1 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	B = Fn16244(m, g, l4, l5)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 1 {
		f = d
		goto b
	}
	n = c << 1
	m.StepsLeft = a - 1
	D = Fn16246(m, g, e+n, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 1 {
		f = d
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	G = *(*int32)(unsafe.Add(b, uint32(F)+160))
	m.StepsLeft = a - 1
	H = Fn17594(m, l6, q, e, n+j, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = base.B2i32(H == 0)
b:
	m.StepsLeft = a - 1
	Fn17010(m, e, 128)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = f
h:
	m.G0 = e + 128
	m.StepsLeft = a
	return o
a:
	m.StepsLeft = a
	return 0
c:
	o = 0
	goto h
d:
	base.MemoryCopy(m, e, l1, c)
	goto e
f:
	base.MemoryCopy(m, c+e, l2, c)
	goto g
}
func Fn19096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, c, o, p, q, i, r, s, j, t, u, d, v, w int32
	var x, k, y, l, z, A, B, n, C, D, g int32
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f == e {
		g = e
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn17267(m, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if p&1 == 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = q
e:
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 6
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
g:
	g = 1
b:
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	d = Fn15076(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	l = Fn15802(m, l0, d+8)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = l
	if l <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	*(*int32)(unsafe.Add(b, uint32(l4))) = 16
	goto g
a:
	m.StepsLeft = a
	return 0
d:
	i = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8499944)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 209, j, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15038(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8499235)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 524301, k, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8499235)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 524301, n, n)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15077(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn19510(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, f, e, d, g, K int32
	var L, h, N, O, i, P, Q, R int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn17004(m, 68, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	o = Fn18261(m, l, n, c+20, c+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	s = Fn18261(m, q, r, c+28, c+32)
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
	w = Fn18261(m, u, v, c+36, c+40)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	A = Fn18261(m, y, z, c+44, c+48)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	E = Fn18261(m, C, D, c+52, c+56)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	I = Fn18261(m, G, H, c+60, c - -64)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	f = 8
	e = c + f
	d = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	i = 1
g:
	if i != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b - 1
	Fn19511(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17007(m, c, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	K = Fn16241(m, g)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(d)+4))
		h = L
		goto f
	}
	i = 0
	goto g
}
func Fn19614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, g, f, o, e, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, h, C, i, D, E, j, F, k, G, H, I, J, c int32
	var l int32
	d = 0
	n = m.G0
	g = 16
	f = n - g
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = l2
	o = m.G0
	e = o - g
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = d
	if d <= l1 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	r = Fn17043(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn19615(m, l0, f+12, e+4)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		c = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if v&128 != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	y = Fn17036(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn17044(m, l0, 2, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		c = d
		goto a
	}
	if l1 < 0 {
		goto g
	}
	h = e + 12
	if h == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(h))) = C
	i = 1
i:
	if i == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn17036(m, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		c = d
		goto a
	}
	j = e + 8
	if j == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(j))) = F
	k = 1
k:
	if k == 0 {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+12))
	H = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if G == H {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn17044(m, l0, base.I64_extend_i32_u(l1|160), 1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = base.B2i32(I != 0)
a:
	l = 16
	m.G0 = e + l
	m.G0 = f + l
	m.StepsLeft = a
	return c
c:
	if 30 < uint32(l1) {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn17043(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		c = d
		goto a
	}
	goto d
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	w = Fn17044(m, l0, 0, 1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		c = d
		goto a
	}
	goto f
g:
	c = 1
	goto a
h:
	i = 0
	goto i
j:
	k = 0
	goto k
}
func Fn19632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, l, v, w, o, x, p, y, d, z, A, q, e, g, B int32
	var r, h, f, i, C, s, D, j, n, E, F, G, H, k int32
	var I, J, t, K, L int64
	u = m.G0
	c = u - 96
	m.G0 = c
	m.StepsLeft = b - 1
	l = Fn16455(m, l2, l0, l3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn16451(m, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16457(m, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = 0
	if base.B2i32(l1 == q)|base.B2i32(d == q) != 0 {
		k = d
		goto b
	}
	e = c + 32
	g = 0
	if base.B2i32(l1 == g)|g == g {
		goto d
	}
	r = g
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8432509
	h = c + 52
	if l3 != 0 {
		goto f
	}
	j = h
g:
	n = c + 12
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(n))) = t
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	K = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(j))) = L
	m.StepsLeft = b - 1
	F = Fn16454(m, d, c+32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 < F {
		k = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn16452(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, o, 8688537)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = b - 1
	Fn16181(m, 15, 524557, p, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = o
	goto b
d:
	m.StepsLeft = b - 1
	B = Fn26283(m, l1)
	a = m.M
	b = m.StepsLeft
	r = B
	goto e
f:
	f = c + 12
	i = 0
	if base.B2i32(l3 == i)|i == i {
		goto h
	}
	s = i
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8514593
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	I = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(h))) = J
	j = c + 72
	goto g
h:
	m.StepsLeft = b - 1
	C = Fn26283(m, l3)
	a = m.M
	b = m.StepsLeft
	s = C
	goto i
}
func Fn19677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, N, e, O, P, u, Q, R, v, S, f, T, w, n, g, U int32
	var h, x, i, y, z, V, A, W, B, C, j, o, X, Y, D, Z int32
	var p, aa, E, q, F, ab, G, H, k, r, ac, I, l, s, ad, t int32
	var ae, J, K, af, L, c int32
	_ = T
	d = 0
	N = m.G0
	e = N - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	if base.B2i32(l1 == d)|base.B2i32(l0 == d) != 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn18262(m, l1, l3, e+8)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = u + 1
	if base.B2i32(0 < u) == 0 {
		c = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17560(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	v = e + 12
	if v != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8454171)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	D = 0
	m.StepsLeft = b - 1
	Fn16181(m, 57, 158, D, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	c = d
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(v))) = S
	goto g
j:
	p = 1
	if l2 == 0 {
		c = p
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aa == 0 {
		c = p
		goto a
	}
	if base.B2i32(l2 == 0)|0 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E == 0 {
		goto d
	}
	q = l2
	F = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ab = Fn26276(m, 8595685, F)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto l
	}
	G = q + 20
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		q = G
		F = H
		goto k
	}
d:
	k = 0
m:
	if k == 0 {
		c = p
		goto a
	}
	r = 0
	ac = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ac != 4 {
		c = r
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if I == 0 {
		c = r
		goto a
	}
	l = 8905811
	s = I
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	m.StepsLeft = b - 1
	t = Fn16829(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	m.StepsLeft = b - 1
	J = Fn16829(m, ae)
	a = m.M
	b = m.StepsLeft
	if t != J {
		L = J
		goto o
	}
	K = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if af != 0 {
		l = l + K
		s = s + K
		goto n
	}
	L = t
o:
	if t-L != 0 {
		c = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = 1
	goto a
h:
	T = 58525292
	if f == 0 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n != 0 {
		goto q
	}
	g = 1
r:
	U = *(*int32)(unsafe.Add(a, _consts[113]))
	if n != U {
		j = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, _consts[114]))
	if x < h {
		j = g
		goto c
	}
	if x <= h {
		goto s
	}
t:
	if n != 0 {
		goto u
	}
	C = -1
v:
	j = C
c:
	o = j
e:
	if 0 < o {
		goto j
	}
	goto i
p:
	if f != 0 {
		goto w
	}
	w = 1
x:
	o = w
	goto e
w:
	w = -1
	goto x
q:
	g = -1
	goto r
s:
	i = h<<2 - 4
	y = h + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = y - 1
	if z <= 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(V+i)))
	W = *(*int32)(unsafe.Add(a, _consts[115]))
	B = *(*int32)(unsafe.Add(a, uint32(W+i)))
	if uint32(B) < uint32(A) {
		j = g
		goto c
	}
	if uint32(B) <= uint32(A) {
		i = i - 4
		y = z
		goto y
	}
	goto t
z:
	o = 0
	goto e
u:
	C = 1
	goto v
l:
	k = q
	goto m
}
func Fn19779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, am, an, e, ao, ap, j, k, aq, ar, f, as, J, K, L, g int32
	var N, l, O, n, at, o, au, P, av, aw, Q, ax, ay, R, az, aA int32
	var v, w, x, S, y, z, T, U, aB, aC, V, A, W, X, Y, B int32
	var C, p, q, aD, aE, h, aF, i, Z, r, aa, s, aG, t, aH, ab int32
	var aI, aJ, ac, aK, aL, ad, aM, aN, D, E, F, ae, G, H, af, ag int32
	var aO, aP, ah, I, ai, aj, ak, c, d, al int32
	u = 0
	if l2&4 != 0 {
		goto c
	}
	e = 1
d:
	if l2&3 != 0 {
		goto e
	}
	al = e
f:
	m.StepsLeft = b
	return al
c:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	e = base.B2i32(am == an)
	goto d
e:
	if l2&2 == 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ao&1 == 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto b
	}
	j = 0
	k = 1
	if e == j {
		c = j
		d = k
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if aq != ar {
		c = j
		d = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if f != as {
		c = j
		d = k
		goto a
	}
	J = 9
	K = l0 + J
	L = l1 + J
	g = 0
	if f == g {
		goto g
	}
	N = f & 3
	if 4 <= uint32(f) {
		goto h
	}
	x = g
	S = g
i:
	y = K + x
	z = L + x
	T = S
	U = N
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	V = aB ^ aC | T
	A = 1
	W = U - A
	if W != 0 {
		y = y + A
		z = z + A
		T = V
		U = W
		goto j
	}
	X = V
k:
	Y = X & 255
l:
	c = base.B2i32(Y == 0)
	d = k
a:
	al = c & d
	goto f
b:
	if l2&1 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if B == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if C == 0 {
		goto o
	}
	p = 0
	q = 1
	if e == p {
		c = p
		d = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if aD != aE {
		c = p
		d = q
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if h != aF {
		c = p
		d = q
		goto a
	}
	i = 0
	if h == i {
		goto p
	}
	Z = h & 3
	if 4 <= uint32(h) {
		goto q
	}
	F = i
	ae = i
r:
	G = B + F
	H = C + F
	af = ae
	ag = Z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ah = aO ^ aP | af
	I = 1
	ai = ag - I
	if ai != 0 {
		G = G + I
		H = H + I
		af = ah
		ag = ai
		goto s
	}
	aj = ah
t:
	ak = aj & 255
u:
	c = base.B2i32(ak == 0)
	d = q
	goto a
g:
	Y = 0
	goto l
h:
	l = g
	O = g
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = K + l
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = L + l
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	P = 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n+P))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o+P))))
	Q = 2
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n+Q))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o+Q))))
	R = 3
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n+R))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o+R))))
	v = O | (at ^ au) | (av ^ aw) | (ax ^ ay) | (az ^ aA)
	w = l + 4
	if f&-4 != w {
		l = w
		O = v
		goto v
	}
	if N == 0 {
		X = v
		goto k
	}
	x = w
	S = v
	goto i
m:
	c = e
	d = u
	goto a
n:
	c = e
	d = u
	goto a
o:
	c = e
	d = u
	goto a
p:
	ak = 0
	goto u
q:
	r = i
	aa = i
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = B + r
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = C + r
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ab = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(s+ab))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t+ab))))
	ac = 2
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s+ac))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t+ac))))
	ad = 3
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s+ad))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(t+ad))))
	D = aa | (aG ^ aH) | (aI ^ aJ) | (aK ^ aL) | (aM ^ aN)
	E = r + 4
	if h&-4 != E {
		r = E
		aa = D
		goto w
	}
	if Z == 0 {
		aj = D
		goto t
	}
	F = E
	ae = D
	goto r
}
func Fn19868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, z, d, A, j, g, k, B, l, n, f, C, D, E, F, o int32
	var G, p, q, h, r, H, s, t, i, u, v, w, I, J, K, L int32
	var x, N, y, O, P, c int32
	e = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	if l0 == e {
		c = e
		goto a
	}
	if l1 == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if A == 0 {
		goto g
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto c
	}
	g = l1
	k = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	B = Fn26276(m, 8514593, k)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		goto i
	}
	l = g + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		g = l
		k = n
		goto h
	}
c:
	f = 0
j:
	if f != 0 {
		goto k
	}
l:
	p = 1
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto d
	}
	h = l1
	r = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn26276(m, 8801889, r)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto n
	}
	s = h + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		h = s
		r = t
		goto m
	}
d:
	i = 0
o:
	if i == 0 {
		c = p
		goto a
	}
	u = l0 + 16
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = u
	v = 64
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = v
	w = l0 + 80
	m.StepsLeft = a - 1
	I = Fn17086(m, i, w, v, d+12)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I != 0 {
		goto p
	}
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	x = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, x, 8499376)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	y = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 154, y, y)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn17010(m, u, 64)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(w))) = 0
	c = x
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
f:
	c = 1
	goto a
g:
	c = 1
	goto a
i:
	f = g
	goto j
k:
	C = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if C != 4 {
		c = e
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17007(m, D, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	o = Fn17017(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = o
	if o == 0 {
		c = e
		goto a
	}
	goto l
b:
	m.StepsLeft = a
	return 0
n:
	i = h
	goto o
p:
	K = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if K == 64 {
		c = p
		goto a
	}
	goto e
	goto e
}
func Fn20016(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, d, s, e, t, u, v, f, h, w, x, i, y, z, j int32
	var A, k, l, n, g, B, o, p, C, D, E, F, G, H, I, J int32
	var q int64
	m.StepsLeft = b - 1
	c = Fn17004(m, 120, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	m.StepsLeft = b - 1
	Fn17007(m, c, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, c, l0, int32(120))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	e = c + 8
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	u = Fn16772(m, d, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto g
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn16771(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18254(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn17009(m, G, H, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	d = Fn16770(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d != 0 {
		goto f
	}
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A == 0 {
		goto d
	}
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(l) <= uint32(k) {
		goto i
	}
	n = l
j:
	m.StepsLeft = b - 1
	g = Fn17003(m, n, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	if g == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = base.B2i32(o == 0)
	if p|p != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, g, C, o)
d:
	m.StepsLeft = b
	return c
g:
	f = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if h != 0 {
		goto k
	}
	i = 0
l:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	j = 1
m:
	if j != 0 {
		goto h
	}
	goto c
k:
	m.StepsLeft = b - 1
	w = Fn16241(m, h)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(f)+4))
		i = x
		goto l
	}
	j = 0
	goto m
i:
	n = k
	goto j
}
func Fn20052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, q, r, b, j, d, k, e, l, n, o, f, g int32
	var s, t, u, v, w, x, y, z, p, h, A, B, C, D, E, F int64
	var G, H int64
	i = 0
	m.StepsLeft = c - 1
	q = Fn20053(m, l0, l3)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		g = i
		goto a
	}
	if l1 == 0 {
		goto c
	}
	if l2 != 16 {
		g = i
		goto a
	}
	b = l0 + 8
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j != 0 {
		goto d
	}
	d = 2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if k != 0 {
		goto f
	}
	e = 4
g:
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if d != 0 {
		goto h
	}
	l = 2
i:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	if e != 0 {
		goto j
	}
	n = 4
k:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h ^ 8387220255154660723
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if o != 0 {
		goto l
	}
	f = 16
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p ^ 8317987319222330741
	if f == 16 {
		goto n
	}
o:
	A = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = H
	g = 1
a:
	m.StepsLeft = c
	return g
b:
	m.StepsLeft = c
	return 0
c:
	s = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	m.StepsLeft = c
	return 1
d:
	d = j
	goto e
f:
	e = k
	goto g
h:
	l = d
	goto i
j:
	n = e
	goto k
l:
	f = o
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h ^ 7237128888997146499
	goto o
}
func Fn20062(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, r, e, f, g, h, s, t, u, v, i, w, x, y, j int32
	var z, A, k, l, B, C, D, n, o, E, F, p int32
	var q int64
	d = m.G0
	c = d + -64
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = d + -48
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d + -52
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = 8550036
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	s = m.T0[h].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8445113)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn16181(m, 57, 182, i, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8439897)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn16181(m, 57, 201, j, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	k = A - 2
	if k != 0 {
		goto d
	}
	l = -1
e:
	p = l
f:
	m.G0 = c - -64
	m.StepsLeft = b
	return p
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, r, d+-48)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = F
	goto f
a:
	m.StepsLeft = b
	return 0
d:
	l = k
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto h
}
func Fn20310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, r, d, j, e, k, s, t, u, v, l, w, n, x, o, y int32
	var z, p, A, q, B, f, g, h, C, D, E, F, G, c int32
	i = 0
	r = m.G0
	d = r + -64
	m.G0 = d
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l2 != 114 {
		c = i
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+272)))
	k = e & 2
	if e&8 != 0 {
		goto d
	}
	if k == 0 {
		f = e
		g = l3
		h = l4
		goto c
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, p, 8402243)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 243, q, q)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = p
b:
	m.G0 = d - -64
	m.StepsLeft = a
	return c
c:
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+528))
	E = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	F = Fn16043(m, C, g, h, l1, j+9, l0+273, D, int32(uint32(f)>>3)&1, E)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto b
d:
	if k == 0 {
		goto e
	}
	l = 64
	if l4 == l {
		f = e
		g = l3
		h = l
		goto c
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, n, 8402243)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 166, o, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = n
	goto b
e:
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	t = Fn20309(m, s, l3, l4, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		c = i
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+272)))
	f = v
	g = d
	h = 64
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn20577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var y, z, d, p, q, h, i, j, k, r, l, b, n, f, s, A int32
	var t, o, e, u, B, C, v, D, E, F, w, g, x int32
	y = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(c, uint32(d)+14)) = uint8(y)
	if l3 != 0 {
		p = 134217728
		if uint32(p) <= uint32(l3) {
			q = p
		} else {
			q = l3
		}
		i = l1
		k = l2
		l = l3
		n = q
		h = i
		j = k
		r = l
		b = n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if b != 0 {
				f = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					s = int32(uint32(f) >> 3)
					A = int32(*(*uint8)(unsafe.Add(c, uint32(j+s))))
					t = 7
					o = f & t
					e = 1
					u = 128
					B = (0 - int32(uint32(A)>>(uint(o^t)%32))&e) & u
					*(*uint8)(unsafe.Add(c, uint32(d)+15)) = uint8(B)
					C = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
					m.StepsLeft = a - 1
					Fn16843(m, d+15, d+14, e, e, l0+128, l0+32, int32(uint32(C)>>(uint(e)%32))&e)
					c = m.M
					a = m.StepsLeft
					v = h + s
					D = int32(*(*uint8)(unsafe.Add(c, uint32(v))))
					E = int32(*(*uint8)(unsafe.Add(c, uint32(d)+14)))
					F = D&(int32(-129)>>(uint(o)%32)) | int32(uint32(E&u)>>(uint(o)%32))
					*(*uint8)(unsafe.Add(c, uint32(v))) = uint8(F)
					w = f + e
					if b<<3 != w {
						f = w
						continue
					}
					break
					break
				}
			} else {
			}
			g = r - b
			if uint32(g) < uint32(b) {
				x = g
			} else {
				x = b
			}
			if g != 0 {
				i = h + b
				k = j + b
				l = g
				n = x
				h = i
				j = k
				r = l
				b = n
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
}
func Fn20767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var v, w, d, l, x, g, h, e, n, y, i, j, o, p, q, r int32
	var s, z, k, f, A, B, t, u, c int32
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v&2 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto f
	}
	g = d
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = 23
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n != 0 {
		goto h
	}
	i = h
i:
	if h != 0 {
		goto j
	}
	j = g
k:
	if d != 0 {
		goto l
	}
	o = j
m:
	p = (o + 32) & -64
	if p == 0 {
		c = e
		goto a
	}
	if d != 0 {
		goto n
	}
	q = i
o:
	r = (q + 32) & -64
	if r == 0 {
		c = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s <= 0 {
		c = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = 0
	f = z + 8
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if r != (A+32)&-64 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if p != (B+32)&-64 {
		goto b
	}
	t = 0
	if l2 == t {
		c = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 35
e:
	m.StepsLeft = b
	return 7
f:
	x = base.I32_div_s(l*d+36, int32(72))
	g = x
	goto g
h:
	y = base.I32_div_s(n*h+36, int32(72))
	i = y
	goto i
a:
	m.StepsLeft = b
	return c
j:
	j = i
	goto k
l:
	o = g
	goto m
n:
	q = j
	goto o
c:
	c = e
	goto a
b:
	u = k + 1
	if s != u {
		k = u
		f = f + 16
		goto p
	}
	goto c
	goto c
}
func Fn21056(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, j, k, l, n, o, p, q, r, s, t, u, v, e int32
	var d, f, w, x, y int32
	var g int64
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	m.StepsLeft = b - 1
	Fn20720(m, c, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	m.StepsLeft = b - 1
	Fn20720(m, c, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	m.StepsLeft = b - 1
	Fn20720(m, c, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	m.StepsLeft = b - 1
	Fn20720(m, c, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+348)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	m.StepsLeft = b - 1
	Fn20720(m, c, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+380)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	Fn20720(m, c, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+408)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	m.StepsLeft = b - 1
	Fn20720(m, c, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+392)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	if e != 0 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+428)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+420)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn20720(m, c, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	d = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn20720(m, c, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto f
	}
	goto b
	goto b
}
func Fn21122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, e, t, u, v, h, w, i, x, j, y, z, A int32
	var k, f, B, C, D, l, E, d, F, G, n, o, p, H, I, J int32
	var K, g int32
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if q != 0 {
		g = 0
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(r)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if s != 0 {
		goto c
	}
d:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	k = A + 1
e:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(f)+58)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(D) < uint32(B+C+1) {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if F != 0 {
		goto h
	}
i:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	K = J + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(K)
	g = 0
a:
	m.StepsLeft = b
	return g
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e)+56)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(v) <= uint32(t+u) {
		goto j
	}
k:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if i == 0 {
		k = 1
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = 1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	z = y - j
	*(*uint16)(unsafe.Add(a, uint32(x+i<<(uint(j)%32)-2))) = uint16(z)
	goto d
j:
	m.StepsLeft = b - 1
	h = Fn20724(m, e, 0, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if h != 0 {
		g = h
		goto a
	}
	goto k
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	l = Fn20724(m, f, 1, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if l != 0 {
		g = l
		goto a
	}
	goto g
h:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	o = G + n<<3
	p = 10
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2 >> (uint(p) % 32)
	*(*int32)(unsafe.Add(a, uint32(o))) = l1 >> (uint(p) % 32)
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(n+H))) = uint8(I)
	goto i
}
func Fn21200(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, o, p, h, d, i, e, j, k, q, r, l, s, t, u int32
	var n, v, f int32
	g = 256
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if c&g != 0 {
		goto d
	}
e:
	h = 32
	d = 6
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 13846
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 13847
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 13848
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 13849
	i = 1
	e = i << (uint(d) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	j = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32(e) >> (uint(j) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32(e) >> (uint(i) % 32))
	k = 0
	q = base.B2i32(c&32 == k) | int32(uint32(c)>>2)&j
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	l = Fn21211(m, l0, k, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l != 0 {
		f = l
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	if t&2 == 0 {
		goto g
	}
c:
	f = 0
b:
	m.StepsLeft = b
	return f
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if o+p < 256 {
		h = g
		d = 12
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 13850
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 13851
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 13852
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 13853
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	n = Fn21211(m, l0, 1, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n != 0 {
		f = n
		goto b
	}
	goto c
	goto c
}
func Fn21389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var w, x, h, e, f, y, i, d, j, k, g, l, n, o, p, q int32
	var r, s, t, c, u, v int32
	if l1 != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l3)))
		x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
		h = l1
		e = l2
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
			if f == 0 {
			} else {
				y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
				i = w - l0*x + y*3
				d = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
				j = f & 7
				if j == 0 {
					r = f
					s = i
				} else {
					k = f
					g = i
					l = 0
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(d)
						n = g + 3
						o = 1
						p = k - o
						q = l + o
						if q&65535 != j {
							k = p
							g = n
							l = q
							continue
						}
						break
						break
					}
					r = p
					s = n
				}
				if uint32(f) < 8 {
				} else {
					t = r
					c = s
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
						*(*uint8)(unsafe.Add(a, uint32(c+21))) = uint8(d)
						*(*uint8)(unsafe.Add(a, uint32(c+18))) = uint8(d)
						*(*uint8)(unsafe.Add(a, uint32(c+15))) = uint8(d)
						*(*uint8)(unsafe.Add(a, uint32(c+12))) = uint8(d)
						*(*uint8)(unsafe.Add(a, uint32(c+9))) = uint8(d)
						*(*uint8)(unsafe.Add(a, uint32(c+6))) = uint8(d)
						*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(d)
						u = t - 8
						if u&65535 != 0 {
							t = u
							c = c + 24
							continue
						}
						break
						break
					}
				}
			}
			v = h - 1
			if v != 0 {
				h = v
				e = e + 6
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
func Fn21393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, n, o, p, q, r, s, t, u, v, w, x int32
	var f, y, z, A, g, h, B, C, D, E, i, F, d int32
	_ = v
	j = m.G0
	c = j - 16
	m.G0 = c
	if l2 != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if o == 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, 1, l0+84)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	f = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	m.StepsLeft = b - 1
	z = Fn20723(m, e, x, f, y, f, c+12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = z
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		d = g
		goto b
	}
	m.StepsLeft = b - 1
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, l0+84)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	if h != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = F | 1
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	d = 132
	goto b
d:
	d = 158
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0+84)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if t == 0 {
		goto g
	}
	goto f
a:
	m.StepsLeft = b
	return 0
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	Fn20720(m, e, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = E
	goto b
}
func Fn21401(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, h, w, x, i, j, y, z, k, A, f, B, l int32
	var n, g, C, e, o, p, q, r, s, D, E, F, G, H, d int32
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	h = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1668707360, l1, c+8)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	if h != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = int32(uint32(x) >> 1)
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = i
	j = 0
	m.StepsLeft = b - 1
	y = Fn20776(m, u, 4, j, i, j, c+12)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = y
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		d = k
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	m.StepsLeft = b - 1
	f = Fn20801(m, l1, A<<1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if f != 0 {
		d = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	if l != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn20803(m, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+781)))
	if E == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	G = Fn21454(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+752)) = 0
	d = 0
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	g = n
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(e+1) < uint32(C) {
		goto h
	}
	q = 0
	r = e
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(g))) = base.I32_extend16_s(q&65535) << 6
	s = g + 4
	if uint32(s) < uint32(n+l<<2) {
		g = s
		goto g
	}
	goto e
h:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	p = 8
	q = o<<(uint(p)%32) | int32(uint32(o)>>(uint(p)%32))
	r = e + 2
	goto i
f:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = F
	goto b
}
func Fn21822(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var s, i, c, d, t, j, e, k, l, u, n, f, g, v, h, o int32
	var p, w, q, x, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = s
	c = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		d = l0 + c
		t = *(*int32)(unsafe.Add(a, uint32(d+1588)))
		j = 4
		e = *(*int32)(unsafe.Add(a, uint32(d+j)))
		k = 1
		*(*int32)(unsafe.Add(a, uint32(d))) = t ^ int32(uint32(i&-2147483648|e&2147483646)>>(uint(k)%32)) ^ (0-e&k)&-1727483681
		l = c + j
		if l != 908 {
			i = e
			c = l
			continue
		}
		break
		break
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	n = u
	f = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		g = l0 + f
		v = *(*int32)(unsafe.Add(a, uint32(g)))
		h = *(*int32)(unsafe.Add(a, uint32(g+912)))
		o = 1
		*(*int32)(unsafe.Add(a, uint32(g+908))) = v ^ int32(uint32(n&-2147483648|h&2147483646)>>(uint(o)%32)) ^ (0-h&o)&-1727483681
		p = f + 4
		if p != 1584 {
			n = h
			f = p
			continue
		}
		break
		break
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1584))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2492))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2492)) = w ^ int32(uint32(q&2147483646|x&-2147483648)>>(uint(r)%32)) ^ (0-q&r)&-1727483681
	m.StepsLeft = b
	return
}
func Fn21988(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ar, d, bV, bW, L, bX, as, c, at, bY, au, av, N, aw, ax int32
	var O, ay, az, P, aA, e, i, q, aB, aC, aD, Q, aE, aF, R, r int32
	var aG, S, s, t, T, aH, aI, aJ, aK, bZ, b0, u, U, V, b1, aL int32
	var aM, aN, v, j, b2, aO, aP, W, aQ, aR, X, aS, aT, Y, aU, f int32
	var k, w, aV, aW, aX, Z, aY, aZ, aa, x, a0, ab, y, z, ac, a1 int32
	var a2, a3, a4, a5, A, l, b3, a6, a7, ad, a8, a9, ae, ba, bb, af int32
	var bc, g, n, B, bd, be, bf, ag, bg, bh, ah, C, bi, ai, D, E int32
	var aj, bj, bk, bl, bm, bn, F, o, b4, bo, bp, ak, bq, br, al, bs int32
	var bt, am, bu, h, p, G, bv, bw, bx, an, by, bz, ao, H, bA, ap int32
	var I, J, aq, bB, bC, bD, bE, b5, b6, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	K = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = l0 + 36
	if base.B2i32(K == ar)|base.B2i32(K == d) == 0 {
		goto m
	}
	L = ar
n:
	if L != d {
		goto o
	}
p:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l1 + 36
	if as != c {
		goto q
	}
r:
	if (c^d)&3 != 0 {
		goto s
	}
	if c&3 == 0 {
		e = c
		i = d
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(au)
	if au == 0 {
		goto a
	}
	bF = 37
	av = l0 + bF
	N = l1 + bF
	if N&3 == 0 {
		goto t
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(aw)
	if aw == 0 {
		goto a
	}
	bG = 38
	ax = l0 + bG
	O = l1 + bG
	if O&3 == 0 {
		goto u
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(ay)
	if ay == 0 {
		goto a
	}
	bH = 39
	az = l0 + bH
	P = l1 + bH
	if P&3 == 0 {
		goto v
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(aA)
	if aA == 0 {
		goto a
	}
	bI = 40
	e = l1 + bI
	i = l0 + bI
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = -2139062144
	if (16843008-q|q)&aB != aB {
		S = e
		s = q
		t = i
		goto i
	}
	aC = e
	aD = q
	Q = i
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aD
	aE = 4
	aF = Q + aE
	R = aC + aE
	r = *(*int32)(unsafe.Add(a, uint32(R)))
	aG = -2139062144
	if (16843008-r|r)&aG == aG {
		aC = R
		aD = r
		Q = aF
		goto w
	}
	S = R
	s = r
	t = aF
i:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(s)
	if s&255 == 0 {
		goto a
	}
	T = S + 1
	aH = t
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 1
	aJ = aH + aI
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(aK)
	if aK != 0 {
		T = T + aI
		aH = aJ
		goto x
	}
a:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = bZ
	U = b0
y:
	if c == U {
		goto z
	}
	V = U
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if u == b1 {
		goto B
	}
	aL = u
C:
	if c == u {
		goto D
	}
	aM = aL
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = aM
	aN = 4
	v = l0 + aN
	j = l1 + aN
	if (j^v)&3 != 0 {
		goto F
	}
	if j&3 == 0 {
		f = j
		k = v
		goto f
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aO)
	if aO == 0 {
		goto b
	}
	bJ = 5
	aP = l0 + bJ
	W = l1 + bJ
	if W&3 == 0 {
		goto G
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(aQ)
	if aQ == 0 {
		goto b
	}
	bK = 6
	aR = l0 + bK
	X = l1 + bK
	if X&3 == 0 {
		goto H
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(aS)
	if aS == 0 {
		goto b
	}
	bL = 7
	aT = l0 + bL
	Y = l1 + bL
	if Y&3 == 0 {
		goto I
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(aU)
	if aU == 0 {
		goto b
	}
	bM = 8
	f = l1 + bM
	k = l0 + bM
f:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = -2139062144
	if (16843008-w|w)&aV != aV {
		ab = f
		y = w
		z = k
		goto j
	}
	aW = f
	aX = w
	Z = k
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX
	aY = 4
	aZ = Z + aY
	aa = aW + aY
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	a0 = -2139062144
	if (16843008-x|x)&a0 == a0 {
		aW = aa
		aX = x
		Z = aZ
		goto J
	}
	ab = aa
	y = x
	z = aZ
j:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(y)
	if y&255 == 0 {
		goto b
	}
	ac = ab + 1
	a1 = z
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 1
	a3 = a1 + a2
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(a4)
	if a4 != 0 {
		ac = ac + a2
		a1 = a3
		goto K
	}
b:
	a5 = 16
	A = l0 + a5
	l = l1 + a5
	if (l^A)&3 != 0 {
		goto L
	}
	if l&3 == 0 {
		g = l
		n = A
		goto g
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(a6)
	if a6 == 0 {
		goto c
	}
	bN = 17
	a7 = l0 + bN
	ad = l1 + bN
	if ad&3 == 0 {
		goto M
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(a8)
	if a8 == 0 {
		goto c
	}
	bO = 18
	a9 = l0 + bO
	ae = l1 + bO
	if ae&3 == 0 {
		goto N
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ba)
	if ba == 0 {
		goto c
	}
	bP = 19
	bb = l0 + bP
	af = l1 + bP
	if af&3 == 0 {
		goto O
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(bc)
	if bc == 0 {
		goto c
	}
	bQ = 20
	g = l1 + bQ
	n = l0 + bQ
g:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = -2139062144
	if (16843008-B|B)&bd != bd {
		ai = g
		D = B
		E = n
		goto k
	}
	be = g
	bf = B
	ag = n
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bf
	bg = 4
	bh = ag + bg
	ah = be + bg
	C = *(*int32)(unsafe.Add(a, uint32(ah)))
	bi = -2139062144
	if (16843008-C|C)&bi == bi {
		be = ah
		bf = C
		ag = bh
		goto P
	}
	ai = ah
	D = C
	E = bh
k:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(D)
	if D&255 == 0 {
		goto c
	}
	aj = ai + 1
	bj = E
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 1
	bl = bj + bk
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(bm)
	if bm != 0 {
		aj = aj + bk
		bj = bl
		goto Q
	}
c:
	bn = 22
	F = l0 + bn
	o = l1 + bn
	if (o^F)&3 != 0 {
		goto R
	}
	if o&3 == 0 {
		h = o
		p = F
		goto h
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bo)
	if bo == 0 {
		goto d
	}
	bR = 23
	bp = l0 + bR
	ak = l1 + bR
	if ak&3 == 0 {
		goto S
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(bq)
	if bq == 0 {
		goto d
	}
	bS = 24
	br = l0 + bS
	al = l1 + bS
	if al&3 == 0 {
		goto T
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(bs)
	if bs == 0 {
		goto d
	}
	bT = 25
	bt = l0 + bT
	am = l1 + bT
	if am&3 == 0 {
		goto U
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(bu)
	if bu == 0 {
		goto d
	}
	bU = 26
	h = l1 + bU
	p = l0 + bU
h:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = -2139062144
	if (16843008-G|G)&bv != bv {
		ap = h
		I = G
		J = p
		goto l
	}
	bw = h
	bx = G
	an = p
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx
	by = 4
	bz = an + by
	ao = bw + by
	H = *(*int32)(unsafe.Add(a, uint32(ao)))
	bA = -2139062144
	if (16843008-H|H)&bA == bA {
		bw = ao
		bx = H
		an = bz
		goto V
	}
	ap = ao
	I = H
	J = bz
l:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(I)
	if I&255 == 0 {
		goto d
	}
	aq = ap + 1
	bB = J
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = 1
	bD = bB + bC
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(bE)
	if bE != 0 {
		aq = aq + bC
		bB = bD
		goto W
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+200)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+200)) = uint8(b6)
	m.StepsLeft = b
	return l0
m:
	m.StepsLeft = b - 1
	Fn21881(m, K)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV == 0 {
		bW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		L = bW
		goto n
	}
X:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn21881(m, L)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto X
	}
	goto p
q:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	if at != c {
		u = at
		U = as
		goto y
	}
	goto r
s:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	S = c
	s = bY
	t = d
	goto i
t:
	e = N
	i = av
	goto e
u:
	e = O
	i = ax
	goto e
v:
	e = P
	i = az
	goto e
z:
	V = d
	goto A
B:
	aL = V
	goto C
D:
	aM = d
	goto E
F:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ab = j
	y = b2
	z = v
	goto j
G:
	f = W
	k = aP
	goto f
H:
	f = X
	k = aR
	goto f
I:
	f = Y
	k = aT
	goto f
L:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ai = l
	D = b3
	E = A
	goto k
M:
	g = ad
	n = a7
	goto g
N:
	g = ae
	n = a9
	goto g
O:
	g = af
	n = bb
	goto g
R:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ap = o
	I = b4
	J = F
	goto l
S:
	h = ak
	p = bp
	goto h
T:
	h = al
	p = br
	goto h
U:
	h = am
	p = bt
	goto h
}
func Fn22056(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, l, f, d, n, e, o, g, p, h, q, i, r, j, s, k int32
	var t, b int32
	a = 0
	l = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	f = int32(*(*int16)(unsafe.Add(c, uint32(l0)+12)))
	if f < a {
		d = l
	} else {
		d = f >> 5
	}
	if uint32(d) <= uint32(l1) {
		b = a
	} else {
		n = *(*int32)(unsafe.Add(c, uint32(l0)+24))
		if f&2 != 0 {
			e = l0 + 14
		} else {
			e = n
		}
		o = int32(*(*uint16)(unsafe.Add(c, uint32(e+l1<<1))))
		if o&65503 != 83 {
			b = a
		} else {
			g = l1 + 1
			if uint32(d) <= uint32(g) {
				b = a
			} else {
				p = int32(*(*uint16)(unsafe.Add(c, uint32(e+g<<1))))
				if p&65503 != 69 {
					b = a
				} else {
					h = l1 + 2
					if uint32(d) <= uint32(h) {
						b = a
					} else {
						q = int32(*(*uint16)(unsafe.Add(c, uint32(e+h<<1))))
						if q&65503 != 76 {
							b = a
						} else {
							i = l1 + 3
							if uint32(d) <= uint32(i) {
								b = a
							} else {
								r = int32(*(*uint16)(unsafe.Add(c, uint32(e+i<<1))))
								if r&65503 != 69 {
									b = a
								} else {
									j = l1 + 4
									if uint32(d) <= uint32(j) {
										b = a
									} else {
										s = int32(*(*uint16)(unsafe.Add(c, uint32(e+j<<1))))
										if s&65503 != 67 {
											b = a
										} else {
											k = l1 + 5
											if uint32(d) <= uint32(k) {
												b = a
											} else {
												t = int32(*(*uint16)(unsafe.Add(c, uint32(e+k<<1))))
												b = base.B2i32(t&65503 == 84)
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn22064(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, e, j, k, l, n, o, p, q, r, s, t, u, f int32
	var v, w, x, y, z, A, B, d, C, D, g, E, F, G, H int32
	_ = j
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	b = Fn21879(m, 56)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 25386636
	j = 25349776
	k = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	l = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(l)
	n = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(n)
	o = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(o)
	p = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(p)
	q = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(q)
	r = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(r)
	s = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(s)
	t = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(t)
	u = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25349864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 25349904
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25365744
	f = int32(*(*uint16)(unsafe.Add(a, _consts[126])))
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(f)
	v = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(v)
	w = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(w)
	x = int32(uint32(f)>>3) - 65
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < y {
		goto e
	}
	m.StepsLeft = c - 1
	d = Fn21879(m, 44)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto c
	}
a:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	m.StepsLeft = c
	return 0
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = c - 1
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = c
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(D)
	g = 25366228
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25366088
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25366368
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	m.StepsLeft = c
	return d
}
func Fn22126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, C, q, D, l, g, E, F, r, s, t, u, n, G int32
	var H, I, J, v, d, K, h, i, L, w, e, N, f, j, O, o int32
	var p, x, k, y, P int32
	var z int64
	_ = I
	A = m.G0
	c = A - 48
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < B {
		goto e
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if q&17|base.B2i32(l1 == l2) == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b - 1
	Fn23001(m, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn23001(m, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if r&1 != 0 {
		goto i
	}
	s = r & 30
j:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(s)
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = z
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(t)
	u = c + 12
	if l < t {
		goto k
	}
	n = l >> 5
l:
	m.StepsLeft = b - 1
	G = Fn22111(m, u, n, l3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto m
	}
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = (K - v) >> 1
	if h < -1 {
		goto c
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if i&16 == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = i & 2
	if w != 0 {
		goto o
	}
	e = L
p:
	if h == -1 {
		goto q
	}
	if h < e {
		goto r
	}
	x = e
s:
	k = x
t:
	if k <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	y = i | -32
v:
	P = y & 65519
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(P)
c:
	goto b
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = base.I32_extend16_s(q)
	if l&2 != 0 {
		goto w
	}
	g = D
x:
	if g != 0 {
		goto h
	}
	goto g
w:
	g = l1 + 6
	goto x
i:
	s = 2
	goto j
k:
	n = F
	goto l
m:
	m.StepsLeft = b - 1
	I = Fn22127(m, l0, g, g+n<<1, u, l3)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto n
o:
	e = 29
	goto p
q:
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w != 0 {
		goto y
	}
	f = N
z:
	if e <= 0 {
		p = f
		goto d
	}
	j = f
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if O == 0 {
		p = j
		goto d
	}
	o = j + 2
	if uint32(o) < uint32(f+e<<1) {
		j = o
		goto A
	}
	p = o
d:
	k = (p - f) >> 1
	goto t
y:
	f = d + 6
	goto z
r:
	x = h
	goto s
u:
	y = i&31 | k<<5
	goto v
}
func Fn22137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, A, n, B, C, o, p, c, d, D, E, e, F, q, G int32
	var r, s, j, t, u, H, k, v, w, I, x, J, y, K, z, L int32
	var f, g, N, l, O, P, Q, h int32
	i = 1
	if l1 == l2 {
		h = i
		goto a
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if uint32(b) < uint32(A) {
		h = i
		goto a
	}
	if b&63488 != 55296 {
		goto d
	}
	if b&1024 != 0 {
		goto b
	}
	o = l1 + 2
	if o == l2 {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if p&64512 != 56320 {
		goto b
	}
	c = b<<10 + p - 56613888
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D <= c {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if F != 0 {
		goto f
	}
	q = 2040
g:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e+c>>14<<1+q))))
	r = int32(*(*int16)(unsafe.Add(a, uint32(e+int32(uint32(c)>>8)&62+G<<1))))
	s = r & 65535
	j = int32(uint32(c) >> 4)
	t = j & 31
	if 0 <= r {
		goto h
	}
	k = 1
	v = 2
	w = e + s&32767<<(uint(k)%32) + j&24<<(uint(k)%32) + int32(uint32(t)>>(uint(v)%32))&6
	I = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	x = j & 7 << (uint(k) % 32)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(w+x)+2)))
	y = I<<(uint(x+v)%32)&196608 | J
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = K
	g = y + c&15
c:
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(N+g<<1))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(l) < uint32(O) {
		h = i
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	h = base.B2i32(uint32(l) < uint32(P)) & base.B2i32(uint32(Q) <= uint32(l))
a:
	return h
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B+int32(uint32(b)>>5)&2046))))
	f = n
	g = C + b&63
	goto c
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(z)+12))
	f = z
	g = L - 1
	goto c
e:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = d
	g = E - 2
	goto c
f:
	q = 128
	goto g
h:
	u = 1
	H = int32(*(*uint16)(unsafe.Add(a, uint32(e+t<<(uint(u)%32)+s<<(uint(u)%32)))))
	y = H
	goto i
}
func Fn22143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, q, r, f, s, t, u, v, w, g, x, y, d, z, A int32
	var c, B, C, D, E, F, G, H, I, J, l, K, L, N, O, n int32
	var h, i, P, Q, R, j, o, S, T, U, V, W int32
	var k int64
	_, _, _ = K, N, S
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1114112 <= uint32(l2) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if q <= l2 {
		goto f
	}
	f = int32(uint32(l2) >> 4)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+52)))
	if s == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 2
	x = *(*int32)(unsafe.Add(a, uint32(w+f<<(uint(g)%32))))
	y = *(*int32)(unsafe.Add(a, uint32(v+x<<(uint(g)%32)+l2&15<<(uint(g)%32))))
	d = y
b:
	if base.B2i32(l1 == 0)|d&4194303 == 0 {
		goto h
	}
	if d&2097152 == 0 {
		goto i
	}
	n = l0 + 8
	h = d & 2097151
	i = 0
	if h < i {
		j = i
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if P <= h {
		j = i
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	j = R
d:
	o = j
j:
	m.StepsLeft = b - 1
	S = Fn22897(m, o, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(e+36)))
	d = p
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(e+44)))
	d = r
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t+f<<2)))
	d = u
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn22863(m, z, l2, l1|d, l3)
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
c:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	U = Fn22904(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23071(m, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
i:
	m.StepsLeft = b - 1
	c = Fn21879(m, 152)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25677396
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677256
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 52
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < E {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn22863(m, F, l2, G|d&-4194304|2097152, l3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23375(m, l0+8, c, l3)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < J {
		goto c
	}
	l = d & 2097151
	if l == 0 {
		o = c
		goto j
	}
	m.StepsLeft = b - 1
	K = Fn22897(m, c, l)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn22897(m, c, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return
}
func Fn22357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, p, g, h, i, q, r, f, e, c, s, j, t, k int32
	var u, v, l, w, x, y, z, A int32
	_, _, _ = n, x, z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25437988
	m.StepsLeft = b - 1
	n = Fn23012(m, l0+4, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25438436
	m.StepsLeft = b - 1
	d = Fn23012(m, l0+72, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(g)
	h = 25677624
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+140)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = h
	i = l0 + 136
	m.StepsLeft = b - 1
	Fn23001(m, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+76)))
	if f < 0 {
		goto d
	}
	e = f >> 5
e:
	if e == 0 {
		goto b
	}
	c = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if f&1 != 0 {
		goto f
	}
	if c&1 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c < 0 {
		goto g
	}
	j = c >> 5
h:
	if e != j {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if c&2 != 0 {
		goto i
	}
	k = t
j:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if v&2 != 0 {
		goto k
	}
	l = u
l:
	m.StepsLeft = b - 1
	w = Fn26270(m, l, k, e<<1)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	x = Fn23024(m, i, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	z = Fn23024(m, l0+200, d)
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
d:
	e = r
	goto e
f:
	if c&1 == 0 {
		goto c
	}
	goto b
g:
	j = s
	goto h
i:
	k = l3 + 6
	goto j
k:
	l = d + 6
	goto l
}
func Fn22399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, c, s, j, t, u, v, w, x, y, z, A, B, k, C int32
	var l, D, n, f, E, g, o, p, F, q, G, H, r, I, J, K int32
	var L, N, O, e, P, Q, h int32
	_, _ = A, P
	d = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d < s {
		h = d
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if j != -1 {
		goto d
	}
e:
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677624
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	if k&1 != 0 {
		goto f
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if l&1 != 0 {
		e = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = base.I32_extend16_s(k)
	if n < 0 {
		goto g
	}
	f = n >> 5
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = base.I32_extend16_s(l)
	if g < 0 {
		goto i
	}
	o = g >> 5
j:
	if f != o {
		e = d
		goto b
	}
	p = l0 + 76
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&2 != 0 {
		goto k
	}
	q = F
l:
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if H&2 != 0 {
		goto m
	}
	r = G
n:
	m.StepsLeft = b - 1
	I = Fn26270(m, r, q, f<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(I == 0) == 0 {
		e = d
		goto b
	}
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+56))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l2, J)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
b:
	m.StepsLeft = b - 1
	P = Fn23018(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = e
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return h
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+40))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != j {
		h = d
		goto c
	}
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&1 != 0 {
		goto o
	}
	e = d
	goto b
g:
	f = D
	goto h
i:
	o = E
	goto j
k:
	q = i + -58
	goto l
m:
	r = l0 + 82
	goto n
}
func Fn22484(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, s, d, i, j, A, B, C, D, c, t, k, l, E, F, G int32
	var H, e, f, u, n, g, v, o, I, J, K, L, p, q, N, O int32
	var P, Q, r, w, x, h, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == 0 {
		goto d
	}
	y = l1
e:
	m.StepsLeft = b
	return y
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	s = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = d - 1
	j = *(*int32)(unsafe.Add(a, uint32(s+i<<2)))
	if j != 0 {
		goto f
	}
	c = l1
g:
	if d < 2 {
		h = c
		goto b
	}
	if i&1 == 0 {
		e = c
		f = i
		goto c
	}
	t = 2
	k = d - t
	l = *(*int32)(unsafe.Add(a, uint32(s+k<<(uint(t)%32))))
	if l == 0 {
		e = c
		f = k
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l, c-1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
	f = k
c:
	if d == 2 {
		h = e
		goto b
	}
	u = 2
	n = e
	g = f<<(uint(u)%32) + l0 + 12
	v = f + u
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o != 0 {
		goto i
	}
	p = n
j:
	q = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if q != 0 {
		goto k
	}
	r = p
l:
	w = 2
	x = v - w
	if w < x {
		n = r
		g = g - 8
		v = x
		goto h
	}
	h = r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	y = h
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, j, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		c = C
		goto g
	}
a:
	m.StepsLeft = b
	return 0
i:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, o, n-1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = K
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, q, p-1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = P
	goto l
}
func Fn22804(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var c, s, i, j, k, l, n, d, e, o, f, t, p, g, u, q int32
	var h, r int32
	if l2 <= 0 {
		goto a
	}
	if l2&1 != 0 {
		goto c
	}
	k = l0
	l = l1
	n = l2
d:
	if l2 == 1 {
		goto a
	}
	d = k
	e = l
	o = n + 2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(f) <= 127 {
		goto f
	}
g:
	p = 0
h:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(g) <= 127 {
		goto i
	}
b:
	q = 0
j:
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(q)
	h = 2
	r = o - h
	if h < r {
		d = d + 4
		e = e + h
		o = r
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(c) <= 127 {
		goto k
	}
l:
	i = 0
m:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(i)
	j = 1
	k = l0 + 2
	l = l1 + j
	n = l2 - j
	goto d
k:
	s = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c)>>3)&8188)+uint32(_consts[129])))
	if int32(uint32(s)>>(uint(c)%32))&1 != 0 {
		i = c
		goto m
	}
	goto l
f:
	t = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[129])))
	if int32(uint32(t)>>(uint(f)%32))&1 != 0 {
		p = f
		goto h
	}
	goto g
i:
	u = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[129])))
	if int32(uint32(u)>>(uint(g)%32))&1 != 0 {
		q = g
		goto j
	}
	goto b
	goto b
}
func Fn22854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, p, e, f, q, j, g, k, l, r, s, t, u, v, c int32
	var w, x, y, z, n, A, B, C, o, D, h int32
	_ = B
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == p {
		goto e
	}
f:
	m.StepsLeft = b - 1
	c = Fn21879(m, 56)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(D+o<<2))) = c
	h = c
c:
	m.StepsLeft = b
	return h
e:
	if d == 8 {
		goto h
	}
	e = d << 1
i:
	if e <= 0 {
		h = i
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn21879(m, e<<2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		h = i
		goto c
	}
	if d <= 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < j {
		goto j
	}
	g = j
k:
	if g < e {
		goto l
	}
	k = e
m:
	l = k << 2
	if l == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, f, r, l)
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if s != 0 {
		goto n
	}
o:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto f
h:
	e = 32
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	g = d
	goto k
l:
	k = g
	goto m
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn21881(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto o
g:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 9
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(n)
	m.StepsLeft = b - 1
	B = Fn21875(m, c, y, x, l3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22895(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, o, h, i, j, d, e, p, q, r, s, k, t, l, u int32
	var v, f, w, n, x int32
	g = 1114113
	if g <= l1 {
		goto e
	}
	c = l1
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o < c {
		goto g
	}
h:
	m.StepsLeft = b
	return 1
e:
	c = g
	goto f
g:
	if l1 <= 24 {
		d = c + 25
		goto b
	}
	if uint32(l1) <= 2500 {
		d = c * 5
		goto b
	}
	h = 1114113
	i = c << 1
	if uint32(h) <= uint32(i) {
		goto i
	}
	j = i
j:
	d = j
b:
	m.StepsLeft = b - 1
	e = Fn21879(m, d<<2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = w << 2
	if n != 0 {
		goto l
	}
m:
	if l0+52 != f {
		goto n
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	goto h
i:
	j = h
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q|r != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k != 0 {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn23370(m, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(v)
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn21881(m, k)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto p
l:
	base.MemoryCopy(m, e, f, n)
	goto m
n:
	m.StepsLeft = b - 1
	Fn21881(m, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22962(m *base.Module, l0 int32, l1 int32) {
	j := m.StepsLeft
	a := m.M
	var U, b, k, V, n, o, W, p, z, c, A, B, C, f, D, X int32
	var i, h, Y, E, F, Z, q, r, aa, s, G, d, H, I, J, g int32
	var K, e, t, ab, u, L, v, l, ac, N, ad, O, P, Q, w, ae int32
	var R, x, S, af, T, y int32
	if l1&4 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = U
c:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if b != 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(X)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if E < 0 {
		goto h
	}
	F = E >> 5
i:
	if F <= i {
		e = -1
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if q < 0 {
		goto j
	}
	r = q >> 5
k:
	if uint32(r) <= uint32(i) {
		g = 65535
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if q&2 != 0 {
		goto l
	}
	s = aa
m:
	G = s + i<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if d&63488 != 55296 {
		g = d
		goto a
	}
	if d&1024 == 0 {
		goto n
	}
	if i <= 0 {
		g = d
		goto a
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(G-2))))
	if J&64512 != 55296 {
		g = d
		goto a
	}
	g = d + J<<10 - 56613888
a:
	K = g
o:
	e = K
e:
	t = 0
	if e < t {
		u = t
		goto f
	}
	if uint32(e) <= 255 {
		goto p
	}
	if 27 < uint32(e-8206) {
		u = t
		goto f
	}
	u = base.B2i32(uint32(e-8232) < 4294967272)
f:
	L = u
q:
	if L == 0 {
		goto d
	}
	if uint32(e) < 65536 {
		goto r
	}
	v = 2
s:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != 0 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+4))
	R = ae + v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = R
	x = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(S)+4)))
	if T < x {
		goto u
	}
	y = T >> 5
v:
	if R <= y {
		b = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = y
	b = x
	goto c
d:
	m.StepsLeft = j
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if n < 0 {
		goto w
	}
	o = n >> 5
x:
	if uint32(o) <= uint32(k) {
		f = 65535
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n&2 != 0 {
		goto y
	}
	p = W
z:
	z = p + k<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if c&63488 != 55296 {
		f = c
		goto b
	}
	if c&1024 == 0 {
		goto A
	}
	if k <= 0 {
		f = c
		goto b
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(z-2))))
	if C&64512 != 55296 {
		f = c
		goto b
	}
	f = c + C<<10 - 56613888
b:
	D = f
B:
	e = D
	goto e
w:
	o = V
	goto x
y:
	p = b + 6
	goto z
A:
	A = k + 1
	if A == o {
		f = c
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(p+A<<1))))
	if B&64512 != 56320 {
		f = c
		goto b
	}
	D = c<<10 + B - 56613888
	goto B
h:
	F = Y
	goto i
j:
	r = Z
	goto k
l:
	s = h + 6
	goto m
n:
	H = i + 1
	if H == r {
		g = d
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(s+H<<1))))
	if I&64512 != 56320 {
		g = d
		goto a
	}
	K = d<<10 + I - 56613888
	goto o
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[130]))))
	L = int32(uint32(ab)>>2) & 1
	goto q
r:
	v = 1
	goto s
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = ac + v
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = N
	ad = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if O < 0 {
		goto C
	}
	P = O >> 5
D:
	if N != P {
		b = l
		goto c
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	b = Q
	goto c
C:
	P = ad
	goto D
u:
	y = af
	goto v
}
func Fn23072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, p, A, i, d, q, r, j, s, t, u, e, f, B, v int32
	var w, k, l, g, x, n, y, C, o, h int32
	z = m.G0
	c = z - 16
	m.G0 = c
	p = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if p&1 != 0 {
		h = 255
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = base.I32_extend16_s(p)
	if i < 0 {
		goto c
	}
	d = i >> 5
d:
	if l1 < d {
		goto e
	}
	q = d
f:
	r = 0
	if r <= l1 {
		goto g
	}
	j = r
h:
	s = d - j
	if l2 < s {
		goto i
	}
	t = s
j:
	u = 0
	if u <= l2 {
		goto k
	}
	e = u
l:
	if l3 != 0 {
		goto m
	}
	f = 0
n:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if i&2 != 0 {
		goto o
	}
	v = B
p:
	w = j<<1 + v
	if l3 != 0 {
		goto q
	}
	k = 0
r:
	l = l3 + k<<1
	if w != l {
		goto s
	}
	if f < 0 {
		goto t
	}
	o = f
u:
	if e == o {
		goto b
	}
	h = int32(uint32(e-o)>>24) | 1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return base.I32_extend8_s(h)
c:
	d = A
	goto d
e:
	q = l1
	goto f
g:
	j = q
	goto h
i:
	t = l2
	goto j
k:
	e = t
	goto l
m:
	f = l5
	goto n
b:
	h = 0
	goto a
o:
	v = l0 + 6
	goto p
q:
	k = l4
	goto r
s:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	m.StepsLeft = a - 1
	x = Fn23247(m, w, e, l, f, 65536, g, g, c+12)
	b = m.M
	a = m.StepsLeft
	if x == g {
		goto b
	}
	h = int32(uint32(x)>>24) | 1
	goto a
t:
	n = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = n + 2
	C = int32(*(*uint16)(unsafe.Add(b, uint32(l+k<<1+n))))
	if C != 0 {
		n = y
		goto v
	}
	o = (y - 2) >> 1
	goto u
}
func Fn23296(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, o, p, q, r, s, d, g, c, h, t, u, v, w, x int32
	var y, z, A, B, i, C, D, E, F, G, e, j, k int32
	var H, l int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if f == n {
		goto b
	}
	d = f
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(g+d<<1))))
	if c&64512 != 55296 {
		goto d
	}
	h = d + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if h < t {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int64, int32) int32)(m, l0, l, 1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	i = 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int64, int32) int32)(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G - 1
	if E == 0 {
		k = -1
		goto h
	}
	e = i
i:
	if e&64512 == 56320 {
		goto j
	}
	j = c
k:
	k = j
h:
	m.StepsLeft = b
	return k
b:
	H = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int64, int32) int32)(m, l0, H, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = s
	goto c
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b
	return c
e:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(g+h<<1))))
	e = u
	goto i
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z+A<<1))))
	i = B
	goto g
j:
	j = c<<10 + e - 56613888
	goto k
}
func Fn23384(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, c, e, t, u, v, w, h, j, i, x, y, k, l, n int32
	var f, z, o, A, p, B, C, D, q, r, E, d int32
	g = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e != t {
		d = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u != 0 {
		goto b
	}
	if e <= 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = v
	j = e
	i = w
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != y {
		d = g
		goto a
	}
	k = 4
	l = j - 1
	if l != 0 {
		h = h + k
		j = l
		i = i + k
		goto d
	}
	d = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
e:
	n = 0
	f = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = z + f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(A+f)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	if C == 0 {
		goto h
	}
	q = 1
	r = n + q
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r < E {
		n = r
		f = f + 4
		goto f
	}
	d = q
	goto a
b:
	if e <= 0 {
		d = 1
		goto a
	}
	goto e
c:
	d = 1
	goto a
h:
	d = 0
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn23446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, c, o, p, q, r, s, t, u, v, e, w, x, y, z int32
	var A, h, B, C, D, E, f, F, G, H, I, J, i, j, k, g int32
	var K, L, l float64
	d = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		g = d
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if s == 0 {
		goto e
	}
	h = d
f:
	K = *(*float64)(unsafe.Add(a, uint32(l0)+232))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if B == 0 {
		goto g
	}
	i = h
h:
	L = *(*float64)(unsafe.Add(a, uint32(l1)+232))
	j = i
	l = L
i:
	if base.F64_eq(K, l) != 0 {
		k = j
		goto c
	}
	g = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
c:
	g = base.B2i32(k <= 0)
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+124))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < e {
		k = e
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if w == 0 {
		goto j
	}
k:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(y)
l:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(z)
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(A)
	h = e
	goto f
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if x != 0 {
		goto l
	}
	goto k
g:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+124))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < f {
		j = f
		l = float64(0)
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+240)))
	if F == 0 {
		goto m
	}
d:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(H)
n:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(I)
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(J)
	i = f
	goto h
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if G != 0 {
		goto n
	}
	goto d
	goto d
}
func Fn23502(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, g, e, w, x, d, y, h, z, f, j, k, l, A int32
	var n, o, B, C, D, E, F, G, p, H, q, I, r, s, J, K int32
	var L, N, O, i, P, Q, R, S, T, U, t int32
	_, _, _, _, _, _ = B, D, J, L, Q, T
	u = m.G0
	c = u - 144
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v <= 0 {
		goto c
	}
d:
	m.G0 = c + 144
	m.StepsLeft = b
	return
c:
	g = -72
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = c + 80
	w = 64
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	x = 34
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677624
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 57555558
	d = c + 16
	y = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677624
	h = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if h == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	f = Fn23267(m, h)
	a = m.M
	b = m.StepsLeft
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if f <= 1023 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	k = j | -32
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f + 1
i:
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if n < l {
		goto j
	}
	o = n >> 5
k:
	m.StepsLeft = b - 1
	B = Fn23056(m, e, d, l, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn23018(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	m.StepsLeft = b - 1
	p = Fn23010(m, d, G, -1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if r < q {
		goto l
	}
	s = r >> 5
m:
	m.StepsLeft = b - 1
	J = Fn23056(m, e, p, q, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn23018(m, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	i = Fn21879(m, 64)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
b:
	m.StepsLeft = b - 1
	Fn22785(m, O, i, l0, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn23018(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = g + 4
	if t != 0 {
		g = t
		goto e
	}
	goto d
f:
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(z)
	goto i
g:
	k = j&31 | f<<5
	goto h
j:
	o = A
	goto k
a:
	m.StepsLeft = b
	return
l:
	s = I
	goto m
n:
	m.StepsLeft = b - 1
	Q = Fn23012(m, i, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, n, o, d, p, q, r, s, t int32
	var u, v, w, x, y int32
	var z, e float64
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+228))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, c, l0, l4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < j {
		goto a
	}
	z = *(*float64)(unsafe.Add(b, _consts[132]))
	e = base.F64_add(base.F64_mul(z, base.F64_add(base.F64_convert_i32_s(l3), float64(-0.5))), base.F64_convert_i32_s(l1))
	if base.F64_lt(e, float64(-2.147483648e+09))|base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	l = Fn23529(m, k, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(e)), 1, l4)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < o {
		goto a
	}
	d = l + l2 + 2440587
	if 30 <= l2 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn23453(m, l0, 20, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	goto a
d:
	m.StepsLeft = a - 1
	Fn23453(m, l0, 20, d-1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn23452(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < r {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+88))
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l0, 5, l4)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u < l2 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < w {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23453(m, l0, 20, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn23587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, F, c, G, H, d, I, v, J, K, f, e, w, L, x, g int32
	var N, o, p, O, q, y, P, Q, r, z, R, S, s, A, T, U int32
	var h, i, j, B, k, V, C, l, W, D, t, E, n, X, Y int32
	var Z int64
	u = 0
	F = m.G0
	c = F - 32
	m.G0 = c
	G = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(G)
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57572404
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57559232
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < H {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if I == 0 {
		goto a
	}
	v = 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if J == 0 {
		p = v
		goto b
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if K == 0 {
		p = v
		goto b
	}
	f = d
	e = 3
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e < 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	x = e - 1
	g = L
g:
	if uint32(g) <= 127 {
		goto h
	}
i:
	o = 0
c:
	if o != 0 {
		goto j
	}
	p = 26
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 377962889304
k:
	h = c + 28
	i = l0 + 12
	j = h
	B = 6
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(k) <= 127 {
		goto m
	}
n:
	C = 0
o:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(C)
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i+2))))
	if uint32(l) <= 127 {
		goto p
	}
q:
	D = 0
r:
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(D)
	t = 2
	E = B - t
	if t < E {
		i = i + 4
		j = j + t
		B = E
		goto l
	}
	n = c + 20
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	if h == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	X = Fn26283(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = X
t:
	Z = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z
	m.StepsLeft = b - 1
	Fn24092(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto u
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return l0
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if uint32((q-97)&65535) < 26 {
		goto v
	}
	y = q
w:
	P = y & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+2)))
	if uint32((r-97)&65535) < 26 {
		goto x
	}
	z = r
y:
	R = z & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(S)+4)))
	if uint32((s-97)&65535) < 26 {
		goto z
	}
	A = s
A:
	T = A & 65535
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(U)
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(T)
	goto k
e:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if w != 0 {
		x = e
		g = w
		goto g
	}
	o = 1
	goto c
f:
	o = 1
	goto c
h:
	N = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[129])))
	if int32(uint32(N)>>(uint(g)%32))&1 != 0 {
		f = f + 2
		e = x
		goto d
	}
	goto i
v:
	y = q - 32
	goto w
x:
	z = r - 32
	goto y
z:
	A = s - 32
	goto A
m:
	V = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[129])))
	if int32(uint32(V)>>(uint(k)%32))&1 != 0 {
		C = k
		goto o
	}
	goto n
p:
	W = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[129])))
	if int32(uint32(W)>>(uint(l)%32))&1 != 0 {
		D = l
		goto r
	}
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	goto t
u:
	m.StepsLeft = b
	return 0
}
func Fn23774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, f, u, g, i, c, h, d, j, k, v, l, n, w, x, o int32
	var y, p, q, z, A, r, s, B, C, e int32
	_, _, _ = w, z, B
	t = m.G0
	f = t - 16
	m.G0 = f
	u = *(*int32)(unsafe.Add(b, uint32(l6)))
	if base.B2i32(l1 < 2)|base.B2i32(0 < u) != 0 {
		goto c
	}
	g = 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = 1
	c = g + i
	h = int32(*(*uint16)(unsafe.Add(b, uint32(l0+g<<(uint(i)%32)))))
	if uint32(h) <= 255 {
		goto f
	}
	r = l0 + c<<1
	s = h - 256
	m.StepsLeft = a - 1
	B = Fn22999(m, l3, r, 0, s)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = r
	e = s + c
b:
	if e < l1 {
		g = e
		goto e
	}
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return
g:
	*(*int32)(unsafe.Add(b, uint32(l6))) = 1
	goto c
d:
	goto g
f:
	d = *(*int32)(unsafe.Add(b, uint32(l2+h<<2)))
	if d == 0 {
		goto d
	}
	if l3 == d {
		goto h
	}
	o = 0
	y = *(*int32)(unsafe.Add(b, uint32(d)+8))
	p = int32(*(*int16)(unsafe.Add(b, uint32(d)+4)))
	if p < o {
		goto i
	}
	q = p >> 5
j:
	m.StepsLeft = a - 1
	z = Fn23056(m, l3, d, o, q)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = c
	goto b
h:
	if l5 != 0 {
		goto d
	}
	j = 2
	if c == j {
		e = j
		goto b
	}
	k = 0
	v = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	l = int32(*(*int16)(unsafe.Add(b, uint32(l4)+4)))
	if l < k {
		goto k
	}
	n = l >> 5
l:
	m.StepsLeft = a - 1
	w = Fn23056(m, l3, l4, k, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = c
	goto b
k:
	n = v
	goto l
a:
	m.StepsLeft = a
	return
i:
	q = y
	goto j
}
func Fn23836(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, l, n, o, d, i, j, c, p, q, r, s, f, t, u int32
	var v, g, w, x, h, y, z, A int32
	_ = q
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch k - 3 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 3:
		goto f
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if i != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn23071(m, d-8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
j:
	j = 96
	c = i*j + d - j
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57564812
	m.StepsLeft = b - 1
	Fn23836(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn23018(m, c+28)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != d {
		c = c - 96
		goto l
	}
	goto k
g:
	m.StepsLeft = b - 1
	Fn21831(m, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23071(m, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23868(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var o, p, q, h, d, i, f, j, r, g, s, e, a, k, t, l int32
	var n, c int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if q != 0 {
		goto b
	}
	h = l0 + 4
c:
	d = o<<1 + h
	i = 1
	f = l1 - i
	j = int32(*(*uint16)(unsafe.Add(b, uint32(d+f<<(uint(i)%32)))))
	if base.B2i32(j&-1024 != 56320)|base.B2i32(l1 < 2) != 0 {
		goto d
	}
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d+l1<<1-4))))
	if r&64512 == 55296 {
		goto e
	}
	g = f
f:
	s = int32(*(*uint16)(unsafe.Add(b, uint32(d+g<<1))))
	e = g
	a = s
g:
	if a&63488 != 55296 {
		c = a
		goto a
	}
	if a&1024 == 0 {
		goto h
	}
	if e <= 0 {
		c = a
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(b, uint32(d+e<<1-2))))
	if n&64512 != 55296 {
		c = a
		goto a
	}
	c = a + n<<10 - 56613888
a:
	return c
b:
	h = p
	goto c
d:
	e = f
	a = j
	goto g
e:
	g = l1 - 2
	goto f
h:
	k = e + 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if k == t {
		c = a
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(b, uint32(d+k<<1))))
	if l&64512 != 56320 {
		c = a
		goto a
	}
	return a<<10 + l - 56613888
}
func Fn23904(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, o, d, f, p, j, q, k, r, s, t, u, v, w int32
	var l, x, e, g, y, z, A, n int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(l1 == h)|base.B2i32(h < i) != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto f
	}
	if c&3 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	if e != 0 {
		goto k
	}
	n = -1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l < x {
		goto b
	}
	e = l
	goto c
e:
	if l1 == 0 {
		goto b
	}
	goto h
d:
	if i <= 0 {
		e = l1
		goto c
	}
	goto e
m:
	d = o + 12
	f = 2
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f+1 < c {
		goto o
	}
	j = 0
p:
	q = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if q < j {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto e
g:
	if c < 3 {
		e = l1
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	goto m
o:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	j = p
	goto p
q:
	k = f + 4
	if c <= k {
		goto d
	}
	d = d + 16
	f = k
	goto n
a:
	m.StepsLeft = b
	return
i:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
k:
	n = 0
	goto l
}
func Fn24254(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, q, r, j, s, g, t, d, h, k, c, e, u, v, w int32
	var l, f, x, y, n, o, z, A, B, C, D, E, F, G, H int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, i, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = g + t
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h < d {
		goto c
	}
	n = h
	o = j
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = d
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, o+(n-d), s, g)
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+48))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+60))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l1, B+D-1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	k = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = k << 1
	if c <= d {
		k = c
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn21879(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn21881(m, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = e
	n = c
	o = e
	goto d
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn21881(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	base.MemoryCopy(m, e+(c-f), l+(x-f), f)
	goto h
}
func Fn24628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q int64
	var c, r, s, d, t, u, v, e, w, x, f, y, z, g, A, B int32
	var h, C, D, i, E, F, j, G, H, k, I, J, l, K, L, n int32
	var N, O, o, P, Q, p, R int32
	_, _, _, _, _, _, _, _, _, _, _, _ = r, t, w, y, A, C, E, G, I, K, N, P
	q = *(*int64)(unsafe.Add(b, uint32(l1)+4))
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = q
	c = 12
	m.StepsLeft = a - 1
	r = Fn23026(m, l0+c, l1+c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 76
	m.StepsLeft = a - 1
	t = Fn23026(m, l0+d, l1+d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+140)))
	*(*uint8)(unsafe.Add(b, uint32(l0)+140)) = uint8(v)
	e = 144
	m.StepsLeft = a - 1
	w = Fn23026(m, l0+e, l1+e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 208
	m.StepsLeft = a - 1
	y = Fn23026(m, l0+f, l1+f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 272
	m.StepsLeft = a - 1
	A = Fn23026(m, l0+g, l1+g)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 336
	m.StepsLeft = a - 1
	C = Fn23026(m, l0+h, l1+h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 400
	m.StepsLeft = a - 1
	E = Fn23026(m, l0+i, l1+i)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 464
	m.StepsLeft = a - 1
	G = Fn23026(m, l0+j, l1+j)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 528
	m.StepsLeft = a - 1
	I = Fn23026(m, l0+k, l1+k)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 592
	m.StepsLeft = a - 1
	K = Fn23026(m, l0+l, l1+l)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 656
	m.StepsLeft = a - 1
	N = Fn23026(m, l0+n, l1+n)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 720
	m.StepsLeft = a - 1
	P = Fn23026(m, l0+o, l1+o)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = 784
	m.StepsLeft = a - 1
	Fn21866(m, l0+p, l1+p)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		m.StepsLeft = a
		return l0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn24630(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n int64
	var e, o, p, f, q, r, g, s, t, u, v, h, w, x, y, z int32
	var c, i, j, d, A, B, C, D int32
	_, _ = o, q
	k = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = k
	e = 12
	m.StepsLeft = b - 1
	o = Fn23026(m, l0+e, l1+e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 76
	m.StepsLeft = b - 1
	q = Fn23026(m, l0+f, l1+f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+148))
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+140))
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if g != 0 {
		goto c
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+156)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if h != 0 {
		goto e
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if c != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+164)) = 0
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	s = Fn22904(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23071(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn22904(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23071(m, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	i = c - 4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto i
	}
b:
	m.StepsLeft = b - 1
	Fn23071(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	d = j<<6 + c + -64
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	A = Fn23018(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != A {
		d = d + -64
		goto j
	}
	goto b
	goto b
}
func Fn24713(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, i, b, j, k, l, n, o, p, q, r, f, s, t, u, v int32
	var g, d, w int32
	var x, h int64
	var y float64
	m.StepsLeft = c - 1
	e = Fn21879(m, 160)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return e
a:
	m.StepsLeft = c
	return 0
b:
	m.StepsLeft = c - 1
	b = Fn24703(m, e, l0)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 57589096
	if l0 != b {
		goto d
	}
e:
	goto c
d:
	x = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	k = *(*int32)(unsafe.Add(a, uint32(l0)+70))
	*(*int32)(unsafe.Add(a, uint32(b)+70)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(o)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+88)))
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if f != 0 {
		goto f
	}
	g = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(d)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(d)
	y = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = y
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+48))
	m.StepsLeft = c - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
	goto g
}
func Fn24749(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, g, s, h, t, i, u, v, e, j, k, l, n, w, x int32
	var y, c, z, A, f, o, B, p, C, q, D, E, F int32
	_ = E
	r = m.G0
	d = r + -64
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if g == s {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	e = v
c:
	if e != 0 {
		goto d
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = k
	l = k
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = l
	n = l0 + l1<<2 + 80
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if w != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(n))) = l2
h:
	m.G0 = d - -64
	m.StepsLeft = b
	return
b:
	h = g + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = h
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	i = Fn21880(m, t, h<<2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = i
		e = i
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(e+j<<2))) = l2
	l = j + 1
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	y = *(*int32)(unsafe.Add(a, uint32(x)+576))
	m.StepsLeft = b - 1
	c = Fn23012(m, d, y+4)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if f < 0 {
		goto i
	}
	o = f >> 5
j:
	if o != 0 {
		goto k
	}
	q = 65535
l:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+14)))
	m.StepsLeft = b - 1
	E = Fn23018(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if D != q&65535 {
		goto h
	}
	goto g
i:
	o = A
	goto j
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f&2 != 0 {
		goto m
	}
	p = B
n:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	q = C
	goto l
m:
	p = c + 6
	goto n
}
func Fn24939(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, O, r, s, c, t, i, u, e, j, k, b, v, w, x int32
	var P, y, l, d, z, Q, g, A, B, C, D, R, E, F, S, G int32
	var H, n, I, o, h, f, J, K, L, T, N int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s <= 0 {
		goto f
	}
	c = l0 + 8
	t = s - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(i+t))))
	e = u & 255
	if u < 0 {
		goto g
	}
	f = e
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < J {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1 < K {
		goto j
	}
	L = K + base.B2i32(65535 < f)
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
j:
	if 65536 <= f {
		goto l
	}
	N = f
m:
	return N
e:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O - 4
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q < r {
		goto n
	}
o:
	return (int32(uint32(p)>>10) + 55232) & 65535
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r - 1
	goto o
f:
	return -1
g:
	if e&192 != 128 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j <= 0 {
		goto a
	}
	k = j - 1
	b = int32(*(*uint8)(unsafe.Add(a, uint32(i+k))))
	if uint32((b+62)&255) <= 50 {
		goto p
	}
	if base.B2i32(k <= 0)|base.B2i32(-65 < base.I32_extend8_s(b)) != 0 {
		goto a
	}
	y = e & 63
	l = j - 2
	d = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	if uint32((d+32)&255) <= 20 {
		goto q
	}
	if base.B2i32(l <= 0)|base.B2i32(-65 < base.I32_extend8_s(d)) != 0 {
		goto a
	}
	E = j - 3
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i+E))))
	if 4 < uint32((F+16)&255) {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4))+uint32(_consts[133]))))
	G = F & 7
	if int32(uint32(S)>>(uint(G)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	H = d<<12&258048 | G<<18
	n = H | (b<<6&4032 | y)
	I = 65534
	if base.B2i32(uint32(n) < 64976)|1|(base.B2i32(n&I != I)|base.B2i32(1114111 < uint32(H)))&base.B2i32(65008 <= uint32(n)) != 0 {
		o = n
		goto c
	}
	h = 1114111
b:
	f = h
	goto h
d:
	h = 65533
	goto b
c:
	h = o
	goto b
r:
	o = 65533
	goto c
a:
	goto r
p:
	if uint32(b) <= 223 {
		goto s
	}
	if uint32(b) <= 239 {
		goto t
	}
	w = b & 7
	x = int32(uint32(e)>>4)&11 + 25698137
u:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if int32(uint32(P)>>(uint(w)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	h = e&63 | b<<6 - 12288
	goto b
t:
	v = 5
	w = int32(uint32(e)>>(uint(v)%32)) & v
	x = b&15 + 8994418
	goto u
q:
	if uint32(d) <= 239 {
		goto v
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>4))+uint32(_consts[133]))))
	if int32(uint32(R)>>(uint(d&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	goto d
v:
	z = d & 15
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[134]))))
	if int32(uint32(Q)>>(uint(int32(uint32(b)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	g = b<<6&4032 | z<<12 | y
	if base.B2i32(uint32(g) < 64976)|1 != 0 {
		o = g
		goto c
	}
	A = 65535
	B = 65534
	if g&B == B {
		goto w
	}
	C = g
x:
	if uint32(g) < 65008 {
		goto y
	}
	D = C
z:
	h = D
	goto b
w:
	C = A
	goto x
y:
	D = A
	goto z
i:
	L = J - 1
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T + 4
	N = f&1023 | 56320
	goto m
}
func Fn24953(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, e, d int64
	var k, g, l, n, i, b, o, p, f, q, r, s, j int32
	_, _ = l, r
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = h
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57597808
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 25677624
	g = 0
	m.StepsLeft = c - 1
	l = Fn21985(m, l0+88, 9104265, g, g, g)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = i
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+304)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+296)) = e
	if l1 == i {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = p
d:
	if f != 0 {
		goto e
	}
b:
	m.StepsLeft = c - 1
	r = Fn23050(m, l0+24)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		j = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+324)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+292)) = j
		m.StepsLeft = c
		return l0
	}
a:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	b = Fn21879(m, 824)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	f = b
	goto d
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 35253091565568
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 57597744
	goto g
e:
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q + 1
	goto b
	goto b
}
func Fn25133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	c := m.M
	var l, n float64
	var o, j, e, p, k, f, g, u, b, v, d, q, h, r, s, i int32
	var t, a int32
	l = *(*float64)(unsafe.Add(c, uint32(l0)))
	if l1 != 0 {
		o = *(*int32)(unsafe.Add(c, uint32(l0)+8))
		j = *(*int32)(unsafe.Add(c, uint32(o)+72))
		e = 0
		p = *(*int32)(unsafe.Add(c, uint32(l0)+12))
		k = *(*int32)(unsafe.Add(c, uint32(p)+72))
		f = base.B2i32(j == e) & base.B2i32(k != e)
		g = base.B2i32(k == e) & base.B2i32(j != e)
		u = *(*int32)(unsafe.Add(c, uint32(p)+68))
		b = k + u
		v = *(*int32)(unsafe.Add(c, uint32(o)+68))
		d = v + j
		if d <= b {
			q = 3
			h = l2 & q
			if base.B2i32(h == 1)&g|base.B2i32(h == q)&f != 0 {
				a = d
			} else {
				if f&base.B2i32(h == 1) != 0 {
					a = b
				} else {
					if g&base.B2i32(h == 3) != 0 {
						a = b
					} else {
						r = 12
						if l2&r == r {
							s = d
						} else {
							s = b
						}
						a = s
					}
				}
			}
		} else {
			i = l3 & 3
			if g&base.B2i32(i == 1) != 0 {
				a = b
			} else {
				if f&base.B2i32(i == 3) != 0 {
					a = b
				} else {
					if base.B2i32(i == 1)&f|base.B2i32(i == 3)&g != 0 {
						a = d
					} else {
						if l3&12 == 4 {
							t = d
						} else {
							t = b
						}
						a = t
					}
				}
			}
		}
		n = base.F64_add(l, base.F64_convert_i32_s(a))
	} else {
		n = l
	}
	return n
}
func Fn25221(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, d, f, o, h, j, p, q, r, k, s, l, t, u, v int32
	var w, x, y, z, c, A, B, i, C, D, E, F, G, g int32
	e = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f)+324))
	if o == 2 {
		goto c
	}
	h = f + 324
	j = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if p == j {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s != 1 {
		l = j
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
e:
	m.StepsLeft = b - 1
	c = Fn21879(m, 88)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if c == 0 {
		g = e
		goto a
	}
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(B)
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 57596176
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25677624
	m.StepsLeft = b - 1
	Fn24846(m, c, l1, d+12)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D <= 0 {
		goto i
	}
	m.StepsLeft = b - 1
	E = Fn24841(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn23071(m, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	g = e
	goto a
c:
	y = *(*int32)(unsafe.Add(a, uint32(f)+328))
	if 0 < y {
		g = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < z {
		g = e
		goto a
	}
	goto e
j:
	if l == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	u = Fn24847(m, t, d+12)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = u
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x <= 0 {
		goto e
	}
	g = e
	goto a
f:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[135])) = uint8(q)
	goto g
d:
	goto j
h:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	l = k
	goto d
b:
	m.StepsLeft = b
	return 0
i:
	g = c
	goto a
}
func Fn25261(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, c, j, k, l, g, n, o, p, q, r, s, d, t, h int32
	var u, v, w, x, y, z, A, B, e int32
	_, _ = q, v
	f = 0
	i = m.G0
	c = i - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	m.StepsLeft = b - 1
	j = Fn23404(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < l {
		e = f
		goto b
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 57605360
	m.StepsLeft = b - 1
	n = Fn21986(m, c+20, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23438(m, j, c+8, 0, c+4, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 57605360
	m.StepsLeft = b - 1
	q = Fn21981(m, n)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < s {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn21879(m, 968)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23400(m, h)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	e = 0
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+160)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(d))) = 57604108
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 25677624
	m.StepsLeft = b - 1
	v = Fn21983(m, d+308)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+516)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(d)+512)) = 25677624
	m.StepsLeft = b - 1
	Fn25262(m, d, h+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn23400(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = d
	goto b
}
func Fn25267(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, r, c, s, t, u, v, w, x, y, z, A, g, d, h int32
	var i, B, e, j, C, D, E, f, k, F, G, H, l, I, n, J int32
	var o, K int32
	_, _, _, _ = q, v, x, z
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57605044
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(p)+20)) = 16487
	m.StepsLeft = a - 1
	q = Fn23018(m, l0+376)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+372))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	v = Fn23018(m, l0+308)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn23018(m, l0+244)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn23369(m, l0+220)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if 0 < g {
		goto e
	}
f:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+184)))
	if F != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	if l != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if n != 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if o != 0 {
		goto m
	}
b:
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return 0
c:
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+4))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
e:
	d = 0
	h = g
	i = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+176))
	e = *(*int32)(unsafe.Add(b, uint32(B+d)))
	if e != 0 {
		goto o
	}
	f = h
p:
	k = i + 1
	if k < f {
		d = d + 4
		h = f
		i = k
		goto n
	}
	goto f
o:
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	if j != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	Fn23071(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	f = E
	goto p
q:
	m.StepsLeft = a - 1
	Fn22778(m, j)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto r
g:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+176))
	m.StepsLeft = a - 1
	Fn21881(m, G)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn22778(m, l)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = a - 1
	Fn22778(m, n)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = a - 1
	Fn22778(m, o)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25461(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, w, c, g, x, f, y, h, k, l, z, n, o, p, d, A int32
	var B, i, C, D, q, E, F, G, H, I, J, r, K, L, N, j int32
	var s, O, t, u, v, P, Q int32
	var R int64
	_, _ = K, P
	e = 0
	w = m.G0
	c = w - 96
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25677624
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if f != 0 {
		goto b
	}
	o = e
	p = e
c:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = o
	R = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	d = c + 24
	m.StepsLeft = b - 1
	Fn23057(m, d, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 38
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(B)
	i = c + 88
	m.StepsLeft = b - 1
	C = Fn22999(m, d, i, 0, 1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	E = Fn22999(m, C, q, 0, -1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 35
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(G)
	m.StepsLeft = b - 1
	H = Fn22999(m, E, i, 0, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if J != 0 {
		goto d
	}
	r = 83
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(r)
	m.StepsLeft = b - 1
	K = Fn22999(m, H, i, 0, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if j&2 != 0 {
		goto f
	}
	s = N
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j < 0 {
		goto h
	}
	t = j >> 5
i:
	m.StepsLeft = b - 1
	u = Fn23283(m, s, t)
	a = m.M
	b = m.StepsLeft
	if uint32(u) <= 1 {
		goto j
	}
	v = u
k:
	m.StepsLeft = b - 1
	P = Fn23018(m, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.G0 = c + 96
	m.StepsLeft = b
	return v
b:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if y != 0 {
		goto l
	}
	n = e
m:
	o = f
	p = n
	goto c
l:
	h = f + 2
	k = e
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = k + 1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if z != 0 {
		h = h + 2
		k = l
		goto n
	}
	n = l
	goto m
a:
	m.StepsLeft = b
	return 0
d:
	r = 76
	goto e
f:
	s = c + 30
	goto g
h:
	t = O
	goto i
j:
	v = 1
	goto k
}
func Fn25682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, v, h, w, x, y, z, A, i, B, j, C, D int32
	var E, F, G, H, I, f, n, J, g, d, K, o, e, L, k, N int32
	var l, O, p, q, P, Q, R, r int32
	_, _, _, _ = z, F, H, Q
	s = m.G0
	c = s - 144
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t <= 0 {
		goto d
	}
	r = -1
e:
	m.G0 = c + 144
	m.StepsLeft = b
	return r
d:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25677624
	if l1|l2 != 0 {
		goto f
	}
g:
	if l0 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn26041(m, l0, 57585032, 57561824, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	i = Fn26041(m, l0, 57585032, 57601984, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = c + 16
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+148))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, j, i)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn23026(m, c+80, j)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn23018(m, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	f = c + 80
	n = c + 12
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if g < 0 {
		goto i
	}
	d = g >> 5
j:
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K <= 0 {
		goto k
	}
	p = d
l:
	q = p
m:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	m.StepsLeft = b - 1
	Q = Fn23018(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = q
	goto e
f:
	m.StepsLeft = b - 1
	Fn23051(m, c+80, l1, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+272))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, h, c+80)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	d = J
	goto j
k:
	o = 0
	if g&1|base.B2i32(l2 < o) == o {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	q = d
	goto m
p:
	if base.B2i32(l2 < d)|base.B2i32(d <= 0) != 0 {
		l = e
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if g&2 != 0 {
		goto q
	}
	k = L
r:
	if k == e {
		l = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn23277(m, e, k, d)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	l = N
c:
	m.StepsLeft = b - 1
	O = Fn23281(m, l, l2, d, l3)
	a = m.M
	b = m.StepsLeft
	p = O
	goto l
n:
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if e|base.B2i32(l2 == 0) != 0 {
		goto p
	}
	goto o
q:
	k = c + 86
	goto r
}
func Fn25730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, f, D, r, h, E, F, G, H, I, e, l, J, K int32
	var s, L, N, O, P, Q, R, t, n, i, j, S, o, p, T, q int32
	var u, d, v, w, x, g, k, y, z, U, V, W, X, A, Y, Z int32
	var aa, ab, ac, ad, ae, af int32
	_, _, _, _ = O, aa, ac, ae
	B = m.G0
	c = B - 128
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if C <= 0 {
		goto f
	}
g:
	l = 0
d:
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J <= 0 {
		goto h
	}
i:
	m.G0 = c + 128
	m.StepsLeft = b
	return l2
f:
	if l0 == 0 {
		goto j
	}
	f = 3
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D != 944111087 {
		e = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		l = l0
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if h == 0 {
		e = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E != 944111087 {
		e = f
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if F != 2 {
		e = f
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if G != 0 {
		e = f
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if H != 0 {
		e = f
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if I == 0 {
		l = l0
		goto d
	}
	e = f
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	goto g
j:
	e = 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25677624
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(K)
	s = *(*int32)(unsafe.Add(a, _consts[136]))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, l1, c - -64, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677624
	R = *(*int32)(unsafe.Add(a, uint32(c)+72))
	t = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if t < 0 {
		goto k
	}
	n = t >> 5
l:
	if 0 < n {
		goto m
	}
n:
	A = *(*int32)(unsafe.Add(a, _consts[136]))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, c, l2, l3)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ac = Fn23018(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ae = Fn23018(m, c - -64)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		goto i
	}
c:
	m.StepsLeft = b
	return 0
k:
	n = R
	goto l
m:
	i = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = c - -64
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if o < 0 {
		goto p
	}
	p = o >> 5
q:
	if uint32(p) <= uint32(i) {
		g = 65535
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if o&2 != 0 {
		goto r
	}
	q = T
s:
	u = q + i<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if d&63488 != 55296 {
		g = d
		goto b
	}
	if d&1024 == 0 {
		goto t
	}
	if i <= 0 {
		g = d
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(u-2))))
	if x&64512 != 55296 {
		g = d
		goto b
	}
	g = d + x<<10 - 56613888
b:
	k = g
u:
	if uint32(k) < 65536 {
		goto v
	}
	y = 2
w:
	z = y + i
	m.StepsLeft = b - 1
	U = Fn23077(m, k, 5)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U == 0 {
		goto x
	}
e:
	if z < n {
		i = z
		goto o
	}
	goto n
p:
	p = S
	goto q
r:
	q = j + 6
	goto s
t:
	v = i + 1
	if v == p {
		g = d
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(q+v<<1))))
	if w&64512 != 56320 {
		g = d
		goto b
	}
	k = d<<10 + w - 56613888
	goto u
v:
	y = 1
	goto w
x:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Fn25742(m, W, k, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn25913(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, d, B, C, h, D, n, e, o, E, i, j, F, f, k int32
	var p, q, r, s, t, u, c, G, g, v, H, I, J, K, L, w int32
	var x, N, O, P, l, y, Q int32
	_, _ = B, K
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+261)) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if A != 0 {
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if w&1 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	l = base.I32_extend16_s(w)
	if l < 0 {
		goto d
	}
	y = l >> 5
e:
	if y != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	d = l0 + 132
	m.StepsLeft = b - 1
	B = Fn23024(m, d, l0+68)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	h = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if n < h {
		goto i
	}
	e = n >> 5
j:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if o&1 != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = base.I32_extend16_s(o)
	if i&2 != 0 {
		goto l
	}
	j = E
m:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i < 0 {
		goto n
	}
	f = i >> 5
o:
	if h < f {
		goto p
	}
	k = f
q:
	p = f - k
	if e < p {
		goto r
	}
	q = p
s:
	r = 0
	if r <= e {
		goto t
	}
	s = r
u:
	m.StepsLeft = b - 1
	t = Fn23270(m, j+k<<1, 95, s)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto v
	}
	u = -1
w:
	c = u
x:
	if 0 < c {
		goto y
	}
	m.StepsLeft = b - 1
	K = Fn23024(m, d, l0+196)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b
	return
i:
	e = D
	goto j
k:
	c = -1
	goto x
l:
	j = l0 + 138
	goto m
n:
	f = F
	goto o
p:
	k = h
	goto q
r:
	q = e
	goto s
t:
	s = q
	goto u
v:
	u = (t - j) >> 1
	goto w
y:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if g < 0 {
		goto z
	}
	v = g >> 5
A:
	if uint32(v) <= uint32(c) {
		goto a
	}
	if uint32(c) <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = c
	I = g | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(I)
a:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+261)) = uint8(J)
	m.StepsLeft = b
	return
z:
	v = G
	goto A
B:
	H = g&31 | c<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(H)
	goto a
c:
	x = l0 + 132
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if N&1 != 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
C:
	O = 2
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(O)
	goto D
d:
	y = P
	goto e
f:
	Q = l & 30
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(Q)
	goto g
}
func Fn26000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, e, f, c, g, t, u, v, w, x, h, i int32
	var j, y, z, k, l, d, A, B, C, D, n, E, F, G int32
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < o {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+32))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f < e {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if c < f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if g < c {
		goto b
	}
	if g <= r {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	if l3 != 0 {
		goto f
	}
	d = c
g:
	if 0 < d {
		goto h
	}
d:
	n = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+48))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1, l2, n, n)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32, int32, int32))(m, l1, c, c, l3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if h < 0 {
		goto i
	}
	i = h >> 5
j:
	j = w + i
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if k < 0 {
		goto k
	}
	l = k >> 5
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y + l
	d = j
	goto g
i:
	i = x
	goto j
k:
	l = z
	goto l
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l1, d-1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C&64512 == 55296 {
		goto c
	}
	goto d
	goto d
}
func Fn26069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, d, f, e, k, l, g, b int32
	var h, i int64
	j = m.G0
	d = j - 32
	m.G0 = d
	switch l1 - 1 {
	case 0:
		b = l1
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = 28
b:
	b = -1
a:
	m.G0 = d + 32
	m.StepsLeft = c
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2 + 4
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	l = m.Wasi_snapshot_preview1.Fd_fdstat_set_flags(m, l0, k&4095)
	a = m.M
	c = m.StepsLeft
	g = l & 65535
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = g
	goto b
d:
	m.StepsLeft = c - 1
	f = Fn26088(m, l0, d+8)
	a = m.M
	c = m.StepsLeft
	if f != 0 {
		goto g
	}
	h = *(*int64)(unsafe.Add(a, uint32(d)+16))
	i = h & 64
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if base.B2i32(h&16386 == 0) == 0 {
		goto h
	}
	if base.B2i32(i == 0) == 0 {
		goto i
	}
	b = e | 134217728
	goto a
c:
	b = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[20])) = f
	goto b
h:
	if base.B2i32(i == 0) != 0 {
		b = e | 67108864
		goto a
	}
	b = e | 335544320
	goto a
i:
	b = e | 268435456
	goto a
f:
	b = 0
	goto a
}
func Fn26209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, q, k, c, l, n, o, p, r, s, b int32
	var d int32
	e = 0
	if l0 == e {
		d = e
		goto c
	}
	if l1 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = base.I32_extend8_s(f)
	if 0 <= g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[137]))
	if h != 0 {
		goto e
	}
	i = 75681572
	*(*int32)(unsafe.Add(a, _consts[137])) = i
	j = i
f:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q == 0 {
		b = 1
		goto b
	}
	k = f - 194
	if 50 < uint32(k) {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[138])))
	l = 6
	if base.B2i32(c<<(uint(l1*l-l)%32) < 0)&base.B2i32(uint32(l1) <= 3) != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	o = int32(uint32(n) >> 3)
	if 7 < uint32(o-16|(o+c>>26)) {
		goto a
	}
	p = n - 128 | c<<6
	if 0 <= p {
		b = 2
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if 63 < uint32(r-128) {
		goto a
	}
	if 0 <= p<<6 {
		b = 3
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if 63 < uint32(s-128) {
		goto a
	}
	b = 4
b:
	d = b
c:
	return d
a:
	*(*int32)(unsafe.Add(a, _consts[20])) = 25
	b = -1
	goto b
d:
	d = base.B2i32(g != 0)
	goto c
e:
	j = h
	goto f
}
func Fn26232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ad, j, ae, y, z, A, af, g, k, ag, B, C, D, E, l, F int32
	var n, o, p, h, G, ah, H, I, J, f, ai, K, L, N, aj, O int32
	var q, P, Q, ak, R, r, s, S, al, t, T, U, am, an, d, V int32
	var ao, e, u, ap, W, c, X, aq, v, w, ar, as, at, Y, Z, aa int32
	var au, ab, ac, av, aw, i, ax, x int32
	_, _, _, _ = ai, as, au, ax
	ad = 8828043
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	ae = int32(*(*uint8)(unsafe.Add(b, _consts[139])))
	if ae == j&255 {
		goto e
	}
	y = 3
	z = 8828044
	A = j & 255
	af = int32(*(*uint8)(unsafe.Add(b, _consts[140])))
	if base.B2i32(A == af)|1 == 0 {
		goto f
	}
	F = z
	n = y
g:
	if n == 0 {
		goto h
	}
	o = F
	p = n
a:
	h = o
	G = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if j&255 == ah {
		goto j
	}
	H = 1
	I = G - H
	if I != 0 {
		h = h + H
		G = I
		goto i
	}
h:
	J = 0
k:
	if J == 0 {
		goto l
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ai = base.B2i32(f == 114)
	if f == 114 {
		goto m
	}
	K = 268435456
n:
	L = 43
	m.StepsLeft = a - 1
	N = Fn26275(m, l1, L)
	b = m.M
	a = m.StepsLeft
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if aj == L {
		goto o
	}
	O = 0
p:
	if O != 0 {
		goto q
	}
	q = K
r:
	P = 120
	m.StepsLeft = a - 1
	Q = Fn26275(m, l1, P)
	b = m.M
	a = m.StepsLeft
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if ak == P {
		goto s
	}
	R = 0
t:
	if R != 0 {
		goto u
	}
	r = q
v:
	if f == 114 {
		goto w
	}
	s = r | 4096
x:
	if f == 119 {
		goto y
	}
	S = s
z:
	al = m.G0
	t = al - 16
	m.G0 = t
	m.StepsLeft = a - 1
	T = Fn26103(m, l0, t+12, 75681264, 75681268, 1)
	b = m.M
	a = m.StepsLeft
	U = -1
	if T == U {
		goto A
	}
	am = *(*int32)(unsafe.Add(b, _consts[141]))
	m.StepsLeft = a - 1
	an = Fn26096(m, T, am, S|base.B2i32(f == 97))
	b = m.M
	a = m.StepsLeft
	d = an
B:
	m.G0 = t + 16
	if d < 0 {
		x = 0
		goto b
	}
	V = 0
	ao = m.G0
	e = ao - 32
	m.G0 = e
	u = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	m.StepsLeft = a - 1
	ap = Fn26269(m, 8828043, u, 4)
	b = m.M
	a = m.StepsLeft
	if ap == V {
		goto C
	}
	W = 0
	m.StepsLeft = a - 1
	c = Fn26295(m, 1144)
	b = m.M
	a = m.StepsLeft
	if c == W {
		i = W
		goto c
	}
	X = 0
	base.MemoryFill(m, c, X, int32(112))
	m.StepsLeft = a - 1
	aq = Fn26274(m, l1, 43)
	b = m.M
	a = m.StepsLeft
	if aq == X {
		goto D
	}
	w = V
E:
	m.StepsLeft = a - 1
	ar = Fn26274(m, l1, 101)
	b = m.M
	a = m.StepsLeft
	if ar != 0 {
		goto F
	}
	Y = u
G:
	if Y&255 == 97 {
		goto H
	}
	ac = w
I:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = c + 120
	if ac&8 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	av = Fn26108(m, d)
	b = m.M
	a = m.StepsLeft
	if av == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 10
d:
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 17051
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 17052
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 17053
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 17054
	m.StepsLeft = a - 1
	aw = Fn26246(m, c)
	b = m.M
	a = m.StepsLeft
	i = aw
c:
	m.G0 = e + 32
	if i != 0 {
		x = i
		goto b
	}
	m.StepsLeft = a - 1
	ax = Fn26086(m, d)
	b = m.M
	a = m.StepsLeft
	x = 0
b:
	m.StepsLeft = a
	return x
e:
	o = ad
	p = 4
	goto a
f:
	g = z
	k = y
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = *(*int32)(unsafe.Add(b, uint32(g)))
	B = ag ^ A*16843009
	C = -2139062144
	if (16843008-B|B)&C != C {
		o = g
		p = k
		goto a
	}
	D = 4
	E = g + D
	l = k - D
	if 3 < uint32(l) {
		g = E
		k = l
		goto J
	}
	F = E
	n = l
	goto g
j:
	J = h
	goto k
l:
	*(*int32)(unsafe.Add(b, _consts[20])) = 28
	m.StepsLeft = a
	return 0
m:
	K = 67108864
	goto n
o:
	O = N
	goto p
q:
	q = 335544320
	goto r
s:
	R = Q
	goto t
u:
	r = q | 16384
	goto v
w:
	s = r
	goto x
y:
	S = s | 32768
	goto z
A:
	*(*int32)(unsafe.Add(b, _consts[20])) = 44
	d = U
	goto B
C:
	*(*int32)(unsafe.Add(b, _consts[20])) = 28
	i = 0
	goto c
D:
	if u == 114 {
		goto K
	}
	v = 4
L:
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	w = v
	goto E
K:
	v = 8
	goto L
F:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = 1
	m.StepsLeft = a - 1
	as = Fn26069(m, d, 2, e+16)
	b = m.M
	a = m.StepsLeft
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	Y = at
	goto G
H:
	Z = 0
	m.StepsLeft = a - 1
	aa = Fn26069(m, d, 3, Z)
	b = m.M
	a = m.StepsLeft
	if aa&1 == Z {
		goto M
	}
N:
	ab = w | 128
	*(*int32)(unsafe.Add(b, uint32(c))) = ab
	ac = ab
	goto I
M:
	*(*int32)(unsafe.Add(b, uint32(e))) = aa | 1
	m.StepsLeft = a - 1
	au = Fn26069(m, d, 4, e)
	b = m.M
	a = m.StepsLeft
	goto N
}
func Fn26245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, o, p, q, n, x, r, y, s, g, z, A, B, t, C int32
	var e, D, u, h, E, v, F, G, i, j, k, d, H, f, w, I int32
	l = 0
	c = l1 * l2
	o = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = p - 1 | p
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q&8 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = n
	x = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = n + x
	r = 0
e:
	if r != 0 {
		f = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	s = y
f:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(s-g) < uint32(c) {
		goto g
	}
	if c == 0 {
		i = l0
		j = g
		k = l
		d = c
		goto b
	}
	t = 0
	C = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if C < t {
		i = l0
		j = g
		k = l
		d = c
		goto b
	}
	e = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+(l0+c)-1))))
	if D == 10 {
		goto i
	}
	u = e - 1
	if c+u != 0 {
		e = u
		goto h
	}
	i = l0
	j = g
	k = 0
	d = c
b:
	if d != 0 {
		goto j
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = H + d
	f = d + k
a:
	if c == f {
		goto l
	}
	I = base.I32_div_u_s(f, l1)
	m.StepsLeft = b
	return I
c:
	s = o
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q | 32
	r = -1
	goto e
g:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = A
		goto a
	}
m:
	m.StepsLeft = b
	return 0
i:
	h = e + c
	E = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	v = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto m
	}
	if uint32(v) < uint32(h) {
		f = v
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	i = l0 + h
	j = G
	k = h
	d = 0 - e
	goto b
j:
	base.MemoryCopy(m, j, i, d)
	goto k
l:
	if l1 != 0 {
		goto n
	}
	w = 0
o:
	m.StepsLeft = b
	return w
n:
	w = l2
	goto o
}
func Fn26428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, d, k, l, n, o, p, q, e, r, s, t, c, u, v int32
	var w, x, g, y, z, A, B, C, D, h, E, F, G, i, H int32
	_, _, _ = r, v, A
	if l3 != 0 {
		goto d
	}
	if l4&1 != 0 {
		goto e
	}
	if l4&132 != 0 {
		goto f
	}
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, l7)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 524550, i, i)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8735895)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 786690, h, h)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	if l2 == 0 {
		goto b
	}
	f = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn18249(m, j, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto c
	}
	if l5 != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	p = Fn17307(m, 11375, l0, l9, d, l2, o, 9960, l0+16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = base.B2i32(0 < p)
c:
	m.StepsLeft = a - 1
	r = Fn15218(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	l = Fn17107(m, l0+16, l5, l6)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		e = f
		goto c
	}
	goto h
f:
	if l2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn18249(m, t, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = 0
	m.StepsLeft = a - 1
	y = Fn17307(m, 11377, l0, l8, c, l2, x, g, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn15218(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(0 < y)
i:
	m.StepsLeft = a - 1
	v = Fn15218(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn26475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, f, g, h, d, n, i, j, k, e, l, o, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	p = o & l4
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(p)
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	l = e
	goto b
d:
	k = l1 + j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = k
	goto b
a:
	i = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	return i
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < l1 {
		goto h
	}
	if uint32(d) < uint32(0-l1) {
		goto i
	}
	j = d
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(h) < uint32(l1) {
		goto j
	}
	e = l1
	goto c
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 < 0 {
		goto k
	}
	f = l1 + c
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(g) < uint32(f) {
		goto l
	}
	e = f
	goto c
k:
	if !(uint32(c) < uint32(0-l1)) {
		j = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto a
}
