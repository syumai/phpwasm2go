package p123

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p117"
	"unsafe"
)

func Fn38(m *base.Module, l0 int32, l1 int32) int64 {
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
	r = Fn46(m, h, l+8)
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
	Fn12131(m)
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
	Fn26038(m, o, 58774560, as)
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
	f = Fn42(m, g+-52, o)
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
	ae = Fn46(m, h, i+8)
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
	Y = Fn40(m, c)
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
	X = Fn40(m, c)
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
	base.MemoryCopy(m, u+58774568, int32(67163184), v)
	goto t
u:
	N = av
	goto v
w:
	m.StepsLeft = b - 1
	Fn47(m, d, 1, 2)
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
	Fn48(m, d, base.I64_extend_i32_u(P))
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
	Fn49(m, d, Q, R)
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
	Fn26300(m, aB)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	if w == 0 {
		B = 0
		goto B
	}
	m.StepsLeft = b - 1
	Fn26300(m, w)
	a = m.M
	b = m.StepsLeft
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	C = 0
	goto C
D:
	m.StepsLeft = b - 1
	Fn26300(m, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto E
F:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn26300(m, aD)
	a = m.M
	b = m.StepsLeft
	goto G
}
func Fn388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, b, z, h, i, A, B, j, C, k, D, E, l, n, o, e int32
	var f, F, G, H, p, I, q, r, s, t, d, J, K, L, N, u int32
	var O, v, P, w, Q, x, g int32
	_, _, _ = A, G, K
	y = m.G0
	b = y - 16
	m.G0 = b
	if l2 != 18 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	g = 0
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return g
c:
	if l2 != 6 {
		g = -1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	h = 7
	i = b + 8
	m.StepsLeft = c - 1
	A = Fn11965(m, i, h, 0)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = j + C
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(k)+19)) = D
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = 7
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f = e + n
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(F) <= uint32(f) {
		goto d
	}
	q = h
	r = l
e:
	if e != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f
	d = e + 8
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(J) <= uint32(d) {
		goto h
	}
	u = t
i:
	O = 41
	*(*uint8)(unsafe.Add(a, uint32(u+d+15))) = uint8(O)
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(d+v)+16)) = uint8(P)
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	Q = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Q&64 != 0 {
		goto j
	}
	x = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	g = 0
	goto b
a:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	G = Fn11965(m, i, f, 0)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = I
	r = p
	goto e
f:
	s = 16
	base.MemoryCopy(m, q+r+s, o+s, e)
	goto g
h:
	m.StepsLeft = c - 1
	K = Fn11965(m, b+8, d, 0)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = N
	goto i
j:
	x = 6
	goto k
}
func Fn487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, h, i, c, p, f, q, r, j, s, t, k, u, v, l int32
	var w, x, n, y, z, A, B, e int32
	var g int64
	o = m.G0
	d = o - 1040
	m.G0 = d
	h = l1
	i = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn9582(m, 1, 48)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = c
	f = -1
	m.StepsLeft = a - 1
	q = Fn596(m, l0, c, d+1024)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		e = f
		goto b
	}
	g = *(*int64)(unsafe.Add(b, uint32(d)+1024))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = g
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	switch j - 36 {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 8:
		e = f
		goto b
	case 6:
		goto g
	case 7, 9:
		goto h
	default:
	}
	if j == 58 {
		goto i
	}
	e = f
b:
	m.G0 = d + 1040
	m.StepsLeft = a
	return e
c:
	h = h - 1
	i = i + 4
	goto d
i:
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = g
	goto c
e:
	e = 0
	goto b
a:
	m.StepsLeft = a
	return 0
g:
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = g
	if g <= 0 {
		goto c
	}
	if base.B2i32(l4 < 1024) == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	n = Fn9582(m, base.I32_wrap_i64(g), 4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = n
	z = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	A = Fn487(m, l0, z, n, l3, l4+1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 0 {
		e = f
		goto b
	}
	goto c
f:
	if g < 0 {
		goto c
	}
	m.StepsLeft = a - 1
	l = Fn597(m, l0, base.I32_wrap_i64(g))
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l
	if l != 0 {
		goto c
	}
	e = f
	goto b
h:
	m.StepsLeft = a - 1
	s = Fn588(m, l0, d, 1024, d+1036)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		e = f
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+1036))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = base.I64_extend_i32_u(k)
	if l3 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	u = Fn9584(m, d, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = u
	goto c
j:
	m.StepsLeft = a - 1
	Fn673(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, p, q, r, s, d, t, e, u, f, v int32
	var w, x, y, z, A, g, B, h, C, D, E, F, G int32
	var i, H, I, J int64
	_ = y
	j = m.G0
	c = j - 16
	m.G0 = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[9])))
	if k != 42 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[10])))
	if H < 0 {
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	o = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[11])))
	I = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[10])))
	m.StepsLeft = b - 1
	p = Fn676(m, o, c, I)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if A == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	h = B - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12035(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E)+128)))
	if F != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9678(m, l2+81952, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r)+128)))
	if s != 1 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[12])))
	m.StepsLeft = b - 1
	y = Fn11485(m, x, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
f:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t != 10 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if f&65280 != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn12036(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
g:
	J = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto c
h:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, n, o, p, q, r, c, s, t, u, v, w, x, i, y int32
	var z, A, B, C, d, g, j, k, D, E, F, G, l, H, I, e int32
	_, _ = u, E
	if l0 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+77)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b
	return -1
d:
	f = l0 + 4
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if n == 1 {
		goto h
	}
	m.StepsLeft = b - 1
	E = Fn9428(m, h, 3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto e
h:
	m.StepsLeft = b - 1
	o = Fn11614(m, 8798139, 30)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto i
	}
	c = 0
j:
	if l1 == 0 {
		goto k
	}
l:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	u = Fn9428(m, t, 19)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w - 1
	goto b
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	q = Fn592(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
	goto j
m:
	if c == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = x + 11
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if y != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	B = Fn9574(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto p
	}
	j = c
q:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		goto r
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D + 1
	goto b
k:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+128)))
	if s == 0 {
		goto m
	}
	goto l
n:
	m.StepsLeft = b - 1
	z = Fn9524(m, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto o
p:
	j = g
	goto q
r:
	base.MemoryCopy(m, d+8, f, k)
	goto s
f:
	m.StepsLeft = b - 1
	Fn593(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if l != 0 {
		goto t
	}
u:
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+128)) = uint16(I)
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto g
t:
	m.StepsLeft = b - 1
	Fn9526(m, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	goto u
}
func Fn619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, h, s, f, t, u, v, i, w, j, k, x int32
	var d, y, l, z, A, B, g, C, n, e int32
	var D float64
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if p == 0 {
		goto e
	}
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	h = 1
	if base.B2i32(r != h)|base.B2i32(510 < uint32(l2-h)) != 0 {
		goto c
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < s {
		goto d
	}
	f = 0
	m.StepsLeft = b - 1
	t = Fn11849(m, l1, l2, c+12, c, f, f, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	switch t - 4 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
d:
	m.StepsLeft = b - 1
	k = Fn699(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	if 0 <= k {
		goto j
	}
	e = 2
a:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = e
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	if l2 != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if w&64 != 0 {
		goto k
	}
	j = 262
l:
	e = j
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if q == 0 {
		goto c
	}
	goto f
h:
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = D
	e = 5
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	e = 4
	goto a
b:
	m.StepsLeft = b
	return
k:
	j = 6
	goto l
i:
	if 2 <= uint32(l2) {
		goto m
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	B = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[14])))
	g = B
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if C&64 != 0 {
		goto o
	}
	n = 262
p:
	e = n
	goto a
m:
	m.StepsLeft = b - 1
	d = Fn9577(m, l2, 1, 24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if l2 != 0 {
		goto q
	}
r:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+l))) = uint8(z)
	g = d
	goto n
q:
	base.MemoryCopy(m, l, l1, l2)
	goto r
o:
	n = 6
	goto p
}
func Fn681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, g, p, q, r, d, s, t, u, e, v, j, f, w, k int32
	var h, x, l, y, z, A, B, C, D, i int32
	var n, E int64
	_ = C
	o = m.G0
	c = o - 32
	m.G0 = c
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	g = Fn612(m, l2, c+12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto e
	}
	l = 2
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
g:
	m.StepsLeft = b - 1
	Fn9526(m, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if z == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	C = Fn11486(m, B, c+16)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
i:
	i = 0
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
d:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if q == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn9678(m, l3, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = -1
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	i = -1
	goto c
e:
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if s == 21 {
		goto k
	}
	m.StepsLeft = b - 1
	f = Fn9574(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	if d == k {
		h = f
		goto b
	}
	base.MemoryCopy(m, f+16, g, d)
	h = f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d)+16)) = uint8(x)
	l = 262
	goto f
k:
	m.StepsLeft = b - 1
	t = Fn680(m, c+16, g, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn9574(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	j = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	if d == j {
		h = e
		goto b
	}
	base.MemoryCopy(m, e+16, g, d)
	h = e
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	E = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = E
	goto i
}
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, p, q, r, s, t, u, v, i, w, x, y, e, f int32
	var j, z, g, A, B, C, D, E, k, l, F, G, H, I, h int32
	var n, J int64
	_ = H
	o = m.G0
	c = o - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	p = Fn604(m, l2, c+44)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 0 <= p {
		goto c
	}
d:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if t == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9678(m, l3, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = -1
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return h
f:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v + i
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = x
	f = y
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if F == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	H = Fn11486(m, G, c+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
j:
	h = 0
	goto b
a:
	m.StepsLeft = b
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	s = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if r == s {
		goto f
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	h = -1
	goto b
h:
	j = e + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if z != 0 {
		goto k
	}
l:
	e = e + (w<<(uint(i)%32)&8 ^ 24)
	f = f - 1
	goto g
k:
	m.StepsLeft = b - 1
	g = Fn612(m, l2, c+40)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g != 0 {
		goto m
	}
	k = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	l = k
n:
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn619(m, l2, g, B, c+8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9526(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = E
	goto n
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto j
}
func Fn1113(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, p, q, d, h, r, i, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, e, j, H, k, I, g, J, K, L int32
	var f, l, N, n, O, P int32
	var Q int64
	_ = J
	c = l0 - 83312
	m.StepsLeft = a - 1
	Fn1116(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn505(m, c, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	d = *(*int32)(unsafe.Add(b, uint32(q)+116))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if h&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	i = r - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = i
	if i != 0 {
		goto b
	}
	if h&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn9526(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn577(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn581(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn9526(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn11497(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[15])))
	m.StepsLeft = a - 1
	Fn11497(m, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn9526(m, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[15])))
	m.StepsLeft = a - 1
	Fn9526(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[16])))
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if j&64 != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(e)))
	k = H - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn9526(m, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[17])))
	if g == 0 {
		goto d
	}
	Q = *(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[18])))
	if base.B2i32(Q == 0) == 0 {
		goto g
	}
	f = g
h:
	l = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if l&64 != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(b, uint32(f)))
	n = N - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = n
	if n != 0 {
		goto d
	}
	if l&128 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn9526(m, f)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn11814(m, l0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn26300(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	Fn26300(m, e)
	b = m.M
	a = m.StepsLeft
	goto c
g:
	m.StepsLeft = a - 1
	J = Fn11493(m, 75658436, g)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[17])))
	f = L
	goto h
i:
	m.StepsLeft = a - 1
	Fn26300(m, f)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn1138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, G, v, e, w, Y, H, k, x, Z, aa, l, y, ab, ac int32
	var n, ad, I, J, ae, z, af, ag, ah, ai, aj, ak, K, al, L, am int32
	var N, an, ao, o, d, A, B, g, ap, h, p, O, i, aq, q, ar int32
	var as, P, at, C, f, D, au, Q, r, E, av, aw, s, F, ax, ay int32
	var t, R, u, az, aA, aB, aC, aD, aE, aF, S, T, aG, U, aH, aI int32
	var aJ, aK, aL, V, W, aM, aN, j int32
	_, _ = aj, aD
	X = m.G0
	c = X - 16
	m.G0 = c
	G = c + 12
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e) < uint32(v) {
		goto k
	}
	w = e
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = Y & 4
	if H != 0 {
		goto m
	}
	l = e
	y = e*24 + 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == w {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+y))))
	if ac != 0 {
		n = l
		goto g
	}
	l = l + 1
	y = y + 24
	goto n
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
h:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = L
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = l3 + 24
	m.StepsLeft = b - 1
	an = Fn707(m, am, N, l3+28)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = an
	o = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	A = 0
	if A < d {
		goto o
	}
	B = A
p:
	g = A
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != B {
		goto r
	}
	h = B
s:
	if d == h {
		goto i
	}
	p = h + 1
	if p < d {
		goto t
	}
	O = p
u:
	i = p
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i < d {
		goto w
	}
	q = O
x:
	if base.B2i32(d == q)|base.B2i32(q == p) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ar = Fn500(m, o+h+1, q+(h^-1))
	a = m.M
	b = m.StepsLeft
	P = ar
y:
	at = P & 16383
	*(*uint16)(unsafe.Add(a, uint32(l3)+36)) = uint16(at)
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(f) < uint32(C) {
		goto z
	}
	D = f
A:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = au & 4
	if Q != 0 {
		goto B
	}
	s = f
	F = f*24 + 8
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == D {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+F))))
	if ay != 0 {
		t = s
		goto j
	}
	s = s + 1
	F = F + 24
	goto C
D:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = al
	L = K + 16
	goto h
E:
	ai = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	aj = Fn10158(m, ai, 8544665, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	j = -1
	goto b
F:
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	m.StepsLeft = b - 1
	ag = Fn9304(m, l3, 22, 8766231, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = ag
	L = l3
	goto h
e:
	switch z - 1 {
	case 0:
		goto D
	case 1:
		goto F
	default:
		goto E
	}
k:
	w = v
	goto l
c:
	z = 3
	goto e
g:
	if uint32(v) <= uint32(n) {
		goto c
	}
	if H != 0 {
		goto G
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = ad + n*24
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if J != 0 {
		goto H
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
I:
	z = 2
	goto e
m:
	k = e
	x = e<<4 | 8
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == w {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+x))))
	if aa != 0 {
		n = k
		goto g
	}
	k = k + 1
	x = x + 16
	goto J
G:
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	goto I
H:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = J
	z = 1
	goto e
a:
	m.StepsLeft = b
	return 0
o:
	B = d
	goto p
K:
	m.StepsLeft = b - 1
	as = Fn500(m, o, d)
	a = m.M
	b = m.StepsLeft
	P = as
	goto y
i:
	goto K
L:
	g = g + 1
	goto q
r:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+g))))
	if ap != 123 {
		goto L
	}
	h = g
	goto s
t:
	O = d
	goto u
M:
	i = i + 1
	goto v
w:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+i))))
	if aq != 125 {
		goto M
	}
	q = i
	goto x
f:
	if u == 0 {
		goto N
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = l3 + 40
	m.StepsLeft = b - 1
	T = Fn704(m, aF, u, S, l3+44)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+48)) = T
	U = 0
	aH = *(*int32)(unsafe.Add(a, _consts[20]))
	if aH == U {
		j = U
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if aI != 0 {
		goto O
	}
	V = T
P:
	W = -1
	if V == 0 {
		j = W
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	Fn9526(m, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	j = W
	goto b
z:
	D = C
	goto A
d:
	u = 0
	goto f
j:
	if uint32(C) <= uint32(t) {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Q != 0 {
		goto Q
	}
	u = R + t*24
	goto f
B:
	r = f
	E = f<<4 | 8
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == D {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+E))))
	if aw != 0 {
		t = r
		goto j
	}
	r = r + 1
	E = E + 16
	goto R
Q:
	u = R + t<<4
	goto f
N:
	az = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if az != 0 {
		goto S
	}
T:
	aC = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	aD = Fn10158(m, aC, 8544665, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	j = -1
	goto b
S:
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn9526(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto T
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	m.StepsLeft = b - 1
	Fn9526(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	V = aL
	goto P
}
func Fn1462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, B, c, f, n, C, g, D, E, o, p, F, h, i, G, q int32
	var r, H, I, s, t, u, v, w, x, y, z, J, K, j, A, L int32
	var k, d, N, O, P, Q, R, S, T, e int32
	l = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 6379
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(f) {
		goto f
	}
	if f == 0 {
		k = l
		goto b
	}
	g = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if D == 6 {
		goto g
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn9631(m, g, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p != 0 {
		h = p
		goto d
	}
	s = g
	t = o
	u = 4
h:
	v = u
	w = s
	x = t
	y = 9
i:
	z = 0
	m.StepsLeft = a - 1
	Fn9614(m, y, x, z, v, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = z
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a - 1
	d = Fn1405(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if O == 2 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn1406(m, d, 8881408, 2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1406(m, d, 8910433, 3)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = d
	goto c
e:
	if uint32(j) < 65536 {
		k = h
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	A = 0
	m.StepsLeft = a - 1
	Fn9113(m, A, 2, 8765978, c)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = A
	goto c
k:
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = K
	goto e
f:
	n = 0
	m.StepsLeft = a - 1
	Fn9613(m, n, 2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		v = n
		w = 0
		x = l
		y = 1
		goto i
	}
a:
	m.StepsLeft = a
	return 0
d:
	if f != 2 {
		k = h
		goto b
	}
	i = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if G == 4 {
		goto l
	}
	r = 2
	m.StepsLeft = a - 1
	H = Fn9638(m, i, c+12, r)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto k
	}
	s = i
	t = r
	u = 0
	goto h
g:
	E = *(*int32)(unsafe.Add(b, uint32(g)))
	h = E
	goto d
l:
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = q
	j = q
	goto e
j:
	m.StepsLeft = a - 1
	Fn1408(m, d, k)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1409(m, d, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = d
	goto c
}
func Fn1464(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c, S, T, U, V, W, d, X, Y, f, Z, aa, ab, ac, ad int32
	var ae, e, z, A, B, g, h, i, j, af, ag, C, D, k, l, E int32
	var F, G, n, o, p, q, ah, ai, H, I, r, J, aj, s, t, K int32
	var L, u, v, w, x, ak, al, N, O, y, am, an, ao, P, ap, Q int32
	var aq, ar float64
	R = m.G0
	c = R - 16
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch T - 4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
a:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ao) <= uint32(S) {
		goto k
	}
	Q = 0
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return Q
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if X <= 57 {
		goto m
	}
	e = d
n:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z != 4 {
		s = e
		t = z
		goto c
	}
	A = e + 16
	B = 8671531
	if A == B {
		goto o
	}
	g = A
	h = B
	i = 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto q
	}
	j = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[21]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[21]))))
	if C == D {
		g = g + j
		h = h + j
		i = i - j
		goto p
	}
	k = C - D
d:
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if E != 4 {
		s = l
		t = E
		goto c
	}
	F = l + 16
	G = 8671536
	if F == G {
		goto r
	}
	n = F
	o = G
	p = 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto t
	}
	q = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[21]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[21]))))
	if H == I {
		n = n + q
		o = o + q
		p = p - q
		goto s
	}
	r = H - I
f:
	if r == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	s = J
	t = aj
c:
	if t != 3 {
		goto a
	}
	K = s + 16
	L = 8671537
	if K == L {
		goto u
	}
	u = K
	v = L
	w = 3
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto w
	}
	x = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[21]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[21]))))
	if N == O {
		u = u + x
		v = v + x
		w = w - x
		goto v
	}
	y = N - O
g:
	if y != 0 {
		goto a
	}
e:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn1408(m, l0, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto a
i:
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn1416(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
h:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn1409(m, l0, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
m:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = 0
	m.StepsLeft = b - 1
	Z = Fn11849(m, d+16, Y, c+12, c, f, f, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	switch Z - 4 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = ae
	goto n
y:
	ar = *(*float64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1416(m, l0, ar)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
x:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1409(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
o:
	k = 0
	goto d
q:
	k = 0
	goto d
r:
	r = 0
	goto f
t:
	r = 0
	goto f
u:
	y = 0
	goto g
w:
	y = 0
	goto g
k:
	P = 0
	m.StepsLeft = b - 1
	Fn9113(m, P, 2, 9037042, P)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	Q = -1
	goto l
}
func Fn1962(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn11437(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	d = 10332176
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	s = Fn11437(m)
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
	Fn9665(m, f, 8432848, 3, base.B2i32(u != 0))
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*float32)(unsafe.Add(b, uint32(d+8)))
	m.StepsLeft = a - 1
	Fn9663(m, f, 8459099, 6, base.I32_trunc_sat_f32_s(L))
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
	Fn9664(m, c+16, 8768975, 11)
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
	A = Fn26286(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn11433(m, z, h, A)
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
	I = Fn11485(m, k, c+16)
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
	Fn9612(m)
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
	Fn9668(m, f, 8768975, 11, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	B = Fn11437(m)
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
	D = Fn26286(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9670(m, l1, i, D, c)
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
func Fn2011(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn9614(m, s, q, r, o, p)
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
	az = Fn2024(m, D, E)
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
	Fn9613(m, G, G)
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
	au = *(*int32)(unsafe.Add(a, _consts[22]))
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
	al = *(*int32)(unsafe.Add(a, _consts[22]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[22]))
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
	ay = Fn2024(m, E, D)
	a = m.M
	b = m.StepsLeft
	ae = ay
	goto o
}
func Fn2186(m *base.Module, l0 int32, l1 int32) {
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
	Fn9614(m, k, o, 0, n, l)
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
	e = Fn11433(m, B, 8625157, 3)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	E = Fn10158(m, D, 8830703, 0)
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
	Fn9613(m, i, i)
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
	Fn12111(m, q, 8600141, q)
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
	f = Fn15266(m, r+16, G)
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
	d = Fn15020(m, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn15221(m, f)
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
	T = *(*int32)(unsafe.Add(a, _consts[24]))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn9743(m, T, U, 8769354, 2, d+588, V)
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
	I = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	J = Fn10158(m, I, 8599770, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
k:
	P = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	Q = Fn10158(m, P, 8599770, 0)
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
func Fn2206(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn9651(m, z, 8534221, c)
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
	g = Fn9574(m, C+1)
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
	Fn16632(m, p)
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
	Fn2199(m)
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
	d = Fn18151(m, g, r-f)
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
	n = Fn18195(m, L)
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
	h = Fn16238(m, n, o, o, o)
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
	T = Fn15539(m, 58524336, d+4, Q, R, h)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(h)+20))
	m.StepsLeft = a - 1
	Fn16714(m, V)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16240(m, h)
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
	Fn15199(m, d)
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
	Fn9113(m, l, 2, 8924264, l)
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
	Fn2199(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn9113(m, u, 2, 8924278, u)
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
	Fn2199(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn9113(m, v, 2, 8406312, v)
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
	Fn9526(m, g)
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
func Fn2215(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, v, Q, w, R, x, c, y, k, d, g, S, z, A, l, n int32
	var B, C, T, U, D, h, E, i, F, V, W, G, X, o, H, Y int32
	var I, J, K, Z, p, q, r, s, t, aa, f, j, u, ab, L, ac int32
	var N, ad, O, ae, P, af, ag, ah, ai int32
	_ = ag
	e = 0
	v = 1
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Q != v {
		goto f
	}
	c = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 8 {
		goto g
	}
	G = y
h:
	if G&255 == 6 {
		goto i
	}
	o = 1
	m.StepsLeft = a - 1
	H = Fn9631(m, c, o)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if H == 0 {
		goto j
	}
	I = H
k:
	f = 0
	j = I
b:
	m.StepsLeft = a - 1
	u = Fn2280(m, f, j, 1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if u == 0 {
		goto l
	}
	if f == 0 {
		P = u
		goto e
	}
	m.StepsLeft = a - 1
	N = Fn18216(m, u)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if N != 0 {
		P = N
		goto e
	}
	O = 0
	m.StepsLeft = a - 1
	Fn9113(m, O, 2, 8782017, O)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9614(m, q, s, p, t, r)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	w = 1
	m.StepsLeft = a - 1
	Fn9613(m, w, w)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		x = 0
		p = x
		q = v
		r = e
		s = e
		t = x
		goto c
	}
a:
	m.StepsLeft = a
	return
j:
	J = 0
	K = *(*int32)(unsafe.Add(b, _consts[25]))
	if K == J {
		goto m
	}
	Z = *(*int32)(unsafe.Add(b, uint32(K)+4))
	p = Z + 16
	q = 5
	r = c
	s = o
	t = 0
	goto c
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	d = *(*int32)(unsafe.Add(b, _consts[25]))
	if d == 0 {
		f = k
		j = e
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(k)+16))
	if g == d {
		f = k
		j = e
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if S&1 != 0 {
		goto n
	}
	D = g
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(D)+8))
	E = base.B2i32(h == d)
	if h == d {
		i = E
		goto d
	}
	if h != 0 {
		D = h
		goto o
	}
	i = E
d:
	F = i
p:
	if F != 0 {
		goto q
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	G = W
	goto h
n:
	z = *(*int32)(unsafe.Add(b, uint32(g)+272))
	if z == 0 {
		goto r
	}
	A = z + 1
	l = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = A - 1
	B = 0
	C = base.B2i32(n != B)
	if n == B {
		i = C
		goto d
	}
	T = *(*int32)(unsafe.Add(b, uint32(g)+288))
	U = *(*int32)(unsafe.Add(b, uint32(T+l)))
	if U != d {
		A = n
		l = l + 4
		goto s
	}
	i = C
	goto d
r:
	F = 0
	goto p
q:
	V = *(*int32)(unsafe.Add(b, uint32(c)))
	f = V
	j = e
	goto b
i:
	X = *(*int32)(unsafe.Add(b, uint32(c)))
	I = X
	goto k
m:
	p = J
	q = 9
	r = c
	s = o
	t = 34
	goto c
l:
	L = 0
	m.StepsLeft = a - 1
	Fn9113(m, L, 2, 8772845, L)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
e:
	af = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	ag = Fn9660(m, l1, af)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(ai-8))) = P
	m.StepsLeft = a
	return
}
func Fn2289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, z, A, e, o, i, j, p, q, r, k, s, t, B, C, D int32
	var E, F, G, f, H, u, I, d, J, v, c, K, L, N, w, x int32
	var O, P, g, Q, R, y, S, h, T, U, V, l int32
	_ = U
	n = 0
	if l0 != 0 {
		goto g
	}
	A = m.G0
	e = A - 4096
	m.G0 = e
	o = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if uint32(o) < 8 {
		goto b
	}
	i = l1 + 16
	j = 8998771
	p = 7
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if q == r {
		goto i
	}
	t = q - r
j:
	if t != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	B = Fn2288(m, l1, e, 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		l = n
		goto c
	}
	m.StepsLeft = a - 1
	D = Fn15258(m, e, 8566433)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
k:
	if f == 0 {
		goto l
	}
	u = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	J = *(*int32)(unsafe.Add(b, _consts[26]))
	v = *(*int32)(unsafe.Add(b, _consts[27]))
	m.StepsLeft = a - 1
	c = Fn15127(m, 58640284)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
n:
	g = 0
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	if g == 0 {
		h = u
		goto e
	}
	m.StepsLeft = a - 1
	Q = Fn17315(m, 9949, 8847756, f, d+12, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if Q != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn18208(m, y)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = u
e:
	m.G0 = d + 16
	if h == 0 {
		goto p
	}
f:
	m.StepsLeft = a - 1
	U = Fn15221(m, f)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = h
c:
	m.G0 = e + 4096
	m.StepsLeft = a
	return l
g:
	z = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	m.StepsLeft = a
	return z
b:
	m.StepsLeft = a - 1
	F = Fn15266(m, l1+16, o)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = F
	goto k
i:
	k = 1
	s = p - k
	if s != 0 {
		i = i + k
		j = j + k
		p = s
		goto h
	}
	t = 0
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	Fn2199(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = n
	goto c
m:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = J
	L = *(*int32)(unsafe.Add(b, uint32(c)+56))
	m.StepsLeft = a - 1
	Fn17010(m, L, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = w
	if v == w {
		g = c
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn17020(m, v)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = x
	if x != 0 {
		g = c
		goto d
	}
	m.StepsLeft = a - 1
	Fn15122(m, c, 58640284)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto n
o:
	h = y
	goto e
p:
	m.StepsLeft = a - 1
	Fn2199(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, o, p, q, h, r, s, t, i, u, v, j, w, x, k, y int32
	var z, A, B, g, d, C, e, D, l, E, c int32
	var n int64
	var F float64
	f = 1
	m.StepsLeft = a - 1
	o = Fn14088(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	switch o - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	case 4:
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn14085(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	g = j
c:
	m.StepsLeft = a - 1
	d = Fn14086(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn9574(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l3))) = e
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(d+l))) = uint8(E)
	c = 262
b:
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = c
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	i = Fn13994(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i == 0 {
		goto j
	}
	g = i
	goto c
e:
	m.StepsLeft = a - 1
	F = Fn14087(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(l3))) = F
	c = 5
	goto b
d:
	m.StepsLeft = a - 1
	n = Fn13974(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if uint64(n-2147483648) <= 18446744069414584319 {
		goto k
	}
	*(*uint32)(unsafe.Add(b, uint32(l3))) = uint32(n)
	c = 4
	goto b
a:
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	h = Fn13994(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		g = h
		goto c
	}
	m.StepsLeft = a - 1
	Fn2441(m, l0, 7, 8395827, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = f
	goto b
j:
	m.StepsLeft = a - 1
	Fn2441(m, l0, 7, 8395827, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = f
	goto b
g:
	if l1 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = x
m:
	m.StepsLeft = a - 1
	y = Fn14163(m, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 7 {
		goto n
	}
	B = *(*int32)(unsafe.Add(b, _consts[13]))
	*(*int32)(unsafe.Add(b, uint32(l3))) = B
	c = 6
	goto b
l:
	k = 0
	goto m
n:
	m.StepsLeft = a - 1
	Fn2441(m, l0, 7, 8395827, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = f
	goto b
h:
	base.MemoryCopy(m, l, g, d)
	goto i
}
func Fn2473(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, A, n, B, C, e, D, E, o, F, c, p, G, q, f, r int32
	var j, g, H, h, s, t, u, i, I, J, K, k, v, w, x, L int32
	var y, N, l, z, O, P, Q int32
	var R int64
	d = 0
	A = m.G0
	n = A - 16
	m.G0 = n
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if D != 0 {
		goto e
	}
f:
	o = 0
	m.StepsLeft = b - 1
	Fn12111(m, o, 8787561, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9612(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if c == 0 {
		goto h
	}
	q = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if 0 < q {
		goto i
	}
	x = d
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)+224))
	y = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if L&(x^y)^y != 0 {
		goto k
	}
l:
	l = e - 4
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e-8))))
	if E != 0 {
		goto g
	}
	goto f
h:
	p = 0
	m.StepsLeft = b - 1
	Fn12111(m, p, 8787401, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	f = d
	r = q
	j = d
	g = d
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+100))
	h = H + j
	s = h + 16
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if t&4 == 0 {
		i = g
		goto c
	}
	R = *(*int64)(unsafe.Add(a, uint32(h)))
	if 1 < uint64(R) {
		i = g
		goto c
	}
	if 30 < uint32(f) {
		goto p
	}
	u = int32(1) << (uint(f) % 32)
q:
	i = u | g
c:
	if t&36864 == 0 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn14045(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	k = K
t:
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(v)
	w = f + v
	if w < base.I32_extend16_s(k) {
		f = w
		r = k
		j = j + 40
		g = i
		goto o
	}
	x = i
	goto j
p:
	u = -2147483648
	goto q
r:
	I = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if I == 0 {
		k = r
		goto t
	}
	goto s
k:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+152)) = uint8(N)
	goto l
m:
	m.StepsLeft = b - 1
	Fn11497(m, z)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn9571(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto n
}
func Fn2575(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn2629(m, l0, a+44, a+40, a+36)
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
	p = Fn2629(m, l1, a+32, a+28, a+24)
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
	u = Fn2609(m, a+20, a+12, r, s, t)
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
	z = Fn2609(m, a+16, a+8, w, x, y)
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
	Fn12115(m, 8817474, a)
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
	E = Fn2631(m, g, h, k, 1)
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
	Fn2646(m, a+20)
	b = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = c - 1
	Fn2646(m, a+16)
	b = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2795(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, Z, aa, ab, v, D, E, ac, ad, ae, F, G, af, ag, ah int32
	var H, I, J, d, e, l, ai, K, n, w, o, aj, L, p, x, q int32
	var ak, y, r, z, s, al, N, O, f, g, j, am, t, A, an, P int32
	var Q, R, S, B, T, C, h, i, u, U, ao, V, W, k, ap, aq int32
	var ar, as, at, X, au, av, aw int32
	Y = m.G0
	c = Y - 32
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	aa = Fn9651(m, Z, 8534221, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = v - 16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(v-12)))
	if G == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G)+24)))
	if af != 2 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ag == 13 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(H) < 3 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = H + I
	d = I
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J-3) < uint32(d) {
		goto c
	}
	e = J - 2 - d
	l = 0
	if base.B2i32(d&3 == l)|base.B2i32(e == l) == l {
		goto j
	}
	f = d
	g = e
	j = base.B2i32(e != l)
e:
	if j == 0 {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(93 == am)|base.B2i32(uint32(g) < 4) == 0 {
		goto k
	}
	T = f
	C = g
l:
	if C == 0 {
		goto f
	}
	h = T
	i = C
d:
	u = h
	U = i
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 93 == ao {
		goto n
	}
	V = 1
	W = U - V
	if W != 0 {
		u = u + V
		U = W
		goto m
	}
f:
	k = 0
o:
	if k == 0 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ap == 62 {
		goto p
	}
q:
	d = k + 1
	goto i
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	ac = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8860104, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
c:
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	X = Fn12434(m, F, as, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if X == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3183(m, X, l1, D)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = b - 1
	Fn2685(m, 9, 8477260, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn2685(m, 5, 8590512, 1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ai == 93 {
		goto t
	}
	K = 1
	n = e - K
	w = 0
	o = d + K
	if base.B2i32(o&3 == w)|base.B2i32(n == w) != 0 {
		f = o
		g = n
		j = base.B2i32(n != w)
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aj == 93 {
		h = o
		i = n
		goto d
	}
	L = 2
	p = e - L
	x = 0
	q = d + L
	if base.B2i32(q&3 == x)|base.B2i32(p == x) != 0 {
		f = q
		g = p
		j = base.B2i32(p != x)
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ak == 93 {
		h = q
		i = p
		goto d
	}
	y = 3
	r = e - y
	z = 0
	s = d + y
	if base.B2i32(s&y == z)|base.B2i32(r == z) != 0 {
		f = s
		g = r
		j = base.B2i32(r != z)
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if al == 93 {
		h = s
		i = r
		goto d
	}
	N = 4
	O = e - N
	f = d + N
	g = O
	j = base.B2i32(O != 0)
	goto e
t:
	h = d
	i = e
	goto d
k:
	t = f
	A = g
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	P = an ^ 1566399837
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		h = t
		i = A
		goto d
	}
	R = 4
	S = t + R
	B = A - R
	if 3 < uint32(B) {
		t = S
		A = B
		goto u
	}
	T = S
	C = B
	goto l
n:
	k = u
	goto o
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if aq == 93 {
		goto s
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn2686(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn12430(m, g)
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
	v = Fn12433(m, g, l+16, S)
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
	Fn2964(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn2965(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[28]))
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
	Fn2964(m)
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
	q = Fn12433(m, g, i+16, C)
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
	I = Fn2962(m, l0, c, d, 0, g)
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
	Fn12447(m, e)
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
	Fn2686(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
r:
	m.StepsLeft = b - 1
	Fn12447(m, d)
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
func Fn3236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(b, _consts[13]))
	d = l1 + 16
	if d == 0 {
		goto k
	}
	k = 1
	m.StepsLeft = a - 1
	e = Fn12253(m, d, -1, k)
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
	aF = Fn12396(m, d, l3)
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
	V = 8630059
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
	u = 8496723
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
	A = 8997074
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
	l = Fn12253(m, N, -1, L)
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
	p = 8753306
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
	aQ = Fn12619(m, d)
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
	D = 8997074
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
	ay = 8496723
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
	ad = 8496723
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
	G = 8496723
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
func Fn3377(m *base.Module, l0 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(b, _consts[29]))
	K = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if K == c {
		goto j
	}
	m.StepsLeft = a - 1
	as = Fn2698(m, K, ar)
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
	N = int32(*(*uint8)(unsafe.Add(b, _consts[30])))
	if base.B2i32(k == 0)|base.B2i32(k != N) != 0 {
		p = k
		q = N
		goto c
	}
	l = e + 1
	n = 8425818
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
	au = *(*int32)(unsafe.Add(b, _consts[29]))
	m.StepsLeft = a - 1
	av = Fn2699(m, l0, au)
	b = m.M
	a = m.StepsLeft
	y = av
d:
	if y != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Y = Fn12481(m, l0, 8400008)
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
	aA = *(*int32)(unsafe.Add(b, _consts[29]))
	m.StepsLeft = a - 1
	aB = Fn2699(m, l0, aA)
	b = m.M
	a = m.StepsLeft
	C = aB
f:
	if C != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	ah = Fn12481(m, l0, 8798103)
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
	aG = *(*int32)(unsafe.Add(b, _consts[29]))
	m.StepsLeft = a - 1
	aH = Fn2699(m, l0, aG)
	b = m.M
	a = m.StepsLeft
	G = aH
h:
	if G != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	aq = Fn12481(m, l0, 8723290)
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
	aL = Fn2719(m, J, 8694138)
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
	P = int32(*(*uint8)(unsafe.Add(b, _consts[31])))
	if base.B2i32(r == 0)|base.B2i32(r != P) != 0 {
		v = r
		w = P
		goto i
	}
	s = e + 1
	t = 8836915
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
	z = 8400008
	A = aw
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[21]))))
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
	D = 8798103
	E = aC
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[21]))))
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
	H = 8723290
	I = aI
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[21]))))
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
func Fn3416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, r, s, t, u, e, y, z, d, k, l, c, n, A int32
	var v, B, w, o, f, p, C, x, D, g, E, q, F int32
	h = l0
	i = l1
	j = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if i != 0 {
			r = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
			if r != 0 {
				s = 1
			} else {
				s = 4
			}
			if r == 126 {
				t = 2
			} else {
				t = s
			}
			u = 1
			h = h + u
			i = i - u
			j = j + t
			continue
		}
		break
		break
	}
	m.StepsLeft = a - 1
	e = Fn9574(m, (j+4)&-8+24)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		m.StepsLeft = a
		return 0
	}
	z = 126
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(z)
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	d = e + 16
	k = l0
	l = l1
	c = 1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if l != 0 {
			n = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
			if n != 0 {
				if n != 126 {
					o = n
					f = c
				} else {
					A = 92
					*(*uint8)(unsafe.Add(b, uint32(c+d))) = uint8(A)
					o = 126
					f = c + 1
				}
			} else {
				v = c + d
				B = 30812
				*(*uint16)(unsafe.Add(b, uint32(v))) = uint16(B)
				w = 48
				*(*uint8)(unsafe.Add(b, uint32(v+2))) = uint8(w)
				o = w
				f = c + 3
			}
			*(*uint8)(unsafe.Add(b, uint32(f+d))) = uint8(o)
			p = 1
			k = k + p
			l = l - p
			c = f + p
			continue
		}
		break
		break
	}
	C = 126
	*(*uint8)(unsafe.Add(b, uint32(c+d))) = uint8(C)
	x = c + 1
	if l2&8 != 0 {
		D = 105
		*(*uint8)(unsafe.Add(b, uint32(x+d))) = uint8(D)
		g = c + 2
	} else {
		g = x
	}
	if l2&1024 != 0 {
		E = 109
		*(*uint8)(unsafe.Add(b, uint32(g+d))) = uint8(E)
		q = g + 1
	} else {
		q = g
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = q
	F = 0
	*(*uint8)(unsafe.Add(b, uint32(q+d))) = uint8(F)
	m.StepsLeft = a
	return e
}
func Fn3506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, f, l, n, o, i, g, p, q, r, e int32
	var j, s, t, b, h int64
	k = m.G0
	d = k - 32
	m.G0 = d
	j = 4294967295
	if base.B2i32(18446744067267100673 < uint64(l4-j))&base.B2i32(18446744067267100674 <= uint64(l3-j)) == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l4 == 0 {
		b = l3
		goto a
	}
	switch i&7 - 1 {
	case 0:
		goto d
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
	default:
	}
	b = l3 & l4
a:
	g = 1
	h = b ^ base.I64_extend_i32_s(base.I32_extend8_s(i<<(uint(g)%32))>>7)
	if 4294967295 <= h {
		goto k
	}
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(h)
	e = 0
b:
	m.G0 = d + 32
	m.StepsLeft = c
	return e
c:
	f = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if l&f == 0 {
		e = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l4
	*(*int64)(unsafe.Add(a, uint32(d))) = l3
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = c - 1
	Fn26240(m, n, 9082716, d)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = f
		goto b
	}
l:
	m.StepsLeft = c
	return 0
j:
	t = base.I64_rem_s(l3, l4)
	b = t
	goto a
i:
	s = base.I64_div_s(l3, l4)
	b = s
	goto a
h:
	b = l3 * l4
	goto a
g:
	b = l3 - l4
	goto a
f:
	b = l3 + l4
	goto a
e:
	b = l3 ^ l4
	goto a
d:
	b = l3 | l4
	goto a
k:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if p&1 == 0 {
		e = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	q = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = c - 1
	Fn26240(m, q, 9082695, d+16)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto l
	}
	e = g
	goto b
}
func Fn3514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, j, f, d, e, i, q, B, r, s, o, k, t, u, v, l int32
	var p, w, x, C, y, g, z, n, A, b int32
	h = l1
	j = l2
	f = l3
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	d = Fn26295(m, f, 8389360)
	c = m.M
	a = m.StepsLeft
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn26286(m, f)
	c = m.M
	a = m.StepsLeft
	if uint32(j) <= uint32(n) {
		b = -1
		goto a
	}
	if n != 0 {
		goto d
	}
