package p23

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p17"
	"unsafe"
)

func Fn176(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, Y, C, Z, i, aa, p, ab, D, j, e, ac, E, F, q int32
	var r, G, H, ad, ae, I, k, J, l, K, af, n, ag, L, ah, s int32
	var ai, aj, d, t, ak, f, al, am, u, an, v, w, ao, N, x, y int32
	var z, O, P, Q, A, R, B, ap, aq, g, ar, as, S, at, au, av int32
	var aw, o, T, ax, ay, az, h, U, aA, V, aB, W, aC, aD, aE, aF int32
	X = m.G0
	c = X - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != 1 {
		goto i
	}
	p = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab != 8 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	j = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != e {
		goto j
	}
	n = D
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if L&65280 == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
a:
	m.G0 = c + 128
	m.StepsLeft = b
	return
i:
	C = 1
	m.StepsLeft = b - 1
	Fn660(m, C, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	i = 0
	m.StepsLeft = b - 1
	Fn661(m, 1, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	s = 0
	m.StepsLeft = b - 1
	ai = Fn753(m, p, s, s, s, c+108, c+12)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+108))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&262144 == 0 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if f == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if al != am {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(an)+100))
	if u != v {
		goto m
	}
n:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b - 1
	Fn4323(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
j:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ac&1 != 0 {
		goto o
	}
	I = j
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(k == e)
	if k == e {
		l = J
		goto e
	}
	if k != 0 {
		I = k
		goto p
	}
	l = J
e:
	K = l
q:
	if K == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	n = af
	goto k
o:
	E = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if E == 0 {
		goto r
	}
	F = E + 1
	q = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = F - 1
	G = 0
	H = base.B2i32(r != G)
	if r == G {
		l = H
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+288))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+q)))
	if ae != e {
		F = r
		q = q + 4
		goto s
	}
	l = H
	goto e
r:
	K = 0
	goto q
c:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4373(m, 8489611, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
g:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	Fn178(m, l1, o, T, ax, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if o != c+16 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if U&64 != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aA - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	if U&128 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
l:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = d
	T = ak
	goto g
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		goto c
	}
	if t&16 != 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+216))
	if as == 0 {
		goto c
	}
w:
	S = c + 16
	base.MemoryFill(m, S, int32(0), int32(92))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 72
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t & 2064
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = av
	m.StepsLeft = b - 1
	Fn4323(m, d)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	o = S
	T = g
	goto g
m:
	w = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != ao {
		goto d
	}
	N = 16
	x = 0
	if w == x {
		B = x
		goto h
	}
	y = u + N
	z = v + N
	O = w
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if P == Q {
		goto y
	}
	B = P - Q
h:
	if B != 0 {
		goto d
	}
	goto n
y:
	A = 1
	R = O - A
	if R != 0 {
		y = y + A
		z = z + A
		O = R
		goto x
	}
	B = x
	goto h
v:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if ar != 0 {
		goto w
	}
	goto c
u:
	m.StepsLeft = b - 1
	Fn6405(m, h)
	a = m.M
	b = m.StepsLeft
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	m.StepsLeft = b - 1
	Fn4373(m, 8431758, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4827(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, v, k, T, w, g, x, y, z, U, A, B, h, V, f int32
	var W, C, l, X, D, Y, n, Z, aa, E, o, ab, F, ac, G, ad int32
	var i, H, ae, af, ag, I, j, ah, p, ai, J, q, aj, K, L, ak int32
	var N, r, e, O, al, am, an, P, ao, ap, aq, s, ar, as, t, Q int32
	var R, at, au, d int32
	var u, av, aw, ax, ay, az, aA, aB, aC int64
	S = m.G0
	c = S - 80
	m.G0 = c
	v = 2
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	w = T & 262143
	if base.B2i32(k&16384 == 0)&base.B2i32(w == 1022) != 0 {
		d = v
		goto a
	}
	g = k & (w ^ -1) & 262143
	if g != 0 {
		goto k
	}
	p = k
l:
	if p&524288 != 0 {
		goto m
	}
	if p&4194304 != 0 {
		goto n
	}
	N = l1
	r = l1 + 8
o:
	e = N
	O = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	if al&8 != 0 {
		goto p
	}
	az = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = az
	P = c + 32
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(P)+7)))
	if ao&1 != 0 {
		goto q
	}
	s = 0
r:
	if s == 0 {
		goto s
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA
	m.StepsLeft = b - 1
	ar = Fn349(m, l0, s, l2, c+24)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	t = ar
t:
	switch t + 1 {
	case 0:
		goto u
	case 1:
		d = t
		goto a
	default:
	}
s:
	Q = e + 8
	if uint32(Q) < uint32(r) {
		e = Q
		goto f
	}
	if O != 0 {
		goto c
	}
v:
	d = 2
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
w:
	d = 0
	goto a
k:
	if g&32768 == 0 {
		j = g
		goto g
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = u
	x = base.I32_wrap_i64(int64(uint64(u) >> 32))
	if x&256 != 0 {
		goto h
	}
	if x&4194304 != 0 {
		goto x
	}
	A = c + 72
	B = c + 80
y:
	h = A
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	if V&1 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(W)+264))
	l = *(*int32)(unsafe.Add(a, uint32(C)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l != X {
		goto d
	}
	D = 16
	m.StepsLeft = b - 1
	Y = Fn4594(m, f+D, l, C+D, l)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	if Z&2 != 0 {
		G = n
		goto j
	}
	i = n
e:
	m.StepsLeft = b - 1
	H = Fn345(m, l0, i)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if H == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	af = Fn346(m, l0, H)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		goto h
	}
i:
	I = h + 8
	if uint32(I) < uint32(B) {
		h = I
		goto z
	}
	j = g
g:
	if j == 131072 {
		d = v
		goto a
	}
	if j != 0 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = ah
	goto l
h:
	j = g & 229375
	goto g
x:
	y = base.I32_wrap_i64(u)
	z = y + 4
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	A = z
	B = z + U<<3
	goto y
j:
	ad = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = ad
	goto e
d:
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(aa)+260))
	o = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != ab {
		i = f
		goto e
	}
	F = 16
	m.StepsLeft = b - 1
	ac = Fn4594(m, f+F, o, E+F, o)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		i = f
		goto e
	}
	G = l2
	goto j
b:
	m.StepsLeft = b
	return 0
c:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	m.StepsLeft = b - 1
	Fn350(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
	m.StepsLeft = b - 1
	Fn350(m, l2, c+8)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	d = -1
	goto a
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aw
	J = int32(uint32(ai)>>18) & 2
	m.StepsLeft = b - 1
	q = Fn347(m, l0, c - -64, l2, c+56)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if J^q == 2 {
		d = q
		goto a
	}
	if q == -1 {
		goto c
	}
	if J != 0 {
		goto v
	}
	d = 0
	goto a
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = K + 4
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	N = L
	r = L + ak<<3
	goto o
u:
	R = e + 8
	if uint32(R) < uint32(r) {
		e = R
		O = 1
		goto f
	}
	goto c
p:
	ax = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ay
	m.StepsLeft = b - 1
	am = Fn347(m, l0, c+48, l2, c+40)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	t = am
	goto t
q:
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	aq = Fn344(m, l0, ap)
	a = m.M
	b = m.StepsLeft
	s = aq
	goto r
}
func Fn461(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, X, j, B, Y, q, Z, aa, C, D, ab, r, s, ac, ad, E int32
	var F, ae, f, G, af, H, I, J, ag, K, k, g, ah, h, ai, L int32
	var i, t, aj, l, c, ak, N, O, P, n, Q, al, am, an, d, ao int32
	var R, S, o, T, ap, aq, ar, u, as, at, e, au, av, aw, ax, ay int32
	var az, U, aA, v, aB, aC, aD, p, aE, aF, V, W, w, x, y, z int32
	var aG int32
	A = 0
	X = m.G0
	j = X - 16
	m.G0 = j
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B&-2 != 2 {
		goto h
	}
	q = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto i
	}
	C = 1
	m.StepsLeft = b - 1
	D = Fn678(m, q, C)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if D == 0 {
		V = q
		W = C
		goto e
	}
	r = D
j:
	s = l0 - -64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac == 6 {
		goto k
	}
	E = 2
	m.StepsLeft = b - 1
	F = Fn678(m, s, E)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if F == 0 {
		V = s
		W = E
		goto e
	}
	f = F
l:
	G = 0
	if B == 2 {
		k = G
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch af - 2 {
	case 0:
		goto m
	case 1:
		k = G
		goto b
	default:
	}
	H = 3
	I = l0 + 80
	m.StepsLeft = b - 1
	J = Fn682(m, I, H)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if J != 2 {
		goto n
	}
	w = I
	x = 2
	y = H
	z = 9
f:
	m.StepsLeft = b - 1
	Fn661(m, z, y, 0, x, w)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
c:
	m.G0 = j + 16
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		w = A
		x = 0
		y = A
		z = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	w = V
	x = 4
	y = W
	z = 9
	goto f
i:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	r = aa
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	f = ad
	goto l
b:
	m.StepsLeft = b - 1
	g = Fn3111(m, r, 0, k)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if g != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8497312, j)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
n:
	if J != 0 {
		goto p
	}
	K = 128
q:
	k = K
	goto b
m:
	k = 128
	goto b
p:
	K = 0
	goto q
o:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = m.G0
	L = 16
	i = ai - L
	m.G0 = i
	t = f + L
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aj == 92 {
		goto r
	}
	m.StepsLeft = b - 1
	d = Fn4873(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	R = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	S = d + 16
	o = R
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = t + o
	if uint32(T) < uint32(t+h) {
		goto t
	}
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(S+h))) = uint8(ar)
	u = d
u:
	m.StepsLeft = b - 1
	Fn4635(m, u, 8428585)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	e = m.T0[at].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 14
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aw = Fn4436(m, av, e, i)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ay&64 != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	U = az - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	if aw == 0 {
		goto v
	}
	v = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aB != 2 {
		p = v
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if aC&1 == 0 {
		p = v
		goto d
	}
	m.StepsLeft = b - 1
	Fn147(m, g, e)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	p = v
d:
	m.G0 = i + 16
	if p == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn674(m, 2, f, g)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
r:
	l = h - 1
	m.StepsLeft = b - 1
	c = Fn4873(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	O = c + 16
	P = f + 17
	n = N
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P + n
	if !(uint32(Q) < uint32(P+l)) {
		an = 0
		*(*uint8)(unsafe.Add(a, uint32(O+l))) = uint8(an)
		u = c
		goto u
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(O+n))) = uint8(am)
	n = n + 1
	goto x
t:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(S+o))) = uint8(aq)
	o = o + 1
	goto s
v:
	p = -1
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn598(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, x, d, ah, e, ai, aj, y, ak, z, A, B, C, al, am, f int32
	var D, g, an, h, ao, ap, E, aq, F, G, H, I, ar, i, J, j int32
	var as, k, at, au, K, av, L, N, O, l, aw, n, P, o, ax, p int32
	var ay, az, Q, aA, R, S, T, U, q, V, r, aB, s, aC, aD, W int32
	var aE, X, Y, Z, aa, t, ab, u, aF, v, aG, aH, ac, aI, ad, ae int32
	var af, ag, aJ, w, aK int32
	var aL, aM, aN, aO, aP, aQ int64
	_, _, _, _, _, _ = ai, ao, at, ay, aC, aG
	if l1&1 != 0 {
		goto e
	}
	if l1&2 != 0 {
		goto f
	}
	if l1&4 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = J + 8
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(as) {
		L = j
		N = i
		O = J
		goto i
	}
	k = j
j:
	m.StepsLeft = b - 1
	at = Fn4905(m, l0, k, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = k
	N = K
	O = av
i:
	*(*int64)(unsafe.Add(a, uint32(N+O)+16)) = 2334399943808742000
	l = L
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = l
g:
	if uint32(l2-1) < 2 {
		goto c
	}
	if l1&4096 != 0 {
		goto k
	}
	if l1&2048 != 0 {
		goto l
	}
	if l1&1024 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = ab + 12
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(aF) {
		ad = u
		ae = t
		af = ab
		goto n
	}
	v = u
o:
	m.StepsLeft = b - 1
	aG = Fn4905(m, l0, v, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = v
	ae = ac
	af = aI
n:
	ag = ae + af
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = aJ
	aQ = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = aQ
	w = ad
d:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = w
c:
	m.StepsLeft = b
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = x + 7
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(ah) {
		z = d
		A = c
		B = x
		goto q
	}
	e = d
r:
	m.StepsLeft = b - 1
	ai = Fn4905(m, l0, e, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = e
	A = y
	B = ak
q:
	C = A + B
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(C)+19)) = al
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = am
	l = z
	goto b
p:
	e = 7
	goto r
a:
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = D + 10
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(an) {
		F = g
		G = f
		H = D
		goto t
	}
	h = g
u:
	m.StepsLeft = b - 1
	ao = Fn4905(m, l0, h, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = h
	G = E
	H = aq
t:
	I = G + H
	ar = int32(*(*uint16)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(I)+24)) = uint16(ar)
	aL = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = aL
	l = F
	goto b
s:
	h = 10
	goto u
h:
	k = 8
	goto j
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = P + 13
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(ax) {
		R = o
		S = n
		T = P
		goto w
	}
	p = o
x:
	m.StepsLeft = b - 1
	ay = Fn4905(m, l0, p, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = p
	S = Q
	T = aA
w:
	U = S + T
	aM = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(U)+21)) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = aN
	w = R
	goto d
v:
	p = 13
	goto x
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = V + 15
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(aB) {
		X = r
		Y = q
		Z = V
		goto z
	}
	s = r
A:
	m.StepsLeft = b - 1
	aC = Fn4905(m, l0, s, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = s
	Y = W
	Z = aE
z:
	aa = Y + Z
	aO = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(aa)+23)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = aP
	w = X
	goto d
y:
	s = 15
	goto A
m:
	v = 12
	goto o
}
func Fn620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, aj, f, H, I, v, ak, al, g, J, K, L, w, N, h, o int32
	var d, am, an, p, c, e, O, P, ao, q, ap, r, aq, Q, s, ar int32
	var x, i, R, S, T, U, y, V, W, X, z, Y, Z, as, l, aa int32
	var ab, j, A, ac, ad, at, au, av, aw, ae, ax, af, ag, ay, k, t int32
	var u, B, ah, az, C, aA, aB, aC, aD, ai, D, E, F, n int32
	G = 0
	aj = m.G0
	f = aj - 32
	m.G0 = f
	H = 8436603
	I = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if I == -2 {
		c = H
		e = G
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = I
	v = 1
	ak = *(*int32)(unsafe.Add(b, uint32(l2)))
	al = int32(*(*int16)(unsafe.Add(b, uint32(ak))))
	g = int32(*(*int16)(unsafe.Add(b, uint32(al<<(uint(v)%32))+uint32(_consts[16]))))
	if g == -953 {
		goto f
	}
	J = 185
	K = 11086 - g
	if J <= K {
		goto i
	}
	L = K
j:
	w = 0
	if w < g {
		goto k
	}
	N = w
l:
	h = (w - g) & (g >> 31)
	o = N << 1
	d = G
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h < L {
		goto n
	}
	switch d + 2 {
	case 0:
		n = d
		goto b
	default:
	case 2:
		goto f
	}
	switch d + 3 {
	case 0:
		n = -2
		goto b
	default:
		c = H
		e = d + 1
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	}
a:
	O = 0
	if O < e {
		goto s
	}
	P = O
t:
	if c&3 == 0 {
		i = c
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ao == 0 {
		goto u
	}
	q = c + 1
	if q&3 == 0 {
		i = q
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ap == 0 {
		l = q
		goto d
	}
	r = c + 2
	if r&3 == 0 {
		i = r
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aq == 0 {
		l = r
		goto d
	}
	Q = 3
	s = c + Q
	if s&Q == 0 {
		i = s
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if ar == 0 {
		l = s
		goto d
	}
	x = c + 4
	if x&3 != 0 {
		l = x
		goto d
	}
	i = x
c:
	R = i - 5
	S = i - 4
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = 4
	U = R + T
	y = S + T
	V = *(*int32)(unsafe.Add(b, uint32(y)))
	W = -2139062144
	if (16843008-V|V)&W == W {
		R = U
		S = y
		goto v
	}
	X = U
	z = y
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = 1
	Z = X + Y
	as = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if as != 0 {
		X = Z
		z = z + Y
		goto w
	}
	l = Z
d:
	aa = l - c
x:
	ab = 1
	j = aa - e<<(uint(ab)%32) + ab
	A = f
	ac = P + 1
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = ac - 1
	if ad == 0 {
		goto z
	}
	at = *(*int32)(unsafe.Add(b, uint32(A)))
	au = *(*int32)(unsafe.Add(b, uint32(at<<2)+uint32(_consts[17])))
	m.StepsLeft = a - 1
	av = Fn622(m, 0, au)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	ae = av + j
	if base.B2i32(ae < j) == 0 {
		j = ae
		A = A + 4
		ac = ad
		goto y
	}
	n = -2
b:
	m.G0 = f + 32
	m.StepsLeft = a
	return n
f:
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = -2
	c = 8431171
	e = v
	goto a
i:
	L = J
	goto j
k:
	N = g
	goto l
n:
	if h == 1 {
		p = d
		goto e
	}
	am = int32(*(*int16)(unsafe.Add(b, uint32(o)+uint32(_consts[18]))))
	if h != am {
		p = d
		goto e
	}
	an = int32(*(*uint16)(unsafe.Add(b, uint32(o)+uint32(_consts[19]))))
	if an == 64929 {
		p = d
		goto e
	}
	if d == 4 {
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(f|4+d<<2))) = h
	p = d + 1
e:
	h = h + 1
	o = o + 2
	d = p
	goto m
A:
	c = 8431171
	e = v
	goto a
r:
	c = 8430163
	e = 5
	goto a
q:
	c = 8430223
	e = 4
	goto a
p:
	c = 8430277
	e = 3
	goto a
o:
	c = 8430915
	e = 2
	goto a
s:
	P = e
	goto t
u:
	aa = 0
	goto x
z:
	ax = *(*int32)(unsafe.Add(b, uint32(l0)))
	if ax < j {
		goto B
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = 0
	t = ay
	u = c
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(B)
	if B != 37 {
		goto D
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(u)+1)))
	if base.B2i32(az != 115)|base.B2i32(e <= k) == 0 {
		goto E
	}
	ai = 1
	D = k
	E = ai
	F = ai
h:
	k = D
	t = t + F
	u = E + u
	goto C
g:
	m.StepsLeft = a
	return 0
B:
	af = j << 1
	if af < j {
		goto F
	}
	ag = af
G:
	*(*int32)(unsafe.Add(b, uint32(l0))) = ag
	n = -1
	goto b
F:
	ag = 2147483647
	goto G
D:
	ah = 1
	if B != 0 {
		D = k
		E = ah
		F = ah
		goto h
	}
	n = 0
	goto b
E:
	C = 2
	aA = *(*int32)(unsafe.Add(b, uint32(f+k<<(uint(C)%32))))
	aB = *(*int32)(unsafe.Add(b, uint32(aA<<(uint(C)%32))+uint32(_consts[17])))
	m.StepsLeft = a - 1
	aC = Fn622(m, t, aB)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto g
	}
	D = k + 1
	E = C
	F = aC
	goto h
}
func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, al, r, am, d, s, j, F, G, H, an, ao, k, ap, aq, t int32
	var I, ar, as, J, at, au, K, e, L, l, N, O, P, Q, c, av int32
	var R, S, n, T, aw, ax, U, h, o, f, V, ay, W, X, Y, g int32
	var az, aA, i, p, Z, aB, aC, aa, ab, u, ac, v, w, x, q, ad int32
	var y, z, A, B, ae, aD, af, ag, ah, aE, C, D, ai, aF, aj int32
	var ak, aG, aH, aI float32
	E = 0
	al = m.G0
	r = al - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = am
	s = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	F = j - 9
	G = 0
	if base.B2i32(31 < uint32(F))|base.B2i32(int32(1)<<(uint(F)%32)&-2139095039 == G) == G {
		goto l
	}
	if j == 71 {
		goto m
	}
	t = d
	I = j
n:
	switch I - 43 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+212)) = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = e + K
	l = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = 255
	if base.B2i32(uint32((l-48)&N) < 10)|base.B2i32(uint32((l&223-65)&N) < 26) != 0 {
		goto d
	}
	O = l - 43
	if int32(1)<<(uint(O)%32)&21 != 0 {
		goto r
	}
	P = 0
s:
	if base.B2i32(l == 95)|P != 0 {
		goto d
	}
	Q = 1
	m.StepsLeft = b - 1
	c = Fn4880(m, Q, e+Q)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if e != 0 {
		goto t
	}
u:
	if e <= 5 {
		goto v
	}
	R = 0
	A = R
	B = R
e:
	m.StepsLeft = b - 1
	ae = Fn1095(m, c, l4, r+12)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if ae != 0 {
		goto w
	}
	af = A
x:
	ag = base.B2i32(af == 0)
	ah = B
y:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	C = ah
f:
	D = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aF != 41 {
		goto g
	}
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai + aj
	D = D - aj
	goto z
l:
	H = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	d = H
	s = s + base.B2i32(j == 40)
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = J
	*(*int64)(unsafe.Add(a, uint32(l2)+212)) = 4294967297
	m.StepsLeft = b - 1
	at = Fn1014(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	C = J - at
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+212)) = 4294967297
	m.StepsLeft = b - 1
	ar = Fn1014(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = ar
	goto f
m:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if an != 77 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if ao != 84 {
		goto c
	}
	k = d + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch ap - 43 {
	case 0, 2:
	default:
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	t = k
	I = aq
	goto n
a:
	m.StepsLeft = b
	return 0
v:
	n = 0
	T = 9046160
	m.StepsLeft = b - 1
	aw = Fn969(m, 8517304, c)
	a = m.M
	b = m.StepsLeft
	if aw == n {
		i = T
		goto b
	}
	m.StepsLeft = b - 1
	ax = Fn969(m, 8406568, c)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		i = T
		goto b
	}
	ak = base.F32_convert_i32_s(int32(-1))
	U = 0
	h = U
	o = U
	f = 9026080
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if V != 0 {
		goto B
	}
	if h != 0 {
		i = o
		goto b
	}
	g = 9046176
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az == 0 {
		goto D
	}
	aH = *(*float32)(unsafe.Add(a, uint32(g+8)))
	if base.F32_eq(ak, aH) != 0 {
		goto E
	}
F:
	g = g + 16
	goto C
d:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + S
	e = e + S
	goto q
r:
	P = base.B2i32(uint32(O) <= 4)
	goto s
t:
	base.MemoryCopy(m, c, K, e)
	goto u
h:
	if p == 0 {
		A = n
		B = n
		goto e
	}
	aI = *(*float32)(unsafe.Add(a, uint32(p)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = 2
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = aB
	m.StepsLeft = b - 1
	Fn962(m, l2, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aa = base.I32_trunc_sat_f32_s(aI) + Z*-3600
	ab = 0
	u = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(u == ab)|base.B2i32(u != ac) != 0 {
		y = u
		z = ac
		goto i
	}
	v = 8541747
	w = c + 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if q == 0 {
		y = q
		z = x
		goto i
	}
	ad = 1
	if q == x {
		v = v + ad
		w = w + ad
		goto G
	}
	y = q
	z = x
i:
	if y-z != 0 {
		ag = ab
		ah = aa
		goto y
	}
	A = 1
	B = aa
	goto e
j:
	p = f
	goto h
b:
	p = i
	goto h
B:
	m.StepsLeft = b - 1
	ay = Fn969(m, c, V)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto H
	}
	X = h
	Y = o
I:
	h = X
	o = Y
	f = f + 16
	goto A
H:
	if 1&base.B2i32(h == 0) != 0 {
		goto j
	}
	aG = *(*float32)(unsafe.Add(a, uint32(f+8)))
	if base.F32_eq(aG, ak) != 0 {
		goto j
	}
	if h != 0 {
		goto J
	}
	W = f
K:
	X = 1
	Y = W
	goto I
J:
	W = o
	goto K
D:
	i = 0
	goto b
E:
	aA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aA == n {
		i = g
		goto b
	}
	goto F
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = ae
	af = 1
	goto x
L:
	m.G0 = r + 16
	m.StepsLeft = b
	return C
g:
	goto L
}
func Fn1105(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, I, d, h, J, i, n, K, L, o, p, q, N, O, r, P int32
	var s, t, u, Q, e, v, R, g, S, w, x, T, c, U, V, y int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, z, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var A, aB, aC, aD, aE, B, C, j, D, E, aF int32
	var aG, aH, F, aI, aJ, aK, aL, aM, k, aN, aO, aP, G, aQ, aR, aS int64
	var aT, aU, aV, l, aW, aX, aY, H, aZ, a0 int64
	f = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(h) {
		goto h
	}
	if h != 0 {
		goto i
	}
	v = f
j:
	R = m.G0
	g = R - 16
	m.G0 = g
	m.StepsLeft = b - 1
	S = Fn6225(m, g)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto k
	}
	aH = *(*int64)(unsafe.Add(a, uint32(g)))
	F = aH
l:
	m.G0 = g + 16
	*(*uint32)(unsafe.Add(a, uint32(d)+12)) = uint32(F)
	w = v
m:
	m.StepsLeft = b - 1
	x = Fn1084(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn955(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = x
	aI = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	Fn937(m, c, aI)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4409(m, 9)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if w != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4415(m, y)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn721(m, l1, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn721(m, l1, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn721(m, l1, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn721(m, l1, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn721(m, l1, aw-1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn721(m, l1, ay-1900)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(c)))
	aT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	aV = Fn941(m, aS, aT, aU, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn721(m, l1, base.I32_wrap_i64(aV))
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(c)))
	aW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if l&3 == 0 {
		goto o
	}
d:
	A = 9024208
p:
	a0 = int64(*(*int32)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(aW)<<2))))
	m.StepsLeft = b - 1
	Fn721(m, l1, base.I32_wrap_i64(aX+a0-1))
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn721(m, l1, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	Fn956(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn661(m, E, j, 0, j, D)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
h:
	m.StepsLeft = b - 1
	Fn660(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		j = f
		D = f
		E = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	j = B
	D = C
	E = 9
	goto e
i:
	i = l0 + 48
	n = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch K - n {
	case 0:
		o = f
		p = n
		goto g
	default:
	case 3:
		goto r
	}
	q = 1
	m.StepsLeft = b - 1
	N = Fn685(m, i, d+12, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		B = q
		C = i
		goto f
	}
	r = 0
s:
	if h != 2 {
		e = 0
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch P - 2 {
	case 0:
		goto t
	case 1:
		e = 1
		goto b
	default:
	}
	s = 2
	t = l0 - -64
	m.StepsLeft = b - 1
	u = Fn682(m, t, s)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u == 2 {
		B = s
		C = t
		goto f
	}
	e = base.B2i32(u != 0)
b:
	if r == 0 {
		w = e
		goto m
	}
	v = e
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	r = p
	goto s
r:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	o = L
	p = 0
	goto g
t:
	e = 0
	goto b
k:
	m.StepsLeft = b - 1
	aG = Fn6229(m, 0)
	a = m.M
	b = m.StepsLeft
	F = aG
	goto l
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8518676, 6, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8454837, 6, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8432927, 7, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8394774, 7, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8448967, 6, af-1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8443503, 7, ah-1900)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(c)))
	aK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	aM = Fn941(m, aJ, aK, aL, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn710(m, l1, 8394666, 7, base.I32_wrap_i64(aM))
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)))
	aN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if k&3 == 0 {
		goto u
	}
v:
	z = 9024208
w:
	aR = int64(*(*int32)(unsafe.Add(a, uint32(z+base.I32_wrap_i64(aN)<<2))))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8394658, 7, base.I32_wrap_i64(aO+aR-1))
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn710(m, l1, 8401597, 8, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto q
u:
	aP = base.I64_rem_s(k, int64(400))
	G = 0
	aQ = base.I64_rem_s(k, int64(100))
	if base.B2i32(aP == G)|base.B2i32(aQ != G) != 0 {
		z = 9024144
		goto w
	}
	goto v
o:
	aY = base.I64_rem_s(l, int64(400))
	H = 0
	aZ = base.I64_rem_s(l, int64(100))
	if base.B2i32(aY == H)|base.B2i32(aZ != H) != 0 {
		A = 9024144
		goto p
	}
	goto d
	goto d
}
func Fn1146(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, u, v, aa, ab, q, ac, ad, ae, e, af, c, ag, E, ah, ai int32
	var aj, ak, i, F, G, al, w, am, an, H, ao, ap, aq, j, I, J int32
	var ar, x, as, at, K, g, au, k, r, av, l, L, N, aw, y, ax int32
	var ay, O, az, aA, aB, aC, aD, d, aE, aF, aG, aH, P, aI, aJ, n int32
	var Q, R, aK, z, aL, aM, S, T, aN, aO int32
	var s, aP, aQ, U, h, V, W, aR, aS, aT, aU, aV, o, aW, aX, A int64
	var aY, B, X, aZ, a0, a1, Y, C, a2, Z, a3, a4, a5, a6, a7, a8 int64
	var a9, p, ba, bb, bc, bd, f, be, bf, bg, bh, bi, bj, bk, t, bl int64
	var bm int64
	_, _, _, _ = an, at, ay, aM
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = D - 8
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q-8))))
	if ac == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(q-16)))
	af = *(*int32)(unsafe.Add(a, uint32(q-12)))
	if af == 2 {
		goto h
	}
	m.StepsLeft = b - 1
	d = Fn958(m, v)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if aF == 0 {
		goto i
	}
j:
	base.MemoryCopy(m, d+72, e, int32(104))
k:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	m.StepsLeft = b - 1
	Fn953(m, d, P)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = m.G0
	n = aJ - 16
	m.G0 = n
	t = *(*int64)(unsafe.Add(a, uint32(d)+176))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+68))
	R = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+216))
	switch aK - 1 {
	case 0, 1:
		goto l
	case 2:
		goto m
	default:
	}
	m.StepsLeft = b - 1
	Fn935(m, d, t)
	a = m.M
	b = m.StepsLeft
b:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = R
	m.G0 = n + 16
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 0
	T = d
n:
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn956(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	m.StepsLeft = b
	return
f:
	aa = *(*int32)(unsafe.Add(a, uint32(D)+16))
	m.StepsLeft = b - 1
	Fn1116(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
g:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn1116(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	c = Fn958(m, v)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	ah = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if ah == E {
		goto o
	}
p:
	base.MemoryCopy(m, c+72, e, int32(104))
	m.StepsLeft = b - 1
	Fn953(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = m.G0
	i = ak - 16
	m.G0 = i
	s = *(*int64)(unsafe.Add(a, uint32(c)+176))
	F = *(*int32)(unsafe.Add(a, uint32(c)+68))
	G = *(*int32)(unsafe.Add(a, uint32(c)+56))
	al = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch al - 1 {
	case 0, 1:
		goto q
	case 2:
		goto r
	default:
	}
	m.StepsLeft = b - 1
	Fn935(m, c, s)
	a = m.M
	b = m.StepsLeft
c:
	H = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	m.G0 = i + 16
s:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if aB == 3 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 0
	T = c
	goto n
v:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+68))
	base.MemoryFill(m, c+72, int32(0), int32(104))
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	if ao != 0 {
		goto w
	}
	h = 1
x:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = U * h
	V = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = V * h
	W = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = W * h
	if base.B2i32(U|(V|W) == 0) == 0 {
		goto y
	}
z:
	aR = *(*int64)(unsafe.Add(a, uint32(e)+48))
	if aR == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	g = Fn961(m, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = g + 48
	r = g + 40
	A = *(*int64)(unsafe.Add(a, uint32(k)))
	if A < 0 {
		goto B
	}
	C = A
C:
	if 1000000 <= uint64(C) {
		goto D
	}
E:
	a6 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	a7 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	a8 = *(*int64)(unsafe.Add(a, uint32(g)+40))
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+176))
	p = a9 + h*(a7*60+a6*3600+a8)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = p
	av = m.G0
	l = av - 16
	m.G0 = l
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	N = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch aw - 1 {
	case 0, 1:
		goto F
	case 2:
		goto G
	default:
	}
	m.StepsLeft = b - 1
	Fn935(m, c, p)
	a = m.M
	b = m.StepsLeft
d:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = N
	m.G0 = l + 16
	bc = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bd = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bc + bd*h
	m.StepsLeft = b - 1
	Fn951(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn953(m, c, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn960(m, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
H:
	m.StepsLeft = b - 1
	Fn951(m, c)
	a = m.M
	b = m.StepsLeft
	goto s
o:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if ai == 0 {
		goto v
	}
	goto p
r:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = w
	am = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	an = Fn932(m, s, am, i+12, w, w)
	a = m.M
	b = m.StepsLeft
	aP = *(*int64)(unsafe.Add(a, uint32(c)+176))
	aQ = int64(*(*int32)(unsafe.Add(a, uint32(i)+12)))
	m.StepsLeft = b - 1
	Fn935(m, c, aP+aQ)
	a = m.M
	b = m.StepsLeft
	goto c
q:
	m.StepsLeft = b - 1
	Fn935(m, c, base.I64_extend_i32_s(F*3600)+(s+base.I64_extend_i32_s(G)))
	a = m.M
	b = m.StepsLeft
	goto c
w:
	h = -1
	goto x
y:
	m.StepsLeft = b - 1
	Fn953(m, c, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto z
A:
	aS = *(*int64)(unsafe.Add(a, uint32(e)+24))
	aT = *(*int64)(unsafe.Add(a, uint32(e)+32))
	aU = *(*int64)(unsafe.Add(a, uint32(e)+40))
	aV = *(*int64)(unsafe.Add(a, uint32(c)+176))
	o = aV + h*(aT*60+aS*3600+aU)
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = o
	aq = m.G0
	j = aq - 16
	m.G0 = j
	I = *(*int32)(unsafe.Add(a, uint32(c)+68))
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+216))
	switch ar - 1 {
	case 0, 1:
		goto I
	case 2:
		goto J
	default:
	}
	m.StepsLeft = b - 1
	Fn935(m, c, o)
	a = m.M
	b = m.StepsLeft
e:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = J
	m.G0 = j + 16
	goto H
J:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	as = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	at = Fn932(m, o, as, j+12, x, x)
	a = m.M
	b = m.StepsLeft
	aW = *(*int64)(unsafe.Add(a, uint32(c)+176))
	aX = int64(*(*int32)(unsafe.Add(a, uint32(j)+12)))
	m.StepsLeft = b - 1
	Fn935(m, c, aW+aX)
	a = m.M
	b = m.StepsLeft
	goto e
I:
	m.StepsLeft = b - 1
	Fn935(m, c, base.I64_extend_i32_s(I*3600)+(o+base.I64_extend_i32_s(J)))
	a = m.M
	b = m.StepsLeft
	goto e
B:
	aY = *(*int64)(unsafe.Add(a, uint32(r)))
	B = -1
	X = 1000000
	aZ = base.I64_div_u_s(A^B, X)
	*(*int64)(unsafe.Add(a, uint32(r))) = aY + (aZ ^ B)
	a0 = *(*int64)(unsafe.Add(a, uint32(k)))
	a1 = base.I64_rem_s(a0^B, X)
	Y = 999999 - a1
	*(*int64)(unsafe.Add(a, uint32(k))) = Y
	C = Y
	goto C
D:
	a2 = *(*int64)(unsafe.Add(a, uint32(r)))
	Z = 1000000
	a3 = base.I64_div_u_s(C, Z)
	*(*int64)(unsafe.Add(a, uint32(r))) = a2 + a3
	a4 = *(*int64)(unsafe.Add(a, uint32(k)))
	a5 = base.I64_rem_s(a4, Z)
	*(*int64)(unsafe.Add(a, uint32(k))) = a5
	goto E
G:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	ax = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	ay = Fn932(m, p, ax, l+12, y, y)
	a = m.M
	b = m.StepsLeft
	ba = *(*int64)(unsafe.Add(a, uint32(c)+176))
	bb = int64(*(*int32)(unsafe.Add(a, uint32(l)+12)))
	m.StepsLeft = b - 1
	Fn935(m, c, ba+bb)
	a = m.M
	b = m.StepsLeft
	goto d
F:
	m.StepsLeft = b - 1
	Fn935(m, c, base.I64_extend_i32_s(L*3600)+(p+base.I64_extend_i32_s(N)))
	a = m.M
	b = m.StepsLeft
	goto d
t:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn939(m, c, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto u
K:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+68))
	base.MemoryFill(m, d+72, int32(0), int32(104))
	if aH != 0 {
		goto L
	}
	f = 1
M:
	be = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = f * be
	bf = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = bf * f
	bg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = bg * f
	bh = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = bh * f
	bi = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = bi * f
	bj = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = bj * f
	bk = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = bk * f
	goto k
i:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if aG == 0 {
		goto K
	}
	goto j
L:
	f = -1
	goto M
m:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	aL = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = b - 1
	aM = Fn932(m, t, aL, n+12, z, z)
	a = m.M
	b = m.StepsLeft
	bl = *(*int64)(unsafe.Add(a, uint32(d)+176))
	bm = int64(*(*int32)(unsafe.Add(a, uint32(n)+12)))
	m.StepsLeft = b - 1
	Fn935(m, d, bl+bm)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	m.StepsLeft = b - 1
	Fn935(m, d, base.I64_extend_i32_s(Q*3600)+(t+base.I64_extend_i32_s(R)))
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn1406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, aw, g, S, T, ax, ay, k, U, V, W, X, Y, s, d, t int32
	var az, B, e, c, Z, aa, aA, u, aB, v, aC, ab, w, aD, C, h int32
	var ac, ad, ae, af, D, ag, ah, ai, E, aj, ak, aE, l, al, am, F int32
	var n, G, aF, H, aG, o, I, x, aH, an, aI, J, aJ, ao, ap, aK int32
	var i, f, y, K, aq, aL, L, aM, z, aN, p, j, q, aO, ar, aP int32
	var A, as, at, aQ, au, N, av, O, P, Q, r int32
	R = 0
	aw = m.G0
	g = aw - 32
	m.G0 = g
	S = 8436603
	T = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if T == -2 {
		e = R
		c = S
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = T
	ax = *(*int32)(unsafe.Add(b, uint32(l2)))
	ay = int32(*(*int8)(unsafe.Add(b, uint32(ax))))
	k = int32(*(*int8)(unsafe.Add(b, uint32(ay)+uint32(_consts[21]))))
	if k == -46 {
		goto h
	}
	U = 45
	V = 144 - k
	if uint32(U) <= uint32(V) {
		goto n
	}
	W = V
o:
	X = 0
	if X < k {
		goto p
	}
	Y = X
q:
	s = Y
	d = R
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = s + (0 - k)
	if t < W {
		goto s
	}
	switch d + 2 {
	case 0:
		r = d
		goto b
	default:
	case 2:
		goto h
	}
	switch d + 3 {
	case 0:
		r = -2
		goto b
	default:
		e = d + 1
		c = S
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	}
a:
	Z = 0
	if Z < e {
		goto x
	}
	aa = Z
y:
	if c&3 == 0 {
		h = c
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aA == 0 {
		goto z
	}
	u = c + 1
	if u&3 == 0 {
		h = u
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aB == 0 {
		l = u
		goto d
	}
	v = c + 2
	if v&3 == 0 {
		h = v
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if aC == 0 {
		l = v
		goto d
	}
	ab = 3
	w = c + ab
	if w&ab == 0 {
		h = w
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aD == 0 {
		l = w
		goto d
	}
	C = c + 4
	if C&3 != 0 {
		l = C
		goto d
	}
	h = C
c:
	ac = h - 5
	ad = h - 4
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 4
	af = ac + ae
	D = ad + ae
	ag = *(*int32)(unsafe.Add(b, uint32(D)))
	ah = -2139062144
	if (16843008-ag|ag)&ah == ah {
		ac = af
		ad = D
		goto A
	}
	ai = af
	E = D
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = 1
	ak = ai + aj
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if aE != 0 {
		ai = ak
		E = E + aj
		goto B
	}
	l = ak
d:
	al = l - c
C:
	am = 1
	F = aa
	n = al - e<<(uint(am)%32) + am
	G = g
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F != 0 {
		goto E
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aJ < n {
		goto F
	}
	aK = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = 0
	f = aK
	y = c
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(K)
	if K != 37 {
		goto H
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(y)+1)))
	if base.B2i32(aL != 115)|base.B2i32(e <= i) == 0 {
		goto I
	}
	av = 1
	O = i
	P = av
	Q = av
i:
	i = O
	f = f + Q
	y = P + y
	goto G
b:
	m.G0 = g + 32
	m.StepsLeft = a
	return r
j:
	e = 1
	c = 8431171
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = -2
	goto j
n:
	W = U
	goto o
p:
	Y = k
	goto q
s:
	if t == 1 {
		B = d
		goto k
	}
	az = int32(*(*int8)(unsafe.Add(b, uint32(s)+uint32(_consts[22]))))
	if t != az {
		B = d
		goto k
	}
	if d == 4 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(g|4+d<<2))) = t
	B = d + 1
k:
	s = s + 1
	d = B
	goto r
w:
	e = 5
	c = 8430163
	goto a
v:
	e = 4
	c = 8430223
	goto a
u:
	e = 3
	c = 8430277
	goto a
t:
	e = 2
	c = 8430915
	goto a
x:
	aa = e
	goto y
z:
	al = 0
	goto C
E:
	aF = *(*int32)(unsafe.Add(b, uint32(G)))
	H = *(*int32)(unsafe.Add(b, uint32(aF<<2)+uint32(_consts[23])))
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if aG != 34 {
		goto e
	}
	o = H
	I = 0
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(o)+1)))
	if x != 92 {
		goto K
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(o)+2)))
	if aH != 92 {
		goto e
	}
	an = o + 2
L:
	o = an
	I = I + 1
	goto J
M:
	if J < 0 {
		goto N
	}
	F = F - 1
	n = n + J
	G = G + 4
	goto D
l:
	goto M
e:
	m.StepsLeft = a - 1
	aI = Fn6393(m, H)
	b = m.M
	a = m.StepsLeft
	J = aI
	goto l
O:
	J = I
	goto l
K:
	if x == 34 {
		goto O
	}
	if base.B2i32(x == 39)|base.B2i32(x == 44) != 0 {
		goto e
	}
	an = o + 1
	goto L
N:
	r = -2
	goto b
F:
	ao = n << 1
	if ao < n {
		goto P
	}
	ap = ao
Q:
	*(*int32)(unsafe.Add(b, uint32(l0))) = ap
	r = -1
	goto b
P:
	ap = 2147483647
	goto Q
H:
	aq = 1
	if K != 0 {
		O = i
		P = aq
		Q = aq
		goto i
	}
	r = 0
	goto b
I:
	L = 2
	aM = *(*int32)(unsafe.Add(b, uint32(g+i<<(uint(L)%32))))
	z = *(*int32)(unsafe.Add(b, uint32(aM<<(uint(L)%32))+uint32(_consts[23])))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aN != 34 {
		goto f
	}
	p = z
	j = 0
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p)+1)))
	if q != 92 {
		goto S
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(p)+2)))
	if aO != 92 {
		goto f
	}
	ar = p + 2
T:
	if f != 0 {
		goto U
	}
V:
	p = ar
	j = j + 1
	goto R
g:
	O = i + 1
	P = L
	Q = N
	goto i
m:
	N = au
	goto g
f:
	if f != 0 {
		goto W
	}
	m.StepsLeft = a - 1
	aQ = Fn6393(m, z)
	b = m.M
	a = m.StepsLeft
	au = aQ
	goto m
X:
	if f == 0 {
		au = j
		goto m
	}
	aP = 0
	*(*uint8)(unsafe.Add(b, uint32(f+j))) = uint8(aP)
	N = j
	goto g
S:
	if q == 34 {
		goto X
	}
	if base.B2i32(q == 39)|base.B2i32(q == 44) != 0 {
		goto f
	}
	ar = p + 1
	goto T
U:
	*(*uint8)(unsafe.Add(b, uint32(f+j))) = uint8(q)
	goto V
W:
	A = 0
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(z+A))))
	*(*uint8)(unsafe.Add(b, uint32(f+A))) = uint8(as)
	at = A + 1
	if as != 0 {
		A = at
		goto Y
	}
	N = at - 1
	goto g
}
func Fn1511(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, Z, c, aa, d, x, y, ab, z, f, ac, A, B, ad, ae, C int32
	var D, E, F, af, ag, ah, ai, aj, ak, al, g, G, am, h, e, an int32
	var l, i, ao, n, o, ap int32
	var H, I, J, K, aq, ar, p, L, N, as, q, O, P, at, r, Q int64
	var R, au, s, S, T, U, t, V, W, X, Y, j, u, v, w, av int64
	_ = aj
	k = 0
	Z = m.G0
	c = Z - 48
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(x) {
		goto f
	}
	if x == 0 {
		goto c
	}
	f = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ac - 1 {
	case 0:
		goto c
	default:
	case 3:
		G = f
		goto d
	case 5:
		goto g
	}
	B = 1
	m.StepsLeft = b - 1
	ad = Fn692(m, f, c+44, c+40, B)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto h
	}
	C = 9
	D = B
	E = f
	F = 29
i:
	m.StepsLeft = b - 1
	Fn661(m, C, D, 0, F, E)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
j:
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if an == 32 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn668(m, 1, 8472156, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
d:
	aq = int64(*(*int32)(unsafe.Add(a, uint32(G))))
	am = m.G0
	h = am - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aq
	e = h + 8
	ar = *(*int64)(unsafe.Add(a, uint32(e)))
	p = ar - 7046029254386353131
	*(*int64)(unsafe.Add(a, uint32(e))) = p
	L = (int64(uint64(p)>>30) ^ p) * -4658895280553007687
	N = (int64(uint64(L)>>27) ^ L) * -7723592293110705685
	as = *(*int64)(unsafe.Add(a, uint32(e)))
	q = as - 7046029254386353131
	*(*int64)(unsafe.Add(a, uint32(e))) = q
	O = (int64(uint64(q)>>30) ^ q) * -4658895280553007687
	P = (int64(uint64(O)>>27) ^ O) * -7723592293110705685
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	r = at - 7046029254386353131
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	Q = (int64(uint64(r)>>30) ^ r) * -4658895280553007687
	R = (int64(uint64(Q)>>27) ^ Q) * -7723592293110705685
	au = *(*int64)(unsafe.Add(a, uint32(e)))
	s = au - 7046029254386353131
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	S = (int64(uint64(s)>>30) ^ s) * -4658895280553007687
	T = (int64(uint64(S)>>27) ^ S) * -7723592293110705685
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = int64(uint64(T)>>31) ^ T
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = int64(uint64(R)>>31) ^ R
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(P)>>31) ^ P
	*(*int64)(unsafe.Add(a, uint32(d))) = int64(uint64(N)>>31) ^ N
	m.G0 = h + 16
	goto b
e:
	if g != 0 {
		goto j
	}
	G = c + 40
	goto d
h:
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g = al
	goto e
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ag = Fn1476(m, c, 32, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto l
	}
	H = *(*int64)(unsafe.Add(a, uint32(c)+24))
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	J = *(*int64)(unsafe.Add(a, uint32(c)))
	K = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if H|(I|(J|K)) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = J
	goto b
f:
	y = 1
	m.StepsLeft = b - 1
	Fn660(m, 0, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		z = 0
		C = y
		D = k
		E = z
		F = z
		goto i
	}
a:
	m.StepsLeft = b
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	g = A
	goto e
l:
	ai = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	aj = Fn498(m, ai, 8510722, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
k:
	l = g + 16
	i = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 4 {
		goto n
	}
	Y = 0
	o = l
	u = Y
	w = Y
	n = o
	j = u
	v = w
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 64 {
		goto p
	}
	av = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	u = j + 8
	w = av<<(uint(j)%64) + v
	n = o
	j = u
	v = w
	goto o
q:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(d))) = W
	goto b
n:
	U = *(*int64)(unsafe.Add(a, uint32(c)+24))
	t = 0
	V = *(*int64)(unsafe.Add(a, uint32(c)+16))
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	X = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(base.B2i32(U == t) == 0)|base.B2i32(V != t)|base.B2i32(W|X != t) != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn668(m, 1, 8424513, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(c+i<<3))) = v
	l = l + 8
	i = i + 1
	goto m
}
func Fn1534(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, R, k, v, w, S, q, T, U, x, y, V, c, r, W, z int32
	var A, X, B, C, D, E, F, G, Y, H, s, I, l, J, Z, n int32
	var K, aa, L, g, h, t, o, N, O, ab, i, ac, ad, ae, d, e int32
	var j, af, ag, ah, f, ai, P, aj, p, ak, Q int32
	u = 0
	R = m.G0
	k = R - 256
	m.G0 = k
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v-3) <= 4294967293 {
		goto i
	}
	q = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto j
	}
	x = 1
	m.StepsLeft = b - 1
	y = Fn678(m, q, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if y == 0 {
		B = x
		C = q
		goto k
	}
	c = y
l:
	if v == 1 {
		goto d
	}
	r = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 6 {
		goto m
	}
	z = 2
	m.StepsLeft = b - 1
	A = Fn678(m, r, z)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if A != 0 {
		s = A
		goto e
	}
	B = z
	C = r
k:
	D = 9
	E = B
	F = C
	G = 4
n:
	m.StepsLeft = b - 1
	Fn661(m, D, E, 0, G, F)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
o:
	m.G0 = k + 256
	m.StepsLeft = b
	return
a:
	j = d - 16
	if e == j {
		goto p
	}
	if d == 16 {
		goto q
	}
	m.StepsLeft = b - 1
	f = Fn4873(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	if j != 0 {
		goto r
	}
s:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d))) = uint8(aj)
	p = f
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	ak = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ak&64 != 0 {
		goto t
	}
	Q = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	goto o
v:
	m.StepsLeft = b - 1
	Fn1530(m, I, J, k)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	i = l
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto x
	}
y:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = i + 16
	e = ae
	goto a
d:
	L = 16
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = g
	t = g + L
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		d = L
		e = g
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h+(c+15)))))
	if uint32(o) <= 32 {
		goto A
	}
	d = h + 16
	e = g
	goto a
e:
	I = s + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if J != 1 {
		goto v
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	n = l
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto C
	}
	K = n - 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n+(c+15)))))
	if aa == Z {
		n = K
		goto B
	}
	d = K + 17
	e = l
	goto a
m:
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if H == 0 {
		goto d
	}
	s = H
	goto e
i:
	w = 1
	m.StepsLeft = b - 1
	Fn660(m, w, 2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		D = w
		E = u
		F = u
		G = 0
		goto n
	}
b:
	m.StepsLeft = b
	return
j:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	c = U
	goto l
C:
	d = 16
	e = l
	goto a
c:
	O = 1
	h = h - O
	t = t - O
	goto z
g:
	if o == 0 {
		goto c
	}
	d = t
	e = g
	goto a
A:
	if o&59 == 9 {
		goto c
	}
	N = o - 10
	if 22 < uint32(N) {
		goto g
	}
	if int32(1)<<(uint(N)%32)&4194311 != 0 {
		goto c
	}
	goto g
x:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i+(c+15)))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k+ac))))
	if ad != 0 {
		i = i - 1
		goto w
	}
	goto y
h:
	p = c
	goto f
p:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
	goto h
q:
	ah = *(*int32)(unsafe.Add(a, _consts[25]))
	p = ah
	goto f
r:
	P = 16
	base.MemoryCopy(m, f+P, c+P, j)
	goto s
t:
	Q = 6
	goto u
}
func Fn1536(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, h, J, r, K, L, N, w, O, i, x, P, Q, j, d int32
	var k, R, s, S, T, U, y, V, z, W, X, t, l, A, n, B int32
	var Y, o, C, Z, aa, f, ab, ac, ad, D, p, g, ae, af, e, ag int32
	var E, ah, ai, q, aj, F, u, G, H, ak, v, al int32
	I = m.G0
	c = I - 288
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J == 6 {
		j = l1
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	if r&65280 != 0 {
		goto h
	}
	w = r
i:
	if w&255 == 6 {
		goto j
	}
	i = c + 16
	m.StepsLeft = b - 1
	x = Fn691(m, i, 1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if x != 0 {
		j = i
		d = x
		goto b
	}
	m.StepsLeft = b - 1
	Fn666(m, 1, 4, i)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	G = i
	H = l2
k:
	m.StepsLeft = b - 1
	Fn4547(m, G)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = H
l:
	if v == c {
		goto m
	}
d:
	m.G0 = c + 288
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if R == 6 {
		t = l2
		l = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if s&65280 != 0 {
		goto n
	}
	y = s
o:
	if y&255 == 6 {
		goto p
	}
	m.StepsLeft = b - 1
	z = Fn691(m, c, 2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if z != 0 {
		t = c
		l = z
		goto c
	}
	m.StepsLeft = b - 1
	Fn666(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = c
q:
	if j != c+16 {
		v = u
		goto l
	}
	G = j
	H = u
	goto k
h:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	w = N
	goto i
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = c + 16
	d = O
	goto b
a:
	m.StepsLeft = b
	return
c:
	A = l + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if B == 1 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1530(m, A, B, c+32)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = n
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto t
	}
u:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = ad
	p = f + 16
v:
	g = p - 16
	if g == D {
		goto e
	}
	if p != 16 {
		goto w
	}
x:
	ai = *(*int32)(unsafe.Add(a, _consts[25]))
	q = ai
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aj&64 != 0 {
		goto y
	}
	F = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	u = t
	goto q
n:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	y = U
	goto o
p:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	t = c
	l = V
	goto c
g:
	q = d
	goto f
w:
	m.StepsLeft = b - 1
	e = Fn4873(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	if g != 0 {
		goto A
	}
B:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(e+p))) = uint8(ah)
	q = e
	goto f
e:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
	goto g
C:
	if n != 0 {
		goto x
	}
	goto e
r:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	o = n
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto C
	}
	C = o - 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o+(d+15)))))
	if Z == Y {
		o = C
		goto D
	}
	D = n
	p = C + 17
	goto v
t:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+(d+15)))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+(c+32)))))
	if ac != 0 {
		f = f - 1
		goto s
	}
	goto u
A:
	E = 16
	base.MemoryCopy(m, e+E, d+E, g)
	goto B
y:
	F = 6
	goto z
m:
	m.StepsLeft = b - 1
	Fn4547(m, v)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1537(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ae, l, C, D, af, s, ag, ah, E, F, ai, c, t, aj, G int32
	var H, ak, I, J, K, L, N, O, al, P, u, Q, R, v, g, n int32
	var S, am, o, T, an, ao, w, p, ap, aq, U, x, h, y, q, z int32
	var V, r, W, X, Y, Z, aa, ar, ab, A, i, d, e, f, as, at int32
	var au, j, av, ac, aw, k, ax, ad int32
	B = 0
	ae = m.G0
	l = ae - 256
	m.G0 = l
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-3) <= 4294967293 {
		goto i
	}
	s = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag == 6 {
		goto j
	}
	E = 1
	m.StepsLeft = b - 1
	F = Fn678(m, s, E)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if F == 0 {
		I = s
		J = E
		goto k
	}
	c = F
l:
	if C == 1 {
		goto d
	}
	t = l0 - -64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj == 6 {
		goto m
	}
	G = 2
	m.StepsLeft = b - 1
	H = Fn678(m, t, G)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if H != 0 {
		u = H
		goto e
	}
	I = t
	J = G
k:
	K = 9
	L = I
	N = J
	O = 4
n:
	m.StepsLeft = b - 1
	Fn661(m, K, N, 0, O, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
o:
	m.G0 = l + 256
	m.StepsLeft = b
	return
b:
	f = e - d
	if f == i {
		goto p
	}
	if d == e {
		goto q
	}
	m.StepsLeft = b - 1
	j = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	ac = j + 16
	if f != 0 {
		goto r
	}
s:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+f))) = uint8(aw)
	k = j
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ax&64 != 0 {
		goto t
	}
	ad = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	goto o
f:
	i = ab
	d = A
	e = A
	goto b
g:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = ar
	d = aa
	e = n
	goto b
d:
	x = c + 16
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = x + h
	q = 0
	z = x
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == q {
		ab = h
		A = y
		goto f
	}
	V = q + x
	r = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 32 < uint32(r) {
		i = h
		d = V
		e = y
		goto b
	}
	if r&59 == 9 {
		goto h
	}
	W = 0
	X = r - 10
	if int32(1)<<(uint(X)%32)&4194311 != 0 {
		goto w
	}
	Y = W
x:
	if base.B2i32(r == W)|Y != 0 {
		goto h
	}
	i = h
	d = z
	e = y
	goto b
e:
	Q = 16
	R = u + Q
	v = c + Q
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = v + g
	S = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if S == 1 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1530(m, R, S, l)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = g
	p = v
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto A
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l+ap))))
	if aq != 0 {
		goto B
	}
	aa = p
	goto g
m:
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if P == 0 {
		goto d
	}
	u = P
	goto e
i:
	D = 1
	m.StepsLeft = b - 1
	Fn660(m, D, 2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		K = D
		L = B
		N = B
		O = 0
		goto n
	}
a:
	m.StepsLeft = b
	return
j:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	c = ah
	goto l
y:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	o = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == o {
		ab = g
		A = n
		goto f
	}
	T = v + o
	an = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if an != am {
		i = g
		d = T
		e = n
		goto b
	}
	o = o + 1
	goto C
A:
	aa = n
	goto g
B:
	U = 1
	w = w - U
	p = p + U
	goto z
h:
	Z = 1
	q = q + Z
	z = z + Z
	goto v
w:
	Y = base.B2i32(uint32(X) <= 22)
	goto x
p:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if as&64 != 0 {
		k = c
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
	k = c
	goto c
q:
	au = *(*int32)(unsafe.Add(a, _consts[25]))
	k = au
	goto c
r:
	base.MemoryCopy(m, ac, d, f)
	goto s
t:
	ad = 6
	goto u
}
func Fn1539(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, j, Q, s, R, S, T, A, U, k, B, V, W, l, d int32
	var n, X, t, Y, Z, aa, C, ab, D, ac, ad, u, o, E, F, v int32
	var f, p, G, ae, q, H, af, ag, w, r, ah, ai, I, aj, J, g int32
	var x, e, ak, al, am, h, an, K, ao, i, ap, L, y, N, O, aq int32
	var z, ar int32
	P = m.G0
	c = P - 288
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Q == 6 {
		l = l1
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	if s&65280 != 0 {
		goto g
	}
	A = s
h:
	if A&255 == 6 {
		goto i
	}
	k = c + 16
	m.StepsLeft = b - 1
	B = Fn691(m, k, 1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if B != 0 {
		l = k
		d = B
		goto b
	}
	m.StepsLeft = b - 1
	Fn666(m, 1, 4, k)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	N = k
	O = l2
j:
	m.StepsLeft = b - 1
	Fn4547(m, N)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	z = O
k:
	if z == c {
		goto l
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if X == 6 {
		u = l2
		o = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	if t&65280 != 0 {
		goto m
	}
	C = t
n:
	if C&255 == 6 {
		goto o
	}
	m.StepsLeft = b - 1
	D = Fn691(m, c, 2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if D != 0 {
		u = c
		o = D
		goto c
	}
	m.StepsLeft = b - 1
	Fn666(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = c
p:
	if l != c+16 {
		z = y
		goto k
	}
	N = l
	O = y
	goto j
g:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	A = T
	goto h
i:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = c + 16
	d = U
	goto b
a:
	m.StepsLeft = b
	return
c:
	E = 16
	F = o + E
	v = d + E
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = v + f
	G = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if G == 1 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1530(m, F, G, c+32)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = f
	r = v
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		goto s
	}
	I = p
t:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = I
	x = aj
f:
	e = p - g
	if e == x {
		goto u
	}
	if g == p {
		goto v
	}
	m.StepsLeft = b - 1
	h = Fn4873(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	K = h + 16
	if e != 0 {
		goto w
	}
x:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(e+K))) = uint8(ao)
	i = h
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ap&64 != 0 {
		goto y
	}
	L = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	y = u
	goto p
m:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	C = aa
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	u = c
	o = ab
	goto c
q:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	q = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == f {
		goto B
	}
	H = q + v
	af = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if af != ae {
		g = H
		x = f
		goto f
	}
	q = q + 1
	goto A
B:
	g = p
	x = f
	goto f
C:
	J = 1
	w = w - J
	r = r + J
	goto r
s:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+(c+32)))))
	if ai != 0 {
		goto C
	}
	I = r
	goto t
u:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ak&64 != 0 {
		i = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
	i = d
	goto d
v:
	am = *(*int32)(unsafe.Add(a, _consts[25]))
	i = am
	goto d
w:
	base.MemoryCopy(m, K, g, e)
	goto x
y:
	L = 6
	goto z
l:
	m.StepsLeft = b - 1
	Fn4547(m, z)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1561(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aD, aE, br, ac, bs, bt, aF, aG, bu, g, ad, bv, bw, aH, aI, bx int32
	var E, by, aJ, aK, aL, bz, F, aM, w, d, e, c, o, G, bA, H int32
	var ae, I, bB, J, af, K, bC, aN, L, ag, N, bD, aO, i, j, x int32
	var aP, bE, O, ah, bF, aQ, aR, aS, aT, ai, aU, aj, p, q, P, aV int32
	var bG, aW, aX, aY, ak, aZ, a0, a1, a2, bH, f, r, h, Q, bI, a3 int32
	var R, al, S, bJ, a4, T, am, U, bK, an, V, ao, W, bL, a5, a6 int32
	var k, l, y, a7, bM, X, ap, bN, a8, a9, ba, bb, aq, bc, ar, s int32
	var t, Y, bd, bO, be, bf, u, bP, as, at, au, bg, bh, bi, av, bj int32
	var aw, bQ, z, Z, aa, ax, bR, bk, bl, n, A, bS, bT, bU, bV, bm int32
	var ay, ab, v, B, bW, bn, bX, bY, C, D, bZ, bo, b0, bp, bq, az int32
	var aA, aB, aC, b1 int32
	aD = 0
	aE = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if aE&-2 != 2 {
		goto q
	}
	ac = l0 + 48
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bs == 6 {
		goto r
	}
	aF = 1
	m.StepsLeft = a - 1
	aG = Fn678(m, ac, aF)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if aG == 0 {
		bp = ac
		bq = aF
		goto j
	}
	g = aG
s:
	ad = l0 - -64
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bv == 6 {
		goto t
	}
	aH = 2
	m.StepsLeft = a - 1
	aI = Fn678(m, ad, aH)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if aI == 0 {
		bp = ad
		bq = aH
		goto j
	}
	E = aI
u:
	if aE == 2 {
		F = 0
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch by - 2 {
	case 0:
		goto v
	case 1:
		F = 1
		goto d
	default:
	}
	aJ = 3
	aK = l0 + 80
	m.StepsLeft = a - 1
	aL = Fn682(m, aK, aJ)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if aL != 2 {
		goto w
	}
	az = 2
	aA = aK
	aB = aJ
	aC = 9
k:
	m.StepsLeft = a - 1
	Fn661(m, aC, aB, 0, az, aA)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
q:
	m.StepsLeft = a - 1
	Fn660(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br == 0 {
		az = 0
		aA = aD
		aB = aD
		aC = 1
		goto k
	}
a:
	m.StepsLeft = a
	return
j:
	az = 4
	aA = bp
	aB = bq
	aC = 9
	goto k
r:
	bt = *(*int32)(unsafe.Add(b, uint32(ac)))
	g = bt
	goto s
t:
	bw = *(*int32)(unsafe.Add(b, uint32(ad)))
	E = bw
	goto u
d:
	aM = 16
	w = E + aM
	d = *(*int32)(unsafe.Add(b, uint32(g)+12))
	e = g + aM
	c = *(*int32)(unsafe.Add(b, uint32(E)+12))
	switch c {
	case 0:
		ab = e
		goto h
	case 1:
		goto x
	default:
	}
	if uint32(d) < uint32(c) {
		goto e
	}
	ak = e + d
	if base.B2i32(1023 < uint32(d))&base.B2i32(9 <= uint32(c)) == 0 {
		goto y
	}
	bQ = m.G0
	z = bQ - 1024
	m.G0 = z
	if uint32(ak-e) <= uint32(c-1) {
		goto i
	}
	Z = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Z == 1024 {
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(Z+z))) = c + 1
	Z = Z + 4
	goto z
w:
	F = base.B2i32(aL != 0)
	goto d
v:
	F = 0
	goto d
h:
	v = ab - e
	if F != 0 {
		goto B
	}
	bY = *(*int32)(unsafe.Add(b, uint32(g)+12))
	C = bY - v
	m.StepsLeft = a - 1
	D = Fn4873(m, C&-8+24)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(D)+12)) = C
	*(*int32)(unsafe.Add(b, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(D))) = 94489280513
	bo = D + 16
	if C != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	b0 = 0
	*(*uint8)(unsafe.Add(b, uint32(bo+C))) = uint8(b0)
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
l:
	if ay != 0 {
		ab = ay
		goto h
	}
	goto e
x:
	o = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	G = 0
	if base.B2i32(e&3 == G)|base.B2i32(d == G) == G {
		goto E
	}
	i = e
	j = d
	x = base.B2i32(d != G)
f:
	if x == 0 {
		goto m
	}
	aP = o & 255
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(aP == bE)|base.B2i32(uint32(j) < 4) == 0 {
		goto F
	}
	aU = i
	aj = j
G:
	if aj == 0 {
		goto m
	}
	p = aU
	q = aj
b:
	P = p
	aV = q
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if o&255 == bG {
		goto I
	}
	aW = 1
	aX = aV - aW
	if aX != 0 {
		P = P + aW
		aV = aX
		goto H
	}
m:
	aY = 0
J:
	ay = aY
	goto l
E:
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bA == o&255 {
		goto K
	}
	H = d - 1
	ae = 0
	I = g + 17
	if base.B2i32(I&3 == ae)|base.B2i32(H == ae) != 0 {
		i = I
		j = H
		x = base.B2i32(H != ae)
		goto f
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bB == o&255 {
		p = I
		q = H
		goto b
	}
	J = d - 2
	af = 0
	K = g + 18
	if base.B2i32(K&3 == af)|base.B2i32(J == af) != 0 {
		i = K
		j = J
		x = base.B2i32(J != af)
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bC == o&255 {
		p = K
		q = J
		goto b
	}
	aN = 3
	L = d - aN
	ag = 0
	N = g + 19
	if base.B2i32(N&aN == ag)|base.B2i32(L == ag) != 0 {
		i = N
		j = L
		x = base.B2i32(L != ag)
		goto f
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bD == o&255 {
		p = N
		q = L
		goto b
	}
	aO = d - 4
	i = g + 20
	j = aO
	x = base.B2i32(aO != 0)
	goto f
K:
	p = e
	q = d
	goto b
F:
	O = i
	ah = j
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bF = *(*int32)(unsafe.Add(b, uint32(O)))
	aQ = bF ^ aP*16843009
	aR = -2139062144
	if (16843008-aQ|aQ)&aR != aR {
		p = O
		q = ah
		goto b
	}
	aS = 4
	aT = O + aS
	ai = ah - aS
	if 3 < uint32(ai) {
		O = aT
		ah = ai
		goto L
	}
	aU = aT
	aj = ai
	goto G
I:
	aY = P
	goto J
y:
	aZ = c - 2
	a0 = ak - c
	a1 = 1
	a2 = c - a1
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(w+a2))))
	f = e
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(a0) < uint32(f) {
		goto e
	}
	r = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	h = a0 + a1 - f
	Q = 0
	if base.B2i32(f&3 == Q)|base.B2i32(h == Q) == Q {
		goto N
	}
	k = f
	l = h
	y = base.B2i32(h != Q)
g:
	if y == 0 {
		goto n
	}
	a7 = r & 255
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(a7 == bM)|base.B2i32(uint32(l) < 4) == 0 {
		goto O
	}
	bc = k
	ar = l
P:
	if ar == 0 {
		goto n
	}
	s = bc
	t = ar
c:
	Y = s
	bd = t
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if r&255 == bO {
		goto R
	}
	be = 1
	bf = bd - be
	if bf != 0 {
		Y = Y + be
		bd = bf
		goto Q
	}
n:
	u = 0
S:
	if u == 0 {
		goto e
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(u+a2))))
	if bP == bH {
		goto T
	}
U:
	f = u + 1
	goto M
N:
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if bI == r&255 {
		goto V
	}
	a3 = 1
	R = h - a3
	al = 0
	S = f + a3
	if base.B2i32(S&3 == al)|base.B2i32(R == al) != 0 {
		k = S
		l = R
		y = base.B2i32(R != al)
		goto g
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bJ == r&255 {
		s = S
		t = R
		goto c
	}
	a4 = 2
	T = h - a4
	am = 0
	U = f + a4
	if base.B2i32(U&3 == am)|base.B2i32(T == am) != 0 {
		k = U
		l = T
		y = base.B2i32(T != am)
		goto g
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if bK == r&255 {
		s = U
		t = T
		goto c
	}
	an = 3
	V = h - an
	ao = 0
	W = f + an
	if base.B2i32(W&an == ao)|base.B2i32(V == ao) != 0 {
		k = W
		l = V
		y = base.B2i32(V != ao)
		goto g
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bL == r&255 {
		s = W
		t = V
		goto c
	}
	a5 = 4
	a6 = h - a5
	k = f + a5
	l = a6
	y = base.B2i32(a6 != 0)
	goto g
V:
	s = f
	t = h
	goto c
O:
	X = k
	ap = l
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = *(*int32)(unsafe.Add(b, uint32(X)))
	a8 = bN ^ a7*16843009
	a9 = -2139062144
	if (16843008-a8|a8)&a9 != a9 {
		s = X
		t = ap
		goto c
	}
	ba = 4
	bb = X + ba
	aq = ap - ba
	if 3 < uint32(aq) {
		X = bb
		ap = aq
		goto W
	}
	bc = bb
	ar = aq
	goto P
R:
	u = Y
	goto S
T:
	as = 0
	if aZ == as {
		aw = as
		goto o
	}
	at = E + 17
	au = u + 1
	bg = aZ
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if bh == bi {
		goto Y
	}
	aw = bh - bi
o:
	if aw == 0 {
		ab = u
		goto h
	}
	goto U
Y:
	av = 1
	bj = bg - av
	if bj != 0 {
		at = at + av
		au = au + av
		bg = bj
		goto X
	}
	aw = as
	goto o
Z:
	ay = bm
	goto l
p:
	m.G0 = z + 1024
	goto Z
i:
	bm = 0
	goto p
A:
	aa = c
	ax = w
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aa != 0 {
		goto ab
	}
	bl = ak - c
	n = e
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bl) < uint32(n) {
		goto i
	}
	A = 0
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == A {
		bm = n
		goto p
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(w+A))))
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(n+A))))
	if bS == bT {
		A = A + 1
		goto ad
	}
	if n == bl {
		goto i
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(n+c))))
	bV = *(*int32)(unsafe.Add(b, uint32(z+bU<<2)))
	n = n + bV
	goto ac
ab:
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	*(*int32)(unsafe.Add(b, uint32(z+bR<<2))) = aa
	bk = 1
	aa = aa - bk
	ax = ax + bk
	goto aa
B:
	m.StepsLeft = a - 1
	B = Fn4873(m, v&-8+24)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(B)+12)) = v
	*(*int32)(unsafe.Add(b, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(B))) = 94489280513
	bn = B + 16
	if v != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = B
	bX = 0
	*(*uint8)(unsafe.Add(b, uint32(v+bn))) = uint8(bX)
	m.StepsLeft = a
	return
ae:
	base.MemoryCopy(m, bn, e, v)
	goto af
C:
	base.MemoryCopy(m, bo, ab, C)
	goto D
}
func Fn1614(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, B, Q, o, R, S, C, D, T, e, p, U, E, F, G int32
	var V, q, r, s, t, W, j, u, v, H, f, g, I, X, J, Y int32
	var K, L, N, Z, aa, w, h, ab, d, c, O, ac, ad, ae, k, af int32
	var x, y, ag, ah, ai, i, l, n, P, aj int32
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A-3) <= 4294967293 {
		goto h
	}
	o = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 6 {
		goto i
	}
	C = 1
	m.StepsLeft = b - 1
	D = Fn678(m, o, C)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if D != 0 {
		e = D
		goto d
	}
	q = 9
	r = o
	s = 4
	t = C
e:
	m.StepsLeft = b - 1
	Fn661(m, q, t, 0, s, r)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	u = e + 16
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = u + v
	f = u
	g = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(H) {
		goto k
	}
	if g == 0 {
		goto l
	}
	if j != 0 {
		goto m
	}
	w = 4
n:
	m.StepsLeft = b - 1
	h = Fn4886(m, g, w, v&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if h != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
q:
	j = base.B2i32(G != 0)
	goto b
r:
	j = 0
	goto b
h:
	B = 1
	m.StepsLeft = b - 1
	Fn660(m, B, 2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		q = B
		r = z
		s = 0
		t = z
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	p = 1
	if A == p {
		j = p
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch U - 2 {
	case 0:
		goto r
	case 1:
		j = p
		goto b
	default:
	}
	E = 2
	F = l0 - -64
	m.StepsLeft = b - 1
	G = Fn682(m, F, E)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if G != 2 {
		goto q
	}
	q = 9
	r = F
	s = E
	t = 2
	goto e
i:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	e = S
	goto d
k:
	I = 10
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch X - I {
	case 0:
		goto s
	default:
		L = f
		N = g
	case 3:
		J = I
		goto f
	}
t:
	f = L + 1
	g = N
	goto j
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if Y == J {
		goto u
	}
	K = f
v:
	L = K
	N = g + 1
	goto t
s:
	J = 13
	goto f
u:
	K = f + 1
	goto v
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Z&64 == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
m:
	w = 6
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w*g + v
	d = h + 16
	c = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(c) < uint32(H)) {
		aj = 0
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aj)
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l1))) = h
		goto p
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O - 10 {
	case 0, 3:
		goto x
	default:
		i = d
		l = c
		n = O
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(n)
	P = 1
	d = i + P
	c = l + P
	goto w
x:
	ac = 114
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ac)
	ad = 25148
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ad)
	if j != 0 {
		goto y
	}
	k = d + 3
z:
	af = 62
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(af)
	x = k + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch y - 10 {
	case 0:
		goto A
	default:
		i = x
		l = c
		n = y
		goto c
	case 3:
		goto B
	}
y:
	ae = 12064
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(ae)
	k = d + 5
	goto z
g:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(y)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	i = k + 2
	l = c + 1
	n = ai
	goto c
A:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ah == 13 {
		goto g
	}
	i = x
	l = c
	n = 10
	goto c
B:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ag == 10 {
		goto g
	}
	i = x
	l = c
	n = 13
	goto c
}
func Fn1625(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, c, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, d, aq, ar, as, at, au, av, y, e, aw, l, ax int32
	var n, ay, z, o, az, s, f, A, B, C, D, t, E, F, G, u int32
	var H, I, aA, h, J, i, aB, aC, K, aD, p, aE, q, aF, L, r int32
	var aG, v, g, N, O, P, Q, w, R, S, T, x, U, V, aH, j int32
	var W, k, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	_, _ = a1, a4
	X = m.G0
	c = X - 32
	m.G0 = c
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Y != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	aa = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = aa
	m.StepsLeft = a - 1
	ac = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = ac
	m.StepsLeft = a - 1
	ae = Fn4406(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = ae
	ag = int32(*(*int8)(unsafe.Add(b, _consts[26])))
	ah = int32(*(*int8)(unsafe.Add(b, _consts[27])))
	ai = int32(*(*int8)(unsafe.Add(b, _consts[28])))
	aj = int32(*(*int8)(unsafe.Add(b, _consts[29])))
	ak = int32(*(*int8)(unsafe.Add(b, _consts[30])))
	al = int32(*(*int8)(unsafe.Add(b, _consts[31])))
	am = int32(*(*int8)(unsafe.Add(b, _consts[32])))
	an = int32(*(*int8)(unsafe.Add(b, _consts[33])))
	ao = *(*int32)(unsafe.Add(b, _consts[34]))
	ap = *(*int32)(unsafe.Add(b, _consts[35]))
	d = *(*int32)(unsafe.Add(b, _consts[36]))
	aq = *(*int32)(unsafe.Add(b, _consts[37]))
	ar = *(*int32)(unsafe.Add(b, _consts[38]))
	as = *(*int32)(unsafe.Add(b, _consts[39]))
	at = *(*int32)(unsafe.Add(b, _consts[40]))
	au = *(*int32)(unsafe.Add(b, _consts[41]))
	av = *(*int32)(unsafe.Add(b, _consts[42]))
	y = 0
	e = *(*int32)(unsafe.Add(b, _consts[43]))
	if e&3 == y {
		f = e
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if aw == 0 {
		goto g
	}
	l = e + 1
	if l&3 == 0 {
		f = l
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ax == 0 {
		h = l
		goto c
	}
	n = e + 2
	if n&3 == 0 {
		f = n
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ay == 0 {
		h = n
		goto c
	}
	z = 3
	o = e + z
	if o&z == 0 {
		f = o
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if az == 0 {
		h = o
		goto c
	}
	s = e + 4
	if s&3 != 0 {
		h = s
		goto c
	}
	f = s
b:
	A = f - 5
	B = f - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 4
	D = A + C
	t = B + C
	E = *(*int32)(unsafe.Add(b, uint32(t)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = t
		goto h
	}
	G = D
	u = t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aA != 0 {
		G = I
		u = u + H
		goto i
	}
	h = I
c:
	J = h - e
j:
	i = y
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != J {
		goto l
	}
	K = 0
	if d&3 == K {
		g = d
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aD == 0 {
		goto m
	}
	p = d + 1
	if p&3 == 0 {
		g = p
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aE == 0 {
		j = p
		goto e
	}
	q = d + 2
	if q&3 == 0 {
		g = q
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aF == 0 {
		j = q
		goto e
	}
	L = 3
	r = d + L
	if r&L == 0 {
		g = r
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aG == 0 {
		j = r
		goto e
	}
	v = d + 4
	if v&3 != 0 {
		j = v
		goto e
	}
	g = v
d:
	N = g - 5
	O = g - 4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 4
	Q = N + P
	w = O + P
	R = *(*int32)(unsafe.Add(b, uint32(w)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = w
		goto n
	}
	T = Q
	x = w
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 1
	V = T + U
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aH != 0 {
		T = V
		x = x + U
		goto o
	}
	j = V
e:
	W = j - d
p:
	k = K
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != W {
		goto r
	}
	m.StepsLeft = a - 1
	Fn715(m, l1, 8403817, 13, av)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn715(m, l1, 8445488, 13, au)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn715(m, l1, 8462528, 15, at)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn715(m, l1, 8462512, 15, as)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn715(m, l1, 8403813, 17, ar)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn715(m, l1, 8445484, 17, aq)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn715(m, l1, 8455516, 13, ap)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn715(m, l1, 8455530, 13, ao)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn710(m, l1, 8416181, 15, an)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn710(m, l1, 8416185, 11, am)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn710(m, l1, 8427015, 13, al)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn710(m, l1, 8495724, 14, ak)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn710(m, l1, 8427029, 13, aj)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn710(m, l1, 8495739, 14, ai)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn710(m, l1, 8448119, 11, ah)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn710(m, l1, 8448131, 11, ag)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	a1 = Fn4444(m, a0, 8472428, 8, c+16)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	a4 = Fn4444(m, a3, 8472424, 12, c)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
s:
	m.G0 = c + 32
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		goto s
	}
a:
	m.StepsLeft = a
	return
g:
	J = 0
	goto j
l:
	aB = int32(*(*int8)(unsafe.Add(b, uint32(i+e))))
	m.StepsLeft = a - 1
	Fn718(m, c+16, i, aB)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	i = i + 1
	goto k
m:
	W = 0
	goto p
r:
	aI = int32(*(*int8)(unsafe.Add(b, uint32(k+d))))
	m.StepsLeft = a - 1
	Fn718(m, c, k, aI)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	k = k + 1
	goto q
}
func Fn1627(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ar, d, L, v, as, w, at, au, N, O, av, g, x, aw, ax int32
	var P, ay, az, y, aA, aB, Q, R, aC, z, A, B, C, aD, aE, S int32
	var aF, aG, T, U, e, i, D, E, aH, aI, aJ, aK, aL, o, c, aM int32
	var p, V, W, h, X, F, j, aN, q, Y, k, Z, aa, r, aO, G int32
	var aP, ab, f, s, ac, H, ad, I, l, aQ, t, ae, n, af, ag, u int32
	var aR, J, aS, ah, aT, ai, aj, ak, al, am, an, ao, ap, aq, aU int32
	K = 0
	ar = m.G0
	d = ar - 16
	m.G0 = d
	L = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v-5) <= 4294967292 {
		goto i
	}
	w = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 6 {
		goto j
	}
	N = 1
	m.StepsLeft = b - 1
	O = Fn678(m, w, N)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if O == 0 {
		ai = w
		aj = N
		goto d
	}
	g = O
k:
	x = l0 - -64
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aw == 4 {
		goto l
	}
	P = 2
	m.StepsLeft = b - 1
	ay = Fn685(m, x, d+12, P)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		T = x
		U = P
		goto m
	}
n:
	if v == 2 {
		goto o
	}
	y = l0 + 80
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aA == 6 {
		goto p
	}
	Q = 3
	m.StepsLeft = b - 1
	R = Fn678(m, y, Q)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if R == 0 {
		ai = y
		aj = Q
		goto d
	}
	z = R
q:
	A = z + 16
	B = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if v != 4 {
		e = B
		i = A
		goto c
	}
	C = l0 + 96
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aD == 4 {
		goto r
	}
	S = 4
	m.StepsLeft = b - 1
	aF = Fn685(m, C, d+8, S)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		e = B
		i = A
		goto c
	}
	T = C
	U = S
m:
	ak = T
	al = U
	am = 0
s:
	an = am
	ao = ak
	ap = 9
	aq = al
t:
	m.StepsLeft = b - 1
	Fn661(m, ap, aq, 0, an, ao)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn660(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		an = 0
		ao = K
		ap = L
		aq = K
		goto t
	}
a:
	m.StepsLeft = b
	return
d:
	ak = ai
	al = aj
	am = 4
	goto s
j:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	g = au
	goto k
c:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 <= D {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aH&64 != 0 {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
l:
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ax
	goto n
o:
	e = 1
	i = 8581092
	goto c
p:
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aB
	goto q
r:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE
	e = B
	i = A
	goto c
x:
	if e == 0 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 3 <= uint32(aK) {
		goto z
	}
	o = D - E
	m.StepsLeft = b - 1
	c = Fn4886(m, 1, E, o&-8+24)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	p = 0
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch V {
	case 0:
		h = o
		X = V
		goto e
	case 1:
		goto A
	case 2:
		goto B
	default:
		f = p
		s = p
	}
f:
	ac = c + 16
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H != 0 {
		goto C
	}
D:
	ad = s + H
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	if f != 0 {
		goto E
	}
	ah = ad
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+ah))) = uint8(aT)
	goto b
u:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(E) < uint32(D) {
		goto x
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
y:
	m.StepsLeft = b - 1
	Fn673(m, 3)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = b - 1
	Fn668(m, 4, 8537974, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
e:
	if h != 0 {
		goto G
	}
	ab = p
H:
	f = X
	s = ab
	goto f
B:
	W = int32(uint32(o) >> 1)
	h = W
	X = o - W
	goto e
A:
	f = o
	s = p
	goto f
G:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = c + F + 16
	if e == 1 {
		goto I
	}
	if uint32(e) < uint32(h) {
		goto J
	}
	q = h
K:
	if q != 0 {
		goto L
	}
M:
	Y = h + j
	k = q + j
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(Y) {
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = aO
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + G
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = aP
	goto H
I:
	if h == 0 {
		G = F
		goto g
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	base.MemoryFill(m, j, aN, h)
	G = F
	goto g
J:
	q = e
	goto K
L:
	base.MemoryCopy(m, j, i, q)
	goto M
O:
	Z = k - j
	aa = Y - k
	if Z < aa {
		goto P
	}
	r = aa
Q:
	if r != 0 {
		goto R
	}
S:
	k = k + r
	goto N
P:
	r = Z
	goto Q
R:
	base.MemoryCopy(m, k, j, r)
	goto S
C:
	base.MemoryCopy(m, ac+s, g+16, H)
	goto D
E:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = c + I + 16
	if e == 1 {
		goto T
	}
	if uint32(e) < uint32(f) {
		goto U
	}
	t = f
V:
	if t != 0 {
		goto W
	}
X:
	ae = f + l
	n = t + l
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) < uint32(ae) {
		goto Z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = aR
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + J
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = aS
	goto F
T:
	if f == 0 {
		J = I
		goto h
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	base.MemoryFill(m, l, aQ, f)
	J = I
	goto h
U:
	t = e
	goto V
W:
	base.MemoryCopy(m, l, i, t)
	goto X
Z:
	af = n - l
	ag = ae - n
	if af < ag {
		goto aa
	}
	u = ag
ab:
	if u != 0 {
		goto ac
	}
ad:
	n = n + u
	goto Y
aa:
	u = af
	goto ab
ac:
	base.MemoryCopy(m, n, l, u)
	goto ad
}
func Fn1636(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, av, d, s, aw, t, ax, ay, L, N, az, u, v, aA, aB, O int32
	var P, aC, n, w, aD, aE, Q, aF, aG, x, R, aH, aI, S, T, U int32
	var aJ, aK, V, aL, W, X, Y, aM, o, y, aN, z, Z, p, A, aa int32
	var ab, B, h, aO, ac, ad, ae, c, af, q, e, r, f, C, ag, ah int32
	var D, ai, aj, ak, al, am, E, an, F, G, H, I, aP, aQ, ao, ap int32
	var J, aq, ar, as, K, at, au, i, j, k, l, aR int32
	g = 0
	av = m.G0
	d = av - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s-6) <= 4294967292 {
		goto j
	}
	t = l0 + 48
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax == 6 {
		goto k
	}
	L = 1
	m.StepsLeft = b - 1
	N = Fn678(m, t, L)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if N == 0 {
		at = t
		au = L
		goto e
	}
	u = N
l:
	v = l0 - -64
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aA == 6 {
		goto m
	}
	O = 2
	m.StepsLeft = b - 1
	P = Fn678(m, v, O)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if P == 0 {
		at = v
		au = O
		goto e
	}
	n = P
n:
	w = l0 + 80
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aD == 4 {
		goto o
	}
	Q = 3
	m.StepsLeft = b - 1
	aF = Fn685(m, w, d+12, Q)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto f
	}
	i = w
	j = Q
	k = g
	l = 9
c:
	m.StepsLeft = b - 1
	Fn661(m, l, j, 0, k, i)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn660(m, 3, 5)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		i = g
		j = g
		k = g
		l = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	i = at
	j = au
	k = 4
	l = 9
	goto c
k:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	u = ay
	goto l
m:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	n = aB
	goto n
f:
	if s == 3 {
		goto p
	}
	x = l0 + 96
	R = 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aH - R {
	case 0:
		S = g
		T = R
		goto g
	default:
	case 3:
		goto q
	}
	U = 4
	m.StepsLeft = b - 1
	aJ = Fn685(m, x, d+8, U)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto r
	}
	V = 0
s:
	if s != 5 {
		o = 0
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch aL - 2 {
	case 0:
		goto t
	case 1:
		o = 1
		goto d
	default:
	}
	W = 5
	X = l0 + 112
	m.StepsLeft = b - 1
	Y = Fn682(m, X, W)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if Y != 2 {
		goto u
	}
	i = X
	j = W
	k = 2
	l = 9
	goto c
o:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aE
	goto f
h:
	p = *(*int32)(unsafe.Add(a, uint32(u)+12))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A < 0 {
		goto v
	}
	h = A
w:
	if uint32(p) < uint32(h) {
		goto x
	}
	if z == 0 {
		goto y
	}
	c = z
z:
	af = 16
	q = n + af
	e = p - h
	r = h + u + af
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Z == 0 {
		goto A
	}
	if r == q {
		goto B
	}
	if uint32(e) < uint32(f) {
		goto C
	}
	E = f
D:
	if uint32(c) < uint32(E) {
		goto E
	}
	an = E
F:
	F = r
	G = q
	H = an
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto H
	}
	I = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[5]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[5]))))
	if ao == ap {
		F = F + I
		G = G + I
		H = H - I
		goto G
	}
	K = ao - ap
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto b
p:
	z = 0
	Z = g
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	V = T
	goto s
q:
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	S = aI
	T = 0
	goto g
r:
	i = x
	j = U
	k = 1
	l = 9
	goto c
d:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V|base.B2i32(0 < y) != 0 {
		z = y
		Z = o
		goto h
	}
	if y == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn668(m, 4, 8564229, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
u:
	o = base.B2i32(Y != 0)
	goto d
t:
	o = 0
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
v:
	aa = A + p
	ab = 0
	if ab < aa {
		goto J
	}
	B = ab
K:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	h = B
	goto w
J:
	B = aa
	goto K
x:
	m.StepsLeft = b - 1
	Fn668(m, 3, 8569574, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
y:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ad = p - h
	if uint32(ad) < uint32(ac) {
		goto L
	}
	ae = ad
M:
	c = ae
	goto z
L:
	ae = ac
	goto M
A:
	if r == q {
		goto N
	}
	if uint32(e) < uint32(f) {
		goto O
	}
	C = f
P:
	if uint32(c) < uint32(C) {
		goto Q
	}
	ag = C
R:
	m.StepsLeft = b - 1
	ah = Fn6380(m, r, q, ag)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto S
	}
	if uint32(c) < uint32(f) {
		goto T
	}
	D = f
U:
	if uint32(e) < uint32(D) {
		goto V
	}
	ai = 1
W:
	if uint32(c) < uint32(e) {
		goto X
	}
	aj = e
Y:
	if aj != D {
		goto Z
	}
	ak = 0
aa:
	al = ak
ab:
	am = al
ac:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	goto b
N:
	am = 0
	goto ac
O:
	C = e
	goto P
Q:
	ag = c
	goto R
S:
	al = ah
	goto ab
T:
	D = c
	goto U
V:
	ai = -1
	goto W
X:
	aj = c
	goto Y
Z:
	ak = ai
	goto aa
B:
	K = 0
	goto i
C:
	E = e
	goto D
E:
	an = c
	goto F
H:
	if uint32(c) < uint32(f) {
		goto ad
	}
	J = f
ae:
	if uint32(e) < uint32(J) {
		goto af
	}
	aq = 1
ag:
	if uint32(c) < uint32(e) {
		goto ah
	}
	ar = e
ai:
	if ar != J {
		goto aj
	}
	as = 0
ak:
	K = as
	goto i
ad:
	J = c
	goto ae
af:
	aq = -1
	goto ag
ah:
	ar = c
	goto ai
aj:
	as = aq
	goto ak
}
func Fn1650(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, S, c, T, u, U, v, w, x, k, V, W, y, z, X, g int32
	var l, Y, Z, A, aa, ab, B, C, D, E, F, G, H, ac, I, ad int32
	var e, ae, d, af, n, h, ag, ah, ai, aj, ak, J, K, o, i, al int32
	var am, an, ao, p, j, f, ap, aq, ar, as, L, q, N, O, at, au int32
	var r, P, Q, av, s, R int64
	t = 0
	S = m.G0
	c = S - 32
	m.G0 = c
	T = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if T != 2 {
		goto i
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(b, uint32(v-12)))
	x = *(*int32)(unsafe.Add(b, uint32(v-16)))
	k = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if V == 6 {
		goto j
	}
	y = 1
	m.StepsLeft = a - 1
	z = Fn678(m, k, y)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if z != 0 {
		g = z
		goto c
	}
	E = 9
	F = k
	G = y
	H = 4
k:
	m.StepsLeft = a - 1
	Fn661(m, E, G, 0, H, F)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
d:
	I = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if I == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if e <= 0 {
		goto m
	}
	m.StepsLeft = a - 1
	d = Fn4873(m, e&2147483640+24)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	n = I - 1
	if 256 <= uint32(n) {
		goto n
	}
	r = base.I64_extend_i32_u(n)
	P = int64(uint64(r)>>1) | r
	Q = int64(uint64(P)>>2) | P
	J = 16
	K = 0
	o = K
	i = K
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) <= uint32(i) {
		goto f
	}
	al = *(*int32)(unsafe.Add(b, uint32(x)+4))
	m.StepsLeft = a - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, c+8, w)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, _consts[44]))
	if an != 0 {
		goto g
	}
	av = *(*int64)(unsafe.Add(b, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(b, uint32(c)+16))
	p = ao
	j = o
	f = i
	s = av & ((int64(uint64(Q)>>4) | Q) * 72340172838076673)
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == 0 {
		o = j
		i = f
		goto e
	}
	R = s & 255
	if uint64(r) < uint64(R) {
		goto p
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(g+J+base.I32_wrap_i64(R)))))
	*(*uint8)(unsafe.Add(b, uint32(f+(d+J)))) = uint8(as)
	L = 0
	q = f + 1
	if uint32(e) <= uint32(q) {
		o = L
		i = q
		goto e
	}
	N = L
	O = q
q:
	p = p - 1
	j = N
	f = O
	s = int64(uint64(s) >> 8)
	goto o
h:
	E = D
	F = B
	G = C
	H = 0
	goto k
i:
	u = 2
	m.StepsLeft = a - 1
	Fn660(m, u, u)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		B = t
		C = t
		D = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
c:
	l = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if Y == 4 {
		goto r
	}
	A = 2
	m.StepsLeft = a - 1
	aa = Fn685(m, l, c+28, A)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto d
	}
	B = l
	C = A
	D = 9
	goto h
j:
	W = *(*int32)(unsafe.Add(b, uint32(k)))
	g = W
	goto c
r:
	Z = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = Z
	goto d
l:
	m.StepsLeft = a - 1
	Fn673(m, 1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Fn668(m, 2, 8564782, 0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn4827(m, d)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	at = 0
	*(*uint8)(unsafe.Add(b, uint32(d+e)+16)) = uint8(at)
	goto b
n:
	h = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == e {
		goto f
	}
	ag = *(*int32)(unsafe.Add(b, uint32(x)+8))
	m.StepsLeft = a - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, w, 0, n)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, _consts[44]))
	if aj != 0 {
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(g+16+ah))))
	*(*uint8)(unsafe.Add(b, uint32(h+d+16))) = uint8(ak)
	h = h + 1
	goto s
p:
	if j < 50 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn4827(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 50
	aq = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	Fn4371(m, aq, 8414534, c)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
t:
	N = j + 1
	O = f
	goto q
}
func Fn1739(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, ai, aj, A, s, ak, c, l, B, al, am, g, an, C, D int32
	var E, ao, t, F, ap, n, aq, ar, as, e, h, i, o, at, u, G int32
	var H, I, J, K, f, v, j, L, w, au, N, O, P, av, Q, R int32
	var S, T, U, V, W, X, p, x, q, Y, aw, ax, Z, aa, r, y int32
	var ay, ab, az int32
	var aA int64
	var aB, ac, k, ad, ae, af, ag, ah float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aj&8 == 0 {
		goto i
	}
	A = 10
j:
	s = 0
	m.StepsLeft = b - 1
	Fn661(m, A, d, s, s, s)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	c = l0 + 48
	l = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if d == l {
		goto k
	}
	switch B - 4 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	V = l
	W = c
	X = 1
n:
	p = V
	x = X
	q = W
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto o
	}
	if uint32(d) <= uint32(p) {
		r = q
		goto c
	}
	x = 0
	goto b
h:
	z = 1
	m.StepsLeft = b - 1
	Fn660(m, z, -1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		A = z
		goto j
	}
a:
	m.StepsLeft = b
	return
k:
	if B != 7 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	g = Fn1740(m, am, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if g != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn668(m, 1, 8405876, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn666(m, 1, 6, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b
	return
q:
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if C&65280 == 0 {
		n = g
		goto d
	}
	if C&255 == 10 {
		goto r
	}
	t = g
s:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 1
	n = t
d:
	aA = *(*int64)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l1))) = aA
	m.StepsLeft = b
	return
r:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = D + 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ao == 0 {
		n = E
		goto d
	}
	t = E
	goto s
c:
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if ab&65280 != 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
e:
	V = T
	W = U
	X = 0
	goto n
f:
	f = I
	v = K
	j = J
	k = ac
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto v
	}
	N = c + f<<4
	ad = *(*float64)(unsafe.Add(a, uint32(N)))
	O = base.F64_gt(k, ad)
	if O != 0 {
		goto w
	}
	ae = k
x:
	if O != 0 {
		goto y
	}
	P = j
z:
	ah = ae
	S = P
A:
	f = f + 1
	v = 0
	j = S
	k = ah
	goto g
B:
	I = h
	J = o
	ac = base.F64_convert_i32_s(e)
	K = 1
	goto f
m:
	aB = *(*float64)(unsafe.Add(a, uint32(c)))
	I = l
	J = c
	ac = aB
	K = 0
	goto f
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = as
	h = l
	i = l0 - -64
	o = c
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == d {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		m.StepsLeft = b
		return
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	switch at - 4 {
	case 0:
	case 1:
		goto B
	default:
		T = h
		U = o
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u < e {
		goto D
	}
	G = o
E:
	if e < u {
		goto F
	}
	H = u
G:
	e = H
	h = h + 1
	i = i + 16
	o = G
	goto C
D:
	G = i
	goto E
F:
	H = e
	goto G
H:
	v = 1
	goto g
I:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	af = base.F64_convert_i32_s(av)
	Q = base.F64_gt(k, af)
	if Q != 0 {
		goto J
	}
	ag = k
K:
	if Q != 0 {
		goto L
	}
	R = j
M:
	ah = ag
	S = R
	goto A
v:
	if uint32(d) <= uint32(f) {
		r = j
		goto c
	}
	L = 4
	w = c + f<<(uint(L)%32)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	switch au - L {
	case 0:
		goto I
	case 1:
		goto H
	default:
		T = f
		U = j
		goto e
	}
w:
	ae = ad
	goto x
y:
	P = N
	goto z
J:
	ag = af
	goto K
L:
	R = w
	goto M
o:
	Y = c + p<<4
	m.StepsLeft = b - 1
	aw = Fn4601(m, Y, q)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < 0 {
		goto N
	}
	Z = q
O:
	aa = 1
	p = p + aa
	x = aa
	q = Z
	goto b
N:
	Z = Y
	goto O
t:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
	goto u
}
func Fn1742(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, ai, aj, A, s, ak, c, l, B, al, am, g, an, C, D int32
	var E, ao, t, F, ap, n, aq, ar, as, e, h, i, o, at, u, G int32
	var H, I, J, K, f, v, j, L, w, au, N, O, P, av, Q, R int32
	var S, T, U, V, W, X, p, x, q, Y, aw, ax, Z, aa, r, y int32
	var ay, ab, az int32
	var aA int64
	var aB, ac, k, ad, ae, af, ag, ah float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aj&8 == 0 {
		goto i
	}
	A = 10
j:
	s = 0
	m.StepsLeft = b - 1
	Fn661(m, A, d, s, s, s)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	c = l0 + 48
	l = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if d == l {
		goto k
	}
	switch B - 4 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	V = l
	W = c
	X = 1
n:
	p = V
	x = X
	q = W
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto o
	}
	if uint32(d) <= uint32(p) {
		r = q
		goto c
	}
	x = 0
	goto b
h:
	z = 1
	m.StepsLeft = b - 1
	Fn660(m, z, -1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		A = z
		goto j
	}
a:
	m.StepsLeft = b
	return
k:
	if B != 7 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	g = Fn1740(m, am, 1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if g != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn668(m, 1, 8405876, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn666(m, 1, 6, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b
	return
q:
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if C&65280 == 0 {
		n = g
		goto d
	}
	if C&255 == 10 {
		goto r
	}
	t = g
s:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 1
	n = t
d:
	aA = *(*int64)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l1))) = aA
	m.StepsLeft = b
	return
r:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = D + 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ao == 0 {
		n = E
		goto d
	}
	t = E
	goto s
c:
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if ab&65280 != 0 {
		goto t
	}
u:
	m.StepsLeft = b
	return
e:
	V = T
	W = U
	X = 0
	goto n
f:
	f = I
	v = K
	j = J
	k = ac
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto v
	}
	N = c + f<<4
	ad = *(*float64)(unsafe.Add(a, uint32(N)))
	O = base.F64_lt(k, ad)
	if O != 0 {
		goto w
	}
	ae = k
x:
	if O != 0 {
		goto y
	}
	P = j
z:
	ah = ae
	S = P
A:
	f = f + 1
	v = 0
	j = S
	k = ah
	goto g
B:
	I = h
	J = o
	ac = base.F64_convert_i32_s(e)
	K = 1
	goto f
m:
	aB = *(*float64)(unsafe.Add(a, uint32(c)))
	I = l
	J = c
	ac = aB
	K = 0
	goto f
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = as
	h = l
	i = l0 - -64
	o = c
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == d {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		m.StepsLeft = b
		return
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	switch at - 4 {
	case 0:
	case 1:
		goto B
	default:
		T = h
		U = o
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if e < u {
		goto D
	}
	G = o
E:
	if u < e {
		goto F
	}
	H = u
G:
	e = H
	h = h + 1
	i = i + 16
	o = G
	goto C
D:
	G = i
	goto E
F:
	H = e
	goto G
H:
	v = 1
	goto g
I:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	af = base.F64_convert_i32_s(av)
	Q = base.F64_lt(k, af)
	if Q != 0 {
		goto J
	}
	ag = k
K:
	if Q != 0 {
		goto L
	}
	R = j
M:
	ah = ag
	S = R
	goto A
v:
	if uint32(d) <= uint32(f) {
		r = j
		goto c
	}
	L = 4
	w = c + f<<(uint(L)%32)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	switch au - L {
	case 0:
		goto I
	case 1:
		goto H
	default:
		T = f
		U = j
		goto e
	}
w:
	ae = ad
	goto x
y:
	P = N
	goto z
J:
	ag = af
	goto K
L:
	R = w
	goto M
o:
	Y = c + p<<4
	m.StepsLeft = b - 1
	aw = Fn4601(m, Y, q)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if 0 < aw {
		goto N
	}
	Z = q
O:
	aa = 1
	p = p + aa
	x = aa
	q = Z
	goto b
N:
	Z = Y
	goto O
t:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
	goto u
}
func Fn1749(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, d, l, n, U, e, o, V, W, X, Y, Z, aa, D, c int32
	var p, ab, k, ac, ad, f, g, ae, af, q, ag, E, r, s, t, F int32
	var G, H, u, I, v, ah, ai, aj, ak, al, am, an, J, h, w, ao int32
	var K, ap, aq, i, j, ar, as, x, at, L, y, z, A, N, O, P int32
	var B, Q, C, au, av, R int32
	var aw, ax, ay, az float64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if S != 7 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch U - 4 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	c = n
	p = l
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch ac - 4 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
g:
	m.StepsLeft = b - 1
	aj = Fn4601(m, l1, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if aj != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn666(m, 2, 6, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	m.StepsLeft = b
	return
n:
	h = n
	w = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K != 6 {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == j {
		goto e
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if ar <= 57 {
		goto u
	}
v:
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if x != at {
		goto d
	}
	L = 16
	y = 0
	if x == y {
		C = y
		goto h
	}
	z = i + L
	A = j + L
	N = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if O == P {
		goto x
	}
	C = O - P
h:
	if C != 0 {
		goto d
	}
	goto e
m:
	e = n
	o = l
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch W {
	case 0:
		goto i
	default:
	case 4:
		goto z
	}
	m.StepsLeft = b - 1
	X = Fn4601(m, l1, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X == 0 {
		goto j
	}
i:
	if V&4 != 0 {
		goto A
	}
	D = 24
B:
	e = e + D
	o = o - 1
	goto y
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	m.StepsLeft = b
	return
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z != aa {
		goto i
	}
	goto j
A:
	D = 16
	goto B
a:
	if ab&4 != 0 {
		goto C
	}
	J = 24
D:
	c = c + J
	p = p - 1
	goto o
E:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if am != an {
		goto a
	}
	goto b
F:
	az = *(*float64)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.F64_eq(az, base.F64_convert_i32_s(al)) != 0 {
		goto b
	}
	goto a
r:
	if k != 6 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == g {
		goto b
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if ae <= 57 {
		goto G
	}
H:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q != ag {
		goto a
	}
	E = 16
	r = 0
	if q == r {
		v = r
		goto k
	}
	s = f + E
	t = g + E
	F = q
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if G == H {
		goto J
	}
	v = G - H
k:
	if v != 0 {
		goto a
	}
	goto b
q:
	switch k - 4 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		goto g
	}
p:
	switch k - 4 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		goto g
	}
K:
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(ay, base.F64_convert_i32_s(ad)) != 0 {
		goto a
	}
	goto b
L:
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(aw, ax) != 0 {
		goto a
	}
	goto b
M:
	m.StepsLeft = b - 1
	ah = Fn4630(m, f, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah == 0 {
		goto a
	}
	goto b
G:
	af = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if af < 58 {
		goto M
	}
	goto H
J:
	u = 1
	I = F - u
	if I != 0 {
		s = s + u
		t = t + u
		F = I
		goto I
	}
	v = r
	goto k
C:
	J = 16
	goto D
d:
	if ao&4 != 0 {
		goto N
	}
	R = 24
O:
	h = h + R
	w = w - 1
	goto s
t:
	if K == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ap = Fn4601(m, l1, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if ap == 0 {
		goto e
	}
	goto d
P:
	m.StepsLeft = b - 1
	au = Fn4630(m, i, j)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	if au != 0 {
		goto e
	}
	goto d
u:
	as = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if as < 58 {
		goto P
	}
	goto v
x:
	B = 1
	Q = N - B
	if Q != 0 {
		z = z + B
		A = A + B
		N = Q
		goto w
	}
	C = y
	goto h
N:
	R = 16
	goto O
}
func Fn1764(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, ac, F, ad, G, ae, af, c, H, I, J, ag, e, ah, K int32
	var ai, aj, ak, al, am, d, an, h, ao, p, q, r, L, N, ap, O int32
	var P, Q, aq, s, ar, as, R, at, t, S, T, U, V, au, i, W int32
	var X, av, j, aw, Y, ax, ay, u, az, f, Z, k, aA, v, l, aB int32
	var aC, w, n, aD, aE, o, aF, g, aa, aG, aH, x, y, aI, ab, aJ int32
	var z, A, B, C, aK int32
	var aL, aM, aN int64
	D = 0
	E = 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac != E {
		goto f
	}
	G = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae == 10 {
		goto g
	}
	c = G
h:
	H = 1
	I = 6
	J = 9
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ag != 7 {
		z = I
		A = J
		B = c
		C = H
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(ah) {
		goto i
	}
j:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	d = am
k:
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if an == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ao&4 != 0 {
		goto l
	}
	t = h*24 - 16
	S = h + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = S - 1
	if T == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = t - 24
	au = int32(*(*uint8)(unsafe.Add(a, uint32(U+t))))
	if au == 0 {
		t = V
		S = T
		goto m
	}
	i = V + U
	W = i + 16
	aM = *(*int64)(unsafe.Add(a, uint32(W)))
	X = i + 24
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l1))) = aM
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(i+36)))
	if aw != 0 {
		u = j
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+32)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if Y != ax-1 {
		u = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = Y
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	u = ay
e:
	m.StepsLeft = b - 1
	Fn4458(m, u, W)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = 0
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aA&4 != 0 {
		goto o
	}
	w = 8
	n = Z
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == k {
		o = k
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+w))))
	if aE != 0 {
		goto q
	}
	w = w + 24
	n = n + 1
	goto p
d:
	m.StepsLeft = b - 1
	Fn661(m, A, C, 0, z, B)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	m.StepsLeft = b
	return
f:
	F = 1
	m.StepsLeft = b - 1
	Fn660(m, F, F)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		z = 0
		A = E
		B = D
		C = D
		goto d
	}
b:
	m.StepsLeft = b
	return
g:
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	c = af + 8
	goto h
i:
	m.StepsLeft = b - 1
	K = Fn4433(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aj&64 != 0 {
		d = K
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ak - 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if al != 7 {
		z = I
		A = J
		B = c
		C = H
		goto d
	}
	goto j
a:
	m.StepsLeft = b
	return
l:
	p = h
	q = h<<4 - 8
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto a
	}
	r = p - 1
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = q - 16
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(L+q))))
	if ap == 0 {
		p = r
		q = N
		goto r
	}
	O = N + L
	P = O + 8
	aL = *(*int64)(unsafe.Add(a, uint32(P)))
	Q = O + 16
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(l1))) = aL
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if r == ar-1 {
		goto s
	}
	R = s
t:
	m.StepsLeft = b - 1
	Fn4457(m, R, P)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = r
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	R = as
	goto t
u:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aF != 10 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if aa == 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa - 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if ab&65280 == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(f+32))) = o
	goto u
o:
	v = 8
	l = Z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == k {
		o = k
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+v))))
	if aC == 0 {
		v = v + 16
		l = l + 1
		goto w
	}
	o = l
	goto c
q:
	o = n
	goto c
v:
	aN = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l1))) = aN
	m.StepsLeft = b - 1
	Fn4869(m, g)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn1784(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, D, af, k, E, ag, F, ah, r, G, H, ai, l, aj, ak int32
	var I, al, n, J, K, am, L, an, N, O, c, ao, P, Q, R, g int32
	var o, s, S, T, t, h, U, V, ap, e, u, aq, ar, as, W, X int32
	var Y, at, i, p, Z, au, av, aw, aa, q, f, ax, v, ay, az, aA int32
	var aB, aC, aD, d, aE, aF, j, ab, w, aG, ac, aH, ad, ae, aI, aJ int32
	var x, y, z, A, aK int32
	var aL int64
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(C-3) <= 4294967293 {
		goto i
	}
	k = l0 + 48
	E = 9
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag != 7 {
		goto j
	}
	F = 1
	if C == F {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ah - 2 {
	case 0:
		goto c
	case 1:
		l = F
		goto d
	default:
	}
	r = 2
	G = l0 - -64
	m.StepsLeft = b - 1
	H = Fn682(m, G, r)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if H == 2 {
		x = G
		y = E
		z = r
		A = r
		goto b
	}
	l = base.B2i32(H != 0)
d:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	m.StepsLeft = b - 1
	I = Fn4409(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	K = 0
	if l|base.B2i32(J&4 == K) == K {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Y = 1
	at = *(*int32)(unsafe.Add(a, uint32(n)+16))
	i = at + X*(J<<(uint(Y)%32)&8^24)
	p = X - Y
	Z = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == -1 {
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if au&4 != 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(i-4)))
	aw = *(*int32)(unsafe.Add(a, uint32(i-8)))
	aa = aw
	q = av
	f = i - 24
n:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ax != 0 {
		goto o
	}
p:
	i = f
	p = p - 1
	Z = q
	goto l
b:
	m.StepsLeft = b - 1
	Fn661(m, y, z, 0, A, x)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	D = 1
	m.StepsLeft = b - 1
	Fn660(m, D, 2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		x = 0
		y = D
		z = B
		A = B
		goto b
	}
a:
	m.StepsLeft = b
	return
j:
	x = k
	y = E
	z = 1
	A = 6
	goto b
c:
	l = 0
	goto d
e:
	m.StepsLeft = b
	return
q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aJ + (g - aI)
	goto e
k:
	m.StepsLeft = b - 1
	Fn4415(m, I)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(L)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	O = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = an + N<<(uint(O)%32)
	R = N
	g = P
	o = ao + P<<(uint(O)%32)
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = Q
	S = 0 - R
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	t = S + T
	if t == T {
		goto q
	}
	h = s - 16
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s-8))))
	if U == 10 {
		goto t
	}
	if U == 0 {
		s = h
		S = t
		goto s
	}
	e = h
f:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aq != 0 {
		goto u
	}
	W = u
v:
	aL = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	Q = h
	R = 0 - t
	g = g + 1
	o = o + 16
	goto r
t:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if ap != 1 {
		e = h
		goto f
	}
	e = V + 8
	goto f
u:
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ar + 1
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	W = as
	goto v
m:
	aa = p
	q = Z
	f = i - 16
	goto n
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != 0 {
		goto w
	}
	if l != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aC = Fn4452(m, v, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = aC
g:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aE == 0 {
		goto h
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(aF != 10)|base.B2i32(ab != 1) == 0 {
		goto y
	}
	ad = ab
	ae = j
z:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
h:
	goto p
w:
	m.StepsLeft = b - 1
	ay = Fn4439(m, v, q, f)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = ay
	goto g
x:
	m.StepsLeft = b - 1
	aA = Fn4450(m, v, aa, f)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
	goto g
y:
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if ac&65280 == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = aH
	ae = w
	goto z
}
func Fn1806(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, al, c, H, I, J, K, q, r, am, an, ao, ap, s, t, L int32
	var aq, N, u, O, P, ar, Q, v, as, at, au, av, R, j, aw, ax int32
	var ay, az, w, aA, aB, d, x, S, k, aC, aD, aE, g, e, T, U int32
	var V, W, aF, X, f, y, z, aG, aH, Y, A, Z, aI, aa, B, ab int32
	var l, n, aJ, ac, aK, aL, ad, C, ae, D, E, aM, aN, F, G, aO int32
	var aP, h, aQ, aR, aS, af, aT, ag, aU, ah, ai, o, aV, aW, p, aX int32
	var aY, aZ, aj, a0, a1, a2, a3, a4, ak, a5, a6, a7, a8 int32
	_, _ = a2, a7
	i = 0
	al = m.G0
	c = al - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	switch l2 {
	case 0:
		goto k
	case 1:
		K = 8475783
		q = 626
		r = i
		goto l
	default:
	}
	I = 1
	J = 0
m:
	K = 8566925
	q = J
	r = I
l:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 11291016
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 11290968
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	am = Fn698(m, H, K, c+16)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	s = 0
	t = ao + 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == ap {
		goto o
	}
	L = s + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	N = t + 16
	if aq == 7 {
		s = L
		t = N
		goto n
	}
	u = N - 24
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if O == 10 {
		goto p
	}
	Q = u
	v = O
q:
	switch v {
	case 0:
		R = 8463158
		goto g
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	av = Fn656(m, v)
	a = m.M
	b = m.StepsLeft
	j = av
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn667(m, L, 8455953, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return
k:
	I = i
	J = 627
	goto m
a:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	ax = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	az = *(*int32)(unsafe.Add(a, uint32(c)+40))
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = aB
	x = aA
	S = i
	k = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto f
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aC&4 != 0 {
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = aE
	e = aD
	T = k
	U = d + 24
w:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if V != 10 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if aF == 1 {
		goto y
	}
	X = d
z:
	f = X
A:
	if e != 0 {
		goto B
	}
	F = 1
	G = 16
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(F) < uint32(aO) {
		goto D
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aZ != 0 {
		goto E
	}
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a2 = Fn4450(m, a1, g, f)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	d = U
	x = x - 1
	S = e
	k = T
	goto u
p:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	Q = P + 8
	v = ar
	goto q
g:
	j = R
	goto c
s:
	R = 8477279
	goto g
r:
	j = 8481381
	goto c
t:
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	j = au + 16
	goto c
v:
	g = k
	e = S
	T = k + 1
	U = d + 16
	goto w
x:
	if V != 0 {
		f = d
		goto A
	}
	goto b
y:
	X = W + 8
	goto z
G:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a4 != 0 {
		goto H
	}
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a7 = Fn4439(m, a6, e, f)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
B:
	y = 1
	z = 16
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aG) <= uint32(y) {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(aH+z)))
	A = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(A+(Z|aI)<<2)))
	if aa == -1 {
		goto h
	}
	B = aa + A
	ab = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ab == e {
		D = B
		goto i
	}
	l = B
	n = ab
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aJ != Z) != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ac != aK {
		goto j
	}
	m.StepsLeft = b - 1
	aL = Fn6380(m, n+16, e+16, ac)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		D = l
		goto i
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ad == -1 {
		goto h
	}
	C = ad + A
	ae = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ae != e {
		l = C
		n = ae
		goto K
	}
	D = C
i:
	E = D
L:
	if E == 0 {
		goto b
	}
	if r == 0 {
		goto M
	}
N:
	y = y + 1
	z = z + 16
	goto J
h:
	E = 0
	goto L
M:
	m.StepsLeft = b - 1
	aM = m.T0[q].(func(*base.Module, int32, int32) int32)(m, f, E)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto b
	}
	goto N
D:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = *(*int32)(unsafe.Add(a, uint32(aP+G)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aQ&4 != 0 {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = ag + (aU|g)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai == -1 {
		goto d
	}
	o = ai + ag
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if g == aV {
		goto Q
	}
R:
	ah = o + 12
	goto P
S:
	if p == 0 {
		goto b
	}
	if r == 0 {
		goto T
	}
U:
	F = F + 1
	G = G + 16
	goto C
e:
	goto S
d:
	p = 0
	goto e
O:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(aR) <= uint32(g) {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	af = aS + g<<4
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if aT != 0 {
		p = af
		goto e
	}
	goto d
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aW == 0 {
		p = o
		goto e
	}
	goto R
T:
	m.StepsLeft = b - 1
	aX = m.T0[q].(func(*base.Module, int32, int32) int32)(m, f, p)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto b
	}
	goto U
E:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a0 + 1
	goto F
H:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5 + 1
	goto I
}
func Fn1818(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ak, c, q, al, am, an, ao, I, J, r, s, ap, aq, t, u int32
	var K, ar, L, v, N, O, as, P, w, at, au, av, aw, Q, i, ax int32
	var ay, az, aA, x, aB, aC, y, R, d, j, aD, aE, aF, g, e, S int32
	var T, U, V, aG, W, f, z, A, aH, aI, X, B, Y, aJ, Z, C int32
	var aa, k, l, aK, ab, aL, aM, ac, D, ad, E, F, aN, aO, G, H int32
	var aP, aQ, h, aR, aS, aT, ae, aU, af, aV, ag, ah, n, aW, aX, o int32
	var aY, aZ, a0, ai, a1, a2, a3, a4, a5, aj, a6, a7, a8, a9 int32
	_, _ = a3, a8
	p = 0
	ak = m.G0
	c = ak - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if l2 == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 40
	m.StepsLeft = b - 1
	an = Fn698(m, q, 8566925, c+32)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == -1 {
		goto c
	}
	I = 0
	if l2 != 0 {
		goto l
	}
	J = 627
m:
	r = base.B2i32(l2 != I)
	s = J
n:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = ap + 8
	u = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == aq {
		goto p
	}
	K = u + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	L = t + 16
	if ar == 7 {
		t = L
		u = K
		goto o
	}
	v = L - 24
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if N == 10 {
		goto q
	}
	P = v
	w = N
r:
	switch w {
	case 0:
		Q = 8463158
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
	aw = Fn656(m, w)
	a = m.M
	b = m.StepsLeft
	i = aw
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn667(m, K, 8455953, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 11291016
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 11290968
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	al = Fn698(m, q, 8475783, c+16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto c
	}
	r = p
	s = 626
	goto n
a:
	m.StepsLeft = b
	return
l:
	J = I
	goto m
p:
	m.StepsLeft = b - 1
	ay = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = aB
	R = p
	d = aC
	j = p
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aD&4 != 0 {
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = aF
	e = aE
	S = j
	T = d + 24
x:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if U != 10 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if aG == 1 {
		goto z
	}
	W = d
A:
	f = W
B:
	if e != 0 {
		goto C
	}
	G = 16
	H = 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(H) < uint32(aP) {
		goto E
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a0 != 0 {
		goto F
	}
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a3 = Fn4450(m, a2, g, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
b:
	y = y - 1
	R = e
	d = T
	j = S
	goto v
q:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	P = O + 8
	w = as
	goto r
g:
	i = Q
	goto d
t:
	Q = 8477279
	goto g
s:
	i = 8481381
	goto d
u:
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	i = av + 16
	goto d
w:
	g = j
	e = R
	S = j + 1
	T = d + 16
	goto x
y:
	if U != 0 {
		f = d
		goto B
	}
	goto b
z:
	W = V + 8
	goto A
H:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a5 != 0 {
		goto I
	}
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a8 = Fn4439(m, a7, e, f)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
C:
	z = 16
	A = 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aH) <= uint32(A) {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	X = *(*int32)(unsafe.Add(a, uint32(aI+z)))
	B = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(B+(Y|aJ)<<2)))
	if Z == -1 {
		goto h
	}
	C = Z + B
	aa = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aa == e {
		E = C
		goto i
	}
	k = C
	l = aa
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(aK != Y) != 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ab != aL {
		goto j
	}
	m.StepsLeft = b - 1
	aM = Fn6380(m, l+16, e+16, ab)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		E = k
		goto i
	}
j:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ac == -1 {
		goto h
	}
	D = ac + B
	ad = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ad != e {
		k = D
		l = ad
		goto L
	}
	E = D
i:
	F = E
M:
	if F != 0 {
		goto N
	}
O:
	z = z + 16
	A = A + 1
	goto K
h:
	F = 0
	goto M
N:
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aN = m.T0[s].(func(*base.Module, int32, int32) int32)(m, f, F)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto b
	}
	goto O
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = *(*int32)(unsafe.Add(a, uint32(aQ+G)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aR&4 != 0 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = af + (aV|g)<<2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == -1 {
		goto e
	}
	n = ah + af
	aW = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if g == aW {
		goto R
	}
S:
	ag = n + 12
	goto Q
T:
	if o != 0 {
		goto U
	}
V:
	G = G + 16
	H = H + 1
	goto D
f:
	goto T
e:
	o = 0
	goto f
P:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(aS) <= uint32(g) {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ae = aT + g<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if aU != 0 {
		o = ae
		goto f
	}
	goto e
R:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aX == 0 {
		o = n
		goto f
	}
	goto S
U:
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aY = m.T0[s].(func(*base.Module, int32, int32) int32)(m, f, o)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto V
F:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a1 + 1
	goto G
I:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a6 + 1
	goto J
}
func Fn1844(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, V, c, z, W, s, t, X, u, Y, Z, A, aa, ab, ac, B int32
	var C, D, ad, i, v, ae, af, f, E, F, ag, j, ah, G, ai, aj int32
	var ak, w, al, am, H, d, x, I, k, l, an, ao, ap, n, J, K int32
	var L, aq, ar, as, at, au, av, aw, ax, N, ay, az, aA, aB, aC, aD int32
	var aE, e, aF, aG, g, O, y, aH, P, aI, Q, R, S, aJ, T, U int32
	var o, p, q, r, aK int32
	_ = aw
	h = 0
	V = m.G0
	c = V - 32
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z&-2 != 2 {
		goto h
	}
	s = l0 + 48
	t = 9
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X != 7 {
		goto i
	}
	u = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y == 4 {
		goto j
	}
	A = 2
	m.StepsLeft = b - 1
	aa = Fn685(m, u, c+28, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	o = 0
	p = u
	q = A
	r = t
c:
	m.StepsLeft = b - 1
	Fn661(m, r, q, 0, o, p)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn660(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		o = 0
		p = h
		q = h
		r = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
i:
	o = 6
	p = s
	q = 1
	r = t
	goto c
e:
	if z == 2 {
		i = h
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ac - 2 {
	case 0:
		goto k
	case 1:
		i = 1
		goto d
	default:
	}
	B = 3
	C = l0 + 80
	m.StepsLeft = b - 1
	D = Fn682(m, C, B)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if D == 2 {
		o = 2
		p = C
		q = B
		r = t
		goto c
	}
	i = base.B2i32(D != 0)
d:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v <= 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	f = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if f < v {
		goto m
	}
	E = v
n:
	F = 1
	ag = base.I32_div_s(f-F, E)
	m.StepsLeft = b - 1
	j = Fn4410(m, ag+F)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if j == 0 {
		goto o
	}
	G = 1
	m.StepsLeft = b - 1
	ai = Fn4414(m, j, G, G)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	al = *(*int32)(unsafe.Add(a, uint32(w)+20))
	am = *(*int32)(unsafe.Add(a, uint32(w)+16))
	H = 0
	d = am
	x = al
	I = H
	k = H
	l = h
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if an&4 != 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = ao
	J = ap
	K = k
	L = d + 24
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aq != 0 {
		goto t
	}
	U = l
u:
	d = L
	x = x - 1
	I = n
	k = K
	l = U
	goto q
j:
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	goto e
k:
	i = 0
	goto d
l:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8564782, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
m:
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
		E = f
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10215564
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
p:
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
r:
	n = I
	J = k
	K = k + 1
	L = d + 16
	goto s
t:
	if l == 0 {
		goto v
	}
w:
	if i != 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aD = Fn4451(m, aC, d)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = aD
f:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aF == 0 {
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(aG != 10)|base.B2i32(O != 1) == 0 {
		goto y
	}
	Q = O
	R = g
z:
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
g:
	S = l + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if S != aJ {
		goto A
	}
	T = 0
B:
	U = T
	goto u
v:
	ar = *(*int32)(unsafe.Add(a, _consts[46]))
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	at = Fn4409(m, as)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aw = Fn4451(m, av, c+8)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto w
x:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aA = Fn4450(m, N, J, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = aA
	goto f
C:
	m.StepsLeft = b - 1
	ay = Fn4439(m, N, n, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = ay
	goto f
y:
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if P&65280 == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	Q = aI
	R = y
	goto z
A:
	T = S
	goto B
}
func Fn1935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bB, d, ax, bC, R, bD, D, bE, E, bF, ay, F, bG, S, l int32
	var az, aA, aB, aC, T, aD, aE, aF, U, aG, aH, bH, u, n, aI, e int32
	var V, v, h, aJ, bI, bJ, bK, bL, bM, bN, bO, bP, j, aK, o, bQ int32
	var aL, W, bR, aM, X, bS, aN, Y, bT, aO, Z, bU, aP, aa, bV, aQ int32
	var aR, bW, ab, aS, bX, aT, aU, G, bY, ac, bZ, b0, ad, b1, b2, aV int32
	var c, b3, aW, w, ae, b4, aX, b5, H, b6, I, b7, aY, J, b8, af int32
	var p, aZ, a0, a1, a2, ag, a3, a4, a5, ah, a6, a7, b9, x, K, a8 int32
	var f, ai, y, i, a9, ca, cb, cc, cd, ce, cf, cg, ch, k, ba, q int32
	var ci, bb, aj, cj, bc, ak, ck, bd, al, cl, be, am, cm, bf, an, cn int32
	var bg, bh, co, ao, bi, cp, bj, bk, L, cq, ap, cr, cs, aq, ct, bl int32
	var cu, cv, cw, ar, as, cx, cy, bm, bn, z, cz, cA, r, cB, N, cC int32
	var O, cD, bo, P, cE, at, s, bp, bq, br, bs, au, bt, bu, bv, av int32
	var bw, bx, cF, A, t, B, cG, by, cH, cI, cJ, cK, cL, g, cM, aw int32
	var cN, cO, cP, bz, cQ, bA, cR, cS, cT, cU, cV, cW, C int32
	_ = cO
	Q = 0
	bB = m.G0
	d = bB - 32
	m.G0 = d
	if l2 != 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, _consts[47]))
	if R == 0 {
		C = Q
		goto b
	}
	if l0&3 == 0 {
		l = l0
		goto c
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bD == 0 {
		goto C
	}
	D = l0 + 1
	if D&3 == 0 {
		l = D
		goto c
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bE == 0 {
		u = D
		goto d
	}
	E = l0 + 2
	if E&3 == 0 {
		l = E
		goto c
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bF == 0 {
		u = E
		goto d
	}
	ay = 3
	F = l0 + ay
	if F&ay == 0 {
		l = F
		goto c
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bG == 0 {
		u = F
		goto d
	}
	S = l0 + 4
	if S&3 != 0 {
		u = S
		goto d
	}
	l = S
c:
	az = l - 5
	aA = l - 4
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 4
	aC = az + aB
	T = aA + aB
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = -2139062144
	if (16843008-aD|aD)&aE == aE {
		az = aC
		aA = T
		goto D
	}
	aF = aC
	U = T
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 1
	aH = aF + aG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bH != 0 {
		aF = aH
		U = U + aG
		goto E
	}
	u = aH
d:
	n = u - l0
F:
	aI = 0
	e = 5381
	V = aI
	v = aI
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = l0 + V
	aJ = n + v
	if 8 <= uint32(aJ) {
		goto H
	}
	o = l0 - v
	switch aJ - 1 {
	case 0:
		goto I
	case 1:
		aP = e
		aa = o
		goto m
	case 2:
		goto J
	case 3:
		aN = e
		Y = o
		goto n
	case 4:
		goto K
	case 5:
		aL = e
		W = o
		goto o
	case 6:
		goto L
	default:
		ab = e
	}
M:
	aS = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	aT = aS + (bX|ab)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU == -1 {
		goto O
	}
	G = aU + aS
	bY = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bY != ab|-2147483648 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ac == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if bZ != n {
		goto i
	}
	m.StepsLeft = b - 1
	b0 = Fn6380(m, ac+16, l0, n)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		ad = G
		goto p
	}
i:
	aT = G + 12
	goto N
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return C
B:
	ax = 0
	m.StepsLeft = b - 1
	Fn6150(m, ax, 2, 8461241, ax)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC == 0 {
		C = Q
		goto b
	}
a:
	m.StepsLeft = b
	return 0
j:
	as = d + 16
	m.StepsLeft = b - 1
	cx = Fn707(m, as, ar)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == -1 {
		C = Q
		goto b
	}
	bm = 0
	bn = 2
	m.StepsLeft = b - 1
	z = Fn1347(m, 9221408, bm, bm, bn, bn)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = m.G0
	r = cA - 16
	m.G0 = r
	if l0&3 == 0 {
		s = l0
		goto e
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cB == 0 {
		goto P
	}
	N = l0 + 1
	if N&3 == 0 {
		s = N
		goto e
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cC == 0 {
		A = N
		goto f
	}
	O = l0 + 2
	if O&3 == 0 {
		s = O
		goto e
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cD == 0 {
		A = O
		goto f
	}
	bo = 3
	P = l0 + bo
	if P&bo == 0 {
		s = P
		goto e
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cE == 0 {
		A = P
		goto f
	}
	at = l0 + 4
	if at&3 != 0 {
		A = at
		goto f
	}
	s = at
e:
	bp = s - 5
	bq = s - 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 4
	bs = bp + br
	au = bq + br
	bt = *(*int32)(unsafe.Add(a, uint32(au)))
	bu = -2139062144
	if (16843008-bt|bt)&bu == bu {
		bp = bs
		bq = au
		goto Q
	}
	bv = bs
	av = au
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 1
	bx = bv + bw
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cF != 0 {
		bv = bx
		av = av + bw
		goto R
	}
	A = bx
f:
	t = A - l0
S:
	m.StepsLeft = b - 1
	B = Fn4873(m, t&-8+24)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	by = B + 16
	if t != 0 {
		goto T
	}
U:
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(t+by))) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	m.StepsLeft = b - 1
	Fn726(m, as, 8486414, 10, r)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, r)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	m.G0 = r + 16
	if l1 != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn727(m, d+16, 8422108, 6)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
W:
	m.StepsLeft = b - 1
	g = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 7310575183467867759
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	cN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	cO = Fn3109(m, cN, g, d, aw, aw)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bz&64 != 0 {
		goto k
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	bA = cQ - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto k
	}
	if bz&128 != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
k:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch cS {
	case 0:
		goto Y
	default:
	case 2:
		goto Z
	}
	m.StepsLeft = b - 1
	Fn4547(m, d)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 776
	cW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cW
	C = z
	goto b
C:
	n = 0
	goto F
aa:
	if ad != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	b2 = Fn6393(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aV = Fn6381(m, l0, 46, b2+1)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	c = Fn4876(m, n, 1, 3)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aW = n + 1
	if aW != 0 {
		goto ad
	}
ae:
	w = c + (aV - l0)
	ae = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ar = ae
	goto j
H:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(h+7))))
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(h+6))))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(h+5))))
	bL = int32(*(*int8)(unsafe.Add(a, uint32(h+4))))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(h+3))))
	bN = int32(*(*int8)(unsafe.Add(a, uint32(h+2))))
	bO = int32(*(*int8)(unsafe.Add(a, uint32(h+1))))
	bP = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	j = 33
	aK = 8
	e = bI + (bJ+(bK+(bL+(bM+(bN+(bO+(bP+e*j)*j)*j)*j)*j)*j)*j)*j
	V = V + aK
	v = v - aK
	goto G
r:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	ab = bW + aQ*33
	goto M
m:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aQ = bV + aP*33
	aR = aa + 1
	goto r
s:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aP = bU + aO*33
	aa = Z + 1
	goto m
n:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aO = bT + aN*33
	Z = Y + 1
	goto s
t:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aN = bS + aM*33
	Y = X + 1
	goto n
o:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	aM = bR + aL*33
	X = W + 1
	goto t
L:
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	aL = bQ + e*33
	W = l0 - v + 1
	goto o
I:
	aQ = e
	aR = o
	goto r
J:
	aO = e
	Z = o
	goto s
K:
	aM = e
	X = o
	goto t
p:
	goto aa
O:
	ad = 0
	goto p
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ar = b1
	goto j
ac:
	ar = 0
	goto j
ad:
	base.MemoryCopy(m, c, l0, aW)
	goto ae
af:
	b4 = 42
	*(*uint16)(unsafe.Add(a, uint32(w)+1)) = uint16(b4)
	aX = *(*int32)(unsafe.Add(a, _consts[47]))
	if c&3 == 0 {
		p = c
		goto g
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b5 == 0 {
		goto ag
	}
	H = c + 1
	if H&3 == 0 {
		p = H
		goto g
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if b6 == 0 {
		x = H
		goto h
	}
	I = c + 2
	if I&3 == 0 {
		p = I
		goto g
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if b7 == 0 {
		x = I
		goto h
	}
	aY = 3
	J = c + aY
	if J&aY == 0 {
		p = J
		goto g
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if b8 == 0 {
		x = J
		goto h
	}
	af = c + 4
	if af&3 != 0 {
		x = af
		goto h
	}
	p = af
g:
	aZ = p - 5
	a0 = p - 4
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 4
	a2 = aZ + a1
	ag = a0 + a1
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a4 = -2139062144
	if (16843008-a3|a3)&a4 == a4 {
		aZ = a2
		a0 = ag
		goto ah
	}
	a5 = a2
	ah = ag
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 1
	a7 = a5 + a6
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if b9 != 0 {
		a5 = a7
		ah = ah + a6
		goto ai
	}
	x = a7
h:
	K = x - c
aj:
	a8 = 0
	f = 5381
	ai = a8
	y = a8
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = c + ai
	a9 = K + y
	if 8 <= uint32(a9) {
		goto al
	}
	q = c - y
	switch a9 - 1 {
	case 0:
		goto am
	case 1:
		bf = f
		an = q
		goto u
	case 2:
		goto an
	case 3:
		bd = f
		al = q
		goto v
	case 4:
		goto ao
	case 5:
		bb = f
		aj = q
		goto w
	case 6:
		goto ap
	default:
		ao = f
	}
aq:
	bi = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	bj = bi + (cp|ao)<<2
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk == -1 {
		goto as
	}
	L = bk + bi
	cq = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if cq != ao|-2147483648 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ap == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if cr != K {
		goto l
	}
	m.StepsLeft = b - 1
	cs = Fn6380(m, ap+16, c, K)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		aq = L
		goto x
	}
l:
	bj = L + 12
	goto ar
ag:
	K = 0
	goto aj
at:
	if aq != 0 {
		goto au
	}
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bl)
	m.StepsLeft = b - 1
	cu = Fn6393(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cv = Fn6381(m, c, 46, cu+1)
	a = m.M
	b = m.StepsLeft
	w = cv
	ae = bl
	goto q
al:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(i+7))))
	cb = int32(*(*int8)(unsafe.Add(a, uint32(i+6))))
	cc = int32(*(*int8)(unsafe.Add(a, uint32(i+5))))
	cd = int32(*(*int8)(unsafe.Add(a, uint32(i+4))))
	ce = int32(*(*int8)(unsafe.Add(a, uint32(i+3))))
	cf = int32(*(*int8)(unsafe.Add(a, uint32(i+2))))
	cg = int32(*(*int8)(unsafe.Add(a, uint32(i+1))))
	ch = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	k = 33
	ba = 8
	f = ca + (cb+(cc+(cd+(ce+(cf+(cg+(ch+f*k)*k)*k)*k)*k)*k)*k)*k
	ai = ai + ba
	y = y - ba
	goto ak
y:
	co = int32(*(*int8)(unsafe.Add(a, uint32(bh))))
	ao = co + bg*33
	goto aq
u:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	bg = cn + bf*33
	bh = an + 1
	goto y
z:
	cm = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	bf = cm + be*33
	an = am + 1
	goto u
v:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	be = cl + bd*33
	am = al + 1
	goto z
A:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	bd = ck + bc*33
	al = ak + 1
	goto v
w:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	bc = cj + bb*33
	ak = aj + 1
	goto A
ap:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	bb = ci + f*33
	aj = c - y + 1
	goto w
am:
	bg = f
	bh = q
	goto y
an:
	be = f
	am = q
	goto z
ao:
	bc = f
	ak = q
	goto A
x:
	goto at
as:
	aq = 0
	goto x
au:
	ct = *(*int32)(unsafe.Add(a, uint32(aq)))
	w = 0
	ae = ct
	goto q
P:
	t = 0
	goto S
T:
	base.MemoryCopy(m, by, l0, t)
	goto U
V:
	m.StepsLeft = b - 1
	Fn726(m, as, 8422108, 6, l1)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto k
Z:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	m.StepsLeft = b - 1
	Fn1348(m, z)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, d+16)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	C = 0
	goto b
}
func Fn1987(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Y, n, C, D, E, Z, h, g, aa, ab, o, ac, F, G, s int32
	var t, H, I, ad, ae, J, p, K, q, L, af, u, N, ag, v, w int32
	var x, y, z, ah, k, O, l, ai, P, aj, ak, al, i, c, am, an int32
	var ao, A, Q, ap, R, B, S, aq, ar, e, as, at, T, au, av, aw int32
	var ax, ay, az, aA, aB, aC, f, U, d, r, V, aD, W, aE, aF, aG int32
	var aH, aI, X, aJ, aK int32
	_, _ = au, aH
	j = 0
	Y = m.G0
	n = Y - 16
	m.G0 = n
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(C) {
		goto q
	}
	if C == 0 {
		k = j
		goto d
	}
	h = l0 + 48
	g = *(*int32)(unsafe.Add(a, _consts[48]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa == 8 {
		goto r
	}
	u = g
s:
	N = 1
	if u == 0 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = 3
	w = 0
	x = h
	y = N
	z = ag + 16
j:
	m.StepsLeft = b - 1
	Fn661(m, v, y, z, w, x)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	m.G0 = n + 16
	m.StepsLeft = b
	return
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = O - 16
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if ai != 0 {
		goto u
	}
	if k != 0 {
		goto v
	}
	i = -1
w:
	m.StepsLeft = b - 1
	c = Fn4880(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c != 0 {
		goto x
	}
y:
	if c == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[49]))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if i != -1 {
		goto z
	}
	if Q&1 == 0 {
		goto g
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	e = c
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	if e == 0 {
		goto C
	}
	if e == 0 {
		r = -1
		goto h
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aw&1 != 0 {
		r = 0
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto D
	}
	f = *(*int32)(unsafe.Add(a, _consts[51]))
	switch f {
	case 0:
		U = f
		goto l
	case 1, 3, 4, 5, 7:
		goto c
	case 2:
		goto m
	case 6:
		goto E
	case 8:
		goto n
	default:
	}
	switch f - 27 {
	case 0:
		goto F
	case 1:
		goto n
	case 2, 3, 4, 5:
		goto c
	case 6:
		goto o
	default:
	}
	switch f - 41 {
	case 0:
		goto o
	case 1, 2:
		goto c
	case 3:
		goto G
	default:
	}
	switch f - 48 {
	case 0:
		goto H
	case 1, 2, 3:
		goto c
	case 4:
		goto p
	default:
	}
	if f == 20 {
		goto I
	}
	if f == 58 {
		goto p
	}
	if f == 63 {
		goto m
	}
	if f != 73 {
		goto c
	}
	d = 6
b:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	r = -1
h:
	if r != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	X = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O-12))) = X
	m.StepsLeft = b - 1
	Fn4405(m, X, 8, 131, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto e
q:
	D = 1
	E = 0
	m.StepsLeft = b - 1
	Fn660(m, E, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		v = D
		w = E
		x = j
		y = j
		z = j
		goto j
	}
a:
	m.StepsLeft = b
	return
r:
	if g == 0 {
		k = h
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if o == g {
		k = h
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ac&1 != 0 {
		goto K
	}
	J = o
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(p == g)
	if p == g {
		q = K
		goto i
	}
	if p != 0 {
		J = p
		goto L
	}
	q = K
i:
	L = q
M:
	if L != 0 {
		k = h
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[48]))
	u = af
	goto s
K:
	F = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if F == 0 {
		goto N
	}
	G = F + 1
	s = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = G - 1
	H = 0
	I = base.B2i32(t != H)
	if t == H {
		q = I
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+288))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+s)))
	if ae != g {
		G = t
		s = s + 4
		goto O
	}
	q = I
	goto i
N:
	L = 0
	goto M
t:
	v = 9
	w = 18
	x = h
	y = N
	z = j
	goto j
u:
	P = 0
	m.StepsLeft = b - 1
	Fn4371(m, P, 8503214, P)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
v:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	al = *(*int32)(unsafe.Add(a, uint32(ak-8)))
	i = al - 2
	goto w
x:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ao = an & 249
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ao)
	goto y
f:
	e = 0
	goto B
k:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aq&2 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto k
z:
	if Q&1 == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[52]))
	R = 0
	B = R
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 1
	if (B|base.B2i32(ap == i)&base.B2i32(A != R))&S == 0 {
		B = S
		goto Q
	}
	if B&1 == 0 {
		goto A
	}
	goto g
P:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto f
C:
	as = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(i) <= 4 {
		goto R
	}
	T = 8446134
S:
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	m.StepsLeft = b - 1
	au = Fn519(m, as, 0, 8489784, n)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
R:
	at = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[54])))
	T = at
	goto S
D:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aC = aB | 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aC)
	r = 0
	goto h
l:
	d = U
	goto b
c:
	U = 1
	goto l
p:
	d = 11
	goto b
E:
	d = 10
	goto b
o:
	d = 9
	goto b
m:
	d = 8
	goto b
F:
	d = 7
	goto b
G:
	d = 5
	goto b
I:
	d = 4
	goto b
n:
	d = 3
	goto b
H:
	d = 2
	goto b
J:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if V == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = aD
U:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn1954(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	aG = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	aH = Fn498(m, aG, 8398386, W)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
T:
	W = 3
	goto U
}
func Fn2011(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var T, e, K, L, U, V, W, X, Y, Z, aa, ab, ac, N, l, n int32
	var o, p, q, r, s, t, w, f, O, u, g, x, c, y, v, z int32
	var d, A, h, B, i, C, j, D, E, F, G, H, ad, ae, P, k int32
	var af, ag, I, Q, J, R, S int32
	T = m.G0
	e = T - 256
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = K + l1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = L
	if uint32(L) < uint32(K) {
		U = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		*(*int32)(unsafe.Add(a, uint32(l2)+36)) = U + 1
	} else {
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = l0
	l = V
	n = W
	o = X
	p = Y
	q = Z
	r = aa
	s = ab
	t = ac
	w = int32(uint32(l1) >> 2)
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if w != 0 {
			f = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				O = N + f
				if f == 64 {
					break
				}
				R = *(*int32)(unsafe.Add(a, uint32(O)))
				S = 16711935
				*(*int32)(unsafe.Add(a, uint32(f+e))) = base.I32_rotr(R&S, int32(8)) | base.I32_rotr(R, int32(24))&S
				f = f + 4
				continue
				break
			}
			u = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if u == 192 {
					break
				}
				k = u + e
				af = *(*int32)(unsafe.Add(a, uint32(k)))
				ag = *(*int32)(unsafe.Add(a, uint32(k+36)))
				I = *(*int32)(unsafe.Add(a, uint32(k+56)))
				Q = 4
				J = *(*int32)(unsafe.Add(a, uint32(k+Q)))
				*(*int32)(unsafe.Add(a, uint32(k - -64))) = af + (ag + (base.I32_rotl(I, int32(15)) ^ base.I32_rotl(I, int32(13)) ^ int32(uint32(I)>>10))) + (base.I32_rotl(J, int32(25)) ^ base.I32_rotl(J, int32(14)) ^ int32(uint32(J)>>3))
				u = u + Q
				continue
				break
			}
			x = 0
			y = p
			z = o
			A = t
			B = s
			C = r
			D = n
			F = l
			H = q
			g = x
			c = y
			v = z
			d = A
			h = B
			i = C
			j = D
			E = F
			G = H
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if g != 256 {
					ad = *(*int32)(unsafe.Add(a, uint32(g+e)))
					ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
					P = ad + (ae + ((v^j)&c ^ j + E + (base.I32_rotl(c, int32(26)) ^ base.I32_rotl(c, int32(21)) ^ base.I32_rotl(c, int32(7)))))
					x = g + 4
					y = P + G
					z = c
					A = base.I32_rotl(d, int32(30)) ^ base.I32_rotl(d, int32(19)) ^ base.I32_rotl(d, int32(10)) + (h&i ^ d&(h^i)) + P
					B = d
					C = h
					D = v
					F = j
					H = i
					g = x
					c = y
					v = z
					d = A
					h = B
					i = C
					j = D
					E = F
					G = H
					continue
				}
				break
				break
			}
			N = O
			l = l + E
			n = j + n
			o = v + o
			p = c + p
			q = q + G
			r = i + r
			s = h + s
			t = d + t
			w = w - 16
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	m.G0 = e + 256
	m.StepsLeft = b
	return
}
func Fn2112(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, aS, aT, q, c, ae, cL, fG, fH, fI, fJ, fK, fL, fM, fN, D int32
	var cM, R, fO, cN, aU, fP, cO, aV, fQ, cP, aW, fR, cQ, aX, fS, cR int32
	var aY, fT, cS, cT, fU, aZ, cU, fV, cV, cW, aE, fW, a0, fX, fY, af int32
	var fZ, f0, f1, f2, cX, a1, a2, cY, r, d, ag, cZ, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, E, c0, S, gb, c1, a3, gc, c2, a4, gd, c3, a5 int32
	var ge, c4, a6, gf, c5, a7, gg, c6, c7, gh, a8, c8, gi, c9, da, aF int32
	var gj, a9, gk, gl, ah, gm, gn, gp, gq, db, ba, bb, dc, s, e, ai int32
	var dd, gr, gs, gt, gu, gv, gw, gx, gy, F, de, T, gz, df, bc, gA int32
	var dg, bd, gB, dh, be, gC, di, bf, gD, dj, bg, gE, dk, dl, gF, bh int32
	var dm, gG, dn, do, aG, gH, bi, gI, gJ, aj, gK, gL, gM, gN, dp, bj int32
	var bk, dq, t, f, ak, dr, gO, gP, gQ, gR, gS, gT, gU, gV, G, ds int32
	var U, gW, dt, bl, gX, du, bm, gY, dv, bn, gZ, dw, bo, g0, dx, bp int32
	var g1, dy, dz, g2, bq, dA, g3, dB, dC, aH, g4, br, g5, g6, al, g7 int32
	var g8, g9, ha, dD, bs, bt, dE, u, g, am, dF, hb, hc, hd, he, hf int32
	var hg, hh, hi, H, dG, V, hj, dH, bu, hk, dI, bv, hl, dJ, bw, hm int32
	var dK, bx, hn, dL, by, ho, dM, dN, hp, bz, dO, hq, dP, dQ, aI, hr int32
	var bA, hs, ht, an, hu, hv, hw, hx, dR, bB, bC, dS, v, h, ao, dT int32
	var hy, hz, hA, hB, hC, hD, hE, hF, I, dU, W, hG, dV, bD, hH, dW int32
	var bE, hI, dX, bF, hJ, dY, bG, hK, dZ, bH, hL, d0, d1, hM, bI, d2 int32
	var hN, d3, d4, aJ, hO, bJ, hP, hQ, ap, hR, hS, hT, hU, d5, bK, bL int32
	var d6, w, i, aq, d7, hV, hW, hX, hY, hZ, h0, h1, h2, J, d8, X int32
	var h3, d9, bM, h4, ea, bN, h5, eb, bO, h6, ec, bP, h7, ed, bQ, h8 int32
	var ee, ef, h9, bR, eg, ia, eh, ei, aK, ib, bS, ic, id, ar, ie, ig int32
	var ih, ii, ej, bT, bU, ek, x, j, as, el, ij, ik, il, im, in, io int32
	var ip, iq, K, em, Y, ir, en, bV, is, eo, bW, it, ep, bX, iu, eq int32
	var bY, iv, er, bZ, iw, es, et, ix, b0, eu, iy, ev, ew, aL, iz, b1 int32
	var iA, iB, at, iC, iD, iE, iF, ex, b2, b3, ey, y, k, au, ez, iG int32
	var iH, iI, iJ, iK, iL, iM, iN, L, eA, Z, iO, eB, b4, iP, eC, b5 int32
	var iQ, eD, b6, iR, eE, b7, iS, eF, b8, iT, eG, eH, iU, b9, eI, iV int32
	var eJ, eK, aM, iW, ca, iX, iY, av, iZ, i0, i1, i2, eL, cb, cc, eM int32
	var z, l, aw, eN, i3, i4, i5, i6, i7, i8, i9, ja, N, eO, aa, jb int32
	var eP, cd, jc, eQ, ce, jd, eR, cf, je, eS, cg, jf, eT, ch, jg, eU int32
	var eV, jh, ci, eW, ji, eX, eY, aN, jj, cj, jk, jl, ax, jm, jn, jo int32
	var jp, eZ, ck, cl, e0, A, n, ay, e1, jq, jr, js, jt, ju, jv, jw int32
	var jx, O, e2, ab, jy, e3, cm, jz, e4, cn, jA, e5, co, jB, e6, cp int32
	var jC, e7, cq, jD, e8, e9, jE, cr, fa, jF, fb, fc, aO, jG, cs, jH int32
	var jI, az, jJ, jK, jL, jM, fd, ct, cu, fe, B, o, aA, ff, jN, jO int32
	var jP, jQ, jR, jS, jT, jU, P, fg, ac, jV, fh, cv, jW, fi, cw, jX int32
	var fj, cx, jY, fk, cy, jZ, fl, cz, j0, fm, fn, j1, cA, fo, j2, fp int32
	var fq, aP, j3, cB, j4, j5, aB, j6, j7, j8, j9, fr, cC, cD, fs, C int32
	var p, aC, ft, ka, kb, kc, kd, ke, kf, kg, kh, Q, fu, ad, ki, fv int32
	var cE, kj, fw, cF, kk, fx, cG, kl, fy, cH, km, fz, cI, kn, fA, fB int32
	var ko, cJ, fC, kp, fD, fE, aQ, kq, cK, kr, ks, aD, kt, ku, kv, kw int32
	var fF int32
	aR = 0
	base.MemoryFill(m, l1, aR, int32(144))
	aS = 8397192
	aT = 3
	q = 5381
	c = aR
	ae = aR
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = aT + ae
	if 8 <= uint32(cL) {
		goto a2
	}
	R = aS - ae
	switch cL - 1 {
	case 0:
		goto a3
	case 1:
		cR = q
		aY = R
		goto o
	case 2:
		goto a4
	case 3:
		cP = q
		aW = R
		goto p
	case 4:
		goto a5
	case 5:
		cN = q
		aU = R
		goto q
	case 6:
		goto a6
	default:
		aZ = q
	}
a7:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cV = cU + (fV|aZ)<<2
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	if cW == -1 {
		goto a9
	}
	aE = cW + cU
	fW = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if fW != aZ|-2147483648 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if a0 == 0 {
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if fX != aT {
		goto b
	}
	m.StepsLeft = b - 1
	fY = Fn6380(m, a0+16, aS, aT)
	a = m.M
	b = m.StepsLeft
	if fY == 0 {
		af = aE
		goto r
	}
b:
	cV = aE + 12
	goto a8
ba:
	if af != 0 {
		goto bb
	}
bc:
	a1 = 8446618
	a2 = 3
	cY = 0
	r = 5381
	d = cY
	ag = cY
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = a2 + ag
	if 8 <= uint32(cZ) {
		goto be
	}
	S = a1 - ag
	switch cZ - 1 {
	case 0:
		goto bf
	case 1:
		c5 = r
		a7 = S
		goto s
	case 2:
		goto bg
	case 3:
		c3 = r
		a5 = S
		goto t
	case 4:
		goto bh
	case 5:
		c1 = r
		a3 = S
		goto u
	case 6:
		goto bi
	default:
		a8 = r
	}
bj:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c9 = c8 + (gi|a8)<<2
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if da == -1 {
		goto bl
	}
	aF = da + c8
	gj = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if gj != a8|-2147483648 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if a9 == 0 {
		goto c
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if gk != a2 {
		goto c
	}
	m.StepsLeft = b - 1
	gl = Fn6380(m, a9+16, a1, a2)
	a = m.M
	b = m.StepsLeft
	if gl == 0 {
		ah = aF
		goto v
	}
c:
	c9 = aF + 12
	goto bk
a2:
	fG = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	fH = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	fI = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))))
	fK = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))))
	fL = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
	fM = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))))
	fN = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	D = 33
	cM = 8
	q = fG + (fH+(fI+(fJ+(fK+(fL+(fM+(fN+q*D)*D)*D)*D)*D)*D)*D)*D
	c = c + cM
	ae = ae - cM
	goto a1
w:
	fU = int32(*(*int8)(unsafe.Add(a, uint32(cT))))
	aZ = fU + cS*33
	goto a7
o:
	fT = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	cS = fT + cR*33
	cT = aY + 1
	goto w
x:
	fS = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	cR = fS + cQ*33
	aY = aX + 1
	goto o
p:
	fR = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	cQ = fR + cP*33
	aX = aW + 1
	goto x
y:
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	cP = fQ + cO*33
	aW = aV + 1
	goto p
q:
	fP = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	cO = fP + cN*33
	aV = aU + 1
	goto y
a6:
	fO = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	cN = fO + q*33
	aU = aS - ae + 1
	goto q
a3:
	cS = q
	cT = R
	goto w
a4:
	cQ = q
	aX = R
	goto x
a5:
	cO = q
	aV = R
	goto y
r:
	goto ba
a9:
	af = 0
	goto r
bb:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if fZ == 4 {
		goto bm
	}
	m.StepsLeft = b - 1
	f1 = Fn4559(m, af, 0)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	cX = f1
bn:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_s(cX)
	goto bc
bm:
	f0 = *(*int32)(unsafe.Add(a, uint32(af)))
	cX = f0
	goto bn
a:
	m.StepsLeft = b
	return
bo:
	if ah != 0 {
		goto bp
	}
bq:
	ba = 8492333
	bb = 4
	dc = 0
	s = 5381
	e = dc
	ai = dc
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = bb + ai
	if 8 <= uint32(dd) {
		goto bs
	}
	T = ba - ai
	switch dd - 1 {
	case 0:
		goto bt
	case 1:
		dj = s
		bg = T
		goto z
	case 2:
		goto bu
	case 3:
		dh = s
		be = T
		goto A
	case 4:
		goto bv
	case 5:
		df = s
		bc = T
		goto B
	case 6:
		goto bw
	default:
		bh = s
	}
bx:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dn = dm + (gG|bh)<<2
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if do == -1 {
		goto bz
	}
	aG = do + dm
	gH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if gH != bh|-2147483648 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if bi == 0 {
		goto d
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if gI != bb {
		goto d
	}
	m.StepsLeft = b - 1
	gJ = Fn6380(m, bi+16, ba, bb)
	a = m.M
	b = m.StepsLeft
	if gJ == 0 {
		aj = aG
		goto C
	}
d:
	dn = aG + 12
	goto by
be:
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))))
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))))
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))))
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))))
	f7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))))
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))))
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))))
	ga = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))))
	E = 33
	c0 = 8
	r = f3 + (f4+(f5+(f6+(f7+(f8+(f9+(ga+r*E)*E)*E)*E)*E)*E)*E)*E
	d = d + c0
	ag = ag - c0
	goto bd
D:
	gh = int32(*(*int8)(unsafe.Add(a, uint32(c7))))
	a8 = gh + c6*33
	goto bj
s:
	gg = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	c6 = gg + c5*33
	c7 = a7 + 1
	goto D
E:
	gf = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	c5 = gf + c4*33
	a7 = a6 + 1
	goto s
t:
	ge = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	c4 = ge + c3*33
	a6 = a5 + 1
	goto E
F:
	gd = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	c3 = gd + c2*33
	a5 = a4 + 1
	goto t
u:
	gc = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	c2 = gc + c1*33
	a4 = a3 + 1
	goto F
bi:
	gb = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))))
	c1 = gb + r*33
	a3 = a1 - ag + 1
	goto u
bf:
	c6 = r
	c7 = S
	goto D
bg:
	c4 = r
	a6 = S
	goto E
bh:
	c2 = r
	a4 = S
	goto F
v:
	goto bo
bl:
	ah = 0
	goto v
bp:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if gm == 4 {
		goto bA
	}
	m.StepsLeft = b - 1
	gp = Fn4559(m, ah, 0)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	db = gp
bB:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_s(db)
	goto bq
bA:
	gn = *(*int32)(unsafe.Add(a, uint32(ah)))
	db = gn
	goto bB
bC:
	if aj != 0 {
		goto bD
	}
bE:
	bj = 8466108
	bk = 5
	dq = 0
	t = 5381
	f = dq
	ak = dq
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = bk + ak
	if 8 <= uint32(dr) {
		goto bG
	}
	U = bj - ak
	switch dr - 1 {
	case 0:
		goto bH
	case 1:
		dx = t
		bp = U
		goto G
	case 2:
		goto bI
	case 3:
		dv = t
		bn = U
		goto H
	case 4:
		goto bJ
	case 5:
		dt = t
		bl = U
		goto I
	case 6:
		goto bK
	default:
		bq = t
	}
bL:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dB = dA + (g3|bq)<<2
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dC == -1 {
		goto bN
	}
	aH = dC + dA
	g4 = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if g4 != bq|-2147483648 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if br == 0 {
		goto e
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if g5 != bk {
		goto e
	}
	m.StepsLeft = b - 1
	g6 = Fn6380(m, br+16, bj, bk)
	a = m.M
	b = m.StepsLeft
	if g6 == 0 {
		al = aH
		goto J
	}
e:
	dB = aH + 12
	goto bM
bs:
	gr = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[73]))))
	gs = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[74]))))
	gt = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[75]))))
	gu = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))))
	gv = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[77]))))
	gw = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[78]))))
	gx = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[79]))))
	gy = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))))
	F = 33
	de = 8
	s = gr + (gs+(gt+(gu+(gv+(gw+(gx+(gy+s*F)*F)*F)*F)*F)*F)*F)*F
	e = e + de
	ai = ai - de
	goto br
K:
	gF = int32(*(*int8)(unsafe.Add(a, uint32(dl))))
	bh = gF + dk*33
	goto bx
z:
	gE = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	dk = gE + dj*33
	dl = bg + 1
	goto K
L:
	gD = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	dj = gD + di*33
	bg = bf + 1
	goto z
A:
	gC = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	di = gC + dh*33
	bf = be + 1
	goto L
M:
	gB = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	dh = gB + dg*33
	be = bd + 1
	goto A
B:
	gA = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	dg = gA + df*33
	bd = bc + 1
	goto M
bw:
	gz = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))))
	df = gz + s*33
	bc = ba - ai + 1
	goto B
bt:
	dk = s
	dl = T
	goto K
bu:
	di = s
	bf = T
	goto L
bv:
	dg = s
	bd = T
	goto M
C:
	goto bC
bz:
	aj = 0
	goto C
bD:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if gK == 4 {
		goto bO
	}
	m.StepsLeft = b - 1
	gM = Fn4559(m, aj, 0)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	dp = gM
bP:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = dp
	goto bE
bO:
	gL = *(*int32)(unsafe.Add(a, uint32(aj)))
	dp = gL
	goto bP
bQ:
	if al != 0 {
		goto bR
	}
bS:
	bs = 8499664
	bt = 3
	dE = 0
	u = 5381
	g = dE
	am = dE
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = bt + am
	if 8 <= uint32(dF) {
		goto bU
	}
	V = bs - am
	switch dF - 1 {
	case 0:
		goto bV
	case 1:
		dL = u
		by = V
		goto N
	case 2:
		goto bW
	case 3:
		dJ = u
		bw = V
		goto O
	case 4:
		goto bX
	case 5:
		dH = u
		bu = V
		goto P
	case 6:
		goto bY
	default:
		bz = u
	}
bZ:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dP = dO + (hq|bz)<<2
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if dQ == -1 {
		goto b1
	}
	aI = dQ + dO
	hr = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if hr != bz|-2147483648 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if bA == 0 {
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if hs != bt {
		goto f
	}
	m.StepsLeft = b - 1
	ht = Fn6380(m, bA+16, bs, bt)
	a = m.M
	b = m.StepsLeft
	if ht == 0 {
		an = aI
		goto Q
	}
f:
	dP = aI + 12
	goto b0
bG:
	gO = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))))
	gP = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[82]))))
	gQ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[83]))))
	gR = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))))
	gS = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[85]))))
	gT = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[86]))))
	gU = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[87]))))
	gV = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))))
	G = 33
	ds = 8
	t = gO + (gP+(gQ+(gR+(gS+(gT+(gU+(gV+t*G)*G)*G)*G)*G)*G)*G)*G
	f = f + ds
	ak = ak - ds
	goto bF
R:
	g2 = int32(*(*int8)(unsafe.Add(a, uint32(dz))))
	bq = g2 + dy*33
	goto bL
G:
	g1 = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	dy = g1 + dx*33
	dz = bp + 1
	goto R
S:
	g0 = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	dx = g0 + dw*33
	bp = bo + 1
	goto G
H:
	gZ = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	dw = gZ + dv*33
	bo = bn + 1
	goto S
T:
	gY = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	dv = gY + du*33
	bn = bm + 1
	goto H
I:
	gX = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	du = gX + dt*33
	bm = bl + 1
	goto T
bK:
	gW = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))))
	dt = gW + t*33
	bl = bj - ak + 1
	goto I
bH:
	dy = t
	dz = U
	goto R
bI:
	dw = t
	bo = U
	goto S
bJ:
	du = t
	bm = U
	goto T
J:
	goto bQ
bN:
	al = 0
	goto J
bR:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if g7 == 4 {
		goto b2
	}
	m.StepsLeft = b - 1
	g9 = Fn4559(m, al, 0)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dD = g9
b3:
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = base.I64_extend_i32_s(dD)
	goto bS
b2:
	g8 = *(*int32)(unsafe.Add(a, uint32(al)))
	dD = g8
	goto b3
b4:
	if an != 0 {
		goto b5
	}
b6:
	bB = 8500040
	bC = 3
	dS = 0
	v = 5381
	h = dS
	ao = dS
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = bC + ao
	if 8 <= uint32(dT) {
		goto b8
	}
	W = bB - ao
	switch dT - 1 {
	case 0:
		goto b9
	case 1:
		dZ = v
		bH = W
		goto U
	case 2:
		goto ca
	case 3:
		dX = v
		bF = W
		goto V
	case 4:
		goto cb
	case 5:
		dV = v
		bD = W
		goto W
	case 6:
		goto cc
	default:
		bI = v
	}
cd:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d3 = d2 + (hN|bI)<<2
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if d4 == -1 {
		goto cf
	}
	aJ = d4 + d2
	hO = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if hO != bI|-2147483648 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if bJ == 0 {
		goto g
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if hP != bC {
		goto g
	}
	m.StepsLeft = b - 1
	hQ = Fn6380(m, bJ+16, bB, bC)
	a = m.M
	b = m.StepsLeft
	if hQ == 0 {
		ap = aJ
		goto X
	}
g:
	d3 = aJ + 12
	goto ce
bU:
	hb = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[89]))))
	hc = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[90]))))
	hd = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[91]))))
	he = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[92]))))
	hf = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[93]))))
	hg = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[94]))))
	hh = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[95]))))
	hi = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[96]))))
	H = 33
	dG = 8
	u = hb + (hc+(hd+(he+(hf+(hg+(hh+(hi+u*H)*H)*H)*H)*H)*H)*H)*H
	g = g + dG
	am = am - dG
	goto bT
Y:
	hp = int32(*(*int8)(unsafe.Add(a, uint32(dN))))
	bz = hp + dM*33
	goto bZ
N:
	ho = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	dM = ho + dL*33
	dN = by + 1
	goto Y
Z:
	hn = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	dL = hn + dK*33
	by = bx + 1
	goto N
O:
	hm = int32(*(*int8)(unsafe.Add(a, uint32(bw))))
	dK = hm + dJ*33
	bx = bw + 1
	goto Z
aa:
	hl = int32(*(*int8)(unsafe.Add(a, uint32(bv))))
	dJ = hl + dI*33
	bw = bv + 1
	goto O
P:
	hk = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	dI = hk + dH*33
	bv = bu + 1
	goto aa
bY:
	hj = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[96]))))
	dH = hj + u*33
	bu = bs - am + 1
	goto P
bV:
	dM = u
	dN = V
	goto Y
bW:
	dK = u
	bx = V
	goto Z
bX:
	dI = u
	bv = V
	goto aa
Q:
	goto b4
b1:
	an = 0
	goto Q
b5:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if hu == 4 {
		goto cg
	}
	m.StepsLeft = b - 1
	hw = Fn4559(m, an, 0)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	dR = hw
ch:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = dR
	goto b6
cg:
	hv = *(*int32)(unsafe.Add(a, uint32(an)))
	dR = hv
	goto ch
ci:
	if ap != 0 {
		goto cj
	}
ck:
	bK = 8397191
	bL = 4
	d6 = 0
	w = 5381
	i = d6
	aq = d6
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = bL + aq
	if 8 <= uint32(d7) {
		goto cm
	}
	X = bK - aq
	switch d7 - 1 {
	case 0:
		goto cn
	case 1:
		ed = w
		bQ = X
		goto ab
	case 2:
		goto co
	case 3:
		eb = w
		bO = X
		goto ac
	case 4:
		goto cp
	case 5:
		d9 = w
		bM = X
		goto ad
	case 6:
		goto cq
	default:
		bR = w
	}
cr:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eh = eg + (ia|bR)<<2
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if ei == -1 {
		goto ct
	}
	aK = ei + eg
	ib = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if ib != bR|-2147483648 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if bS == 0 {
		goto h
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if ic != bL {
		goto h
	}
	m.StepsLeft = b - 1
	id = Fn6380(m, bS+16, bK, bL)
	a = m.M
	b = m.StepsLeft
	if id == 0 {
		ar = aK
		goto ae
	}
h:
	eh = aK + 12
	goto cs
b8:
	hy = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[97]))))
	hz = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[98]))))
	hA = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[99]))))
	hB = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[100]))))
	hC = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[101]))))
	hD = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[102]))))
	hE = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[103]))))
	hF = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[104]))))
	I = 33
	dU = 8
	v = hy + (hz+(hA+(hB+(hC+(hD+(hE+(hF+v*I)*I)*I)*I)*I)*I)*I)*I
	h = h + dU
	ao = ao - dU
	goto b7
af:
	hM = int32(*(*int8)(unsafe.Add(a, uint32(d1))))
	bI = hM + d0*33
	goto cd
U:
	hL = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	d0 = hL + dZ*33
	d1 = bH + 1
	goto af
ag:
	hK = int32(*(*int8)(unsafe.Add(a, uint32(bG))))
	dZ = hK + dY*33
	bH = bG + 1
	goto U
V:
	hJ = int32(*(*int8)(unsafe.Add(a, uint32(bF))))
	dY = hJ + dX*33
	bG = bF + 1
	goto ag
ah:
	hI = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	dX = hI + dW*33
	bF = bE + 1
	goto V
W:
	hH = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	dW = hH + dV*33
	bE = bD + 1
	goto ah
cc:
	hG = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[104]))))
	dV = hG + v*33
	bD = bB - ao + 1
	goto W
b9:
	d0 = v
	d1 = W
	goto af
ca:
	dY = v
	bG = W
	goto ag
cb:
	dW = v
	bE = W
	goto ah
X:
	goto ci
cf:
	ap = 0
	goto X
cj:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if hR == 4 {
		goto cu
	}
	m.StepsLeft = b - 1
	hT = Fn4559(m, ap, 0)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	d5 = hT
cv:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = d5
	goto ck
cu:
	hS = *(*int32)(unsafe.Add(a, uint32(ap)))
	d5 = hS
	goto cv
cw:
	if ar != 0 {
		goto cx
	}
cy:
	bT = 8475954
	bU = 4
	ek = 0
	x = 5381
	j = ek
	as = ek
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = bU + as
	if 8 <= uint32(el) {
		goto cA
	}
	Y = bT - as
	switch el - 1 {
	case 0:
		goto cB
	case 1:
		er = x
		bZ = Y
		goto ai
	case 2:
		goto cC
	case 3:
		ep = x
		bX = Y
		goto aj
	case 4:
		goto cD
	case 5:
		en = x
		bV = Y
		goto ak
	case 6:
		goto cE
	default:
		b0 = x
	}
cF:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ev = eu + (iy|b0)<<2
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if ew == -1 {
		goto cH
	}
	aL = ew + eu
	iz = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if iz != b0|-2147483648 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if b1 == 0 {
		goto i
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if iA != bU {
		goto i
	}
	m.StepsLeft = b - 1
	iB = Fn6380(m, b1+16, bT, bU)
	a = m.M
	b = m.StepsLeft
	if iB == 0 {
		at = aL
		goto al
	}
i:
	ev = aL + 12
	goto cG
cm:
	hV = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[58]))))
	hW = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[59]))))
	hX = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[60]))))
	hY = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[61]))))
	hZ = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[62]))))
	h0 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[63]))))
	h1 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[64]))))
	h2 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[105]))))
	J = 33
	d8 = 8
	w = hV + (hW+(hX+(hY+(hZ+(h0+(h1+(h2+w*J)*J)*J)*J)*J)*J)*J)*J
	i = i + d8
	aq = aq - d8
	goto cl
am:
	h9 = int32(*(*int8)(unsafe.Add(a, uint32(ef))))
	bR = h9 + ee*33
	goto cr
ab:
	h8 = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	ee = h8 + ed*33
	ef = bQ + 1
	goto am
an:
	h7 = int32(*(*int8)(unsafe.Add(a, uint32(bP))))
	ed = h7 + ec*33
	bQ = bP + 1
	goto ab
ac:
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	ec = h6 + eb*33
	bP = bO + 1
	goto an
ao:
	h5 = int32(*(*int8)(unsafe.Add(a, uint32(bN))))
	eb = h5 + ea*33
	bO = bN + 1
	goto ac
ad:
	h4 = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	ea = h4 + d9*33
	bN = bM + 1
	goto ao
cq:
	h3 = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[105]))))
	d9 = h3 + w*33
	bM = bK - aq + 1
	goto ad
cn:
	ee = w
	ef = X
	goto am
co:
	ec = w
	bP = X
	goto an
cp:
	ea = w
	bN = X
	goto ao
ae:
	goto cw
ct:
	ar = 0
	goto ae
cx:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if ie == 4 {
		goto cI
	}
	m.StepsLeft = b - 1
	ih = Fn4559(m, ar, 0)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ej = ih
cJ:
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = base.I64_extend_i32_s(ej)
	goto cy
cI:
	ig = *(*int32)(unsafe.Add(a, uint32(ar)))
	ej = ig
	goto cJ
cK:
	if at != 0 {
		goto cL
	}
cM:
	b2 = 8485796
	b3 = 5
	ey = 0
	y = 5381
	k = ey
	au = ey
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = b3 + au
	if 8 <= uint32(ez) {
		goto cO
	}
	Z = b2 - au
	switch ez - 1 {
	case 0:
		goto cP
	case 1:
		eF = y
		b8 = Z
		goto ap
	case 2:
		goto cQ
	case 3:
		eD = y
		b6 = Z
		goto aq
	case 4:
		goto cR
	case 5:
		eB = y
		b4 = Z
		goto ar
	case 6:
		goto cS
	default:
		b9 = y
	}
cT:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eJ = eI + (iV|b9)<<2
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if eK == -1 {
		goto cV
	}
	aM = eK + eI
	iW = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if iW != b9|-2147483648 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if ca == 0 {
		goto j
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	if iX != b3 {
		goto j
	}
	m.StepsLeft = b - 1
	iY = Fn6380(m, ca+16, b2, b3)
	a = m.M
	b = m.StepsLeft
	if iY == 0 {
		av = aM
		goto as
	}
j:
	eJ = aM + 12
	goto cU
cA:
	ij = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[106]))))
	ik = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[107]))))
	il = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[108]))))
	im = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[109]))))
	in = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[110]))))
	io = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[111]))))
	ip = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[112]))))
	iq = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[113]))))
	K = 33
	em = 8
	x = ij + (ik+(il+(im+(in+(io+(ip+(iq+x*K)*K)*K)*K)*K)*K)*K)*K
	j = j + em
	as = as - em
	goto cz
at:
	ix = int32(*(*int8)(unsafe.Add(a, uint32(et))))
	b0 = ix + es*33
	goto cF
ai:
	iw = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	es = iw + er*33
	et = bZ + 1
	goto at
au:
	iv = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	er = iv + eq*33
	bZ = bY + 1
	goto ai
aj:
	iu = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	eq = iu + ep*33
	bY = bX + 1
	goto au
av:
	it = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	ep = it + eo*33
	bX = bW + 1
	goto aj
ak:
	is = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	eo = is + en*33
	bW = bV + 1
	goto av
cE:
	ir = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[113]))))
	en = ir + x*33
	bV = bT - as + 1
	goto ak
cB:
	es = x
	et = Y
	goto at
cC:
	eq = x
	bY = Y
	goto au
cD:
	eo = x
	bW = Y
	goto av
al:
	goto cK
cH:
	at = 0
	goto al
cL:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if iC == 4 {
		goto cW
	}
	m.StepsLeft = b - 1
	iE = Fn4559(m, at, 0)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	ex = iE
cX:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = base.I64_extend_i32_s(ex)
	goto cM
cW:
	iD = *(*int32)(unsafe.Add(a, uint32(at)))
	ex = iD
	goto cX
cY:
	if av != 0 {
		goto cZ
	}
c0:
	cb = 8485708
	cc = 5
	eM = 0
	z = 5381
	l = eM
	aw = eM
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = cc + aw
	if 8 <= uint32(eN) {
		goto c2
	}
	aa = cb - aw
	switch eN - 1 {
	case 0:
		goto c3
	case 1:
		eT = z
		ch = aa
		goto aw
	case 2:
		goto c4
	case 3:
		eR = z
		cf = aa
		goto ax
	case 4:
		goto c5
	case 5:
		eP = z
		cd = aa
		goto ay
	case 6:
		goto c6
	default:
		ci = z
	}
c7:
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eX = eW + (ji|ci)<<2
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	if eY == -1 {
		goto c9
	}
	aN = eY + eW
	jj = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if jj != ci|-2147483648 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if cj == 0 {
		goto k
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if jk != cc {
		goto k
	}
	m.StepsLeft = b - 1
	jl = Fn6380(m, cj+16, cb, cc)
	a = m.M
	b = m.StepsLeft
	if jl == 0 {
		ax = aN
		goto az
	}
k:
	eX = aN + 12
	goto c8
cO:
	iG = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[114]))))
	iH = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[115]))))
	iI = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[116]))))
	iJ = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[117]))))
	iK = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[118]))))
	iL = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[119]))))
	iM = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[120]))))
	iN = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[121]))))
	L = 33
	eA = 8
	y = iG + (iH+(iI+(iJ+(iK+(iL+(iM+(iN+y*L)*L)*L)*L)*L)*L)*L)*L
	k = k + eA
	au = au - eA
	goto cN
aA:
	iU = int32(*(*int8)(unsafe.Add(a, uint32(eH))))
	b9 = iU + eG*33
	goto cT
ap:
	iT = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	eG = iT + eF*33
	eH = b8 + 1
	goto aA
aB:
	iS = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	eF = iS + eE*33
	b8 = b7 + 1
	goto ap
aq:
	iR = int32(*(*int8)(unsafe.Add(a, uint32(b6))))
	eE = iR + eD*33
	b7 = b6 + 1
	goto aB
aC:
	iQ = int32(*(*int8)(unsafe.Add(a, uint32(b5))))
	eD = iQ + eC*33
	b6 = b5 + 1
	goto aq
ar:
	iP = int32(*(*int8)(unsafe.Add(a, uint32(b4))))
	eC = iP + eB*33
	b5 = b4 + 1
	goto aC
cS:
	iO = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[121]))))
	eB = iO + y*33
	b4 = b2 - au + 1
	goto ar
cP:
	eG = y
	eH = Z
	goto aA
cQ:
	eE = y
	b7 = Z
	goto aB
cR:
	eC = y
	b5 = Z
	goto aC
as:
	goto cY
cV:
	av = 0
	goto as
cZ:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if iZ == 4 {
		goto da
	}
	m.StepsLeft = b - 1
	i1 = Fn4559(m, av, 0)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	eL = i1
db:
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = base.I64_extend_i32_s(eL)
	goto c0
da:
	i0 = *(*int32)(unsafe.Add(a, uint32(av)))
	eL = i0
	goto db
dc:
	if ax != 0 {
		goto dd
	}
de:
	ck = 8485786
	cl = 5
	e0 = 0
	A = 5381
	n = e0
	ay = e0
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = cl + ay
	if 8 <= uint32(e1) {
		goto dg
	}
	ab = ck - ay
	switch e1 - 1 {
	case 0:
		goto dh
	case 1:
		e7 = A
		cq = ab
		goto aD
	case 2:
		goto di
	case 3:
		e5 = A
		co = ab
		goto aE
	case 4:
		goto dj
	case 5:
		e3 = A
		cm = ab
		goto aF
	case 6:
		goto dk
	default:
		cr = A
	}
dl:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fb = fa + (jF|cr)<<2
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	if fc == -1 {
		goto dn
	}
	aO = fc + fa
	jG = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if jG != cr|-2147483648 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if cs == 0 {
		goto l
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	if jH != cl {
		goto l
	}
	m.StepsLeft = b - 1
	jI = Fn6380(m, cs+16, ck, cl)
	a = m.M
	b = m.StepsLeft
	if jI == 0 {
		az = aO
		goto aG
	}
l:
	fb = aO + 12
	goto dm
c2:
	i3 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[122]))))
	i4 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[123]))))
	i5 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[124]))))
	i6 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[125]))))
	i7 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[126]))))
	i8 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[127]))))
	i9 = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[128]))))
	ja = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[129]))))
	N = 33
	eO = 8
	z = i3 + (i4+(i5+(i6+(i7+(i8+(i9+(ja+z*N)*N)*N)*N)*N)*N)*N)*N
	l = l + eO
	aw = aw - eO
	goto c1
aH:
	jh = int32(*(*int8)(unsafe.Add(a, uint32(eV))))
	ci = jh + eU*33
	goto c7
aw:
	jg = int32(*(*int8)(unsafe.Add(a, uint32(ch))))
	eU = jg + eT*33
	eV = ch + 1
	goto aH
aI:
	jf = int32(*(*int8)(unsafe.Add(a, uint32(cg))))
	eT = jf + eS*33
	ch = cg + 1
	goto aw
ax:
	je = int32(*(*int8)(unsafe.Add(a, uint32(cf))))
	eS = je + eR*33
	cg = cf + 1
	goto aI
aJ:
	jd = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	eR = jd + eQ*33
	cf = ce + 1
	goto ax
ay:
	jc = int32(*(*int8)(unsafe.Add(a, uint32(cd))))
	eQ = jc + eP*33
	ce = cd + 1
	goto aJ
c6:
	jb = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[129]))))
	eP = jb + z*33
	cd = cb - aw + 1
	goto ay
c3:
	eU = z
	eV = aa
	goto aH
c4:
	eS = z
	cg = aa
	goto aI
c5:
	eQ = z
	ce = aa
	goto aJ
az:
	goto dc
c9:
	ax = 0
	goto az
dd:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if jm == 4 {
		goto do
	}
	m.StepsLeft = b - 1
	jo = Fn4559(m, ax, 0)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	eZ = jo
dp:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = base.I64_extend_i32_s(eZ)
	goto de
do:
	jn = *(*int32)(unsafe.Add(a, uint32(ax)))
	eZ = jn
	goto dp
dq:
	if az != 0 {
		goto dr
	}
ds:
	ct = 8475786
	cu = 7
	fe = 0
	B = 5381
	o = fe
	aA = fe
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = cu + aA
	if 8 <= uint32(ff) {
		goto du
	}
	ac = ct - aA
	switch ff - 1 {
	case 0:
		goto dv
	case 1:
		fl = B
		cz = ac
		goto aK
	case 2:
		goto dw
	case 3:
		fj = B
		cx = ac
		goto aL
	case 4:
		goto dx
	case 5:
		fh = B
		cv = ac
		goto aM
	case 6:
		goto dy
	default:
		cA = B
	}
dz:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fp = fo + (j2|cA)<<2
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	if fq == -1 {
		goto dB
	}
	aP = fq + fo
	j3 = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if j3 != cA|-2147483648 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if cB == 0 {
		goto m
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	if j4 != cu {
		goto m
	}
	m.StepsLeft = b - 1
	j5 = Fn6380(m, cB+16, ct, cu)
	a = m.M
	b = m.StepsLeft
	if j5 == 0 {
		aB = aP
		goto aN
	}
m:
	fp = aP + 12
	goto dA
dg:
	jq = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[130]))))
	jr = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[131]))))
	js = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[132]))))
	jt = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[133]))))
	ju = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[134]))))
	jv = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[135]))))
	jw = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[136]))))
	jx = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[137]))))
	O = 33
	e2 = 8
	A = jq + (jr+(js+(jt+(ju+(jv+(jw+(jx+A*O)*O)*O)*O)*O)*O)*O)*O
	n = n + e2
	ay = ay - e2
	goto df
aO:
	jE = int32(*(*int8)(unsafe.Add(a, uint32(e9))))
	cr = jE + e8*33
	goto dl
aD:
	jD = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	e8 = jD + e7*33
	e9 = cq + 1
	goto aO
aP:
	jC = int32(*(*int8)(unsafe.Add(a, uint32(cp))))
	e7 = jC + e6*33
	cq = cp + 1
	goto aD
aE:
	jB = int32(*(*int8)(unsafe.Add(a, uint32(co))))
	e6 = jB + e5*33
	cp = co + 1
	goto aP
aQ:
	jA = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	e5 = jA + e4*33
	co = cn + 1
	goto aE
aF:
	jz = int32(*(*int8)(unsafe.Add(a, uint32(cm))))
	e4 = jz + e3*33
	cn = cm + 1
	goto aQ
dk:
	jy = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[137]))))
	e3 = jy + A*33
	cm = ck - ay + 1
	goto aF
dh:
	e8 = A
	e9 = ab
	goto aO
di:
	e6 = A
	cp = ab
	goto aP
dj:
	e4 = A
	cn = ab
	goto aQ
aG:
	goto dq
dn:
	az = 0
	goto aG
dr:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if jJ == 4 {
		goto dC
	}
	m.StepsLeft = b - 1
	jL = Fn4559(m, az, 0)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	fd = jL
dD:
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = base.I64_extend_i32_s(fd)
	goto ds
dC:
	jK = *(*int32)(unsafe.Add(a, uint32(az)))
	fd = jK
	goto dD
dE:
	if aB != 0 {
		goto dF
	}
dG:
	cC = 8422437
	cD = 6
	fs = 0
	C = 5381
	p = fs
	aC = fs
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = cD + aC
	if 8 <= uint32(ft) {
		goto dI
	}
	ad = cC - aC
	switch ft - 1 {
	case 0:
		goto dJ
	case 1:
		fz = C
		cI = ad
		goto aR
	case 2:
		goto dK
	case 3:
		fx = C
		cG = ad
		goto aS
	case 4:
		goto dL
	case 5:
		fv = C
		cE = ad
		goto aT
	case 6:
		goto dM
	default:
		cJ = C
	}
dN:
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fD = fC + (kp|cJ)<<2
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	if fE == -1 {
		goto dP
	}
	aQ = fE + fC
	kq = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if kq != cJ|-2147483648 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if cK == 0 {
		goto n
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	if kr != cD {
		goto n
	}
	m.StepsLeft = b - 1
	ks = Fn6380(m, cK+16, cC, cD)
	a = m.M
	b = m.StepsLeft
	if ks == 0 {
		aD = aQ
		goto aU
	}
n:
	fD = aQ + 12
	goto dO
du:
	jN = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[138]))))
	jO = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[139]))))
	jP = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[140]))))
	jQ = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[141]))))
	jR = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[142]))))
	jS = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[143]))))
	jT = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[144]))))
	jU = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[145]))))
	P = 33
	fg = 8
	B = jN + (jO+(jP+(jQ+(jR+(jS+(jT+(jU+B*P)*P)*P)*P)*P)*P)*P)*P
	o = o + fg
	aA = aA - fg
	goto dt
aV:
	j1 = int32(*(*int8)(unsafe.Add(a, uint32(fn))))
	cA = j1 + fm*33
	goto dz
aK:
	j0 = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	fm = j0 + fl*33
	fn = cz + 1
	goto aV
aW:
	jZ = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	fl = jZ + fk*33
	cz = cy + 1
	goto aK
aL:
	jY = int32(*(*int8)(unsafe.Add(a, uint32(cx))))
	fk = jY + fj*33
	cy = cx + 1
	goto aW
aX:
	jX = int32(*(*int8)(unsafe.Add(a, uint32(cw))))
	fj = jX + fi*33
	cx = cw + 1
	goto aL
aM:
	jW = int32(*(*int8)(unsafe.Add(a, uint32(cv))))
	fi = jW + fh*33
	cw = cv + 1
	goto aX
dy:
	jV = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[145]))))
	fh = jV + B*33
	cv = ct - aA + 1
	goto aM
dv:
	fm = B
	fn = ac
	goto aV
dw:
	fk = B
	cy = ac
	goto aW
dx:
	fi = B
	cw = ac
	goto aX
aN:
	goto dE
dB:
	aB = 0
	goto aN
dF:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if j6 == 4 {
		goto dQ
	}
	m.StepsLeft = b - 1
	j8 = Fn4559(m, aB, 0)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	fr = j8
dR:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = fr
	goto dG
dQ:
	j7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	fr = j7
	goto dR
dS:
	if aD != 0 {
		goto dT
	}
dU:
	m.StepsLeft = b
	return
dI:
	ka = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[146]))))
	kb = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[147]))))
	kc = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[148]))))
	kd = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[149]))))
	ke = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[150]))))
	kf = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[151]))))
	kg = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[152]))))
	kh = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[153]))))
	Q = 33
	fu = 8
	C = ka + (kb+(kc+(kd+(ke+(kf+(kg+(kh+C*Q)*Q)*Q)*Q)*Q)*Q)*Q)*Q
	p = p + fu
	aC = aC - fu
	goto dH
aY:
	ko = int32(*(*int8)(unsafe.Add(a, uint32(fB))))
	cJ = ko + fA*33
	goto dN
aR:
	kn = int32(*(*int8)(unsafe.Add(a, uint32(cI))))
	fA = kn + fz*33
	fB = cI + 1
	goto aY
aZ:
	km = int32(*(*int8)(unsafe.Add(a, uint32(cH))))
	fz = km + fy*33
	cI = cH + 1
	goto aR
aS:
	kl = int32(*(*int8)(unsafe.Add(a, uint32(cG))))
	fy = kl + fx*33
	cH = cG + 1
	goto aZ
a0:
	kk = int32(*(*int8)(unsafe.Add(a, uint32(cF))))
	fx = kk + fw*33
	cG = cF + 1
	goto aS
aT:
	kj = int32(*(*int8)(unsafe.Add(a, uint32(cE))))
	fw = kj + fv*33
	cF = cE + 1
	goto a0
dM:
	ki = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[153]))))
	fv = ki + C*33
	cE = cC - aC + 1
	goto aT
dJ:
	fA = C
	fB = ad
	goto aY
dK:
	fy = C
	cH = ad
	goto aZ
dL:
	fw = C
	cF = ad
	goto a0
aU:
	goto dS
dP:
	aD = 0
	goto aU
dT:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if kt == 4 {
		goto dV
	}
	m.StepsLeft = b - 1
	kv = Fn4559(m, aD, 0)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	fF = kv
dW:
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = base.I64_extend_i32_s(fF)
	goto dU
dV:
	ku = *(*int32)(unsafe.Add(a, uint32(aD)))
	fF = ku
	goto dW
}
func Fn2121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, q, r, s, E, F, t, u, v, k, G, w, x, H, Z int32
	var d, aa, I, ab, y, ac, ad, ae, l, af, n, ag, J, o, ah, z int32
	var f, K, L, N, O, A, P, Q, R, B, S, T, ai, h, g, i int32
	var aj, U, ak, e, al, am, an, ao, ap, aq, ar, as, V, at, au, av int32
	var aw, ax, ay, az, aA, aB, j, aC, C, aD, W, aE, aF, aG, aH, X int32
	var aI, p, aJ, aK, aL, aM, aN, aO, D int32
	var aP int64
	Y = m.G0
	c = Y - 80
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, _consts[154]))
	if r == 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(s == 0)|base.B2i32(s != E) != 0 {
		w = s
		x = E
		goto f
	}
	F = 1
	t = l1 + F
	u = r + F
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if k == 0 {
		w = k
		x = v
		goto f
	}
	G = 1
	if k == v {
		t = t + G
		u = u + G
		goto j
	}
	w = k
	x = v
f:
	if w-x != 0 {
		goto e
	}
	H = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, l5, l3, 38, 8502924, H)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	D = H
g:
	m.G0 = c + 80
	m.StepsLeft = b
	return D
e:
	*(*int32)(unsafe.Add(a, _consts[154])) = l1
	m.StepsLeft = b - 1
	d = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	I = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
	y = d + 8
	m.StepsLeft = b - 1
	Fn2118(m, q, l5, y)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ad == 0 {
		goto d
	}
	if l1&3 == 0 {
		f = l1
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ae == 0 {
		goto k
	}
	l = l1 + 1
	if l&3 == 0 {
		f = l
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if af == 0 {
		h = l
		goto c
	}
	n = l1 + 2
	if n&3 == 0 {
		f = n
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ag == 0 {
		h = n
		goto c
	}
	J = 3
	o = l1 + J
	if o&J == 0 {
		f = o
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ah == 0 {
		h = o
		goto c
	}
	z = l1 + 4
	if z&3 != 0 {
		h = z
		goto c
	}
	f = z
b:
	K = f - 5
	L = f - 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 4
	O = K + N
	A = L + N
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = A
		goto l
	}
	R = O
	B = A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 1
	T = R + S
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ai != 0 {
		R = T
		B = B + S
		goto m
	}
	h = T
c:
	g = h - l1
n:
	m.StepsLeft = b - 1
	i = Fn4873(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	U = i + 16
	if g != 0 {
		goto o
	}
p:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(g+U))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	m.StepsLeft = b - 1
	e = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(am)
	aP = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aP
	an = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	ap = Fn3109(m, ao, e, c - -64, 2, c+32)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ar&64 != 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	V = as - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4547(m, c+32)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if ap == -1 {
		goto q
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if az == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aA = Fn4584(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	X = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH + X
	m.StepsLeft = b - 1
	Fn2962(m, l0, l5, l3, 78, 8509158, c+X)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	p = 0
i:
	m.StepsLeft = b - 1
	Fn4547(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = 0
	if p != 0 {
		D = p
		goto g
	}
s:
	m.StepsLeft = b - 1
	Fn4547(m, y)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	m.StepsLeft = b - 1
	Fn77(m, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO == 0 {
		D = 0
		goto g
	}
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, _consts[154])) = 0
	goto s
k:
	g = 0
	goto n
o:
	base.MemoryCopy(m, U, l1, g)
	goto p
q:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 16
	m.StepsLeft = b - 1
	Fn2962(m, l0, l5, l3, 39, 8502953, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
r:
	m.StepsLeft = b - 1
	j = Fn3021(m, 9230140, d, 0, l2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = C
	if W&65280 == 0 {
		p = j
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
	p = j
	goto i
}
func Fn2126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, B, C, af, ag, D, ah, ai, aj, ak, al, n, am, o, an int32
	var E, p, ao, t, e, F, G, H, I, u, J, K, L, v, N, O int32
	var ap, i, f, j, aq, P, ar, as, at, au, av, aw, ax, q, ay, r int32
	var az, Q, s, aA, w, g, R, S, T, U, x, V, W, X, y, Y int32
	var Z, aB, k, h, l, aC, aa, aD, d, aE, aF, aG, aH, aI, aJ, aK int32
	var ab, aL, aM, aN, aO, aP, aQ, ac, aR, ad, z, aS, A int32
	var aT, aU int64
	ae = m.G0
	c = ae - 112
	m.G0 = c
	if 6 < uint32(l2) {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = int32(1) << (uint(l2) % 32)
	if C&104 != 0 {
		goto k
	}
	if C&20 == 0 {
		goto l
	}
	if l3&3 == 0 {
		e = l3
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if al == 0 {
		goto m
	}
	n = l3 + 1
	if n&3 == 0 {
		e = n
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if am == 0 {
		i = n
		goto c
	}
	o = l3 + 2
	if o&3 == 0 {
		e = o
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if an == 0 {
		i = o
		goto c
	}
	E = 3
	p = l3 + E
	if p&E == 0 {
		e = p
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ao == 0 {
		i = p
		goto c
	}
	t = l3 + 4
	if t&3 != 0 {
		i = t
		goto c
	}
	e = t
b:
	F = e - 5
	G = e - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 4
	I = F + H
	u = G + H
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	K = -2139062144
	if (16843008-J|J)&K == K {
		F = I
		G = u
		goto n
	}
	L = I
	v = u
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	O = L + N
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ap != 0 {
		L = O
		v = v + N
		goto o
	}
	i = O
c:
	f = i - l3
p:
	m.StepsLeft = b - 1
	j = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	P = j + 16
	if f != 0 {
		goto q
	}
r:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(f+P))) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = j
f:
	m.StepsLeft = b - 1
	Fn2118(m, B, l4, c+32)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if av == 0 {
		goto s
	}
	if l1&3 == 0 {
		g = l1
		goto d
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ax == 0 {
		goto t
	}
	q = l1 + 1
	if q&3 == 0 {
		g = q
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ay == 0 {
		k = q
		goto e
	}
	r = l1 + 2
	if r&3 == 0 {
		g = r
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if az == 0 {
		k = r
		goto e
	}
	Q = 3
	s = l1 + Q
	if s&Q == 0 {
		g = s
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aA == 0 {
		k = s
		goto e
	}
	w = l1 + 4
	if w&3 != 0 {
		k = w
		goto e
	}
	g = w
d:
	R = g - 5
	S = g - 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 4
	U = R + T
	x = S + T
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	W = -2139062144
	if (16843008-V|V)&W == W {
		R = U
		S = x
		goto u
	}
	X = U
	y = x
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	Z = X + Y
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aB != 0 {
		X = Z
		y = y + Y
		goto v
	}
	k = Z
e:
	h = k - l1
w:
	m.StepsLeft = b - 1
	l = Fn4873(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aa = l + 16
	if h != 0 {
		goto x
	}
y:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(h+aa))) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	m.StepsLeft = b - 1
	d = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(aF)
	aT = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(d)+23)) = aU
	aG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	aH = Fn3109(m, aG, d, c+96, 3, c+48)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aJ&64 != 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = aK - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4547(m, c+80)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+48)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+32)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aH == -1 {
		goto z
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if ad&254 != 2 {
		z = 0
		goto i
	}
	z = base.B2i32(ad == 3)
i:
	m.StepsLeft = b - 1
	Fn4547(m, c+96)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	A = z
j:
	m.G0 = c + 112
	m.StepsLeft = b
	return A
k:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 4
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = at
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn2960(m, l0, l4, 8, 2, 1, 35, 8519945, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = 0
	goto j
l:
	if l2 != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	af = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = af
	if l3 == 0 {
		goto f
	}
	D = c + 80
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = b - 1
	Fn718(m, D, 0, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn718(m, D, 1, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
m:
	f = 0
	goto p
q:
	base.MemoryCopy(m, P, l3, f)
	goto r
s:
	m.StepsLeft = b - 1
	Fn4547(m, c+80)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	A = 0
	goto j
t:
	h = 0
	goto w
x:
	base.MemoryCopy(m, aa, l1, h)
	goto y
z:
	aP = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ac = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aQ + ac
	m.StepsLeft = b - 1
	Fn2960(m, l0, l4, 8, 2, 1, 39, 8578442, c+ac)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	z = 0
	goto i
}
func Fn2211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, O, i, j, P, Q, R, S, T, k, U, V, l, W, s, X int32
	var y, z, Y, f, d, Z, aa, ab, A, h, B, ac, C, ad, ae, af int32
	var t, D, u, ag, ah, ai, aj, v, ak, al, am, an, E, F, ao, ap int32
	var G, aq, ar, as, at, au, H, av, I, aw, w, ax, ay, az, aA, g int32
	var aB, J, aC, n, K, e, o, aD, p, aE, L, q, aF, aG, aH, aI int32
	var x, aJ, N, aK, c int32
	var aL int64
	r = 0
	O = m.G0
	i = O - 16
	m.G0 = i
	if base.B2i32(l0 == r)|base.B2i32(base.B2i32(l2 == r) == base.B2i32(l3 != r)) != 0 {
		c = 2
		goto a
	}
	j = 0
	P = *(*int32)(unsafe.Add(a, _consts[159]))
	if P == j {
		k = j
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[160]))
	if Q == 0 {
		k = j
		goto g
	}
	R = *(*int32)(unsafe.Add(a, _consts[161]))
	if R == 0 {
		k = j
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[162]))
	if S == 0 {
		k = j
		goto g
	}
	T = *(*int32)(unsafe.Add(a, _consts[163]))
	k = base.B2i32(T != 0)
g:
	if k != 1 {
		goto n
	}
	if l2 == 0 {
		goto o
	}
	switch l1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
	}
d:
	if l0 == 0 {
		goto t
	}
	C = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad != 0 {
		t = C
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ae != 0 {
		t = C
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = base.B2i32(af != 0)
h:
	D = t
u:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u != 0 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ak != 1 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v == al {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, _consts[163]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32, int32))(m, 9230784, v)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	E = 20
x:
	*(*int32)(unsafe.Add(a, uint32(E+l0))) = 0
w:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if F != 0 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, _consts[163]))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int32))(m, 9230784, G)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
j:
	if l2 == 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if av == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	w = 3
	m.StepsLeft = b - 1
	ax = Fn2148(m, l0+16, i+8)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == 0 {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	switch l1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
e:
	c = 0
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return c
n:
	c = 10
	goto a
k:
	c = 1
	goto a
o:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if U != 0 {
		goto F
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if V == 0 {
		goto d
	}
	c = 15
	goto a
F:
	c = 14
	goto a
q:
	m.StepsLeft = b - 1
	B = Fn2210(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if B != 0 {
		c = B
		goto a
	}
	goto d
s:
	f = 0
	if base.B2i32(l2 == f)|base.B2i32(l3 == f) != 0 {
		h = f
		goto f
	}
	d = l2
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) <= uint32(d) {
		goto H
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch Z - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		A = d
		goto l
	default:
		h = f
	case 4:
		goto I
	}
f:
	if h == 0 {
		goto k
	}
	goto d
r:
	m.StepsLeft = b - 1
	z = Fn2212(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if z == 0 {
		goto d
	}
	c = z
	goto a
p:
	l = 0
	W = m.G0
	s = W - 16
	m.G0 = s
	if base.B2i32(l2 == l)|base.B2i32(l3 == l) == l {
		goto J
	}
	y = l
K:
	m.G0 = s + 16
	if y != 0 {
		goto d
	}
	goto k
J:
	m.StepsLeft = b - 1
	X = Fn2180(m, s+12, l2, l3)
	a = m.M
	b = m.StepsLeft
	y = base.B2i32(X == 0)
	goto K
b:
	m.StepsLeft = b
	return 0
H:
	h = 1
	goto f
l:
	d = A + 1
	goto G
I:
	if l3-d < 3 {
		h = f
		goto f
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch aa - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		h = f
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	switch ab - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		A = d + 2
		goto l
	default:
		h = f
		goto f
	}
t:
	D = 0
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ag != 1 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if u == ah {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, _consts[163]))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32, int32))(m, 9230784, u)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	E = 36
	goto x
y:
	ao = *(*int32)(unsafe.Add(a, _consts[163]))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32, int32))(m, 9230784, F)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto j
z:
	if D != 1 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if as != 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	at = Fn2158(m, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at != 1 {
		goto N
	}
	H = 0
O:
	c = H
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
	goto M
N:
	H = 3
	goto O
A:
	m.StepsLeft = b - 1
	I = Fn2171(m, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if I != 0 {
		c = I
		goto a
	}
	goto B
E:
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aL
	goto e
D:
	aH = 9230784
	aI = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	x = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, aH, 16)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	if x == 0 {
		c = w
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn2209(m, x, l2, l3)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if N == 0 {
		goto e
	}
	c = N
	goto a
C:
	az = 9230784
	aA = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	g = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, az, 4)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	if g == 0 {
		c = w
		goto a
	}
	J = 0
	aC = m.G0
	n = aC - 16
	m.G0 = n
	if base.B2i32(g == J)|base.B2i32(l2 == J)|base.B2i32(uint32(l3) <= uint32(l2)) != 0 {
		goto c
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(K)
	e = n + 12
	m.StepsLeft = b - 1
	o = Fn2181(m, e, l2, l3)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(o == K)|base.B2i32(uint32(l3) <= uint32(o)) != 0 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aD != 46 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2178(m, e, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn2181(m, e, o+1, l3)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(p == 0)|base.B2i32(uint32(l3) <= uint32(p)) != 0 {
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aE != 46 {
		goto c
	}
	L = 1
	m.StepsLeft = b - 1
	Fn2178(m, e, g+L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	q = Fn2181(m, e, p+L, l3)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(q == 0)|base.B2i32(uint32(l3) <= uint32(q)) != 0 {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aF != 46 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2178(m, e, g+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aG = Fn2181(m, e, q+1, l3)
	a = m.M
	b = m.StepsLeft
	if aG != l3 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2178(m, e, g+3)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = n + 16
	goto e
	goto e
}
func Fn2538(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, b, l, N, e, f, d, n, o, p, O, P, Q, g, q, r int32
	var s, R, t, S, T, u, U, v, w, x, y, V, W, X, h, z int32
	var A, B, Y, C, Z, aa, D, ab, i, E, ac, ad, ae, j, F, G int32
	var H, af, I, ag, ah, J, ai, k, aj, K int32
	_, _, _ = P, W, ad
	L = m.G0
	b = L - 80
	m.G0 = b
	l = l0 + 16
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	f = l
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) < uint32(l+N) {
		goto e
	}
	if e != 0 {
		K = 0
		goto f
	}
	m.StepsLeft = c - 1
	E = Fn4406(m)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	m.StepsLeft = c - 1
	ad = Fn2539(m, E, 21, 8593637, b+60)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8486252
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if j != 0 {
		goto g
	}
	F = 8593637
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	if j != 0 {
		goto i
	}
	G = 8593637
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	if j != 0 {
		goto k
	}
	H = 8593637
l:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	af = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = c - 1
	I = Fn519(m, af, 0, 8428809, b+32)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(I)+16))
	J = b - -64
	m.StepsLeft = c - 1
	Fn769(m, ah, I, 8418480, 6, J)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = J
c:
	m.StepsLeft = c - 1
	Fn4547(m, k)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	K = -1
f:
	m.G0 = b + 80
	m.StepsLeft = c
	return K
e:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		goto m
	}
	n = 0
n:
	if n != 0 {
		i = e
		goto b
	}
	o = d & 223
	if e == 0 {
		goto o
	}
	v = 1
	w = 255
	if base.B2i32(245 < uint32((d-58)&w))|base.B2i32(229 < uint32((o-91)&w)) != 0 {
		i = v
		goto b
	}
	x = d - 43
	if base.B2i32(uint32(x) <= 3)&base.B2i32(x != 1) != 0 {
		i = v
		goto b
	}
	m.StepsLeft = c - 1
	y = Fn4406(m)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	m.StepsLeft = c - 1
	W = Fn2539(m, y, 21, 8593637, b+60)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8486252
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if h != 0 {
		goto p
	}
	z = 8593637
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if h != 0 {
		goto r
	}
	A = 8593637
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	if h != 0 {
		goto t
	}
	B = 8593637
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	Y = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = c - 1
	C = Fn519(m, Y, 0, 8428809, b)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C)+16))
	D = b - -64
	m.StepsLeft = c - 1
	Fn769(m, aa, C, 8418480, 6, D)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = D
	goto c
b:
	e = i
	f = f + 1
	goto d
m:
	n = base.B2i32(uint32(d) <= 13)
	goto n
o:
	if uint32((o-65)&255) < 26 {
		i = 1
		goto b
	}
	m.StepsLeft = c - 1
	p = Fn4406(m)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	m.StepsLeft = c - 1
	P = Fn2539(m, p, 21, 8593637, b+60)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8486252
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if g != 0 {
		goto v
	}
	q = 8593637
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if g != 0 {
		goto x
	}
	r = 8593637
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	if g != 0 {
		goto z
	}
	s = 8593637
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	R = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = c - 1
	t = Fn519(m, R, 0, 8428809, b+16)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(t)+16))
	u = b - -64
	m.StepsLeft = c - 1
	Fn769(m, T, t, 8418480, 6, u)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		k = u
		goto c
	}
a:
	m.StepsLeft = c
	return 0
v:
	q = 8573268
	goto w
x:
	r = g
	goto y
z:
	s = 8573162
	goto A
p:
	z = 8573268
	goto q
r:
	A = h
	goto s
t:
	B = 8573162
	goto u
g:
	F = 8573268
	goto h
i:
	G = j
	goto j
k:
	H = 8573162
	goto l
}
func Fn2774(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var W, bJ, c, bK, ap, bL, w, bM, aq, ar, bN, as, f, at, bO, x int32
	var bP, y, bQ, z, bR, A, bS, X, h, au, av, aw, ax, Y, ay, az int32
	var aA, Z, aB, aC, bT, p, aD, i, B, bU, aE, aF, bV, bW, g, bX int32
	var q, bY, C, bZ, D, b0, E, b1, aa, j, aG, aH, aI, aJ, ab, aK int32
	var aL, aM, ac, aN, aO, b2, r, aP, aQ, aR, aS, F, G, H, I, b3 int32
	var b4, b5, aT, b6, aU, d, k, b7, J, b8, K, b9, L, ca, ad, l int32
	var aV, aW, aX, aY, ae, aZ, a0, a1, af, a2, a3, cb, s, N, a4, ag int32
	var ah, a5, a6, cc, O, a7, cd, P, a8, ce, cf, cg, a9, ba, ch, ci int32
	var t, cj, ck, bb, cl, cm, cn, co, cp, bc, cq, cr, cs, ct, cu, cv int32
	var ai, bd, be, e, bf, cw, Q, cx, R, cy, S, cz, aj, n, bg, bh int32
	var bi, bj, ak, bk, bl, bm, al, bn, bo, cA, u, bp, cB, T, cC, U int32
	var cD, bq, V, cE, am, o, br, bs, bt, bu, an, bv, bw, bx, ao, by int32
	var bz, cF, v, bA, cG, bB, bC, bD, bE, bF, bG, bH, bI, cH, cI, cJ int32
	var cK int32
	W = 0
	bJ = m.G0
	c = bJ - 12304
	m.G0 = c
	bK = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if bK != 2 {
		goto p
	}
	w = l0 + 48
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bM != 6 {
		goto q
	}
	as = *(*int32)(unsafe.Add(b, uint32(w)))
	if as != 0 {
		f = as
		goto o
	}
	i = 0
r:
	B = l0 - -64
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bU != 6 {
		goto s
	}
	bW = *(*int32)(unsafe.Add(b, uint32(B)))
	g = bW
t:
	bX = *(*int32)(unsafe.Add(b, uint32(g)+12))
	q = g + 16
	if q&3 == 0 {
		j = q
		goto c
	}
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if bY == 0 {
		goto u
	}
	C = g + 17
	if C&3 == 0 {
		j = C
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bZ == 0 {
		r = C
		goto d
	}
	D = g + 18
	if D&3 == 0 {
		j = D
		goto c
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if b0 == 0 {
		r = D
		goto d
	}
	E = g + 19
	if E&3 == 0 {
		j = E
		goto c
	}
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if b1 == 0 {
		r = E
		goto d
	}
	aa = g + 20
	if aa&3 != 0 {
		r = aa
		goto d
	}
	j = aa
c:
	aG = j - 5
	aH = j - 4
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = 4
	aJ = aG + aI
	ab = aH + aI
	aK = *(*int32)(unsafe.Add(b, uint32(ab)))
	aL = -2139062144
	if (16843008-aK|aK)&aL == aL {
		aG = aJ
		aH = ab
		goto v
	}
	aM = aJ
	ac = ab
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = 1
	aO = aM + aN
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if b2 != 0 {
		aM = aO
		ac = ac + aN
		goto w
	}
	r = aO
d:
	aP = r - q
x:
	if bX == aP {
		goto y
	}
	aQ = 2
	aR = B
	aS = 9
z:
	F = aS
	G = aQ
	H = aR
	I = 16
n:
	m.StepsLeft = a - 1
	Fn661(m, F, G, 0, I, H)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
b:
	m.G0 = c + 12304
	m.StepsLeft = a
	return
y:
	m.StepsLeft = a - 1
	b4 = Fn1384(m, q, c+8208)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		goto A
	}
	aU = 16
	d = c + aU
	base.MemoryCopy(m, d, c+8208, int32(4096))
	k = i + aU
	if d&3 == 0 {
		l = d
		goto e
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if b7 == 0 {
		goto B
	}
	J = c + 17
	if J&3 == 0 {
		l = J
		goto e
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if b8 == 0 {
		s = J
		goto f
	}
	K = c + 18
	if K&3 == 0 {
		l = K
		goto e
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if b9 == 0 {
		s = K
		goto f
	}
	L = c + 19
	if L&3 == 0 {
		l = L
		goto e
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if ca == 0 {
		s = L
		goto f
	}
	ad = c + 20
	if ad&3 != 0 {
		s = ad
		goto f
	}
	l = ad
e:
	aV = l - 5
	aW = l - 4
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = 4
	aY = aV + aX
	ae = aW + aX
	aZ = *(*int32)(unsafe.Add(b, uint32(ae)))
	a0 = -2139062144
	if (16843008-aZ|aZ)&a0 == a0 {
		aV = aY
		aW = ae
		goto C
	}
	a1 = aY
	af = ae
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = 1
	a3 = a1 + a2
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if cb != 0 {
		a1 = a3
		af = af + a2
		goto D
	}
	s = a3
f:
	N = s - d
E:
	a4 = 0
	if N == a4 {
		goto F
	}
	ag = d + N
	ah = a4
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = ah + (ag - 1)
	if uint32(a5) < uint32(d) {
		goto H
	}
	a6 = ah - 1
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(a5))))
	if cc == 47 {
		ah = a6
		goto G
	}
	O = a6
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = O + ag
	if uint32(d) <= uint32(a7) {
		goto J
	}
	cf = 46
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(cf)
	t = 1
g:
	m.StepsLeft = a - 1
	cj = Fn1386(m, k, c+4112, d, t)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto K
	}
	m.StepsLeft = a - 1
	cm = Fn3058(m, c+8208, 0, 64)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto L
	}
M:
	bc = 0
	m.StepsLeft = a - 1
	Fn6150(m, bc, 2, 8536718, bc)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
p:
	ap = 2
	m.StepsLeft = a - 1
	Fn660(m, ap, ap)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL == 0 {
		F = 1
		G = W
		H = W
		I = W
		goto n
	}
a:
	m.StepsLeft = a
	return
o:
	at = 16
	bO = *(*int32)(unsafe.Add(b, uint32(f)+12))
	x = f + at
	if x&3 == 0 {
		h = x
		goto h
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if bP == 0 {
		goto N
	}
	y = f + 17
	if y&3 == 0 {
		h = y
		goto h
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if bQ == 0 {
		p = y
		goto i
	}
	z = f + 18
	if z&3 == 0 {
		h = z
		goto h
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bR == 0 {
		p = z
		goto i
	}
	A = f + 19
	if A&3 == 0 {
		h = A
		goto h
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if bS == 0 {
		p = A
		goto i
	}
	X = f + 20
	if X&3 != 0 {
		p = X
		goto i
	}
	h = X
h:
	au = h - 5
	av = h - 4
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = 4
	ax = au + aw
	Y = av + aw
	ay = *(*int32)(unsafe.Add(b, uint32(Y)))
	az = -2139062144
	if (16843008-ay|ay)&az == az {
		au = ax
		av = Y
		goto O
	}
	aA = ax
	Z = Y
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = 1
	aC = aA + aB
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bT != 0 {
		aA = aC
		Z = Z + aB
		goto P
	}
	p = aC
i:
	aD = p - x
Q:
	if bO == aD {
		i = f
		goto r
	}
	F = 9
	G = 1
	H = w
	I = at
	goto n
q:
	aq = 1
	m.StepsLeft = a - 1
	ar = Fn678(m, w, aq)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if ar != 0 {
		f = ar
		goto o
	}
	aQ = aq
	aR = w
	aS = 9
	goto z
N:
	aD = 0
	goto Q
s:
	aE = 2
	m.StepsLeft = a - 1
	aF = Fn678(m, B, aE)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if aF != 0 {
		g = aF
		goto t
	}
	F = 9
	G = aE
	H = B
	I = 16
	goto n
u:
	aP = 0
	goto x
A:
	aT = 0
	m.StepsLeft = a - 1
	Fn6150(m, aT, 2, 8390908, aT)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
B:
	N = 0
	goto E
F:
	t = 0
	goto g
H:
	ci = 47
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(ci)
	t = 1
	goto g
R:
	a9 = N + P
	ba = 1
	ch = 0
	*(*uint8)(unsafe.Add(b, uint32(d+a9+ba))) = uint8(ch)
	t = a9 + ba
	goto g
S:
	cg = 47
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(cg)
	t = 1
	goto g
J:
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	if cd != 47 {
		O = O - 1
		goto I
	}
	P = O
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a8 = P + ag
	if uint32(a8) < uint32(d) {
		goto S
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(a8))))
	if ce != 47 {
		goto R
	}
	P = P - 1
	goto T
K:
	bb = 0
	m.StepsLeft = a - 1
	Fn6150(m, bb, 2, 8390908, bb)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
U:
	m.StepsLeft = a - 1
	cr = Fn1387(m, c+4112)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 0 {
		goto V
	}
	m.StepsLeft = a - 1
	ct = Fn1387(m, c+8208)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		goto W
	}
	cv = m.G0
	ai = cv - 16
	m.G0 = ai
	m.StepsLeft = a - 1
	bd = Fn6245(m, c+8208, ai+12, 28076588, 28076592, 1)
	b = m.M
	a = m.StepsLeft
	be = -1
	if bd == be {
		goto X
	}
	e = *(*int32)(unsafe.Add(b, _consts[165]))
	bf = 0
	if k&3 == bf {
		n = k
		goto j
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if cw == 0 {
		goto Y
	}
	Q = i + 17
	if Q&3 == 0 {
		n = Q
		goto j
	}
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if cx == 0 {
		u = Q
		goto k
	}
	R = i + 18
	if R&3 == 0 {
		n = R
		goto j
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if cy == 0 {
		u = R
		goto k
	}
	S = i + 19
	if S&3 == 0 {
		n = S
		goto j
	}
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if cz == 0 {
		u = S
		goto k
	}
	aj = i + 20
	if aj&3 != 0 {
		u = aj
		goto k
	}
	n = aj
j:
	bg = n - 5
	bh = n - 4
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = 4
	bj = bg + bi
	ak = bh + bi
	bk = *(*int32)(unsafe.Add(b, uint32(ak)))
	bl = -2139062144
	if (16843008-bk|bk)&bl == bl {
		bg = bj
		bh = ak
		goto Z
	}
	bm = bj
	al = ak
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = 1
	bo = bm + bn
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if cA != 0 {
		bm = bo
		al = al + bn
		goto aa
	}
	u = bo
k:
	bp = u - k
ab:
	if e&3 == 0 {
		o = e
		goto l
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if cB == 0 {
		goto ac
	}
	T = e + 1
	if T&3 == 0 {
		o = T
		goto l
	}
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if cC == 0 {
		v = T
		goto m
	}
	U = e + 2
	if U&3 == 0 {
		o = U
		goto l
	}
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if cD == 0 {
		v = U
		goto m
	}
	bq = 3
	V = e + bq
	if V&bq == 0 {
		o = V
		goto l
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if cE == 0 {
		v = V
		goto m
	}
	am = e + 4
	if am&3 != 0 {
		v = am
		goto m
	}
	o = am
l:
	br = o - 5
	bs = o - 4
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = 4
	bu = br + bt
	an = bs + bt
	bv = *(*int32)(unsafe.Add(b, uint32(an)))
	bw = -2139062144
	if (16843008-bv|bv)&bw == bw {
		br = bu
		bs = an
		goto ad
	}
	bx = bu
	ao = an
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	by = 1
	bz = bx + by
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if cF != 0 {
		bx = bz
		ao = ao + by
		goto ae
	}
	v = bz
m:
	bA = v - e
af:
	m.StepsLeft = a - 1
	cG = m.Wasi_snapshot_preview1.Path_symlink(m, k, bp, bd, e, bA)
	b = m.M
	a = m.StepsLeft
	bB = cG & 65535
	if bB == 0 {
		bC = bf
		goto ag
	}
	*(*int32)(unsafe.Add(b, _consts[51])) = bB
	bC = -1
ag:
	bD = bC
ah:
	m.G0 = ai + 16
	if bD == -1 {
		goto ai
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
L:
	m.StepsLeft = a - 1
	co = Fn3058(m, c+4112, 0, 64)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		goto U
	}
	goto M
V:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
W:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
X:
	*(*int32)(unsafe.Add(b, _consts[51])) = 44
	bD = be
	goto ah
Y:
	bp = 0
	goto ab
ac:
	bA = 0
	goto af
ai:
	bE = *(*int32)(unsafe.Add(b, _consts[51]))
	bF = *(*int32)(unsafe.Add(b, _consts[166]))
	if bF == 0 {
		goto aj
	}
	bH = bF
ak:
	if uint32(bE) <= 76 {
		goto al
	}
	bI = 0
am:
	cH = int32(*(*uint16)(unsafe.Add(b, uint32(bI<<1)+uint32(_consts[167]))))
	cI = *(*int32)(unsafe.Add(b, uint32(bH)+20))
	m.StepsLeft = a - 1
	cJ = Fn6301(m, cH+10453308, cI)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = cJ
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8432873, c)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
aj:
	bG = 28076628
	*(*int32)(unsafe.Add(b, _consts[166])) = bG
	bH = bG
	goto ak
al:
	bI = bE
	goto am
}
func Fn2775(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, bf, c, bg, aa, bh, r, bi, ab, ac, bj, ad, f, ae, bk, s int32
	var bl, t, bm, u, bn, v, bo, N, h, af, ag, ah, ai, O, aj, ak int32
	var al, P, am, an, bp, n, ao, ap, w, bq, aq, ar, br, bs, g, bt int32
	var i, bu, x, bv, y, bw, z, bx, Q, j, as, at, au, av, R, aw int32
	var ax, ay, S, az, aA, by, o, aB, aC, aD, aE, A, B, C, D, bz int32
	var bA, bB, aF, aG, bC, bD, aH, bE, bF, bG, bH, bI, aI, bJ, bK, bL int32
	var bM, bN, bO, E, aJ, d, aK, e, T, bP, F, bQ, G, bR, aL, H int32
	var bS, U, k, aM, aN, aO, aP, V, aQ, aR, aS, W, aT, aU, bT, p int32
	var aV, bU, I, bV, J, bW, aW, K, bX, X, l, aX, aY, aZ, a0, Y int32
	var a1, a2, a3, Z, a4, a5, bY, q, a6, bZ, a7, a8, a9, ba, bb, bc int32
	var bd, be, b0, b1, b2, b3 int32
	L = 0
	bf = m.G0
	c = bf - 8208
	m.G0 = c
	bg = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if bg != 2 {
		goto n
	}
	r = l0 + 48
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bi != 6 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(b, uint32(r)))
	if ad != 0 {
		f = ad
		goto l
	}
	ap = 0
p:
	w = l0 - -64
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bq != 6 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(b, uint32(w)))
	g = bs
r:
	bt = *(*int32)(unsafe.Add(b, uint32(g)+12))
	i = g + 16
	if i&3 == 0 {
		j = i
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if bu == 0 {
		goto s
	}
	x = g + 17
	if x&3 == 0 {
		j = x
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if bv == 0 {
		o = x
		goto d
	}
	y = g + 18
	if y&3 == 0 {
		j = y
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if bw == 0 {
		o = y
		goto d
	}
	z = g + 19
	if z&3 == 0 {
		j = z
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bx == 0 {
		o = z
		goto d
	}
	Q = g + 20
	if Q&3 != 0 {
		o = Q
		goto d
	}
	j = Q
c:
	as = j - 5
	at = j - 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = 4
	av = as + au
	R = at + au
	aw = *(*int32)(unsafe.Add(b, uint32(R)))
	ax = -2139062144
	if (16843008-aw|aw)&ax == ax {
		as = av
		at = R
		goto t
	}
	ay = av
	S = R
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = 1
	aA = ay + az
	by = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if by != 0 {
		ay = aA
		S = S + az
		goto u
	}
	o = aA
d:
	aB = o - i
v:
	if bt == aB {
		goto w
	}
	aC = w
	aD = 2
	aE = 9
x:
	A = aE
	B = aC
	C = aD
	D = 16
k:
	m.StepsLeft = a - 1
	Fn661(m, A, C, 0, D, B)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
b:
	m.G0 = c + 8208
	m.StepsLeft = a
	return
w:
	m.StepsLeft = a - 1
	bA = Fn1384(m, i, c+4112)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		goto y
	}
z:
	aH = 0
	m.StepsLeft = a - 1
	Fn6150(m, aH, 2, 8390908, aH)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
n:
	aa = 2
	m.StepsLeft = a - 1
	Fn660(m, aa, aa)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh == 0 {
		A = 1
		B = L
		C = L
		D = L
		goto k
	}
a:
	m.StepsLeft = a
	return
l:
	ae = 16
	bk = *(*int32)(unsafe.Add(b, uint32(f)+12))
	s = f + ae
	if s&3 == 0 {
		h = s
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if bl == 0 {
		goto A
	}
	t = f + 17
	if t&3 == 0 {
		h = t
		goto e
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if bm == 0 {
		n = t
		goto f
	}
	u = f + 18
	if u&3 == 0 {
		h = u
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if bn == 0 {
		n = u
		goto f
	}
	v = f + 19
	if v&3 == 0 {
		h = v
		goto e
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bo == 0 {
		n = v
		goto f
	}
	N = f + 20
	if N&3 != 0 {
		n = N
		goto f
	}
	h = N
e:
	af = h - 5
	ag = h - 4
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = 4
	ai = af + ah
	O = ag + ah
	aj = *(*int32)(unsafe.Add(b, uint32(O)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = O
		goto B
	}
	al = ai
	P = O
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 1
	an = al + am
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bp != 0 {
		al = an
		P = P + am
		goto C
	}
	n = an
f:
	ao = n - s
D:
	if bk == ao {
		ap = f
		goto p
	}
	A = 9
	B = r
	C = 1
	D = ae
	goto k
o:
	ab = 1
	m.StepsLeft = a - 1
	ac = Fn678(m, r, ab)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ac != 0 {
		f = ac
		goto l
	}
	aC = r
	aD = ab
	aE = 9
	goto x
A:
	ao = 0
	goto D
q:
	aq = 2
	m.StepsLeft = a - 1
	ar = Fn678(m, w, aq)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if ar != 0 {
		g = ar
		goto r
	}
	A = 9
	B = w
	C = aq
	D = 16
	goto k
s:
	aB = 0
	goto v
E:
	m.StepsLeft = a - 1
	bF = Fn3058(m, c+4112, 0, 64)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto F
	}
G:
	aI = 0
	m.StepsLeft = a - 1
	Fn6150(m, aI, 2, 8536745, aI)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
y:
	aF = 16
	aG = ap + aF
	m.StepsLeft = a - 1
	bC = Fn1384(m, aG, c+aF)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		goto E
	}
	goto z
H:
	m.StepsLeft = a - 1
	bK = Fn1387(m, c+16)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		goto I
	}
	m.StepsLeft = a - 1
	bM = Fn1387(m, c+4112)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		goto J
	}
	bO = m.G0
	E = bO - 16
	m.G0 = E
	m.StepsLeft = a - 1
	aJ = Fn6245(m, aG, E+8, 28076596, 28076600, 1)
	b = m.M
	a = m.StepsLeft
	if aJ == -1 {
		goto m
	}
	d = *(*int32)(unsafe.Add(b, _consts[168]))
	m.StepsLeft = a - 1
	aK = Fn6245(m, i, E+12, 28076588, 28076592, 1)
	b = m.M
	a = m.StepsLeft
	if aK == -1 {
		goto m
	}
	e = *(*int32)(unsafe.Add(b, _consts[165]))
	T = 0
	if d&3 == T {
		k = d
		goto g
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bP == 0 {
		goto K
	}
	F = d + 1
	if F&3 == 0 {
		k = F
		goto g
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bQ == 0 {
		p = F
		goto h
	}
	G = d + 2
	if G&3 == 0 {
		k = G
		goto g
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bR == 0 {
		p = G
		goto h
	}
	aL = 3
	H = d + aL
	if H&aL == 0 {
		k = H
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bS == 0 {
		p = H
		goto h
	}
	U = d + 4
	if U&3 != 0 {
		p = U
		goto h
	}
	k = U
g:
	aM = k - 5
	aN = k - 4
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = 4
	aP = aM + aO
	V = aN + aO
	aQ = *(*int32)(unsafe.Add(b, uint32(V)))
	aR = -2139062144
	if (16843008-aQ|aQ)&aR == aR {
		aM = aP
		aN = V
		goto L
	}
	aS = aP
	W = V
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = 1
	aU = aS + aT
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bT != 0 {
		aS = aU
		W = W + aT
		goto M
	}
	p = aU
h:
	aV = p - d
N:
	if e&3 == 0 {
		l = e
		goto i
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bU == 0 {
		goto O
	}
	I = e + 1
	if I&3 == 0 {
		l = I
		goto i
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bV == 0 {
		q = I
		goto j
	}
	J = e + 2
	if J&3 == 0 {
		l = J
		goto i
	}
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bW == 0 {
		q = J
		goto j
	}
	aW = 3
	K = e + aW
	if K&aW == 0 {
		l = K
		goto i
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bX == 0 {
		q = K
		goto j
	}
	X = e + 4
	if X&3 != 0 {
		q = X
		goto j
	}
	l = X
i:
	aX = l - 5
	aY = l - 4
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aZ = 4
	a0 = aX + aZ
	Y = aY + aZ
	a1 = *(*int32)(unsafe.Add(b, uint32(Y)))
	a2 = -2139062144
	if (16843008-a1|a1)&a2 == a2 {
		aX = a0
		aY = Y
		goto P
	}
	a3 = a0
	Z = Y
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a4 = 1
	a5 = a3 + a4
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bY != 0 {
		a3 = a5
		Z = Z + a4
		goto Q
	}
	q = a5
j:
	a6 = q - e
R:
	m.StepsLeft = a - 1
	bZ = m.Wasi_snapshot_preview1.Path_link(m, aJ, T, d, aV, aK, e, a6)
	b = m.M
	a = m.StepsLeft
	a7 = bZ & 65535
	if a7 == 0 {
		a8 = T
		goto S
	}
	*(*int32)(unsafe.Add(b, _consts[51])) = a7
	a8 = -1
S:
	a9 = a8
T:
	m.G0 = E + 16
	if a9 == -1 {
		goto U
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
F:
	m.StepsLeft = a - 1
	bH = Fn3058(m, c+16, 0, 64)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto H
	}
	goto G
I:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
J:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
m:
	*(*int32)(unsafe.Add(b, _consts[51])) = 44
	a9 = -1
	goto T
K:
	aV = 0
	goto N
O:
	a6 = 0
	goto R
U:
	ba = *(*int32)(unsafe.Add(b, _consts[51]))
	bb = *(*int32)(unsafe.Add(b, _consts[166]))
	if bb == 0 {
		goto V
	}
	bd = bb
W:
	if uint32(ba) <= 76 {
		goto X
	}
	be = 0
Y:
	b0 = int32(*(*uint16)(unsafe.Add(b, uint32(be<<1)+uint32(_consts[167]))))
	b1 = *(*int32)(unsafe.Add(b, uint32(bd)+20))
	m.StepsLeft = a - 1
	b2 = Fn6301(m, b0+10453308, b1)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = b2
	m.StepsLeft = a - 1
	Fn6150(m, 0, 2, 8432873, c)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
V:
	bc = 28076628
	*(*int32)(unsafe.Add(b, _consts[166])) = bc
	bd = bc
	goto W
X:
	be = ba
	goto Y
}
func Fn2835(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, U, y, V, q, W, X, z, A, Y, B, C, D, E, Z int32
	var r, F, j, G, e, aa, s, t, h, k, l, H, ab, u, n, I int32
	var J, K, c, f, L, ac, v, N, ad, o, ae, O, P, af, ag, ah int32
	var ai, aj, ak, d, i, g, al, am, Q, an, ao, R, ap, aq, ar, as int32
	var at, au, av, p, S, aw, ax, T int32
	w = 0
	x = 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != x {
		goto f
	}
	q = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 6 {
		goto g
	}
	z = 1
	m.StepsLeft = b - 1
	A = Fn678(m, q, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if A != 0 {
		r = A
		goto d
	}
	B = q
	C = 9
	D = z
	E = 4
h:
	m.StepsLeft = b - 1
	Fn661(m, C, D, 0, E, B)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	F = r + 16
	j = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if j != 0 {
		goto i
	}
j:
	p = 0
k:
	if p == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	ax = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ax&64 != 0 {
		goto m
	}
	T = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	m.StepsLeft = b
	return
f:
	y = 1
	m.StepsLeft = b - 1
	Fn660(m, y, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		B = w
		C = x
		D = w
		E = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	r = X
	goto d
i:
	G = base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_mul(base.F64_convert_i32_u(j), float64(0.75))))
	m.StepsLeft = b - 1
	e = Fn4873(m, G&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	s = F + j
	t = e + 16
	h = F
	k = t
	l = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(h) {
		d = h
		i = k
		g = l
		goto e
	}
	H = h + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = ab & 63
	if u == 32 {
		goto p
	}
	n = u ^ 32
	if uint32(j) < uint32(n) {
		goto b
	}
	if u == 13 {
		goto q
	}
	I = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_mul(base.F64_convert_i32_u(n), float64(1.33))))
r:
	J = H + I
	if uint32(s) < uint32(J) {
		goto b
	}
	K = l + n
	c = h + 2
	f = k
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = c - 1
	if uint32(L) < uint32(J) {
		goto t
	}
	if 44 < uint32(n) {
		h = c
		k = f
		l = K
		goto o
	}
	d = c - 1
	i = f
	g = K
e:
	if uint32(g) <= uint32(i-t) {
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Q = 2
	an = int32(uint32(al)>>4)&3 | am<<(uint(Q)%32) ^ 130
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(an)
	if uint32(g) < uint32(Q) {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	R = 2
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aq = int32(uint32(ao)>>(uint(R)%32))&15 | ap<<4 ^ 8
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aq)
	if g == R {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	at = ar&63 | as<<6 ^ 32
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(at)
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(g+t))) = uint8(au)
	p = e
	goto k
b:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
p:
	d = H
	i = k
	g = l
	goto e
q:
	I = 60
	goto r
t:
	if uint32(s) < uint32(c+3) {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	v = 4
	N = 3
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	o = 2
	ae = int32(uint32(ac)>>(uint(v)%32))&N | ad<<(uint(o)%32) ^ 130
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ae)
	O = 1
	P = c + O
	af = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ah = int32(uint32(af)>>(uint(o)%32))&15 | ag<<(uint(v)%32) ^ 8
	*(*uint8)(unsafe.Add(a, uint32(f+O))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+o))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ak = ai&63 | aj<<6 ^ 32
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(ak)
	c = c + v
	f = f + N
	goto s
l:
	S = 0
	m.StepsLeft = b - 1
	Fn6150(m, S, 2, 8471577, S)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
m:
	T = 6
	goto n
}
func Fn2944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, bl, c, ap, aq, R, p, S, q, T, ar, bm, bn, U, as, at int32
	var au, V, W, bo, bp, bq, av, d, br, bs, bt, aw, ax, ay, az, aA int32
	var aB, bu, bv, bw, bx, X, by, bz, bA, e, bB, bC, bD, z, bE, A int32
	var bF, aC, B, bG, Y, j, aD, aE, aF, aG, Z, aH, aI, aJ, aa, aK int32
	var aL, bH, r, f, bI, C, bJ, D, bK, E, bL, ab, k, aM, aN, aO int32
	var aP, ac, aQ, aR, aS, ad, aT, aU, bM, s, aV, t, bN, F, ae, G int32
	var bO, H, af, I, bP, aW, J, ag, K, bQ, aX, h, i, u, bR, L int32
	var ah, bS, aY, aZ, a0, a1, ai, a2, aj, l, n, N, a3, bT, a4, a5 int32
	var v, a6, ak, a7, bU, a8, a9, ba, bV, bb, w, al, bc, am, O, an int32
	var ao, bW, bd, bX, P, be, bY, bZ, x, bf, bg, bh, bi, bj, Q, o int32
	var b0, b1, b2, b3, bk, b4, b5, b6, g int32
	y = 0
	bl = m.G0
	c = bl - 4528
	m.G0 = c
	ap = 8565104
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aq != 0 {
		goto o
	}
	au = ap
p:
	V = au
	W = 0
j:
	m.StepsLeft = a - 1
	bo = Fn6299(m, W)
	b = m.M
	a = m.StepsLeft
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	m.StepsLeft = a - 1
	bq = Fn6299(m, bp)
	b = m.M
	a = m.StepsLeft
	if bo-bq != 0 {
		goto q
	}
	av = 7
r:
	d = l1 + av
	if l3&1 == 0 {
		goto s
	}
	X = 0
	m.StepsLeft = a - 1
	by = Fn1392(m, d, c+432, X, X, X)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if by == 0 {
		goto t
	}
	e = c + 432
	m.StepsLeft = a - 1
	bB = Fn1387(m, e)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if bB != 0 {
		g = y
		goto a
	}
	if d&3 == 0 {
		j = d
		goto d
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bD == 0 {
		goto u
	}
	z = d + 1
	if z&3 == 0 {
		j = z
		goto d
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bE == 0 {
		r = z
		goto e
	}
	A = d + 2
	if A&3 == 0 {
		j = A
		goto d
	}
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if bF == 0 {
		r = A
		goto e
	}
	aC = 3
	B = d + aC
	if B&aC == 0 {
		j = B
		goto d
	}
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if bG == 0 {
		r = B
		goto e
	}
	Y = d + 4
	if Y&3 != 0 {
		r = Y
		goto e
	}
	j = Y
d:
	aD = j - 5
	aE = j - 4
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = 4
	aG = aD + aF
	Z = aE + aF
	aH = *(*int32)(unsafe.Add(b, uint32(Z)))
	aI = -2139062144
	if (16843008-aH|aH)&aI == aI {
		aD = aG
		aE = Z
		goto v
	}
	aJ = aG
	aa = Z
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = 1
	aL = aJ + aK
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if bH != 0 {
		aJ = aL
		aa = aa + aK
		goto w
	}
	r = aL
e:
	f = r - d
x:
	if e&3 == 0 {
		k = e
		goto f
	}
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bI == 0 {
		goto y
	}
	C = c + 433
	if C&3 == 0 {
		k = C
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bJ == 0 {
		s = C
		goto g
	}
	D = c + 434
	if D&3 == 0 {
		k = D
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bK == 0 {
		s = D
		goto g
	}
	E = c + 435
	if E&3 == 0 {
		k = E
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if bL == 0 {
		s = E
		goto g
	}
	ab = c + 436
	if ab&3 != 0 {
		s = ab
		goto g
	}
	k = ab
f:
	aM = k - 5
	aN = k - 4
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = 4
	aP = aM + aO
	ac = aN + aO
	aQ = *(*int32)(unsafe.Add(b, uint32(ac)))
	aR = -2139062144
	if (16843008-aQ|aQ)&aR == aR {
		aM = aP
		aN = ac
		goto z
	}
	aS = aP
	ad = ac
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = 1
	aU = aS + aT
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if bM != 0 {
		aS = aU
		ad = ad + aT
		goto A
	}
	s = aU
g:
	aV = s - e
B:
	t = 0
	if base.B2i32(e&3 == t)|base.B2i32(f == t) == t {
		goto C
	}
	h = e
	i = f
	u = base.B2i32(f != t)
h:
	if u == 0 {
		goto k
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(47 == bR)|base.B2i32(uint32(i) < 4) == 0 {
		goto D
	}
	a2 = h
	aj = i
E:
	if aj == 0 {
		goto k
	}
	l = a2
	n = aj
c:
	N = l
	a3 = n
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if 47 == bT {
		goto G
	}
	a4 = 1
	a5 = a3 - a4
	if a5 != 0 {
		N = N + a4
		a3 = a5
		goto F
	}
k:
	v = 0
H:
	if v != 0 {
		goto I
	}
	a6 = t
J:
	if a6 != 0 {
		x = v
		goto i
	}
	if v != 0 {
		goto K
	}
	ak = 0
L:
	a7 = e + ak
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bU = Fn6393(m, a7)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a8 = Fn6381(m, a7, 47, bU+1)
	b = m.M
	a = m.StepsLeft
	if a8 == 0 {
		goto N
	}
	w = a8
O:
	al = 0
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(al)
	bc = w - (c + 432)
	if uint32(bc) <= uint32(w) {
		goto P
	}
	am = al
Q:
	O = al
	an = w
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O != am {
		goto S
	}
	bd = am
T:
	m.StepsLeft = a - 1
	bX = Fn6505(m, c+432, c+288, 0)
	b = m.M
	a = m.StepsLeft
	if bX != 0 {
		goto M
	}
	P = 0
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = P + an
	bY = 47
	*(*uint8)(unsafe.Add(b, uint32(be))) = uint8(bY)
	if P == bd {
		x = be
		goto i
	}
	P = P + 1
	goto U
o:
	R = l1 + 1
	p = ap
	S = 6
	q = aq
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	ar = 0
	if base.B2i32(T == ar)|base.B2i32(S == ar) != 0 {
		V = p
		W = q
		goto j
	}
	if q != T {
		goto W
	}
X:
	U = 1
	as = p + U
	at = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if at != 0 {
		R = R + U
		p = as
		S = S - U
		q = at
		goto V
	}
	au = as
	goto p
W:
	m.StepsLeft = a - 1
	bm = Fn6299(m, q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bn = Fn6299(m, T)
	b = m.M
	a = m.StepsLeft
	if bm != bn {
		V = p
		W = q
		goto j
	}
	goto X
q:
	av = y
	goto r
a:
	m.G0 = c + 4528
	m.StepsLeft = a
	return g
s:
	m.StepsLeft = a - 1
	br = Fn1387(m, d)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	if br != 0 {
		g = y
		goto a
	}
	m.StepsLeft = a - 1
	bt = Fn6257(m, d)
	b = m.M
	a = m.StepsLeft
	if 0 <= bt {
		g = 1
		goto a
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(b, _consts[51]))
	ay = *(*int32)(unsafe.Add(b, _consts[166]))
	if ay == aw {
		goto Y
	}
	aA = ay
Z:
	if uint32(ax) <= 76 {
		goto aa
	}
	aB = 0
ab:
	bu = int32(*(*uint16)(unsafe.Add(b, uint32(aB<<1)+uint32(_consts[167]))))
	bv = *(*int32)(unsafe.Add(b, uint32(aA)+20))
	m.StepsLeft = a - 1
	bw = Fn6301(m, bu+10453308, bv)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = bw
	m.StepsLeft = a - 1
	Fn2960(m, l0, l4, l3, 2, 1, 26, 8432873, c)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx == 0 {
		g = aw
		goto a
	}
b:
	m.StepsLeft = a
	return 0
Y:
	az = 28076628
	*(*int32)(unsafe.Add(b, _consts[166])) = az
	aA = az
	goto Z
aa:
	aB = ax
	goto ab
t:
	m.StepsLeft = a - 1
	Fn2960(m, l0, l4, l3, 2, 1, 19, 8468601, 0)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	g = y
	goto a
u:
	f = 0
	goto x
y:
	aV = 0
	goto B
i:
	bf = c + 432
	if x != 0 {
		goto ac
	}
	bg = bf
ad:
	bh = bg
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bi = Fn6257(m, c+432)
	b = m.M
	a = m.StepsLeft
	if bi < 0 {
		goto af
	}
ag:
	Q = bh
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = Q + 1
	if o == bf+aV {
		goto ah
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if b0 != 0 {
		Q = o
		goto l
	}
	b1 = 47
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(b1)
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(Q+2))))
	if b2 == 0 {
		Q = o
		goto l
	}
	bh = o
	goto ae
C:
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bN == 47 {
		goto ai
	}
	F = f - 1
	ae = 0
	G = c + 433
	if base.B2i32(G&3 == ae)|base.B2i32(F == ae) != 0 {
		h = G
		i = F
		u = base.B2i32(F != ae)
		goto h
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bO == 47 {
		l = G
		n = F
		goto c
	}
	H = f - 2
	af = 0
	I = c + 434
	if base.B2i32(I&3 == af)|base.B2i32(H == af) != 0 {
		h = I
		i = H
		u = base.B2i32(H != af)
		goto h
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bP == 47 {
		l = I
		n = H
		goto c
	}
	aW = 3
	J = f - aW
	ag = 0
	K = c + 435
	if base.B2i32(K&aW == ag)|base.B2i32(J == ag) != 0 {
		h = K
		i = J
		u = base.B2i32(J != ag)
		goto h
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bQ == 47 {
		l = K
		n = J
		goto c
	}
	aX = f - 4
	h = c + 436
	i = aX
	u = base.B2i32(aX != 0)
	goto h
ai:
	l = e
	n = f
	goto c
D:
	L = h
	ah = i
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bS = *(*int32)(unsafe.Add(b, uint32(L)))
	aY = bS ^ 791621423
	aZ = -2139062144
	if (16843008-aY|aY)&aZ != aZ {
		l = L
		n = ah
		goto c
	}
	a0 = 4
	a1 = L + a0
	ai = ah - a0
	if 3 < uint32(ai) {
		L = a1
		ah = ai
		goto aj
	}
	a2 = a1
	aj = ai
	goto E
G:
	v = N
	goto H
I:
	a6 = base.B2i32(f == 1)
	goto J
K:
	ak = v - c - 431
	goto L
N:
	a9 = 0
	if ak == 1 {
		x = a9
		goto i
	}
	ba = c + 432
	m.StepsLeft = a - 1
	bV = Fn6393(m, ba)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bb = Fn6381(m, ba, 47, bV+1)
	b = m.M
	a = m.StepsLeft
	if bb == 0 {
		x = a9
		goto i
	}
	w = bb
	goto O
P:
	am = bc
	goto Q
ak:
	bZ = 0
	*(*uint8)(unsafe.Add(b, uint32(ao))) = uint8(bZ)
	O = O + 1
	an = ao
	goto R
S:
	ao = an - 1
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if bW == 47 {
		goto ak
	}
	bd = O
	goto T
ac:
	bg = x
	goto ad
m:
	g = 0
	goto a
n:
	m.StepsLeft = a - 1
	b4 = Fn808(m, bk, c+32, 256)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = b4
	m.StepsLeft = a - 1
	Fn2960(m, l0, l4, l3, 2, 1, 26, 8432873, c+16)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	g = 0
	goto a
ah:
	if 0 <= bi {
		goto al
	}
	if l3&8 == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(b, _consts[51]))
	bk = b3
	goto n
am:
	if l3&8 != 0 {
		bk = bj
		goto n
	}
	goto m
af:
	bj = *(*int32)(unsafe.Add(b, _consts[51]))
	if bj != 20 {
		goto am
	}
	goto ag
al:
	g = 1
	goto a
}
func Fn3179(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, U, k, o, V, c, W, p, X, q, Y, r, Z, s, t int32
	var aa, u, v, ab, f, w, ac, ad, d, ae, x, af, y, ag, z, ah int32
	var A, B, ai, g, C, aj, D, ak, E, F, j, G, al, e, am, H int32
	var an, I, ao, J, ap, K, L, aq, h, N, ar, O, as, P, Q, R int32
	var at, S, T, au, n, av, aw int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if U&16 != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab != i {
		goto j
	}
	j = l
	G = i * 24
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if al == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	H = am - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I == 26 {
		goto m
	}
	K = e
	L = I
n:
	if L&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4530(m, K)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if h == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N&64 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	O = ar - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto d
	}
	if N&128 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	P = 24
	Q = G - P
	if Q != 0 {
		j = j + P
		G = Q
		goto k
	}
h:
	R = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = at << 2
	T = R - S
	if T == R {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, au+S, int32(255), T)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = int64(-9223372036854775807 - 1)
	n = *(*int32)(unsafe.Add(a, _consts[169]))
	av = *(*int32)(unsafe.Add(a, _consts[170]))
	if uint32(av) <= uint32(n) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n))) = l0
	m.StepsLeft = b
	return
i:
	k = l
	o = i * 24
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k+9))))
	if V == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	p = W - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p == 0 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 26 {
		goto s
	}
	s = c
	t = q
t:
	if t&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4530(m, s)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	u = 24
	v = o - u
	if v != 0 {
		k = k + u
		o = v
		goto q
	}
	goto h
r:
	m.StepsLeft = b - 1
	Fn4546(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
s:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if Y&2 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = r
	t = Z
	goto t
j:
	f = l
	w = i * 24
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ac == 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if ad == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	x = ae - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x == 0 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y == 26 {
		goto w
	}
	A = d
	B = y
x:
	if B&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4530(m, A)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if C&64 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	D = aj - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto b
	}
	if C&128 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	E = 24
	F = w - E
	if F != 0 {
		f = f + E
		w = F
		goto u
	}
	goto h
v:
	m.StepsLeft = b - 1
	Fn4546(m, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
w:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if ag&2 == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = z
	B = ah
	goto x
y:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	m.StepsLeft = b - 1
	Fn4546(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
m:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if ao&2 == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = J
	L = ap
	goto n
o:
	m.StepsLeft = b - 1
	Fn6405(m, h)
	a = m.M
	b = m.StepsLeft
	goto d
p:
	m.StepsLeft = b - 1
	Fn4465(m, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn3187(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, O, P, n, Q, i, w, R, o, S, x, T, p, c, U int32
	var y, q, V, z, W, e, A, X, B, Y, Z, aa, d, ab, r, s int32
	var C, ac, ad, ae, af, D, j, t, ag, ah, E, u, ai, F, aj, ak int32
	var f, G, al, k, am, an, H, ao, I, v, J, l, ap, aq, K, ar int32
	var L, as, N int32
	g = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if uint32(O) <= uint32(g) {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+96))
	n = P + g*12
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(l1) < uint32(Q) {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(i) <= uint32(l1))|base.B2i32(l2 != 0)&base.B2i32(uint32(l2) < uint32(i)) != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if l2 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+68))
	o = R + i*28
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if S&1 == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if base.B2i32(x != 127)&base.B2i32(x != 70) != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(l2) < uint32(T+i) {
		goto a
	}
c:
	p = w & -8
	c = l0 + p
	switch w & 7 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
a:
	g = g + 1
	goto i
o:
	m.StepsLeft = b
	return
e:
	goto o
l:
	as = *(*int32)(unsafe.Add(a, _consts[171]))
	if as&-4438 != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N&-4438 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = N
	goto a
m:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+68))
	f = ak + l1*28
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	if G&254 == 54 {
		goto q
	}
r:
	f = f - 28
	goto p
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aa == 7 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == -1 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[172]))
	r = ab + d*12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if 4294967293 < uint32(s-1) {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s)+10)))
	if C == 255 {
		goto f
	}
	ac = C - 1
	*(*uint8)(unsafe.Add(a, uint32(s)+10)) = uint8(ac)
f:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if d != ad {
		goto s
	}
t:
	ae = *(*int32)(unsafe.Add(a, _consts[173]))
	if ae-1 == d {
		goto u
	}
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	if ah<<8 == E {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	F = ai - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4546(m, u)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto a
n:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A | 256
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	B = X - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B == 0 {
		goto v
	}
	if A&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4530(m, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
j:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	if U<<8 == y {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	z = V - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4546(m, q)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
v:
	m.StepsLeft = b - 1
	Fn4270(m, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
s:
	m.StepsLeft = b - 1
	Fn4431(m, d)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	af = *(*int32)(unsafe.Add(a, _consts[172]))
	D = 12
	j = d
	t = af + d*D - D
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if ag != 0 {
		goto g
	}
	j = j - 1
	t = t - 12
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[173])) = j
	goto d
g:
	goto x
y:
	if G == 54 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(f+16)))
	v = l0 + (p + I<<2)
	J = I + 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ap&64 != 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	K = aq - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, l)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
h:
	L = J - 1
	if L != 0 {
		v = v - 4
		J = L
		goto A
	}
	goto a
q:
	al = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if al == p {
		goto y
	}
	goto r
z:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if am&64 != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	H = an - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3241(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, i, J, k, K, L, d, c, h, N, o, O, P, p, Q, R int32
	var q, j, S, r, T, s, t, U, u, V, v, f, W, X, w, Y int32
	var x, y, Z, z, A, g, aa, B, l, ab, C, ac, D, ad, ae, E int32
	var af, ag, F, ah, ai, aj, ak, n, al, G, am, H, an, ao, ap, aq int32
	var ar, e int32
	_ = ai
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if K != 6 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if L != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = t & U & 512
	if t&64 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V != 1 {
		goto d
	}
	if uint32(-25-j) < uint32(h) {
		goto i
	}
	v = h + j
	m.StepsLeft = b - 1
	f = Fn4877(m, c, 1, v, 24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = X & -513
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = Y + 1
	if x != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w | u
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + Z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	e = l1
b:
	m.StepsLeft = b
	return e + 28
e:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = l1
	goto b
i:
	m.StepsLeft = b - 1
	Fn4367(m, 1, 8452889, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if af == 0 {
		goto l
	}
	F = i
m:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ai = Fn4593(m, l0+ah, k, F)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if al == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	H = am - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4546(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ap
	goto b
g:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + N
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if O&64 != 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
	p = 262
o:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		e = l1
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	q = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		e = l1
		goto b
	}
	goto e
n:
	p = 6
	goto o
h:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + S
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if T&64 != 0 {
		goto p
	}
	s = 262
q:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	e = l1
	goto b
p:
	s = 6
	goto q
d:
	A = h + j
	m.StepsLeft = b - 1
	g = Fn4873(m, A&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	B = g + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto r
	}
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = ab + 1
	if C != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u | 22
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + ac
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 262
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		e = l1
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		goto e
	}
	e = l1
	goto b
a:
	m.StepsLeft = b
	return 0
j:
	y = 16
	base.MemoryCopy(m, f+h+y, d+y, x)
	goto k
r:
	base.MemoryCopy(m, B, c+16, l)
	goto s
t:
	base.MemoryCopy(m, B+l, d+16, C)
	goto u
l:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = 11295328
	goto m
}
func Fn3369(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, k, q, r, H, i, j, s, t, u, v, c, w, x, e, I int32
	var J, K, L, y, N, O, P, Q, z, R, S, T, U, V, f, W int32
	var X, Y, Z, aa, A, ab, ac, d, g, ad, B, ae, af, ag, ah, l int32
	var ai, h, aj, ak, al, C, am, an, n, ao, ap, o, D, aq, ar, as int32
	var at, p, au, E, av, F, aw, ax, ay int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + G
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if q == 12 {
		goto h
	}
	i = k
	j = q
i:
	s = j & 255
	if s == 7 {
		goto j
	}
	if s == 10 {
		goto k
	}
	c = i
	w = j
l:
	x = w & 255
	switch x - 6 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if uint32(x) <= 2 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3361(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 1
b:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if au == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	F = av - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4546(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ay + 56
h:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	i = r
	j = H
	goto i
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ad) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	B = Fn4433(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if af&64 != 0 {
		l = B
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ag - 1
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	l = ah
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	h = Fn4451(m, l, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if h == 0 {
		goto q
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if al != 0 {
		goto r
	}
s:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ap
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if D&65280 == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq + 1
	goto b
j:
	d = i
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 7 {
		d = u
		goto c
	}
	c = u
	w = v
	goto l
m:
	m.StepsLeft = b - 1
	Fn3370(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P&6 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
	goto b
n:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3359(m, e, 0, J, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	y = L - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
o:
	if j&255 != 10 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if R == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	S = Fn3168(m, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U&6 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	f = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if X != 2 {
		d = c
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aa - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, f)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
p:
	l = g
	goto g
q:
	m.StepsLeft = b - 1
	Fn3161(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
r:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 1
	goto s
}
func Fn3397(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, g, o, p, T, e, q, r, U, s, t, u, v, w, V int32
	var W, h, x, X, y, z, Y, Z, A, aa, ab, i, ac, ad, j, ae int32
	var B, af, C, ag, ah, ai, aj, D, c, ak, al, E, am, an, ao, F int32
	var ap, aq, G, d, H, I, J, ar, k, K, as, f, at, L, au, av int32
	var l, aw, N, ax, O, ay, az, aA, n, aB, P, aC, Q, aD, aE, aF int32
	var aG int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + S
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o == 12 {
		goto j
	}
	e = g
	q = o
k:
	switch q&255 - 8 {
	case 0:
		s = e
		goto d
	default:
	case 2:
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + y
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if Y != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3171(m, y, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = 11295328
o:
	m.StepsLeft = b - 1
	Fn3389(m, e, A, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto e
	}
	d = 11295328
p:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H&65280 == 0 {
		f = d
		goto f
	}
	if H&255 == 10 {
		goto q
	}
	k = d
r:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = as + 1
	f = k
f:
	aG = *(*int64)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = l0 + at
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(L))) = aG
e:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aw == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aB == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aC - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4546(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aF + 56
h:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+20))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	m.StepsLeft = b - 1
	E = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, D, l0+R, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if an&64 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ao - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	G = 0
	if base.B2i32(aq == G)|base.B2i32(E == G) != 0 {
		goto e
	}
	d = E
	goto p
s:
	m.StepsLeft = b - 1
	i = Fn4567(m, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if i != 0 {
		D = i
		c = i
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ae == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	C = af - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
i:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai&6 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 0
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if w != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3171(m, u, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	h = 11295328
	x = W
u:
	if x&255 != 6 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	D = X
	c = 0
	goto h
l:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if U != 8 {
		goto m
	}
	s = r + 8
	goto d
j:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	e = p
	q = T
	goto k
t:
	h = v
	x = w
	goto u
a:
	m.StepsLeft = b
	return 0
n:
	A = z
	goto o
q:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = I + 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if ar == 0 {
		f = J
		goto f
	}
	k = J
	goto r
}
func Fn3437(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, j, s, t, u, v, l, d, F, G, H, I, c, J, K, L int32
	var N, O, w, P, Q, g, e, R, x, S, T, U, V, h, f, W int32
	var X, k, n, y, Y, Z, i, aa, ab, ac, ad, ae, o, af, ag, p int32
	var z, ah, ai, aj, q, ak, A, al, B, am, an, ao, ap, r, aq, C int32
	var ar, D, as, at, au, av, aw int32
	_ = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + E
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch s - 7 {
	case 0:
		g = j
		goto f
	default:
		l = s
		d = j
	case 3:
		goto i
	}
j:
	if l == 8 {
		goto k
	}
	if uint32(l) <= 2 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3429(m, d, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ao&6 == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aq == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ar - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4546(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if au == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 1
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 56
c:
	m.StepsLeft = b - 1
	f = Fn4451(m, h, 11295328)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if n&6 != 0 {
		goto n
	}
	if n != 8 {
		goto o
	}
	y = l0 + k
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if Y != 0 {
		i = y
		goto d
	}
	m.StepsLeft = b - 1
	Fn3171(m, k, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = 11295328
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[175])))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, f, f, i)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + ag
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if z&65280 == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ai&6 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ak == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	B = al - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4546(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(R) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	x = Fn4433(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		h = x
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U - 1
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	h = V
	goto c
i:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 7 {
		g = u
		goto f
	}
	l = v
	d = u
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn3428(m, F, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
l:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H == 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	c = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if K != 2 {
		h = c
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	w = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
q:
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto r
p:
	h = e
	goto c
m:
	m.StepsLeft = b - 1
	Fn3161(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
n:
	i = l0 + k
	goto d
o:
	if n != 1 {
		i = 0
		goto d
	}
	i = k
	goto d
}
func Fn3445(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, F, d, G, j, h, k, w, H, I, c, l, J, K, n, L int32
	var N, O, o, e, P, Q, i, R, x, p, y, S, T, U, V, f int32
	var q, W, X, Y, Z, aa, ab, g, ac, r, ad, ae, s, z, af, ag int32
	var ah, ai, A, aj, ak, al, t, am, B, an, C, ao, ap, aq, u, ar int32
	var D, as, E, at, au, av int32
	_ = aa
	v = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + G
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if k&6 != 0 {
		goto k
	}
	if k != 8 {
		goto l
	}
	w = l0 + h
	H = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if H != 0 {
		c = w
		goto d
	}
	m.StepsLeft = b - 1
	Fn3171(m, h, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = 11295328
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if J == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	n = Fn4567(m, j)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n != 0 {
		o = n
		e = n
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N&6 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
b:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ak&6 == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if am == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	C = an - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4546(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ar == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	E = as - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4546(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
h:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return av + 56
k:
	c = l0 + h
	goto d
l:
	if k != 1 {
		c = v
		goto d
	}
	c = h
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	P = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.StepsLeft = b - 1
	i = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, o, 2, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3441(m, l, o, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	if e == 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&64 != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ai - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
m:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	o = K
	e = 0
	goto g
n:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if x != 15 {
		goto o
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 1
	goto c
f:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + ae
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if z&65280 == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if W&33554431 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3440(m, q, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = f
	goto f
o:
	if x != 10 {
		f = i
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	y = p + 8
	S = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if S == 0 {
		f = y
		goto i
	}
	m.StepsLeft = b - 1
	Fn3421(m, p, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = y
	goto f
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[175])))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = f
	goto f
}
func Fn3473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, c, h, F, G, r, H, f, l, s, I, J, n, K, t int32
	var L, N, g, O, P, i, Q, R, S, T, U, u, o, V, W, v int32
	var X, w, Y, j, Z, aa, ab, ac, ad, ae, af, ag, x, ah, ai, e int32
	var aj, p, ak, al, q, y, am, d, an, z, ao, A, ap, B, aq, C int32
	var D, ar int32
	var as int64
	k = 0
	E = m.G0
	c = E - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if F == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	r = Fn4570(m, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = r
	l = r
k:
	s = c + 32
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	m.StepsLeft = b - 1
	n = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, l, 1, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if U != 15 {
		u = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if f == 0 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if V&64 != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	v = W - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	w = 11295328
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch Y - 12 {
	case 0:
		goto m
	default:
	case 3:
		e = w
		goto c
	}
	x = 0
	m.StepsLeft = b - 1
	Fn4371(m, x, 8410868, x)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+16)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = w
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aj == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	q = l4 + al
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if y&65280 == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	z = an - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A == 26 {
		goto o
	}
	C = d
	D = A
p:
	if D&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, C)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	goto b
j:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = k
	l = G
	goto k
a:
	m.StepsLeft = b
	return
l:
	t = c + 16
	L = *(*int32)(unsafe.Add(a, uint32(h)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	g = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, l, 1, s, t)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == t {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, _consts[44]))
	if T == 0 {
		u = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto b
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if P != 10 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q != 1 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(g))) = as
	m.StepsLeft = b - 1
	Fn4869(m, i)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if Z&1 == 0 {
		goto h
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aa == 10 {
		goto h
	}
	m.StepsLeft = b - 1
	ab = Fn3452(m, j, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = ab
	goto c
h:
	if o == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if ad&33554431 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ae = Fn3485(m, o, j, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = ae
	goto c
i:
	m.StepsLeft = b - 1
	Fn3453(m, j, l2, c+12)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = j
	goto c
n:
	m.StepsLeft = b - 1
	Fn4546(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
o:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if ap&2 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = B
	D = aq
	goto p
}
func Fn3524(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, g, h, C, D, E, F, b, G, H, k, I, r, J, s, K int32
	var L, N, O, i, l, P, t, Q, n, R, S, T, U, V, j, u int32
	var W, v, X, Y, Z, o, aa, ab, ac, p, w, ad, x, ae, af, e int32
	var ag, ah, y, ai, aj, ak, q, d, al, am, an, z, ao, ap, A, aq int32
	var f int32
	var ar, as, at, au, av int64
	B = m.G0
	g = B - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = l0 + 4
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = c - 1
	b = Fn3190(m, h, D, g+12, E+F)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(O)+12))
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(l) <= 12 {
		goto h
	}
	j = l - 1
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(u) <= uint32(j) {
		goto i
	}
	v = j
j:
	X = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+v*20)+11)))
	if Y&6 == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + Z
	as = *(*int64)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ab != 10 {
		goto k
	}
l:
	f = l1 + 28
b:
	m.G0 = g + 16
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if I == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	s = J - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = c - 1
	Fn4546(m, K)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = N
	goto b
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ak
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if al == 10 {
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = d
c:
	f = l1 + 28
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	e = Fn4851(m)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c - 1
	Fn4365(m, 8, 8494786, y)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aj + 28
	goto b
h:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	t = l << 1
	if int32(uint32(P)>>(uint(t)%32))&192 == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + Q
	ar = *(*int64)(unsafe.Add(a, uint32(n)))
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if S != 10 {
		goto n
	}
o:
	f = l1 + 28
	goto b
n:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if int32(uint32(V)>>(uint(t)%32))&128 == 0 {
		goto e
	}
	goto o
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if W&64 == 0 {
		goto d
	}
	v = u
	goto j
k:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(w) <= uint32(j) {
		goto p
	}
	x = j
q:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+28))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+x*20)+11)))
	if af&4 == 0 {
		goto e
	}
	goto l
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if ad&64 == 0 {
		goto e
	}
	x = w
	goto q
m:
	au = *(*int64)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	z = an - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == 0 {
		goto r
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ap == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aq + 1
	goto c
r:
	m.StepsLeft = c - 1
	Fn4869(m, d)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3535(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, I, h, J, d, j, p, K, l, L, N, O, P, Q, q, f int32
	var R, r, n, S, s, T, t, u, v, w, e, x, U, V, W, i int32
	var X, Y, c, y, Z, aa, ab, z, ac, A, ad, ae, B, af, C, g int32
	var ag, D, o, ah, E, ai, aj, ak, F, al, am, G, an, ao, H int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J == 6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x != 6 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if X&64 != 0 {
		c = i
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	c = i
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = af + y
	m.StepsLeft = b - 1
	g = Fn4873(m, C&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	D = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != 0 {
		goto g
	}
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = ah + 1
	if E != 0 {
		goto i
	}
j:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj&ai&512 | 22
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto b
	}
k:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = ao
l:
	m.StepsLeft = b
	return H + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = Q + p
	m.StepsLeft = b - 1
	f = Fn4873(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	r = f + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto n
	}
o:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = S + 1
	if s != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O&P&512 | 22
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + T
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	u = t
r:
	v = u
	w = 262
s:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	H = l1
	goto l
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + K
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		v = l
		w = 6
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
	u = l
	goto r
a:
	m.StepsLeft = b
	return 0
n:
	base.MemoryCopy(m, r, d+16, n)
	goto o
p:
	base.MemoryCopy(m, r+n, j+16, s)
	goto q
e:
	if x == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	V = Fn4570(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto c
t:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto u
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Z != 0 {
		goto v
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ac&64 != 0 {
		goto x
	}
	A = 262
y:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = A
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		goto k
	}
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	goto w
x:
	A = 6
	goto y
g:
	base.MemoryCopy(m, D, e+16, o)
	goto h
i:
	base.MemoryCopy(m, D+o, c+16, E)
	goto j
}
func Fn3539(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, I, h, J, d, j, p, K, l, L, N, O, P, Q, q, f int32
	var R, r, n, S, s, T, t, u, v, w, x, U, V, W, i, X int32
	var Y, c, e, y, Z, aa, ab, z, ac, A, ad, ae, B, af, C, g int32
	var ag, D, o, ah, E, ai, aj, ak, F, al, am, G, an, ao, H int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J == 6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x != 6 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if X&64 != 0 {
		c = i
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	c = i
c:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = af + y
	m.StepsLeft = b - 1
	g = Fn4873(m, C&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	D = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto g
	}
h:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = ah + 1
	if E != 0 {
		goto i
	}
j:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ai&aj&512 | 22
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto b
	}
k:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = ao
l:
	m.StepsLeft = b
	return H + 28
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = Q + p
	m.StepsLeft = b - 1
	f = Fn4873(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	r = f + 16
	n = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if n != 0 {
		goto n
	}
o:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = S + 1
	if s != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O&P&512 | 22
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + T
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	u = t
r:
	v = u
	w = 262
s:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	H = l1
	goto l
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + K
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		v = l
		w = 6
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
	u = l
	goto r
a:
	m.StepsLeft = b
	return 0
n:
	base.MemoryCopy(m, r, j+16, n)
	goto o
p:
	base.MemoryCopy(m, r+n, d+16, s)
	goto q
e:
	if x == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	V = Fn4570(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
	goto c
t:
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto u
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Z != 0 {
		goto v
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ac&64 != 0 {
		goto x
	}
	A = 262
y:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = A
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		goto k
	}
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	goto w
x:
	A = 6
	goto y
g:
	base.MemoryCopy(m, D, c+16, o)
	goto h
i:
	base.MemoryCopy(m, D+o, e+16, E)
	goto j
}
func Fn3589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, j, d, N, w, O, P, f, Q, e, q, r, R, o, x, k int32
	var S, s, t, y, z, h, p, T, U, A, i, V, W, X, Y, Z int32
	var B, aa, C, ab, ac, ad, ae, l, af, ag, ah, ai, aj, ak, n, al int32
	var am, an, ao, ap, aq, D, ar, E, as, at, g, F, au, av, aw, ax int32
	var ay, u, az, G, aA, H, aB, aC, aD, I int32
	var c, J, v, K float64
	_, _ = ah, aw
	L = m.G0
	j = L - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if N != 0 {
		goto j
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch Q - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	default:
	case 8:
		goto r
	}
	m.StepsLeft = b - 1
	Fn3619(m, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aq == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ar - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4546(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if az == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aA - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4546(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = aD + 28
s:
	m.G0 = j + 16
	m.StepsLeft = b
	return I
j:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
	goto k
g:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	m.StepsLeft = b - 1
	aw = Fn4453(m, av, F, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	F = g
	goto g
r:
	m.StepsLeft = b - 1
	Fn3162(m, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	g = ao
	goto b
n:
	g = 1
	goto b
m:
	g = 0
	goto b
p:
	c = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto t
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto u
	}
	n = base.I32_trunc_sat_f64_s(c)
h:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) != 0 {
		g = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn4556(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = n
	goto b
d:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	m.StepsLeft = b - 1
	ah = Fn4437(m, ag, l, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
l:
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8513235, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[44]))
	if Y != 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, _consts[25]))
	l = ae
	goto d
o:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	g = W
	goto b
q:
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < q {
		l = e
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q <= 47 {
		goto w
	}
x:
	o = e + 16
	x = j + 12
	k = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	s = base.B2i32(S == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(o+s))))
	if base.B2i32(t == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		i = k
		goto c
	}
	y = r - s
	z = 10
	if base.B2i32(z < y)|base.B2i32(y == z)&base.B2i32(51 <= t) != 0 {
		i = k
		goto c
	}
	h = t - 48
	p = s + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	if r == p {
		goto z
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	A = (U - 48) & 255
	if 9 < uint32(A) {
		i = k
		goto c
	}
	h = h*10 + A
	p = p + 1
	goto y
w:
	if q != 45 {
		l = e
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((R-58)&255) < 246 {
		l = e
		goto d
	}
	goto x
A:
	if i == 0 {
		l = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	F = V
	goto g
c:
	goto A
z:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if T == 45 {
		goto B
	}
	if h < 0 {
		i = k
		goto c
	}
C:
	i = 1
	goto c
B:
	if h-1 < 0 {
		i = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0 - h
	goto C
a:
	m.StepsLeft = b
	return 0
v:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if Z == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aa - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4546(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = ad
	goto s
t:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = 0
	goto h
u:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	J = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), J)), c)
	if base.F64_lt(v, float64(0)) != 0 {
		goto D
	}
	K = v
E:
	n = base.I32_trunc_sat_f64_u(K)
	goto h
D:
	K = base.F64_add(base.F64_ceil(v), J)
	goto E
}
func Fn3629(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, H, l, q, r, I, n, i, s, t, u, j, v, w, J, x int32
	var K, L, N, y, O, z, P, Q, g, f, R, A, S, T, U, V int32
	var d, W, X, Y, Z, aa, ab, k, ac, ad, ae, B, af, ag, C, ah int32
	var ai, aj, ak, al, am, an, h, ao, ap, aq, o, ar, D, as, E, at int32
	var au, av int32
	var c, F, p, G float64
	_, _ = ai, ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + H
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if q == 12 {
		goto j
	}
	n = q
	i = l
k:
	switch n - 7 {
	case 0:
		g = i
		goto d
	default:
		j = n
		v = i
	case 3:
		goto l
	}
m:
	switch j - 6 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if 3 <= uint32(j) {
		goto p
	}
	if j != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ar == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	E = as - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4546(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return av + 28
j:
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	n = I
	i = r
	goto k
d:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(R) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	A = Fn4433(m, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if T&64 != 0 {
		d = A
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = U - 1
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	d = V
f:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch W - 1 {
	case 0:
		goto r
	case 1:
		h = 0
		goto c
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		C = e
		goto g
	default:
	case 8:
		goto v
	}
	m.StepsLeft = b - 1
	Fn3630(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	t = s + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if u == 7 {
		g = t
		goto d
	}
	j = u
	v = t
	goto m
n:
	y = 0
	m.StepsLeft = b - 1
	Fn4371(m, y, 8416386, y)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
o:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J == 1 {
		goto w
	}
	x = 0
x:
	K = *(*int32)(unsafe.Add(a, uint32(w)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+52))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, w, e+x)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
w:
	x = 16
	goto x
a:
	m.StepsLeft = b
	return 0
p:
	z = 0
	m.StepsLeft = b - 1
	Fn4371(m, z, 8490065, z)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
q:
	d = f
	goto f
c:
	m.StepsLeft = b - 1
	ao = Fn4462(m, d, h)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn3162(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	h = am
	goto c
g:
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	ai = Fn4459(m, d, ah)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
r:
	C = 11293488
	goto g
u:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y&64 == 0 {
		goto y
	}
z:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto A
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto B
	}
	k = base.I32_trunc_sat_f64_s(c)
h:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(k)) == 0 {
		goto C
	}
D:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ad&64 != 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	B = ae - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4465(m, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
s:
	h = 1
	goto c
t:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	h = X
	goto c
y:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
	goto z
A:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = 0
	goto h
B:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	F = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), F)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto E
	}
	G = p
F:
	k = base.I32_trunc_sat_f64_u(G)
	goto h
E:
	G = base.F64_add(base.F64_ceil(p), F)
	goto F
C:
	m.StepsLeft = b - 1
	Fn4556(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto D
i:
	ag = *(*int32)(unsafe.Add(a, _consts[44]))
	if ag == 0 {
		h = k
		goto c
	}
	goto b
	goto b
}
func Fn3633(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, D, i, o, p, q, r, s, l, E, F, t, j, u, G, v int32
	var H, I, J, w, K, x, L, N, g, f, O, y, P, Q, R, S int32
	var d, T, U, V, W, X, Y, k, Z, aa, ab, z, ac, ad, A, ae int32
	var af, ag, ah, ai, aj, ak, h, al, am, an int32
	var c, B, n, C float64
	_, _ = af, al
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + D
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch o - 7 {
	case 0:
		g = i
		goto d
	default:
		s = i
		l = o
	case 3:
		goto i
	}
j:
	if l == 0 {
		goto k
	}
	t = s
	j = l
l:
	switch j - 6 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if 3 <= uint32(j) {
		goto o
	}
	if j != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return an + 28
d:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(O) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	y = Fn4433(m, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Q&64 != 0 {
		d = y
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R - 1
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	d = S
e:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch T - 1 {
	case 0:
		goto q
	case 1:
		h = 0
		goto c
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		A = e
		goto f
	default:
	case 8:
		goto u
	}
	m.StepsLeft = b - 1
	Fn3630(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = p + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if r == 7 {
		g = q
		goto d
	}
	s = q
	l = r
	goto j
k:
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		F = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
		t = 11295328
		j = F
		goto l
	}
a:
	m.StepsLeft = b
	return 0
m:
	w = 0
	m.StepsLeft = b - 1
	Fn4371(m, w, 8416386, w)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G == 1 {
		goto v
	}
	v = 0
w:
	H = *(*int32)(unsafe.Add(a, uint32(u)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+52))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, u, e+v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
v:
	v = 16
	goto w
o:
	x = 0
	m.StepsLeft = b - 1
	Fn4371(m, x, 8490065, x)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
p:
	d = f
	goto e
c:
	m.StepsLeft = b - 1
	al = Fn4462(m, d, h)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn3162(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	h = aj
	goto c
f:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	af = Fn4459(m, d, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
q:
	A = 11293488
	goto f
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if V&64 == 0 {
		goto x
	}
y:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto z
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto A
	}
	k = base.I32_trunc_sat_f64_s(c)
g:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(k)) == 0 {
		goto B
	}
C:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aa&64 != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ab - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4465(m, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
r:
	h = 1
	goto c
s:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	h = U
	goto c
x:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
	goto y
z:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = 0
	goto g
A:
	m.StepsLeft = b - 1
	Fn4555(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	B = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), B)), c)
	if base.F64_lt(n, float64(0)) != 0 {
		goto D
	}
	C = n
E:
	k = base.I32_trunc_sat_f64_u(C)
	goto g
D:
	C = base.F64_add(base.F64_ceil(n), B)
	goto E
B:
	m.StepsLeft = b - 1
	Fn4556(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto C
h:
	ad = *(*int32)(unsafe.Add(a, _consts[44]))
	if ad == 0 {
		h = k
		goto c
	}
	goto b
	goto b
}
func Fn3646(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g, G, c, H, I, J, l, h, K, L, N, O, P, Q, R int32
	var S, f, e, r, T, s, U, V, W, X, Y, i, Z, j, aa, ab int32
	var ac, t, ad, ae, af, ag, ah, ai, aj, n, ak, u, al, v, am, an int32
	var ao, w, ap, x, y, aq, z, o, ar, as, at, au, A, k, av, aw int32
	var B, ax, ay, p, az, C, aA, D, aB, aC, aD, E, aE, q, aF, aG int32
	var aH, d int32
	var aI, aJ int64
	F = m.G0
	g = F - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch H - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x == 10 {
		goto m
	}
	z = c
	o = x
n:
	switch o {
	case 0:
		A = 8463158
		goto e
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	au = Fn656(m, o)
	a = m.M
	b = m.StepsLeft
	k = au
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8456218, g)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = B
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ax)+12)) = -1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if az == B {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aA - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4546(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	aD = *(*int32)(unsafe.Add(a, _consts[44]))
	if aD != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if aE != 1 {
		d = E
		goto b
	}
	q = E
g:
	m.StepsLeft = b - 1
	aF = Fn3194(m, l0, q)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
c:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aH
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+256))
	if L == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	ah = Fn3647(m, c, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ak == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	v = al - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4546(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	ao = *(*int32)(unsafe.Add(a, _consts[44]))
	if ao != 0 {
		goto c
	}
	if ah != 0 {
		goto s
	}
	d = l1 + 28
	goto b
k:
	aI = *(*int64)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + J
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l))) = aI
	d = l1 + 28
	goto b
r:
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(N) < 1073741824 {
		f = h
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn4279(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[44]))
	if Q == 0 {
		f = O
		goto i
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
	goto c
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if e != 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = X
j:
	aJ = *(*int64)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(j))) = aJ
	ab = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ab == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	ae = Fn4429(m, i, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = ae
		ag = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = ag + 28
		goto b
	}
a:
	m.StepsLeft = b
	return 0
t:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(r) < 2 {
		i = e
		goto j
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 == 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	s = Fn4433(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	i = s
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(e))) = r - 1
	goto w
u:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	ac = *(*int32)(unsafe.Add(a, _consts[44]))
	if ac != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if ad == 1 {
		q = t
		goto g
	}
	d = t
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if ap == 1 {
		q = w
		goto g
	}
	d = w
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	z = y + 8
	o = aq
	goto n
e:
	k = A
	goto d
p:
	A = 8477279
	goto e
o:
	k = 8481381
	goto d
q:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	k = at + 16
	goto d
}
func Fn3648(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, g, q, l, r, F, G, c, H, I, n, s, t, J, h, K int32
	var L, N, O, P, Q, R, S, f, e, u, T, v, U, V, W, X int32
	var Y, i, Z, j, aa, w, ab, ac, ad, x, ae, af, ag, ah, ai, aj int32
	var ak, y, al, z, A, am, B, o, an, ao, ap, aq, C, k, ar, as int32
	var at, au, D, av, p, aw, ax, ay, d int32
	var az, aA int64
	E = m.G0
	g = E - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if r != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3171(m, q, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = 11295328
e:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch H - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z == 10 {
		goto m
	}
	B = c
	o = z
n:
	switch o {
	case 0:
		C = 8463158
		goto f
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	aq = Fn656(m, o)
	a = m.M
	b = m.StepsLeft
	k = aq
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8456218, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+12)) = -1
	au = *(*int32)(unsafe.Add(a, _consts[44]))
	if au != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if av != 1 {
		d = D
		goto b
	}
	p = D
g:
	m.StepsLeft = b - 1
	aw = Fn3194(m, l0, p)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = aw
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
j:
	if r != 10 {
		c = l
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	c = F + 8
	goto e
a:
	m.StepsLeft = b
	return 0
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ay
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+256))
	if L == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	ai = Fn3647(m, c, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[44]))
	if ak != 0 {
		goto c
	}
	if ai != 0 {
		goto s
	}
	d = l1 + 28
	goto b
k:
	az = *(*int64)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + I
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(n))) = az
	if s&65280 != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	d = l1 + 28
	goto b
t:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	goto u
r:
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(N) < 1073741824 {
		f = h
		goto h
	}
	m.StepsLeft = b - 1
	O = Fn4279(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[44]))
	if Q == 0 {
		f = O
		goto h
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
	goto c
h:
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if e != 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = X
i:
	aA = *(*int64)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(j))) = aA
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ac == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	af = Fn4429(m, i, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ah + 28
	goto b
v:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(u) < 2 {
		i = e
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 == 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	v = Fn4433(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	i = v
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = u - 1
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	ad = *(*int32)(unsafe.Add(a, _consts[44]))
	if ad != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if ae == 1 {
		p = x
		goto g
	}
	d = x
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if al == 1 {
		p = y
		goto g
	}
	d = y
	goto b
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	o = am
	goto n
f:
	k = C
	goto d
p:
	C = 8477279
	goto f
o:
	k = 8481381
	goto d
q:
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	k = ap + 16
	goto d
}
func Fn3651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e, ah, c, ai, aj, ak, al, am, g, n, I, an, J, o, K int32
	var j, k, ao, L, ap, aq, N, p, O, q, h, ar, r, s, as, P int32
	var t, u, v, Q, R, S, w, T, x, y, at, U, au, av, aw, ax int32
	var ay, f, az, aA, z, A, aB, V, B, C, D, W, X, Y, E, Z int32
	var F, G, aC, aa, aD, aE, aF, aG, d, ab, ac, ad, aH, H, ae, aI int32
	var l, aJ, af, aK, i, aL, aM, aN, aO int32
	var aP int64
	_ = ak
	ag = m.G0
	e = ag - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ai&10 != 0 {
		goto l
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aj&16 == 0 {
		goto m
	}
n:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = am
o:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = *(*int32)(unsafe.Add(a, uint32(n+(I|an)<<2)))
	if J == -1 {
		goto e
	}
	o = J + n
	K = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if K == c {
		q = o
		goto f
	}
	j = o
	k = K
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(ao != I) != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != ap {
		goto g
	}
	m.StepsLeft = b - 1
	aq = Fn6380(m, k+16, c+16, L)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		q = j
		goto f
	}
g:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N == -1 {
		goto e
	}
	p = N + n
	O = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if O != c {
		j = p
		k = O
		goto p
	}
	q = p
f:
	h = q
q:
	if h == 0 {
		goto r
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ay != 12 {
		d = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if az != 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	if c == z {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A == aB {
		goto t
	}
u:
	G = 11295328
	switch l2 - 1 {
	case 0:
		goto v
	default:
	case 2, 4:
		d = G
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	if aC&2 != 0 {
		goto w
	}
	aa = 8593637
x:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8527734, e+16)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if l2 != 2 {
		d = G
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[44]))
	if aE != 0 {
		d = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	i = f
d:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aL))) = i
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 12
h:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 32
	m.StepsLeft = b
	return aO + 28
c:
	m.StepsLeft = b - 1
	Fn4256(m, l2, l1, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto h
a:
	switch l2 {
	case 0, 3:
		goto y
	default:
		i = d
		goto d
	}
z:
	m.StepsLeft = b - 1
	aF = Fn4439(m, g, c, 11295328)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	i = aF
	goto d
l:
	g = 11295496
	goto o
m:
	m.StepsLeft = b - 1
	ak = Fn3122(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		goto n
	}
b:
	m.StepsLeft = b
	return 0
e:
	h = 0
	goto q
r:
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	if c == r {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s == as {
		goto A
	}
B:
	y = 11295328
	switch l2 - 1 {
	case 0:
		goto z
	default:
	case 2, 4:
		d = y
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	if at&2 != 0 {
		goto C
	}
	U = 8593637
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8527734, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if l2 != 2 {
		d = y
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[44]))
	if av != 0 {
		d = y
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn4437(m, g, c, 11295328)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	i = aw
	goto d
A:
	P = 16
	t = 0
	if s == t {
		x = t
		goto i
	}
	u = c + P
	v = r + P
	Q = s
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if R == S {
		goto F
	}
	x = R - S
i:
	if x == 0 {
		goto c
	}
	goto B
F:
	w = 1
	T = Q - w
	if T != 0 {
		u = u + w
		v = v + w
		Q = T
		goto E
	}
	x = t
	goto i
C:
	U = 8579368
	goto D
s:
	d = f
	goto a
t:
	V = 16
	B = 0
	if A == B {
		F = B
		goto j
	}
	C = c + V
	D = z + V
	W = A
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if X == Y {
		goto H
	}
	F = X - Y
j:
	if F == 0 {
		goto c
	}
	goto u
H:
	E = 1
	Z = W - E
	if Z != 0 {
		C = C + E
		D = D + E
		W = Z
		goto G
	}
	F = B
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	i = f
	goto d
w:
	aa = 8579368
	goto x
y:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ab&65280 == 0 {
		l = d
		goto k
	}
	if ab&255 == 10 {
		goto I
	}
	H = d
J:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
	l = H
k:
	aP = *(*int64)(unsafe.Add(a, uint32(l)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = l0 + aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(af))) = aP
	goto h
I:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = ac + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+17)))
	if aH == 0 {
		l = ad
		goto k
	}
	H = ad
	goto J
}
func Fn3692(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, J, l, v, w, K, h, x, L, N, O, c, i, y, P int32
	var z, j, Q, R, A, S, n, e, T, U, o, V, W, X, f, Y int32
	var Z, k, aa, ab, ac, ad, ae, p, B, q, af, ag, ah, ai, C, aj int32
	var ak, al, r, am, D, an, E, ao, ap, aq, F, ar, s, as, G, at int32
	var g, au, t, u, av, H, aw, ax, ay int32
	var az int64
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + J
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if v == 12 {
		goto i
	}
	h = l
	x = v
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + O
	i = l0 + N
	switch x&255 - 8 {
	case 0:
		z = h
		goto d
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3389(m, h, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if am == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	E = an - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4546(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if ar == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	G = as - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	if G != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if au != 12 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	av = *(*int32)(unsafe.Add(a, uint32(t)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if H&65280 == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
g:
	m.StepsLeft = b - 1
	Fn4546(m, s)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return ay + 28
i:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	h = w
	x = K
	goto j
d:
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if Q == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	A = Fn4570(m, i)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = A
	e = A
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+36))
	m.StepsLeft = b - 1
	o = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, n, 1, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if o == 0 {
		goto o
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ae != 15 {
		p = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
b:
	if e == 0 {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&64 != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	C = ai - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
k:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if P != 8 {
		goto l
	}
	z = y + 8
	goto d
m:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	n = R
	e = 0
	goto n
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	B = L & 3
	if B == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if af&33554431 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3170(m, c, p, q, B)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
o:
	W = *(*int32)(unsafe.Add(a, uint32(j)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	m.StepsLeft = b - 1
	f = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, n, 1, d, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if c == f {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, _consts[44]))
	if ad == 0 {
		p = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
p:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Z != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if aa != 1 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(k)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(f))) = az
	m.StepsLeft = b - 1
	Fn4869(m, k)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3693(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, F, l, G, H, g, u, v, I, J, h, K, L, c, N int32
	var w, O, x, j, P, Q, y, R, e, n, S, T, o, U, V, W int32
	var f, X, Y, k, Z, aa, ab, ac, ad, p, z, q, ae, af, ag, ah int32
	var A, ai, aj, ak, B, al, r, am, C, an, i, ao, s, t, ap, D int32
	var aq, ar, as int32
	var at int64
	E = m.G0
	d = E - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if G == 12 {
		goto h
	}
	g = l
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if I == 0 {
		goto j
	}
	h = v
k:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch N - 8 {
	case 0:
		x = g
		goto d
	default:
	case 2:
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn3389(m, g, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if al == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	C = am - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	if C != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ao != 12 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if D&65280 == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
f:
	m.StepsLeft = b - 1
	Fn4546(m, r)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
e:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return as + 28
h:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	g = H
	goto i
j:
	m.StepsLeft = b - 1
	Fn3171(m, u, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		h = 11295328
		goto k
	}
b:
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if P == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	y = Fn4570(m, h)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	e = y
	n = y
o:
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+36))
	m.StepsLeft = b - 1
	o = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, n, 1, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if o == 0 {
		goto p
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ad != 15 {
		p = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	if e == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ag&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto c
l:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if O != 8 {
		goto m
	}
	x = w + 8
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	z = K & 3
	if z == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if ae&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3170(m, c, p, q, z)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
n:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 0
	n = Q
	goto o
p:
	V = *(*int32)(unsafe.Add(a, uint32(j)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	m.StepsLeft = b - 1
	f = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, n, 1, d, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if c == f {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, _consts[44]))
	if ac == 0 {
		p = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Y != 10 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if Z != 1 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(f))) = at
	m.StepsLeft = b - 1
	Fn4869(m, k)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3694(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, C, d, U, V, o, f, W, p, g, X, e, D, E, Y int32
	var q, Z, aa, ab, ac, ad, r, ae, s, af, F, ag, ah, ai, aj, G int32
	var ak, h, H, al, am, I, J, an, t, j, u, K, ao, L, v, N int32
	var k, l, ap, O, aq, ar, P, w, Q, x, y, R, as, at, z, au int32
	var av, aw, i, ax, ay, n, az, aA, aB, aC, aD, A, S, B, aE, aF int32
	var aG int32
	var aH int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + T
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = V + o&-4
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if U == W {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+36))
	m.StepsLeft = b - 1
	z = m.T0[at].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, R, 1, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if z == 0 {
		goto k
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aD != 15 {
		A = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aG + 28
j:
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= p {
		goto l
	}
	if 0 < p {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(H) {
		goto m
	}
	t = h
n:
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+12))
	L = *(*int32)(unsafe.Add(a, uint32(u+(K|ao)<<2)))
	if L == -1 {
		goto e
	}
	v = L + u
	N = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if N == j {
		x = v
		goto f
	}
	k = v
	l = N
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(ap != K) != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O != aq {
		goto g
	}
	m.StepsLeft = b - 1
	ar = Fn6380(m, l+16, j+16, O)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		x = k
		goto f
	}
g:
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if P == -1 {
		goto e
	}
	w = P + u
	Q = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if Q != j {
		k = w
		l = Q
		goto o
	}
	x = w
f:
	y = x
p:
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto a
l:
	g = p + d
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if X == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&7296 == 0 {
		goto h
	}
	if D&128 == 0 {
		goto q
	}
r:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ae == 8 {
		goto s
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3137(m, e, 8392687)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
h:
	G = o & 3
	if G == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3170(m, c, g, e, G)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
q:
	E = *(*int32)(unsafe.Add(a, _consts[177]))
	if E == 0 {
		goto v
	}
	q = E
w:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if q == Z {
		goto x
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aa&8 == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	m.StepsLeft = b - 1
	ad = Fn4293(m, ac, q)
	a = m.M
	b = m.StepsLeft
	r = ad
i:
	if r != 0 {
		goto h
	}
	goto r
v:
	m.StepsLeft = b - 1
	Y = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	q = Y
	goto w
x:
	r = 1
	goto i
y:
	r = 0
	goto i
s:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if F&65280 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
	goto a
t:
	m.StepsLeft = b - 1
	Fn3135(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		goto u
	}
b:
	m.StepsLeft = b
	return 0
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if al&64 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H - 1
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = am
A:
	m.StepsLeft = b - 1
	J = Fn4433(m, I)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	t = J
	goto n
z:
	I = h
	goto A
e:
	y = 0
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	S = o & 3
	if S == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if B == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if aE&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3170(m, c, A, B, S)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
k:
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+20))
	m.StepsLeft = b - 1
	i = m.T0[aw].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, R, 1, f, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if c == i {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, _consts[44]))
	if aC == 0 {
		A = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ay != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if az != 1 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(i))) = aH
	m.StepsLeft = b - 1
	Fn4869(m, n)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3713(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, d, H, l, t, u, I, h, v, J, K, c, i, w, L, x int32
	var j, N, O, y, P, e, n, Q, R, o, S, T, U, f, V, W int32
	var k, X, Y, Z, aa, ab, z, ac, ad, A, ae, af, ag, p, ah, B int32
	var ai, C, aj, ak, al, D, am, q, an, E, ao, g, ap, r, s, aq int32
	var F, ar, as, at int32
	var au int64
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + H
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if t == 12 {
		goto i
	}
	h = l
	v = t
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + K
	i = l0 + J
	switch v&255 - 8 {
	case 0:
		x = h
		goto d
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3389(m, h, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ah == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ai - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4546(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if am == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	E = an - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	if E != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ap != 12 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if F&65280 == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
g:
	m.StepsLeft = b - 1
	Fn4546(m, q)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return at + 28
i:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	h = u
	v = I
	goto j
d:
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if N == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	y = Fn4570(m, i)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = y
	n = y
n:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	m.StepsLeft = b - 1
	o = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, n, 2, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if o == 0 {
		goto o
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ab != 15 {
		z = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
b:
	if e == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ad - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
k:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if L != 8 {
		goto l
	}
	x = w + 8
	goto d
m:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	e = 0
	n = O
	goto n
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	goto b
o:
	T = *(*int32)(unsafe.Add(a, uint32(j)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.StepsLeft = b - 1
	f = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, n, 2, d, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == f {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, _consts[44]))
	if aa == 0 {
		z = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if W != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X != 1 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(k)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(f))) = au
	m.StepsLeft = b - 1
	Fn4869(m, k)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3718(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, c, p, W, k, B, C, X, D, d, Y, f, Z, q int32
	var g, aa, e, E, F, ab, r, ac, ad, ae, af, ag, s, ah, t, ai int32
	var G, aj, ak, al, am, an, ao, h, H, ap, aq, I, J, ar, u, j int32
	var v, K, as, L, w, N, l, n, at, O, au, av, P, x, Q, y int32
	var z, R, aw, ax, A, ay, az, aA, i, aB, aC, o, aD, aE, aF, aG int32
	var aH, S, aI int32
	var aJ int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + V
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + W
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch B - 8 {
	case 0:
		D = k
		goto e
	case 1:
		goto d
	case 2:
		goto k
	default:
	}
	if B != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn3389(m, k, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aI + 28
c:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	m.StepsLeft = b - 1
	A = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, R, 2, f)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if A == 0 {
		goto l
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aH != 15 {
		S = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
n:
	if 0 < q {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(H) {
		goto o
	}
	u = h
p:
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = *(*int32)(unsafe.Add(a, uint32(u)+12))
	L = *(*int32)(unsafe.Add(a, uint32(v+(K|as)<<2)))
	if L == -1 {
		goto g
	}
	w = L + v
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if N == j {
		y = w
		goto h
	}
	l = w
	n = N
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(at != K) != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+12))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O != au {
		goto i
	}
	m.StepsLeft = b - 1
	av = Fn6380(m, n+16, j+16, O)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		y = l
		goto h
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if P == -1 {
		goto g
	}
	x = P + v
	Q = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if Q != j {
		l = x
		n = Q
		goto q
	}
	y = x
h:
	z = y
r:
	if z == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	goto a
s:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3137(m, e, 8392687)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = T + U
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y != Z {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q < 16 {
		goto n
	}
	g = q + d
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aa == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E&7296 == 0 {
		goto a
	}
	if E&128 == 0 {
		goto v
	}
w:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ah != 8 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if G&65280 == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
	goto a
k:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if X != 8 {
		goto d
	}
	D = C + 8
	goto e
v:
	F = *(*int32)(unsafe.Add(a, _consts[177]))
	if F == 0 {
		goto x
	}
	r = F
y:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r == ac {
		goto z
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ad&8 == 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+32))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	m.StepsLeft = b - 1
	ag = Fn4293(m, af, r)
	a = m.M
	b = m.StepsLeft
	s = ag
j:
	if s != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	ab = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	r = ab
	goto y
z:
	s = 1
	goto j
A:
	s = 0
	goto j
b:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn3135(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto u
o:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ap&64 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H - 1
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = aq
C:
	m.StepsLeft = b - 1
	J = Fn4433(m, I)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	u = J
	goto p
B:
	I = h
	goto C
g:
	z = 0
	goto r
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	goto a
l:
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	m.StepsLeft = b - 1
	i = m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, R, 2, f, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if c == i {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, _consts[44]))
	if aG == 0 {
		S = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
D:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aC != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if aD != 1 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(i))) = aJ
	m.StepsLeft = b - 1
	Fn4869(m, o)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3792(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, I, j, t, u, J, k, v, K, L, c, w, N, x, h int32
	var l, O, P, y, Q, e, n, R, S, o, T, U, V, f, W, X int32
	var i, Y, Z, aa, ab, z, A, ac, ad, B, ae, af, p, ag, C, ah int32
	var D, ai, aj, ak, E, al, q, am, F, an, g, ao, r, s, ap, G int32
	var aq, ar, as int32
	var at int64
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + I
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t == 12 {
		goto i
	}
	k = j
	v = t
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + L
	switch v&255 - 8 {
	case 0:
		x = k
		goto d
	default:
	case 2:
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ag == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ah - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4546(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if al == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(E)))
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	if F != 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ao != 12 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if G&65280 == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
g:
	m.StepsLeft = b - 1
	Fn4546(m, q)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
f:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return as + 28
i:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	k = u
	v = J
	goto j
a:
	if e == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	B = ad - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	l = l0 + K
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if O == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	y = Fn4570(m, l)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = y
	n = y
o:
	R = *(*int32)(unsafe.Add(a, uint32(h)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+36))
	m.StepsLeft = b - 1
	o = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, n, 5, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if o == 0 {
		goto p
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if z == 15 {
		goto m
	}
	if z != 0 {
		A = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto a
k:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if N != 8 {
		goto l
	}
	x = w + 8
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto a
n:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	e = 0
	n = P
	goto o
b:
	m.StepsLeft = b
	return 0
p:
	U = *(*int32)(unsafe.Add(a, uint32(h)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	m.StepsLeft = b - 1
	f = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, n, 5, d, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if c == f {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, _consts[44]))
	if ab == 0 {
		A = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if X != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if Y != 1 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(f))) = at
	m.StepsLeft = b - 1
	Fn4869(m, i)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3797(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, c, A, X, o, B, C, Y, D, d, Z, f, aa, p int32
	var g, ab, e, E, F, ac, q, ad, ae, af, ag, ah, r, ai, s, aj int32
	var G, ak, al, am, an, ao, h, H, ap, aq, I, J, ar, t, j, u int32
	var K, as, L, v, N, k, l, at, O, au, av, P, w, Q, x, y int32
	var R, aw, ax, z, ay, az, aA, i, aB, aC, n, aD, aE, aF, aG, S int32
	var T, aH int32
	var aI int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + W
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + X
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch B - 8 {
	case 0:
		D = o
		goto e
	case 1:
		goto d
	case 2:
		goto k
	default:
	}
	if B != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
a:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aH + 28
c:
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	m.StepsLeft = b - 1
	z = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, R, 5, f)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if z == 0 {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if S == 15 {
		goto m
	}
	if S != 0 {
		T = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
o:
	if 0 < p {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(H) {
		goto p
	}
	t = h
q:
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = *(*int32)(unsafe.Add(a, uint32(t)+12))
	L = *(*int32)(unsafe.Add(a, uint32(u+(K|as)<<2)))
	if L == -1 {
		goto g
	}
	v = L + u
	N = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if N == j {
		x = v
		goto h
	}
	k = v
	l = N
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(at != K) != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O != au {
		goto i
	}
	m.StepsLeft = b - 1
	av = Fn6380(m, l+16, j+16, O)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		x = k
		goto h
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if P == -1 {
		goto g
	}
	w = P + u
	Q = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if Q != j {
		k = w
		l = Q
		goto r
	}
	x = w
h:
	y = x
s:
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto a
t:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&128 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3137(m, e, 8392687)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = U + V
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z != aa {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if p < 16 {
		goto o
	}
	g = p + d
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ab == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E&7296 == 0 {
		goto a
	}
	if E&128 == 0 {
		goto w
	}
x:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ai != 8 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if G&65280 == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
	goto a
k:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if Y != 8 {
		goto d
	}
	D = C + 8
	goto e
w:
	F = *(*int32)(unsafe.Add(a, _consts[177]))
	if F == 0 {
		goto y
	}
	q = F
z:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if q == ad {
		goto A
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ae&8 == 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	m.StepsLeft = b - 1
	ah = Fn4293(m, ag, q)
	a = m.M
	b = m.StepsLeft
	r = ah
j:
	if r != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	ac = Fn3101(m)
	a = m.M
	b = m.StepsLeft
	q = ac
	goto z
A:
	r = 1
	goto j
B:
	r = 0
	goto j
b:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	Fn3135(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto v
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ap&64 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H - 1
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = aq
D:
	m.StepsLeft = b - 1
	J = Fn4433(m, I)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	t = J
	goto q
C:
	I = h
	goto D
g:
	y = 0
	goto s
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	goto a
l:
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	m.StepsLeft = b - 1
	i = m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, R, 5, f, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if c == i {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, _consts[44]))
	if aG == 0 {
		T = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
E:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aC != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if aD != 1 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(i))) = aI
	m.StepsLeft = b - 1
	Fn4869(m, n)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3842(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, d, L, k, N, c, h, O, P, t, Q, R, S, T, U, l int32
	var V, u, W, v, X, Y, n, Z, aa, ab, e, ac, ad, ae, af, ag int32
	var ah, w, ai, aj, x, ak, al, y, am, i, an, z, ao, A, ap, aq int32
	var o, ar, as, B, at, f, p, au, av, C, aw, ax, ay, q, D, j int32
	var az, E, aA, aB, F, G, H, r, aC, s, aD, aE, g, I, aF, aG int32
	var J int32
	K = m.G0
	d = K - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N == 8 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3839(m, k, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if V == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	v = W - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = aG
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return J
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if au&16 == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	C = av - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	if C == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	q = 0
	D = h
j:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(f)+44))
	E = j + az + 3
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aA != 1 {
		goto k
	}
	H = E
l:
	r = H << 4
	aC = *(*int32)(unsafe.Add(a, _consts[178]))
	s = *(*int32)(unsafe.Add(a, _consts[179]))
	if uint32(aC-s) < uint32(r) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[179])) = s + r
	g = s
	I = q
n:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	J = l1 + 28
	goto f
o:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	m.StepsLeft = b - 1
	e = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, d+12, Z, n+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aj&12|base.B2i32(c != x) == 0 {
		goto q
	}
	i = x
r:
	if c == i {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = an + z
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ao - z
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aq != 2 {
		f = e
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if o&1 != 0 {
		goto s
	}
	B = o
t:
	if B != 0 {
		f = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn3183(m, e)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = e
	goto c
e:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = O + P
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if h != Q {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(t+4)))
	f = R
	goto c
a:
	m.StepsLeft = b
	return 0
p:
	ad = *(*int32)(unsafe.Add(a, _consts[44]))
	if ad == 0 {
		goto u
	}
v:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ah - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
u:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3158(m, ae, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto v
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = ak + al
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = am
	goto r
s:
	ar = *(*int32)(unsafe.Add(a, _consts[180]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+o)))
	B = as
	goto t
g:
	q = 2097928
	D = p
	goto j
h:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn4270(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[44]))
	if ay != 0 {
		goto b
	}
	goto i
k:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+60))
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(F) < uint32(j) {
		goto w
	}
	G = j
x:
	H = aB + E - G
	goto l
w:
	G = F
	goto x
m:
	m.StepsLeft = b - 1
	aD = Fn3126(m, r)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = aD
	I = q | 262144
	goto n
}
func Fn3864(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, l, T, U, w, V, f, d, W, X, Y, Z, aa, n, x, ab int32
	var ac, o, p, ad, y, q, z, i, j, ae, A, af, ag, B, r, C int32
	var s, g, ah, ai, D, aj, ak, t, al, E, am, F, an, ao, ap, aq int32
	var ar, k, as, G, at, au, H, c, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, I, J, u, aG, aH, aI, e, h, aJ, aK, K, aL, L int32
	var N, aM, O, aN, P, Q, aO, aP int32
	var v, aQ, R float64
	_, _ = Y, ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if T == 6 {
		goto k
	}
	m.StepsLeft = b - 1
	w = Fn4570(m, l)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = w
	d = w
l:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if W&10 != 0 {
		goto m
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if X&16 == 0 {
		goto n
	}
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = aa
p:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x == 0 {
		goto q
	}
	o = x
r:
	p = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	y = *(*int32)(unsafe.Add(a, uint32(p+(ad|o)<<2)))
	if y == -1 {
		goto e
	}
	q = y + p
	z = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if z == d {
		s = q
		goto f
	}
	i = q
	j = z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ae != o) != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A != af {
		goto g
	}
	m.StepsLeft = b - 1
	ag = Fn6380(m, j+16, d+16, A)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		s = i
		goto f
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B == -1 {
		goto e
	}
	r = B + p
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if C != d {
		i = r
		j = C
		goto s
	}
	s = r
f:
	g = s
t:
	if f == 0 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ah&64 != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	D = ai - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if al == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4546(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	if g == 0 {
		goto u
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aq == 12 {
		goto v
	}
	k = g
w:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if as&1 == 0 {
		goto x
	}
	c = k
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch av - 3 {
	case 0:
		goto c
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	default:
	}
G:
	e = 0
b:
	h = e ^ 1
i:
	aJ = *(*int32)(unsafe.Add(a, _consts[44]))
	if aJ != 0 {
		goto H
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K != 18 {
		goto I
	}
	if h&1 != 0 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if aM != 1 {
		P = N
		goto j
	}
	Q = N
K:
	m.StepsLeft = b - 1
	aO = Fn3194(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b
	return aO
k:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	f = 0
	d = U
	goto l
a:
	m.StepsLeft = b
	return 0
m:
	n = 11295496
	goto p
n:
	m.StepsLeft = b - 1
	Y = Fn3122(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
q:
	m.StepsLeft = b - 1
	ab = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = ac
	goto r
e:
	g = 0
	goto t
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = ap
	goto i
v:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	k = ar
	goto w
x:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if G == 10 {
		goto L
	}
	H = G
M:
	h = base.B2i32(1 < uint32(H&255))
	goto i
L:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	H = au
	goto M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.B2i32(aI != 0)
	goto b
c:
	e = 1
	goto b
A:
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(v, v) != 0 {
		goto N
	}
	R = v
O:
	if base.F64_ne(R, float64(0)) != 0 {
		goto c
	}
	goto G
B:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if 1 < uint32(J) {
		goto c
	}
	u = 0
	if J == u {
		e = u
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if aG == 48 {
		e = u
		goto b
	}
	goto c
C:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	e = base.B2i32(aF != 0)
	goto b
D:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if aB == 17 {
		goto c
	}
	m.StepsLeft = b - 1
	aC = Fn4585(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = aC
	goto b
E:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	e = base.B2i32(ay != 0)
	goto b
F:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	c = aw + 8
	goto y
N:
	m.StepsLeft = b - 1
	Fn4562(m, 18)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(c)))
	R = aQ
	goto O
H:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aK
j:
	m.StepsLeft = b
	return P
P:
	if h&1 == 0 {
		goto Q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if aN == 1 {
		Q = O
		goto K
	}
	P = O
	goto j
I:
	if K == 34 {
		goto P
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h&1 != 0 {
		goto R
	}
	L = 2
S:
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = L
	m.StepsLeft = b
	return l1 + 28
R:
	L = 3
	goto S
J:
	m.StepsLeft = b
	return l1 + 56
Q:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3903(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, L, v, w, au, av, x, N, aw, y, ax, ay, c, az, z, aA int32
	var O, A, P, aB, g, aC, aD, aE, aF, aG, aH, j, aI, aJ, Q, aK int32
	var R, S, aL, T, aM, d, aN, k, aO, U, V, B, C, W, X, aP int32
	var aQ, Y, l, Z, n, aa, o, aR, aS, ab, aT, ac, ad, aU, ae, aV int32
	var e, aW, p, aX, af, ag, D, E, ah, ai, aY, aZ, aj, q, ak, r int32
	var al, F, i, a0, a1, a2, a3, h, G, a4, a5, H, a6, a7, a8, I int32
	var f, a9, s, ba, am, an, J, K, ao, ap, bb, bc, aq, t, ar, u int32
	var as, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(at)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	au = *(*int32)(unsafe.Add(a, uint32(v)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + av
	N = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	if N&65280 != 0 {
		goto o
	}
p:
	y = L - 12
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if int32(uint32(ax)>>(uint(az)%32))&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z&29360128 == 0 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aA != 8 {
		goto c
	}
	O = L - 16
	if z&4194304 != 0 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(O)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aR&32 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	ae = Fn3118(m, o, 388)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if ae == 0 {
		goto c
	}
	e = ae
j:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if p == e {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aX&1 != 0 {
		goto t
	}
	aj = p
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = base.B2i32(q == e)
	if q == e {
		r = ak
		goto e
	}
	if q != 0 {
		aj = q
		goto u
	}
	r = ak
e:
	al = r
v:
	if al != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if F&4096 != 0 {
		goto w
	}
x:
	if F&32768 == 0 {
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a2 != 8 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[181]))
	h = a3
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if a4 == 8 {
		goto z
	}
	if G != 0 {
		I = G
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H != 0 {
		goto A
	}
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	h = a8
	goto y
o:
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
	goto p
q:
	m.StepsLeft = b
	return l1 + 28
l:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn3143(m, bm, c)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bo
a:
	m.StepsLeft = b
	return l1 + 28
C:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	m.StepsLeft = b - 1
	bk = Fn3142(m, A, bj)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk == 0 {
		goto l
	}
	goto a
r:
	A = *(*int32)(unsafe.Add(a, uint32(O)))
	if z&524288 != 0 {
		goto C
	}
	P = A + 4
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	g = P
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P+aB<<3) <= uint32(g) {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if aC&8 != 0 {
		goto E
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aI&32 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	T = Fn3118(m, j, 388)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if T == 0 {
		goto g
	}
	d = T
m:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if k == d {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aO&1 != 0 {
		goto G
	}
	Y = k
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = base.B2i32(l == d)
	if l == d {
		n = Z
		goto h
	}
	if l != 0 {
		Y = l
		goto H
	}
	n = Z
h:
	aa = n
I:
	if aa != 0 {
		goto a
	}
g:
	g = g + 8
	goto D
E:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	m.StepsLeft = b - 1
	aG = Fn3142(m, aD, aF)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG == 0 {
		goto g
	}
	goto a
b:
	m.StepsLeft = b
	return 0
F:
	aJ = *(*int32)(unsafe.Add(a, _consts[182]))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(int32(uint32(Q-1)>>2)) < uint32(aJ) {
		goto J
	}
K:
	m.StepsLeft = b - 1
	S = Fn3111(m, j, 0, 128)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if S != 0 {
		d = S
		goto m
	}
	goto g
J:
	aK = *(*int32)(unsafe.Add(a, _consts[180]))
	R = *(*int32)(unsafe.Add(a, uint32(aK+Q)))
	if R != 0 {
		d = R
		goto m
	}
	goto K
G:
	U = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if U == 0 {
		goto L
	}
	V = U + 1
	B = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = V - 1
	W = 0
	X = base.B2i32(C != W)
	if C == W {
		n = X
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)+288))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+B)))
	if aQ != d {
		V = C
		B = B + 4
		goto M
	}
	n = X
	goto h
L:
	aa = 0
	goto I
s:
	aS = *(*int32)(unsafe.Add(a, _consts[182]))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(int32(uint32(ab-1)>>2)) < uint32(aS) {
		goto N
	}
O:
	m.StepsLeft = b - 1
	ad = Fn3111(m, o, 0, 128)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if ad != 0 {
		e = ad
		goto j
	}
	goto c
N:
	aT = *(*int32)(unsafe.Add(a, _consts[180]))
	ac = *(*int32)(unsafe.Add(a, uint32(aT+ab)))
	if ac != 0 {
		e = ac
		goto j
	}
	goto O
t:
	af = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if af == 0 {
		goto P
	}
	ag = af + 1
	D = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = ag - 1
	ah = 0
	ai = base.B2i32(E != ah)
	if E == ah {
		r = ai
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)+288))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+D)))
	if aZ != e {
		ag = E
		D = D + 4
		goto Q
	}
	r = ai
	goto e
P:
	al = 0
	goto v
w:
	i = 0
	m.StepsLeft = b - 1
	a0 = Fn753(m, c, i, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 != 0 {
		goto a
	}
	goto x
d:
	bd = *(*int32)(unsafe.Add(a, _consts[181]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.StepsLeft = b - 1
	bg = Fn3130(m, F, c, int32(uint32(bf)>>31), 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg != 0 {
		goto a
	}
	goto l
n:
	if f == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if s == f {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ba&1 != 0 {
		goto R
	}
	aq = s
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(t == f)
	if t == f {
		u = ar
		goto i
	}
	if t != 0 {
		aq = t
		goto S
	}
	u = ar
i:
	as = u
T:
	if as != 0 {
		goto a
	}
	goto d
k:
	f = 0
	goto n
U:
	f = I
	goto n
f:
	goto U
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = a5
	goto f
A:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a6 != 1 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if a7 != 0 {
		I = 0
		goto f
	}
	goto B
R:
	am = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if am == 0 {
		goto V
	}
	an = am + 1
	J = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = an - 1
	ao = 0
	ap = base.B2i32(K != ao)
	if K == ao {
		u = ap
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)+288))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+J)))
	if bc != f {
		an = K
		J = J + 4
		goto W
	}
	u = ap
	goto i
V:
	as = 0
	goto T
}
func Fn3920(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, f, c, z, A, B, C, D, E, l, g, n, F, o, G, p int32
	var H, I, q, h, J, K, L, d, i, N, O, P, r, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, e, ad, s, ae, t, af int32
	var u, ag, v, w, ah, ai, j, aj, x, k int32
	_, _, _, _, _ = L, R, T, X, Z
	y = m.G0
	f = y - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[181])) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	B = *(*int32)(unsafe.Add(a, uint32(z)+56))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if D == 1 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[181])) = l0
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l != 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h&134479872 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[179])) = c
b:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if ac == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	s = ad - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t == 26 {
		goto m
	}
	v = e
	w = t
n:
	if w&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4530(m, v)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = *(*int32)(unsafe.Add(a, _consts[44]))
	if ai != 0 {
		goto o
	}
	k = l1 + 28
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn3180(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	g = c + 48
	n = l
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	if F == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4546(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	q = n - 1
	if q != 0 {
		g = g + 16
		n = q
		goto p
	}
	goto j
k:
	if h&134217728 != 0 {
		goto q
	}
r:
	if h&262144 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[179])) = c
	goto b
q:
	J = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3188(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto r
s:
	L = 11295640
	d = *(*int32)(unsafe.Add(a, _consts[183]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[179])) = N
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, _consts[178])) = O
	*(*int32)(unsafe.Add(a, _consts[183])) = i
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = P - d
	if r == 16384 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, _consts[184]))
	if 31 < uint32(V) {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, _consts[185]))
	if r == W {
		X = 11296748
		Y = *(*int32)(unsafe.Add(a, _consts[186]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
		*(*int32)(unsafe.Add(a, _consts[186])) = d
		Z = 11296752
		aa = *(*int32)(unsafe.Add(a, _consts[184]))
		*(*int32)(unsafe.Add(a, _consts[184])) = aa + 1
		goto b
	}
f:
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
t:
	Q = *(*int32)(unsafe.Add(a, _consts[187]))
	if 31 < uint32(Q) {
		goto f
	}
	R = 11296756
	S = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, _consts[188])) = d
	T = 11296760
	U = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[187])) = U + 1
	goto b
l:
	m.StepsLeft = b - 1
	Fn4546(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
m:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if af&2 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = u
	w = ag
	goto n
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if aj == 149 {
		k = j
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = j
	x = 11296016
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	k = x
	goto d
}
func Fn3958(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, x, y, g, o, p, q, z, A, B, C, D, E, r, F int32
	var G, i, d, H, I, c, h, f, J, s, K, j, t, k, u, L int32
	var N, O, e, l, P, Q, R, v, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag int32
	_, _, _, _, _, _ = x, O, T, V, Z, ab
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	af = Fn3560(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return af
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, _consts[190]))
	m.StepsLeft = b - 1
	x = Fn707(m, n, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(g)+44))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(p) <= uint32(q) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+60))
	r = (E+(p-q)+o)<<4 + 48
	m.StepsLeft = b - 1
	F = Fn4873(m, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = r
	d = F
g:
	if i != 0 {
		goto h
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f&255 != 8 {
		j = f
		goto c
	}
	if f&6291456 != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
	j = f | 2097152
c:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j | 17170432
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[181])) = u
	if k&393216 == t {
		goto l
	}
	if k&131072 != 0 {
		goto m
	}
	if k&262144 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[179])) = l0
b:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b
	return ae + 28 | 1
a:
	m.StepsLeft = b
	return 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)+60))
	m.StepsLeft = b - 1
	A = Fn4873(m, (z+o)<<4+48)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+60))
	i = D<<4 + 48
	d = A
	goto g
h:
	base.MemoryCopy(m, d, l0, i)
	goto i
j:
	J = *(*int32)(unsafe.Add(a, _consts[191]))
	if J == 1718 {
		j = f
		goto c
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[179])) = l0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b
	return N + 28 | 1
m:
	m.StepsLeft = b
	return 1
n:
	O = 11295640
	e = *(*int32)(unsafe.Add(a, _consts[183]))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, _consts[179])) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, _consts[178])) = Q
	*(*int32)(unsafe.Add(a, _consts[183])) = l
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = R - e
	if v == 16384 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, _consts[184]))
	if 31 < uint32(X) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[185]))
	if v == Y {
		Z = 11296748
		aa = *(*int32)(unsafe.Add(a, _consts[186]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
		*(*int32)(unsafe.Add(a, _consts[186])) = e
		ab = 11296752
		ac = *(*int32)(unsafe.Add(a, _consts[184]))
		*(*int32)(unsafe.Add(a, _consts[184])) = ac + 1
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
o:
	S = *(*int32)(unsafe.Add(a, _consts[187]))
	if 31 < uint32(S) {
		goto d
	}
	T = 11296756
	U = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int32)(unsafe.Add(a, _consts[188])) = e
	V = 11296760
	W = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[187])) = W + 1
	goto b
}
func Fn4049(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ad, c, ae, i, z, n, d, af, ag, A, ah, B, C, ai, o int32
	var D, p, j, q, r, k, E, s, F, G, aj, t, f, H, ak, al int32
	var I, am, an, J, K, L, ao, N, ap, O, P, u, Q, R, S, T int32
	var U, V, g, v, l, w, x, W, X, aq, y, h, Y, ar, as, Z int32
	var at, au, aa, ab, av, ac int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(c) < uint32(e) {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = l0 + av
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(ac))) = 10215564
c:
	m.StepsLeft = b
	return l1 + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	z = e - c
	if uint32(z) <= uint32(e) {
		goto d
	}
	n = 0
e:
	m.StepsLeft = b - 1
	d = Fn4409(m, n)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ag
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	m.StepsLeft = b - 1
	Fn4415(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = 4
	C = l0 + c<<(uint(B)%32)
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = ai + o<<(uint(B)%32)
	if uint32(e) <= uint32(i) {
		goto f
	}
	if uint32(c) < uint32(i) {
		goto g
	}
	p = c
h:
	j = 0
	q = p - c
	r = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = j + D
	if q != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(L)+60))
	N = 4
	ap = *(*int32)(unsafe.Add(a, uint32(L)+44))
	O = c - i
	if uint32(O) <= uint32(c) {
		goto k
	}
	P = 0
l:
	u = l0 + ao<<(uint(N)%32) + ap<<(uint(N)%32) + P<<4 + 48
	Q = p
	R = r
	S = k
m:
	T = 0
	U = e - Q
	if uint32(U) <= uint32(e) {
		goto n
	}
	V = T
o:
	g = T
	v = V
	l = R
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	goto c
d:
	n = z
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	u = C + 48
	Q = c
	R = o
	S = D
	goto m
g:
	p = i
	goto h
j:
	E = j + C
	s = *(*int32)(unsafe.Add(a, uint32(E+56)))
	if s == 0 {
		goto r
	}
	F = E + 48
	if s&255 == 10 {
		goto s
	}
	t = s
	f = F
t:
	if t&65280 != 0 {
		goto u
	}
	I = t
v:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	*(*int32)(unsafe.Add(a, uint32(k+4))) = am
	J = I
w:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = J
	K = 1
	j = j + 16
	q = q - K
	r = r + K
	goto i
r:
	J = 1
	goto w
s:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)+16))
	t = aj
	f = G + 8
	goto t
u:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = al
	goto v
k:
	P = O
	goto l
n:
	V = U
	goto o
q:
	w = g + S
	x = *(*int32)(unsafe.Add(a, uint32(u+g+8)))
	if x == 0 {
		goto x
	}
	W = u + g
	if x&255 == 10 {
		goto y
	}
	y = x
	h = W
z:
	if y&65280 != 0 {
		goto A
	}
	Z = y
B:
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	*(*int32)(unsafe.Add(a, uint32(w+4))) = at
	aa = Z
C:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = aa
	ab = 1
	g = g + 16
	v = v - ab
	l = l + ab
	goto p
x:
	aa = 1
	goto C
y:
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)+16))
	y = aq
	h = X + 8
	goto z
A:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = as
	goto B
}
func Fn4119(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, r, e, g, i, D, E, j, s, F, G, c, f, h, k, H int32
	var I, l, t, J, K, d, L, N, O, n, P, u, Q, v, R, S int32
	var T, U, o, V, w, W, x, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var p, ag, y, ah, z, ai, aj, ak, al, am, an, q, ao, A, ap, B int32
	var aq, ar, as, at, au int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto i
	}
	if g != 8 {
		goto j
	}
	j = l0 + e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if s != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3623(m, e, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = 11295328
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if h&6 != 0 {
		goto l
	}
	if h != 8 {
		goto m
	}
	l = l0 + f
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if t != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3623(m, f, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = 11295328
c:
	L = *(*int32)(unsafe.Add(a, _consts[44]))
	if L != 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[192]))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<2)))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32, int32))(m, r, c, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ae&6 == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ag == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ah - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4546(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ak&6 != 0 {
		goto p
	}
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if am&6 == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ao == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ap - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4546(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if as == 1 {
		goto r
	}
h:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return au + 28
i:
	if g == 2 {
		goto s
	}
	i = l0 + e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if D != 10 {
		c = i
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	c = E + 8
	goto b
s:
	c = l0 + e
	goto b
j:
	if g != 1 {
		c = 0
		goto b
	}
	c = e
	goto b
k:
	if s != 10 {
		c = j
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	c = F + 8
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	if h == 2 {
		goto t
	}
	k = l0 + f
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if H != 10 {
		d = k
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	d = I + 8
	goto c
t:
	d = l0 + f
	goto c
m:
	if h != 1 {
		d = 0
		goto c
	}
	d = f
	goto c
n:
	if t != 10 {
		d = l
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	d = J + 8
	goto c
o:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if N&6 == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if P == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Q - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4546(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if T&6 == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if V == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	x = W - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4546(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Z
p:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 0
	goto q
r:
	m.StepsLeft = b - 1
	Fn3180(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, g, n, D, d, p, E, h, F, G, H, I, J, o, q, r int32
	var K, s, t, i, j, L, N, c, e, O, u, P, v, Q, R, S int32
	var T, U, k, w, V, x, W, X, Y, Z, l, y, aa, z, A, ab int32
	var B, f, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al int64
	_, _ = R, W
	C = m.G0
	g = C - 16
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 != 0 {
		goto f
	}
	d = g
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if p&65280 != 0 {
		goto h
	}
i:
	h = l0 + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if F&1 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4620(m, h)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if I != 5 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J != 4 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto b
	}
	if o&1 != 0 {
		goto l
	}
	s = l0 + 24
	t = l0 + 28
m:
	i = s
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(i) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if L&32 != 0 {
		i = i + 4
		goto n
	}
	N = m.G0
	c = N - 48
	m.G0 = c
	al = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = al
	m.StepsLeft = b - 1
	e = Fn4662(m, c+32)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+20))
	v = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if Q&1 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	W = Fn4664(m, u, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	Y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	m.StepsLeft = b - 1
	Fn4373(m, 8478333, c+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = -2147483648
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y&64 != 0 {
		f = l
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	z = aa - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		f = l
		goto c
	}
	if y&128 != 0 {
		B = l
		goto e
	}
	A = l
p:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = A
c:
	m.G0 = c + 48
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
f:
	d = l1
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = E + 1
	goto i
j:
	m.StepsLeft = b - 1
	Fn4618(m, h)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	ae = Fn3173(m, l0, h, int32(uint32(ad)>>31))
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto q
	}
	if d != g {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4547(m, g)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
l:
	q = o & -2
	r = q + 8
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	s = r
	t = r + K<<2
	goto m
e:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	f = B
	goto c
o:
	m.StepsLeft = b - 1
	R = Fn4664(m, u, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	m.StepsLeft = b - 1
	Fn4373(m, 8478173, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = 2147483647
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w&64 != 0 {
		f = k
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	x = V - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		f = k
		goto c
	}
	if w&128 == 0 {
		A = k
		goto p
	}
	B = k
	goto e
q:
	m.StepsLeft = b - 1
	Fn4547(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto b
}
func Fn4357(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, P, c, h, i, x, d, y, Q, R, n, z, A, B, e, S int32
	var f, T, U, C, V, W, X, Y, Z, aa, ab, ac, ad, o, D, E int32
	var F, p, q, r, ae, af, j, s, ag, ah, ai, aj, G, ak, al, am int32
	var an, t, H, I, J, k, g, ao, ap, aq, ar, as, at, K, L, u int32
	var N, v, O, au, w, av, aw, ax int32
	var ay int64
	_, _, _ = Q, ac, ai
	l = 0
	P = m.G0
	c = P - 544
	m.G0 = c
	h = l
	i = l
	x = -1
	d = l
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch x - 1 {
	case 0:
		J = h
		k = i
		g = d
		goto b
	case 1:
		F = h
		p = i
		q = d
		goto c
	case 2:
		B = h
		e = i
		goto d
	default:
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[181])) = y
	Q = 11295584
	R = *(*int32)(unsafe.Add(a, _consts[193]))
	n = c + 368
	*(*int32)(unsafe.Add(a, _consts[193])) = n
	z = c + 12
	A = 0
	if 0|base.B2i32(z == A) == A {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = c + 544
	m.StepsLeft = b
	return
a:
	at = int32(m.ExcTag)
	ay = int64(m.ExcVals[0])
	m.ExcPending = 0
	if at == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	m.StepsLeft = b
	return
b:
	if J == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[193])) = g
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = k
	m.StepsLeft = b - 1
	Fn4467(m, 11295744)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[194]))
	if aq != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = g
	m.StepsLeft = b - 1
	Fn4826(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto h
c:
	if F == 0 {
		goto o
	}
p:
	t = c + 16
	*(*int32)(unsafe.Add(a, _consts[193])) = t
	H = c + 12
	I = 0
	if 0|base.B2i32(H == I) == I {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if B == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[193])) = e
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = e
	m.StepsLeft = b - 1
	Fn3087(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 11295584
	ad = *(*int32)(unsafe.Add(a, _consts[193]))
	o = c + 192
	*(*int32)(unsafe.Add(a, _consts[193])) = o
	D = c + 12
	E = 0
	if 0|base.B2i32(D == E) == E {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	B = y
	e = R
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = d
	S = 0
	*(*uint8)(unsafe.Add(a, _consts[195])) = uint8(S)
	f = *(*int32)(unsafe.Add(a, _consts[196]))
	if f != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn412(m, 11202028)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn412(m, 11202064)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn525(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn524(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[197])) = 0
	aa = 0
	*(*uint8)(unsafe.Add(a, _consts[198])) = uint8(aa)
	goto s
v:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if T&64 != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	C = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, _consts[196])) = 0
	goto w
x:
	F = 0
	p = e
	q = ad
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	goto x
o:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = q
	r = *(*int32)(unsafe.Add(a, _consts[199]))
	if r != 0 {
		goto y
	}
z:
	goto p
y:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+20))
	af = *(*int32)(unsafe.Add(a, uint32(r)+16))
	j = af
	s = ae * 24
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, _consts[199]))
	m.StepsLeft = b - 1
	Fn4463(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[199]))
	m.StepsLeft = b - 1
	Fn4870(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[199])) = 0
	goto z
B:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if ag != 0 {
		goto C
	}
D:
	G = 24
	j = j + G
	s = s - G
	goto A
C:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	ai = Fn310(m, ah, 8)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto D
E:
	J = 0
	k = p
	g = q
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	goto E
k:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = g
	m.StepsLeft = b - 1
	Fn4645(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto l
m:
	ar = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, _consts[182])) = ar
	goto n
i:
	K = int32(ay)
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	u = *(*int32)(unsafe.Add(a, uint32(K)))
	N = c + 12
	v = 0
	O = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if base.B2i32(O == v)|base.B2i32(N == v) == v {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if w != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn6208(m, u, L)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if au == N {
		goto I
	}
	w = 0
J:
	goto G
I:
	w = O
	goto J
H:
	av = *(*int32)(unsafe.Add(a, uint32(c)+540))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+536))
	h = L
	i = av
	x = w
	d = aw
	goto f
}
func Fn4391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, j, c, h, d, H, ag, ah, ai, aj, ak, al, am, an, e, I int32
	var g, ao, k, J, ap, K, l, aq, n, L, ar, N, o, as, p, O int32
	var at, P, Q, au, q, i, R, av, S, T, r, aw, s, ax, t, u int32
	var v, U, V, W, w, X, x, Y, ay, Z, aa, y, az, z, aA, A int32
	var B, C, ab, ac, ad, D, ae, E, aB, aC, aD, aE, aF, f, af, aG int32
	var F int32
	G = 0
	j = G
	c = 5381
	h = G
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + j
	H = l1 + h
	if 8 <= uint32(H) {
		goto m
	}
	g = l0 - h
	switch H - 1 {
	case 0:
		goto n
	case 1:
		p = g
		O = c
		goto a
	case 2:
		goto o
	case 3:
		n = g
		L = c
		goto b
	case 4:
		goto p
	case 5:
		k = g
		J = c
		goto c
	case 6:
		goto q
	default:
		q = c
	}
r:
	i = q | -2147483648
	R = *(*int32)(unsafe.Add(a, _consts[201]))
	av = *(*int32)(unsafe.Add(a, _consts[202]))
	S = R + (q|av)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != -1 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, _consts[203]))
	ay = *(*int32)(unsafe.Add(a, _consts[204]))
	Z = Y + (ay|i)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != -1 {
		goto v
	}
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[205])))
	if aB == 1 {
		goto w
	}
	m.StepsLeft = b - 1
	aE = Fn4876(m, l1, 1, 24)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto x
	}
	f = aE
y:
	if f == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	af = f + 16
	if l1 != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+af))) = uint8(aG)
	F = f
d:
	m.StepsLeft = b
	return F
m:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	I = 8
	j = j + I
	c = ag + (ah+(ai+(aj+(ak+(al+(am+(an+c*e)*e)*e)*e)*e)*e)*e)*e
	h = h - I
	goto l
e:
	au = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	q = au + P*33
	goto r
a:
	at = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	P = at + O*33
	Q = p + 1
	goto e
f:
	as = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	O = as + N*33
	goto a
b:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	N = ar + L*33
	o = n + 1
	goto f
g:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	L = aq + K*33
	goto b
c:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	K = ap + J*33
	l = k + 1
	goto g
q:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	k = l0 - h + 1
	J = ao + c*33
	goto c
n:
	P = c
	Q = g
	goto e
o:
	N = c
	o = g
	goto f
p:
	K = c
	l = g
	goto g
t:
	r = T + R
	aw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aw != i {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ax != l1 {
		goto h
	}
	t = 0
	if l1 == t {
		x = t
		goto i
	}
	u = s + 16
	v = l0
	U = l1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if V == W {
		goto D
	}
	x = V - W
i:
	if x == 0 {
		F = s
		goto d
	}
h:
	S = r + 12
	goto s
D:
	w = 1
	X = U - w
	if X != 0 {
		u = u + w
		v = v + w
		U = X
		goto C
	}
	x = t
	goto i
v:
	y = aa + Y
	az = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if az != i {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aA != l1 {
		goto j
	}
	A = 0
	if l1 == A {
		E = A
		goto k
	}
	B = z + 16
	C = l0
	ab = l1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ac == ad {
		goto F
	}
	E = ac - ad
k:
	if E == 0 {
		F = z
		goto d
	}
j:
	Z = y + 12
	goto u
F:
	D = 1
	ae = ab - D
	if ae != 0 {
		B = B + D
		C = C + D
		ab = ae
		goto E
	}
	E = A
	goto k
w:
	m.StepsLeft = b - 1
	aC = Fn4886(m, l1, 1, 24)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		f = aC
		goto y
	}
x:
	m.StepsLeft = b
	return 0
z:
	m.StepsLeft = b
	return 0
A:
	base.MemoryCopy(m, af, l0, l1)
	goto B
}
func Fn4395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, j, c, i, d, z, U, V, W, X, Y, Z, aa, ab, e, A int32
	var g, ac, k, B, ad, C, l, ae, n, D, af, E, o, ag, p, F int32
	var ah, G, H, ai, q, I, J, aj, K, L, r, ak, s, al, t, u int32
	var v, N, O, P, w, Q, x, am, h, an, ao, ap, aq, ar, f, R int32
	var as, S int32
	var T int64
	y = 0
	j = y
	c = 5381
	i = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + j
	z = l1 + i
	if 8 <= uint32(z) {
		goto j
	}
	g = l0 - i
	switch z - 1 {
	case 0:
		goto k
	case 1:
		p = g
		F = c
		goto a
	case 2:
		goto l
	case 3:
		n = g
		D = c
		goto b
	case 4:
		goto m
	case 5:
		k = g
		B = c
		goto c
	case 6:
		goto n
	default:
		q = c
	}
o:
	I = q | -2147483648
	J = *(*int32)(unsafe.Add(a, _consts[201]))
	aj = *(*int32)(unsafe.Add(a, _consts[202]))
	K = J + (q|aj)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != -1 {
		goto q
	}
	am = m.G0
	h = am - 16
	m.G0 = h
	T = base.I64_extend_i32_u(l1) + 24
	if 4294967296 <= uint64(T) {
		goto r
	}
	m.StepsLeft = b - 1
	aq = Fn4825(m, base.I32_wrap_i64(T))
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto s
	}
	f = aq
t:
	m.G0 = h + 16
	if f == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	R = f + 16
	if l1 != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+R))) = uint8(as)
	S = f
x:
	m.StepsLeft = b
	return S
j:
	U = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	A = 8
	j = j + A
	c = U + (V+(W+(X+(Y+(Z+(aa+(ab+c*e)*e)*e)*e)*e)*e)*e)*e
	i = i - A
	goto i
d:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	q = ai + G*33
	goto o
a:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	G = ah + F*33
	H = p + 1
	goto d
e:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	F = ag + E*33
	goto a
b:
	af = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	E = af + D*33
	o = n + 1
	goto e
f:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	D = ae + C*33
	goto b
c:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	C = ad + B*33
	l = k + 1
	goto f
n:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	k = l0 - i + 1
	B = ac + c*33
	goto c
k:
	G = c
	H = g
	goto d
l:
	E = c
	o = g
	goto e
m:
	C = c
	l = g
	goto f
q:
	r = L + J
	ak = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ak != I {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	al = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if al != l1 {
		goto g
	}
	t = 0
	if l1 == t {
		x = t
		goto h
	}
	u = s + 16
	v = l0
	N = l1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if O == P {
		goto z
	}
	x = O - P
h:
	if x == 0 {
		S = s
		goto x
	}
g:
	K = r + 12
	goto p
z:
	w = 1
	Q = N - w
	if Q != 0 {
		u = u + w
		v = v + w
		N = Q
		goto y
	}
	x = t
	goto h
r:
	an = *(*int32)(unsafe.Add(a, _consts[206]))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+164)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 24
	m.StepsLeft = b - 1
	Fn4822(m, ao, 8567614, h)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		f = 0
		goto t
	}
s:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b
	return 0
v:
	base.MemoryCopy(m, R, l0, l1)
	goto w
}
func Fn4448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, E, F, G, H, c, I, J, K, L, N, e, O, P, Q int32
	var R, S, T, U, g, V, W, n, X, Y, o, Z, p, q, h, aa int32
	var ab, ac, ad, ae, af, r, s, t, f, ag, u, ah, ai, aj, v, w int32
	var ak, x, y, z, A, i, j, B, C, D, al, d, am, an, ao int32
	_, _, _, _, _ = G, J, L, X, ae
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&4 != 0 {
		goto h
	}
	if k&8 != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = o + (Z|l1)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != -1 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ac) < uint32(ad) {
		goto b
	}
	m.StepsLeft = b - 1
	ae = Fn4440(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = r * 24
	f = s + t
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = (ag | l1) << 2
	ah = *(*int32)(unsafe.Add(a, uint32(s+u)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ai+u))) = t
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aj <= l1 {
		goto l
	}
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	d = f
n:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b
	return 0
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = l1 << 4
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(z) {
		goto e
	}
	A = z << 4
	i = y - A
	j = x + A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	B = 16
	i = i - B
	j = j + B
	goto o
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(l) {
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(c) {
		goto c
	}
	if uint32(c) <= uint32(int32(uint32(l1)>>1)) {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(I) <= uint32(int32(uint32(c)>>1)) {
		goto f
	}
	m.StepsLeft = b - 1
	J = Fn4412(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+l1<<4)+8)))
	if F != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	G = Fn4419(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	if uint32(c) <= uint32(l) {
		goto q
	}
r:
	m.StepsLeft = b - 1
	L = Fn4419(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto r
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto s
	}
	m.StepsLeft = b - 1
	X = Fn4418(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
s:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O&128 != 0 {
		goto t
	}
	if e == 8 {
		goto u
	}
	m.StepsLeft = b - 1
	T = Fn4873(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = T
g:
	V = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = g - W<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(n-8))) = -1
	goto c
t:
	m.StepsLeft = b - 1
	P = Fn4825(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto g
u:
	m.StepsLeft = b - 1
	R = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R
	goto g
k:
	h = q + o
	aa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if l1 == aa {
		goto v
	}
w:
	p = h + 12
	goto j
v:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ab == 0 {
		goto d
	}
	goto w
l:
	v = l1 + 1
	if v < l1 {
		goto x
	}
	w = v
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	goto m
x:
	w = 2147483647
	goto y
e:
	C = 1
	D = l1 + C
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = al + C
	d = x + y
	goto n
}
func Fn4451(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, G, H, I, J, d, K, L, N, O, P, f, Q int32
	var R, S, T, U, V, W, h, X, Y, p, Z, aa, q, ab, r, s int32
	var i, ac, ad, ae, af, ag, ah, t, u, v, g, ai, w, aj, ak, al int32
	var x, y, am, z, A, B, C, j, k, D, E, F, an, e, ao, ap int32
	var aq int32
	_, _, _, _, _ = I, L, O, Z, ag
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l != -2147483648 {
		goto h
	}
	c = 0
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n&4 != 0 {
		goto j
	}
	if n&8 != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = q + (ab|c)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != -1 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ae) < uint32(af) {
		goto b
	}
	m.StepsLeft = b - 1
	ag = Fn4440(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = t * 24
	g = u + v
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = (ai | c) << 2
	aj = *(*int32)(unsafe.Add(a, uint32(u+w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ak+w))) = v
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if al <= c {
		goto n
	}
o:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am + 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	e = g
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ao
	m.StepsLeft = b
	return e
h:
	c = l
	goto i
d:
	m.StepsLeft = b
	return 0
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = c << 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(c) <= uint32(B) {
		goto e
	}
	C = B << 4
	j = A - C
	k = z + C
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	D = 16
	j = j - D
	k = k + D
	goto q
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(c) < uint32(o) {
		goto r
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(d) {
		goto c
	}
	if uint32(d) <= uint32(int32(uint32(c)>>1)) {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(K) <= uint32(int32(uint32(d)>>1)) {
		goto f
	}
	m.StepsLeft = b - 1
	L = Fn4412(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+c<<4)+8)))
	if H != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	I = Fn4419(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	if uint32(d) <= uint32(o) {
		goto s
	}
t:
	m.StepsLeft = b - 1
	O = Fn4419(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d << 1
	goto t
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(f) {
		goto u
	}
	m.StepsLeft = b - 1
	Z = Fn4418(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
u:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Q&128 != 0 {
		goto v
	}
	if f == 8 {
		goto w
	}
	m.StepsLeft = b - 1
	V = Fn4873(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = V
g:
	X = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = h - Y<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(p-8))) = -1
	goto c
v:
	m.StepsLeft = b - 1
	R = Fn4825(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = R
	goto g
w:
	m.StepsLeft = b - 1
	T = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = T
	goto g
m:
	i = s + q
	ac = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if c == ac {
		goto x
	}
y:
	r = i + 12
	goto l
x:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ad == 0 {
		goto d
	}
	goto y
n:
	x = c + 1
	if x < c {
		goto z
	}
	y = x
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	goto o
z:
	y = 2147483647
	goto A
e:
	E = 1
	F = c + E
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = an + E
	e = z + A
	goto p
}
func Fn4453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, H, o, I, J, K, d, L, N, O, P, Q, e, R, S int32
	var T, U, V, W, X, h, Y, Z, p, aa, ab, q, ac, r, s, f int32
	var ad, ae, af, ag, ah, ai, t, u, v, g, aj, w, ak, al, am, x int32
	var y, an, z, A, B, C, i, j, D, E, F, ao, k, G, ap, c int32
	var aq, ar, as int32
	_, _, _, _, _ = J, N, P, aa, ah
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l&4 != 0 {
		goto j
	}
	if l&8 != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = q + (ac|l1)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != -1 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(af) < uint32(ag) {
		goto b
	}
	m.StepsLeft = b - 1
	ah = Fn4440(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = t * 24
	g = u + v
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = (aj | l1) << 2
	ak = *(*int32)(unsafe.Add(a, uint32(u+w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(al+w))) = v
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if am <= l1 {
		goto n
	}
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = an + 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l1
	c = g
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	m.StepsLeft = b
	return c
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if G != 0 {
		goto p
	}
f:
	c = k
	goto d
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = l1 << 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(B) {
		goto g
	}
	C = B << 4
	i = A - C
	j = z + C
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	D = 16
	i = i - D
	j = j + D
	goto q
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(n) {
		goto r
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(d) {
		goto c
	}
	if uint32(d) <= uint32(int32(uint32(l1)>>1)) {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(L) <= uint32(int32(uint32(d)>>1)) {
		goto h
	}
	m.StepsLeft = b - 1
	N = Fn4412(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
r:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = H + l1<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if I != 0 {
		k = o
		goto e
	}
	m.StepsLeft = b - 1
	J = Fn4419(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	if uint32(d) <= uint32(n) {
		goto s
	}
t:
	m.StepsLeft = b - 1
	P = Fn4419(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d << 1
	goto t
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto u
	}
	m.StepsLeft = b - 1
	aa = Fn4418(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if R&128 != 0 {
		goto v
	}
	if e == 8 {
		goto w
	}
	m.StepsLeft = b - 1
	W = Fn4873(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = W
i:
	Y = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = h - Z<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(p-8))) = -1
	goto c
v:
	m.StepsLeft = b - 1
	S = Fn4825(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
	goto i
w:
	m.StepsLeft = b - 1
	U = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = U
	goto i
m:
	f = s + q
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l1 == ad {
		goto x
	}
y:
	r = f + 12
	goto l
x:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ae == 0 {
		k = f
		goto e
	}
	goto y
n:
	x = l1 + 1
	if x < l1 {
		goto z
	}
	y = x
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	goto o
z:
	y = 2147483647
	goto A
g:
	E = 1
	F = l1 + E
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao + E
	c = z + A
	goto d
p:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4455(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, G, o, H, I, J, c, K, L, N, O, P, d, Q, R int32
	var S, T, U, V, W, g, X, Y, p, Z, aa, q, ab, r, s, e int32
	var ac, ad, ae, af, ag, ah, t, u, v, f, ai, w, aj, ak, al, x int32
	var y, am, z, A, B, C, h, i, D, E, F, an, j, k int32
	_, _, _, _, _ = I, L, O, Z, ag
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l&4 != 0 {
		goto h
	}
	if l&8 != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = q + (ab|l1)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != -1 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ae) < uint32(af) {
		goto b
	}
	m.StepsLeft = b - 1
	ag = Fn4440(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = t * 24
	f = u + v
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = (ai | l1) << 2
	aj = *(*int32)(unsafe.Add(a, uint32(u+w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ak+w))) = v
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if al <= l1 {
		goto l
	}
m:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	j = f
n:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	k = j
d:
	m.StepsLeft = b
	return k
c:
	z = l1 << 4
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(B) {
		goto e
	}
	C = B << 4
	h = z - C
	i = C + A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	D = 16
	h = h - D
	i = i + D
	goto o
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(n) {
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(c) {
		goto c
	}
	if uint32(c) <= uint32(int32(uint32(l1)>>1)) {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(K) <= uint32(int32(uint32(c)>>1)) {
		goto f
	}
	m.StepsLeft = b - 1
	L = Fn4412(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
p:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = G + l1<<4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if H != 0 {
		k = o
		goto d
	}
	m.StepsLeft = b - 1
	I = Fn4419(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	if uint32(c) <= uint32(n) {
		goto q
	}
r:
	m.StepsLeft = b - 1
	O = Fn4419(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto r
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(d) {
		goto s
	}
	m.StepsLeft = b - 1
	Z = Fn4418(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Q&128 != 0 {
		goto t
	}
	if d == 8 {
		goto u
	}
	m.StepsLeft = b - 1
	V = Fn4873(m, d<<4|8)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = V
g:
	X = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = g - Y<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(p-8))) = -1
	goto c
t:
	m.StepsLeft = b - 1
	R = Fn4825(m, d<<4|8)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R
	goto g
u:
	m.StepsLeft = b - 1
	T = Fn4859(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = T
	goto g
k:
	e = s + q
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l1 == ac {
		goto v
	}
w:
	r = e + 12
	goto j
v:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ad == 0 {
		k = e
		goto d
	}
	goto w
l:
	x = l1 + 1
	if x < l1 {
		goto x
	}
	y = x
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	goto m
x:
	y = 2147483647
	goto y
e:
	E = 1
	F = l1 + E
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = an + E
	j = z + A
	goto n
}
func Fn4460(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, Q, d, v, R, w, i, x, S, j, y, k, c, e, T, l int32
	var U, n, o, p, z, A, B, q, C, r, V, g, W, X, Y, Z int32
	var aa, ab, ac, ad, D, ae, E, af, F, ag, ah, ai, aj, G, H, I int32
	var ak, f, s, al, am, J, K, an, ao, ap, t, h, aq, L, N, O int32
	var P, ar, as, at, au int32
	var av int64
	u = 0
	Q = m.G0
	d = Q - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == u {
		goto g
	}
	i = v
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = u
	y = x + (S|i)<<2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	if k == -1 {
		goto a
	}
	c = x + k
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l1 != e {
		goto j
	}
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if V == 12 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&64 != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	E = ae - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto c
	}
	if D&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ag+(ah|ai)<<2))) = F
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj - G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = H - G
	ak = base.I32_div_u_s(k, int32(24))
	if I != ak {
		goto d
	}
	f = I
	s = H*24 - 40
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+s))))
	if am == 0 {
		f = f - 1
		s = s - 24
		goto p
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(J) < uint32(f) {
		goto r
	}
	K = f
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if an == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[173]))
	ap = *(*int32)(unsafe.Add(a, _consts[172]))
	t = ao * 12
	h = ap
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == aq {
		goto u
	}
v:
	P = 12
	t = t - P
	h = h + P
	goto t
g:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	w = Fn4387(m, l1+16, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	i = w
	goto h
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto a
b:
	j = c
	y = c + 12
	goto i
j:
	if e == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T != i {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != U {
		goto b
	}
	n = 0
	if l == n {
		r = n
		goto f
	}
	o = e + 16
	p = l1 + 16
	z = l
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if A == B {
		goto y
	}
	r = A - B
f:
	if r != 0 {
		goto b
	}
	goto k
y:
	q = 1
	C = z - q
	if C != 0 {
		o = o + q
		p = p + q
		z = C
		goto x
	}
	r = n
	goto f
l:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if W == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if X != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad | 32
	goto a
z:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto A
	}
e:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	goto o
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ar == 0 {
		goto w
	}
	av = *(*int64)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(d))) = av
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto e
	}
	goto a
r:
	K = J
	goto s
u:
	L = h + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(N) < uint32(f) {
		goto B
	}
	O = f
C:
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	goto v
B:
	O = N
	goto C
}
func Fn4466(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, d, q, W, r, i, X, Y, Z, s, t, u, l, aa, ab int32
	var v, w, x, y, z, j, ac, ad, ae, A, B, C, n, af, ag, D int32
	var E, h, F, ah, ai, aj, e, G, ak, H, al, I, J, o, K, f int32
	var L, am, N, an, O, P, k, ao, ap, g, Q, aq, R, ar, S, T int32
	var as, U, V, at int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if q&4 != 0 {
		goto g
	}
	x = q & 16
	if p != 0 {
		goto h
	}
	if x != 0 {
		goto c
	}
	o = d + 20
	K = c * 24
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(o)))
	if f == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if L&64 != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(b, uint32(f)))
	N = am - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = N
	if N != 0 {
		goto e
	}
	if L&128 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4827(m, f)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	O = 24
	P = K - O
	if P != 0 {
		o = o + O
		K = P
		goto i
	}
c:
	T = 0
	as = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	U = as << 2
	V = T - U
	if V == T {
		goto b
	}
	at = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	base.MemoryFill(m, at+U, int32(255), V)
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = int64(-9223372036854775807 - 1)
	m.StepsLeft = a
	return
g:
	if p == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if W != c {
		goto k
	}
	u = c << 4
	l = d
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[aa].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = 16
	w = u - v
	if w != 0 {
		u = w
		l = l + v
		goto l
	}
	goto b
k:
	r = c << 4
	i = d
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(i+8))))
	if X != 0 {
		goto n
	}
o:
	s = 16
	t = r - s
	if t != 0 {
		r = t
		i = i + s
		goto m
	}
	goto b
n:
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[Y].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		goto o
	}
a:
	m.StepsLeft = a
	return
p:
	k = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[ao].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(k+20)))
	if g == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if Q&64 != 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(b, uint32(g)))
	R = aq - 1
	*(*int32)(unsafe.Add(b, uint32(g))) = R
	if R != 0 {
		goto f
	}
	if Q&128 != 0 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn4827(m, g)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	S = k + 24
	if S != d+c*24 {
		k = S
		goto q
	}
	goto c
h:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if x != 0 {
		goto s
	}
	if y == c {
		goto p
	}
	h = d
	F = c * 24
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(h+8))))
	if ah == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[ai].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(h+20)))
	if e == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if G&64 != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(b, uint32(e)))
	H = ak - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = H
	if H != 0 {
		goto d
	}
	if G&128 != 0 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn4827(m, e)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	I = 24
	J = F - I
	if J != 0 {
		h = h + I
		F = J
		goto t
	}
	goto c
s:
	if y != c {
		goto v
	}
	C = c * 24
	n = d
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[af].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	D = 24
	E = C - D
	if E != 0 {
		C = E
		n = n + D
		goto w
	}
	goto c
v:
	z = c * 24
	j = d
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(j+8))))
	if ac != 0 {
		goto y
	}
z:
	A = 24
	B = z - A
	if B != 0 {
		z = B
		j = j + A
		goto x
	}
	goto c
y:
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[ad].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto z
u:
	m.StepsLeft = a - 1
	Fn6405(m, e)
	b = m.M
	a = m.StepsLeft
	goto d
j:
	m.StepsLeft = a - 1
	Fn6405(m, f)
	b = m.M
	a = m.StepsLeft
	goto e
r:
	m.StepsLeft = a - 1
	Fn6405(m, g)
	b = m.M
	a = m.StepsLeft
	goto f
}
func Fn4491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, t, P, aB, Q, R, e, g, aC, S, aD, u, aE, aF, h, c int32
	var f, v, T, aG, w, U, V, aH, W, X, Y, i, Z, aa, ab, aI int32
	var aJ, aK, ac, j, ad, x, ae, y, l, af, ag, ah, ai, z, A, B int32
	var aj, ak, al, C, am, n, aL, aM, aN, an, aO, ao, aP, ap, aq, o int32
	var aQ, aR, p, ar, aS, aT, D, E, aU, as, F, at, q, r, aV, au int32
	var aW, aX, av, G, aw, H, I, aY, k, s, J, aZ, K, a0, a1, L int32
	var ax, a2, ay, a3, N, az, d, aA int32
	_ = aS
	O = 0
	if l0 == l1 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t&32 != 0 {
		goto m
	}
	if t&64 == 0 {
		goto n
	}
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if Q == R {
		goto p
	}
	if uint32(R) < uint32(Q) {
		goto q
	}
	az = -1
r:
	d = az
a:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aA&64 == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return d
l:
	m.StepsLeft = b
	return 0
m:
	P = 0
	m.StepsLeft = b - 1
	Fn4371(m, P, 8542345, P)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB == 0 {
		m.StepsLeft = b
		return 1
	}
u:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t | 32
	goto o
b:
	d = 1
	goto a
p:
	e = O
	g = O
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aC) <= uint32(g) {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aD&4 != 0 {
		goto x
	}
	u = S + g*24
	aE = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	h = u
	c = aE
	f = aF
y:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if v == 0 {
		N = e
		goto e
	}
	if l3 != 0 {
		goto z
	}
	if c == 0 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar == 0 {
		goto B
	}
	D = ar
C:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(E+(aU|D)<<2)))
	if as == -1 {
		goto f
	}
	F = as + E
	at = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if at == c {
		H = F
		goto g
	}
	q = F
	r = at
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aV != D) != 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au != aW {
		goto h
	}
	m.StepsLeft = b - 1
	aX = Fn6380(m, r+16, c+16, au)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		H = q
		goto g
	}
h:
	av = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if av == -1 {
		goto f
	}
	G = av + E
	aw = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aw != c {
		q = G
		r = aw
		goto D
	}
	H = G
g:
	I = H
E:
	if I == 0 {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	k = I
	s = e
	J = aY
i:
	if J == 12 {
		goto F
	}
	K = h
G:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a0 == 12 {
		goto H
	}
	L = k
I:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if a2 == 0 {
		goto J
	}
	if ax == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ay = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, K, L)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto u
	}
	if ay != 0 {
		d = ay
		goto a
	}
	N = s
e:
	e = N
	g = g + 1
	goto v
w:
	d = 0
	goto a
x:
	h = S + g<<4
	c = 0
	f = g
	goto y
z:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aG&4 != 0 {
		goto K
	}
	Y = 24
	i = T + e*Y - Y
	Z = e
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = i + 24
	ab = Z + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i+32))))
	if aI == 0 {
		i = aa
		Z = ab
		goto L
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i+44)))
	aK = *(*int32)(unsafe.Add(a, uint32(i+40)))
	ac = aa
	j = aJ
	ad = ab - 1
	x = aK
M:
	if j|c == 0 {
		goto N
	}
	y = 0
	if base.B2i32(c == y)|base.B2i32(j == y) == y {
		goto O
	}
	if c != 0 {
		goto P
	}
	ah = -1
Q:
	d = ah
	goto a
K:
	w = T + e<<4 + 8
	U = e
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = U + 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	W = w + 16
	if aH == 0 {
		w = W
		U = V
		goto R
	}
	X = V - 1
	ac = W - 24
	j = 0
	ad = X
	x = X
	goto M
j:
	k = ac
	s = ad + 1
	J = v
	goto i
N:
	if x == f {
		goto j
	}
	if uint32(x) < uint32(f) {
		goto S
	}
	ae = -1
T:
	d = ae
	goto a
S:
	ae = 1
	goto T
U:
	ai = 16
	z = 0
	if l == z {
		n = z
		goto k
	}
	A = c + ai
	B = j + ai
	aj = l
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ak == al {
		goto W
	}
	n = ak - al
k:
	if n != 0 {
		d = n
		goto a
	}
	goto j
O:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if l == af {
		goto U
	}
	if uint32(af) < uint32(l) {
		goto X
	}
	ag = -1
Y:
	d = ag
	goto a
X:
	ag = 1
	goto Y
P:
	ah = 1
	goto Q
W:
	C = 1
	am = aj - C
	if am != 0 {
		A = A + C
		B = B + C
		aj = am
		goto V
	}
	n = z
	goto k
A:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aL&4 != 0 {
		goto Z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = ao + (aP|f)<<2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == -1 {
		goto c
	}
	o = aq + ao
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if f == aQ {
		goto ab
	}
ac:
	ap = o + 12
	goto aa
ad:
	if p != 0 {
		k = p
		s = e
		J = v
		goto i
	}
	goto b
d:
	goto ad
c:
	p = 0
	goto d
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(aM) <= uint32(f) {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = aN + f<<4
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if aO != 0 {
		p = an
		goto d
	}
	goto c
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aR == 0 {
		p = o
		goto d
	}
	goto ac
B:
	m.StepsLeft = b - 1
	aS = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = aT
	goto C
f:
	I = 0
	goto E
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	K = aZ
	goto G
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	L = a1
	goto I
J:
	if ax == 0 {
		N = s
		goto e
	}
	d = -1
	goto a
q:
	az = 1
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA & -97
	goto t
}
func Fn4530(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, h, o, p, D, i, E, F, d, q, G, r, s, H, I, J int32
	var K, L, N, O, P, e, Q, t, u, v, R, f, w, x, g, S int32
	var T, U, j, V, y, W, X, k, Y, z, Z, l, aa, ab, n, ac int32
	var c, ad, ae, A, B, af, ag int32
	_, _ = H, af
	C = int32(*(*uint8)(unsafe.Add(a, _consts[207])))
	if C == 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
i:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[213])))
	if J != 1 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[215])))
	if K&1 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
	N = *(*int32)(unsafe.Add(a, _consts[216]))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 100 <= O {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[212]))
	f = R
k:
	if 999999999 < uint32(f) {
		goto b
	}
	w = 999990000
	if uint32(w) <= uint32(f) {
		goto l
	}
	x = f
m:
	g = x + 10000
	S = *(*int32)(unsafe.Add(a, _consts[214]))
	if uint32(g) <= uint32(S) {
		j = g
		goto e
	}
	m.StepsLeft = b - 1
	Fn4531(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[214]))
	if uint32(U) < uint32(g) {
		goto b
	}
	j = g
e:
	*(*int32)(unsafe.Add(a, _consts[212])) = j
b:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	if y == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1023 < uint32(X) {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[208]))
	if k != 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, _consts[211]))
	aa = *(*int32)(unsafe.Add(a, _consts[214]))
	if l != aa {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4531(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[211]))
	ac = *(*int32)(unsafe.Add(a, _consts[214]))
	if n == ac {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[211])) = n + 1
	c = n
f:
	ad = *(*int32)(unsafe.Add(a, _consts[209]))
	*(*int32)(unsafe.Add(a, uint32(ad+c<<2))) = l0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = 524288
	if uint32(A) <= uint32(c) {
		goto q
	}
	B = c
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae&1023 | B<<10 - 1073741824
	af = 11294816
	ag = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, _consts[210])) = ag + 1
c:
	m.StepsLeft = b
	return
g:
	h = *(*int32)(unsafe.Add(a, _consts[208]))
	if h != 0 {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, _consts[211]))
	E = *(*int32)(unsafe.Add(a, _consts[212]))
	if uint32(E) <= uint32(i) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[211])) = i + 1
	F = *(*int32)(unsafe.Add(a, _consts[209]))
	d = i
	q = F
t:
	*(*int32)(unsafe.Add(a, uint32(q+d<<2))) = l0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = 524288
	if uint32(r) <= uint32(d) {
		goto u
	}
	s = d
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G&1023 | s<<10 - 1073741824
	H = 11294816
	I = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, _consts[210])) = I + 1
	goto h
s:
	o = *(*int32)(unsafe.Add(a, _consts[209]))
	p = 2
	D = *(*int32)(unsafe.Add(a, uint32(o+h<<(uint(p)%32))))
	*(*int32)(unsafe.Add(a, _consts[208])) = int32(uint32(D) >> (uint(p) % 32))
	d = h
	q = o
	goto t
u:
	s = d&524287 | r
	goto v
a:
	m.StepsLeft = b
	return
j:
	e = *(*int32)(unsafe.Add(a, _consts[212]))
	Q = *(*int32)(unsafe.Add(a, _consts[210]))
	if uint32(e) <= uint32(Q) {
		f = e
		goto k
	}
	if uint32(e) < 10002 {
		goto b
	}
	t = 10001
	u = e - 10000
	if uint32(u) <= uint32(t) {
		goto w
	}
	v = u
x:
	j = v
	goto e
w:
	v = t
	goto x
l:
	x = w
	goto m
n:
	m.StepsLeft = b - 1
	Fn4546(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
o:
	Y = *(*int32)(unsafe.Add(a, _consts[209]))
	z = 2
	Z = *(*int32)(unsafe.Add(a, uint32(Y+k<<(uint(z)%32))))
	*(*int32)(unsafe.Add(a, _consts[208])) = int32(uint32(Z) >> (uint(z) % 32))
	c = k
	goto f
p:
	*(*int32)(unsafe.Add(a, _consts[211])) = l + 1
	c = l
	goto f
q:
	B = c&524287 | A
	goto r
}
func Fn4558(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, y, z, g, A, f, B, C, D, E, k int32
	var F, G, H, I, l, J, K, L, N, O, P, Q, R, S, T, n int32
	var U, V, o, e, p, W, X, h, i, Y, q, Z int32
	var d, r, j, s float64
	var aa int64
	t = m.G0
	c = t - 32
	m.G0 = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch u - 3 {
	case 0:
		goto e
	case 1:
		goto b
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
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p - 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if q&65280 == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+72))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l, c+16, 4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if V != n {
		goto o
	}
	o = U
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.B2i32(H != 0)
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	B = Fn4559(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	k = E - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	d = *(*float64)(unsafe.Add(a, uint32(l0)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto q
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto r
	}
	g = base.I32_trunc_sat_f64_s(d)
d:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
a:
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Fn4555(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	goto d
r:
	m.StepsLeft = b - 1
	Fn4555(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), r)), d)
	if base.F64_lt(j, float64(0)) != 0 {
		goto s
	}
	s = j
t:
	g = base.I32_trunc_sat_f64_u(s)
	goto d
s:
	s = base.F64_add(base.F64_ceil(j), r)
	goto t
m:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	R = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8430418, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto n
o:
	o = 1
	goto p
l:
	aa = *(*int64)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.StepsLeft = b - 1
	Fn4869(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4740(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, j, w, x, d, c, y, z, A, h, k, l, B, n, e, g int32
	var o, C, D, E, F, G, f, i, H, I, J, K, L, N, O, p int32
	var P, q, Q, R, r, s, S, T, U, t, V, W, u, X, Y int32
	_, _ = V, X
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch v - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	case 3:
		goto l
	}
a:
	m.StepsLeft = b
	return
c:
	u = 0
	m.StepsLeft = b - 1
	X = Fn4673(m, u, 70, l0, u)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	m.StepsLeft = b
	return
e:
	t = 0
	m.StepsLeft = b - 1
	V = Fn4673(m, t, 70, l0, t)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(d+15))) = uint8(T)
	U = c - 2
	*(*uint8)(unsafe.Add(a, uint32(d+12))) = uint8(U)
	m.StepsLeft = b
	return
g:
	if uint32(c-134) < 2 {
		goto f
	}
	if c == 14 {
		goto a
	}
	r = c - 22
	if int32(1)<<(uint(r)%32)&209151 != 0 {
		goto m
	}
	s = 0
n:
	if base.B2i32(c == 60)|base.B2i32(uint32(c-129) < 5)|s|(base.B2i32(c == 73)|base.B2i32(c == 160)|base.B2i32(c == 166)) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(d+15))) = uint8(S)
	m.StepsLeft = b
	return
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if O == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	q = P - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4546(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	goto a
l:
	k = *(*int32)(unsafe.Add(a, _consts[218]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+68))
	B = *(*int32)(unsafe.Add(a, uint32(k)+64))
	n = 28
	e = l + B*n - n
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	o = 0
	if base.B2i32(base.B2i32(g == 58)|base.B2i32(g == 137) == o)&base.B2i32(g != 103) == o {
		goto p
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+27))))
	if C != 4 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+12)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D != E {
		goto h
	}
	if g == 184 {
		goto q
	}
	if g&252 == 204 {
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e+27))) = uint8(G)
	m.StepsLeft = b
	return
k:
	j = *(*int32)(unsafe.Add(a, _consts[218]))
	w = *(*int32)(unsafe.Add(a, uint32(j)+64))
	x = *(*int32)(unsafe.Add(a, uint32(j)+68))
	d = w*28 + x - 16
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if base.B2i32(c != 137)&base.B2i32(c != 58) == 0 {
		goto t
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	if y != 2 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z != A {
		goto e
	}
	h = c - 36
	if 16 < uint32(h) {
		goto g
	}
	if int32(1)<<(uint(h)%32)&51 != 0 {
		goto f
	}
	if h != 16 {
		goto g
	}
	goto a
t:
	d = d - 28
	goto s
p:
	e = e - 28
	goto o
h:
	f = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(l) {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	switch i - 98 {
	case 0, 3:
		goto v
	case 1, 2:
		goto b
	default:
	}
	if i != 155 {
		goto b
	}
v:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+25))))
	if H != 4 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f+4)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != J {
		goto b
	}
	goto c
q:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e+24))) = uint8(F)
	goto r
b:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+27))))
	if K != 4 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(f+12)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if L != N {
		goto i
	}
	if i != 68 {
		goto a
	}
	goto c
i:
	f = f - 28
	goto u
d:
	m.StepsLeft = b
	return
m:
	s = base.B2i32(uint32(r) <= 17)
	goto n
}
func Fn4780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, h, j, k, l, n, e, o, p, q, r, s, t, f, u int32
	var v, w, x, y, g, z, A, B, C, D, c int32
	var E, F, G, H, I, J int64
	_, _ = v, A
	i = m.G0
	d = i - 32
	m.G0 = d
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch h - 512 {
	case 0:
		goto d
	case 1, 2:
		goto e
	case 3:
		goto f
	case 4:
		goto c
	case 5:
		goto g
	default:
	}
	switch h - 256 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
c:
	m.StepsLeft = b - 1
	C = Fn4726(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	c = C
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
g:
	x = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if 0 <= x {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4794(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	g = 0
	switch l2 {
	case 0, 3:
		c = g
		goto a
	default:
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z != 1 {
		c = g
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	m.StepsLeft = b - 1
	A = Fn4673(m, l0, 31, d+8, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = g
	goto a
i:
	s = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if 0 <= s {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4793(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = 0
	switch l2 {
	case 0, 3:
		c = f
		goto a
	default:
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u != 1 {
		c = f
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	m.StepsLeft = b - 1
	v = Fn4673(m, l0, 31, d+8, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = f
	goto a
f:
	m.StepsLeft = b - 1
	q = Fn4723(m, l0, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = q
	goto a
e:
	m.StepsLeft = b - 1
	e = Fn4784(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if l3 == 0 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p | 1
	c = e
	goto a
d:
	m.StepsLeft = b - 1
	l = Fn4782(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = l
	goto a
h:
	m.StepsLeft = b - 1
	j = Fn4792(m, l0, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		c = j
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn4901(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, L, b, l, t, u, e, v, N, d, O, w, x, y, f, g int32
	var P, z, Q, h, A, R, B, S, C, T, U, V, n, D, E, o int32
	var i, j, F, G, W, X, Y, Z, aa, ab, p, ac, ad, ae, H, I int32
	var q, J, r, K, af, s, ag, ah, ai, aj int32
	var ak int64
	_ = U
	k = 0
	L = m.G0
	b = L - 192
	m.G0 = b
	l = k
	t = k
	u = -1
	e = k
	v = k
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if u != 1 {
		goto e
	}
	o = l
	i = t
	j = e
	F = v
f:
	if F == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[193])) = j
	ab = *(*int32)(unsafe.Add(a, _consts[206]))
	*(*int32)(unsafe.Add(a, uint32(ab)+160)) = 0
	*(*int32)(unsafe.Add(a, _consts[181])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	p = o & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(p)
	m.StepsLeft = c - 1
	Fn4826(m)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 3
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(p)
	m.StepsLeft = c - 1
	Fn4356(m)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 192
	m.StepsLeft = c
	return
a:
	ae = int32(m.ExcTag)
	ak = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ae == 0 {
		goto j
	}
	m.ExcPending = 1
k:
	m.StepsLeft = c
	return
c:
	goto i
e:
	N = *(*int32)(unsafe.Add(a, _consts[46]))
	if N != 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, _consts[46])) = 2
	O = *(*int32)(unsafe.Add(a, _consts[206]))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(O)+160)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	x = l & w
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, _consts[219]))
	f = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = c - 1
	g = Fn4873(m, f&-8+24)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	z = g + 16
	if f != 0 {
		goto l
	}
m:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(Q)
	h = *(*int32)(unsafe.Add(a, _consts[219]))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if A&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	B = R - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto b
	}
	if A&128 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(x)
	m.StepsLeft = c - 1
	Fn4827(m, h)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[219])) = g
	C = base.B2i32(d == 0)
	if d != 0 {
		goto o
	}
p:
	U = 11295584
	V = *(*int32)(unsafe.Add(a, _consts[193]))
	n = b + 16
	*(*int32)(unsafe.Add(a, _consts[193])) = n
	D = b + 12
	E = 0
	if 0|base.B2i32(D == E) == E {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.MemoryCopy(m, z, y+16, f)
	goto m
n:
	m.StepsLeft = c - 1
	Fn6405(m, h)
	a = m.M
	c = m.StepsLeft
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	m.StepsLeft = c - 1
	Fn522(m)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto p
r:
	o = C
	i = d
	j = V
	F = 0
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	G = 1
	W = o & G
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, _consts[220]))
	Y = *(*int32)(unsafe.Add(a, _consts[221]))
	Z = *(*int32)(unsafe.Add(a, _consts[219]))
	m.StepsLeft = c - 1
	Fn4360(m, G, X, Y, Z)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
j:
	H = int32(ak)
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	q = *(*int32)(unsafe.Add(a, uint32(H)))
	J = b + 12
	r = 0
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if base.B2i32(K == r)|base.B2i32(J == r) == r {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if s != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	Fn6208(m, q, I)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if af == J {
		goto v
	}
	s = 0
w:
	goto t
v:
	s = K
	goto w
u:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+187)))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+180))
	l = ah
	t = ag
	u = s
	e = ai
	v = I
	goto d
}
func Fn4993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, A, c, B, C, D, E, F, G, d, H, I, p, J, K, q int32
	var L, N, n, O, P, Q, o, e, r, k, R, S, T, s, l, t int32
	var u, v, U, V, w, W, g, i, X, Y, Z, aa, ab, f, ac, ad int32
	var x, ae, af, ag, ah, ai, aj, y, ak, al, am, z, an, j, ao, ap int32
	var aq, ar, as int32
	_, _ = ae, ag
	h = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	if l1|base.B2i32(l3 == h) == h {
		goto g
	}
	if l6 != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	m.StepsLeft = b - 1
	n = Fn4409(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	P = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	o = P
	e = Q
	r = h
	k = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if R&4 != 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = T
	l = S
	t = k
	u = e + 24
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v == 6 {
		goto l
	}
	m.StepsLeft = b - 1
	w = Fn4570(m, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = w
	i = w
m:
	if l2 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aa = Fn4995(m, l1, l4, l3, i, l7, c+28)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = aa
o:
	if f == 0 {
		goto b
	}
	if l9 != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad&64 != 0 {
		goto r
	}
	x = 262
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	if l != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ag = Fn4450(m, n, s, c+8)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	if g == 0 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if al&64 != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	z = am - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	o = o - 1
	e = u
	r = l
	k = t
	goto i
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn667(m, 1, 8457389, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	if l8 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l8)))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ao != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4548(m, j+8)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 4
	as = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = as
	goto c
h:
	if l2 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	F = Fn4995(m, l1, l4, l3, l6, l7, c+28)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
w:
	if d != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
v:
	C = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	m.StepsLeft = b - 1
	D = Fn4988(m, l2, l6, l6+16, C, l4, l7, c+28)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
	goto w
x:
	if l9 != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I&64 != 0 {
		goto A
	}
	p = 262
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	goto d
C:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	q = K - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto d
y:
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if H == 0 {
		goto C
	}
	goto z
A:
	p = 6
	goto B
j:
	s = k
	l = r
	t = k + 1
	u = e + 16
	goto k
l:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 0
	i = V
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	Y = Fn4988(m, l2, i, i+16, X, l4, l7, c+28)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
	goto o
D:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ai&64 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	y = aj - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
p:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(ac) <= uint32(U) {
		goto D
	}
	goto q
r:
	x = 6
	goto s
t:
	m.StepsLeft = b - 1
	ae = Fn4439(m, n, l, c+8)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
u:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn758(m, j, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, R, S, T, U, V, k, c, l, h, r, W, s, X, e, t int32
	var u, j, Y, Z, v, w, aa, n, x, ab, y, ac, z, A, f, B int32
	var C, ad, D, ae, af, ag, E, ah, ai, aj, F, ak, al, am, G, an int32
	var H, I, ao, ap, aq, o, d, i, J, ar, K, as, g, L, at, N int32
	var au, av, aw, O, ax, ay, az, P, aA, Q, p int32
	q = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if R&64 == q {
		goto i
	}
j:
	if l2 != 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = aq
	d = l3
	i = ap
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		p = d
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if J != 6 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	g = 0
	L = ar
n:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	N = Fn4988(m, L, d, d+16, at, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if av&64 != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	O = aw - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ay&64 != 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	P = az - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	if N == 0 {
		goto g
	}
	Q = N
o:
	o = o - 1
	d = Q
	i = ao<<1&8 ^ 24 + i
	goto l
i:
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = S + 1
	goto j
b:
	m.StepsLeft = b
	return p
g:
	p = 0
	goto b
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = V
	c = l3
	l = q
	h = U
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		p = c
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if r != 6 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 0
	t = W
r:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	j = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == j {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = 1
	w = j + v
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = (Z<<(uint(v)%32)&8^24)*j + aa
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if x == 0 {
		j = w
		goto s
	}
	if x == 6 {
		goto u
	}
	m.StepsLeft = b - 1
	y = Fn4570(m, n)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = y
	A = y
v:
	f = z
	B = w
	C = A
w:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	D = Fn4988(m, t, c, c+16, ad, C, l4, l5)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if af&64 != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	E = ag - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	if e == 0 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ai&64 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	F = aj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	G = am - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	if D == 0 {
		goto g
	}
	H = D
	I = B
x:
	k = k - 1
	c = H
	l = I
	h = h + (T<<1&8 ^ 24)
	goto p
y:
	m.StepsLeft = b - 1
	s = Fn4570(m, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = s
	t = s
	goto r
q:
	if r != 0 {
		goto y
	}
	H = c
	I = l
	goto x
a:
	m.StepsLeft = b
	return 0
t:
	Y = *(*int32)(unsafe.Add(a, _consts[25]))
	f = 0
	B = u
	C = Y
	goto w
u:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	z = 0
	A = ab
	goto v
z:
	m.StepsLeft = b - 1
	K = Fn4570(m, i)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = K
	L = K
	goto n
m:
	if J != 0 {
		goto z
	}
	Q = d
	goto o
}
func Fn5003(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, v, S, o, T, U, w, x, V, d, p, y, z, A, W int32
	var B, C, D, E, F, G, H, X, Y, g, h, Z, aa, q, r, I int32
	var i, J, K, j, l, L, ab, ac, k, ad, c, N, s, e, O, P int32
	var ae, af, t, n, Q, R, ag int32
	f = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-3) <= 4294967293 {
		goto f
	}
	o = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto g
	}
	w = 1
	m.StepsLeft = b - 1
	x = Fn678(m, o, w)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto d
	}
	B = o
	C = w
	D = 4
h:
	E = 9
	F = D
	G = B
	H = C
i:
	m.StepsLeft = b - 1
	Fn661(m, E, H, 0, F, G)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		goto j
	}
	if g != 0 {
		goto k
	}
	q = f
l:
	r = 0
	I = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(r+d+16))))
	J = i - 33
	if uint32(J) <= 30 {
		goto n
	}
o:
	if uint32(i-91) < 4 {
		j = 1
		goto c
	}
	if uint32(i-123) < 3 {
		j = 1
		goto c
	}
	if i == 0 {
		j = 3
		goto c
	}
	j = base.B2i32(q == base.I32_extend8_s(i))
c:
	l = j + I
	L = r + 1
	if h != L {
		r = L
		I = l
		goto m
	}
	if l == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	k = Fn4876(m, 1, h, l&-8+24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l + h
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	c = k + 16
	N = h
	s = d + 16
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	O = e - 33
	if int32(1)<<(uint(O)%32)&2046834573 != 0 {
		goto r
	}
	P = 0
s:
	if P|(base.B2i32(uint32(e-91) < 4)|base.B2i32(uint32(e-123) < 3)) == 0 {
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(e)
	ae = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ae)
	n = c + 2
e:
	Q = 1
	R = N - Q
	if R != 0 {
		c = n
		N = R
		s = s + Q
		goto q
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	m.StepsLeft = b
	return
u:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	g = Y
	goto b
f:
	v = 1
	m.StepsLeft = b - 1
	Fn660(m, v, 2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		E = v
		F = f
		G = f
		H = f
		goto i
	}
a:
	m.StepsLeft = b
	return
d:
	if u == 1 {
		g = f
		goto b
	}
	p = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y == 6 {
		goto u
	}
	if y == 1 {
		g = f
		goto b
	}
	z = 2
	m.StepsLeft = b - 1
	A = Fn678(m, p, z)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if A != 0 {
		g = A
		goto b
	}
	B = p
	C = z
	D = 5
	goto h
g:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	d = U
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Z = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	m.StepsLeft = b
	return
k:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	q = aa
	goto l
n:
	K = 1
	if K<<(uint(J)%32)&2046834573 != 0 {
		j = K
		goto c
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ab&64 == 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
v:
	if base.I32_extend8_s(e) == q {
		goto w
	}
	t = c
x:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(e)
	n = t + 1
	goto e
r:
	P = base.B2i32(uint32(O) <= 30)
	goto s
t:
	if e != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 808464476
	n = c + 4
	goto e
w:
	af = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(af)
	t = c + 1
	goto x
}
func Fn5041(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var V, c, g, h, o, i, q, j, D int32
	var E, F, G, H, I, J, K, L, d, N, O, P, Q, R, S, T int64
	var k, r, p, s, l, t, u, v, w, x, e, y, n, z, f, A int64
	var W, X, U, Y, Z, B, C, aa int64
	V = m.G0
	c = V - 768
	m.G0 = c
	E = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = -128
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			d = *(*int64)(unsafe.Add(a, uint32(l1+g+128)))
			N = 56
			O = 65280
			P = 40
			Q = 16711680
			R = 24
			S = 4278190080
			T = 8
			*(*int64)(unsafe.Add(a, uint32(g+c+768))) = d<<(uint(N)%64) | d&O<<(uint(P)%64) | (d&Q<<(uint(R)%64) | d&S<<(uint(T)%64)) | (int64(uint64(d)>>(uint(T)%64))&S | int64(uint64(d)>>(uint(R)%64))&Q | (int64(uint64(d)>>(uint(P)%64))&O | int64(uint64(d)>>(uint(N)%64))))
			g = g + 8
			continue
		}
		break
		break
	}
	h = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h == 128 {
			break
		}
		aa = *(*int64)(unsafe.Add(a, uint32(c+640+h)))
		*(*int64)(unsafe.Add(a, uint32(h+c))) = aa
		h = h + 8
		continue
		break
	}
	o = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if o == 512 {
			break
		}
		j = o + c
		Y = *(*int64)(unsafe.Add(a, uint32(j)))
		Z = *(*int64)(unsafe.Add(a, uint32(j+72)))
		B = *(*int64)(unsafe.Add(a, uint32(j+112)))
		D = 8
		C = *(*int64)(unsafe.Add(a, uint32(j+D)))
		*(*int64)(unsafe.Add(a, uint32(j+128))) = Y + (Z + (base.I64_rotl(B, int64(45)) ^ base.I64_rotl(B, int64(3)) ^ int64(uint64(B)>>6))) + (base.I64_rotl(C, int64(63)) ^ base.I64_rotl(C, int64(56)) ^ int64(uint64(C)>>7))
		o = o + D
		continue
		break
	}
	q = 0
	r = K
	s = G
	t = F
	v = I
	x = E
	y = L
	z = J
	A = H
	i = q
	k = r
	p = s
	l = t
	u = v
	w = x
	e = y
	n = z
	f = A
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i != 640 {
			W = *(*int64)(unsafe.Add(a, uint32(i+c)))
			X = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
			U = W + (X + (w + (base.I64_rotl(f, int64(50)) ^ base.I64_rotl(f, int64(46)) ^ base.I64_rotl(f, int64(23))) + ((p^l)&f ^ l)))
			q = i + 8
			r = e
			s = f
			t = p
			v = n
			x = l
			y = base.I64_rotl(e, int64(36)) ^ base.I64_rotl(e, int64(30)) ^ base.I64_rotl(e, int64(25)) + (k&n ^ e&(k^n)) + U
			z = k
			A = U + u
			i = q
			k = r
			p = s
			l = t
			u = v
			w = x
			e = y
			n = z
			f = A
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = w + E
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = l + F
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = p + G
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f + H
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u + I
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n + J
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k + K
	*(*int64)(unsafe.Add(a, uint32(l0))) = e + L
	base.MemoryFill(m, c+640, int32(0), int32(128))
	m.G0 = c + 768
	m.StepsLeft = b
	return
}
func Fn5150(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var j, s, t, u, v, e, f, c, g, P, w, h, Q, x, R, y int64
	var i, S, z, A, d, B, C, D, E, F, G, H int64
	var k, I, l, n, J, o, p, K, L, N, q, r, O int32
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 32 <= uint64(j) {
		s = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		u = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		v = *(*int64)(unsafe.Add(a, uint32(l1)+32))
		e = -4417276706812531889
		f = 31
		c = -7046029288634856825
		g = 8796714831421723037
		w = ((((base.I64_rotl(s, int64(7))+base.I64_rotl(t, int64(1))+base.I64_rotl(u, int64(12))+base.I64_rotl(v, int64(18))^base.I64_rotl(t*e, f)*c)*c-g^base.I64_rotl(s*e, f)*c)*c-g^base.I64_rotl(u*e, f)*c)*c-g^base.I64_rotl(v*e, f)*c)*c - g
	} else {
		P = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		w = P + 2870177450012600261
	}
	k = base.I32_wrap_i64(j)
	I = l1 + 40
	l = I
	h = w + j
	n = k & 31
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if 8 <= uint32(n) {
			J = 8
			Q = *(*int64)(unsafe.Add(a, uint32(l)))
			x = -7046029288634856825
			l = l + J
			h = base.I64_rotl(base.I64_rotl(Q*-4417276706812531889, int64(31))*x^h, int64(27))*x - 8796714831421723037
			n = n - J
			continue
		}
		break
		break
	}
	o = I + k&24
	p = k & 7
	if 4 <= uint32(p) {
		K = 4
		R = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
		L = o + K
		y = base.I64_rotl(R*-7046029288634856825^h, int64(23))*-4417276706812531889 + 1609587929392839161
		N = p - K
	} else {
		L = o
		y = h
		N = p
	}
	q = L
	i = y
	r = N
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if r != 0 {
			O = 1
			S = int64(*(*uint8)(unsafe.Add(a, uint32(q))))
			q = q + O
			i = base.I64_rotl(S*2870177450012600261^i, int64(11)) * -7046029288634856825
			r = r - O
			continue
		}
		break
		break
	}
	z = (int64(uint64(i)>>33) ^ i) * -4417276706812531889
	A = (int64(uint64(z)>>29) ^ z) * 1609587929392839161
	d = int64(uint64(A)>>32) ^ A
	B = 56
	C = 65280
	D = 40
	E = 16711680
	F = 24
	G = 4278190080
	H = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = d<<(uint(B)%64) | d&C<<(uint(D)%64) | (d&E<<(uint(F)%64) | d&G<<(uint(H)%64)) | (int64(uint64(d)>>(uint(H)%64))&G | int64(uint64(d)>>(uint(F)%64))&E | (int64(uint64(d)>>(uint(D)%64))&C | int64(uint64(d)>>(uint(B)%64))))
	m.StepsLeft = b
	return
}
func Fn5254(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, K, d, L, e, N, f, O, g, P, h, Q, i, R, j int32
	var S, k, T, l, U, n, V, o, W, p, X, q, Y, r, Z, s int32
	var aa, t, ab, u, ac, v, ad, w, ae, x, af, y, ag, z, ah, A int32
	var ai, B, aj, C, ak, D, al, E, am, F, an, G, ao, H, ap, I int32
	var aq, ar int32
	switch l0 - 3 {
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
	default:
	case 16:
		goto j
	case 17:
		goto k
	case 20:
		goto l
	case 21:
		goto m
	case 22:
		goto n
	case 25:
		goto o
	case 26:
		goto p
	case 27:
		goto q
	case 28:
		goto r
	}
a:
	m.StepsLeft = b
	return
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4546(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto s
	}
	goto a
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ao == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ap - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto a
	}
	goto b
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if am == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G == 0 {
		goto b
	}
	goto a
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ak == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	E = al - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E == 0 {
		goto b
	}
	goto a
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ai == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aj - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C == 0 {
		goto b
	}
	goto a
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ag == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A == 0 {
		goto b
	}
	goto a
m:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ae == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	y = af - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y == 0 {
		goto b
	}
	goto a
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ac == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w == 0 {
		goto b
	}
	goto a
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aa == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	u = ab - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u == 0 {
		goto b
	}
	goto a
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Y == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	s = Z - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s == 0 {
		goto b
	}
	goto a
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if W == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	q = X - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q == 0 {
		goto b
	}
	goto a
h:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if U == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	o = V - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o == 0 {
		goto b
	}
	goto a
g:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if S == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	l = T - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l == 0 {
		goto b
	}
	goto a
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Q == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	j = R - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j == 0 {
		goto b
	}
	goto a
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if O == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	h = P - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		goto b
	}
	goto a
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if L == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	f = N - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f == 0 {
		goto b
	}
	goto a
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if J == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	d = K - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto b
	}
	goto a
s:
	m.StepsLeft = b
	return
}
func Fn5482(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ao, d, ap, O, aq, h, ar, as, P, Q, at, R, au, r, e int32
	var s, av, aw, S, T, ax, t, u, v, w, ay, c, x, az, U, aA int32
	var aB, aC, aD, f, V, W, aE, aF, y, z, aG, X, A, Y, i, j int32
	var aH, Z, aI, aJ, aa, B, ab, C, k, l, aK, aL, aM, aN, ac, aO int32
	var ad, aP, aQ, D, E, aR, ae, F, af, n, o, aS, ag, aT, aU, ah int32
	var G, ai, H, aj, aV, aW, aX, aY, p, I, aZ, a0, a1, ak, J, a2 int32
	var K, a3, L, a4, N, a5, al, am, an, a6, g, a7, a8, a9 int32
	_, _, _, _ = aC, aE, aP, aX
	q = 0
	ao = m.G0
	d = ao - 32
	m.G0 = d
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap != 2 {
		goto o
	}
	h = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ar - 6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	P = 1
	m.StepsLeft = b - 1
	Q = Fn678(m, h, P)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if Q == 0 {
		goto r
	}
	R = Q
s:
	r = R
	e = 0
t:
	s = l0 - -64
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if av == 6 {
		goto u
	}
	S = 2
	m.StepsLeft = b - 1
	T = Fn678(m, s, S)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if T != 0 {
		c = T
		goto d
	}
	t = 4
	u = s
	v = S
	w = 9
e:
	m.StepsLeft = b - 1
	Fn661(m, w, v, 0, t, u)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	U = Fn3112(m, r)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if U != 0 {
		f = U
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	aB = *(*int32)(unsafe.Add(a, _consts[223]))
	m.StepsLeft = b - 1
	aC = Fn519(m, aB, 0, 8400389, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
o:
	O = 2
	m.StepsLeft = b - 1
	Fn660(m, O, O)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq == 0 {
		t = 0
		u = q
		v = q
		w = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
q:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	r = q
	e = au
	goto t
r:
	t = 34
	u = h
	v = P
	w = 9
	goto e
p:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	R = as
	goto s
u:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	c = aw
	goto d
f:
	V = f + 88
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W == 0 {
		goto w
	}
	y = W
x:
	z = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = *(*int32)(unsafe.Add(a, uint32(z+(aG|y)<<2)))
	if X == -1 {
		goto g
	}
	A = X + z
	Y = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Y == c {
		C = A
		goto h
	}
	i = A
	j = Y
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(aH != y) != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z != aI {
		goto i
	}
	m.StepsLeft = b - 1
	aJ = Fn6380(m, j+16, c+16, Z)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		C = i
		goto h
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aa == -1 {
		goto g
	}
	B = aa + z
	ab = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ab != c {
		i = B
		j = ab
		goto y
	}
	C = B
h:
	k = C
z:
	if k != 0 {
		goto A
	}
	if e == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	m.StepsLeft = b - 1
	ac = m.T0[aN].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad == 0 {
		goto B
	}
	D = ad
C:
	E = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(E+(aR|D)<<2)))
	if ae == -1 {
		goto k
	}
	F = ae + E
	af = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if af == c {
		H = F
		goto l
	}
	n = F
	o = af
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aS != D) != 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ag != aT {
		goto m
	}
	m.StepsLeft = b - 1
	aU = Fn6380(m, o+16, c+16, ag)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		H = n
		goto l
	}
m:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ah == -1 {
		goto k
	}
	G = ah + E
	ai = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ai != c {
		n = G
		o = ai
		goto D
	}
	H = G
l:
	aj = H
E:
	if aj != 0 {
		p = 0
		goto c
	}
j:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	aW = *(*int32)(unsafe.Add(a, _consts[223]))
	m.StepsLeft = b - 1
	aX = Fn519(m, aW, 0, 8400201, d+16)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
v:
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = az
	goto f
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4547(m, I+32)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = c
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a0&64 != 0 {
		goto F
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
	ak = 262
G:
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = ak
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = L
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if a4&64 != 0 {
		goto n
	}
	N = L
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a5 + 1
	al = 262
J:
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = al
	am = x - 16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an != 0 {
		goto K
	}
L:
	m.StepsLeft = b - 1
	g = Fn4850(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a8&64 == 0 {
		goto M
	}
N:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(x-8))) = 6
	*(*int32)(unsafe.Add(a, uint32(am))) = g
	*(*int32)(unsafe.Add(a, uint32(x-12))) = f
	goto b
w:
	m.StepsLeft = b - 1
	aE = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aF
	goto x
g:
	k = 0
	goto z
A:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aK&4 == 0 {
		p = l
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aL != f {
		goto j
	}
	p = l
	goto c
B:
	m.StepsLeft = b - 1
	aP = Fn4386(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = aQ
	goto C
k:
	aj = 0
	goto E
F:
	ak = 6
	goto G
n:
	al = 6
	goto J
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	K = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = K
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if a3&64 == 0 {
		N = K
		goto I
	}
	goto n
K:
	m.StepsLeft = b - 1
	Fn5483(m, an)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto L
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
	goto N
}
func Fn5562(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, Q, c, R, S, T, d, w, U, V, x, W, X, Y, i, Z int32
	var aa, ab, ac, ad, p, ae, af, ag, ah, e, ai, j, aj, ak, al, y int32
	var z, am, A, q, an, ao, ap, aq, B, l, ar, as, C, r, at, f int32
	var au, D, g, av, h, aw, ax, ay, az, E, aA, F, aB, G, aC, H int32
	var aD, k, I, aE, aF, aG, aH, J, aI, aJ, n, o, aK, s, aL, aM int32
	var t, u, K, aN, L, aO, N, O, aP, aQ, P, aR, aS, aT, aU, aV int32
	var aW int64
	_ = aF
	v = 0
	Q = m.G0
	c = Q - 80
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(T-16)))
	if d == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	i = Fn3112(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if i == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+304))
	m.StepsLeft = b - 1
	p = Fn242(m, ad, 8479662, 9, 0)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto m
	}
	ah = m.G0
	e = ah - 32
	m.G0 = e
	ai = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ai == 0 {
		goto n
	}
	j = e + 16
	m.StepsLeft = b - 1
	aj = Fn232(m, j, p, 0, i)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		f = v
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if al != 4 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(C) < 256 {
		f = C
		goto c
	}
	r = 0
	m.StepsLeft = b - 1
	Fn4371(m, r, 8510565, r)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = r
c:
	m.G0 = e + 32
	au = *(*int32)(unsafe.Add(a, _consts[44]))
	if au != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D&f == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if I != 0 {
		goto q
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if f&128|base.B2i32(aH != 2) != 0 {
		P = k
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(J)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	n = aJ
	o = aI << 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if aK == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if s == k {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aL != aM {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if t == u {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if K != aN {
		goto d
	}
	L = 16
	m.StepsLeft = b - 1
	aO = Fn6380(m, t+L, u+L, K)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto e
	}
d:
	N = 16
	n = n + N
	o = o - N
	goto r
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
k:
	w = *(*int32)(unsafe.Add(a, _consts[44]))
	if w != 0 {
		goto s
	}
t:
	x = 0
	m.StepsLeft = b - 1
	Fn4371(m, x, 8410174, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
s:
	U = *(*int32)(unsafe.Add(a, uint32(w)+16))
	V = *(*int32)(unsafe.Add(a, _consts[223]))
	if U == V {
		goto b
	}
	goto t
l:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8497280, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
m:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8479553, c+16)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
n:
	f = 127
	goto c
o:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if y == 10 {
		goto u
	}
	A = j
	q = y
v:
	switch q {
	case 0:
		B = 8463158
		goto i
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 8:
		goto y
	}
	m.StepsLeft = b - 1
	aq = Fn656(m, q)
	a = m.M
	b = m.StepsLeft
	l = aq
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8456086, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, j)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = v
	goto c
u:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	q = am
	goto v
i:
	l = B
	goto f
x:
	B = 8477279
	goto i
w:
	l = 8481381
	goto f
y:
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	l = ap + 16
	goto f
p:
	m.StepsLeft = b - 1
	g = Fn245(m, D)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn245(m, f)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ay
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8570950, c+32)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E&64 != 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	F = aA - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto g
	}
	if E&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if G&64 != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	H = aC - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto b
	}
	if G&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto g
A:
	m.StepsLeft = b - 1
	Fn6405(m, h)
	a = m.M
	b = m.StepsLeft
	goto b
q:
	aE = *(*int32)(unsafe.Add(a, _consts[224]))
	m.StepsLeft = b - 1
	aF = Fn498(m, aE, I+16, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
h:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	aT = Fn244(m, c - -64, i, P, aR, aS)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aW
	goto b
B:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(o != 0) == 0 {
		P = O
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aP
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8504038, c+48)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
e:
	goto B
}
func Fn5599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, Q, c, x, R, h, y, S, T, U, V, W, z, X, A, e int32
	var Y, Z, aa, ab, ac, ad, d, B, ae, af, o, p, ag, C, q, D int32
	var i, j, ah, E, ai, aj, F, r, G, s, H, ak, k, al, am, an int32
	var I, ao, J, ap, K, L, l, aq, ar, t, n, N, as, at, au, g int32
	var u, av, aw, ax, O, v, P, ay, f int32
	_ = ae
	w = 0
	Q = m.G0
	c = Q - 32
	m.G0 = c
	if l0 == w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1-16)))
	if x == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = c + 16
	y = 0
	m.StepsLeft = b - 1
	Fn3107(m, x, l1, R, h, 1, l2, y, y)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn4584(m, h)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, h)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if T == 0 {
		f = w
		goto b
	}
	if l3 == 0 {
		f = 1
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1-24)))
	if W == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	z = Fn5600(m, 1, l1, l2, 0, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if z != 0 {
		u = z
		goto f
	}
c:
	A = l1 - 56
	m.StepsLeft = b - 1
	e = Fn5601(m, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn5602(m, c+4, A, l2)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == -1 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d != 0 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if al&4 != 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = J + (ap|k)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == -1 {
		goto d
	}
	l = L + J
	aq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if k == aq {
		goto r
	}
s:
	K = l + 12
	goto q
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
g:
	P = c + 16
	if O != P {
		f = v
		goto b
	}
	m.StepsLeft = b - 1
	Fn4547(m, P)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	f = v
	goto b
t:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	O = g
	v = base.B2i32(ax != 1)
	goto g
f:
	m.StepsLeft = b - 1
	av = Fn4584(m, u)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		O = u
		v = av
		goto g
	}
a:
	m.StepsLeft = b
	return 0
u:
	if l3 == 2 {
		goto v
	}
	N = 0
	if base.B2i32(l0 == N)|base.B2i32(l3 == N) != 0 {
		g = n
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1-24)))
	if as == 0 {
		g = n
		goto h
	}
	m.StepsLeft = b - 1
	at = Fn5600(m, 1, l1, l2, 0, c+16)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	g = at
h:
	if l3 == 0 {
		goto t
	}
	u = g
	goto f
i:
	f = 0
	goto b
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	Fn4372(m, ac, l2, 3)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto i
j:
	if n != 0 {
		goto u
	}
	goto i
o:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B == 0 {
		goto w
	}
	o = B
x:
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p+(ag|o)<<2)))
	if C == -1 {
		goto k
	}
	q = C + p
	D = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if D == d {
		s = q
		goto l
	}
	i = q
	j = D
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ah != o) != 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E != ai {
		goto m
	}
	m.StepsLeft = b - 1
	aj = Fn6380(m, j+16, d+16, E)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		s = i
		goto l
	}
m:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F == -1 {
		goto k
	}
	r = F + p
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if G != d {
		i = r
		j = G
		goto y
	}
	s = r
l:
	H = s
z:
	m.StepsLeft = b - 1
	Fn5603(m, c+4)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = H
	goto j
w:
	m.StepsLeft = b - 1
	ae = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = af
	goto x
k:
	H = 0
	goto z
A:
	n = t
	goto j
e:
	goto A
d:
	t = 0
	goto e
p:
	am = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(am) <= uint32(k) {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = an + k<<4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if ao != 0 {
		t = I
		goto e
	}
	goto d
r:
	ar = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ar == 0 {
		t = l
		goto e
	}
	goto s
v:
	f = 1
	goto b
}
func Fn5600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, g, h, i, q, r, s, j, k, l, t, n, u, v, o int32
	var w, x, c, y, z, e, A, B, C, D, E, F, d int32
	var G int64
	p = m.G0
	f = p - 16
	m.G0 = f
	g = l1 - 56
	if l0 == 0 {
		goto c
	}
	h = l1 - 24
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto e
	}
	if l3 != 3 {
		k = i
		goto f
	}
g:
	m.StepsLeft = b - 1
	r = Fn5605(m, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto d
	}
	k = j
f:
	if l2 == 0 {
		goto i
	}
	l = l2
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = 0
	m.StepsLeft = b - 1
	Fn3107(m, k, l1, t, l4, 1, l, n, n)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if v != 0 {
		goto k
	}
	o = 11295328
l:
	d = o
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	E = Fn5606(m, g, D, l2, l3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
	goto b
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	c = Fn5606(m, g, x, l2, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if base.B2i32(int32(1)<<(uint(l3)%32)&38 == 0)|base.B2i32(5 < uint32(l3)) != 0 {
		d = c
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(z == 10)|base.B2i32(c == 11295328) != 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	d = c
	goto b
e:
	if l3 != 3 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1-16)))
	if q != 0 {
		goto g
	}
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	d = 11295328
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	l = f
	goto j
k:
	o = l4
	goto l
}
func Fn5605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5599(m, 1, l0, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, c, w, x, y, o, z, A, B, i, k, C, D, E, e int32
	var p, F, G, H, q, I, l, J, K, L, N, O, P, g, Q, R int32
	var S, f, T, U, V, n, W, X, Y, Z, r, s, aa, t, ab, ac int32
	var ad, ae, af, j, ag, ah, ai, aj, h, ak, al, am, an, ao, ap, aq int32
	var ar, as, u, at, au int32
	_, _, _ = z, ac, at
	v = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if w != 1 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[225]))
	o = 0
	m.StepsLeft = b - 1
	z = Fn519(m, y, o, 8488344, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	switch l2 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if l3 == 0 {
		goto f
	}
	i = l3
g:
	m.StepsLeft = b - 1
	k = Fn5835(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	m.StepsLeft = b - 1
	D = Fn5831(m, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = *(*int32)(unsafe.Add(a, uint32(i)+188))
	F = *(*int32)(unsafe.Add(a, uint32(p)+12))
	G = *(*int32)(unsafe.Add(a, _consts[227]))
	if F != G {
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if K&64 == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(k-4152))) = e
	m.StepsLeft = b - 1
	N = Fn5810(m, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		*(*int32)(unsafe.Add(a, uint32(k-4160))) = N
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	as = *(*int32)(unsafe.Add(a, _consts[225]))
	u = 0
	m.StepsLeft = b - 1
	at = Fn519(m, as, u, 8502330, u)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
e:
	if l3 == 0 {
		goto k
	}
	g = l3
l:
	Q = *(*int32)(unsafe.Add(a, _consts[226]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = d + -44
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + -48
	m.StepsLeft = b - 1
	R = Fn698(m, l0, 8577822, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn5835(m, g)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
	m.StepsLeft = b - 1
	U = Fn5831(m, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(g)+188))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = *(*int32)(unsafe.Add(a, _consts[228]))
	if X != Y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f-4152))) = n
	m.StepsLeft = b - 1
	ae = Fn5810(m, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f-4160))) = ae
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ag&64 == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f-4116))) = j
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(f-4120))) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[225]))
	h = d + -24
	if h != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[229])) = aj
	*(*int32)(unsafe.Add(a, _consts[230])) = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	m.StepsLeft = b - 1
	an = Fn5836(m, f-4168, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[230])) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, _consts[229])) = aq
	if an != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4547(m, l4)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	goto b
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = B
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if H&64 != 0 {
		goto r
	}
	q = 262
s:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = q
	I = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = 0
	m.StepsLeft = b - 1
	Fn3107(m, p, I, i, l, 1, d+-24, l, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
r:
	q = 6
	goto s
i:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L + 1
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	g = P
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if Z&64 != 0 {
		goto t
	}
	r = 262
u:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	aa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aa&64 != 0 {
		goto v
	}
	t = 262
w:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	ac = Fn112(m, ab, g, g+188, 8409324, 11, 0, 2, d+-24, d+-40)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
t:
	r = 6
	goto u
v:
	t = 6
	goto w
n:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
	goto o
p:
	ak = *(*int32)(unsafe.Add(a, _consts[230]))
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	al = *(*int32)(unsafe.Add(a, _consts[229]))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = al
	goto q
}
func Fn6014(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, t, D, E, F, G, H, I, J, K, g, k, L, l, N int32
	var n, O, P, Q, o, u, R, S, e, T, p, v, U, V, W, X int32
	var Y, w, Z, aa, ab, q, r, ac, d, f, ad, ae, af, i, ag, ah int32
	var h, ai, x, y, z, A, aj, ak, s, al, j, am, B int32
	_ = O
	C = m.G0
	c = C - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(t-24)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	H = Fn1877(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	J = *(*int32)(unsafe.Add(a, uint32(t-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	m.StepsLeft = b - 1
	Fn1869(m, c+40, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = G
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto h
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn1878(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if q != 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, _consts[25]))
	j = al
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if am&64 != 0 {
		goto k
	}
	B = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
m:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto m
	}
a:
	m.StepsLeft = b
	return
c:
	g = e
	goto g
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if k == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(l) < uint32(N) {
		o = l
		u = k
		goto o
	}
	n = l
p:
	m.StepsLeft = b - 1
	O = Fn4905(m, c+40, n, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o = n
	u = Q
o:
	R = 58
	*(*uint8)(unsafe.Add(a, uint32(o+u+15))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = o
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e != 0 {
		goto q
	}
r:
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if v&65280 != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn1869(m, c+40, c, c+20)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto i
n:
	n = 1
	goto p
q:
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = T + 1
	goto r
s:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
	goto t
j:
	r = 0
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(q+ac)+16)) = uint8(r)
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d == r {
		j = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(ad) <= uint32(f) {
		goto u
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn4877(m, d, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ah & -513
	s = i
e:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	j = s
	goto b
u:
	j = d
	goto b
d:
	m.StepsLeft = b - 1
	h = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) < uint32(x) {
		goto v
	}
	y = x
w:
	z = y + 1
	if z != 0 {
		goto x
	}
y:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aj&64 != 0 {
		s = h
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak - 1
	s = h
	goto e
v:
	y = f
	goto w
x:
	A = 16
	base.MemoryCopy(m, h+A, d+A, z)
	goto y
k:
	B = 6
	goto l
}
func Fn6214(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var G, c, l, H, n, o, p, q, I, r, s, t, u, v, J, w int32
	var x, K, y, L, z, A, B, N, C, O, e, D, P, i int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, E int64
	var j, b, k, F, af, ag, f, g, h, ah, ai, aj, ak int64
	var al float64
	G = m.G0
	c = G - 16
	m.G0 = c
	switch l1 - 9 {
	case 0:
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = l + 4
		H = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = H
	case 1:
		n = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = n + 4
		Q = int64(*(*int32)(unsafe.Add(a, uint32(n))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	case 2:
		o = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = o + 4
		R = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = R
	case 3:
		I = *(*int32)(unsafe.Add(a, uint32(l2)))
		r = (I + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = r + 8
		U = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = U
	case 4:
		p = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
		S = int64(*(*int32)(unsafe.Add(a, uint32(p))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = S
	case 5:
		q = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
		T = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = T
	case 6:
		s = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = s + 4
		V = int64(*(*int16)(unsafe.Add(a, uint32(s))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = V
	case 7:
		t = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = t + 4
		W = int64(*(*uint16)(unsafe.Add(a, uint32(t))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = W
	case 8:
		u = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = u + 4
		X = int64(*(*int8)(unsafe.Add(a, uint32(u))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = X
	case 9:
		v = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = v + 4
		Y = int64(*(*uint8)(unsafe.Add(a, uint32(v))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	case 10:
		J = *(*int32)(unsafe.Add(a, uint32(l2)))
		w = (J + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = w + 8
		Z = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	case 11:
		x = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = x + 4
		aa = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	case 12:
		K = *(*int32)(unsafe.Add(a, uint32(l2)))
		y = (K + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = y + 8
		ab = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	case 13:
		L = *(*int32)(unsafe.Add(a, uint32(l2)))
		z = (L + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = z + 8
		ac = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	case 14:
		A = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = A + 4
		ad = int64(*(*int32)(unsafe.Add(a, uint32(A))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	case 15:
		B = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = B + 4
		ae = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	case 16:
		N = *(*int32)(unsafe.Add(a, uint32(l2)))
		C = (N + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = C + 8
		al = *(*float64)(unsafe.Add(a, uint32(C)))
		E = 0
		O = m.G0
		e = O - 16
		m.G0 = e
		j = base.I64_reinterpret_f64(al)
		b = j & 4503599627370495
		k = int64(uint64(j)>>52) & 2047
		if base.B2i32(k == E) == 0 {
			if k != 2047 {
				f = k + 15360
				g = int64(uint64(b) >> 4)
				h = b << 60
			} else {
				f = 32767
				g = int64(uint64(b) >> 4)
				h = b << 60
			}
		} else {
			if b == 0 {
				F = 0
				f = F
				g = E
				h = F
			} else {
				D = base.I32_wrap_i64(base.I64_clz(b))
				m.StepsLeft = d - 1
				Fn6420(m, e, b, 0, D+49)
				a = m.M
				d = m.StepsLeft
				af = *(*int64)(unsafe.Add(a, uint32(e)+8))
				ag = *(*int64)(unsafe.Add(a, uint32(e)))
				f = base.I64_extend_i32_u(15372 - D)
				g = af ^ 281474976710656
				h = ag
			}
		}
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = j&int64(-9223372036854775807-1) | f<<48 | g
		m.G0 = e + 16
		ah = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	case 17:
		P = *(*int32)(unsafe.Add(a, uint32(l2)))
		i = (P + 15) & -16
		*(*int32)(unsafe.Add(a, uint32(l2))) = i + 16
		aj = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	default:
	}
	m.G0 = c + 16
	m.StepsLeft = d
	return
}
func Fn6218(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, i, T, C, U, V, D, d, c, j, E, k, F, G, p, t int32
	var ay, u, H, v, az, w, I, x, aA, W, y, J, z, aB, X, f int32
	var g, q, Y, aC, A, K, aD, Z, aa, ab, ac, L, ad, N, l, n int32
	var B, ae, aE, af, ag, ah, ai, aj, r, aF, O, ak, aG, P, s, al int32
	var aH, am, e, o, aI, aJ, aK, aL, an, ao, aM, aN, Q, ap, aq, aO int32
	var aP, ar, aQ, as, aR, aS, aT, at, aU, au, R, aV, h, av int32
	var aw, aW, aX, aY, S int64
	ax = m.G0
	i = ax - 144
	m.G0 = i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = T - C
	if uint32(U) <= 23 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = D + C
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = c + 24
	if c != 0 {
		goto k
	}
l:
	av = C + j
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = av
	goto f
a:
	m.G0 = i + 144
	m.StepsLeft = b
	return h
g:
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(G)
	o = e + 9
	if c != 0 {
		goto n
	}
o:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(o+c))) = uint8(aI)
	if aw != 0 {
		R = G
		S = aw
		goto h
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aJ != 46 {
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if aK != 46 {
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if aL != 0 {
		goto d
	}
	R = G
	S = 0
h:
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aV + j
	h = e
	goto a
p:
	*(*int32)(unsafe.Add(a, _consts[51])) = 48
	h = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	al = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	am = Fn6237(m, aH, P, s, aX, l0+28)
	a = m.M
	b = m.StepsLeft
	if am == al {
		av = al
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = am
	h = 0
	goto a
q:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = aG
	s = V
	goto e
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(V) <= uint32(T) {
		goto q
	}
	h = 0
	goto a
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = c + 10
	if uint32(ai) < uint32(aj) {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ak != 0 {
		e = ak
		goto g
	}
	h = 0
	goto a
k:
	if uint32(U) < uint32(j) {
		goto t
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	aw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aW = *(*int64)(unsafe.Add(a, uint32(d)))
	p = d + 24
	t = 0
	if base.B2i32(p&3 == t)|base.B2i32(c == t) == t {
		goto u
	}
	f = p
	g = c
	q = base.B2i32(c != t)
c:
	if q == 0 {
		goto i
	}
	Y = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(Y == aC)|base.B2i32(uint32(g) < 4) == Y {
		goto v
	}
	ad = f
	N = g
w:
	if N == 0 {
		goto i
	}
	l = ad
	n = N
b:
	B = l
	ae = n
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if 0 == aE {
		goto y
	}
	af = 1
	ag = ae - af
	if ag != 0 {
		B = B + af
		ae = ag
		goto x
	}
i:
	ah = 0
z:
	if ah == 0 {
		goto r
	}
	goto l
t:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(j) <= uint32(E) {
		goto A
	}
	k = E
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(j) {
		k = k << 1
		goto B
	}
	m.StepsLeft = b - 1
	F = Fn6407(m, D, k)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	P = F
	s = k
	goto e
A:
	P = D
	s = E
	goto e
u:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ay == 0 {
		goto C
	}
	u = c - 1
	H = 0
	v = d + 25
	if base.B2i32(v&3 == H)|base.B2i32(u == H) != 0 {
		f = v
		g = u
		q = base.B2i32(u != H)
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if az == 0 {
		l = v
		n = u
		goto b
	}
	w = c - 2
	I = 0
	x = d + 26
	if base.B2i32(x&3 == I)|base.B2i32(w == I) != 0 {
		f = x
		g = w
		q = base.B2i32(w != I)
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aA == 0 {
		l = x
		n = w
		goto b
	}
	W = 3
	y = c - W
	J = 0
	z = d + 27
	if base.B2i32(z&W == J)|base.B2i32(y == J) != 0 {
		f = z
		g = y
		q = base.B2i32(y != J)
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aB == 0 {
		l = z
		n = y
		goto b
	}
	X = c - 4
	f = d + 28
	g = X
	q = base.B2i32(X != 0)
	goto c
C:
	l = p
	n = c
	goto b
v:
	A = f
	K = g
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = aD ^ 0
	aa = -2139062144
	if (16843008-Z|Z)&aa != aa {
		l = A
		n = K
		goto b
	}
	ab = 4
	ac = A + ab
	L = K - ab
	if 3 < uint32(L) {
		A = ac
		K = L
		goto D
	}
	ad = ac
	N = L
	goto w
y:
	ah = B
	goto z
s:
	r = ai
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) < uint32(aj) {
		r = r << 1
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	O = Fn6407(m, aF, r)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		*(*int32)(unsafe.Add(a, _consts[51])) = 48
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	e = O
	goto g
n:
	base.MemoryCopy(m, o, p, c)
	goto o
d:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = 1
	if an != -2 {
		goto F
	}
G:
	aN = m.G0
	Q = aN - 16
	m.G0 = Q
	m.StepsLeft = b - 1
	ap = Fn6245(m, o, Q+12, 28076588, 28076592, 1)
	a = m.M
	b = m.StepsLeft
	aq = -1
	if ap == aq {
		goto H
	}
	aO = *(*int32)(unsafe.Add(a, _consts[165]))
	m.StepsLeft = b - 1
	aP = Fn6243(m, ap, aO, i, ao)
	a = m.M
	b = m.StepsLeft
	ar = aP
I:
	m.G0 = Q + 16
	as = ar
J:
	if as != 0 {
		goto K
	}
	aY = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+24))
	at = base.I32_rotl(aT&61440-4096, int32(20))
	if uint32(at) <= 11 {
		goto L
	}
	au = 0
M:
	R = au
	S = aY
	goto h
N:
	m.StepsLeft = b - 1
	aQ = Fn6243(m, an, o, i, ao)
	a = m.M
	b = m.StepsLeft
	as = aQ
	goto J
F:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aM != 47 {
		goto N
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[51])) = 44
	ar = aq
	goto I
K:
	aR = *(*int32)(unsafe.Add(a, _consts[51]))
	if aR == 44 {
		aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aS + j
		goto f
	}
	h = 0
	goto a
L:
	aU = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[231])))
	au = aU
	goto M
}
func Fn6301(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, p, O, b, as, f, e, q, P, h, Q, r, R, i, S, T int32
	var U, s, V, at, j, t, W, u, X, Y, v, w, Z, aa, ab, ac int32
	var x, au, y, ad, ae, z, A, B, k, af, C, D, l, ag, ah, E int32
	var ai, av, n, F, aj, G, ak, aw, al, ax, H, I, am, J, an, K int32
	var ao, o, L, ap, N, g, aq, ar int32
	_, _, _, _ = as, at, av, ax
	if l1 != 0 {
		goto d
	}
	ar = l0
e:
	m.StepsLeft = c
	return ar
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = 16711935
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	as = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto f
	}
	f = base.I32_rotr(p, int32(24))&O | base.I32_rotr(p&O, int32(8))
g:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(int32(uint32(e)>>2)) <= uint32(f) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = 16711935
	if b == -1794895138 {
		goto h
	}
	h = base.I32_rotr(q, int32(24))&P | base.I32_rotr(q&P, int32(8))
i:
	Q = e - f<<2
	if uint32(Q) <= uint32(h) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = 16711935
	if b == -1794895138 {
		goto j
	}
	i = base.I32_rotr(r, int32(24))&R | base.I32_rotr(r&R, int32(8))
k:
	if base.B2i32(uint32(Q) <= uint32(i))|(h|i)&3 != 0 {
		goto a
	}
	S = d + h&-4
	T = f & -2
	U = S + T<<2
	s = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = 16711935
	at = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto l
	}
	j = base.I32_rotr(s, int32(24))&V | base.I32_rotr(s&V, int32(8))
m:
	if uint32(e) <= uint32(j) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(U)))
	W = 16711935
	if b == -1794895138 {
		goto n
	}
	u = base.I32_rotr(t, int32(24))&W | base.I32_rotr(t&W, int32(8))
o:
	if uint32(e-j) <= uint32(u) {
		goto a
	}
	X = int32(uint32(f) >> 1)
	Y = j
	v = f
	w = X
	Z = X
	aa = u
	ab = T
	ac = 0
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = Y + d
	au = int32(*(*uint8)(unsafe.Add(a, uint32(x+aa))))
	if au != 0 {
		g = 0
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(y == 0)|base.B2i32(y != ad) != 0 {
		C = y
		D = ad
		goto c
	}
	ae = 1
	z = l0 + ae
	A = x + ae
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if k == 0 {
		C = k
		D = B
		goto c
	}
	af = 1
	if k == B {
		z = z + af
		A = A + af
		goto q
	}
	C = k
	D = B
c:
	l = C - D
	if l == 0 {
		goto r
	}
	if v == 1 {
		g = 0
		goto b
	}
	ax = base.B2i32(l < 0)
	if l < 0 {
		goto s
	}
	H = Z
t:
	if l < 0 {
		goto u
	}
	I = v - w
v:
	am = int32(uint32(I) >> 1)
	J = H + am
	an = S + J<<3
	K = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = 16711935
	if b == -1794895138 {
		goto w
	}
	o = base.I32_rotr(K, int32(24))&ao | base.I32_rotr(K&ao, int32(8))
x:
	if uint32(e) <= uint32(o) {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = 16711935
	if b == -1794895138 {
		goto y
	}
	N = base.I32_rotr(L, int32(24))&ap | base.I32_rotr(L&ap, int32(8))
z:
	if uint32(N) < uint32(e-o) {
		Y = o
		v = I
		w = am
		Z = J
		aa = N
		ab = J << 1
		ac = H
		goto p
	}
a:
	g = 0
b:
	if g != 0 {
		goto A
	}
	aq = l0
B:
	ar = aq
	goto e
f:
	f = p
	goto g
h:
	h = q
	goto i
j:
	i = r
	goto k
l:
	j = s
	goto m
n:
	u = t
	goto o
r:
	ag = 2
	ah = d + int32(uint32(i)>>2)<<(uint(ag)%32) + ab<<(uint(ag)%32)
	E = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = 16711935
	av = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto C
	}
	n = base.I32_rotr(E, int32(24))&ai | base.I32_rotr(E&ai, int32(8))
D:
	if uint32(e) <= uint32(n) {
		g = 0
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = 16711935
	if b == -1794895138 {
		goto E
	}
	G = base.I32_rotr(F, int32(24))&aj | base.I32_rotr(F&aj, int32(8))
F:
	if uint32(e-n) <= uint32(G) {
		goto a
	}
	ak = n + d
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(ak+G))))
	if aw != 0 {
		goto G
	}
	al = ak
H:
	g = al
	goto b
C:
	n = E
	goto D
E:
	G = F
	goto F
G:
	al = 0
	goto H
s:
	H = ac
	goto t
u:
	I = w
	goto v
w:
	o = K
	goto x
y:
	N = L
	goto z
A:
	aq = g
	goto B
}
func Fn6429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, L, c, t, N, u, O, n, P, v, Q, R, w, x, y, z int32
	var S, A, T, B, U, V, W, C, o, X, Y, Z, aa, d, ab, ac int32
	var h, D, e, E, F, ad, ae, p, q, af, r, ag, ah int32
	var g, f, i, j, k, G, l, H, I, J float64
	var K int64
	s = 0
	L = m.G0
	c = L - 32
	m.G0 = c
	t = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != t {
		goto h
	}
	n = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P&254 == 4 {
		goto i
	}
	v = 1
	m.StepsLeft = b - 1
	Q = Fn689(m, n, c+28, v)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	w = 9
	x = n
	y = v
	z = 22
j:
	m.StepsLeft = b - 1
	Fn661(m, w, y, 0, z, x)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A != 0 {
		goto k
	}
	B = T
l:
	m.StepsLeft = b - 1
	U = Fn707(m, c+8, B)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = W - 8
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if X == 4 {
		goto m
	}
	g = *(*float64)(unsafe.Add(a, uint32(o)))
	aa = m.G0
	d = aa - 32
	m.G0 = d
	f = base.F64_trunc(g)
	if base.F64_ne(f, f)|base.F64_gt(f, float64(2.147483647e+09))|base.F64_lt(f, float64(-2.147483648e+09)) != 0 {
		goto n
	}
	h = base.I32_trunc_sat_f64_s(f)
	i = base.F64_mul(base.F64_copysign(base.F64_sub(g, f), g), float64(1e+06))
	K = base.I64_reinterpret_f64(i)
	D = base.I32_wrap_i64(int64(uint64(K)>>52)) & 2047
	if uint32(D) <= 1074 {
		goto o
	}
	J = i
p:
	e = base.I32_trunc_sat_f64_s(J)
	E = e >> 31
	if e^E-E == 1000000 {
		goto q
	}
	if 0 <= e {
		p = e
		q = h
		goto d
	}
	if h == -2147483648 {
		goto r
	}
	p = e + 1000000
	q = h - 1
d:
	m.StepsLeft = b - 1
	Fn1109(m, C, q, p)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = 1
e:
	m.G0 = d + 32
	if r != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+8)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
h:
	u = 1
	m.StepsLeft = b - 1
	Fn660(m, u, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		w = t
		x = s
		y = s
		z = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	goto c
k:
	B = A
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto b
m:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn1109(m, C, Y, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto f
n:
	*(*int64)(unsafe.Add(a, uint32(d))) = 9223372034707292160
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = g
	ab = *(*int32)(unsafe.Add(a, _consts[232]))
	m.StepsLeft = b - 1
	Fn671(m, ab, 1, 8457469, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = 0
	goto e
o:
	if uint32(D) <= 1021 {
		goto s
	}
	j = base.F64_abs(i)
	k = base.F64_sub(base.F64_add(base.F64_add(j, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), j)
	if base.F64_gt(k, float64(0.5)) != 0 {
		goto t
	}
	G = base.F64_add(j, k)
	if base.F64_le(k, float64(-0.5)) == 0 {
		l = G
		goto g
	}
	l = base.F64_add(G, float64(1))
g:
	if K < 0 {
		goto u
	}
	H = l
v:
	I = H
w:
	J = I
	goto p
s:
	I = base.F64_mul(i, float64(0))
	goto w
t:
	l = base.F64_add(base.F64_add(j, k), float64(-1))
	goto g
u:
	H = base.F64_neg(l)
	goto v
q:
	if e <= 0 {
		goto x
	}
	F = 1
y:
	p = 0
	q = F + h
	goto d
x:
	F = -1
	goto y
r:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 9223372034707292160
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = g
	ad = *(*int32)(unsafe.Add(a, _consts[232]))
	m.StepsLeft = b - 1
	Fn671(m, ad, 1, 8457469, d+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = 0
	goto e
}
