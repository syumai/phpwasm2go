package p126

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p120"
	"math"
	"unsafe"
)

func Fn451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, e, h, t, i, j, u, v, w, x, y, f, k, g int32
	var l, z, A, n, B, C, D, d, E, o, F, p, G, H, I, J int32
	var K, q, L int32
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(s-80)))
	m.StepsLeft = b - 1
	h = Fn8430(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	f = 0
	k = i
	g = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) <= uint32(f) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn8422(m, c, I+g, c+12)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(e)+8))
		f = f + 1
		k = K
		g = g + 16
		goto e
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn8431(m, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	v = Fn9584(m, j+16, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	q = h
	goto c
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l+z)+16)) = uint8(A)
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	C = Fn9584(m, n+16, B)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	p = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = H
	goto c
g:
	m.StepsLeft = b - 1
	Fn26300(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, o, p, q, f, r, d, s, e, t, g int32
	var u, v, w, x, y int32
	var h, z, A int64
	_ = x
	i = m.G0
	c = i - 32
	m.G0 = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[1])))
	if h < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[2])))
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	m.StepsLeft = b - 1
	o = Fn678(m, n, c+16, h, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(q)+128)))
	if o != 0 {
		goto d
	}
	if f != 1 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	x = Fn11485(m, w, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j)+128)))
	if k != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn9678(m, l2+81952, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
b:
	m.StepsLeft = b
	return
d:
	if f != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9678(m, l2+81952, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if s != 10 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if g&65280 != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn12036(m, c+16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
h:
	A = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto a
i:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	goto j
}
func Fn579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, L, N, O, c, r, s, P, t, n, Q, R, S, u, T, v int32
	var U, w, x, e, V, W, f, y, X, Y, z, o, Z, aa, ab, A int32
	var ac, B, ad, C, D, g, ae, af, h, E, p, ag, ah, ai, F, aj int32
	var G, ak, H, I, i, al, am, j, k, an, ao, ap, d, J, aq, K int32
	var ar, q int32
	_, _ = X, an
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	if l0 == l {
		q = -1
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if L != 7 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(r-3) <= 4294967293 {
		goto m
	}
	if r == 2 {
		goto n
	}
	m.StepsLeft = b - 1
	E = Fn11433(m, c, 8484089, 4)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		k = E
		goto a
	}
	p = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ag&4 != 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = G + (ak|p)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto e
	}
	i = I + G
	al = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if p == al {
		goto q
	}
r:
	H = i + 12
	goto p
d:
	m.StepsLeft = b
	return q
l:
	m.StepsLeft = b - 1
	N = Fn580(m, l2, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		m.StepsLeft = b
		return N
	}
b:
	m.StepsLeft = b
	return 0
m:
	s = 0
	m.StepsLeft = b - 1
	Fn9113(m, s, 2, 9052036, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
f:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap != 0 {
		q = 0
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J&64 != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	K = aq - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto c
	}
	if J&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	q = -1
	goto d
a:
	m.StepsLeft = b - 1
	an = Fn580(m, l2, k)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto f
n:
	m.StepsLeft = b - 1
	t = Fn11433(m, c, 8553103, 4)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto t
	}
	y = t
u:
	m.StepsLeft = b - 1
	X = Fn580(m, l1, y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
v:
	m.StepsLeft = b - 1
	z = Fn11433(m, c, 8484089, 4)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		k = z
		goto a
	}
	o = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Z&4 != 0 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = B + (ad|o)<<2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == -1 {
		goto g
	}
	g = D + B
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if o == ae {
		goto y
	}
z:
	C = g + 12
	goto x
t:
	n = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Q&4 != 0 {
		goto A
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = v + (U|n)<<2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == -1 {
		goto h
	}
	e = x + v
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if n == V {
		goto C
	}
D:
	w = e + 12
	goto B
E:
	if f == 0 {
		goto v
	}
	y = f
	goto u
i:
	goto E
h:
	f = 0
	goto i
A:
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(R) <= uint32(n) {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = S + 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if T != 0 {
		f = u
		goto i
	}
	goto h
C:
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if W == 0 {
		f = e
		goto i
	}
	goto D
F:
	if h != 0 {
		k = h
		goto a
	}
	goto f
j:
	goto F
g:
	h = 0
	goto j
w:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(aa) <= uint32(o) {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = ab + 16
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if ac != 0 {
		h = A
		goto j
	}
	goto g
y:
	af = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if af == 0 {
		h = g
		goto j
	}
	goto z
G:
	if j == 0 {
		goto f
	}
	k = j
	goto a
k:
	goto G
e:
	j = 0
	goto k
o:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ah) <= uint32(p) {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = ai + 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if aj != 0 {
		j = F
		goto k
	}
	goto e
q:
	am = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if am == 0 {
		j = i
		goto k
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn26300(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn632(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, G, d, v, l, w, x, y, j, z, n, H, f, I, A, J int32
	var o, K, L, g, N, O, c, P, B, C, Q, e, p, R, S, q int32
	var T, U, V, W, X, Y, Z, D, k, r, aa, h, ab, E, ac, s int32
	var ad, ae, i int32
	var t, F float64
	u = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = u
	v = l0
	l = u
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn26277(m, v, 10)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	y = 9104265
	j = d + 12
	if l0 != 0 {
		n = l0
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(j)))
	if z != 0 {
		n = z
		goto e
	}
	g = 0
c:
	if g != 0 {
		goto i
	}
j:
	m.G0 = d + 16
	m.StepsLeft = a
	return
h:
	x = 1
	v = w + x
	l = l + x
	goto g
e:
	m.StepsLeft = a - 1
	H = Fn26294(m, n, y)
	b = m.M
	a = m.StepsLeft
	f = H + n
	I = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if I == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	J = Fn26281(m, f, y)
	b = m.M
	a = m.StepsLeft
	o = J + f
	K = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if K != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
	g = f
	goto c
k:
	A = 0
	*(*int32)(unsafe.Add(b, uint32(j))) = A
	g = A
	goto c
l:
	L = 0
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(L)
	*(*int32)(unsafe.Add(b, uint32(j))) = o + 1
	g = f
	goto c
i:
	m.StepsLeft = a - 1
	N = Fn11440(m, l+1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = N
	c = g
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if P == 35 {
		goto b
	}
	B = 58
	m.StepsLeft = a - 1
	C = Fn26278(m, c, B)
	b = m.M
	a = m.StepsLeft
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if Q == B {
		goto n
	}
	e = 0
o:
	if e != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn9681(m, l1, c)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	D = 9104265
	k = d + 12
	r = *(*int32)(unsafe.Add(b, uint32(k)))
	if r != 0 {
		goto q
	}
	i = 0
d:
	if i != 0 {
		c = i
		goto m
	}
	goto j
a:
	m.StepsLeft = a
	return
n:
	e = C
	goto o
p:
	p = e + 1
	R = int32(*(*int8)(unsafe.Add(b, uint32(e)+1)))
	if 57 < R {
		goto f
	}
	m.StepsLeft = a - 1
	S = Fn26286(m, p)
	b = m.M
	a = m.StepsLeft
	q = 0
	m.StepsLeft = a - 1
	T = Fn11849(m, p, S, d+8, d, q, q, q)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	switch T - 4 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
f:
	m.StepsLeft = a - 1
	Fn9668(m, l1, c, e-c, p)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
s:
	t = *(*float64)(unsafe.Add(b, uint32(d)))
	F = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_gt(t, F)|base.F64_lt(t, F) == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn9666(m, l1, c, e-c, t)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
r:
	V = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn9663(m, l1, c, e-c, V)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = a - 1
	aa = Fn26294(m, r, D)
	b = m.M
	a = m.StepsLeft
	h = aa + r
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ab == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	ac = Fn26281(m, h, D)
	b = m.M
	a = m.StepsLeft
	s = ac + h
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if ad != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(k))) = 0
	i = h
	goto d
t:
	E = 0
	*(*int32)(unsafe.Add(b, uint32(k))) = E
	i = E
	goto d
u:
	ae = 0
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(ae)
	*(*int32)(unsafe.Add(b, uint32(k))) = s + 1
	i = h
	goto d
}
func Fn1065(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, C, q, D, h, E, F, r, s, G, t, u, v, w, H int32
	var e, I, f, g, x, y, i, j, k, J, l, z, K, L, N, c int32
	var d, O, P, A, Q, n, R, B, S int32
	o = 0
	p = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != p {
		goto e
	}
	h = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto f
	}
	r = 1
	m.StepsLeft = b - 1
	s = Fn9631(m, h, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s != 0 {
		e = s
		goto b
	}
	t = 9
	u = h
	v = r
	w = 4
g:
	m.StepsLeft = b - 1
	Fn9614(m, t, v, 0, w, u)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(I-8)))
	if f == 0 {
		goto h
	}
	g = 0
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if g < x {
		goto i
	}
	y = g
j:
	i = y
	j = g
	k = g
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto l
	}
	c = 0
m:
	if c == 0 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O != 10 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if B&65280 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
c:
	m.StepsLeft = b
	return
e:
	q = 1
	m.StepsLeft = b - 1
	Fn9613(m, q, q)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		t = p
		u = o
		v = o
		w = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	e = F
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
i:
	y = x
	goto j
d:
	i = i - 1
	j = j + 4
	k = k - 16
	goto k
l:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = *(*int32)(unsafe.Add(a, uint32(J+j)))
	if l != e {
		goto p
	}
q:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = N - k
	goto m
p:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if z != K {
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn26273(m, e+16, l+16, z)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto d
	}
	goto q
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
o:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if A&65280 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
	m.StepsLeft = b
	return
}
func Fn1338(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, s, j, k, t, l, n, o, u, p, q, e, v, f, g int32
	var d, w, r, x, c, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L int32
	_ = H
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = 1
	if h == k {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch t - 2 {
	case 0:
		goto d
	case 1:
		f = k
		goto b
	default:
	}
	l = 2
	n = l0 - -64
	m.StepsLeft = a - 1
	o = Fn9635(m, n, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if o != 2 {
		goto f
	}
	p = 9
	q = n
	e = l
g:
	m.StepsLeft = a - 1
	Fn9614(m, p, e, 0, e, q)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
b:
	g = j - 83312
	m.StepsLeft = a - 1
	d = Fn1327(m, g, l0+48)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d < 0 {
		goto c
	}
	r = 0
	*(*uint16)(unsafe.Add(b, uint32(j-83304))) = uint16(r)
	m.StepsLeft = a - 1
	x = Fn26286(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn1405(m, r, l2, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
i:
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(d)
	m.StepsLeft = a - 1
	Fn1424(m, c)
	b = m.M
	a = m.StepsLeft
	A = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn1424(m, c)
	b = m.M
	a = m.StepsLeft
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	D = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	E = Fn488(m, g, d, A, B+(C-D), 43)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn1335(m, l0, l1, g, d, 852)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn595(m, c)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	f = base.B2i32(o != 0)
	goto b
d:
	f = 0
	goto b
e:
	i = 1
	m.StepsLeft = a - 1
	Fn9613(m, i, 2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		p = i
		q = 0
		e = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn1406(m, c, 8922156, 5)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto i
j:
	G = *(*int32)(unsafe.Add(b, _consts[4]))
	m.StepsLeft = a - 1
	H = Fn10158(m, G, 8733397, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn595(m, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, y, c, z, l, A, d, B, C, n, o, D, p, e, E, F int32
	var q, G, H, f, I, r, s, J, K, L, t, N, O, P, u, v int32
	var g, h, i, j, w, Q, x int32
	k = 0
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 3 {
		goto e
	}
	d = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto f
	}
	n = 1
	m.StepsLeft = b - 1
	o = Fn9631(m, d, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o != 0 {
		p = o
		goto b
	}
	g = 9
	h = d
	i = n
	j = 4
c:
	w = 0
	m.StepsLeft = b - 1
	Fn9614(m, g, i, w, j, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = w
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return x
e:
	l = 3
	m.StepsLeft = b - 1
	Fn9613(m, l, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		g = 1
		h = k
		i = k
		j = 0
		goto c
	}
a:
	m.StepsLeft = b
	return 0
b:
	e = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto h
	}
	q = 2
	m.StepsLeft = b - 1
	G = Fn9638(m, e, c+28, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		u = e
		v = q
		goto d
	}
i:
	f = l0 + 80
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == 4 {
		goto j
	}
	s = 3
	m.StepsLeft = b - 1
	J = Fn9638(m, f, c+24, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		u = f
		v = s
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = L
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	m.StepsLeft = b - 1
	O = Fn1421(m, l2, l3, l4, 8632859, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = O
	goto g
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	p = C
	goto b
d:
	g = 9
	h = u
	i = v
	j = 0
	goto c
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	t = r
	goto k
}
func Fn1528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, t, n, u, f, v, w, o, p, x, q, r, y, g, h, i int32
	var j, z, e, A, c, B, C, D, E, F, G, d, k, H, I, J int32
	var s, K, L, N int32
	_ = C
	l = 0
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 2 {
		goto e
	}
	f = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 6 {
		goto f
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn9631(m, f, o)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if p != 0 {
		q = p
		goto b
	}
	g = 9
	h = f
	i = o
	j = 4
c:
	m.StepsLeft = a - 1
	Fn9614(m, g, i, 0, j, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	m.StepsLeft = a
	return 0
h:
	e = *(*int32)(unsafe.Add(b, uint32(r)))
	A = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if uint32(A+1) < 2 {
		goto g
	}
	m.StepsLeft = a - 1
	c = Fn1405(m, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn1413(m, c, q)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+8))
	F = *(*int32)(unsafe.Add(b, uint32(e)+16))
	G = *(*int32)(unsafe.Add(b, uint32(e)+20))
	d = F
	k = G
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto j
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if H == 0 {
		goto d
	}
	if l4 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn1418(m, c, d)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	d = d + (E<<1&8 ^ 24)
	k = k - 1
	goto i
e:
	n = 2
	m.StepsLeft = a - 1
	Fn9613(m, n, n)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = 1
		h = l
		i = l
		j = 0
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	r = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if y == 7 {
		goto h
	}
	g = 9
	h = r
	i = 2
	j = 6
	goto c
f:
	w = *(*int32)(unsafe.Add(b, uint32(f)))
	q = w
	goto b
j:
	m.StepsLeft = a
	return c
k:
	m.StepsLeft = a - 1
	I = Fn1412(m, c, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto d
	}
	s = 0
	m.StepsLeft = a - 1
	Fn9113(m, s, 2, 9051937, s)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1407(m, c, 1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn1537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, Q, s, R, e, S, T, t, u, U, v, f, V, W, w, x int32
	var X, c, y, z, A, g, h, i, j, Y, Z, B, C, k, aa, D int32
	var E, F, l, n, o, p, ab, ac, G, H, q, I, ad, d, ae, af int32
	var ag, ah, ai, aj, J, K, L, N, O, P, ak int32
	_ = af
	r = 0
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Q != 4 {
		goto g
	}
	e = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if S == 6 {
		goto h
	}
	t = 1
	m.StepsLeft = a - 1
	u = Fn9631(m, e, t)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if u == 0 {
		J = e
		K = t
		goto b
	}
	v = u
i:
	f = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if V == 6 {
		goto j
	}
	w = 2
	m.StepsLeft = a - 1
	x = Fn9631(m, f, w)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if x == 0 {
		J = f
		K = w
		goto b
	}
	c = x
k:
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if y == 6 {
		goto l
	}
	D = y
m:
	if D == 5 {
		goto n
	}
o:
	I = 0
	m.StepsLeft = a - 1
	Fn9113(m, I, 2, 9038747, I)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn9614(m, P, O, 0, N, L)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	s = 4
	m.StepsLeft = a - 1
	Fn9613(m, s, s)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		L = 0
		N = r
		O = r
		P = 1
		goto c
	}
a:
	m.StepsLeft = a
	return 0
b:
	L = J
	N = 4
	O = K
	P = 9
	goto c
h:
	T = *(*int32)(unsafe.Add(b, uint32(e)))
	v = T
	goto i
j:
	W = *(*int32)(unsafe.Add(b, uint32(f)))
	c = W
	goto k
d:
	m.StepsLeft = a - 1
	d = Fn1405(m, l2, 8848290, 7)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn1413(m, d, v)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1408(m, d, c)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1418(m, d, l0+80)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1418(m, d, l0+96)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a
	return d
l:
	z = c + 16
	A = 8909469
	if z == A {
		goto p
	}
	g = z
	h = A
	i = 6
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto r
	}
	j = 1
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[5]))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[5]))))
	if B == C {
		g = g + j
		h = h + j
		i = i - j
		goto q
	}
	k = B - C
e:
	if k == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(b, uint32(c)+12))
	D = aa
	goto m
p:
	k = 0
	goto e
r:
	k = 0
	goto e
n:
	E = c + 16
	F = 8876269
	if E == F {
		goto s
	}
	l = E
	n = F
	o = 5
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto u
	}
	p = 1
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[5]))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[5]))))
	if G == H {
		l = l + p
		n = n + p
		o = o - p
		goto t
	}
	q = G - H
f:
	if q == 0 {
		goto d
	}
	goto o
s:
	q = 0
	goto f
u:
	q = 0
	goto f
}
func Fn1926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var k, a, f, d, g, h, i, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, j, z, A, B, C, D, e int32
	_, _, _ = n, v, z
	k = m.G0
	a = k - 272
	m.G0 = a
	f = a + 48
	base.MemoryFill(m, f, int32(0), int32(224))
	d = l1 + 16
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d
	g = *(*int32)(unsafe.Add(b, _consts[6]))
	if g != 0 {
		goto e
	}
	h = 10714564
f:
	m.StepsLeft = c - 1
	i = Fn2028(m, a+36, a+44, f, a+40, h)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+104)) = i
	if uint32(i-360000) <= 4294247296 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(a)+44))
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = r
	s = *(*int32)(unsafe.Add(b, uint32(a)+40))
	if s == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
b:
	e = 0
c:
	m.G0 = a + 272
	m.StepsLeft = c
	return e
e:
	h = g
	goto f
a:
	m.StepsLeft = c
	return 0
j:
	m.StepsLeft = c - 1
	Fn1903(m, l0, a+48)
	b = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	Fn9526(m, C)
	b = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = 1
	goto c
i:
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = d
	j = 0
	m.StepsLeft = c - 1
	z = Fn12086(m, l2, j, 9009858, a+32)
	b = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = j
	goto c
g:
	if l2 != 0 {
		goto k
	}
l:
	p = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	Fn9526(m, p)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	m.StepsLeft = c - 1
	n = Fn12086(m, l2, 0, 9009887, a)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto l
h:
	t = *(*int32)(unsafe.Add(b, uint32(a)+36))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if u == 0 {
		goto j
	}
	if l2 != 0 {
		goto m
	}
d:
	x = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	Fn9526(m, x)
	b = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d
	m.StepsLeft = c - 1
	v = Fn12086(m, l2, 0, 9009858, a+16)
	b = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2061(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, f, R, v, S, c, w, T, U, V, j, x, y, z, h, k int32
	var A, W, X, l, B, e, i, n, Y, C, D, Z, E, aa, d, F int32
	var ab, ac, ad, ae, G, af, ag, o, H, I, J, g, p, K, ah, ai int32
	var q, aj, ak, al, am, an, ao, ap, L, aq int32
	var N, r, O, ar, as, at, P, s, au, t, Q, av, aw, ax int64
	_ = Y
	u = 0
	N = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if base.B2i32(N == 0) == u {
		goto d
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if R != 0 {
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	if as != 1 {
		L = 0
		goto c
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(-9223372036854775807 - 1)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b
	return aq
c:
	m.StepsLeft = b
	return L
h:
	at = *(*int64)(unsafe.Add(a, uint32(f)))
	if l1 < at {
		goto g
	}
	B = base.I32_wrap_i64(N) - 1
	P = *(*int64)(unsafe.Add(a, uint32(f+B<<3)))
	if l1 < P {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if Z != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = P
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ak+al-1))))
	m.StepsLeft = b
	return aj + am*20
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if f != 0 {
		goto h
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(-9223372036854775807 - 1)
	v = 0
	S = m.G0
	c = S - 336
	m.G0 = c
	base.MemoryFill(m, c+8, v, int32(104))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	T = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if T == v {
		goto k
	}
	m.StepsLeft = b - 1
	Fn2095(m, c+112, l1)
	a = m.M
	b = m.StepsLeft
	r = *(*int64)(unsafe.Add(a, uint32(c)+112))
	O = 1
	j = c + 8
	m.StepsLeft = b - 1
	Fn2069(m, l0, r-O, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2069(m, l0, r, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2069(m, l0, r+O, j)
	a = m.M
	b = m.StepsLeft
	x = 1
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(y) <= uint32(x) {
		goto l
	}
	z = y
m:
	h = c - -64
	k = z - 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 0
	if k == A {
		l = A
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(h-40)))
	if l1 < ar {
		goto o
	}
	h = h + 8
	k = k - 1
	goto n
p:
	m.StepsLeft = b
	return l
a:
	m.G0 = c + 336
	goto p
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	V = *(*int32)(unsafe.Add(a, uint32(w)+40))
	l = U + V*20
	goto a
l:
	z = x
	goto m
q:
	l = W + X*20
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	goto q
r:
	ax = *(*int64)(unsafe.Add(a, uint32(f+e<<3)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ax
	an = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+e))))
	L = an + ap*20
	goto c
i:
	e = u
	i = B
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i-e) < 2 {
		goto r
	}
	n = int32(uint32(e+i) >> 1)
	s = *(*int64)(unsafe.Add(a, uint32(f+n<<3)))
	Y = base.B2i32(l1 < s)
	if l1 < s {
		goto t
	}
	C = i
u:
	if l1 < s {
		goto v
	}
	D = n
w:
	e = D
	i = C
	goto s
t:
	C = n
	goto u
v:
	D = e
	goto w
j:
	E = 0
	aa = m.G0
	d = aa - 336
	m.G0 = d
	base.MemoryFill(m, d+8, E, int32(104))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ab = *(*int32)(unsafe.Add(a, uint32(F)+36))
	if ab == E {
		goto x
	}
	m.StepsLeft = b - 1
	Fn2095(m, d+112, l1)
	a = m.M
	b = m.StepsLeft
	t = *(*int64)(unsafe.Add(a, uint32(d)+112))
	Q = 1
	o = d + 8
	m.StepsLeft = b - 1
	Fn2069(m, l0, t-Q, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2069(m, l0, t, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2069(m, l0, t+Q, o)
	a = m.M
	b = m.StepsLeft
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(I) <= uint32(H) {
		goto y
	}
	J = I
z:
	g = d - -64
	p = J - 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 0
	if p == K {
		q = K
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(g-40)))
	if l1 < av {
		goto B
	}
	g = g + 8
	p = p - 1
	goto A
C:
	m.StepsLeft = b
	return q
b:
	m.G0 = d + 336
	goto C
x:
	if l2 != 0 {
		goto D
	}
	G = F
E:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(G)+40))
	q = af + ag*20
	goto b
D:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int64)(unsafe.Add(a, uint32(ac+ad<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = au
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	G = ae
	goto E
y:
	J = H
	goto z
F:
	q = ah + ai*20
	goto b
B:
	if l2 != 0 {
		goto G
	}
H:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	goto F
G:
	aw = *(*int64)(unsafe.Add(a, uint32(g-48)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aw
	goto H
}
func Fn2069(m *base.Module, l0 int32, l1 int64, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var G, H, I, J, j, e, c, f, aE, aF, aG, g, k, aH, K, aI int32
	var L, aJ, aK, aL, N, l, O, n, o, P, Q, R, S, T, p, U int32
	var V, W, aM, X, Y, Z, q, r, aN, aa, d, ab, h, aO, aP, aQ int32
	var i, s, aR, ac, aS, ad, aT, aU, aV, ae, t, af, u, v, ag, ah int32
	var ai, aj, ak, w, al, am, an, aW, ao, ap, aq, x, y, aX, ar, as int32
	var aY, aZ, at, a0, au, av, aw, a1, ax, a2, ay int32
	var az, z, a3, a4, a5, aA, a6, a7, A, B, aB, a8, a9, C, aC, ba int64
	var bb, D, E, aD, bc, bd, F, be, bf, bg, bh int64
	G = 0
	az = 0
	H = l2 + 8
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = I << 3
	j = H + J
	z = l1 - 1
	a3 = base.I64_div_s(z, int64(4))
	a4 = base.I64_div_s(z, int64(-100))
	a5 = base.I64_div_s(z, int64(400))
	aA = (l1*365+a3+a4+a5)*86400 - 62167132800
	e = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	c = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if base.B2i32(l1&3 == az) == G {
		f = G
		goto a
	}
	a6 = base.I64_rem_s(l1, int64(100))
	if base.B2i32(a6 == 0) == 0 {
		f = 1
		goto a
	}
	a7 = base.I64_rem_s(l1, int64(400))
	f = base.B2i32(a7 == 0)
a:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aE - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		B = az
	}
b:
	aB = B
h:
	a8 = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	C = aA + aB + a8 - a9
	d = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ab = 0
	aC = 0
	if base.B2i32(l1&3 == aC) == ab {
		h = ab
		goto c
	}
	ba = base.I64_rem_s(l1, int64(100))
	if base.B2i32(ba == 0) == 0 {
		h = 1
		goto c
	}
	bb = base.I64_rem_s(l1, int64(400))
	h = base.B2i32(bb == 0)
c:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aO - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
		E = aC
	}
d:
	aD = E
l:
	bc = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	bd = *(*int64)(unsafe.Add(a, uint32(e)+24))
	F = aD + aA + bc - bd
	if C < F {
		goto m
	}
	at = 8
	*(*int64)(unsafe.Add(a, uint32(j+at))) = C
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = 3
	av = a0 << (uint(au) % 32)
	*(*int64)(unsafe.Add(a, uint32(H+av))) = F
	aw = l2 + 56
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bg = int64(*(*int32)(unsafe.Add(a, uint32(a1)+44)))
	*(*int64)(unsafe.Add(a, uint32(av+aw+at))) = bg
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bh = int64(*(*int32)(unsafe.Add(a, uint32(a2)+40)))
	*(*int64)(unsafe.Add(a, uint32(aw+ax<<(uint(au)%32)))) = bh
	ay = ax
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 2
	m.StepsLeft = b
	return
e:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = (base.I64_extend_i32_u(f&base.B2i32(59 < aa)) + base.I64_extend_i32_s(aa-1)) * 86400
	goto b
g:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(g < 3)))
	aH = base.I32_div_s(k, int32(400))
	K = base.I32_rem_s(k, int32(100))
	aI = base.I32_div_s(k, int32(-100))
	L = 1
	aJ = base.I32_rem_s(g+9, int32(12))
	aK = base.I32_div_s(base.I32_extend16_s(aJ*26+24), int32(10))
	aL = base.I32_div_s(base.I32_extend8_s(K), int32(4))
	N = 7
	l = base.I32_rem_s(aH+K+aI<<(uint(L)%32)+base.I32_extend16_s(aK+L)+base.I32_extend8_s(aL), N)
	if l < 0 {
		goto o
	}
	O = l
p:
	n = aG - O
	if n < 0 {
		goto q
	}
	o = n
r:
	P = f*48 + 10714592
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R <= Q {
		goto s
	}
	S = R
t:
	T = S
	p = o * 86400
	U = o
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = T - 1
	if V == 0 {
		goto v
	}
	W = U + 7
	aM = *(*int32)(unsafe.Add(a, uint32(P+g<<2-4)))
	if W < aM {
		T = V
		p = p + 604800
		U = W
		goto u
	}
v:
	X = g - 1
	Y = 0
	if Y < X {
		goto w
	}
	Z = Y
x:
	q = Z
	r = P
	A = base.I64_extend_i32_s(p)
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		B = A
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	q = q - 1
	r = r + 4
	A = A + base.I64_extend_i32_s(aN*86400)
	goto y
f:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = base.I64_extend_i32_s(aF * 86400)
	goto h
o:
	O = l + N
	goto p
q:
	o = n + 7
	goto r
s:
	S = Q
	goto t
w:
	Z = X
	goto x
i:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = (base.I64_extend_i32_u(h&base.B2i32(59 < ar)) + base.I64_extend_i32_s(ar-1)) * 86400
	goto d
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(i < 3)))
	aR = base.I32_div_s(s, int32(400))
	ac = base.I32_rem_s(s, int32(100))
	aS = base.I32_div_s(s, int32(-100))
	ad = 1
	aT = base.I32_rem_s(i+9, int32(12))
	aU = base.I32_div_s(base.I32_extend16_s(aT*26+24), int32(10))
	aV = base.I32_div_s(base.I32_extend8_s(ac), int32(4))
	ae = 7
	t = base.I32_rem_s(aR+ac+aS<<(uint(ad)%32)+base.I32_extend16_s(aU+ad)+base.I32_extend8_s(aV), ae)
	if t < 0 {
		goto z
	}
	af = t
A:
	u = aQ - af
	if u < 0 {
		goto B
	}
	v = u
C:
	ag = h*48 + 10714592
	ah = 1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai <= ah {
		goto D
	}
	aj = ai
E:
	ak = aj
	w = v * 86400
	al = v
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = ak - 1
	if am == 0 {
		goto G
	}
	an = al + 7
	aW = *(*int32)(unsafe.Add(a, uint32(ag+i<<2-4)))
	if an < aW {
		ak = am
		w = w + 604800
		al = an
		goto F
	}
G:
	ao = i - 1
	ap = 0
	if ap < ao {
		goto H
	}
	aq = ap
I:
	x = aq
	y = ag
	D = base.I64_extend_i32_s(w)
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		E = D
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	x = x - 1
	y = y + 4
	D = D + base.I64_extend_i32_s(aX*86400)
	goto J
j:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = base.I64_extend_i32_s(aP * 86400)
	goto l
z:
	af = t + ae
	goto A
B:
	v = u + 7
	goto C
D:
	aj = ah
	goto E
H:
	aq = ao
	goto I
m:
	*(*int64)(unsafe.Add(a, uint32(j))) = C
	*(*int64)(unsafe.Add(a, uint32(j+8))) = F
	as = l2 + J
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	be = int64(*(*int32)(unsafe.Add(a, uint32(aY)+44)))
	*(*int64)(unsafe.Add(a, uint32(as)+56)) = be
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bf = int64(*(*int32)(unsafe.Add(a, uint32(aZ)+40)))
	*(*int64)(unsafe.Add(a, uint32(as - -64))) = bf
	ay = I
	goto n
}
func Fn2483(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, d, r, g, h, s, t, i, e, f, u, j, v, w int32
	var x, k, y, l, z, n, A, o, B, C, D, E, F, G, H int32
	p = m.G0
	c = p - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	g = 16
	h = d - g
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	s = Fn9651(m, q, 8865385, c+g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	f = e - 72
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if u == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+36))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d-12))) = f
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	l = e - 68
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	o = Fn13979(m, z, n+16, A, h, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(d-8))) = uint8(G)
	m.StepsLeft = b - 1
	Fn11730(m, e-32, c+44)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	j = 0
	m.StepsLeft = b - 1
	Fn12111(m, j, 8787561, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	D = Fn13995(m, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn2441(m, f, o, 8529143, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2485(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, c, i, v, j, w, k, g, x, y, l, z, A, n, o int32
	var p, q, B, C, r, D, s, E, F, G, h, H, d, e, I, t int32
	var J int32
	f = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto e
	}
	l = 1
	m.StepsLeft = b - 1
	z = Fn9638(m, g, c+12, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	n = 9
	o = g
	p = l
f:
	q = 0
	m.StepsLeft = b - 1
	Fn9614(m, n, p, q, q, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	C = *(*int32)(unsafe.Add(a, uint32(k-24)))
	if C != 0 {
		goto g
	}
h:
	s = 0
	m.StepsLeft = b - 1
	Fn12111(m, s, 8787480, s)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
d:
	j = 1
	m.StepsLeft = b - 1
	Fn9613(m, j, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		n = i
		o = f
		p = f
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	goto c
i:
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	h = Fn14089(m, F, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn26286(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(J)
	goto b
g:
	r = *(*int32)(unsafe.Add(a, uint32(k-20)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if D != 0 {
		goto i
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	base.MemoryCopy(m, t, h, d)
	goto l
}
func Fn2638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, h, i, v, f, g, w, x, y, j, d, e, z, k int32
	var A, B, C, D, E, F, G, l, H, n, I, J, K, L, N, o int32
	var p, q, r, O, P, Q, s, R int32
	_ = x
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	h = Fn2670(m, l1, u)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = c + 12
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	m.StepsLeft = b - 1
	x = Fn2636(m, l0, l1, f, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = l4 + v
	if uint32(j) < uint32(i) {
		goto c
	}
	d = j
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l2 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn2656(m, e, l1, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = c + 12
	m.StepsLeft = b - 1
	Fn2646(m, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	m.StepsLeft = b - 1
	J = Fn2669(m, l0, l, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2646(m, l3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	m.StepsLeft = b - 1
	Fn2646(m, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(l4) < uint32(p) {
		goto g
	}
	q = p
h:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	P = Fn2670(m, r, O)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = s
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = s
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return h ^ 1
a:
	m.StepsLeft = b
	return 0
c:
	d = i
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z + 1
	m.StepsLeft = b - 1
	k = Fn2656(m, e, l1, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2646(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	m.StepsLeft = b - 1
	C = Fn2669(m, l0, k, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2646(m, l3)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	m.StepsLeft = b - 1
	Fn2646(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2646(m, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto f
g:
	q = l4
	goto h
}
func Fn2791(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, z, c, l, A, n, B, e, C, D, o, p, E, q, r, s int32
	var t, F, f, u, g, v, G, H, I, h, d, w, J, K, L, N int32
	var O, P, i, Q, R, S, x, T, U, V, y, W, X, j, Y, Z int32
	k = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	l = 1
	A = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if A != l {
		goto d
	}
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if C == 6 {
		goto e
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn9631(m, e, o)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto c
	}
	q = 9
	r = e
	s = o
	t = 4
f:
	m.StepsLeft = a - 1
	Fn9614(m, q, s, 0, t, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = u - 16
	v = *(*int32)(unsafe.Add(b, uint32(g)))
	if v == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(b, uint32(v)))
	d = f + 16
	w = 0
	m.StepsLeft = a - 1
	J = Fn26352(m, d, w, w)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if L == 13 {
		goto i
	}
	y = 0
	m.StepsLeft = a - 1
	W = Fn12427(m, h, y, d, y)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = W
j:
	if j == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn3183(m, j, l1, g)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
d:
	n = 1
	m.StepsLeft = a - 1
	Fn9613(m, n, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		q = l
		r = k
		s = k
		t = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	D = *(*int32)(unsafe.Add(b, uint32(e)))
	f = D
	goto c
g:
	G = *(*int32)(unsafe.Add(b, uint32(u)+16))
	H = *(*int32)(unsafe.Add(b, uint32(G)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = H
	m.StepsLeft = a - 1
	Fn12111(m, 0, 8860104, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn2686(m, 5, 1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	N = *(*int32)(unsafe.Add(b, uint32(g)+4))
	O = *(*int32)(unsafe.Add(b, uint32(N)+12))
	P = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	i = Fn11926(m, d, P)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn2687(m, O+8)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
	x = d
m:
	m.StepsLeft = a - 1
	T = Fn12429(m, h, R, x, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9526(m, i)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = T
	goto j
l:
	x = i
	goto m
k:
	m.StepsLeft = a - 1
	Fn2686(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2875(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, r, s, t, u, v, w, c, e, x, y, z, A int32
	var B, C, D, E, f, F, G, H, I, g, d, J, K, L, N, O int32
	var P, Q, R, h, i, S, T, j, U, V, k, W, X, l, Y, Z int32
	_, _, _ = o, J, O
	if l2 != 0 {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	r = Fn4886(m, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	u = Fn4886(m, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	m.StepsLeft = b - 1
	o = Fn4929(m, n, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+162)))
	if w == 1 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if d != 0 {
		goto h
	}
	h = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto j
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j != 0 {
		goto l
	}
m:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k != 0 {
		goto n
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if l != 0 {
		goto p
	}
q:
	goto e
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto r
	}
	g = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto g
r:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto t
	}
u:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	A = Fn4904(m, z, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	D = Fn4873(m, C, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if f != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	H = Fn5527(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = H
	goto s
t:
	m.StepsLeft = b - 1
	x = Fn4886(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	goto u
v:
	m.StepsLeft = b - 1
	F = Fn5527(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	goto w
h:
	m.StepsLeft = b - 1
	J = Fn4873(m, d, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if L == 1 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Q = Fn5527(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = Q
	goto i
x:
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	O = Fn4904(m, N, 1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto y
j:
	m.StepsLeft = b - 1
	S = Fn5527(m, i)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	goto k
l:
	m.StepsLeft = b - 1
	U = Fn5527(m, j)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U
	goto m
n:
	m.StepsLeft = b - 1
	W = Fn5527(m, k)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W
	goto o
p:
	m.StepsLeft = b - 1
	Y = Fn5527(m, l)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = Y
	goto q
}
func Fn2911(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, G, e, j, s, H, I, J, f, t, u, v, w int32
	var K, h, L, N, x, O, k, y, l, n, z, P, A, i, o, Q int32
	var p, d, R, S, q, g, B, T, C, r, U, V, W int32
	D = m.G0
	c = D - 48
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 36
	m.StepsLeft = b - 1
	F = Fn9651(m, E, 8534214, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = e - 16
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if t == 0 {
		goto j
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	v = 2
	w = base.B2i32(u == v)
	if u != v {
		h = w
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if K != 0 {
		h = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	h = 1
c:
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	x = Fn12482(m, f, L, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if x == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3183(m, x, l1, j)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
i:
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8860104, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
j:
	h = 0
	goto c
k:
	if h != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	y = 8997074
	if k == y {
		goto l
	}
	if k == 0 {
		goto m
	}
	l = k
	n = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z != P {
		goto o
	}
	A = 1
	if z != 0 {
		l = l + A
		n = n + A
		goto n
	}
	i = 1
d:
	if i == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if f == 0 {
		goto e
	}
	if o != 0 {
		goto p
	}
f:
	p = f + 48
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R != 0 {
		p = d
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == 0 {
		p = d
		goto g
	}
	C = d
q:
	r = C
r:
	if r == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	m.StepsLeft = b - 1
	Fn3242(m, f, r, l1, j)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
l:
	i = 1
	goto d
m:
	i = 0
	goto d
o:
	i = 0
	goto d
e:
	r = 0
	goto r
s:
	q = f + 48
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	if g == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B == 0 {
		q = g
		goto h
	}
	m.StepsLeft = b - 1
	T = Fn12622(m, o, B)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		q = g
		goto h
	}
	C = g
	goto q
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Q != 0 {
		goto s
	}
	goto f
	goto f
}
func Fn2927(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, e, d, z, l, A, q, c, B, C, D, E, f, r, F, G int32
	var s, H, t, I, J, n, u, K, g, o, v, h, i, j, w, L int32
	var N, O, k, P, x, Q, p, R, S, T, U, V int32
	_ = U
	y = m.G0
	e = y - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if z&8 != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = q - 16
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == 0 {
		goto g
	}
	if d != 0 {
		goto h
	}
	f = 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == 0 {
		goto j
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(r)+24)))
	if G&255 == 2 {
		goto k
	}
	s = 75561076
l:
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	t = H
m:
	m.StepsLeft = b - 1
	I = Fn2972(m, f, d, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	n = 0
	if c == n {
		g = n
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == 0 {
		g = n
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	g = K
c:
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if o == 0 {
		goto b
	}
	v = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if h != 0 {
		goto o
	}
p:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	x = P + 1
	if x == 0 {
		p = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = Q
d:
	m.StepsLeft = b - 1
	R = Fn2961(m, p, o, f, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	U = Fn2966(m, T, R, o, h)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	l = 0
	m.StepsLeft = b - 1
	Fn9614(m, 10, d, l, l, l)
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
	C = *(*int32)(unsafe.Add(a, uint32(q)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8860104, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	f = l0 + 48
	goto i
j:
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	t = F
	goto m
k:
	s = 75561124
	goto l
o:
	i = f
	j = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == j {
		goto e
	}
	w = 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i+w))))
	if L == w {
		goto s
	}
t:
	i = i + 16
	j = j + 1
	goto r
u:
	if uint32(j) < uint32(d) {
		v = h
		goto n
	}
	goto p
e:
	goto u
s:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	O = Fn3176(m, N-16)
	a = m.M
	b = m.StepsLeft
	if O == h {
		goto e
	}
	goto t
q:
	p = 0
	goto d
}
func Fn2946(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, y, d, i, z, j, A, e, B, C, k, l, D, n, o, p int32
	var q, E, r, s, t, u, F, G, H, v, I, c, w, f, g, J int32
	var K, L, N, O, P, Q, x, R int32
	h = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	i = 1
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z != i {
		goto e
	}
	e = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if B == 6 {
		goto f
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn9631(m, e, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l != 0 {
		r = l
		goto b
	}
	n = e
	o = 9
	p = k
	q = 4
g:
	m.StepsLeft = a - 1
	Fn9614(m, o, p, 0, q, n)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = s - 16
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	I = m.G0
	c = I - 208
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = v
	w = c + 40
	f = c + 16
	m.StepsLeft = a - 1
	g = Fn2873(m, w, f, r, t)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn2875(m, c+40, c+16, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	m.G0 = c + 208
	goto c
e:
	j = 1
	m.StepsLeft = a - 1
	Fn9613(m, j, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		n = h
		o = i
		p = h
		q = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
f:
	C = *(*int32)(unsafe.Add(b, uint32(e)))
	r = C
	goto b
h:
	F = *(*int32)(unsafe.Add(b, uint32(s)+16))
	G = *(*int32)(unsafe.Add(b, uint32(F)+4))
	*(*int32)(unsafe.Add(b, uint32(d))) = G
	m.StepsLeft = a - 1
	Fn12111(m, 0, 8860104, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
i:
	m.StepsLeft = a - 1
	K = Fn3365(m, f, v, g, c+8)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn2874(m, K)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2875(m, w, f, g)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if N != 0 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+12)))
	if Q != 0 {
		goto j
	}
	x = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = x
	goto d
j:
	x = 3
	goto k
}
func Fn2967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, e, p, h, i, q, r, j, f, s, t, u, v, k, w int32
	var x, y, z, A, B, d, C, D, l, n, E, F, g, G, H, I int32
	var J int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == 11 {
		goto g
	}
	if l1 == l3 {
		goto h
	}
	d = l3
i:
	m.StepsLeft = b - 1
	Fn12447(m, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = d
	n = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if n != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if d == F {
		goto m
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	g = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if g == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if G != 14 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = H
	m.StepsLeft = b
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l3 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l3
	i = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if i != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = e
	r = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l3 == r {
		goto q
	}
e:
	j = l1 + 12
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f != 0 {
		goto s
	}
t:
	if l0 != 0 {
		goto u
	}
v:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	Fn3234(m, u, c, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
w:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if k == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 14 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	m.StepsLeft = b
	return
n:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if p != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = c
z:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = e
	goto e
y:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c
	goto z
o:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	q = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = c
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f != s {
		j = f + 24
		goto r
	}
	goto t
u:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t == 2 {
		goto w
	}
	goto v
a:
	m.StepsLeft = b
	return
x:
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = B
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if D != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l1
B:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = l1
	goto c
A:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = l1
	goto B
k:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = l1
	E = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = E
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l1
	goto c
d:
	if l0 != 0 {
		goto C
	}
f:
	m.StepsLeft = b - 1
	Fn3232(m, g, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
D:
	m.StepsLeft = b
	return
C:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if I == 2 {
		goto D
	}
	goto f
	goto f
}
func Fn3320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, z, e, j, A, B, k, l, s, C, t, u, v, n, o int32
	var D, p, w, h, x, q, E, y, F, f, r, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, c int32
	var i int64
	if l1 == 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	g = 8947125
g:
	d = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = m.G0
	e = z - 32
	m.G0 = e
	j = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if j != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	B = Fn26278(m, d, base.I32_extend8_s(j))
	b = m.M
	a = m.StepsLeft
	h = B
d:
	m.G0 = e + 32
	x = h - d
	q = d + x
	E = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	m.StepsLeft = a - 1
	y = Fn12585(m, l0, x, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E == 0 {
		c = y
		goto a
	}
	f = -1
	if y < 0 {
		c = f
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	switch r - 9 {
	case 0:
		goto k
	case 1:
		goto l
	case 2, 3:
		goto b
	case 4:
		goto m
	default:
	}
	switch r - 34 {
	case 0:
		goto n
	case 1, 2, 3:
		goto b
	case 4:
		goto o
	default:
	}
	switch r - 60 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
b:
	d = q + 1
	goto h
e:
	m.StepsLeft = a
	return 0
f:
	g = 9062013
	goto g
r:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = i
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(e))) = i
	k = g + 1
	l = j
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = e + int32(uint32(l)>>3)&28
	C = *(*int32)(unsafe.Add(b, uint32(s)))
	t = 1
	*(*int32)(unsafe.Add(b, uint32(s))) = int32(int64(C) | int64(t<<(uint(l)%32)))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if u != 0 {
		k = k + t
		l = u
		goto s
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if v == 0 {
		h = d
		goto d
	}
	n = d
	o = v
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(e+int32(uint32(o)>>3)&28)))
	if int32(uint32(D)>>(uint(o)%32))&1 != 0 {
		h = n
		goto d
	}
	p = n + 1
	w = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if w != 0 {
		n = p
		o = w
		goto t
	}
	h = p
	goto d
i:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if A != 0 {
		goto r
	}
	goto j
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return c
o:
	m.StepsLeft = a - 1
	T = Fn12585(m, l0, 5, 8948004)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if 0 <= T {
		goto b
	}
	c = f
	goto a
m:
	m.StepsLeft = a - 1
	R = Fn12585(m, l0, 5, 8948118)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if R < 0 {
		c = f
		goto a
	}
	goto b
l:
	m.StepsLeft = a - 1
	P = Fn12585(m, l0, 5, 8948124)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if 0 <= P {
		goto b
	}
	c = f
	goto a
k:
	m.StepsLeft = a - 1
	N = Fn12585(m, l0, 4, 8948100)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if 0 <= N {
		goto b
	}
	c = f
	goto a
n:
	m.StepsLeft = a - 1
	K = Fn12585(m, l0, 6, 8947907)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if 0 <= K {
		goto b
	}
	c = f
	goto a
q:
	m.StepsLeft = a - 1
	I = Fn12585(m, l0, 4, 8947952)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if 0 <= I {
		goto b
	}
	c = f
	goto a
p:
	m.StepsLeft = a - 1
	G = Fn12585(m, l0, 4, 8947947)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if 0 <= G {
		goto b
	}
	c = f
	goto a
}
func Fn3529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, i, j, f, p, q, r, d, g, h, k, s, c, l, e, t int32
	var u, v, w, x, y, z, A, B, n, C int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o == 7 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3524(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C & -33
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j&32 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j | 32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d = q
	g = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if h == 0 {
		goto c
	}
	if h == 10 {
		goto h
	}
	c = d
	l = h
i:
	if l == 7 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3524(m, c, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	d = d + (p<<1&8 ^ 24)
	g = g - 1
	goto g
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	c = k + 8
	l = s
	goto i
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(t) < 2 {
		goto d
	}
	m.StepsLeft = b - 1
	u = Fn11465(m, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if w&64 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x - 1
d:
	m.StepsLeft = b - 1
	Fn3529(m, c, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	if z == 0 {
		goto c
	}
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn3677(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, H, c, v, I, w, J, x, e, d, K, k, f, L, y, z int32
	var l, n, A, B, N, O, C, g, D, h, E, P, o, i, Q, R int32
	var S, T, F, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, p, G int32
	var af, q, r, s, t, u, ag int32
	j = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	v = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != v {
		goto e
	}
	e = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 8 {
		goto f
	}
	p = d
g:
	G = 1
	if p == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = G
	r = 3
	s = e
	t = af + 16
	u = 0
c:
	m.StepsLeft = b - 1
	Fn9614(m, r, q, t, u, s)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	w = 1
	m.StepsLeft = b - 1
	Fn9613(m, w, w)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		x = 0
		q = x
		r = v
		s = j
		t = j
		u = x
		goto c
	}
a:
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		o = k
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if f == d {
		o = k
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if L&1 != 0 {
		goto j
	}
	C = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(g == d)
	if g == d {
		h = D
		goto b
	}
	if g != 0 {
		C = g
		goto k
	}
	h = D
b:
	E = h
l:
	if E == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	o = P
d:
	i = *(*int32)(unsafe.Add(a, uint32(o-40)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = R
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = S
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	m.StepsLeft = b - 1
	F = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	m.StepsLeft = b - 1
	Fn11446(m, F)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn9671(m, l1, 0, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn9671(m, l1, 1, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn9671(m, l1, 2, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn9671(m, l1, 3, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto i
m:
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	p = ae
	goto g
j:
	y = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if y == 0 {
		goto n
	}
	z = y + 1
	l = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = z - 1
	A = 0
	B = base.B2i32(n != A)
	if n == A {
		h = B
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+288))
	O = *(*int32)(unsafe.Add(a, uint32(N+l)))
	if O != d {
		z = n
		l = l + 4
		goto o
	}
	h = B
	goto b
n:
	E = 0
	goto l
h:
	q = G
	r = 9
	s = e
	t = j
	u = 18
	goto c
}
func Fn3955(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, l, n, x, o, d, y, z, A, p, q, B, r, g, C int32
	var D, E, F, s, f, G, h, H, t, u, I, J, K, e, L, N int32
	var O, i, j, k, v, P int32
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 10
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto h
	}
	o = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	y = Fn3953(m, d, c+24, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	if l == 1 {
		goto j
	}
	h = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto k
	}
	u = 2
	m.StepsLeft = b - 1
	I = Fn9638(m, h, c+28, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = K
e:
	if base.B2i32(4294967196 < uint32(e-63))&base.B2i32(3 <= uint32(e+1)) == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn3941(m, l1, N, e)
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
c:
	v = 0
	m.StepsLeft = b - 1
	Fn9614(m, k, i, v, v, j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
h:
	n = 1
	m.StepsLeft = b - 1
	Fn9613(m, n, 2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		i = 0
		j = 0
		k = n
		goto c
	}
a:
	m.StepsLeft = b
	return
f:
	i = 1
	j = d
	k = o
	goto c
i:
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	if A != 0 {
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p == 10 {
		goto n
	}
	r = d
	g = p
o:
	switch g {
	case 0:
		s = 8631108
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
	F = Fn9609(m, g)
	a = m.M
	b = m.StepsLeft
	f = F
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8609137, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
n:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	r = q + 8
	g = B
	goto o
g:
	f = s
	goto d
q:
	s = 8679740
	goto g
p:
	f = 8694138
	goto d
r:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f = E + 16
	goto d
j:
	e = 10
	goto e
k:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	e = t
	goto e
l:
	i = u
	j = h
	k = 9
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 62
	m.StepsLeft = b - 1
	Fn9621(m, 2, 8961963, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3994(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, X, c, Y, x, Z, l, d, aa, ab, ac, y, z, ad, A, n int32
	var ae, af, ag, ah, B, i, ai, o, e, aj, ak, al, C, D, am, E int32
	var p, an, ao, ap, aq, F, j, ar, g, h, G, as, at, q, k, f int32
	var H, I, J, K, r, L, au, av, s, t, N, O, P, Q, R, S int32
	var u, T, U, V, aw, ax, ay, W, az, v, aA, aB int32
	w = 0
	X = m.G0
	c = X - 32
	m.G0 = c
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != 2 {
		goto h
	}
	l = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	aa = Fn3953(m, d, c+28, l)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto i
	}
	o = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	aj = Fn3953(m, e, c+24, o)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	if al != 0 {
		g = e
		h = o
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C == 10 {
		goto k
	}
	E = e
	p = C
l:
	switch p {
	case 0:
		F = 8631108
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
	aq = Fn9609(m, p)
	a = m.M
	b = m.StepsLeft
	j = aq
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn9620(m, 2, 8609137, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	g = e
	h = o
b:
	G = 0
	m.StepsLeft = b - 1
	Fn9614(m, 1, h, G, G, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn3992(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = *(*int32)(unsafe.Add(a, uint32(q)+4))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if f != H {
		goto p
	}
	J = 0
	K = J - f
	if K < f {
		goto q
	}
	r = K
r:
	L = r<<2 - 4
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	av = *(*int32)(unsafe.Add(a, uint32(q)+8))
	s = av + L
	t = L + au
	N = r + 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = N - 1
	if O <= 0 {
		u = J
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = 4
	if P == Q {
		s = s - R
		t = t - R
		N = O
		goto s
	}
	if uint32(P) < uint32(Q) {
		goto u
	}
	S = -1
v:
	u = S
t:
	T = 0
	if f < T {
		goto w
	}
	U = u
x:
	V = U
y:
	if V <= 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3942(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21656(m, 75565712, q, k)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	W = 75565712
	m.StepsLeft = b - 1
	Fn21602(m, W, W, 1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn21664(m, v, 75565668, 75565712)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21601(m, v, v, k)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
h:
	x = 2
	m.StepsLeft = b - 1
	Fn9613(m, x, x)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		g = w
		h = w
		goto b
	}
a:
	m.StepsLeft = b
	return
i:
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	if ac != 0 {
		g = d
		h = l
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if y == 10 {
		goto A
	}
	A = d
	n = y
B:
	switch n {
	case 0:
		B = 8631108
		goto g
	default:
	case 2:
		goto C
	case 3:
		goto D
	case 8:
		goto E
	}
	m.StepsLeft = b - 1
	ah = Fn9609(m, n)
	a = m.M
	b = m.StepsLeft
	i = ah
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8609137, c+16)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = d
	h = l
	goto b
A:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	n = ad
	goto B
g:
	i = B
	goto e
D:
	B = 8679740
	goto g
C:
	i = 8694138
	goto e
E:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	i = ag + 16
	goto e
k:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	p = am
	goto l
f:
	j = F
	goto c
n:
	F = 8679740
	goto f
m:
	j = 8694138
	goto c
o:
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	j = ap + 16
	goto c
p:
	if H < f {
		goto F
	}
	I = -1
G:
	V = I
	goto y
F:
	I = 1
	goto G
q:
	r = f
	goto r
u:
	S = 1
	goto v
w:
	U = T - u
	goto x
z:
	m.StepsLeft = b - 1
	Fn9621(m, 1, 9006310, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4002(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, c, g, u, e, v, w, i, x, y, z, h, A, j, k int32
	var B, C, l, n, o, p, q, r, s, D, E, f, F, G, H, I int32
	var J, K, L int32
	d = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(g) {
		goto e
	}
	if g == 0 {
		f = d
		goto b
	}
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch v - 4 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	i = 1
	m.StepsLeft = b - 1
	x = Fn9645(m, e, c+12, c+8, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	l = e
	n = i
	o = 28
h:
	p = l
	q = o
	r = n
	s = 9
i:
	m.StepsLeft = b - 1
	Fn9614(m, s, r, 0, q, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	F = Fn3948(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn3949(m, H-16, I, J, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
j:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = E
	goto b
e:
	m.StepsLeft = b - 1
	Fn9613(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		p = d
		q = d
		r = d
		s = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	if g != 2 {
		f = d
		goto b
	}
	h = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto k
	}
	k = 2
	m.StepsLeft = b - 1
	B = Fn9638(m, h, c+4, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto j
	}
	l = h
	n = k
	o = 0
	goto h
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	goto c
k:
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	f = j
	goto b
}
func Fn4142(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ae, af, F, ag, G int64
	var i, j, ah, q, H, c, r, s, t, u, ai, v, I, J, w, K int32
	var L, k, e, N, O, x, P, Q, l, R, S, d, T, y, z, A int32
	var aj, B, U, V, C, W, X, n, f, Y, Z, D, aa, o, g, ab int32
	var ac, p, ad, h, E int32
	if l1 != 0 {
		ae = *(*int64)(unsafe.Add(b, uint32(l0)+528))
		*(*int64)(unsafe.Add(b, uint32(l0)+528)) = ae + base.I64_extend_i32_u(l2)
		i = *(*int32)(unsafe.Add(b, uint32(l0)+512))
		j = 256 - i
		if uint32(l2) <= uint32(j) {
			if l2 != 0 {
				base.MemoryCopy(m, l0+i+256, l1, l2)
			} else {
			}
			ah = *(*int32)(unsafe.Add(b, uint32(l0)+512))
			E = ah + l2
		} else {
			q = l1 + l2
			H = *(*int32)(unsafe.Add(b, uint32(l0)+560))
			if H != 0 {
				c = H
			} else {
				c = l0 - -64
			}
			if i != 0 {
				r = l0 + 256
				if j != 0 {
					base.MemoryCopy(m, r+i, l1, j)
				} else {
				}
				s = l0 + 520
				t = *(*int32)(unsafe.Add(b, uint32(l0)+536))
				u = 4
				ai = *(*int32)(unsafe.Add(b, uint32(l0)+540))
				v = *(*int32)(unsafe.Add(b, uint32(s)))
				I = c + v<<3
				J = t - v
				if uint32(u) < uint32(J) {
					Q = r
					l = u
					R = I
					S = v
				} else {
					w = r
					K = u
					L = I
					k = J
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						m.StepsLeft = a - 1
						Fn4155(m, l0, w, L, k)
						b = m.M
						a = m.StepsLeft
						e = 0
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							if e != 64 {
								N = l0 + e
								af = *(*int64)(unsafe.Add(b, uint32(c+ai+e)))
								F = *(*int64)(unsafe.Add(b, uint32(N)))
								*(*int64)(unsafe.Add(b, uint32(N))) = (af ^ int64(uint64(F)>>47) ^ F) * 2654435761
								e = e + 8
								continue
							}
							break
							break
						}
						O = w + k<<6
						x = K - k
						if uint32(t) <= uint32(x) {
							w = O
							K = x
							L = c
							k = t
							continue
						}
						break
						break
					}
					P = 0
					*(*int32)(unsafe.Add(b, uint32(s))) = P
					Q = O
					l = x
					R = c
					S = P
				}
				if l != 0 {
					m.StepsLeft = a - 1
					Fn4155(m, l0, Q, R, l)
					b = m.M
					a = m.StepsLeft
					*(*int32)(unsafe.Add(b, uint32(s))) = l + S
				} else {
				}
				*(*int32)(unsafe.Add(b, uint32(l0)+512)) = 0
				d = l1 + j
			} else {
				d = l1
			}
			T = q - d
			if 257 <= T {
				y = l0 + 520
				z = *(*int32)(unsafe.Add(b, uint32(l0)+536))
				A = int32(uint32(d^-1+q) >> 6)
				aj = *(*int32)(unsafe.Add(b, uint32(l0)+540))
				B = *(*int32)(unsafe.Add(b, uint32(y)))
				U = c + B<<3
				V = z - B
				if uint32(A) < uint32(V) {
					o = d
					g = A
					ab = U
					ac = B
				} else {
					C = d
					W = A
					X = U
					n = V
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						m.StepsLeft = a - 1
						Fn4155(m, l0, C, X, n)
						b = m.M
						a = m.StepsLeft
						f = 0
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							if f != 64 {
								Y = l0 + f
								ag = *(*int64)(unsafe.Add(b, uint32(c+aj+f)))
								G = *(*int64)(unsafe.Add(b, uint32(Y)))
								*(*int64)(unsafe.Add(b, uint32(Y))) = (ag ^ int64(uint64(G)>>47) ^ G) * 2654435761
								f = f + 8
								continue
							}
							break
							break
						}
						Z = C + n<<6
						D = W - n
						if uint32(z) <= uint32(D) {
							C = Z
							W = D
							X = c
							n = z
							continue
						}
						break
						break
					}
					aa = 0
					*(*int32)(unsafe.Add(b, uint32(y))) = aa
					o = Z
					g = D
					ab = c
					ac = aa
				}
				if g != 0 {
					m.StepsLeft = a - 1
					Fn4155(m, l0, o, ab, g)
					b = m.M
					a = m.StepsLeft
					*(*int32)(unsafe.Add(b, uint32(y))) = g + ac
					p = o + g<<6
				} else {
					p = o
				}
				base.MemoryCopy(m, l0+448, p+-64, int32(64))
				ad = p
				h = q - p
			} else {
				ad = d
				h = T
			}
			if h == 0 {
				E = h
			} else {
				base.MemoryCopy(m, l0+256, ad, h)
				E = h
			}
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+512)) = E
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4196(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, E, f, F, G, o, p, H, q, g, I, J, r, s, K int32
	var h, L, N, t, u, v, O, d, w, x, P, Q, i, j, R, y int32
	var z, k, l, n, A, B, C, D, S int32
	c = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(e-5) <= 4294967292 {
		goto g
	}
	f = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if F == 6 {
		goto h
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn9631(m, f, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == 0 {
		y = f
		z = o
		goto c
	}
	q = p
i:
	g = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if I == 6 {
		goto j
	}
	r = 2
	m.StepsLeft = a - 1
	s = Fn9631(m, g, r)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s == 0 {
		y = g
		z = r
		goto c
	}
	h = s
k:
	L = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if e == 2 {
		i = c
		j = c
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch N - 2 {
	case 0:
		goto l
	case 1:
		d = 1
		goto e
	default:
	}
	t = 3
	u = l0 + 80
	m.StepsLeft = a - 1
	v = Fn9635(m, u, t)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if v == 2 {
		k = u
		l = 2
		n = t
		goto b
	}
	d = base.B2i32(v != 0)
e:
	w = 4
	if e != w {
		i = d
		j = c
		goto d
	}
	x = l0 + 96
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if P != 7 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(b, uint32(x)))
	i = d
	j = Q
d:
	m.StepsLeft = a - 1
	Fn4193(m, l1, q, h+16, L, i, 1, j)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn9614(m, D, C, 0, B, A)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn9613(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		A = c
		B = c
		C = c
		D = 1
		goto f
	}
a:
	m.StepsLeft = a
	return
b:
	A = k
	B = l
	C = n
	D = 9
	goto f
c:
	k = y
	l = 4
	n = z
	goto b
h:
	G = *(*int32)(unsafe.Add(b, uint32(f)))
	q = G
	goto i
j:
	J = *(*int32)(unsafe.Add(b, uint32(g)))
	h = J
	goto k
l:
	d = 0
	goto e
m:
	k = x
	l = 6
	n = w
	goto b
}
func Fn4233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, i, f, s, j, d, k, g, h, l, n, t, u, o, p int32
	var e, q int32
	_ = t
	r = m.G0
	c = r - 32
	m.G0 = c
	i = -1
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	m.StepsLeft = a - 1
	f = Fn13617(m, 21769504, l3)
	b = m.M
	a = m.StepsLeft
	if f == i {
		goto d
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(b, _consts[17])) = d
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	k = base.B2i32(l2 != d)
	g = d
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k&1 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 8
	if h != 0 {
		goto f
	}
	l = 0
g:
	if h != 0 {
		goto h
	}
	n = 0
i:
	m.StepsLeft = a - 1
	t = Fn13630(m, f, l, n, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if o == 8 {
		goto b
	}
	k = base.B2i32(h != 0)
	g = int32(uint32(8-o)>>2) + g
	goto e
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return q
d:
	s = *(*int32)(unsafe.Add(b, _consts[17]))
	if s == 28 {
		goto k
	}
	j = 1
l:
	q = j
	goto c
k:
	j = 2
	goto l
m:
	p = *(*int32)(unsafe.Add(b, _consts[17]))
	if 2 <= uint32(p) {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	e = 0
a:
	m.StepsLeft = a - 1
	Fn26300(m, f)
	b = m.M
	a = m.StepsLeft
	q = e
	goto c
b:
	goto m
f:
	l = c + 20
	goto g
h:
	n = c + 16
	goto i
j:
	m.StepsLeft = a
	return 0
o:
	e = 6
	goto a
n:
	switch p - 25 {
	case 0:
	default:
		goto o
	case 3:
		e = 5
		goto a
	}
	e = 4
	goto a
}
func Fn4392(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, c, r, s, t, u, h, v, w, x, d, i, y, e, j int32
	var z, k, l, A, B, C, D, E, F, f, n, G, H, I, J, K int32
	var o, p, L, N int32
	_, _ = E, L
	g = 0
	q = m.G0
	c = q - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = g
	m.StepsLeft = b - 1
	Fn4266(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 76
	if t == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	v = Fn9652(m, s, h, 8882378, c)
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
	i = d - 32
	m.StepsLeft = b - 1
	Fn4266(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d-24)))
	if e == 0 {
		goto e
	}
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25677816
	l = c + 12
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+88))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn23027(m, l, C+4)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = d - 28
	m.StepsLeft = b - 1
	n = Fn4390(m, l, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[19])) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < I {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if K&64 != 0 {
		goto g
	}
	o = 262
h:
	p = o
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	m.StepsLeft = b - 1
	L = Fn23021(m, c+12)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = c + 80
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
	Fn12111(m, j, 8549356, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn4274(m, i, 8954613)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = k
	goto i
g:
	o = 6
	goto h
}
func Fn4516(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, l, c, n, o, p, q, h, r, s, t, u, i, v, w, d int32
	var j, x, e, k, y, z, f, A, B, C, D, E, F, G int32
	var H float64
	g = 0
	l = m.G0
	c = l - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	m.StepsLeft = b - 1
	Fn4266(m, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 44
	if p == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	r = Fn9652(m, o, h, 8634812, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 24 <= uint32(t) {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	j = d - 16
	m.StepsLeft = b - 1
	Fn4266(m, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)+32))
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f = d - 12
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+44))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, float64, int32, int32) int32)(m, e, H, z, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[19])) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = l0 + 16
	goto d
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if u == 8 {
		goto h
	}
	i = 3
i:
	m.StepsLeft = b - 1
	Fn9621(m, i, 8765795, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
h:
	i = 2
	goto i
f:
	k = 0
	m.StepsLeft = b - 1
	Fn12111(m, k, 8565796, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn4274(m, j, 8793761)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4534(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, o, c, p, q, r, s, t, h, i, u, v, w, e, j, x int32
	var d, k, y, z, A, B, C, D, l, f, E, F, G, H, I, J int32
	var K, n int32
	var L float64
	g = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4266(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	h = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = c + h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 23
	if s == 8 {
		goto c
	}
	i = 0
d:
	m.StepsLeft = b - 1
	u = Fn9652(m, r, i, 9053393, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	j = e - 16
	m.StepsLeft = b - 1
	Fn4266(m, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if d == 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if z == 1 {
		goto f
	}
	L = *(*float64)(unsafe.Add(a, uint32(c)+24))
	f = e - 12
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+104))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, float64, int32) int32)(m, d, L, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[19])) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < J {
		goto g
	}
	if G != 0 {
		goto h
	}
	n = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	i = l0 + h
	goto d
e:
	k = 0
	m.StepsLeft = b - 1
	Fn12111(m, k, 8565796, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+108))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto j
	}
	l = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto b
j:
	l = 3
	goto k
g:
	m.StepsLeft = b - 1
	Fn4274(m, j, 8757928)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	n = 3
	goto i
}
func Fn4611(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, i, p, q, r, s, t, g, u, j, v, h, w int32
	var x, y, z, k, e, f, A, l, B, C, D int32
	_, _, _, _ = p, r, w, C
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b - 1
	d = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	m.StepsLeft = b - 1
	r = Fn11476(m, d, 8768451, 5, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0-16))))
	if t == 0 {
		goto d
	}
	g = l0 - 24
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0-15))))
	if u == 0 {
		h = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
	h = g
b:
	m.StepsLeft = b - 1
	w = Fn11476(m, d, 8425157, 4, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(y-4)))
	k = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	e = Fn26286(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn9574(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	l = f + 16
	if e != 0 {
		goto e
	}
f:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	C = Fn11476(m, d, 8706877, 4, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	m.StepsLeft = b - 1
	p = Fn11476(m, d, 8768451, 5, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	h = c
	goto b
e:
	base.MemoryCopy(m, l, k, e)
	goto f
}
func Fn4718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, z, A, V, B, C, g, D, h, i, j, d, E, k, l int32
	var n, F, o, p, q, e, G, r, s, t, H, u, W, v, X, Y int32
	var I, Z, J, K, L, aa, ab, N, f, w, O, x, ac, y, ad, ae int32
	var P, af, Q, R, S, T, ag int32
	_, _ = X, ad
	m.StepsLeft = b - 1
	U = Fn26286(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn11433(m, l1, l2, U)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z == 10 {
		goto f
	}
	B = c
	C = z
g:
	if C&255 != 6 {
		goto h
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if base.B2i32(g == 0)|base.B2i32(g != D) != 0 {
		k = g
		l = D
		goto a
	}
	h = l2 + 1
	i = 8730661
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if d == 0 {
		k = d
		l = j
		goto a
	}
	E = 1
	if d == j {
		h = h + E
		i = i + E
		goto i
	}
	k = d
	l = j
a:
	if k-l == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if base.B2i32(n == 0)|base.B2i32(n != F) != 0 {
		r = n
		s = F
		goto c
	}
	o = l2 + 1
	p = 8789553
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if e == 0 {
		r = e
		s = q
		goto c
	}
	G = 1
	if e == q {
		o = o + G
		p = p + G
		goto j
	}
	r = e
	s = q
c:
	if r-s == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = H + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(W) {
		J = t
		K = u
		L = H
		goto l
	}
	v = u
m:
	m.StepsLeft = b - 1
	X = Fn11965(m, l0, v, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = I
	K = v
	L = Z
l:
	aa = 95
	*(*uint8)(unsafe.Add(a, uint32(J+L)+16)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = K
b:
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	f = *(*int32)(unsafe.Add(a, uint32(N)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		goto n
	}
	y = f
o:
	m.StepsLeft = b - 1
	ad = Fn11965(m, l0, y, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = y
	R = P
	S = af
p:
	if f != 0 {
		goto q
	}
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = Q
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return 1
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	C = V
	goto g
h:
	m.StepsLeft = b
	return -1
k:
	v = 1
	goto m
d:
	m.StepsLeft = b
	return 0
n:
	O = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = O + f
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(ac) {
		Q = x
		R = w
		S = O
		goto p
	}
	y = x
	goto o
q:
	T = 16
	base.MemoryCopy(m, R+S+T, N+T, f)
	goto r
}
func Fn4739(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, c, l, n, t, e, u, v, o, w, x, y, g, z, p int32
	var q, r, A, h, i, j, k, B, f, C, D, E, F, G int32
	_ = F
	d = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch u - 4 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	o = 1
	m.StepsLeft = b - 1
	w = Fn9645(m, e, c+12, c+8, o)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto c
	}
	h = 9
	i = e
	j = 28
	k = o
d:
	m.StepsLeft = b - 1
	Fn9614(m, h, k, 0, j, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	F = Fn4737(m, C, D, E, l1, f, 1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	f = base.B2i32(r != 0)
	goto b
j:
	f = 0
	goto b
e:
	n = 1
	m.StepsLeft = b - 1
	Fn9613(m, n, 2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = n
		i = d
		j = 0
		k = d
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	g = 1
	if l == g {
		f = g
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch z - 2 {
	case 0:
		goto j
	case 1:
		f = g
		goto b
	default:
	}
	p = 2
	q = l0 - -64
	m.StepsLeft = b - 1
	r = Fn9635(m, q, p)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if r != 2 {
		goto i
	}
	h = 9
	i = q
	j = p
	k = 2
	goto d
g:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	goto c
}
func Fn4784(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, c, z, h, i, j, A, e, B, C, k, l, D, n, f int32
	var E, o, p, F, G, q, r, s, t, u, v, w, H, I, g, J int32
	var K, L, N, x, O int32
	d = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn4266(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto f
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn9631(m, e, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto c
	}
	q = e
	r = k
	s = 4
g:
	t = 9
	u = s
	v = q
	w = r
h:
	m.StepsLeft = b - 1
	Fn9614(m, t, w, 0, u, v)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	J = Fn22884(m, g, n+16, c+8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[19])) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < N {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto d
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = I
	goto b
e:
	j = 1
	m.StepsLeft = b - 1
	Fn9613(m, j, 2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	t = j
	u = 0
	v = d
	w = d
	goto h
c:
	if i == 1 {
		g = 0
		goto b
	}
	f = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto k
	}
	p = 2
	m.StepsLeft = b - 1
	F = Fn9638(m, f, c+12, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto j
	}
	q = f
	r = p
	s = 0
	goto g
f:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	n = C
	goto c
k:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	g = o
	goto b
i:
	x = 0
	m.StepsLeft = b - 1
	Fn4268(m, x, x)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
}
func Fn4822(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var o, d, p, q, r, g, a, h, i, s, j, t, u, v, e, w int32
	var f, k, l, n int32
	o = m.G0
	d = o - 16
	m.G0 = d
	m.StepsLeft = b - 1
	Fn4266(m, 0)
	c = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn4772(m, l0, d+12)
	c = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == -1 {
		goto d
	}
	g = 0
	a = *(*int32)(unsafe.Add(c, uint32(d)+12))
	if a <= 159 {
		goto e
	}
	if uint32(a) <= 55295 {
		goto f
	}
	if uint32(a) <= 65535 {
		goto g
	}
	if 1114111 < uint32(a) {
		e = 4876
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[23]))))
	v = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&126+u<<1)+uint32(_consts[24]))))
	e = a&31 + v<<2
a:
	w = int32(*(*uint16)(unsafe.Add(c, uint32(e<<1)+uint32(_consts[24]))))
	f = base.B2i32(w&31 == 16)
c:
	k = f
h:
	if k != 0 {
		goto i
	}
	l = 2
j:
	n = l
k:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = n
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	n = 1
	goto k
e:
	if 159 < uint32(a) {
		f = g
		goto c
	}
	h = a - 32
	if uint32(h) < 95 {
		f = g
		goto c
	}
	i = 14
	k = base.B2i32(uint32(h) < 4294967273) | base.B2i32(uint32(a-i) < uint32(i))
	goto h
f:
	s = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[24]))))
	e = a&31 + s<<2
	goto a
g:
	if uint32(a) < 56320 {
		goto l
	}
	j = 0
m:
	t = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&268435454+j)+uint32(_consts[24]))))
	e = a&31 + t<<2
	goto a
l:
	j = 640
	goto m
i:
	l = 3
	goto j
}
func Fn4941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, r, f, s, t, u, v, g, w, x, k, l, h, y, n int32
	var z, i, A, B, j, o, C, D, p, c, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var d int32
	_ = T
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn4942(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	h = Fn4994(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if n == 10 {
		goto g
	}
	j = h
	o = n
h:
	if o != 1 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if C != 2 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = 2
	c = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != p {
		goto j
	}
k:
	if base.B2i32(uint32(p) <= uint32(c)) == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5049(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	K = Fn4994(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn4998(m, l0, 21812436, 3231, l, 24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 3229
	d = 1
c:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = Z
	d = 1
	goto c
b:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	d = 1
	goto c
f:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	f = Fn4994(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if t != 28 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(g)+28))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+51)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	d = k
	goto c
m:
	m.StepsLeft = b - 1
	u = Fn5052(m, l0, f, 8486233)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	goto n
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 3228
	d = 1
	goto c
g:
	m.StepsLeft = b - 1
	Fn4995(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn4994(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+56))
	j = i
	o = B
	goto h
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+c))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[25]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[25]))))
	if F == H {
		c = c + 1
		goto i
	}
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	m.StepsLeft = b - 1
	T = Fn4908(m, Q, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, s, g, l, c, d, t, u, e, v, n, f, w, x, o, y int32
	var p, q, z, h, A, B, C, D, i, E, F, G, H, I, J, K int32
	var j, L, r int32
	_ = J
	m.StepsLeft = a - 1
	k = Fn5097(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k != 0 {
		r = k
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = l1 - -64
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l)))
	if c == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	d = Fn5066(m, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
i:
	j = 0
j:
	if j == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn5075(m, l0, j)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = c + 68
	goto f
c:
	m.StepsLeft = a
	return r
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
d:
	j = d
	goto j
h:
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = u
	e = *(*int32)(unsafe.Add(b, uint32(c)+56))
	v = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if g == v {
		h = e
		goto e
	}
	if e != 37 {
		goto l
	}
	n = 0
m:
	if 36 < uint32(e) {
		goto n
	}
	f = e*40 + 21818224
o:
	if f == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(f)+28))
	if uint32(w) < 37 {
		h = e
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)+96))
	o = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if 17 <= uint32(o) {
		goto p
	}
	p = f
q:
	m.StepsLeft = a - 1
	q = Fn5067(m, x, p, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	h = q
e:
	*(*int32)(unsafe.Add(b, uint32(d)+56)) = h
	m.StepsLeft = a - 1
	A = Fn5097(m, d, c, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+60))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(g)+84))
	m.StepsLeft = a - 1
	i = Fn4906(m, D, 8)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+60)) = i
	if i == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+60))
	G = *(*int32)(unsafe.Add(b, uint32(g)+88))
	m.StepsLeft = a - 1
	H = Fn4916(m, i, F, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto d
	}
b:
	m.StepsLeft = a - 1
	J = Fn5068(m, d)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
l:
	n = e
	goto m
n:
	f = n
	goto o
p:
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	p = y
	goto q
k:
	r = 2
	goto c
}
func Fn5200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, e, r, s, f, i, t, g, j, u, v, w, x, h int32
	var k, y, l, n, z, o, A, B, C, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = q
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(d) <= 127 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn26561(m, d, -127488, 58346000, 65511, 63744, 58275520, 55204, -16426, 58265376, 8212, -322, 58263472, 945, 161, 13277)
	a = m.M
	b = m.StepsLeft
	if f == 65535 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(x) < uint32(h+2) {
		goto a
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + k
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 190
	n = base.I32_div_u_s(f&65535, l)
	z = n - 127
	*(*uint8)(unsafe.Add(a, uint32(y+h))) = uint8(z)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + k
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = f - n*l + 65
	*(*uint8)(unsafe.Add(a, uint32(o+A))) = uint8(B)
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = C + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	c = p
	goto c
g:
	m.StepsLeft = b
	return 15
d:
	m.StepsLeft = b
	return 0
a:
	goto g
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == r {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(d)
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(t) < uint32(g+j) {
		goto a
	}
	if g != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto b
h:
	m.StepsLeft = b
	return 1
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+j, i, g)
	goto j
}
func Fn5375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, n, o, p, q, d, r, s, t, u, v, w int32
	var x, y, e, z, A, B, f, C, D, c, E, F, G, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if h == 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = 4
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d != 62 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3647
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn5054(m, r, l1, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if x&16 == 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if z&1 != 0 {
		goto h
	}
	f = e
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto j
	}
	base.MemoryFill(m, c, int32(0), int32(48))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = G
	m.StepsLeft = b
	return l1 + 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l1
	goto d
b:
	m.StepsLeft = b
	return g
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3684
	g = l1
	goto b
e:
	if d != 45 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3683
	m.StepsLeft = b
	return l1 + 1
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn5340(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn5341(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = B
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F != 0 {
		g = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
}
func Fn5995(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, e, w, x, d, o, y, z, A, B, c, C, D, p, E, q int32
	var F, G, H, I, J, K, L, N, r, O, P, f, Q, R, S, T int32
	var U, h, s, i, j, k, g, t, l, n, V, W, u, X, Y int32
	v = m.G0
	e = v - 16
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = d - 24
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y == 0 {
		goto g
	}
	c = d - 88
	m.StepsLeft = b - 1
	C = Fn5966(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if E == 0 {
		goto c
	}
	f = d - 80
	Q = int32(*(*uint16)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	S = *(*int32)(unsafe.Add(a, uint32(p)+40))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto h
	}
	u = d - 74
	X = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	Y = X & 65534
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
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
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8769681, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, c, q, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if K != 0 {
		goto i
	}
j:
	r = d - 74
	O = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	P = O & 65534
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	m.StepsLeft = b - 1
	L = Fn5994(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto c
	}
	goto j
h:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if base.B2i32(h == 0)|base.B2i32(h != s) != 0 {
		l = h
		n = s
		goto d
	}
	i = f + 1
	j = 8994529
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if g == 0 {
		l = g
		n = k
		goto d
	}
	t = 1
	if g == k {
		i = i + t
		j = j + t
		goto k
	}
	l = g
	n = k
d:
	if l-n != 0 {
		goto l
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5930(m, V, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6044(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, g, v, w, x, y, z, c, A, B, h, C, D, E, F, G int32
	var l, H, n, I, o, J, K, L, N, i, p, j, O, q, P, Q int32
	var d, f, e, R, r, s, t, S, T, U, k int32
	_, _ = F, R
	u = m.G0
	g = u - 16
	m.G0 = g
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if v&1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	y = Fn9582(m, 1, 52)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
d:
	A = 123
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	h = Fn6045(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn5932(m, l1, 1000, 6)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[29]))
	if n != 0 {
		goto f
	}
g:
	o = l | 64
h:
	m.StepsLeft = b - 1
	J = Fn14171(m, h, c, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9526(m, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if J != 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(i)+376)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+372)) = 4177
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if p != 0 {
		goto j
	}
k:
	if l1 != 0 {
		goto l
	}
	d = 60000
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(f)+464)) = e
	R = base.B2i32(e < d)
	if e < d {
		goto n
	}
	r = e
o:
	*(*int32)(unsafe.Add(a, uint32(f)+508)) = r
	if e < d {
		goto p
	}
	s = 0
q:
	*(*int32)(unsafe.Add(a, uint32(f)+460)) = s
	if e < d {
		goto r
	}
	t = 0
s:
	*(*int32)(unsafe.Add(a, uint32(f)+456)) = t
	S = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	U = T | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(U)
	k = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22948448
	m.G0 = g + 16
	m.StepsLeft = b
	return k
c:
	m.StepsLeft = b - 1
	w = Fn9603(m, 1, 52)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		c = w
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	D = *(*int32)(unsafe.Add(a, _consts[30]))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	m.StepsLeft = b - 1
	F = Fn10179(m, D, 0, 8527272, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 0
	goto b
f:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if I != 0 {
		o = l
		goto h
	}
	goto g
i:
	m.StepsLeft = b - 1
	Fn6037(m, l0, 0, 8824086, 936)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
	goto b
j:
	j = p
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+152)) = uint8(O)
	q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if q != 0 {
		j = q
		goto t
	}
	goto k
l:
	m.StepsLeft = b - 1
	P = Fn5932(m, l1, 2, 60)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = P * 1000
	goto m
n:
	r = d
	goto o
p:
	s = f
	goto q
r:
	t = 8599
	goto s
}
func Fn6191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, t, u, v, w, e, x, y, k, z, i, A, B, f, C int32
	var D, l, j, E, n, o, h, F, g, G, H, p, q, r, I, c int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l5 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	t = Fn26295(m, l0, 8564508)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn6211(m, l0, l1, l2, base.B2i32(t == 0), l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		c = 0
		goto a
	}
	if l5 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l5)))
	if w == 0 {
		goto c
	}
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto e
b:
	m.StepsLeft = b
	return 0
c:
	e = -1
	m.StepsLeft = b - 1
	x = Fn9099(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn9468(m, l0, 8825886, 18, d+12, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if k == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto g
	}
	n = l1
	o = l0
h:
	m.StepsLeft = b - 1
	h = Fn6215(m, k, o, n, l2, l4, l5)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		c = h
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if G&64 != 0 {
		c = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		c = h
		goto a
	}
	q = g
	r = h
i:
	m.StepsLeft = b - 1
	Fn9526(m, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	c = r
	goto a
f:
	i = 0
	if base.B2i32(l3&8 == i)|base.B2i32(l5 == i) == i {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		c = e
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if C&64 != 0 {
		c = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	l = D - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l == 0 {
		q = f
		r = e
		goto i
	}
	c = e
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	m.StepsLeft = b - 1
	A = Fn12086(m, l5, 0, 9046322, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto k
g:
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = E
	o = j + 16
	goto h
}
func Fn6217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, c, H, t, u, k, g, l, h, n, v, I, J, o, w, x int32
	var y, p, q, K, L, N, z, A, i, r, O, P, B, j, Q, s int32
	var C, f, d, R, D, E, F, S, T, U, V, e int32
	G = m.G0
	c = G - 16
	m.G0 = c
	if l5 != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	H = Fn26286(m, l0)
	b = m.M
	a = m.StepsLeft
	if H != l1 {
		e = 0
		goto a
	}
	t = 8998734
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if u != 0 {
		goto g
	}
	y = t
h:
	p = y
	q = 0
c:
	m.StepsLeft = a - 1
	K = Fn26168(m, q)
	b = m.M
	a = m.StepsLeft
	L = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	N = Fn26168(m, L)
	b = m.M
	a = m.StepsLeft
	z = K - N
	if z != 0 {
		goto i
	}
	A = 7
j:
	i = l0 + A
	if z != 0 {
		goto k
	}
	r = l1 - 7
l:
	m.StepsLeft = a - 1
	O = Fn6210(m, i, r, c+12, c+8, l3, l4, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if O != -1 {
		s = B
		goto d
	}
	if B == -1 {
		s = 0
		goto d
	}
	j = 0
	if l5 == j {
		e = j
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if Q != 0 {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = i
	e = j
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
e:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 0
	goto f
g:
	k = l0 + 1
	g = t
	l = 6
	h = u
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	v = 0
	if base.B2i32(n == v)|base.B2i32(l == v) != 0 {
		p = g
		q = h
		goto c
	}
	if h != n {
		goto n
	}
o:
	o = 1
	w = g + o
	x = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if x != 0 {
		k = k + o
		g = w
		l = l - o
		h = x
		goto m
	}
	y = w
	goto h
n:
	m.StepsLeft = a - 1
	I = Fn26168(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	J = Fn26168(m, n)
	b = m.M
	a = m.StepsLeft
	if I != J {
		p = g
		q = h
		goto c
	}
	goto o
i:
	A = 0
	goto j
k:
	r = l1
	goto l
b:
	m.StepsLeft = a
	return 0
d:
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = C - i + s
	m.StepsLeft = a - 1
	d = Fn9574(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	D = d + 16
	if f != 0 {
		goto p
	}
q:
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(f+D))) = uint8(E)
	if l2 == E {
		e = d
		goto a
	}
	F = s + C
	S = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if S != 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(b, _consts[31]))
	*(*int32)(unsafe.Add(b, uint32(l2))) = V
	e = d
	goto a
p:
	base.MemoryCopy(m, D, i, f)
	goto q
r:
	m.StepsLeft = a - 1
	T = Fn6216(m, F, r-f, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = T
	e = d
	goto a
}
func Fn6327(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, t, f, g, u, h, n, v, o, w, d int64
	var x, c, p, q, i, y, z, A, B, r, j, k, C, D, E, F int32
	var s, G, H int32
	e = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = 0
	l = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, c+16, p)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[11]))
	if A != 0 {
		d = e
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(c)+16))
	f = t<<(uint(base.I64_extend_i32_u(i<<3))%64) | l
	B = *(*int32)(unsafe.Add(b, uint32(c)+24))
	r = B + i
	if uint32(r) < 8 {
		i = r
		l = f
		goto c
	}
	if l1 == -1 {
		goto d
	}
	g = l1 + 1
	if g&l1 == 0 {
		goto e
	}
	u = base.I64_rem_u_s(int64(-1), g)
	j = 0
	h = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint64(-2-u) < uint64(h) {
		goto g
	}
	w = base.I64_rem_u_s(h, g)
	d = w
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	d = f
	goto a
e:
	d = l1 & f
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = 50
	G = *(*int32)(unsafe.Add(b, _consts[32]))
	m.StepsLeft = a - 1
	Fn12111(m, G, 8475096, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	d = e
	goto a
g:
	if j == 50 {
		goto h
	}
	k = 0
	n = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	m.T0[C].(func(*base.Module, int32, int32))(m, c+16, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, _consts[11]))
	if E != 0 {
		d = e
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(c)+16))
	o = v<<(uint(base.I64_extend_i32_u(k<<3))%64) | n
	F = *(*int32)(unsafe.Add(b, uint32(c)+24))
	s = F + k
	if uint32(s) < 8 {
		k = s
		n = o
		goto i
	}
	j = j + 1
	h = o
	goto f
}
func Fn6341(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, c, t, u, v, l, w, x, y, z, d, e, n, f int32
	var g, o, h, i, j, p int32
	var A, B, k int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = m.G0
	c = s - 16
	m.G0 = c
	t = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if t == 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	l = 8
	m.StepsLeft = b - 1
	w = Fn6336(m, c+l, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto d
	}
	m.StepsLeft = b - 1
	B = Fn6337(m, 75568958)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = B
e:
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[33])) = uint8(z)
	d = base.I32_wrap_i64(k)
	e = base.I32_wrap_i64(int64(uint64(k) >> 32))
f:
	n = base.I32_div_s(e, int32(52774))
	f = (e+n*-52774)*40692 + n*-3791
	if f < 0 {
		goto g
	}
	g = f
h:
	*(*int32)(unsafe.Add(a, _consts[35])) = g
	o = base.I32_div_s(d, int32(53668))
	h = (d+o*-53668)*40014 + o*-12211
	if h < 0 {
		goto i
	}
	i = h
j:
	*(*int32)(unsafe.Add(a, _consts[34])) = i
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	j = i - g
	if j <= 0 {
		goto k
	}
	p = j
l:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_mul(base.F64_convert_i64_u(base.I64_extend_i32_s(p)), float64(4.656613e-10))
	m.StepsLeft = b
	return
b:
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
c:
	u = *(*int32)(unsafe.Add(a, _consts[34]))
	v = *(*int32)(unsafe.Add(a, _consts[35]))
	d = u
	e = v
	goto f
d:
	A = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = A
	goto e
g:
	g = f + 2147483399
	goto h
i:
	i = h + 2147483563
	goto j
k:
	p = j + 2147483562
	goto l
}
func Fn6345(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, c, e, w, x, j, k, y, f, z, A, l, B, C, g int32
	var D, n, o, E, F, G, d, h, H, I, J, K, p, q, r, s int32
	var t, u, L int32
	i = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == i {
		goto e
	}
	j = 1
	if base.B2i32(e != j)&base.B2i32(uint32(e) < 3) == 0 {
		goto f
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 4 {
		goto g
	}
	l = 1
	m.StepsLeft = b - 1
	B = Fn9638(m, f, c+12, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		p = f
		q = l
		goto c
	}
h:
	g = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto i
	}
	o = 2
	m.StepsLeft = b - 1
	E = Fn9638(m, g, c+8, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		p = g
		q = o
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = G
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d < h {
		goto k
	}
	m.StepsLeft = b - 1
	J = Fn6340(m, h, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	w = Fn6338(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(w) >> 1)
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	u = 0
	m.StepsLeft = b - 1
	Fn9614(m, s, t, u, u, r)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
f:
	k = 2
	m.StepsLeft = b - 1
	Fn9613(m, k, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = 0
	s = j
	t = i
	goto d
c:
	r = p
	s = 9
	t = q
	goto d
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	d = n
	goto j
k:
	m.StepsLeft = b - 1
	H = Fn6340(m, d, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto b
}
func Fn6514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, e, i, x, y, d, l, z, n, o, A, B, j int32
	var C, D, E, F, k, f, p, G, g, h, H, q, r, s, I, J int32
	var K, L, N, O, P, Q, t int32
	_ = P
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	e = w
	i = v * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+20)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&4 != 0 {
		goto h
	}
i:
	if l1 == base.B2i32(l&16 == 0) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&16 != 0 {
		goto j
	}
	if o&512 != 0 {
		k = 0
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+32))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	k = E + (F-32)&-16
d:
	f = k
k:
	if f == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if p == 0 {
		goto a
	}
	if p == 10 {
		goto l
	}
	g = f
m:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if q&65280 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if r&15 != 8 {
		goto n
	}
	s = 0
o:
	if s == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn12040(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if K == 11 {
		goto q
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	P = Fn11469(m, O, y, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
a:
	t = 24
	e = e + t
	i = i - t
	goto g
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	goto r
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if z != l0 {
		goto a
	}
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(n)+36))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	j = A + B<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if C != 12 {
		k = j
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	f = D
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	g = G + 8
	goto m
n:
	s = r & 128
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	goto e
b:
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	L = Fn10205(m, c, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn6619(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, N, v, O, e, c, P, i, f, Q, w, x, j, k, y int32
	var z, R, S, A, g, B, h, C, T, l, U, D, E, V, W, F int32
	var X, Y, n, G, Z, o, p, q, r, s, aa, H, I, J, K, ab int32
	var ac, L, t int32
	d = 0
	u = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != u {
		goto g
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[36]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 8 {
		goto h
	}
	n = c
i:
	G = 1
	if n == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = 3
	p = G
	q = e
	r = Z + 16
	s = 0
b:
	m.StepsLeft = b - 1
	Fn9614(m, o, p, r, s, q)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
k:
	H = 2
	I = *(*int32)(unsafe.Add(a, uint32(D)))
	if I == 0 {
		t = H
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	if J == 0 {
		t = H
		goto e
	}
	K = 2
	ab = *(*int32)(unsafe.Add(a, uint32(l-8)))
	ac = *(*int32)(unsafe.Add(a, uint32(J+base.B2i32(ab != 1)<<(uint(K)%32))))
	if ac != 0 {
		goto l
	}
	L = K
m:
	t = L
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	goto d
g:
	v = 1
	m.StepsLeft = b - 1
	Fn9613(m, v, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		o = u
		p = d
		q = d
		r = d
		s = 0
		goto b
	}
c:
	m.StepsLeft = b
	return
h:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		l = i
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f == c {
		l = i
		goto f
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Q&1 != 0 {
		goto n
	}
	A = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(g == c)
	if g == c {
		h = B
		goto a
	}
	if g != 0 {
		A = g
		goto o
	}
	h = B
a:
	C = h
p:
	if C == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	l = T
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(U-16)))
	if D != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	if E != 0 {
		goto r
	}
s:
	F = 0
	m.StepsLeft = b - 1
	Fn12111(m, F, 8466016, F)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	m.StepsLeft = b
	return
q:
	Y = *(*int32)(unsafe.Add(a, _consts[36]))
	n = Y
	goto i
n:
	w = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if w == 0 {
		goto t
	}
	x = w + 1
	j = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = x - 1
	y = 0
	z = base.B2i32(k != y)
	if k == y {
		h = z
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+288))
	S = *(*int32)(unsafe.Add(a, uint32(R+j)))
	if S != c {
		x = k
		j = j + 4
		goto u
	}
	h = z
	goto a
t:
	C = 0
	goto p
r:
	V = *(*int32)(unsafe.Add(a, uint32(E)+16))
	W = *(*int32)(unsafe.Add(a, _consts[37]))
	if V == W {
		goto d
	}
	goto s
j:
	o = 9
	p = G
	q = e
	r = d
	s = 18
	goto b
l:
	L = 3
	goto m
}
func Fn6664(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, s, c, h, t, u, i, v, w, x, y, j, z int32
	var k, l, A, B, f, C, D, d, g, E, n, F, G, H, I, J int32
	var K, o int32
	_ = J
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if c == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	w = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if y&1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if j == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[38]))
	k = *(*int32)(unsafe.Add(a, uint32(z+j)))
	if k != 0 {
		goto i
	}
d:
	m.StepsLeft = b - 1
	A = Fn9653(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
e:
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d = D
	g = C * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if E == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if F&64 == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+20)))
	m.StepsLeft = b - 1
	Fn6663(m, c, G, n, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	J = Fn11486(m, I, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	o = 24
	d = d + o
	g = g - o
	goto j
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	if h != 0 {
		goto k
	}
l:
	i = 0
	m.StepsLeft = b - 1
	Fn12111(m, i, 8466016, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = *(*int32)(unsafe.Add(a, _consts[37]))
	if t == u {
		goto b
	}
	goto l
c:
	f = c + 132
	goto e
i:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l != 0 {
		f = l
		goto e
	}
	goto d
	goto d
}
func Fn6779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, i, d, t, j, u, v, w, x, y, z, e, A, k, B, C int32
	var l, n, D, f, o, p, q, E, g, r, h, F, G, H, I, c int32
	s = m.G0
	i = 16
	d = s - i
	m.G0 = d
	if l5 != i {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, _consts[40])))
	if t&1 == 0 {
		goto d
	}
	j = 0
	m.StepsLeft = a - 1
	Fn12111(m, j, 8617971, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
d:
	v = *(*int32)(unsafe.Add(b, _consts[39]))
	if v == 2 {
		goto f
	}
	if l5 == 8 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(b, _consts[41])))
	if x&1 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn6723(m, 8444651)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		c = -1
		goto a
	}
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn6725(m, 2, 8676431)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = -1
	goto a
e:
	z = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	e = l1 + 16
	m.StepsLeft = a - 1
	A = Fn26286(m, e)
	b = m.M
	a = m.StepsLeft
	if z != A {
		goto g
	}
	if base.B2i32(l5 != 32)&base.B2i32(l5 != 16) != 0 {
		goto c
	}
	l = 59
	m.StepsLeft = a - 1
	n = Fn26278(m, e, l)
	b = m.M
	a = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if D == l {
		goto h
	}
	f = 0
i:
	if f != 0 {
		goto j
	}
	h = e
k:
	F = *(*int32)(unsafe.Add(b, _consts[29]))
	if F == 0 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if G == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	H = Fn9099(m, h)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H != 0 {
		c = -1
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = l1
	c = 0
	goto a
g:
	k = -1
	if l5 == 8 {
		c = k
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(d))) = B
	m.StepsLeft = a - 1
	Fn9113(m, 0, 2, 8507012, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = k
	goto a
h:
	f = n
	goto i
j:
	o = f + 1
	p = 59
	m.StepsLeft = a - 1
	q = Fn26278(m, o, p)
	b = m.M
	a = m.StepsLeft
	E = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if E == p {
		goto l
	}
	g = 0
m:
	if g != 0 {
		goto n
	}
	r = o
o:
	h = r
	goto k
l:
	g = q
	goto m
n:
	r = g + 1
	goto o
}
func Fn6830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, U, V, f, W, l, C, X, D, Y, E, Z, n, aa, d int32
	var ab, u, ac, v, w, x, F, ad, G, i, o, H, ae, I, af, J int32
	var ag, p, ah, ai, e, aj, y, ak, z, A, B, K, al, L, j, q int32
	var N, am, O, an, P, ao, r, ap, g, aq, s, Q, ar, R, as, S int32
	var at, t, au, k, T, av int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	switch U - 1 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
m:
	g = l1
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if aq == 1 {
		goto o
	}
p:
	au = *(*int32)(unsafe.Add(b, uint32(g)+24))
	g = au
	goto n
a:
	m.StepsLeft = a
	return 0
b:
	if l2 != 0 {
		goto q
	}
r:
	m.StepsLeft = a
	return k
k:
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if ai == 0 {
		goto m
	}
	e = l1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if aj != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(b, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = ak + 16
	if y == z {
		goto t
	}
	if y == 0 {
		goto u
	}
	if z == 0 {
		goto v
	}
	A = y
	B = z
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if K != al {
		goto x
	}
	L = 1
	if K != 0 {
		A = A + L
		B = B + L
		goto w
	}
	j = 1
c:
	if j == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)+36))
	if c == 0 {
		goto y
	}
	if q == 0 {
		goto z
	}
A:
	if h != 0 {
		goto B
	}
	O = 8
C:
	an = *(*int32)(unsafe.Add(b, uint32(q+O)))
	if c != 0 {
		goto D
	}
	P = 0
E:
	m.StepsLeft = a - 1
	ao = Fn12622(m, an, P)
	b = m.M
	a = m.StepsLeft
	if ao != 0 {
		r = 1
		goto e
	}
z:
	r = 0
e:
	if r != 0 {
		k = e
		goto b
	}
i:
	ap = *(*int32)(unsafe.Add(b, uint32(e)+24))
	e = ap
	goto s
l:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if V == 0 {
		goto F
	}
	d = l1
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if ab != 2 {
		goto j
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	v = ac + 16
	if u == v {
		goto H
	}
	if u == 0 {
		goto I
	}
	if v == 0 {
		goto J
	}
	w = u
	x = v
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if F != ad {
		goto L
	}
	G = 1
	if F != 0 {
		w = w + G
		x = x + G
		goto K
	}
	i = 1
d:
	if i == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if c == 0 {
		goto M
	}
	if o == 0 {
		goto N
	}
O:
	if h != 0 {
		goto P
	}
	I = 8
Q:
	af = *(*int32)(unsafe.Add(b, uint32(o+I)))
	if c != 0 {
		goto R
	}
	J = 0
S:
	m.StepsLeft = a - 1
	ag = Fn12622(m, af, J)
	b = m.M
	a = m.StepsLeft
	if ag != 0 {
		p = 1
		goto f
	}
N:
	p = 0
f:
	if p != 0 {
		k = d
		goto b
	}
j:
	ah = *(*int32)(unsafe.Add(b, uint32(d)+24))
	d = ah
	goto G
F:
	f = l1
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if W == 2 {
		goto U
	}
V:
	aa = *(*int32)(unsafe.Add(b, uint32(f)+24))
	f = aa
	goto T
U:
	l = *(*int32)(unsafe.Add(b, uint32(f)+36))
	if c == 0 {
		goto W
	}
	if l == 0 {
		goto X
	}
Y:
	if h != 0 {
		goto Z
	}
	D = 8
aa:
	Y = *(*int32)(unsafe.Add(b, uint32(l+D)))
	if c != 0 {
		goto ab
	}
	E = 0
ac:
	m.StepsLeft = a - 1
	Z = Fn12622(m, Y, E)
	b = m.M
	a = m.StepsLeft
	if Z != 0 {
		n = 1
		goto g
	}
X:
	n = 0
g:
	if n != 0 {
		k = f
		goto b
	}
	goto V
W:
	C = 1
	if l == 0 {
		n = C
		goto g
	}
	X = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if X != 0 {
		goto Y
	}
	n = C
	goto g
Z:
	D = 12
	goto aa
ab:
	E = c + 16
	goto ac
H:
	i = 1
	goto d
I:
	i = 0
	goto d
J:
	i = 0
	goto d
L:
	i = 0
	goto d
M:
	H = 1
	if o == 0 {
		p = H
		goto f
	}
	ae = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if ae != 0 {
		goto O
	}
	p = H
	goto f
P:
	I = 12
	goto Q
R:
	J = c + 16
	goto S
t:
	j = 1
	goto c
u:
	j = 0
	goto c
v:
	j = 0
	goto c
x:
	j = 0
	goto c
y:
	N = 1
	if q == 0 {
		r = N
		goto e
	}
	am = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if am != 0 {
		goto A
	}
	r = N
	goto e
B:
	O = 12
	goto C
D:
	P = c + 16
	goto E
o:
	s = *(*int32)(unsafe.Add(b, uint32(g)+36))
	if c == 0 {
		goto ad
	}
	if s == 0 {
		goto ae
	}
af:
	if h != 0 {
		goto ag
	}
	R = 8
ah:
	as = *(*int32)(unsafe.Add(b, uint32(s+R)))
	if c != 0 {
		goto ai
	}
	S = 0
aj:
	m.StepsLeft = a - 1
	at = Fn12622(m, as, S)
	b = m.M
	a = m.StepsLeft
	if at != 0 {
		t = 1
		goto h
	}
ae:
	t = 0
h:
	if t != 0 {
		k = g
		goto b
	}
	goto p
ad:
	Q = 1
	if s == 0 {
		t = Q
		goto h
	}
	ar = *(*int32)(unsafe.Add(b, uint32(s)+12))
	if ar != 0 {
		goto af
	}
	t = Q
	goto h
ag:
	R = 12
	goto ah
ai:
	S = c + 16
	goto aj
q:
	T = 0
	m.StepsLeft = a - 1
	Fn6832(m, l0, k, l0+32, T, T, c, h)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		goto r
	}
	m.StepsLeft = a
	return 0
}
func Fn6932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, f, n, g, o, p, q, r, h, s, t, i, u, d, v int32
	var j, w, x, y, z, A, B, C, D, E, F, e, G, H, k, I int32
	var J, K, L, N, O int32
	_, _, _, _ = p, y, I, L
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	f = l1 - 20
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	if n == 0 {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	g = l2
f:
	o = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	p = Fn11634(m, l1, o, f, 8462122, 9, 0, 2, g, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1-28))))
	if r != 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+9)))
	if t != 0 {
		goto h
	}
i:
	d = l1 - 56
	if l2 != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	j = Fn6925(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1-40)))
	if j == x {
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn11485(m, j, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	g = c
	goto f
a:
	m.StepsLeft = a
	return
g:
	h = 0
	m.StepsLeft = a - 1
	Fn12111(m, h, 8778194, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	i = *(*int32)(unsafe.Add(b, uint32(l3)))
	u = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(i))) = u + 1
	goto i
l:
	m.StepsLeft = a - 1
	A = Fn6926(m, c, d, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto m
	}
	m.StepsLeft = a - 1
	e = Fn6925(m, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1-40)))
	if e == H {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	if k != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	L = Fn11487(m, e, K, l3)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+8)))
	if v != 1 {
		goto l
	}
	goto k
m:
	C = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(b, uint32(C)+4))
	m.StepsLeft = a - 1
	Fn12112(m, D, l2, 1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12036(m, l3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = a - 1
	Fn6927(m, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	I = Fn11470(m, e, k, l3)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7012(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, j, h, t, k, u, c, v, w, g, i, l, n, e, f int32
	var x, o, y, d, z, A, p, B, C, q, D int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = j - 4152
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn6999(m, j-4168)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		d = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(l) <= uint32(i) {
		d = g
		goto b
	}
	n = i + 1
	e = l - n
	m.StepsLeft = b - 1
	f = Fn9574(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	o = f + 16
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(y)
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	q = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9612(m)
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
e:
	k = 0
	m.StepsLeft = b - 1
	Fn12111(m, k, 8769945, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	p = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	if c == 0 {
		goto c
	}
	goto i
f:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	d = w
	goto b
g:
	base.MemoryCopy(m, o, g+n+16, e)
	goto h
j:
	p = 6
	goto k
}
func Fn7015(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, h, v, i, w, j, x, k, c, y, l, n, g, o, p int32
	var z, f, d, e, A, q, B, C, D, r, E, F, G, s, H, I int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(h-4128)))
	if v == 0 {
		goto e
	}
	j = h - 4104
	m.StepsLeft = b - 1
	x = Fn26286(m, j)
	a = m.M
	b = m.StepsLeft
	k = 0
	m.StepsLeft = b - 1
	c = Fn8234(m, j, x, k, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = c + 16
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = n
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto g
	}
	o = g - 1
	p = o + l
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if z != 46 {
		g = o
		goto f
	}
	f = p
h:
	if f != 0 {
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	s = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	i = 0
	m.StepsLeft = b - 1
	Fn12111(m, i, 8769945, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	f = 0
	goto h
i:
	d = n + (f - l ^ -1)
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	r = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	base.MemoryCopy(m, q, f+1, d)
	goto k
}
func Fn7016(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, c, n, x, y, z, i, A, o, B, d, C, j, e, p int32
	var q, f, r, k, D, E, s, F, t, G, g, h, H, I, u, J int32
	var K, v int32
	l = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	y = Fn9651(m, x, 8470491, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto c
	}
	i = n - 4152
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn6999(m, n-4168)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = G
	h = t + 16
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	u = Fn8234(m, h, g, H, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if K&64 != 0 {
		goto f
	}
	v = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	o = 0
	m.StepsLeft = b - 1
	Fn12111(m, o, 8769945, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = base.B2i32(e != 0) & base.B2i32(uint32(e) < uint32(p))
	if q != 0 {
		goto h
	}
	f = j + 16
i:
	if q != 0 {
		goto j
	}
	r = 0
k:
	k = p + r
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&64 != 0 {
		g = k
		h = f
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	s = E - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		g = k
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = k
	h = f
	goto b
h:
	f = j + e + 17
	goto i
j:
	r = e ^ -1
	goto k
f:
	v = 6
	goto g
}
func Fn7152(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, d, p, q, r, s, t, i, u, v, f, w, g int32
	var x, y, z, A, B, C, D, e, h, E, F, j, G, H, I, k int32
	var J, K, L int32
	_ = G
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d-24)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741824 <= uint32(r) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i != 0 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn11748(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
b:
	w = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	g = Fn11440(m, w+2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11505(m, g, f, 2449)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	A = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn7202(m, A, 8504706, 5, g, c+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	e = q
	h = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	Fn7202(m, K, 8429313, 6, g, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	s = Fn11709(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
	goto b
f:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	j = e + 8
	m.StepsLeft = b - 1
	G = Fn11487(m, F, h, j)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if I != 0 {
		goto h
	}
i:
	e = E
	h = h + 1
	goto e
h:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	goto i
}
func Fn7264(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, f, g, h, r, s, i, t, u, v, j, w, x, y int32
	var z, d, A, B, k, C, D, l, E, n, F, G, o, H, I, J int32
	var c, K, L, N int32
	_ = A
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto e
	}
	f = l0 + 44
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(g+h*40)))
	m.StepsLeft = b - 1
	Fn11662(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i - 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12036(m, t+i*40+8)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	if v != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = 0
	m.StepsLeft = b - 1
	A = Fn11634(m, y, z, f, 8614599, 11, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	e = 0
	m.StepsLeft = b - 1
	Fn12111(m, e, 8793081, e)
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
f:
	m.StepsLeft = b - 1
	k = Fn9575(m, g, 40)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 4
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(l)+64))
	n = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if n != 0 {
		goto i
	}
d:
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	if G != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = 0
	m.StepsLeft = b - 1
	Fn10209(m, o, I, J, c, c, c, c, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(L)
	m.StepsLeft = b - 1
	Fn7265(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	x = *(*int32)(unsafe.Add(a, _consts[43]))
	if w == x {
		goto b
	}
	goto h
i:
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7273(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, e, t, u, v, w, x, i, f, y, j, k, l, z, n int32
	var g, o, p, q, A, h, r, B, d, C int32
	var D int64
	s = m.G0
	b = s - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 11
	m.StepsLeft = c - 1
	v = Fn9651(m, u, 9052648, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == -1 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if x == 1 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= f {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(e-88)))
	if k == 0 {
		goto h
	}
	n = k + j*40
	g = n + 8
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if o&65280 == 0 {
		d = g
		goto d
	}
	if o&255 == 10 {
		goto i
	}
	h = g
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
	d = h
d:
	D = *(*int64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(e-84)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = i
	goto c
f:
	y = *(*int32)(unsafe.Add(a, uint32(e-84)))
	if f <= y {
		j = f
		goto c
	}
	goto g
h:
	l = 0
	m.StepsLeft = c - 1
	Fn12111(m, l, 8793081, l)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	q = p + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if A == 0 {
		d = q
		goto d
	}
	h = q
	goto j
}
func Fn7403(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, j, C, k, D, l, n, E, o, p, q, r, F, G, f int32
	var H, I, J, g, s, t, K, u, v, L, d, N, O, w, P, Q int32
	var h, x, y, z, R, i, A, S, e, T int32
	var U int64
	_ = P
	B = m.G0
	c = B - 16
	m.G0 = c
	j = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != j {
		goto e
	}
	n = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 8 {
		goto f
	}
	o = 1
	p = n
	q = 9
	r = 18
g:
	m.StepsLeft = b - 1
	Fn9614(m, q, o, 0, r, p)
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
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = G + -64
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	I = Fn7397(m, c+8, f, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto h
	}
	g = c + 8
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	u = Fn11509(m, f, K)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto c
	}
	v = u
j:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	d = L
k:
	m.StepsLeft = b - 1
	Fn7399(m, g)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	h = d + 8
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x&65280 == 0 {
		e = h
		goto d
	}
	if x&255 == 10 {
		goto m
	}
	i = h
n:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
	e = i
d:
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l1))) = U
	goto b
e:
	k = 1
	m.StepsLeft = b - 1
	Fn9613(m, k, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		l = 0
		o = l
		p = 0
		q = j
		r = l
		goto g
	}
a:
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
c:
	d = 0
	goto k
i:
	m.StepsLeft = b - 1
	t = Fn11435(m, f, s)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		v = t
		goto j
	}
	goto c
l:
	O = *(*int32)(unsafe.Add(a, _consts[44]))
	w = 0
	m.StepsLeft = b - 1
	P = Fn10179(m, O, w, 8758458, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = y + 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if R == 0 {
		e = z
		goto d
	}
	i = z
	goto n
}
func Fn7522(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, d, e, i, r, s, j, f, t, u, v, c, w, x, y, k int32
	var z, l, A, n, B, C, D, E, F, o, G, H, g, h, p, I int32
	var J int32
	q = m.G0
	d = q - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if s&8 == 0 {
		goto d
	}
	j = 10
e:
	f = 0
	m.StepsLeft = a - 1
	Fn9614(m, j, e, f, f, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, _consts[45]))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u)+27)))
	if v&2 != 0 {
		goto f
	}
	n = l0 + 48
	m.StepsLeft = a - 1
	B = Fn10225(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if D == 7 {
		goto g
	}
	o = e
h:
	m.StepsLeft = a - 1
	G = Fn11440(m, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = G
	g = 0
	h = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == e {
		goto b
	}
	p = g + 1
	m.StepsLeft = a - 1
	I = Fn7523(m, B, l1, h, p)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		g = p
		h = h + 16
		goto i
	}
	goto b
c:
	i = 1
	m.StepsLeft = a - 1
	Fn9613(m, i, -1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		j = i
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	c = Fn10196(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(d))) = x
	m.StepsLeft = a - 1
	Fn12111(m, 0, 8401178, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	l = z - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn9526(m, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	Fn26300(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
g:
	E = *(*int32)(unsafe.Add(b, uint32(n)))
	F = *(*int32)(unsafe.Add(b, uint32(E)+24))
	o = F
	goto h
}
func Fn7734(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, u, c, k, v, l, w, d, x, n, o, y, p, z, e, q int32
	var r, A, g, h, i, j, B, s, t, C, D int32
	f = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	k = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != k {
		goto e
	}
	d = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x != 6 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if p != 0 {
		e = p
		goto d
	}
	z = *(*int32)(unsafe.Add(b, 12))
	s = 0
	t = z
g:
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, _consts[17])) = 52
	*(*int32)(unsafe.Add(b, uint32(c))) = s + 16
	m.StepsLeft = a - 1
	Fn9113(m, 0, 2, 9032922, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9614(m, g, i, 0, j, h)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	l = 1
	m.StepsLeft = a - 1
	Fn9613(m, l, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		g = k
		h = f
		i = f
		j = f
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	q = 16
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	A = Fn26286(m, e+q)
	b = m.M
	a = m.StepsLeft
	if r == A {
		s = e
		t = r
		goto g
	}
	g = 9
	h = d
	i = 1
	j = q
	goto c
f:
	n = 1
	m.StepsLeft = a - 1
	o = Fn9631(m, d, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto d
	}
	g = 9
	h = d
	i = n
	j = 16
	goto c
h:
	m.StepsLeft = a - 1
	Fn9626(m, 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7912(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, n, e, f, d, c, z, g, o, h, A, i, B, C, p, D int32
	var q, r, s, E, F, j, t, k, G, l, H, I, u, J, v, w int32
	var x, K int32
	_, _ = B, H
	y = m.G0
	n = 16
	e = y - n
	m.G0 = e
	f = l1 + n
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == d {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+f))))
	switch z - 10 {
	case 0, 3:
		goto e
	default:
	}
	c = c + 1
	goto c
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto f
	}
	l = d
g:
	m.StepsLeft = b - 1
	H = Fn11965(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = l
	w = u
	x = J
h:
	if d != 0 {
		goto i
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = v
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto k
	}
	i = c
l:
	m.StepsLeft = b - 1
	B = Fn11965(m, l0, i, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = i
	r = p
	s = D
m:
	if c != 0 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	m.StepsLeft = b - 1
	Fn9113(m, 0, 2, 8781717, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = o + c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(A) {
		q = h
		r = g
		s = o
		goto m
	}
	i = h
	goto l
a:
	m.StepsLeft = b
	return
n:
	base.MemoryCopy(m, r+s+16, f, c)
	goto o
f:
	t = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = t + d
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(G) {
		v = k
		w = j
		x = t
		goto h
	}
	l = k
	goto g
i:
	base.MemoryCopy(m, w+x+16, f, d)
	goto j
}
func Fn8029(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, C, D, E, h, F, e, i, G, H, I, J, K, r, L, j int32
	var s, t, u, N, O, P, Q, R, k, S, f, g, l, T, U, V int32
	var W, v, X, w, Y, Z, aa, ab, n, x, y, ac, o, ad, ae, af int32
	var ag, ah, ai, aj, p, z, A, ak, q, al, am, an, ao, B, ap, aq int32
	var c int32
	d = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if C == 0 {
		c = d
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+166)))
	if D == 0 {
		c = d
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	if E == 0 {
		c = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	if h == 0 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	e = l0 + 53
	i = F
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if G != h {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if H != 1 {
		goto g
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(J)
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if K != 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if r == 0 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	j = l0 + 101
	s = L + 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = s - 1
	if t == 0 {
		goto h
	}
	u = j + 2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if N != r {
		j = u
		s = t
		goto k
	}
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(P)
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	f = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == S {
		goto m
	}
	v = l0 + 102 + f<<1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if k != X {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if k != Y {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z != 0 {
		goto n
	}
o:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+166)))
	n = l0 + 168
	x = ab + 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = x - 1
	if y == 0 {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = n + 12
	if ac != w {
		n = o
		x = y
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(o-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ag == 0 {
		goto c
	}
i:
	B = 0
q:
	if B != 0 {
		c = d
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ap != 0 {
		goto r
	}
s:
	c = 0
a:
	m.StepsLeft = b
	return c
g:
	e = e + 3
	i = i - 1
	goto j
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if Q == 0 {
		c = d
		goto a
	}
	if h == 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+51)))
	if R == 0 {
		c = d
		goto a
	}
	goto d
m:
	g = l0 + 54
	l = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if uint32(T) <= uint32(l) {
		B = 1
		goto q
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if U == k {
		goto u
	}
v:
	g = g + 3
	l = l + 1
	goto t
u:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g-1))))
	m.StepsLeft = b - 1
	W = Fn8031(m, l0, V, 1)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto i
	}
	goto v
b:
	f = f + 1
	goto l
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	p = l0 + 265
	z = aj + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z - 1
	if A == 0 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = p + 3
	if ak != w {
		p = q
		z = A
		goto w
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q-2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if an == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ao != 0 {
		goto i
	}
	goto b
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ai != 0 {
		goto b
	}
	goto c
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aa != 0 {
		goto e
	}
	goto o
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + 1
	goto s
}
func Fn8183(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, g, w, h, i, x, j, k, l, n, y, o, p, q, z int32
	var c, d, r, s, A, e, t, B, C, D, E, F, G, H, I, J int32
	var K, u, L int32
	f = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != f {
		goto d
	}
	i = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 7 {
		goto e
	}
	j = 1
	k = 9
	l = i
	n = 6
f:
	m.StepsLeft = b - 1
	Fn9614(m, k, j, 0, n, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	if p == 0 {
		goto g
	}
	c = p
h:
	m.StepsLeft = b - 1
	d = Fn11433(m, o, 8627466, 6)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 10 {
		goto i
	}
	e = d
	t = r
j:
	if t != 7 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	C = Fn11433(m, B, 8733771, 10)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	E = Fn11433(m, D, 8699262, 11)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	G = Fn11433(m, F, 8554393, 13)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	Fn12115(m, 8423127, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	g = 1
	m.StepsLeft = b - 1
	Fn9613(m, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		h = 0
		j = h
		k = f
		l = 0
		n = h
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	q = Fn9471(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = q
	c = q
	goto h
b:
	m.StepsLeft = b - 1
	I = Fn8175(m, c, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto k
	}
l:
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	e = s + 8
	t = A
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	goto l
}
func Fn8200(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, e, h, D, i, E, j, k, F, G, f, H, I, J, K, l int32
	var n, o, p, q, r, s, L, c, N, t, u, O, P, v, w, Q int32
	var R, S, x, T, U, V, W, X, d, y, z, Y, Z, g, A, B int32
	_ = T
	C = m.G0
	e = C - 16
	m.G0 = e
	h = 1
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if D != h {
		goto f
	}
	k = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if F == 9 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(b, _consts[11]))
	if l != 0 {
		goto i
	}
	n = 9
j:
	if l != 0 {
		goto k
	}
	o = 14
l:
	p = o
	q = k
	r = n
	s = 1
m:
	m.StepsLeft = a - 1
	Fn9614(m, r, s, 0, p, q)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(f)+16))
	m.StepsLeft = a - 1
	Fn9405(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = 536870915
	u = 0
	m.StepsLeft = a - 1
	O = Fn9330(m, c, t, u, u)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		x = t
		goto e
	}
	v = 536870913
	w = 0
	m.StepsLeft = a - 1
	Q = Fn9330(m, c, v, w, w)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		x = v
		goto e
	}
	m.StepsLeft = a - 1
	Fn9408(m, c)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
f:
	i = 1
	m.StepsLeft = a - 1
	Fn9613(m, i, i)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		j = 0
		p = j
		q = 0
		r = h
		s = j
		goto m
	}
a:
	m.StepsLeft = a
	return
g:
	G = *(*int32)(unsafe.Add(b, _consts[47]))
	f = *(*int32)(unsafe.Add(b, uint32(k)))
	H = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if G == H {
		goto d
	}
	I = *(*int32)(unsafe.Add(b, _consts[48]))
	J = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if I == J {
		goto d
	}
	m.StepsLeft = a - 1
	Fn9620(m, 1, 8748734, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
i:
	n = 1
	goto j
k:
	o = 0
	goto l
e:
	m.StepsLeft = a - 1
	T = Fn9330(m, c, x, e+12, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9408(m, c)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(e)+12))
	X = m.G0
	d = X - 32
	m.G0 = d
	m.StepsLeft = a - 1
	y = Fn26091(m, W, d+8)
	b = m.M
	a = m.StepsLeft
	if y != 0 {
		g = y
		goto b
	}
	z = 59
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if Y != 2 {
		g = z
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if Z&36 != 0 {
		g = z
		goto b
	}
	A = 1
n:
	m.G0 = d + 32
	if A != 0 {
		goto o
	}
	B = 2
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = B
	goto c
b:
	*(*int32)(unsafe.Add(b, _consts[17])) = g
	A = 0
	goto n
o:
	B = 3
	goto p
}
func Fn8224(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, G, c, q, r, H, d, I, J, s, t, K, u, L, f, g int32
	var v, w, x, h, i, j, k, N, y, l, n, z, O, o, P, A int32
	var B, C, Q, p, D, R, S, T, E, F, U int32
	e = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto h
	}
	d = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch I - 6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn9631(m, d, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if t == 0 {
		goto k
	}
	u = t
l:
	f = u
	g = 0
m:
	if q == 1 {
		goto b
	}
	v = l0 - -64
	w = 7
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x == w {
		goto n
	}
	if x == 1 {
		goto b
	}
	h = 9
	i = v
	j = w
	k = 2
d:
	m.StepsLeft = b - 1
	Fn9614(m, h, k, 0, j, i)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn8223(m, F, E, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
o:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	E = g
	F = T
	goto e
p:
	if f != 0 {
		E = y
		F = f
		goto e
	}
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8608519, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
b:
	if g != 0 {
		goto o
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	if n == l {
		p = l
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if O == 1 {
		C = z
		goto g
	}
	m.StepsLeft = b - 1
	o = Fn10193(m, n)
	a = m.M
	b = m.StepsLeft
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch P - 1 {
	case 0:
		C = o
		goto g
	case 1:
		goto q
	default:
		p = l
	}
f:
	D = p
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn12113(m, 8612146, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
n:
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if y != 0 {
		goto p
	}
	goto b
h:
	r = 1
	m.StepsLeft = b - 1
	Fn9613(m, r, 2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		h = r
		i = e
		j = 0
		k = e
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e
	g = L
	goto m
k:
	h = 9
	i = d
	j = 26
	k = s
	goto d
i:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	u = J
	goto l
g:
	Q = *(*int32)(unsafe.Add(a, uint32(C)+8))
	p = Q + 16
	goto f
q:
	A = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if A != 0 {
		goto s
	}
	B = 8607209
t:
	D = B
	goto r
s:
	B = A + 16
	goto t
}
func Fn8268(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, v, j, w, f, x, y, k, l, z, n, o, p, q, A int32
	var c, d, B, r, s, C, D, e, E, t, F, g, G, u int32
	h = 0
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto d
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn9631(m, f, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto b
	}
	n = f
	o = 9
	p = k
	q = 4
f:
	m.StepsLeft = b - 1
	Fn9614(m, o, p, 0, q, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto g
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[49]))))
	if s == r {
		goto h
	}
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(s)
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(F)
	g = e
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G&64 != 0 {
		goto l
	}
	u = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	m.StepsLeft = b
	return
d:
	j = 1
	m.StepsLeft = b - 1
	Fn9613(m, j, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		n = h
		o = i
		p = h
		q = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	c = y
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b
	return
c:
	g = c
	goto k
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
	goto c
i:
	base.MemoryCopy(m, t, c+16, d)
	goto j
l:
	u = 6
	goto m
}
func Fn8478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, r, h, s, t, u, i, v, w, x, e int32
	var j, y, z, k, f, l, A, g, B, C, D, E, F, G, H, I int32
	var J, K, L int32
	_, _ = v, D
	n = m.G0
	c = n - 32
	m.G0 = c
	if l5 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if t&16 != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = u
e:
	m.StepsLeft = b - 1
	v = Fn9660(m, l1, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = x
f:
	j = *(*int32)(unsafe.Add(a, uint32(e-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l3 != 0 {
		goto g
	}
	k = 0
h:
	f = c + 16
	if l6 != 0 {
		goto i
	}
	l = 0
j:
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	g = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2+16, y, k, l, l4^1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	I = Fn8479(m, l6, c+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e-4))) = g
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if o == 0 {
		e = d
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8858612, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	i = h
	goto e
g:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	k = z
	goto h
i:
	l = f
	goto j
k:
	if l4 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	F = Fn8479(m, l6, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn12036(m, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
m:
	m.StepsLeft = b - 1
	Fn12036(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 24013224
	m.StepsLeft = b - 1
	D = Fn8479(m, l6, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
l:
	K = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, E, u, F, d, G, H, e, I, f, J, v, g, K, w, h int32
	var L, i, N, j, O, k, P, Q, l, R, n, S, x, o, T, U int32
	var p, V, W, q, X, r, Y, y, z, A, c, s, Z, B, C, D int32
	t = 0
	if uint32(l2) <= uint32(l1) {
		c = t
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = E - 48
	switch u {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3, 4, 5, 6, 7, 8, 9:
		goto g
	default:
		c = t
	}
a:
	m.StepsLeft = b
	return c
b:
	s = l1 + 2
	if uint32(s) < uint32(l2) {
		goto h
	}
	C = l2
i:
	D = C
j:
	m.StepsLeft = b
	return D
g:
	W = u & 255
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(q) <= 2 {
		goto k
	}
l:
	r = l1 + 1
	if uint32(r) < uint32(l2) {
		goto m
	}
	z = l2
n:
	A = z
o:
	c = A
	goto a
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = N - 48
	switch j {
	case 0, 1, 2, 3, 4:
		goto q
	case 5:
		goto r
	case 6, 7, 8, 9:
		goto s
	default:
		c = i
		goto a
	}
c:
	m.StepsLeft = b
	return l2
f:
	w = 2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(h) <= uint32(w) {
		goto t
	}
u:
	i = l1 + 1
	if uint32(i) < uint32(l2) {
		goto p
	}
	goto c
e:
	H = 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(e) <= 2 {
		goto v
	}
w:
	f = l1 + 1
	if uint32(l2) <= uint32(f) {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	v = (J - 48) & 255
	if 9 < uint32(v) {
		c = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(g) <= 2 {
		goto x
	}
y:
	goto b
d:
	F = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(d) <= 2 {
		goto z
	}
A:
	m.StepsLeft = b
	return l1 + 1
z:
	G = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(l0+d)+1)) = uint8(F)
	goto A
v:
	I = e + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(l0+e)+1)) = uint8(H)
	goto w
x:
	K = g + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(l0+g)+1)) = uint8(v)
	goto y
t:
	L = h + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(l0+h)+1)) = uint8(w)
	goto u
s:
	U = j & 255
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(p) <= 2 {
		goto B
	}
C:
	m.StepsLeft = b
	return l1 + 2
r:
	Q = 5
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(l) <= 2 {
		goto D
	}
E:
	n = l1 + 2
	if uint32(l2) <= uint32(n) {
		c = l2
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	x = (S - 48) & 255
	if 5 < uint32(x) {
		c = n
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(o) <= 2 {
		goto F
	}
G:
	m.StepsLeft = b
	return l1 + 3
q:
	O = j & 255
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(k) <= 2 {
		goto H
	}
I:
	goto b
H:
	P = k + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(l0+k)+1)) = uint8(O)
	goto I
D:
	R = l + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(l0+l)+1)) = uint8(Q)
	goto E
F:
	T = o + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(l0+o)+1)) = uint8(x)
	goto G
B:
	V = p + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(l0+p)+1)) = uint8(U)
	goto C
k:
	X = q + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(l0+q)+1)) = uint8(W)
	goto l
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	y = (Y - 48) & 255
	if !(9 < uint32(y)) {
		m.StepsLeft = b - 1
		Fn8753(m, l0, y)
		a = m.M
		b = m.StepsLeft
		z = l1 + 2
		goto n
	}
	A = r
	goto o
h:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	B = (Z - 48) & 255
	if !(9 < uint32(B)) {
		m.StepsLeft = b - 1
		Fn8753(m, l0, B)
		a = m.M
		b = m.StepsLeft
		C = l1 + 3
		goto i
	}
	D = s
	goto j
}
func Fn8834(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, g, p, q, r, s, d, t, h, u, v, w, x, y int32
	var i, z, j, e, A, f, B int32
	var k, C, l int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	if base.I32_wrap_i64(l) == 75658968 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
d:
	m.StepsLeft = b
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11380(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn9650(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11380(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
k:
	m.StepsLeft = b - 1
	Fn11808(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn11808(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	i = Fn9559(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, i, j, int32(156))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	goto j
}
func Fn8872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b, f, v, l, w, g, n, d, o, x, y, z, A, p, h int32
	var i, e, q, B, C, D, E, r, j, s, t, F, G, H, I, k int32
	u = m.G0
	b = u - 16
	m.G0 = b
	if l2 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	H = Fn9583(m, l1)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = H
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	m.StepsLeft = c - 1
	f = Fn26286(m, l2)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn11969(m, b, f)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto d
	}
e:
	g = f + l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = c - 1
	d = Fn26286(m, n)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	Fn11969(m, b, d)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = z
	h = A
h:
	if d != 0 {
		goto i
	}
j:
	i = h + d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	m.StepsLeft = c - 1
	e = Fn26286(m, l1)
	a = m.M
	c = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != 0 {
		goto k
	}
l:
	m.StepsLeft = c - 1
	Fn11969(m, b, e)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = D
	j = E
m:
	if e != 0 {
		goto n
	}
o:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == s {
		k = s
		goto b
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(t+j+e))) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	k = G
	goto b
a:
	m.StepsLeft = c
	return 0
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, w+l, l2, f)
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(d) < uint32(x-g) {
		p = o
		h = g
		goto h
	}
	goto g
i:
	base.MemoryCopy(m, p+h, n, d)
	goto j
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(e) < uint32(B-i) {
		r = q
		j = i
		goto m
	}
	goto l
n:
	base.MemoryCopy(m, r+j, l1, e)
	goto o
}
func Fn9058(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, r, s, t, u, v, w, x, y, z, A, k, l, d, B int32
	var C, D, E, F, n, G, o, H, I, h, p, J, i, g, K, f int32
	var q int32
	var j, L int64
	e = m.G0
	c = e + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e + -8
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + -4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e + -16
	m.StepsLeft = b - 1
	s = Fn9651(m, r, 8627652, e+-32)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if u == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if w <= -2 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if 65536 <= uint32(y) {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = A - 32
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn12115(m, 8465832, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn9626(m, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn9621(m, 2, 8817221, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 65535
	m.StepsLeft = b - 1
	Fn9621(m, 3, 8422448, e+-48)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	C = Fn9018(m, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	j = Fn13509(m, d, E, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j < 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	L = *(*int64)(unsafe.Add(a, uint32(d)+48))
	if uint64(L) <= uint64(j) {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o&2 != 0 {
		goto m
	}
	if o&8 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	H = Fn13535(m, n)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+64))
	h = I + base.I32_wrap_i64(j)<<4
	p = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if p != 0 {
		g = p
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	i = Fn13446(m, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	if i != 0 {
		g = i
		goto d
	}
	m.StepsLeft = b - 1
	Fn13463(m, d+8, 14, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
c:
	if f != 0 {
		goto p
	}
	q = 3
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	goto b
h:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d != 0 {
		goto j
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	m.StepsLeft = b - 1
	Fn13463(m, d+8, 18, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto c
m:
	m.StepsLeft = b - 1
	Fn13463(m, d+8, 25, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto c
n:
	m.StepsLeft = b - 1
	Fn13463(m, d+8, 34, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto c
o:
	m.StepsLeft = b - 1
	Fn13463(m, d+8, 16, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = G & 65535
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K | 1
	f = 0
	goto c
p:
	q = 2
	goto q
}
func Fn9107(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, r, s, t, u, f, v, w, x, y, g, z, A, h int32
	var d, B, j, e int32
	var C, D, E, F, k, i, l, n, o int64
	p = m.G0
	c = p - 192
	m.G0 = c
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if q == 0 {
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(b, _consts[50]))
	h = l1
	d = l2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto f
	}
	m.G0 = c + 192
	m.StepsLeft = a
	return
c:
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+139)) = uint8(r)
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+139)))
	if s != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn6294(m, c+160, 32, c, 128)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	C = *(*int64)(unsafe.Add(b, uint32(c)+184))
	i = C
h:
	l = *(*int64)(unsafe.Add(b, uint32(c)+176))
	n = *(*int64)(unsafe.Add(b, uint32(c)+160))
	o = *(*int64)(unsafe.Add(b, uint32(c)+168))
	if l|(n|o)|i == 0 {
		goto g
	}
	g = l0 + 8
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = i
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = l
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = o
	*(*int64)(unsafe.Add(b, uint32(g))) = n
	z = 1
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(z)
	goto d
b:
	f = c + 139
	m.StepsLeft = a - 1
	D = Fn6337(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+160)) = D
	m.StepsLeft = a - 1
	E = Fn6337(m, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+168)) = E
	m.StepsLeft = a - 1
	F = Fn6337(m, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+176)) = F
	m.StepsLeft = a - 1
	k = Fn6337(m, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		*(*int64)(unsafe.Add(b, uint32(c)+184)) = k
		i = k
		goto h
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, c, l0+8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 8
	if uint32(j) <= uint32(d) {
		goto i
	}
	e = d
j:
	if e != 0 {
		goto k
	}
l:
	h = e + h
	d = d - e
	goto e
i:
	e = j
	goto j
k:
	base.MemoryCopy(m, h, c, e)
	goto l
}
func Fn9153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var at, ce, k, d, e, cf, i, au, S, av, cg, aw, A, q, ax, ch int32
	var T, ay, az, aA, B, ci, aB, aC, U, aD, cj, aE, C, r, aF, ck int32
	var V, aG, aH, aI, D, cl, aJ, aK, W, aL, cm, aM, E, s, aN, cn int32
	var X, aO, aP, aQ, F, co, aR, aS, Y, aT, cp, aU, G, t, aV, cq int32
	var Z, aW, aX, aY, cr, aZ, cs, a0, h, j, l, aa, a1, a2, a3, a4 int32
	var ab, a5, a6, a7, ac, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, H, I, ad, ae, af, bn, bo, ct, o, p, u, ag int32
	var bp, ah, bq, br, bs, bt, bu, bv, f, cu, bw, cv, bx, cw, by, cx int32
	var bz, cy, bA, cz, bB, cA, bC, cB, cC, bD, bE, bF, g, bG, ai, bH int32
	var cD, bI, J, v, bJ, cE, aj, bK, bL, bM, K, cF, bN, bO, ak, bP int32
	var cG, bQ, L, w, bR, cH, al, bS, bT, bU, N, cI, bV, bW, am, bX int32
	var cJ, bY, O, x, bZ, cK, an, b0, b1, b2, P, cL, b3, b4, ao, b5 int32
	var cM, b6, Q, y, b7, cN, ap, b8, b9, ca, cO, b, n, cP, z, cQ int32
	var cR, cb, cS, cc, cT, cd, cU, cV, aq, cW, ar, cX, as, cY, cZ, c0 int32
	var R int32
	_, _, _, _, _, _, _, _ = ch, ck, cn, cq, cE, cH, cK, cN
	at = 0
	ce = m.G0
	k = ce - 32
	m.G0 = k
	if l0 == at {
		R = at
		goto e
	}
	d = k + 28
	e = 0
	cf = m.G0
	i = cf - 16
	switch e {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 5
	n = -1
b:
	if n == 0 {
		goto m
	}
	m.StepsLeft = c - 1
	ar = Fn9577(m, 2, 4, 0)
	a = m.M
	c = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	m.StepsLeft = c - 1
	as = Fn9548(m)
	a = m.M
	c = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto c
	}
	cZ = 1
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(cZ)
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = c0
	R = 1
e:
	m.G0 = k + 32
	m.StepsLeft = c
	return R
a:
	n = b
	goto b
l:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aZ == 58 {
		goto n
	}
	a0 = l0
o:
	h = 0
	j = a0
	l = -1
	aa = aZ
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a1 = 0
	if base.B2i32(aa&255 == 58)&base.B2i32(l < a1) == a1 {
		goto q
	}
	ac = 1
	a8 = 0
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<(uint(ac)%32)))) = uint16(a8)
	a9 = j + ac
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ba == a8 {
		goto r
	}
	if h != 7 {
		bD = a9
		bE = h
		bF = ba
		goto i
	}
s:
	n = 0
	goto b
k:
	au = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	S = au - 48
	if 9 < uint32(S) {
		b = e
		goto a
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if 9 < uint32(av-48) {
		goto t
	}
	if au == 48 {
		b = e
		goto a
	}
	cg = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	aw = 48
	A = cg - aw
	q = 10
	ax = S*q + av - aw
	ch = base.B2i32(uint32(A) < uint32(q))
	if uint32(A) < uint32(q) {
		goto u
	}
	T = ax
v:
	if 255 < uint32(T) {
		b = e
		goto a
	}
	if uint32(A) < uint32(q) {
		goto w
	}
	ay = 2
x:
	az = T
	aA = ay
y:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(az)
	B = l0 + aA
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ci != 46 {
		b = e
		goto a
	}
	aB = B + 1
	aC = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	U = aC - 48
	if 9 < uint32(U) {
		b = e
		goto a
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(B)+2)))
	if 9 < uint32(aD-48) {
		goto z
	}
	if aC == 48 {
		b = e
		goto a
	}
	cj = int32(*(*int8)(unsafe.Add(a, uint32(B)+3)))
	aE = 48
	C = cj - aE
	r = 10
	aF = U*r + aD - aE
	ck = base.B2i32(uint32(C) < uint32(r))
	if uint32(C) < uint32(r) {
		goto A
	}
	V = aF
B:
	if 255 < uint32(V) {
		b = e
		goto a
	}
	if uint32(C) < uint32(r) {
		goto C
	}
	aG = 2
D:
	aH = V
	aI = aG
E:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aH)
	D = aI + aB
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cl != 46 {
		b = e
		goto a
	}
	aJ = D + 1
	aK = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	W = aK - 48
	if 9 < uint32(W) {
		b = e
		goto a
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	if 9 < uint32(aL-48) {
		goto F
	}
	if aK == 48 {
		b = e
		goto a
	}
	cm = int32(*(*int8)(unsafe.Add(a, uint32(D)+3)))
	aM = 48
	E = cm - aM
	s = 10
	aN = W*s + aL - aM
	cn = base.B2i32(uint32(E) < uint32(s))
	if uint32(E) < uint32(s) {
		goto G
	}
	X = aN
H:
	if 255 < uint32(X) {
		b = e
		goto a
	}
	if uint32(E) < uint32(s) {
		goto I
	}
	aO = 2
J:
	aP = X
	aQ = aO
K:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aP)
	F = aQ + aJ
	co = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if co != 46 {
		b = e
		goto a
	}
	aR = F + 1
	aS = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	Y = aS - 48
	if 9 < uint32(Y) {
		b = e
		goto a
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	if uint32(aT-48) <= 9 {
		goto L
	}
	aX = 1
	aY = Y
M:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(aY)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aX+aR))))
	n = base.B2i32(cr == 0)
	goto b
t:
	az = S
	aA = 1
	goto y
u:
	T = A + ax*q
	goto v
w:
	ay = 3
	goto x
z:
	aH = U
	aI = 1
	goto E
A:
	V = C + aF*r
	goto B
C:
	aG = 3
	goto D
F:
	aP = W
	aQ = 1
	goto K
G:
	X = E + aN*s
	goto H
I:
	aO = 3
	goto J
L:
	if aS == 48 {
		b = e
		goto a
	}
	cp = int32(*(*int8)(unsafe.Add(a, uint32(F)+3)))
	aU = 48
	G = cp - aU
	t = 10
	aV = Y*t + aT - aU
	cq = base.B2i32(uint32(G) < uint32(t))
	if uint32(G) < uint32(t) {
		goto N
	}
	Z = aV
O:
	if 255 < uint32(Z) {
		b = e
		goto a
	}
	if uint32(G) < uint32(t) {
		goto P
	}
	aW = 2
Q:
	aX = aW
	aY = Z
	goto M
N:
	Z = G + aV*t
	goto O
P:
	aW = 3
	goto Q
n:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if cs == 58 {
		a0 = l0 + 1
		goto o
	}
	n = 0
	goto b
R:
	g = 0
	bG = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	ai = bG - 48
	if 9 < uint32(ai) {
		b = g
		goto a
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32(bH-48) {
		goto S
	}
	if bG == 48 {
		b = g
		goto a
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	bI = 48
	J = cD - bI
	v = 10
	bJ = ai*v + bH - bI
	cE = base.B2i32(uint32(J) < uint32(v))
	if uint32(J) < uint32(v) {
		goto T
	}
	aj = bJ
U:
	if 255 < uint32(aj) {
		b = g
		goto a
	}
	if uint32(J) < uint32(v) {
		goto V
	}
	bK = 2
W:
	bL = aj
	bM = bK
X:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bL)
	K = p + bM
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cF != 46 {
		b = g
		goto a
	}
	bN = K + 1
	bO = int32(*(*int8)(unsafe.Add(a, uint32(bN))))
	ak = bO - 48
	if 9 < uint32(ak) {
		b = g
		goto a
	}
	bP = int32(*(*int8)(unsafe.Add(a, uint32(K)+2)))
	if 9 < uint32(bP-48) {
		goto Y
	}
	if bO == 48 {
		b = g
		goto a
	}
	cG = int32(*(*int8)(unsafe.Add(a, uint32(K)+3)))
	bQ = 48
	L = cG - bQ
	w = 10
	bR = ak*w + bP - bQ
	cH = base.B2i32(uint32(L) < uint32(w))
	if uint32(L) < uint32(w) {
		goto Z
	}
	al = bR
aa:
	if 255 < uint32(al) {
		b = g
		goto a
	}
	if uint32(L) < uint32(w) {
		goto ab
	}
	bS = 2
ac:
	bT = al
	bU = bS
ad:
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(bT)
	N = bU + bN
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cI != 46 {
		b = g
		goto a
	}
	bV = N + 1
	bW = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	am = bW - 48
	if 9 < uint32(am) {
		b = g
		goto a
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(N)+2)))
	if 9 < uint32(bX-48) {
		goto ae
	}
	if bW == 48 {
		b = g
		goto a
	}
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(N)+3)))
	bY = 48
	O = cJ - bY
	x = 10
	bZ = am*x + bX - bY
	cK = base.B2i32(uint32(O) < uint32(x))
	if uint32(O) < uint32(x) {
		goto af
	}
	an = bZ
ag:
	if 255 < uint32(an) {
		b = g
		goto a
	}
	if uint32(O) < uint32(x) {
		goto ah
	}
	b0 = 2
ai:
	b1 = an
	b2 = b0
aj:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(b1)
	P = b2 + bV
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cL != 46 {
		b = g
		goto a
	}
	b3 = P + 1
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	ao = b4 - 48
	if 9 < uint32(ao) {
		b = g
		goto a
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(P)+2)))
	if uint32(b5-48) <= 9 {
		goto ak
	}
	b9 = 1
	ca = ao
al:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ca)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b9+b3))))
	b = base.B2i32(cO == 0)
	goto a
i:
	h = h + 1
	j = bD
	l = bE
	aa = bF
	goto p
am:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	bD = ad + 1
	bE = l
	bF = cC
	goto i
f:
	if u < 0 {
		goto g
	}
	bp = 1
	ah = i + u<<(uint(bp)%32)
	bq = (o-u)<<(uint(bp)%32) + 2
	if bq != 0 {
		goto an
	}
ao:
	if 6 < o {
		goto g
	}
	br = 1
	bs = 7 - o
	if bs <= br {
		goto ap
	}
	bt = bs
aq:
	bu = bt << 1
	if bu == 0 {
		goto g
	}
	base.MemoryFill(m, ah, int32(0), bu)
g:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	f = 8
	cu = bv<<(uint(f)%32) | int32(uint32(bv)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cu)
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	cv = bw<<(uint(f)%32) | int32(uint32(bw)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cv)
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	cw = bx<<(uint(f)%32) | int32(uint32(bx)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cw)
	by = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	cx = by<<(uint(f)%32) | int32(uint32(by)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cx)
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	cy = bz<<(uint(f)%32) | int32(uint32(bz)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(cy)
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	cz = bA<<(uint(f)%32) | int32(uint32(bA)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(cz)
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	cA = bB<<(uint(f)%32) | int32(uint32(bB)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cA)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	cB = bC<<(uint(f)%32) | int32(uint32(bC)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(cB)
	if ag == 0 {
		goto R
	}
	n = 1
	goto b
d:
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<1))) = uint16(H)
	ad = j + I
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ae == 0 {
		goto ar
	}
	af = 0
	if h == 7 {
		b = af
		goto a
	}
	if ae == 58 {
		goto am
	}
	if base.B2i32(l < 0)&base.B2i32(uint32(h) <= 5)|base.B2i32(ae != 46) != 0 {
		b = af
		goto a
	}
	bn = 1
	bo = h + bn
	ct = 0
	*(*uint16)(unsafe.Add(a, uint32(i|bo&7<<(uint(bn)%32)))) = uint16(ct)
	o = bo
	p = j
	u = l
	ag = af
	goto f
j:
	bc = 4
	bd = bb + ab<<(uint(bc)%32)
	be = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	bf = be - 48
	if 10 <= uint32(bf) {
		goto as
	}
	bh = bf
at:
	bi = bd<<(uint(bc)%32) + bh
	bj = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	bk = bj - 48
	if 10 <= uint32(bk) {
		goto au
	}
	bm = bk
av:
	H = bi<<4 + bm
	I = 4
	goto d
aw:
	bb = a7 - 87
	goto j
q:
	a2 = base.I32_extend8_s(aa)
	a3 = a2 - 48
	if 10 <= uint32(a3) {
		goto ax
	}
	ab = a3
ay:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	a6 = a5 - 48
	if uint32(a6) < 10 {
		bb = a6
		goto j
	}
	a7 = a5 | 32
	if uint32(a7-97) <= 5 {
		goto aw
	}
	H = ab
	I = 1
	goto d
ax:
	a4 = a2 | 32
	if 5 < uint32(a4-97) {
		goto s
	}
	ab = a4 - 87
	goto ay
r:
	o = h
	p = a9
	u = h
	ag = ac
	goto f
az:
	H = bi
	I = 3
	goto d
aA:
	H = bd
	I = 2
	goto d
as:
	bg = be | 32
	if 5 < uint32(bg-97) {
		goto aA
	}
	bh = bg - 87
	goto at
au:
	bl = bj | 32
	if 5 < uint32(bl-97) {
		goto az
	}
	bm = bl - 87
	goto av
ar:
	if base.B2i32(h == 7)|base.B2i32(0 <= l) != 0 {
		o = h
		p = j
		u = l
		ag = 1
		goto f
	}
	n = 0
	goto b
an:
	base.MemoryCopy(m, ah-o<<1+14, ah, bq)
	goto ao
ap:
	bt = br
	goto aq
S:
	bL = ai
	bM = 1
	goto X
T:
	aj = J + bJ*v
	goto U
V:
	bK = 3
	goto W
Y:
	bT = ak
	bU = 1
	goto ad
Z:
	al = L + bR*w
	goto aa
ab:
	bS = 3
	goto ac
ae:
	b1 = am
	b2 = 1
	goto aj
af:
	an = O + bZ*x
	goto ag
ah:
	b0 = 3
	goto ai
ak:
	if b4 == 48 {
		b = g
		goto a
	}
	cM = int32(*(*int8)(unsafe.Add(a, uint32(P)+3)))
	b6 = 48
	Q = cM - b6
	y = 10
	b7 = ao*y + b5 - b6
	cN = base.B2i32(uint32(Q) < uint32(y))
	if uint32(Q) < uint32(y) {
		goto aB
	}
	ap = b7
aC:
	if 255 < uint32(ap) {
		b = g
		goto a
	}
	if uint32(Q) < uint32(y) {
		goto aD
	}
	b8 = 2
aE:
	b9 = b8
	ca = ap
	goto al
aB:
	ap = Q + b7*y
	goto aC
aD:
	b8 = 3
	goto aE
m:
	m.StepsLeft = c - 1
	cP = Fn26286(m, l0)
	a = m.M
	c = m.StepsLeft
	if 256 <= uint32(cP) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 52
aG:
	if l2 != 0 {
		goto aH
	}
	aq = 0
	m.StepsLeft = c - 1
	Fn9113(m, aq, 2, 8796062, aq)
	a = m.M
	c = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto c
	}
	R = aq
	goto e
aF:
	*(*int32)(unsafe.Add(a, _consts[17])) = 1
	goto aG
aH:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z == 0 {
		goto h
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if cQ&64 != 0 {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	cb = cR - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn9526(m, z)
	a = m.M
	c = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto c
	}
h:
	cc = 0
	cT = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cT
	m.StepsLeft = c - 1
	cd = Fn12088(m, cc, 8814005, k+16)
	a = m.M
	c = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cd
	*(*int32)(unsafe.Add(a, uint32(k))) = cd + 16
	m.StepsLeft = c - 1
	Fn9113(m, 0, 2, 8534201, k)
	a = m.M
	c = m.StepsLeft
	cV = m.ExcPending
	if cV == 0 {
		R = cc
		goto e
	}
c:
	m.StepsLeft = c
	return 0
}
func Fn9166(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, g, q, r, i, s, j, t, u, d, e, v, k, w, x int32
	var y, z, f, A, l, B, C, D, E, F, n, o, G, H int32
	var p int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == h {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if q&64 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	i = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	if i != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9526(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j != 0 {
		goto h
	}
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&1 != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if o == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	base.MemoryFill(m, c, int32(0), int32(44))
	m.StepsLeft = b - 1
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn9526(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto i
j:
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11380(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn9650(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11380(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn9526(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn11808(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = b - 1
	Fn11808(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9282(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, o, p, q, r, e, s, f, t, g, u, h, v int32
	var c, w, x, i, y, j, z, A int32
	_ = z
	k = m.G0
	d = k - 16384
	m.G0 = d
	m.StepsLeft = b - 1
	Fn11732(m, 75656504)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[51]))
	if n != 0 {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, _consts[52]))
	if o == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if p&1 != 0 {
		goto b
	}
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	q = Fn9278(m, d, 16384)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 16384 {
		goto g
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	if e != 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, _consts[55]))
	if f != 0 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, _consts[56]))
	if g != 0 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, _consts[57]))
	if h != 0 {
		goto n
	}
o:
	c = *(*int32)(unsafe.Add(a, _consts[58]))
	if c != 0 {
		goto p
	}
q:
	j = *(*int32)(unsafe.Add(a, _consts[59]))
	if j != 0 {
		goto r
	}
c:
	m.G0 = d + 16384
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	goto f
h:
	m.StepsLeft = b - 1
	Fn9526(m, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	goto i
j:
	m.StepsLeft = b - 1
	Fn9526(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
	goto k
l:
	m.StepsLeft = b - 1
	Fn9526(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = 0
	goto m
n:
	m.StepsLeft = b - 1
	Fn9526(m, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	goto o
p:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	i = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	goto q
r:
	m.StepsLeft = b - 1
	z = m.T0[j].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9291(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, e, r, s, t, f, c, u, j, k, l, v, w, x int32
	var y, z, A, g, h, B, C, n, i, o int32
	var D, E int64
	d = l0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == 0 {
		goto d
	}
	q = m.G0
	e = q - 16
	m.G0 = e
	r = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if r == 1 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn9524(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	j = c + 16
	if f != 0 {
		goto g
	}
h:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(f+j))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	m.StepsLeft = b - 1
	l = Fn11468(m, 75656736, c, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l != 0 {
		goto i
	}
	h = -1
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		i = h
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	n = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		i = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	i = h
b:
	o = 16
	m.G0 = e + o
	if i != -1 {
		d = d + o
		goto c
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, _consts[45]))
	if s != 0 {
		i = -1
		goto b
	}
	goto f
a:
	m.StepsLeft = b
	return
g:
	base.MemoryCopy(m, j, t, f)
	goto h
i:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if w&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	z = Fn9548(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
l:
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	D = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g))) = E
	h = 0
	goto j
k:
	m.StepsLeft = b - 1
	x = Fn9524(m, 16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
	goto l
}
func Fn9342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, d, k, g, h, l, n, z, o, c, A, p, e, f, q, B int32
	var C, r, s, t, D, E, F, u, v, G, H, I, J, K, w, L int32
	var N, i, x, O, j int32
	y = m.G0
	d = y - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(b, _consts[62]))
	if k != 0 {
		goto e
	}
	g = 75657008
f:
	m.StepsLeft = a - 1
	h = Fn26286(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn11433(m, g, l0, h)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(b, uint32(l)))
	K = *(*int32)(unsafe.Add(b, uint32(J)))
	m.StepsLeft = a - 1
	w = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	j = w
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return j
b:
	*(*int32)(unsafe.Add(b, uint32(d))) = l0
	x = 0
	m.StepsLeft = a - 1
	Fn9113(m, x, 2, i, d)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = x
	goto d
c:
	i = 9041787
	goto b
h:
	m.StepsLeft = a - 1
	Fn9526(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e != 0 {
		j = e
		goto d
	}
	if q == 0 {
		i = n
		goto b
	}
	goto c
e:
	g = k
	goto f
g:
	n = 9041826
	m.StepsLeft = a - 1
	z = Fn26286(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn26274(m, l0, 46, z+1)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		i = n
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn9577(m, 1, h, 3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = h + 1
	if p != 0 {
		goto i
	}
j:
	e = 0
	f = c + (o - l0)
	q = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(f == 0)|e != 0 {
		goto h
	}
	B = 42
	*(*uint16)(unsafe.Add(b, uint32(f)+1)) = uint16(B)
	m.StepsLeft = a - 1
	C = Fn26286(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	r = Fn11433(m, g, c, C)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(b, uint32(r)))
	D = *(*int32)(unsafe.Add(b, uint32(t)))
	m.StepsLeft = a - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = t
	v = E
m:
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(G)
	m.StepsLeft = a - 1
	H = Fn26286(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	I = Fn26274(m, c, 46, H+1)
	b = m.M
	a = m.StepsLeft
	e = v
	f = I
	q = u
	goto k
a:
	m.StepsLeft = a
	return 0
i:
	base.MemoryCopy(m, c, l0, p)
	goto j
l:
	s = 0
	u = s
	v = s
	goto m
}
func Fn9642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, g, h, i, p, e, d, q, r, s, j, k, t, l int32
	var u, v, w, f int32
	var x float64
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[45]))
	g = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto c
	}
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if p < i {
		f = i
		goto d
	}
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if e == 6 {
		goto h
	}
	if uint32(e) <= 2 {
		goto i
	}
	if e == 3 {
		goto j
	}
e:
	f = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	f = 1
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	q = Fn11918(m, d, c+12, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	switch q - 4 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	l = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	if k&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn9526(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
l:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = x
	j = 5
	goto f
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	j = 4
	goto f
b:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn26300(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
i:
	if e == 1 {
		goto n
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
n:
	m.StepsLeft = b - 1
	v = Fn9634(m, 8468574, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		goto e
	}
	goto g
	goto g
}
func Fn9690(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, l, d, n, i, e, h, o, p, j, q, r, s, t, u int32
	var v, k, w, x, y, z, A, B, C, D, f, E, F int32
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = m.G0
	d = l - 32
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if n != 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i == 0 {
		goto c
	}
	e = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	if o == 1 {
		goto g
	}
h:
	e = e + 16
	goto f
i:
	m.StepsLeft = b
	return base.B2i32(f != 0)
j:
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	m.StepsLeft = b - 1
	Fn12107(m, 16, 8718836, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto i
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if v == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if k == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if y == 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, z, A)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	f = g
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	m.StepsLeft = b - 1
	Fn12105(m, 32, 8803883, d+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	f = -1
	goto b
e:
	goto k
g:
	m.StepsLeft = b - 1
	p = Fn26286(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn11432(m, 75657172, h, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if r == 0 {
		goto e
	}
	goto h
a:
	m.StepsLeft = b
	return 0
}
func Fn9718(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, i, k, l, n, h, o, p, q, c, r, s, t, u, e int32
	var v, w, x, y, f, z, A, B, g, C, D int32
	_ = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if k != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if C&64 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	l = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if v&64 == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn9680(m, l1, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if z&64 == 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn9680(m, l1, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn11485(m, r, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = c + 16
	goto h
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	goto g
i:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9844(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, Q, d, R, p, S, g, T, U, q, r, V, h, i, W, X int32
	var s, t, Y, j, k, Z, u, v, aa, ab, ac, c, ad, w, x, e int32
	var y, f, l, z, A, n, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, ae int32
	o = 0
	Q = m.G0
	d = Q - 16
	m.G0 = d
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != 3 {
		goto f
	}
	g = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto g
	}
	q = 1
	m.StepsLeft = b - 1
	r = Fn9631(m, g, q)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if r == 0 {
		G = g
		H = q
		goto b
	}
	h = r
h:
	i = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 6 {
		goto i
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn9631(m, i, s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if t == 0 {
		G = i
		H = s
		goto b
	}
	j = t
j:
	k = l0 + 80
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Z == 4 {
		goto k
	}
	v = 3
	m.StepsLeft = b - 1
	aa = Fn9638(m, k, d+12, v)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		I = k
		J = v
		K = 0
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = ac
l:
	if c < 0 {
		goto m
	}
	w = 16
	x = h + w
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = j + w
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if x == y {
		goto n
	}
	if uint32(e) < uint32(f) {
		goto o
	}
	l = f
p:
	if uint32(c) < uint32(l) {
		goto q
	}
	z = l
r:
	m.StepsLeft = b - 1
	A = Fn26273(m, x, y, z)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto s
	}
	if uint32(c) < uint32(f) {
		goto t
	}
	n = f
u:
	if uint32(e) < uint32(n) {
		goto v
	}
	B = 1
w:
	if uint32(c) < uint32(e) {
		goto x
	}
	C = e
y:
	if C != n {
		goto z
	}
	D = 0
A:
	E = D
B:
	F = E
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn9614(m, P, O, 0, L, N)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
f:
	p = 3
	m.StepsLeft = b - 1
	Fn9613(m, p, p)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		L = 0
		N = o
		O = o
		P = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	L = K
	N = I
	O = J
	P = 9
	goto e
b:
	I = G
	J = H
	K = 4
	goto c
g:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	h = U
	goto h
i:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	j = X
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	c = u
	goto l
m:
	m.StepsLeft = b - 1
	Fn9621(m, 3, 8995930, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
n:
	F = 0
	goto C
o:
	l = e
	goto p
q:
	z = c
	goto r
s:
	E = A
	goto B
t:
	n = c
	goto u
v:
	B = -1
	goto w
x:
	C = c
	goto y
z:
	D = B
	goto A
}
func Fn9846(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, U, d, V, u, W, g, X, Y, v, w, Z, h, i, aa, ab int32
	var x, y, ac, j, k, ad, z, A, ae, af, ag, c, ah, B, C, e int32
	var D, f, l, E, n, o, p, q, ai, aj, F, G, r, H, I, J int32
	var s, K, L, N, O, P, Q, R, S, T, ak int32
	t = 0
	U = m.G0
	d = U - 16
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != 3 {
		goto g
	}
	g = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 6 {
		goto h
	}
	v = 1
	m.StepsLeft = b - 1
	w = Fn9631(m, g, v)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if w == 0 {
		K = g
		L = v
		goto b
	}
	h = w
i:
	i = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 6 {
		goto j
	}
	x = 2
	m.StepsLeft = b - 1
	y = Fn9631(m, i, x)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if y == 0 {
		K = i
		L = x
		goto b
	}
	j = y
k:
	k = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ad == 4 {
		goto l
	}
	A = 3
	m.StepsLeft = b - 1
	ae = Fn9638(m, k, d+12, A)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		N = k
		O = A
		P = 0
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = ag
m:
	if c < 0 {
		goto n
	}
	B = 16
	C = h + B
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = j + B
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C == D {
		goto o
	}
	if uint32(e) < uint32(f) {
		goto p
	}
	l = f
q:
	if uint32(c) < uint32(l) {
		goto r
	}
	E = l
s:
	n = C
	o = D
	p = E
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto u
	}
	q = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[5]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[5]))))
	if F == G {
		n = n + q
		o = o + q
		p = p - q
		goto t
	}
	s = F - G
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn9614(m, T, S, 0, Q, R)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
g:
	u = 3
	m.StepsLeft = b - 1
	Fn9613(m, u, u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		Q = 0
		R = t
		S = t
		T = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	Q = P
	R = N
	S = O
	T = 9
	goto f
b:
	N = K
	O = L
	P = 4
	goto c
h:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	h = Y
	goto i
j:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	j = ab
	goto k
l:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	c = z
	goto m
n:
	m.StepsLeft = b - 1
	Fn9621(m, 3, 8995930, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
o:
	s = 0
	goto d
p:
	l = e
	goto q
r:
	E = c
	goto s
u:
	if uint32(c) < uint32(f) {
		goto v
	}
	r = f
w:
	if uint32(e) < uint32(r) {
		goto x
	}
	H = 1
y:
	if uint32(c) < uint32(e) {
		goto z
	}
	I = e
A:
	if I != r {
		goto B
	}
	J = 0
C:
	s = J
	goto d
v:
	r = c
	goto w
x:
	H = -1
	goto y
z:
	I = c
	goto A
B:
	J = H
	goto C
}
func Fn9929(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, d, Q, z, c, R, S, T, h, f, i, U, V, g, W, X int32
	var A, B, j, k, l, n, Y, Z, C, D, o, aa, e, ab, E, F int32
	var p, q, r, s, ac, ad, G, H, t, ae, u, I, v, w, J, K int32
	var L, x, N, O, af, y, ag int32
	_ = S
	P = m.G0
	d = P - 32
	m.G0 = d
	Q = m.G0
	z = 16
	c = Q - z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + z
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	m.StepsLeft = b - 1
	S = Fn9931(m, l0, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = 23994480
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if U == h {
		goto j
	}
k:
	f = f + 8
	goto i
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	m.StepsLeft = b - 1
	Fn12105(m, 8192, y, d+16)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	goto a
e:
	y = 8971124
	goto b
f:
	y = 8963277
	goto b
l:
	if base.B2i32(i != 0) == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	m.StepsLeft = b - 1
	Fn12107(m, 64, 8772576, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = c + 16
	goto l
c:
	goto n
j:
	m.StepsLeft = b - 1
	V = Fn11893(m, T, h, i, h)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto c
	}
	goto k
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch g {
	case 0:
		goto a
	case 1:
		goto o
	default:
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0+g)+14)))
	if X == 24412 {
		goto e
	}
	if g == 3 {
		goto p
	}
	e = g
q:
	if 4 <= uint32(e) {
		goto r
	}
	if e == 2 {
		goto s
	}
	u = e
t:
	if uint32(u) < 3 {
		goto a
	}
	I = u
u:
	v = l0 + I + 13
	w = 8502590
	J = 3
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if K == L {
		goto w
	}
	O = K - L
x:
	if O != 0 {
		goto a
	}
y:
	y = 8963319
	goto b
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if W != 95 {
		goto a
	}
	goto e
p:
	A = l0 + 16
	B = 8460877
	if A == B {
		goto z
	}
	j = A
	k = B
	l = 3
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto B
	}
	n = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[5]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[5]))))
	if C == D {
		j = j + n
		k = k + n
		l = l - n
		goto A
	}
	o = C - D
g:
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = aa
	goto q
z:
	o = 0
	goto g
B:
	o = 0
	goto g
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+e)+12))
	if ab == 1952803932 {
		goto f
	}
	I = e
	goto u
s:
	E = l0 + 16
	F = 8502633
	if E == F {
		goto C
	}
	p = E
	q = F
	r = 2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto E
	}
	s = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[5]))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[5]))))
	if G == H {
		p = p + s
		q = q + s
		r = r - s
		goto D
	}
	t = G - H
h:
	if t == 0 {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = ae
	goto t
C:
	t = 0
	goto h
E:
	t = 0
	goto h
w:
	x = 1
	N = J - x
	if N != 0 {
		v = v + x
		w = w + x
		J = N
		goto v
	}
	O = 0
	goto x
d:
	m.StepsLeft = b
	return
}
func Fn9959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, w, x, f, y, z, d, g, k, c, A, B, l, n, o int32
	var p, q, h, r, s, C, t, D, u, v, i int32
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + 16
	if l3 == 0 {
		i = j
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = x
f:
	u = t
	v = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	i = v
a:
	m.StepsLeft = b
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l3 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = D
	v = -1
	goto g
i:
	f = l0 + 16
	if 3 <= uint32(e) {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn12105(m, 8, 8716670, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto b
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if w == 0 {
		goto i
	}
	goto e
l:
	d = l0 + 17
	g = e - 2
	m.StepsLeft = b - 1
	k = Fn26272(m, d, 0, g)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto m
	}
	c = g
n:
	if uint32(c) < uint32(g) {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn12105(m, 8, 8716641, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	goto b
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if y != 0 {
		goto l
	}
	goto k
c:
	m.StepsLeft = b
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	l = 0
	n = c + d + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = o - c - 2
	m.StepsLeft = b - 1
	q = Fn26272(m, n, l, p)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto r
	}
	h = p
s:
	if h+c+2 != o {
		goto t
	}
	r = 0
u:
	s = r + c
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + s + 2
	if l3 == 0 {
		i = l
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = C - s - 2
	goto f
m:
	c = k - d
	goto n
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+f+1))))
	if A == 0 {
		goto q
	}
	goto p
r:
	h = q - n
	goto s
t:
	r = h + 1
	goto u
h:
	m.StepsLeft = b
	return -1
}
func Fn9990(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, h, i, d, r, s, g, j, k, t, u, e, f, l, n int32
	var o, p, v, w int32
	q = m.G0
	b = q - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = 9104394
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if s&64 != 0 {
		e = i
		f = d
		goto a
	}
	g = 9028126
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		e = g
		f = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		e = g
		f = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[64]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+28))
	l = k
	n = u
	o = g
	p = d
c:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	v = Fn12088(m, 0, 8389162, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return v
a:
	l = h
	n = h
	o = e
	p = f
	goto c
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	e = i
	f = r
	goto a
d:
	m.StepsLeft = c
	return 0
}
func Fn10029(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, j, q, r, g, k, s, e, c, h, d, t, u, v, w, l int32
	var x, y, z, A, n, B, C, D, f, E, F, o, G, H, i int32
	_ = p
	p = 75657536
	j = *(*int32)(unsafe.Add(a, _consts[65]))
	if j <= 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[66]))
	r = *(*int32)(unsafe.Add(a, _consts[67]))
	g = q + r*(j-1)
g:
	if g == 0 {
		goto c
	}
	k = l1 + 8
	s = *(*int32)(unsafe.Add(a, _consts[66]))
	e = l0
	c = g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(c) {
		goto i
	}
j:
	m.StepsLeft = b
	return base.B2i32(e == 0)
c:
	m.StepsLeft = b
	return 1
f:
	g = 0
	goto g
b:
	e = i
	c = c - 12
	goto h
d:
	if e < 2 {
		goto c
	}
	if h != 0 {
		goto k
	}
l:
	i = e - 1
	goto b
i:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch h - 159 {
	case 0:
		goto m
	case 1, 2:
		goto d
	case 3:
		goto n
	default:
	}
	if h != 62 {
		goto d
	}
	goto j
m:
	m.StepsLeft = b - 1
	n = Fn9970(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 671
	*(*uint16)(unsafe.Add(a, uint32(n)+24)) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D
	i = e
	goto b
n:
	m.StepsLeft = b - 1
	d = Fn9970(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(u)
	v = 162
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	if l1 == 0 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(l)
	if l == 1 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
e:
	A = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	i = e
	goto b
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	x = Fn9971(m, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	goto e
k:
	m.StepsLeft = b - 1
	f = Fn9970(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(F)
	o = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+o))))
	*(*uint8)(unsafe.Add(a, uint32(f)+25)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	goto l
}
func Fn10142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, f, k, l, n, o, c, p, q, e, r, s, g, t, u int32
	var v, h, i, w, x, y, z, A, B, C int32
	_ = z
	j = m.G0
	d = j - 336
	m.G0 = d
	f = d + 4
	base.MemoryFill(m, f, int32(0), int32(332))
	m.StepsLeft = b - 1
	k = Fn26286(m, l0)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	m.StepsLeft = b - 1
	c = Fn9710(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q | 268435456
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn9524(m, 44)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11436(m, e, 0, 280, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if g == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if t != 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[38]))
	v = *(*int32)(unsafe.Add(a, uint32(u+g)))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
d:
	h = 23995088
	i = 75659544
e:
	m.StepsLeft = b - 1
	Fn10141(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[63]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+76)))
	m.StepsLeft = b - 1
	z = Fn9692(m, c, h, c+44, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	m.StepsLeft = b - 1
	Fn9709(m, c, 1, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+240)) = 75659548
		m.G0 = d + 336
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
c:
	h = 23995024
	i = 75659540
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = e
	goto d
}
func Fn10283(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, s, t, u, v, w, x, c, y, h, z, A, B, f, e, l int32
	var i, n, o, j, d, C, p, g, q, r, D int32
	k = *(*int32)(unsafe.Add(a, _consts[69]))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if s == 92 {
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn11434(m, k, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = w
d:
	if c == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y != 2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if h&1 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[38]))
	A = *(*int32)(unsafe.Add(a, uint32(z+h)))
	if A != 0 {
		goto a
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	f = (B + 7) & -8
	e = *(*int32)(unsafe.Add(a, _consts[70]))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(f) <= uint32(l-i) {
		goto g
	}
	n = f + 16
	o = l - e
	if uint32(o) < uint32(n) {
		goto h
	}
	j = o
i:
	m.StepsLeft = b - 1
	d = Fn9574(m, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[70])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + j
	p = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = p + f
	g = p
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if q != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if r&1 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
a:
	m.StepsLeft = b
	return c
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	u = Fn11432(m, k, l0+17, t-1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		c = u
		goto d
	}
b:
	m.StepsLeft = b
	return 0
e:
	if h == 0 {
		goto f
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = i + f
	g = i
	goto j
h:
	j = n
	goto i
k:
	base.MemoryFill(m, g, int32(0), q)
	goto l
m:
	D = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(D+r))) = g
	m.StepsLeft = b
	return c
}
func Fn10284(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, l, u, v, w, x, c, y, h, z, A, B, f, e, n int32
	var i, o, p, j, d, C, q, g, r, s, D int32
	k = *(*int32)(unsafe.Add(a, _consts[69]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t == 92 {
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn11432(m, k, l0, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = w
d:
	if c == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y != 2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if h&1 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[38]))
	A = *(*int32)(unsafe.Add(a, uint32(z+h)))
	if A != 0 {
		goto a
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	f = (B + 7) & -8
	e = *(*int32)(unsafe.Add(a, _consts[70]))
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(f) <= uint32(n-i) {
		goto g
	}
	o = f + 16
	p = n - e
	if uint32(p) < uint32(o) {
		goto h
	}
	j = p
i:
	m.StepsLeft = b - 1
	d = Fn9574(m, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[70])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + j
	q = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = q + f
	g = q
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if r != 0 {
		goto k
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if s&1 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
a:
	m.StepsLeft = b
	return c
c:
	l = 1
	m.StepsLeft = b - 1
	u = Fn11432(m, k, l0+l, l1-l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		c = u
		goto d
	}
b:
	m.StepsLeft = b
	return 0
e:
	if h == 0 {
		goto f
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = i + f
	g = i
	goto j
h:
	j = o
	goto i
k:
	base.MemoryFill(m, g, int32(0), r)
	goto l
m:
	D = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(D+s))) = g
	m.StepsLeft = b
	return c
}
func Fn10454(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, d, q, r, h, s, t, u, v, k, w, e, i, x, l int32
	var f, y, z, n, A, B, C, g, j, D, o, E, F int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if q == 0 {
		g = d
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 10 {
		goto d
	}
	e = d
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if l&65280 != 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if B&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11380(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
a:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F + 28
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if o&65280 == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if s != 0 {
		goto i
	}
	k = h + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if w == 0 {
		g = k
		goto b
	}
	e = k
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	Fn10277(m, d, c, 1, int32(uint32(u)>>31))
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
	goto g
h:
	m.StepsLeft = b - 1
	Fn12035(m, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn10468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, e, z, A, d, o, p, B, j, t, h, C, q, r, u int32
	var v, f, k, D, E, w, g, F, G, H, I, J, i, K, L, N int32
	var s, l, O, P, Q, x, R, S, T, n int32
	y = m.G0
	c = y - 16
	m.G0 = c
	e = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch z - 4 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 6:
		goto k
	}
	m.StepsLeft = b - 1
	H = Fn10269(m, l0, e, c, l2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	switch H - 4 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	n = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return n
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if O&4 == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(P) <= uint32(l) {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = Q + l<<4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if R != 0 {
		n = x
		goto d
	}
f:
	m.StepsLeft = b - 1
	S = Fn11489(m, l0, l)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	n = S
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	l = s
	goto e
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	s = N
	goto g
b:
	m.StepsLeft = b - 1
	K = Fn11474(m, l0, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	n = K
	goto d
k:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	e = G + 8
	goto h
j:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < o {
		i = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o <= 47 {
		goto n
	}
o:
	j = d + 16
	t = c + 12
	h = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	q = base.B2i32(C == 45)
	r = int32(*(*int8)(unsafe.Add(a, uint32(j+q))))
	if base.B2i32(r == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		g = h
		goto a
	}
	u = p - q
	v = 10
	if base.B2i32(v < u)|base.B2i32(u == v)&base.B2i32(51 <= r) != 0 {
		g = h
		goto a
	}
	f = r - 48
	k = q + 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	if p == k {
		goto q
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
	w = (E - 48) & 255
	if 9 < uint32(w) {
		g = h
		goto a
	}
	f = f*10 + w
	k = k + 1
	goto p
i:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	s = A
	goto g
n:
	if o != 45 {
		i = d
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((B-58)&255) < 246 {
		i = d
		goto b
	}
	goto o
r:
	if g == 0 {
		i = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = F
	goto e
a:
	goto r
q:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if D == 45 {
		goto s
	}
	if f < 0 {
		g = h
		goto a
	}
t:
	g = 1
	goto a
s:
	if f-1 < 0 {
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0 - f
	goto t
m:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	i = J
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn10525(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, v, w, e, x, f, o, p, y, g, q, h, r, z, A int32
	var c, B, C, D, E, d, F, i, G, H, j, s, I, J, k, K int32
	var t, L, u, N, O, P int32
	_ = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if v == 0 {
		goto e
	}
	e = n
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o == 12 {
		goto g
	}
	g = f
	q = o
h:
	if q != 10 {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	r = h + 8
	z = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if z == 0 {
		c = r
		goto b
	}
	m.StepsLeft = b - 1
	Fn10523(m, h, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = r
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if F == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + H
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if s&65280 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if K == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	u = L - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn12035(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P + 28
e:
	m.StepsLeft = b - 1
	Fn10273(m, l, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		e = 75657976
		goto f
	}
a:
	m.StepsLeft = b
	return 0
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, c, c, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = c
	goto i
g:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	g = p
	q = y
	goto h
}
func Fn10601(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, i, j, k, s, e, l, t, f, u, d, g int32
	var v, w, h, n, x, y, z, A, B int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 4 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = l0 + s
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if u != 0 {
		goto e
	}
	d = f + 8
a:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + w
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if n&65280 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn11917(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 28
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j + 1
	if k < j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
j:
	m.StepsLeft = b
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
	goto j
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn11355(m, f, l0+z, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto h
d:
	if l != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn10267(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
		d = e
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	goto g
}
func Fn10603(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, i, j, k, s, e, l, t, f, u, d, g int32
	var v, w, h, n, x, y, z, A, B int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 4 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = l0 + s
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if u != 0 {
		goto e
	}
	d = f + 8
a:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + w
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if n&65280 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn11919(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 28
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j - 1
	if j <= k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
j:
	m.StepsLeft = b
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
	goto j
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn11355(m, f, l0+z, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto h
d:
	if l != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn10267(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
		d = e
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	goto g
}
func Fn11004(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, t, f, g, u, v, h, i, w, x, y, j, z, A, k int32
	var B, C, l, c, n, D, o, p, E, q, F, r, s, G, H int32
	e = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if int32(uint32(d)>>(uint(g)%32))&1 != 0 {
		j = f
		goto e
	}
	if g != 10 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if int32(uint32(d)>>(uint(w)%32))&1 == 0 {
		c = e
		goto a
	}
	j = i + 8
e:
	if d != 512 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	k = Fn11509(m, 75662772, A)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	l = C
h:
	if l != 0 {
		goto b
	}
	c = e
a:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if E != 1 {
		r = p
		goto c
	}
	s = p
k:
	m.StepsLeft = b - 1
	G = Fn10296(m, l0, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	m.StepsLeft = b
	return G
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
f:
	if g != 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn10267(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	if v != 0 {
		goto l
	}
	h = 1
	c = int32(uint32(d)>>(uint(h)%32)) & h
	goto a
d:
	m.StepsLeft = b
	return 0
b:
	c = 1
	goto a
g:
	l = 0
	goto h
c:
	m.StepsLeft = b
	return r
m:
	if c == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if F == 1 {
		s = q
		goto k
	}
	r = q
	goto c
i:
	if n == 34 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto o
	}
	o = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = o
	m.StepsLeft = b
	return l1 + 28
o:
	o = 3
	goto p
j:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn11041(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, v, d, k, l, w, c, n, o, x, p, e, q, y, z, f int32
	var A, B, g, C, D, E, h, F, r, s, G, H, I, J, i, K int32
	var t, L, u, N, O, P int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k == 12 {
		goto e
	}
	c = d
	n = k
f:
	switch n&255 - 8 {
	case 0:
		p = c
		goto c
	default:
	case 2:
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn10491(m, c, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if K == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	u = L - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn12035(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P + 28
c:
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = y + z
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	m.StepsLeft = b - 1
	g = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, q, 2, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn11042(m, e, q, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if x != 8 {
		goto h
	}
	p = o + 8
	goto c
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	c = l
	n = w
	goto f
a:
	m.StepsLeft = b
	return 0
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if D == 15 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h != 0 {
		goto k
	}
	s = 0
l:
	m.StepsLeft = b - 1
	Fn10607(m, g, s, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 1
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if F&33554431 != 0 {
		goto m
	}
	r = 0
n:
	s = r
	goto l
m:
	r = h
	goto n
}
func Fn11059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, e, k, A, c, B, C, f, D, l, n, i, j, o, p, E int32
	var F, q, g, r, h, s, G, H, I, d, J, K, t, L, u, v int32
	var N, w, O, x, y, P, Q int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = l0 + z
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	switch k - 8 {
	case 0:
		goto g
	case 1:
		goto c
	case 2:
		goto h
	default:
	}
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn10267(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	d = 0
d:
	J = *(*int32)(unsafe.Add(b, _consts[11]))
	if J == 0 {
		goto i
	}
j:
	K = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return K
i:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if t != 18 {
		goto k
	}
	if d != 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(b, _consts[72])))
	if N != 1 {
		x = v
		goto e
	}
	y = v
m:
	m.StepsLeft = a - 1
	P = Fn10296(m, l0, y)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a
	return P
h:
	H = *(*int32)(unsafe.Add(b, uint32(e)))
	e = H + 8
	goto f
g:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	c = Fn10220(m, 0, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+G)+8)) = 0
	goto j
a:
	m.StepsLeft = a
	return 0
n:
	C = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(C)+16))
	if c == f {
		d = 1
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if D&1 != 0 {
		goto o
	}
	q = f
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(q)+8))
	r = base.B2i32(g == c)
	if g == c {
		h = r
		goto b
	}
	if g != 0 {
		q = g
		goto p
	}
	h = r
b:
	s = h
q:
	d = s
	goto d
o:
	l = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if l == 0 {
		goto r
	}
	n = l + 1
	i = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = n - 1
	o = 0
	p = base.B2i32(j != o)
	if j == o {
		h = p
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(f)+288))
	F = *(*int32)(unsafe.Add(b, uint32(E+i)))
	if F != c {
		n = j
		i = i + 4
		goto s
	}
	h = p
	goto b
r:
	s = 0
	goto q
e:
	m.StepsLeft = a
	return x
t:
	if d == 0 {
		goto u
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(b, _consts[72])))
	if O == 1 {
		y = w
		goto m
	}
	x = w
	goto e
k:
	if t == 34 {
		goto t
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if d != 0 {
		goto v
	}
	u = 2
w:
	*(*int32)(unsafe.Add(b, uint32(l0+L)+8)) = u
	m.StepsLeft = a
	return l1 + 28
v:
	u = 3
	goto w
l:
	m.StepsLeft = a
	return l1 + 56
u:
	m.StepsLeft = a
	return l1 + 56
}
func Fn11079(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, d, s, e, t, f, g, u, h, i, v, w, x, y, z int32
	var A, B, c, C, D, j, E, k, l, F, n, G, o, p, H, I int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch s - 8 {
	case 0:
		f = d
		goto a
	default:
	case 2:
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = B & 1
b:
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	if C != 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if F != 1 {
		o = l
		goto c
	}
	p = l
i:
	m.StepsLeft = b - 1
	H = Fn10296(m, l0, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	m.StepsLeft = b
	return H
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = A & 1
	goto b
a:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = h & 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(g)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+40))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, u, i, v+h&-2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	c = y ^ i
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if t != 8 {
		goto j
	}
	f = e + 8
	goto a
d:
	m.StepsLeft = b
	return 0
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D
c:
	m.StepsLeft = b
	return o
k:
	if c == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if G == 1 {
		p = n
		goto i
	}
	o = n
	goto c
g:
	if j == 34 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	k = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = k
	m.StepsLeft = b
	return l1 + 28
m:
	k = 3
	goto n
h:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn11106(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, n, o, p, q, r, s, t, u, d, g, v, h, e, i, w int32
	var j, f, x, y, k, z, A, l int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if n&2 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn12036(m, b+56)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn12036(m, b+72)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if t&16 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if j&65280 == 0 {
		goto b
	}
	f = i
e:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
c:
	m.StepsLeft = c - 1
	o = Fn11104(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = c
		return o
	}
a:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	Fn12105(m, 8, 8750807, 0)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	if h&65280 != 0 {
		f = g
		goto e
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	goto g
}
func Fn11362(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, c, v, h, i, w, j, k, x, y, f, l, n, o, p int32
	var q, r, s, z, A, d, B, C, D, E, F, G, t, H, g, I int32
	var J, K int64
	e = 0
	u = m.G0
	c = u - 80
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	h = 1
	if v != h {
		goto c
	}
	k = l0 + 48
	m.StepsLeft = b - 1
	x = Fn9649(m, k, c+32, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto e
	}
	l = 9
f:
	if f != 0 {
		goto g
	}
	n = 12
h:
	o = k
	p = l
	q = f
	r = 1
	s = n
i:
	m.StepsLeft = b - 1
	Fn9614(m, p, r, q, s, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9650(m, c+12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if B == 0 {
		goto j
	}
k:
	D = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	Fn12111(m, D, 8752050, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
c:
	i = 1
	m.StepsLeft = b - 1
	Fn9613(m, i, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		j = 0
		o = j
		p = h
		q = e
		r = e
		s = j
		goto i
	}
a:
	m.StepsLeft = b
	return
e:
	l = 2
	goto f
g:
	n = 0
	goto h
l:
	base.MemoryCopy(m, d+112, c+32, int32(48))
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = F
	J = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = K
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+129)))
	if G != 0 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if g == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	goto b
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if C == 0 {
		goto l
	}
	goto k
m:
	t = *(*int32)(unsafe.Add(a, uint32(d)+120))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
	goto n
}
func Fn11384(m *base.Module) {
	a := m.StepsLeft
	b := m.M
	var n, h, e, o, p, c, f, i, q, r, s, d, x, j, g, k int32
	var t, u, y, l, v, z, w int32
	n = *(*int32)(unsafe.Add(b, _consts[74]))
	h = *(*int32)(unsafe.Add(b, _consts[75]))
	if n != h+1 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	if h != 0 {
		goto d
	}
	w = 1
e:
	*(*int32)(unsafe.Add(b, _consts[74])) = w
	*(*int32)(unsafe.Add(b, _consts[76])) = 0
	goto c
d:
	e = *(*int32)(unsafe.Add(b, _consts[77]))
	o = 2
	p = 4
	c = e + p
	f = e + n<<(uint(o)%32) - p
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(f) {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(b, _consts[75]))
	w = z + 1
	goto e
f:
	i = c - 4
	q = c + (-4 - e)
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = q + r
	d = i + r
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	if x&3 != 1 {
		i = d
		q = s
		goto h
	}
	j = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = j - 4
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k&3 == 1 {
		j = g
		goto i
	}
	t = g + 4
	if uint32(t) <= uint32(d) {
		c = d
		f = t
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = k
	u = k & -4
	y = *(*int32)(unsafe.Add(b, uint32(u)+4))
	l = s >> 2
	if 524288 <= uint32(l) {
		goto j
	}
	v = l
k:
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = y&-1073740801 + v<<10
	if uint32(e+h<<(uint(o)%32)) < uint32(g) {
		c = i + 8
		f = g
		goto a
	}
	goto g
j:
	v = l&524287 | 524288
	goto k
}
func Fn11513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, h, t, q, f, i, u, v, g, j, w, x, e, k, l int32
	var r, y, z, n, o, s, A, B, p int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(d) < uint32(c) {
		goto e
	}
	h = d
f:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = t & 4
	if q != 0 {
		goto g
	}
	g = d
	j = d*24 + 8
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == h {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w+j))))
	if x != 0 {
		e = g
		goto b
	}
	g = g + 1
	j = j + 24
	goto h
e:
	h = c
	goto f
a:
	m.StepsLeft = a
	return -1
b:
	if uint32(c) <= uint32(e) {
		goto a
	}
	if q != 0 {
		goto i
	}
	n = e
	o = e*24 + 32
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == c-1 {
		goto c
	}
	s = n + 1
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(A+o))))
	if B == 0 {
		n = s
		o = o + 24
		goto j
	}
	p = s
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	m.StepsLeft = a
	return 0
g:
	f = d
	i = d<<4 | 8
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == h {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u+i))))
	if v != 0 {
		e = f
		goto b
	}
	f = f + 1
	i = i + 16
	goto k
c:
	p = c
	goto d
i:
	k = e
	l = e<<4 + 24
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == c-1 {
		goto c
	}
	r = k + 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y+l))))
	if z == 0 {
		k = r
		l = l + 16
		goto l
	}
	p = r
	goto d
}
func Fn11566(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, u, n, o, f, d, p, h, q, r, i, c, v, s, e int32
	var w, t, x, g, y, j, z, A int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&4194304 != 0 {
		goto c
	}
	if k&16777216 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if z&64 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A + 1
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	n = u << 3
	o = n | 4
	f = (n + 11) & -8
	d = *(*int32)(unsafe.Add(a, _consts[70]))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(f) <= uint32(p-h) {
		goto d
	}
	q = f + 16
	r = p - d
	if uint32(r) < uint32(q) {
		goto e
	}
	i = r
f:
	m.StepsLeft = b - 1
	c = Fn9574(m, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[70])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + i
	s = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = s + f
	e = s
g:
	if o != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w&-30408705 | 5242880
	t = e + 4
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	g = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t+x<<3) <= uint32(g) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11566(m, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	g = g + 8
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = h + f
	e = h
	goto g
e:
	i = q
	goto f
b:
	m.StepsLeft = b
	return
h:
	base.MemoryCopy(m, e, l, o)
	goto i
}
func Fn11880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, e, f, b, g, p, c, h, i, q, j, d int32
	var k, r, s, l float64
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	e = n | o<<4&240
	switch e - 68 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	switch e - 84 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		d = 2
	}
c:
	return d
b:
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	d = 0
	goto c
a:
	j = 5
	goto d
f:
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(l, float64(0)) != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(q), l)
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i == 0 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(s, base.F64_convert_i32_s(i))
	goto a
h:
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(k, float64(0)) != 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(r, k)
	goto a
e:
	f = 1
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch b + f {
	case 0:
		goto i
	case 1:
		d = f
		goto c
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = p
j:
	h = base.I32_div_s(c, b)
	if c == h*b {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(c), base.F64_convert_i32_s(b))
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != -2147483648 {
		c = g
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4746794007248502784
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	j = 4
	goto d
}
func Fn12020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, l, n, d, o, p, q, r, s, c, t, H, I, e, J, f int32
	var K, g, L, u, v, w, h, j, i, x, y, z, k, A, N int32
	var B, O, P, C, D, E, Q, F int64
	_ = I
	G = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	n = G - l
	if n != 0 {
		goto b
	}
	d = l<<2 + 16
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0+d)))
	p = *(*int32)(unsafe.Add(b, uint32(l1+d)))
	if o != p {
		goto d
	}
	r = 4
	if 24 < d+r {
		d = d - r
		goto c
	}
	s = 0
e:
	c = s
f:
	if c == 0 {
		goto g
	}
	I = base.B2i32(c < 0)
	if c < 0 {
		goto h
	}
	e = l0
i:
	J = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	f = Fn12012(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = int32(uint32(c) >> 31)
	if c < 0 {
		goto k
	}
	g = l1
l:
	L = *(*int32)(unsafe.Add(b, uint32(g)+16))
	u = 20
	v = e + u
	w = *(*int32)(unsafe.Add(b, uint32(e)+16))
	h = 20
	B = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int64(*(*uint32)(unsafe.Add(b, uint32(h+e))))
	P = int64(*(*uint32)(unsafe.Add(b, uint32(g+h))))
	C = O - (B + P)
	*(*uint32)(unsafe.Add(b, uint32(h+f))) = uint32(C)
	D = int64(uint64(C)>>32) & 1
	j = h + 4
	if uint32(g+j) < uint32(g+L<<2+u) {
		h = j
		B = D
		goto m
	}
	i = j - 20
	E = D
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = i + f
	y = v + i
	if uint32(v+w<<2) <= uint32(y) {
		goto o
	}
	Q = int64(*(*uint32)(unsafe.Add(b, uint32(y))))
	F = Q - E
	*(*uint32)(unsafe.Add(b, uint32(x+20))) = uint32(F)
	i = i + 4
	E = int64(uint64(F)>>32) & 1
	goto n
b:
	s = n
	goto e
d:
	if uint32(o) < uint32(p) {
		goto p
	}
	q = 1
q:
	c = q
	goto f
p:
	q = -1
	goto q
g:
	m.StepsLeft = a - 1
	t = Fn12012(m, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		*(*int64)(unsafe.Add(b, uint32(t)+16)) = 1
		m.StepsLeft = a
		return t
	}
j:
	m.StepsLeft = a
	return 0
h:
	e = l1
	goto i
k:
	g = l0
	goto l
a:
	m.StepsLeft = a
	return f
o:
	z = w + 1
	k = x + 16
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = z - 1
	N = *(*int32)(unsafe.Add(b, uint32(k)))
	if N == 0 {
		z = A
		k = k - 4
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = A
	goto a
	goto a
}
func Fn12057(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, J, K, c, L, N, O, p, P, q, Q, r, s, f, R, S int32
	var g, t, d, T, U, h, k, V, u, e, W, X, Y, v, Z, w int32
	var aa, x, y, i, ab, ac, l, z, ad, ae, af, A, ag, ah, B, ai int32
	var aj, ak, C, al, D, am, E, F, j, an, ao, n, G, ap, aq, ar int32
	var H, as, at, I, au int32
	_ = K
	o = 75659200
	J = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[79])) = J
	K = 75659152
	c = int32(uint32(l0) >> 3)
	L = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if L&4 != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[81]))
	Q = *(*int32)(unsafe.Add(a, _consts[82]))
	r = q + (Q|c)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto b
	}
	f = s + q
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if c == R {
		goto k
	}
l:
	r = f + 12
	goto j
a:
	I = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	au = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (au - I) >> 4
	m.StepsLeft = b
	return
m:
	if g == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	d = t & -4
	switch t&3 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto a
	}
c:
	goto m
b:
	g = 0
	goto c
i:
	N = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(N) <= uint32(c) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[81]))
	p = O + c<<4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if P != 0 {
		g = p
		goto c
	}
	goto b
k:
	S = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if S == 0 {
		g = f
		goto c
	}
	goto l
n:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ai&4 != 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = D + (am|c)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto d
	}
	j = F + D
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if c == an {
		goto r
	}
s:
	E = j + 12
	goto q
o:
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = U
	k = T * 24
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if V == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u&3 != 1 {
		goto e
	}
	e = u & -4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if W&4 != 0 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = w + (aa|c)<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == -1 {
		goto f
	}
	i = y + w
	ab = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if c == ab {
		goto w
	}
x:
	x = i + 12
	goto v
e:
	B = 24
	h = h + B
	k = k - B
	goto t
y:
	z = *(*int32)(unsafe.Add(a, _consts[79]))
	ad = *(*int32)(unsafe.Add(a, _consts[84]))
	if z == ad {
		goto z
	}
	A = z
A:
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	ag = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 13
	ah = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = ah + 16
	goto e
g:
	goto y
f:
	l = 0
	goto g
u:
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(X) <= uint32(c) {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = Y + c<<4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Z != 0 {
		l = v
		goto g
	}
	goto f
w:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ac == 0 {
		l = i
		goto g
	}
	goto x
z:
	m.StepsLeft = b - 1
	Fn11393(m, o)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		af = *(*int32)(unsafe.Add(a, _consts[79]))
		A = af
		goto A
	}
B:
	m.StepsLeft = b
	return
C:
	G = *(*int32)(unsafe.Add(a, _consts[79]))
	ap = *(*int32)(unsafe.Add(a, _consts[84]))
	if G == ap {
		goto D
	}
	H = G
E:
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	as = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 13
	at = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = at + 16
	goto a
h:
	goto C
d:
	n = 0
	goto h
p:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aj) <= uint32(c) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = ak + c<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if al != 0 {
		n = C
		goto h
	}
	goto d
r:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ao == 0 {
		n = j
		goto h
	}
	goto s
D:
	m.StepsLeft = b - 1
	Fn11393(m, o)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, _consts[79]))
	H = ar
	goto E
}
func Fn12189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var k, v, l, d, a, n, o, c, p, w, x, q, r, y, z, A int32
	var f, g, s, t, u, h, i, j int32
	k = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < k {
		goto d
	}
	s = l3
	t = l1
e:
	u = t - l1
	h = s
	i = u
	j = u
b:
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	*(*int32)(unsafe.Add(b, uint32(l4))) = h - l3
	m.StepsLeft = e
	return j
a:
	h = d
	i = a - l1
	j = -3
	goto b
d:
	v = *(*int32)(unsafe.Add(b, uint32(l2)))
	l = l1 + v
	d = l3
	a = l1
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	o = base.I32_extend8_s(n)
	if 0 <= o {
		goto g
	}
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0+n<<1-256))))
	if c == 0 {
		goto h
	}
	p = l - a
	if uint32(c) <= 2047 {
		goto i
	}
	if p < 3 {
		goto a
	}
	q = 63
	r = 128
	y = c&q | r
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(y)
	z = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(z)
	A = int32(uint32(c)>>6)&q | r
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(A)
	f = a + 3
c:
	g = d + 1
	if uint32(g) < uint32(l3+k) {
		d = g
		a = f
		goto f
	}
	s = g
	t = f
	goto e
g:
	if uint32(l) <= uint32(a) {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(o)
	f = a + 1
	goto c
h:
	h = d
	i = a - l1
	j = -2
	goto b
i:
	if p < 2 {
		goto a
	}
	w = c&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(w)
	x = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(x)
	f = a + 2
	goto c
}
func Fn12262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, g, w, c, x, y, z, A, B, C, d, h, r, s, D, E int32
	var F, p, t, G, e, H, I, J, K, L, N, f, i, O, k, q int32
	var P, Q, R, l, S, u, n, T, o, U, j int32
	v = m.G0
	g = v - 32
	m.G0 = g
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+362)))
	if w&16 == 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	if r == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(r)+20))
	if s != 0 {
		goto k
	}
	p = 0
l:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if p|base.B2i32(t != 1) != 0 {
		k = p
		q = t
		goto h
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+362)))
	if G&16 == 0 {
		goto m
	}
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch H - 97 {
	case 0:
		goto n
	default:
		f = e
	case 6:
		goto o
	case 11:
		goto p
	case 16:
		goto q
	}
a:
	i = f
c:
	O = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = i
	q = O
h:
	if base.B2i32(q != 1)|k == 0 {
		goto r
	}
	l = k
s:
	if l != 0 {
		goto t
	}
g:
	m.StepsLeft = a - 1
	Fn12249(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	j = 0
e:
	m.G0 = g + 32
	m.StepsLeft = a
	return j
i:
	c = 0
	if l1 == c {
		d = c
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch x - 97 {
	case 0:
		goto u
	default:
		d = c
	case 6:
		goto v
	case 11:
		goto w
	case 16:
		goto x
	}
b:
	h = d
f:
	if h != 0 {
		j = h
		goto e
	}
	goto j
x:
	m.StepsLeft = a - 1
	C = Fn12622(m, l1, 8438759)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		d = c
		goto b
	}
	d = 58503688
	goto b
u:
	m.StepsLeft = a - 1
	A = Fn12622(m, l1, 8569933)
	b = m.M
	a = m.StepsLeft
	if A != 0 {
		goto y
	}
	m.StepsLeft = a - 1
	B = Fn12622(m, l1, 8493091)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		d = c
		goto b
	}
	h = 58503608
	goto f
v:
	m.StepsLeft = a - 1
	z = Fn12622(m, l1, 8457753)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		d = c
		goto b
	}
	h = 58503448
	goto f
w:
	m.StepsLeft = a - 1
	y = Fn12622(m, l1, 8453147)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		d = c
		goto b
	}
	h = 58503368
	goto f
y:
	h = 58503528
	goto f
t:
	u = *(*int32)(unsafe.Add(b, uint32(l)+48))
	if u == 3 {
		goto z
	}
	if base.B2i32(l2 == 0)|base.B2i32(u != 2) != 0 {
		j = l
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = l1
	o = 0
	m.StepsLeft = a - 1
	Fn12322(m, l0, 1, 29, 3, l1, o, o, o, 9099307, g+16)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	j = o
	goto e
k:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	E = m.T0[s].(func(*base.Module, int32, int32) int32)(m, D, l1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		p = E
		goto l
	}
d:
	m.StepsLeft = a
	return 0
m:
	k = 0
	q = 1
	goto h
q:
	m.StepsLeft = a - 1
	N = Fn12622(m, l1, 8438759)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		f = e
		goto a
	}
	f = 58503688
	goto a
n:
	m.StepsLeft = a - 1
	K = Fn12622(m, l1, 8569933)
	b = m.M
	a = m.StepsLeft
	if K != 0 {
		goto A
	}
	m.StepsLeft = a - 1
	L = Fn12622(m, l1, 8493091)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		f = e
		goto a
	}
	i = 58503608
	goto c
o:
	m.StepsLeft = a - 1
	J = Fn12622(m, l1, 8457753)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		f = e
		goto a
	}
	i = 58503448
	goto c
p:
	m.StepsLeft = a - 1
	I = Fn12622(m, l1, 8453147)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		f = e
		goto a
	}
	i = 58503368
	goto c
A:
	i = 58503528
	goto c
r:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if P != l0 {
		goto g
	}
	m.StepsLeft = a - 1
	Q = Fn12369(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	l = Q
	goto s
z:
	*(*int32)(unsafe.Add(b, uint32(g))) = l1
	n = 0
	m.StepsLeft = a - 1
	Fn12322(m, l0, 1, 28, 3, l1, n, n, n, 9071359, g)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	j = n
	goto e
}
func Fn12333(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c := m.M
	var o, D, f, E, k, p, q, r, F, G, H, l, s, I, i, J int32
	var K, L, N, t, O, u, e, v, a, w, x, y, z, j, P, Q int32
	var R, g, S, T, A, n, B, b, h, U, C, V int32
	o = 0
	D = m.G0
	f = D - 32
	m.G0 = f
	*(*int32)(unsafe.Add(c, uint32(f)+28)) = o
	if l0 == o {
		goto d
	}
	E = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	if E == 0 {
		goto d
	}
	k = f + 28
	p = 0
	if k == p {
		goto l
	}
	*(*int32)(unsafe.Add(c, uint32(k))) = 0
	if uint32(l1-32) < 4294967265 {
		goto m
	}
	if l1 != 1 {
		goto n
	}
o:
	e = 0
c:
	if e != 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	R = *(*int32)(unsafe.Add(c, uint32(f)+28))
	m.StepsLeft = d - 1
	g = Fn12334(m, Q, R)
	c = m.M
	d = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	switch g - 1524 {
	case 0:
		goto q
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto f
	case 19:
		n = 2
		goto g
	default:
	}
	if g == 0 {
		goto r
	}
	if g != 1500 {
		goto f
	}
q:
	T = *(*int32)(unsafe.Add(c, uint32(l0)+104))
	if T != 0 {
		goto s
	}
	A = 1
t:
	n = A
g:
	switch g - 1 {
	case 0:
		goto u
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		B = 8681909
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 17:
		goto C
	case 18:
		goto D
	case 19:
		goto E
	case 20:
		goto F
	case 22:
		goto G
	case 23:
		goto H
	case 24:
		goto I
	case 31:
		goto J
	case 32:
		goto K
	case 33:
		goto L
	case 35, 36:
		goto M
	case 37:
		goto N
	case 38:
		goto O
	case 42:
		goto P
	case 43:
		goto Q
	case 45:
		goto R
	case 47:
		goto S
	case 48:
		goto T
	case 49:
		goto U
	case 50:
		goto V
	case 51:
		goto W
	case 53:
		goto X
	case 54:
		goto Y
	case 55:
		goto Z
	case 56:
		goto aa
	case 58:
		goto ab
	case 59:
		goto ac
	case 60:
		goto ad
	case 61:
		goto ae
	case 63:
		goto af
	case 66:
		goto ag
	case 68:
		goto ah
	case 69:
		goto ai
	case 70:
		goto aj
	case 72:
		goto ak
	case 73:
		goto al
	case 74:
		goto am
	case 77:
		goto an
	case 78:
		goto ao
	case 79:
		goto ap
	case 80:
		goto aq
	case 81:
		goto ar
	case 82:
		goto as
	case 83:
		goto at
	case 84:
		goto au
	case 85:
		goto av
	case 87:
		goto aw
	case 88:
		goto ax
	case 91:
		goto ay
	case 94:
		goto az
	case 95:
		goto aA
	case 109:
		goto aB
	case 113:
		goto aC
	case 114:
		goto h
	case 115:
		goto aD
	case 116:
		goto aE
	case 117:
		goto aF
	default:
	}
	switch g - 1500 {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	case 4:
		goto aK
	case 5:
		goto aL
	case 6:
		goto aM
	case 7:
		goto aN
	case 8:
		goto aO
	case 9:
		goto aP
	case 10:
		goto aQ
	case 11:
		goto aR
	case 12:
		goto aS
	case 13:
		goto aT
	case 14:
		goto aU
	case 15:
		goto h
	case 16:
		goto aV
	case 17:
		goto aW
	case 18:
		goto aX
	case 19:
		goto aY
	case 20:
		goto aZ
	case 21:
		goto a0
	case 22:
		goto a1
	case 23:
		goto a2
	case 24:
		goto a3
	case 25:
		goto a4
	case 26:
		goto a5
	case 27:
		goto a6
	case 28:
		goto a7
	case 29:
		goto a8
	case 30:
		goto a9
	case 31:
		goto ba
	case 32:
		goto bb
	case 33:
		goto bc
	case 34:
		goto bd
	case 35:
		goto be
	case 36:
		goto bf
	case 37:
		goto bg
	case 38:
		goto bh
	case 39:
		goto bi
	case 40:
		goto bj
	case 41:
		goto bk
	case 42:
		goto bl
	case 43:
		goto bm
	case 44:
		goto bn
	case 45:
		goto bo
	case 46:
		goto bp
	case 47:
		goto bq
	case 48:
		goto br
	case 49:
		goto bs
	case 50:
		goto bt
	case 51:
		goto bu
	case 52:
		goto bv
	case 53:
		goto bw
	case 54:
		goto bx
	case 55:
		goto by
	case 56:
		goto bz
	case 57:
		goto bA
	default:
	}
v:
	B = 8731347
y:
	b = B
a:
	h = 0
	*(*int32)(unsafe.Add(c, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(c, uint32(f))) = b
	m.StepsLeft = d - 1
	Fn12322(m, l0, 8, g, n, h, h, h, h, 9075594, f)
	c = m.M
	d = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto e
	}
d:
	m.G0 = f + 32
	m.StepsLeft = d
	return
l:
	e = 115
	goto c
m:
	e = 32
	goto c
n:
	q = l1 * 28
	r = int32(1) << (uint(l1) % 32)
	if r&3671025 == 0 {
		u = q + 24085696
		goto i
	}
	if r&385 != 0 {
		goto bB
	}
	F = *(*int32)(unsafe.Add(c, _consts[85]))
	if F == 0 {
		goto bC
	}
	G = *(*int32)(unsafe.Add(c, _consts[86]))
	if G <= 0 {
		goto bD
	}
	H = *(*int32)(unsafe.Add(c, uint32(q)+uint32(_consts[87])))
	l = 0
	s = p
bE:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	I = *(*int32)(unsafe.Add(c, _consts[85]))
	i = *(*int32)(unsafe.Add(c, uint32(I+l)))
	J = *(*int32)(unsafe.Add(c, uint32(i)))
	m.StepsLeft = d - 1
	K = Fn12625(m, H, J)
	c = m.M
	d = m.StepsLeft
	if K != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(c, uint32(i)+4))
	if L == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(c, uint32(i)+8))
	if N != 0 {
		u = i
		goto i
	}
j:
	t = s + 1
	O = *(*int32)(unsafe.Add(c, _consts[86]))
	if t < O {
		l = l + 4
		s = t
		goto bE
	}
	e = 32
	goto c
i:
	*(*int32)(unsafe.Add(c, uint32(k))) = u
	goto o
bB:
	e = 32
	goto c
bC:
	e = 32
	goto c
bD:
	e = 32
	goto c
p:
	switch e - 1 {
	case 0:
		goto bF
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto bG
	case 3:
		goto bH
	case 4:
		goto bI
	case 5:
		v = 8681909
		goto bJ
	case 6:
		goto bK
	case 7:
		goto bL
	case 8:
		goto bM
	case 17:
		goto bN
	case 18:
		goto bO
	case 19:
		goto bP
	case 20:
		goto bQ
	case 22:
		goto bR
	case 23:
		goto bS
	case 24:
		goto bT
	case 31:
		goto bU
	case 32:
		goto bV
	case 33:
		goto bW
	case 35, 36:
		goto bX
	case 37:
		goto bY
	case 38:
		goto bZ
	case 42:
		goto b0
	case 43:
		goto b1
	case 45:
		goto b2
	case 47:
		goto b3
	case 48:
		goto b4
	case 49:
		goto b5
	case 50:
		goto b6
	case 51:
		goto b7
	case 53:
		goto b8
	case 54:
		goto b9
	case 55:
		goto ca
	case 56:
		goto cb
	case 58:
		goto cc
	case 59:
		goto cd
	case 60:
		goto ce
	case 61:
		goto cf
	case 63:
		goto cg
	case 66:
		goto ch
	case 68:
		goto ci
	case 69:
		goto cj
	case 70:
		goto ck
	case 72:
		goto cl
	case 73:
		goto cm
	case 74:
		goto cn
	case 77:
		goto co
	case 78:
		goto cp
	case 79:
		goto cq
	case 80:
		goto cr
	case 81:
		goto cs
	case 82:
		goto ct
	case 83:
		goto cu
	case 84:
		goto cv
	case 85:
		goto cw
	case 87:
		goto cx
	case 88:
		goto cy
	case 91:
		goto cz
	case 94:
		goto cA
	case 95:
		goto cB
	case 109:
		goto cC
	case 113:
		goto cD
	case 114:
		goto k
	case 115:
		goto cE
	case 116:
		goto cF
	case 117:
		goto cG
	default:
	}
	switch e - 1500 {
	case 0:
		goto cH
	case 1:
		goto cI
	case 2:
		goto cJ
	case 3:
		goto cK
	case 4:
		goto cL
	case 5:
		goto cM
	case 6:
		goto cN
	case 7:
		goto cO
	case 8:
		goto cP
	case 9:
		goto cQ
	case 10:
		goto cR
	case 11:
		goto cS
	case 12:
		goto cT
	case 13:
		goto cU
	case 14:
		goto cV
	case 15:
		goto k
	case 16:
		goto cW
	case 17:
		goto cX
	case 18:
		goto cY
	case 19:
		goto cZ
	case 20:
		goto c0
	case 21:
		goto c1
	case 22:
		goto c2
	case 23:
		goto c3
	case 24:
		goto c4
	case 25:
		goto c5
	case 26:
		goto c6
	case 27:
		goto c7
	case 28:
		goto c8
	case 29:
		goto c9
	case 30:
		goto da
	case 31:
		goto db
	case 32:
		goto dc
	case 33:
		goto dd
	case 34:
		goto de
	case 35:
		goto df
	case 36:
		goto dg
	case 37:
		goto dh
	case 38:
		goto di
	case 39:
		goto dj
	case 40:
		goto dk
	case 41:
		goto dl
	case 42:
		goto dm
	case 43:
		goto dn
	case 44:
		goto do
	case 45:
		goto dp
	case 46:
		goto dq
	case 47:
		goto dr
	case 48:
		goto ds
	case 49:
		goto dt
	case 50:
		goto du
	case 51:
		goto dv
	case 52:
		goto dw
	case 53:
		goto dx
	case 54:
		goto dy
	case 55:
		goto dz
	case 56:
		goto dA
	case 57:
		goto dB
	default:
	}
bG:
	v = 8731347
bJ:
	a = v
b:
	w = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	*(*int32)(unsafe.Add(c, uint32(f)+16)) = a
	if w != 0 {
		goto dC
	}
	x = 1
dD:
	if e == 32 {
		goto dE
	}
	y = 3
dF:
	if w != 0 {
		goto dG
	}
	z = 3
dH:
	j = 0
	m.StepsLeft = d - 1
	Fn12322(m, l0, x, e, z, j, j, j, j, 9075594, f+16)
	c = m.M
	d = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	goto d
dB:
	a = 8629627
	goto b
dA:
	a = 8401239
	goto b
dz:
	a = 8692767
	goto b
dy:
	a = 8692796
	goto b
dx:
	a = 8638562
	goto b
dw:
	a = 8785938
	goto b
dv:
	a = 8780578
	goto b
du:
	a = 8461213
	goto b
dt:
	a = 8544145
	goto b
ds:
	a = 8631148
	goto b
dr:
	a = 8425701
	goto b
dq:
	a = 8544223
	goto b
dp:
	a = 8543950
	goto b
do:
	a = 8542581
	goto b
dn:
	a = 8392027
	goto b
dm:
	a = 8639685
	goto b
dl:
	a = 8426323
	goto b
dk:
	a = 8483725
	goto b
dj:
	a = 8640380
	goto b
di:
	a = 8624774
	goto b
dh:
	a = 8728110
	goto b
dg:
	a = 8708746
	goto b
df:
	a = 8773041
	goto b
de:
	a = 8482809
	goto b
dd:
	a = 8595328
	goto b
dc:
	a = 8776510
	goto b
db:
	a = 8390682
	goto b
da:
	a = 8394906
	goto b
c9:
	a = 8777940
	goto b
c8:
	a = 8752558
	goto b
c7:
	a = 8754000
	goto b
c6:
	a = 8724779
	goto b
c5:
	a = 8542176
	goto b
c4:
	a = 8394637
	goto b
c3:
	a = 8752582
	goto b
c2:
	a = 8624701
	goto b
c1:
	a = 8657353
	goto b
c0:
	a = 8648160
	goto b
cZ:
	a = 8501555
	goto b
cY:
	a = 8513008
	goto b
cX:
	a = 8395032
	goto b
cW:
	a = 8541813
	goto b
cV:
	a = 8632408
	goto b
cU:
	a = 8482742
	goto b
cT:
	a = 8728553
	goto b
cS:
	a = 8482930
	goto b
cR:
	a = 8474495
	goto b
cQ:
	a = 8543412
	goto b
cP:
	a = 8802960
	goto b
cO:
	a = 8509268
	goto b
cN:
	a = 8797623
	goto b
cM:
	a = 8393635
	goto b
cL:
	a = 8731538
	goto b
cK:
	a = 8536386
	goto b
cJ:
	a = 8724365
	goto b
cI:
	a = 8799197
	goto b
cH:
	a = 8545311
	goto b
bM:
	a = 8552909
	goto b
bU:
	a = 8667369
	goto b
cF:
	a = 8392058
	goto b
cE:
	a = 8516635
	goto b
k:
	a = 8446477
	goto b
cD:
	a = 8803225
	goto b
cr:
	a = 8667030
	goto b
cC:
	a = 8657452
	goto b
cB:
	a = 8603286
	goto b
cw:
	a = 8639281
	goto b
cv:
	a = 8804146
	goto b
bI:
	a = 8446746
	goto b
bH:
	a = 8390758
	goto b
co:
	a = 9036480
	goto b
cp:
	a = 8716510
	goto b
bV:
	a = 9051844
	goto b
bW:
	a = 9040029
	goto b
cn:
	a = 9038894
	goto b
cm:
	a = 8758866
	goto b
ce:
	a = 8780770
	goto b
bR:
	a = 9038911
	goto b
cs:
	a = 8709546
	goto b
cb:
	a = 8780294
	goto b
ca:
	a = 8788890
	goto b
cc:
	a = 8787636
	goto b
cA:
	a = 8779926
	goto b
cd:
	a = 8459352
	goto b
cG:
	a = 8459492
	goto b
ct:
	a = 8780219
	goto b
cl:
	a = 9038881
	goto b
bQ:
	a = 8459431
	goto b
b9:
	a = 8780373
	goto b
b8:
	a = 8780411
	goto b
ci:
	a = 8780256
	goto b
b7:
	a = 8780333
	goto b
b6:
	a = 8596028
	goto b
ch:
	a = 8595988
	goto b
b5:
	a = 8595946
	goto b
cz:
	a = 8770945
	goto b
cu:
	a = 8788774
	goto b
b4:
	a = 8596489
	goto b
b3:
	a = 8699993
	goto b
cg:
	a = 8717065
	goto b
b2:
	a = 8715753
	goto b
cq:
	a = 9011730
	goto b
ck:
	a = 8659302
	goto b
cj:
	a = 8659453
	goto b
cf:
	a = 8443247
	goto b
b1:
	a = 8780476
	goto b
b0:
	a = 8780446
	goto b
bY:
	a = 8505894
	goto b
bZ:
	a = 8780552
	goto b
cx:
	a = 8459389
	goto b
bX:
	a = 8780523
	goto b
cy:
	a = 8569000
	goto b
bT:
	a = 9038936
	goto b
bS:
	a = 8716168
	goto b
bP:
	a = 8655590
	goto b
bO:
	a = 8655560
	goto b
bN:
	a = 8446691
	goto b
bF:
	a = 8543748
	goto b
bL:
	a = 8682870
	goto b
bK:
	a = 8681944
	goto b
dC:
	x = 5
	goto dD
dE:
	y = 2
	goto dF
dG:
	z = y
	goto dH
e:
	m.StepsLeft = d
	return
r:
	if l1 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	V = *(*int32)(unsafe.Add(c, uint32(C)+52))
	*(*int32)(unsafe.Add(c, uint32(C)+52)) = V & -2
	goto d
f:
	n = 3
	goto g
s:
	A = 2
	goto t
bA:
	b = 8629627
	goto a
bz:
	b = 8401239
	goto a
by:
	b = 8692767
	goto a
bx:
	b = 8692796
	goto a
bw:
	b = 8638562
	goto a
bv:
	b = 8785938
	goto a
bu:
	b = 8780578
	goto a
bt:
	b = 8461213
	goto a
bs:
	b = 8544145
	goto a
br:
	b = 8631148
	goto a
bq:
	b = 8425701
	goto a
bp:
	b = 8544223
	goto a
bo:
	b = 8543950
	goto a
bn:
	b = 8542581
	goto a
bm:
	b = 8392027
	goto a
bl:
	b = 8639685
	goto a
bk:
	b = 8426323
	goto a
bj:
	b = 8483725
	goto a
bi:
	b = 8640380
	goto a
bh:
	b = 8624774
	goto a
bg:
	b = 8728110
	goto a
bf:
	b = 8708746
	goto a
be:
	b = 8773041
	goto a
bd:
	b = 8482809
	goto a
bc:
	b = 8595328
	goto a
bb:
	b = 8776510
	goto a
ba:
	b = 8390682
	goto a
a9:
	b = 8394906
	goto a
a8:
	b = 8777940
	goto a
a7:
	b = 8752558
	goto a
a6:
	b = 8754000
	goto a
a5:
	b = 8724779
	goto a
a4:
	b = 8542176
	goto a
a3:
	b = 8394637
	goto a
a2:
	b = 8752582
	goto a
a1:
	b = 8624701
	goto a
a0:
	b = 8657353
	goto a
aZ:
	b = 8648160
	goto a
aY:
	b = 8501555
	goto a
aX:
	b = 8513008
	goto a
aW:
	b = 8395032
	goto a
aV:
	b = 8541813
	goto a
aU:
	b = 8632408
	goto a
aT:
	b = 8482742
	goto a
aS:
	b = 8728553
	goto a
aR:
	b = 8482930
	goto a
aQ:
	b = 8474495
	goto a
aP:
	b = 8543412
	goto a
aO:
	b = 8802960
	goto a
aN:
	b = 8509268
	goto a
aM:
	b = 8797623
	goto a
aL:
	b = 8393635
	goto a
aK:
	b = 8731538
	goto a
aJ:
	b = 8536386
	goto a
aI:
	b = 8724365
	goto a
aH:
	b = 8799197
	goto a
aG:
	b = 8545311
	goto a
B:
	b = 8552909
	goto a
J:
	b = 8667369
	goto a
aE:
	b = 8392058
	goto a
aD:
	b = 8516635
	goto a
h:
	b = 8446477
	goto a
aC:
	b = 8803225
	goto a
aq:
	b = 8667030
	goto a
aB:
	b = 8657452
	goto a
aA:
	b = 8603286
	goto a
av:
	b = 8639281
	goto a
au:
	b = 8804146
	goto a
x:
	b = 8446746
	goto a
w:
	b = 8390758
	goto a
an:
	b = 9036480
	goto a
ao:
	b = 8716510
	goto a
K:
	b = 9051844
	goto a
L:
	b = 9040029
	goto a
am:
	b = 9038894
	goto a
al:
	b = 8758866
	goto a
ad:
	b = 8780770
	goto a
G:
	b = 9038911
	goto a
ar:
	b = 8709546
	goto a
aa:
	b = 8780294
	goto a
Z:
	b = 8788890
	goto a
ab:
	b = 8787636
	goto a
az:
	b = 8779926
	goto a
ac:
	b = 8459352
	goto a
aF:
	b = 8459492
	goto a
as:
	b = 8780219
	goto a
ak:
	b = 9038881
	goto a
F:
	b = 8459431
	goto a
Y:
	b = 8780373
	goto a
X:
	b = 8780411
	goto a
ah:
	b = 8780256
	goto a
W:
	b = 8780333
	goto a
V:
	b = 8596028
	goto a
ag:
	b = 8595988
	goto a
U:
	b = 8595946
	goto a
ay:
	b = 8770945
	goto a
at:
	b = 8788774
	goto a
T:
	b = 8596489
	goto a
S:
	b = 8699993
	goto a
af:
	b = 8717065
	goto a
R:
	b = 8715753
	goto a
ap:
	b = 9011730
	goto a
aj:
	b = 8659302
	goto a
ai:
	b = 8659453
	goto a
ae:
	b = 8443247
	goto a
Q:
	b = 8780476
	goto a
P:
	b = 8780446
	goto a
N:
	b = 8505894
	goto a
O:
	b = 8780552
	goto a
aw:
	b = 8459389
	goto a
M:
	b = 8780523
	goto a
ax:
	b = 8569000
	goto a
I:
	b = 9038936
	goto a
H:
	b = 8716168
	goto a
E:
	b = 8655590
	goto a
D:
	b = 8655560
	goto a
C:
	b = 8446691
	goto a
u:
	b = 8543748
	goto a
A:
	b = 8682870
	goto a
z:
	b = 8681944
	goto a
}
func Fn12334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, F, i, c, G, H, r, k, s, l, n, I, J, t, K, u int32
	var v, w, x, L, f, o, N, p, O, P, d, y, Q, R, e, z int32
	var S, A, T, U, V, W, B, X, Y, Z, C, aa, D, j, E, q int32
	var ab, g int32
	h = 0
	F = m.G0
	i = F - 16
	m.G0 = i
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn12181(m, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 115
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return g
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = H | 1
	r = 0
	if l1 == r {
		f = r
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = 8954815
	if k != s {
		goto i
	}
j:
	w = 0
k:
	x = w
l:
	if x != 0 {
		f = l1
		goto d
	}
	m.StepsLeft = b - 1
	Fn12181(m, l1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == o {
		g = h
		goto b
	}
	if o != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	p = Fn12132(m, 6000)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(y) < uint32(Q) {
		goto o
	}
	D = h
	j = p
p:
	E = 0
	if base.B2i32(j == E)|base.B2i32(l0 == E) != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q + ab
e:
	g = D
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto h
	}
	goto g
a:
	m.StepsLeft = b
	return 0
i:
	if k == 0 {
		goto q
	}
	l = k
	n = s
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[88]))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[88]))))
	u = J - K
	if u != 0 {
		w = u
		goto k
	}
	v = 1
	if t != 0 {
		l = l + v
		n = n + v
		goto r
	}
	goto j
q:
	x = -1
	goto l
m:
	m.StepsLeft = b - 1
	Fn12181(m, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = h
	goto b
n:
	m.StepsLeft = b - 1
	Fn12181(m, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = 2
	goto b
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = R - y
	z = 0
	if base.B2i32(d == z)|base.B2i32(e == z) != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if S&3 != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(A) < uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A - e
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = T + e
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U - e
c:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = V + e
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if W&64 != 0 {
		goto s
	}
	B = 4000
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	m.StepsLeft = b - 1
	X = Fn12179(m, c, i+12, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto u
	}
	C = h
v:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = C
	j = aa
	goto p
s:
	B = -1
	goto t
u:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	C = Z
	goto v
	goto e
}
func Fn12534(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, G, g, c, f, r, s, t, d, u, h, v, i, H, w, x int32
	var o, y, I, J, K, j, z, k, A, l, L, B, C, p, D, N int32
	var O, P, Q, R, E, S, T, e, U, V, W, X, Y, q, F int32
	n = 0
	if l1 == n {
		goto c
	}
	if l0 != 0 {
		goto h
	}
	g = n
i:
	c = l1
	f = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if r == 0 {
		goto j
	}
	t = r
k:
	c = t
	f = f + 1
	goto d
c:
	m.StepsLeft = a
	return
h:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	g = G
	goto i
l:
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g != 0 {
		goto m
	}
	if d != 0 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if E == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(b, _consts[10]))
	m.StepsLeft = a - 1
	m.T0[S].(func(*base.Module, int32))(m, E)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	if f != 0 {
		goto p
	}
q:
	U = *(*int32)(unsafe.Add(b, _consts[10]))
	m.StepsLeft = a - 1
	m.T0[U].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
j:
	s = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if s == 0 {
		goto l
	}
	t = s
	goto k
m:
	if d == 0 {
		goto e
	}
	u = -1
	if d == 0 {
		o = u
		goto f
	}
	h = g
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		o = u
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(h)+16))
	if v != 0 {
		goto s
	}
t:
	x = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if x != 0 {
		h = x
		goto r
	}
	o = 0
f:
	y = o
u:
	if y != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+8))
	J = *(*int32)(unsafe.Add(b, _consts[10]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32))(m, I)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if j == 0 {
		goto b
	}
	z = -1
	if j == 0 {
		p = z
		goto g
	}
	k = g
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		p = z
		goto g
	}
	A = *(*int32)(unsafe.Add(b, uint32(k)+16))
	if A != 0 {
		goto w
	}
x:
	C = *(*int32)(unsafe.Add(b, uint32(k)+20))
	if C != 0 {
		k = C
		goto v
	}
	p = 0
g:
	D = p
y:
	if D != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+24))
	O = *(*int32)(unsafe.Add(b, _consts[10]))
	m.StepsLeft = a - 1
	m.T0[O].(func(*base.Module, int32))(m, N)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
s:
	i = v
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(i+20) {
		goto A
	}
	H = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if !(uint32(H) < uint32(d)) {
		y = 1
		goto u
	}
A:
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	if w != 0 {
		i = w
		goto z
	}
	goto t
a:
	m.StepsLeft = a
	return
w:
	l = A
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(j) < uint32(l+20) {
		goto C
	}
	L = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if !(uint32(L) < uint32(j)) {
		D = 1
		goto y
	}
C:
	B = *(*int32)(unsafe.Add(b, uint32(l)))
	if B != 0 {
		l = B
		goto B
	}
	goto x
n:
	Q = *(*int32)(unsafe.Add(b, _consts[10]))
	m.StepsLeft = a - 1
	m.T0[Q].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto o
D:
	W = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if W == c {
		goto E
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = 0
F:
	X = *(*int32)(unsafe.Add(b, _consts[10]))
	m.StepsLeft = a - 1
	m.T0[X].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if q != 0 {
		goto G
	}
	F = e
H:
	c = F
	f = f - base.B2i32(q == 0)
	goto d
p:
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if e != 0 {
		goto D
	}
	goto q
E:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 0
	goto F
G:
	F = q
	goto H
}
func Fn12632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, n, o, c, r, i, s, t, f, u, j, v, w, k, p int32
	var g, q, x, h, y, z, e int32
	d = 0
	if l2 < d {
		goto d
	}
	c = l2
e:
	if l0 != 0 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return e
h:
	m.StepsLeft = a - 1
	k = Fn26286(m, l0)
	b = m.M
	a = m.StepsLeft
	if c^2147483647 < k {
		e = d
		goto a
	}
	p = 0
	if p < k {
		goto i
	}
	g = p
j:
	q = g + c
	x = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	h = m.T0[x].(func(*base.Module, int32) int32)(m, q+1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if h == 0 {
		e = d
		goto a
	}
	if g != 0 {
		goto k
	}
l:
	if c != 0 {
		goto m
	}
n:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(h+q))) = uint8(z)
	e = h
	goto a
c:
	m.StepsLeft = a - 1
	f = Fn26286(m, l0)
	b = m.M
	a = m.StepsLeft
	if f < 0 {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	j = m.T0[u].(func(*base.Module, int32) int32)(m, f+1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if j == 0 {
		e = d
		goto a
	}
	if f != 0 {
		goto o
	}
p:
	w = 0
	*(*uint8)(unsafe.Add(b, uint32(f+j))) = uint8(w)
	m.StepsLeft = a
	return j
f:
	if l1 == 0 {
		goto c
	}
	if c != 0 {
		goto h
	}
	goto c
g:
	r = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	i = m.T0[r].(func(*base.Module, int32) int32)(m, c+1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if i == 0 {
		e = d
		goto a
	}
	if c != 0 {
		goto q
	}
r:
	t = 0
	*(*uint8)(unsafe.Add(b, uint32(i+c))) = uint8(t)
	m.StepsLeft = a
	return i
s:
	if l0 != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
d:
	if l1 == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	l = Fn26286(m, l1)
	b = m.M
	a = m.StepsLeft
	n = 0
	if n < l {
		goto t
	}
	o = n
u:
	c = o
	goto e
t:
	o = l
	goto u
b:
	m.StepsLeft = a
	return 0
q:
	base.MemoryCopy(m, i, l1, c)
	goto r
o:
	base.MemoryCopy(m, j, l0, f)
	goto p
i:
	g = k
	goto j
k:
	base.MemoryCopy(m, h, l0, g)
	goto l
m:
	base.MemoryCopy(m, h+g, l1, c)
	goto n
}
func Fn12638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, n, u, f, v, o, p, q, I, w, x, r, y, g, s, h int32
	var i, z, A, j, t, J, B, C, k, D, E, F, G, H, e, K int32
	var l, L, N, d int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1|l2 < b) != 0 {
		d = b
		goto a
	}
	if 0 < l1 {
		goto c
	}
	g = l0
d:
	if l2 < 0 {
		d = b
		goto a
	}
	if l2 != 0 {
		goto e
	}
	e = 0
f:
	K = *(*int32)(unsafe.Add(c, _consts[89]))
	m.StepsLeft = a - 1
	l = m.T0[K].(func(*base.Module, int32) int32)(m, e+1)
	c = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	if l == 0 {
		d = b
		goto a
	}
	if e != 0 {
		goto h
	}
i:
	N = 0
	*(*uint8)(unsafe.Add(c, uint32(l+e))) = uint8(N)
	d = l
a:
	m.StepsLeft = a
	return d
c:
	n = l0
	u = b
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	if f == 0 {
		d = b
		goto a
	}
	v = n + 1
	o = 0
	if base.B2i32(f&64 == o)|base.B2i32(o <= base.I32_extend8_s(f)) == o {
		goto k
	}
	r = v
l:
	y = u + 1
	if y != l1 {
		n = r
		u = y
		goto j
	}
	g = r
	goto d
k:
	p = v
	q = f
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(c, uint32(p))))
	if I == 0 {
		d = b
		goto a
	}
	w = 1
	x = p + w
	if q&32 != 0 {
		p = x
		q = q << (uint(w) % 32)
		goto m
	}
	r = x
	goto l
e:
	s = l2
	h = g
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if i != 0 {
		goto o
	}
	E = h
p:
	F = E - g
	G = 0
	if G < F {
		goto q
	}
	H = G
r:
	e = H
	goto f
o:
	z = h + 1
	A = 0
	if base.B2i32(i&64 == A)|base.B2i32(A <= base.I32_extend8_s(i)) != 0 {
		k = z
		goto b
	}
	j = z
	t = i
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if J == 0 {
		k = j
		goto b
	}
	B = 1
	C = j + B
	if t&32 != 0 {
		j = C
		t = t << (uint(B) % 32)
		goto s
	}
	k = C
b:
	D = 1
	if D < s {
		s = s - D
		h = k
		goto n
	}
	E = k
	goto p
q:
	H = F
	goto r
g:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, l, g, e)
	goto i
}
func Fn12688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, c, g, p, q, h, r, i, j, s, k, t, u, l, v int32
	var w, f, x, n, y, d int32
	o = m.G0
	e = o - 16
	m.G0 = e
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(c) < 194 {
		goto a
	}
	if uint32(c) <= 223 {
		goto c
	}
	if uint32(c) <= 239 {
		goto d
	}
	j = 4
	if uint32(l2) < uint32(j) {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	k = s << 16
	if uint32(k|c<<24+191889408) < 4227858432 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if (t|u<<8|k)&12632256 == 8421504 {
		d = j
		goto b
	}
a:
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+52)))
	if w&32 != 0 {
		d = l
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	f = 0
	m.StepsLeft = b - 1
	Fn12322(m, l0, 5, 81, 2, f, f, f, f, 9078489, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = *(*int32)(unsafe.Add(a, uint32(n)+52))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = y | 32
	d = l
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
c:
	g = 2
	if uint32(l2) < uint32(g) {
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if -64 <= p {
		goto a
	}
	d = g
	goto b
d:
	if uint32(l2) < 3 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	h = q << 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if (h|r)&49344 != 32896 {
		goto a
	}
	i = (h | c<<16) & 991232
	if base.B2i32(i == 0)|base.B2i32(i == 860160) != 0 {
		goto a
	}
	d = 3
	goto b
e:
	m.StepsLeft = b
	return 0
}
func Fn12702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var o, g, h, j, k, l, e, p, q, n, a, c, r, s, f, t int32
	var u, i, v int32
	o = m.G0
	g = o - 48
	m.G0 = g
	if l0 != 0 {
		goto h
	}
	if l1 == 2 {
		goto b
	}
	if l1 != 32 {
		goto e
	}
	*(*int32)(unsafe.Add(d, uint32(g)+16)) = l2
	e = 0
	m.StepsLeft = b - 1
	p = Fn12209(m, e, e, e, e, e, 7, l1, 2, e, l2, e, e, e, 8530387, g+16)
	d = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p < 0 {
		goto b
	}
d:
	m.G0 = g + 48
	m.StepsLeft = b
	return
b:
	i = 0
	m.StepsLeft = b - 1
	Fn12199(m, i, i, i, 7, i)
	d = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	goto d
f:
	*(*int32)(unsafe.Add(d, uint32(l0)+28)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(d, uint32(g)+32)) = l2
	f = 0
	m.StepsLeft = b - 1
	t = Fn12209(m, f, f, f, f, f, 7, l1, 2, f, l2, f, f, f, 8530387, g+32)
	d = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if 0 <= t {
		goto d
	}
	goto f
e:
	switch l1 - 1 {
	case 0:
		goto j
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		n = 8681909
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	case 20:
		goto u
	case 22:
		goto v
	case 23:
		goto w
	case 24:
		goto x
	case 31:
		goto y
	case 32:
		goto z
	case 33:
		goto A
	case 35, 36:
		goto B
	case 37:
		goto C
	case 38:
		goto D
	case 42:
		goto E
	case 43:
		goto F
	case 45:
		goto G
	case 47:
		goto H
	case 48:
		goto I
	case 49:
		goto J
	case 50:
		goto K
	case 51:
		goto L
	case 53:
		goto M
	case 54:
		goto N
	case 55:
		goto O
	case 56:
		goto P
	case 58:
		goto Q
	case 59:
		goto R
	case 60:
		goto S
	case 61:
		goto T
	case 63:
		goto U
	case 66:
		goto V
	case 68:
		goto W
	case 69:
		goto X
	case 70:
		goto Y
	case 72:
		goto Z
	case 73:
		goto aa
	case 74:
		goto ab
	case 77:
		goto ac
	case 78:
		goto ad
	case 79:
		goto ae
	case 80:
		goto af
	case 81:
		goto ag
	case 82:
		goto ah
	case 83:
		goto ai
	case 84:
		goto aj
	case 85:
		goto ak
	case 87:
		goto al
	case 88:
		goto am
	case 91:
		goto an
	case 94:
		goto ao
	case 95:
		goto ap
	case 109:
		goto aq
	case 113:
		goto ar
	case 114:
		goto g
	case 115:
		goto as
	case 116:
		goto at
	case 117:
		goto au
	default:
	}
	switch l1 - 1500 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	case 4:
		goto az
	case 5:
		goto aA
	case 6:
		goto aB
	case 7:
		goto aC
	case 8:
		goto aD
	case 9:
		goto aE
	case 10:
		goto aF
	case 11:
		goto aG
	case 12:
		goto aH
	case 13:
		goto aI
	case 14:
		goto aJ
	case 15:
		goto g
	case 16:
		goto aK
	case 17:
		goto aL
	case 18:
		goto aM
	case 19:
		goto aN
	case 20:
		goto aO
	case 21:
		goto aP
	case 22:
		goto aQ
	case 23:
		goto aR
	case 24:
		goto aS
	case 25:
		goto aT
	case 26:
		goto aU
	case 27:
		goto aV
	case 28:
		goto aW
	case 29:
		goto aX
	case 30:
		goto aY
	case 31:
		goto aZ
	case 32:
		goto a0
	case 33:
		goto a1
	case 34:
		goto a2
	case 35:
		goto a3
	case 36:
		goto a4
	case 37:
		goto a5
	case 38:
		goto a6
	case 39:
		goto a7
	case 40:
		goto a8
	case 41:
		goto a9
	case 42:
		goto ba
	case 43:
		goto bb
	case 44:
		goto bc
	case 45:
		goto bd
	case 46:
		goto be
	case 47:
		goto bf
	case 48:
		goto bg
	case 49:
		goto bh
	case 50:
		goto bi
	case 51:
		goto bj
	case 52:
		goto bk
	case 53:
		goto bl
	case 54:
		goto bm
	case 55:
		goto bn
	case 56:
		goto bo
	case 57:
		goto bp
	default:
	}
k:
	n = 8731347
n:
	a = n
a:
	c = 0
	*(*int32)(unsafe.Add(d, uint32(g))) = c
	m.StepsLeft = b - 1
	r = Fn12209(m, c, c, c, c, c, 7, l1, 2, c, c, c, c, c, a, g)
	d = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if 0 <= r {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	goto f
bq:
	*(*int32)(unsafe.Add(d, uint32(l0)+28)) = l1
	if l1 == 32 {
		goto i
	}
	goto e
h:
	h = *(*int32)(unsafe.Add(d, uint32(l0)+28))
	if h != 0 {
		goto br
	}
bs:
	if l1 != 2 {
		goto bq
	}
	*(*int32)(unsafe.Add(d, uint32(l0)+28)) = 2
	goto b
br:
	j = 1
	k = 2
	if base.B2i32(uint32(h-j) < uint32(k))|base.B2i32(uint32(h-115) < uint32(k)) != 0 {
		l = j
		goto bt
	}
	l = base.B2i32(uint32(h-1500) < 100)
bt:
	if l != 0 {
		goto d
	}
	goto bs
c:
	m.StepsLeft = b
	return
bp:
	a = 8629627
	goto a
bo:
	a = 8401239
	goto a
bn:
	a = 8692767
	goto a
bm:
	a = 8692796
	goto a
bl:
	a = 8638562
	goto a
bk:
	a = 8785938
	goto a
bj:
	a = 8780578
	goto a
bi:
	a = 8461213
	goto a
bh:
	a = 8544145
	goto a
bg:
	a = 8631148
	goto a
bf:
	a = 8425701
	goto a
be:
	a = 8544223
	goto a
bd:
	a = 8543950
	goto a
bc:
	a = 8542581
	goto a
bb:
	a = 8392027
	goto a
ba:
	a = 8639685
	goto a
a9:
	a = 8426323
	goto a
a8:
	a = 8483725
	goto a
a7:
	a = 8640380
	goto a
a6:
	a = 8624774
	goto a
a5:
	a = 8728110
	goto a
a4:
	a = 8708746
	goto a
a3:
	a = 8773041
	goto a
a2:
	a = 8482809
	goto a
a1:
	a = 8595328
	goto a
a0:
	a = 8776510
	goto a
aZ:
	a = 8390682
	goto a
aY:
	a = 8394906
	goto a
aX:
	a = 8777940
	goto a
aW:
	a = 8752558
	goto a
aV:
	a = 8754000
	goto a
aU:
	a = 8724779
	goto a
aT:
	a = 8542176
	goto a
aS:
	a = 8394637
	goto a
aR:
	a = 8752582
	goto a
aQ:
	a = 8624701
	goto a
aP:
	a = 8657353
	goto a
aO:
	a = 8648160
	goto a
aN:
	a = 8501555
	goto a
aM:
	a = 8513008
	goto a
aL:
	a = 8395032
	goto a
aK:
	a = 8541813
	goto a
aJ:
	a = 8632408
	goto a
aI:
	a = 8482742
	goto a
aH:
	a = 8728553
	goto a
aG:
	a = 8482930
	goto a
aF:
	a = 8474495
	goto a
aE:
	a = 8543412
	goto a
aD:
	a = 8802960
	goto a
aC:
	a = 8509268
	goto a
aB:
	a = 8797623
	goto a
aA:
	a = 8393635
	goto a
az:
	a = 8731538
	goto a
ay:
	a = 8536386
	goto a
ax:
	a = 8724365
	goto a
aw:
	a = 8799197
	goto a
av:
	a = 8545311
	goto a
q:
	a = 8552909
	goto a
y:
	a = 8667369
	goto a
at:
	a = 8392058
	goto a
as:
	a = 8516635
	goto a
g:
	a = 8446477
	goto a
ar:
	a = 8803225
	goto a
af:
	a = 8667030
	goto a
aq:
	a = 8657452
	goto a
ap:
	a = 8603286
	goto a
ak:
	a = 8639281
	goto a
aj:
	a = 8804146
	goto a
m:
	a = 8446746
	goto a
l:
	a = 8390758
	goto a
ac:
	a = 9036480
	goto a
ad:
	a = 8716510
	goto a
z:
	a = 9051844
	goto a
A:
	a = 9040029
	goto a
ab:
	a = 9038894
	goto a
aa:
	a = 8758866
	goto a
S:
	a = 8780770
	goto a
v:
	a = 9038911
	goto a
ag:
	a = 8709546
	goto a
P:
	a = 8780294
	goto a
O:
	a = 8788890
	goto a
Q:
	a = 8787636
	goto a
ao:
	a = 8779926
	goto a
R:
	a = 8459352
	goto a
au:
	a = 8459492
	goto a
ah:
	a = 8780219
	goto a
Z:
	a = 9038881
	goto a
u:
	a = 8459431
	goto a
N:
	a = 8780373
	goto a
M:
	a = 8780411
	goto a
W:
	a = 8780256
	goto a
L:
	a = 8780333
	goto a
K:
	a = 8596028
	goto a
V:
	a = 8595988
	goto a
J:
	a = 8595946
	goto a
an:
	a = 8770945
	goto a
ai:
	a = 8788774
	goto a
I:
	a = 8596489
	goto a
H:
	a = 8699993
	goto a
U:
	a = 8717065
	goto a
G:
	a = 8715753
	goto a
ae:
	a = 9011730
	goto a
Y:
	a = 8659302
	goto a
X:
	a = 8659453
	goto a
T:
	a = 8443247
	goto a
F:
	a = 8780476
	goto a
E:
	a = 8780446
	goto a
C:
	a = 8505894
	goto a
D:
	a = 8780552
	goto a
al:
	a = 8459389
	goto a
B:
	a = 8780523
	goto a
am:
	a = 8569000
	goto a
x:
	a = 9038936
	goto a
w:
	a = 8716168
	goto a
t:
	a = 8655590
	goto a
s:
	a = 8655560
	goto a
r:
	a = 8446691
	goto a
j:
	a = 8543748
	goto a
p:
	a = 8682870
	goto a
o:
	a = 8681944
	goto a
}
func Fn12742(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, q, r, c, l, s, t, n, i, u, v, w, x, y, z int32
	var A, B, d, j, e, C, o, D, g, E, F, p, G, H, I, J int32
	var K, L, N, h int32
	_ = L
	f = 0
	if l0 == f {
		h = f
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if k == 0 {
		h = f
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if q != 0 {
		j = k
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if r == 0 {
		h = f
		goto b
	}
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(b, uint32(l)+212))
	if 1 < s {
		d = c
		goto c
	}
	if c == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if t != 0 {
		j = c
		goto d
	}
	n = c
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(n)+20))
	if i == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if u == 0 {
		n = i
		goto h
	}
	d = c
c:
	if d != 0 {
		j = d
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
	e = Fn12591(m, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn12741(m, l0, e, j)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+28))
	if p != 0 {
		goto k
	}
f:
	I = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.StepsLeft = a - 1
	J = Fn12134(m, I)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn12592(m, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = J
	goto b
l:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	d = B
	goto c
e:
	v = *(*int32)(unsafe.Add(b, uint32(l)+56))
	w = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if v < w {
		d = c
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	if x == 3 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	y = Fn12729(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	if A != 3 {
		goto g
	}
	goto l
a:
	m.StepsLeft = a
	return 0
j:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if o != 0 {
		goto m
	}
	g = 0
	m.StepsLeft = a - 1
	Fn12199(m, g, g, g, 1, g)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a - 1
	Fn12320(m, o)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto n
k:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn12321(m, G, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn12780(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, i, d, j, k, z, l, A, B, C, e, n, D, f, E int32
	var F, o, G, H, p, q, r, g, s, t, I, u, J, K, L, h int32
	var v, N, w, O, P, x, Q, R, S, T int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if o != 0 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if p != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if x != 0 {
		goto l
	}
b:
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y == 0 {
		f = c
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i <= 0 {
		f = c
		goto c
	}
	d = 12
	j = i
	k = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(z+d)))
	if l != 0 {
		goto n
	}
	e = j
o:
	n = k + 1
	if n < e {
		d = d + 16
		j = e
		k = n
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = D
c:
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto g
n:
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		e = C
		goto o
	}
a:
	m.StepsLeft = b
	return
h:
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < q {
		goto p
	}
	w = p
q:
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto k
p:
	r = 0
	g = r
	s = q
	t = r
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	u = *(*int32)(unsafe.Add(a, uint32(I+g)))
	if u != 0 {
		goto s
	}
	h = s
t:
	v = t + 1
	if v < h {
		g = g + 8
		s = h
		t = v
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	w = N
	goto q
s:
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = L
	goto t
l:
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12872(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, E, d, e, F, c, u, j, G, H, h, I, J, K, k, l int32
	var n, o, v, L, w, f, p, q, r, s, x, N, y, g, z, O int32
	var P, Q, R, S, T, t, U, A, V, W, B, X, Y, C, D, Z int32
	i = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i < E {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	m.StepsLeft = b
	return
g:
	d = i
	e = i
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = F + d*24
	if 4 < e {
		t = e
		goto e
	}
	if d != 0 {
		goto j
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn12873(m, l0, O, P, Q, R, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	t = e + 1
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&1 != 0 {
		goto l
	}
m:
	D = d + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if D < Z {
		d = D
		e = t
		goto i
	}
	goto h
j:
	u = d
	j = 20
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = H + j
	I = *(*int32)(unsafe.Add(a, uint32(h-20)))
	if G != I {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if J != K {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(h-4)))
	if k == l {
		goto o
	}
	if k == 0 {
		goto p
	}
	if l == 0 {
		goto q
	}
	n = k
	o = l
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if v != L {
		goto s
	}
	w = 1
	if v != 0 {
		n = n + w
		o = o + w
		goto r
	}
	f = 1
a:
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if p == q {
		goto t
	}
	if p == 0 {
		goto u
	}
	if q == 0 {
		goto v
	}
	r = p
	s = q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if x != N {
		goto x
	}
	y = 1
	if x != 0 {
		r = r + y
		s = s + y
		goto w
	}
	g = 1
b:
	if g != 0 {
		t = e
		goto e
	}
d:
	z = u - 1
	if z != 0 {
		u = z
		j = j + 24
		goto n
	}
	goto k
o:
	f = 1
	goto a
p:
	f = 0
	goto a
q:
	f = 0
	goto a
s:
	f = 0
	goto a
t:
	g = 1
	goto b
u:
	g = 0
	goto b
v:
	g = 0
	goto b
x:
	g = 0
	goto b
c:
	m.StepsLeft = b
	return
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B != 0 {
		goto A
	}
f:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	goto m
y:
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto z
A:
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn12966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F int32
	e = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	c = m.T0[e].(func(*base.Module, int32) int32)(m, 76)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	base.MemoryFill(m, c+4, int32(0), int32(72))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = 15
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if l4 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	p = Fn12973(m, d+48, 10, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 0 <= p {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn12199(m, A, B, C, 16, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn12199(m, h, i, j, 16, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	s = Fn12973(m, r+20, 10, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		goto g
	}
c:
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b - 1
	n = Fn12973(m, d+44, 5, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 <= n {
		goto b
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn12199(m, v, w, x, 16, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, h, q, C, i, r, c, D, E, F, G, H, I, J, s, t int32
	var K, j, e, L, u, k, v, N, l, w, d, O, P, Q, R, S int32
	var T, U, x, y, V, n, o, W, z, A, X, f, B, Y, g int32
	p = 0
	if base.B2i32(l0 == p)|base.B2i32(l2 == p) != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if h == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if q <= 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	i = C
	r = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != l1 {
		goto a
	}
	switch l1 - 4 {
	case 0, 1:
		goto l
	default:
		g = 0
	case 12:
		goto m
	case 13:
		goto n
	}
c:
	m.StepsLeft = b
	return g
e:
	g = 0
	goto c
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K | 1
	j = t
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e == 0 {
		goto i
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if L&1 != 0 {
		goto i
	}
	u = 0
	if base.B2i32(e == u)|base.B2i32(l2 == u) != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if k == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if v <= 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	l = N
	w = v
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O != l1 {
		goto b
	}
	switch l1 - 4 {
	case 0, 1:
		goto q
	default:
		f = 0
	case 12:
		goto r
	case 13:
		goto s
	}
d:
	if f != 0 {
		g = f
		goto c
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B != 0 {
		j = B
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y ^ 1
	goto e
a:
	s = r - 1
	if s != 0 {
		i = i + 4
		r = s
		goto k
	}
	goto f
m:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I != l2 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if J == l3 {
		g = c
		goto c
	}
	goto a
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G != l2 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if H != l3 {
		goto a
	}
	g = c
	goto c
l:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E != l2 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if F != l3 {
		goto a
	}
	g = c
	goto c
g:
	f = 0
	goto d
h:
	y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if y == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V | 1
	n = y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o == 0 {
		goto j
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if W&1 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	z = Fn12974(m, o, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		f = z
		goto d
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A != 0 {
		n = A
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X ^ 1
	goto g
b:
	x = w - 1
	if x != 0 {
		l = l + 4
		w = x
		goto p
	}
	goto h
r:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if T != l2 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if U == l3 {
		f = d
		goto d
	}
	goto b
s:
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if R != l2 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if S != l3 {
		goto b
	}
	f = d
	goto d
q:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P != l2 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if Q != l3 {
		goto b
	}
	f = d
	goto d
}
func Fn12988(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, j, k, l, n, c, o, p, q, r, s, t, e, g int32
	var u, v, w, x, f int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 4 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if d&536870912 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = d | 536870912
	if d&64 != 0 {
		goto e
	}
	if d&128 != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if c == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 1 {
		e = c
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	if q&32 != 0 {
		e = c
		goto d
	}
	m.StepsLeft = b - 1
	r = Fn12988(m, l0, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		f = -1
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	e = t
d:
	g = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if g&256 != 0 {
		goto h
	}
	if g&64 != 0 {
		goto i
	}
	if g&128 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = x | 128
a:
	f = 0
c:
	m.StepsLeft = b
	return f
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if j != 0 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	Fn12932(m, l0, 8710963, 8792174)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return -1
	}
b:
	m.StepsLeft = b
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if l != 0 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	Fn12932(m, l0, 8710963, 8792110)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
g:
	m.StepsLeft = b - 1
	Fn12932(m, l0, 8710963, 8792210)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = u | 256
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = w | 64
	goto a
}
func Fn13040(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, j, k, l, c, s, n, f, o, p, q, d, g, r int32
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto c
	}
d:
	m.StepsLeft = a
	return
a:
	g = d
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	if r != 0 {
		g = r
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = l1
	m.StepsLeft = a
	return
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if q == 0 {
		goto g
	}
	d = q
	goto a
h:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if p == 0 {
		goto i
	}
	d = p
	goto a
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = l1
	m.StepsLeft = a
	return
j:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if n == 0 {
		goto k
	}
	f = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)))
	if o != 0 {
		f = o
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = l1
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch h - 2 {
	case 0, 16, 19:
		goto h
	case 1, 7, 8, 9, 10, 11, 17, 18:
		goto m
	case 2, 3:
		goto n
	case 4, 5, 6, 15, 20, 21, 22, 23:
		goto f
	case 12:
		goto o
	case 13:
		goto p
	case 14:
		goto q
	default:
	}
	if uint32(h-1000) < 12 {
		goto j
	}
m:
	c = 0
	m.StepsLeft = a - 1
	Fn12960(m, c, 3069, c, c, 8445531, c, c, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto r
	}
	goto d
n:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if l == 0 {
		goto b
	}
	d = l
	goto a
q:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if k == 0 {
		goto b
	}
	d = k
	goto a
p:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if j == 0 {
		goto s
	}
	d = j
	goto a
o:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if i == 0 {
		goto b
	}
	d = i
	goto a
s:
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = l1
	m.StepsLeft = a
	return
r:
	m.StepsLeft = a
	return
k:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l1
	m.StepsLeft = a
	return
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
	m.StepsLeft = a
	return
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	m.StepsLeft = a
	return
}
func Fn13521(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, K, c, L, N, r, O, d, P, k, ad, s, ae, t, af, u int32
	var ag, ah, v, Q, ai, aj, ak, g, al, h, am, R, an, ao, e, l int32
	var ap, w, aq, x, ar, y, as, at, z, S, au, av, f, n, aw, A int32
	var ax, B, ay, C, az, aA, D, T, aB, aC, i int32
	var j, U, E, F, aD, aE, o, V, W, X, aF, aG, aH, aI, aJ, Y int64
	var G, H, aK, aL, p, Z, aa, I, J, aM, aN, q, ab int64
	_ = al
	ac = m.G0
	K = ac - 16
	m.G0 = K
	m.StepsLeft = b - 1
	c = Fn26299(m, 56)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto h
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
	m.StepsLeft = b - 1
	r = Fn26299(m, 8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+4))) = r
	if r == N {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	m.StepsLeft = b - 1
	d = Fn26299(m, 56)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	W = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = W
	ak = m.G0
	g = ak - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = W
	X = 1000000000
	m.StepsLeft = b - 1
	al = Fn26090(m, 0, X, g+8)
	a = m.M
	b = m.StepsLeft
	aF = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aG = base.I64_div_u_s(aF, X)
	m.G0 = g + 16
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aG
	h = d + 24
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c
	if l0 != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	R = Fn13552(m, 8295, d, l1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto m
	}
	if R != 0 {
		i = R
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn26300(m, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if e != 0 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if f != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn26300(m, d)
	a = m.M
	b = m.StepsLeft
	i = 0
a:
	m.G0 = K + 16
	m.StepsLeft = b
	return i
h:
	L = 0
	if l1 != 0 {
		goto r
	}
s:
	i = L
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l1))) = 14
	goto s
i:
	m.StepsLeft = b - 1
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	O = 0
	if l1 != 0 {
		goto t
	}
u:
	i = O
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l1))) = 14
	goto u
j:
	P = 0
	if l1 != 0 {
		goto v
	}
w:
	if c != 0 {
		goto x
	}
y:
	i = P
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = 14
	goto w
x:
	U = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(U == 0) == 0 {
		goto z
	}
A:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Q != 0 {
		goto B
	}
C:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn26300(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn26300(m, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	k = 0
	E = U
	F = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	s = ad + k
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if ae != 1 {
		o = E
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if t == 0 {
		goto E
	}
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	aD = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if uint64(aD) <= uint64(F) {
		v = u
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+k)))
	if u == ah {
		o = E
		goto b
	}
	v = u
c:
	m.StepsLeft = b - 1
	Fn26300(m, v)
	a = m.M
	b = m.StepsLeft
	aE = *(*int64)(unsafe.Add(a, uint32(c)+8))
	o = aE
b:
	V = F + 1
	if uint64(V) < uint64(o) {
		k = k + 24
		E = o
		F = V
		goto D
	}
	goto A
E:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	v = af
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = 0
	goto C
k:
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(h))) = aJ
	goto l
m:
	m.StepsLeft = b
	return 0
n:
	Y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(Y == 0) == 0 {
		goto F
	}
G:
	S = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if S != 0 {
		goto H
	}
I:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn26300(m, au)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn26300(m, av)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26300(m, e)
	a = m.M
	b = m.StepsLeft
	goto o
F:
	l = 0
	G = Y
	H = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	w = ap + l
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if aq != 1 {
		p = G
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if x == 0 {
		goto K
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	aK = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if uint64(aK) <= uint64(H) {
		z = y
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	at = *(*int32)(unsafe.Add(a, uint32(as+l)))
	if y == at {
		p = G
		goto d
	}
	z = y
e:
	m.StepsLeft = b - 1
	Fn26300(m, z)
	a = m.M
	b = m.StepsLeft
	aL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	p = aL
d:
	Z = H + 1
	if uint64(Z) < uint64(p) {
		l = l + 24
		G = p
		H = Z
		goto J
	}
	goto G
K:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	z = ar
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = 0
	goto I
p:
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(aa == 0) == 0 {
		goto L
	}
M:
	T = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if T != 0 {
		goto N
	}
O:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn26300(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn26300(m, aC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26300(m, f)
	a = m.M
	b = m.StepsLeft
	goto q
L:
	n = 0
	I = aa
	J = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aw + n
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if ax != 1 {
		q = I
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if B == 0 {
		goto Q
	}
	C = *(*int32)(unsafe.Add(a, uint32(A)))
	aM = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if uint64(aM) <= uint64(J) {
		D = C
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+n)))
	if C == aA {
		q = I
		goto f
	}
	D = C
g:
	m.StepsLeft = b - 1
	Fn26300(m, D)
	a = m.M
	b = m.StepsLeft
	aN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	q = aN
f:
	ab = J + 1
	if uint64(ab) < uint64(q) {
		n = n + 24
		I = q
		J = ab
		goto P
	}
	goto M
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	D = ay
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = 0
	goto O
}
func Fn13536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, p, c, h, i, q, r, s, j, k, t, l, u, v int32
	var g, n, w, x, y, z, A, B, o int32
	d = l3
	if l1 == 0 {
		goto b
	}
	if base.B2i32(l2 == -1)|base.B2i32(l2&65535 == 8) == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn26299(m, 8240)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto d
	}
e:
	g = l0 + 8
	if g != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return 0
b:
	e = l0 + 8
	if e != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 18
	goto i
c:
	f = l0 + 8
	if f != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 16
	goto k
l:
	m.StepsLeft = b - 1
	n = Fn13558(m, l0, l1, 8306, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n != 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn26300(m, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	o = 0
n:
	m.StepsLeft = b
	return o
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	if d != 0 {
		goto o
	}
	h = 58503860
p:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(d)
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(i)
	q = base.B2i32(l2 == -1)
	r = d & q
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(r)
	s = int32(uint32(p)>>2) & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(s)
	if l2 == -1 {
		goto q
	}
	j = l2
r:
	if d != 0 {
		goto s
	}
	k = 58503864
t:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	l = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, j&65535, l4, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = l
	if l != 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn26300(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	Fn26300(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
o:
	h = 58503820
	goto p
q:
	j = 8
	goto r
s:
	k = 58503824
	goto t
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 14
	goto g
m:
	o = n
	goto n
}
func Fn13565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, f, o, p, q, j, r, k, C, D, g, s, E, F, t, u int32
	var c, G, v, d, w, l, H, n, h, x, i, y, I, z, A, J int32
	var K, e int32
	var L int64
	B = m.G0
	f = B + -64
	m.G0 = f
	o = 1
	if l4 != 0 {
		goto e
	}
	p = o
f:
	if p != 0 {
		goto g
	}
	if l3&1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	C = Fn13574(m, l1, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto i
	}
	u = 8
	c = l0 + u
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if G&u != 0 {
		goto j
	}
k:
	v = 0
	if c != 0 {
		goto l
	}
m:
	e = v
a:
	m.G0 = f - -64
	m.StepsLeft = b
	return e
e:
	p = base.B2i32(l1 == 0) | base.B2i32(l2 != o)
	goto f
g:
	q = 0
	j = l0 + 8
	if j != 0 {
		goto n
	}
o:
	e = q
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j))) = 18
	goto o
h:
	r = 0
	k = l0 + 8
	if k != 0 {
		goto p
	}
q:
	e = r
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = 24
	goto q
c:
	e = 0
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
	s = Fn13542(m, l1)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	F = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = F
s:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
d:
	goto c
r:
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 18
	t = 0
	goto s
t:
	m.StepsLeft = b - 1
	d = Fn26299(m, 28)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto u
	}
	l = 0
	m.StepsLeft = b - 1
	H = Fn26286(m, l4)
	a = m.M
	b = m.StepsLeft
	n = H + 1
	m.StepsLeft = b - 1
	h = Fn26299(m, n)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(h == l)|base.B2i32(n == l) == l {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto x
	}
	i = d + 16
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b - 1
	y = Fn13558(m, l0, l1, 8314, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if y != 0 {
		e = y
		goto a
	}
	if d != 0 {
		goto y
	}
z:
	goto c
j:
	L = *(*int64)(unsafe.Add(a, uint32(f)+32))
	if 11 < uint64(L) {
		goto t
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = 28
	goto m
u:
	w = 0
	if c != 0 {
		goto A
	}
B:
	e = w
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = 14
	goto B
v:
	base.MemoryCopy(m, h, l4, n)
	goto w
x:
	x = 0
	if c != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn26300(m, d)
	a = m.M
	b = m.StepsLeft
	e = x
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = 14
	goto D
y:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	A = Fn26286(m, z)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto E
	}
F:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn26300(m, J)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	Fn26300(m, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = b - 1
	Fn26300(m, d)
	a = m.M
	b = m.StepsLeft
	goto z
E:
	base.MemoryFill(m, z, int32(0), A)
	goto F
}
func Fn13626(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var F, i, j, k, l, e, f, n, G, o, p, q, r, s, g, t int32
	var b, c, u, H, v, I, h, J, w, K, x, L, y, N, z, O int32
	var A, P, B, C, D, E int32
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = l1 << 2
	if uint32(i) < uint32(j) {
		goto b
	}
	if l1 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = l1 & 7
	if l == 0 {
		goto c
	}
	e = l0
	f = k
	n = l
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	o = 4
	p = e + o
	q = f + o
	r = n - 1
	if r != 0 {
		e = p
		f = q
		n = r
		goto d
	}
	s = p
	g = q
	t = l1 & -8
e:
	if 8 <= uint32(l1) {
		goto f
	}
	E = g
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i - j
a:
	m.StepsLeft = d
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	m.StepsLeft = d
	return
c:
	s = l0
	g = k
	t = l1
	goto e
f:
	b = s
	c = g
	u = t
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	v = 4
	I = *(*int32)(unsafe.Add(a, uint32(b+v)))
	*(*int32)(unsafe.Add(a, uint32(c+v))) = I
	h = 8
	J = *(*int32)(unsafe.Add(a, uint32(b+h)))
	*(*int32)(unsafe.Add(a, uint32(c+h))) = J
	w = 12
	K = *(*int32)(unsafe.Add(a, uint32(b+w)))
	*(*int32)(unsafe.Add(a, uint32(c+w))) = K
	x = 16
	L = *(*int32)(unsafe.Add(a, uint32(b+x)))
	*(*int32)(unsafe.Add(a, uint32(c+x))) = L
	y = 20
	N = *(*int32)(unsafe.Add(a, uint32(b+y)))
	*(*int32)(unsafe.Add(a, uint32(c+y))) = N
	z = 24
	O = *(*int32)(unsafe.Add(a, uint32(b+z)))
	*(*int32)(unsafe.Add(a, uint32(c+z))) = O
	A = 28
	P = *(*int32)(unsafe.Add(a, uint32(b+A)))
	*(*int32)(unsafe.Add(a, uint32(c+A))) = P
	B = 32
	C = c + B
	D = u - h
	if D != 0 {
		b = b + B
		c = C
		u = D
		goto h
	}
	E = C
	goto g
}
func Fn13879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, K, c, r, k, h, l, L, s, t, d, e, u, n, v, w int32
	var N, i, x, y, z, A, B, C, o, D, O, g, E, F, P, p int32
	var Q, G, H, j, R, q, S, I, J, f int32
	b = l2
	K = m.G0
	c = K - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = int32(uint32(r) >> 8)
	h = r & 255
	if uint32(b) <= 127 {
		goto f
	}
	if uint32(b) <= 1119 {
		goto g
	}
	if uint32(b+-8192) < 1648 {
		goto h
	}
	if uint32(b-12288) < 992 {
		goto i
	}
	if uint32(b-19968) < 20896 {
		goto j
	}
	if uint32(b-44032) < 11168 {
		goto k
	}
	if uint32(b-63744) < 272 {
		goto l
	}
	if 239 < uint32(b-65280) {
		goto m
	}
	d = -16320
	e = 24330992
b:
	u = e + int32(uint32(b)>>2)&1073741820 + d
	if u != 0 {
		n = u
		goto d
	}
	g = -1
c:
	switch g + 1 {
	case 0:
		f = g
		goto a
	default:
	case 3:
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return f
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = J
	f = I
	goto a
f:
	if h != 0 {
		goto o
	}
	l = 1
p:
	if uint32(l3) < uint32(l) {
		goto q
	}
	if h != 0 {
		goto r
	}
	s = l1
s:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(b)
	switch b - 10 {
	case 0, 3:
		goto t
	default:
		t = k
	}
u:
	I = l
	J = t << 8
	goto e
o:
	l = 2
	goto p
q:
	f = -2
	goto a
r:
	L = 15
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(L)
	s = l1 + 1
	goto s
t:
	t = 0
	goto u
n:
	E = -1
	F = int32(*(*int8)(unsafe.Add(a, uint32(c)+14)))
	if F < 0 {
		f = E
		goto a
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+15)))
	if P < 0 {
		f = E
		goto a
	}
	p = 1
	Q = base.B2i32(k == p)
	if k == p {
		goto v
	}
	G = 4
w:
	H = base.B2i32(h != p) | G | 2
	if uint32(l3) < uint32(H) {
		goto x
	}
	if Q == 0 {
		goto y
	}
	j = l1
z:
	if h != 1 {
		goto A
	}
	q = j
B:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(F)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(S)
	I = H
	J = 257
	goto e
d:
	v = int32(1) << (uint(b&15) % 32)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if v&w == 0 {
		goto C
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	i = 1
	x = w & (v - i)
	y = int32(uint32(x)>>(uint(i)%32))&5461 + x&21845
	z = 2
	A = int32(uint32(y)>>(uint(z)%32))&4915 + y&13107
	B = 1799
	C = int32(uint32(A)>>4)&B + A&B
	o = 8
	D = int32(*(*uint16)(unsafe.Add(a, uint32(N<<(uint(i)%32)+(C&15+int32(uint32(C)>>(uint(o)%32)))<<(uint(i)%32))+uint32(_consts[92]))))
	O = D<<(uint(o)%32) | int32(uint32(D)>>(uint(o)%32))
	*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(O)
	g = z
	goto c
g:
	n = int32(uint32(b)>>2)&1073741820 + 24321920
	goto d
h:
	d = -2048
	e = 24322208
	goto b
i:
	d = -3072
	e = 24322624
	goto b
j:
	d = -4992
	e = 24322880
	goto b
k:
	d = -11008
	e = 24328112
	goto b
l:
	d = -15936
	e = 24330912
	goto b
m:
	g = -1
	goto c
C:
	g = -1
	goto c
v:
	G = 0
	goto w
x:
	f = -2
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1126769691
	j = l1 + 4
	goto z
A:
	R = 14
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(R)
	q = j + 1
	goto B
}
func Fn13897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, n, g, v, w, x, h, y, i, o, z, p, d, q, j, e int32
	var f, A, k, B, r, s, t, u, l, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto c
	}
	i = n
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		goto e
	}
	d = o
f:
	if uint32(d) <= uint32(l2) {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = d - q
	if uint32(j) < uint32(l2) {
		goto h
	}
	e = l2
i:
	if e != 0 {
		goto j
	}
k:
	if uint32(j) < uint32(l2) {
		goto l
	}
	k = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	r = B + e
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r != s {
		goto m
	}
	t = k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(s) <= uint32(u) {
		l = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e + u
	l = k
a:
	m.StepsLeft = c
	return l
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	m.StepsLeft = c
	return 0
c:
	g = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = c - 1
	h = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, g<<(uint(w)%32), g)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	if h == 0 {
		l = g
		goto a
	}
	i = h
	goto d
o:
	m.StepsLeft = c
	return 0
e:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p = int32(1) << (uint(z) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = p
	goto f
g:
	if d != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto b
p:
	base.MemoryCopy(m, i, l1-d, d)
	goto q
h:
	e = j
	goto i
j:
	base.MemoryCopy(m, i+q, l1-l2, e)
	goto k
l:
	f = l2 - e
	if f != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	goto b
r:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	base.MemoryCopy(m, A, l1-f, f)
	goto s
m:
	t = r
	goto n
}
func Fn13918(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, w, x, c, y, z, A, B, C, D, h, E, F int32
	var G, d, H int32
	var i, j, k, e, I, l, n, f, o, p, g, J, q, r int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 0 {
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if v != 0 {
		goto f
	}
g:
	i = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+28)))
	if i < j {
		goto h
	}
	k = j
i:
	c = base.I32_wrap_i64(k)
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = z
	m.StepsLeft = b - 1
	A = Fn13919(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	e = base.I64_extend_i32_u(c - C)
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e + I
	l = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	n = l - e
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = n
	if A == -1 {
		goto b
	}
	if e != l {
		goto l
	}
m:
	d = 0
c:
	m.StepsLeft = b
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = H
	m.StepsLeft = b
	return -1
d:
	m.StepsLeft = b - 1
	t = Fn13917(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		d = -1
		goto c
	}
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	w = Fn13919(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		d = -1
		goto c
	}
	goto g
h:
	k = i
	goto i
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	base.MemoryFill(m, y, int32(0), c)
	goto k
l:
	f = n
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = D
	o = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+28)))
	if f < o {
		goto o
	}
	p = o
p:
	h = base.I32_wrap_i64(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = h
	m.StepsLeft = b - 1
	E = Fn13919(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	g = base.I64_extend_i32_u(h - G)
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g + J
	q = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	r = q - g
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = r
	if E == -1 {
		goto b
	}
	if g != q {
		f = r
		goto n
	}
	goto m
o:
	p = f
	goto p
}
func Fn13977(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, g, h, p int64
	var b, i, q, r, s, t, u, d, j, k, e, v, l, f, n, w int32
	var x int32
	o = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	g = 1
	h = o - g
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p - g
	if h != 0 {
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	if i&1 != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l0 == j {
		goto f
	}
	k = j
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = d
	if d != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	n = e
i:
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = l0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	if i&8|k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
a:
	m.StepsLeft = c
	return
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = c - 1
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, r, s, 0)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = c
		return
	}
	m.StepsLeft = c
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	k = d
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if w == 0 {
		goto c
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(x)
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	if f == l {
		goto d
	}
	n = f
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d != 0 {
		goto b
	}
	v = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto d
}
func Fn14058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f int64
	var c, i, l, n, o, p, q, r, s, t, d, u, v, w, x, g int32
	var h, y, z, A, B, e, j, C, k, D, E, F, G, H int32
	_, _, _ = v, z, G
	f = base.I64_extend_i32_s(l2)
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = l3 - 1
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	l = Fn14059(m, c, l1, f, l4)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
b:
	if d != 0 {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if h&2 == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if y == g {
		e = h
		goto c
	}
	m.StepsLeft = b - 1
	z = Fn14061(m, c, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	e = B
c:
	if e&18 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e&1024 != 0 {
		goto h
	}
	k = j
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+128))
	if k <= E {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	G = Fn13988(m, F, 8669342, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	s = Fn13988(m, c, l1, f, l3, l4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
	goto b
k:
	m.StepsLeft = b - 1
	o = Fn14059(m, c, l1, f, l4)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	r = q | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(r)
	d = o
	goto b
e:
	if i == 15 {
		goto k
	}
	goto j
a:
	m.StepsLeft = b
	return
f:
	if d == 18 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn14060(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	v = Fn13988(m, u, 8669342, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(g)
	e = h
	goto c
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	k = C + j
	goto i
}
func Fn14067(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, q, r, s, t, u, c, i, v, j, k, w, x int32
	var y, l, z, A, B, n, o, C, D, E, F, G int32
	var d, p int64
	_ = s
	e = 0
	f = l4 - 1
	if base.B2i32(f == e)|base.B2i32(f == 15) == e {
		goto d
	}
	d = l2
	h = l4
e:
	if 2147483648 <= uint64(d) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn14058(m, l0, l1, base.I32_wrap_i64(d), h, l3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if i&25090 != 2 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if v != 1 {
		goto a
	}
	if i&4096 != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C <= o {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(D+o))) = uint8(E)
c:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	G = F | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(G)
a:
	m.StepsLeft = b
	return
d:
	if l4 == 4 {
		goto h
	}
	g = l4
i:
	d = l2 & -2
	h = g
	goto e
h:
	g = 2
	goto i
f:
	if uint32(l3-1) <= 4294967293 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	s = Fn13988(m, r, 8669342, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	m.T0[l3].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto k
	}
b:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if j == 8581 {
		goto l
	}
	n = j
m:
	if n == 8582 {
		goto c
	}
	goto a
l:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto n
	}
	p = 0
o:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint64(base.I64_extend_i32_s(l+1)) <= uint64(p) {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	n = B
	goto m
n:
	w = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	p = base.I64_extend_i32_s(x)
	goto o
p:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(z+l))) = uint8(A)
	goto c
}
func Fn14258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, i, p, j, q, f, c, r, s, t, k, e, u, v, g int32
	var w, x, y, l, z, n, h int32
	o = m.G0
	d = o - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(i)+220))
	m.StepsLeft = b - 1
	j = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l1, d+12, l3)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	h = j
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == l1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	if l1 == 1 {
		goto e
	}
	k = 0
f:
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(k)
	e = f
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	u = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if 2 <= u {
		goto h
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(n)
	h = n
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+72))
	e = s
	goto g
e:
	k = 100
	goto f
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if v&32 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn13977(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8964847
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 76627
	*(*int32)(unsafe.Add(a, uint32(d))) = 8583499
	l = 11
	m.StepsLeft = b - 1
	Fn13920(m, l, 8838207, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = l
	goto b
i:
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(g)+128))
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = x - 1
	goto j
}
func Fn14326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, j, c, k, u, v, g, w, l, n, e, o, x, y, h int32
	var z, i, p, A, q, r, B, s, C, D, E, F, f int32
	t = m.G0
	d = t - 16
	m.G0 = d
	j = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l1) <= uint32(j) {
		goto b
	}
	g = l1
c:
	*(*int32)(unsafe.Add(a, uint32(l4)+112)) = l3
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(l4)+68)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l4)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = l0
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != 0 {
		goto d
	}
	q = j
	r = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = r
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	if l2 != 0 {
		goto f
	}
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(F)
	f = 0
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
b:
	if l1 != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(c)+48))
		g = base.B2i32(v != 0)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8964847
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 78884
	*(*int32)(unsafe.Add(a, uint32(d))) = 8583499
	k = 11
	m.StepsLeft = b - 1
	Fn13920(m, k, 8838207, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		f = k
		goto a
	}
g:
	m.StepsLeft = b
	return 0
d:
	e = n
	o = l
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if g == x {
		goto i
	}
	i = o
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if p != 0 {
		e = p
		o = i
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = i | 1
	r = A
	goto e
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	h = 32
	z = y | h
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(h)
	i = h
	goto j
f:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(q)
	C = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if C != 0 {
		f = s
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn14327(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	f = D
	goto a
}
func Fn14409(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, i, j, k, l, n, o, p, q, r, d, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L int32
	_, _, _, _, _, _, _ = f, l, o, w, y, G, I
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	f = Fn13978(m, e)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	C = *(*int32)(unsafe.Add(a, _consts[95]))
	if C != 0 {
		goto f
	}
g:
	K = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
b:
	h = *(*int32)(unsafe.Add(a, _consts[95]))
	if h != 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
h:
	i = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 75669840
	n = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = n - j
	o = 75669876
	p = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = p - 1
	goto i
d:
	s = *(*int32)(unsafe.Add(a, _consts[95]))
	if s != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
j:
	t = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 75669840
	x = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = x - u
	y = 75669876
	z = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = z - 1
	goto k
f:
	D = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 75669840
	H = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = H - E
	I = 75669876
	J = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = J - 1
	goto g
}
func Fn14505(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, d, i, g, j, k, l, n, o, p, q, r, s, t, u int32
	var v, c, w, x, y, z int32
	var e int64
	_ = k
	h = m.G0
	f = h - 16
	m.G0 = f
	if l2 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	k = Fn14572(m, l0, 8628, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn14130(m, d, l2)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if n&1 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if p == 167 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	m.StepsLeft = b - 1
	Fn13984(m, l0, 9027494, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14130(m, d, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j != 0 {
		goto g
	}
	goto f
c:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if t < s {
		goto h
	}
	m.StepsLeft = b - 1
	c = Fn13945(m, d, 52)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if c == 0 {
		goto i
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	y = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(y)
	z = 146
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 131072
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	goto a
h:
	m.StepsLeft = b - 1
	Fn13984(m, l0, 8692112, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14130(m, d, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
i:
	m.StepsLeft = b - 1
	Fn14130(m, d, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn14658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, i, p, q, r, f, s, t, u, v, j, c, w, k, g int32
	var x, y, d, z, A, B, C, D, E, F, G, l, n, h int32
	_ = A
	e = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if o&8 == e {
		h = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if p&4 != 0 {
		h = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q+l1<<4)+12))
	f = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if f == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if s&128 != 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	if t == 1 {
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(f)+34)))
	if u == 2 {
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 523
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v + 1
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return h
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j != 0 {
		goto e
	}
	c = l0
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if w&2 == 0 {
		goto g
	}
h:
	k = c + 196
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x != l2 {
		k = g
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b
	return y
e:
	c = j
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 0
	goto h
j:
	m.StepsLeft = b - 1
	d = Fn13945(m, i, 16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	A = Fn14572(m, c, 8637, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+83)))
	if D != 0 {
		h = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	G = F | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = d
	l = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	n = l + 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	h = n
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn14798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, g, d, j, k, h, l, c, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, e int32
	_, _ = y, A
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	if l2 <= i {
		e = 0
		goto c
	}
	f = 7
	g = (l2 + f) & -8
	m.StepsLeft = b - 1
	d = Fn13945(m, l0, base.I64_extend_i32_u(g<<2))
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if d == 0 {
		e = f
		goto c
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+48)))
	h = k << 2
	if h != 0 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if c == l1+60 {
		goto a
	}
	if l0 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(n) <= uint32(c) {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(o) <= uint32(c) {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(q) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
a:
	*(*uint16)(unsafe.Add(a, uint32(l1)+48)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d
	e = 0
c:
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	base.MemoryCopy(m, d, l, h)
	goto g
d:
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[95]))
	if u != 0 {
		goto i
	}
j:
	C = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if s == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn13925(m, l0, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto a
i:
	v = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = 75669840
	z = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = z - w
	A = 75669876
	B = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = B - 1
	goto j
}
func Fn14828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, u, v, w, x, d, i, j, k, c, y, z, e, A, l int32
	var f, B, C, n, o, D, E, F, g, p, G, H, I, q, J, r int32
	var K, L, N, s, O int32
	_ = L
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto d
	}
	d = h
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if i != 0 {
		goto f
	}
	j = l0
g:
	k = *(*int32)(unsafe.Add(a, uint32(j)+120))
	if k != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	D = Fn14827(m, l0, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = -1
	g = D
j:
	if g == 0 {
		goto b
	}
	p = g
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G != 0 {
		goto l
	}
	q = 1
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = J + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r
	K = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	L = Fn14528(m, d, 49, l3, l5, r, K, -4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if s <= 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*uint16)(unsafe.Add(a, uint32(O+s*20-18))) = uint16(base.B2i32(q == 0))
b:
	m.StepsLeft = b
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t == 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	w = Fn14111(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto e
n:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	v = u | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(v)
	goto o
a:
	m.StepsLeft = b
	return
f:
	j = i
	goto g
h:
	c = k
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y != l1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != l4 {
		goto c
	}
	if l0 == 0 {
		p = c
		goto k
	}
	e = l0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if A == l1 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if n != 0 {
		e = n
		goto q
	}
	g = c
	goto j
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o != 0 {
		c = o
		goto p
	}
	goto i
r:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l != 0 {
		goto t
	}
	f = l0
u:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	C = B | 2
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(C)
	goto s
t:
	f = l
	goto u
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+33)))
	q = I & 32
	goto m
}
func Fn15007(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, c, j, k, l, n, o, p, e, q, r, f, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, g, I int32
	_, _, _, _, _, _ = l, o, q, w, C, E
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if h != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(c) < uint32(j) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[100]))
	if uint32(k) <= uint32(c) {
		goto b
	}
	l = 75670208
	n = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, _consts[101])) = c
	o = 75669844
	p = *(*int32)(unsafe.Add(a, _consts[102]))
	e = 1
	*(*int32)(unsafe.Add(a, _consts[102])) = p - e
	q = 75670212
	r = *(*int32)(unsafe.Add(a, _consts[103]))
	f = r + e
	*(*int32)(unsafe.Add(a, _consts[103])) = f
	s = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[105])) = base.B2i32(f < s)
a:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I - 1
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l0
	goto a
b:
	t = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	w = 75669848
	x = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = x - u
	y = *(*int32)(unsafe.Add(a, _consts[95]))
	if y != 0 {
		goto e
	}
f:
	G = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
e:
	z = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = 75669840
	D = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = D - A
	E = 75669876
	F = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = F - 1
	goto f
}
func Fn15094(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, e, y, k, z, A, f, l, h, B, n, C, D, E, F int32
	var o, p, G, i, d, q, H, I, J, r, j, K, s, L, N, O int32
	var P, t, u, Q, v, R, S, w, c int32
	g = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	if l1 == g {
		c = g
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if y&1 == 0 {
		f = g
		goto c
	}
	k = 1
	m.StepsLeft = b - 1
	z = Fn15231(m, l0, 9004768, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 1 {
		f = k
		goto c
	}
	c = -1
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l != 0 {
		goto d
	}
	v = 2
	m.StepsLeft = b - 1
	R = Fn15231(m, l0, 8994561, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 2 {
		goto e
	}
	w = f | v
f:
	c = w
	goto a
b:
	m.StepsLeft = b
	return 0
d:
	if l <= 0 {
		c = f
		goto a
	}
	h = e + 14
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(D)
	m.StepsLeft = b - 1
	E = Fn15231(m, l0, h, 2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 2 {
		goto g
	}
	o = 2
	p = f | o
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G < o {
		c = p
		goto a
	}
	i = p
	d = 1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = 35
	H = base.I32_div_u_s(d, q)
	if d == H*q {
		goto i
	}
	r = i
j:
	j = e + 14
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(K+d))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s&15)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>4))+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(N)
	m.StepsLeft = b - 1
	O = Fn15231(m, l0, j, 2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 2 {
		goto k
	}
	t = r + 2
	u = d + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u < Q {
		i = t
		d = u
		goto h
	}
	c = t
	goto a
g:
	c = -1
	goto a
i:
	m.StepsLeft = b - 1
	I = Fn15231(m, l0, 9085895, 2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 2 {
		r = i + 2
		goto j
	}
	c = -1
	goto a
k:
	c = -1
	goto a
e:
	w = -1
	goto f
}
func Fn15163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, e, u, v, d, w, x, g, h, y, z, A, B, C, i, j int32
	var D, E, F, k, G, l, H, n, I, J, o, f, K, p, q, L int32
	var r, N, s, O, c int32
	t = m.G0
	e = t - 16
	m.G0 = e
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if u&3 == 0 {
		c = l1
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	d = m.T0[v].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l0+x)))
	if g == 0 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if y&1 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	B = Fn15028(m, g)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = B
g:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = i
	j = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if j == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	D = m.T0[j].(func(*base.Module, int32) int32)(m, e+12)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, k, 8827396)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16184(m, 13, 164, l, l)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = k
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
d:
	if l2 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, r, 8827396)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn16184(m, 13, 164, s, s)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		c = r
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	h = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if h == 0 {
		goto d
	}
	c = h
	goto b
f:
	m.StepsLeft = a - 1
	z = Fn17280(m, g)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = z
	goto g
c:
	n = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if 0 < n {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if q != 0 {
		c = q
		goto b
	}
	goto d
i:
	I = *(*int32)(unsafe.Add(b, uint32(d)+12))
	J = *(*int32)(unsafe.Add(b, uint32(e)+12))
	o = n
	f = I
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = *(*int32)(unsafe.Add(b, uint32(f)))
	if J == K {
		goto l
	}
	p = o - 1
	if p != 0 {
		o = p
		f = f + 24
		goto k
	}
	goto j
l:
	c = f + 4
	goto b
h:
	c = 0
	goto b
}
func Fn15237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, e, r, s, i, t, j, u, v, k, w, x, c, f, l, y int32
	var z, g, A, h, B, C, D, E, n, F, o, G, H, p, d int32
	q = m.G0
	e = q - 16
	m.G0 = e
	if l1 == 0 {
		goto e
	}
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(j)
	if l0 == j {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if x != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8710309)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16184(m, 32, 120, n, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
e:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8710309)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16184(m, 32, 786690, i, i)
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
f:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8710309)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16184(m, 32, 786690, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = -1
	goto b
c:
	d = p - l1
	goto b
h:
	o = 0
	m.StepsLeft = a - 1
	G = Fn15234(m, l0, 2, o, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = g
		goto b
	}
	p = c
	goto c
g:
	c = l1
	f = 1024
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	l = Fn15229(m, l0, c, 1, e+12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if 0 < l {
		goto j
	}
	g = l
k:
	if g <= 0 {
		goto l
	}
	h = c + 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if B != 10 {
		goto m
	}
d:
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(C)
	p = h
	goto c
j:
	g = z
	goto k
l:
	A = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(A)
	goto h
m:
	if 2 < f {
		c = h
		f = f - 1
		goto i
	}
	goto d
	goto d
}
func Fn15267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, e, t, c, u, v, w, f, x, y, g, z, d, h int32
	var i, A, j, k, l, n, B, C, D, E, F, G, H, o, p int32
	var I, J int64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if q&2 != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u & -16
	if l2 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if z == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if i == j {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	E = Fn15404(m, D, l2+g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = J
	m.StepsLeft = b
	return l2
c:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8685955)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn16184(m, 32, 126, e, e)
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
d:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8685955)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn16184(m, 32, 786690, f, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
f:
	base.MemoryCopy(m, j, i, k)
	goto g
h:
	m.StepsLeft = b
	return -1
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	base.MemoryCopy(m, H+g, l1, l2)
	goto j
}
func Fn15334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, i, e, j, A, k, l, f, n, B, o, p, q, r, s, t int32
	var u, g, h, v, w, x, y, z, d int32
	c = 0
	if c <= l3 {
		goto b
	}
	i = 2
	e = l2<<(uint(i)%32) - l3<<(uint(i)%32) + l1 - 4
	j = l3
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	if A == 0 {
		goto e
	}
	m.StepsLeft = a
	return -1
b:
	if l3 <= 0 {
		goto c
	}
	l = 2
	f = l3<<(uint(l)%32) + l2<<(uint(l)%32) + l0 - 4
	n = l3 + 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(f)))
	if B == 0 {
		goto g
	}
	m.StepsLeft = a
	return 1
e:
	k = j + 1
	if k != 0 {
		e = e - 4
		j = k
		goto d
	}
	goto b
c:
	if l2 == 0 {
		d = c
		goto a
	}
	p = (l2 - 1) << 2
	q = *(*int32)(unsafe.Add(b, uint32(l0+p)))
	r = *(*int32)(unsafe.Add(b, uint32(l1+p)))
	if q != r {
		goto h
	}
	if l2 < 2 {
		d = c
		goto a
	}
	t = l2<<2 - 8
	u = l2 - 1
	g = l0 + t
	h = l1 + t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(g)))
	w = *(*int32)(unsafe.Add(b, uint32(h)))
	if v == w {
		goto j
	}
	if uint32(w) < uint32(v) {
		goto k
	}
	z = -1
l:
	d = z
a:
	m.StepsLeft = a
	return d
g:
	o = n - 1
	if 2 <= o {
		f = f - 4
		n = o
		goto f
	}
	goto c
h:
	if uint32(r) < uint32(q) {
		goto m
	}
	s = -1
n:
	m.StepsLeft = a
	return s
m:
	s = 1
	goto n
j:
	x = 4
	y = u - 1
	if 0 < y {
		u = y
		g = g - x
		h = h - x
		goto i
	}
	d = c
	goto a
k:
	z = 1
	goto l
}
func Fn15341(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var p, x, b, y, e, k, z, f, l, q, r, g, n, s, A, h int32
	var t, B, i, o, u, v, w, C, j, c int32
	p = 0
	x = m.G0
	b = x - 16
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y != 0 {
		c = p
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		c = p
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z == l1 {
		goto b
	}
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f ^ -1
	l = f & 1
	if e < 2 {
		c = l
		goto a
	}
	if e != 2 {
		goto d
	}
	v = l
	w = 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(k+w<<2)))
	if C != 0 {
		goto f
	}
	j = -1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j ^ -1
	c = j & v
a:
	m.StepsLeft = d
	return c
b:
	f = -1
	goto c
d:
	q = 1
	r = e - q
	g = k + 8
	n = 0
	s = l
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	A = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if A != 0 {
		goto i
	}
	h = -1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	t = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h ^ t
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B != 0 {
		goto k
	}
	i = t
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i ^ -1
	o = i & (s & h)
	u = n + 2
	if r&-2 != u {
		g = g + 8
		n = u
		s = o
		goto h
	}
	if r&q == 0 {
		c = o
		goto a
	}
	v = o
	w = n + 3
	goto e
i:
	h = 0
	goto j
k:
	i = 0
	goto l
f:
	j = 0
	goto g
}
func Fn15377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, i, h, c, q, j, d, e, f, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, k, g, J int32
	var l, n, o int64
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(p == 1) == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i != 0 {
		g = i
		goto b
	}
	h = 0
	m.StepsLeft = a - 1
	c = Fn17006(m, 76, 9104394, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		g = h
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	d = c + 4
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = j
	l = 0
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(d))) = l
	e = c + 24
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = 0
	n = 0
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(e))) = n
	f = c + 44
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = 0
	o = 0
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = o
	*(*int64)(unsafe.Add(b, uint32(f))) = o
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(b, uint32(c)+64)) = 0
	m.StepsLeft = a - 1
	r = Fn15375(m, c, l2, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(x == 1) == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	if C != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	k = c
i:
	g = k
b:
	m.StepsLeft = a
	return g
e:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn17010(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn15309(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15309(m, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15309(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c)+72)))
	if w&1 == 0 {
		g = h
		goto b
	}
	goto c
g:
	m.StepsLeft = a - 1
	Fn15309(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15309(m, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15309(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+72)))
	if B&1 != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn15309(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15309(m, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15309(m, f)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+72)))
	if G&1 != 0 {
		goto j
	}
d:
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = I
	goto i
j:
	m.StepsLeft = a - 1
	Fn17010(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn15403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, j, k, s, t, l, u, n, v, e, w, c, x, f, o int32
	var g, y, z, A, B, h, i, p, q int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(l1) <= uint32(d) {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(l1) <= uint32(r) {
		goto d
	}
	if 1610612733 <= uint32(l1) {
		goto e
	}
	n = 3
	v = base.I32_div_u_s(l1+n, n)
	e = v << 2
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if w&1 != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	A = Fn17009(m, z, e, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	h = A
g:
	if h != 0 {
		i = h
		goto c
	}
	m.StepsLeft = a
	return 0
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a
	return l1
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if j == 0 {
		goto a
	}
	k = l1 - d
	if k == 0 {
		goto a
	}
	base.MemoryFill(m, d+j, int32(0), k)
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a
	return l1
e:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8417034)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16184(m, 7, 524550, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = l1 - p
	if q == 0 {
		goto a
	}
	base.MemoryFill(m, i+p, int32(0), q)
	goto a
f:
	m.StepsLeft = a - 1
	c = Fn17014(m, e, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	o = 0
	if base.B2i32(f == o)|base.B2i32(c == o) != 0 {
		h = c
		goto g
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn17017(m, f, g, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	i = c
	goto c
h:
	base.MemoryCopy(m, c, f, g)
	goto i
}
func Fn15590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, d, h, k, c, l, n, o, i, p, g, q, r, s, t int32
	var u, f int32
	e = 0
	j = m.G0
	d = j - 16
	m.G0 = d
	if l0 == e {
		f = e
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn26269(m, l0, d+12, 10)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if c == 0 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if l == 0 {
		goto d
	}
	if uint32(l0+l1) < uint32(c) {
		f = e
		goto b
	}
d:
	if h < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = h
	g = 0
	if base.B2i32(c == g)|base.B2i32(l0-c == g-l1) == g {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 128
c:
	f = 1
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8666317)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16184(m, 13, 187, i, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = e
	goto b
f:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch q - 65 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 15:
		goto i
	case 20:
		goto j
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
	Fn16183(m, 9104394, 0, 8666317)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	*(*int32)(unsafe.Add(b, uint32(d))) = t
	m.StepsLeft = a - 1
	Fn16184(m, 13, 186, 8824581, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = e
	goto b
h:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 128
	goto c
i:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 192
	goto c
g:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 64
	goto c
j:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	goto c
}
func Fn16288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, p, f, q, j, k, r, s, l, t, i, n, g, u, v int32
	var w, x, y, z, A, B, d, o, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	h = Fn16389(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	f = -1
	if l3 == 0 {
		e = f
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if q == 0 {
		goto f
	}
	if l3&7 == 0 {
		goto d
	}
	if h != 4 {
		e = f
		goto b
	}
d:
	j = 0
	k = l1 - l2
	if base.B2i32(l1 != l2)&base.B2i32(j < l3)&(base.B2i32(uint32(k) < uint32(l3))|base.B2i32(uint32(j-l3) < uint32(k))) != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l1 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+248))
	if h == 4 {
		goto i
	}
	if i != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	A = Fn17251(m, c, g, l1, l2, l3, 9444)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
c:
	if d != 0 {
		goto k
	}
	o = -1
l:
	e = o
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 0
f:
	if uint32(l3) < 16 {
		e = f
		goto b
	}
	if l3&7 == 0 {
		goto d
	}
	e = f
	goto b
g:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8557227)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16184(m, 6, 162, l, l)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	if i == 0 {
		m.StepsLeft = a
		return l3 - 8
	}
	if h == 4 {
		goto m
	}
	n = l3
n:
	m.StepsLeft = a
	return n + 8
m:
	n = (l3 + 7) & -8
	goto n
i:
	if i != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	w = Fn17253(m, c, g, l1, l2, l3, 9444)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto c
o:
	m.StepsLeft = a - 1
	u = Fn17252(m, c, g, l1, l2, l3, 9443)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto c
j:
	m.StepsLeft = a - 1
	y = Fn17250(m, c, g, l1, l2, l3, 9443)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto c
k:
	o = d
	goto l
}
func Fn16471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, v, d, n, f, j, h, g, w, o, i, x, y, z, A, B int32
	var C, D, E, F, p, G, q, r, s, k, H, t, u, l, I, J int32
	var K, L, N, e int32
	c = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	if l1 == c {
		e = c
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	if n == 0 {
		e = c
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if h != 0 {
		goto e
	}
	g = j
f:
	w = *(*int32)(unsafe.Add(b, uint32(g)+128))
	if f != 0 {
		goto g
	}
	o = w
h:
	if o != 0 {
		goto i
	}
	i = g
j:
	x = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a - 1
	y = Fn16480(m, i, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8398942)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn16184(m, 6, 101, p, p)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = c
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
c:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if I != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	J = Fn16624(m, l0, l)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn16483(m, l, u)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = c
	goto b
i:
	m.StepsLeft = a - 1
	k = Fn16489(m, g, n, l2)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		e = c
		goto b
	}
	t = k
	u = k
	l = g
	goto c
e:
	if h != j {
		i = h
		goto j
	}
	g = h
	goto f
g:
	o = 0
	goto h
l:
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if f != 0 {
		goto m
	}
	r = q
n:
	if f != 0 {
		goto o
	}
	s = q
p:
	t = s
	u = r
	l = i
	goto c
a:
	m.StepsLeft = a
	return 0
k:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = f
	A = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	B = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	m.StepsLeft = a - 1
	C = Fn16488(m, A, B, l2, 9401, d+4)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto l
	}
	e = c
	goto b
m:
	r = 0
	goto n
o:
	s = f
	goto p
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = t
	m.StepsLeft = a - 1
	Fn16464(m, l0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = 1
	goto b
}
func Fn16741(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, r, aL, s, aM, U, V, aN, W, d, t, aO, u, aP, X, Y int32
	var aQ, Z, e, v, aR, w, aS, aa, ab, aT, ac, f, x, aU, y, aV int32
	var ad, ae, aW, af, g, z, aX, A, aY, ag, ah, aZ, ai, h, B, a0 int32
	var C, a1, aj, ak, a2, al, i, D, a3, E, a4, am, an, a5, ao, j int32
	var F, a6, G, a7, ap, aq, a8, ar, k, H, a9, I, ba, as, at, bb int32
	var au, l, J, bc, K, bd, av, aw, be, ax, n, L, bf, N, bg, ay int32
	var az, bh, aA, o, O, bi, P, bj, aB, aC, bk, aD, p, Q, bl, R int32
	var bm, aE, aF, bn, aG, q, S, bo, T, bp, aH, aI, bq, aJ, aK int32
	c = 8953104
	r = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	s = Fn16832(m, aL)
	b = m.M
	a = m.StepsLeft
	aM = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	m.StepsLeft = a - 1
	U = Fn16832(m, aM)
	b = m.M
	a = m.StepsLeft
	if s != U {
		W = U
		goto b
	}
	V = 1
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aN != 0 {
		c = c + V
		r = r + V
		goto a
	}
	W = s
b:
	if s-W == 0 {
		goto c
	}
	d = 8978850
	t = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	u = Fn16832(m, aO)
	b = m.M
	a = m.StepsLeft
	aP = int32(*(*int8)(unsafe.Add(b, uint32(t))))
	m.StepsLeft = a - 1
	X = Fn16832(m, aP)
	b = m.M
	a = m.StepsLeft
	if u != X {
		Z = X
		goto e
	}
	Y = 1
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aQ != 0 {
		d = d + Y
		t = t + Y
		goto d
	}
	Z = u
e:
	if u-Z == 0 {
		goto f
	}
	e = 8956892
	v = l0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	w = Fn16832(m, aR)
	b = m.M
	a = m.StepsLeft
	aS = int32(*(*int8)(unsafe.Add(b, uint32(v))))
	m.StepsLeft = a - 1
	aa = Fn16832(m, aS)
	b = m.M
	a = m.StepsLeft
	if w != aa {
		ac = aa
		goto h
	}
	ab = 1
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if aT != 0 {
		e = e + ab
		v = v + ab
		goto g
	}
	ac = w
h:
	if w-ac == 0 {
		goto i
	}
	f = 8969798
	x = l0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	y = Fn16832(m, aU)
	b = m.M
	a = m.StepsLeft
	aV = int32(*(*int8)(unsafe.Add(b, uint32(x))))
	m.StepsLeft = a - 1
	ad = Fn16832(m, aV)
	b = m.M
	a = m.StepsLeft
	if y != ad {
		af = ad
		goto k
	}
	ae = 1
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if aW != 0 {
		f = f + ae
		x = x + ae
		goto j
	}
	af = y
k:
	if y-af == 0 {
		goto l
	}
	g = 8978758
	z = l0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	A = Fn16832(m, aX)
	b = m.M
	a = m.StepsLeft
	aY = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	m.StepsLeft = a - 1
	ag = Fn16832(m, aY)
	b = m.M
	a = m.StepsLeft
	if A != ag {
		ai = ag
		goto n
	}
	ah = 1
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if aZ != 0 {
		g = g + ah
		z = z + ah
		goto m
	}
	ai = A
n:
	if A-ai == 0 {
		goto o
	}
	h = 8961905
	B = l0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	C = Fn16832(m, a0)
	b = m.M
	a = m.StepsLeft
	a1 = int32(*(*int8)(unsafe.Add(b, uint32(B))))
	m.StepsLeft = a - 1
	aj = Fn16832(m, a1)
	b = m.M
	a = m.StepsLeft
	if C != aj {
		al = aj
		goto q
	}
	ak = 1
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if a2 != 0 {
		h = h + ak
		B = B + ak
		goto p
	}
	al = C
q:
	if C-al == 0 {
		goto r
	}
	i = 8953114
	D = l0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	E = Fn16832(m, a3)
	b = m.M
	a = m.StepsLeft
	a4 = int32(*(*int8)(unsafe.Add(b, uint32(D))))
	m.StepsLeft = a - 1
	am = Fn16832(m, a4)
	b = m.M
	a = m.StepsLeft
	if E != am {
		ao = am
		goto t
	}
	an = 1
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if a5 != 0 {
		i = i + an
		D = D + an
		goto s
	}
	ao = E
t:
	if E-ao == 0 {
		goto u
	}
	j = 8978860
	F = l0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	m.StepsLeft = a - 1
	G = Fn16832(m, a6)
	b = m.M
	a = m.StepsLeft
	a7 = int32(*(*int8)(unsafe.Add(b, uint32(F))))
	m.StepsLeft = a - 1
	ap = Fn16832(m, a7)
	b = m.M
	a = m.StepsLeft
	if G != ap {
		ar = ap
		goto w
	}
	aq = 1
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if a8 != 0 {
		j = j + aq
		F = F + aq
		goto v
	}
	ar = G
w:
	if G-ar == 0 {
		goto x
	}
	k = 8956902
	H = l0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	I = Fn16832(m, a9)
	b = m.M
	a = m.StepsLeft
	ba = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	m.StepsLeft = a - 1
	as = Fn16832(m, ba)
	b = m.M
	a = m.StepsLeft
	if I != as {
		au = as
		goto z
	}
	at = 1
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if bb != 0 {
		k = k + at
		H = H + at
		goto y
	}
	au = I
z:
	if I-au == 0 {
		goto A
	}
	l = 8969808
	J = l0
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	K = Fn16832(m, bc)
	b = m.M
	a = m.StepsLeft
	bd = int32(*(*int8)(unsafe.Add(b, uint32(J))))
	m.StepsLeft = a - 1
	av = Fn16832(m, bd)
	b = m.M
	a = m.StepsLeft
	if K != av {
		ax = av
		goto C
	}
	aw = 1
	be = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if be != 0 {
		l = l + aw
		J = J + aw
		goto B
	}
	ax = K
C:
	if K-ax == 0 {
		goto D
	}
	n = 8978768
	L = l0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	N = Fn16832(m, bf)
	b = m.M
	a = m.StepsLeft
	bg = int32(*(*int8)(unsafe.Add(b, uint32(L))))
	m.StepsLeft = a - 1
	ay = Fn16832(m, bg)
	b = m.M
	a = m.StepsLeft
	if N != ay {
		aA = ay
		goto F
	}
	az = 1
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if bh != 0 {
		n = n + az
		L = L + az
		goto E
	}
	aA = N
F:
	if N-aA == 0 {
		goto G
	}
	o = 8992906
	O = l0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = int32(*(*int8)(unsafe.Add(b, uint32(o))))
	m.StepsLeft = a - 1
	P = Fn16832(m, bi)
	b = m.M
	a = m.StepsLeft
	bj = int32(*(*int8)(unsafe.Add(b, uint32(O))))
	m.StepsLeft = a - 1
	aB = Fn16832(m, bj)
	b = m.M
	a = m.StepsLeft
	if P != aB {
		aD = aB
		goto I
	}
	aC = 1
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if bk != 0 {
		o = o + aC
		O = O + aC
		goto H
	}
	aD = P
I:
	if P-aD == 0 {
		goto J
	}
	p = 8970022
	Q = l0
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	R = Fn16832(m, bl)
	b = m.M
	a = m.StepsLeft
	bm = int32(*(*int8)(unsafe.Add(b, uint32(Q))))
	m.StepsLeft = a - 1
	aE = Fn16832(m, bm)
	b = m.M
	a = m.StepsLeft
	if R != aE {
		aG = aE
		goto L
	}
	aF = 1
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if bn != 0 {
		p = p + aF
		Q = Q + aF
		goto K
	}
	aG = R
L:
	if R-aG == 0 {
		goto M
	}
	q = 8957494
	S = l0
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*int8)(unsafe.Add(b, uint32(q))))
	m.StepsLeft = a - 1
	T = Fn16832(m, bo)
	b = m.M
	a = m.StepsLeft
	bp = int32(*(*int8)(unsafe.Add(b, uint32(S))))
	m.StepsLeft = a - 1
	aH = Fn16832(m, bp)
	b = m.M
	a = m.StepsLeft
	if T != aH {
		aJ = aH
		goto O
	}
	aI = 1
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if bq != 0 {
		q = q + aI
		S = S + aI
		goto N
	}
	aJ = T
O:
	if T-aJ != 0 {
		goto P
	}
	aK = 58556316
Q:
	m.StepsLeft = a
	return aK
c:
	m.StepsLeft = a
	return 58555952
f:
	m.StepsLeft = a
	return 58555980
i:
	m.StepsLeft = a
	return 58556008
l:
	m.StepsLeft = a
	return 58556036
o:
	m.StepsLeft = a
	return 58556064
r:
	m.StepsLeft = a
	return 58556092
u:
	m.StepsLeft = a
	return 58556120
x:
	m.StepsLeft = a
	return 58556148
A:
	m.StepsLeft = a
	return 58556176
D:
	m.StepsLeft = a
	return 58556204
G:
	m.StepsLeft = a
	return 58556232
J:
	m.StepsLeft = a
	return 58556260
M:
	m.StepsLeft = a
	return 58556288
P:
	aK = 0
	goto Q
}
func Fn16798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, n, o, h, p, i, d, q, j, k, f, c, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, g int32
	e = 0
	if l0 != 0 {
		c = l0
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn17186(m, 75670648, 9682)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l == 0 {
		d = e
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[108]))
	if o == 0 {
		d = e
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[109]))
	if uint32(h) <= 255 {
		goto e
	}
	i = 0
f:
	d = i
b:
	q = int32(*(*uint8)(unsafe.Add(b, _consts[110])))
	j = q & 1
	if j != 0 {
		goto g
	}
	k = d
h:
	if d != 0 {
		goto i
	}
	f = k
j:
	if d != 0 {
		c = f
		goto a
	}
	if j == 0 {
		g = e
		goto c
	}
	c = f
a:
	switch l1 {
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
		g = e
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	case 18:
		goto y
	case 20:
		goto z
	case 21:
		goto A
	case 22:
		goto B
	}
c:
	m.StepsLeft = a
	return g
d:
	m.StepsLeft = a
	return 0
e:
	p = *(*int32)(unsafe.Add(b, uint32(h<<3)+uint32(_consts[111])))
	i = p
	goto f
g:
	k = 75670480
	goto h
i:
	f = d
	goto j
A:
	g = c + 152
	goto c
B:
	H = *(*int32)(unsafe.Add(b, uint32(c)+148))
	m.StepsLeft = a
	return H
t:
	G = *(*int32)(unsafe.Add(b, uint32(c)+144))
	m.StepsLeft = a
	return G
v:
	F = *(*int32)(unsafe.Add(b, uint32(c)+140))
	m.StepsLeft = a
	return F
r:
	E = *(*int32)(unsafe.Add(b, uint32(c)+136))
	m.StepsLeft = a
	return E
z:
	D = *(*int32)(unsafe.Add(b, uint32(c)+132))
	m.StepsLeft = a
	return D
s:
	C = *(*int32)(unsafe.Add(b, uint32(c)+128))
	m.StepsLeft = a
	return C
y:
	B = *(*int32)(unsafe.Add(b, uint32(c)+124))
	m.StepsLeft = a
	return B
x:
	A = *(*int32)(unsafe.Add(b, uint32(c)+120))
	m.StepsLeft = a
	return A
w:
	z = *(*int32)(unsafe.Add(b, uint32(c)+116))
	m.StepsLeft = a
	return z
q:
	y = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a
	return y
p:
	x = *(*int32)(unsafe.Add(b, uint32(c)+104))
	m.StepsLeft = a
	return x
u:
	w = *(*int32)(unsafe.Add(b, uint32(c)+100))
	m.StepsLeft = a
	return w
m:
	v = *(*int32)(unsafe.Add(b, uint32(c)+96))
	m.StepsLeft = a
	return v
o:
	u = *(*int32)(unsafe.Add(b, uint32(c)+92))
	m.StepsLeft = a
	return u
l:
	t = *(*int32)(unsafe.Add(b, uint32(c)+88))
	m.StepsLeft = a
	return t
k:
	s = *(*int32)(unsafe.Add(b, uint32(c)+84))
	m.StepsLeft = a
	return s
n:
	r = *(*int32)(unsafe.Add(b, uint32(c)+80))
	m.StepsLeft = a
	return r
}
func Fn16815(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, e, q, C, D, E, F, f, g, h, G, c, r, H, s, t int32
	var i, I, j, k, l, u, v, w, n, x, o, d int32
	var y, J, z, p, K, L, N, A int64
	B = m.G0
	e = B - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	y = m.T0[E].(func(*base.Module, int32, int32) int64)(m, C, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	z = y & J
	p = z
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = base.I32_wrap_i64(p) << 6
	h = 3
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(G+g+8)))
	if c == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int64)(unsafe.Add(a, uint32(H+g)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = K
	L = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if L == y {
		goto h
	}
i:
	if h != 0 {
		goto b
	}
	if q == 0 {
		goto j
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	A = N & (p + 1)
	if A != z {
		p = A
		goto e
	}
	d = 0
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b
	return 0
b:
	g = g + 16
	h = h - 1
	goto f
g:
	r = 0
	if q|base.B2i32(h == r) != 0 {
		d = r
		goto a
	}
	goto b
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t == 0 {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != I {
		d = c
		goto a
	}
	j = 0
	if i == j {
		o = j
		goto c
	}
	k = s
	l = t
	u = i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v == w {
		goto l
	}
	o = v - w
c:
	if o == 0 {
		d = c
		goto a
	}
	goto i
l:
	n = 1
	x = u - n
	if x != 0 {
		k = k + n
		l = l + n
		u = x
		goto k
	}
	o = j
	goto c
j:
	d = 0
	goto a
}
func Fn17270(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, q, r, s, t, u, e, v, f, g int32
	var w, x, y, h, z, i, A, d int32
	_ = l
	j = m.G0
	c = j - 32
	m.G0 = c
	if l0 != 0 {
		goto f
	}
g:
	d = l0*24 + 58581232
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
c:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 3
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = c
	m.StepsLeft = a - 1
	l = Fn16980(m, 64)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn17186(m, 75673672, 9932)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, _consts[112]))
	if q == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, _consts[113]))
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s == 1 {
		goto h
	}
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
	Fn16183(m, 9104394, 0, 8643005)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16184(m, 8, 786703, e, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
	goto b
f:
	if 1486 < uint32(l0) {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0*24)+uint32(_consts[114])))
	if k == 0 {
		goto c
	}
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	f = *(*int32)(unsafe.Add(b, _consts[115]))
	if f == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	g = Fn16783(m, f, c+24)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		x = *(*int32)(unsafe.Add(b, uint32(g)+4))
		d = x
		goto b
	}
e:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, h, 8643005)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16184(m, 8, 101, i, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = h
	goto b
	goto e
}
func Fn17312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var t, u, g, v, c, e, w, i, f, j, k, x, l, y, n, h int32
	var o, p, q, z, r, A, s, d, B int32
	if base.B2i32(l3 == 0)|base.B2i32(uint32(l1) < 4) != 0 {
		c = l1
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0+2))))
	if t^48111|(u^191) != 0 {
		c = l1
		goto b
	}
	g = l1 - 3
	if g != 0 {
		goto c
	}
d:
	v = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+g))) = uint8(v)
	c = g
b:
	if l2&2 != 0 {
		goto e
	}
	if l2&4 != 0 {
		goto f
	}
	h = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = l0 + h
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	switch p - 10 {
	case 0, 3:
		d = h
		goto a
	default:
	}
	q = base.I32_extend8_s(p)
	if uint32(q) <= 127 {
		goto h
	}
	r = 0
i:
	if r != 0 {
		goto j
	}
k:
	s = h + 1
	if c != s {
		h = s
		goto g
	}
l:
	d = c
a:
	B = 10
	*(*uint16)(unsafe.Add(b, uint32(l0+d))) = uint16(B)
	m.StepsLeft = a
	return d + 1
c:
	base.MemoryCopy(m, l0, l0+3, g)
	goto d
e:
	e = c
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*int8)(unsafe.Add(b, uint32(l0+e))))
	if 32 < w {
		goto n
	}
	if 0 < e {
		e = e - 1
		goto m
	}
	i = -1
o:
	d = i + 1
	goto a
n:
	i = e
	goto o
f:
	f = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = l0 + f
	k = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	if uint32(k) <= 127 {
		goto q
	}
	l = 0
r:
	if l == 0 {
		d = f
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	switch y - 10 {
	case 0, 3:
		d = f
		goto a
	default:
	}
	n = f + 1
	if c != n {
		f = n
		goto p
	}
	goto l
q:
	x = int32(*(*uint16)(unsafe.Add(b, uint32(k<<1)+uint32(_consts[116]))))
	l = base.B2i32(1024&x != 0)
	goto r
h:
	z = int32(*(*uint16)(unsafe.Add(b, uint32(q<<1)+uint32(_consts[116]))))
	r = base.B2i32(64&z != 0)
	goto i
j:
	A = 32
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(A)
	goto k
}
func Fn17379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, d, q, e, f, r, s, g, t, u, v, w, x, y, z, A int32
	var B, C, h, i, j, D, c, E, k, F, l, G, n, H, I, o int32
	var J int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	d = Fn17280(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	switch l1 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, k, 8628469)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16184(m, 33, 110, l, l)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = k
f:
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8628469)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16184(m, 33, 104, o, o)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	if d == 22 {
		goto g
	}
	goto b
d:
	if d != 22 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8628469)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16184(m, 33, 122, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l2
	if l2 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(b, uint32(f)+16))
	m.StepsLeft = a - 1
	v = Fn17280(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 21 {
		n = l2
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(b, uint32(x)+20))
	z = *(*int32)(unsafe.Add(b, uint32(y)+20))
	m.StepsLeft = a - 1
	Fn15080(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(b, uint32(B)+20))
	*(*int32)(unsafe.Add(b, uint32(C)+20)) = 0
	m.StepsLeft = a
	return l2
h:
	f = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if f != 0 {
		goto j
	}
	goto i
k:
	m.StepsLeft = a
	return 0
g:
	h = 1
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if i == 0 {
		c = h
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if j == 0 {
		c = h
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(j)+20))
	c = base.B2i32(D == 0)
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = c
	m.StepsLeft = a
	return c
}
func Fn17521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, c, e, f, v, w, x, y, z, A, j, l, n, B, C int32
	var D, E, F, G, d, H, o, p, q, I, r, J, K, s, k, L int32
	var N, O, h, i, P, Q, t int32
	var R, S int64
	g = 0
	u = m.G0
	c = u - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	f = Fn17051(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
	t = g
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return t
a:
	m.StepsLeft = b
	return 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if x == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	y = Fn17538(m, e, f, 0, 1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if A != 0 {
		goto h
	}
	j = 2
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if l != 0 {
		goto j
	}
	s = j
k:
	m.StepsLeft = b - 1
	k = Fn17061(m, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	N = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l1, s, k)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = k
	i = N
d:
	m.StepsLeft = b - 1
	Fn17107(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17052(m, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = i
	goto f
c:
	h = 0
	i = g
	goto d
g:
	h = 0
	i = g
	goto d
h:
	j = 3
	goto i
j:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	m.StepsLeft = b - 1
	B = Fn17543(m, l, c+44, c+40, c+36, c+32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+44))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	d = c + 12
	if d == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	R = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	S = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(d))) = S
	o = 1
m:
	if o == 0 {
		goto b
	}
	if d == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	p = 1
o:
	if p == 0 {
		goto b
	}
	if d == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	q = 1
q:
	if q == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	r = 1
s:
	if r == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn17539(m, d, f, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto t
	}
b:
	h = 0
	i = g
	goto d
t:
	s = j | 128
	goto k
l:
	o = 0
	goto m
n:
	p = 0
	goto o
p:
	q = 0
	goto q
r:
	r = 0
	goto s
}
func Fn17641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, w, c, x, l, y, z, n, A, o, B, p, C, D, E, q int32
	var i, r, e, d, F, G, H, I, s, J, t, K, u, v, L, f int32
	var g, h, N, j int32
	k = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	x = *(*int32)(unsafe.Add(b, uint32(l5)+12))
	l = *(*int32)(unsafe.Add(b, uint32(x)+44))
	if l != 0 {
		goto d
	}
	if l0 == 114 {
		goto e
	}
	m.StepsLeft = a - 1
	D = Fn17642(m, c+8, c+12, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if D == 0 {
		goto f
	}
	r = i
	e = i
	d = q
g:
	F = *(*int32)(unsafe.Add(b, uint32(l5)+20))
	m.StepsLeft = a - 1
	G = Fn15308(m, F)
	b = m.M
	a = m.StepsLeft
	H = base.I32_div_s(G+7, int32(8))
	if uint32(H) < uint32(d+11) {
		goto h
	}
	u = 1
	m.StepsLeft = a - 1
	v = Fn17555(m, d, r, l3, l5, u)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if v <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = v
	f = u
	g = e
	h = d
b:
	m.StepsLeft = a - 1
	Fn17012(m, g, h, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = f
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
d:
	m.StepsLeft = a - 1
	y = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		j = base.B2i32(0 < y)
		goto c
	}
a:
	m.StepsLeft = a
	return 0
f:
	f = 0
	g = i
	h = q
	goto b
e:
	n = 36
	if l2 == n {
		r = l1
		e = 0
		d = n
		goto g
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, o, 8608065)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 131, p, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = o
	goto c
h:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, s, 8608065)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn16184(m, 4, 112, t, t)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = s
	g = e
	h = d
	goto b
i:
	f = 0
	g = e
	h = d
	goto b
}
func Fn17722(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var l, b, g, n, h, o, e, p, i, d, q, r, s, f, j, t int32
	var u, v, w, x, k, y, z, A, B, C, D int32
	_, _ = q, y
	l = m.G0
	b = l - 4160
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[120]))) = 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn16174(m, 0, b+4152, b+4140, b+4144, b+4148, b+4136)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
d:
	m.G0 = b + 4160
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	h = 0
	base.MemoryFill(m, b+32, h, int32(4096))
	o = int32(*(*uint8)(unsafe.Add(c, uint32(b)+uint32(_consts[121]))))
	if o&2 == h {
		goto e
	}
f:
	m.StepsLeft = a - 1
	e = Fn17029(m, b+4156, 4, 0)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
	i = 8931951
h:
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = i
	d = b + 32
	m.StepsLeft = a - 1
	q = Fn15256(m, d, 4096, 8948515, b+16)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[122])))
	m.StepsLeft = a - 1
	f = Fn26286(m, d)
	c = m.M
	a = m.StepsLeft
	j = d + f
	m.StepsLeft = a - 1
	Fn16177(m, g, s, j, 4096-f)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn26286(m, j)
	c = m.M
	a = m.StepsLeft
	v = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(c, uint32(b))) = v
	w = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = w
	x = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = x
	k = f + u
	m.StepsLeft = a - 1
	y = Fn15256(m, d+k, 4096-k, 9071075, b)
	c = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17010(m, e, 9104394, 0)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn26286(m, d)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	C = m.T0[l0].(func(*base.Module, int32, int32, int32) int32)(m, d, B, l1)
	c = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < C {
		goto b
	}
	goto d
e:
	*(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[125]))) = 9104394
	goto f
g:
	i = e
	goto h
}
func Fn17752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, w, x, y, l, z, c, A, B, C, D, n, o, i, d, j int32
	var E, F, G, e, p, H, I, J, k, q, K, L, N, f, r, O int32
	var s, P, t, Q, u, R, g, S, T, U, v, V int32
	_ = B
	m.StepsLeft = a - 1
	h = Fn15258(m, l1, 8566433)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn17300(m, h, 9104394, l2, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn15221(m, h)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8414864)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn16184(m, 11, 524297, v, v)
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
d:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8414864)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16184(m, 11, 524320, l, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	if c == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)))
	n = D
g:
	if 0 < n {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, t, 8414864)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn16184(m, 11, 136, u, u)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = t
b:
	m.StepsLeft = a - 1
	Fn17716(m, c, 1512)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a
	return g
f:
	n = -1
	goto g
h:
	o = 0
	i = o
	d = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 0
	if base.B2i32(c == j)|base.B2i32(d < j) != 0 {
		e = j
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)))
	if E <= d {
		e = 0
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+4))
	G = *(*int32)(unsafe.Add(b, uint32(F+d<<2)))
	e = G
c:
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	if p != 0 {
		goto k
	}
	k = i
l:
	q = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if q != 0 {
		goto m
	}
	f = k
n:
	r = d + 1
	if c == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)))
	s = O
p:
	if r < s {
		i = f
		d = r
		goto j
	}
	if f != 0 {
		g = f
		goto b
	}
	goto i
k:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	I = Fn18073(m, H, p)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		k = i + 1
		goto l
	}
	g = 0
	goto b
m:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	L = Fn18075(m, K, q)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		f = k + 1
		goto n
	}
	g = 0
	goto b
o:
	s = -1
	goto p
}
func Fn17788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, w, d, x, q, i, c, j, y, z, A, h, B, e, C, D int32
	var E, r, F, k, G, H, I, f, s, J, K, L, N, O, t, l int32
	var P, Q, R, S, T, U, u, V, v, W, X, n, o, Y, g int32
	_ = R
	p = 0
	w = m.G0
	d = w - 96
	m.G0 = d
	if l1 == p {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = x
g:
	if 0 < q {
		goto h
	}
	if l2 != 0 {
		g = l2
		goto b
	}
	m.StepsLeft = a - 1
	W = Fn17705(m, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = W
b:
	m.G0 = d + 96
	m.StepsLeft = a
	return g
c:
	o = 0
	if l2|base.B2i32(n == o) != 0 {
		g = o
		goto b
	}
	m.StepsLeft = a - 1
	Fn17716(m, n, 9108)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = o
	goto b
f:
	q = -1
	goto g
h:
	i = l2
	c = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 0
	if base.B2i32(l1 == j)|base.B2i32(c < j) != 0 {
		h = j
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if y <= c {
		h = 0
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(b, uint32(z+c<<2)))
	h = A
d:
	B = *(*int32)(unsafe.Add(b, uint32(h)+4))
	m.StepsLeft = a - 1
	e = Fn17967(m, B, i)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	k = 0
	if base.B2i32(e == k)|base.B2i32(c < k) != 0 {
		f = k
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)))
	if G <= c {
		f = 0
		goto e
	}
	H = *(*int32)(unsafe.Add(b, uint32(e)+4))
	I = *(*int32)(unsafe.Add(b, uint32(H+c<<2)))
	f = I
e:
	s = d + 16
	J = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn15037(m, s, 80, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn26286(m, s)
	b = m.M
	a = m.StepsLeft
	N = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	O = Fn26286(m, N)
	b = m.M
	a = m.StepsLeft
	t = L + O + 4
	m.StepsLeft = a - 1
	l = Fn17006(m, t, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(b, uint32(f)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(b, uint32(d))) = d + 16
	m.StepsLeft = a - 1
	R = Fn15256(m, l, t, 8533111, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	Fn17010(m, T, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = l
	u = c + 1
	if l1 == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(b, uint32(l1)))
	v = V
m:
	if u < v {
		i = e
		c = u
		goto i
	}
	g = e
	goto b
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8863788)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16184(m, 34, 524301, r, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = i
	goto c
k:
	n = e
	goto c
l:
	v = -1
	goto m
}
func Fn17810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, i, g, t, u, v, d, j, w, k, x, y, z, A int32
	var B, C, D, E, l, f, F, G, h, H, I, J, e, n, K, o int32
	var L, N, O, P, Q, R, S, p, T, q int32
	_, _, _, _, _ = z, C, F, O, R
	r = m.G0
	c = r - 32
	m.G0 = c
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = s
f:
	if i <= 0 {
		goto b
	}
	g = 0
	if base.B2i32(l1 == g)|0 != 0 {
		d = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= g {
		d = 0
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u+0)))
	d = v
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k != 0 {
		goto i
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y != 0 {
		goto k
	}
l:
	if l1 == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = E
n:
	if l < 2 {
		goto b
	}
	f = 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	F = Fn15235(m, l2, 9104343)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	if base.B2i32(l1 == h)|base.B2i32(f < h) != 0 {
		e = h
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H <= f {
		e = 0
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I+f<<2)))
	e = J
d:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 0 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o != 0 {
		goto r
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if N != 0 {
		goto t
	}
u:
	p = f + 1
	if l1 == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = T
w:
	if p < q {
		f = p
		goto o
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return 1
e:
	i = -1
	goto f
g:
	m.StepsLeft = b - 1
	Fn17811(m, l2, j, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn17812(m, l2, 8493538, k, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9104394
	m.StepsLeft = b - 1
	z = Fn15250(m, l2, 9095101, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	C = Fn18028(m, l2, B, l3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto l
m:
	l = -1
	goto n
p:
	m.StepsLeft = b - 1
	Fn17811(m, l2, n, l3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn17812(m, l2, 8493538, o, l3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9104394
	m.StepsLeft = b - 1
	O = Fn15250(m, l2, 9095101, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	R = Fn18028(m, l2, Q, l3)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto u
v:
	q = -1
	goto w
}
func Fn17935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var I, f, c, J, K, y, e, k, L, N, O, d, g, l, z, n int32
	var o, p, h, A, q, r, P, Q, s, B, t, u, v, i, C, w int32
	var x, R, S, D, T, E, U, V, W, X, F, Y, Z, G, aa, H int32
	var ab, ac, ad, ae, af, ag, j int32
	I = m.G0
	f = I - 16
	m.G0 = f
	m.StepsLeft = a - 1
	c = Fn15127(m, 58633744)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, G, 8862769)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn16184(m, 34, 524301, H, H)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = G
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	Fn15122(m, c, 58633744)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	j = 0
	goto c
h:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8862769)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(f))) = ae
	m.StepsLeft = a - 1
	Fn16184(m, 34, 106, 8534201, f)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
g:
	if l2 == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(b, uint32(l2)))
	y = K
j:
	if 0 < y {
		goto k
	}
l:
	U = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if U != 0 {
		j = c
		goto c
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)))
	if V != 0 {
		j = c
		goto c
	}
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8862769)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn16184(m, 34, 151, F, F)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	y = -1
	goto j
k:
	e = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = 0
	if base.B2i32(l2 == k)|base.B2i32(e < k) != 0 {
		d = k
		goto d
	}
	L = *(*int32)(unsafe.Add(b, uint32(l2)))
	if L <= e {
		d = 0
		goto d
	}
	N = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	O = *(*int32)(unsafe.Add(b, uint32(N+e<<2)))
	d = O
d:
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	z = int32(*(*uint8)(unsafe.Add(b, _consts[126])))
	if base.B2i32(l == 0)|base.B2i32(l != z) != 0 {
		q = l
		r = z
		goto e
	}
	n = g + 1
	o = 8408160
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if h == 0 {
		q = h
		r = p
		goto e
	}
	A = 1
	if h == p {
		n = n + A
		o = o + A
		goto n
	}
	q = h
	r = p
e:
	if q-r == 0 {
		goto o
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	B = int32(*(*uint8)(unsafe.Add(b, _consts[127])))
	if base.B2i32(s == 0)|base.B2i32(s != B) != 0 {
		w = s
		x = B
		goto f
	}
	t = g + 1
	u = 8664193
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if i == 0 {
		w = i
		x = v
		goto f
	}
	C = 1
	if i == v {
		t = t + C
		u = u + C
		goto p
	}
	w = i
	x = v
f:
	if w-x != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	R = Fn18014(m, d, c+4)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
q:
	D = e + 1
	if l2 == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(b, uint32(l2)))
	E = T
s:
	if D < E {
		e = D
		goto m
	}
	goto l
o:
	m.StepsLeft = a - 1
	P = Fn18014(m, d, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto q
	}
	goto b
r:
	E = -1
	goto s
}
func Fn17969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, F, p, q, G, H, r, I, J, K, d, s, c, L, N, O int32
	var P, Q, t, g, R, u, h, S, T, U, e, V, i, v, W, X int32
	var Y, w, Z, aa, j, x, ab, y, z, ac, A, B, C, f, ad, ae int32
	var af, k, l, n, ag, ah, D, ai, aj, ak, E int32
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8633312)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16184(m, 34, 125, r, r)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return E
d:
	s = -1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	c = Fn18146(m, d, 48, s)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c < 0 {
		goto i
	}
	if d == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	O = Fn17717(m, N)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(c < 0)|base.B2i32(O <= c) != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Q = Fn17718(m, P, c)
	b = m.M
	a = m.StepsLeft
	t = Q
l:
	g = t
m:
	if g == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(b, uint32(g)+4))
	u = R
o:
	m.StepsLeft = a - 1
	h = Fn15078(m, u)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if l2 != 0 {
		goto p
	}
	A = c
q:
	B = 0
	C = 524301
	if h == B {
		goto r
	}
	m.StepsLeft = a - 1
	f = Fn15127(m, 58625448)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if f == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 1
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = h
	m.StepsLeft = a - 1
	ae = Fn17713(m, l1, f)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		s = A
		goto h
	}
	k = f
	l = 0
	n = 524303
e:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8633312)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn16184(m, 34, n, D, D)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17784(m, k)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15080(m, l)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = B
	goto c
t:
	K = *(*int32)(unsafe.Add(b, uint32(q)+16))
	d = K
	goto d
u:
	J = *(*int32)(unsafe.Add(b, uint32(p)+40))
	d = J
	goto d
f:
	o = 1
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if F&o != 0 {
		E = o
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if p != 0 {
		goto u
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q != 0 {
		goto t
	}
	goto g
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a
	return 1
j:
	g = 0
	goto m
k:
	t = 0
	goto l
n:
	u = 0
	goto o
p:
	if d == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	U = Fn17717(m, T)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(c < 0)|base.B2i32(U <= c) != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	V = Fn17709(m, e, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn17717(m, e)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 1
	if c == i {
		goto b
	}
	if c != 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(b, uint32(V)+8))
	w = Y
w:
	m.StepsLeft = a - 1
	Z = Fn17718(m, e, c)
	b = m.M
	a = m.StepsLeft
	aa = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	if base.B2i32(aa <= w)|base.B2i32(i <= c) != 0 {
		goto b
	}
	j = c
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	x = Fn17718(m, e, j)
	b = m.M
	a = m.StepsLeft
	ab = *(*int32)(unsafe.Add(b, uint32(x)+8))
	y = 1
	*(*int32)(unsafe.Add(b, uint32(x)+8)) = ab - y
	z = j + y
	if i != z {
		j = z
		goto x
	}
b:
	m.StepsLeft = a - 1
	Fn18172(m, g)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = c - 1
	goto q
v:
	v = 1
	m.StepsLeft = a - 1
	W = Fn17718(m, e, c-v)
	b = m.M
	a = m.StepsLeft
	X = *(*int32)(unsafe.Add(b, uint32(W)+8))
	w = X + v
	goto w
r:
	k = 0
	l = h
	n = C
	goto e
s:
	k = 0
	l = h
	n = C
	goto e
}
func Fn18922(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, e, n, f, g, o, h, p, q, i, r, s, t, u int32
	var v, j, w, x, y, k, z int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if c != 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	m.StepsLeft = b - 1
	Fn17010(m, r, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = 0
	m.StepsLeft = b - 1
	Fn17013(m, l0+112, 32)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	m.StepsLeft = b - 1
	Fn17010(m, u, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if j != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if k != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	m.StepsLeft = b
	return
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	d = l << 10
	if d != 0 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if e == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	f = n << 10
	if f == 0 {
		goto c
	}
	base.MemoryFill(m, e, int32(0), f)
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if g == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	h = o << 10
	if h == 0 {
		goto d
	}
	base.MemoryFill(m, g, int32(0), h)
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	Fn17010(m, p, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = i
	goto f
j:
	base.MemoryFill(m, c, int32(0), d)
	goto k
a:
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+48))
	m.StepsLeft = b - 1
	Fn17012(m, j, x, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	Fn17012(m, k, 32, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, p, q, r, s, t, u, v, w, x, y, z, h, A int32
	var B, C, D, E, F, G, H, c, i, j, k, d, I, J, K, L int32
	var e, f, N, O, P, Q, R, S, T, U, g int32
	if l1 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	o = Fn17044(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	q = Fn19619(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	if l13 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn19615(m, l0, 3, l13, l14)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	goto b
h:
	m.StepsLeft = a - 1
	l = Fn17042(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	if l11 == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	u = Fn19615(m, l0, 2, l11, l12)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
i:
	if l15 == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	w = Fn19616(m, l0, 2, l15)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
j:
	if l9 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	y = Fn19615(m, l0, 1, l9, l10)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
k:
	if l7 != 0 {
		goto l
	}
m:
	if l5 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	C = Fn19614(m, l0, -1, l5, l6)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto f
	}
	goto b
c:
	m.StepsLeft = a
	return g
l:
	h = 0
	m.StepsLeft = a - 1
	A = Fn19615(m, l0, h, l7, l8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		g = h
		goto c
	}
	goto m
f:
	m.StepsLeft = a - 1
	E = Fn19619(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	G = Fn19616(m, l0, -1, 1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	if l16 == 0 {
		goto n
	}
	c = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == c {
		goto o
	}
	d = i
p:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if I&1 != 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = d + L
g:
	f = e
r:
	*(*int32)(unsafe.Add(b, uint32(l16))) = f
	if f == 0 {
		goto b
	}
n:
	m.StepsLeft = a - 1
	N = Fn19614(m, l0, -1, l3, l4)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	P = Fn19620(m, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	R = Fn19620(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		g = 0
		goto c
	}
	m.StepsLeft = a - 1
	T = Fn17045(m, l0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = base.B2i32(T != 0)
	goto c
o:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 0 {
		e = c
		goto g
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if k == 0 {
		e = c
		goto g
	}
	d = k
	goto p
q:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = d + J - K
	goto r
}
func Fn19728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var P, d, q, f, r, Q, s, t, g, u, R, v, S, T, w, h int32
	var x, U, y, z, i, A, B, V, W, X, Y, Z, j, aa, ab, C int32
	var k, D, ac, E, F, l, ad, ae, af, ag, G, n, H, ah, I, J int32
	var o, ai, aj, e, ak, al, p, K, L, am, an, N, ao, ap, O, aq int32
	var ar, c int32
	P = m.G0
	d = P - 16
	m.G0 = d
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto c
	}
	f = l1
	r = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Q = Fn26279(m, 8480441, r)
	b = m.M
	a = m.StepsLeft
	if Q == 0 {
		goto n
	}
	s = f + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		f = s
		r = t
		goto m
	}
c:
	g = 0
o:
	if g == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if u == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	R = Fn15308(m, u)
	b = m.M
	a = m.StepsLeft
	v = R
q:
	m.StepsLeft = a - 1
	S = Fn17071(m, g, v)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	c = 0
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		goto e
	}
	h = l1
	x = w
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	U = Fn26279(m, 8480341, x)
	b = m.M
	a = m.StepsLeft
	if U == 0 {
		goto s
	}
	y = h + 20
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 0 {
		h = y
		x = z
		goto r
	}
e:
	i = 0
t:
	if i == 0 {
		goto f
	}
	A = -1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B == 0 {
		j = A
		goto g
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if V == 0 {
		j = A
		goto g
	}
	m.StepsLeft = a - 1
	W = Fn15308(m, B)
	b = m.M
	a = m.StepsLeft
	X = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Y = Fn15308(m, X)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Z = Fn15336(m, W, Y)
	b = m.M
	a = m.StepsLeft
	j = Z
g:
	m.StepsLeft = a - 1
	aa = Fn17071(m, i, j)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto f
	}
	c = 0
	goto b
n:
	g = f
	goto o
p:
	v = -1
	goto q
a:
	m.StepsLeft = a
	return 0
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	if C == 0 {
		goto h
	}
	k = l1
	D = C
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ac = Fn26279(m, 8674191, D)
	b = m.M
	a = m.StepsLeft
	if ac == 0 {
		goto v
	}
	E = k + 20
	F = *(*int32)(unsafe.Add(b, uint32(E)))
	if F != 0 {
		k = E
		D = F
		goto u
	}
h:
	l = 0
w:
	if l == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	ad = Fn15759(m, l0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn17071(m, l, ad)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto i
	}
	c = 0
	goto b
s:
	i = h
	goto t
i:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	if G == 0 {
		goto j
	}
	n = l1
	H = G
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ah = Fn26279(m, 8432180, H)
	b = m.M
	a = m.StepsLeft
	if ah == 0 {
		goto y
	}
	I = n + 20
	J = *(*int32)(unsafe.Add(b, uint32(I)))
	if J != 0 {
		n = I
		H = J
		goto x
	}
j:
	o = 0
z:
	if o == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	ai = Fn17090(m, o, 8961025)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto k
	}
	c = 0
	goto b
v:
	l = k
	goto w
k:
	e = 0
	m.StepsLeft = a - 1
	ak = Fn16760(m, l0+8, 0, l1)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		c = e
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = p
	if l0 == p {
		c = e
		goto b
	}
	K = d + 8
	L = d + 12
	if K != 0 {
		goto A
	}
B:
	if L != 0 {
		goto C
	}
D:
	N = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if N != 0 {
		goto E
	}
F:
	O = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if O != 0 {
		goto G
	}
l:
	c = 1
	goto b
y:
	o = n
	goto z
A:
	am = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	*(*int32)(unsafe.Add(b, uint32(K))) = am
	goto B
C:
	an = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	*(*int32)(unsafe.Add(b, uint32(L))) = an
	goto D
E:
	m.StepsLeft = a - 1
	ao = Fn17065(m, 0, l1, 8419352, N)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		c = e
		goto b
	}
	goto F
G:
	m.StepsLeft = a - 1
	aq = Fn17065(m, 0, l1, 8825591, O)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		c = e
		goto b
	}
	goto l
	goto l
}
func Fn19759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, I, e, l, f, J, K, c, L, N, y, O, z, P, h, Q int32
	var R, n, S, T, A, o, p, U, V, W, X, g, Y, Z, aa, ab int32
	var ac, B, ad, C, q, ae, i, r, j, s, D, t, E, af, ag, u int32
	var v, F, w, ah, ai, x, aj, ak, G, H, al, k int32
	d = 0
	I = m.G0
	e = I - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	if base.B2i32(l1&4 == d)|base.B2i32(l0 == d) != 0 {
		k = d
		goto c
	}
	l = l1 & 3
	if l == 1 {
		k = d
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn17051(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f == 0 {
		k = d
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	c = Fn15284(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		g = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn15289(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	z = Fn15815(m, O, f, y, c, e+8)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = 0
	if base.B2i32(l == h)|base.B2i32(z == h) == h {
		goto g
	}
	n = base.B2i32(l == y) & base.B2i32(z != h)
h:
	if l1&128 != 0 {
		goto i
	}
	A = n
j:
	o = 0
	if A == o {
		g = o
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn17061(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if p == 0 {
		g = o
		goto b
	}
	m.StepsLeft = b - 1
	V = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, p, l3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17107(m, p)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = V
b:
	m.StepsLeft = b - 1
	Fn17052(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn17010(m, Z, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn17010(m, ab, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
d:
	m.StepsLeft = b - 1
	Fn15288(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = g
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Q = Fn19760(m, l0, f, 0, l1&1, e+12)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = Q
	goto h
i:
	if n == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	S = Fn19761(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = base.B2i32(S != 0)
	goto j
l:
	g = 0
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if B != 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	C = ad - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	if uint32(q) <= uint32(i) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = q - i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r - j
	s = 1
	D = (r - s) & 15
	if j&s == 0 {
		u = j
		v = D
		goto f
	}
	t = 1
	E = j - t
	if r&15 != t {
		u = E
		v = D - t
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	u = E
	v = 15
f:
	if q == i+s {
		goto e
	}
	F = u
	w = v
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto o
	}
	x = w - 1
p:
	if x != 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	G = 15
r:
	H = F - 2
	if H != 0 {
		F = H
		w = G
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B - 1
	goto d
o:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	x = 15
	goto p
q:
	G = x - 1
	goto r
}
func Fn19890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, A, c, f, B, k, g, l, C, n, o, h, D, E, p, F int32
	var G, H, I, q, i, r, J, s, t, j, u, K, L, v, N, O int32
	var w, P, Q, R, S, T, x, U, y, V, W, z, X, Y, d int32
	e = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	f = 1
	if l1 == e {
		d = f
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	if B == 0 {
		d = f
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	g = l1
	l = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = Fn26279(m, 8404269, l)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto f
	}
	n = g + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		g = n
		l = o
		goto e
	}
c:
	h = 0
g:
	if h == 0 {
		d = f
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if D != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	H = Fn17105(m, h, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto i
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto d
	}
	i = l1
	r = q
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	J = Fn26279(m, 8514638, r)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto k
	}
	s = i + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		i = s
		r = t
		goto j
	}
d:
	j = 0
l:
	if j != 0 {
		goto m
	}
n:
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	P = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(b, uint32(P)+8))
	R = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(b, uint32(R)+12))
	if w != Q+S {
		goto o
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+12))
	z = 0
	m.StepsLeft = a - 1
	X = Fn19891(m, l0, W, w, z, z)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
f:
	h = g
	goto g
h:
	m.StepsLeft = a - 1
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, p, 8499519)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 57, 178, 8780706, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		d = p
		goto b
	}
a:
	m.StepsLeft = a
	return 0
i:
	d = 0
	goto b
k:
	j = i
	goto l
m:
	u = 0
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17010(m, K, 9104394, u)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = v
	m.StepsLeft = a - 1
	N = Fn17087(m, j, l0+4, v)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		d = u
		goto b
	}
	goto n
o:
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
	Fn16183(m, 9104394, x, 8499519)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 158, y, y)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = x
	goto b
}
func Fn20105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, p, F, k, q, l, r, G, s, t, d, H, I, J, K int32
	var e, u, n, v, L, w, x, f, N, O, P, Q, y, z, R, S int32
	var T, A, U, V, W, X, Y, Z, aa, o, B, ab, ac, g, ad, C int32
	var D, E, h, ae, af, i int32
	_, _, _, _ = H, N, S, Y
	j = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if p == j {
		goto g
	}
	F = *(*int32)(unsafe.Add(b, uint32(p)+4))
	k = F
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto d
	}
	l = l1
	r = q
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn26279(m, 8514638, r)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto j
	}
	s = l + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		l = s
		r = t
		goto i
	}
d:
	d = 0
k:
	m.StepsLeft = a - 1
	H = Fn16186(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d == 0 {
		e = j
		goto e
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if J != 4 {
		e = j
		goto e
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+8))
	e = K
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto f
	}
	n = l1
	v = u
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	L = Fn26279(m, 8432509, v)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto m
	}
	w = n + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		n = w
		v = x
		goto l
	}
f:
	f = 0
n:
	if f == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if P == 4 {
		goto p
	}
q:
	m.StepsLeft = a - 1
	S = Fn16187(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn16235(m, A)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn18260(m, c, l1, k)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	i = A
c:
	m.StepsLeft = a
	return i
g:
	k = 0
	goto h
j:
	d = l
	goto k
a:
	m.StepsLeft = a
	return 0
b:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	if o != 0 {
		goto r
	}
s:
	m.StepsLeft = a - 1
	ae = Fn20076(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = ae
	goto c
m:
	f = n
	goto n
o:
	m.StepsLeft = a - 1
	N = Fn16189(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = a - 1
	Fn16235(m, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn16189(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18261(m, c, z)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
p:
	Q = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if e != 0 {
		goto u
	}
	y = 8452569
v:
	m.StepsLeft = a - 1
	z = Fn16257(m, k, Q, y)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if z != 0 {
		goto t
	}
	goto q
u:
	y = e
	goto v
r:
	B = 0
	m.StepsLeft = a - 1
	ab = Fn20077(m, o)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		i = B
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn16403(m, o)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if g <= 0 {
		i = B
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	if 32 < uint32(g) {
		goto w
	}
	C = 55
x:
	*(*int32)(unsafe.Add(b, uint32(l0)+132)) = C
	D = 256
	E = g << 3 & -64
	if uint32(D) <= uint32(E) {
		goto y
	}
	h = E
z:
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = h
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = int32(uint32(h) >> 4)
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = int32(uint32(h) >> 3)
	goto s
w:
	C = 111
	goto x
y:
	h = D
	goto z
}
func Fn20489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, A, c, B, o, h, p, C, q, r, f, i, D, E, F, G int32
	var H, I, J, K, s, j, t, L, u, v, k, N, O, P, Q, w int32
	var l, x, R, y, z, n, g, S, T, U, V, W, X, Y, d int32
	e = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	if l0 == e {
		d = e
		goto a
	}
	if l1 == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	if B == 0 {
		goto c
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto d
	}
	h = l1
	p = o
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = Fn26279(m, 8766578, p)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto h
	}
	q = h + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		h = q
		p = r
		goto g
	}
d:
	f = 0
i:
	if f != 0 {
		goto j
	}
k:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto e
	}
	j = l1
	t = s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	L = Fn26279(m, 8674200, t)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto m
	}
	u = j + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		j = u
		t = v
		goto l
	}
e:
	k = 0
n:
	if k != 0 {
		goto o
	}
p:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		goto f
	}
	l = l1
	x = w
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn26279(m, 8432509, x)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto r
	}
	y = l + 20
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 0 {
		l = y
		x = z
		goto q
	}
f:
	n = 0
s:
	if n == 0 {
		goto c
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	m.StepsLeft = a - 1
	S = Fn17087(m, n, c+8, g)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		d = g
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	V = Fn20493(m, l0, U)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn17010(m, X, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if V == 0 {
		d = g
		goto a
	}
c:
	d = 1
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
h:
	f = h
	goto i
j:
	i = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = i
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if D&1 == i {
		d = e
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if E != 0 {
		goto t
	}
u:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	m.StepsLeft = a - 1
	Fn17010(m, H, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+336)) = J
	K = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+340)) = K
	goto k
t:
	m.StepsLeft = a - 1
	F = Fn17089(m, f, c+12, 0, c+8)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		d = e
		goto a
	}
	goto u
b:
	m.StepsLeft = a
	return 0
m:
	k = j
	goto n
o:
	m.StepsLeft = a - 1
	N = Fn17074(m, k, c+12)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	if P != Q {
		d = 0
		goto a
	}
	goto p
v:
	d = 0
	goto a
r:
	n = l
	goto s
}
func Fn20674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, D, l, E, F, n, g, o, G, p, q, e, H, I, J int32
	var r, K, s, L, N, O, P, t, h, u, Q, v, w, f, R, S int32
	var T, x, U, y, V, W, X, Y, z, i, A, Z, B, C, j, aa int32
	var ab, d int32
	c = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == c {
		goto i
	}
	D = *(*int32)(unsafe.Add(b, uint32(k)+4))
	l = D
j:
	m.StepsLeft = a - 1
	E = Fn18260(m, l0+4, l1, l)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		d = c
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		goto e
	}
	g = l1
	o = n
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn26279(m, 8484089, o)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto l
	}
	p = g + 20
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	if q != 0 {
		g = p
		o = q
		goto k
	}
e:
	e = 0
m:
	if e == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn17012(m, H, I, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = 0
	r = l0 + 16
	K = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if K == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if N == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	O = Fn17089(m, e, r, 0, l0+20)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		d = c
		goto b
	}
c:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == 0 {
		goto f
	}
	h = l1
	u = t
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Q = Fn26279(m, 8453104, u)
	b = m.M
	a = m.StepsLeft
	if Q == 0 {
		goto p
	}
	v = h + 20
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w != 0 {
		h = v
		u = w
		goto o
	}
f:
	f = 0
q:
	if f == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn17012(m, R, S, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = 0
	x = l0 + 24
	U = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if U == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if W == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	X = Fn17089(m, f, x, 0, l0+28)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		d = c
		goto b
	}
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto g
	}
	i = l1
	A = z
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Z = Fn26279(m, 8551095, A)
	b = m.M
	a = m.StepsLeft
	if Z == 0 {
		goto t
	}
	B = i + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		i = B
		A = C
		goto s
	}
g:
	j = 0
u:
	if j != 0 {
		goto v
	}
h:
	d = 1
b:
	m.StepsLeft = a
	return d
i:
	l = 0
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	e = g
	goto m
n:
	m.StepsLeft = a - 1
	s = Fn17006(m, 1, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(r))) = s
	if s != 0 {
		goto c
	}
	d = c
	goto b
p:
	f = h
	goto q
r:
	m.StepsLeft = a - 1
	y = Fn17006(m, 1, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(x))) = y
	if y != 0 {
		goto d
	}
	d = c
	goto b
t:
	j = i
	goto u
v:
	m.StepsLeft = a - 1
	aa = Fn17081(m, j, l0+32)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		d = c
		goto b
	}
	goto h
	goto h
}
func Fn20691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, Y, c, C, D, Z, aa, ab, E, d, ac, ad, l, f, n, ae int32
	var o, af, F, G, ag, H, g, p, ah, q, ai, I, J, aj, K, h int32
	var r, ak, s, al, L, N, am, O, an, ao, t, i, u, ap, v, aq int32
	var P, Q, ar, R, j, w, as, x, at, S, T, au, U, k, y, av int32
	var z, aw, V, W, ax, X, e int32
	var A int64
	B = 0
	Y = m.G0
	c = Y - 48
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = B
	A = 0
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = A
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = A
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = A
	if l0 == B {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if D == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 6
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 44
	m.StepsLeft = a - 1
	Z = m.T0[D].(func(*base.Module, int32, int32) int32)(m, C, c)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	if Z == 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+16))
	E = base.B2i32(ab != -1)
f:
	if E == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if d == 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ac != 49 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if ad != 0 {
		goto c
	}
	e = 1
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return e
a:
	e = 1
	goto b
d:
	m.StepsLeft = a
	return 0
e:
	E = 0
	goto f
c:
	l = 1
	f = d
	n = 8505090
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	o = Fn16832(m, ae)
	b = m.M
	a = m.StepsLeft
	af = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	F = Fn16832(m, af)
	b = m.M
	a = m.StepsLeft
	if o != F {
		H = F
		goto h
	}
	G = 1
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if ag != 0 {
		f = f + G
		n = n + G
		goto g
	}
	H = o
h:
	if o-H == 0 {
		e = l
		goto b
	}
	g = d
	p = 8679740
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	q = Fn16832(m, ah)
	b = m.M
	a = m.StepsLeft
	ai = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	I = Fn16832(m, ai)
	b = m.M
	a = m.StepsLeft
	if q != I {
		K = I
		goto j
	}
	J = 1
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if aj != 0 {
		g = g + J
		p = p + J
		goto i
	}
	K = q
j:
	if q-K == 0 {
		e = l
		goto b
	}
	h = d
	r = 8605789
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	s = Fn16832(m, ak)
	b = m.M
	a = m.StepsLeft
	al = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	m.StepsLeft = a - 1
	L = Fn16832(m, al)
	b = m.M
	a = m.StepsLeft
	if s != L {
		O = L
		goto l
	}
	N = 1
	am = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if am != 0 {
		h = h + N
		r = r + N
		goto k
	}
	O = s
l:
	if s-O == 0 {
		e = l
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if an != 48 {
		goto m
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if ao == 0 {
		e = 0
		goto b
	}
m:
	t = 0
	i = d
	u = 8574280
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	v = Fn16832(m, ap)
	b = m.M
	a = m.StepsLeft
	aq = int32(*(*int8)(unsafe.Add(b, uint32(u))))
	m.StepsLeft = a - 1
	P = Fn16832(m, aq)
	b = m.M
	a = m.StepsLeft
	if v != P {
		R = P
		goto o
	}
	Q = 1
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ar != 0 {
		i = i + Q
		u = u + Q
		goto n
	}
	R = v
o:
	if v-R == 0 {
		e = t
		goto b
	}
	j = d
	w = 8694138
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	m.StepsLeft = a - 1
	x = Fn16832(m, as)
	b = m.M
	a = m.StepsLeft
	at = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	m.StepsLeft = a - 1
	S = Fn16832(m, at)
	b = m.M
	a = m.StepsLeft
	if x != S {
		U = S
		goto q
	}
	T = 1
	au = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if au != 0 {
		j = j + T
		w = w + T
		goto p
	}
	U = x
q:
	if x-U == 0 {
		e = t
		goto b
	}
	k = d
	y = 8672790
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	z = Fn16832(m, av)
	b = m.M
	a = m.StepsLeft
	aw = int32(*(*int8)(unsafe.Add(b, uint32(y))))
	m.StepsLeft = a - 1
	V = Fn16832(m, aw)
	b = m.M
	a = m.StepsLeft
	if z != V {
		X = V
		goto s
	}
	W = 1
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ax != 0 {
		k = k + W
		y = y + W
		goto r
	}
	X = z
s:
	if z-X == 0 {
		e = t
		goto b
	}
	goto a
	goto a
}
func Fn20756(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var e, f, g, b, h, x, i, j, y, k, z, l, A, n, B, o int32
	var C, p, D, q, E, r, s, t, d, u, F, v, G, w int32
	if l0 == 0 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if e == 0 {
		goto a
	}
	f = e & 3
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 4 <= uint32(e) {
		goto b
	}
	t = g
c:
	d = t
	u = 0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = F + l1
	v = d + 4
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = G + l2
	w = u + 1
	if w&65535 != f {
		d = d + 8
		u = w
		goto d
	}
a:
	m.StepsLeft = c
	return
b:
	b = g
	h = 0
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x + l1
	i = 4
	j = b + i
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = y + l2
	k = b + 8
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z + l1
	l = b + 12
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = A + l2
	n = b + 16
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = B + l1
	o = b + 20
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = C + l2
	p = b + 24
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D + l1
	q = b + 28
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E + l2
	r = b + 32
	s = h + i
	if s&65535 != e&65532 {
		b = r
		h = s
		goto e
	}
	if f == 0 {
		goto a
	}
	t = r
	goto c
}
func Fn21095(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, i, j, k, l, n, o, p, e, f, g, h, q, r, s int32
	var b, t int64
	c = l2
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1 + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1 + 28
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1 + 24
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	if c != 0 {
		e = 69
		f = 68
		g = d
		h = 70
	} else {
		p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
		e = 66
		f = 65
		g = p
		h = 67
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	t = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = t
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+47)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l0)+46)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(g)
	return
}
func Fn21368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, r, j, k, l, d, s, t, u, v, w, x, n, g, e int32
	var y, z, A, B, o, C, D, c, p, E, F, G, H, q, I, J int32
	var h int32
	i = 3
	f = l1 + 2
	if uint32(l2) < uint32(f) {
		h = i
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = r << 8
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	l = j | k
	if uint32(l2) < uint32(f+l<<2) {
		h = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if l == 0 {
		goto c
	}
	n = 1
	g = j + k - n
	e = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	A = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	B = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	m.StepsLeft = b - 1
	o = Fn21331(m, l0, y|z<<8, l3+A, l4+B, l5+n, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	if o == 0 {
		goto f
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = D
	p = o
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(v)
	E = base.I32_extend8_s(t)
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(E)
	F = base.I32_extend8_s(u)
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(F)
	G = base.I32_extend8_s(w)
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(G)
	H = base.I32_extend8_s(x)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(H)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(J)
	h = p
a:
	m.StepsLeft = b
	return h
c:
	c = d
	p = 0
	goto g
e:
	m.StepsLeft = b
	return 0
f:
	if g != 0 {
		g = g - 1
		e = e + 4
		goto d
	}
	goto b
	goto b
}
func Fn21513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, f, j, d, u, v, w, x, y, k, z, l, A, g, n int32
	var h, o, B, C, D, E, i, F, G, H, I, p, q, r, s, e int32
	var J, K, L int64
	t = m.G0
	c = t - 1536
	m.G0 = c
	if l3&16 != 0 {
		goto e
	}
	d = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	k = m.T0[y].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, c+8, l0, d, d, u, v, d, d, 14116)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto b
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(l)
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+78)) = uint8(A)
	J = *(*int64)(unsafe.Add(a, uint32(l0)+404))
	*(*int64)(unsafe.Add(a, uint32(c)+1372)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+412))
	*(*int64)(unsafe.Add(a, uint32(c)+1380)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+544))
	*(*int64)(unsafe.Add(a, uint32(c)+1504)) = base.I64_rotl(L, int64(32))
	if l2 == l {
		goto c
	}
	g = l1
	n = l2
	h = l4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = c + 1528
	m.StepsLeft = b - 1
	B = Fn21504(m, c+8, g, o, c+1527)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto g
	}
	q = 0
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	r = 1
	s = n - r
	if s != 0 {
		g = g + r
		n = s
		h = h + 4
		goto f
	}
c:
	e = 0
b:
	m.G0 = c + 1536
	m.StepsLeft = b
	return e
e:
	if l2 == 0 {
		goto c
	}
	f = 0
	j = l2 << 2
	if j == f {
		e = f
		goto b
	}
	base.MemoryFill(m, l4, int32(0), j)
	e = f
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+128))
	i = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if i != 0 {
		goto i
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+48))
	q = (p + p>>31 + 32768) & -65536 >> 16
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, F, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn21533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, i, c, o, p, d, q, e, f, z, j, A, r, B, s int32
	var C, k, t, u, l, n, v, D, w, x, y int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if h == g {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(i) < uint32(c) {
		goto c
	}
	if c == 0 {
		goto a
	}
	o = c & 3
	p = *(*int32)(unsafe.Add(a, uint32(h)+136))
	if 4 <= uint32(c) {
		goto d
	}
	t = g
e:
	u = t << 2
	l = p + u
	n = l2 + u
	v = o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	w = 4
	x = v - 1
	if x != 0 {
		l = l + w
		n = n + w
		v = x
		goto f
	}
a:
	if uint32(i) <= uint32(c) {
		goto g
	}
	y = (i - c) << 2
	if y != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 6
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return 6
d:
	d = 0
	q = g
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = d + l2
	f = d + p
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	j = 4
	A = *(*int32)(unsafe.Add(a, uint32(f+j)))
	*(*int32)(unsafe.Add(a, uint32(e+j))) = A
	r = 8
	B = *(*int32)(unsafe.Add(a, uint32(f+r)))
	*(*int32)(unsafe.Add(a, uint32(e+r))) = B
	s = 12
	C = *(*int32)(unsafe.Add(a, uint32(f+s)))
	*(*int32)(unsafe.Add(a, uint32(e+s))) = C
	k = q + j
	if c&-4 != k {
		d = d + 16
		q = k
		goto j
	}
	if o == 0 {
		goto a
	}
	t = k
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return 0
h:
	base.MemoryFill(m, l2+c<<2, int32(0), y)
	goto i
}
func Fn21534(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var aA, b, aB, aC, aD, f, T, c, x, aE, y, U, z, A, aF, B int32
	var V, C, D, aG, E, W, F, G, aH, H, X, I, J, aI, K, Y int32
	var L, N, aJ, O, Z, aK, P, aa, aL, e, Q, g, h, ab, i, ac int32
	var j, ad, k, ae, R, l, n, o, p, q, af, ag, ah, ai, aj, S int32
	var aM, aN int32
	var ak, r, aO, al, s, am, an, aP, ao, t, ap, aq, aQ, ar, u, as int64
	var at, aR, au, v, av, aw, aS, ax, w, ay, az, aT, aU int64
	aA = m.G0
	b = aA - 32
	m.G0 = b
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	m.StepsLeft = d - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, 6, b, 3)
	a = m.M
	d = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		m.StepsLeft = d
		return
	}
	if aC <= 5 {
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 3
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 3
		} else {
			T = f >> 31
			c = f ^ T - T
			if c != 65536 {
				x = 0
				ak = base.I64_extend_i32_s(c)
				aE = base.B2i32(c < x)
				if c < x {
					r = 0 - ak
				} else {
					r = ak
				}
				if r == 0 {
					y = 2147483647
				} else {
					aO = base.I64_div_u_s(base.I64_extend_i32_s(int32(1000))<<16+int64(uint64(r)>>1), r)
					y = base.I32_wrap_i64(aO)
				}
				if 0^aE != 0 {
					U = x - y
				} else {
					U = y
				}
				*(*uint16)(unsafe.Add(a, uint32(l0)+68)) = uint16(U)
				z = *(*int32)(unsafe.Add(a, uint32(b)))
				A = 0
				al = base.I64_extend_i32_s(c)
				aF = base.B2i32(c < A)
				if c < A {
					s = 0 - al
				} else {
					s = al
				}
				if s == 0 {
					B = 2147483647
				} else {
					am = base.I64_extend_i32_s(z)
					if z < 0 {
						an = 0 - am
					} else {
						an = am
					}
					aP = base.I64_div_u_s(an<<16+int64(uint64(s)>>1), s)
					B = base.I32_wrap_i64(aP)
				}
				if base.B2i32(z < 0)^aF != 0 {
					V = A - B
				} else {
					V = B
				}
				*(*int32)(unsafe.Add(a, uint32(b))) = V
				C = *(*int32)(unsafe.Add(a, uint32(b)+4))
				D = 0
				ao = base.I64_extend_i32_s(c)
				aG = base.B2i32(c < D)
				if c < D {
					t = 0 - ao
				} else {
					t = ao
				}
				if t == 0 {
					E = 2147483647
				} else {
					ap = base.I64_extend_i32_s(C)
					if C < 0 {
						aq = 0 - ap
					} else {
						aq = ap
					}
					aQ = base.I64_div_u_s(aq<<16+int64(uint64(t)>>1), t)
					E = base.I32_wrap_i64(aQ)
				}
				if base.B2i32(C < 0)^aG != 0 {
					W = D - E
				} else {
					W = E
				}
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
				F = *(*int32)(unsafe.Add(a, uint32(b)+8))
				G = 0
				ar = base.I64_extend_i32_s(c)
				aH = base.B2i32(c < G)
				if c < G {
					u = 0 - ar
				} else {
					u = ar
				}
				if u == 0 {
					H = 2147483647
				} else {
					as = base.I64_extend_i32_s(F)
					if F < 0 {
						at = 0 - as
					} else {
						at = as
					}
					aR = base.I64_div_u_s(at<<16+int64(uint64(u)>>1), u)
					H = base.I32_wrap_i64(aR)
				}
				if base.B2i32(F < 0)^aH != 0 {
					X = G - H
				} else {
					X = H
				}
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
				I = *(*int32)(unsafe.Add(a, uint32(b)+16))
				J = 0
				au = base.I64_extend_i32_s(c)
				aI = base.B2i32(c < J)
				if c < J {
					v = 0 - au
				} else {
					v = au
				}
				if v == 0 {
					K = 2147483647
				} else {
					av = base.I64_extend_i32_s(I)
					if I < 0 {
						aw = 0 - av
					} else {
						aw = av
					}
					aS = base.I64_div_u_s(aw<<16+int64(uint64(v)>>1), v)
					K = base.I32_wrap_i64(aS)
				}
				if base.B2i32(I < 0)^aI != 0 {
					Y = J - K
				} else {
					Y = K
				}
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
				L = *(*int32)(unsafe.Add(a, uint32(b)+20))
				N = 0
				ax = base.I64_extend_i32_s(c)
				aJ = base.B2i32(c < N)
				if c < N {
					w = 0 - ax
				} else {
					w = ax
				}
				if w == 0 {
					O = 2147483647
				} else {
					ay = base.I64_extend_i32_s(L)
					if L < 0 {
						az = 0 - ay
					} else {
						az = ay
					}
					aT = base.I64_div_u_s(az<<16+int64(uint64(w)>>1), w)
					O = base.I32_wrap_i64(aT)
				}
				if base.B2i32(L < 0)^aJ != 0 {
					Z = N - O
				} else {
					Z = O
				}
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
				aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
				if aK < 0 {
					P = -65536
				} else {
					P = 65536
				}
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
				aa = P
			} else {
				aa = f
			}
			aL = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(l0)+440)) = aL
			*(*int32)(unsafe.Add(a, uint32(l0)+452)) = aa
			aU = *(*int64)(unsafe.Add(a, uint32(b)+4))
			*(*int64)(unsafe.Add(a, uint32(l0)+444)) = base.I64_rotl(aU, int64(32))
			e = l0 + 440
			Q = 0
			if e == Q {
				S = Q
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(e)+8))
				h = 31
				ab = g >> (uint(h) % 32)
				i = *(*int32)(unsafe.Add(a, uint32(e)+4))
				ac = i >> (uint(h) % 32)
				j = *(*int32)(unsafe.Add(a, uint32(e)))
				ad = j >> (uint(h) % 32)
				k = *(*int32)(unsafe.Add(a, uint32(e)+12))
				ae = k >> (uint(h) % 32)
				R = g ^ ab - ab | (i ^ ac - ac | (j ^ ad - ad)) | (k ^ ae - ae)
				if R <= 0 {
					S = Q
				} else {
					if 32768 <= uint32(R) {
						l = 17 - base.I32_clz(R)
						n = k >> (uint(l) % 32)
						o = g >> (uint(l) % 32)
						p = i >> (uint(l) % 32)
						q = j >> (uint(l) % 32)
					} else {
						n = k
						o = g
						p = i
						q = j
					}
					af = 0
					ag = o * p
					ah = n * q
					ai = ah - ag
					if ai < af {
						aj = af - (ag + ah)
					} else {
						aj = ai
					}
					S = base.B2i32(uint32(int32(uint32(o*o+n*n+p*p+q*q)>>5)) < uint32(aj))
				}
			}
			if S == 0 {
				*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 3
			} else {
				aM = int32(*(*int16)(unsafe.Add(a, uint32(b)+18)))
				*(*int32)(unsafe.Add(a, uint32(l0)+456)) = aM
				aN = int32(*(*int16)(unsafe.Add(a, uint32(b)+22)))
				*(*int32)(unsafe.Add(a, uint32(l0)+460)) = aN
			}
		}
	}
	m.G0 = b + 32
	m.StepsLeft = d
	return
}
func Fn21589(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, n, e, o, f, p, q, r, s, g, b, c, t, h int32
	var i, u, d int32
	if l0 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < 4 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto b
	}
	return -18
e:
	return -25
f:
	return -1
g:
	return -2
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto h
	}
	if uint32(e) < 8 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 0 {
		goto c
	}
	return -20
h:
	if e != 0 {
		goto j
	}
	f = -6
k:
	return f
j:
	f = -19
	goto k
i:
	return -6
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r != 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if s != 0 {
		return -21
	}
l:
	g = -14
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(b) < 8 {
		d = g
		goto a
	}
	if 2097152 < uint32(b) {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(b) < uint32(c<<3) {
		d = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto n
	}
	if c == 0 {
		goto o
	}
	if 16777215 < uint32(c) {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h == 0 {
		goto q
	}
	if 16777215 < uint32(h) {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if u != 0 {
		goto s
	}
	if i == 0 {
		goto d
	}
	return -24
a:
	return d
m:
	return -15
n:
	return -12
o:
	return -16
p:
	return -17
q:
	return -28
r:
	return -29
d:
	d = 0
	goto a
s:
	if i != 0 {
		goto d
	}
	return -23
}
func Fn21599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var F, aZ, f, l, a0, n, a1, o, G, a2, H, c, b, a3, d, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, I, J int32
	var bj, bk, bl, k int32
	var bm, K, L, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var N, p, q, r, s, O, P, Q, R, S, T, U, V, W, X, Y int64
	var bA, bB, bC, bD, Z, g, aa, ab, h, ac, ad, bE, bF, ae, af, ag int64
	var ah, ai, i, aj, ak, j, al, am, bG, bH, an, ao, ap, aq, ar, as int64
	var at, bI, bJ, au, av, aw, ax, ay, az, aA, aB, aC, t, u, v, aD int64
	var bK, bL, aE, aF, aG, aH, aI, aJ, aK, w, x, y, aL, bM, bN, aM int64
	var aN, aO, aP, aQ, aR, z, A, B, aS, bO, bP, aT, aU, aV, aW, aX int64
	var C, D, E, aY, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5 int64
	F = 0
	aZ = m.G0
	f = aZ + -64
	m.G0 = f
	l = -1
	if base.B2i32(l0 == F)|base.B2i32(l1 == F) != 0 {
		k = l
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if uint32(l2) < uint32(a0) {
		k = l
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if bm != 0 {
		k = l
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	L = K + base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = L
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = bn + base.I64_extend_i32_u(base.B2i32(uint64(L) < uint64(K)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+232)))
	if a1 != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = -1
	o = l0 + 96
	G = 128 - n
	if G != 0 {
		goto e
	}
f:
	a2 = m.G0
	H = 128
	c = a2 - H
	base.MemoryCopy(m, c, o, H)
	bo = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	br = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	by = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bz = *(*int64)(unsafe.Add(a, uint32(l0)))
	b = 0
	N = bz
	p = bs
	q = bt
	r = bu
	s = bv
	O = bo ^ 6620516959819538809
	P = bq ^ -7276294671716946913
	Q = br ^ 5840696475078001361
	R = bw
	S = bx
	T = by
	U = -6534734903238641935
	V = bp ^ 2270897969802886507
	W = 4354685564936845355
	X = -4942790177534073029
	Y = 7640891576956012808
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	d = 3
	bA = *(*int64)(unsafe.Add(a, uint32(c+a3<<(uint(d)%32))))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	bB = *(*int64)(unsafe.Add(a, uint32(c+a4<<(uint(d)%32))))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	bC = *(*int64)(unsafe.Add(a, uint32(c+a5<<(uint(d)%32))))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	bD = *(*int64)(unsafe.Add(a, uint32(c+a6<<(uint(d)%32))))
	Z = bD + (p + R)
	g = 32
	aa = base.I64_rotl(O^Z, g)
	ab = U + aa
	h = 40
	ac = base.I64_rotl(p^ab, h)
	ad = bC + (ac + Z)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	bE = *(*int64)(unsafe.Add(a, uint32(c+a7<<(uint(d)%32))))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	bF = *(*int64)(unsafe.Add(a, uint32(c+a8<<(uint(d)%32))))
	ae = bF + (N + s)
	af = base.I64_rotl(Q^ae, g)
	ag = Y + af
	ah = base.I64_rotl(s^ag, h)
	ai = bE + (ah + ae)
	i = 48
	aj = base.I64_rotl(ai^af, i)
	ak = aj + ag
	j = 1
	al = base.I64_rotl(ak^ah, j)
	am = bB + (ad + al)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	bG = *(*int64)(unsafe.Add(a, uint32(c+a9<<(uint(d)%32))))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	bH = *(*int64)(unsafe.Add(a, uint32(c+ba<<(uint(d)%32))))
	an = bH + (q + S)
	ao = base.I64_rotl(V^an, g)
	ap = W + ao
	aq = base.I64_rotl(q^ap, h)
	ar = bG + (aq + an)
	as = base.I64_rotl(ar^ao, i)
	at = base.I64_rotl(am^as, g)
	bb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	bI = *(*int64)(unsafe.Add(a, uint32(c+bb<<(uint(d)%32))))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	bJ = *(*int64)(unsafe.Add(a, uint32(c+bc<<(uint(d)%32))))
	au = bJ + (r + T)
	av = base.I64_rotl(P^au, g)
	aw = X + av
	ax = base.I64_rotl(r^aw, h)
	ay = bI + (ax + au)
	az = base.I64_rotl(ay^av, i)
	aA = az + aw
	aB = at + aA
	aC = base.I64_rotl(aB^al, h)
	t = bA + (aC + am)
	u = base.I64_rotl(t^at, i)
	v = u + aB
	aD = base.I64_rotl(v^aC, j)
	bd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	bK = *(*int64)(unsafe.Add(a, uint32(c+bd<<(uint(d)%32))))
	be = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	bL = *(*int64)(unsafe.Add(a, uint32(c+be<<(uint(d)%32))))
	aE = base.I64_rotl(aa^ad, i)
	aF = aE + ab
	aG = base.I64_rotl(aF^ac, j)
	aH = bL + (ar + aG)
	aI = base.I64_rotl(az^aH, g)
	aJ = ak + aI
	aK = base.I64_rotl(aJ^aG, h)
	w = bK + (aK + aH)
	x = base.I64_rotl(w^aI, i)
	y = x + aJ
	aL = base.I64_rotl(y^aK, j)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	bM = *(*int64)(unsafe.Add(a, uint32(c+bf<<(uint(d)%32))))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	bN = *(*int64)(unsafe.Add(a, uint32(c+bg<<(uint(d)%32))))
	aM = ap + as
	aN = base.I64_rotl(aM^aq, j)
	aO = bN + (ay + aN)
	aP = base.I64_rotl(aj^aO, g)
	aQ = aF + aP
	aR = base.I64_rotl(aQ^aN, h)
	z = bM + (aR + aO)
	A = base.I64_rotl(z^aP, i)
	B = A + aQ
	aS = base.I64_rotl(B^aR, j)
	bh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	bO = *(*int64)(unsafe.Add(a, uint32(c+bh<<(uint(d)%32))))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	bP = *(*int64)(unsafe.Add(a, uint32(c+bi<<(uint(d)%32))))
	aT = base.I64_rotl(ax^aA, j)
	aU = bP + (aT + ai)
	aV = base.I64_rotl(aE^aU, g)
	aW = aM + aV
	aX = base.I64_rotl(aW^aT, h)
	C = bO + (aX + aU)
	D = base.I64_rotl(C^aV, i)
	E = D + aW
	aY = base.I64_rotl(E^aX, j)
	I = b - -64
	if I != 768 {
		b = I
		N = C
		p = aL
		q = aS
		r = aY
		s = aD
		O = D
		P = x
		Q = A
		R = t
		S = w
		T = z
		U = B
		V = u
		W = E
		X = v
		Y = y
		goto g
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C ^ bQ ^ y
	bR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z ^ bR ^ v
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w ^ bS ^ E
	bT = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t ^ bT ^ B
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aD ^ bU ^ A
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aY ^ bV ^ x
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aS ^ bW ^ u
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = aL ^ bX ^ D
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f))) = b5
	J = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if J != 0 {
		goto h
	}
i:
	m.StepsLeft = e - 1
	Fn21588(m, f, 64)
	a = m.M
	e = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	m.StepsLeft = e - 1
	Fn21588(m, o, 128)
	a = m.M
	e = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	m.StepsLeft = e - 1
	Fn21588(m, l0, 64)
	a = m.M
	e = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	k = 0
a:
	m.G0 = f - -64
	m.StepsLeft = e
	return k
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	goto d
e:
	base.MemoryFill(m, o+n, int32(0), G)
	goto f
h:
	base.MemoryCopy(m, l1, f, J)
	goto i
b:
	m.StepsLeft = e
	return 0
}
func Fn22051(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, e, c, s, t, aa, j, u, v, ab, w, ac, x, b, k, f int32
	var ad, y, z, ae, A, g, B, C, l, D, E, F, G, n, H, I int32
	var af, o, p, J, K, L, ag, N, ah, O, d, h, ai, P, Q, aj int32
	var R, i, S, T, q, U, V, W, X, r, Y, ak int32
	Z = m.G0
	e = Z - 16
	m.G0 = e
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l2
		c = l0 + 8
		if l2 < 16 {
			b = l2
		} else {
			s = 15
			t = l2 - s
			aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
			if j < 0 {
				u = aa
			} else {
				u = j >> 5
			}
			if uint32(u) <= uint32(t) {
				b = s
			} else {
				v = 14
				ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				if j&2 != 0 {
					w = l0 + v
				} else {
					w = ab
				}
				ac = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1+w))))
				if ac&64512 == 56320 {
					x = v
				} else {
					x = 15
				}
				b = x
			}
		}
		k = l2 - b
		f = l1 + 8
		ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
		y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
		if y&2 != 0 {
			z = l0 + 14
		} else {
			z = ad
		}
		ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
		A = base.I32_extend16_s(y)
		if A < 0 {
			g = ae
		} else {
			g = A >> 5
		}
		if k < g {
			B = k
		} else {
			B = g
		}
		C = 0
		if C <= k {
			l = B
		} else {
			l = C
		}
		D = z + l<<1
		if f == D {
		} else {
			E = g - l
			if b < E {
				F = b
			} else {
				F = E
			}
			G = 0
			if G <= b {
				n = F
			} else {
				n = G
			}
			if n <= 0 {
			} else {
				H = n << 1
				if H == 0 {
				} else {
					base.MemoryCopy(m, f, D, H)
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
		I = 0
		*(*uint16)(unsafe.Add(a, uint32(f+b<<1))) = uint16(I)
		af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
		if o < I {
			p = af
		} else {
			p = o >> 5
		}
		J = p - l2
		if J < 16 {
			d = J
		} else {
			K = l2 + 14
			if uint32(p) <= uint32(K) {
				d = 15
			} else {
				L = 14
				ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				if o&2 != 0 {
					N = l0 + L
				} else {
					N = ag
				}
				ah = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1+N))))
				if ah&64512 == 55296 {
					O = L
				} else {
					O = 15
				}
				d = O
			}
		}
		h = l1 + 40
		ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
		P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
		if P&2 != 0 {
			Q = l0 + 14
		} else {
			Q = ai
		}
		aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
		R = base.I32_extend16_s(P)
		if R < 0 {
			i = aj
		} else {
			i = R >> 5
		}
		if l2 < i {
			S = l2
		} else {
			S = i
		}
		T = 0
		if T <= l2 {
			q = S
		} else {
			q = T
		}
		U = Q + q<<1
		if h == U {
		} else {
			V = i - q
			if d < V {
				W = d
			} else {
				W = V
			}
			X = 0
			if X <= d {
				r = W
			} else {
				r = X
			}
			if r <= 0 {
			} else {
				Y = r << 1
				if Y == 0 {
				} else {
					base.MemoryCopy(m, h, U, Y)
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
		ak = 0
		*(*uint16)(unsafe.Add(a, uint32(h+d<<1))) = uint16(ak)
	} else {
	}
	m.G0 = e + 16
	return
}
func Fn22307(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var C, o, D, E, F, p, q, r, s, G, H, t, u, v, h, w int32
	var c, d, e, x, i, I, J, K, j, k, y, f, z, L, N, l int32
	var g, O, P, A, B, n int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+112))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	p = F + 3
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = p - 1
	if q < r {
		goto d
	}
e:
	m.StepsLeft = b
	return 0
d:
	s = q
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+112))
	t = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if s < t {
		goto g
	}
	u = p
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = v
	w = v
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = h + 1
	if u <= c {
		goto i
	}
	if o <= 0 {
		h = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	d = 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = d - 1
	if i < e {
		j = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if I <= i {
		j = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(x)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+i<<2)))
	j = K
b:
	k = *(*int32)(unsafe.Add(a, uint32(j)+24))
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = 0
	if base.B2i32(f < z)|base.B2i32(y <= f) == z {
		goto k
	}
	l = e
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(g < 0)|base.B2i32(y <= g) != 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O+g<<2)))
	A = P ^ l
n:
	B = A & 65535
	if B == 0 {
		goto o
	}
c:
	if B != 0 {
		h = g
		w = f
		goto a
	}
	m.StepsLeft = b
	return 1
g:
	u = t
	goto h
i:
	n = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	if n < r {
		s = n
		goto f
	}
	goto e
k:
	L = *(*int32)(unsafe.Add(a, uint32(k)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L+f<<2)))
	l = N
	goto l
m:
	A = l
	goto n
o:
	if d < o {
		d = d + 1
		goto j
	}
	goto c
	goto c
}
func Fn22468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, i, g, z, A, U, aI, B, C, V, D, c, W, aJ, s, aK int32
	var aL, aM, E, F, G, X, j, p, Y, Z, aa, d, aN, ab, t, ac int32
	var aO, aP, aQ, H, I, ad, ae, af, ag, aR, ah, k, ai, aS, aj, ak int32
	var al, u, v, l, aT, J, K, am, L, e, an, aU, w, aV, aW, aX int32
	var N, O, P, ao, n, q, ap, aq, ar, f, aY, as, x, at, aZ, a0 int32
	var a1, Q, R, au, av, aw, ax, a2, ay, o, az, a3, aA, aB, aC, y int32
	var S, T, a4, aD, aE, aF, aG, r, aH int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto p
	}
	i = h + 2
	g = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= z {
		goto q
	}
	if uint32(g) < 48 {
		goto r
	}
	if uint32(g) < 64 {
		goto s
	}
	if base.I32_extend16_s(g) < 0 {
		goto b
	}
	v = g & 63
	if uint32(g) < 16448 {
		l = i
		goto g
	}
	if 32704 <= uint32(g) {
		goto t
	}
	l = h + 4
g:
	if 47 < uint32(v) {
		S = l
		T = v
		goto h
	}
	if v != 0 {
		goto u
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	J = aT
	K = l + 2
v:
	am = J + 1
	if 5 <= J {
		goto w
	}
	ap = am
	aq = K
x:
	ar = ap + 1
	f = aq
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aY == l1 {
		goto z
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	ay = a2 & 32767
	if uint32(ay) < 16384 {
		o = f + 4
		goto i
	}
	if ay != 32767 {
		o = f + 6
		goto i
	}
	o = f + 8
i:
	az = ar - 1
	if 2 < az {
		ar = az
		f = o
		goto y
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if a3 == l1 {
		goto A
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = aB
B:
	y = aC
c:
	m.StepsLeft = b
	return y
p:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b
	return int32(uint32(aH)>>15) ^ 3
a:
	m.StepsLeft = b
	return r
b:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG
	r = aG
	goto a
q:
	if l1 != g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z - A
	if z != 0 {
		r = A
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(U) < 64 {
		r = A
		goto a
	}
	aH = U
	goto j
r:
	if g != 0 {
		goto C
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	B = aI
	C = h + 4
D:
	V = B + 1
	if 5 <= B {
		goto E
	}
	Y = V
	Z = C
F:
	aa = Y + 1
	d = Z
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if aN == l1 {
		goto H
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	ah = aR & 32767
	if uint32(ah) < 16384 {
		k = d + 4
		goto k
	}
	if ah != 32767 {
		k = d + 6
		goto k
	}
	k = d + 8
k:
	ai = aa - 1
	if 2 < ai {
		aa = ai
		d = k
		goto G
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aS == l1 {
		goto I
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = ak
J:
	u = al
d:
	m.StepsLeft = b
	return u
C:
	B = g
	C = i
	goto D
E:
	D = V
	c = C
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(uint32(D) >> 1)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if l1 < aJ {
		goto L
	}
	G = D - W
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if uint32(X) < 64512 {
		goto M
	}
	if X == 65535 {
		goto N
	}
	j = G
	p = c + 6
e:
	if 5 < j {
		D = j
		c = p
		goto K
	}
	Y = j
	Z = p
	goto F
L:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if uint32(s) < 64512 {
		E = s
		F = c + 4
		goto l
	}
	if s == 65535 {
		goto O
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	E = aM | s<<16 + 67108864
	F = c + 6
l:
	j = W
	p = F + E<<1
	goto e
O:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	E = aK | aL<<16
	F = c + 8
	goto l
M:
	j = G
	p = c + 4
	goto e
N:
	j = G
	p = c + 8
	goto e
H:
	ab = d + 2
	t = int32(*(*int16)(unsafe.Add(a, uint32(ab))))
	if t < 0 {
		goto P
	}
	ac = t & 65535
	if uint32(t) < 16384 {
		H = ac
		I = d + 4
		goto m
	}
	if t != 32767 {
		goto Q
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = aP | aQ<<16
	I = d + 8
m:
	ad = 1
	ae = I + H<<(uint(ad)%32)
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if 64 <= uint32(af) {
		goto R
	}
	ag = ad
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	u = ag
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	u = 2
	goto d
Q:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = aO | ac<<16 - 1073741824
	I = d + 6
	goto m
R:
	ag = int32(uint32(af)>>15) ^ 3
	goto S
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + 2
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if uint32(aj) < 64 {
		al = 1
		goto J
	}
	u = int32(uint32(aj)>>15) ^ 3
	goto d
h:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if l1 != a4 {
		goto b
	}
	aD = S + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T - 49
	aE = 1
	if T != 48 {
		r = aE
		goto a
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if uint32(aF) < 64 {
		r = aE
		goto a
	}
	aH = aF
	goto j
s:
	S = i
	T = g
	goto h
t:
	l = h + 6
	goto g
u:
	J = v
	K = l
	goto v
w:
	L = am
	e = K
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(uint32(L) >> 1)
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if l1 < aU {
		goto U
	}
	P = L - an
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(ao) < 64512 {
		goto V
	}
	if ao == 65535 {
		goto W
	}
	n = P
	q = e + 6
f:
	if 5 < n {
		L = n
		e = q
		goto T
	}
	ap = n
	aq = q
	goto x
U:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(w) < 64512 {
		N = w
		O = e + 4
		goto n
	}
	if w == 65535 {
		goto X
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	N = aX | w<<16 + 67108864
	O = e + 6
n:
	n = an
	q = O + N<<1
	goto f
X:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	N = aV | aW<<16
	O = e + 8
	goto n
V:
	n = P
	q = e + 4
	goto f
W:
	n = P
	q = e + 8
	goto f
z:
	as = f + 2
	x = int32(*(*int16)(unsafe.Add(a, uint32(as))))
	if x < 0 {
		goto Y
	}
	at = x & 65535
	if uint32(x) < 16384 {
		Q = at
		R = f + 4
		goto o
	}
	if x != 32767 {
		goto Z
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	Q = a0 | a1<<16
	R = f + 8
o:
	au = 1
	av = R + Q<<(uint(au)%32)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if 64 <= uint32(aw) {
		goto aa
	}
	ax = au
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	y = ax
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	y = 2
	goto c
Z:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	Q = aZ | at<<16 - 1073741824
	R = f + 6
	goto o
aa:
	ax = int32(uint32(aw)>>15) ^ 3
	goto ab
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o + 2
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if uint32(aA) < 64 {
		aC = 1
		goto B
	}
	y = int32(uint32(aA)>>15) ^ 3
	goto c
}
func Fn22511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, W, X, n, Y, o, u, Z, v, aa, h, i, p, ab int32
	var ac, w, q, j, x, y, k, z, A, B, r, C, D, E, f, F int32
	var G, ad, H, I, J, K, L, N, ae, s, l, af, O, e, P, Q int32
	var R, ag, t, S, ah, T, U, V, ai, aj int32
	_ = ai
	g = m.G0
	d = g + -64
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn21882(m, 32)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.G0 = d - -64
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	n = *(*int32)(unsafe.Add(a, uint32(X+l1<<3)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if o < 0 {
		goto f
	}
	u = o >> 5
g:
	if uint32(n) < uint32(u) {
		goto h
	}
	h = 65535
i:
	i = l0 + 8
	p = n + 1
	ab = m.G0
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	q = base.I32_extend16_s(w)
	if q < 0 {
		goto j
	}
	j = q >> 5
k:
	if p < j {
		goto l
	}
	x = j
m:
	y = 0
	if y <= p {
		goto n
	}
	k = y
o:
	if w&17 == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677816
	F = g + -60
	G = i + k<<1 + 6
r:
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(ad)
	H = 0
	J = H
	K = H
	L = G
s:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(ab-16)+12)) = L
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if N&17 != 0 {
		s = 0
		goto b
	}
	if N&2 != 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = ae
b:
	l = s + l2<<1
	if l4 != 0 {
		goto u
	}
	O = 0
v:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 25648484
	P = l3*37 + O + 298634171
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	if base.B2i32(l == e)|base.B2i32(l3 <= e) == e {
		goto w
	}
	V = e
x:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V + P*37
	m.StepsLeft = b - 1
	ai = Fn23021(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
f:
	u = Y
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o&2 != 0 {
		goto y
	}
	v = Z
z:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1+v))))
	h = aa
	goto i
y:
	v = l0 + 14
	goto z
j:
	j = ac
	goto k
l:
	x = p
	goto m
n:
	k = x
	goto o
A:
	if uint32(f) <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	I = 65512
C:
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(I)
	J = f
	K = r
	L = r
	goto s
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677816
	B = g + -60
	r = A + k<<1
	C = j - k
	if h < C {
		goto D
	}
	D = C
E:
	E = 0
	if E <= h {
		goto F
	}
	f = E
G:
	if 0 <= f {
		goto A
	}
	F = B
	G = r
	goto r
p:
	if q&2 != 0 {
		goto H
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if z != 0 {
		A = z
		goto c
	}
	goto q
H:
	A = l0 + 14
	goto c
D:
	D = h
	goto E
F:
	f = D
	goto G
B:
	I = f<<5 | 8
	goto C
t:
	s = g + -58
	goto b
u:
	af = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	O = af
	goto v
w:
	Q = 1
	R = 32
	ag = base.I32_div_s(l3-R, R)
	t = l
	S = e
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	T = ah + S*37
	U = t + (ag<<(uint(Q)%32) + 2)
	if uint32(U) < uint32(l+l3<<(uint(Q)%32)) {
		t = U
		S = T
		goto I
	}
	V = T
	goto x
}
func Fn22577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, r, s, g, t, u, j, k, v, d, w, h, l, n, x int32
	var y, z, c, A, e, B, C, o, D, E, F, G, p, H, I, f int32
	i = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < q {
		f = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	g = Fn22761(m, r, 25651944, s, 14703, 0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < u {
		f = i
		goto b
	}
	j = 0
	if g == j {
		d = j
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if k == 0 {
		d = j
		goto d
	}
	m.StepsLeft = b - 1
	v = Fn22747(m, k)
	a = m.M
	b = m.StepsLeft
	d = v + k
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < w {
		goto e
	}
	h = 13
	l = int32(*(*int8)(unsafe.Add(a, uint32(d)+69)))
	if base.B2i32(33 < uint32(l&65534))|base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(l))%64)&515 != 0) != 0 {
		e = h
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[145])))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if x == 0 {
		e = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if y != 1 {
		e = h
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z != 100 {
		e = h
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn21882(m, 228)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	e = 7
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
e:
	m.StepsLeft = b - 1
	Fn22767(m, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = 0
b:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, c, n, int32(228))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if o != 0 {
		goto g
	}
	p = c
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H <= 0 {
		f = p
		goto b
	}
	goto e
g:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32, int32, int32))(m, c, l0, d+D, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F <= 0 {
		f = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn21884(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	goto h
}
func Fn22727(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, d, b, p, q, r, f, g, e, h, s, t int32
	var i, j, k, l, n int64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o == 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = c - 1
	b = Fn21882(m, 84)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
f:
	s = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+61)) = uint8(s)
	t = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+108)) = uint16(t)
	goto c
d:
	m.StepsLeft = c
	return
e:
	if d == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q != 106 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if r != 97 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if base.B2i32(f == 0)|base.B2i32(f == 95) != 0 {
		i = 433760635709555203
		g = 1
		goto g
	}
a:
	i = 73751958669950983
	g = 0
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(g)
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+65)) = e
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(e)
	j = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	k = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
	goto f
}
func Fn22786(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, z, q, j, r, k, d, l, e, n, s, h, A int32
	var t, B, C, D, o, f, g, u, E, p, v, i, F int32
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c+16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = y & 2147483647
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = base.I32_rem_s(j^67108864, r)
	d = -1
	l = r
	e = k
	n = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = q + e*12
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if j == h {
		goto e
	}
	if 0 <= h {
		f = d
		g = l
		goto c
	}
	if d < 0 {
		goto f
	}
	o = d
g:
	if h == -2147483647 {
		i = o
		goto a
	}
	f = o
	g = l
c:
	if n == 0 {
		goto h
	}
	p = n
i:
	v = base.I32_rem_s(e+p, g)
	if v != k {
		d = f
		l = g
		e = v
		n = p
		goto d
	}
	if 0 <= f {
		i = f
		goto a
	}
	if h == -2147483647 {
		i = k
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return 0
a:
	F = *(*int32)(unsafe.Add(a, uint32(q+i*12)+4))
	m.G0 = c + 32
	m.StepsLeft = b
	return F
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		f = d
		g = D
		goto c
	}
	i = e
	goto a
f:
	o = e
	goto g
h:
	u = 1
	E = base.I32_rem_s(j, g-u)
	p = E + u
	goto i
}
func Fn23194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var l, f, d, g, j, n, o, b, e, h, k, p, q, r, s, t int32
	var i, u int32
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l <= 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d&-268435456 == 1610612736 {
		goto c
	}
	if uint32(d) <= 268435455 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
c:
	g = d & 268435455
	j = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if g < j {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = o + (g-j)<<1
f:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if e&64512 != 56320 {
		goto g
	}
	if uint32(e) <= 57326 {
		goto h
	}
	if uint32(e) <= 57342 {
		goto i
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r | s<<16
	m.StepsLeft = c
	return b + 6
e:
	n = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b = n + g<<1
	goto f
g:
	h = 0
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = h + 2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	if p != 0 {
		h = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = (k - 2) >> 1
	m.StepsLeft = c
	return b
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e & 1023
	m.StepsLeft = c
	return b + 2
i:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q | e<<16 + 537985024
	m.StepsLeft = c
	return b + 4
d:
	if d != 0 {
		goto k
	}
	i = 25695664
l:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	m.StepsLeft = c
	return i + 4
k:
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = t + d<<2
	goto l
}
func Fn23249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, z, h, A, e, k, p, B, i, l, q, r, s, C, n, D int32
	var E, f, o, d, F, G, t, H, c, u, v, w, x, y, j int32
	g = 0
	z = m.G0
	h = z - 608
	m.G0 = h
	A = *(*int32)(unsafe.Add(b, uint32(l6)))
	if g < A {
		j = g
		goto c
	}
	e = 0
	if base.B2i32(base.B2i32(l3 == e)|(base.B2i32(l1 == e)&base.B2i32(l2 != e)|base.B2i32(l2 < e)) == e)&base.B2i32(-2 < l4) == e {
		goto g
	}
	if l4 == -1 {
		goto h
	}
	i = l4
i:
	l = 0
	q = 1
	r = l2 << (uint(q) % 32)
	if base.B2i32(l1 == l)|base.B2i32(base.B2i32(uint32(l3) < uint32(l1+r))&base.B2i32(uint32(l1) <= uint32(l3)) == l)&(base.B2i32(uint32(l1) < uint32(l3))|base.B2i32(uint32(l3+i<<(uint(q)%32)) <= uint32(l1))) == l {
		goto j
	}
	n = 0
	m.StepsLeft = a - 1
	D = m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, n, n, l1, l2, l3, i, n, l6)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
d:
	u = 0
	if base.B2i32(l6 == u)|base.B2i32(c < u) != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(l6)))
	if 0 < v {
		goto e
	}
	if c < l2 {
		goto k
	}
	if l2 == c {
		goto l
	}
	x = 15
m:
	y = x
n:
	*(*int32)(unsafe.Add(b, uint32(l6))) = y
e:
	j = c
c:
	m.G0 = h + 608
	m.StepsLeft = a
	return j
g:
	*(*int32)(unsafe.Add(b, uint32(l6))) = 1
	j = g
	goto c
h:
	k = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = k + 2
	B = int32(*(*uint16)(unsafe.Add(b, uint32(l3+k))))
	if B != 0 {
		k = p
		goto o
	}
	i = (p - 2) >> 1
	goto i
f:
	o = 0
	m.StepsLeft = a - 1
	d = m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, o, o, f, l2, l3, i, o, l6)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l1 == f {
		c = d
		goto d
	}
	if base.B2i32(l2 < d)|base.B2i32(d <= 0) != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l6)))
	if 0 < G {
		goto b
	}
	if d <= 0 {
		goto b
	}
	t = d << 1
	if t == 0 {
		goto b
	}
	base.MemoryCopy(m, l1, f, t)
b:
	if f == h {
		c = d
		goto d
	}
	m.StepsLeft = a - 1
	Fn21884(m, f)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = d
	goto d
j:
	if uint32(l2) < 301 {
		f = h
		goto f
	}
	m.StepsLeft = a - 1
	s = Fn21882(m, r)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if s != 0 {
		f = s
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l6))) = 7
	j = g
	goto c
a:
	m.StepsLeft = a
	return 0
k:
	w = 0
	*(*uint16)(unsafe.Add(b, uint32(l1+c<<1))) = uint16(w)
	if v == -124 {
		y = w
		goto n
	}
	goto e
l:
	x = -124
	goto m
}
func Fn23269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, j, k, f, l, n, g, o, p, q, r, c, s, e, v, t int32
	var w, h, u, d int32
	if l1&63488 != 55296 {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	n = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if n == 0 {
		goto g
	}
	g = l0 + 2
	if l1 == n {
		goto h
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if p != 0 {
		q = p
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return d
e:
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if i == l1 {
		d = l0
		goto a
	}
	j = l0
	k = i
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto j
	}
	f = j + 2
	l = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if l != l1 {
		j = f
		k = l
		goto i
	}
	d = f
	goto a
j:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
b:
	r = l1 & 56320
	c = l0
	s = q
	e = g
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 != s {
		goto c
	}
	if base.B2i32(r == 55296) == 0 {
		goto l
	}
	t = int32(*(*uint16)(unsafe.Add(b, uint32(c+4))))
	if t&64512 == 56320 {
		h = t
		goto d
	}
	d = c + 2
	goto a
h:
	if l1&56320 != 55296 {
		d = l0
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if o&64512 != 56320 {
		d = l0
		goto a
	}
	q = o
	goto b
m:
	m.StepsLeft = a
	return 0
d:
	u = 2
	if h != 0 {
		c = c + u
		s = h
		e = e + u
		goto k
	}
	goto m
c:
	w = int32(*(*uint16)(unsafe.Add(b, uint32(c+4))))
	h = w
	goto d
l:
	if r != 56320 {
		goto n
	}
	v = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if v&64512 == 55296 {
		goto c
	}
	m.StepsLeft = a
	return e
n:
	m.StepsLeft = a
	return e
}
func Fn23399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, u, d, j, k, l, n, e, o, f, v, p, w, x, g int32
	var q, h, r, s, y, t, z int32
	if l2 < 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c < l2 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i <= c {
		goto c
	}
	g = c
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < g {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(q+l2<<2))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z + 1
a:
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < u {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = 0
	if base.B2i32(d <= j)|base.B2i32(c < d) == j {
		goto f
	}
	if 1073741824 <= i {
		goto g
	}
	k = 1
	l = i << (uint(k) % 32)
	n = c + k
	if n < l {
		goto h
	}
	e = n
i:
	if e < d {
		goto j
	}
	o = d
k:
	if 0 < d {
		goto l
	}
	f = e
m:
	if 536870912 <= f {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn21883(m, v, f<<2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto o
	}
	if p == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = x
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
h:
	e = l
	goto i
j:
	o = e
	goto k
l:
	f = o
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return
e:
	h = g<<2 + q - 4
	r = g
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 4
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h+s))) = y
	t = r - 1
	if uint32(l2) < uint32(t) {
		h = h - s
		r = t
		goto q
	}
	goto b
	goto b
}
func Fn23411(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, p, O, q, r, s, t, f, d, u, v, w, P, i, x int32
	var j, y, z, A, Q, k, B, C, R, l, D, n, E, F, G, S int32
	var o, e, g, H, T, U, V, W, X, Y, c, Z, aa, ab, I, ac int32
	var ad, ae, af, ag, J, h, K int32
	var ah int64
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = base.I32_div_s(p*O, int32(100))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r < q {
		goto e
	}
	s = r
f:
	t = N - (p + s)
	if t <= 0 {
		goto a
	}
	f = l0 + 8
	d = t
	u = 10
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(v)+28))
	i = w * 12
	x = w
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = x + 1
	if P <= j {
		k = 0
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	z = 12
	A = i + z
	Q = *(*int32)(unsafe.Add(a, uint32(y+i+z)))
	if Q < 0 {
		i = A
		x = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	k = A + y
i:
	if k == 0 {
		goto j
	}
	e = k
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if T == 0 {
		goto l
	}
m:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if V != 0 {
		goto n
	}
	c = g
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn22796(m, Z, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	if I != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac - 1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
b:
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah + 1
	J = d - 1
	if J == 0 {
		goto a
	}
	h = J
c:
	K = u - 1
	if K != 0 {
		d = h
		u = K
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	s = q
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(B)+28))
	l = C * 12
	D = C
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = D + 1
	if R <= n {
		o = 0
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(B)))
	F = 12
	G = l + F
	S = *(*int32)(unsafe.Add(a, uint32(E+l+F)))
	if S < 0 {
		l = G
		D = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	o = G + E
r:
	if o == 0 {
		goto a
	}
	e = o
	goto k
l:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g == U {
		h = d
		goto c
	}
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if W != 1 {
		h = d
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if X != 0 {
		h = d
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = Y
	goto o
d:
	m.StepsLeft = b
	return
p:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn23506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, d, t, j, u, g, v, w, x, y, z, e, A, B, C int32
	var c, D, E, F, h, G, H, I, J, k, K, l, n, L, N, O int32
	var P, Q, R, S, T, U, f, V, o, W, p, q, X, Y, Z, aa int32
	var ab, ac, r int32
	_, _, _, _, _, _, _ = y, D, L, O, X, Z, ab
	i = 0
	s = m.G0
	d = s - 288
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t <= i {
		goto c
	}
	r = i
d:
	m.G0 = d + 288
	m.StepsLeft = b
	return r
c:
	m.StepsLeft = b - 1
	j = Fn26044(m, l1, 25438376, 25438680, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn21986(m, d+84)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+48))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, j, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn21882(m, 64)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677816
	C = 64
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(C)
	c = d + 20
	m.StepsLeft = b - 1
	D = Fn23002(m, e, c, 0, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 57555750
	F = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	h = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if h == 0 {
		goto f
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(h+18))))
	if H != 0 {
		goto g
	}
	J = 296
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 10
b:
	k = 0
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if l < k {
		goto h
	}
	n = l >> 5
i:
	m.StepsLeft = b - 1
	L = Fn23059(m, e, c, k, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+32))
	m.StepsLeft = b - 1
	S = Fn23429(m, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[150])))
	m.StepsLeft = b - 1
	f = Fn23013(m, c, U, -1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = 0
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if p < o {
		goto j
	}
	q = p >> 5
k:
	m.StepsLeft = b - 1
	X = Fn23059(m, e, f, o, q)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn23021(m, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	ab = Fn21984(m, g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		r = e
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto l
f:
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(G)
	goto b
g:
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(I)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto b
h:
	n = K
	goto i
j:
	q = W
	goto k
}
func Fn23535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, c, r, i, s, t, u, v, w, x, j, k, h, y, e int32
	var z, A, B, C, D, E, F, G, H, I, f, J, K, L, l, N int32
	var n, d int32
	var O, o, p float64
	g = 0
	q = *(*int32)(unsafe.Add(b, uint32(l2)))
	if g < q {
		d = g
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	i = Fn23520(m, r, l1, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < t {
		d = g
		goto b
	}
	if i != 0 {
		d = i
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn23537(m, l0, l1-1, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn23537(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	k = 1
	m.StepsLeft = a - 1
	h = Fn23532(m, c, base.F64_convert_i32_s(u+k), k, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn23532(m, c, base.F64_convert_i32_s(h+25), 1, l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn23532(m, c, base.F64_convert_i32_s(w+1), 0, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < C {
		d = j
		goto b
	}
	O = *(*float64)(unsafe.Add(b, _consts[151]))
	o = base.F64_div(base.F64_convert_i32_s(A-h), O)
	if base.F64_ge(o, float64(0)) != 0 {
		goto d
	}
	p = float64(-0.5)
e:
	if base.I32_trunc_sat_f64_s(base.F64_add(o, p)) != 12 {
		f = e
		goto c
	}
	m.StepsLeft = a - 1
	D = Fn23538(m, c, h, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	H = Fn23532(m, c, base.F64_convert_i32_s(e+25), 1, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
c:
	J = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < J {
		d = j
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn23521(m, K, l1, f, l2)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	N = *(*int32)(unsafe.Add(b, uint32(l2)))
	if N <= l {
		goto h
	}
	n = l
i:
	d = n
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	p = float64(0.5)
	goto e
f:
	m.StepsLeft = a - 1
	F = Fn23538(m, c, e, l2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		f = e
		goto c
	}
	goto g
h:
	n = f
	goto i
}
func Fn23665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, c, D, E, F, g, G, s, h, i, t, j, H, u, k int32
	var I, v, p, w, x, J, e, y, K, z, L, l, N, O, P, A int32
	var Q, R, B, S, T, q, n, U, f, V, r, W, C int32
	o = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	if D <= o {
		goto f
	}
	C = o
g:
	m.G0 = c - -64
	m.StepsLeft = b
	return C
f:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	m.StepsLeft = b - 1
	Fn22829(m, d+-60, l1, d+-4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 0 < F {
		goto h
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(g) <= 127 {
		goto i
	}
j:
	s = 0
k:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	h = l0 + 2
	i = d + -63
	t = 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(j) <= 127 {
		goto m
	}
n:
	u = 0
o:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(u)
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if uint32(k) <= 127 {
		goto p
	}
q:
	v = 0
r:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(v)
	p = 2
	w = t - p
	if p < w {
		h = h + 4
		i = i + p
		t = w
		goto l
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(x)
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = d + -4
	m.StepsLeft = b - 1
	y = Fn23155(m, 8535401, J, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn23163(m, y, 57560816, y, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn23157(m, z, c, z, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn23156(m, l, l2, l3, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if A <= 0 {
		q = A
		n = O
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	m.StepsLeft = b - 1
	Q = Fn23156(m, l, 8557055, l3, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if B <= 0 {
		q = B
		n = Q
		goto c
	}
	m.StepsLeft = b - 1
	S = Fn23664(m, l0, l1, 1, l3, l4)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
b:
	if l == 0 {
		r = f
		goto d
	}
	m.StepsLeft = b - 1
	Fn23138(m, l)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = f
d:
	m.StepsLeft = b - 1
	Fn21834(m, d+-60)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		C = r
		goto g
	}
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	r = o
	goto d
i:
	G = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[152])))
	if int32(uint32(G)>>(uint(g)%32))&1 != 0 {
		s = g
		goto k
	}
	goto j
m:
	H = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[152])))
	if int32(uint32(H)>>(uint(j)%32))&1 != 0 {
		u = j
		goto o
	}
	goto n
p:
	I = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[152])))
	if int32(uint32(I)>>(uint(k)%32))&1 != 0 {
		v = k
		goto r
	}
	goto q
c:
	switch q + 128 {
	case 0:
		goto s
	case 1:
	default:
		f = n
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	f = n
	goto b
s:
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if U == -127 {
		f = n
		goto b
	}
	goto e
	goto e
}
func Fn23872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, j, b, p, q, g, r, s, t, u, k, v, l, w, x, y int32
	var d, z, n, h, A, f, i, B, o, C int32
	e = l2
	j = l3
	if uint32(e) < 65536 {
		goto d
	}
	b = 2
e:
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < p {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	g = q - b
	if g < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = r + b
	d = g
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n != 0 {
		goto f
	}
	h = l0 + 84
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto h
	}
	f = l0 + 4
i:
	if uint32(e) <= 65535 {
		goto j
	}
	i = 1
	B = int32(uint32(e)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(f+d<<(uint(i)%32)))) = uint16(B)
	o = d + i
	C = e&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(f+o<<(uint(i)%32)))) = uint16(C)
	*(*uint8)(unsafe.Add(a, uint32(h+o))) = uint8(j)
k:
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(j)
a:
	m.StepsLeft = c
	return b
d:
	b = 1
	goto e
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l1 != s {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u != 0 {
		goto m
	}
	k = 40
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	l = v + l1
	if !(k-l < b) {
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1 + b
		d = l
		goto c
	}
l:
	m.StepsLeft = c - 1
	w = Fn23873(m, l0, l1, b, l4)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < y {
		goto a
	}
	d = w
	goto c
m:
	k = t
	goto n
o:
	m.StepsLeft = c
	return 0
f:
	h = z
	goto g
h:
	f = A
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(f+d<<1))) = uint16(e)
	goto k
}
func Fn24166(m *base.Module, l0 int32) {
	b := m.StepsLeft
	c := m.M
	var l, n, D, o, p, E, q, r, f, s, F, t, g, h, u int64
	var e, a, d, v, w, x, i, y, z, A, B, j, k, C int32
	l = 0
	e = 0
	a = int32(*(*int16)(unsafe.Add(c, uint32(l0))))
	if base.B2i32(a == e)|base.B2i32(a <= e) != 0 {
		goto a
	}
	if a != 1 {
		goto b
	}
	s = l
	y = e
c:
	z = l0 + 4 + y<<2
	F = int64(*(*uint32)(unsafe.Add(c, uint32(z))))
	t = F*10 + s
	*(*int32)(unsafe.Add(c, uint32(z))) = base.I32_wrap_i64(t) & 268435455
	g = int64(uint64(t) >> 28)
d:
	if g == 0 {
		goto a
	}
	A = 128
	if uint32(a) <= uint32(A) {
		goto e
	}
	B = a
f:
	h = g
	j = a<<2 + l0 + 4
	k = a
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != B&65535 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
b:
	n = l
	d = l0 + 8
	v = e
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = d - 4
	D = int64(*(*uint32)(unsafe.Add(c, uint32(w))))
	o = 10
	p = D*o + n
	x = 268435455
	*(*int32)(unsafe.Add(c, uint32(w))) = base.I32_wrap_i64(p) & x
	E = int64(*(*uint32)(unsafe.Add(c, uint32(d))))
	q = 28
	r = E*o + int64(uint64(p)>>(uint(q)%64))
	*(*int32)(unsafe.Add(c, uint32(d))) = base.I32_wrap_i64(r) & x
	f = int64(uint64(r) >> (uint(q) % 64))
	i = v + 2
	if a&32766 != i {
		n = f
		d = d + 8
		v = i
		goto i
	}
	if a&1 == 0 {
		g = f
		goto d
	}
	s = f
	y = i
	goto c
e:
	B = A
	goto f
h:
	C = k + 1
	*(*uint16)(unsafe.Add(c, uint32(l0))) = uint16(C)
	*(*int32)(unsafe.Add(c, uint32(j))) = base.I32_wrap_i64(h) & 268435455
	u = int64(uint64(h) >> 28)
	if base.B2i32(u == 0) == 0 {
		h = u
		j = j + 4
		k = C
		goto g
	}
	goto a
	goto a
}
func Fn24219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, t, u, v, w, x, y, j, c, f, z, k, A, d, h int32
	var i, B, e, l, n, g, C int32
	var o, p, q int64
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+16))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if t != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+12))
	m.StepsLeft = a - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x != 0 {
		goto g
	}
	j = 1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c == 0 {
		g = j
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l1 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if 0 <= f+z {
		goto d
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
e:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	m.StepsLeft = a
	return C & 1
a:
	m.StepsLeft = a
	return g
d:
	k = f + c - 1
	if k < 18 {
		g = j
		goto a
	}
	if k != 18 {
		g = 0
		goto a
	}
	if c <= 0 {
		goto e
	}
	o = *(*int64)(unsafe.Add(b, uint32(l0)+48))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	d = 18 - f
	h = 72 - f<<2
	i = 57577920
	p = base.I64_extend_i32_u(c)
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A&1 != 0 {
		goto i
	}
	if 15 < uint32(d) {
		e = 0
		goto b
	}
	e = base.I32_wrap_i64(int64(uint64(o)>>(uint(base.I64_extend_i32_u(h))%64))) & 15
b:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if e == l {
		goto j
	}
	g = base.B2i32(base.I32_extend8_s(e) < base.I32_extend8_s(l))
	goto a
i:
	if uint32(c) <= uint32(d) {
		e = 0
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d+base.I32_wrap_i64(o)))))
	e = B
	goto b
j:
	n = 1
	q = p - 1
	if q == 0 {
		goto e
	}
	d = d - n
	h = h - 4
	i = i + n
	p = q
	goto h
}
func Fn24226(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, e, i, j, k, d, g, l, n, o, p, q, r, h, s, t int32
	var u, v, w, x, y int32
	var c int64
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		goto b
	}
c:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(d)
	c = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 1
	m.StepsLeft = b - 1
	Fn23004(m, l0+108)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23004(m, l0+172)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23004(m, l0+236)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23004(m, l0+300)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+364)) = uint8(q)
	m.StepsLeft = b - 1
	Fn23004(m, l0+372)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = 2
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+448)) = uint16(h)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+440)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(l0)+436)) = uint16(h)
	m.StepsLeft = b - 1
	Fn23004(m, l0+456)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23004(m, l0+520)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23004(m, l0+584)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23004(m, l0+648)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+732)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+728)) = -1
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+720)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(l0)+712)) = 0
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
}
func Fn24335(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, l, n, d, y, z, A, B, C, D, o, p, e, q, r int32
	var E, f, F, G, H, I, g, s, J, K, L, t, u, h, v, w int32
	var N, i, O, P, Q, R, j, x, S, T, U int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57579572
	c = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	if c != 0 {
		goto c
	}
d:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+108)))
	if B != 0 {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if 0 < o {
		goto g
	}
h:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if J != 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 0 < t {
		goto k
	}
l:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if S != 0 {
		goto m
	}
b:
	m.StepsLeft = a
	return l0
c:
	k = c - 4
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if l != 0 {
		goto n
	}
o:
	m.StepsLeft = a - 1
	Fn23074(m, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
n:
	n = 12
	d = l*n + c - n
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn24089(m, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c != y {
		d = d - 12
		goto p
	}
	goto o
a:
	m.StepsLeft = a
	return 0
e:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn21884(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
g:
	p = 0
	e = p
	q = o
	r = p
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	f = *(*int32)(unsafe.Add(b, uint32(E+e)))
	if f != 0 {
		goto r
	}
	g = q
s:
	s = r + 1
	if s < g {
		e = e + 4
		q = g
		r = s
		goto q
	}
	goto h
r:
	F = *(*int32)(unsafe.Add(b, uint32(f)))
	G = *(*int32)(unsafe.Add(b, uint32(F)+4))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	g = I
	goto s
i:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	Fn21884(m, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
k:
	u = 0
	h = u
	v = t
	w = u
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(N+h)))
	if i != 0 {
		goto u
	}
	j = v
v:
	x = w + 1
	if x < j {
		h = h + 4
		v = j
		w = x
		goto t
	}
	goto l
u:
	O = *(*int32)(unsafe.Add(b, uint32(i)))
	P = *(*int32)(unsafe.Add(b, uint32(O)+4))
	m.StepsLeft = a - 1
	m.T0[P].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = R
	goto v
m:
	T = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn21884(m, T)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, g, ak, al, am, w, x, an, ao, ap, aq, ar, y, l, z, q int32
	var A, as, r, at, o, c, B, au, C, D, h, E, av, aw, ax, F int32
	var G, H, e, I, ay, J, K, i, L, N, O, P, az, aA, aB, aC int32
	var aD, aE, Q, R, S, f, T, aF, U, V, j, W, aG, aH, aI, X int32
	var n, Y, s, Z, aJ, t, aK, p, d, aa, aL, ab, ac, k, ad, ae int32
	var af, aM, aN, aO, aP, u, ag, aQ, aR, aS, aT, aU, ah, aV, aW, ai int32
	var aX, aY, v int32
	_, _, _ = aT, aV, aX
	aj = m.G0
	g = aj - 368
	m.G0 = g
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if am != 0 {
		goto i
	}
	w = l0 + 84
j:
	x = ak + w + l1
	if l2 == 0 {
		goto k
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ao == 39 {
		goto l
	}
	v = 0
f:
	m.G0 = g + 368
	m.StepsLeft = b
	return v
i:
	w = al
	goto j
g:
	O = 0
	P = g + 216
	m.StepsLeft = b - 1
	Fn24389(m, P, l3, O, l2, l4)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aA = Fn22920(m, P, N)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto m
	}
	ai = O
n:
	m.StepsLeft = b - 1
	aX = Fn22907(m, g+216)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	v = ai
	goto f
l:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ax != 0 {
		goto o
	}
	F = l0 + 4
p:
	G = av<<1 + F
	H = G + l1<<1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if e&63488 != 55296 {
		i = e
		goto b
	}
	if e&1024 == 0 {
		goto q
	}
	if l1 <= 0 {
		i = e
		goto b
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(H-2))))
	if K&64512 != 55296 {
		i = e
		goto b
	}
	i = e + K<<10 - 56613888
b:
	L = i
r:
	N = L
	goto g
s:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ar != 0 {
		goto t
	}
	y = l0 + 4
u:
	l = ap<<1 + y
	z = 1
	q = l1 - z
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l+q<<(uint(z)%32)))))
	if base.B2i32(A&-1024 != 56320)|base.B2i32(l1 < 2) != 0 {
		goto v
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l+l1<<1-4))))
	if as&64512 == 55296 {
		goto w
	}
	r = q
x:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l+r<<1))))
	o = r
	c = at
y:
	if c&63488 != 55296 {
		h = c
		goto c
	}
	if c&1024 == 0 {
		goto z
	}
	if o <= 0 {
		h = c
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l+o<<1-2))))
	if D&64512 != 55296 {
		h = c
		goto c
	}
	h = c + D<<10 - 56613888
c:
	E = h
A:
	N = E
	goto g
k:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(x-1))))
	if an == 39 {
		goto s
	}
	v = 0
	goto f
t:
	y = aq
	goto u
v:
	o = q
	c = A
	goto y
w:
	r = l1 - 2
	goto x
z:
	B = o + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if B == au {
		h = c
		goto c
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l+B<<1))))
	if C&64512 != 56320 {
		h = c
		goto c
	}
	E = c<<10 + C - 56613888
	goto A
o:
	F = aw
	goto p
q:
	I = l1 + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if I == ay {
		i = e
		goto b
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(G+I<<1))))
	if J&64512 != 56320 {
		i = e
		goto b
	}
	L = e<<10 + J - 56613888
	goto r
a:
	m.StepsLeft = b
	return 0
m:
	if l2 == 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aI != 0 {
		goto C
	}
	X = l0 + 4
D:
	n = aG<<1 + X
	Y = 1
	s = l1 - Y
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(n+s<<(uint(Y)%32)))))
	if base.B2i32(Z&-1024 != 56320)|base.B2i32(l1 < 2) != 0 {
		goto E
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(n+l1<<1-4))))
	if aJ&64512 == 55296 {
		goto F
	}
	t = s
G:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(n+t<<1))))
	p = t
	d = aK
H:
	if d&63488 != 55296 {
		k = d
		goto d
	}
	if d&1024 == 0 {
		goto I
	}
	if p <= 0 {
		k = d
		goto d
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(n+p<<1-2))))
	if ac&64512 != 55296 {
		k = d
		goto d
	}
	k = d + ac<<10 - 56613888
d:
	ad = k
J:
	ae = ad
K:
	af = g - -64
	m.StepsLeft = b - 1
	Fn24389(m, af, l3, 1, l2, l4)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aN = Fn22920(m, af, ae)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto L
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aP {
		goto M
	}
	if l2 == 1 {
		goto N
	}
	u = l3 + 2772
h:
	m.StepsLeft = b - 1
	ag = Fn23015(m, g, u)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aR = Fn23874(m, l0, l1, ag, 0, l4)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn23021(m, ag)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ah = aR
O:
	m.StepsLeft = b - 1
	aV = Fn22907(m, g - -64)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ai = ah
	goto n
B:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aE != 0 {
		goto P
	}
	Q = l0 + 4
Q:
	R = aC<<1 + Q
	S = R + l1<<1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if f&63488 != 55296 {
		j = f
		goto e
	}
	if f&1024 == 0 {
		goto R
	}
	if l1 <= 0 {
		j = f
		goto e
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(S-2))))
	if V&64512 != 55296 {
		j = f
		goto e
	}
	j = f + V<<10 - 56613888
e:
	W = j
S:
	ae = W
	goto K
P:
	Q = aD
	goto Q
R:
	T = l1 + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if T == aF {
		j = f
		goto e
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(R+T<<1))))
	if U&64512 != 56320 {
		j = f
		goto e
	}
	W = f<<10 + U - 56613888
	goto S
C:
	X = aH
	goto D
E:
	p = s
	d = Z
	goto H
F:
	t = l1 - 2
	goto G
I:
	aa = p + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if aa == aL {
		k = d
		goto d
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(n+aa<<1))))
	if ab&64512 != 56320 {
		k = d
		goto d
	}
	ad = d<<10 + ab - 56613888
	goto J
L:
	ah = 0
	goto O
M:
	u = l3 + 1860
	goto h
N:
	u = l3 + 2580
	goto h
}
func Fn24535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, o, p, f, q, r, d, s, c, t, u, g, b, h, i, j int32
	var v, k, w, x, y, l, n, z int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e&112|base.B2i32(p != 1) != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if q != 0 {
		goto d
	}
	d = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s <= d {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	n = 1024
g:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n | z
f:
	return
b:
	c = e & -128
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch u {
	case 0:
		goto h
	default:
	case 5, 7:
		goto a
	case 6:
		goto i
	}
c:
	l = c | 64
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	n = 2592
	goto g
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = f - r + 1
	goto e
a:
	g = l0 + 9
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if 2 <= b {
		goto k
	}
	i = b
	j = g
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[153]))))
	k = 1
	w = v - k
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x - y + k
	l = c
	goto j
h:
	if c&255 != 0 {
		goto a
	}
	goto c
i:
	if c&255 != 0 {
		goto c
	}
	goto a
k:
	h = b - 1
	if h != 0 {
		goto m
	}
n:
	i = 1
	j = l0 + b + 8
	goto l
m:
	base.MemoryFill(m, g, int32(9), h)
	goto n
}
func Fn25008(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, u, d, j, k, l, n, f, o, g, v, p, w, x, e int32
	var q, h, r, s, t int32
	var y int64
	if l2 < 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c < l2 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i <= c {
		goto c
	}
	e = c
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < e {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + 1
	*(*int64)(unsafe.Add(a, uint32(q+l2<<3))) = l1
a:
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < u {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = 0
	if base.B2i32(d <= j)|base.B2i32(c < d) == j {
		goto f
	}
	if 1073741824 <= i {
		goto g
	}
	k = 1
	l = i << (uint(k) % 32)
	n = c + k
	if n < l {
		goto h
	}
	f = n
i:
	if f < d {
		goto j
	}
	o = d
k:
	if 0 < d {
		goto l
	}
	g = f
m:
	if 268435456 <= g {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn21883(m, v, g<<3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto o
	}
	if p == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = x
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
h:
	f = l
	goto i
j:
	o = f
	goto k
l:
	g = o
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	m.StepsLeft = b
	return
e:
	h = e<<3 + q - 8
	r = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 8
	y = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h+s))) = y
	t = r - 1
	if uint32(l2) < uint32(t) {
		h = h - s
		r = t
		goto q
	}
	goto b
	goto b
}
func Fn25104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, e, z, f, A, B, C, n, D, E, i, g, o, F, c, j int32
	var p, G, h, H, I, J, K, L, N, O, P, Q, R, S, T, U int32
	var d, V, W, k, X, q, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an int32
	var r, s, t, u, v, w, l, x int64
	var ao float64
	_, _, _, _, _ = K, T, af, ah, am
	y = m.G0
	e = y - 160
	m.G0 = e
	z = *(*int32)(unsafe.Add(b, uint32(l4)))
	if z <= 0 {
		goto f
	}
g:
	m.G0 = e + 160
	m.StepsLeft = a
	return l2
f:
	m.StepsLeft = a - 1
	f = Fn24181(m, e+96, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn24219(m, f, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn24198(m, f, 0, 4, l4)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn24219(m, f, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	d = Fn24571(m, l0+368, 1, l4)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < W {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 7
b:
	m.StepsLeft = a - 1
	am = Fn24179(m, f)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return 0
h:
	r = 0
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	i = D + E
	g = n + i - 1
	if 0 <= g {
		goto j
	}
	l = r
k:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if H&1 != 0 {
		goto l
	}
	x = l
m:
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	J = *(*int32)(unsafe.Add(b, uint32(I)+60))
	m.StepsLeft = a - 1
	K = m.T0[J].(func(*base.Module, int32, int64, int32, int32, int32) int32)(m, l0, x, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	o = 2
	s = *(*int64)(unsafe.Add(b, uint32(l1)+48))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+56)))
	c = g - i
	j = g<<(uint(o)%32) - i<<(uint(o)%32)
	t = r
	u = base.I64_extend_i32_u(g) + 1
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F&1 != 0 {
		goto o
	}
	if 15 < uint32(c) {
		h = 0
		goto c
	}
	h = base.I32_wrap_i64(int64(uint64(s)>>(uint(base.I64_extend_i32_u(j))%64))) & 15
c:
	v = base.I64_extend8_s(base.I64_extend_i32_u(h)) + t*10
	w = u - 1
	if 0 < w {
		c = c - 1
		j = j - 4
		t = v
		u = w
		goto n
	}
	l = v
	goto k
o:
	p = 0
	if base.B2i32(c < p)|base.B2i32(n <= c) != 0 {
		h = p
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c+base.I32_wrap_i64(s)))))
	h = G
	goto c
l:
	x = 0 - l
	goto m
i:
	m.StepsLeft = a - 1
	ao = Fn24203(m, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)))
	S = *(*int32)(unsafe.Add(b, uint32(R)+36))
	m.StepsLeft = a - 1
	T = m.T0[S].(func(*base.Module, int32, float64, int32, int32, int32) int32)(m, l0, ao, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
d:
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn23836(m, e)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn21882(m, 64)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if q == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	aa = Fn24181(m, q, l1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23857(m, k, aa)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(d)))
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+20))
	m.StepsLeft = a - 1
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, k, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	ah = Fn23843(m, k)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(d)))
	ak = *(*int32)(unsafe.Add(b, uint32(aj)+4))
	m.StepsLeft = a - 1
	m.T0[ak].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
p:
	Z = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < Z {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 7
	goto e
}
func Fn25111(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, p, d, e, g, q, L, h, i, N, f, r, s, j, t int32
	var u, v, w, x, y, z, O, k, A, l, c, B, P, C, Q, D int32
	var n, R, o, E, F, S, G, T, U, H, V, I, W int32
	J = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < J {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if p < 0 {
		goto d
	}
	d = p >> 5
e:
	e = d >> 31 & d
	g = d - e
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if q&1 != 0 {
		z = -1
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	h = base.I32_extend16_s(q)
	if h&2 != 0 {
		goto g
	}
	i = L
h:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h < 0 {
		goto i
	}
	f = h >> 5
j:
	if e < f {
		goto k
	}
	r = f
l:
	s = 0
	if s <= e {
		goto m
	}
	j = s
n:
	t = f - j
	if g < t {
		goto o
	}
	u = t
p:
	v = 0
	if v <= g {
		goto q
	}
	w = v
r:
	m.StepsLeft = b - 1
	x = Fn23268(m, i+j<<1, w, 57602008, 2)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto s
	}
	y = -1
t:
	z = y
f:
	if z == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < O {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if k == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if A != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
a:
	m.StepsLeft = b
	return l3
c:
	m.StepsLeft = b - 1
	Fn25106(m, l0, l1, c, l3, l5)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto x
	}
	m.StepsLeft = b
	return l3
d:
	d = K
	goto e
g:
	i = l2 + 6
	goto h
i:
	f = N
	goto j
k:
	r = e
	goto l
m:
	j = r
	goto n
o:
	u = g
	goto p
q:
	w = u
	goto r
s:
	y = (x - i) >> 1
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	m.StepsLeft = b
	return l3
v:
	l = k + 4
	c = A
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if B&1 != 0 {
		goto z
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if C&1 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = base.I32_extend16_s(B)
	if D < 0 {
		goto A
	}
	n = D >> 5
B:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = base.I32_extend16_s(C)
	if o < 0 {
		goto C
	}
	E = o >> 5
D:
	if n != E {
		goto b
	}
	F = c + 4
	S = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if o&2 != 0 {
		goto E
	}
	G = S
F:
	T = *(*int32)(unsafe.Add(a, uint32(F)+16))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if U&2 != 0 {
		goto G
	}
	H = T
H:
	m.StepsLeft = b - 1
	V = Fn26273(m, H, G, n<<1)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto c
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if I != 0 {
		l = l + 4
		c = I
		goto y
	}
	goto w
z:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if P&1 == 0 {
		goto b
	}
	goto c
A:
	n = Q
	goto B
C:
	E = R
	goto D
E:
	G = l2 + 6
	goto F
G:
	H = c + 10
	goto H
x:
	m.StepsLeft = b
	return 0
}
func Fn25112(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, p, d, e, g, q, L, h, i, N, f, r, s, j, t int32
	var u, v, w, x, y, z, O, k, A, l, c, B, P, C, Q, D int32
	var n, R, o, E, F, S, G, T, U, H, V, I, W int32
	J = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < J {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if p < 0 {
		goto d
	}
	d = p >> 5
e:
	e = d >> 31 & d
	g = d - e
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if q&1 != 0 {
		z = -1
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	h = base.I32_extend16_s(q)
	if h&2 != 0 {
		goto g
	}
	i = L
h:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h < 0 {
		goto i
	}
	f = h >> 5
j:
	if e < f {
		goto k
	}
	r = f
l:
	s = 0
	if s <= e {
		goto m
	}
	j = s
n:
	t = f - j
	if g < t {
		goto o
	}
	u = t
p:
	v = 0
	if v <= g {
		goto q
	}
	w = v
r:
	m.StepsLeft = b - 1
	x = Fn23268(m, i+j<<1, w, 57602008, 2)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto s
	}
	y = -1
t:
	z = y
f:
	if z == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < O {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if k == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if A != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
a:
	m.StepsLeft = b
	return l3
c:
	m.StepsLeft = b - 1
	Fn25109(m, l0, l1, c, l3, l5)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto x
	}
	m.StepsLeft = b
	return l3
d:
	d = K
	goto e
g:
	i = l2 + 6
	goto h
i:
	f = N
	goto j
k:
	r = e
	goto l
m:
	j = r
	goto n
o:
	u = g
	goto p
q:
	w = u
	goto r
s:
	y = (x - i) >> 1
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	m.StepsLeft = b
	return l3
v:
	l = k + 4
	c = A
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if B&1 != 0 {
		goto z
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if C&1 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = base.I32_extend16_s(B)
	if D < 0 {
		goto A
	}
	n = D >> 5
B:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = base.I32_extend16_s(C)
	if o < 0 {
		goto C
	}
	E = o >> 5
D:
	if n != E {
		goto b
	}
	F = c + 4
	S = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if o&2 != 0 {
		goto E
	}
	G = S
F:
	T = *(*int32)(unsafe.Add(a, uint32(F)+16))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if U&2 != 0 {
		goto G
	}
	H = T
H:
	m.StepsLeft = b - 1
	V = Fn26273(m, H, G, n<<1)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto c
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if I != 0 {
		l = l + 4
		c = I
		goto y
	}
	goto w
z:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if P&1 == 0 {
		goto b
	}
	goto c
A:
	n = Q
	goto B
C:
	E = R
	goto D
E:
	G = l2 + 6
	goto F
G:
	H = c + 10
	goto H
x:
	m.StepsLeft = b
	return 0
}
func Fn25160(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, z, A, B, i, C, j, D, k, e, E, f, l, n, F int32
	var o, G, H, p, I, q, J, r, K, s, g, L, h, t, u, N int32
	var v, O, P, w, Q, x, R, S, T, c int32
	d = 0
	m.StepsLeft = b - 1
	y = Fn23614(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		c = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+472))
	if A != B {
		c = d
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+344)))
	if i&1 != 0 {
		goto c
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+344)))
	if j&1 != 0 {
		c = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	k = base.I32_extend16_s(i)
	if k < 0 {
		goto d
	}
	e = k >> 5
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	f = base.I32_extend16_s(j)
	if f < 0 {
		goto f
	}
	l = f >> 5
g:
	if e != l {
		c = d
		goto a
	}
	n = l0 + 340
	F = *(*int32)(unsafe.Add(a, uint32(l1)+356))
	if f&2 != 0 {
		goto h
	}
	o = F
i:
	G = *(*int32)(unsafe.Add(a, uint32(n)+16))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if H&2 != 0 {
		goto j
	}
	p = G
k:
	m.StepsLeft = b - 1
	I = Fn26273(m, p, o, e<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(I == 0) == 0 {
		c = d
		goto a
	}
l:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+408)))
	if q&1 != 0 {
		goto m
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+408)))
	if r&1 != 0 {
		c = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	s = base.I32_extend16_s(q)
	if s < 0 {
		goto n
	}
	g = s >> 5
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+412))
	h = base.I32_extend16_s(r)
	if h < 0 {
		goto p
	}
	t = h >> 5
q:
	if g != t {
		c = d
		goto a
	}
	u = l0 + 404
	N = *(*int32)(unsafe.Add(a, uint32(l1)+420))
	if h&2 != 0 {
		goto r
	}
	v = N
s:
	O = *(*int32)(unsafe.Add(a, uint32(u)+16))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if P&2 != 0 {
		goto t
	}
	w = O
u:
	m.StepsLeft = b - 1
	Q = Fn26273(m, w, v, g<<1)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(Q == 0) == 0 {
		c = d
		goto a
	}
v:
	x = 476
	R = *(*int32)(unsafe.Add(a, uint32(l1+x)+32))
	S = *(*int32)(unsafe.Add(a, uint32(l0+x)+32))
	m.StepsLeft = b - 1
	T = Fn26279(m, R, S)
	a = m.M
	b = m.StepsLeft
	c = base.B2i32(T == 0)
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+344)))
	if C&1 != 0 {
		goto l
	}
	c = d
	goto a
d:
	e = D
	goto e
f:
	l = E
	goto g
h:
	o = l1 + 346
	goto i
j:
	p = l0 + 346
	goto k
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+408)))
	if J&1 != 0 {
		goto v
	}
	c = d
	goto a
n:
	g = K
	goto o
p:
	t = L
	goto q
r:
	v = l1 + 410
	goto s
t:
	w = l0 + 410
	goto u
}
func Fn25324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, u, b, e, v, i, w, n, o, j, x, k, f, y, p, q int32
	var z, r, A, l, g, s, B, t, C, D, h int32
	_ = z
	d = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if e&17 != 0 {
		i = d
		goto b
	}
	if e&2 != 0 {
		i = l0 + 6
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = v
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e < 0 {
		goto d
	}
	n = e >> 5
e:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	j = base.I32_extend16_s(o)
	if o&17 != 0 {
		k = d
		goto c
	}
	if j&2 != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	k = x
c:
	f = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j < f {
		goto g
	}
	p = j >> 5
h:
	q = 0
	m.StepsLeft = c - 1
	z = Fn23250(m, i+l1<<1, n-l1, k, p, q, b+8, b+4, b+12)
	a = m.M
	c = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if l < q {
		goto i
	}
	g = l >> 5
j:
	if r != g {
		goto k
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = D
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return h
d:
	n = w
	goto e
f:
	k = l2 + 6
	goto c
g:
	p = y
	goto h
i:
	g = A
	goto j
k:
	if g == 0 {
		h = f
		goto a
	}
	s = g - 1
	if r != s {
		h = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l&2 != 0 {
		goto m
	}
	t = B
n:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1+t))))
	if C != 46 {
		h = f
		goto a
	}
	goto l
m:
	t = l2 + 6
	goto n
}
func Fn25398(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, y, l, n, z, A, B, d, o, p, C, q, D, E, F, G int32
	var r, s, H, I, J, k, t, K, c, u, e, h, L, v, w, N int32
	var O, P, Q, f, i, x, R, S, T, U, V, W, X, j int32
	_, _ = R, T
	g = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < y {
		j = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if l == 0 {
		j = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if z <= n {
		j = g
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l+n<<2)))
	B = m.G0
	d = B - 80
	m.G0 = d
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = o
	m.StepsLeft = b - 1
	p = Fn23176(m, o, 8969486, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn23163(m, p, 8512454, p, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn23153(m, q, A, d+76, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	c = d + 12
	u = 8
	e = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	h = *(*int32)(unsafe.Add(a, uint32(d+u)))
	if h == 0 {
		goto h
	}
	v = -1
	w = base.B2i32(e == v)
	if w&0|base.B2i32(e < v) != 0 {
		goto d
	}
	if w|0 != 0 {
		goto i
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(h+e<<1))))
	if N != 0 {
		goto d
	}
	f = e
	i = 8
e:
	if f <= 1023 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	x = i | -32
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 1
f:
	m.StepsLeft = b - 1
	R = Fn23028(m, l0+4, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn23021(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
c:
	m.StepsLeft = b - 1
	Fn23138(m, q)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.G0 = d + 80
	X = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = X + 1
	j = l0 + 4
b:
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
g:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if r&1 != 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = base.I32_extend16_s(r)
	if k < 0 {
		goto m
	}
	t = k >> 5
n:
	if t == 0 {
		goto c
	}
	K = k & 30
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(K)
	goto c
l:
	s = l0 + 4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if H&1 != 0 {
		goto o
	}
p:
	goto c
o:
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(I)
	goto p
m:
	t = J
	goto n
h:
	L = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(L)
	goto f
i:
	if e != -1 {
		f = e
		i = 8
		goto e
	}
	m.StepsLeft = b - 1
	P = Fn23270(m, h)
	a = m.M
	b = m.StepsLeft
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = P
	i = Q
	goto e
d:
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto f
j:
	x = i&31 | f<<5
	goto k
}
func Fn25406(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, c, e int32
	var D, i, j, d, f, g, E, F, G, h, k, H, l, n, I, J int32
	var o int32
	m.StepsLeft = a - 1
	p = Fn25408(m, l0+600, 1, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+1220)) = p
	m.StepsLeft = a - 1
	r = Fn25408(m, l0+664, 2, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+1224)) = r
	m.StepsLeft = a - 1
	t = Fn25408(m, l0+728, 1, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+1228)) = t
	m.StepsLeft = a - 1
	v = Fn25408(m, l0+792, 2, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+1232)) = v
	m.StepsLeft = a - 1
	x = Fn25408(m, l0+856, 0, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+1236)) = x
	m.StepsLeft = a - 1
	z = Fn25408(m, l0+920, 0, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+1240)) = z
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 0 < B {
		goto b
	}
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+1244)) = uint8(C)
	c = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0+1220+c<<2)))
	D = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if D <= 0 {
		goto e
	}
	j = 0
	d = j
	f = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = 0
	if d < g {
		h = g
		goto d
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if E <= d {
		h = g
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(e)+12))
	G = *(*int32)(unsafe.Add(b, uint32(F+d<<2)))
	h = G
d:
	k = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if k != 0 {
		goto g
	}
	if f != 0 {
		goto h
	}
	l = 0
i:
	n = d + 1
	I = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if n < I {
		d = n
		f = l
		goto f
	}
h:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1244)))
	if J != 0 {
		goto b
	}
	o = c + 1
	if o != 6 {
		c = o
		goto c
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	i = c + 1
	if i == 6 {
		goto b
	}
	c = i
	goto c
g:
	if f == 0 {
		l = base.B2i32(k == 1)
		goto i
	}
	H = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+1244)) = uint8(H)
	m.StepsLeft = a
	return
}
func Fn25641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, n, u, v, w, x, g, y, z, h, A, B, C, D, E int32
	var F, G, H, i, o, I, f, d, J, p, e, K, j, L, k, N int32
	var q, r, O, s, P, Q, l int32
	_, _, _ = D, G, P
	t = m.G0
	c = t - 80
	m.G0 = c
	n = -1
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < u {
		l = n
		goto b
	}
	if l1 == 0 {
		goto f
	}
	if 0 <= l2 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	l = n
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return l
c:
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn26044(m, l0, 57560284, 57606680, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	h = Fn26044(m, l0, 57560284, 57602712, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+116))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, h, c+16, l3)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	i = c + 16
	o = c + 12
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if f < 0 {
		goto k
	}
	d = f >> 5
l:
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J <= 0 {
		goto m
	}
	q = d
n:
	r = q
o:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	s = r
p:
	m.StepsLeft = b - 1
	P = Fn23021(m, c+16)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = s
	goto b
g:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25677816
	m.StepsLeft = b - 1
	Fn23054(m, c+16, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
f:
	if l2 != 0 {
		goto h
	}
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25677816
	goto c
a:
	m.StepsLeft = b
	return 0
q:
	F = *(*int32)(unsafe.Add(a, uint32(z)+120))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, g, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	s = -1
	goto p
i:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	goto q
k:
	d = I
	goto l
m:
	p = 0
	if f&1|base.B2i32(l2 < p) == p {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	r = d
	goto o
t:
	if base.B2i32(l2 < d)|base.B2i32(d <= 0) != 0 {
		k = e
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f&2 != 0 {
		goto u
	}
	j = K
v:
	if j == e {
		k = e
		goto e
	}
	m.StepsLeft = b - 1
	Fn23280(m, e, j, d)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	k = L
e:
	m.StepsLeft = b - 1
	N = Fn23284(m, k, l2, d, l3)
	a = m.M
	b = m.StepsLeft
	q = N
	goto n
r:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e|base.B2i32(l2 == 0) != 0 {
		goto t
	}
	goto s
u:
	j = c + 22
	goto v
}
func Fn26223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, q, c, r, H, s, t, I, J, e, u, K, k, v, d, f int32
	var l, w, x, L, N, g, O, y, i, z, A, P, B, C, Q, D int32
	var R, n, S, h, E, F, T, j, o, U, p int32
	G = m.G0
	q = 16
	c = G - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = H - r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = 2
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	J = m.G0
	e = J - q
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b - 1
	u = Fn26094(m, I, c, t, e+12)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = K
d:
	m.G0 = e + 16
	v = l2 + s
	if k != v {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o + U
	p = l2
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
c:
	*(*int32)(unsafe.Add(a, _consts[17])) = u
	k = -1
	goto d
e:
	d = k
	f = c
	l = t
	w = v
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d < 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = base.B2i32(uint32(g) < uint32(d))
	if uint32(g) < uint32(d) {
		goto i
	}
	y = 0
j:
	i = f + y
	if uint32(g) < uint32(d) {
		goto k
	}
	z = 0
l:
	A = d - z
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A + P
	if uint32(g) < uint32(d) {
		goto m
	}
	B = 4
n:
	C = f + B
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Q - A
	D = w - d
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = l - O
	S = m.G0
	h = S - 16
	m.G0 = h
	E = -1
	if n < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	m.StepsLeft = b - 1
	F = Fn26094(m, R, i, n, h+12)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = T
b:
	m.G0 = h + 16
	if D != j {
		d = j
		f = i
		l = n
		w = D
		goto g
	}
	goto f
h:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L | 32
	if l == 2 {
		p = x
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = l2 - N
	goto a
i:
	y = 8
	goto j
k:
	z = g
	goto l
m:
	B = 12
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
	j = E
	goto b
p:
	*(*int32)(unsafe.Add(a, _consts[17])) = F
	j = E
	goto b
}
func Fn26231(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, e, z, A, B, C, f, i, c, g, D, E int32
	var j, F, G, H, I, k, l, J, K, d, n, o, L, N, p, O int32
	var P, Q, R, q, r, S, T, s int32
	var U, t, V, u int64
	_, _, _, _ = G, P, U, V
	h = 0
	if l0 == h {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if L == N {
		goto b
	}
	p = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, p)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
e:
	v = *(*int32)(unsafe.Add(a, _consts[154]))
	if v != 0 {
		goto f
	}
	e = h
g:
	z = *(*int32)(unsafe.Add(a, _consts[155]))
	if z != 0 {
		goto h
	}
	f = e
i:
	i = *(*int32)(unsafe.Add(a, _consts[156]))
	if i != 0 {
		goto j
	}
	o = f
k:
	m.StepsLeft = b
	return o
f:
	w = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	x = Fn26231(m, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = x
		goto g
	}
a:
	m.StepsLeft = b
	return 0
h:
	A = *(*int32)(unsafe.Add(a, _consts[155]))
	m.StepsLeft = b - 1
	B = Fn26231(m, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B | e
	goto i
j:
	c = i
	g = f
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D == E {
		d = g
		goto c
	}
	j = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, c, j, j)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if I == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != l {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = t
	d = g
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if n != 0 {
		c = n
		g = d
		goto l
	}
	o = d
	goto k
m:
	d = -1
	goto c
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	U = m.T0[J].(func(*base.Module, int32, int64, int32) int64)(m, c, base.I64_extend_i32_s(k-l), 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto o
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != r {
		goto p
	}
d:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = u
	m.StepsLeft = b
	return s
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	V = m.T0[S].(func(*base.Module, int32, int64, int32) int64)(m, l0, base.I64_extend_i32_s(q-r), 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn26339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, n, o, p, h, i, q, r, s, t, u, v, w, x int32
	var y, z, A, j, B, d, C, D, k int32
	var e, E, l float64
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 3 {
		j = l2
		goto c
	}
	if uint32(g) < 4 {
		j = l3
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch n - 3 {
	case 0:
		goto a
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	default:
		d = l3
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = d
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = D
l:
	m.StepsLeft = b
	return k + 28
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = j
	k = l1
	goto l
a:
	d = l2
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if A == 0 {
		d = l3
		goto b
	}
	goto a
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	c = y + 8
	goto d
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		d = l3
		goto b
	}
	goto a
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if t == 26 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn11884(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto m
	}
	if u == 0 {
		d = l3
		goto b
	}
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 1 < uint32(i) {
		goto a
	}
	if i == 0 {
		d = l3
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if q != 48 {
		goto a
	}
	d = l3
	goto b
f:
	e = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(e, e) != 0 {
		goto n
	}
	l = e
o:
	if base.F64_eq(l, float64(0)) != 0 {
		d = l3
		goto b
	}
	goto a
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto a
	}
	d = l3
	goto b
n:
	m.StepsLeft = b - 1
	Fn11859(m, 18)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		E = *(*float64)(unsafe.Add(a, uint32(c)))
		l = E
		goto o
	}
m:
	m.StepsLeft = b
	return 0
}
func Fn26478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, y, f, b, d, z, p, A, j, g, q, B, C, r, s, t int32
	var u, e, k, v, D, l, w, h, E, F, n, x, o int32
	i = 0
	if l1 < i {
		goto e
	}
	f = l1
f:
	if f <= 0 {
		o = i
		goto a
	}
	b = i
	d = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if z == 45 {
		goto g
	}
	if b != 0 {
		goto h
	}
	e = d
i:
	k = d + 1
	if k-l0 < f {
		b = e
		d = k
		goto b
	}
	v = k - e
	if v < 0 {
		goto j
	}
	l = v
k:
	if uint32(l2) < uint32(l-l3) {
		goto l
	}
	w = l
	h = e
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*int8)(unsafe.Add(c, uint32(h))))
	if uint32((E&223-65)&255) < 26 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if uint32((F-48)&255) <= 9 {
		goto c
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	y = Fn26286(m, l0)
	c = m.M
	a = m.StepsLeft
	f = y
	goto f
a:
	m.StepsLeft = a
	return o
g:
	if b == 0 {
		goto n
	}
	p = d - b
	if p < 0 {
		goto o
	}
	j = p
p:
	if uint32(l2) < uint32(j-l3) {
		goto q
	}
	g = b
	q = j
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*int8)(unsafe.Add(c, uint32(g))))
	if base.B2i32(uint32((B&223-65)&255) < 26) == 0 {
		goto s
	}
t:
	r = 1
	s = q - r
	if s != 0 {
		g = g + r
		q = s
		goto r
	}
	t = 0
	u = d + 1
	if u-l0 < f {
		b = t
		d = u
		goto b
	}
	o = t
	goto a
n:
	m.StepsLeft = a
	return 0
o:
	m.StepsLeft = a - 1
	A = Fn26286(m, b)
	c = m.M
	a = m.StepsLeft
	j = A
	goto p
q:
	m.StepsLeft = a
	return 0
u:
	m.StepsLeft = a
	return 0
s:
	C = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if 9 < uint32((C-48)&255) {
		goto u
	}
	goto t
h:
	e = b
	goto i
j:
	m.StepsLeft = a - 1
	D = Fn26286(m, e)
	c = m.M
	a = m.StepsLeft
	l = D
	goto k
l:
	m.StepsLeft = a
	return 0
d:
	o = n
	goto a
c:
	n = 1
	x = w - n
	if x != 0 {
		w = x
		h = h + n
		goto m
	}
	goto d
	goto d
}
func Fn26530(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, p, q, j, r, c, s, k, t, u, v, w, x, y int32
	var f, z, A, g, h, l, B, i, C, D int32
	var e int64
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	p = Fn9651(m, o, 8470491, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	c = m.T0[r].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	f = 0
b:
	if f == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = A - 16
	h = 0
	if g == h {
		i = h
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		i = h
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	i = B
d:
	if i != 0 {
		goto i
	}
e:
	m.StepsLeft = b - 1
	Fn2152(m, g, f, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	if j != 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(a, _consts[157]))
	if u == 0 {
		f = c
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[158]))
	if v == 0 {
		f = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[158]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = c
	goto b
l:
	m.StepsLeft = b - 1
	Fn12408(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
j:
	m.StepsLeft = b - 1
	k = Fn12619(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	if k == 0 {
		goto l
	}
	goto k
h:
	m.StepsLeft = b - 1
	Fn2686(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
i:
	m.StepsLeft = b - 1
	Fn2156(m, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn26580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, d, e, h, j, f, g, i, t, k, u int32
	var v, w, x, y, z, A, B, l, n, C, D int32
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	m.StepsLeft = b - 1
	r = Fn5593(m, l2, c+12, c+8, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	d = l0
	e = l1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = D
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	h = e - 1
	j = d + 4
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 160 <= uint32(f) {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(f)
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + 1
	d = j
	e = h
	goto c
e:
	g = 0
	i = l4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 96 {
		goto h
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if t != f {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = g - 96
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(u)
	n = k
	goto f
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = w
	m.StepsLeft = b - 1
	Fn5880(m, f, l3, l2)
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
	A = Fn5593(m, l2, c+12, c+8, h)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		d = j
		e = h
		goto c
	}
	goto b
i:
	g = g + 1
	i = i + 2
	goto g
}
func Fn26582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, d, e, h, j, f, g, i, t, k, u int32
	var v, w, x, y, z, A, B, l, n, C, D int32
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	m.StepsLeft = b - 1
	r = Fn5593(m, l2, c+12, c+8, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	d = l0
	e = l1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = D
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	h = e - 1
	j = d + 4
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 128 <= uint32(f) {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(f)
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + 1
	d = j
	e = h
	goto c
e:
	g = 0
	i = l4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 128 {
		goto h
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if t != f {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = g | 128
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(u)
	n = k
	goto f
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = w
	m.StepsLeft = b - 1
	Fn5880(m, f, l3, l2)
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
	A = Fn5593(m, l2, c+12, c+8, h)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		d = j
		e = h
		goto c
	}
	goto b
i:
	g = g + 1
	i = i + 2
	goto g
}
func Fn26622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, o, c, y, p, q, z, d, A, B, e, h, C, r, i, j int32
	var k, s, D, E, l, f, n, t, F, G, u, H, v, w, x int32
	g = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o != 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 2
c:
	m.StepsLeft = a - 1
	c = Fn9337(m, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = *(*int32)(unsafe.Add(b, uint32(c)+16))
	z = m.G0
	d = z - 256
	m.G0 = d
	switch l3 {
	case 0:
		goto a
	case 1:
		goto g
	default:
	}
	base.MemoryFill(m, d, int32(0), int32(256))
	i = l3
	j = l5
	k = l4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto i
	}
	f = p
	n = q
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d+t))))
	G = F + t
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(G)
	u = 1
	f = f + u
	n = n - u
	goto j
f:
	m.StepsLeft = a
	return 0
a:
	m.G0 = d + 256
	H = *(*int32)(unsafe.Add(b, uint32(c)+16))
	v = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if c != v {
		goto k
	}
l:
	g = H + g
	goto b
g:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l5))))
	e = p
	h = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if B == C {
		goto n
	}
o:
	r = 1
	e = e + r
	h = h - r
	goto m
n:
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(A)
	goto o
i:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	E = D - s
	*(*uint8)(unsafe.Add(b, uint32(d+s))) = uint8(E)
	l = 1
	i = i - l
	j = j + l
	k = k + l
	goto h
k:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = v
	w = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if w != 0 {
		goto p
	}
	x = l1
q:
	*(*int32)(unsafe.Add(b, uint32(x))) = c
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	goto l
p:
	x = w
	goto q
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	goto e
}