e:
	A = 0
	*(*uint8)(unsafe.Add(c, uint32(n+h))) = uint8(A)
	b = A
a:
	m.StepsLeft = a
	return b
c:
	e = -1
	i = d - f
	if uint32(j) <= uint32(i) {
		b = e
		goto a
	}
	if i != 0 {
		goto f
	}
g:
	q = int32(*(*uint8)(unsafe.Add(c, uint32(d)+2)))
	if q == 0 {
		b = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(c, uint32(d)+3)))
	if B != 63 {
		b = e
		goto a
	}
	r = j - i
	s = h + i
	o = d
	k = 5
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = k + d
	u = int32(*(*uint8)(unsafe.Add(c, uint32(t-1))))
	if u == 0 {
		b = e
		goto a
	}
	if u != 58 {
		goto i
	}
	l = o
	p = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(l+5))))
	if w == 0 {
		b = e
		goto a
	}
	if w != 125 {
		goto k
	}
	if q != 120 {
		b = e
		goto a
	}
	C = *(*int32)(unsafe.Add(c, uint32(l0)+56))
	y = C & 73
	if y != 0 {
		goto l
	}
	g = p
m:
	if uint32(r) <= uint32(g) {
		b = e
		goto a
	}
	if g != 0 {
		goto n
	}
o:
	h = g + s
	j = r - g
	f = l + 6
	goto b
f:
	base.MemoryCopy(m, h, f, i)
	goto g
i:
	v = 1
	o = o + v
	k = k + v
	goto h
k:
	x = 1
	l = l + x
	p = p + x
	goto j
l:
	g = k - 5
	goto m
n:
	if y != 0 {
		goto p
	}
	z = t
q:
	base.MemoryCopy(m, s, z, g)
	goto o
p:
	z = d + 4
	goto q
d:
	base.MemoryCopy(m, h, f, n)
	goto e
}
func Fn3696(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[33]))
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
	Fn9614(m, t, p, s, r, q)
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
	Fn9621(m, 2, 8897441, 0)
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
	Fn9613(m, I, I)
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
	aB = Fn9638(m, C, g+12, T)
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
	ay = *(*int32)(unsafe.Add(a, _consts[33]))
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
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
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
	Fn3851(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3852(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
n:
	V = 0
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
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
func Fn3706(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[33]))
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
	Fn9614(m, k, j, n, o, l)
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
	ae = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39]))) = af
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
	Fn9613(m, y, 2)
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
	Y = Fn9638(m, t, c+12, J)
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
	W = *(*int32)(unsafe.Add(a, _consts[33]))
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
func Fn3851(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var j, t, d, k, u, g, l, n, v, w, o, e, h, x, p, y int32
	var z, A, B, C, f, D, E, q, c, F, r, i, G, s, H, I int32
	var J, K, L, N, O int32
	j = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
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
			n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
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
					z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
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
func Fn3900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, f, g, c, b, i, x, j, y, z, A, k, l, B, C, D int32
	var h, n, o, p, q, r, s, t, u, E, v, w, e int32
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(l5)))
	if f <= d {
		e = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l6)))
	if g <= 0 {
		e = d
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < b {
		goto b
	}
c:
	i = base.B2i32(b+f <= 0)
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x <= b {
		e = d
		goto a
	}
	if 0 < c {
		goto e
	}
f:
	j = base.B2i32(c+g <= 0)
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j|(base.B2i32(y <= c)|i) != 0 {
		e = d
		goto a
	}
	if b < 0 {
		goto h
	}
	l = b
i:
	if c < 0 {
		goto j
	}
	h = l
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	if n < o+h {
		goto l
	}
	q = o
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l6)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r < s+t {
		goto n
	}
	v = s
	w = q
o:
	if w <= 0 {
		e = d
		goto a
	}
	e = base.B2i32(0 < v)
a:
	return e
b:
	if uint32(b^2147483647) < uint32(f) {
		i = 0
		goto d
	}
	goto c
e:
	if uint32(c^2147483647) < uint32(g) {
		j = 0
		goto g
	}
	goto f
h:
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = z - b
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = A + b
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	l = k
	goto i
j:
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = B - c
	C = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = C + c
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = D
	goto k
l:
	p = n - h
	*(*int32)(unsafe.Add(a, uint32(l5))) = p
	q = p
	goto m
n:
	u = r - t
	*(*int32)(unsafe.Add(a, uint32(l6))) = u
	E = *(*int32)(unsafe.Add(a, uint32(l5)))
	v = u
	w = E
	goto o
}
func Fn3986(m *base.Module, l0 int32, l1 int32) {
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
	F = Fn3953(m, d, c+92, j)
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
	P = Fn3953(m, e, c+88, l)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[20]))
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
	W = Fn9609(m, n)
	a = m.M
	b = m.StepsLeft
	i = W
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn9620(m, 2, 8609137, c)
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
	Fn9614(m, 1, g, y, y, f)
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
	Fn3942(m, z, c+76)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = c + 40
	m.StepsLeft = b - 1
	Fn3942(m, A, c+80)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	B = c + 24
	m.StepsLeft = b - 1
	Fn3942(m, B, c+84)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	m.StepsLeft = b - 1
	Fn9670(m, l1, 8670632, 1, z)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9670(m, l1, 8534221, 1, A)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9670(m, l1, 8470466, 1, B)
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
	Fn21626(m, ah, ai, aj, ak, al)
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
	Fn9613(m, p, p)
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
	H = *(*int32)(unsafe.Add(a, _consts[20]))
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
	N = Fn9609(m, k)
	a = m.M
	b = m.StepsLeft
	h = N
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8609137, c+16)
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
	t = 8679740
	goto f
r:
	h = 8694138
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
	x = 8679740
	goto e
l:
	i = 8694138
	goto c
n:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	i = V + 16
	goto c
}
func Fn4167(m *base.Module, l0 int32, l1 int32) {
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
	Fn4161(m, l1, 21767360, s-r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4161(m, l1, c+6, 10)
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
func Fn4442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = Fn22425(m, l0)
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
	B = int32(*(*uint8)(unsafe.Add(d, uint32(int32(uint32(s)>>4))+uint32(_consts[40]))))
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
	z = int32(*(*uint8)(unsafe.Add(d, uint32(f&15)+uint32(_consts[41]))))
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
func Fn4606(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, v, w, e, x, y, z, f, A, B, C, g, D int32
	var h, E, F, i, G, c, j, k, H, I, J, l, K, L, N, n int32
	var O, o, P, Q, p, R, d, q int32
	_, _ = z, J
	switch base.I32_rotl(l0-4, int32(30)) {
	case 0:
		goto h
	case 1:
		goto i
	default:
	case 3:
		goto j
	case 7:
		goto k
	case 11:
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b
	return 0
l:
	k = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H <= k {
		goto m
	}
	d = k
n:
	if d != 0 {
		goto o
	}
	q = 0
p:
	m.StepsLeft = b
	return q
i:
	e = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x <= e {
		goto q
	}
	c = e
r:
	if c != 0 {
		goto s
	}
	j = 0
t:
	m.StepsLeft = b
	return j
k:
	m.StepsLeft = b - 1
	v = Fn21928(m, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return v
h:
	m.StepsLeft = b - 1
	t = Fn22069(m, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
j:
	m.StepsLeft = b - 1
	r = Fn22068(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return r
	}
a:
	m.StepsLeft = b
	return 0
q:
	y = *(*int32)(unsafe.Add(a, _consts[42]))
	if y == 2 {
		goto d
	}
	z = 75676120
	f = 0
	A = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if A == f {
		goto u
	}
v:
	C = *(*int32)(unsafe.Add(a, _consts[42]))
	if C == 0 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, _consts[42]))
	if D != 1 {
		h = f
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = *(*int32)(unsafe.Add(a, _consts[44]))
	c = G
	goto r
d:
	i = *(*int32)(unsafe.Add(a, _consts[43]))
	if i <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
x:
	if h == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn21926(m, 8820090, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[43])) = F
	*(*int32)(unsafe.Add(a, _consts[42])) = 2
	goto b
u:
	m.StepsLeft = b - 1
	Fn22549(m, 28, 14844)
	a = m.M
	b = m.StepsLeft
	B = 1
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(B)
	goto v
e:
	goto x
w:
	g = 1
	*(*int32)(unsafe.Add(a, _consts[42])) = g
	h = g
	goto e
s:
	j = c + 16
	goto t
m:
	I = *(*int32)(unsafe.Add(a, _consts[46]))
	if I == 2 {
		goto f
	}
	J = 75676128
	l = 0
	K = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if K == l {
		goto y
	}
z:
	N = *(*int32)(unsafe.Add(a, _consts[46]))
	if N == 0 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, _consts[46]))
	if O != 1 {
		o = l
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = *(*int32)(unsafe.Add(a, _consts[47]))
	d = R
	goto n
f:
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	if p <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	goto c
B:
	if o == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn21926(m, 8673244, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[48])) = Q
	*(*int32)(unsafe.Add(a, _consts[46])) = 2
	goto c
y:
	m.StepsLeft = b - 1
	Fn22549(m, 28, 14844)
	a = m.M
	b = m.StepsLeft
	L = 1
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(L)
	goto z
g:
	goto B
A:
	n = 1
	*(*int32)(unsafe.Add(a, _consts[46])) = n
	o = n
	goto g
o:
	q = d + 4
	goto p
}
func Fn5196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = 58263424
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
	e = 58178080
	f = -128024
	goto b
m:
	e = 58110848
	f = -334
	goto b
n:
	e = 58112736
	f = -16422
	goto b
i:
	e = 58181104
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
func Fn5450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, c, u, v, w, N, O, d, P, Q, R, x, p, y, z, S int32
	var i, q, j, T, U, k, A, B, C, r, s, D, E, V, l, t int32
	var n, W, X, o, F, G, H, g, Y, Z, aa, I, ab, ac, ad, ae int32
	var af, J, K, ag, ah, ai, f, e, aj, ak, al, h int32
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	if l1 != 0 {
		d = l1
		goto d
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w == u {
		d = u
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	O = *(*int32)(unsafe.Add(a, uint32(N+w<<2-4)))
	d = O
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if P != 1 {
		f = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q != 2 {
		e = d
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = R - 178
	if base.B2i32(11 < uint32(x))|base.B2i32(int32(1)<<(uint(x)%32)&2371 == 0) != 0 {
		e = d
		goto c
	}
	p = c + 12
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	i = 1 - z
	q = S + z<<2 - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 181 == T {
		goto o
	}
p:
	i = i + 1
	q = q - 4
	goto m
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
c:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aj != 181 {
		h = e
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ak != 2 {
		h = e
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+92))
	h = al
	goto b
a:
	if f != 0 {
		e = f
		goto c
	}
	h = 0
	goto b
q:
	s = c + 8
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	l = 1 - E
	t = V + E<<2 - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 1 {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(t)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 178 == W {
		goto t
	}
u:
	l = l + 1
	t = t - 4
	goto r
e:
	goto q
f:
	r = C
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	C = B
	goto f
n:
	k = 0
	if p == k {
		r = k
		goto e
	}
	A = k
	B = k
	goto g
v:
	if p == 0 {
		C = j
		goto f
	}
	A = 0 - i
	B = j
	goto g
o:
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if U == 2 {
		goto v
	}
	goto p
w:
	if r != 0 {
		goto x
	}
	if g != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ab == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	f = ad
	goto a
j:
	goto w
k:
	g = H
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	H = G
	goto k
s:
	o = 0
	if s == o {
		g = o
		goto j
	}
	F = o
	G = o
	goto l
y:
	if s == 0 {
		H = n
		goto k
	}
	F = 0 - l
	G = n
	goto l
t:
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if X == 2 {
		goto y
	}
	goto u
i:
	f = 0
	goto a
h:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if ae != 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = af - 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(ag) <= uint32(J) {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+J<<2)))
	f = ai
	goto a
x:
	if g != 0 {
		goto A
	}
B:
	aa = *(*int32)(unsafe.Add(a, uint32(r)+92))
	h = aa
	goto b
A:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(Y) <= uint32(Z) {
		goto h
	}
	goto B
z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	f = g
	goto a
}
func Fn5562(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, w, c, x, j, y, g, z, A, k, l, B, h, n, C, o int32
	var D, E, e, F, d, G, H, I, p, i, J, K, L, N, q, O int32
	var r, P, s, t, u, v, Q int32
	var R int64
	f = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto d
	}
	g = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn9631(m, g, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		h = l
		goto c
	}
	s = 9
	t = g
	u = 4
	v = k
f:
	m.StepsLeft = b - 1
	Fn9614(m, s, v, 0, u, t)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	j = 2
	m.StepsLeft = b - 1
	Fn9613(m, j, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		s = 1
		t = f
		u = f
		v = f
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	n = l0 - -64
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	o = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 10 {
		goto g
	}
	d = n
h:
	m.StepsLeft = b - 1
	Fn12037(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = d
i:
	m.StepsLeft = b - 1
	i = Fn9584(m, h+16, C)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	R = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	N = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3
	m.StepsLeft = b - 1
	q = Fn5670(m, c+8, p, i)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = q
	if q != 0 {
		goto j
	}
	r = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9526(m, i)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	h = A
	goto c
l:
	m.StepsLeft = b - 1
	H = Fn9730(m, e, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto b
	}
	p = e + 8
	goto i
g:
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if F != 0 {
		goto l
	}
	d = e + 8
	goto h
j:
	r = 3
	goto k
}
func Fn5643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, u, I, v, J, K, d, L, N, O, w, x, y, P, z, e int32
	var f, A, ag, ah, Q, R, S, k, l, ai, aj, ak, T, U, B, V int32
	var C, g, h, D, al, am, W, X, Y, n, o, an, ao, ap, Z, aa int32
	var E, ab, F, i, j, G, aq, ar, ac, ad, ae, p, q, as, at, au int32
	var r, H, av, s, t, af, aw int32
	var ax int64
	c = l1 + 16
	if c != 0 {
		goto i
	}
	H = 0
j:
	if H != 0 {
		goto k
	}
	s = -1
l:
	if s == -1 {
		goto m
	}
	*(*int32)(unsafe.Add(b, _consts[53])) = 2
	*(*int32)(unsafe.Add(b, _consts[54])) = 22157888
	*(*int32)(unsafe.Add(b, _consts[55])) = s
	t = -120
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = t + 12
	if af == 0 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[56])))
	if aw != s {
		t = af
		goto n
	}
	ax = *(*int64)(unsafe.Add(b, uint32(t)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(b, _consts[54])) = ax
o:
	m.StepsLeft = a
	return 0
i:
	u = -52
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = u + 4
	if I == 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[58])))
	aa = *(*int32)(unsafe.Add(b, uint32(Z)+4))
	E = 0
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if ab == E {
		p = c
		q = E
		goto a
	}
	F = aa + 1
	i = c
	j = ab
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if G == 0 {
		goto s
	}
	if j == G {
		goto e
	}
	m.StepsLeft = a - 1
	aq = Fn26168(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ar = Fn26168(m, G)
	b = m.M
	a = m.StepsLeft
	if aq == ar {
		goto e
	}
	p = i
	q = j
a:
	m.StepsLeft = a - 1
	as = Fn26168(m, q)
	b = m.M
	a = m.StepsLeft
	at = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	au = Fn26168(m, at)
	b = m.M
	a = m.StepsLeft
	if as-au != 0 {
		u = I
		goto p
	}
	r = Z
b:
	H = r
	goto j
q:
	v = -52
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = v + 4
	if J == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[58])))
	U = *(*int32)(unsafe.Add(b, uint32(T)+8))
	B = 0
	V = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if V == B {
		n = c
		o = B
		goto c
	}
	C = U + 1
	g = c
	h = V
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D == 0 {
		goto w
	}
	if h == D {
		goto f
	}
	m.StepsLeft = a - 1
	al = Fn26168(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	am = Fn26168(m, D)
	b = m.M
	a = m.StepsLeft
	if al == am {
		goto f
	}
	n = g
	o = h
c:
	m.StepsLeft = a - 1
	an = Fn26168(m, o)
	b = m.M
	a = m.StepsLeft
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	ap = Fn26168(m, ao)
	b = m.M
	a = m.StepsLeft
	if an-ap != 0 {
		v = J
		goto t
	}
	r = T
	goto b
u:
	K = 0
	d = K
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 12 {
		r = K
		goto b
	}
	L = d + 1
	N = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[59])))
	O = *(*int32)(unsafe.Add(b, uint32(N)+12))
	if O == 0 {
		d = L
		goto g
	}
	w = O
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x == 0 {
		d = L
		goto g
	}
	y = 0
	P = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if P == y {
		k = c
		l = y
		goto d
	}
	z = x + 1
	e = c
	f = P
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if A == 0 {
		goto z
	}
	if f == A {
		goto h
	}
	m.StepsLeft = a - 1
	ag = Fn26168(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ah = Fn26168(m, A)
	b = m.M
	a = m.StepsLeft
	if ag == ah {
		goto h
	}
	k = e
	l = f
d:
	m.StepsLeft = a - 1
	ai = Fn26168(m, l)
	b = m.M
	a = m.StepsLeft
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	ak = Fn26168(m, aj)
	b = m.M
	a = m.StepsLeft
	if ai-ak != 0 {
		w = w + 4
		goto x
	}
	r = N
	goto b
A:
	k = R
	l = y
	goto d
z:
	k = e
	l = f
	goto d
h:
	Q = 1
	R = e + Q
	S = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if S != 0 {
		z = z + Q
		e = R
		f = S
		goto y
	}
	goto A
B:
	n = X
	o = B
	goto c
w:
	n = g
	o = h
	goto c
f:
	W = 1
	X = g + W
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if Y != 0 {
		C = C + W
		g = X
		h = Y
		goto v
	}
	goto B
C:
	p = ad
	q = E
	goto a
s:
	p = i
	q = j
	goto a
e:
	ac = 1
	ad = i + ac
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ae != 0 {
		F = F + ac
		i = ad
		j = ae
		goto r
	}
	goto C
k:
	av = *(*int32)(unsafe.Add(b, uint32(H)))
	s = av
	goto l
m:
	*(*int32)(unsafe.Add(b, _consts[55])) = 0
	m.StepsLeft = a
	return -1
}
func Fn5742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var o, p, B, q, e, b, c, r, g, h, i, f, s, t, j, u int32
	var v, w, x, y, z, k, A, l, n int32
	o = l2 + l3<<2
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = p + B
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
	z = c
	k = b
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - k + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = d
	return (z - l2) >> 2
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	b = l
	c = c + 4
	goto c
b:
	l = r
	n = A
	goto a
d:
	r = b + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = base.I32_extend8_s(g)
	if 0 <= h {
		A = g
		goto b
	}
	if 88 < uint32((h+95)&255) {
		goto g
	}
	i = b + 2
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	s = 255
	if base.B2i32(uint32((f+-64)&s) < 63)|base.B2i32(uint32((f+95)&s) <= 93) == 0 {
		goto h
	}
	if uint32(f) < 127 {
		goto i
	}
	t = -98
j:
	j = int32(*(*uint16)(unsafe.Add(a, uint32((g*157+f+t)<<1)+uint32(_consts[60]))))
	if j != 0 {
		goto k
	}
	u = r
l:
	if h == -56 {
		goto m
	}
	v = i
n:
	if j != 0 {
		goto o
	}
	w = -1
p:
	l = v
	n = w
	goto a
g:
	A = -1
	goto b
h:
	l = i
	n = -1
	goto a
i:
	t = -64
	goto j
k:
	u = i
	goto l
m:
	v = u
	goto n
o:
	w = j
	goto p
e:
	x = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if x < 0 {
		goto q
	}
	y = x & 255
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = c + 4
	k = q
	goto f
q:
	y = -1
	goto r
}
func Fn5987(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, c, D, q, E, h, F, G, r, H, I, d, s, t, J int32
	var K, L, e, u, N, O, P, f, Q, R, S, v, T, U, V, i int32
	var w, j, k, l, g, x, n, o, W, X, y, z, A, B, Y int32
	p = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 2 {
		goto f
	}
	h = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 4 {
		goto g
	}
	r = 1
	m.StepsLeft = b - 1
	H = Fn9638(m, h, c+12, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		y = h
		z = 9
		A = r
		goto c
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = d - 24
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto i
	}
	e = d - 88
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if N == 0 {
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	f = d - 80
	Q = int32(*(*uint16)(unsafe.Add(a, _consts[61])))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P != 1 {
		goto k
	}
	v = 0
l:
	T = *(*int32)(unsafe.Add(a, uint32(u)+24))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, e, S, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto m
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if base.B2i32(i == 0)|base.B2i32(i != w) != 0 {
		n = i
		o = w
		goto d
	}
	j = f + 1
	k = 8994529
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if g == 0 {
		n = g
		o = l
		goto d
	}
	x = 1
	if g == l {
		j = j + x
		k = k + x
		goto n
	}
	n = g
	o = l
d:
	if n-o != 0 {
		goto o
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	B = 0
	m.StepsLeft = b - 1
	Fn9614(m, z, A, B, B, y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
f:
	q = 2
	m.StepsLeft = b - 1
	Fn9613(m, q, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		y = p
		z = 1
		A = p
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	m.StepsLeft = b - 1
	Fn12111(m, 0, 8769681, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn5929(m, t, e, 8990074, 8508222)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	v = l0 - -64
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
o:
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5930(m, W, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6164(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn9651(m, p, 8389961, c+32)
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
	x = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if h&128|base.B2i32(x != 1) == 0 {
		goto e
	}
	if h&256 == 0 {
		k = e
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn6278(m, d)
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
	E = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	F = Fn10179(m, E, 0, 8685989, c+16)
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
	u = *(*int32)(unsafe.Add(a, _consts[63]))
	g = 0
	m.StepsLeft = b - 1
	v = Fn10179(m, u, g, 8465438, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, _consts[63]))
	i = 0
	m.StepsLeft = b - 1
	z = Fn10179(m, y, i, 8399754, i)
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
	I = Fn6165(m, k+208, H)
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
	O = Fn6201(m, N, c+44)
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
	Q = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	R = Fn10179(m, Q, 0, 8534201, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn9526(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6411(m *base.Module, l0 int32, l1 int32) {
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
	A = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	B = Fn9651(m, z, 8627714, d)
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
	*(*int32)(unsafe.Add(a, _consts[66])) = Q
	v = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn9897(m, l1, v, R, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = A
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
	D = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	E = Fn10158(m, D, 8540744, 0)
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
	K = Fn11404(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
	goto h
}
func Fn6434(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = 75572224
c:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	z = Fn9660(m, l1, y)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	n = Fn9548(m)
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
	q = 75572228
k:
	i = base.B2i32(d != 1022)
	j = 1
	k = p
	l = q
	goto c
j:
	q = 75572232
	goto k
f:
	i = u
	j = v
	k = p
	l = 75572228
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
func Fn6712(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, l, n, g, o, h, i, p, q, r, s, t, u, v int32
	var w, x, e, y, z, A, B, C, D, E, j, F, f int32
	var G int64
	_ = B
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	m.StepsLeft = b - 1
	d = Fn9550(m)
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
	Fn6713(m, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = c + 8
	m.StepsLeft = b - 1
	i = Fn8408(m, h, c+28, l0+l1, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn8401(m, q)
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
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
	e = Fn9550(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = 778
	z = 75572560
	*(*int32)(unsafe.Add(a, _consts[69])) = e
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	G = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = G
	m.StepsLeft = b - 1
	B = Fn11470(m, 75658144, d, z)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	j = E - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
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
	Fn12036(m, h)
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
	Fn12036(m, 75572560)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	w = Fn11437(m)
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
func Fn6743(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn9651(m, l, 9054359, d)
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
	q = Fn6738(m, 8649824, 0)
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
	g = *(*int32)(unsafe.Add(a, _consts[70]))
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	f = Fn9574(m, e&-8+24)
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
	c = Fn9551(m)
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
	D = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	w = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	y = Fn11611(m, c, x)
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
	Fn9526(m, c)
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
func Fn6881(m *base.Module, l0 int32) int32 {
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
	c = Fn6829(m, x, y)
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
	P = Fn12461(m, O, f, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = P
d:
	m.StepsLeft = b - 1
	Fn2152(m, c, k, 0)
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
	q = Fn12457(m, A, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2154(m, c, q)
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
func Fn7057(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, x, c, y, k, l, n, z, o, p, q, r, A int32
	var e, d, B, s, C, D, E, F, f, t, G, H, I, u, J, K int32
	var L, N, v, w, O, P, Q int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		e = g
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch y - 2 {
	case 0:
		goto h
	case 1:
		e = 1
		goto b
	default:
	}
	k = 1
	l = l0 + 48
	m.StepsLeft = b - 1
	n = Fn9635(m, l, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 2 {
		goto i
	}
	o = l
	p = 9
	q = k
	r = 2
j:
	m.StepsLeft = b - 1
	Fn9614(m, p, q, 0, r, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	d = c - 4104
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if B != 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
i:
	e = base.B2i32(n != 0)
	goto b
h:
	e = 0
	goto b
g:
	i = 1
	j = 0
	m.StepsLeft = b - 1
	Fn9613(m, j, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		o = j
		p = i
		q = 0
		r = g
		goto j
	}
a:
	m.StepsLeft = b
	return
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c-8))))
	switch G - 3 {
	case 0:
		goto m
	case 1:
		goto d
	default:
	}
	m.StepsLeft = b - 1
	H = Fn7020(m, c-4168)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto c
	}
	u = c - 4152
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn7790(m, J, 18, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L == 2 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = N & 61440
	if v != 40960 {
		goto n
	}
	if e != 0 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c-4143))))
	if O&64 != 0 {
		goto e
	}
	goto d
k:
	s = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C != 46 {
		f = s
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if D == 0 {
		goto o
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if E != 46 {
		f = s
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	f = base.B2i32(F == 0)
f:
	t = f
p:
	if t == 0 {
		goto l
	}
	goto d
o:
	t = 1
	goto p
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
n:
	if v == 16384 {
		goto q
	}
	w = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	m.StepsLeft = b
	return
q:
	w = 3
	goto r
e:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn7790(m, P, 13, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7085(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, n, b, e, o, p, q, r, s, t, f, u, g, v, w, x int32
	var h, i, y, z, A, j, B, k, l, C, D, E int32
	d = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e-4059))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e-4060))))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	m.StepsLeft = c - 1
	r = Fn9651(m, q, 8855337, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e-4128)))
	if t == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if g != 0 {
		goto d
	}
	h = p
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i != 0 {
		goto f
	}
	j = o
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = e - 4168
	m.StepsLeft = c - 1
	l = Fn7086(m, B, k, 3)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l == -500 {
		goto a
	}
	m.StepsLeft = c - 1
	D = Fn7087(m, k, base.I32_extend8_s(h), base.I32_extend8_s(j), l, l1)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	f = 0
	m.StepsLeft = c - 1
	Fn12111(m, f, 8769945, f)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v == 1 {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		h = x
		goto e
	}
	m.StepsLeft = c - 1
	Fn9621(m, 1, 8552857, 0)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y == 1 {
		A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		j = A
		goto g
	}
	m.StepsLeft = c - 1
	Fn9621(m, 2, 8552857, 0)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7632(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, ct, d, ay, cu, az, cv, B, cw, aA, aB, cx, cy, C, aC, cz int32
	var j, cA, V, W, X, Y, cB, aD, aE, aF, cC, Z, aG, aH, cD, aI int32
	var aJ, f, cE, i, aK, aa, aL, cF, aM, D, r, aN, cG, ab, aO, aP int32
	var aQ, E, cH, aR, aS, ac, aT, cI, aU, F, s, aV, cJ, ad, aW, aX int32
	var aY, G, cK, aZ, a0, ae, a1, cL, a2, H, t, a3, cM, af, a4, a5 int32
	var a6, I, cN, a7, a8, ag, a9, cO, ba, J, u, bb, cP, ah, bc, bd int32
	var be, cQ, bf, cR, bg, h, k, l, ai, bh, bi, bj, bk, aj, bl, bm int32
	var bn, ak, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, K, L, al, am, an, bD, bE, cS, o, p, v, ao, bF, ap, bG int32
	var bH, bI, bJ, bK, bL, e, cT, bM, cU, bN, cV, bO, cW, bP, cX, bQ int32
	var cY, bR, cZ, bS, c0, c1, bT, bU, bV, g, bW, aq, bX, c2, bY, N int32
	var w, bZ, c3, ar, b0, b1, b2, O, c4, b3, b4, as, b5, c5, b6, P int32
	var x, b7, c6, at, b8, b9, ca, Q, c7, cb, cc, au, cd, c8, ce, R int32
	var y, cf, c9, av, cg, ch, ci, S, da, cj, ck, aw, cl, db, cm, T int32
	var z, cn, dc, ax, co, cp, cq, dd, b, n, q, A, de, cr, df int32
	var cs int64
	_, _, _, _, _, _, _, _ = cG, cJ, cM, cP, c3, c6, c9, dc
	U = 0
	ct = m.G0
	d = ct - 32
	m.G0 = d
	ay = 1
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cu != ay {
		goto k
	}
	B = l0 + 48
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cw != 6 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(B)))
	C = cy
m:
	aC = 16
	cz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	j = C + aC
	m.StepsLeft = c - 1
	cA = Fn26286(m, j)
	a = m.M
	c = m.StepsLeft
	if cz == cA {
		goto n
	}
	V = 9
	W = B
	X = 1
	Y = aC
h:
	m.StepsLeft = c - 1
	Fn9614(m, V, X, 0, Y, W)
	a = m.M
	c = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto d
	}
e:
	m.G0 = d + 32
	m.StepsLeft = c
	return
n:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aD)
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(d))) = cs
	aE = 58
	m.StepsLeft = c - 1
	aF = Fn26278(m, j, aE)
	a = m.M
	c = m.StepsLeft
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cC == aE {
		goto o
	}
	Z = aD
p:
	if Z != 0 {
		goto q
	}
	aG = 46
	m.StepsLeft = c - 1
	aH = Fn26278(m, j, aG)
	a = m.M
	c = m.StepsLeft
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cD == aG {
		goto r
	}
	aI = 0
s:
	if aI == 0 {
		goto t
	}
	aJ = 1
u:
	f = 0
	cE = m.G0
	i = cE - 16
	switch aJ - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 5
	n = -1
b:
	if n <= 0 {
		goto x
	}
	if Z != 0 {
		goto y
	}
	q = 4
z:
	m.StepsLeft = c - 1
	A = Fn9574(m, q&16+24)
	a = m.M
	c = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	cr = A + 16
	if q != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(q+cr))) = uint8(df)
	goto e
k:
	az = 1
	m.StepsLeft = c - 1
	Fn9613(m, az, az)
	a = m.M
	c = m.StepsLeft
	cv = m.ExcPending
	if cv == 0 {
		V = ay
		W = U
		X = U
		Y = U
		goto h
	}
d:
	m.StepsLeft = c
	return
l:
	aA = 1
	m.StepsLeft = c - 1
	aB = Fn9631(m, B, aA)
	a = m.M
	c = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto d
	}
	if aB != 0 {
		C = aB
		goto m
	}
	V = 9
	W = B
	X = aA
	Y = 16
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
o:
	Z = aF
	goto p
q:
	aJ = 2
	goto u
r:
	aI = aH
	goto s
a:
	n = b
	goto b
w:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bf == 58 {
		goto C
	}
	bg = j
D:
	h = 0
	k = bg
	l = -1
	ai = bf
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bh = 0
	if base.B2i32(ai&255 == 58)&base.B2i32(l < bh) == bh {
		goto F
	}
	ak = 1
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<(uint(ak)%32)))) = uint16(bo)
	bp = k + ak
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bq == bo {
		goto G
	}
	if h != 7 {
		bT = bp
		bU = h
		bV = bq
		goto i
	}
H:
	n = 0
	goto b
v:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	aa = aK - 48
	if 9 < uint32(aa) {
		b = f
		goto a
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if 9 < uint32(aL-48) {
		goto I
	}
	if aK == 48 {
		b = f
		goto a
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	aM = 48
	D = cF - aM
	r = 10
	aN = aa*r + aL - aM
	cG = base.B2i32(uint32(D) < uint32(r))
	if uint32(D) < uint32(r) {
		goto J
	}
	ab = aN
K:
	if 255 < uint32(ab) {
		b = f
		goto a
	}
	if uint32(D) < uint32(r) {
		goto L
	}
	aO = 2
M:
	aP = ab
	aQ = aO
N:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aP)
	E = j + aQ
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cH != 46 {
		b = f
		goto a
	}
	aR = E + 1
	aS = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	ac = aS - 48
	if 9 < uint32(ac) {
		b = f
		goto a
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(E)+2)))
	if 9 < uint32(aT-48) {
		goto O
	}
	if aS == 48 {
		b = f
		goto a
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(E)+3)))
	aU = 48
	F = cI - aU
	s = 10
	aV = ac*s + aT - aU
	cJ = base.B2i32(uint32(F) < uint32(s))
	if uint32(F) < uint32(s) {
		goto P
	}
	ad = aV
Q:
	if 255 < uint32(ad) {
		b = f
		goto a
	}
	if uint32(F) < uint32(s) {
		goto R
	}
	aW = 2
S:
	aX = ad
	aY = aW
T:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aX)
	G = aY + aR
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cK != 46 {
		b = f
		goto a
	}
	aZ = G + 1
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	ae = a0 - 48
	if 9 < uint32(ae) {
		b = f
		goto a
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(G)+2)))
	if 9 < uint32(a1-48) {
		goto U
	}
	if a0 == 48 {
		b = f
		goto a
	}
	cL = int32(*(*int8)(unsafe.Add(a, uint32(G)+3)))
	a2 = 48
	H = cL - a2
	t = 10
	a3 = ae*t + a1 - a2
	cM = base.B2i32(uint32(H) < uint32(t))
	if uint32(H) < uint32(t) {
		goto V
	}
	af = a3
W:
	if 255 < uint32(af) {
		b = f
		goto a
	}
	if uint32(H) < uint32(t) {
		goto X
	}
	a4 = 2
Y:
	a5 = af
	a6 = a4
Z:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(a5)
	I = a6 + aZ
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cN != 46 {
		b = f
		goto a
	}
	a7 = I + 1
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	ag = a8 - 48
	if 9 < uint32(ag) {
		b = f
		goto a
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(I)+2)))
	if uint32(a9-48) <= 9 {
		goto aa
	}
	bd = 1
	be = ag
ab:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(be)
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bd+a7))))
	n = base.B2i32(cQ == 0)
	goto b
I:
	aP = aa
	aQ = 1
	goto N
J:
	ab = D + aN*r
	goto K
L:
	aO = 3
	goto M
O:
	aX = ac
	aY = 1
	goto T
P:
	ad = F + aV*s
	goto Q
R:
	aW = 3
	goto S
U:
	a5 = ae
	a6 = 1
	goto Z
V:
	af = H + a3*t
	goto W
X:
	a4 = 3
	goto Y
aa:
	if a8 == 48 {
		b = f
		goto a
	}
	cO = int32(*(*int8)(unsafe.Add(a, uint32(I)+3)))
	ba = 48
	J = cO - ba
	u = 10
	bb = ag*u + a9 - ba
	cP = base.B2i32(uint32(J) < uint32(u))
	if uint32(J) < uint32(u) {
		goto ac
	}
	ah = bb
ad:
	if 255 < uint32(ah) {
		b = f
		goto a
	}
	if uint32(J) < uint32(u) {
		goto ae
	}
	bc = 2
af:
	bd = bc
	be = ah
	goto ab
ac:
	ah = J + bb*u
	goto ad
ae:
	bc = 3
	goto af
C:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cR == 58 {
		bg = C + 17
		goto D
	}
	n = 0
	goto b
ag:
	g = 0
	bW = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	aq = bW - 48
	if 9 < uint32(aq) {
		b = g
		goto a
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32(bX-48) {
		goto ah
	}
	if bW == 48 {
		b = g
		goto a
	}
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	bY = 48
	N = c2 - bY
	w = 10
	bZ = aq*w + bX - bY
	c3 = base.B2i32(uint32(N) < uint32(w))
	if uint32(N) < uint32(w) {
		goto ai
	}
	ar = bZ
aj:
	if 255 < uint32(ar) {
		b = g
		goto a
	}
	if uint32(N) < uint32(w) {
		goto ak
	}
	b0 = 2
al:
	b1 = ar
	b2 = b0
am:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(b1)
	O = p + b2
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if c4 != 46 {
		b = g
		goto a
	}
	b3 = O + 1
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	as = b4 - 48
	if 9 < uint32(as) {
		b = g
		goto a
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(O)+2)))
	if 9 < uint32(b5-48) {
		goto an
	}
	if b4 == 48 {
		b = g
		goto a
	}
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(O)+3)))
	b6 = 48
	P = c5 - b6
	x = 10
	b7 = as*x + b5 - b6
	c6 = base.B2i32(uint32(P) < uint32(x))
	if uint32(P) < uint32(x) {
		goto ao
	}
	at = b7
ap:
	if 255 < uint32(at) {
		b = g
		goto a
	}
	if uint32(P) < uint32(x) {
		goto aq
	}
	b8 = 2
ar:
	b9 = at
	ca = b8
as:
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(b9)
	Q = ca + b3
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if c7 != 46 {
		b = g
		goto a
	}
	cb = Q + 1
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	au = cc - 48
	if 9 < uint32(au) {
		b = g
		goto a
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(Q)+2)))
	if 9 < uint32(cd-48) {
		goto at
	}
	if cc == 48 {
		b = g
		goto a
	}
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(Q)+3)))
	ce = 48
	R = c8 - ce
	y = 10
	cf = au*y + cd - ce
	c9 = base.B2i32(uint32(R) < uint32(y))
	if uint32(R) < uint32(y) {
		goto au
	}
	av = cf
av:
	if 255 < uint32(av) {
		b = g
		goto a
	}
	if uint32(R) < uint32(y) {
		goto aw
	}
	cg = 2
ax:
	ch = av
	ci = cg
ay:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(ch)
	S = ci + cb
	da = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if da != 46 {
		b = g
		goto a
	}
	cj = S + 1
	ck = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	aw = ck - 48
	if 9 < uint32(aw) {
		b = g
		goto a
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(S)+2)))
	if uint32(cl-48) <= 9 {
		goto az
	}
	cp = 1
	cq = aw
aA:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(cq)
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(cp+cj))))
	b = base.B2i32(dd == 0)
	goto a
i:
	h = h + 1
	k = bT
	l = bU
	ai = bV
	goto E
aB:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	bT = al + 1
	bU = l
	bV = c1
	goto i
f:
	if v < 0 {
		goto g
	}
	bF = 1
	ap = i + v<<(uint(bF)%32)
	bG = (o-v)<<(uint(bF)%32) + 2
	if bG != 0 {
		goto aC
	}
aD:
	if 6 < o {
		goto g
	}
	bH = 1
	bI = 7 - o
	if bI <= bH {
		goto aE
	}
	bJ = bI
aF:
	bK = bJ << 1
	if bK == 0 {
		goto g
	}
	base.MemoryFill(m, ap, int32(0), bK)
g:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	e = 8
	cT = bL<<(uint(e)%32) | int32(uint32(bL)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cT)
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	cU = bM<<(uint(e)%32) | int32(uint32(bM)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cU)
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	cV = bN<<(uint(e)%32) | int32(uint32(bN)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cV)
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	cW = bO<<(uint(e)%32) | int32(uint32(bO)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cW)
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	cX = bP<<(uint(e)%32) | int32(uint32(bP)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(cX)
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	cY = bQ<<(uint(e)%32) | int32(uint32(bQ)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(cY)
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	cZ = bR<<(uint(e)%32) | int32(uint32(bR)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cZ)
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	c0 = bS<<(uint(e)%32) | int32(uint32(bS)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(c0)
	if ao == 0 {
		goto ag
	}
	n = 1
	goto b
c:
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<1))) = uint16(K)
	al = k + L
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if am == 0 {
		goto aG
	}
	an = 0
	if h == 7 {
		b = an
		goto a
	}
	if am == 58 {
		goto aB
	}
	if base.B2i32(l < 0)&base.B2i32(uint32(h) <= 5)|base.B2i32(am != 46) != 0 {
		b = an
		goto a
	}
	bD = 1
	bE = h + bD
	cS = 0
	*(*uint16)(unsafe.Add(a, uint32(i|bE&7<<(uint(bD)%32)))) = uint16(cS)
	o = bE
	p = k
	v = l
	ao = an
	goto f
j:
	bs = 4
	bt = br + aj<<(uint(bs)%32)
	bu = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	bv = bu - 48
	if 10 <= uint32(bv) {
		goto aH
	}
	bx = bv
aI:
	by = bt<<(uint(bs)%32) + bx
	bz = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	bA = bz - 48
	if 10 <= uint32(bA) {
		goto aJ
	}
	bC = bA
aK:
	K = by<<4 + bC
	L = 4
	goto c
aL:
	br = bn - 87
	goto j
F:
	bi = base.I32_extend8_s(ai)
	bj = bi - 48
	if 10 <= uint32(bj) {
		goto aM
	}
	aj = bj
aN:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	bm = bl - 48
	if uint32(bm) < 10 {
		br = bm
		goto j
	}
	bn = bl | 32
	if uint32(bn-97) <= 5 {
		goto aL
	}
	K = aj
	L = 1
	goto c
aM:
	bk = bi | 32
	if 5 < uint32(bk-97) {
		goto H
	}
	aj = bk - 87
	goto aN
G:
	o = h
	p = bp
	v = h
	ao = ak
	goto f
aO:
	K = by
	L = 3
	goto c
aP:
	K = bt
	L = 2
	goto c
aH:
	bw = bu | 32
	if 5 < uint32(bw-97) {
		goto aP
	}
	bx = bw - 87
	goto aI
aJ:
	bB = bz | 32
	if 5 < uint32(bB-97) {
		goto aO
	}
	bC = bB - 87
	goto aK
aG:
	if base.B2i32(h == 7)|base.B2i32(0 <= l) != 0 {
		o = h
		p = k
		v = l
		ao = 1
		goto f
	}
	n = 0
	goto b
aC:
	base.MemoryCopy(m, ap-o<<1+14, ap, bG)
	goto aD
aE:
	bJ = bH
	goto aF
ah:
	b1 = aq
	b2 = 1
	goto am
ai:
	ar = N + bZ*w
	goto aj
ak:
	b0 = 3
	goto al
an:
	b9 = as
	ca = 1
	goto as
ao:
	at = P + b7*x
	goto ap
aq:
	b8 = 3
	goto ar
at:
	ch = au
	ci = 1
	goto ay
au:
	av = R + cf*y
	goto av
aw:
	cg = 3
	goto ax
az:
	if ck == 48 {
		b = g
		goto a
	}
	db = int32(*(*int8)(unsafe.Add(a, uint32(S)+3)))
	cm = 48
	T = db - cm
	z = 10
	cn = aw*z + cl - cm
	dc = base.B2i32(uint32(T) < uint32(z))
	if uint32(T) < uint32(z) {
		goto aQ
	}
	ax = cn
aR:
	if 255 < uint32(ax) {
		b = g
		goto a
	}
	if uint32(T) < uint32(z) {
		goto aS
	}
	co = 2
aT:
	cp = co
	cq = ax
	goto aA
aQ:
	ax = T + cn*z
	goto aR
aS:
	co = 3
	goto aT
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
y:
	q = 16
	goto z
A:
	base.MemoryCopy(m, cr, d, q)
	goto B
}
func Fn7710(m *base.Module, l0 int32, l1 int32) {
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
	C = *(*int32)(unsafe.Add(a, _consts[75]))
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
	x = Fn7705(m, h)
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
	K = Fn9467(m, x, i)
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
	Fn9614(m, t, v, 0, w, u)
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
	Fn9613(m, 0, k)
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
	q = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn9620(m, 1, 8748734, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
h:
	E = *(*int32)(unsafe.Add(a, _consts[76]))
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
	c = Fn26286(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9574(m, c&-8+24)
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
func Fn7758(m *base.Module, l0 int32, l1 int32) {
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
	Fn9614(m, f, h, 0, i, g)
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
	Fn9405(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = 0
	A = u + 16
	m.StepsLeft = a - 1
	n = Fn9463(m, A, c, c)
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
	Fn9406(m, j)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	y = *(*int32)(unsafe.Add(b, _consts[77]))
	if y != 0 {
		j = y
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn9471(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[77])) = z
	j = z
	goto c
j:
	K = *(*int32)(unsafe.Add(b, _consts[78]))
	m.StepsLeft = a - 1
	L = Fn11718(m, v, 8424514, K)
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
	Fn9613(m, p, 2)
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
	I = Fn26286(m, e+t)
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
	r = Fn9631(m, d, q)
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
func Fn7856(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn9614(m, e, f, 0, h, g)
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
	c = Fn7847(m, k+16, L, x, l, 2)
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
	Fn9613(m, 2, -1)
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
	v = Fn9631(m, d, u)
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
	A = *(*int32)(unsafe.Add(a, _consts[75]))
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if A == B {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[76]))
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C == D {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8748734, 0)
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
	P = Fn9438(m, F, c+16, O)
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
	Fn9526(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7923(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 5948
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 5947
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 12
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = n
	m.StepsLeft = c - 1
	h = Fn8026(m, n, a, -1, a+24, a+28)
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
	A = Fn8027(m, a, j-d-4)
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
func Fn8320(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, E, o, F, g, G, H, p, q, I, r, s, t, u, J int32
	var h, v, e, K, w, i, c, j, k, f, x, L, y, z, A, B int32
	var C, N, d, O, P, Q, D int32
	l = 0
	n = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != n {
		goto c
	}
	g = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto d
	}
	p = 1
	m.StepsLeft = b - 1
	q = Fn9631(m, g, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q != 0 {
		h = q
		goto b
	}
	r = g
	s = 9
	t = p
	u = 4
e:
	m.StepsLeft = b - 1
	Fn9614(m, s, t, 0, u, r)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	e = Fn9577(m, v, 2, 24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	w = 16
	i = e + w
	c = 0
	j = v
	k = h + w
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto g
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(N)
	m.StepsLeft = b - 1
	d = Fn9579(m, e, 1, c, 24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P & -513
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q&64 != 0 {
		goto h
	}
	D = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	m.StepsLeft = b
	return
c:
	o = 1
	m.StepsLeft = b - 1
	Fn9613(m, o, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		r = l
		s = n
		t = l
		u = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	h = H
	goto b
g:
	f = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= f {
		goto j
	}
	x = 192
	L = int32(uint32(f&x)>>6) | x
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(L)
	y = f & 191
	z = 2
	A = c + 1
k:
	*(*uint8)(unsafe.Add(a, uint32(A+i))) = uint8(y)
	B = c + z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	C = 1
	c = B
	j = j - C
	k = k + C
	goto f
j:
	y = f
	z = 1
	A = c
	goto k
h:
	D = 6
	goto i
}
func Fn8428(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	L = Fn11965(m, l0, n, 0)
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
func Fn8592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn8768(m, h, l0, l0+l1)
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
	w = Fn8748(m, c+92)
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
	D = Fn8577(m, d, g-d)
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
	F = *(*int32)(unsafe.Add(b, _consts[79]))
	m.StepsLeft = a - 1
	G = Fn10158(m, F, 8729310, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn8769(m, c+92)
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
	J = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	K = Fn10158(m, J, 8896289, 0)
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
	o = Fn8575(m)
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
	q = *(*int32)(unsafe.Add(b, _consts[79]))
	m.StepsLeft = a - 1
	r = Fn10158(m, q, 8792804, 0)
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
	t = Fn8576(m, e, f, l2, l4)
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
	Fn8769(m, f)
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
	y = Fn8575(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y|l4 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	B = Fn10158(m, A, 8896289, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = a - 1
	j = Fn8578(m)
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
func Fn8854(m *base.Module, l0 int32, l1 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	m.StepsLeft = b - 1
	p = Fn9651(m, n, 8637933, c)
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
	Fn9621(m, 2, 8451393, 0)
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
	e = Fn26286(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn9574(m, e&-8+24)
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
func Fn8947(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, s, t, u, i, v, w, x, y, e, j, z, A, k, B int32
	var C, D, l, E, n, g, F, h, G, o, H, p, q, I, f, r int32
	d = m.G0
	c = d + -64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	if t == 8 {
		goto d
	}
	i = 0
e:
	m.StepsLeft = b - 1
	v = Fn9652(m, s, i, 8486061, d+-48)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = *(*int32)(unsafe.Add(a, uint32(y-8)))
	if e == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+60))
	k = 0
	m.StepsLeft = b - 1
	B = Fn26352(m, A, k, k)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g = -1
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	h = Fn13151(m, e, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h == -1 {
		f = g
		goto c
	}
	if n != 0 {
		goto h
	}
	p = h
i:
	m.StepsLeft = b - 1
	q = Fn13132(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q == -1 {
		f = g
		goto c
	}
	f = p + q
c:
	if f == -1 {
		goto j
	}
	r = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	i = l0 + 16
	goto e
a:
	m.StepsLeft = b
	return
f:
	j = 0
	m.StepsLeft = b - 1
	Fn12111(m, j, 8465396, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8461444
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	if C == 8 {
		goto l
	}
	l = 2
m:
	m.StepsLeft = b - 1
	Fn9621(m, l, 8613803, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
l:
	l = 1
	goto m
h:
	m.StepsLeft = b - 1
	o = Fn13142(m, e, n)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o == -1 {
		f = g
		goto c
	}
	p = h + o
	goto i
j:
	r = 2
	goto k
}
func Fn8963(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, r, s, t, h, u, v, w, x, f, i, y, z, j, A int32
	var B, C, k, D, E, g, l, n, F, o, G, p, H, e, q int32
	d = m.G0
	c = d + -64
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	if s == 8 {
		goto d
	}
	h = 0
e:
	m.StepsLeft = b - 1
	u = Fn9652(m, r, h, 8486061, d+-48)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if f == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	j = 0
	m.StepsLeft = b - 1
	A = Fn26352(m, z, j, j)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g = -1
	l = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if l == 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn13155(m, f, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == -1 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn13142(m, f, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o == -1 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn13137(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == -1 {
		e = g
		goto b
	}
	e = n + o + p
b:
	if e == -1 {
		goto h
	}
	q = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	h = l0 + 16
	goto e
a:
	m.StepsLeft = b
	return
f:
	i = 0
	m.StepsLeft = b - 1
	Fn12111(m, i, 8465396, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8715606
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	if B == 8 {
		goto j
	}
	k = 2
k:
	m.StepsLeft = b - 1
	Fn9621(m, k, 8613803, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
j:
	k = 1
	goto k
h:
	q = 2
	goto i
}
func Fn8966(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, r, s, t, h, u, v, w, x, f, i, y, z, j, A int32
	var B, C, k, D, E, g, l, n, F, o, G, p, H, e, q int32
	d = m.G0
	c = d + -64
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	if s == 8 {
		goto d
	}
	h = 0
e:
	m.StepsLeft = b - 1
	u = Fn9652(m, r, h, 8486061, d+-48)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if f == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	j = 0
	m.StepsLeft = b - 1
	A = Fn26352(m, z, j, j)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g = -1
	l = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if l == 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn13156(m, f, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == -1 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn13142(m, f, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o == -1 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn13138(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == -1 {
		e = g
		goto b
	}
	e = n + o + p
b:
	if e == -1 {
		goto h
	}
	q = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	h = l0 + 16
	goto e
a:
	m.StepsLeft = b
	return
f:
	i = 0
	m.StepsLeft = b - 1
	Fn12111(m, i, 8465396, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8715606
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	if B == 8 {
		goto j
	}
	k = 2
k:
	m.StepsLeft = b - 1
	Fn9621(m, k, 8613803, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
j:
	k = 1
	goto k
h:
	q = 2
	goto i
}
func Fn9039(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, d, e, l, f, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J int32
	g = m.G0
	c = g - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 20
	m.StepsLeft = b - 1
	i = Fn9651(m, h, 8627696, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-32)))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn12115(m, 8465832, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	q = Fn13581(m, e, f+16, p, c+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	s = Fn11437(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn9668(m, l1, 8717076, 4, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn9663(m, l1, 8413355, 5, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn9663(m, l1, 8819237, 3, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn9663(m, l1, 8674772, 4, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn9663(m, l1, 8711180, 5, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn9663(m, l1, 8674032, 9, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+76)))
	m.StepsLeft = b - 1
	Fn9663(m, l1, 8757350, 11, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+78)))
	m.StepsLeft = b - 1
	Fn9663(m, l1, 8757376, 17, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto e
	}
	goto d
f:
	m.StepsLeft = b - 1
	Fn9626(m, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn9081(m *base.Module, l0 int32, l1 float64, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, B, c, o, f, p, q, C, D, E, F, g, r, s, h, t int32
	var u, G, d, H, I, i, J, K, v, w, L, N, j, O, P, x int32
	var y, k, z, l, A, Q, n, R, S, T int32
	var U int64
	_ = E
	e = 0
	B = m.G0
	c = B - 224
	m.G0 = c
	o = e
	f = e
	p = -1
	q = e
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 1 {
		goto c
	}
	h = q
	t = o
d:
	if t == 0 {
		goto e
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l2+13))) = uint8(T)
f:
	*(*int32)(unsafe.Add(a, _consts[83])) = h
a:
	m.G0 = c + 224
	m.StepsLeft = b
	return
c:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if C != 1 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 5
	*(*float64)(unsafe.Add(a, uint32(c)+192)) = l1
	E = 75658232
	F = *(*int32)(unsafe.Add(a, _consts[83]))
	g = c + 16
	*(*int32)(unsafe.Add(a, _consts[83])) = g
	r = c + 12
	s = 0
	if 0|base.B2i32(r == s) == s {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	h = F
	t = 0
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	goto h
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u)+6)))
	if G&4 != 0 {
		goto i
	}
	v = u
	w = f
j:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = w
	L = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	N = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	j = 0
	m.StepsLeft = b - 1
	Fn10209(m, v, L, N, j, 1, c+192, j, j)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto f
	}
k:
	P = int32(m.ExcTag)
	U = int64(m.ExcVals[0])
	m.ExcPending = 0
	if P == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = f
	m.StepsLeft = b - 1
	d = Fn9559(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	base.MemoryCopy(m, d, I, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if J&64 == 0 {
		goto n
	}
o:
	v = d
	w = d
	goto j
n:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	goto o
l:
	x = int32(U)
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	z = c + 12
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if base.B2i32(A == l)|base.B2i32(z == l) == l {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if n != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn26062(m, k, y)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q == z {
		goto s
	}
	n = 0
t:
	goto q
s:
	n = A
	goto t
r:
	R = *(*int32)(unsafe.Add(a, uint32(c)+220))
	o = y
	f = R
	p = n
	q = h
	goto b
}
func Fn9383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = Fn26243(m, l1, l2, K)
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
	S = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
	k = Fn26092(m, o, d+8, 1, d+4)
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
	x = *(*int32)(unsafe.Add(a, _consts[74]))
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
	l = Fn26092(m, y, e+8, 1, e+4)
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
	*(*int32)(unsafe.Add(a, _consts[74])) = p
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
	*(*int32)(unsafe.Add(a, _consts[74])) = q
	r = -1
	goto k
o:
	q = 8
	goto p
l:
	g = *(*int32)(unsafe.Add(a, _consts[74]))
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
	C = Fn9160(m, g, c+16, 256)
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
	Fn9413(m, l0, s, 8, s, 3, 8528451, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn7785(m, n, n, n)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9404(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn11437(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	q = Fn9660(m, c, p)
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
	t = *(*int32)(unsafe.Add(a, _consts[86]))
	if e != 0 {
		goto f
	}
	h = 8820537
g:
	m.StepsLeft = b - 1
	f = Fn10146(m, t, h)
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
	w = *(*int32)(unsafe.Add(a, _consts[85]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	i = c + 16
	m.StepsLeft = b - 1
	Fn9736(m, w, x, 8747190, 4, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12036(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[85]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn9741(m, A, B, 8731542, 7, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[85]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto h
	}
	k = 9104394
i:
	m.StepsLeft = b - 1
	Fn9742(m, E, F, 8717610, 11, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[85]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn9740(m, H, I, 8392439, 8, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[85]))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	m.StepsLeft = b - 1
	Fn9739(m, L, N, 8659004, 11, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	R = Fn11486(m, Q, c)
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
	s = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[87])))
	e = s
	goto e
f:
	h = e
	goto g
h:
	k = j
	goto i
}
func Fn9595(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[88]))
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
	N = Fn9532(m, c, f)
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
	u = Fn9581(m, l0, l1)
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
	T = Fn11484(m, S, int32(uint32(u)>>3), d+16)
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
	Fn9533(m, c, f)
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
	J = *(*int32)(unsafe.Add(a, _consts[89]))
	if J != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b - 1
	Fn9531(m, d)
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
	Fn11492(m, P, k)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, J, K, c, L, q, r, N, s, l, O, P, Q, R int32
	var t, g, S, T, d, U, u, v, V, w, n, W, X, Y, Z, x int32
	var h, aa, ab, e, ac, y, z, ad, A, o, ae, af, ag, ah, B, i int32
	var ai, aj, f, ak, C, D, al, E, p, am, an, ao, ap, F, j, aq int32
	var ar, as, k int32
	switch l0 - 2 {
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
	case 7:
		goto r
	case 8:
		goto s
	case 9:
		goto t
	default:
	}
u:
	m.StepsLeft = b
	return
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Fn26328(m, 8477038)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto u
r:
	m.StepsLeft = b - 1
	Fn9619(m, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return
q:
	aj = m.G0
	f = aj - 16
	m.G0 = f
	ak = *(*int32)(unsafe.Add(a, _consts[20]))
	if ak == 0 {
		goto v
	}
w:
	k = f
	goto b
p:
	ab = m.G0
	e = ab - 16
	m.G0 = e
	ac = *(*int32)(unsafe.Add(a, _consts[20]))
	if ac == 0 {
		goto x
	}
y:
	k = e
	goto b
o:
	T = m.G0
	d = T - 16
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, _consts[20]))
	if U == 0 {
		goto z
	}
A:
	k = d
	goto b
n:
	K = m.G0
	c = K - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, _consts[20]))
	if L == 0 {
		goto B
	}
C:
	k = c
	goto b
m:
	m.StepsLeft = b - 1
	Fn9618(m, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn9617(m, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	Fn9616(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn9615(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
B:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if q == 10 {
		goto D
	}
	s = l4
	l = q
E:
	switch l {
	case 0:
		t = 8631108
		goto g
	default:
	case 2:
		goto F
	case 3:
		goto G
	case 8:
		goto H
	}
	m.StepsLeft = b - 1
	R = Fn9609(m, l)
	a = m.M
	b = m.StepsLeft
	g = R
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn9620(m, l1, 8611350, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto C
D:
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	l = N
	goto E
g:
	g = t
	goto c
G:
	t = 8679740
	goto g
F:
	g = 8694138
	goto c
H:
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g = Q + 16
	goto c
z:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if u == 10 {
		goto I
	}
	w = l4
	n = u
J:
	switch n {
	case 0:
		x = 8631108
		goto h
	default:
	case 2:
		goto K
	case 3:
		goto L
	case 8:
		goto M
	}
	m.StepsLeft = b - 1
	Z = Fn9609(m, n)
	a = m.M
	b = m.StepsLeft
	h = Z
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	m.StepsLeft = b - 1
	Fn9620(m, l1, 8611201, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto A
I:
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = V
	goto J
h:
	h = x
	goto d
L:
	x = 8679740
	goto h
K:
	h = 8694138
	goto d
M:
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	h = Y + 16
	goto d
x:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if y == 10 {
		goto N
	}
	A = l4
	o = y
O:
	switch o {
	case 0:
		B = 8631108
		goto i
	default:
	case 2:
		goto P
	case 3:
		goto Q
	case 8:
		goto R
	}
	m.StepsLeft = b - 1
	ah = Fn9609(m, o)
	a = m.M
	b = m.StepsLeft
	i = ah
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	m.StepsLeft = b - 1
	Fn9620(m, l1, 8609097, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto y
N:
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	o = ad
	goto O
i:
	i = B
	goto e
Q:
	B = 8679740
	goto i
P:
	i = 8694138
	goto e
R:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	i = ag + 16
	goto e
v:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if C == 10 {
		goto S
	}
	E = l4
	p = C
T:
	switch p {
	case 0:
		F = 8631108
		goto j
	default:
	case 2:
		goto U
	case 3:
		goto V
	case 8:
		goto W
	}
	m.StepsLeft = b - 1
	ap = Fn9609(m, p)
	a = m.M
	b = m.StepsLeft
	j = ap
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	m.StepsLeft = b - 1
	Fn9620(m, l1, 8611098, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto w
S:
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	p = al
	goto T
j:
	j = F
	goto f
V:
	F = 8679740
	goto j
U:
	j = 8694138
	goto f
W:
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	j = ao + 16
	goto f
}
func Fn9637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn11918(m, o, l1, f+8)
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
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	if n != 0 {
		e = h
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn11853(m, c)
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
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	if t != 0 {
		goto b
	}
	goto k
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn11854(m, r)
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
	u = Fn9634(m, 8442845, l2)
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
func Fn10102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, _consts[90]))
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, _consts[91]))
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
	I = Fn9750(m, f+8, H+j)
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
	P = Fn10047(m, c+48)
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
	y = *(*int32)(unsafe.Add(a, _consts[92]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+64))
	o = 0
	m.StepsLeft = b - 1
	d = Fn10024(m, l0, (e-52)&255, o, o)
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
	B = Fn9971(m, c|8)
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
	Fn10007(m, f, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	L = Fn9971(m, c+32)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = L
	goto m
}
func Fn10276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, i, d, e, h, s, j, t, u, v, w, g, k, x int32
	var y, z, A, l, B, n, C, D, E, o, F, G, H, f, I, p int32
	var J, K, L int32
	var N int64
	q = m.G0
	c = q - 16
	m.G0 = c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r == 10 {
		goto d
	}
	d = l1
	e = 0
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if j&65280 != 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	v = Fn10275(m, u, c, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = g + 8
	if v != 0 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if A == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12035(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
c:
	if l2&6 == 0 {
		goto a
	}
	if e != 0 {
		goto i
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if H == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	p = I - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11380(m, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = i + 8
	e = i
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
	goto g
b:
	m.StepsLeft = b
	return 0
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if x != 0 {
		goto k
	}
l:
	N = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = N
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	goto c
k:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
	goto l
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12036(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9570(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
j:
	m.StepsLeft = b - 1
	Fn12035(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10340(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn11892(m, l0+H, i, s)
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
	d = Fn9574(m, k&-8+24)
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
	Fn10266(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 75657976
	goto d
}
func Fn10344(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn11892(m, l0+H, s, i)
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
	d = Fn9574(m, k&-8+24)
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
	Fn10267(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 75657976
	goto d
}
func Fn10382(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, v, j, w, x, y, z, e, c, f, A, k, B, l int32
	var C, D, E, g, F, n, G, o, H, I, J, K, p, L, q, r int32
	var N, s, O, t, u, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if i != w {
		goto f
	}
	if uint32(i) < 4 {
		goto g
	}
	m.StepsLeft = b - 1
	x = Fn11906(m, h, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = z
	c = x
b:
	f = l0 + e
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if A == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn12035(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if F == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn12035(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	if J != 0 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if N != 1 {
		t = r
		goto e
	}
	u = r
k:
	m.StepsLeft = b - 1
	P = Fn10296(m, l0, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return P
f:
	e = d
	c = 0
	goto b
g:
	e = d
	c = 1
	goto b
a:
	m.StepsLeft = b
	return 0
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return t
l:
	if c == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if O == 1 {
		u = s
		goto k
	}
	t = s
	goto e
i:
	if p == 34 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto n
	}
	q = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = q
	m.StepsLeft = b
	return l1 + 28
n:
	q = 3
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn10384(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10273(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 75657976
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
	y = Fn11906(m, d, l)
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
	Fn12035(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[20]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if I != 1 {
		t = r
		goto e
	}
	u = r
l:
	m.StepsLeft = b - 1
	K = Fn10296(m, l0, u)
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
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
func Fn10390(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10273(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 75657976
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
	y = Fn11906(m, d, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = y ^ 1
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
	Fn12035(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[20]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if I != 1 {
		t = r
		goto e
	}
	u = r
l:
	m.StepsLeft = b - 1
	K = Fn10296(m, l0, u)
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
	c = 1
	g = f
	goto c
h:
	c = 0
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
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
func Fn10407(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn10393(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn10296(m, l0, u)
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
	L = Fn11931(m, e, f)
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
func Fn10408(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = Fn10393(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn10296(m, l0, u)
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
	J = Fn11931(m, e, f)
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
func Fn10424(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn10410(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn10296(m, l0, u)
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
	L = Fn11931(m, e, f)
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
func Fn10425(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = Fn10410(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn10296(m, l0, u)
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
	J = Fn11931(m, e, f)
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
func Fn10427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn11900(m, c, d)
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
	Fn12035(m, y)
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
	Fn12035(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[20]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn10296(m, l0, p)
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
	Fn10267(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 75657976
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn10266(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 75657976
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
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
func Fn10438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn11900(m, c, d)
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
	Fn12035(m, y)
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
	Fn12035(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[20]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn10296(m, l0, p)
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
	Fn10267(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 75657976
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn10266(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 75657976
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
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
func Fn10457(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, v, c, w, x, g, d, y, z, i, A, B, C, j, D, E int32
	var F, G, p, H, k, I, f, q, r, s, h, l, t, J, n, K int32
	var e, L, u, N, O, P, Q int32
	o = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	g = l0 + x
	d = l0 + w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if y == o {
		f = d
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z == 10 {
		goto d
	}
	k = d
e:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	f = k
b:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	h = q
	l = s
	t = r
f:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + J
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	if l&65280 != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	u = L - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if O&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11380(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return Q + 28
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if A != 0 {
		goto j
	}
	p = i + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if H == 0 {
		f = p
		goto b
	}
	k = p
	goto e
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	j = Fn10276(m, d, g, 2, int32(uint32(C)>>31), c+12)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(j)+4))
		F = *(*int32)(unsafe.Add(a, uint32(j)+8))
		G = *(*int32)(unsafe.Add(a, uint32(j)))
		h = G
		l = F
		t = E
		goto f
	}
c:
	m.StepsLeft = b
	return 0
g:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
	goto h
i:
	m.StepsLeft = b - 1
	Fn12035(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn10507(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10273(m, j, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	f = 75657976
	n = A
g:
	if n&255 == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	g = Fn11865(m, f)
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
	Fn9526(m, c)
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
func Fn10534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aa = Fn10269(m, l0, f, d, l2)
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
	aj = Fn26273(m, p+16, c+16, K)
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
	ak = Fn10258(m, l0, c)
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
	ae = Fn11996(m, c)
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
	au = Fn10256(m, l0, C)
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
func Fn10605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	u = Fn11356(m, l1, l2)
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
	Fn11919(m, d)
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
	Fn11355(m, f, 0, l2, l3)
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
	Fn11357(m, l1, d, 0, l2, l3)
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
	Fn11917(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = d
	goto a
}
func Fn10609(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[20]))
	if E != 0 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if G != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	H = Fn10296(m, l0, l)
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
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
	if u == 26 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn11884(m, c)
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
	Fn11859(m, 18)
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
func Fn10612(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[20]))
	if E != 0 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if G != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	H = Fn10296(m, l0, l)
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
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
	if u == 26 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn11884(m, c)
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
	Fn11859(m, 18)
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
func Fn10628(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, e, h, o, b, p, q, r, i, s, t, u, v, w, g, x int32
	var y, j, z, A, f, B, C, D, k, E, F, l, G, d int32
	var H, I, J, K int64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + n
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = h + o
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = r<<1 + 6
	if int32(uint32(q)>>(uint(i)%32))&3 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B == 10 {
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	d = l1
a:
	m.StepsLeft = c
	return d + 28
c:
	H = *(*int64)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if t == 10 {
		d = l1
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if int32(uint32(w)>>(uint(i)%32))&2 != 0 {
		d = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	g = Fn9550(m)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	I = *(*int64)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	m.StepsLeft = c - 1
	Fn12105(m, 8, 8750658, j)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = A
		goto a
	}
b:
	m.StepsLeft = c
	return 0
d:
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	k = D - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if k == 0 {
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if F == 0 {
		d = l1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	d = l1
	goto a
e:
	m.StepsLeft = c - 1
	Fn9570(m, f)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = l1
	goto a
}
func Fn10686(m *base.Module, l0 int32, l1 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, _consts[95]))
	z = *(*int32)(unsafe.Add(a, _consts[96]))
	if uint32(au-z) < uint32(y) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = z + y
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
	C = *(*int32)(unsafe.Add(a, _consts[97]))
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
	ae = Fn26273(m, i+16, e+16, H)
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
	K = *(*int32)(unsafe.Add(a, _consts[97]))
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
	ai = Fn26273(m, k+16, f+16, P)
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
	aj = Fn10656(m, l0, l1)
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
	Fn10285(m, g)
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
	am = *(*int32)(unsafe.Add(a, _consts[98]))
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
	av = Fn10228(m, y)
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
func Fn10996(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10262(m, f, j)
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
	e = Fn9550(m)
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
	Fn12035(m, H)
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
func Fn10997(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10273(m, i, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 75657976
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
	Fn10262(m, f, l)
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
	e = Fn9550(m)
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
func Fn11037(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn11865(m, e)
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
	Fn10273(m, l, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		v = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
		e = 75657976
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
	Fn11032(m, f, h, c, l1, l0)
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
	Fn9526(m, d)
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
	Fn10605(m, i, r, l1, l0)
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
func Fn11054(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12035(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
d:
	Y = *(*int32)(unsafe.Add(a, _consts[20]))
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
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if ab != 1 {
		D = B
		goto e
	}
	E = B
o:
	m.StepsLeft = b - 1
	ad = Fn10296(m, l0, E)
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
	h = Fn10213(m, J, K, 128)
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
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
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
func Fn11109(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12036(m, c+56)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12036(m, c+72)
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
	Fn12035(m, D)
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
	o = Fn11104(m, l0, l1)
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
	Fn12105(m, 8, 8750807, 0)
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
func Fn11351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, d, n, o, c, p, e, q, g, h, r, s, t, u, i int32
	var f, j, v, b int32
	if l0&65536 != 0 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
		l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[99])))
		d = l
	} else {
		d = 0
	}
	if l0&131072 != 0 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
		o = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[99])))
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
			q = *(*int32)(unsafe.Add(a, _consts[100]))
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
					t = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[99])))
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
								v = *(*int32)(unsafe.Add(a, _consts[100]))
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
func Fn11655(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[101]))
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
	Fn12107(m, 1, 8711933, f)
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
	e = *(*int32)(unsafe.Add(a, _consts[102]))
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
	c = Fn9574(m, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[102])) = c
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
	w = Fn11433(m, l1+44, 8538287, 11)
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
	if base.B2i32(g == 4407)|base.B2i32(g == x)|base.B2i32(g == 7883) == x {
		goto p
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = 7883
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	E = Fn9524(m, 24)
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
func Fn11819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, D, E, c, F, G, p, q, H, f, i, I, J, r, K, L int32
	var N, O, P, d, j, g, s, Q, R, S, t, u, h, v, w, x int32
	var T, k, e, U, V, W, X, Y, Z, aa, y, ab, ac, ad, ae, af int32
	var ag, z, ah, A, B, ai, l, n, aj, C, ak int32
	_, _, _ = L, X, ae
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.StepsLeft = b - 1
	c = m.T0[E].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[20]))
	if G == 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
f:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	if H&32 == p {
		goto d
	}
	f = c + 40
	i = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(I) <= uint32(i) {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if J == 0 {
		goto i
	}
	r = f + 4
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K | 2
i:
	f = f + 16
	i = i + 1
	goto h
j:
	L = 75658300
	N = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	d = P
	j = O
	g = o
	s = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Q&4 != 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = S
	u = g
	h = R
	v = d + 24
m:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w != 0 {
		goto n
	}
o:
	d = v
	j = j - 1
	g = u
	s = h
	goto k
d:
	goto j
b:
	*(*int32)(unsafe.Add(a, _consts[103])) = N
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B)+18)))
	if ai&32 == A {
		goto e
	}
	l = c + 40
	n = A
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if uint32(aj) <= uint32(n) {
		goto e
	}
	C = l + 4
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ak & -3
	l = l + 16
	n = n + 1
	goto p
q:
	z = 0
	m.StepsLeft = b - 1
	Fn12111(m, z, 8514391, z)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
l:
	t = g
	u = g + 1
	h = s
	v = d + 16
	goto m
n:
	if w == 10 {
		goto r
	}
	k = d
s:
	if h == 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, h, k, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	ag = *(*int32)(unsafe.Add(a, _consts[20]))
	if ag != 0 {
		goto b
	}
	goto o
r:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if T != 1 {
		goto q
	}
	k = x + 8
	goto s
t:
	m.StepsLeft = b - 1
	e = Fn11862(m, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, e, k, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	y = aa - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9526(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
e:
	goto g
}
func Fn11997(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var a, f, c, v, w, x, y, z, A, B, C, d, l, D, g, n int32
	var E, o, h, F, i, p, G, q, j, H, k, r, I, s, t, J int32
	var u int32
	a = l0
	f = l1
	c = 5381
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if 8 <= uint32(f) {
		goto h
	}
	switch f - 1 {
	case 0:
		goto i
	case 1:
		k = a
		r = c
		goto a
	case 2:
		goto j
	case 3:
		i = a
		p = c
		goto b
	case 4:
		goto k
	case 5:
		g = a
		n = c
		goto c
	case 6:
		goto l
	default:
		u = c
	}
m:
	m.StepsLeft = e
	return u | -2147483648
h:
	v = int32(*(*int8)(unsafe.Add(b, uint32(a+7))))
	w = int32(*(*int8)(unsafe.Add(b, uint32(a+6))))
	x = int32(*(*int8)(unsafe.Add(b, uint32(a+5))))
	y = int32(*(*int8)(unsafe.Add(b, uint32(a+4))))
	z = int32(*(*int8)(unsafe.Add(b, uint32(a+3))))
	A = int32(*(*int8)(unsafe.Add(b, uint32(a+2))))
	B = int32(*(*int8)(unsafe.Add(b, uint32(a+1))))
	C = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	d = 33
	l = 8
	a = a + l
	f = f - l
	c = v + (w+(x+(y+(z+(A+(B+(C+c*d)*d)*d)*d)*d)*d)*d)*d
	goto g
d:
	J = int32(*(*int8)(unsafe.Add(b, uint32(t))))
	u = J + s*33
	goto m
a:
	I = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	s = I + r*33
	t = k + 1
	goto d
e:
	H = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	k = j + 1
	r = H + q*33
	goto a
b:
	G = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	q = G + p*33
	j = i + 1
	goto e
f:
	F = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	i = h + 1
	p = F + o*33
	goto b
c:
	E = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	o = E + n*33
	h = g + 1
	goto f
l:
	D = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	g = a + 1
	n = D + c*33
	goto c
i:
	s = c
	t = a
	goto d
j:
	q = c
	j = a
	goto e
k:
	o = c
	h = a
	goto f
}
func Fn12449(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(b, _consts[104]))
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
	o = Fn12619(m, k)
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
	B = *(*int32)(unsafe.Add(b, _consts[28]))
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
	F = *(*int32)(unsafe.Add(b, _consts[28]))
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
	L = *(*int32)(unsafe.Add(b, _consts[28]))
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
	n = Fn12619(m, l)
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
	D = *(*int32)(unsafe.Add(b, _consts[28]))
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
	H = *(*int32)(unsafe.Add(b, _consts[28]))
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
	J = *(*int32)(unsafe.Add(b, _consts[28]))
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
func Fn12452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, j, b, k, l, n, o, p, g, h, q, r, s, t, f, u int32
	var i, v, w, x, y, z, A, B, C, D, d int32
	_, _, _ = q, v, x
	e = 0
	j = m.G0
	b = j - 112
	m.G0 = b
	if l1 == e {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if k != 1 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	if l != 18 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(c, uint32(l1)+8))
	m.StepsLeft = a - 1
	o = Fn12460(m, l0, n, b+108)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o < 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+108))
	if g != 0 {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(b)+32)) = h
	m.StepsLeft = a - 1
	q = Fn26251(m, b+48, 50, 8520570, b+32)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
e:
	m.StepsLeft = a - 1
	s = Fn12451(m, l0, b+48, b+108)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s < 0 {
		goto f
	}
	f = 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(c, uint32(b)+108))
	if u != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(c, uint32(l1)+8))
	m.StepsLeft = a - 1
	C = Fn12402(m, l0, B, b+48)
	c = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = C
a:
	m.G0 = b + 112
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	*(*int64)(unsafe.Add(c, uint32(b)+48)) = 32770348699510116
	goto e
f:
	d = 0
	goto a
h:
	if f == 1001 {
		goto i
	}
	i = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	if i == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = i
	m.StepsLeft = a - 1
	x = Fn26251(m, b+48, 50, 8813834, b+16)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	z = Fn12451(m, l0, b+48, b+108)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if 0 <= z {
		f = f + 1
		goto g
	}
	d = 0
	goto a
i:
	d = 0
	goto a
j:
	*(*int32)(unsafe.Add(c, uint32(b))) = f
	m.StepsLeft = a - 1
	v = Fn26251(m, b+48, 50, 8813810, b)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12528(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn12801(m)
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
	D = Fn12530(m, B, l0, C)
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
	i = Fn12820(m, G)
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
	J = Fn12796(m, i)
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
	Fn12531(m, j, 5000, L, 1)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	m.StepsLeft = b - 1
	N = Fn12532(m, l0, l1, 505, 2, s, j, e, e, 9074993, c)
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
	Fn12805(m, P)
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
	w = Fn12796(m, l)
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
	Fn12529(m, l0)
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
	Fn12529(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = p
	goto c
}
func Fn12593(m *base.Module, l0 int32) int32 {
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
	y = Fn12180(m, l0, 0)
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
func Fn12678(m *base.Module, l0 int32) {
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
	S = Fn12327(m, l0)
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
	K = Fn12327(m, l0)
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
func Fn12694(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, T, n, U, t, B, u, v, V, W, C, X, D, E, F, G int32
	var o, Y, Z, H, c, e, w, aa, ab, ac, ad, ae, g, af, ag, p int32
	var ah, ai, aj, ak, I, f, d, J, x, K, L, h, q, al, am, N int32
	var i, an, j, r, y, O, z, s, A, P, Q, R, S, ao, k int32
	l = 0
	T = m.G0
	n = T - 16
	m.G0 = n
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U != 1 {
		k = l
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = 8828525
	if t != B {
		goto e
	}
f:
	F = 0
g:
	G = F
h:
	if G != 0 {
		k = l
		goto b
	}
	o = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Z = Fn12625(m, Y, 8828525)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		h = o
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if H == 0 {
		h = o
		goto c
	}
	c = H
	e = o
	w = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aa != 0 {
		f = e
		d = w
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ac = Fn12625(m, ab, 8458538)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ae = Fn12625(m, ad, 8443294)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto k
	}
	g = c
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ag = Fn12625(m, af, 8419213)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		f = e
		d = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		f = e
		d = g
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ah != 3 {
		f = e
		d = g
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ai != 0 {
		f = e
		d = g
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+40))
	m.StepsLeft = b - 1
	ak = Fn12625(m, aj, 8707931)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		goto m
	}
	I = 1
n:
	f = I
	d = g
a:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if J != 0 {
		c = J
		e = f
		w = d
		goto i
	}
	x = 0
	if base.B2i32(f == x)|base.B2i32(d == x) != 0 {
		h = x
		goto c
	}
	K = 1
	L = d
o:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = K
	h = L
c:
	if h == 0 {
		k = l
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if q == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if al != 3 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if am != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if N != 0 {
		i = N
		goto p
	}
d:
	i = 9104394
p:
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if an == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	ao = Fn12693(m, i, l1+8)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		k = l
		goto b
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	k = 1
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return k
e:
	if t == 0 {
		goto s
	}
	u = t
	v = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[105]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[105]))))
	D = W - X
	if D != 0 {
		F = D
		goto g
	}
	E = 1
	if C != 0 {
		u = u + E
		v = v + E
		goto t
	}
	goto f
s:
	G = -1
	goto h
j:
	K = 0
	L = c
	goto o
k:
	g = w
	goto l
m:
	I = e
	goto n
q:
	m.StepsLeft = b - 1
	j = Fn26286(m, i)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto u
	}
	r = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(r+i))))
	if base.B2i32(y != 32)&(base.B2i32(y == 11)|base.B2i32(uint32((y-14)&255) < 251)) != 0 {
		z = r
		goto w
	}
	O = r + 1
	if j != O {
		r = O
		goto v
	}
	z = j
w:
	s = j
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(s+(i-1)))))
	if base.B2i32(A != 32)&(base.B2i32(A == 11)|base.B2i32(uint32((A-14)&255) < 251)) != 0 {
		R = z
		S = s
		goto y
	}
	P = s - 1
	if P != 0 {
		s = P
		goto x
	}
	Q = z
z:
	R = Q
	S = 0
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto r
u:
	Q = 0
	goto z
}
func Fn12713(m *base.Module, l0 int32, l1 int32) {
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
	K = Fn12585(m, f, 1, 9062011)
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
	N = Fn12614(m, f, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn12585(m, f, 1, 8949356)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	S = Fn12614(m, f, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	U = Fn12585(m, f, 2, 9049787)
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
		d = 8571932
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
	ah = Fn12614(m, f, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
q:
	m.StepsLeft = b - 1
	ak = Fn12585(m, f, 1, 9051910)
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
	C = Fn12585(m, f, 1, 9104343)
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
	H = Fn12585(m, F, G*r, l0+24)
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
	Fn12714(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto q
a:
	m.StepsLeft = b - 1
	af = Fn12625(m, e+1, d)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(af == 0)
	goto c
e:
	d = l
	e = c
	goto a
p:
	l = 8780670
	goto e
o:
	l = 8400018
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
		d = 8673024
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
	l = 8719054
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
		d = 8798132
		e = c + 1
		goto a
	}
k:
	z = c + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch aa | 32 - 104 {
	case 0:
		d = 8799038
		e = z
		goto a
	default:
		h = g
		goto c
	case 7:
	}
	d = 8468353
	e = z
	goto a
x:
	A = c + 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch ac | 32 - 99 {
	case 0:
		d = 8700338
		e = A
		goto a
	default:
		h = g
		goto c
	case 3:
	}
	d = 8563286
	e = A
	goto a
w:
	d = 8571873
	e = i
	goto a
v:
	d = 8748392
	e = i
	goto a
u:
	d = 8673910
	e = i
	goto a
}
func Fn12799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, f, g, s, h, o, i, t, c, u, v, w, x, y, j, p int32
	var e, q, z, k, A, r, B, l, d, C int32
	n = 0
	if l1 <= 255 {
		goto f
	}
	if base.B2i32(uint32(l1) < 55296)|base.B2i32(uint32(l1-57344) < 8190)|base.B2i32(uint32(l1-65536) <= 1048575) != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
g:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a
	return base.B2i32(l1 == C)
a:
	m.StepsLeft = a
	return d
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(f-100) < 37 {
		goto d
	}
	switch f - 1 {
	case 0, 3, 4:
		d = -1
		goto a
	case 1:
		goto g
	case 2:
		goto h
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto d
	default:
		l = n
	}
e:
	d = l
	goto a
f:
	if 31 < l1 {
		goto b
	}
	if base.B2i32(int32(1)<<(uint(l1)%32)&9728 == 0)|base.B2i32(13 < uint32(l1)) != 0 {
		d = -1
		goto a
	}
	goto b
d:
	k = 0
	A = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	r = Fn12830(m, f, l1, k, k, A)
	b = m.M
	a = m.StepsLeft
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B == k {
		l = r
		goto e
	}
	l = base.B2i32(r == 0)
	goto e
h:
	g = 0
	s = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if s <= g {
		d = g
		goto a
	}
	h = g
	o = 0
	i = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(b, uint32(t+i)))
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+4))
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	y = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	j = Fn12830(m, v, l1, w, x, y)
	b = m.M
	a = m.StepsLeft
	switch u {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if j == 0 {
		e = 1
		goto c
	}
	m.StepsLeft = a
	return 0
l:
	d = e
	goto a
c:
	q = o + 1
	z = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if q < z {
		h = e
		o = q
		i = i + 4
		goto i
	}
	goto l
j:
	if j != 0 {
		goto m
	}
	p = h
n:
	e = p
	goto c
k:
	if j == 0 {
		e = h
		goto c
	}
	m.StepsLeft = a
	return 0
m:
	p = 1
	goto n
}
func Fn12813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[104]))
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
	s = Fn12619(m, l3)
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
	z = Fn12811(m, l0, l1, l2, c)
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
	Fn12199(m, g, g, g, 14, g)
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
	i = Fn26286(m, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn26286(m, l3)
	a = m.M
	b = m.StepsLeft
	k = i + h
	u = *(*int32)(unsafe.Add(a, _consts[104]))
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
	Fn12797(m, c)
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
	Fn12797(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn12823(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, f, g, k, x, l, y, h, n, o, i, z, A, p, B int32
	var C, q, D, j, E, r, s, t, c, F, G, e, H, I, u, v int32
	w = m.G0
	d = w - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k == 94 {
		goto d
	}
	h = k
	n = g
e:
	if h == 93 {
		goto a
	}
	o = h
	i = n
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z != 0 {
		goto a
	}
	if o != 45 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = i + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(A) <= uint32(p-B) {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if C != 91 {
		goto c
	}
	q = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + q
	m.StepsLeft = b - 1
	Fn12823(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if E == 93 {
		goto g
	}
	r = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 8780191
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	c = 0
	m.StepsLeft = b - 1
	F = Fn12209(m, c, c, c, c, c, 14, r, 3, c, t, s, c, j-s, 9074883, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if 0 <= F {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	e = 0
	m.StepsLeft = b - 1
	Fn12199(m, e, e, e, 14, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = base.B2i32(f == 0)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 1
	m.StepsLeft = b - 1
	Fn12825(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
		h = y
		n = l
		goto e
	}
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn12825(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if v != 93 {
		o = v
		i = u
		goto f
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + 1
	goto a
}
func Fn12844(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn26286(m, l1)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, _consts[104]))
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
	Fn12199(m, v, u, w, 19, 0)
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
func Fn12855(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn12617(m, s, 4, l0+80, 16)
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
	y = *(*int32)(unsafe.Add(a, _consts[104]))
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
	Fn12199(m, n, o, E, 18, 0)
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
	p = *(*int32)(unsafe.Add(a, _consts[104]))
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
	Fn12199(m, j, k, w, 18, 0)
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
func Fn13121(m *base.Module, l0 int32) int32 {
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
func Fn13341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn13334(m, l0, c, 4)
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
	Fn13318(m, l0, 8545357)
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
	Fn13334(m, l0, c, d)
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
	z = Fn13882(m, y, c, d)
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
	Fn13334(m, l0, c, 4)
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
	Fn13319(m, l0, 8545357)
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
func Fn13366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, i, j, d, B, e, c, C, k, l, D, n, E, F, f int32
	var o, p, q, r, G, H, s, I, J, K, t, u, L, N, O, P int32
	var v, g, h, w, Q, R, x, S, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if z != A {
		*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8792918
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = l3
	if l5 != 0 {
		goto e
	}
	i = 2
f:
	j = l0 + 232
	d = 1024
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if B != 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(d) < uint32(e) {
		goto h
	}
	c = e
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e - c
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = l1
	f = c
	o = base.B2i32(c == 0)
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if p == 0 {
		goto m
	}
	r = p
n:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	s = 0
	if base.B2i32(H == s)|o == s {
		goto o
	}
p:
	if G != 0 {
		goto q
	}
	t = i
r:
	m.StepsLeft = b - 1
	u = Fn13896(m, j, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if u != 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	if O != 0 {
		d = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if P != 0 {
		d = f
		goto a
	}
	v = 0
	g = v
	h = v
c:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = w
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = Q + h
	R = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if R == w {
		goto t
	}
u:
	m.StepsLeft = b
	return
e:
	i = 4
	goto f
g:
	f = d
	o = 0
	goto l
h:
	c = d
	goto i
j:
	m.StepsLeft = b - 1
	Fn13334(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	l = 768
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if D&32 != 0 {
		goto v
	}
	n = base.B2i32(k&2048 == 0)
w:
	if n == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	F = Fn13882(m, E, l1, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = F
d:
	goto k
b:
	m.StepsLeft = b
	return
v:
	n = base.B2i32(k&l != l)
	goto w
m:
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = q
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	r = q
	goto n
o:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	J = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if !(J < 0) {
		K = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+448)) = uint8(K)
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 9012397
	g = -3
	h = r
	goto c
q:
	t = 0
	goto r
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	g = u
	h = N
	goto c
t:
	x = g + 7
	if uint32(x) <= 9 {
		goto x
	}
	y = 8747028
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = y
	goto u
x:
	S = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[106])))
	y = S
	goto y
}
func Fn13370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, f, s, g, h, t, i, u, v, d, w, x, j, k, y int32
	var z, A, B, C, D, l, n, o, E, F, G, H, I, J, p, K int32
	var e, L, q int32
	r = m.G0
	b = r - 16
	m.G0 = b
	if l0 != 0 {
		goto b
	}
c:
	d = 0
	m.StepsLeft = c - 1
	w = Fn13341(m, l0, d, d)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	q = d
e:
	m.G0 = b + 16
	m.StepsLeft = c
	return q
b:
	f = b + 7
	m.StepsLeft = c - 1
	Fn13334(m, l0, f, 9)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	h = 768
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if t&32 != 0 {
		goto f
	}
	i = base.B2i32(g&2048 == 0)
g:
	if i == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = c - 1
	v = Fn13882(m, u, f, 9)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = v
h:
	goto c
a:
	m.StepsLeft = c
	return 0
f:
	i = base.B2i32(g&h != h)
	goto g
d:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	k = j & 255
	if j < 0 {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	l = B | (C<<16 | k<<24 | D<<8)
j:
	n = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	o = n & 255
	if n < 0 {
		goto k
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	p = H | (I<<16 | o<<24 | J<<8)
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto m
	}
n:
	q = 3
	goto e
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	l = 0 - (y*2147418112-(z|(A<<8|k<<24)))&2147483647
	goto j
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	p = 0 - (E*2147418112-(F|(G<<8|o<<24)))&2147483647
	goto l
m:
	*(*uint8)(unsafe.Add(a, uint32(l1)+148)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = l
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L | 256
	goto n
}
func Fn13384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn13312(m, l0, 8685578)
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
	Fn13314(m, l0, 8648736)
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
	Fn13312(m, l0, 8648736)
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
	Fn13296(m, l0, l1, 4096, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn13327(m, l0, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = 0
	m.StepsLeft = b - 1
	u = Fn13328(m, l0, 768)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = u
	m.StepsLeft = b - 1
	j = Fn13328(m, l0, 768)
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
func Fn13489(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, e, l, w, n, o, d, x, R, y, z, A, S, B, T, U int32
	var V, W, X, Y, p, Z, aa, C, D, E, F, G, H, ab, q, r int32
	var I, s, t, J, ac, h, k, ad, K, ae, af, u, L, b, g, ag int32
	var v, f, N, ah, O, i, P int32
	var ai, j, aj int64
	Q = m.G0
	e = Q - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l2
	l = e + 4
	w = l0 + 8
	n = m.G0
	o = n + -64
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = l2
	m.StepsLeft = c - 1
	d = Fn26148(m, n+-8, n+-56)
	a = m.M
	c = m.StepsLeft
	if d == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if y <= 79 {
		goto h
	}
	A = y
i:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = 5
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = S<<(uint(B)%32) + T<<11 + int32(uint32(U)>>1)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = W + (A<<9 + X<<(uint(B)%32)) + 24608
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(Y)
	p = 0
c:
	m.G0 = o - -64
	if p < 0 {
		goto j
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	C = 18
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(ai) <= uint64(l1) {
		q = C
		goto d
	}
	D = base.I32_wrap_i64(l1)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = *(*int32)(unsafe.Add(a, uint32(E+D<<4)+4))
	if F != 0 {
		r = F
		goto e
	}
	G = E + D<<4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		q = C
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(G)+12)))
	if ab&1 == 0 {
		r = H
		goto e
	}
	q = 23
d:
	m.StepsLeft = c - 1
	Fn13463(m, l0+8, q, 0)
	a = m.M
	c = m.StepsLeft
	r = 0
e:
	if r != 0 {
		goto k
	}
	O = -1
l:
	i = O
a:
	P = i
m:
	m.G0 = e + 16
	m.StepsLeft = c
	return P
g:
	*(*int32)(unsafe.Add(a, uint32(l))) = 2162688
	x = -1
	if w == 0 {
		p = x
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = c - 1
	Fn13463(m, w, 18, R)
	a = m.M
	c = m.StepsLeft
	p = x
	goto c
h:
	z = 80
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	A = z
	goto i
j:
	P = -1
	goto m
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I&2 != 0 {
		goto n
	}
	if I&8 != 0 {
		goto o
	}
	J = e + 8
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = ac + base.I32_wrap_i64(l1)<<4
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k == 0 {
		goto b
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(k)+92)))
	if ad != 1 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if K != 0 {
		goto p
	}
q:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if af != 0 {
		goto b
	}
	u = l0 + 8
	if u != 0 {
		goto r
	}
s:
	i = -1
	goto a
n:
	s = l0 + 8
	if s != 0 {
		goto t
	}
u:
	i = -1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = 25
	goto u
o:
	t = l0 + 8
	if t != 0 {
		goto v
	}
w:
	i = -1
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = 34
	goto w
b:
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if L != 0 {
		f = L
		goto f
	}
	m.StepsLeft = c - 1
	b = Fn26299(m, 112)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	if b != 0 {
		f = b
		goto f
	}
	v = l0 + 8
	if v != 0 {
		goto z
	}
A:
	i = -1
	goto a
p:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ae&64 != 0 {
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = 28
	goto s
f:
	*(*uint16)(unsafe.Add(a, uint32(f)+22)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(Z)
	if J != 0 {
		goto B
	}
	N = 0
C:
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(N)
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ah | 32
	O = 0
	goto l
x:
	if k != 0 {
		goto D
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 656191
	*(*int64)(unsafe.Add(a, uint32(b))) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	m.StepsLeft = c - 1
	Fn1644(m, b+52)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2118778880
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(g)
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = j
E:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto y
D:
	base.MemoryCopy(m, b, k, int32(112))
	goto E
z:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = 14
	goto A
B:
	aj = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(f)+104)) = aj
	N = 1
	goto C
}
func Fn13594(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, af, y, a9, ba, bb, bc, z, bd, be, bf, ag, bg, bh, bi, bj int64
	var bk, ah, bl, bm, bn, bo, ai, bp, bq, br, bs, bt, aj, bu, bv, bw int64
	var A, bx, ak, B, al, by, bz, am, an, bA, C, n, ao, bB, bC, u int32
	var ap, bD, f, D, aq, ar, bE, bF, E, o, e, p, v, as, bG, at int32
	var bH, F, j, au, G, k, bI, bJ, av, aw, i, H, I, J, K, ax int32
	var q, ay, az, bK, aA, L, aB, aC, r, c, N, O, aD, aE, bL, aF int32
	var aG, g, P, Q, R, bM, bN, aH, S, w, T, U, aI, aJ, aK, V int32
	var aL, s, aM, aN, bO, aO, aP, aQ, W, d, l, aR, bP, aS, aT, h int32
	var X, Y, Z, bQ, bR, aU, aa, x, ab, ac, aV, aW, aX, ad, aY, t int32
	var aZ, a0, bS, a1, a2, a3, a4, bT, ae, a5, bU, a6, bV, a7 int32
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(a8) <= uint64(l1) {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ak = base.I32_wrap_i64(l1)
	B = bx + ak<<4
	al = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if al != 0 {
		goto u
	}
	if l2 != 0 {
		goto a
	}
v:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	if bz != 1 {
		goto a
	}
	am = 0
w:
	an = 0
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if bA == an {
		f = an
		goto f
	}
	C = 8
	n = l0 + C
	m.StepsLeft = b - 1
	ao = Fn13452(m, l0, l1, C, n)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	m.StepsLeft = b - 1
	bC = Fn13589(m, bB, 0, C, n)
	a = m.M
	b = m.StepsLeft
	u = bC
y:
	if u == 0 {
		a7 = -1
		goto g
	}
	ap = 0
	m.StepsLeft = b - 1
	af = Fn13510(m, l0, u, ap, ap)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto h
	}
	if base.B2i32(af < 0)|base.B2i32(l1 == af) != 0 {
		f = u
		goto f
	}
	if n != 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return -1
t:
	A = l0 + 8
	if A != 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return -1
B:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = 18
	goto C
g:
	m.StepsLeft = b
	return a7
a:
	a4 = ak << 4
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = *(*int32)(unsafe.Add(a, uint32(a4+bT)+4))
	if ae != 0 {
		goto D
	}
E:
	a5 = 0
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a6 = bU + a4
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a5
	m.StepsLeft = b - 1
	Fn13596(m, a6)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto h
	}
	a7 = a5
	goto g
u:
	if l2 != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if by&2 == 0 {
		goto v
	}
	am = 1
	goto w
f:
	if am == 0 {
		o = 0
		goto i
	}
	D = 0
	aq = l0 + 8
	m.StepsLeft = b - 1
	ar = Fn13452(m, l0, l1, D, aq)
	a = m.M
	b = m.StepsLeft
	if ar == D {
		goto F
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	m.StepsLeft = b - 1
	bF = Fn13589(m, bE, 0, D, aq)
	a = m.M
	b = m.StepsLeft
	E = bF
G:
	if E != 0 {
		o = E
		goto i
	}
	m.StepsLeft = b
	return -1
x:
	u = 0
	goto y
h:
	m.StepsLeft = b
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 10
	goto A
i:
	if f == 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	p = 0
	v = l0 + 8
	if base.B2i32(base.B2i32(e == p)|base.B2i32(f == p) == p)&base.B2i32(0 <= l1) == p {
		goto H
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if bG == 0 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	y = Fn13501(m, f, e+20)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = base.I64_rem_u_s(y, base.I64_extend_i32_u(j))
	au = F + base.I32_wrap_i64(a9)<<2
	G = *(*int32)(unsafe.Add(a, uint32(au)))
	if G != 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	i = Fn26299(m, 40)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i
	bc = *(*int64)(unsafe.Add(a, uint32(e)+8))
	z = bc + 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	H = 0
	if base.B2i32(j == H)|(base.B2i32(base.F64_gt(base.F64_convert_i64_u(z), base.F64_mul(base.F64_convert_i32_u(j), float64(0.75))) == H)|base.B2i32(j < H)) != 0 {
		L = i
		goto l
	}
	I = j << 1
	m.StepsLeft = b - 1
	J = Fn26301(m, I, 4)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto M
	}
	if base.B2i32(z == 0) == 0 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	Fn26300(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	L = i
l:
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = l1
	r = 1
b:
	if r != 0 {
		goto j
	}
	m.StepsLeft = b
	return -1
F:
	E = 0
	goto G
j:
	if o == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	N = l0 + 8
	O = 0
	if o != 0 {
		goto P
	}
	aD = O
Q:
	if aD == 0 {
		goto R
	}
	bf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if bf == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ag = Fn13501(m, o, c+20)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	bh = base.I64_rem_u_s(ag, bg)
	aF = bL + base.I32_wrap_i64(bh)<<2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == 0 {
		goto d
	}
	P = aG
	R = O
	g = P
	Q = R
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if bi != ag {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	bN = Fn26279(m, o, bM)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto m
	}
	bj = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if bj == -1 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -1
n:
	W = 1
o:
	if W != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	l = 0
	if f != 0 {
		goto U
	}
	aR = l
V:
	if aR == 0 {
		goto W
	}
	bo = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if bo == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ai = Fn13501(m, f, d+20)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	bq = base.I64_rem_u_s(ai, bp)
	aS = bP + base.I32_wrap_i64(bq)<<2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == 0 {
		goto e
	}
	X = aT
	Z = l
	h = X
	Y = Z
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int64)(unsafe.Add(a, uint32(h)+32))
	if br != ai {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	bR = Fn26279(m, f, bQ)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		goto p
	}
	bs = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if bs == -1 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = -1
c:
	m.StepsLeft = b
	return -1
H:
	as = 0
	m.StepsLeft = b - 1
	Fn13463(m, v, 18, as)
	a = m.M
	b = m.StepsLeft
	r = as
	goto b
k:
	aC = 0
	m.StepsLeft = b - 1
	Fn13463(m, v, 14, aC)
	a = m.M
	b = m.StepsLeft
	r = aC
	goto b
I:
	m.StepsLeft = b - 1
	at = Fn26301(m, 256, 4)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn26300(m, bH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 256
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at
	goto J
M:
	aB = 0
	m.StepsLeft = b - 1
	Fn13463(m, v, 14, aB)
	a = m.M
	b = m.StepsLeft
	r = aB
	goto b
K:
	k = G
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int64)(unsafe.Add(a, uint32(k)+32))
	if ba != y {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	bJ = Fn26279(m, f, bI)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto q
	}
	bb = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if bb == -1 {
		L = k
		goto l
	}
	av = 0
	m.StepsLeft = b - 1
	Fn13463(m, v, 10, av)
	a = m.M
	b = m.StepsLeft
	r = av
	goto b
q:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aw != 0 {
		k = aw
		goto Z
	}
	goto L
N:
	K = p
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(F+K<<2)))
	if ax != 0 {
		goto ab
	}
ac:
	aA = K + 1
	if aA != j {
		K = aA
		goto aa
	}
	goto O
ab:
	q = ax
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)+24))
	bd = *(*int64)(unsafe.Add(a, uint32(q)+32))
	be = base.I64_rem_u_s(bd, base.I64_extend_i32_u(I))
	az = J + base.I32_wrap_i64(be)<<2
	bK = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bK
	*(*int32)(unsafe.Add(a, uint32(az))) = q
	if ay != 0 {
		q = ay
		goto ad
	}
	goto ac
P:
	aD = c
	goto Q
R:
	aE = 0
	m.StepsLeft = b - 1
	Fn13463(m, N, 18, aE)
	a = m.M
	b = m.StepsLeft
	W = aE
	goto o
r:
	W = 0
	goto o
d:
	m.StepsLeft = b - 1
	Fn13463(m, N, 9, 0)
	a = m.M
	b = m.StepsLeft
	goto r
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aQ != 0 {
		P = aQ
		R = g
		g = P
		Q = R
		goto S
	}
	goto d
T:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if Q != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH
af:
	m.StepsLeft = b - 1
	Fn26300(m, g)
	a = m.M
	b = m.StepsLeft
	bk = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ah = bk - 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(uint32(S) < 257)|base.B2i32(base.F64_lt(base.F64_convert_i64_u(ah), base.F64_mul(base.F64_convert_i32_u(S), float64(0.01))) == 0) != 0 {
		goto n
	}
	w = int32(uint32(S) >> 1)
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if w != T {
		goto ag
	}
ah:
	aP = 1
ai:
	if aP != 0 {
		goto n
	}
	goto r
ae:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = aH
	goto af
ag:
	m.StepsLeft = b - 1
	U = Fn26301(m, w, 4)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto aj
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = 0
	bl = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(T == aK)|base.B2i32(bl == 0) == aK {
		goto ak
	}
al:
	m.StepsLeft = b - 1
	Fn26300(m, aJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	goto ah
aj:
	aI = 0
	m.StepsLeft = b - 1
	Fn13463(m, N, 14, aI)
	a = m.M
	b = m.StepsLeft
	aP = aI
	goto ai
ak:
	V = O
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aJ+V<<2)))
	if aL != 0 {
		goto an
	}
ao:
	aO = V + 1
	if aO != T {
		V = aO
		goto am
	}
	goto al
an:
	s = aL
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bm = *(*int64)(unsafe.Add(a, uint32(s)+32))
	bn = base.I64_rem_u_s(bm, base.I64_extend_i32_u(w))
	aN = U + base.I32_wrap_i64(bn)<<2
	bO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = bO
	*(*int32)(unsafe.Add(a, uint32(aN))) = s
	if aM != 0 {
		s = aM
		goto ap
	}
	goto ao
U:
	aR = d
	goto V
W:
	m.StepsLeft = b - 1
	Fn13463(m, l, 18, 0)
	a = m.M
	b = m.StepsLeft
	goto c
s:
	goto c
e:
	m.StepsLeft = b - 1
	Fn13463(m, l, 9, 0)
	a = m.M
	b = m.StepsLeft
	goto s
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if a3 != 0 {
		X = a3
		Z = h
		h = X
		Y = Z
		goto X
	}
	goto e
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if Y != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU
ar:
	m.StepsLeft = b - 1
	Fn26300(m, h)
	a = m.M
	b = m.StepsLeft
	bt = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aj = bt - 1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(uint32(aa) < 257)|base.B2i32(base.F64_lt(base.F64_convert_i64_u(aj), base.F64_mul(base.F64_convert_i32_u(aa), float64(0.01))) == 0) != 0 {
		goto c
	}
	x = int32(uint32(aa) >> 1)
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if x != ab {
		goto as
	}
at:
	a2 = 1
au:
	if a2 != 0 {
		goto c
	}
	goto s
aq:
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = aU
	goto ar
as:
	m.StepsLeft = b - 1
	ac = Fn26301(m, x, 4)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto av
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = 0
	bu = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(ab == aX)|base.B2i32(bu == 0) == aX {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	Fn26300(m, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	goto at
av:
	aV = 0
	m.StepsLeft = b - 1
	Fn13463(m, l, 14, aV)
	a = m.M
	b = m.StepsLeft
	a2 = aV
	goto au
aw:
	ad = l
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aW+ad<<2)))
	if aY != 0 {
		goto az
	}
aA:
	a1 = ad + 1
	if a1 != ab {
		ad = a1
		goto ay
	}
	goto ax
az:
	t = aY
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bv = *(*int64)(unsafe.Add(a, uint32(t)+32))
	bw = base.I64_rem_u_s(bv, base.I64_extend_i32_u(x))
	a0 = ac + base.I32_wrap_i64(bw)<<2
	bS = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = bS
	*(*int32)(unsafe.Add(a, uint32(a0))) = t
	if aZ != 0 {
		t = aZ
		goto aB
	}
	goto aA
D:
	m.StepsLeft = b - 1
	Fn13447(m, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26300(m, ae)
	a = m.M
	b = m.StepsLeft
	goto E
}
func Fn13885(m *base.Module, l0 int32) int32 {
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
func Fn14241(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, h, f int64
	var i, d, j, q, r, s, t, u, v, w, x, y, z, k, l, c int32
	var n, e, o, A, B, C, D, E, F, G, H, I, J, g int32
	_, _, _, _ = u, w, E, G
	p = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if l1 < p {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
c:
	if l1 == 0 {
		goto e
	}
	h = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	l = l0 + 12
	f = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	if c != 0 {
		goto g
	}
h:
	if c == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	g = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto l
	}
m:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	g = k
	goto b
l:
	d = i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	if q != 0 {
		goto o
	}
p:
	y = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto n
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		u = 75669840
		v = *(*int32)(unsafe.Add(a, _consts[110]))
		*(*int32)(unsafe.Add(a, _consts[110])) = v - s
		w = 75669876
		x = *(*int32)(unsafe.Add(a, _consts[111]))
		*(*int32)(unsafe.Add(a, _consts[111])) = x - 1
		goto p
	}
a:
	m.StepsLeft = b
	return 0
g:
	if f < l1 {
		l = c
		f = f + h
		goto f
	}
	goto h
i:
	g = 0
	goto b
j:
	e = n
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, _consts[107]))
	if A != 0 {
		goto r
	}
s:
	I = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto q
	}
	goto k
r:
	B = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 75669840
	F = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = F - C
	G = 75669876
	H = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = H - 1
	goto s
}
func Fn14246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, A, b, c, w, d, B, C, D, x, y, z int32
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	f = e & 255
	if 0 <= e {
		b = f
		c = 4
	} else {
		g = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
		h = f<<7&16256 | g&127
		if 0 <= g {
			b = h
			c = 5
		} else {
			i = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
			j = i&127 | h<<7
			if 0 <= i {
				b = j
				c = 6
			} else {
				k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
				l = 7
				n = k&127 | j<<(uint(l)%32)
				if 0 <= k {
					b = n
					c = l
				} else {
					o = int32(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
					p = o&127 | n<<7
					if 0 <= o {
						b = p
						c = 8
					} else {
						q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+9)))
						r = q&127 | p<<7
						if 0 <= q {
							b = r
							c = 9
						} else {
							s = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
							t = s&127 | r<<7
							if 0 <= s {
								b = t
								c = 10
							} else {
								u = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
								v = u&127 | t<<7
								if 0 <= u {
									b = v
									c = 11
								} else {
									A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
									b = A&127 | v<<7
									c = 12
								}
							}
						}
					}
				}
			}
		}
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(b) <= uint32(w) {
		z = c + b + 1
	} else {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
		B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		C = *(*int32)(unsafe.Add(a, uint32(B)+40))
		D = base.I32_rem_u_s(b-d, C-4)
		x = d + D
		if uint32(w) < uint32(x) {
			y = d
		} else {
			y = x
		}
		z = c + y + 5
	}
	return z & 65535
}
func Fn14297(m *base.Module, l0 int32, l1 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, n, o, p, q, f, r, g, s, t, k, u, v, h, l int32
	var w, e, x, y, d, i, z, A int32
	var B int64
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	if j == 0 {
		goto e
	}
	v = j - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(v)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h + 16
	if h == 0 {
		goto a
	}
	d = h
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
a:
	m.StepsLeft = c
	return
b:
	x = 62
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + 24
	d = e + 8
	goto f
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = w + 1
	e = l
	goto b
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+316)))
	if uint32(n) <= 1015 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if f != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if g != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = t + 1
d:
	m.StepsLeft = c - 1
	k = Fn14123(m, b, 1016)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto l
	}
	if k == 0 {
		goto a
	}
	e = k
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if o == 0 {
		goto m
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if q == 0 {
		goto d
	}
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = p + 1
	goto d
j:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = r
	l = f
	goto c
k:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = s
	l = g
	goto c
l:
	m.StepsLeft = c
	return
g:
	B = *(*int64)(unsafe.Add(a, uint32(i)))
	if l1 <= B {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	goto h
n:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	A = z & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+26)) = uint16(A)
	goto o
}
func Fn14327(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, e, n, o, i, p, q, r, s, g, t, f, u, v, w int32
	var x, y, z, A, h, B, d, C, j, k, D int32
	_, _, _ = o, r, z
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, _consts[112]))
	if l < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[113]))
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[113])) = n
	o = 75670212
	i = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = i - 1
	p = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[116])) = base.B2i32(i <= p)
	q = *(*int32)(unsafe.Add(a, _consts[117]))
	if uint32(q) < uint32(c) {
		goto d
	}
e:
	r = 75669844
	s = *(*int32)(unsafe.Add(a, _consts[118]))
	g = s + 1
	*(*int32)(unsafe.Add(a, _consts[118])) = g
	t = *(*int32)(unsafe.Add(a, _consts[119]))
	if uint32(g) <= uint32(t) {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = g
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
	f = Fn13931(m, base.I64_extend_i32_s(c))
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if f == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[117]))
	if uint32(y) < uint32(c) {
		goto g
	}
h:
	z = 75669848
	A = *(*int32)(unsafe.Add(a, _consts[120]))
	h = A + w
	*(*int32)(unsafe.Add(a, _consts[120])) = h
	B = *(*int32)(unsafe.Add(a, _consts[121]))
	if uint32(h) <= uint32(B) {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = h
	d = f
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[117])) = c
	goto e
c:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, _consts[117])) = c
	goto h
}
func Fn14342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, u, d, v, w, f, x, g, h, i, y, z int32
	var j, k, e, l, A, B, n, C, D, E, F, G, H, I, o, p int32
	var J, K, L int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = *(*int32)(unsafe.Add(a, uint32(s)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d = u + l1<<1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	f = v<<8 | w
	if uint32(t) < uint32(f+l2) {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	i = Fn14378(m, l0, f, l2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if i != 0 {
		goto d
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	j = z - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(j)
	k = j & 65535
	if k == 0 {
		goto e
	}
	o = (k - l1) << 1
	if o != 0 {
		goto f
	}
g:
	p = g + h
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L + 2
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8964847
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 81462
	*(*int32)(unsafe.Add(a, uint32(c))) = 8583499
	m.StepsLeft = b - 1
	Fn13920(m, 11, 8838207, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 11
		goto a
	}
c:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	goto a
e:
	e = g + h
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(e)+1)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	n = 8
	C = int32(uint32(B) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	E = *(*int32)(unsafe.Add(a, uint32(D)+40))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	G = *(*int32)(unsafe.Add(a, uint32(F)+40))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G - (H + I) - n
	goto a
f:
	base.MemoryCopy(m, d, d+2, o)
	goto g
}
func Fn14471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn13945(m, v, base.I64_extend_i32_u(f+53))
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
	y = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[122]))))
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
	Fn14489(m, l0, b, l2)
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
func Fn15000(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, k int64
	var l, u, c, v, n, w, o, x, f, p, g, q, d, r, y, s int32
	var z, t, A, B, C, D, E, F, G, H, I, J int32
	_, _ = E, G
	h = 256
	i = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+52)))
	j = i << 1
	if uint64(j) <= uint64(h) {
		goto e
	}
	e = j
f:
	if i == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[123]))
	if l == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	k = e << 2
	m.StepsLeft = b - 1
	c = Fn13931(m, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	n = base.I32_wrap_i64(k)
	if n == 0 {
		goto c
	}
	base.MemoryFill(m, c, int32(0), n)
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if w == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[124]))
	if o == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	if c != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
e:
	e = h
	goto f
a:
	m.StepsLeft = b
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if p != 0 {
		goto i
	}
	if f == 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, _consts[107]))
	if A != 0 {
		goto l
	}
m:
	I = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	goto h
i:
	g = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(f+g<<2)))
	if q != 0 {
		goto o
	}
p:
	t = g + 1
	if t != p {
		g = t
		goto n
	}
	goto k
o:
	d = q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = c + y&(base.I32_wrap_i64(e)-1)<<2
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	if r != 0 {
		d = r
		goto q
	}
	goto p
l:
	B = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 75669840
	F = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = F - C
	G = 75669876
	H = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = H - 1
	goto m
}
func Fn15067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn15189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	y = Fn15034(m, c+16, c+12, c+28, l2)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8645833)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn16184(m, 13, 223, v, v)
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
	i = Fn17007(m, 8, 9104394, 0)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, r, 8645833)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn16184(m, 13, 226, s, s)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, t, 8645833)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn16184(m, 13, 224, u, u)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = t
	goto b
}
func Fn15279(m *base.Module, l0 int32) int32 {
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
	f = Fn17006(m, G<<3|2, 9104394, 0)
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
	E = Fn17020(m, 8996983)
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
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t&15)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>4))+uint32(_consts[125]))))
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
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x&15)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>4))+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Z)
	o = 2 + j
	y = 1
	goto o
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O+d)))
	i = 2 + c
	s = P
	goto m
n:
	v = int32(uint32(g)>>8) & 255
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v&15)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>4))+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W+d)))
	j = 2 + e
	w = X
	goto a
}
func Fn15393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15289(m, l2)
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
	t = Fn15291(m, l2)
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
	en = Fn15315(m, j, B)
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
	ez = Fn15315(m, t, B)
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
	Fn15394(m, eB, eC, f, eD)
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
	ek = Fn15291(m, l2)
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
	Fn15394(m, ep, eq, f, A)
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
	er = Fn15315(m, t, int32(4)<<(uint(bM)%32))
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
	eu = Fn15297(m, k, u, n, l)
	a = m.M
	d = m.StepsLeft
U:
	bZ = k + f<<3
	m.StepsLeft = d - 1
	Fn15395(m, k+f<<2, k, l, bZ)
	a = m.M
	d = m.StepsLeft
	aT = bZ
V:
	m.StepsLeft = d - 1
	Fn15395(m, q, n, l, aT)
	a = m.M
	d = m.StepsLeft
	b0 = 2
	w = f << (uint(b0) % 32)
	b1 = q + w
	m.StepsLeft = d - 1
	Fn15395(m, b1, u, l, aT)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	ev = Fn15296(m, k, q, b1, f)
	a = m.M
	d = m.StepsLeft
	aU = w + k
	m.StepsLeft = d - 1
	ew = Fn15297(m, aU, k, aU, f)
	a = m.M
	d = m.StepsLeft
	b2 = l << (uint(b0) % 32)
	aV = q + b2
	m.StepsLeft = d - 1
	ex = Fn15296(m, aV, aV, aU, f)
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
	Fn15299(m, q, n)
	a = m.M
	d = m.StepsLeft
	goto c
J:
	m.StepsLeft = d - 1
	Fn15300(m, q, n)
	a = m.M
	d = m.StepsLeft
	goto c
L:
	m.StepsLeft = d - 1
	Fn15394(m, q, n, f, k)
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
	et = Fn15297(m, k, n, u, l)
	a = m.M
	d = m.StepsLeft
	goto U
X:
	base.MemoryFill(m, k+aS, int32(0), aS)
	goto Y
F:
	m.StepsLeft = d - 1
	eE = Fn15314(m, l0, j)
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
func Fn16292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = Fn17241(m, e+j, b+j, e, e+248)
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
func Fn16303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
				Fn16296(m, b, l3, d)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn16296(m, b, l4, 0)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn16296(m, b, l5, d)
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
func Fn16406(m *base.Module, l0 int32) int32 {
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
	P = Fn26279(m, 8674772, u)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 8674772
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = E
	m.StepsLeft = b - 1
	Q = Fn16259(m, l0, e)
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
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8674004)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	D = 0
	m.StepsLeft = b - 1
	Fn16184(m, 6, 159, D, D)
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
func Fn16425(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn16423(m, l0, 9061906, u)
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
	A = Fn16423(m, l0, 9061918, z)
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
	L = Fn15250(m, l0, 9085290, d)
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
		i = 58555952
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
	s = Fn15250(m, l0, 9075039, e+-16)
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
	i = 58556316
	goto f
C:
	c = 58556288
	goto a
B:
	c = 58556260
	goto a
A:
	c = 58556232
	goto a
z:
	c = 58556204
	goto a
y:
	c = 58556176
	goto a
x:
	c = 58556148
	goto a
w:
	c = 58556120
	goto a
v:
	c = 58556092
	goto a
t:
	c = 58556064
	goto a
s:
	c = 58556036
	goto a
r:
	c = 58556008
	goto a
q:
	c = 58555980
	goto a
E:
	h = 0
	goto F
b:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	x = Fn16423(m, l0, 9061900, j)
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
	C = Fn16423(m, l0, 9061912, k)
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
	F = Fn16424(m, l0, 8949213, l, E)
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
	H = Fn15250(m, l0, 9085230, e+-32)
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
	J = Fn15250(m, l0, 9085242, e+-48)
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
func Fn16676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, b, k, u, l, v, n, w, g, h, x, o, d, y, i, z int32
	var f, e, j, A, p, B, C, D, E, q, F, G, r int32
	var H, I, J, K, L, N, s, O, P int64
	t = m.G0
	b = t - 144
	m.G0 = b
	m.StepsLeft = c - 1
	k = Fn16401(m, l7)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	l = Fn16458(m, l8, 8988084, 0)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	n = Fn16454(m, l)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	q = 0
d:
	m.StepsLeft = c - 1
	Fn16455(m, n)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn16460(m, l)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = q
e:
	m.G0 = b + 144
	m.StepsLeft = c
	return r
a:
	m.StepsLeft = c
	return 0
b:
	r = 0
	goto e
c:
	g = b + 32
	h = 0
	if base.B2i32(k == h)|h == h {
		goto f
	}
	o = h
g:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = 8432509
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8406913
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	H = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = I
	i = b + 72
	if l5 != 0 {
		goto h
	}
	f = i
i:
	e = b + 12
	j = 0
	if base.B2i32(l4 == j)|j == j {
		goto j
	}
	p = j
k:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8668780
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	L = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(f))) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = C
	O = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = P
	m.StepsLeft = c - 1
	D = Fn16456(m, n, l0, l1, b+32)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = base.B2i32(0 < D)
	goto d
f:
	m.StepsLeft = c - 1
	x = Fn26286(m, k)
	a = m.M
	c = m.StepsLeft
	o = x
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8622163
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	J = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(i))) = K
	f = b + 92
	goto i
j:
	m.StepsLeft = c - 1
	A = Fn26286(m, l4)
	a = m.M
	c = m.StepsLeft
	p = A
	goto k
}
func Fn16844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
				Fn16295(m, b, l3, F)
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
func Fn16861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cv, gF, cw, u, g, l, gG, k, n, cx, cy, gH, ae, az, cz, af int32
	var ag, U, cA, gI, cB, V, cC, O, gJ, gK, P, cD, cE, gL, ah, aA int32
	var cF, ai, aj, W, cG, gM, cH, X, gN, gO, c, cI, cJ, cK, o, p int32
	var cL, v, cM, ak, h, cN, aB, cO, cP, cQ, gP, gQ, gR, aC, cR, aD int32
	var cS, cT, cU, gS, gT, gU, aE, cV, aF, cW, cX, cY, gV, gW, gX, aG int32
	var cZ, aH, c0, c1, c2, gY, gZ, g0, aI, c3, aJ, c4, c5, c6, g1, g2 int32
	var g3, aK, c7, aL, c8, c9, da, g4, g5, g6, aM, db, aN, dc, dd, de int32
	var g7, g8, g9, aO, aP, df, aQ, aR, dg, dh, ha, hb, hc, di, dj, dk int32
	var B, C, aS, w, Q, dl, dm, aT, dn, aU, aV, do, dp, hd, he, hf int32
	var dq, dr, aW, ds, aX, aY, dt, du, hg, hh, hi, dv, dw, aZ, dx, a0 int32
	var a1, dy, dz, hj, hk, hl, dA, dB, a2, dC, a3, a4, dD, dE, hm, hn int32
	var ho, dF, dG, a5, dH, a6, a7, dI, dJ, hp, hq, hr, dK, dL, a8, dM int32
	var a9, ba, dN, dO, hs, ht, hu, dP, bb, dQ, bc, dR, dS, dT, hv, hw int32
	var hx, D, E, d, dU, dV, dW, q, r, dX, x, dY, al, i, dZ, bd int32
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
	var t, fv, z, fw, ay, j, fx, bS, fy, fz, fA, iA, iB, iC, bT, fB int32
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	l = *(*int32)(unsafe.Add(a, uint32(g)+536))
	if base.B2i32(l != -1)&base.B2i32(l3 != l+cw) != 0 {
		cu = cv
		goto j
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gG != 0 {
		goto k
	}
	d = g + 2
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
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
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(I)
	f = g + 444
	if l != -1 {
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
	base.MemoryCopy(m, g+468, fr, ad)
b:
	*(*int32)(unsafe.Add(a, uint32(g)+536)) = -1
	cu = 1
j:
	m.G0 = u + 16
	m.StepsLeft = b
	return cu
y:
	e = g + 2
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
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
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(N)
	goto b
k:
	k = g + 444
	if l == -1 {
		goto H
	}
	n = l
I:
	if n == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cy = cx + n<<3
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cy
	gH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = gH + base.B2i32(uint32(cy) < uint32(cx)) + int32(uint32(n)>>29)
	ae = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if ae != 0 {
		goto J
	}
	ag = l2
	U = n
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
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = V
	if V == 0 {
		goto e
	}
	base.MemoryCopy(m, g+468, cB, V)
e:
	if l3 == n {
		goto y
	}
	cC = 0
	if base.B2i32(n == cC)|base.B2i32(l1 == l2) == cC {
		goto N
	}
O:
	O = l1 + n
	m.StepsLeft = b - 1
	gJ = Fn17202(m, O, k)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto f
	}
	base.MemoryCopy(m, k, g+352, int32(92))
	P = 16
	cD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cE = cD + 128
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cE
	gL = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = gL + base.B2i32(uint32(cE) < uint32(cD)) + 0
	ah = *(*int32)(unsafe.Add(a, uint32(k)+88))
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
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = X
	if X == 0 {
		goto h
	}
	base.MemoryCopy(m, g+468, cH, X)
h:
	m.StepsLeft = b - 1
	gN = Fn17202(m, O, k)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto f
	}
	c = g + 2
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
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
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(E)
	goto b
H:
	n = l3
	goto I
L:
	m.StepsLeft = b - 1
	Fn17200(m, k, ag, cA)
	a = m.M
	b = m.StepsLeft
	cB = ag + U&-64
	V = U & 63
	goto M
ab:
	if n != 0 {
		goto ac
	}
ad:
	gI = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = gI + n
	goto e
J:
	az = g + 468
	cz = az + ae
	if uint32(n+ae|n) < 64 {
		goto ab
	}
	af = 64 - ae
	if af != 0 {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	Fn17200(m, k, az, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, az, int32(0), int32(68))
	ag = l2 + af
	U = n - af
	goto K
ae:
	base.MemoryCopy(m, cz, l2, af)
	goto af
ac:
	base.MemoryCopy(m, cz, l2, n)
	goto ad
N:
	base.MemoryCopy(m, l1, l2, n)
	goto O
f:
	m.StepsLeft = b
	return 0
R:
	m.StepsLeft = b - 1
	Fn17200(m, k, aj, cG)
	a = m.M
	b = m.StepsLeft
	cH = aj + W&-64
	X = W & 63
	goto S
ag:
	base.MemoryCopy(m, cF, O, P)
	gM = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = gM + P
	goto h
P:
	aA = g + 468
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
	Fn17200(m, k, aA, 1)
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
	h = 255
	cN = c + (v+ak)&h
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	cO = cL + aB
	cP = c + cO&h
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(cQ)
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(aB)
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aB+cQ)&h))))
	gR = gP ^ gQ
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(gR)
	aC = 2
	cR = c + (v+aC)&h
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	cS = cO + aD
	cT = c + cS&h
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(aD)
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(o+ak))))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aD+cU)&h))))
	gU = gS ^ gT
	*(*uint8)(unsafe.Add(a, uint32(p+ak))) = uint8(gU)
	aE = 3
	cV = c + (v+aE)&h
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	cW = aF + cS
	cX = c + cW&h
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(cY)
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(aF)
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(o+aC))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aF+cY)&h))))
	gX = gV ^ gW
	*(*uint8)(unsafe.Add(a, uint32(p+aC))) = uint8(gX)
	aG = 4
	cZ = c + (v+aG)&h
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	c0 = aH + cW
	c1 = c + c0&h
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(c2)
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(aH)
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(o+aE))))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aH+c2)&h))))
	g0 = gY ^ gZ
	*(*uint8)(unsafe.Add(a, uint32(p+aE))) = uint8(g0)
	aI = 5
	c3 = c + (v+aI)&h
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	c4 = aJ + c0
	c5 = c + c4&h
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(aJ)
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(o+aG))))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aJ+c6)&h))))
	g3 = g1 ^ g2
	*(*uint8)(unsafe.Add(a, uint32(p+aG))) = uint8(g3)
	aK = 6
	c7 = c + (v+aK)&h
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	c8 = aL + c4
	c9 = c + c8&h
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(da)
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(aL)
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(o+aI))))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aL+da)&h))))
	g6 = g4 ^ g5
	*(*uint8)(unsafe.Add(a, uint32(p+aI))) = uint8(g6)
	aM = 7
	db = c + (v+aM)&h
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	dc = aN + c8
	dd = c + dc&h
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(de)
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(aN)
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+aK))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aN+de)&h))))
	g9 = g7 ^ g8
	*(*uint8)(unsafe.Add(a, uint32(p+aK))) = uint8(g9)
	aO = 8
	aP = v + aO
	df = c + aP&h
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	aR = dc + aQ
	dg = c + aR&h
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(dh)
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(aQ)
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(o+aM))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(c+(aQ+dh)&h))))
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
	i = 255
	dZ = d + (x+al)&i
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	d0 = dX + bd
	d1 = d + d0&i
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(d2)
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(bd)
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bd+d2)&i))))
	hA = hy ^ hz
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(hA)
	be = 2
	d3 = d + (x+be)&i
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	d4 = d0 + bf
	d5 = d + d4&i
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	*(*uint8)(unsafe.Add(a, uint32(d3))) = uint8(d6)
	*(*uint8)(unsafe.Add(a, uint32(d5))) = uint8(bf)
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(q+al))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bf+d6)&i))))
	hD = hB ^ hC
	*(*uint8)(unsafe.Add(a, uint32(r+al))) = uint8(hD)
	bg = 3
	d7 = d + (x+bg)&i
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	d8 = bh + d4
	d9 = d + d8&i
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(ea)
	*(*uint8)(unsafe.Add(a, uint32(d9))) = uint8(bh)
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(q+be))))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bh+ea)&i))))
	hG = hE ^ hF
	*(*uint8)(unsafe.Add(a, uint32(r+be))) = uint8(hG)
	bi = 4
	eb = d + (x+bi)&i
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ec = bj + d8
	ed = d + ec&i
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(ee)
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(bj)
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(q+bg))))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bj+ee)&i))))
	hJ = hH ^ hI
	*(*uint8)(unsafe.Add(a, uint32(r+bg))) = uint8(hJ)
	bk = 5
	ef = d + (x+bk)&i
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	eg = bl + ec
	eh = d + eg&i
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(ei)
	*(*uint8)(unsafe.Add(a, uint32(eh))) = uint8(bl)
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(q+bi))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bl+ei)&i))))
	hM = hK ^ hL
	*(*uint8)(unsafe.Add(a, uint32(r+bi))) = uint8(hM)
	bm = 6
	ej = d + (x+bm)&i
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	ek = bn + eg
	el = d + ek&i
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	*(*uint8)(unsafe.Add(a, uint32(ej))) = uint8(em)
	*(*uint8)(unsafe.Add(a, uint32(el))) = uint8(bn)
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(q+bk))))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bn+em)&i))))
	hP = hN ^ hO
	*(*uint8)(unsafe.Add(a, uint32(r+bk))) = uint8(hP)
	bo = 7
	en = d + (x+bo)&i
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	eo = bp + ek
	ep = d + eo&i
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	*(*uint8)(unsafe.Add(a, uint32(en))) = uint8(eq)
	*(*uint8)(unsafe.Add(a, uint32(ep))) = uint8(bp)
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(q+bm))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bp+eq)&i))))
	hS = hQ ^ hR
	*(*uint8)(unsafe.Add(a, uint32(r+bm))) = uint8(hS)
	bq = 8
	br = x + bq
	er = d + br&i
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	bt = eo + bs
	es = d + bt&i
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	*(*uint8)(unsafe.Add(a, uint32(er))) = uint8(et)
	*(*uint8)(unsafe.Add(a, uint32(es))) = uint8(bs)
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(q+bo))))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bs+et)&i))))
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
	if l == 0 {
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e7 = e6 + l<<3
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e7
	ii = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ii + base.B2i32(uint32(e7) < uint32(e6)) + int32(uint32(l)>>29)
	am = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if am != 0 {
		goto al
	}
	ao = l1
	Y = l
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
	base.MemoryCopy(m, g+468, fa, Z)
g:
	m.StepsLeft = b - 1
	ik = Fn17202(m, u, f)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto f
	}
	base.MemoryCopy(m, f, g+352, int32(92))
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
	base.MemoryCopy(m, g+468, ff, ab)
i:
	m.StepsLeft = b - 1
	io = Fn17202(m, u, f)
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
	at = l1 + l + as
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
	Fn17200(m, f, ao, e9)
	a = m.M
	b = m.StepsLeft
	fa = ao + Y&-64
	Z = Y & 63
	goto ao
au:
	if l != 0 {
		goto av
	}
aw:
	ij = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = ij + l
	goto g
al:
	bP = g + 468
	e8 = bP + am
	if uint32(l+am|l) < 64 {
		goto au
	}
	an = 64 - am
	if an != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	Fn17200(m, f, bP, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, bP, int32(0), int32(68))
	ao = l1 + an
	Y = l - an
	goto am
ax:
	base.MemoryCopy(m, e8, l1, an)
	goto ay
av:
	base.MemoryCopy(m, e8, l1, l)
	goto aw
ar:
	m.StepsLeft = b - 1
	Fn17200(m, f, ar, fe)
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
	bQ = g + 468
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
	Fn17200(m, f, bQ, 1)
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
	Fn17200(m, f, ax, fq)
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
	bR = g + 468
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
	Fn17200(m, f, bR, 1)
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
	j = 255
	fx = e + (z+ay)&j
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	fy = fv + bS
	fz = e + fy&j
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	*(*uint8)(unsafe.Add(a, uint32(fx))) = uint8(fA)
	*(*uint8)(unsafe.Add(a, uint32(fz))) = uint8(bS)
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(e+(bS+fA)&j))))
	iC = iA ^ iB
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(iC)
	bT = 2
	fB = e + (z+bT)&j
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	fC = fy + bU
	fD = e + fC&j
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	*(*uint8)(unsafe.Add(a, uint32(fB))) = uint8(fE)
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(bU)
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(s+ay))))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(e+(bU+fE)&j))))
	iF = iD ^ iE
	*(*uint8)(unsafe.Add(a, uint32(t+ay))) = uint8(iF)
	bV = 3
	fF = e + (z+bV)&j
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	fG = bW + fC
	fH = e + fG&j
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	*(*uint8)(unsafe.Add(a, uint32(fF))) = uint8(fI)
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(bW)
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(s+bT))))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(e+(bW+fI)&j))))
	iI = iG ^ iH
	*(*uint8)(unsafe.Add(a, uint32(t+bT))) = uint8(iI)
	bX = 4
	fJ = e + (z+bX)&j
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	fK = bY + fG
	fL = e + fK&j
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	*(*uint8)(unsafe.Add(a, uint32(fJ))) = uint8(fM)
	*(*uint8)(unsafe.Add(a, uint32(fL))) = uint8(bY)
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(s+bV))))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(e+(bY+fM)&j))))
	iL = iJ ^ iK
	*(*uint8)(unsafe.Add(a, uint32(t+bV))) = uint8(iL)
	bZ = 5
	fN = e + (z+bZ)&j
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	fO = b0 + fK
	fP = e + fO&j
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	*(*uint8)(unsafe.Add(a, uint32(fN))) = uint8(fQ)
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(b0)
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(s+bX))))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(e+(b0+fQ)&j))))
	iO = iM ^ iN
	*(*uint8)(unsafe.Add(a, uint32(t+bX))) = uint8(iO)
	b1 = 6
	fR = e + (z+b1)&j
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	fS = b2 + fO
	fT = e + fS&j
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	*(*uint8)(unsafe.Add(a, uint32(fR))) = uint8(fU)
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(b2)
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(s+bZ))))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+(b2+fU)&j))))
	iR = iP ^ iQ
	*(*uint8)(unsafe.Add(a, uint32(t+bZ))) = uint8(iR)
	b3 = 7
	fV = e + (z+b3)&j
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	fW = b4 + fS
	fX = e + fW&j
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	*(*uint8)(unsafe.Add(a, uint32(fV))) = uint8(fY)
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(b4)
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(s+b1))))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(e+(b4+fY)&j))))
	iU = iS ^ iT
	*(*uint8)(unsafe.Add(a, uint32(t+b1))) = uint8(iU)
	b5 = 8
	b6 = z + b5
	fZ = e + b6&j
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	b8 = fW + b7
	f0 = e + b8&j
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	*(*uint8)(unsafe.Add(a, uint32(fZ))) = uint8(f1)
	*(*uint8)(unsafe.Add(a, uint32(f0))) = uint8(b7)
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(s+b3))))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(e+(b7+f1)&j))))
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
func Fn17000(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, c, x, y, n, z, o, f, i, j, A, B, C, e int32
	var p, d, g, k, l, D, h, E, q, F, r, s, G, t, H, I int32
	var J, K, L int32
	m.StepsLeft = b - 1
	u = Fn17186(m, 75671564, 9843)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[126]))
	if w == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[127]))
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	o = z
i:
	if 0 < o {
		goto j
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l1 != 0 {
		goto l
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 1 {
		goto g
	}
	goto a
h:
	o = -1
	goto i
j:
	f = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = 0
	if base.B2i32(i == j)|base.B2i32(f < j) != 0 {
		e = j
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A <= f {
		e = 0
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+f<<2)))
	e = C
c:
	if e == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 0 {
		goto o
	}
	g = p
	l = 0
	d = g
	k = l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h
s:
	m.StepsLeft = b - 1
	Fn17010(m, d, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if h != 0 {
		g = h
		d = g
		goto d
	}
o:
	if l1 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn17010(m, e, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
e:
	r = f + 1
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	t = G
u:
	if r < t {
		f = r
		goto m
	}
	goto k
n:
	if l1 != 0 {
		goto a
	}
	m.StepsLeft = b
	return
v:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != 0 {
		g = q
		l = d
		d = g
		k = l
		goto d
	}
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D != l0 {
		goto v
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	goto s
t:
	t = -1
	goto u
l:
	m.StepsLeft = b - 1
	Fn17185(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn15247(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn17010(m, c, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn17057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = Fn17007(m, 40, 9104394, 0)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8886757)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 15, 524556, 8877014, 0)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8886757)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ae = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 115, ae, ae)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8886757)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 116, af, af)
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
	aC = Fn17713(m, aB, c)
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
	Fn17010(m, c, 9104394, 0)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn17072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8442037)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 124, o, o)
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
	B = Fn17080(m, d, A, l1, l2)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8557861)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 126, n, n)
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
func Fn17085(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8886706)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 129, an, an)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8886706)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 127, ao, ao)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8886706)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 786690, am, am)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8886706)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = a - 1
	Fn16184(m, 15, 116, al, al)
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
	aw = Fn15322(m, l1, C, c, 1, 0)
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
	av = Fn15322(m, l1, C, c, ai, ai)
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
func Fn17489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn17793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn15082(m, 3)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, B, 8901359)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn16184(m, 34, 524301, C, C)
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
	ae = Fn15103(m, d, ad)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, N, 8901359)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn16184(m, 34, 524301, O, O)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	T = N
o:
	m.StepsLeft = a - 1
	Fn15080(m, d)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	S = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, S, 8901359)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, uint32(g)+4))
	*(*int32)(unsafe.Add(b, uint32(f))) = an
	m.StepsLeft = a - 1
	Fn16184(m, 34, 111, 8534201, f)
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
func Fn17807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, aV, aW, aX, ax, f, q, aY, aZ, a0, r, c, ay, s, a1, az int32
	var t, aA, u, v, w, g, aB, x, y, z, aC, A, B, C, h, aD int32
	var D, E, F, aE, G, H, I, i, aF, J, K, L, aG, N, O, P int32
	var j, aH, Q, R, S, aI, T, U, V, k, aJ, W, X, Y, aK, Z int32
	var aa, ab, l, aL, ac, ad, ae, aM, af, ag, ah, n, aN, ai, aj, ak int32
	var aO, al, am, an, o, aP, ao, ap, aq, aQ, ar, as, at, p, aR, au int32
	var av, e, a2, a3, a4, aS, aT, a5, aU, aw, a6 int32
	m.StepsLeft = a - 1
	d = Fn18015(m, l1)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	if d == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aW != 0 {
		goto b
	}
	if d == 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(b, uint32(d)))
	ax = aX
q:
	if ax <= 0 {
		aw = 1
		goto d
	}
	f = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 0
	if base.B2i32(d == q)|base.B2i32(f < q) != 0 {
		r = q
		goto e
	}
	aY = *(*int32)(unsafe.Add(b, uint32(d)))
	if aY <= f {
		r = 0
		goto e
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(b, uint32(aZ+f<<2)))
	r = a0
e:
	c = *(*int32)(unsafe.Add(b, uint32(r)+4))
	ay = *(*int32)(unsafe.Add(b, uint32(l0)))
	if ay == 0 {
		goto s
	}
	az = ay
t:
	t = int32(*(*uint8)(unsafe.Add(b, _consts[128])))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(t == 0)|base.B2i32(t != aA) != 0 {
		x = t
		y = aA
		goto f
	}
	u = 8785925
	v = c + 1
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if g == 0 {
		x = g
		y = w
		goto f
	}
	aB = 1
	if g == w {
		u = u + aB
		v = v + aB
		goto u
	}
	x = g
	y = w
f:
	if x-y == 0 {
		e = 58628080
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, _consts[129])))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(z == 0)|base.B2i32(z != aC) != 0 {
		D = z
		E = aC
		goto g
	}
	A = 8694172
	B = c + 1
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if h == 0 {
		D = h
		E = C
		goto g
	}
	aD = 1
	if h == C {
		A = A + aD
		B = B + aD
		goto v
	}
	D = h
	E = C
g:
	if D-E == 0 {
		e = 58628092
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, _consts[130])))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(F == 0)|base.B2i32(F != aE) != 0 {
		J = F
		K = aE
		goto h
	}
	G = 8694186
	H = c + 1
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if i == 0 {
		J = i
		K = I
		goto h
	}
	aF = 1
	if i == I {
		G = G + aF
		H = H + aF
		goto w
	}
	J = i
	K = I
h:
	if J-K == 0 {
		e = 58628104
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, _consts[131])))
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(L == 0)|base.B2i32(L != aG) != 0 {
		Q = L
		R = aG
		goto i
	}
	N = 8801451
	O = c + 1
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if j == 0 {
		Q = j
		R = P
		goto i
	}
	aH = 1
	if j == P {
		N = N + aH
		O = O + aH
		goto x
	}
	Q = j
	R = P
i:
	if Q-R == 0 {
		e = 58628116
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, _consts[132])))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(S == 0)|base.B2i32(S != aI) != 0 {
		W = S
		X = aI
		goto j
	}
	T = 8802987
	U = c + 1
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if k == 0 {
		W = k
		X = V
		goto j
	}
	aJ = 1
	if k == V {
		T = T + aJ
		U = U + aJ
		goto y
	}
	W = k
	X = V
j:
	if W-X == 0 {
		e = 58628128
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(Y == 0)|base.B2i32(Y != aK) != 0 {
		ac = Y
		ad = aK
		goto k
	}
	Z = 8595741
	aa = c + 1
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if l == 0 {
		ac = l
		ad = ab
		goto k
	}
	aL = 1
	if l == ab {
		Z = Z + aL
		aa = aa + aL
		goto z
	}
	ac = l
	ad = ab
k:
	if ac-ad == 0 {
		e = 58628140
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(b, _consts[134])))
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(ae == 0)|base.B2i32(ae != aM) != 0 {
		ai = ae
		aj = aM
		goto l
	}
	af = 8762941
	ag = c + 1
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if n == 0 {
		ai = n
		aj = ah
		goto l
	}
	aN = 1
	if n == ah {
		af = af + aN
		ag = ag + aN
		goto A
	}
	ai = n
	aj = ah
l:
	if ai-aj == 0 {
		e = 58628152
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(b, _consts[135])))
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(ak == 0)|base.B2i32(ak != aO) != 0 {
		ao = ak
		ap = aO
		goto m
	}
	al = 8580254
	am = c + 1
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if o == 0 {
		ao = o
		ap = an
		goto m
	}
	aP = 1
	if o == an {
		al = al + aP
		am = am + aP
		goto B
	}
	ao = o
	ap = an
m:
	if ao-ap == 0 {
		e = 58628164
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(b, _consts[136])))
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(aq == 0)|base.B2i32(aq != aQ) != 0 {
		au = aq
		av = aQ
		goto n
	}
	ar = 8694199
	as = c + 1
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if p == 0 {
		au = p
		av = at
		goto n
	}
	aR = 1
	if p == at {
		ar = ar + aR
		as = as + aR
		goto C
	}
	au = p
	av = at
n:
	if au-av != 0 {
		goto b
	}
	e = 58628176
a:
	a2 = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	a3 = Fn15103(m, az, a2)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	if a3 == 0 {
		goto b
	}
	aS = 1
	aT = f + aS
	if d == 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(d)))
	aU = a5
E:
	if aT < aU {
		f = aT
		goto r
	}
	aw = aS
d:
	m.StepsLeft = a - 1
	Fn17716(m, d, 9108)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 == 0 {
		m.StepsLeft = a
		return aw
	}
c:
	m.StepsLeft = a
	return 0
o:
	m.StepsLeft = a
	return 0
b:
	aw = 0
	goto d
p:
	ax = -1
	goto q
s:
	m.StepsLeft = a - 1
	s = Fn15082(m, 3)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = s
	if s == 0 {
		goto b
	}
	az = s
	goto t
D:
	aU = -1
	goto E
}
func Fn18023(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn26278(m, l1, w)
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
	ab = Fn16830(m, base.I32_extend8_s(C))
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
	af = Fn16830(m, base.I32_extend8_s(G))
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
	aj = Fn16830(m, base.I32_extend8_s(J))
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
	an = Fn16830(m, base.I32_extend8_s(P))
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
	Y = Fn15599(m, l1, 58, z, 10338, e+4)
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
func Fn18388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, n, o, p, q, e, g, h, r, s, t, u, v, w int32
	var i, x, y, z, A, B, C, f, j, D, E, c int32
	d = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+780)))
	if k&1 == d {
		c = d
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	switch l {
	case 0, 3:
		c = d
		goto b
	case 1:
		goto c
	default:
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	if e != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if i != 0 {
		goto g
	}
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if z&2 != 0 {
		goto i
	}
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if j == f {
		c = f
		goto b
	}
	m.StepsLeft = b - 1
	D = Fn17246(m, l0+624, l0+796, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		c = f
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = 3
	c = 1
b:
	m.StepsLeft = b
	return c
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	m.StepsLeft = b - 1
	p = Fn17242(m, l0+624, l0+32, n, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 1 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = 2
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	g = l0 + 624
	h = l0 + 812
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if r&2 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	u = Fn17245(m, g, h, l1, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		m.StepsLeft = b
		return 0
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = 0
	goto f
k:
	m.StepsLeft = b - 1
	s = Fn17244(m, g, h, l1, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto l
	}
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	x = Fn17243(m, l0+624, l0+828, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+792)) = 0
		goto h
	}
	m.StepsLeft = b
	return 0
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	m.StepsLeft = b - 1
	B = Fn17247(m, l0+624, l0+796, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 < B {
		goto j
	}
	m.StepsLeft = b
	return 0
}
func Fn18660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	H = Fn18654(m, l0, l5)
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
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8419224)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn16184(m, 57, 109, e, e)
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
	Fn16182(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16183(m, 9104394, 0, 8636068)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = b - 1
	Fn16184(m, 57, 105, h, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn19079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, u, c, j, v, p, w, x, q, f, g, y, z, A, B, C int32
	var D, E, r, F, s, d, G, h, H, I, J, K, L, N, O, P int32
	var t, Q, k, l, R, S, T, e, U, n, V, i int32
	var W, X, Y, Z int64
	o = 0
	u = m.G0
	c = u - 32
	m.G0 = c
	j = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	p = v & 61440
	if p != 4096 {
		goto e
	}
	if j == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	x = *(*int32)(unsafe.Add(a, _consts[137]))
	W = *(*int64)(unsafe.Add(a, uint32(j)))
	X = *(*int64)(unsafe.Add(a, _consts[138]))
	Y = *(*int64)(unsafe.Add(a, _consts[139]))
	Z = *(*int64)(unsafe.Add(a, uint32(l0+60)))
	q = base.B2i32(base.I64_extend_i32_u(w^x)|(W^X|(Y^Z)) == 0)
g:
	if q != 0 {
		goto h
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	g = c + 4
	m.StepsLeft = b - 1
	y = Fn17044(m, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		n = f
		goto d
	}
	m.StepsLeft = b - 1
	A = Fn20685(m, g, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	C = Fn17045(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = f
		goto b
	}
	if c == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	r = 1
j:
	if r == 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn17050(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	d = Fn17006(m, s, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		e = d
		goto b
	}
	h = c + 4
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	I = Fn17042(m, h, d, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	K = Fn20685(m, h, j)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn17045(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		e = d
		goto b
	}
	if c == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	t = 1
m:
	if t == 0 {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn17050(m, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = d
n:
	m.StepsLeft = b - 1
	l = Fn15079(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l == 0 {
		n = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn15081(m, l, k, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	i = 1
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
e:
	if p != 0 {
		i = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	i = 1
	goto c
f:
	q = 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	i = 1
	goto c
d:
	m.StepsLeft = b - 1
	Fn17010(m, n, 9104394, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		i = o
		goto c
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn17050(m, c+4)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = e
	goto d
i:
	r = 0
	goto j
k:
	k = 0
	goto n
l:
	t = 0
	goto m
}
func Fn19117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	g = Fn19375(m, l1, l2, n, l, l5, l6)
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
	Fn15098(m, g)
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
	e = Fn19374(m, l1, l2, k, j, l5, l6)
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
	y = Fn18154(m, l0, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17319(m, e)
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
	Fn17319(m, e)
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
	H = Fn15447(m, 9961, l0, g)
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
	Fn15080(m, o)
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
	Fn15041(m, o)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = h
	goto c
}
func Fn19888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = Fn16674(m, j, l1, l0)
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
	L = Fn16674(m, q, l1, l0)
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
func Fn19941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = Fn26279(m, 8419352, p)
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
	D = Fn17089(m, i, c+8, f, c+12)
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
	J = Fn26279(m, 8825591, u)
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
	K = Fn17089(m, l, c+8, g, c+12)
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
	Fn17013(m, l0, 128)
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
	Fn17013(m, l0, 128)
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
func Fn20083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	N = Fn20095(m, l0, l1, l2, l3, l4, u, u)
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
func Fn20295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, s, 8402208)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 243, t, t)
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
	N = Fn16009(m, h, g, l1, j+9, int32(uint32(d)>>2)&i, int32(uint32(d)>>3)&i, int32(uint32(d)>>4)&i, l0+273, J, K, L)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, q, 8402208)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 166, r, r)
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
	w = Fn16256(m, v, l3, l4, l, c+12)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8402208)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 241, o, o)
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
func Fn20681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, r, s, g, t, u, v, w, h, x, f, y, z, i int32
	var A, j, B, C, D, k, E, F, G, l, H, c, I, e, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, d, W, n int32
	m.StepsLeft = a - 1
	o = Fn20682(m, l0, l3)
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
	j = Fn16403(m, f)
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
	c = Fn16239(m)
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
	J = Fn16246(m, c, f, e)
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
	O = Fn16247(m, c, L, N)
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
	S = Fn16247(m, c, Q, R)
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
	U = Fn16249(m, c, l1, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = base.B2i32(U != 0)
b:
	m.StepsLeft = a - 1
	Fn16240(m, c)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8678272)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 130, g, g)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8678272)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 131, h, h)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8678272)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 122, i, i)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8678272)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 142, k, k)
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
	Fn16182(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m, 9104394, 0, 8678272)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16184(m, 57, 202, l, l)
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
func Fn20876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	W = Fn20758(m, P, v)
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
func Fn20897(m *base.Module, l0 int32) {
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
	Fn20723(m, c, d)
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
	Fn20723(m, c, e)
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
	Fn20723(m, c, f)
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
	Fn20723(m, c, g)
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
	Fn20723(m, c, h)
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
	Fn20723(m, c, i)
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
	Fn20723(m, c, j)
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
	Fn20723(m, c, k)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto s
}
func Fn21024(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, c, n, z, o, A, e, B, C, D, E, p, F, q, G, H int32
	var r, f, I, J, s, g, K, L, t, h, i, N, u, j, O, P int32
	var v, k, l, Q, w, x, R, S, d int32
	y = m.G0
	c = y - 16
	m.G0 = c
	m.StepsLeft = a - 1
	n = Fn20796(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if n != 0 {
		d = n
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn20794(m, l0, c+8, 4)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if o != 0 {
		d = o
		goto a
	}
	e = 3
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if B != 31 {
		d = e
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+9)))
	if C != 139 {
		d = e
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+10)))
	if D != 8 {
		d = e
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c)+11)))
	if 31 < uint32(E) {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn20797(m, l0, 6)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+11)))
	if q&4 != 0 {
		goto e
	}
	s = p
	g = q
f:
	if g&8 != 0 {
		goto c
	}
	u = s
	j = g
g:
	if j&16 != 0 {
		goto d
	}
	w = u
	x = j
h:
	if x&2 == 0 {
		d = w
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn20797(m, l0, 2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	d = R
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
i:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	G = Fn20813(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if r != 0 {
		d = r
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn20797(m, l0, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	if f != 0 {
		d = f
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+11)))
	s = 0
	g = J
	goto f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	K = Fn20812(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		goto j
	}
	t = 3
k:
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h != 0 {
		goto l
	}
	i = t
m:
	if i == 0 {
		goto c
	}
	if i-3 != 0 {
		d = h
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c)+11)))
	u = h
	j = N
	goto g
j:
	t = 0
	goto k
l:
	i = 2
	goto m
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	O = Fn20812(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		goto n
	}
	v = 5
o:
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if k != 0 {
		goto p
	}
	l = v
q:
	if l == 0 {
		goto d
	}
	switch l - 3 {
	case 0, 1:
		goto i
	case 2:
		goto r
	default:
		d = k
		goto a
	}
n:
	v = 0
	goto o
p:
	l = 2
	goto q
r:
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+11)))
	w = k
	x = Q
	goto h
}
func Fn21104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	f = Fn20786(m, i, 8492868, 1)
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
	y = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = y
	z = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = z
	A = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = A
	B = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+1472)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+1356)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+1476)) = l8
	*(*int32)(unsafe.Add(a, uint32(l0)+1468)) = l5
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+1352)) = t
	C = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(l0)+1480)) = C
	D = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(l0)+1488)) = D
	m.StepsLeft = c
	return 0
}
func Fn21381(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn21433(m *base.Module, l0 int32) {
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
func Fn21466(m *base.Module, l0 int32) {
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
	p = Fn21421(m, l0, ac+z, ad, ae)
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
	Fn20827(m, l0+108, 14075, v)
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
func Fn21479(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	k = Fn20779(m, G, 4, H, I, j, d+12)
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
	T = Fn20818(m, c+8)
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
func Fn21530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn21577(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn21630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	y = Fn21605(m, t, e)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	m.StepsLeft = c - 1
	A = Fn21605(m, t, e)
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
	Fn21626(m, b+20, v, g, l1, l2)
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
	Fn21649(m, l0, b+8)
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
	Fn21601(m, l0, b+8, l2)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = c - 1
	Fn21656(m, l0, v, l2)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = c - 1
	Fn21606(m, w)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn21677(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn21878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	x = Fn21878(m, d, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	B = Fn21878(m, l0, z, A, l3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn21834(m, d)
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
	r = Fn26286(m, l1)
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
	E = Fn21873(m, l0, c+f+1, 0, l3)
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
func Fn21980(m *base.Module, l0 int32, l1 int32) int32 {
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
	V = Fn21941(m, N)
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
	aN = Fn21941(m, X)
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
	Fn21884(m, L)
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
	Fn21884(m, r)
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
func Fn22023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, f, k, l, n, o, d, p, q, r, g, s, t int32
	var u, v, w, x, y, z, A, e, B, C, D, E, F int32
	var G, H int64
	h = m.G0
	c = h - 160
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 8655518
	G = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	m.StepsLeft = b - 1
	Fn22024(m, l0, l1, c+16, l3)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if o != 0 {
		goto b
	}
	d = c + 96
	m.StepsLeft = b - 1
	Fn22820(m, d, l1, l3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21869(m, l0, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21834(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(l2 == g)|base.B2i32(g < s) != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 8755705
	H = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	m.StepsLeft = b - 1
	Fn22024(m, d, l1, c+8, l3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21869(m, l0, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21834(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < x {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	m.StepsLeft = b - 1
	Fn22020(m, d, l1, c+84)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if A <= 0 {
		goto e
	}
c:
	m.StepsLeft = b - 1
	Fn21834(m, c+96)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return
d:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(f)
	goto b
a:
	m.StepsLeft = b
	return
e:
	e = c + 28
	B = *(*int32)(unsafe.Add(a, uint32(c)+96))
	m.StepsLeft = b - 1
	Fn22820(m, e, B, l3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21869(m, l0, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21834(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22055(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn26273(m, r, q, h<<1)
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
func Fn22411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, n, f, o, g, y, h, c, G, i, H, z, e, A, d, p int32
	var q, B, r, s, t, C, I, u, D, j, v, k, l, w, J, x int32
	var E, F int32
	_ = H
	if 2 <= l1 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	b = 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l0 + l2*b
	f = 0
	if 9 <= uint32(b) {
		goto g
	}
	p = f
	q = b
	B = f
h:
	r = p
	s = l0 + l2*p
	t = B
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l4, n, s)
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if C == 0 {
		goto j
	}
	if C < 0 {
		j = r
		v = t
		goto b
	}
	u = t
k:
	D = r + 1
	if q != D {
		r = D
		s = l2 + s
		t = u
		goto i
	}
	j = q
	v = u
b:
	if v&255 != 0 {
		goto l
	}
	k = j ^ -1
m:
	if k < 0 {
		goto n
	}
	l = k + 1
o:
	if b <= l {
		goto c
	}
	w = 0
	J = base.B2i32(l2 == w)
	if J == w {
		goto p
	}
q:
	x = l0 + l2*l
	E = (b - l) * l2
	if E != 0 {
		goto r
	}
s:
	if l2 == w {
		goto c
	}
	base.MemoryCopy(m, x, l5, l2)
c:
	F = b + 1
	if F != l1 {
		b = F
		goto f
	}
	goto e
g:
	o = f
	g = b
	y = f
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = base.I32_div_s(o+g, int32(2))
	m.StepsLeft = a - 1
	c = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l4, n, l0+h*l2)
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c != 0 {
		goto u
	}
	i = 1
v:
	H = base.B2i32(c < 0)
	if c < 0 {
		goto w
	}
	z = g
x:
	if c != 0 {
		goto y
	}
	e = g
z:
	if c < 0 {
		goto A
	}
	A = h
B:
	if c != 0 {
		goto C
	}
	d = h + 1
D:
	if 8 < e-d {
		o = d
		g = e
		y = i
		goto t
	}
	if e <= d {
		j = d
		v = i
		goto b
	}
	p = d
	q = e
	B = i
	goto h
a:
	m.StepsLeft = a
	return
u:
	i = y
	goto v
w:
	z = h
	goto x
y:
	e = z
	goto z
A:
	A = o
	goto B
C:
	d = A
	goto D
j:
	u = 1
	goto k
l:
	k = j - 1
	goto m
n:
	l = k ^ -1
	goto o
p:
	base.MemoryCopy(m, l5, n, l2)
	goto q
r:
	base.MemoryCopy(m, l2+x, x, E)
	goto s
}
func Fn22552(m *base.Module, l0 int32) {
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
	if g != 14687 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 14688 {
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
	Fn21884(m, l0)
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
	B = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	n = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	C = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, _consts[149]))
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
	E = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	F = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, _consts[153]))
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
	Fn21884(m, j)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = c - 1
	Fn22580(m, k)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ag = Fn26286(m, c)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Q = Fn26286(m, e)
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
	X = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if base.B2i32(w == 0)|base.B2i32(w != X) != 0 {
		A = w
		B = X
		goto f
	}
	x = e + 1
	y = 25676619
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
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if base.B2i32(C == 0)|base.B2i32(C != Z) != 0 {
		G = C
		H = Z
		goto g
	}
	D = c + 1
	E = 25676619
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
func Fn23201(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn23336(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, e, b, i, j, p, h, d, k, l, q, n, o, r, f, a int32
	if l1 <= 0 {
		a = l1
		goto a
	}
	g = int32(*(*int8)(unsafe.Add(c, uint32(l0+l1))))
	if -65 < g {
		a = l1
		goto a
	}
	e = l1 - 1
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0+e))))
	if uint32((b+62)&255) <= 50 {
		goto d
	}
	if base.B2i32(e <= 0)|base.B2i32(-65 < base.I32_extend8_s(b)) != 0 {
		a = l1
		goto a
	}
	h = l1 - 2
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0+h))))
	if uint32((d+32)&255) <= 20 {
		goto e
	}
	if base.B2i32(h <= 0)|base.B2i32(-65 < base.I32_extend8_s(d)) != 0 {
		a = l1
		goto a
	}
	k = l1 - 3
	l = int32(*(*uint8)(unsafe.Add(c, uint32(l0+k))))
	if 4 < uint32((l+16)&255) {
		a = l1
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(d)>>4))+uint32(_consts[155]))))
	if int32(uint32(q)>>(uint(l&7)%32))&1 != 0 {
		f = k
		goto b
	}
	a = l1
a:
	return a
b:
	a = f
	goto a
d:
	if uint32(b) < 224 {
		f = e
		goto b
	}
	if uint32(b) <= 239 {
		goto f
	}
	i = int32(uint32(g&240)>>4) + 25698329
	j = b & 7
g:
	p = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if int32(uint32(p)>>(uint(j)%32))&1 != 0 {
		f = e
		goto b
	}
	a = l1
	goto a
f:
	i = b&15 + 8994547
	j = int32(uint32(g&224) >> 5)
	goto g
c:
	r = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	if int32(uint32(r)>>(uint(o)%32))&1 == 0 {
		a = l1
		goto a
	}
	f = h
	goto b
h:
	n = int32(uint32(b)>>4) + 25698329
	o = d & 7
	goto c
e:
	if 239 < uint32(d) {
		goto h
	}
	n = d&15 + 8994547
	o = int32(uint32(b) >> 5)
	goto c
}
func Fn23385(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn23442(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var aQ, aR, O, P, c, v, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var Q, a2, a3, R, S, d, w, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, T, be, bf, U, V, e, x, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, W, bq, br, X, Y, f, y, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, Z, bC, bD, aa, ab, g, z, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, ac, bO, bP, ad, ae, h, A, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, af, b0, b1, ag, ah, i, B, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, ai, cc, cd, aj, ak, j, C, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, al, co, cp, am, an, k, D, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, ao, cA, cB, ap, aq, l, E, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, ar, cM, cN, as, at, n, F int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, au, cY, cZ, av, aw, o int32
	var G, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, ax, da, db, ay, az int32
	var p, H, dc, dd, de, df, dg, dh, di, dj, dk, dl, aA, dm, dn, aB int32
	var aC, q, I, do, dp, dq, dr, ds, dt, du, dv, dw, dx, aD, dy, dz int32
	var aE, aF, r, J, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, aG, dK int32
	var dL, aH, aI, s, K, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, aJ int32
	var dW, dX, aK, aL, t, L, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var aM, d8, d9, aN, aO, u, N, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, aP, ek int32
	if l0 == 0 {
		goto s
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, _consts[156])))
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if aR != 0 {
		goto t
	}
	aZ = aQ
u:
	if aZ&255 != 0 {
		goto v
	}
	a0 = 0
w:
	a1 = a0
x:
	Q = a1
a:
	if Q == 0 {
		goto y
	}
	if l0 == 0 {
		goto z
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, _consts[157])))
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if a3 != 0 {
		goto A
	}
	bb = a2
B:
	if bb&255 != 0 {
		goto C
	}
	bc = 0
D:
	bd = bc
E:
	T = bd
b:
	if T == 0 {
		goto F
	}
	if l0 == 0 {
		goto G
	}
	be = int32(*(*uint8)(unsafe.Add(b, _consts[158])))
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bf != 0 {
		goto H
	}
	bn = be
I:
	if bn&255 != 0 {
		goto J
	}
	bo = 0
K:
	bp = bo
L:
	W = bp
c:
	if W == 0 {
		goto M
	}
	if l0 == 0 {
		goto N
	}
	bq = int32(*(*uint8)(unsafe.Add(b, _consts[159])))
	br = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if br != 0 {
		goto O
	}
	bz = bq
P:
	if bz&255 != 0 {
		goto Q
	}
	bA = 0
R:
	bB = bA
S:
	Z = bB
d:
	if Z == 0 {
		goto T
	}
	if l0 == 0 {
		goto U
	}
	bC = int32(*(*uint8)(unsafe.Add(b, _consts[160])))
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bD != 0 {
		goto V
	}
	bL = bC
W:
	if bL&255 != 0 {
		goto X
	}
	bM = 0
Y:
	bN = bM
Z:
	ac = bN
e:
	if ac == 0 {
		goto aa
	}
	if l0 == 0 {
		goto ab
	}
	bO = int32(*(*uint8)(unsafe.Add(b, _consts[161])))
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bP != 0 {
		goto ac
	}
	bX = bO
ad:
	if bX&255 != 0 {
		goto ae
	}
	bY = 0
af:
	bZ = bY
ag:
	af = bZ
f:
	if af == 0 {
		goto ah
	}
	if l0 == 0 {
		goto ai
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, _consts[162])))
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if b1 != 0 {
		goto aj
	}
	b9 = b0
ak:
	if b9&255 != 0 {
		goto al
	}
	ca = 0
am:
	cb = ca
an:
	ai = cb
g:
	if ai == 0 {
		goto ao
	}
	if l0 == 0 {
		goto ap
	}
	cc = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if cd != 0 {
		goto aq
	}
	cl = cc
ar:
	if cl&255 != 0 {
		goto as
	}
	cm = 0
at:
	cn = cm
au:
	al = cn
h:
	if al == 0 {
		goto av
	}
	if l0 == 0 {
		goto aw
	}
	co = int32(*(*uint8)(unsafe.Add(b, _consts[164])))
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if cp != 0 {
		goto ax
	}
	cx = co
ay:
	if cx&255 != 0 {
		goto az
	}
	cy = 0
aA:
	cz = cy
aB:
	ao = cz
i:
	if ao == 0 {
		goto aC
	}
	if l0 == 0 {
		goto aD
	}
	cA = int32(*(*uint8)(unsafe.Add(b, _consts[165])))
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if cB != 0 {
		goto aE
	}
	cJ = cA
aF:
	if cJ&255 != 0 {
		goto aG
	}
	cK = 0
aH:
	cL = cK
aI:
	ar = cL
j:
	if ar == 0 {
		goto aJ
	}
	if l0 == 0 {
		goto aK
	}
	cM = int32(*(*uint8)(unsafe.Add(b, _consts[166])))
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if cN != 0 {
		goto aL
	}
	cV = cM
aM:
	if cV&255 != 0 {
		goto aN
	}
	cW = 0
aO:
	cX = cW
aP:
	au = cX
k:
	if au == 0 {
		goto aQ
	}
	if l0 == 0 {
		goto aR
	}
	cY = int32(*(*uint8)(unsafe.Add(b, _consts[167])))
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if cZ != 0 {
		goto aS
	}
	c7 = cY
aT:
	if c7&255 != 0 {
		goto aU
	}
	c8 = 0
aV:
	c9 = c8
aW:
	ax = c9
l:
	if ax == 0 {
		goto aX
	}
	if l0 == 0 {
		goto aY
	}
	da = int32(*(*uint8)(unsafe.Add(b, _consts[168])))
	db = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if db != 0 {
		goto aZ
	}
	dj = da
a0:
	if dj&255 != 0 {
		goto a1
	}
	dk = 0
a2:
	dl = dk
a3:
	aA = dl
m:
	if aA == 0 {
		goto a4
	}
	if l0 == 0 {
		goto a5
	}
	dm = int32(*(*uint8)(unsafe.Add(b, _consts[169])))
	dn = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if dn != 0 {
		goto a6
	}
	dv = dm
a7:
	if dv&255 != 0 {
		goto a8
	}
	dw = 0
a9:
	dx = dw
ba:
	aD = dx
n:
	if aD == 0 {
		goto bb
	}
	if l0 == 0 {
		goto bc
	}
	dy = int32(*(*uint8)(unsafe.Add(b, _consts[170])))
	dz = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if dz != 0 {
		goto bd
	}
	dH = dy
be:
	if dH&255 != 0 {
		goto bf
	}
	dI = 0
bg:
	dJ = dI
bh:
	aG = dJ
o:
	if aG == 0 {
		goto bi
	}
	if l0 == 0 {
		goto bj
	}
	dK = int32(*(*uint8)(unsafe.Add(b, _consts[171])))
	dL = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if dL != 0 {
		goto bk
	}
	dT = dK
bl:
	if dT&255 != 0 {
		goto bm
	}
	dU = 0
bn:
	dV = dU
bo:
	aJ = dV
p:
	if aJ == 0 {
		goto bp
	}
	if l0 == 0 {
		goto bq
	}
	dW = int32(*(*uint8)(unsafe.Add(b, _consts[172])))
	dX = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if dX != 0 {
		goto br
	}
	d5 = dW
bs:
	if d5&255 != 0 {
		goto bt
	}
	d6 = 0
bu:
	d7 = d6
bv:
	aM = d7
q:
	if aM == 0 {
		goto bw
	}
	if l0 == 0 {
		goto bx
	}
	d8 = int32(*(*uint8)(unsafe.Add(b, _consts[173])))
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if d9 != 0 {
		goto by
	}
	eh = d8
bz:
	if eh&255 != 0 {
		goto bA
	}
	ei = 0
bB:
	ej = ei
bC:
	aP = ej
r:
	if aP != 0 {
		goto bD
	}
	ek = 17
bE:
	m.StepsLeft = a
	return ek
s:
	Q = -1
	goto a
t:
	O = l0 + 1
	P = 57555741
	c = aQ
	v = aR
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c&255 == 0 {
		goto bG
	}
	if uint32((v-65)&255) < 26 {
		goto bH
	}
	aS = v
bI:
	aT = 255
	if uint32((c-65)&aT) < 26 {
		goto bJ
	}
	aU = c
bK:
	aV = aS&aT - aU&255
	if aV != 0 {
		a1 = aV
		goto x
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	aY = 1
	if aX != 0 {
		O = O + aY
		P = P + aY
		c = aW
		v = aX
		goto bF
	}
	aZ = aW
	goto u
bG:
	Q = 1
	goto a
bH:
	aS = v | 32
	goto bI
bJ:
	aU = c | 32
	goto bK
v:
	a0 = -1
	goto w
y:
	m.StepsLeft = a
	return 0
z:
	T = -1
	goto b
A:
	R = l0 + 1
	S = 8694331
	d = a2
	w = a3
bL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d&255 == 0 {
		goto bM
	}
	if uint32((w-65)&255) < 26 {
		goto bN
	}
	a4 = w
bO:
	a5 = 255
	if uint32((d-65)&a5) < 26 {
		goto bP
	}
	a6 = d
bQ:
	a7 = a4&a5 - a6&255
	if a7 != 0 {
		bd = a7
		goto E
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	ba = 1
	if a9 != 0 {
		R = R + ba
		S = S + ba
		d = a8
		w = a9
		goto bL
	}
	bb = a8
	goto B
bM:
	T = 1
	goto b
bN:
	a4 = w | 32
	goto bO
bP:
	a6 = d | 32
	goto bQ
C:
	bc = -1
	goto D
F:
	m.StepsLeft = a
	return 1
G:
	W = -1
	goto c
H:
	U = l0 + 1
	V = 8431017
	e = be
	x = bf
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e&255 == 0 {
		goto bS
	}
	if uint32((x-65)&255) < 26 {
		goto bT
	}
	bg = x
bU:
	bh = 255
	if uint32((e-65)&bh) < 26 {
		goto bV
	}
	bi = e
bW:
	bj = bg&bh - bi&255
	if bj != 0 {
		bp = bj
		goto L
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	bm = 1
	if bl != 0 {
		U = U + bm
		V = V + bm
		e = bk
		x = bl
		goto bR
	}
	bn = bk
	goto I
bS:
	W = 1
	goto c
bT:
	bg = x | 32
	goto bU
bV:
	bi = e | 32
	goto bW
J:
	bo = -1
	goto K
M:
	m.StepsLeft = a
	return 2
N:
	Z = -1
	goto d
O:
	X = l0 + 1
	Y = 8819532
	f = bq
	y = br
bX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f&255 == 0 {
		goto bY
	}
	if uint32((y-65)&255) < 26 {
		goto bZ
	}
	bs = y
b0:
	bt = 255
	if uint32((f-65)&bt) < 26 {
		goto b1
	}
	bu = f
b2:
	bv = bs&bt - bu&255
	if bv != 0 {
		bB = bv
		goto S
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	by = 1
	if bx != 0 {
		X = X + by
		Y = Y + by
		f = bw
		y = bx
		goto bX
	}
	bz = bw
	goto P
bY:
	Z = 1
	goto d
bZ:
	bs = y | 32
	goto b0
b1:
	bu = f | 32
	goto b2
Q:
	bA = -1
	goto R
T:
	m.StepsLeft = a
	return 3
U:
	ac = -1
	goto e
V:
	aa = l0 + 1
	ab = 8617225
	g = bC
	z = bD
b3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g&255 == 0 {
		goto b4
	}
	if uint32((z-65)&255) < 26 {
		goto b5
	}
	bE = z
b6:
	bF = 255
	if uint32((g-65)&bF) < 26 {
		goto b7
	}
	bG = g
b8:
	bH = bE&bF - bG&255
	if bH != 0 {
		bN = bH
		goto Z
	}
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	bK = 1
	if bJ != 0 {
		aa = aa + bK
		ab = ab + bK
		g = bI
		z = bJ
		goto b3
	}
	bL = bI
	goto W
b4:
	ac = 1
	goto e
b5:
	bE = z | 32
	goto b6
b7:
	bG = g | 32
	goto b8
X:
	bM = -1
	goto Y
aa:
	m.StepsLeft = a
	return 4
ab:
	af = -1
	goto f
ac:
	ad = l0 + 1
	ae = 8632996
	h = bO
	A = bP
b9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h&255 == 0 {
		goto ca
	}
	if uint32((A-65)&255) < 26 {
		goto cb
	}
	bQ = A
cc:
	bR = 255
	if uint32((h-65)&bR) < 26 {
		goto cd
	}
	bS = h
ce:
	bT = bQ&bR - bS&255
	if bT != 0 {
		bZ = bT
		goto ag
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	bW = 1
	if bV != 0 {
		ad = ad + bW
		ae = ae + bW
		h = bU
		A = bV
		goto b9
	}
	bX = bU
	goto ad
ca:
	af = 1
	goto f
cb:
	bQ = A | 32
	goto cc
cd:
	bS = h | 32
	goto ce
ae:
	bY = -1
	goto af
ah:
	m.StepsLeft = a
	return 5
ai:
	ai = -1
	goto g
aj:
	ag = l0 + 1
	ah = 8820755
	i = b0
	B = b1
cf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i&255 == 0 {
		goto cg
	}
	if uint32((B-65)&255) < 26 {
		goto ch
	}
	b2 = B
ci:
	b3 = 255
	if uint32((i-65)&b3) < 26 {
		goto cj
	}
	b4 = i
ck:
	b5 = b2&b3 - b4&255
	if b5 != 0 {
		cb = b5
		goto an
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	b8 = 1
	if b7 != 0 {
		ag = ag + b8
		ah = ah + b8
		i = b6
		B = b7
		goto cf
	}
	b9 = b6
	goto ak
cg:
	ai = 1
	goto g
ch:
	b2 = B | 32
	goto ci
cj:
	b4 = i | 32
	goto ck
al:
	ca = -1
	goto am
ao:
	m.StepsLeft = a
	return 6
ap:
	al = -1
	goto h
aq:
	aj = l0 + 1
	ak = 8417802
	j = cc
	C = cd
cl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j&255 == 0 {
		goto cm
	}
	if uint32((C-65)&255) < 26 {
		goto cn
	}
	ce = C
co:
	cf = 255
	if uint32((j-65)&cf) < 26 {
		goto cp
	}
	cg = j
cq:
	ch = ce&cf - cg&255
	if ch != 0 {
		cn = ch
		goto au
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	ck = 1
	if cj != 0 {
		aj = aj + ck
		ak = ak + ck
		j = ci
		C = cj
		goto cl
	}
	cl = ci
	goto ar
cm:
	al = 1
	goto h
cn:
	ce = C | 32
	goto co
cp:
	cg = j | 32
	goto cq
as:
	cm = -1
	goto at
av:
	m.StepsLeft = a
	return 7
aw:
	ao = -1
	goto i
ax:
	am = l0 + 1
	an = 8694273
	k = co
	D = cp
cr:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k&255 == 0 {
		goto cs
	}
	if uint32((D-65)&255) < 26 {
		goto ct
	}
	cq = D
cu:
	cr = 255
	if uint32((k-65)&cr) < 26 {
		goto cv
	}
	cs = k
cw:
	ct = cq&cr - cs&255
	if ct != 0 {
		cz = ct
		goto aB
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	cw = 1
	if cv != 0 {
		am = am + cw
		an = an + cw
		k = cu
		D = cv
		goto cr
	}
	cx = cu
	goto ay
cs:
	ao = 1
	goto i
ct:
	cq = D | 32
	goto cu
cv:
	cs = k | 32
	goto cw
az:
	cy = -1
	goto aA
aC:
	m.StepsLeft = a
	return 8
aD:
	ar = -1
	goto j
aE:
	ap = l0 + 1
	aq = 8617324
	l = cA
	E = cB
cx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l&255 == 0 {
		goto cy
	}
	if uint32((E-65)&255) < 26 {
		goto cz
	}
	cC = E
cA:
	cD = 255
	if uint32((l-65)&cD) < 26 {
		goto cB
	}
	cE = l
cC:
	cF = cC&cD - cE&255
	if cF != 0 {
		cL = cF
		goto aI
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	cI = 1
	if cH != 0 {
		ap = ap + cI
		aq = aq + cI
		l = cG
		E = cH
		goto cx
	}
	cJ = cG
	goto aF
cy:
	ar = 1
	goto j
cz:
	cC = E | 32
	goto cA
cB:
	cE = l | 32
	goto cC
aG:
	cK = -1
	goto aH
aJ:
	m.StepsLeft = a
	return 9
aK:
	au = -1
	goto k
aL:
	as = l0 + 1
	at = 8820120
	n = cM
	F = cN
cD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n&255 == 0 {
		goto cE
	}
	if uint32((F-65)&255) < 26 {
		goto cF
	}
	cO = F
cG:
	cP = 255
	if uint32((n-65)&cP) < 26 {
		goto cH
	}
	cQ = n
cI:
	cR = cO&cP - cQ&255
	if cR != 0 {
		cX = cR
		goto aP
	}
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	cU = 1
	if cT != 0 {
		as = as + cU
		at = at + cU
		n = cS
		F = cT
		goto cD
	}
	cV = cS
	goto aM
cE:
	au = 1
	goto k
cF:
	cO = F | 32
	goto cG
cH:
	cQ = n | 32
	goto cI
aN:
	cW = -1
	goto aO
aQ:
	m.StepsLeft = a
	return 10
aR:
	ax = -1
	goto l
aS:
	av = l0 + 1
	aw = 8820633
	o = cY
	G = cZ
cJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o&255 == 0 {
		goto cK
	}
	if uint32((G-65)&255) < 26 {
		goto cL
	}
	c0 = G
cM:
	c1 = 255
	if uint32((o-65)&c1) < 26 {
		goto cN
	}
	c2 = o
cO:
	c3 = c0&c1 - c2&255
	if c3 != 0 {
		c9 = c3
		goto aW
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	c6 = 1
	if c5 != 0 {
		av = av + c6
		aw = aw + c6
		o = c4
		G = c5
		goto cJ
	}
	c7 = c4
	goto aT
cK:
	ax = 1
	goto l
cL:
	c0 = G | 32
	goto cM
cN:
	c2 = o | 32
	goto cO
aU:
	c8 = -1
	goto aV
aX:
	m.StepsLeft = a
	return 11
aY:
	aA = -1
	goto m
aZ:
	ay = l0 + 1
	az = 8625222
	p = da
	H = db
cP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p&255 == 0 {
		goto cQ
	}
	if uint32((H-65)&255) < 26 {
		goto cR
	}
	dc = H
cS:
	dd = 255
	if uint32((p-65)&dd) < 26 {
		goto cT
	}
	de = p
cU:
	df = dc&dd - de&255
	if df != 0 {
		dl = df
		goto a3
	}
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	dh = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	di = 1
	if dh != 0 {
		ay = ay + di
		az = az + di
		p = dg
		H = dh
		goto cP
	}
	dj = dg
	goto a0
cQ:
	aA = 1
	goto m
cR:
	dc = H | 32
	goto cS
cT:
	de = p | 32
	goto cU
a1:
	dk = -1
	goto a2
a4:
	m.StepsLeft = a
	return 12
a5:
	aD = -1
	goto n
a6:
	aB = l0 + 1
	aC = 8989912
	q = dm
	I = dn
cV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q&255 == 0 {
		goto cW
	}
	if uint32((I-65)&255) < 26 {
		goto cX
	}
	do = I
cY:
	dp = 255
	if uint32((q-65)&dp) < 26 {
		goto cZ
	}
	dq = q
c0:
	dr = do&dp - dq&255
	if dr != 0 {
		dx = dr
		goto ba
	}
	ds = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	du = 1
	if dt != 0 {
		aB = aB + du
		aC = aC + du
		q = ds
		I = dt
		goto cV
	}
	dv = ds
	goto a7
cW:
	aD = 1
	goto n
cX:
	do = I | 32
	goto cY
cZ:
	dq = q | 32
	goto c0
a8:
	dw = -1
	goto a9
bb:
	m.StepsLeft = a
	return 13
bc:
	aG = -1
	goto o
bd:
	aE = l0 + 1
	aF = 8645395
	r = dy
	J = dz
c1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r&255 == 0 {
		goto c2
	}
	if uint32((J-65)&255) < 26 {
		goto c3
	}
	dA = J
c4:
	dB = 255
	if uint32((r-65)&dB) < 26 {
		goto c5
	}
	dC = r
c6:
	dD = dA&dB - dC&255
	if dD != 0 {
		dJ = dD
		goto bh
	}
	dE = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	dG = 1
	if dF != 0 {
		aE = aE + dG
		aF = aF + dG
		r = dE
		J = dF
		goto c1
	}
	dH = dE
	goto be
c2:
	aG = 1
	goto o
c3:
	dA = J | 32
	goto c4
c5:
	dC = r | 32
	goto c6
bf:
	dI = -1
	goto bg
bi:
	m.StepsLeft = a
	return 14
bj:
	aJ = -1
	goto p
bk:
	aH = l0 + 1
	aI = 8834346
	s = dK
	K = dL
c7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s&255 == 0 {
		goto c8
	}
	if uint32((K-65)&255) < 26 {
		goto c9
	}
	dM = K
da:
	dN = 255
	if uint32((s-65)&dN) < 26 {
		goto db
	}
	dO = s
dc:
	dP = dM&dN - dO&255
	if dP != 0 {
		dV = dP
		goto bo
	}
	dQ = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	dR = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	dS = 1
	if dR != 0 {
		aH = aH + dS
		aI = aI + dS
		s = dQ
		K = dR
		goto c7
	}
	dT = dQ
	goto bl
c8:
	aJ = 1
	goto p
c9:
	dM = K | 32
	goto da
db:
	dO = s | 32
	goto dc
bm:
	dU = -1
	goto bn
bp:
	m.StepsLeft = a
	return 15
bq:
	aM = -1
	goto q
br:
	aK = l0 + 1
	aL = 8835760
	t = dW
	L = dX
dd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t&255 == 0 {
		goto de
	}
	if uint32((L-65)&255) < 26 {
		goto df
	}
	dY = L
dg:
	dZ = 255
	if uint32((t-65)&dZ) < 26 {
		goto dh
	}
	d0 = t
di:
	d1 = dY&dZ - d0&255
	if d1 != 0 {
		d7 = d1
		goto bv
	}
	d2 = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	d3 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	d4 = 1
	if d3 != 0 {
		aK = aK + d4
		aL = aL + d4
		t = d2
		L = d3
		goto dd
	}
	d5 = d2
	goto bs
de:
	aM = 1
	goto q
df:
	dY = L | 32
	goto dg
dh:
	d0 = t | 32
	goto di
bt:
	d6 = -1
	goto bu
bw:
	m.StepsLeft = a
	return 16
bx:
	aP = -1
	goto r
by:
	aN = l0 + 1
	aO = 8833965
	u = d8
	N = d9
dj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u&255 == 0 {
		goto dk
	}
	if uint32((N-65)&255) < 26 {
		goto dl
	}
	ea = N
dm:
	eb = 255
	if uint32((u-65)&eb) < 26 {
		goto dn
	}
	ec = u
do:
	ed = ea&eb - ec&255
	if ed != 0 {
		ej = ed
		goto bC
	}
	ee = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	ef = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	eg = 1
	if ef != 0 {
		aN = aN + eg
		aO = aO + eg
		u = ee
		N = ef
		goto dj
	}
	eh = ee
	goto bz
dk:
	aP = 1
	goto r
dl:
	ea = N | 32
	goto dm
dn:
	ec = u | 32
	goto do
bA:
	ei = -1
	goto bB
bD:
	ek = -1
	goto bE
}
func Fn23672(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, Q, u, R, v, S, e, T, U, w, f, V, x, g, h int32
	var y, i, W, z, j, X, A, p, B, C, q, Y, Z, D, aa, ab int32
	var ac, d, E, F, ad, ae, G, H, af, r, ag, I, s, J, t, K int32
	var ah, L, N, ai, O, k, l, aj, n, ak, o int32
	P = m.G0
	c = P - 16
	m.G0 = c
	if l0 != 0 {
		goto f
	}
g:
	u = 57560960
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < R {
		o = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	o = u
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return o
h:
	m.StepsLeft = b - 1
	v = Fn23176(m, 8535401, 57560880, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn23163(m, v, 57560976, v, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < U {
		n = 57560960
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	w = c + 12
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(f) <= 127 {
		goto i
	}
j:
	x = 0
k:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	g = l0 + 2
	h = c + 13
	y = 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(i) <= 127 {
		goto m
	}
n:
	z = 0
o:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(z)
	j = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if uint32(j) <= 127 {
		goto p
	}
q:
	A = 0
r:
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(A)
	p = 2
	B = y - p
	if p < B {
		g = g + 4
		h = h + p
		y = B
		goto l
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(C)
	m.StepsLeft = b - 1
	q = Fn23163(m, e, w, C, c+8)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z <= 0 {
		goto s
	}
	m.StepsLeft = b - 1
	D = Fn23163(m, e, 57560989, 0, l1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if q != 0 {
		goto t
	}
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ac {
		k = D
		l = 57560960
		goto d
	}
	d = D
v:
	E = c + 4
	F = 0
	if l1 != 0 {
		goto w
	}
x:
	t = 0
e:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = base.B2i32(K == 4)
	if K == 4 {
		goto y
	}
	L = 57560960
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = base.B2i32(0 < N)
	if 0 < N {
		goto A
	}
	O = L
B:
	if ah|ai != 0 {
		k = d
		l = O
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	k = d
	l = 57560960
d:
	if k == 0 {
		n = l
		goto c
	}
	m.StepsLeft = b - 1
	Fn23138(m, k)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = l
c:
	if e == 0 {
		o = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn23138(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	o = n
	goto b
f:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if Q != 0 {
		goto h
	}
	goto g
a:
	m.StepsLeft = b
	return 0
i:
	V = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[174])))
	if int32(uint32(V)>>(uint(f)%32))&1 != 0 {
		x = f
		goto k
	}
	goto j
m:
	W = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[174])))
	if int32(uint32(W)>>(uint(i)%32))&1 != 0 {
		z = i
		goto o
	}
	goto n
p:
	X = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[174])))
	if int32(uint32(X)>>(uint(j)%32))&1 != 0 {
		A = j
		goto r
	}
	goto q
s:
	d = q
	goto v
t:
	m.StepsLeft = b - 1
	Fn23138(m, q)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto u
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ad {
		t = F
		goto e
	}
	if d != 0 {
		goto C
	}
	J = 1
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto x
C:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if G&-268435456 == -536870912 {
		goto E
	}
	I = 0
	s = F
F:
	if E != 0 {
		goto G
	}
H:
	if s != 0 {
		t = s
		goto e
	}
	J = 17
	goto D
E:
	H = G & 268435455
	if H != 0 {
		goto I
	}
	r = 25695672
J:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	I = ag
	s = r + 4
	goto F
I:
	af = *(*int32)(unsafe.Add(a, uint32(ae+20)+4))
	r = af + H<<2
	goto J
G:
	*(*int32)(unsafe.Add(a, uint32(E))) = I
	goto H
y:
	L = t
	goto z
A:
	O = 57560960
	goto B
}
func Fn23720(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[175]))))
	if y&1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23714(m, l0, base.I32_wrap_i64(l1), base.I32_wrap_i64(int64(uint64(l1)>>63)), l2)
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
	Fn23004(m, l2)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 57565192
	m.StepsLeft = b - 1
	A = Fn23865(m, c+12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = j
	*(*uint8)(unsafe.Add(a, uint32(d)+148)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c + 160
	*(*uint8)(unsafe.Add(a, uint32(d)+136)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d))) = 57580884
	e = c + 296
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(e))) = 57577716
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
	*(*int32)(unsafe.Add(a, uint32(k))) = 57572596
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 9104394
	m.StepsLeft = b - 1
	Fn24195(m, e, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	q = c + 380
	m.StepsLeft = b - 1
	Fn24238(m, D+752, d, q)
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
	H = Fn23891(m, d, l3, q)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 57565340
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
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 25677868
	m.StepsLeft = b - 1
	L = Fn23888(m, d, c+384, c+380)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn24418(m, d)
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
func Fn23771(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, C, d, D, E, F, k, G, e, H, I, l, J, K int32
	var L, N, O, n, o, p, q, P, g, r, Q, s, t, u, v, R int32
	var h, w, S, T, i, U, V, W, x, X, Y, y, Z, aa, f, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, z, j, al, am, an, ao, ap int32
	var aq, ar, as, at int32
	_, _, _ = U, ag, as
	A = m.G0
	c = A - 48
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	m.StepsLeft = b - 1
	d = Fn23590(m, c+28, c+24, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < F {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if G == 0 {
		goto k
	}
l:
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if W <= 0 {
		goto m
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	m.StepsLeft = b - 1
	Fn23594(m, y+20, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(aa)
	m.StepsLeft = b - 1
	f = Fn21882(m, 2848)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ai {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
e:
	m.StepsLeft = b - 1
	Fn23678(m, f, d+12, l2)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ak <= 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
p:
	m.StepsLeft = b - 1
	Fn23696(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	as = Fn24089(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
a:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	e = Fn23591(m, c+4, k+20)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == d {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 4
	J = *(*int32)(unsafe.Add(a, uint32(I-l)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(L-l)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if K != O {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n != 0 {
		goto s
	}
	o = -1
	p = int32(*(*int8)(unsafe.Add(a, uint32(e)+10)))
	if p < 0 {
		g = o
		goto f
	}
	q = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	if q < 0 {
		g = o
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[176])))
	g = P + q
f:
	r = g<<2 + 57572720
t:
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s != 0 {
		goto u
	}
	t = -1
	u = int32(*(*int8)(unsafe.Add(a, uint32(d)+10)))
	if u < 0 {
		h = t
		goto g
	}
	v = int32(*(*int16)(unsafe.Add(a, uint32(d)+8)))
	if v < 0 {
		h = t
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[176])))
	h = R + v
g:
	w = h<<2 + 57572720
v:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	T = Fn26279(m, Q, S)
	a = m.M
	b = m.StepsLeft
	i = base.B2i32(T == 0)
h:
	m.StepsLeft = b - 1
	U = Fn24089(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	goto l
q:
	i = 1
	goto h
r:
	i = 0
	goto h
s:
	r = n + 52
	goto t
u:
	w = s + 52
	goto v
m:
	x = l0 + 338
	if l1 == 0 {
		Y = 0
		*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(Y)
		goto d
	}
	m.StepsLeft = b - 1
	Fn23278(m, x, l1, 3)
	a = m.M
	b = m.StepsLeft
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+344)) = uint16(X)
	goto d
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+156))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ag = Fn23682(m, f, ae)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	j = *(*int32)(unsafe.Add(a, uint32(z)+744))
	if j != 0 {
		goto w
	}
i:
	*(*int32)(unsafe.Add(a, uint32(z)+744)) = f
	goto p
w:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn23891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	F = Fn23890(m, l0, b, 0)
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
func Fn23965(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn23456(m, l0, 2, c)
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
	bj = Fn26286(m, l1)
	b = m.M
	a = m.StepsLeft
	if 1 < uint32(bj-3) {
		goto r
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	aS = int32(*(*uint8)(unsafe.Add(b, _consts[177])))
	if base.B2i32(r == 0)|base.B2i32(r != aS) != 0 {
		v = r
		w = aS
		goto b
	}
	s = l1 + 1
	t = 8989908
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
	aU = int32(*(*uint8)(unsafe.Add(b, _consts[178])))
	if base.B2i32(x == 0)|base.B2i32(x != aU) != 0 {
		B = x
		C = aU
		goto c
	}
	y = l1 + 1
	z = 8981632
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
	aW = int32(*(*uint8)(unsafe.Add(b, _consts[179])))
	if base.B2i32(D == 0)|base.B2i32(D != aW) != 0 {
		H = D
		I = aW
		goto d
	}
	E = l1 + 1
	F = 8975254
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
	aY = int32(*(*uint8)(unsafe.Add(b, _consts[180])))
	if base.B2i32(J == 0)|base.B2i32(J != aY) != 0 {
		O = J
		P = aY
		goto e
	}
	K = l1 + 1
	L = 8970902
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
	a0 = int32(*(*uint8)(unsafe.Add(b, _consts[181])))
	if base.B2i32(Q == 0)|base.B2i32(Q != a0) != 0 {
		U = Q
		V = a0
		goto f
	}
	R = l1 + 1
	S = 8965840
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
	a2 = int32(*(*uint8)(unsafe.Add(b, _consts[182])))
	if base.B2i32(W == 0)|base.B2i32(W != a2) != 0 {
		aa = W
		ab = a2
		goto g
	}
	X = l1 + 1
	Y = 8894080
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
	a4 = int32(*(*uint8)(unsafe.Add(b, _consts[183])))
	if base.B2i32(ac == 0)|base.B2i32(ac != a4) != 0 {
		ag = ac
		ah = a4
		goto h
	}
	ad = l1 + 1
	ae = 8963274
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
	a6 = int32(*(*uint8)(unsafe.Add(b, _consts[184])))
	if base.B2i32(ai == 0)|base.B2i32(ai != a6) != 0 {
		am = ai
		an = a6
		goto i
	}
	aj = l1 + 1
	ak = 8956149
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
	a8 = int32(*(*uint8)(unsafe.Add(b, _consts[185])))
	if base.B2i32(ao == 0)|base.B2i32(ao != a8) != 0 {
		as = ao
		at = a8
		goto j
	}
	ap = l1 + 1
	aq = 8953902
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
	ba = int32(*(*uint8)(unsafe.Add(b, _consts[186])))
	if base.B2i32(au == 0)|base.B2i32(au != ba) != 0 {
		ay = au
		az = ba
		goto k
	}
	av = l1 + 1
	aw = 8950164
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
	bc = int32(*(*uint8)(unsafe.Add(b, _consts[187])))
	if base.B2i32(aA == 0)|base.B2i32(aA != bc) != 0 {
		aE = aA
		aF = bc
		goto l
	}
	aB = l1 + 1
	aC = 8993516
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
	be = int32(*(*uint8)(unsafe.Add(b, _consts[188])))
	if base.B2i32(aG == 0)|base.B2i32(aG != be) != 0 {
		aK = aG
		aL = be
		goto m
	}
	aH = l1 + 1
	aI = 8989459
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
	bg = int32(*(*uint8)(unsafe.Add(b, _consts[189])))
	if base.B2i32(aM == 0)|base.B2i32(aM != bg) != 0 {
		aQ = aM
		aR = bg
		goto n
	}
	aN = l1 + 1
	aO = 8980039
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
func Fn24119(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = Fn22776(m, 15184, 14311, 15639, c+12)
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
	*(*int32)(unsafe.Add(b, uint32(r)+20)) = 14264
	G = *(*int32)(unsafe.Add(b, uint32(l0)+656))
	s = G
k:
	m.StepsLeft = a - 1
	Fn22790(m, s, e, f, c+12)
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
	Fn22792(m, v, e, 1, c+12)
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
	u = Fn22776(m, 15184, 14311, 0, c+12)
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
func Fn24126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	m.StepsLeft = b - 1
	F = Fn23862(m, l1, l2, c, l4)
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
	R = Fn23021(m, c)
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
func Fn24726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, H, I, J, v, w, K, L, N, O, P, Q, R, G, S int32
	var x, T, y, U, e, z, V, f, g, A, W, h, i, j, B, X int32
	var k, l, n, C, Y, o, p, q, D, Z, r, s, t, E, aa, u int32
	var d int32
	var ab, ac float64
	F = 1
	if l0 == l1 {
		d = F
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn26044(m, l1, 57607492, 57589372, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto i
	}
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	J = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if I == J {
		d = F
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+100))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if w == 0 {
		goto j
	}
	if v == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, w, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto i
	}
	if N == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if P == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	R = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if Q != R {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	ac = *(*float64)(unsafe.Add(a, uint32(c)+104))
	if base.F64_eq(ab, ac) != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return d
i:
	m.StepsLeft = b
	return 0
c:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+88)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	if G != S {
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if x != T {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+70)))
	if y != U {
		goto a
	}
	e = 0
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+72)))
	if z != V {
		d = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if f|g == 0 {
		h = 1
		goto d
	}
	A = 0
	if base.B2i32(f != A)^base.B2i32(g != A) != 0 {
		h = A
		goto d
	}
	if f == g {
		h = 1
		goto d
	}
	m.StepsLeft = b - 1
	W = Fn26273(m, f, g, base.I32_extend16_s(x)<<3)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(W == 0)
d:
	if h == 0 {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if i|j == 0 {
		k = 1
		goto e
	}
	B = 0
	if base.B2i32(i != B)^base.B2i32(j != B) != 0 {
		k = B
		goto e
	}
	if i == j {
		k = 1
		goto e
	}
	m.StepsLeft = b - 1
	X = Fn26273(m, i, j, base.I32_extend16_s(y)<<2)
	a = m.M
	b = m.StepsLeft
	k = base.B2i32(X == 0)
e:
	if k == 0 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if l|n == 0 {
		o = 1
		goto f
	}
	C = 0
	if base.B2i32(l != C)^base.B2i32(n != C) != 0 {
		o = C
		goto f
	}
	if l == n {
		o = 1
		goto f
	}
	m.StepsLeft = b - 1
	Y = Fn26273(m, l, n, base.I32_extend16_s(z)<<3)
	a = m.M
	b = m.StepsLeft
	o = base.B2i32(Y == 0)
f:
	if o == 0 {
		d = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	q = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if p|q == 0 {
		r = 1
		goto g
	}
	D = 0
	if base.B2i32(p != D)^base.B2i32(q != D) != 0 {
		r = D
		goto g
	}
	if p == q {
		r = 1
		goto g
	}
	m.StepsLeft = b - 1
	Z = Fn26273(m, p, q, base.I32_extend16_s(G)<<3)
	a = m.M
	b = m.StepsLeft
	r = base.B2i32(Z == 0)
g:
	if r == 0 {
		d = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if s|t == 0 {
		u = 1
		goto h
	}
	E = 0
	if base.B2i32(s != E)^base.B2i32(t != E) != 0 {
		u = E
		goto h
	}
	if s == t {
		u = 1
		goto h
	}
	m.StepsLeft = b - 1
	aa = Fn26273(m, s, t, base.I32_extend16_s(x+y+z))
	a = m.M
	b = m.StepsLeft
	u = base.B2i32(aa == 0)
h:
	d = u
	goto b
j:
	if v == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn24731(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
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
	Fn24728(m, l0, l1)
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
	Fn22549(m, 28, 14844)
	a = m.M
	b = m.StepsLeft
	F = 1
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(F)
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
func Fn24732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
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
	Fn24728(m, l0, l4)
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
	Fn22549(m, 28, 14844)
	a = m.M
	b = m.StepsLeft
	E = 1
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(E)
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
func Fn24907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25697720
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25677816
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57597192
	m.StepsLeft = b - 1
	l = Fn23368(m, l0+112, l2)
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
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 14264
	if l1 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	g = Fn21882(m, 64)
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
	Fn23378(m, l, g, l2)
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
	x = Fn23020(m, h)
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
	Fn23378(m, l, x, l2)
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
	D = 57596978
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 57596978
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 25677816
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 57596978
	af = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	m.StepsLeft = b - 1
	Fn23060(m, g, c+8)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, A, i, f, j, r, k, B, s, c, g, t, u, l, n, v int32
	var o, C, w, d, x, D, y, e, E, F, G, H, I, z, p, J int32
	var q int32
	h = 0
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < A {
		q = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	if f == 0 {
		y = -1
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	r = 2
	k = base.I32_div_s(f, r)
	B = *(*int32)(unsafe.Add(a, uint32(j+k<<(uint(r)%32))))
	s = *(*int32)(unsafe.Add(a, uint32(i+B<<3)+4))
	if l1 == s {
		d = k
		goto b
	}
	c = k
	g = h
	t = f
	u = s
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) < uint32(u) {
		goto f
	}
	if c == g {
		goto g
	}
	l = c
	n = t
h:
	v = 2
	o = base.I32_div_s(l+n, v)
	C = *(*int32)(unsafe.Add(a, uint32(j+o<<(uint(v)%32))))
	w = *(*int32)(unsafe.Add(a, uint32(i+C<<3)+4))
	if l1 != w {
		c = o
		g = l
		t = n
		u = w
		goto e
	}
	d = o
b:
	x = 0
	if d < x {
		y = d
		goto c
	}
	if f <= d {
		q = x
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j+d<<2)))
	m.StepsLeft = b
	return D
a:
	m.StepsLeft = b
	return q
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if -1 <= e {
		goto i
	}
j:
	m.StepsLeft = b - 1
	F = Fn25009(m, l0+472, e+1, l2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if F == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	z = H
	p = I
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = p + 1
	*(*int64)(unsafe.Add(a, uint32(z+p<<3))) = base.I64_extend_i32_u(l1) << 32
k:
	m.StepsLeft = b - 1
	Fn23399(m, l0+452, e, y^-1, l2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	q = e
	goto a
g:
	d = -2 - c
	goto b
f:
	if c == g {
		d = c ^ -1
		goto b
	}
	l = g
	n = c
	goto h
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if e < E {
		z = i
		p = e
		goto l
	}
	goto j
d:
	m.StepsLeft = b
	return 0
}
func Fn25142(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25159(m *base.Module, l0 int32) int32 {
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
	d = Fn21882(m, 696)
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
	c = Fn23612(m, d, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 57602560
	h = 340
	m.StepsLeft = b - 1
	s = Fn23015(m, c+h, l0+h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 404
	m.StepsLeft = b - 1
	u = Fn23015(m, c+i, l0+i)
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
	x = Fn21989(m, c+j, l0+j)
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
	o = Fn21882(m, n*12)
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
	f = Fn21882(m, 68)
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
	I = Fn23015(m, f+l, H+l)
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
func Fn25319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(c))) = 25677816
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
	f = Fn26044(m, k, 57585224, 57562016, 0)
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
	D = Fn23736(m, f, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	l = D
i:
	m.StepsLeft = a - 1
	F = Fn23027(m, c, l)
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
	e = Fn25326(m, c, l0+336, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	p = Fn25326(m, c, l1, l2)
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
	t = Fn25326(m, c, l1, l2-s)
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
	K = Fn23021(m, c)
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
	B = Fn23738(m, f, c)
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
func Fn25338(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn21989(m, c+16, l0+528)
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
	i = 8565579
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	m.StepsLeft = b - 1
	v = Fn26286(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	d = c + 224
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn26286(m, f)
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
	Fn22011(m, e, c+8, c, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn25264(m, e, j)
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
	Fn23625(m, l0, l1)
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
	T = Fn21984(m, e)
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
	F = Fn25272(m, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23074(m, F)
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
func Fn25389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25677816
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
	ac = Fn23153(m, l0, d, c+12, l2)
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
	Fn23014(m, c+16, 1, c+8, af)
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
	aq = Fn23021(m, c+16)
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
	an = Fn23270(m, x+L)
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
func Fn25463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn21882(m, 12)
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
	Fn23378(m, I, d, l3)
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
	p = Fn21882(m, 24)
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
	k = Fn23371(m, p, 14303, 0, l3)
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
func Fn25536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn26030(m, l1)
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
	k = Fn21882(m, 24)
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
	e = Fn23371(m, k, 0, 14334, l2)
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
	c = Fn21882(m, 124)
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
	Fn25523(m, c)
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
	d = Fn21882(m, 124)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 25697720
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 68
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25677816
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = 57608992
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
	B = Fn23386(m, e, l)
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
	Fn23377(m, e, l, l2)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 25697720
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25677816
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = e
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 57608992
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
func Fn26063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	y = Fn26064(m, e, l1, b+280, b+80, b+240)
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
	E = Fn26064(m, l0, l1, b+280, b+80, b+240)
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
func Fn26206(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var p, a, g, h, i, j, d int32
	var k, l, q, r, n, o, s, t, e, f, u, v int64
	p = m.G0
	a = p - 80
	m.G0 = a
	if 16384 <= l3 {
		m.StepsLeft = c - 1
		Fn26313(m, a+32, l1, l2, 0, 9222809086901354496)
		b = m.M
		c = m.StepsLeft
		k = *(*int64)(unsafe.Add(b, uint32(a)+40))
		l = *(*int64)(unsafe.Add(b, uint32(a)+32))
		if uint32(l3) < 32767 {
			e = l
			f = k
			d = l3 - 16383
		} else {
			m.StepsLeft = c - 1
			Fn26313(m, a+16, l, k, 0, 9222809086901354496)
			b = m.M
			c = m.StepsLeft
			g = 49149
			if uint32(g) <= uint32(l3) {
				h = g
			} else {
				h = l3
			}
			q = *(*int64)(unsafe.Add(b, uint32(a)+24))
			r = *(*int64)(unsafe.Add(b, uint32(a)+16))
			e = r
			f = q
			d = h - 32766
		}
	} else {
		if -16383 < l3 {
			e = l1
			f = l2
			d = l3
		} else {
			m.StepsLeft = c - 1
			Fn26313(m, a - -64, l1, l2, 0, 32088147345014784)
			b = m.M
			c = m.StepsLeft
			n = *(*int64)(unsafe.Add(b, uint32(a)+72))
			o = *(*int64)(unsafe.Add(b, uint32(a)+64))
			if 4294934644 < uint32(l3) {
				e = o
				f = n
				d = l3 + 16269
			} else {
				m.StepsLeft = c - 1
				Fn26313(m, a+48, o, n, 0, 32088147345014784)
				b = m.M
				c = m.StepsLeft
				i = -48920
				if uint32(l3) <= uint32(i) {
					j = i
				} else {
					j = l3
				}
				s = *(*int64)(unsafe.Add(b, uint32(a)+56))
				t = *(*int64)(unsafe.Add(b, uint32(a)+48))
				e = t
				f = s
				d = j + 32538
			}
		}
	}
	m.StepsLeft = c - 1
	Fn26313(m, a, e, f, 0, base.I64_extend_i32_u(d+16383)<<48)
	b = m.M
	c = m.StepsLeft
	u = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = v
	m.G0 = a + 80
	m.StepsLeft = c
	return
}
func Fn26218(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = 8828137
	d = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	if Y == d&255 {
		goto e
	}
	Z = 8828138
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[191])))
	if aa == d&255 {
		f = Z
		g = 3
		goto a
	}
	ab = 8828139
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[192])))
	if ac == d&255 {
		f = ab
		g = 2
		goto a
	}
	t = 1
	u = 8828140
	v = d & 255
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[193])))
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
	c = Fn26299(m, 1144)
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
	I = Fn26278(m, l1, H)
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
	L = Fn26278(m, l1, K)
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
	T = Fn26091(m, l0, h+8)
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
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 17053
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 17054
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 17055
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 17056
	r = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = r
	if r != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[194])) = c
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
	*(*int32)(unsafe.Add(a, _consts[74])) = 28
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
	ai = Fn26072(m, l0, 2, e+16)
	a = m.M
	b = m.StepsLeft
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	O = aj
	goto t
u:
	P = 0
	m.StepsLeft = b - 1
	Q = Fn26072(m, l0, 3, P)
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
	ak = Fn26072(m, l0, 4, e)
	a = m.M
	b = m.StepsLeft
	goto D
b:
	*(*int32)(unsafe.Add(a, _consts[74])) = q
	V = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = c
	goto y
}
func Fn26270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn26526(m, l0, l1, l2, 2147483648)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn26348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, c, n, d, J, e, K, L, o, N, p, q, r, s int32
	var O, f, t, g, P, h, Q, R, u, S, v, w, x, y, z, i int32
	var A, j, T, k, U, V, B, W, C, D, E, F, l, X int32
	_, _, _ = K, Q, U
	G = l2
	H = l3
	if uint32(l1) <= 15 {
		goto c
	}
	if uint32(l1) <= 65535 {
		goto d
	}
	z = 16711935
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = A + 5
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(T) {
		C = j
		D = i
		E = A
		goto f
	}
	k = j
g:
	m.StepsLeft = b - 1
	U = Fn11965(m, l0, k, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = k
	D = B
	E = W
f:
	F = D + E
	*(*int32)(unsafe.Add(a, uint32(F)+17)) = base.I32_rotr(l1, int32(24))&z | base.I32_rotr(l1&z, int32(8))
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(G)
	l = C
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = l
	m.StepsLeft = b
	return
c:
	I = l1 | l4
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = n + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(J) {
		p = d
		q = c
		r = n
		goto i
	}
	e = d
j:
	m.StepsLeft = b - 1
	K = Fn11965(m, l0, e, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = e
	q = o
	r = N
i:
	*(*uint8)(unsafe.Add(a, uint32(q+r)+16)) = uint8(I)
	l = p
	goto b
h:
	e = 1
	goto j
a:
	m.StepsLeft = b
	return
d:
	s = 8
	O = l1<<(uint(s)%32) | int32(uint32(l1)>>(uint(s)%32))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = t + 3
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(P) {
		v = g
		w = f
		x = t
		goto l
	}
	h = g
m:
	m.StepsLeft = b - 1
	Q = Fn11965(m, l0, h, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = h
	w = u
	x = S
l:
	y = w + x
	*(*uint16)(unsafe.Add(a, uint32(y)+17)) = uint16(O)
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(H)
	l = v
	goto b
k:
	h = 3
	goto m
e:
	k = 5
	goto g
}
func Fn26386(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, Q, y, s, R, S, z, A, T, t, u, v, e, B, C int32
	var c, U, f, V, D, E, w, x, F, G, W, X, H, g, I, h int32
	var J, Y, K, L, N, O, Z, i, j, k, l, n, aa, o, p, q int32
	var ab, ac, ad, ae, P, af, ag, ah int32
	_ = ac
	d = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(r) {
		goto h
	}
	if r == 0 {
		goto i
	}
	s = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if R == 6 {
		goto j
	}
	z = 1
	m.StepsLeft = a - 1
	A = Fn9631(m, s, z)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if A != 0 {
		t = A
		goto f
	}
	i = 0
	j = 4
	k = s
	l = z
	n = 9
c:
	m.StepsLeft = a - 1
	Fn9614(m, n, l, i, j, k)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	m.StepsLeft = a
	return
b:
	ab = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	ac = Fn9660(m, l1, ab)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l1)))
	P = 0
	m.StepsLeft = a - 1
	af = Fn1857(m, ae-8, p, q, P, o, P)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn12036(m, l1)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto g
d:
	o = e
	p = u
	q = v
	goto b
h:
	m.StepsLeft = a - 1
	Fn9613(m, 0, 2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		y = 0
		i = y
		j = y
		k = d
		l = d
		n = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
i:
	o = 0
	p = d
	q = d
	goto b
f:
	u = t + 16
	v = *(*int32)(unsafe.Add(b, uint32(t)+12))
	if r != 2 {
		goto k
	}
	e = l0 - -64
	B = 0
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C == 8 {
		goto l
	}
	K = C
m:
	if K&255 == 1 {
		o = B
		p = u
		q = v
		goto b
	}
	L = 0
	N = 2
	O = *(*int32)(unsafe.Add(b, _consts[195]))
	if O == L {
		goto n
	}
	Z = *(*int32)(unsafe.Add(b, uint32(O)+4))
	i = Z + 16
	j = B
	k = e
	l = N
	n = 4
	goto c
j:
	S = *(*int32)(unsafe.Add(b, uint32(s)))
	t = S
	goto f
k:
	o = 0
	p = u
	q = v
	goto b
l:
	c = *(*int32)(unsafe.Add(b, _consts[195]))
	if c == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(U)+16))
	if f == c {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if V&1 != 0 {
		goto o
	}
	H = f
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(H)+8))
	I = base.B2i32(g == c)
	if g == c {
		h = I
		goto e
	}
	if g != 0 {
		H = g
		goto p
	}
	h = I
e:
	J = h
q:
	if J != 0 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	K = Y
	goto m
o:
	D = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if D == 0 {
		goto r
	}
	E = D + 1
	w = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = E - 1
	F = 0
	G = base.B2i32(x != F)
	if x == F {
		h = G
		goto e
	}
	W = *(*int32)(unsafe.Add(b, uint32(f)+288))
	X = *(*int32)(unsafe.Add(b, uint32(W+w)))
	if X != c {
		E = x
		w = w + 4
		goto s
	}
	h = G
	goto e
r:
	J = 0
	goto q
n:
	i = L
	j = 19
	k = e
	l = N
	n = 9
	goto c
}
func Fn26630(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn9614(m, h, g, 0, j, i)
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
	Fn9405(m)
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
	Q = Fn9437(m, f, l2, 2, c+8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = Q
n:
	m.StepsLeft = b - 1
	Fn9408(m, f)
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
	Fn9613(m, l, l)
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
	I = Fn9638(m, e, c+12, u)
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
	C = *(*int32)(unsafe.Add(a, _consts[75]))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[76]))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == F {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9620(m, 1, 8748734, 0)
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
	O = Fn9437(m, f, l2, v, v)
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
